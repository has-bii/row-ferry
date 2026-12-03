package user_test

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
)

var (
	ctx = context.Background()
	now = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
)

type fakeUsers struct {
	byID   map[int64]user.User
	nextID int64
}

func newFakeUsers() *fakeUsers { return &fakeUsers{byID: map[int64]user.User{}} }

func (f *fakeUsers) emailTaken(email string, except int64) bool {
	for id, u := range f.byID {
		if id != except && strings.EqualFold(u.Email, email) {
			return true
		}
	}
	return false
}

func (f *fakeUsers) Create(_ context.Context, u user.User, _ time.Time) (user.User, error) {
	if f.emailTaken(u.Email, 0) {
		return user.User{}, user.ErrDuplicateEmail
	}
	f.nextID++
	u.ID = f.nextID
	f.byID[u.ID] = u
	return u, nil
}

func (f *fakeUsers) GetByID(_ context.Context, id int64) (user.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return u, nil
}

func (f *fakeUsers) GetByEmail(_ context.Context, email string) (user.User, error) {
	for _, u := range f.byID {
		if strings.EqualFold(u.Email, email) {
			return u, nil
		}
	}
	return user.User{}, user.ErrNotFound
}

func (f *fakeUsers) List(context.Context) ([]user.User, error) {
	var out []user.User
	for _, u := range f.byID {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (f *fakeUsers) GetByIDForUpdate(ctx context.Context, id int64) (user.User, error) {
	return f.GetByID(ctx, id)
}

func (f *fakeUsers) LockActiveAdminIDs(ctx context.Context) ([]int64, error) {
	users, _ := f.List(ctx)
	var ids []int64
	for _, u := range users {
		if u.ActiveAdmin() {
			ids = append(ids, u.ID)
		}
	}
	return ids, nil
}

func (f *fakeUsers) update(id int64, change func(*user.User)) (user.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	change(&u)
	f.byID[id] = u
	return u, nil
}

func (f *fakeUsers) UpdateProfile(_ context.Context, u user.User, _ time.Time) (user.User, error) {
	if f.emailTaken(u.Email, u.ID) {
		return user.User{}, user.ErrDuplicateEmail
	}
	return f.update(u.ID, func(cur *user.User) {
		cur.Email, cur.DisplayName, cur.Role = u.Email, u.DisplayName, u.Role
	})
}

func (f *fakeUsers) UpdateDisplayName(_ context.Context, id int64, name string, _ time.Time) (user.User, error) {
	return f.update(id, func(cur *user.User) { cur.DisplayName = name })
}

func (f *fakeUsers) SetDisabledAt(_ context.Context, id int64, at *time.Time, _ time.Time) (user.User, error) {
	return f.update(id, func(cur *user.User) { cur.DisabledAt = at })
}

func (f *fakeUsers) SetPasswordHash(_ context.Context, id int64, hash string, _ time.Time) error {
	_, err := f.update(id, func(cur *user.User) { cur.PasswordHash = hash })
	return err
}

type fakeSessions struct {
	tx             *fakeTx
	ended          []int64
	endedOutsideTx bool
}

func (f *fakeSessions) Create(context.Context, session.Session) error { return nil }
func (f *fakeSessions) ActiveUserID(context.Context, []byte, time.Time) (int64, error) {
	return 0, session.ErrNoSession
}
func (f *fakeSessions) Delete(context.Context, []byte) error { return nil }
func (f *fakeSessions) DeleteOthersForUser(context.Context, int64, []byte) error {
	return nil
}

func (f *fakeSessions) DeleteForUser(_ context.Context, userID int64) error {
	if !f.tx.open {
		f.endedOutsideTx = true
	}
	f.ended = append(f.ended, userID)
	return nil
}

type fakeTx struct {
	users    *fakeUsers
	sessions *fakeSessions
	open     bool
}

func (f *fakeTx) Users() user.Repository       { return f.users }
func (f *fakeTx) Sessions() session.Repository { return f.sessions }

func (f *fakeTx) InTx(_ context.Context, fn func(user.Repos) error) error {
	f.open = true
	defer func() { f.open = false }()
	return fn(f)
}
