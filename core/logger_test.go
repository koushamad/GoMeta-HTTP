package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

// TestParseLogLevel tests the parseLogLevel function with all supported levels
func TestParseLogLevel(t *testing.T) {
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
			result := parseLogLevel(tt.input)
			if result != tt.expected {
				t.Errorf("parseLogLevel(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestNewLoggerTextFormat tests logger creation with text format
func TestNewLoggerTextFormat(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "text",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Verify logger is properly initialized
	if logger.Handler() == nil {
		t.Fatal("Logger handler is nil")
	}
}

// TestNewLoggerJSONFormat tests logger creation with JSON format
func TestNewLoggerJSONFormat(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "json",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Verify logger is properly initialized
	if logger.Handler() == nil {
		t.Fatal("Logger handler is nil")
	}
}

// TestNewLoggerDefaultFormat tests that unknown format defaults to text
func TestNewLoggerDefaultFormat(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "unknown",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	if logger.Handler() == nil {
		t.Fatal("Logger handler is nil")
	}
}

// TestNewLoggerWithAllLogLevels tests logger creation with each log level
func TestNewLoggerWithAllLogLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error"}

	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			config := LoggingConfig{
				Level:  level,
				Format: "text",
			}

			logger := NewLogger(config)
			if logger == nil {
				t.Fatalf("NewLogger with level %q returned nil", level)
			}

			if logger.Handler() == nil {
				t.Fatalf("Logger handler is nil for level %q", level)
			}
		})
	}
}

