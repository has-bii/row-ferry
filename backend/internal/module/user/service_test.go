package user_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
	"github.com/has-bii/row-ferry/backend/internal/platform/password"
)

type fakeStore struct {
	user.Store
	created   []user.CreateParams
	createErr error
	users     []user.User
	inTx      bool
	deleted   []uuid.UUID
	deletedIn []bool
	updated   []user.UpdateParams
	updatedIn []bool
}

func (f *fakeStore) UpdateByID(_ context.Context, id uuid.UUID, p user.UpdateParams) (user.User, error) {
	for i, u := range f.users {
		if u.ID != id {
			continue
		}
		f.updated = append(f.updated, p)
		f.updatedIn = append(f.updatedIn, f.inTx)
		if p.Email != nil {
			u.Email = *p.Email
		}
		if p.Name != nil {
			u.Name = *p.Name
		}
		if p.Role != nil {
			u.Role = *p.Role
		}
		if p.PasswordHash != nil {
			u.PasswordHash = *p.PasswordHash
		}
		f.users[i] = u
		return u, nil
	}
	return user.User{}, user.ErrNotFound
}

func (f *fakeStore) Tx(_ context.Context, fn func(user.Store) error) error {
	f.inTx = true
	defer func() { f.inTx = false }()
	return fn(f)
}

func (f *fakeStore) GetByID(_ context.Context, id uuid.UUID) (user.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return user.User{}, user.ErrNotFound
}

func (f *fakeStore) LockAdmins(context.Context) (int, error) {
	n := 0
	for _, u := range f.users {
		if u.Role == user.RoleAdmin {
			n++
		}
	}
	return n, nil
}

func (f *fakeStore) DeleteByID(_ context.Context, id uuid.UUID) error {
	for i, u := range f.users {
		if u.ID == id {
			f.users = append(f.users[:i], f.users[i+1:]...)
			f.deleted = append(f.deleted, id)
			f.deletedIn = append(f.deletedIn, f.inTx)
			return nil
		}
	}
	return user.ErrNotFound
}

func (f *fakeStore) Create(_ context.Context, p user.CreateParams) (user.User, error) {
	if f.createErr != nil {
		return user.User{}, f.createErr
	}
	f.created = append(f.created, p)
	return user.User{ID: uuid.Must(uuid.NewV7()), Email: p.Email, Name: p.Name, Role: p.Role, PasswordHash: p.PasswordHash, CreatedAt: time.Now()}, nil
}

func (f *fakeStore) List(context.Context) ([]user.User, error) {
	return f.users, nil
}

func validInput() user.CreateInput {
	return user.CreateInput{Email: "bob@x.com", Name: "Bob", Role: user.RoleMember, Password: "correct horse"}
}

func TestCreateStoresNormalizedEmailAndHashedPassword(t *testing.T) {
	store := &fakeStore{}
	in := validInput()
	in.Email = "  Bob@X.com "
	in.Name = " Bob "

	u, err := user.NewService(store).Create(context.Background(), in)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if u.Email != "bob@x.com" || u.Name != "Bob" || u.Role != user.RoleMember {
		t.Errorf("user = %+v", u)
	}
	ok, err := password.Verify(store.created[0].PasswordHash, "correct horse")
	if err != nil || !ok {
		t.Errorf("stored hash does not verify the password: ok=%v err=%v", ok, err)
	}
}

func TestCreatePasswordLengthCountsCharacters(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"7 characters is too short", "abcdefg", true},
		{"8 characters is allowed", "abcdefgh", false},
		{"8 multibyte characters is allowed", "ééééééé€", false},
		{"64 characters is allowed", strings.Repeat("a", 64), false},
		{"65 characters is too long", strings.Repeat("a", 65), true},
		{"spaces count and are kept", "   a    ", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{}
			in := validInput()
			in.Password = tt.password

			_, err := user.NewService(store).Create(context.Background(), in)

			var ve *user.ValidationError
			if tt.wantErr {
				want := map[string]string{"password": "Password must be 8 to 64 characters."}
				if !errors.As(err, &ve) || !reflect.DeepEqual(ve.Fields, want) {
					t.Fatalf("err = %v, want validation error %v", err, want)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if ok, _ := password.Verify(store.created[0].PasswordHash, tt.password); !ok {
				t.Errorf("stored hash does not verify %q", tt.password)
			}
		})
	}
}

