package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/httpx/middleware"
)

type fakeSessions struct {
	session.Store
	holders map[string]session.Holder
	err     error
}

func (f fakeSessions) GetHolder(_ context.Context, id []byte) (session.Holder, error) {
	if f.err != nil {
		return session.Holder{}, f.err
	}
	h, ok := f.holders[string(id)]
	if !ok {
		return session.Holder{}, session.ErrNotFound
	}
	return h, nil
}

func TestPrincipalLookupFindsHolderByTokenHash(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	lookup := principalLookup(fakeSessions{holders: map[string]session.Holder{
		string(session.IDFor("tok")): {UserID: id, Role: user.RoleAdmin},
	}})

	got, err := lookup(context.Background(), "tok")

	if err != nil || got != (middleware.Principal{UserID: id, Role: middleware.RoleAdmin}) {
		t.Fatalf("lookup = %+v, %v", got, err)
	}
}

func TestPrincipalLookupMapsMissToUnauthenticated(t *testing.T) {
	_, err := principalLookup(fakeSessions{})(context.Background(), "other")

	if !errors.Is(err, middleware.ErrUnauthenticated) {
		t.Fatalf("err = %v, want ErrUnauthenticated", err)
	}
}

func TestPrincipalLookupPassesOtherErrorsThrough(t *testing.T) {
	down := errors.New("db down")

	_, err := principalLookup(fakeSessions{err: down})(context.Background(), "tok")

	if !errors.Is(err, down) {
		t.Fatalf("err = %v, want db down", err)
	}
}
