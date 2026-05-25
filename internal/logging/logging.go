package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/alaric-ai/alaric/internal/vault"
)

const (
	envLogFormat = "ALARIC_LOG_FORMAT"
	envLogLevel  = "ALARIC_LOG_LEVEL"
)

// InitFromEnv configures the process-wide structured logger.
func InitFromEnv(debug bool) {
	slog.SetDefault(NewLogger(os.Stderr, OptionsFromEnv(debug)))
}

type Options struct {
	Format string
	Level  slog.Level
}

func OptionsFromEnv(debug bool) Options {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	if v := strings.TrimSpace(os.Getenv(envLogLevel)); v != "" {
		level = parseLevel(v, level)
	}
	format := strings.ToLower(strings.TrimSpace(os.Getenv(envLogFormat)))
	if format != "json" {
		format = "text"
	}
	return Options{Format: format, Level: level}
}

func NewLogger(w io.Writer, opts Options) *slog.Logger {
	handlerOpts := &slog.HandlerOptions{
		Level:       opts.Level,
		ReplaceAttr: scrubAttr,
	}
	if strings.EqualFold(opts.Format, "json") {
		return slog.New(slog.NewJSONHandler(w, handlerOpts))
	}
	return slog.New(slog.NewTextHandler(w, handlerOpts))
}

func scrubAttr(groups []string, attr slog.Attr) slog.Attr {
	switch attr.Value.Kind() {
	case slog.KindString:
		attr.Value = slog.StringValue(vault.ScrubSecrets(attr.Value.String()))
	case slog.KindAny:
		if err, ok := attr.Value.Any().(error); ok {
			attr.Value = slog.StringValue(vault.ScrubSecrets(err.Error()))
		} else if s, ok := attr.Value.Any().(fmt.Stringer); ok {
			attr.Value = slog.StringValue(vault.ScrubSecrets(s.String()))
		}
	}
	return attr
}

func parseLevel(value string, fallback slog.Level) slog.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return fallback
	}
}
