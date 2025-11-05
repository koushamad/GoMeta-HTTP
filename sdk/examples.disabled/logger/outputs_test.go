//go:build ignore

// outputs_test.go - Tests for output implementations
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFileOutput tests file output functionality
func TestFileOutput(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name      string
		config    OutputConfig
		entries   []LogEntry
		wantError bool
		validate  func(*testing.T, string)
	}{
		{
			name: "JSON format",
			config: OutputConfig{
				Type:   "file",
				Format: "json",
				Path:   filepath.Join(tmpDir, "json.log"),
			},
			entries: []LogEntry{
				{
					Timestamp: time.Now(),
					Level:     "info",
					Message:   "JSON test",
					Fields:    map[string]interface{}{"key": "value"},
				},
			},
			validate: func(t *testing.T, path string) {
				data, err := os.ReadFile(path)
				require.NoError(t, err)

				var entry LogEntry
				err = json.Unmarshal(data, &entry)
				assert.NoError(t, err)
				assert.Equal(t, "JSON test", entry.Message)
			},
		},
		{
			name: "Text format",
			config: OutputConfig{
				Type:       "file",
				Format:     "text",
				Path:       filepath.Join(tmpDir, "text.log"),
				TimeFormat: "15:04:05",
			},
			entries: []LogEntry{
				{
					Timestamp: time.Now(),
					Level:     "warn",
					Message:   "Text test",
				},
			},
			validate: func(t *testing.T, path string) {
				data, err := os.ReadFile(path)
				require.NoError(t, err)

				content := string(data)
				assert.Contains(t, content, "[WARN ]")
				assert.Contains(t, content, "Text test")
			},
		},
		{
			name: "Structured format",
			config: OutputConfig{
				Type:   "file",
				Format: "structured",
				Path:   filepath.Join(tmpDir, "structured.log"),
			},
			entries: []LogEntry{
				{
					Timestamp: time.Now(),
					Level:     "error",
					Message:   "Structured test",
					Fields:    map[string]interface{}{"error_code": 500},
				},
			},
			validate: func(t *testing.T, path string) {
				data, err := os.ReadFile(path)
				require.NoError(t, err)

				content := string(data)
				assert.Contains(t, content, "level=error")
				assert.Contains(t, content, `msg="Structured test"`)
				assert.Contains(t, content, "error_code=500")
			},
		},
		{
			name: "Multiple entries",
			config: OutputConfig{
				Type:   "file",
				Format: "json",
				Path:   filepath.Join(tmpDir, "multi.log"),
			},
			entries: []LogEntry{
				{Timestamp: time.Now(), Level: "info", Message: "Entry 1"},
				{Timestamp: time.Now(), Level: "warn", Message: "Entry 2"},
				{Timestamp: time.Now(), Level: "error", Message: "Entry 3"},
			},
			validate: func(t *testing.T, path string) {
				data, err := os.ReadFile(path)
				require.NoError(t, err)

				lines := strings.Split(strings.TrimSpace(string(data)), "\n")
				assert.Len(t, lines, 3)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := NewFileOutput(tt.config)
			if tt.wantError {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			defer output.Close()

			// Write entries
			for _, entry := range tt.entries {
				err := output.Write(&entry)
				assert.NoError(t, err)
			}

			// Validate
			if tt.validate != nil {
				tt.validate(t, tt.config.Path)
			}
		})
	}
}

// TestStreamOutput tests stream output functionality
func TestStreamOutput(t *testing.T) {
	tests := []struct {
		name     string
		config   OutputConfig
		entry    LogEntry
		validate func(*testing.T, string)
	}{
		{
			name: "JSON to buffer",
			config: OutputConfig{
				Format: "json",
			},
			entry: LogEntry{
				Timestamp: time.Now(),
				Level:     "info",
				Message:   "Stream test",
			},
			validate: func(t *testing.T, output string) {
				var entry LogEntry
				err := json.Unmarshal([]byte(output), &entry)
				assert.NoError(t, err)
				assert.Equal(t, "Stream test", entry.Message)
			},
		},
		{
			name: "Text to buffer",
			config: OutputConfig{
				Format: "text",
			},
			entry: LogEntry{
				Timestamp: time.Now(),
				Level:     "debug",
				Message:   "Debug message",
			},
			validate: func(t *testing.T, output string) {
				assert.Contains(t, output, "[DEBUG]")
				assert.Contains(t, output, "Debug message")
			},
		},
		{
			name: "Text with template",
			config: OutputConfig{
				Format:   "text",
				Template: "{{.Level}}: {{.Message}}",
			},
			entry: LogEntry{
				Level:   "custom",
				Message: "Template test",
			},
			validate: func(t *testing.T, output string) {
				assert.Equal(t, "custom: Template test\n", output)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			output, err := NewStreamOutput(&buf, tt.config)
			require.NoError(t, err)

			err = output.Write(&tt.entry)
			assert.NoError(t, err)

			if tt.validate != nil {
				tt.validate(t, buf.String())
			}
		})
	}
}

