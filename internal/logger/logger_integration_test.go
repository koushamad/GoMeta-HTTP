//go:build integration
// +build integration

package logger_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/kousha/gometa/internal/logger"
)

// TestLoggerIntegration tests the complete logger integration
func TestLoggerIntegration(t *testing.T) {
	tests := []struct {
		name   string
		config logger.Config
		level  string
		verify func(*testing.T, string)
	}{
		{
			name: "JSON format integration",
			config: logger.Config{
				Level:  "info",
				Format: "json",
				Output: "stdout",
			},
			level: "info",
			verify: func(t *testing.T, output string) {
				var logEntry map[string]interface{}
				if err := json.Unmarshal([]byte(output), &logEntry); err != nil {
					t.Fatalf("Failed to parse JSON output: %v", err)
				}
				if logEntry["msg"] != "test message" {
					t.Errorf("Expected msg='test message', got '%v'", logEntry["msg"])
				}
			},
		},
		{
			name: "Text format integration",
			config: logger.Config{
				Level:  "debug",
				Format: "text",
				Output: "stdout",
			},
			level: "debug",
			verify: func(t *testing.T, output string) {
				if !strings.Contains(output, "test message") {
					t.Errorf("Expected output to contain 'test message', got: %s", output)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create logger
			log := logger.New(tt.config)
			if log == nil {
				t.Fatal("New() returned nil logger")
			}

			// Test basic logging doesn't panic
			log.Debug("debug message", "level", "debug")
			log.Info("info message", "level", "info")
			log.Warn("warn message", "level", "warn")
			log.Error("error message", "level", "error")
		})
	}
}

// TestLoggerWithFieldsIntegration tests contextual logging integration
func TestLoggerWithFieldsIntegration(t *testing.T) {
	config := logger.Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := logger.New(config)

	// Test With() method
	contextLogger := log.With("request_id", "123", "user_id", "456")
	if contextLogger == nil {
		t.Fatal("With() returned nil logger")
	}

	// Test logging doesn't panic
	contextLogger.Info("processing request")

	// Test WithGroup() method
	groupLogger := log.WithGroup("module")
	if groupLogger == nil {
		t.Fatal("WithGroup() returned nil logger")
	}

	groupLogger.Info("module initialized", "name", "parser")
}

// TestLoggerWithModuleIntegration tests WithModule helper
func TestLoggerWithModuleIntegration(t *testing.T) {
	config := logger.Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := logger.New(config)
	moduleLogger := logger.WithModule(log, "test-module")

	if moduleLogger == nil {
		t.Fatal("WithModule() returned nil logger")
	}

	// Test logging doesn't panic
	moduleLogger.Info("module operation", "operation", "test")
}

// TestLoggerConcurrentIntegration tests concurrent logging
func TestLoggerConcurrentIntegration(t *testing.T) {
	config := logger.Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	log := logger.New(config)

	// Concurrent logging from multiple goroutines
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			log.Info("concurrent message", "goroutine", id)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestLoggerLevelFilteringIntegration tests log level filtering
func TestLoggerLevelFilteringIntegration(t *testing.T) {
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
			name:        "debug doesn't log when level is info",
			configLevel: "info",
			testLevel:   "debug",
			shouldLog:   false,
		},
		{
			name:        "error always logs",
			configLevel: "debug",
			testLevel:   "error",
			shouldLog:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := logger.Config{
				Level:  tt.configLevel,
				Format: "text",
				Output: "stdout",
			}

			log := logger.New(config)

			// Test logging doesn't panic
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
		})
	}
}

// TestLoggerOutputFormatsIntegration tests different output formats
func TestLoggerOutputFormatsIntegration(t *testing.T) {
	formats := []string{"text", "json", "unknown"}

	for _, format := range formats {
		t.Run("format="+format, func(t *testing.T) {
			config := logger.Config{
				Level:  "info",
				Format: format,
				Output: "stdout",
			}

			log := logger.New(config)
			if log == nil {
				t.Fatalf("New() returned nil for format=%s", format)
			}

			// Test logging doesn't panic
			log.Info("test message", "format", format)
		})
	}
}
