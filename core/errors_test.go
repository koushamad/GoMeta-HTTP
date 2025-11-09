package core

import (
	"errors"
	"testing"
)

// TestCoreError tests CoreError type and its methods
func TestCoreError(t *testing.T) {
	tests := []struct {
		name           string
		operation      string
		message        string
		cause          error
		contextKeys    map[string]interface{}
		expectedString string
	}{
		{
			name:           "config error without cause",
			operation:      "LoadConfig",
			message:        "failed to load configuration",
			cause:          nil,
			contextKeys:    map[string]interface{}{"file": "gometa.yaml"},
			expectedString: "core error [LoadConfig]: failed to load configuration",
		},
		{
			name:           "runtime error with cause",
			operation:      "ExecutePipeline",
			message:        "pipeline execution failed",
			cause:          errors.New("module init failed"),
			contextKeys:    map[string]interface{}{"stage": "init"},
			expectedString: "core error [ExecutePipeline]: pipeline execution failed: module init failed",
		},
		{
			name:           "registry error",
			operation:      "RegisterModule",
			message:        "module registration failed",
			cause:          nil,
			contextKeys:    map[string]interface{}{"module": "parser"},
			expectedString: "core error [RegisterModule]: module registration failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewCoreError(tt.operation, tt.message, tt.cause)

			// Add context
			for k, v := range tt.contextKeys {
				err = err.WithContext(k, v)
			}

			// Test Error() method
			if err.Error() != tt.expectedString {
				t.Errorf("Error() = %q, want %q", err.Error(), tt.expectedString)
			}

			// Test Operation() method
			if err.Operation() != tt.operation {
				t.Errorf("Operation() = %q, want %q", err.Operation(), tt.operation)
			}

			// Test Unwrap() method
			if unwrapped := err.Unwrap(); unwrapped != tt.cause {
				t.Errorf("Unwrap() = %v, want %v", unwrapped, tt.cause)
			}

			// Test Context() method
			ctx := err.Context()
			for k, v := range tt.contextKeys {
				if val, ok := ctx[k]; !ok || val != v {
					t.Errorf("Context()[%q] = %v, want %v", k, val, v)
				}
			}
		})
	}
}

// TestModuleError tests ModuleError type and its methods
func TestModuleError(t *testing.T) {
	tests := []struct {
		name           string
		moduleName     string
		phase          string
		message        string
		cause          error
		contextKeys    map[string]interface{}
		expectedString string
	}{
		{
			name:           "init phase error",
			moduleName:     "parser",
			phase:          "Init",
			message:        "initialization failed",
			cause:          nil,
			contextKeys:    map[string]interface{}{"config_key": "parser.enabled"},
			expectedString: "module error [parser.Init]: initialization failed",
		},
		{
			name:           "process phase error with cause",
			moduleName:     "generator",
			phase:          "Process",
			message:        "code generation failed",
			cause:          errors.New("template not found"),
			contextKeys:    map[string]interface{}{"template": "api.tmpl"},
			expectedString: "module error [generator.Process]: code generation failed: template not found",
		},
		{
			name:           "shutdown phase error",
			moduleName:     "builder",
			phase:          "Shutdown",
			message:        "cleanup failed",
			cause:          nil,
			contextKeys:    map[string]interface{}{"temp_dir": "/tmp/build"},
			expectedString: "module error [builder.Shutdown]: cleanup failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewModuleError(tt.moduleName, tt.phase, tt.message, tt.cause)

			// Add context
			for k, v := range tt.contextKeys {
				err = err.WithContext(k, v)
			}

			// Test Error() method
			if err.Error() != tt.expectedString {
				t.Errorf("Error() = %q, want %q", err.Error(), tt.expectedString)
			}

			// Test ModuleName() method
			if err.ModuleName() != tt.moduleName {
				t.Errorf("ModuleName() = %q, want %q", err.ModuleName(), tt.moduleName)
			}

			// Test Phase() method
			if err.Phase() != tt.phase {
				t.Errorf("Phase() = %q, want %q", err.Phase(), tt.phase)
			}

			// Test Unwrap() method
			if unwrapped := err.Unwrap(); unwrapped != tt.cause {
				t.Errorf("Unwrap() = %v, want %v", unwrapped, tt.cause)
			}

			// Test Context() method
			ctx := err.Context()
			for k, v := range tt.contextKeys {
				if val, ok := ctx[k]; !ok || val != v {
					t.Errorf("Context()[%q] = %v, want %v", k, val, v)
				}
			}
		})
	}
}

// TestCoreErrorWrapping tests error wrapping and unwrapping with stdlib errors
func TestCoreErrorWrapping(t *testing.T) {
	originalErr := errors.New("original error")
	coreErr := NewCoreError("TestOp", "test failed", originalErr)

	// Test that errors.Is works
	if !errors.Is(coreErr, originalErr) {
		t.Error("errors.Is should find the original error in the chain")
	}

	// Test that errors.Unwrap works
	unwrapped := errors.Unwrap(coreErr)
	if unwrapped != originalErr {
		t.Errorf("errors.Unwrap() = %v, want %v", unwrapped, originalErr)
	}
}

