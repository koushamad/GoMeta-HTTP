// Package logger provides structured logging capabilities for GoMeta.
//
// This package defines the Logger interface and provides an implementation
// using Go's standard log/slog package. It supports multiple output formats
// (text, JSON), configurable log levels, and contextual logging.
//
// Example usage:
//
//	config := logger.Config{
//	    Level:  "info",
//	    Format: "json",
//	    Output: "stdout",
//	}
//	log := logger.New(config)
//	log.Info("application started", "version", "1.0.0")
package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

// Logger defines the interface for structured logging in GoMeta.
// All logging throughout the framework uses this interface, allowing
// for easy testing and alternative implementations.
//
// The interface follows slog's structured logging pattern where
// key-value pairs provide context for each log message.
type Logger interface {
	// Debug logs a debug-level message with optional key-value pairs
	Debug(msg string, keysAndValues ...any)

	// Info logs an info-level message with optional key-value pairs
	Info(msg string, keysAndValues ...any)

	// Warn logs a warning-level message with optional key-value pairs
	Warn(msg string, keysAndValues ...any)

	// Error logs an error-level message with optional key-value pairs
	Error(msg string, keysAndValues ...any)

	// With returns a new Logger with additional contextual key-value pairs
	// that will be included in all subsequent log messages
	With(keysAndValues ...any) Logger

	// WithGroup returns a new Logger that groups all key-value pairs
	// under the specified group name
	WithGroup(name string) Logger
}

// Config holds configuration for creating a Logger.
type Config struct {
	// Level specifies the minimum log level (debug, info, warn, error)
	Level string

	// Format specifies the output format (text, json)
	Format string

	// Output specifies the output destination (stdout, stderr, or file path)
	Output string
}

// Level represents log severity levels
type Level int

const (
	// LevelDebug is for detailed debugging information
	LevelDebug Level = iota - 4
	// LevelInfo is for general informational messages
	LevelInfo
	// LevelWarn is for warning messages
	LevelWarn
	// LevelError is for error messages
	LevelError
)

// parseLevel converts a string log level to slog.Level
func parseLevel(level string) slog.Level {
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
		return slog.LevelInfo
	}
}

// selectOutput returns the io.Writer for the specified output destination
func selectOutput(output string) io.Writer {
	switch output {
	case "stderr":
		return io.Writer(stdErr)
	case "stdout", "":
		return io.Writer(stdOut)
	default:
		// Treat as a file path
		file, err := openLogFile(output)
		if err != nil {
			// Fall back to stdout if file cannot be opened
			return io.Writer(stdOut)
		}
		return file
	}
}

// openLogFile opens a log file for writing, creating parent directories if needed
func openLogFile(path string) (*os.File, error) {
	// Create parent directories if they don't exist
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}
	}

	// Open file in append mode, create if it doesn't exist
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	return file, nil
}

// Note: stdOut and stdErr are defined in adapter.go for dependency injection