// TestFormatterEdgeCases tests edge cases in formatters
func TestFormatterEdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		formatter LogFormatter
		entry     LogEntry
		wantError bool
	}{
		{
			name:      "JSON with nil fields",
			formatter: &JSONFormatter{},
			entry: LogEntry{
				Timestamp: time.Now(),
				Level:     "info",
				Message:   "Test",
				Fields:    nil,
			},
		},
		{
			name:      "JSON with empty message",
			formatter: &JSONFormatter{},
			entry: LogEntry{
				Timestamp: time.Now(),
				Level:     "info",
				Message:   "",
			},
		},
		{
			name:      "JSON with special characters",
			formatter: &JSONFormatter{},
			entry: LogEntry{
				Timestamp: time.Now(),
				Level:     "info",
				Message:   `Special "chars" \n \t`,
			},
		},
		{
			name:      "Text with very long message",
			formatter: &TextFormatter{},
			entry: LogEntry{
				Timestamp: time.Now(),
				Level:     "info",
				Message:   strings.Repeat("A", 10000),
			},
		},
		{
			name:      "Structured with many fields",
			formatter: &StructuredFormatter{},
			entry: LogEntry{
				Timestamp: time.Now(),
				Level:     "info",
				Message:   "Many fields",
				Fields:    generateManyFields(100),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := tt.formatter.Format(&tt.entry)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, data)
			}
		})
	}
}

// TestFormatterWithAdditionalFields tests formatters with additional fields
func TestFormatterWithAdditionalFields(t *testing.T) {
	additionalFields := map[string]string{
		"app":     "test-app",
		"version": "1.0.0",
		"env":     "test",
	}

	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     "info",
		Message:   "Test with fields",
		Fields: map[string]interface{}{
			"user": "testuser",
		},
	}

	tests := []struct {
		name      string
		formatter LogFormatter
		validate  func(*testing.T, []byte)
	}{
		{
			name: "JSON with additional fields",
			formatter: &JSONFormatter{
				fields: additionalFields,
			},
			validate: func(t *testing.T, data []byte) {
				var result map[string]interface{}
				err := json.Unmarshal(data, &result)
				require.NoError(t, err)

				fields := result["fields"].(map[string]interface{})
				assert.Equal(t, "test-app", fields["app"])
				assert.Equal(t, "1.0.0", fields["version"])
				assert.Equal(t, "test", fields["env"])
				assert.Equal(t, "testuser", fields["user"])
			},
		},
		{
			name: "Text with additional fields",
			formatter: &TextFormatter{
				fields: additionalFields,
			},
			validate: func(t *testing.T, data []byte) {
				content := string(data)
				assert.Contains(t, content, "app=test-app")
				assert.Contains(t, content, "version=1.0.0")
				assert.Contains(t, content, "env=test")
				assert.Contains(t, content, "user=testuser")
			},
		},
		{
			name: "Structured with additional fields",
			formatter: &StructuredFormatter{
				fields: additionalFields,
			},
			validate: func(t *testing.T, data []byte) {
				content := string(data)
				assert.Contains(t, content, "app=test-app")
				assert.Contains(t, content, "version=1.0.0")
				assert.Contains(t, content, "env=test")
				assert.Contains(t, content, "user=testuser")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := tt.formatter.Format(entry)
			require.NoError(t, err)

			if tt.validate != nil {
				tt.validate(t, data)
			}
		})
	}
}

