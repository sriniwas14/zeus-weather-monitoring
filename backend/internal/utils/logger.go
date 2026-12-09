package utils

import (
	"log/slog"
	"os"
)

// NewLogger creates a structured JSON/text logger for the application.
func NewLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}
