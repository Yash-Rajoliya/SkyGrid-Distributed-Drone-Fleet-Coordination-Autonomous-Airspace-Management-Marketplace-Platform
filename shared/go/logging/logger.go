
package logging

import (
	"log/slog"
	"os"
)

func New(level string, jsonOutput bool) *slog.Logger {
	var logLevel slog.Level

	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	if jsonOutput {
		return slog.New(
			slog.NewJSONHandler(os.Stdout, opts),
		)
	}

	return slog.New(
		slog.NewTextHandler(os.Stdout, opts),
	)
}
