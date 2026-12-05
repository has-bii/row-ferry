package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

func decode(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("decode %q: %v", buf.String(), err)
	}
	return rec
}

func TestLoggerAddsRequestIDFromContext(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, slog.LevelInfo)

	logger.InfoContext(WithRequestID(context.Background(), "req-123"), "hello")

	if got := decode(t, &buf)["request_id"]; got != "req-123" {
		t.Fatalf("request_id = %v, want req-123", got)
	}
}

func TestLoggerOmitsRequestIDWithoutOne(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, slog.LevelInfo)

	logger.InfoContext(context.Background(), "hello")

	if _, ok := decode(t, &buf)["request_id"]; ok {
		t.Fatal("request_id present without one in context")
	}
}

func TestLoggerKeepsRequestIDOnDerivedLoggers(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf, slog.LevelInfo).With("module", "run")

	logger.InfoContext(WithRequestID(context.Background(), "req-9"), "hello", "k", "v")

	rec := decode(t, &buf)
	if rec["request_id"] != "req-9" {
		t.Fatalf("record = %v, want top-level request_id req-9", rec)
	}
}
