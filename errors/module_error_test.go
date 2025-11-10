package errors

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestModuleErrorCreation tests basic ModuleError creation
func TestModuleErrorCreation(t *testing.T) {
	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "failed to initialize")

	if err == nil {
		t.Fatal("NewModuleError should not return nil")
	}

	if err.ModuleName() != "parser" {
		t.Errorf("expected module name 'parser', got '%s'", err.ModuleName())
	}

	if err.Phase() != PhaseInit {
		t.Errorf("expected phase PhaseInit, got %v", err.Phase())
	}

	if err.Code() != ErrCodeModuleLoadFailed {
		t.Errorf("expected code ErrCodeModuleLoadFailed, got %v", err.Code())
	}

	if err.Message() != "failed to initialize" {
		t.Errorf("expected message 'failed to initialize', got '%s'", err.Message())
	}
}

// TestModuleErrorImplementsCoreError tests that ModuleError implements CoreError
func TestModuleErrorImplementsCoreError(t *testing.T) {
	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test")

	// Test CoreError interface - ModuleError implements it directly
	var coreErr CoreError = err

	// Test CoreError methods
	if coreErr.Error() == "" {
		t.Error("Error() should return non-empty string")
	}

	if coreErr.Code() != ErrCodeModuleLoadFailed {
		t.Error("Code() should return correct error code")
	}

	if coreErr.Message() != "test" {
		t.Error("Message() should return correct message")
	}

	if coreErr.Unwrap() != nil {
		t.Error("Unwrap() should return nil for error without cause")
	}
}

// TestModuleErrorImplementsErrorWithContext tests ErrorWithContext implementation
func TestModuleErrorImplementsErrorWithContext(t *testing.T) {
	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test")

	// Test ErrorWithContext interface - ModuleError implements it directly
	var ctxErr ErrorWithContext = err

	// Test ErrorWithContext methods
	category := ctxErr.Category()
	if category == "" {
		t.Error("Category() should return non-empty category")
	}

	recovery := ctxErr.Recovery()
	if recovery == "" {
		t.Error("Recovery() should return non-empty suggestion")
	}

	ctx := ctxErr.Context()
	if ctx == nil {
		t.Error("Context() should return non-nil map")
	}

	// Context should include module and phase
	if ctx["module"] != "parser" {
		t.Error("Context should include module name")
	}

	if ctx["phase"] != "init" {
		t.Error("Context should include phase")
	}
}

// TestModuleErrorFormatting tests error message formatting
func TestModuleErrorFormatting(t *testing.T) {
	tests := []struct {
		name          string
		err           *ModuleError
		expectedParts []string
	}{
		{
			name: "basic error",
			err:  NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "config not found"),
			expectedParts: []string{
				"module=parser",
				"phase=init",
				"code=ERR_MODULE_LOAD_FAILED",
				"config not found",
			},
		},
		{
			name: "error with dependencies",
			err: NewModuleError("generator", PhaseProcess, ErrCodeDependencyFailed, "dependencies failed").
				WithDependencies([]string{"parser", "template"}),
			expectedParts: []string{
				"module=generator",
				"phase=process",
				"dependencies=[parser, template]",
				"dependencies failed",
			},
		},
		{
			name: "error with cause",
			err: NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "init failed").
				WithCause(fmt.Errorf("file not found")),
			expectedParts: []string{
				"module=parser",
				"cause: file not found",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errStr := tt.err.Error()

			for _, part := range tt.expectedParts {
				if !strings.Contains(errStr, part) {
					t.Errorf("error string should contain '%s', got: %s", part, errStr)
				}
			}
		})
	}
}

