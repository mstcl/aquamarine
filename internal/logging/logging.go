// Package logging handles creating the app logger
package logging

import (
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
)

func New(level string) *slog.Logger {
	lvl := new(slog.LevelVar)

	switch level {
	case "DEBUG":
		lvl.Set(slog.LevelDebug)
	case "INFO":
		lvl.Set(slog.LevelInfo)
	case "WARN":
		lvl.Set(slog.LevelWarn)
	case "ERROR":
		lvl.Set(slog.LevelError)
	default:
		lvl.Set(slog.LevelInfo)
	}

	logger := slog.New(tint.NewHandler(os.Stdout, &tint.Options{
		TimeFormat: "15:04",
		Level:      lvl,
	}))

	return logger
}
