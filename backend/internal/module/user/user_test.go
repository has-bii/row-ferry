package user_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/has-bii/row-ferry/backend/internal/module/user"
)

func TestUserMarshalsToCamelCaseWithoutPasswordHash(t *testing.T) {
	u := user.User{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        "bob@x.com",
		Name:         "Bob",
		Role:         user.RoleMember,
		PasswordHash: "secret-hash",
		CreatedAt:    time.Now(),
	}

	raw, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	want := []string{"id", "email", "name", "role", "createdAt"}
	if len(got) != len(want) {
		t.Fatalf("keys = %v, want exactly %v", got, want)
	}
	for _, k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("missing key %q in %s", k, raw)
		}
	}
}