// TestModuleErrorMethodChaining tests fluent API method chaining
func TestModuleErrorMethodChaining(t *testing.T) {
	cause := fmt.Errorf("original error")

	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test").
		WithCause(cause).
		WithDependencies([]string{"config", "logger"}).
		WithModuleContext("file", "/etc/config.yaml").
		WithCategory(CategoryConfiguration).
		WithRecovery(SuggestionRetry).
		WithRecoverable(true)

	// Verify all fields were set
	if err.Cause() != cause {
		t.Error("WithCause should set cause")
	}

	deps := err.Dependencies()
	if len(deps) != 2 || deps[0] != "config" || deps[1] != "logger" {
		t.Error("WithDependencies should set dependencies")
	}

	ctx := err.ModuleContext()
	if ctx["file"] != "/etc/config.yaml" {
		t.Error("WithModuleContext should set module context")
	}

	if err.Category() != CategoryConfiguration {
		t.Error("WithCategory should set category")
	}

	if err.Recovery() != SuggestionRetry {
		t.Error("WithRecovery should set recovery")
	}

	if !err.Recoverable() {
		t.Error("WithRecoverable should set recoverable flag")
	}
}

// TestModuleErrorUnwrap tests error chain support
func TestModuleErrorUnwrap(t *testing.T) {
	cause := fmt.Errorf("root cause")
	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test").
		WithCause(cause)

	// Test Unwrap returns the cause
	unwrapped := err.Unwrap()
	if unwrapped != cause {
		t.Error("Unwrap should return the original cause")
	}

	// Test errors.Unwrap works
	stdUnwrapped := errors.Unwrap(err)
	if stdUnwrapped != cause {
		t.Error("errors.Unwrap should work with ModuleError")
	}

	// Test error without cause
	err2 := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test")
	if err2.Unwrap() != nil {
		t.Error("Unwrap should return nil for error without cause")
	}
}

// TestModuleErrorIs tests error matching with errors.Is
func TestModuleErrorIs(t *testing.T) {
	err1 := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test")
	err2 := NewModuleError("template", PhaseProcess, ErrCodeModuleLoadFailed, "different message")

	// Same error code should match
	if !err1.Is(err2) {
		t.Error("errors with same code should match")
	}

	// Different error code should not match
	err3 := NewModuleError("parser", PhaseInit, ErrCodeNotFound, "test")
	if err1.Is(err3) {
		t.Error("errors with different codes should not match")
	}

	// Test with errors.Is
	target := NewModuleError("any", PhaseInit, ErrCodeModuleLoadFailed, "any")
	if !errors.Is(err1, target) {
		t.Error("errors.Is should work with ModuleError")
	}
}

// TestModuleErrorContext tests context handling
func TestModuleErrorContext(t *testing.T) {
	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test").
		WithModuleContext("config_path", "/etc/config.yaml").
		WithModuleContext("attempt", 3)

	ctx := err.Context()

	// Should include module name and phase
	if ctx["module"] != "parser" {
		t.Error("Context should include module name")
	}

	if ctx["phase"] != "init" {
		t.Error("Context should include phase")
	}

	// Should include custom context
	if ctx["config_path"] != "/etc/config.yaml" {
		t.Error("Context should include custom module context")
	}

	if ctx["attempt"] != 3 {
		t.Error("Context should include custom module context")
	}

	// Context should be a copy (not reference)
	ctx["new_key"] = "new_value"
	ctx2 := err.Context()
	if _, ok := ctx2["new_key"]; ok {
		t.Error("Context should return a copy, not a reference")
	}
}

