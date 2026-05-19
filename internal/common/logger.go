package common

import (
	"log/slog"
	"os"
)

// NewLogger creates a new structured logger with JSON output to stdout
func NewLogger(debug bool) *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})

	return slog.New(handler.WithAttrs([]slog.Attr{
		slog.String(FieldSource, SourceGoSidecar),
	}))
}
