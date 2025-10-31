package plugin

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// --- Test Plugin Config Validation ---

func TestPluginConfig_ValidateConfig(t *testing.T) {
	tests := []struct {
		name      string
		config    *PluginConfig
		expectErr bool
		errType   error
	}{
		{
			name: "valid config",
			config: &PluginConfig{
				Name:     "test-plugin",
				Version:  "1.0.0",
				WorkDir:  "/tmp/plugins/test",
				LogLevel: "info",
			},
			expectErr: false,
		},
		{
			name: "missing name",
			config: &PluginConfig{
				Version:  "1.0.0",
				WorkDir:  "/tmp/plugins/test",
				LogLevel: "info",
			},
			expectErr: true,
			errType:   ErrMissingPluginName,
		},
		{
			name: "missing version",
			config: &PluginConfig{
				Name:     "test-plugin",
				WorkDir:  "/tmp/plugins/test",
				LogLevel: "info",
			},
			expectErr: true,
			errType:   ErrMissingPluginVersion,
		},
		{
			name: "missing work dir",
			config: &PluginConfig{
				Name:     "test-plugin",
				Version:  "1.0.0",
				LogLevel: "info",
			},
			expectErr: true,
			errType:   ErrMissingWorkDir,
		},
		{
			name: "default log level",
			config: &PluginConfig{
				Name:    "test-plugin",
				Version: "1.0.0",
				WorkDir: "/tmp/plugins/test",
			},
			expectErr: false,
		},
		{
			name: "invalid log level",
			config: &PluginConfig{
				Name:     "test-plugin",
				Version:  "1.0.0",
				WorkDir:  "/tmp/plugins/test",
				LogLevel: "invalid",
			},
			expectErr: true,
			errType:   ErrInvalidLogLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.ValidateConfig()

			if tt.expectErr && err == nil {
				t.Fatalf("expected error but got nil")
			}
			if !tt.expectErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.expectErr && tt.errType != nil && err != tt.errType {
				t.Errorf("expected error %v, got %v", tt.errType, err)
			}
		})
	}
}

// --- Test Plugin Input Validation ---

func TestPluginInput_ValidateInput(t *testing.T) {
	tests := []struct {
		name      string
		input     *PluginInput
		expectErr bool
		errType   error
	}{
		{
			name: "valid input",
			input: &PluginInput{
				Type: "generate",
				Data: json.RawMessage(`{"key":"value"}`),
			},
			expectErr: false,
		},
		{
			name: "missing type",
			input: &PluginInput{
				Data: json.RawMessage(`{"key":"value"}`),
			},
			expectErr: true,
			errType:   ErrMissingInputType,
		},
		{
			name: "missing data",
			input: &PluginInput{
				Type: "generate",
			},
			expectErr: true,
			errType:   ErrMissingInputData,
		},
		{
			name: "empty data",
			input: &PluginInput{
				Type: "generate",
				Data: json.RawMessage{},
			},
			expectErr: true,
			errType:   ErrMissingInputData,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.ValidateInput()

			if tt.expectErr && err == nil {
				t.Fatalf("expected error but got nil")
			}
			if !tt.expectErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.expectErr && tt.errType != nil && err != tt.errType {
				t.Errorf("expected error %v, got %v", tt.errType, err)
			}
		})
	}
}

// --- Test Plugin Output Validation ---

func TestPluginOutput_ValidateOutput(t *testing.T) {
	metrics := NewExecutionMetrics()

	tests := []struct {
		name      string
		output    *PluginOutput
		expectErr bool
		errType   error
	}{
		{
			name: "valid success output",
			output: &PluginOutput{
				Success: true,
				Data:    json.RawMessage(`{"result":"data"}`),
				Metrics: metrics,
			},
			expectErr: false,
		},
		{
			name: "valid failure output",
			output: &PluginOutput{
				Success: false,
				Errors:  []string{"error occurred"},
				Metrics: metrics,
			},
			expectErr: false,
		},
		{
			name: "missing metrics",
			output: &PluginOutput{
				Success: true,
			},
			expectErr: true,
			errType:   ErrMissingMetrics,
		},
		{
			name: "failure without errors",
			output: &PluginOutput{
				Success: false,
				Metrics: metrics,
			},
			expectErr: true,
			errType:   ErrMissingErrors,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.output.ValidateOutput()

			if tt.expectErr && err == nil {
				t.Fatalf("expected error but got nil")
			}
			if !tt.expectErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.expectErr && tt.errType != nil && err != tt.errType {
				t.Errorf("expected error %v, got %v", tt.errType, err)
			}
		})
	}
}