// TestModuleErrorDependencies tests dependency handling
func TestModuleErrorDependencies(t *testing.T) {
	deps := []string{"parser", "template", "generator"}
	err := NewModuleError("builder", PhaseInit, ErrCodeDependencyFailed, "test").
		WithDependencies(deps)

	retrievedDeps := err.Dependencies()

	// Should have correct length
	if len(retrievedDeps) != 3 {
		t.Errorf("expected 3 dependencies, got %d", len(retrievedDeps))
	}

	// Should contain all dependencies
	for i, dep := range deps {
		if retrievedDeps[i] != dep {
			t.Errorf("expected dependency '%s' at index %d, got '%s'", dep, i, retrievedDeps[i])
		}
	}

	// Dependencies should be a copy (not reference)
	retrievedDeps[0] = "modified"
	deps2 := err.Dependencies()
	if deps2[0] == "modified" {
		t.Error("Dependencies should return a copy, not a reference")
	}

	// Test error without dependencies
	err2 := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test")
	if len(err2.Dependencies()) != 0 {
		t.Error("error without dependencies should return empty slice")
	}

	// Test dependencies in context
	ctx := err.Context()
	ctxDeps, ok := ctx["dependencies"].([]string)
	if !ok {
		t.Fatal("context should include dependencies")
	}
	if len(ctxDeps) != 3 {
		t.Error("context dependencies should have correct length")
	}
}

// TestModuleErrorHelperFunctions tests helper constructor functions
func TestModuleErrorHelperFunctions(t *testing.T) {
	tests := []struct {
		name          string
		createFunc    func() *ModuleError
		expectedPhase ModulePhase
		expectedCode  ErrorCode
		recoverable   bool
	}{
		{
			name:          "NewModuleInitError",
			createFunc:    func() *ModuleError { return NewModuleInitError("parser", "init failed") },
			expectedPhase: PhaseInit,
			expectedCode:  ErrCodeModuleLoadFailed,
			recoverable:   false,
		},
		{
			name:          "NewModuleProcessError",
			createFunc:    func() *ModuleError { return NewModuleProcessError("parser", "process failed") },
			expectedPhase: PhaseProcess,
			expectedCode:  ErrCodeInternal,
			recoverable:   true,
		},
		{
			name:          "NewModuleShutdownError",
			createFunc:    func() *ModuleError { return NewModuleShutdownError("parser", "shutdown failed") },
			expectedPhase: PhaseShutdown,
			expectedCode:  ErrCodeInternal,
			recoverable:   false,
		},
		{
			name: "NewModuleDependencyError",
			createFunc: func() *ModuleError {
				return NewModuleDependencyError("builder", []string{"parser", "template"})
			},
			expectedPhase: PhaseValidation,
			expectedCode:  ErrCodeDependencyFailed,
			recoverable:   false,
		},
		{
			name:          "NewModuleNotFoundError",
			createFunc:    func() *ModuleError { return NewModuleNotFoundError("parser") },
			expectedPhase: PhaseRegistration,
			expectedCode:  ErrCodeModuleNotFound,
			recoverable:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.createFunc()

			if err.Phase() != tt.expectedPhase {
				t.Errorf("expected phase %v, got %v", tt.expectedPhase, err.Phase())
			}

			if err.Code() != tt.expectedCode {
				t.Errorf("expected code %v, got %v", tt.expectedCode, err.Code())
			}

			if err.Recoverable() != tt.recoverable {
				t.Errorf("expected recoverable %v, got %v", tt.recoverable, err.Recoverable())
			}
		})
	}
}

// TestWrapModuleError tests error wrapping
func TestWrapModuleError(t *testing.T) {
	cause := fmt.Errorf("original error")
	err := WrapModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "wrapper message", cause)

	if err.Cause() != cause {
		t.Error("WrapModuleError should set cause")
	}

	if err.Message() != "wrapper message" {
		t.Error("WrapModuleError should set message")
	}

	if err.ModuleName() != "parser" {
		t.Error("WrapModuleError should set module name")
	}

	if err.Phase() != PhaseInit {
		t.Error("WrapModuleError should set phase")
	}

	// Test error string includes cause
	errStr := err.Error()
	if !strings.Contains(errStr, "original error") {
		t.Error("wrapped error string should include cause")
	}
}

