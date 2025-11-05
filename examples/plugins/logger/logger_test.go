package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginpkg "github.com/kousha/gometa/modules/plugin"
)

// TestLoggerPlugin_Init tests plugin initialization
func TestLoggerPlugin_Init(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &LoggerPlugin{}
	err := plugin.Init(config)

	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify log file was created
	logPath := filepath.Join(tmpDir, "plugin.log")
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Fatalf("Log file was not created at %s", logPath)
	}

	// Cleanup
	plugin.Shutdown()
}

// TestLoggerPlugin_Execute tests basic logging
func TestLoggerPlugin_Execute(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &LoggerPlugin{}
	if err := plugin.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer plugin.Shutdown()

	// Create log entry
	entry := LogEntry{
		Level:   "info",
		Message: "Test log message",
		Fields: map[string]interface{}{
			"user_id": 123,
			"action":  "test",
		},
	}

	entryJSON, _ := json.Marshal(entry)
	input := &pluginpkg.PluginInput{
		Type: "log",
		Data: entryJSON,
	}

	// Execute
	output, err := plugin.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !output.Success {
		t.Fatalf("Execute returned failure: %v", output.Errors)
	}

	// Verify entry count
	if plugin.entryCount != 1 {
		t.Errorf("Expected entry count 1, got %d", plugin.entryCount)
	}

	// Verify log file contents
	logPath := filepath.Join(tmpDir, "plugin.log")
	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	logContent := string(content)
	if !strings.Contains(logContent, "Test log message") {
		t.Errorf("Log file missing expected message. Content: %s", logContent)
	}

	if !strings.Contains(logContent, "info") {
		t.Errorf("Log file missing log level. Content: %s", logContent)
	}
}

// TestLoggerPlugin_MultipleEntries tests logging multiple entries
func TestLoggerPlugin_MultipleEntries(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &LoggerPlugin{}
	if err := plugin.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer plugin.Shutdown()

	// Log multiple entries
	entries := []LogEntry{
		{Level: "info", Message: "First entry"},
		{Level: "warn", Message: "Second entry"},
		{Level: "error", Message: "Third entry"},
	}

	for _, entry := range entries {
		entryJSON, _ := json.Marshal(entry)
		input := &pluginpkg.PluginInput{
			Type: "log",
			Data: entryJSON,
		}

		output, err := plugin.Execute(context.Background(), input)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}

		if !output.Success {
			t.Fatalf("Execute returned failure: %v", output.Errors)
		}
	}

	// Verify entry count
	if plugin.entryCount != 3 {
		t.Errorf("Expected entry count 3, got %d", plugin.entryCount)
	}

	// Verify log file contains all entries
	logPath := filepath.Join(tmpDir, "plugin.log")
	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	logContent := string(content)
	for _, entry := range entries {
		if !strings.Contains(logContent, entry.Message) {
			t.Errorf("Log file missing entry: %s", entry.Message)
		}
	}
}

// TestLoggerPlugin_AutoTimestamp tests automatic timestamp generation
func TestLoggerPlugin_AutoTimestamp(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &LoggerPlugin{}
	if err := plugin.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer plugin.Shutdown()

	// Create entry without timestamp
	entry := LogEntry{
		Level:   "info",
		Message: "Entry without timestamp",
	}

	entryJSON, _ := json.Marshal(entry)
	input := &pluginpkg.PluginInput{
		Type: "log",
		Data: entryJSON,
	}

	output, err := plugin.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !output.Success {
		t.Fatalf("Execute returned failure: %v", output.Errors)
	}

	// Verify log file has timestamp
	logPath := filepath.Join(tmpDir, "plugin.log")
	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	logContent := string(content)
	// Should contain RFC3339 timestamp format (with T separator and timezone)
	if !strings.Contains(logContent, "T") {
		t.Errorf("Log file missing auto-generated timestamp. Content: %s", logContent)
	}
}

// TestLoggerPlugin_InvalidInput tests error handling for invalid input
func TestLoggerPlugin_InvalidInput(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &LoggerPlugin{}
	if err := plugin.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer plugin.Shutdown()

	// Test with invalid JSON
	input := &pluginpkg.PluginInput{
		Type: "log",
		Data: json.RawMessage(`{invalid json}`),
	}

	output, _ := plugin.Execute(context.Background(), input)

	// Should return output with error, not nil
	if output == nil {
		t.Fatal("Expected output with error, got nil")
	}

	if output.Success {
		t.Error("Expected failure for invalid JSON")
	}

	if len(output.Errors) == 0 {
		t.Error("Expected error message for invalid JSON")
	}

	// Entry count should not increase
	if plugin.entryCount != 0 {
		t.Errorf("Entry count should be 0 for failed log, got %d", plugin.entryCount)
	}
}

