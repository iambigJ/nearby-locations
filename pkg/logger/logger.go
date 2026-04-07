package logger

import (
	"log/slog"
	"os"
	"strings"

	"github.com/lmittmann/tint"
)

// New returns a *slog.Logger whose handler is chosen based on APP_ENV.
// When APP_ENV == "production" a JSONHandler is used; any other value
// (including "development" or empty) uses a colorized Tint handler.
func New() *slog.Logger {
	env := os.Getenv("APP_ENV")
	level := resolveLevel(os.Getenv("LOG_LEVEL"))

	var handler slog.Handler

	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: level,
		})
	} else {
		handler =
			tint.NewHandler(os.Stdout, &tint.Options{
				Level:      slog.LevelDebug,
				TimeFormat: "2006-01-02 15:04:05",
				NoColor:    false,
			})

	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
	logger.Info("order created")
	return logger
}

// resolveLevel maps a string like "debug", "warn", "error" to the
// corresponding slog.Level. Defaults to slog.LevelInfo.
func resolveLevel(level string) slog.Level {
	// Optimized using strings.ToLower to handle any case variations
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
