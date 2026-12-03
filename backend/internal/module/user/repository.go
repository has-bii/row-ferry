package user

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/database/dbgen"
)

const pgUniqueViolation = "23505"

type postgresRepository struct {
	q *dbgen.Queries
}

// NewPostgresRepository returns a Repository that runs on db, which may be a
// pool or a transaction.
func NewPostgresRepository(db database.DB) Repository {
	return &postgresRepository{q: dbgen.New(db)}
}

func (r *postgresRepository) Create(ctx context.Context, u User, now time.Time) (User, error) {
	return one(r.q.CreateUser(ctx, dbgen.CreateUserParams{
		Email:        u.Email,
		DisplayName:  u.DisplayName,
		PasswordHash: u.PasswordHash,
		Role:         dbgen.UserRole(u.Role),
		Now:          timestamptz(now),
	}))
}

func (r *postgresRepository) GetByID(ctx context.Context, id int64) (User, error) {
	return one(r.q.GetUserByID(ctx, id))
}

func (r *postgresRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	return one(r.q.GetUserByEmail(ctx, email))
}

func (r *postgresRepository) List(ctx context.Context) ([]User, error) {
	rows, err := r.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	users := make([]User, len(rows))
	for i, row := range rows {
		users[i] = toUser(row)
	}
	return users, nil
}

func (r *postgresRepository) GetByIDForUpdate(ctx context.Context, id int64) (User, error) {
	return one(r.q.GetUserByIDForUpdate(ctx, id))
}

func (r *postgresRepository) LockActiveAdminIDs(ctx context.Context) ([]int64, error) {
	return r.q.LockActiveAdminIDs(ctx)
}

func (r *postgresRepository) UpdateProfile(ctx context.Context, u User, now time.Time) (User, error) {
	return one(r.q.UpdateUserProfile(ctx, dbgen.UpdateUserProfileParams{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        dbgen.UserRole(u.Role),
		Now:         timestamptz(now),
	}))
}

func (r *postgresRepository) UpdateDisplayName(ctx context.Context, id int64, name string, now time.Time) (User, error) {
	return one(r.q.UpdateUserDisplayName(ctx, dbgen.UpdateUserDisplayNameParams{ID: id, DisplayName: name, Now: timestamptz(now)}))
}

func (r *postgresRepository) SetDisabledAt(ctx context.Context, id int64, at *time.Time, now time.Time) (User, error) {
	var disabledAt pgtype.Timestamptz
	if at != nil {
		disabledAt = timestamptz(*at)
	}
	return one(r.q.SetUserDisabledAt(ctx, dbgen.SetUserDisabledAtParams{ID: id, DisabledAt: disabledAt, Now: timestamptz(now)}))
}

func (r *postgresRepository) SetPasswordHash(ctx context.Context, id int64, hash string, now time.Time) error {
	return r.q.UpdateUserPasswordHash(ctx, dbgen.UpdateUserPasswordHashParams{ID: id, PasswordHash: hash, Now: timestamptz(now)})
}

func one(row dbgen.User, err error) (User, error) {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return User{}, ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation:
		return User{}, ErrDuplicateEmail
	case err != nil:
		return User{}, err
	}
	return toUser(row), nil
}

func toUser(row dbgen.User) User {
	u := User{ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, PasswordHash: row.PasswordHash, Role: Role(row.Role)}
	if row.DisabledAt.Valid {
		at := row.DisabledAt.Time
		u.DisabledAt = &at
	}
	return u
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