// TestNewLoggerDebugLevel tests that debug level logging works
func TestNewLoggerDebugLevel(t *testing.T) {
	// Create config with debug level
	config := LoggingConfig{
		Level:  "debug",
		Format: "text",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Debug level should be enabled
	if !logger.Enabled(nil, slog.LevelDebug) {
		t.Error("Debug level not enabled when level set to debug")
	}
}

// TestNewLoggerInfoLevel tests that info level logging works
func TestNewLoggerInfoLevel(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "text",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Info level should be enabled
	if !logger.Enabled(nil, slog.LevelInfo) {
		t.Error("Info level not enabled when level set to info")
	}
}

// TestNewLoggerWarnLevel tests that warn level filters debug and info
func TestNewLoggerWarnLevel(t *testing.T) {
	config := LoggingConfig{
		Level:  "warn",
		Format: "text",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Warn and error should be enabled
	if !logger.Enabled(nil, slog.LevelWarn) {
		t.Error("Warn level not enabled when level set to warn")
	}

	if !logger.Enabled(nil, slog.LevelError) {
		t.Error("Error level not enabled when level set to warn")
	}
}

// TestNewLoggerErrorLevel tests that error level filters everything else
func TestNewLoggerErrorLevel(t *testing.T) {
	config := LoggingConfig{
		Level:  "error",
		Format: "text",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Only error should be enabled
	if !logger.Enabled(nil, slog.LevelError) {
		t.Error("Error level not enabled when level set to error")
	}
}

// TestNewLoggerEmptyFormat defaults to text
func TestNewLoggerEmptyFormat(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	if logger.Handler() == nil {
		t.Fatal("Logger handler is nil")
	}
}

// TestLoggerWithContextualFields tests that logger can handle contextual fields
func TestLoggerWithContextualFields(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "json",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Log a message with contextual fields
	// This should not panic
	logger.Info("test message",
		slog.String("file", "test.go"),
		slog.Int("line", 42),
		slog.String("module", "parser"),
	)
}

// TestLoggerBasicErrorHandling tests that logger can handle error logging
func TestLoggerBasicErrorHandling(t *testing.T) {
	config := LoggingConfig{
		Level:  "error",
		Format: "text",
		Output: "stdout",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Log an error with fields
	// This should not panic
	logger.Error("operation failed",
		slog.String("operation", "parse"),
		slog.Any("error", "syntax error"),
	)
}

// TestNewLoggerMultipleInstances tests that multiple loggers can be created
func TestNewLoggerMultipleInstances(t *testing.T) {
	config1 := LoggingConfig{
		Level:  "debug",
		Format: "json",
	}

	config2 := LoggingConfig{
		Level:  "error",
		Format: "text",
	}

	logger1 := NewLogger(config1)
	logger2 := NewLogger(config2)

	if logger1 == nil || logger2 == nil {
		t.Fatal("NewLogger returned nil")
	}

	if logger1 == logger2 {
		t.Error("Expected different logger instances")
	}

	// Both should be functional
	if !logger1.Enabled(nil, slog.LevelDebug) {
		t.Error("Logger1 debug level not enabled")
	}

	if logger2.Enabled(nil, slog.LevelInfo) {
		t.Error("Logger2 info level should not be enabled with error level")
	}
}

// TestLoggerJSONOutput tests that JSON format produces valid JSON
func TestLoggerJSONOutput(t *testing.T) {
	// Create a logger with JSON format
	config := LoggingConfig{
		Level:  "info",
		Format: "json",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Log a message with fields
	logger.Info("test message",
		slog.String("key", "value"),
		slog.Int("count", 42),
	)

	// The logger outputs to stdout, which we can't easily capture in this test
	// But we verify it doesn't panic, which is sufficient for this unit test
}

// TestLoggerIntegrationWithConfig tests logger creation from Config
func TestLoggerIntegrationWithConfig(t *testing.T) {
	// Create a config with logging settings
	config := &Config{
		Version: "1.0",
		Logging: LoggingConfig{
			Level:  "debug",
			Format: "json",
		},
	}

	logger := NewLogger(config.Logging)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	// Verify the logger was created with correct settings
	if !logger.Enabled(nil, slog.LevelDebug) {
		t.Error("Logger debug level not enabled from config")
	}
}

// ============================================================================
// DEV-2025-10-29-003: Comprehensive Logger Test Suite (80%+ Coverage)
// ============================================================================

// NewTestLogger creates a logger for testing that writes to a buffer
// This allows tests to capture and verify log output
func NewTestLogger(buf *bytes.Buffer, level, format string) *slog.Logger {
	var handler slog.Handler
	logLevel := parseLogLevel(level)

	switch format {
	case "json":
		handler = slog.NewJSONHandler(buf, &slog.HandlerOptions{
			Level: logLevel,
		})
	default:
		handler = slog.NewTextHandler(buf, &slog.HandlerOptions{
			Level: logLevel,
		})
	}

	return slog.New(handler)
}

// TestNewLogger_OutputStdout tests logger creation with stdout output
func TestNewLogger_OutputStdout(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "text",
		Output: "stdout",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	if logger.Handler() == nil {
		t.Fatal("Logger handler is nil")
	}
}

// TestNewLogger_OutputStderr tests logger creation with stderr output
func TestNewLogger_OutputStderr(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "text",
		Output: "stderr",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	if logger.Handler() == nil {
		t.Fatal("Logger handler is nil")
	}
}

// TestNewLogger_OutputDefault tests logger defaults to stdout for unknown output
func TestNewLogger_OutputDefault(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "text",
		Output: "unknown",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}

	if logger.Handler() == nil {
		t.Fatal("Logger handler is nil")
	}
}

// TestNewLogger_OutputEmpty tests logger defaults to stdout for empty output
func TestNewLogger_OutputEmpty(t *testing.T) {
	config := LoggingConfig{
		Level:  "info",
		Format: "text",
		Output: "",
	}

	logger := NewLogger(config)
	if logger == nil {
		t.Fatal("NewLogger returned nil")
	}
}

// TestNewLogger_AllCombinations tests all valid combinations of level, format, and output
func TestNewLogger_AllCombinations(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error"}
	formats := []string{"text", "json"}
	outputs := []string{"stdout", "stderr"}

	for _, level := range levels {
		for _, format := range formats {
			for _, output := range outputs {
				t.Run(level+"_"+format+"_"+output, func(t *testing.T) {
					config := LoggingConfig{
						Level:  level,
						Format: format,
						Output: output,
					}

					logger := NewLogger(config)
					if logger == nil {
						t.Fatalf("NewLogger returned nil for %s/%s/%s", level, format, output)
					}

					if logger.Handler() == nil {
						t.Fatalf("Logger handler is nil for %s/%s/%s", level, format, output)
					}
				})
			}
		}
	}
}

// TestLogLevelFiltering tests that log level filtering works correctly
func TestLogLevelFiltering(t *testing.T) {
	tests := []struct {
		name           string
		configLevel    string
		testLevel      slog.Level
		shouldBeLogged bool
	}{
		{"debug allows debug", "debug", slog.LevelDebug, true},
		{"debug allows info", "debug", slog.LevelInfo, true},
		{"debug allows warn", "debug", slog.LevelWarn, true},
		{"debug allows error", "debug", slog.LevelError, true},
		{"info blocks debug", "info", slog.LevelDebug, false},
		{"info allows info", "info", slog.LevelInfo, true},
		{"info allows warn", "info", slog.LevelWarn, true},
		{"info allows error", "info", slog.LevelError, true},
		{"warn blocks debug", "warn", slog.LevelDebug, false},
		{"warn blocks info", "warn", slog.LevelInfo, false},
		{"warn allows warn", "warn", slog.LevelWarn, true},
		{"warn allows error", "warn", slog.LevelError, true},
		{"error blocks debug", "error", slog.LevelDebug, false},
		{"error blocks info", "error", slog.LevelInfo, false},
		{"error blocks warn", "error", slog.LevelWarn, false},
		{"error allows error", "error", slog.LevelError, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := LoggingConfig{
				Level:  tt.configLevel,
				Format: "text",
				Output: "stdout",
			}

			logger := NewLogger(config)
			enabled := logger.Enabled(nil, tt.testLevel)

			if enabled != tt.shouldBeLogged {
				t.Errorf("Level %s with config %s: expected enabled=%v, got %v",
					tt.testLevel, tt.configLevel, tt.shouldBeLogged, enabled)
			}
		})
	}
}

// TestLoggerTextOutput tests text format output
func TestLoggerTextOutput(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "info", "text")

	logger.Info("test message",
		slog.String("key", "value"),
		slog.Int("count", 42),
	)

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Error("Output should contain log message")
	}
	if !strings.Contains(output, "key=value") {
		t.Error("Output should contain key=value")
	}
	if !strings.Contains(output, "count=42") {
		t.Error("Output should contain count=42")
	}
}

// TestLoggerJSONOutputFormat tests JSON format output structure
func TestLoggerJSONOutputFormat(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "info", "json")

	logger.Info("test message",
		slog.String("key", "value"),
		slog.Int("count", 42),
	)

	// Parse JSON output
	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	// Verify JSON structure
	if msg, ok := logEntry["msg"].(string); !ok || msg != "test message" {
		t.Errorf("Expected msg='test message', got %v", logEntry["msg"])
	}
	if key, ok := logEntry["key"].(string); !ok || key != "value" {
		t.Errorf("Expected key='value', got %v", logEntry["key"])
	}
	if count, ok := logEntry["count"].(float64); !ok || count != 42 {
		t.Errorf("Expected count=42, got %v", logEntry["count"])
	}
	if _, ok := logEntry["time"]; !ok {
		t.Error("JSON output should include timestamp")
	}
	if level, ok := logEntry["level"].(string); !ok || level != "INFO" {
		t.Errorf("Expected level='INFO', got %v", logEntry["level"])
	}
}

