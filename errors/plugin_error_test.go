package errors

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestPluginErrorCreation tests basic PluginError creation
func TestPluginErrorCreation(t *testing.T) {
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "failed to load")

	if err == nil {
		t.Fatal("NewPluginError should not return nil")
	}

	if err.PluginName() != "auth-plugin" {
		t.Errorf("expected plugin name 'auth-plugin', got '%s'", err.PluginName())
	}

	if err.Phase() != PhasePluginLoad {
		t.Errorf("expected phase PhasePluginLoad, got %v", err.Phase())
	}

	if err.Code() != ErrCodeModuleLoadFailed {
		t.Errorf("expected code ErrCodeModuleLoadFailed, got %v", err.Code())
	}

	if err.Message() != "failed to load" {
		t.Errorf("expected message 'failed to load', got '%s'", err.Message())
	}
}

// TestPluginErrorImplementsCoreError tests that PluginError implements CoreError
func TestPluginErrorImplementsCoreError(t *testing.T) {
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")

	// Test CoreError interface - PluginError implements it directly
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

// TestPluginErrorImplementsErrorWithContext tests ErrorWithContext implementation
func TestPluginErrorImplementsErrorWithContext(t *testing.T) {
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")

	// Test ErrorWithContext interface - PluginError implements it directly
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

	// Context should include plugin and phase
	if ctx["plugin"] != "auth-plugin" {
		t.Error("Context should include plugin name")
	}

	if ctx["phase"] != "load" {
		t.Error("Context should include phase")
	}
}

// TestPluginErrorFormatting tests error message formatting
func TestPluginErrorFormatting(t *testing.T) {
	tests := []struct {
		name          string
		err           *PluginError
		expectedParts []string
	}{
		{
			name: "basic error",
			err:  NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "load failed"),
			expectedParts: []string{
				"plugin=auth-plugin",
				"phase=load",
				"code=ERR_MODULE_LOAD_FAILED",
				"load failed",
			},
		},
		{
			name: "error with version and path",
			err: NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "load failed").
				WithVersion("1.2.3").
				WithPath("/plugins/auth-plugin.so"),
			expectedParts: []string{
				"plugin=auth-plugin",
				"version=1.2.3",
				"path=/plugins/auth-plugin.so",
				"load failed",
			},
		},
		{
			name: "error with dependencies",
			err: NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeDependencyFailed, "dependencies missing").
				WithDependencies([]string{"crypto", "jwt"}),
			expectedParts: []string{
				"plugin=auth-plugin",
				"dependencies=[crypto, jwt]",
				"dependencies missing",
			},
		},
		{
			name: "error with cause",
			err: NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "load failed").
				WithCause(fmt.Errorf("file not found")),
			expectedParts: []string{
				"plugin=auth-plugin",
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

// TestPluginErrorMethodChaining tests fluent API method chaining
func TestPluginErrorMethodChaining(t *testing.T) {
	cause := fmt.Errorf("original error")

	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test").
		WithCause(cause).
		WithVersion("1.2.3").
		WithPath("/plugins/auth.so").
		WithDependencies([]string{"crypto", "jwt"}).
		WithPluginContext("checksum", "abc123").
		WithCategory(CategoryExternal).
		WithRecovery(SuggestionRetry).
		WithRecoverable(true)

	// Verify all fields were set
	if err.Cause() != cause {
		t.Error("WithCause should set cause")
	}

	if err.Version() != "1.2.3" {
		t.Error("WithVersion should set version")
	}

	if err.Path() != "/plugins/auth.so" {
		t.Error("WithPath should set path")
	}

	deps := err.Dependencies()
	if len(deps) != 2 || deps[0] != "crypto" || deps[1] != "jwt" {
		t.Error("WithDependencies should set dependencies")
	}

	ctx := err.PluginContext()
	if ctx["checksum"] != "abc123" {
		t.Error("WithPluginContext should set plugin context")
	}

	if err.Category() != CategoryExternal {
		t.Error("WithCategory should set category")
	}

	if err.Recovery() != SuggestionRetry {
		t.Error("WithRecovery should set recovery")
	}

	if !err.Recoverable() {
		t.Error("WithRecoverable should set recoverable flag")
	}
}

// TestPluginErrorUnwrap tests error chain support
func TestPluginErrorUnwrap(t *testing.T) {
	cause := fmt.Errorf("root cause")
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test").
		WithCause(cause)

	// Test Unwrap returns the cause
	unwrapped := err.Unwrap()
	if unwrapped != cause {
		t.Error("Unwrap should return the original cause")
	}

	// Test errors.Unwrap works
	stdUnwrapped := errors.Unwrap(err)
	if stdUnwrapped != cause {
		t.Error("errors.Unwrap should work with PluginError")
	}

	// Test error without cause
	err2 := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")
	if err2.Unwrap() != nil {
		t.Error("Unwrap should return nil for error without cause")
	}
}

// TestPluginErrorIs tests error matching with errors.Is
func TestPluginErrorIs(t *testing.T) {
	err1 := NewPluginError("plugin1", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")
	err2 := NewPluginError("plugin2", PhasePluginExecute, ErrCodeModuleLoadFailed, "different message")

	// Same error code should match
	if !err1.Is(err2) {
		t.Error("errors with same code should match")
	}

	// Different error code should not match
	err3 := NewPluginError("plugin3", PhasePluginLoad, ErrCodeNotFound, "test")
	if err1.Is(err3) {
		t.Error("errors with different codes should not match")
	}

	// Test with errors.Is
	target := NewPluginError("any", PhasePluginLoad, ErrCodeModuleLoadFailed, "any")
	if !errors.Is(err1, target) {
		t.Error("errors.Is should work with PluginError")
	}
}

// TestPluginErrorContext tests context handling
func TestPluginErrorContext(t *testing.T) {
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test").
		WithVersion("1.2.3").
		WithPath("/plugins/auth.so").
		WithDependencies([]string{"crypto"}).
		WithPluginContext("checksum", "abc123").
		WithPluginContext("size", 1024)

	ctx := err.Context()

	// Should include plugin name and phase
	if ctx["plugin"] != "auth-plugin" {
		t.Error("Context should include plugin name")
	}

	if ctx["phase"] != "load" {
		t.Error("Context should include phase")
	}

	// Should include version and path
	if ctx["version"] != "1.2.3" {
		t.Error("Context should include version")
	}

	if ctx["path"] != "/plugins/auth.so" {
		t.Error("Context should include path")
	}

	// Should include dependencies
	deps, ok := ctx["dependencies"].([]string)
	if !ok || len(deps) != 1 || deps[0] != "crypto" {
		t.Error("Context should include dependencies")
	}

	// Should include custom context
	if ctx["checksum"] != "abc123" {
		t.Error("Context should include custom plugin context")
	}

	if ctx["size"] != 1024 {
		t.Error("Context should include custom plugin context")
	}

	// Context should be a copy (not reference)
	ctx["new_key"] = "new_value"
	ctx2 := err.Context()
	if _, ok := ctx2["new_key"]; ok {
		t.Error("Context should return a copy, not a reference")
	}
}

// TestPluginErrorDependencies tests dependency handling
func TestPluginErrorDependencies(t *testing.T) {
	deps := []string{"crypto", "jwt", "logging"}
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeDependencyFailed, "test").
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
	err2 := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")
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

// TestPluginErrorHelperFunctions tests helper constructor functions
func TestPluginErrorHelperFunctions(t *testing.T) {
	tests := []struct {
		name          string
		createFunc    func() *PluginError
		expectedPhase PluginPhase
		expectedCode  ErrorCode
		recoverable   bool
	}{
		{
			name: "NewPluginLoadError",
			createFunc: func() *PluginError {
				return NewPluginLoadError("auth", "/plugins/auth.so", "load failed")
			},
			expectedPhase: PhasePluginLoad,
			expectedCode:  ErrCodeModuleLoadFailed,
			recoverable:   false,
		},
		{
			name: "NewPluginInitError",
			createFunc: func() *PluginError {
				return NewPluginInitError("auth", "init failed")
			},
			expectedPhase: PhasePluginInit,
			expectedCode:  ErrCodeModuleLoadFailed,
			recoverable:   false,
		},
		{
			name: "NewPluginExecuteError",
			createFunc: func() *PluginError {
				return NewPluginExecuteError("auth", "execute failed")
			},
			expectedPhase: PhasePluginExecute,
			expectedCode:  ErrCodeInternal,
			recoverable:   true,
		},
		{
			name: "NewPluginUnloadError",
			createFunc: func() *PluginError {
				return NewPluginUnloadError("auth", "unload failed")
			},
			expectedPhase: PhasePluginUnload,
			expectedCode:  ErrCodeInternal,
			recoverable:   false,
		},
		{
			name: "NewPluginNotFoundError",
			createFunc: func() *PluginError {
				return NewPluginNotFoundError("auth", "/plugins")
			},
			expectedPhase: PhasePluginDiscovery,
			expectedCode:  ErrCodeModuleNotFound,
			recoverable:   true,
		},
		{
			name: "NewPluginDependencyError",
			createFunc: func() *PluginError {
				return NewPluginDependencyError("auth", []string{"crypto", "jwt"})
			},
			expectedPhase: PhasePluginValidation,
			expectedCode:  ErrCodeDependencyFailed,
			recoverable:   false,
		},
		{
			name: "NewPluginValidationError",
			createFunc: func() *PluginError {
				return NewPluginValidationError("auth", "invalid signature")
			},
			expectedPhase: PhasePluginValidation,
			expectedCode:  ErrCodeValidationFailed,
			recoverable:   false,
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

// TestWrapPluginError tests error wrapping
func TestWrapPluginError(t *testing.T) {
	cause := fmt.Errorf("original error")
	err := WrapPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "wrapper message", cause)

	if err.Cause() != cause {
		t.Error("WrapPluginError should set cause")
	}

	if err.Message() != "wrapper message" {
		t.Error("WrapPluginError should set message")
	}

	if err.PluginName() != "auth-plugin" {
		t.Error("WrapPluginError should set plugin name")
	}

	if err.Phase() != PhasePluginLoad {
		t.Error("WrapPluginError should set phase")
	}

	// Test error string includes cause
	errStr := err.Error()
	if !strings.Contains(errStr, "original error") {
		t.Error("wrapped error string should include cause")
	}
}

// TestPluginErrorPhases tests all plugin phases
func TestPluginErrorPhases(t *testing.T) {
	phases := []PluginPhase{
		PhasePluginLoad,
		PhasePluginInit,
		PhasePluginExecute,
		PhasePluginUnload,
		PhasePluginValidation,
		PhasePluginDiscovery,
	}

	for _, phase := range phases {
		t.Run(string(phase), func(t *testing.T) {
			err := NewPluginError("test-plugin", phase, ErrCodeInternal, "test message")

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

// TestPluginErrorWithContext tests WithContext method from ErrorWithContext interface
func TestPluginErrorWithContext(t *testing.T) {
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")

	// WithContext should return ErrorWithContext
	var ctxErr ErrorWithContext = err.WithContext("key", "value")

	// Should be the same error
	if pluginErr, ok := ctxErr.(*PluginError); !ok {
		t.Fatal("WithContext should return PluginError")
	} else {
		ctx := pluginErr.Context()
		if ctx["key"] != "value" {
			t.Error("context should include added key")
		}
	}

	// Test chaining multiple WithContext calls
	err2 := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test").
		WithContext("key1", "value1").(*PluginError).
		WithContext("key2", "value2").(*PluginError)

	ctx := err2.Context()
	if ctx["key1"] != "value1" || ctx["key2"] != "value2" {
		t.Error("chained WithContext should add all values")
	}
}

// TestPluginErrorPluginContext tests PluginContext method
func TestPluginErrorPluginContext(t *testing.T) {
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test").
		WithPluginContext("checksum", "abc123").
		WithPluginContext("size", 1024)

	ctx := err.PluginContext()

	if ctx["checksum"] != "abc123" {
		t.Error("plugin context should include checksum")
	}

	if ctx["size"] != 1024 {
		t.Error("plugin context should include size")
	}

	// PluginContext should be a copy
	ctx["new_key"] = "new_value"
	ctx2 := err.PluginContext()
	if _, ok := ctx2["new_key"]; ok {
		t.Error("PluginContext should return a copy")
	}

	// Test empty plugin context
	err2 := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")
	emptyCtx := err2.PluginContext()
	if emptyCtx == nil {
		t.Fatal("PluginContext should not return nil")
	}
	if len(emptyCtx) != 0 {
		t.Error("empty plugin context should have length 0")
	}
}

// TestPluginErrorInterfaceComposition tests interface hierarchy
func TestPluginErrorInterfaceComposition(t *testing.T) {
	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")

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

// TestPluginErrorWithErrorsAs tests compatibility with errors.As
func TestPluginErrorWithErrorsAs(t *testing.T) {
	cause := fmt.Errorf("root cause")
	wrapped := WrapPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "wrapped", cause)

	// Test errors.As with PluginError
	var pluginErr *PluginError
	if !errors.As(wrapped, &pluginErr) {
		t.Fatal("errors.As should work with PluginError")
	}

	if pluginErr.PluginName() != "auth-plugin" {
		t.Error("errors.As should extract correct PluginError")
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

// TestPluginLoadErrorDetails tests NewPluginLoadError details
func TestPluginLoadErrorDetails(t *testing.T) {
	err := NewPluginLoadError("auth-plugin", "/plugins/auth.so", "file not found")

	// Should have correct path
	if err.Path() != "/plugins/auth.so" {
		t.Error("load error should have path set")
	}

	// Should have correct phase
	if err.Phase() != PhasePluginLoad {
		t.Error("load error should have PhasePluginLoad")
	}

	// Should not be recoverable
	if err.Recoverable() {
		t.Error("load error should not be recoverable")
	}
}

// TestPluginNotFoundErrorDetails tests NewPluginNotFoundError details
func TestPluginNotFoundErrorDetails(t *testing.T) {
	err := NewPluginNotFoundError("auth-plugin", "/plugins")

	// Should have search_path in context
	ctx := err.PluginContext()
	if ctx["search_path"] != "/plugins" {
		t.Error("plugin context should include search_path")
	}

	// Should have correct code
	if err.Code() != ErrCodeModuleNotFound {
		t.Error("not found error should have ErrCodeModuleNotFound")
	}

	// Should be recoverable
	if !err.Recoverable() {
		t.Error("not found error should be recoverable")
	}
}

// TestPluginDependencyErrorDetails tests NewPluginDependencyError details
func TestPluginDependencyErrorDetails(t *testing.T) {
	missingDeps := []string{"crypto", "jwt", "logging"}
	err := NewPluginDependencyError("auth-plugin", missingDeps)

	// Should have correct dependencies
	deps := err.Dependencies()
	if len(deps) != 3 {
		t.Errorf("expected 3 dependencies, got %d", len(deps))
	}

	// Error message should mention missing dependencies
	errStr := err.Error()
	if !strings.Contains(errStr, "crypto") || !strings.Contains(errStr, "jwt") {
		t.Error("error message should mention missing dependencies")
	}

	// Should have correct code
	if err.Code() != ErrCodeDependencyFailed {
		t.Error("dependency error should have ErrCodeDependencyFailed")
	}

	// Should have correct phase
	if err.Phase() != PhasePluginValidation {
		t.Error("dependency error should have PhasePluginValidation")
	}
}

// TestPluginErrorComponent tests the Component() method
func TestPluginErrorComponent(t *testing.T) {
	err := NewPluginError("my-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")

	component := err.Component()
	if component != "my-plugin" {
		t.Errorf("Component() should return plugin name, got %s", component)
	}
}

// TestPluginErrorSeverity tests the Severity() method
func TestPluginErrorSeverity(t *testing.T) {
	err := NewPluginError("my-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")

	severity := err.Severity()
	if severity != SeverityError {
		t.Errorf("Severity() should return SeverityError, got %s", severity)
	}
}

// TestPluginErrorWithContextNilMap tests WithContext with nil pluginContext
func TestPluginErrorWithContextNilMap(t *testing.T) {
	err := NewPluginError("test", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")
	err.pluginContext = nil

	result := err.WithContext("key", "value")

	if result == nil {
		t.Errorf("WithContext should return non-nil")
	}

	ctx := result.Context()
	if ctx["key"] != "value" {
		t.Errorf("WithContext should initialize nil map")
	}
}

// TestPluginErrorWithPluginContextNilMap tests WithPluginContext with nil map
func TestPluginErrorWithPluginContextNilMap(t *testing.T) {
	err := NewPluginError("test", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")
	err.pluginContext = nil

	result := err.WithPluginContext("key", "value")

	if result == nil {
		t.Errorf("WithPluginContext should return non-nil")
	}

	ctx := result.PluginContext()
	if ctx["key"] != "value" {
		t.Errorf("WithPluginContext should initialize nil map")
	}
}

// TestPluginErrorPluginContextNilMap tests PluginContext() with nil map
func TestPluginErrorPluginContextNilMap(t *testing.T) {
	err := NewPluginError("test", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")
	err.pluginContext = nil

	ctx := err.PluginContext()
	if ctx == nil {
		t.Errorf("PluginContext() should return empty map, not nil")
	}
	if len(ctx) != 0 {
		t.Errorf("PluginContext() should return empty map")
	}
}

// TestPluginErrorIsWithNonPluginError tests Is() with non-PluginError
func TestPluginErrorIsWithNonPluginError(t *testing.T) {
	err := NewPluginError("test", PhasePluginLoad, ErrCodeModuleLoadFailed, "test")

	stdErr := fmt.Errorf("standard error")
	if err.Is(stdErr) {
		t.Errorf("Is() should not match standard error")
	}
}
