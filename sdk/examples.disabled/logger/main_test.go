//go:build ignore

// main_test.go - Comprehensive tests for the logger plugin
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/modules/plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLoggerPluginCreation tests plugin instantiation
func TestLoggerPluginCreation(t *testing.T) {
	plugin := NewLoggerPlugin()
	assert.NotNil(t, plugin)
	assert.Equal(t, "logger", plugin.Name())
	assert.Equal(t, "1.0.0", plugin.Version())
	assert.NotNil(t, plugin.stats)
	assert.Empty(t, plugin.outputs)
}

// TestLoggerPluginInit tests plugin initialization with various configs
func TestLoggerPluginInit(t *testing.T) {
	tests := []struct {
		name      string
		config    *plugin.PluginConfig
		wantError bool
		checkFunc func(*testing.T, *LoggerPlugin)
	}{
		{
			name: "default configuration",
			config: &plugin.PluginConfig{
				Name:     "logger",
				Version:  "1.0.0",
				LogLevel: "info",
				WorkDir:  "/tmp/logger",
			},
			wantError: false,
			checkFunc: func(t *testing.T, p *LoggerPlugin) {
				assert.NotNil(t, p.config)
				assert.Equal(t, "info", p.config.MinLevel)
				assert.Len(t, p.outputs, 1) // Default stdout output
			},
		},
		{
			name: "custom configuration with multiple outputs",
			config: &plugin.PluginConfig{
				Name:     "logger",
				Version:  "1.0.0",
				LogLevel: "debug",
				WorkDir:  "/tmp/logger",
				Options: map[string]string{
					"config": `{
						"outputs": [
							{"type": "stdout", "format": "json"},
							{"type": "stderr", "format": "text"}
						],
						"min_level": "debug",
						"buffer_enabled": true,
						"buffer_size": 500
					}`,
				},
			},
			wantError: false,
			checkFunc: func(t *testing.T, p *LoggerPlugin) {
				assert.Equal(t, "debug", p.config.MinLevel)
				assert.True(t, p.config.BufferEnabled)
				assert.Equal(t, 500, p.config.BufferSize)
				assert.Len(t, p.outputs, 2)
				assert.NotNil(t, p.buffer)
			},
		},
		{
			name: "file output configuration",
			config: &plugin.PluginConfig{
				Name:     "logger",
				Version:  "1.0.0",
				LogLevel: "info",
				WorkDir:  "/tmp/logger",
				Options: map[string]string{
					"config": fmt.Sprintf(`{
						"outputs": [
							{"type": "file", "format": "json", "path": "%s"}
						],
						"rotation_enabled": true,
						"max_file_size": 1048576
					}`, filepath.Join(t.TempDir(), "test.log")),
				},
			},
			wantError: false,
			checkFunc: func(t *testing.T, p *LoggerPlugin) {
				assert.Len(t, p.outputs, 1)
				assert.True(t, p.config.RotationEnabled)
				assert.Equal(t, int64(1048576), p.config.MaxFileSize)
				assert.NotNil(t, p.rotator)
			},
		},
		{
			name: "invalid JSON configuration",
			config: &plugin.PluginConfig{
				Name:     "logger",
				Version:  "1.0.0",
				LogLevel: "info",
				WorkDir:  "/tmp/logger",
				Options: map[string]string{
					"config": `{invalid json}`,
				},
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plugin := NewLoggerPlugin()
			err := plugin.Init(tt.config)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				if tt.checkFunc != nil {
					tt.checkFunc(t, plugin)
				}
			}

			// Cleanup
			plugin.Shutdown()
		})
	}
}

// TestLoggerPluginProcess tests the main processing logic
func TestLoggerPluginProcess(t *testing.T) {
	tests := []struct {
		name       string
		inputData  json.RawMessage
		config     string
		wantError  bool
	}{
		{
			name: "basic log entry",
			inputData: json.RawMessage(`{
				"level": "info",
				"message": "Test message"
			}`),
			wantError: false,
		},
		{
			name: "log entry with fields",
			inputData: json.RawMessage(`{
				"level": "warn",
				"message": "Warning message",
				"fields": {
					"user": "testuser",
					"action": "delete",
					"count": 42
				}
			}`),
			wantError: false,
		},
		{
			name: "log entry with source info",
			inputData: json.RawMessage(`{
				"level": "error",
				"message": "Error occurred",
				"source": "main.go",
				"function": "processData",
				"line": 123
			}`),
			wantError: false,
		},
		{
			name: "missing message",
			inputData: json.RawMessage(`{
				"level": "info"
			}`),
			wantError: true,
		},
		{
			name: "below minimum level",
			inputData: json.RawMessage(`{
				"level": "debug",
				"message": "Debug message"
			}`),
			config:    `{"min_level": "info"}`,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create plugin
			p := NewLoggerPlugin()

			// Initialize with config
			config := &plugin.PluginConfig{
				Name:     "logger",
				Version:  "1.0.0",
				LogLevel: "info",
				WorkDir:  "/tmp/logger",
			}
			if tt.config != "" {
				config.Options = map[string]string{"config": tt.config}
			}

			err := p.Init(config)
			require.NoError(t, err)

			// Create input
			input := &plugin.PluginInput{
				Type: "log",
				Data: tt.inputData,
			}

			// Process
			err = p.Process(input)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			// Cleanup
			p.Shutdown()
		})
	}
}