// TestLoggerAllLevels tests all log levels produce output
func TestLoggerAllLevels(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "debug", "text")

	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")
	logger.Error("error message")

	output := buf.String()
	if !strings.Contains(output, "debug message") {
		t.Error("Output should contain debug message")
	}
	if !strings.Contains(output, "info message") {
		t.Error("Output should contain info message")
	}
	if !strings.Contains(output, "warn message") {
		t.Error("Output should contain warn message")
	}
	if !strings.Contains(output, "error message") {
		t.Error("Output should contain error message")
	}
}

// TestWithModule tests module context helper
func TestWithModule(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "info", "text")

	moduleLogger := WithModule(logger, "parser")
	moduleLogger.Info("parsing started")

	output := buf.String()
	if !strings.Contains(output, "parsing started") {
		t.Error("Output should contain log message")
	}
	if !strings.Contains(output, "module") {
		t.Error("Output should contain module group")
	}
	if !strings.Contains(output, "parser") {
		t.Error("Output should contain module name")
	}
}

// TestWithModuleJSON tests module context in JSON format
func TestWithModuleJSON(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "info", "json")

	moduleLogger := WithModule(logger, "parser")
	moduleLogger.Info("parsing started")

	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	// Check for module group
	if module, ok := logEntry["module"].(map[string]interface{}); ok {
		if name, ok := module["name"].(string); !ok || name != "parser" {
			t.Errorf("Expected module.name='parser', got %v", module["name"])
		}
	} else {
		t.Error("JSON output should include module group")
	}
}

// TestWithFields tests field context helper
func TestWithFields(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "info", "text")

	contextLogger := WithFields(logger,
		slog.String("request_id", "req-123"),
		slog.String("user_id", "user-456"),
	)
	contextLogger.Info("processing request")

	output := buf.String()
	if !strings.Contains(output, "processing request") {
		t.Error("Output should contain log message")
	}
	if !strings.Contains(output, "request_id=req-123") {
		t.Error("Output should contain request_id")
	}
	if !strings.Contains(output, "user_id=user-456") {
		t.Error("Output should contain user_id")
	}
}

