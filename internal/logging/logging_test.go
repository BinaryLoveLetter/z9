package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestOptionsFromEnv(t *testing.T) {
	t.Setenv(envLogFormat, "json")
	t.Setenv(envLogLevel, "debug")

	opts := OptionsFromEnv(false)
	if opts.Format != "json" {
		t.Fatalf("format = %q", opts.Format)
	}
	if opts.Level != slog.LevelDebug {
		t.Fatalf("level = %v", opts.Level)
	}
}

func TestOptionsFromEnvDefaultsToDebugFlag(t *testing.T) {
	opts := OptionsFromEnv(true)
	if opts.Format != "text" {
		t.Fatalf("format = %q", opts.Format)
	}
	if opts.Level != slog.LevelDebug {
		t.Fatalf("level = %v", opts.Level)
	}
}

func TestNewLoggerJSON(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, Options{Format: "json", Level: slog.LevelDebug})
	logger.Info("hello", "trace_id", "trace-test")
	out := buf.String()
	if !strings.Contains(out, `"msg":"hello"`) || !strings.Contains(out, `"trace_id":"trace-test"`) {
		t.Fatalf("unexpected json log: %s", out)
	}
}