// TestLoggerPluginExecute tests the Execute interface method
func TestLoggerPluginExecute(t *testing.T) {
	tests := []struct {
		name      string
		inputType string
		inputData json.RawMessage
		setupFunc func(*LoggerPlugin)
		wantError bool
		checkFunc func(*testing.T, *plugin.PluginOutput)
	}{
		{
			name:      "log operation",
			inputType: "log",
			inputData: json.RawMessage(`{"level": "info", "message": "test"}`),
			wantError: false,
			checkFunc: func(t *testing.T, output *plugin.PluginOutput) {
				assert.True(t, output.Success)
				assert.Empty(t, output.Errors)
				assert.NotNil(t, output.Metrics)
			},
		},
		{
			name:      "flush operation",
			inputType: "flush",
			setupFunc: func(p *LoggerPlugin) {
				p.config.BufferEnabled = true
				p.buffer = &LogBuffer{
					entries: make([]*LogEntry, 0, 100),
					maxSize: 100,
				}
			},
			wantError: false,
			checkFunc: func(t *testing.T, output *plugin.PluginOutput) {
				assert.True(t, output.Success)
			},
		},
		{
			name:      "stats operation",
			inputType: "stats",
			wantError: false,
			checkFunc: func(t *testing.T, output *plugin.PluginOutput) {
				assert.True(t, output.Success)
				assert.NotNil(t, output.Data)

				var stats map[string]interface{}
				err := json.Unmarshal(output.Data, &stats)
				require.NoError(t, err)
				assert.Contains(t, stats, "total_entries")
				assert.Contains(t, stats, "total_bytes")
			},
		},
		{
			name:      "unknown operation",
			inputType: "unknown",
			wantError: false,
			checkFunc: func(t *testing.T, output *plugin.PluginOutput) {
				assert.False(t, output.Success)
				assert.NotEmpty(t, output.Errors)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create and initialize plugin
			p := NewLoggerPlugin()
			err := p.Init(&plugin.PluginConfig{
				Name:     "logger",
				Version:  "1.0.0",
				LogLevel: "info",
				WorkDir:  "/tmp/logger",
			})
			require.NoError(t, err)

			if tt.setupFunc != nil {
				tt.setupFunc(p)
			}

			// Create input
			input := &plugin.PluginInput{
				Type: tt.inputType,
				Data: tt.inputData,
			}

			// Execute with context
			ctx := context.Background()
			output, err := p.Execute(ctx, input)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.checkFunc != nil {
					tt.checkFunc(t, output)
				}
			}

			// Cleanup
			p.Shutdown()
		})
	}
}

// TestOutputFormatters tests different output formatters
func TestOutputFormatters(t *testing.T) {
	entry := &LogEntry{
		Timestamp: time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
		Level:     "info",
		Message:   "Test message",
		Fields: map[string]interface{}{
			"user": "testuser",
			"id":   123,
		},
		Source:   "test.go",
		Function: "TestFunc",
		Line:     42,
	}

	tests := []struct {
		name      string
		formatter LogFormatter
		validate  func(*testing.T, []byte)
	}{
		{
			name: "JSON formatter",
			formatter: &JSONFormatter{
				prettyPrint: false,
			},
			validate: func(t *testing.T, data []byte) {
				var result map[string]interface{}
				err := json.Unmarshal(data, &result)
				require.NoError(t, err)
				assert.Equal(t, "info", result["level"])
				assert.Equal(t, "Test message", result["message"])
			},
		},
		{
			name: "JSON formatter with pretty print",
			formatter: &JSONFormatter{
				prettyPrint: true,
			},
			validate: func(t *testing.T, data []byte) {
				assert.Contains(t, string(data), "\n  ")
				var result map[string]interface{}
				err := json.Unmarshal(data, &result)
				require.NoError(t, err)
			},
		},
		{
			name: "Text formatter",
			formatter: &TextFormatter{
				timeFormat: "2006-01-02 15:04:05",
			},
			validate: func(t *testing.T, data []byte) {
				str := string(data)
				assert.Contains(t, str, "2025-01-01 12:00:00")
				assert.Contains(t, str, "[INFO ]")
				assert.Contains(t, str, "Test message")
				assert.Contains(t, str, "user=testuser")
				assert.Contains(t, str, "id=123")
			},
		},
		{
			name: "Structured formatter",
			formatter: &StructuredFormatter{
				timeFormat: "2006-01-02T15:04:05Z",
			},
			validate: func(t *testing.T, data []byte) {
				str := string(data)
				assert.Contains(t, str, "time=2025-01-01T12:00:00Z")
				assert.Contains(t, str, "level=info")
				assert.Contains(t, str, `msg="Test message"`)
				assert.Contains(t, str, "user=testuser")
				assert.Contains(t, str, "id=123")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := tt.formatter.Format(entry)
			require.NoError(t, err)
			tt.validate(t, data)
		})
	}
}

