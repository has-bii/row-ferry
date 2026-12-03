package user

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
)

const (
	pgUniqueViolation     = "23505"
	emailUniqueConstraint = "users_email_lower_key"
)

type postgresRepository struct {
	db database.DB
}

// NewPostgresRepository returns a Repository that runs on db, which may be a
// pool or a transaction.
func NewPostgresRepository(db database.DB) Repository {
	return &postgresRepository{db: db}
}

const userColumns = `id, email, display_name, password_hash, role, disabled_at`

const createSQL = `
INSERT INTO users (email, display_name, password_hash, role, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5)
RETURNING ` + userColumns

func (r *postgresRepository) Create(ctx context.Context, u User, now time.Time) (User, error) {
	return one(r.db.QueryRow(ctx, createSQL, u.Email, u.DisplayName, u.PasswordHash, string(u.Role), now))
}

const getByIDSQL = `SELECT ` + userColumns + ` FROM users WHERE id = $1`

func (r *postgresRepository) GetByID(ctx context.Context, id int64) (User, error) {
	return one(r.db.QueryRow(ctx, getByIDSQL, id))
}

const getByEmailSQL = `SELECT ` + userColumns + ` FROM users WHERE lower(email) = lower($1)`

func (r *postgresRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	return one(r.db.QueryRow(ctx, getByEmailSQL, email))
}

const listSQL = `SELECT ` + userColumns + ` FROM users ORDER BY id`

func (r *postgresRepository) List(ctx context.Context) ([]User, error) {
	rows, err := r.db.Query(ctx, listSQL)
	if err != nil {
		return nil, err
	}
	users, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (User, error) {
		return scanUser(row)
	})
	if err != nil {
		return nil, err
	}
	if users == nil {
		users = []User{}
	}
	return users, nil
}

const getByIDForUpdateSQL = getByIDSQL + ` FOR UPDATE`

func (r *postgresRepository) GetByIDForUpdate(ctx context.Context, id int64) (User, error) {
	return one(r.db.QueryRow(ctx, getByIDForUpdateSQL, id))
}

const lockActiveAdminIDsSQL = `
SELECT id FROM users
WHERE role = 'admin' AND disabled_at IS NULL
ORDER BY id
FOR UPDATE`

func (r *postgresRepository) LockActiveAdminIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.db.Query(ctx, lockActiveAdminIDsSQL)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

const updateProfileSQL = `
UPDATE users SET email = $1, display_name = $2, role = $3, updated_at = $4
WHERE id = $5
RETURNING ` + userColumns

func (r *postgresRepository) UpdateProfile(ctx context.Context, u User, now time.Time) (User, error) {
	return one(r.db.QueryRow(ctx, updateProfileSQL, u.Email, u.DisplayName, string(u.Role), now, u.ID))
}

const updateDisplayNameSQL = `
UPDATE users SET display_name = $1, updated_at = $2
WHERE id = $3
RETURNING ` + userColumns

func (r *postgresRepository) UpdateDisplayName(ctx context.Context, id int64, name string, now time.Time) (User, error) {
	return one(r.db.QueryRow(ctx, updateDisplayNameSQL, name, now, id))
}

const setDisabledAtSQL = `
UPDATE users SET disabled_at = $1, updated_at = $2
WHERE id = $3
RETURNING ` + userColumns

func (r *postgresRepository) SetDisabledAt(ctx context.Context, id int64, at *time.Time, now time.Time) (User, error) {
	return one(r.db.QueryRow(ctx, setDisabledAtSQL, at, now, id))
}

const setPasswordHashSQL = `
UPDATE users SET password_hash = $1, updated_at = $2
WHERE id = $3`

func (r *postgresRepository) SetPasswordHash(ctx context.Context, id int64, hash string, now time.Time) error {
	_, err := r.db.Exec(ctx, setPasswordHashSQL, hash, now, id)
	return err
}

func one(row pgx.Row) (User, error) {
	u, err := scanUser(row)
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return User{}, ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == emailUniqueConstraint:
		return User{}, ErrDuplicateEmail
	case err != nil:
		return User{}, err
	}
	return u, nil
}

func scanUser(row pgx.Row) (User, error) {
	var u User
	var role string
	if err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.PasswordHash, &role, &u.DisabledAt); err != nil {
		return User{}, err
	}
	u.Role = Role(role)
	return u, nil
}