// TestModuleErrorPhases tests all module phases
func TestModuleErrorPhases(t *testing.T) {
	phases := []ModulePhase{
		PhaseInit,
		PhaseProcess,
		PhaseShutdown,
		PhaseRegistration,
		PhaseValidation,
	}

	for _, phase := range phases {
		t.Run(string(phase), func(t *testing.T) {
			err := NewModuleError("test", phase, ErrCodeInternal, "test message")

			if err.Phase() != phase {
				t.Errorf("expected phase %v, got %v", phase, err.Phase())
			}

			// Phase should be in error string
			if !strings.Contains(err.Error(), fmt.Sprintf("phase=%s", phase)) {
				t.Errorf("error string should contain phase=%s", phase)
			}

			// Phase should be in context
			ctx := err.Context()
			if ctx["phase"] != string(phase) {
				t.Error("context should include phase")
			}
		})
	}
}

// TestModuleErrorWithContext tests WithContext method from ErrorWithContext interface
func TestModuleErrorWithContext(t *testing.T) {
	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test")

	// WithContext should return ErrorWithContext
	var ctxErr ErrorWithContext = err.WithContext("key", "value")

	// Should be the same error
	if moduleErr, ok := ctxErr.(*ModuleError); !ok {
		t.Fatal("WithContext should return ModuleError")
	} else {
		ctx := moduleErr.Context()
		if ctx["key"] != "value" {
			t.Error("context should include added key")
		}
	}

	// Test chaining multiple WithContext calls
	err2 := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test").
		WithContext("key1", "value1").(*ModuleError).
		WithContext("key2", "value2").(*ModuleError)

	ctx := err2.Context()
	if ctx["key1"] != "value1" || ctx["key2"] != "value2" {
		t.Error("chained WithContext should add all values")
	}
}

// TestModuleErrorModuleContext tests ModuleContext method
func TestModuleErrorModuleContext(t *testing.T) {
	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test").
		WithModuleContext("file", "/etc/config.yaml").
		WithModuleContext("line", 42)

	ctx := err.ModuleContext()

	if ctx["file"] != "/etc/config.yaml" {
		t.Error("module context should include file")
	}

	if ctx["line"] != 42 {
		t.Error("module context should include line")
	}

	// ModuleContext should be a copy
	ctx["new_key"] = "new_value"
	ctx2 := err.ModuleContext()
	if _, ok := ctx2["new_key"]; ok {
		t.Error("ModuleContext should return a copy")
	}

	// Test empty module context
	err2 := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test")
	emptyCtx := err2.ModuleContext()
	if emptyCtx == nil {
		t.Fatal("ModuleContext should not return nil")
	}
	if len(emptyCtx) != 0 {
		t.Error("empty module context should have length 0")
	}
}

// TestModuleErrorInterfaceComposition tests interface hierarchy
func TestModuleErrorInterfaceComposition(t *testing.T) {
	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "test")

	// Should implement standard error
	var stdErr error = err
	if stdErr.Error() == "" {
		t.Error("should implement error interface")
	}

	// Should implement CoreError
	var coreErr CoreError = err
	if coreErr.Code() == "" {
		t.Error("should implement CoreError interface")
	}

	// Should implement ErrorWithContext (which extends CoreError)
	var ctxErr ErrorWithContext = err
	if ctxErr.Code() != coreErr.Code() {
		t.Error("ErrorWithContext should extend CoreError")
	}

	// ErrorWithContext adds additional methods
	if ctxErr.Category() == "" {
		t.Error("ErrorWithContext should provide Category()")
	}
	if ctxErr.Recovery() == "" {
		t.Error("ErrorWithContext should provide Recovery()")
	}
}

// TestModuleErrorWithErrorsAs tests compatibility with errors.As
func TestModuleErrorWithErrorsAs(t *testing.T) {
	cause := fmt.Errorf("root cause")
	wrapped := WrapModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "wrapped", cause)

	// Test errors.As with ModuleError
	var moduleErr *ModuleError
	if !errors.As(wrapped, &moduleErr) {
		t.Fatal("errors.As should work with ModuleError")
	}

	if moduleErr.ModuleName() != "parser" {
		t.Error("errors.As should extract correct ModuleError")
	}

	// Test errors.As with CoreError interface
	var coreErr CoreError
	if !errors.As(wrapped, &coreErr) {
		t.Fatal("errors.As should work with CoreError interface")
	}

	if coreErr.Code() != ErrCodeModuleLoadFailed {
		t.Error("errors.As should extract correct CoreError")
	}
}

