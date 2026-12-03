package auth_test

import (
	"context"
	"strings"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
)

type fakeUsers struct {
	user.Repository
	byID map[int64]user.User
}

func (f *fakeUsers) GetByID(_ context.Context, id int64) (user.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return u, nil
}

func (f *fakeUsers) GetByIDForUpdate(ctx context.Context, id int64) (user.User, error) {
	return f.GetByID(ctx, id)
}

func (f *fakeUsers) GetByEmail(_ context.Context, email string) (user.User, error) {
	for _, u := range f.byID {
		if strings.EqualFold(u.Email, email) {
			return u, nil
		}
	}
	return user.User{}, user.ErrNotFound
}

func (f *fakeUsers) UpdateDisplayName(_ context.Context, id int64, name string, _ time.Time) (user.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	u.DisplayName = name
	f.byID[id] = u
	return u, nil
}

func (f *fakeUsers) SetPasswordHash(_ context.Context, id int64, hash string, _ time.Time) error {
	u, ok := f.byID[id]
	if !ok {
		return user.ErrNotFound
	}
	u.PasswordHash = hash
	f.byID[id] = u
	return nil
}

type fakeSessions struct {
	users  *fakeUsers
	byHash map[string]session.Session
}

func (f *fakeSessions) Create(_ context.Context, s session.Session) error {
	f.byHash[string(s.IDHash)] = s
	return nil
}

func (f *fakeSessions) ActiveUserID(_ context.Context, idHash []byte, now time.Time) (int64, error) {
	s, ok := f.byHash[string(idHash)]
	if !ok || !s.ExpiresAt.After(now) || f.users.byID[s.UserID].Disabled() {
		return 0, session.ErrNoSession
	}
	return s.UserID, nil
}

func (f *fakeSessions) Delete(_ context.Context, idHash []byte) error {
	delete(f.byHash, string(idHash))
	return nil
}

func (f *fakeSessions) DeleteForUser(_ context.Context, userID int64) error {
	for k, s := range f.byHash {
		if s.UserID == userID {
			delete(f.byHash, k)
		}
	}
	return nil
}

func (f *fakeSessions) DeleteOthersForUser(_ context.Context, userID int64, keep []byte) error {
	for k, s := range f.byHash {
		if s.UserID == userID && k != string(keep) {
			delete(f.byHash, k)
		}
	}
	return nil
}

type fakeTx struct {
	users    *fakeUsers
	sessions *fakeSessions
}

func (f *fakeTx) Users() user.Repository       { return f.users }
func (f *fakeTx) Sessions() session.Repository { return f.sessions }

func (f *fakeTx) InTx(_ context.Context, fn func(user.Repos) error) error { return fn(f) }