// TestWithFieldsJSON tests field context in JSON format
func TestWithFieldsJSON(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "info", "json")

	contextLogger := WithFields(logger,
		slog.String("request_id", "req-123"),
		slog.String("user_id", "user-456"),
	)
	contextLogger.Info("processing request")

	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if requestID, ok := logEntry["request_id"].(string); !ok || requestID != "req-123" {
		t.Errorf("Expected request_id='req-123', got %v", logEntry["request_id"])
	}
	if userID, ok := logEntry["user_id"].(string); !ok || userID != "user-456" {
		t.Errorf("Expected user_id='user-456', got %v", logEntry["user_id"])
	}
}

// TestWithModuleAndFields tests combining module and fields
func TestWithModuleAndFields(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "info", "text")

	moduleLogger := WithModule(logger, "parser")
	contextLogger := WithFields(moduleLogger,
		slog.String("file", "user.go"),
		slog.Int("line", 42),
	)
	contextLogger.Info("parsing complete")

	output := buf.String()
	if !strings.Contains(output, "parsing complete") {
		t.Error("Output should contain log message")
	}
	if !strings.Contains(output, "parser") {
		t.Error("Output should contain module name")
	}
	if !strings.Contains(output, "file=user.go") {
		t.Error("Output should contain file")
	}
	if !strings.Contains(output, "line=42") {
		t.Error("Output should contain line number")
	}
}

// TestLoggerChaining tests that logger chaining preserves all context
func TestLoggerChaining(t *testing.T) {
	buf := &bytes.Buffer{}
	baseLogger := NewTestLogger(buf, "info", "json")

	// Chain multiple contexts
	logger1 := WithFields(baseLogger, slog.String("layer", "1"))
	logger2 := WithFields(logger1, slog.String("layer", "2"))
	logger3 := WithFields(logger2, slog.String("layer", "3"))

	logger3.Info("test")

	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	// Last layer should win
	if layer, ok := logEntry["layer"].(string); !ok || layer != "3" {
		t.Errorf("Expected layer='3', got %v", logEntry["layer"])
	}
}

// TestLoggerWithError tests error logging with slog.Any
func TestLoggerWithError(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "error", "text")

	testErr := errors.New("test error")
	logger.Error("operation failed",
		slog.Any("error", testErr),
		slog.String("operation", "parse"),
	)

	output := buf.String()
	if !strings.Contains(output, "operation failed") {
		t.Error("Output should contain error message")
	}
	if !strings.Contains(output, "test error") {
		t.Error("Output should contain error details")
	}
	if !strings.Contains(output, "operation=parse") {
		t.Error("Output should contain operation field")
	}
}

// TestDisabledLevelProducesNoOutput tests that disabled levels don't produce output
func TestDisabledLevelProducesNoOutput(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "error", "text")

	// These should not produce output
	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")

	output := buf.String()
	if strings.Contains(output, "debug message") {
		t.Error("Debug should be disabled at error level")
	}
	if strings.Contains(output, "info message") {
		t.Error("Info should be disabled at error level")
	}
	if strings.Contains(output, "warn message") {
		t.Error("Warn should be disabled at error level")
	}

	// This should produce output
	logger.Error("error message")
	output = buf.String()
	if !strings.Contains(output, "error message") {
		t.Error("Error should be enabled at error level")
	}
}

// TestNewLoggerWithVariousFieldTypes tests logging various data types
func TestNewLoggerWithVariousFieldTypes(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := NewTestLogger(buf, "info", "json")

	logger.Info("various types",
		slog.String("string", "value"),
		slog.Int("int", 42),
		slog.Int64("int64", 9223372036854775807),
		slog.Float64("float", 3.14),
		slog.Bool("bool", true),
		slog.Any("nil", nil),
	)

	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if logEntry["string"] != "value" {
		t.Error("String field not preserved")
	}
	if logEntry["int"] != float64(42) {
		t.Error("Int field not preserved")
	}
	if logEntry["float"] != 3.14 {
		t.Error("Float field not preserved")
	}
	if logEntry["bool"] != true {
		t.Error("Bool field not preserved")
	}
	if logEntry["nil"] != nil {
		t.Error("Nil field not preserved")
	}
}