// TestModuleErrorWrapping tests error wrapping and unwrapping with stdlib errors
func TestModuleErrorWrapping(t *testing.T) {
	originalErr := errors.New("original error")
	modErr := NewModuleError("testmodule", "Process", "process failed", originalErr)

	// Test that errors.Is works
	if !errors.Is(modErr, originalErr) {
		t.Error("errors.Is should find the original error in the chain")
	}

	// Test that errors.Unwrap works
	unwrapped := errors.Unwrap(modErr)
	if unwrapped != originalErr {
		t.Errorf("errors.Unwrap() = %v, want %v", unwrapped, originalErr)
	}
}

// TestCoreErrorContextIsolation tests that context is shared when using same error pointer
func TestCoreErrorContextIsolation(t *testing.T) {
	err1 := NewCoreError("TestOp", "test", nil).WithContext("key1", "value1")
	err2 := err1.WithContext("key2", "value2")

	ctx1 := err1.Context()
	ctx2 := err2.Context()

	// Both should have key1
	if ctx1["key1"] != "value1" || ctx2["key1"] != "value1" {
		t.Error("Both errors should have key1")
	}

	// Both should have key2 since err1 and err2 point to the same error
	if ctx1["key2"] != "value2" {
		t.Error("err1 should have key2 - same error instance")
	}
	if ctx2["key2"] != "value2" {
		t.Error("err2 should have key2")
	}
}

// TestModuleErrorContextIsolation tests that context is shared when using same error pointer
func TestModuleErrorContextIsolation(t *testing.T) {
	err1 := NewModuleError("mod", "Init", "test", nil).WithContext("key1", "value1")
	err2 := err1.WithContext("key2", "value2")

	ctx1 := err1.Context()
	ctx2 := err2.Context()

	// Both should have key1
	if ctx1["key1"] != "value1" || ctx2["key1"] != "value1" {
		t.Error("Both errors should have key1")
	}

	// Both should have key2 since err1 and err2 point to the same error
	if ctx1["key2"] != "value2" {
		t.Error("err1 should have key2 - same error instance")
	}
	if ctx2["key2"] != "value2" {
		t.Error("err2 should have key2")
	}
}

// TestCoreErrorNilCause tests CoreError with nil cause
func TestCoreErrorNilCause(t *testing.T) {
	err := NewCoreError("TestOp", "test message", nil)

	if err.Unwrap() != nil {
		t.Error("Unwrap() should return nil for nil cause")
	}

	expected := "core error [TestOp]: test message"
	if err.Error() != expected {
		t.Errorf("Error() = %q, want %q", err.Error(), expected)
	}
}

// TestModuleErrorNilCause tests ModuleError with nil cause
func TestModuleErrorNilCause(t *testing.T) {
	err := NewModuleError("testmod", "Process", "test message", nil)

	if err.Unwrap() != nil {
		t.Error("Unwrap() should return nil for nil cause")
	}

	expected := "module error [testmod.Process]: test message"
	if err.Error() != expected {
		t.Errorf("Error() = %q, want %q", err.Error(), expected)
	}
}

// TestCoreErrorEmptyContext tests CoreError with no context keys
func TestCoreErrorEmptyContext(t *testing.T) {
	err := NewCoreError("TestOp", "test", nil)
	ctx := err.Context()

	if len(ctx) != 0 {
		t.Errorf("Context() should return empty map, got %d keys", len(ctx))
	}
}

// TestModuleErrorEmptyContext tests ModuleError with no context keys
func TestModuleErrorEmptyContext(t *testing.T) {
	err := NewModuleError("mod", "Init", "test", nil)
	ctx := err.Context()

	if len(ctx) != 0 {
		t.Errorf("Context() should return empty map, got %d keys", len(ctx))
	}
}

// TestCoreErrorChaining tests chaining multiple CoreErrors
func TestCoreErrorChaining(t *testing.T) {
	err1 := NewCoreError("Op1", "first error", nil)
	err2 := NewCoreError("Op2", "second error", err1)
	err3 := NewCoreError("Op3", "third error", err2)

	// Should be able to unwrap through the chain
	if !errors.Is(err3, err1) {
		t.Error("errors.Is should find err1 in the chain")
	}
	if !errors.Is(err3, err2) {
		t.Error("errors.Is should find err2 in the chain")
	}
}

// TestModuleErrorChaining tests chaining multiple ModuleErrors
func TestModuleErrorChaining(t *testing.T) {
	err1 := NewModuleError("mod1", "Init", "first error", nil)
	err2 := NewModuleError("mod2", "Process", "second error", err1)
	err3 := NewModuleError("mod3", "Shutdown", "third error", err2)

	// Should be able to unwrap through the chain
	if !errors.Is(err3, err1) {
		t.Error("errors.Is should find err1 in the chain")
	}
	if !errors.Is(err3, err2) {
		t.Error("errors.Is should find err2 in the chain")
	}
}

// TestMixedErrorChaining tests chaining CoreError and ModuleError
func TestMixedErrorChaining(t *testing.T) {
	coreErr := NewCoreError("LoadConfig", "config failed", nil)
	modErr := NewModuleError("parser", "Init", "init failed", coreErr)

	// Should be able to find CoreError in ModuleError chain
	if !errors.Is(modErr, coreErr) {
		t.Error("errors.Is should find CoreError in ModuleError chain")
	}

	// Test the reverse
	stdErr := errors.New("stdlib error")
	coreErr2 := NewCoreError("Op", "op failed", stdErr)
	modErr2 := NewModuleError("mod", "Process", "process failed", coreErr2)

	if !errors.Is(modErr2, stdErr) {
		t.Error("errors.Is should find stdlib error through mixed chain")
	}
}
