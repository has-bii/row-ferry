//go:build integration

package user_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/testutil/dbtest"
)

func newStore(t *testing.T) user.Store {
	t.Helper()
	return user.NewStore(dbtest.New(t))
}

func TestCreateReturnsUserWithV7IDAndCreationTime(t *testing.T) {
	s := newStore(t)
	before := time.Now().Add(-time.Minute)

	u, err := s.Create(context.Background(), user.CreateParams{
		Email: "bob@x.com", Name: "Bob", Role: user.RoleAdmin, PasswordHash: "hash",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if v := u.ID.Version(); v != 7 {
		t.Errorf("id version = %d, want 7", v)
	}
	if u.CreatedAt.Before(before) || u.CreatedAt.After(time.Now().Add(time.Minute)) {
		t.Errorf("createdAt = %v, want about now", u.CreatedAt)
	}
	if u.Email != "bob@x.com" || u.Name != "Bob" || u.Role != user.RoleAdmin || u.PasswordHash != "hash" {
		t.Errorf("user = %+v, want given fields", u)
	}
}

func mustCreate(t *testing.T, s user.Store, email string) user.User {
	t.Helper()
	u, err := s.Create(context.Background(), user.CreateParams{
		Email: email, Name: "Bob", Role: user.RoleMember, PasswordHash: "hash",
	})
	if err != nil {
		t.Fatalf("create %s: %v", email, err)
	}
	return u
}

func TestCreateWithEmailDifferingOnlyInCaseIsTaken(t *testing.T) {
	s := newStore(t)
	mustCreate(t, s, "Bob@x.com")

	_, err := s.Create(context.Background(), user.CreateParams{
		Email: "bob@x.com", Name: "Other", Role: user.RoleMember, PasswordHash: "hash",
	})

	if !errors.Is(err, user.ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
}

func TestGetByIDRoundTrips(t *testing.T) {
	s := newStore(t)
	created := mustCreate(t, s, "bob@x.com")

	got, err := s.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !reflect.DeepEqual(got, created) {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestGetByIDMissingIsNotFound(t *testing.T) {
	s := newStore(t)

	_, err := s.GetByID(context.Background(), uuid.Must(uuid.NewV7()))

	if !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestListReturnsAllUsersOldestFirst(t *testing.T) {
	s := newStore(t)
	a := mustCreate(t, s, "a@x.com")
	b := mustCreate(t, s, "b@x.com")
	c := mustCreate(t, s, "c@x.com")

	got, err := s.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	want := []string{a.Email, b.Email, c.Email}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i, email := range want {
		if got[i].Email != email {
			t.Errorf("got[%d] = %s, want %s", i, got[i].Email, email)
		}
	}
}

func TestUpdateByIDChangesOnlyProvidedFields(t *testing.T) {
	s := newStore(t)
	created := mustCreate(t, s, "bob@x.com")
	name := "Robert"
	role := user.RoleAdmin

	got, err := s.UpdateByID(context.Background(), created.ID, user.UpdateParams{Name: &name, Role: &role})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	want := created
	want.Name = "Robert"
	want.Role = user.RoleAdmin
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	stored, err := s.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !reflect.DeepEqual(stored, want) {
		t.Errorf("stored %+v, want %+v", stored, want)
	}
}

func TestUpdateByIDSetsEmailAndPasswordHash(t *testing.T) {
	s := newStore(t)
	created := mustCreate(t, s, "bob@x.com")
	email := "robert@x.com"
	hash := "new-hash"

	got, err := s.UpdateByID(context.Background(), created.ID, user.UpdateParams{Email: &email, PasswordHash: &hash})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if got.Email != email || got.PasswordHash != hash || got.Name != "Bob" || got.Role != user.RoleMember {
		t.Errorf("got %+v", got)
	}
}

func TestUpdateByIDMissingIsNotFound(t *testing.T) {
	s := newStore(t)
	name := "Robert"

	_, err := s.UpdateByID(context.Background(), uuid.Must(uuid.NewV7()), user.UpdateParams{Name: &name})

	if !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestUpdateByIDToAnotherUsersEmailIsTaken(t *testing.T) {
	s := newStore(t)
	mustCreate(t, s, "alice@x.com")
	bob := mustCreate(t, s, "bob@x.com")
	email := "ALICE@x.com"

	_, err := s.UpdateByID(context.Background(), bob.ID, user.UpdateParams{Email: &email})

	if !errors.Is(err, user.ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
}

func TestDeleteByIDRemovesUser(t *testing.T) {
	s := newStore(t)
	created := mustCreate(t, s, "bob@x.com")

	if err := s.DeleteByID(context.Background(), created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if _, err := s.GetByID(context.Background(), created.ID); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("get after delete err = %v, want ErrNotFound", err)
	}
}

func TestDeleteByIDMissingIsNotFound(t *testing.T) {
	s := newStore(t)

	err := s.DeleteByID(context.Background(), uuid.Must(uuid.NewV7()))

	if !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestGetByEmailIgnoresCase(t *testing.T) {
	s := newStore(t)
	created := mustCreate(t, s, "alice@x.com")

	got, err := s.GetByEmail(context.Background(), "Alice@X.com")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !reflect.DeepEqual(got, created) {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestGetByEmailMissingIsNotFound(t *testing.T) {
	s := newStore(t)
	mustCreate(t, s, "alice@x.com")

	_, err := s.GetByEmail(context.Background(), "bob@x.com")

	if !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

var errBoom = errors.New("boom")

func TestTxCommitsWhenFnSucceeds(t *testing.T) {
	s := newStore(t)
	var created user.User

	err := s.Tx(context.Background(), func(tx user.Store) error {
		created = mustCreate(t, tx, "bob@x.com")
		return nil
	})
	if err != nil {
		t.Fatalf("tx: %v", err)
	}

	if _, err := s.GetByID(context.Background(), created.ID); err != nil {
		t.Fatalf("get after commit: %v", err)
	}
}

func TestTxRollsBackWhenFnFails(t *testing.T) {
	s := newStore(t)
	var created user.User

	err := s.Tx(context.Background(), func(tx user.Store) error {
		created = mustCreate(t, tx, "bob@x.com")
		return errBoom
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want errBoom", err)
	}

	if _, err := s.GetByID(context.Background(), created.ID); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("get after rollback err = %v, want ErrNotFound", err)
	}
}

func TestTxInsideTxFails(t *testing.T) {
	s := newStore(t)
	var inner error

	err := s.Tx(context.Background(), func(tx user.Store) error {
		inner = tx.Tx(context.Background(), func(user.Store) error { return nil })
		return nil
	})
	if err != nil {
		t.Fatalf("outer tx: %v", err)
	}

	if inner == nil {
		t.Fatal("nested tx err = nil, want an error")
	}
}

func mustCreateAdmin(t *testing.T, s user.Store, email string) user.User {
	t.Helper()
	u, err := s.Create(context.Background(), user.CreateParams{
		Email: email, Name: "Admin", Role: user.RoleAdmin, PasswordHash: "hash",
	})
	if err != nil {
		t.Fatalf("create %s: %v", email, err)
	}
	return u
}

func TestLockAdminsReturnsOnlyAdmins(t *testing.T) {
	s := newStore(t)
	a := mustCreateAdmin(t, s, "a@x.com")
	mustCreate(t, s, "bob@x.com")
	c := mustCreateAdmin(t, s, "c@x.com")
	var got []uuid.UUID

	err := s.Tx(context.Background(), func(tx user.Store) error {
		var err error
		got, err = tx.LockAdmins(context.Background())
		return err
	})
	if err != nil {
		t.Fatalf("tx: %v", err)
	}

	want := map[uuid.UUID]bool{a.ID: true, c.ID: true}
	if len(got) != len(want) || !want[got[0]] || !want[got[1]] {
		t.Errorf("got %v, want %v", got, []uuid.UUID{a.ID, c.ID})
	}
}

func TestLockAdminsBlocksAnotherTransactionUntilCommit(t *testing.T) {
	s := newStore(t)
	mustCreateAdmin(t, s, "a@x.com")
	locked := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)

	go func() {
		done <- s.Tx(context.Background(), func(tx user.Store) error {
			if _, err := tx.LockAdmins(context.Background()); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	err := s.Tx(ctx, func(tx user.Store) error {
		_, err := tx.LockAdmins(ctx)
		return err
	})
	close(release)

	if err == nil {
		t.Fatal("second LockAdmins succeeded while the first transaction held the lock")
	}
	if err := <-done; err != nil {
		t.Fatalf("first tx: %v", err)
	}
}
