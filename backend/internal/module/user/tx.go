package user

import (
	"context"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
)

// Repos are repositories bound to one transaction.
type Repos interface {
	Users() Repository
	Sessions() session.Repository
}

// TxRunner runs fn in a transaction, committing when fn returns nil and
// rolling back otherwise. fn's error is returned unchanged.
type TxRunner interface {
	InTx(ctx context.Context, fn func(Repos) error) error
}

type postgresRepos struct{ db database.DB }

func (r postgresRepos) Users() Repository            { return NewPostgresRepository(r.db) }
func (r postgresRepos) Sessions() session.Repository { return session.NewPostgresRepository(r.db) }

type postgresTxRunner struct{ db database.Beginner }

// NewPostgresTxRunner returns a TxRunner whose transactions start on db.
func NewPostgresTxRunner(db database.Beginner) TxRunner {
	return postgresTxRunner{db: db}
}

func (r postgresTxRunner) InTx(ctx context.Context, fn func(Repos) error) error {
	return database.InTx(ctx, r.db, func(tx database.DB) error {
		return fn(postgresRepos{db: tx})
	})
}
