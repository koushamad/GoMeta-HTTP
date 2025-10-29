package core

import (
	"io"
	"log/slog"
	"os"
)

// NewLogger creates an slog.Logger with the specified configuration
// Supports text and JSON output formats with configurable log levels and output streams
func NewLogger(config LoggingConfig) *slog.Logger {
	var handler slog.Handler

	// Parse log level from configuration
	logLevel := parseLogLevel(config.Level)

	// Select output stream based on configuration
	var output io.Writer
	switch config.Output {
	case "stderr":
		output = os.Stderr
	case "stdout", "":
		// Default to stdout
		output = os.Stdout
	default:
		// Unknown output defaults to stdout
		output = os.Stdout
	}

	// Create handler based on format configuration
	switch config.Format {
	case "json":
		handler = slog.NewJSONHandler(output, &slog.HandlerOptions{
			Level: logLevel,
		})
	case "text", "":
		// Default to text format
		handler = slog.NewTextHandler(output, &slog.HandlerOptions{
			Level: logLevel,
		})
	default:
		// Unknown format defaults to text
		handler = slog.NewTextHandler(output, &slog.HandlerOptions{
			Level: logLevel,
		})
	}

	return slog.New(handler)
}

// parseLogLevel converts a string log level to slog.Level
// Supports: debug, info, warn, error
// Defaults to info for unrecognized values
func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		// Default to info level
		return slog.LevelInfo
	}
}

// WithModule creates a logger with module context
// Uses slog.WithGroup to group module-related fields together
// This ensures consistent logging across all modules in the framework
//
// Example:
//
//	moduleLogger := WithModule(logger, "parser")
//	moduleLogger.Info("parsing file", slog.String("file", "user.go"))
//	// Output: ... module.name=parser file=user.go
func WithModule(logger *slog.Logger, moduleName string) *slog.Logger {
	return logger.WithGroup("module").With(slog.String("name", moduleName))
}

// WithFields adds contextual fields to a logger
// Returns a new logger with the specified fields attached to all subsequent log messages
// This is useful for adding request IDs, user IDs, or other contextual information
//
// Example:
//
//	contextLogger := WithFields(logger,
//	    slog.String("request_id", "abc123"),
//	    slog.String("user_id", "user456"),
//	)
//	contextLogger.Info("processing request")
//	// Output: ... request_id=abc123 user_id=user456
func WithFields(logger *slog.Logger, fields ...any) *slog.Logger {
	return logger.With(fields...)
}