// --- Test Execution Metrics ---

func TestExecutionMetrics_Complete(t *testing.T) {
	metrics := NewExecutionMetrics()
	startTime := metrics.StartTime

	// Simulate some work
	time.Sleep(10 * time.Millisecond)

	metrics.Complete()

	if metrics.EndTime.IsZero() {
		t.Error("EndTime should not be zero after Complete()")
	}
	if metrics.Duration == 0 {
		t.Error("Duration should not be zero after Complete()")
	}
	if metrics.EndTime.Before(startTime) {
		t.Error("EndTime should be after StartTime")
	}
	if metrics.Duration < 10*time.Millisecond {
		t.Errorf("Duration should be at least 10ms, got %v", metrics.Duration)
	}
}

// --- Test Plugin Output Methods ---

func TestPluginOutput_Methods(t *testing.T) {
	t.Run("AddWarning", func(t *testing.T) {
		output := &PluginOutput{}
		output.AddWarning("warning 1")
		output.AddWarning("warning 2")

		if len(output.Warnings) != 2 {
			t.Errorf("expected 2 warnings, got %d", len(output.Warnings))
		}
		if output.Warnings[0] != "warning 1" {
			t.Errorf("expected 'warning 1', got '%s'", output.Warnings[0])
		}
	})

	t.Run("AddError", func(t *testing.T) {
		output := &PluginOutput{Success: true}
		output.AddError("error 1")
		output.AddError("error 2")

		if len(output.Errors) != 2 {
			t.Errorf("expected 2 errors, got %d", len(output.Errors))
		}
		if output.Success {
			t.Error("Success should be false after adding error")
		}
	})

	t.Run("AddArtifact", func(t *testing.T) {
		output := &PluginOutput{}
		artifact := Artifact{
			Type: "source",
			Path: "main.go",
			Size: 1024,
		}
		output.AddArtifact(artifact)

		if len(output.Artifacts) != 1 {
			t.Errorf("expected 1 artifact, got %d", len(output.Artifacts))
		}
	})

	t.Run("HasErrors", func(t *testing.T) {
		output := &PluginOutput{}
		if output.HasErrors() {
			t.Error("expected no errors")
		}

		output.AddError("error")
		if !output.HasErrors() {
			t.Error("expected errors")
		}
	})

	t.Run("HasWarnings", func(t *testing.T) {
		output := &PluginOutput{}
		if output.HasWarnings() {
			t.Error("expected no warnings")
		}

		output.AddWarning("warning")
		if !output.HasWarnings() {
			t.Error("expected warnings")
		}
	})

	t.Run("ErrorCount", func(t *testing.T) {
		output := &PluginOutput{}
		if output.ErrorCount() != 0 {
			t.Errorf("expected 0 errors, got %d", output.ErrorCount())
		}

		output.AddError("error")
		if output.ErrorCount() != 1 {
			t.Errorf("expected 1 error, got %d", output.ErrorCount())
		}
	})

	t.Run("WarningCount", func(t *testing.T) {
		output := &PluginOutput{}
		if output.WarningCount() != 0 {
			t.Errorf("expected 0 warnings, got %d", output.WarningCount())
		}

		output.AddWarning("warning")
		if output.WarningCount() != 1 {
			t.Errorf("expected 1 warning, got %d", output.WarningCount())
		}
	})
}

// --- Mock Plugin Implementation ---

type MockPlugin struct {
	initCalled     bool
	executeCalled  bool
	shutdownCalled bool
	capabilities   *PluginCapabilities
	metadata       *PluginMetadata
}

func NewMockPlugin() *MockPlugin {
	return &MockPlugin{
		capabilities: NewPluginCapabilities().WithGenerate(),
		metadata: &PluginMetadata{
			Name:        "mock-plugin",
			Version:     "1.0.0",
			Author:      "Test",
			Description: "Mock plugin for testing",
		},
	}
}

func (m *MockPlugin) Init(config *PluginConfig) error {
	m.initCalled = true
	return nil
}

func (m *MockPlugin) Execute(ctx context.Context, input *PluginInput) (*PluginOutput, error) {
	m.executeCalled = true
	metrics := NewExecutionMetrics()
	metrics.Complete()
	return &PluginOutput{
		Success: true,
		Data:    json.RawMessage(`{"result":"success"}`),
		Metrics: metrics,
	}, nil
}

