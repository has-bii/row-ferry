package session

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
)

type postgresRepository struct {
	db database.DB
}

// NewPostgresRepository returns a Repository that runs on db, which may be a
// pool or a transaction.
func NewPostgresRepository(db database.DB) Repository {
	return &postgresRepository{db: db}
}

const createSQL = `
INSERT INTO sessions (id_hash, user_id, created_at, expires_at)
VALUES ($1, $2, $3, $4)`

func (r *postgresRepository) Create(ctx context.Context, s Session) error {
	_, err := r.db.Exec(ctx, createSQL, s.IDHash, s.UserID, s.CreatedAt, s.ExpiresAt)
	return err
}

const activeUserIDSQL = `
SELECT u.id
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.id_hash = $1
  AND s.expires_at > $2
  AND u.disabled_at IS NULL`

func (r *postgresRepository) ActiveUserID(ctx context.Context, idHash []byte, now time.Time) (int64, error) {
	var userID int64
	err := r.db.QueryRow(ctx, activeUserIDSQL, idHash, now).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNoSession
	}
	if err != nil {
		return 0, err
	}
	return userID, nil
}

const deleteSQL = `DELETE FROM sessions WHERE id_hash = $1`

func (r *postgresRepository) Delete(ctx context.Context, idHash []byte) error {
	_, err := r.db.Exec(ctx, deleteSQL, idHash)
	return err
}

const deleteForUserSQL = `DELETE FROM sessions WHERE user_id = $1`

func (r *postgresRepository) DeleteForUser(ctx context.Context, userID int64) error {
	_, err := r.db.Exec(ctx, deleteForUserSQL, userID)
	return err
}

const deleteOthersForUserSQL = `DELETE FROM sessions WHERE user_id = $1 AND id_hash <> $2`

func (r *postgresRepository) DeleteOthersForUser(ctx context.Context, userID int64, keepIDHash []byte) error {
	_, err := r.db.Exec(ctx, deleteOthersForUserSQL, userID, keepIDHash)
	return err
}
