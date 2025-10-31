package plugin

import (
	"context"
	"testing"
	"time"
)

// Mock logger for testing
type mockLogger struct {
	messages []string
}

func (m *mockLogger) Debug(msg string, args ...interface{}) {
	m.messages = append(m.messages, "DEBUG: "+msg)
}

func (m *mockLogger) Info(msg string, args ...interface{}) {
	m.messages = append(m.messages, "INFO: "+msg)
}

func (m *mockLogger) Warn(msg string, args ...interface{}) {
	m.messages = append(m.messages, "WARN: "+msg)
}

func (m *mockLogger) Error(msg string, args ...interface{}) {
	m.messages = append(m.messages, "ERROR: "+msg)
}

// Mock event emitter for testing
type mockEventEmitter struct {
	events map[string]interface{}
}

func (m *mockEventEmitter) Publish(event string, data interface{}) {
	if m.events == nil {
		m.events = make(map[string]interface{})
	}
	m.events[event] = data
}

func TestNewHost(t *testing.T) {
	logger := &mockLogger{}
	config := map[string]string{"key": "value"}
	metadata := &HostMetadata{Name: "test-host"}

	host := NewHost(logger, config, metadata)

	if host.logger != logger {
		t.Error("logger not set correctly")
	}
	if host.config == nil {
		t.Error("config should not be nil")
	}
	if host.metadata != metadata {
		t.Error("metadata not set correctly")
	}
	if host.files == nil {
		t.Error("files map should be initialized")
	}
	if host.dataStore == nil {
		t.Error("dataStore map should be initialized")
	}
}

func TestHost_WithMethods(t *testing.T) {
	logger := &mockLogger{}
	config := map[string]string{}
	metadata := &HostMetadata{Name: "test-host"}

	emitter := &mockEventEmitter{}
	handler := func(percent int, message string) {}

	host := NewHost(logger, config, metadata).
		WithEventEmitter(emitter).
		WithAllowedPaths([]string{"/allowed"}).
		WithProgressHandler(handler)

	if host.events != emitter {
		t.Error("event emitter not set")
	}
	if len(host.allowedPaths) != 1 {
		t.Error("allowed paths not set")
	}
	if host.progressHandler == nil {
		t.Error("progress handler not set")
	}
}

func TestHost_Log(t *testing.T) {
	logger := &mockLogger{}
	host := NewHost(logger, map[string]string{}, nil)

	t.Run("valid log levels", func(t *testing.T) {
		levels := []string{"debug", "info", "warn", "error"}
		for _, level := range levels {
			err := host.Log(level, "test message", map[string]interface{}{"key": "value"})
			if err != nil {
				t.Errorf("unexpected error for level %s: %v", level, err)
			}
		}
	})

	t.Run("empty message", func(t *testing.T) {
		err := host.Log("info", "", nil)
		if err == nil {
			t.Error("expected error for empty message")
		}
	})

	t.Run("invalid level", func(t *testing.T) {
		err := host.Log("invalid", "message", nil)
		if err == nil {
			t.Error("expected error for invalid level")
		}
	})
}

func TestHost_GetConfig(t *testing.T) {
	config := map[string]string{
		"key1": "value1",
		"key2": "value2",
	}
	host := NewHost(&mockLogger{}, config, nil)

	t.Run("existing key", func(t *testing.T) {
		value, err := host.GetConfig("key1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if value != "value1" {
			t.Errorf("expected 'value1', got '%s'", value)
		}
	})

	t.Run("missing key", func(t *testing.T) {
		_, err := host.GetConfig("nonexistent")
		if err == nil {
			t.Error("expected error for missing key")
		}
	})

	t.Run("empty key", func(t *testing.T) {
		_, err := host.GetConfig("")
		if err == nil {
			t.Error("expected error for empty key")
		}
	})
}

