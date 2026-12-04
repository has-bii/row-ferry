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
