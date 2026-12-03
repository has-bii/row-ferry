package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

var validKey = base64.StdEncoding.EncodeToString(make([]byte, 32))

func env(over map[string]string) func(string) string {
	m := map[string]string{"DATABASE_URL": "postgres://x", "ENCRYPTION_KEY": validKey}
	for k, v := range over {
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

func TestDefaults(t *testing.T) {
	c, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Timezone.String() != "Asia/Jakarta" {
		t.Errorf("timezone = %s, want Asia/Jakarta", c.Timezone)
	}
	if c.ListenAddr != "127.0.0.1:8080" {
		t.Errorf("listen = %s, want 127.0.0.1:8080", c.ListenAddr)
	}
	if len(c.EncryptionKey) != 32 {
		t.Errorf("key len = %d, want 32", len(c.EncryptionKey))
	}
}

func TestFailsFast(t *testing.T) {
	cases := map[string]map[string]string{
		"DATABASE_URL":           {"DATABASE_URL": ""},
		"TIMEZONE":               {"TIMEZONE": "Mars/Base"},
		"ENCRYPTION_KEY":         {"ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(make([]byte, 16))},
		"LOG_LEVEL":              {"LOG_LEVEL": "loud"},
		"ENCRYPTION_KEY missing": {"ENCRYPTION_KEY": ""},
		"SEED_USER_PASSWORD":     {"SEED_USER_EMAIL": "a@b.c"},
		"SEED_USER_EMAIL":        {"SEED_USER_PASSWORD": "secret"},
	}
	for name, over := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Load(env(over))
			want := strings.Fields(name)[0]
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("err = %v, want error mentioning %s", err, want)
			}
		})
	}
}