func TestCreateWithTakenEmailIsEmailTaken(t *testing.T) {
	store := &fakeStore{createErr: user.ErrEmailTaken}

	_, err := user.NewService(store).Create(context.Background(), validInput())

	if !errors.Is(err, user.ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
}

func TestListReturnsStoredUsers(t *testing.T) {
	users := []user.User{{Email: "a@x.com"}, {Email: "b@x.com"}}

	got, err := user.NewService(&fakeStore{users: users}).List(context.Background())

	if err != nil || !reflect.DeepEqual(got, users) {
		t.Fatalf("got %v, %v; want %v", got, err, users)
	}
}

func newUser(role user.Role) user.User {
	return user.User{ID: uuid.Must(uuid.NewV7()), Email: uuid.NewString() + "@x.com", Name: "U", Role: role}
}

func TestDeleteRemovesUserInsideTransaction(t *testing.T) {
	actor := newUser(user.RoleAdmin)
	target := newUser(user.RoleMember)
	store := &fakeStore{users: []user.User{actor, target}}

	if err := user.NewService(store).Delete(context.Background(), actor.ID, target.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if !reflect.DeepEqual(store.deleted, []uuid.UUID{target.ID}) || !store.deletedIn[0] {
		t.Errorf("deleted %v in tx %v, want %v in tx", store.deleted, store.deletedIn, target.ID)
	}
}

func TestDeleteSelfIsRejected(t *testing.T) {
	actor := newUser(user.RoleAdmin)
	other := newUser(user.RoleAdmin)
	store := &fakeStore{users: []user.User{actor, other}}

	err := user.NewService(store).Delete(context.Background(), actor.ID, actor.ID)

	if !errors.Is(err, user.ErrSelfManage) {
		t.Fatalf("err = %v, want ErrSelfManage", err)
	}
	if len(store.deleted) != 0 {
		t.Errorf("deleted %v", store.deleted)
	}
}

func TestDeleteAdminWhenAnotherAdminRemains(t *testing.T) {
	actor := newUser(user.RoleAdmin)
	target := newUser(user.RoleAdmin)
	store := &fakeStore{users: []user.User{actor, target}}

	if err := user.NewService(store).Delete(context.Background(), actor.ID, target.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestDeleteLastAdminIsRejected(t *testing.T) {
	actor := newUser(user.RoleMember)
	target := newUser(user.RoleAdmin)
	store := &fakeStore{users: []user.User{actor, target}}

	err := user.NewService(store).Delete(context.Background(), actor.ID, target.ID)

	if !errors.Is(err, user.ErrLastAdmin) {
		t.Fatalf("err = %v, want ErrLastAdmin", err)
	}
	if len(store.deleted) != 0 {
		t.Errorf("deleted %v", store.deleted)
	}
}

func TestDeleteMissingUserIsNotFound(t *testing.T) {
	actor := newUser(user.RoleAdmin)
	store := &fakeStore{users: []user.User{actor}}

	err := user.NewService(store).Delete(context.Background(), actor.ID, uuid.Must(uuid.NewV7()))

	if !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func ptr[T any](v T) *T { return &v }

func TestUpdateStoresNormalizedFieldsAndHashedPassword(t *testing.T) {
	actor := newUser(user.RoleAdmin)
	target := newUser(user.RoleMember)
	store := &fakeStore{users: []user.User{actor, target}}

	got, err := user.NewService(store).Update(context.Background(), actor.ID, target.ID, user.UpdateInput{
		Email: ptr("  Rob@X.com "), Name: ptr(" Rob "), Password: ptr("correct horse"),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if got.Email != "rob@x.com" || got.Name != "Rob" || got.Role != user.RoleMember {
		t.Errorf("user = %+v", got)
	}
	if store.updated[0].Role != nil {
		t.Errorf("role = %v, want unchanged", *store.updated[0].Role)
	}
	ok, err := password.Verify(*store.updated[0].PasswordHash, "correct horse")
	if err != nil || !ok {
		t.Errorf("stored hash does not verify the password: ok=%v err=%v", ok, err)
	}
}

func TestUpdateSelfIsRejected(t *testing.T) {
	actor := newUser(user.RoleAdmin)
	store := &fakeStore{users: []user.User{actor, newUser(user.RoleAdmin)}}

	_, err := user.NewService(store).Update(context.Background(), actor.ID, actor.ID, user.UpdateInput{Name: ptr("Me")})

	if !errors.Is(err, user.ErrSelfManage) {
		t.Fatalf("err = %v, want ErrSelfManage", err)
	}
	if len(store.updated) != 0 {
		t.Errorf("updated %+v", store.updated)
	}
}

func TestUpdatePasswordBreakingPolicyIsRejected(t *testing.T) {
	actor := newUser(user.RoleAdmin)
	target := newUser(user.RoleMember)
	store := &fakeStore{users: []user.User{actor, target}}

	_, err := user.NewService(store).Update(context.Background(), actor.ID, target.ID, user.UpdateInput{Password: ptr("short")})

	var ve *user.ValidationError
	if !errors.As(err, &ve) || ve.Fields["password"] != "Password must be 8 to 64 characters." {
		t.Fatalf("err = %v, want password ValidationError", err)
	}
	if len(store.updated) != 0 {
		t.Errorf("updated %+v", store.updated)
	}
}

func TestUpdateDemotingLastAdminIsRejected(t *testing.T) {
	actor := newUser(user.RoleMember)
	target := newUser(user.RoleAdmin)
	store := &fakeStore{users: []user.User{actor, target}}

	_, err := user.NewService(store).Update(context.Background(), actor.ID, target.ID, user.UpdateInput{Role: ptr(user.RoleMember)})

	if !errors.Is(err, user.ErrLastAdmin) {
		t.Fatalf("err = %v, want ErrLastAdmin", err)
	}
	if len(store.updated) != 0 {
		t.Errorf("updated %+v", store.updated)
	}
}

func TestUpdateDemotingAdminWhenAnotherRemainsRunsInTransaction(t *testing.T) {
	actor := newUser(user.RoleAdmin)
	target := newUser(user.RoleAdmin)
	store := &fakeStore{users: []user.User{actor, target}}

	got, err := user.NewService(store).Update(context.Background(), actor.ID, target.ID, user.UpdateInput{Role: ptr(user.RoleMember)})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if got.Role != user.RoleMember || !store.updatedIn[0] {
		t.Errorf("role = %s in tx %v, want member in tx", got.Role, store.updatedIn[0])
	}
}

func TestChangeOwnPasswordStoresOnlyAHashForThatUser(t *testing.T) {
	me := newUser(user.RoleMember)
	other := newUser(user.RoleMember)
	store := &fakeStore{users: []user.User{other, me}}

	if err := user.NewService(store).ChangeOwnPassword(context.Background(), me.ID, "correct horse"); err != nil {
		t.Fatalf("change: %v", err)
	}

	if store.users[0].PasswordHash != other.PasswordHash {
		t.Errorf("other user's password changed")
	}
	p := store.updated[0]
	if p.Email != nil || p.Name != nil || p.Role != nil {
		t.Errorf("update = %+v, want password only", p)
	}
	ok, err := password.Verify(store.users[1].PasswordHash, "correct horse")
	if err != nil || !ok {
		t.Errorf("stored hash does not verify the password: ok=%v err=%v", ok, err)
	}
}

func TestChangeOwnPasswordBreakingPolicyIsRejected(t *testing.T) {
	me := newUser(user.RoleMember)
	store := &fakeStore{users: []user.User{me}}

	err := user.NewService(store).ChangeOwnPassword(context.Background(), me.ID, "short")

	var ve *user.ValidationError
	if !errors.As(err, &ve) || ve.Fields["password"] != "Password must be 8 to 64 characters." {
		t.Fatalf("err = %v, want password ValidationError", err)
	}
	if len(store.updated) != 0 {
		t.Errorf("updated %+v", store.updated)
	}
}

func TestChangeOwnPasswordOfMissingUserIsNotFound(t *testing.T) {
	err := user.NewService(&fakeStore{}).ChangeOwnPassword(context.Background(), uuid.Must(uuid.NewV7()), "correct horse")

	if !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestChangeOwnPasswordToTheCurrentOneIsAllowed(t *testing.T) {
	me := newUser(user.RoleMember)
	hash, err := password.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	me.PasswordHash = hash
	store := &fakeStore{users: []user.User{me}}

	if err := user.NewService(store).ChangeOwnPassword(context.Background(), me.ID, "correct horse"); err != nil {
		t.Fatalf("change: %v", err)
	}
	if len(store.updated) != 1 {
		t.Errorf("updated %d times, want 1", len(store.updated))
	}
}
