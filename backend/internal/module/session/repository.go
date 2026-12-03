package session

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/database/dbgen"
)

type postgresRepository struct {
	q *dbgen.Queries
}

// NewPostgresRepository returns a Repository that runs on db, which may be a
// pool or a transaction.
func NewPostgresRepository(db database.DB) Repository {
	return &postgresRepository{q: dbgen.New(db)}
}

func (r *postgresRepository) Create(ctx context.Context, s Session) error {
	return r.q.CreateSession(ctx, dbgen.CreateSessionParams{
		IDHash:    s.IDHash,
		UserID:    s.UserID,
		CreatedAt: timestamptz(s.CreatedAt),
		ExpiresAt: timestamptz(s.ExpiresAt),
	})
}

func (r *postgresRepository) ActiveUserID(ctx context.Context, idHash []byte, now time.Time) (int64, error) {
	row, err := r.q.GetSessionUser(ctx, dbgen.GetSessionUserParams{IDHash: idHash, Now: timestamptz(now)})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNoSession
	}
	if err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (r *postgresRepository) Delete(ctx context.Context, idHash []byte) error {
	return r.q.DeleteSession(ctx, idHash)
}

func (r *postgresRepository) DeleteForUser(ctx context.Context, userID int64) error {
	return r.q.DeleteUserSessions(ctx, userID)
}

func (r *postgresRepository) DeleteOthersForUser(ctx context.Context, userID int64, keepIDHash []byte) error {
	return r.q.DeleteOtherSessions(ctx, dbgen.DeleteOtherSessionsParams{UserID: userID, KeepIDHash: keepIDHash})
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