func (m *MockPlugin) Capabilities() *PluginCapabilities {
	return m.capabilities
}

func (m *MockPlugin) ProtocolVersion() int {
	return CurrentProtocolVersion
}

func (m *MockPlugin) Metadata() *PluginMetadata {
	return m.metadata
}

func (m *MockPlugin) Shutdown() error {
	m.shutdownCalled = true
	return nil
}

// --- Test Mock Plugin ---

func TestMockPlugin(t *testing.T) {
	plugin := NewMockPlugin()

	t.Run("Init", func(t *testing.T) {
		config := &PluginConfig{
			Name:     "mock-plugin",
			Version:  "1.0.0",
			WorkDir:  "/tmp/test",
			LogLevel: "info",
		}
		err := plugin.Init(config)
		if err != nil {
			t.Fatalf("Init failed: %v", err)
		}
		if !plugin.initCalled {
			t.Error("Init was not called")
		}
	})

	t.Run("Execute", func(t *testing.T) {
		input := &PluginInput{
			Type: "generate",
			Data: json.RawMessage(`{"test":"data"}`),
		}
		output, err := plugin.Execute(context.Background(), input)
		if err != nil {
			t.Fatalf("Execute failed: %v", err)
		}
		if !plugin.executeCalled {
			t.Error("Execute was not called")
		}
		if !output.Success {
			t.Error("Execute should succeed")
		}
	})

	t.Run("Capabilities", func(t *testing.T) {
		caps := plugin.Capabilities()
		if !caps.CanGenerate {
			t.Error("Expected generate capability")
		}
	})

	t.Run("ProtocolVersion", func(t *testing.T) {
		version := plugin.ProtocolVersion()
		if version != CurrentProtocolVersion {
			t.Errorf("expected protocol version %d, got %d", CurrentProtocolVersion, version)
		}
	})

	t.Run("Metadata", func(t *testing.T) {
		metadata := plugin.Metadata()
		if metadata.Name != "mock-plugin" {
			t.Errorf("expected name 'mock-plugin', got '%s'", metadata.Name)
		}
	})

	t.Run("Shutdown", func(t *testing.T) {
		err := plugin.Shutdown()
		if err != nil {
			t.Fatalf("Shutdown failed: %v", err)
		}
		if !plugin.shutdownCalled {
			t.Error("Shutdown was not called")
		}
	})
}

// --- Test Plugin Lifecycle ---

func TestPluginLifecycle(t *testing.T) {
	plugin := NewMockPlugin()

	// Phase 1: Initialize
	config := &PluginConfig{
		Name:     "mock-plugin",
		Version:  "1.0.0",
		WorkDir:  "/tmp/test",
		LogLevel: "info",
	}
	if err := plugin.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Phase 2: Execute multiple times
	for i := 0; i < 3; i++ {
		input := &PluginInput{
			Type: "generate",
			Data: json.RawMessage(`{"iteration":` + string(rune(i)) + `}`),
		}
		output, err := plugin.Execute(context.Background(), input)
		if err != nil {
			t.Fatalf("Execute %d failed: %v", i, err)
		}
		if !output.Success {
			t.Fatalf("Execute %d should succeed", i)
		}
	}

	// Phase 3: Shutdown
	if err := plugin.Shutdown(); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// --- Test Context Cancellation ---

func TestPluginExecute_ContextCancellation(t *testing.T) {
	plugin := NewMockPlugin()

	// Create a context that's already cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	input := &PluginInput{
		Type: "generate",
		Data: json.RawMessage(`{"test":"data"}`),
	}

	// The mock plugin doesn't check context, but this tests the interface
	_, err := plugin.Execute(ctx, input)
	if err != nil {
		// Context cancellation is optional for plugins to check
		t.Logf("Plugin returned error for cancelled context: %v", err)
	}
}

// --- Test Context Timeout ---

func TestPluginExecute_ContextTimeout(t *testing.T) {
	plugin := NewMockPlugin()

	// Create a context with very short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	// Wait for timeout
	time.Sleep(1 * time.Millisecond)

	input := &PluginInput{
		Type: "generate",
		Data: json.RawMessage(`{"test":"data"}`),
	}

	// The mock plugin doesn't check context, but this tests the interface
	_, err := plugin.Execute(ctx, input)
	if err != nil {
		t.Logf("Plugin returned error for timed out context: %v", err)
	}
}
