package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"
)

// TestNew tests logger creation with various configurations
func TestNew(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{
			name: "text format with debug level",
			config: Config{
				Level:  "debug",
				Format: "text",
				Output: "stdout",
			},
		},
		{
			name: "json format with info level",
			config: Config{
				Level:  "info",
				Format: "json",
				Output: "stdout",
			},
		},
		{
			name: "text format with warn level",
			config: Config{
				Level:  "warn",
				Format: "text",
				Output: "stderr",
			},
		},
		{
			name: "json format with error level",
			config: Config{
				Level:  "error",
				Format: "json",
				Output: "stderr",
			},
		},
		{
			name: "empty format defaults to text",
			config: Config{
				Level:  "info",
				Format: "",
				Output: "stdout",
			},
		},
		{
			name: "unknown format defaults to text",
			config: Config{
				Level:  "info",
				Format: "unknown",
				Output: "stdout",
			},
		},
		{
			name: "empty output defaults to stdout",
			config: Config{
				Level:  "info",
				Format: "json",
				Output: "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := New(tt.config)
			if log == nil {
				t.Fatal("New() returned nil")
			}

			// Test that logger implements the interface
			var _ Logger = log
		})
	}
}

// TestParseLevel tests level parsing
func TestParseLevel(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected slog.Level
	}{
		{
			name:     "debug level",
			input:    "debug",
			expected: slog.LevelDebug,
		},
		{
			name:     "info level",
			input:    "info",
			expected: slog.LevelInfo,
		},
		{
			name:     "warn level",
			input:    "warn",
			expected: slog.LevelWarn,
		},
		{
			name:     "error level",
			input:    "error",
			expected: slog.LevelError,
		},
		{
			name:     "invalid level defaults to info",
			input:    "invalid",
			expected: slog.LevelInfo,
		},
		{
			name:     "empty string defaults to info",
			input:    "",
			expected: slog.LevelInfo,
		},
		{
			name:     "unknown level defaults to info",
			input:    "trace",
			expected: slog.LevelInfo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseLevel(tt.input)
			if result != tt.expected {
				t.Errorf("parseLevel(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestSelectOutput tests output selection
func TestSelectOutput(t *testing.T) {
	// Save original values
	originalStdOut := stdOut
	originalStdErr := stdErr
	defer func() {
		stdOut = originalStdOut
		stdErr = originalStdErr
	}()}

	// Set test values
	testStdOut := &bytes.Buffer{}
	testStdErr := &bytes.Buffer{}
	stdOut = testStdOut
	stdErr = testStdErr

	tests := []struct {
		name     string
		output   string
		expected io.Writer
	}{
		{
			name:     "stdout",
			output:   "stdout",
			expected: testStdOut,
		},
		{
			name:     "stderr",
			output:   "stderr",
			expected: testStdErr,
		},
		{
			name:     "empty defaults to stdout",
			output:   "",
			expected: testStdOut,
		},
		{
			name:     "unknown defaults to stdout",
			output:   "unknown",
			expected: testStdOut,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := selectOutput(tt.output)
			if result != tt.expected {
				t.Errorf("selectOutput(%q) returned unexpected writer", tt.output)
			}
		})
	}
}

// TestCreateHandler tests handler creation
func TestCreateHandler(t *testing.T) {
	buf := &bytes.Buffer{}

	tests := []struct {
		name   string
		format string
		level  slog.Level
	}{
		{
			name:   "text handler",
			format: "text",
			level:  slog.LevelInfo,
		},
		{
			name:   "json handler",
			format: "json",
			level:  slog.LevelDebug,
		},
		{
			name:   "empty format defaults to text",
			format: "",
			level:  slog.LevelWarn,
		},
		{
			name:   "unknown format defaults to text",
			format: "unknown",
			level:  slog.LevelError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := createHandler(tt.format, buf, tt.level)
			if handler == nil {
				t.Fatal("createHandler returned nil")
			}
		})
	}
}

// TestSlogAdapterDebug tests Debug method
func TestSlogAdapterDebug(t *testing.T) {
	config := Config{
		Level:  "debug",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)

	// Should not panic
	log.Debug("debug message", "key", "value")
}

// TestSlogAdapterInfo tests Info method
func TestSlogAdapterInfo(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)

	// Should not panic
	log.Info("info message", "key", "value")
}

// TestSlogAdapterWarn tests Warn method
func TestSlogAdapterWarn(t *testing.T) {
	config := Config{
		Level:  "warn",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)

	// Should not panic
	log.Warn("warn message", "key", "value")
}

// TestSlogAdapterError tests Error method
func TestSlogAdapterError(t *testing.T) {
	config := Config{
		Level:  "error",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)

	// Should not panic
	log.Error("error message", "key", "value")
}

