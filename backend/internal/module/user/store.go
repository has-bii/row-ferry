package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/has-bii/row-ferry/backend/internal/platform/database/db"
)

const (
	emailIndex      = "users_email_lower_key"
	uniqueViolation = "23505"
)

var errNestedTx = errors.New("user store: already in a transaction")

type store struct {
	conn db.DBTX
	q    *db.Queries
}

// NewStore returns a Store that runs on conn, a pool or a transaction.
func NewStore(conn db.DBTX) Store {
	return &store{conn: conn, q: db.New(conn)}
}

func (s *store) Tx(ctx context.Context, fn func(Store) error) error {
	pool, ok := s.conn.(*pgxpool.Pool)
	if !ok {
		return errNestedTx
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := fn(NewStore(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func (s *store) GetByID(ctx context.Context, id uuid.UUID) (User, error) {
	row, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		return User{}, mapErr("get user", err)
	}
	return fromDB(row), nil
}

func (s *store) GetByEmail(ctx context.Context, email string) (User, error) {
	row, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		return User{}, mapErr("get user by email", err)
	}
	return fromDB(row), nil
}

func (s *store) List(ctx context.Context) ([]User, error) {
	rows, err := s.q.ListUsers(ctx)
	if err != nil {
		return nil, mapErr("list users", err)
	}
	users := make([]User, len(rows))
	for i, r := range rows {
		users[i] = fromDB(r)
	}
	return users, nil
}

func (s *store) Create(ctx context.Context, p CreateParams) (User, error) {
	row, err := s.q.CreateUser(ctx, db.CreateUserParams{
		Email:        p.Email,
		Name:         p.Name,
		Role:         db.Role(p.Role),
		PasswordHash: p.PasswordHash,
	})
	if err != nil {
		return User{}, mapErr("create user", err)
	}
	return fromDB(row), nil
}

func (s *store) UpdateByID(ctx context.Context, id uuid.UUID, p UpdateParams) (User, error) {
	var role *db.Role
	if p.Role != nil {
		r := db.Role(*p.Role)
		role = &r
	}
	row, err := s.q.UpdateUserByID(ctx, db.UpdateUserByIDParams{
		ID:           id,
		Email:        p.Email,
		Name:         p.Name,
		Role:         role,
		PasswordHash: p.PasswordHash,
	})
	if err != nil {
		return User{}, mapErr("update user", err)
	}
	return fromDB(row), nil
}

func (s *store) DeleteByID(ctx context.Context, id uuid.UUID) error {
	n, err := s.q.DeleteUserByID(ctx, id)
	if err != nil {
		return mapErr("delete user", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *store) LockAdmins(ctx context.Context) (int, error) {
	ids, err := s.q.LockAdmins(ctx)
	if err != nil {
		return 0, mapErr("lock admins", err)
	}
	return len(ids), nil
}

func (s *store) EndSessions(ctx context.Context, id uuid.UUID) error {
	if err := s.q.DeleteSessionsByUser(ctx, id); err != nil {
		return mapErr("end sessions", err)
	}
	return nil
}

func mapErr(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == emailIndex {
		return ErrEmailTaken
	}
	return fmt.Errorf("%s: %w", op, err)
}

func fromDB(u db.User) User {
	return User{
		ID:           u.ID,
		Email:        u.Email,
		Name:         u.Name,
		Role:         Role(u.Role),
		PasswordHash: u.PasswordHash,
		CreatedAt:    u.CreatedAt,
	}
}
