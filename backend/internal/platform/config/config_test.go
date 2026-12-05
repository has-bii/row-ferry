package config_test

import (
	"strings"
	"testing"

	"github.com/has-bii/row-ferry/backend/internal/platform/config"
)

func env(overrides map[string]string) func(string) string {
	vars := map[string]string{
		"DATABASE_URL":    "postgres://localhost/rowferry",
		"ENCRYPTION_KEY":  "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"FRONTEND_ORIGIN": "http://localhost:5173",
	}
	for k, v := range overrides {
		vars[k] = v
	}
	return func(k string) string { return vars[k] }
}

func TestSessionCookieNameDefaults(t *testing.T) {
	c, err := config.Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.SessionCookieName != "rowferry_session" {
		t.Fatalf("SessionCookieName = %q, want rowferry_session", c.SessionCookieName)
	}
}

func TestSessionCookieNameFromEnv(t *testing.T) {
	c, err := config.Load(env(map[string]string{"SESSION_COOKIE_NAME": "__Host-rf"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.SessionCookieName != "__Host-rf" {
		t.Fatalf("SessionCookieName = %q, want __Host-rf", c.SessionCookieName)
	}
}

func TestSessionCookieNameRejectsInvalid(t *testing.T) {
	for _, name := range []string{"has space", "semi;colon", "a=b", "quote\""} {
		_, err := config.Load(env(map[string]string{"SESSION_COOKIE_NAME": name}))
		if err == nil || !strings.Contains(err.Error(), "SESSION_COOKIE_NAME") {
			t.Errorf("Load(%q) err = %v, want SESSION_COOKIE_NAME error", name, err)
		}
	}
}
