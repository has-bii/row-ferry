package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/database/dbgen"
)

// Service is the auth module's entry point for sign-in, Session
// authentication and /me.
type Service struct {
	db       DB
	q        *dbgen.Queries
	sessions session.Repository
	now      func() time.Time
}

type txScope struct {
	*dbgen.Queries
	sessions session.Repository
}

// DB is a connection pool that can also start transactions, such as *pgxpool.Pool.
type DB interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// NewService builds a Service that reads the current time from now.
func NewService(db DB, now func() time.Time) *Service {
	return &Service{db: db, q: dbgen.New(db), sessions: session.NewPostgresRepository(db), now: now}
}

func (s *Service) inTx(ctx context.Context, fn func(q *txScope) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(&txScope{Queries: s.q.WithTx(tx), sessions: session.NewPostgresRepository(tx)}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func toUser(row dbgen.User) user.User {
	u := user.User{ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, PasswordHash: row.PasswordHash, Role: user.Role(row.Role)}
	if row.DisabledAt.Valid {
		at := row.DisabledAt.Time
		u.DisabledAt = &at
	}
	return u
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
