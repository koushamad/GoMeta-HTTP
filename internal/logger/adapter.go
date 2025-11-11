package logger

import (
	"io"
	"log/slog"
	"os"
)

// Variables for output streams - can be overridden in tests
var (
	stdOut io.Writer = os.Stdout
	stdErr io.Writer = os.Stderr
)

// SlogAdapter implements the Logger interface using Go's standard log/slog package.
// It provides structured logging with support for different output formats and levels.
type SlogAdapter struct {
	logger *slog.Logger
}

// New creates a new Logger using the provided configuration.
// It returns a Logger implementation backed by slog.
//
// The logger supports:
//   - Levels: debug, info, warn, error
//   - Formats: text, json
//   - Outputs: stdout, stderr
//
// Example:
//
//	config := logger.Config{
//	    Level:  "info",
//	    Format: "json",
//	    Output: "stdout",
//	}
//	log := logger.New(config)
func New(config Config) Logger {
	level := parseLevel(config.Level)
	output := selectOutput(config.Output)
	handler := createHandler(config.Format, output, level)

	return &SlogAdapter{
		logger: slog.New(handler),
	}
}

// createHandler creates an slog.Handler based on the format
func createHandler(format string, output io.Writer, level slog.Level) slog.Handler {
	opts := &slog.HandlerOptions{
		Level: level,
	}

	switch format {
	case "json":
		return slog.NewJSONHandler(output, opts)
	case "text", "":
		// Use colored handler if output is a terminal (stdout/stderr)
		if isTerminal(output) {
			return NewColoredHandler(output, opts)
		}
		return slog.NewTextHandler(output, opts)
	default:
		return slog.NewTextHandler(output, opts)
	}
}

// Debug logs a debug-level message
func (a *SlogAdapter) Debug(msg string, keysAndValues ...any) {
	a.logger.Debug(msg, keysAndValues...)
}

// Info logs an info-level message
func (a *SlogAdapter) Info(msg string, keysAndValues ...any) {
	a.logger.Info(msg, keysAndValues...)
}

// Warn logs a warning-level message
func (a *SlogAdapter) Warn(msg string, keysAndValues ...any) {
	a.logger.Warn(msg, keysAndValues...)
}

// Error logs an error-level message
func (a *SlogAdapter) Error(msg string, keysAndValues ...any) {
	a.logger.Error(msg, keysAndValues...)
}

// With returns a new Logger with additional contextual key-value pairs
func (a *SlogAdapter) With(keysAndValues ...any) Logger {
	return &SlogAdapter{
		logger: a.logger.With(keysAndValues...),
	}
}

// WithGroup returns a new Logger that groups all key-value pairs under the specified name
func (a *SlogAdapter) WithGroup(name string) Logger {
	return &SlogAdapter{
		logger: a.logger.WithGroup(name),
	}
}

// Slog returns the underlying *slog.Logger.
// This method is provided for backward compatibility with code that expects *slog.Logger.
//
// Example:
//
//	adapter := logger.New(config).(*logger.SlogAdapter)
//	slogLogger := adapter.Slog()
func (a *SlogAdapter) Slog() *slog.Logger {
	return a.logger
}

// WithModule creates a logger with module context.
// This is a convenience function that groups module-related fields together.
//
// Example:
//
//	moduleLogger := logger.WithModule(log, "parser")
//	moduleLogger.Info("parsing file", "file", "user.go")
//	// Output: ... module.name=parser file=user.go
func WithModule(log Logger, moduleName string) Logger {
	return log.WithGroup("module").With("name", moduleName)
}

// WithFields adds contextual fields to a logger.
// This is an alias for the With method, provided for convenience.
//
// Example:
//
//	contextLogger := logger.WithFields(log,
//	    "request_id", "abc123",
//	    "user_id", "user456",
//	)
//	contextLogger.Info("processing request")
//	// Output: ... request_id=abc123 user_id=user456
func WithFields(log Logger, fields ...any) Logger {
	return log.With(fields...)
}