// TestModuleDependencyErrorDetails tests NewModuleDependencyError details
func TestModuleDependencyErrorDetails(t *testing.T) {
	missingDeps := []string{"parser", "template", "generator"}
	err := NewModuleDependencyError("builder", missingDeps)

	// Should have correct dependencies
	deps := err.Dependencies()
	if len(deps) != 3 {
		t.Errorf("expected 3 dependencies, got %d", len(deps))
	}

	// Error message should mention missing dependencies
	errStr := err.Error()
	if !strings.Contains(errStr, "parser") || !strings.Contains(errStr, "template") {
		t.Error("error message should mention missing dependencies")
	}

	// Should have correct code
	if err.Code() != ErrCodeDependencyFailed {
		t.Error("dependency error should have ErrCodeDependencyFailed")
	}

	// Should have correct phase
	if err.Phase() != PhaseValidation {
		t.Error("dependency error should have PhaseValidation")
	}
}

// TestModuleErrorComponent tests the Component() method
func TestModuleErrorComponent(t *testing.T) {
	err := NewModuleError("my-module", PhaseInit, ErrCodeModuleLoadFailed, "test")

	component := err.Component()
	if component != "my-module" {
		t.Errorf("Component() should return module name, got %s", component)
	}
}

// TestModuleErrorSeverity tests the Severity() method
func TestModuleErrorSeverity(t *testing.T) {
	err := NewModuleError("my-module", PhaseInit, ErrCodeModuleLoadFailed, "test")

	severity := err.Severity()
	if severity != SeverityError {
		t.Errorf("Severity() should return SeverityError, got %s", severity)
	}
}

// TestModuleErrorWithContextNilMap tests WithContext with nil moduleContext
func TestModuleErrorWithContextNilMap(t *testing.T) {
	err := NewModuleError("test", PhaseInit, ErrCodeModuleLoadFailed, "test")
	err.moduleContext = nil

	result := err.WithContext("key", "value")

	if result == nil {
		t.Errorf("WithContext should return non-nil")
	}

	ctx := result.Context()
	if ctx["key"] != "value" {
		t.Errorf("WithContext should initialize nil map")
	}
}

// TestModuleErrorWithModuleContextNilMap tests WithModuleContext with nil map
func TestModuleErrorWithModuleContextNilMap(t *testing.T) {
	err := NewModuleError("test", PhaseInit, ErrCodeModuleLoadFailed, "test")
	err.moduleContext = nil

	result := err.WithModuleContext("key", "value")

	if result == nil {
		t.Errorf("WithModuleContext should return non-nil")
	}

	ctx := result.ModuleContext()
	if ctx["key"] != "value" {
		t.Errorf("WithModuleContext should initialize nil map")
	}
}

// TestModuleErrorModuleContextNilMap tests ModuleContext() with nil map
func TestModuleErrorModuleContextNilMap(t *testing.T) {
	err := NewModuleError("test", PhaseInit, ErrCodeModuleLoadFailed, "test")
	err.moduleContext = nil

	ctx := err.ModuleContext()
	if ctx == nil {
		t.Errorf("ModuleContext() should return empty map, not nil")
	}
	if len(ctx) != 0 {
		t.Errorf("ModuleContext() should return empty map")
	}
}

// TestModuleErrorIsWithNonModuleError tests Is() with non-ModuleError
func TestModuleErrorIsWithNonModuleError(t *testing.T) {
	err := NewModuleError("test", PhaseInit, ErrCodeModuleLoadFailed, "test")

	stdErr := fmt.Errorf("standard error")
	if err.Is(stdErr) {
		t.Errorf("Is() should not match standard error")
	}
}
