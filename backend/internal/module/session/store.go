package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/database/db"
)

type store struct {
	q *db.Queries
}

// NewStore returns a Store that runs on conn, a pool or a transaction.
func NewStore(conn db.DBTX) Store {
	return &store{q: db.New(conn)}
}

func (s *store) Create(ctx context.Context, p CreateParams) (Session, error) {
	row, err := s.q.CreateSession(ctx, db.CreateSessionParams{ID: p.ID, UserId: p.UserID, ExpiresAt: p.ExpiresAt})
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return Session{ID: row.ID, UserID: row.UserId, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt}, nil
}

func (s *store) GetHolder(ctx context.Context, id []byte) (Holder, error) {
	row, err := s.q.GetActiveSession(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Holder{}, ErrNotFound
	}
	if err != nil {
		return Holder{}, fmt.Errorf("get session: %w", err)
	}
	return Holder{UserID: row.UserId, Role: user.Role(row.Role)}, nil
}

func (s *store) Delete(ctx context.Context, id []byte) error {
	if err := s.q.DeleteSession(ctx, id); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *store) DeleteExpiredByUser(ctx context.Context, userID uuid.UUID) error {
	if err := s.q.DeleteExpiredSessionsByUser(ctx, userID); err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	return nil
}

func (s *store) DeleteByUserExcept(ctx context.Context, userID uuid.UUID, keepID []byte) error {
	if err := s.q.DeleteSessionsByUserExcept(ctx, db.DeleteSessionsByUserExceptParams{UserId: userID, KeepID: keepID}); err != nil {
		return fmt.Errorf("delete other sessions: %w", err)
	}
	return nil
}
