// Package logger initializes the application's structured logger.
//
// Conventions:
//   - messages are lowercase, without trailing punctuation
//   - attribute keys are snake_case
//   - errors are always logged as slog.Error("...", "error", err)
package logger

import (
	"log/slog"
	"os"
)

func New(level slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})
	return slog.New(handler)
}
