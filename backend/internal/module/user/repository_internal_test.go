package user

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

type errRow struct{ err error }

func (r errRow) Scan(...any) error { return r.err }

func TestOneMapsOnlyEmailUniqueViolationToDuplicateEmail(t *testing.T) {
	_, err := one(errRow{&pgconn.PgError{Code: "23505", ConstraintName: "users_email_lower_key"}})
	if !errors.Is(err, ErrDuplicateEmail) {
		t.Fatalf("email constraint: err = %v", err)
	}
	_, err = one(errRow{&pgconn.PgError{Code: "23505", ConstraintName: "users_pkey"}})
	var pgErr *pgconn.PgError
	if errors.Is(err, ErrDuplicateEmail) || !errors.As(err, &pgErr) {
		t.Fatalf("other constraint: err = %v", err)
	}
}