// TestBuffering tests the buffering functionality
func TestBuffering(t *testing.T) {
	// Create plugin with buffering enabled
	p := NewLoggerPlugin()
	err := p.Init(&plugin.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		LogLevel: "info",
		WorkDir:  "/tmp/logger",
		Options: map[string]string{
			"config": `{
				"buffer_enabled": true,
				"buffer_size": 10,
				"flush_interval": "100ms"
			}`,
		},
	})
	require.NoError(t, err)

	// Create multiple log entries
	for i := 0; i < 5; i++ {
		input := &plugin.PluginInput{
			Type: "log",
			Data: json.RawMessage(fmt.Sprintf(`{
				"level": "info",
				"message": "Message %d"
			}`, i)),
		}
		err := p.Process(input)
		assert.NoError(t, err)
	}

	// Check buffer has entries
	assert.Len(t, p.buffer.entries, 5)

	// Flush manually
	err = p.flush()
	assert.NoError(t, err)

	// Check buffer is empty
	assert.Empty(t, p.buffer.entries)

	// Cleanup
	p.Shutdown()
}

// TestConcurrentLogging tests thread safety
func TestConcurrentLogging(t *testing.T) {
	// Create plugin
	p := NewLoggerPlugin()
	err := p.Init(&plugin.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		LogLevel: "info",
		WorkDir:  "/tmp/logger",
		Options: map[string]string{
			"config": `{
				"async_write": true,
				"max_concurrent": 10
			}`,
		},
	})
	require.NoError(t, err)

	// Run concurrent logging
	var wg sync.WaitGroup
	numGoroutines := 10
	logsPerGoroutine := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < logsPerGoroutine; j++ {
				input := &plugin.PluginInput{
					Type: "log",
					Data: json.RawMessage(fmt.Sprintf(`{
						"level": "info",
						"message": "Goroutine %d, Log %d"
					}`, id, j)),
				}
				_ = p.Process(input)
			}
		}(i)
	}

	wg.Wait()

	// Check stats
	assert.Equal(t, int64(numGoroutines*logsPerGoroutine), p.stats.TotalEntries)

	// Cleanup
	p.Shutdown()
}

// TestLogLevelFiltering tests log level filtering
func TestLogLevelFiltering(t *testing.T) {
	tests := []struct {
		minLevel   string
		logLevel   string
		shouldLog  bool
	}{
		{"debug", "debug", true},
		{"debug", "info", true},
		{"info", "debug", false},
		{"info", "info", true},
		{"info", "warn", true},
		{"warn", "info", false},
		{"warn", "warn", true},
		{"warn", "error", true},
		{"error", "warn", false},
		{"error", "error", true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s/%s", tt.minLevel, tt.logLevel), func(t *testing.T) {
			p := &LoggerPlugin{
				config: &LoggerConfig{
					MinLevel: tt.minLevel,
				},
			}

			result := p.shouldLog(tt.logLevel)
			assert.Equal(t, tt.shouldLog, result)
		})
	}
}

// TestFieldFiltering tests field inclusion/exclusion
func TestFieldFiltering(t *testing.T) {
	tests := []struct {
		name          string
		includeFields []string
		excludeFields []string
		field         string
		shouldInclude bool
	}{
		{
			name:          "no filters",
			field:         "any",
			shouldInclude: true,
		},
		{
			name:          "include list",
			includeFields: []string{"user", "id"},
			field:         "user",
			shouldInclude: true,
		},
		{
			name:          "not in include list",
			includeFields: []string{"user", "id"},
			field:         "password",
			shouldInclude: false,
		},
		{
			name:          "exclude list",
			excludeFields: []string{"password", "secret"},
			field:         "user",
			shouldInclude: true,
		},
		{
			name:          "in exclude list",
			excludeFields: []string{"password", "secret"},
			field:         "password",
			shouldInclude: false,
		},
		{
			name:          "both lists - exclude wins",
			includeFields: []string{"user", "password"},
			excludeFields: []string{"password"},
			field:         "password",
			shouldInclude: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &LoggerPlugin{
				config: &LoggerConfig{
					IncludeFields: tt.includeFields,
					ExcludeFields: tt.excludeFields,
				},
			}

			result := p.shouldIncludeField(tt.field)
			assert.Equal(t, tt.shouldInclude, result)
		})
	}
}

