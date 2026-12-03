//go:build integration

package user_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/has-bii/row-ferry/backend/internal/module/session"
	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/testutil"
)

func openRepo(t *testing.T) (user.Repository, *pgxpool.Pool) {
	t.Helper()
	pool, err := database.Open(ctx, testutil.FreshDatabase(t, pg))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return user.NewPostgresRepository(pool), pool
}

func mustCreate(t *testing.T, repo user.Repository, email string, role user.Role) user.User {
	t.Helper()
	u, err := repo.Create(ctx, user.User{Email: email, DisplayName: "Name", PasswordHash: "hash", Role: role}, now)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestCreateReturnsStoredUser(t *testing.T) {
	repo, _ := openRepo(t)
	u := mustCreate(t, repo, "a@example.com", user.RoleAdmin)
	if u.ID == 0 || u.Email != "a@example.com" || u.DisplayName != "Name" || u.PasswordHash != "hash" || u.Role != user.RoleAdmin || u.Disabled() {
		t.Fatalf("created = %+v", u)
	}
}

func TestCreateRejectsDuplicateEmailIgnoringCase(t *testing.T) {
	repo, _ := openRepo(t)
	mustCreate(t, repo, "a@example.com", user.RoleMember)
	_, err := repo.Create(ctx, user.User{Email: "A@Example.com", DisplayName: "N", PasswordHash: "h", Role: user.RoleMember}, now)
	if !errors.Is(err, user.ErrDuplicateEmail) {
		t.Fatalf("err = %v", err)
	}
}

func TestCreateDoesNotMapOtherUniqueViolationsToDuplicateEmail(t *testing.T) {
	repo, pool := openRepo(t)
	mustCreate(t, repo, "a@example.com", user.RoleMember)
	if _, err := pool.Exec(ctx, "ALTER TABLE users ALTER COLUMN id RESTART WITH 1"); err != nil {
		t.Fatal(err)
	}
	_, err := repo.Create(ctx, user.User{Email: "b@example.com", DisplayName: "N", PasswordHash: "h", Role: user.RoleMember}, now)
	var pgErr *pgconn.PgError
	if errors.Is(err, user.ErrDuplicateEmail) || !errors.As(err, &pgErr) || pgErr.ConstraintName != "users_pkey" {
		t.Fatalf("err = %v", err)
	}
}

func TestGetByIDAndEmail(t *testing.T) {
	repo, _ := openRepo(t)
	u := mustCreate(t, repo, "a@example.com", user.RoleMember)
	got, err := repo.GetByID(ctx, u.ID)
	if err != nil || got.Email != "a@example.com" {
		t.Fatalf("GetByID = %+v, %v", got, err)
	}
	got, err = repo.GetByEmail(ctx, "a@example.com")
	if err != nil || got.ID != u.ID {
		t.Fatalf("GetByEmail = %+v, %v", got, err)
	}
	got, err = repo.GetByIDForUpdate(ctx, u.ID)
	if err != nil || got.ID != u.ID {
		t.Fatalf("GetByIDForUpdate = %+v, %v", got, err)
	}
}

func TestLookupsReturnNotFound(t *testing.T) {
	repo, _ := openRepo(t)
	if _, err := repo.GetByID(ctx, 42); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("GetByID err = %v", err)
	}
	if _, err := repo.GetByEmail(ctx, "x@example.com"); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("GetByEmail err = %v", err)
	}
	if _, err := repo.GetByIDForUpdate(ctx, 42); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("GetByIDForUpdate err = %v", err)
	}
	if _, err := repo.UpdateProfile(ctx, user.User{ID: 42, Email: "x@example.com", DisplayName: "N", Role: user.RoleMember}, now); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("UpdateProfile err = %v", err)
	}
	if _, err := repo.UpdateDisplayName(ctx, 42, "N", now); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("UpdateDisplayName err = %v", err)
	}
	if _, err := repo.SetDisabledAt(ctx, 42, &now, now); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("SetDisabledAt err = %v", err)
	}
}

func TestListOrdersByID(t *testing.T) {
	repo, _ := openRepo(t)
	a := mustCreate(t, repo, "a@example.com", user.RoleMember)
	b := mustCreate(t, repo, "b@example.com", user.RoleMember)
	got, err := repo.List(ctx)
	if err != nil || len(got) != 2 || got[0].ID != a.ID || got[1].ID != b.ID {
		t.Fatalf("List = %+v, %v", got, err)
	}
}

