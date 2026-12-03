// Package config loads RowFerry's typed configuration from environment variables.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"
)

// Config is the validated application configuration.
type Config struct {
	DatabaseURL    string
	Timezone       *time.Location
	EncryptionKey  []byte
	ListenAddr     string
	LogLevel       slog.Level
	Dev            bool
	FrontendOrigin string
}

// Load reads and validates configuration using getenv (typically os.Getenv).
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	c := Config{
		DatabaseURL:    getenv("DATABASE_URL"),
		ListenAddr:     orDefault(getenv("LISTEN_ADDR"), "127.0.0.1:8080"),
		Dev:            getenv("APP_ENV") == "dev",
		FrontendOrigin: getenv("FRONTEND_ORIGIN"),
	}
	if err := validateOrigin(c.FrontendOrigin); err != nil {
		errs = append(errs, err)
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}

	tz := orDefault(getenv("TIMEZONE"), "Asia/Jakarta")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		errs = append(errs, fmt.Errorf("TIMEZONE %q is not a valid IANA zone", tz))
	}
	c.Timezone = loc

	rawKey := getenv("ENCRYPTION_KEY")
	key, err := base64.StdEncoding.DecodeString(rawKey)
	switch {
	case rawKey == "":
		errs = append(errs, errors.New("ENCRYPTION_KEY is required"))
	case err != nil || len(key) != 32:
		errs = append(errs, errors.New("ENCRYPTION_KEY must be base64 decoding to 32 bytes"))
	}
	c.EncryptionKey = key

	if err := c.LogLevel.UnmarshalText([]byte(orDefault(getenv("LOG_LEVEL"), "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	return c, errors.Join(errs...)
}

func validateOrigin(origin string) error {
	if origin == "" {
		return errors.New("FRONTEND_ORIGIN is required")
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return fmt.Errorf("FRONTEND_ORIGIN %q must be a bare origin like https://app.example.com", origin)
	}
	return nil
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