// TestLoggerPlugin_Metadata tests plugin metadata
func TestLoggerPlugin_Metadata(t *testing.T) {
	plugin := &LoggerPlugin{}
	metadata := plugin.Metadata()

	if metadata.Name != "logger" {
		t.Errorf("Expected name 'logger', got %s", metadata.Name)
	}

	if metadata.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got %s", metadata.Version)
	}

	if len(metadata.Capabilities) == 0 {
		t.Error("Expected capabilities to be non-empty")
	}
}

// TestLoggerPlugin_Capabilities tests plugin capabilities
func TestLoggerPlugin_Capabilities(t *testing.T) {
	plugin := &LoggerPlugin{}
	caps := plugin.Capabilities()

	// Verify it's async
	if !caps.IsAsync {
		t.Error("Expected logger to be async")
	}

	// Verify custom capabilities
	if len(caps.CustomCapabilities) == 0 {
		t.Error("Expected custom capabilities to be non-empty")
	}

	// Verify key capabilities
	if !caps.CustomCapabilities["log"] {
		t.Error("Expected 'log' capability")
	}

	if !caps.CustomCapabilities["structured-logging"] {
		t.Error("Expected 'structured-logging' capability")
	}

	if !caps.CustomCapabilities["file-output"] {
		t.Error("Expected 'file-output' capability")
	}
}

// TestLoggerPlugin_ProtocolVersion tests protocol version
func TestLoggerPlugin_ProtocolVersion(t *testing.T) {
	plugin := &LoggerPlugin{}
	version := plugin.ProtocolVersion()

	if version != 1 {
		t.Errorf("Expected protocol version 1, got %d", version)
	}
}

// TestLoggerPlugin_Shutdown tests cleanup
func TestLoggerPlugin_Shutdown(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &LoggerPlugin{}
	if err := plugin.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Log an entry
	entry := LogEntry{Level: "info", Message: "Before shutdown"}
	entryJSON, _ := json.Marshal(entry)
	input := &pluginpkg.PluginInput{
		Type: "log",
		Data: entryJSON,
	}
	plugin.Execute(context.Background(), input)

	// Shutdown
	err := plugin.Shutdown()
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	// Verify file is closed (attempting to write should fail)
	if plugin.logFile != nil {
		_, writeErr := plugin.logFile.WriteString("test")
		if writeErr == nil {
			t.Error("Expected error writing to closed file")
		}
	}
}

// TestLoggerPlugin_WithFields tests logging with custom fields
func TestLoggerPlugin_WithFields(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &LoggerPlugin{}
	if err := plugin.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer plugin.Shutdown()

	// Create entry with custom fields
	entry := LogEntry{
		Level:   "info",
		Message: "Test with fields",
		Fields: map[string]interface{}{
			"request_id":  "abc123",
			"user_id":     456,
			"duration_ms": 125.5,
		},
	}

	entryJSON, _ := json.Marshal(entry)
	input := &pluginpkg.PluginInput{
		Type: "log",
		Data: entryJSON,
	}

	output, err := plugin.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !output.Success {
		t.Fatalf("Execute returned failure: %v", output.Errors)
	}

	// Verify log file contains fields
	logPath := filepath.Join(tmpDir, "plugin.log")
	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	logContent := string(content)
	if !strings.Contains(logContent, "request_id") {
		t.Error("Log file missing custom field 'request_id'")
	}
	if !strings.Contains(logContent, "abc123") {
		t.Error("Log file missing custom field value 'abc123'")
	}
}

// TestLoggerPlugin_Metrics tests execution metrics
func TestLoggerPlugin_Metrics(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &LoggerPlugin{}
	if err := plugin.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer plugin.Shutdown()

	entry := LogEntry{Level: "info", Message: "Test metrics"}
	entryJSON, _ := json.Marshal(entry)
	input := &pluginpkg.PluginInput{
		Type: "log",
		Data: entryJSON,
	}

	output, err := plugin.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if output.Metrics == nil {
		t.Fatal("Expected metrics, got nil")
	}

	if output.Metrics.LinesProcessed != 1 {
		t.Errorf("Expected 1 line processed, got %d", output.Metrics.LinesProcessed)
	}

	if output.Metrics.FilesAffected != 1 {
		t.Errorf("Expected 1 file affected, got %d", output.Metrics.FilesAffected)
	}

	if output.Metrics.Duration == 0 {
		t.Error("Expected non-zero duration")
	}
}