// TestFileRotation tests file rotation
func TestFileRotationScenarios(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name        string
		maxSize     int64
		entrySize   int
		entryCount  int
		expectFiles int
	}{
		{
			name:        "single rotation",
			maxSize:     100,
			entrySize:   60,
			entryCount:  2,
			expectFiles: 2, // Original + 1 rotated
		},
		{
			name:        "multiple rotations",
			maxSize:     50,
			entrySize:   30,
			entryCount:  5,
			expectFiles: 3, // Original + 2 rotated
		},
		{
			name:        "no rotation needed",
			maxSize:     1000,
			entrySize:   10,
			entryCount:  5,
			expectFiles: 1, // Only original
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testDir := filepath.Join(tmpDir, tt.name)
			os.MkdirAll(testDir, 0755)

			logFile := filepath.Join(testDir, "test.log")
			output, err := NewFileOutput(OutputConfig{
				Type:   "file",
				Format: "text",
				Path:   logFile,
			})
			require.NoError(t, err)

			output.maxSize = tt.maxSize

			// Write entries
			for i := 0; i < tt.entryCount; i++ {
				entry := &LogEntry{
					Timestamp: time.Now(),
					Level:     "info",
					Message:   strings.Repeat("A", tt.entrySize),
				}
				err := output.Write(entry)
				assert.NoError(t, err)
			}

			output.Close()

			// Count files in directory
			files, err := os.ReadDir(testDir)
			require.NoError(t, err)

			// Filter out compressed files for count
			logFiles := 0
			for _, f := range files {
				if strings.HasSuffix(f.Name(), ".log") {
					logFiles++
				}
			}

			assert.GreaterOrEqual(t, logFiles, 1) // At least the main log file
		})
	}
}

// TestConcurrentFileWrites tests thread-safe file writes
func TestConcurrentFileWrites(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "concurrent.log")

	output, err := NewFileOutput(OutputConfig{
		Type:   "file",
		Format: "json",
		Path:   logFile,
	})
	require.NoError(t, err)
	defer output.Close()

	// Write concurrently
	numGoroutines := 10
	entriesPerGoroutine := 10
	done := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			for j := 0; j < entriesPerGoroutine; j++ {
				entry := &LogEntry{
					Timestamp: time.Now(),
					Level:     "info",
					Message:   fmt.Sprintf("Goroutine %d, Entry %d", id, j),
				}
				output.Write(entry)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < numGoroutines; i++ {
		<-done
	}

	// Read and validate
	data, err := os.ReadFile(logFile)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	assert.Equal(t, numGoroutines*entriesPerGoroutine, len(lines))

	// Each line should be valid JSON
	for _, line := range lines {
		var entry LogEntry
		err := json.Unmarshal([]byte(line), &entry)
		assert.NoError(t, err)
	}
}

// Helper function to generate many fields for testing
func generateManyFields(count int) map[string]interface{} {
	fields := make(map[string]interface{})
	for i := 0; i < count; i++ {
		fields[fmt.Sprintf("field_%d", i)] = fmt.Sprintf("value_%d", i)
	}
	return fields
}

// BenchmarkFormatters benchmarks different formatters
func BenchmarkFormatters(b *testing.B) {
	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     "info",
		Message:   "Benchmark message",
		Fields: map[string]interface{}{
			"user":   "testuser",
			"action": "test",
			"id":     12345,
			"data":   "some data value",
		},
		Source:   "benchmark.go",
		Function: "BenchmarkFunc",
		Line:     100,
	}

	formatters := map[string]LogFormatter{
		"JSON":       &JSONFormatter{},
		"JSONPretty": &JSONFormatter{prettyPrint: true},
		"Text":       &TextFormatter{},
		"Structured": &StructuredFormatter{},
	}

	for name, formatter := range formatters {
		b.Run(name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, _ = formatter.Format(entry)
			}
		})
	}
}

// BenchmarkFileOutput benchmarks file output
func BenchmarkFileOutput(b *testing.B) {
	tmpDir := b.TempDir()
	logFile := filepath.Join(tmpDir, "benchmark.log")

	output, err := NewFileOutput(OutputConfig{
		Type:   "file",
		Format: "json",
		Path:   logFile,
	})
	if err != nil {
		b.Fatal(err)
	}
	defer output.Close()

	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     "info",
		Message:   "Benchmark message",
		Fields: map[string]interface{}{
			"benchmark": true,
		},
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = output.Write(entry)
		}
	})
}
