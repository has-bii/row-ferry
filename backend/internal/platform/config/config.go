// Package config loads RowFerry's typed configuration from environment variables.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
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
	RateLimitRPS   float64
	RateLimitBurst int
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
	if err := validateFrontendOrigin(c.FrontendOrigin); err != nil {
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

	rps, err := strconv.ParseFloat(orDefault(getenv("RATE_LIMIT_RPS"), "50"), 64)
	if err != nil || rps <= 0 {
		errs = append(errs, errors.New("RATE_LIMIT_RPS must be a positive number"))
	}
	c.RateLimitRPS = rps

	burst, err := strconv.Atoi(orDefault(getenv("RATE_LIMIT_BURST"), "100"))
	if err != nil || burst <= 0 {
		errs = append(errs, errors.New("RATE_LIMIT_BURST must be a positive integer"))
	}
	c.RateLimitBurst = burst
	return c, errors.Join(errs...)
}

func validateFrontendOrigin(origin string) error {
	if origin == "" {
		return errors.New("FRONTEND_ORIGIN is required")
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		origin != u.Scheme+"://"+u.Host {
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