func TestLockActiveAdminIDsSkipsMembersAndDisabledAdmins(t *testing.T) {
	repo, _ := openRepo(t)
	a := mustCreate(t, repo, "a@example.com", user.RoleAdmin)
	mustCreate(t, repo, "m@example.com", user.RoleMember)
	off := mustCreate(t, repo, "off@example.com", user.RoleAdmin)
	if _, err := repo.SetDisabledAt(ctx, off.ID, &now, now); err != nil {
		t.Fatal(err)
	}
	ids, err := repo.LockActiveAdminIDs(ctx)
	if err != nil || len(ids) != 1 || ids[0] != a.ID {
		t.Fatalf("ids = %v, %v", ids, err)
	}
}

func TestUpdateProfile(t *testing.T) {
	repo, _ := openRepo(t)
	u := mustCreate(t, repo, "a@example.com", user.RoleMember)
	got, err := repo.UpdateProfile(ctx, user.User{ID: u.ID, Email: "new@example.com", DisplayName: "New", Role: user.RoleAdmin}, now)
	if err != nil || got.Email != "new@example.com" || got.DisplayName != "New" || got.Role != user.RoleAdmin {
		t.Fatalf("UpdateProfile = %+v, %v", got, err)
	}
}

func TestUpdateProfileRejectsDuplicateEmail(t *testing.T) {
	repo, _ := openRepo(t)
	mustCreate(t, repo, "a@example.com", user.RoleMember)
	b := mustCreate(t, repo, "b@example.com", user.RoleMember)
	_, err := repo.UpdateProfile(ctx, user.User{ID: b.ID, Email: "A@example.com", DisplayName: "N", Role: user.RoleMember}, now)
	if !errors.Is(err, user.ErrDuplicateEmail) {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateDisplayName(t *testing.T) {
	repo, _ := openRepo(t)
	u := mustCreate(t, repo, "a@example.com", user.RoleMember)
	got, err := repo.UpdateDisplayName(ctx, u.ID, "Renamed", now)
	if err != nil || got.DisplayName != "Renamed" {
		t.Fatalf("UpdateDisplayName = %+v, %v", got, err)
	}
}

func TestSetDisabledAtDisablesAndEnables(t *testing.T) {
	repo, _ := openRepo(t)
	u := mustCreate(t, repo, "a@example.com", user.RoleMember)
	got, err := repo.SetDisabledAt(ctx, u.ID, &now, now)
	if err != nil || got.DisabledAt == nil || !got.DisabledAt.Equal(now) {
		t.Fatalf("disable = %+v, %v", got, err)
	}
	got, err = repo.SetDisabledAt(ctx, u.ID, nil, now)
	if err != nil || got.Disabled() {
		t.Fatalf("enable = %+v, %v", got, err)
	}
}

func TestSetPasswordHash(t *testing.T) {
	repo, _ := openRepo(t)
	u := mustCreate(t, repo, "a@example.com", user.RoleMember)
	if err := repo.SetPasswordHash(ctx, u.ID, "new-hash", now); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetByID(ctx, u.ID)
	if err != nil || got.PasswordHash != "new-hash" {
		t.Fatalf("got = %+v, %v", got, err)
	}
}

func TestTxRunnerRollsBackBothRepositories(t *testing.T) {
	repo, pool := openRepo(t)
	u := mustCreate(t, repo, "a@example.com", user.RoleMember)
	sessions := session.NewPostgresRepository(pool)
	if err := sessions.Create(ctx, session.Session{IDHash: []byte("h"), UserID: u.ID, CreatedAt: now, ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	abort := errors.New("abort")
	err := user.NewPostgresTxRunner(pool).InTx(ctx, func(r user.Repos) error {
		if err := r.Users().SetPasswordHash(ctx, u.ID, "changed", now); err != nil {
			return err
		}
		if err := r.Sessions().DeleteForUser(ctx, u.ID); err != nil {
			return err
		}
		return abort
	})
	if err != abort {
		t.Fatalf("err = %v", err)
	}
	got, _ := repo.GetByID(ctx, u.ID)
	if got.PasswordHash != "hash" {
		t.Fatalf("password hash = %q", got.PasswordHash)
	}
	if _, err := sessions.ActiveUserID(ctx, []byte("h"), now); err != nil {
		t.Fatalf("session ended: %v", err)
	}
}