// TestSlogAdapterWith tests With method
func TestSlogAdapterWith(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)
	contextLogger := log.With("request_id", "123", "user_id", "456")

	if contextLogger == nil {
		t.Fatal("With() returned nil")
	}

	// Verify it returns a Logger interface
	var _ Logger = contextLogger

	// Should not panic
	contextLogger.Info("test message")
}

// TestSlogAdapterWithGroup tests WithGroup method
func TestSlogAdapterWithGroup(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)
	groupLogger := log.WithGroup("module")

	if groupLogger == nil {
		t.Fatal("WithGroup() returned nil")
	}

	// Verify it returns a Logger interface
	var _ Logger = groupLogger

	// Should not panic
	groupLogger.Info("test message", "name", "parser")
}

// TestWithModule tests WithModule helper function
func TestWithModule(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)
	moduleLogger := WithModule(log, "test-module")

	if moduleLogger == nil {
		t.Fatal("WithModule() returned nil")
	}

	// Verify it returns a Logger interface
	var _ Logger = moduleLogger

	// Should not panic
	moduleLogger.Info("module operation", "operation", "test")
}

// TestWithFields tests WithFields helper function
func TestWithFields(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)
	contextLogger := WithFields(log, "field1", "value1", "field2", "value2")

	if contextLogger == nil {
		t.Fatal("WithFields() returned nil")
	}

	// Verify it returns a Logger interface
	var _ Logger = contextLogger

	// Should not panic
	contextLogger.Info("test message")
}

// TestLoggerLevelFiltering tests that log levels are filtered correctly
func TestLoggerLevelFiltering(t *testing.T) {
	// Save original values
	originalStdOut := stdOut
	defer func() {
		stdOut = originalStdOut
	}()

	tests := []struct {
		name        string
		configLevel string
		testLevel   string
		shouldLog   bool
	}{
		{
			name:        "debug logs when level is debug",
			configLevel: "debug",
			testLevel:   "debug",
			shouldLog:   true,
		},
		{
			name:        "info logs when level is info",
			configLevel: "info",
			testLevel:   "info",
			shouldLog:   true,
		},
		{
			name:        "warn logs when level is warn",
			configLevel: "warn",
			testLevel:   "warn",
			shouldLog:   true,
		},
		{
			name:        "error logs when level is error",
			configLevel: "error",
			testLevel:   "error",
			shouldLog:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			stdOut = buf

			config := Config{
				Level:  tt.configLevel,
				Format: "text",
				Output: "stdout",
			}

			log := New(config)

			// Log at the test level
			switch tt.testLevel {
			case "debug":
				log.Debug("test message")
			case "info":
				log.Info("test message")
			case "warn":
				log.Warn("test message")
			case "error":
				log.Error("test message")
			}

			// Check if message was logged
			output := buf.String()
			hasOutput := len(output) > 0 && strings.Contains(output, "test message")

			if hasOutput != tt.shouldLog {
				t.Errorf("Expected shouldLog=%v, but hasOutput=%v (output=%q)", tt.shouldLog, hasOutput, output)
			}
		})
	}
}

// TestLoggerMultipleInstances tests that multiple loggers can be created independently
func TestLoggerMultipleInstances(t *testing.T) {
	config1 := Config{
		Level:  "debug",
		Format: "json",
		Output: "stdout",
	}

	config2 := Config{
		Level:  "error",
		Format: "text",
		Output: "stderr",
	}

	logger1 := New(config1)
	logger2 := New(config2)

	if logger1 == nil || logger2 == nil {
		t.Fatal("New() returned nil")
	}

	// They should be different instances
	if logger1 == logger2 {
		t.Error("Expected different logger instances")
	}
}

// TestLoggerContextualFields tests logging with contextual fields
func TestLoggerContextualFields(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)

	// Should not panic
	log.Info("test message",
		"file", "test.go",
		"line", 42,
		"module", "parser",
	)
}

// TestLoggerChainedWith tests chaining With() calls
func TestLoggerChainedWith(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)

	// Chain With() calls
	logger1 := log.With("request_id", "123")
	logger2 := logger1.With("user_id", "456")
	logger3 := logger2.With("session_id", "789")

	if logger3 == nil {
		t.Fatal("Chained With() returned nil")
	}

	// Should not panic
	logger3.Info("test message")
}

// TestLoggerNilFieldValues tests logging with nil field values
func TestLoggerNilFieldValues(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)

	// Should not panic with nil values
	log.Info("test message", "field", nil)
}

// TestLoggerEmptyMessage tests logging with empty message
func TestLoggerEmptyMessage(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := New(config)

	// Should not panic with empty message
	log.Info("")
	log.Debug("")
	log.Warn("")
	log.Error("")
}