func TestHost_RegisterFile(t *testing.T) {
	host := NewHost(&mockLogger{}, map[string]string{}, nil)

	t.Run("valid file", func(t *testing.T) {
		err := host.RegisterFile("/test/file.go", []byte("content"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		files := host.GetRegisteredFiles()
		if len(files) != 1 {
			t.Errorf("expected 1 file, got %d", len(files))
		}
		if string(files["/test/file.go"]) != "content" {
			t.Error("file content mismatch")
		}
	})

	t.Run("empty path", func(t *testing.T) {
		err := host.RegisterFile("", []byte("content"))
		if err == nil {
			t.Error("expected error for empty path")
		}
	})

	t.Run("nil content", func(t *testing.T) {
		err := host.RegisterFile("/test/file.go", nil)
		if err == nil {
			t.Error("expected error for nil content")
		}
	})
}

func TestHost_RegisterFile_WithAllowedPaths(t *testing.T) {
	host := NewHost(&mockLogger{}, map[string]string{}, nil).
		WithAllowedPaths([]string{"/allowed"})

	t.Run("allowed path", func(t *testing.T) {
		err := host.RegisterFile("/allowed/file.go", []byte("content"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("disallowed path", func(t *testing.T) {
		err := host.RegisterFile("/forbidden/file.go", []byte("content"))
		if err == nil {
			t.Error("expected error for disallowed path")
		}
	})
}

func TestHost_EmitEvent(t *testing.T) {
	emitter := &mockEventEmitter{}
	host := NewHost(&mockLogger{}, map[string]string{}, nil).
		WithEventEmitter(emitter)

	t.Run("valid event", func(t *testing.T) {
		err := host.EmitEvent("test.event", "data")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if emitter.events["test.event"] != "data" {
			t.Error("event not emitted correctly")
		}
	})

	t.Run("empty event name", func(t *testing.T) {
		err := host.EmitEvent("", "data")
		if err == nil {
			t.Error("expected error for empty event name")
		}
	})

	t.Run("no emitter set", func(t *testing.T) {
		hostNoEmitter := NewHost(&mockLogger{}, map[string]string{}, nil)
		err := hostNoEmitter.EmitEvent("test", "data")
		if err == nil {
			t.Error("expected error when emitter not set")
		}
	})
}

func TestHost_GetMetadata(t *testing.T) {
	t.Run("with metadata", func(t *testing.T) {
		metadata := &HostMetadata{Name: "test-host", Version: "1.0.0"}
		host := NewHost(&mockLogger{}, map[string]string{}, metadata)

		result, err := host.GetMetadata()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Name != "test-host" {
			t.Errorf("expected name 'test-host', got '%s'", result.Name)
		}
	})

	t.Run("without metadata", func(t *testing.T) {
		host := NewHost(&mockLogger{}, map[string]string{}, nil)
		_, err := host.GetMetadata()
		if err == nil {
			t.Error("expected error when metadata not set")
		}
	})
}

func TestHost_ValidatePath(t *testing.T) {
	t.Run("no restrictions", func(t *testing.T) {
		host := NewHost(&mockLogger{}, map[string]string{}, nil)
		valid, err := host.ValidatePath("/any/path")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !valid {
			t.Error("should accept any path when no restrictions")
		}
	})

	t.Run("with allowed paths", func(t *testing.T) {
		host := NewHost(&mockLogger{}, map[string]string{}, nil).
			WithAllowedPaths([]string{"/allowed"})

		t.Run("allowed", func(t *testing.T) {
			valid, err := host.ValidatePath("/allowed/file.go")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !valid {
				t.Error("should accept allowed path")
			}
		})

		t.Run("not allowed", func(t *testing.T) {
			valid, err := host.ValidatePath("/forbidden/file.go")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if valid {
				t.Error("should reject non-allowed path")
			}
		})
	})

	t.Run("empty path", func(t *testing.T) {
		host := NewHost(&mockLogger{}, map[string]string{}, nil)
		_, err := host.ValidatePath("")
		if err == nil {
			t.Error("expected error for empty path")
		}
	})
}

func TestHost_ReportProgress(t *testing.T) {
	called := false
	handler := func(percent int, message string) {
		called = true
	}

	host := NewHost(&mockLogger{}, map[string]string{}, nil).
		WithProgressHandler(handler)

	t.Run("valid progress", func(t *testing.T) {
		err := host.ReportProgress(50, "halfway")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !called {
			t.Error("progress handler not called")
		}
	})

	t.Run("invalid percent - negative", func(t *testing.T) {
		err := host.ReportProgress(-1, "invalid")
		if err == nil {
			t.Error("expected error for negative percent")
		}
	})

	t.Run("invalid percent - over 100", func(t *testing.T) {
		err := host.ReportProgress(101, "invalid")
		if err == nil {
			t.Error("expected error for percent over 100")
		}
	})
}

func TestHost_DataStore(t *testing.T) {
	host := NewHost(&mockLogger{}, map[string]string{}, nil)

	t.Run("SetData and RequestData", func(t *testing.T) {
		err := host.SetData("key", "value")
		if err != nil {
			t.Fatalf("SetData failed: %v", err)
		}

		value, err := host.RequestData("key")
		if err != nil {
			t.Fatalf("RequestData failed: %v", err)
		}
		if value != "value" {
			t.Errorf("expected 'value', got '%v'", value)
		}
	})

	t.Run("RequestData missing key", func(t *testing.T) {
		_, err := host.RequestData("nonexistent")
		if err == nil {
			t.Error("expected error for missing key")
		}
	})

	t.Run("empty key", func(t *testing.T) {
		err := host.SetData("", "value")
		if err == nil {
			t.Error("expected error for empty key")
		}

		_, err = host.RequestData("")
		if err == nil {
			t.Error("expected error for empty key")
		}
	})
}

func TestHost_GetRegisteredFiles(t *testing.T) {
	host := NewHost(&mockLogger{}, map[string]string{}, nil)

	host.RegisterFile("/file1.go", []byte("content1"))
	host.RegisterFile("/file2.go", []byte("content2"))

	files := host.GetRegisteredFiles()
	if len(files) != 2 {
		t.Errorf("expected 2 files, got %d", len(files))
	}

	// Verify it's a copy (modifying returned map doesn't affect internal state)
	files["/file3.go"] = []byte("content3")
	filesAgain := host.GetRegisteredFiles()
	if len(filesAgain) != 2 {
		t.Error("returned map should be a copy")
	}
}

func TestHost_ClearRegisteredFiles(t *testing.T) {
	host := NewHost(&mockLogger{}, map[string]string{}, nil)

	host.RegisterFile("/file1.go", []byte("content1"))
	host.ClearRegisteredFiles()

	files := host.GetRegisteredFiles()
	if len(files) != 0 {
		t.Errorf("expected 0 files after clear, got %d", len(files))
	}
}

func TestHostContext(t *testing.T) {
	host := NewHost(&mockLogger{}, map[string]string{}, nil)

	t.Run("WithHost and GetHost", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithHost(ctx, host)

		retrievedHost, ok := GetHost(ctx)
		if !ok {
			t.Fatal("GetHost should return true")
		}
		if retrievedHost != host {
			t.Error("retrieved host doesn't match")
		}
	})

	t.Run("GetHost without host", func(t *testing.T) {
		ctx := context.Background()
		_, ok := GetHost(ctx)
		if ok {
			t.Error("GetHost should return false for context without host")
		}
	})
}

func TestHostMetadata(t *testing.T) {
	metadata := &HostMetadata{
		Name:            "test-host",
		Version:         "1.0.0",
		ProtocolVersion: 1,
		Platform:        "darwin/amd64",
		StartTime:       time.Now(),
		PluginDir:       "/plugins",
		ProjectRoot:     "/project",
		Environment: map[string]string{
			"KEY": "VALUE",
		},
	}

	if metadata.Name != "test-host" {
		t.Error("metadata name not set correctly")
	}
	if metadata.ProtocolVersion != 1 {
		t.Error("protocol version not set correctly")
	}
	if len(metadata.Environment) != 1 {
		t.Error("environment not set correctly")
	}
}