// TestFileRotation tests file rotation functionality
func TestFileRotation(t *testing.T) {
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "test.log")

	// Create file output with small max size
	output, err := NewFileOutput(OutputConfig{
		Type:   "file",
		Format: "text",
		Path:   logFile,
	})
	require.NoError(t, err)

	output.maxSize = 100 // Small size to trigger rotation

	// Write entries to trigger rotation
	largeEntry := &LogEntry{
		Timestamp: time.Now(),
		Level:     "info",
		Message:   strings.Repeat("A", 50),
	}

	// Write first entry
	err = output.Write(largeEntry)
	assert.NoError(t, err)

	// Write second entry to trigger rotation
	err = output.Write(largeEntry)
	assert.NoError(t, err)

	// Check that rotation occurred
	files, err := os.ReadDir(tmpDir)
	require.NoError(t, err)

	// Should have original file and at least one rotated file
	assert.GreaterOrEqual(t, len(files), 2)

	// Cleanup
	output.Close()
}

// TestStatistics tests statistics tracking
func TestStatistics(t *testing.T) {
	p := NewLoggerPlugin()
	err := p.Init(&plugin.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		LogLevel: "info",
		WorkDir:  "/tmp/logger",
	})
	require.NoError(t, err)

	// Process some entries
	for i := 0; i < 10; i++ {
		input := &plugin.PluginInput{
			Type: "log",
			Data: json.RawMessage(fmt.Sprintf(`{
				"level": "info",
				"message": "Message %d"
			}`, i)),
		}
		_ = p.Process(input)
	}

	// Get stats
	stats := p.getStats()

	assert.Equal(t, int64(10), stats["total_entries"])
	assert.Greater(t, stats["total_bytes"].(int64), int64(0))
	assert.Equal(t, int64(0), stats["error_count"])
	assert.Contains(t, stats, "entries_per_sec")
	assert.Contains(t, stats, "bytes_per_sec")

	// Cleanup
	p.Shutdown()
}

// BenchmarkLoggerPlugin benchmarks the logger plugin
func BenchmarkLoggerPlugin(b *testing.B) {
	p := NewLoggerPlugin()
	err := p.Init(&plugin.PluginConfig{
		Name:     "logger",
		Version:  "1.0.0",
		LogLevel: "info",
		WorkDir:  "/tmp/logger",
		Options: map[string]string{
			"config": `{
				"outputs": [{"type": "stdout", "format": "json"}],
				"buffer_enabled": true,
				"buffer_size": 1000
			}`,
		},
	})
	if err != nil {
		b.Fatal(err)
	}
	defer p.Shutdown()

	input := &plugin.PluginInput{
		Type: "log",
		Data: json.RawMessage(`{
			"level": "info",
			"message": "Benchmark message",
			"fields": {
				"user": "benchmark",
				"id": 123,
				"data": "some data value"
			}
		}`),
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = p.Process(input)
		}
	})

	b.StopTimer()
	b.ReportMetric(float64(p.stats.TotalEntries), "entries")
	b.ReportMetric(float64(p.stats.TotalBytes), "bytes")
}

// TestMemoryOutput tests in-memory output for testing purposes
type MemoryOutput struct {
	entries []LogEntry
	mu      sync.Mutex
}

func NewMemoryOutput() *MemoryOutput {
	return &MemoryOutput{
		entries: make([]LogEntry, 0),
	}
}

func (o *MemoryOutput) Write(entry *LogEntry) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.entries = append(o.entries, *entry)
	return nil
}

func (o *MemoryOutput) Close() error { return nil }
func (o *MemoryOutput) Type() string { return "memory" }
func (o *MemoryOutput) Format() string { return "memory" }

// TestPluginWithMemoryOutput tests plugin with custom memory output
func TestPluginWithMemoryOutput(t *testing.T) {
	p := NewLoggerPlugin()
	memOutput := NewMemoryOutput()
	p.outputs = []LogOutput{memOutput}
	p.config = &LoggerConfig{
		MinLevel: "info",
	}

	input := &plugin.PluginInput{
		Type: "log",
		Data: json.RawMessage(`{
			"level": "info",
			"message": "Test message"
		}`),
	}

	err := p.Process(input)
	assert.NoError(t, err)

	assert.Len(t, memOutput.entries, 1)
	assert.Equal(t, "Test message", memOutput.entries[0].Message)
}