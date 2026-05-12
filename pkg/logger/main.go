// Package logger -
package logger

import (
	"log/slog"
	"os"
)

func New() *slog.Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		// TODO: Set log level from env
		Level:     slog.LevelDebug,
		AddSource: true,
	})
	logger := slog.New(handler)
	// TODO: Adding name from env
	return logger
}

func InitLogging() {
	slog.SetDefault(New())
}

// slog.SetDefaukt
