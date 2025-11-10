package errors

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestConfigErrorCreation tests basic ConfigError creation
func TestConfigErrorCreation(t *testing.T) {
	err := NewConfigError("database.host", ErrorTypeMissing, "database host is required")

	if err == nil {
		t.Fatal("NewConfigError should not return nil")
	}

	if err.ConfigKey() != "database.host" {
		t.Errorf("expected config key 'database.host', got '%s'", err.ConfigKey())
	}

	if err.ErrorType() != ErrorTypeMissing {
		t.Errorf("expected error type ErrorTypeMissing, got %v", err.ErrorType())
	}

	if err.Code() != ErrCodeInvalidConfig {
		t.Errorf("expected code ErrCodeInvalidConfig, got %v", err.Code())
	}

	if err.Message() != "database host is required" {
		t.Errorf("expected message 'database host is required', got '%s'", err.Message())
	}
}

// TestConfigErrorImplementsCoreError tests that ConfigError implements CoreError
func TestConfigErrorImplementsCoreError(t *testing.T) {
	err := NewConfigError("test.key", ErrorTypeInvalid, "test")

	// Test CoreError interface - ConfigError implements it directly
	var coreErr CoreError = err

	// Test CoreError methods
	if coreErr.Error() == "" {
		t.Error("Error() should return non-empty string")
	}

	if coreErr.Code() != ErrCodeInvalidConfig {
		t.Error("Code() should return correct error code")
	}

	if coreErr.Message() != "test" {
		t.Error("Message() should return correct message")
	}

	if coreErr.Unwrap() != nil {
		t.Error("Unwrap() should return nil for error without cause")
	}
}

// TestConfigErrorImplementsErrorWithContext tests ErrorWithContext implementation
func TestConfigErrorImplementsErrorWithContext(t *testing.T) {
	err := NewConfigError("test.key", ErrorTypeInvalid, "test")

	// Test ErrorWithContext interface - ConfigError implements it directly
	var ctxErr ErrorWithContext = err

	// Test ErrorWithContext methods
	category := ctxErr.Category()
	if category != CategoryConfiguration {
		t.Error("Category() should return CategoryConfiguration")
	}

	recovery := ctxErr.Recovery()
	if recovery == "" {
		t.Error("Recovery() should return non-empty suggestion")
	}

	ctx := ctxErr.Context()
	if ctx == nil {
		t.Error("Context() should return non-nil map")
	}

	// Context should include config_key and error_type
	if ctx["config_key"] != "test.key" {
		t.Error("Context should include config_key")
	}

	if ctx["error_type"] != "invalid" {
		t.Error("Context should include error_type")
	}
}

// TestConfigErrorFormatting tests error message formatting
func TestConfigErrorFormatting(t *testing.T) {
	tests := []struct {
		name          string
		err           *ConfigError
		expectedParts []string
	}{
		{
			name: "basic error",
			err:  NewConfigError("database.host", ErrorTypeMissing, "host is required"),
			expectedParts: []string{
				"config_key=database.host",
				"error_type=missing",
				"host is required",
			},
		},
		{
			name: "error with source",
			err: NewConfigError("database.port", ErrorTypeInvalid, "port must be numeric").
				WithSource(SourceFile, "/etc/gometa/config.yaml"),
			expectedParts: []string{
				"config_key=database.port",
				"source=file (/etc/gometa/config.yaml)",
				"port must be numeric",
			},
		},
		{
			name: "error with expected and actual",
			err: NewConfigError("timeout", ErrorTypeTypeMismatch, "type mismatch").
				WithExpected("int").
				WithActual("string"),
			expectedParts: []string{
				"config_key=timeout",
				"expected=int",
				"actual=string",
				"type mismatch",
			},
		},
		{
			name: "error with cause",
			err: NewConfigError("database.url", ErrorTypeParsing, "parse failed").
				WithCause(fmt.Errorf("invalid URL format")),
			expectedParts: []string{
				"config_key=database.url",
				"cause: invalid URL format",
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

// TestConfigErrorMethodChaining tests fluent API method chaining
func TestConfigErrorMethodChaining(t *testing.T) {
	cause := fmt.Errorf("original error")

	err := NewConfigError("database.host", ErrorTypeMissing, "test").
		WithCause(cause).
		WithSource(SourceFile, "/etc/config.yaml").
		WithExpected("string").
		WithActual("null").
		WithConfigContext("line", 42).
		WithCategory(CategoryConfiguration).
		WithRecovery(SuggestionRetry).
		WithRecoverable(true).
		WithCode(ErrCodeValidationFailed)

	// Verify all fields were set
	if err.Cause() != cause {
		t.Error("WithCause should set cause")
	}

	if err.Source() != SourceFile {
		t.Error("WithSource should set source")
	}

	if err.SourcePath() != "/etc/config.yaml" {
		t.Error("WithSource should set source path")
	}

	if err.Expected() != "string" {
		t.Error("WithExpected should set expected value")
	}

	if err.Actual() != "null" {
		t.Error("WithActual should set actual value")
	}

	ctx := err.ConfigContext()
	if ctx["line"] != 42 {
		t.Error("WithConfigContext should set config context")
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

	if err.Code() != ErrCodeValidationFailed {
		t.Error("WithCode should set error code")
	}
}

// TestConfigErrorUnwrap tests error chain support
func TestConfigErrorUnwrap(t *testing.T) {
	cause := fmt.Errorf("root cause")
	err := NewConfigError("test.key", ErrorTypeInvalid, "test").
		WithCause(cause)

	// Test Unwrap returns the cause
	unwrapped := err.Unwrap()
	if unwrapped != cause {
		t.Error("Unwrap should return the original cause")
	}

	// Test errors.Unwrap works
	stdUnwrapped := errors.Unwrap(err)
	if stdUnwrapped != cause {
		t.Error("errors.Unwrap should work with ConfigError")
	}

	// Test error without cause
	err2 := NewConfigError("test.key", ErrorTypeInvalid, "test")
	if err2.Unwrap() != nil {
		t.Error("Unwrap should return nil for error without cause")
	}
}

// TestConfigErrorIs tests error matching with errors.Is
func TestConfigErrorIs(t *testing.T) {
	err1 := NewConfigError("key1", ErrorTypeMissing, "test")
	err2 := NewConfigError("key2", ErrorTypeInvalid, "different message")

	// Same error code should match
	if !err1.Is(err2) {
		t.Error("errors with same code should match")
	}

	// Different error code should not match
	err3 := NewConfigError("key3", ErrorTypeInvalid, "test").WithCode(ErrCodeNotFound)
	if err1.Is(err3) {
		t.Error("errors with different codes should not match")
	}

	// Test with errors.Is
	target := NewConfigError("any", ErrorTypeMissing, "any")
	if !errors.Is(err1, target) {
		t.Error("errors.Is should work with ConfigError")
	}
}

// TestConfigErrorContext tests context handling
func TestConfigErrorContext(t *testing.T) {
	err := NewConfigError("database.host", ErrorTypeMissing, "test").
		WithSource(SourceFile, "/etc/config.yaml").
		WithExpected("string").
		WithActual("null").
		WithConfigContext("line", 42).
		WithConfigContext("column", 10)

	ctx := err.Context()

	// Should include config_key and error_type
	if ctx["config_key"] != "database.host" {
		t.Error("Context should include config_key")
	}

	if ctx["error_type"] != "missing" {
		t.Error("Context should include error_type")
	}

	// Should include source information
	if ctx["source"] != "file" {
		t.Error("Context should include source")
	}

	if ctx["source_path"] != "/etc/config.yaml" {
		t.Error("Context should include source_path")
	}

	// Should include expected and actual
	if ctx["expected"] != "string" {
		t.Error("Context should include expected")
	}

	if ctx["actual"] != "null" {
		t.Error("Context should include actual")
	}

	// Should include custom context
	if ctx["line"] != 42 {
		t.Error("Context should include custom config context")
	}

	if ctx["column"] != 10 {
		t.Error("Context should include custom config context")
	}

	// Context should be a copy (not reference)
	ctx["new_key"] = "new_value"
	ctx2 := err.Context()
	if _, ok := ctx2["new_key"]; ok {
		t.Error("Context should return a copy, not a reference")
	}
}

// TestConfigErrorSources tests configuration source handling
func TestConfigErrorSources(t *testing.T) {
	sources := []struct {
		source ConfigSource
		path   string
	}{
		{SourceFile, "/etc/gometa/config.yaml"},
		{SourceEnv, "GOMETA_DATABASE_HOST"},
		{SourceCLI, "--database-host"},
		{SourceDefault, ""},
		{SourceUnknown, ""},
	}

	for _, src := range sources {
		t.Run(string(src.source), func(t *testing.T) {
			err := NewConfigError("test.key", ErrorTypeInvalid, "test").
				WithSource(src.source, src.path)

			if err.Source() != src.source {
				t.Errorf("expected source %v, got %v", src.source, err.Source())
			}

			if err.SourcePath() != src.path {
				t.Errorf("expected source path '%s', got '%s'", src.path, err.SourcePath())
			}

			// Source should be in context
			ctx := err.Context()
			if src.source != SourceUnknown {
				if ctx["source"] != string(src.source) {
					t.Error("context should include source")
				}
			}

			if src.path != "" {
				if ctx["source_path"] != src.path {
					t.Error("context should include source_path")
				}
			}
		})
	}
}

// TestConfigErrorHelperFunctions tests helper constructor functions
func TestConfigErrorHelperFunctions(t *testing.T) {
	tests := []struct {
		name         string
		createFunc   func() *ConfigError
		expectedType ConfigErrorType
		recoverable  bool
	}{
		{
			name:         "NewMissingConfigError",
			createFunc:   func() *ConfigError { return NewMissingConfigError("database.host") },
			expectedType: ErrorTypeMissing,
			recoverable:  false,
		},
		{
			name:         "NewInvalidConfigError",
			createFunc:   func() *ConfigError { return NewInvalidConfigError("port", "must be > 0") },
			expectedType: ErrorTypeInvalid,
			recoverable:  false,
		},
		{
			name:         "NewTypeMismatchConfigError",
			createFunc:   func() *ConfigError { return NewTypeMismatchConfigError("timeout", "int", "string") },
			expectedType: ErrorTypeTypeMismatch,
			recoverable:  false,
		},
		{
			name:         "NewValidationConfigError",
			createFunc:   func() *ConfigError { return NewValidationConfigError("email", "invalid format") },
			expectedType: ErrorTypeValidation,
			recoverable:  false,
		},
		{
			name:         "NewParsingConfigError",
			createFunc:   func() *ConfigError { return NewParsingConfigError("/etc/config.yaml", "syntax error") },
			expectedType: ErrorTypeParsing,
			recoverable:  false,
		},
		{
			name:         "NewConflictConfigError",
			createFunc:   func() *ConfigError { return NewConflictConfigError("key1", "key2", "both set") },
			expectedType: ErrorTypeConflict,
			recoverable:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.createFunc()

			if err.ErrorType() != tt.expectedType {
				t.Errorf("expected error type %v, got %v", tt.expectedType, err.ErrorType())
			}

			if err.Recoverable() != tt.recoverable {
				t.Errorf("expected recoverable %v, got %v", tt.recoverable, err.Recoverable())
			}
		})
	}
}

// TestWrapConfigError tests error wrapping
func TestWrapConfigError(t *testing.T) {
	cause := fmt.Errorf("original error")
	err := WrapConfigError("database.host", ErrorTypeParsing, "wrapper message", cause)

	if err.Cause() != cause {
		t.Error("WrapConfigError should set cause")
	}

	if err.Message() != "wrapper message" {
		t.Error("WrapConfigError should set message")
	}

	if err.ConfigKey() != "database.host" {
		t.Error("WrapConfigError should set config key")
	}

	if err.ErrorType() != ErrorTypeParsing {
		t.Error("WrapConfigError should set error type")
	}

	// Test error string includes cause
	errStr := err.Error()
	if !strings.Contains(errStr, "original error") {
		t.Error("wrapped error string should include cause")
	}
}

// TestConfigErrorTypes tests all configuration error types
func TestConfigErrorTypes(t *testing.T) {
	errorTypes := []ConfigErrorType{
		ErrorTypeMissing,
		ErrorTypeInvalid,
		ErrorTypeTypeMismatch,
		ErrorTypeValidation,
		ErrorTypeParsing,
		ErrorTypeConflict,
	}

	for _, errorType := range errorTypes {
		t.Run(string(errorType), func(t *testing.T) {
			err := NewConfigError("test.key", errorType, "test message")

			if err.ErrorType() != errorType {
				t.Errorf("expected error type %v, got %v", errorType, err.ErrorType())
			}

			// Error type should be in error string
			if !strings.Contains(err.Error(), fmt.Sprintf("error_type=%s", errorType)) {
				t.Errorf("error string should contain error_type=%s", errorType)
			}

			// Error type should be in context
			ctx := err.Context()
			if ctx["error_type"] != string(errorType) {
				t.Error("context should include error_type")
			}
		})
	}
}

// TestConfigErrorWithExpectedType tests WithExpectedType convenience method
func TestConfigErrorWithExpectedType(t *testing.T) {
	err := NewConfigError("timeout", ErrorTypeTypeMismatch, "type mismatch").
		WithExpectedType("int").
		WithActualType("string")

	expected := err.Expected()
	if expected != "type:int" {
		t.Errorf("expected 'type:int', got '%v'", expected)
	}

	actual := err.Actual()
	if actual != "type:string" {
		t.Errorf("expected 'type:string', got '%v'", actual)
	}

	// Should be in error string
	errStr := err.Error()
	if !strings.Contains(errStr, "type:int") || !strings.Contains(errStr, "type:string") {
		t.Error("error string should contain type information")
	}
}

// TestConfigErrorConfigContext tests ConfigContext method
func TestConfigErrorConfigContext(t *testing.T) {
	err := NewConfigError("database.host", ErrorTypeMissing, "test").
		WithConfigContext("line", 42).
		WithConfigContext("column", 10)

	ctx := err.ConfigContext()

	if ctx["line"] != 42 {
		t.Error("config context should include line")
	}

	if ctx["column"] != 10 {
		t.Error("config context should include column")
	}

	// ConfigContext should be a copy
	ctx["new_key"] = "new_value"
	ctx2 := err.ConfigContext()
	if _, ok := ctx2["new_key"]; ok {
		t.Error("ConfigContext should return a copy")
	}

	// Test empty config context
	err2 := NewConfigError("test.key", ErrorTypeInvalid, "test")
	emptyCtx := err2.ConfigContext()
	if emptyCtx == nil {
		t.Fatal("ConfigContext should not return nil")
	}
	if len(emptyCtx) != 0 {
		t.Error("empty config context should have length 0")
	}
}

// TestConfigErrorInterfaceComposition tests interface hierarchy
func TestConfigErrorInterfaceComposition(t *testing.T) {
	err := NewConfigError("test.key", ErrorTypeInvalid, "test")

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

// TestConfigErrorWithErrorsAs tests compatibility with errors.As
func TestConfigErrorWithErrorsAs(t *testing.T) {
	cause := fmt.Errorf("root cause")
	wrapped := WrapConfigError("database.host", ErrorTypeParsing, "wrapped", cause)

	// Test errors.As with ConfigError
	var configErr *ConfigError
	if !errors.As(wrapped, &configErr) {
		t.Fatal("errors.As should work with ConfigError")
	}

	if configErr.ConfigKey() != "database.host" {
		t.Error("errors.As should extract correct ConfigError")
	}

	// Test errors.As with CoreError interface
	var coreErr CoreError
	if !errors.As(wrapped, &coreErr) {
		t.Fatal("errors.As should work with CoreError interface")
	}

	if coreErr.Code() != ErrCodeInvalidConfig {
		t.Error("errors.As should extract correct CoreError")
	}
}

// TestTypeMismatchConfigErrorDetails tests NewTypeMismatchConfigError details
func TestTypeMismatchConfigErrorDetails(t *testing.T) {
	err := NewTypeMismatchConfigError("timeout", "int", "string")

	// Should have correct expected and actual
	expected := err.Expected()
	if !strings.Contains(fmt.Sprint(expected), "int") {
		t.Error("expected should contain 'int'")
	}

	actual := err.Actual()
	if !strings.Contains(fmt.Sprint(actual), "string") {
		t.Error("actual should contain 'string'")
	}

	// Should have correct error type
	if err.ErrorType() != ErrorTypeTypeMismatch {
		t.Error("should have ErrorTypeTypeMismatch")
	}
}

// TestValidationConfigErrorCode tests NewValidationConfigError error code
func TestValidationConfigErrorCode(t *testing.T) {
	err := NewValidationConfigError("email", "invalid format")

	// Should use ErrCodeValidationFailed instead of ErrCodeInvalidConfig
	if err.Code() != ErrCodeValidationFailed {
		t.Errorf("validation error should have ErrCodeValidationFailed, got %v", err.Code())
	}
}

// TestConflictConfigErrorContext tests NewConflictConfigError context
func TestConflictConfigErrorContext(t *testing.T) {
	err := NewConflictConfigError("database.host", "database.url", "both set")

	// Should have conflicting key in context
	ctx := err.ConfigContext()
	if ctx["conflicting_key"] != "database.url" {
		t.Error("config context should include conflicting_key")
	}

	// Should mention the reason
	if !strings.Contains(err.Message(), "both set") {
		t.Error("message should contain reason")
	}
}

// TestParsingConfigErrorWithoutKey tests NewParsingConfigError with empty key
func TestParsingConfigErrorWithoutKey(t *testing.T) {
	err := NewParsingConfigError("/etc/config.yaml", "syntax error on line 42")

	// Config key can be empty for parsing errors
	if err.ConfigKey() != "" {
		t.Error("parsing error config key should be empty")
	}

	// Should have source information
	if err.Source() != SourceFile {
		t.Error("parsing error should have SourceFile")
	}

	if err.SourcePath() != "/etc/config.yaml" {
		t.Error("parsing error should have source path")
	}

	// Message should contain reason
	if !strings.Contains(err.Message(), "syntax error") {
		t.Error("message should contain reason")
	}
}

// TestConfigErrorComponent tests the Component() method
func TestConfigErrorComponent(t *testing.T) {
	err := NewConfigError("database.host", ErrorTypeMissing, "test")

	component := err.Component()
	if component != "config" {
		t.Errorf("Component() should return 'config', got %s", component)
	}
}

// TestConfigErrorSeverity tests the Severity() method
func TestConfigErrorSeverity(t *testing.T) {
	err := NewConfigError("database.host", ErrorTypeMissing, "test")

	severity := err.Severity()
	if severity != SeverityError {
		t.Errorf("Severity() should return SeverityError, got %s", severity)
	}
}

// TestConfigErrorWithContextNilMap tests WithContext with nil configContext
func TestConfigErrorWithContextNilMap(t *testing.T) {
	err := NewConfigError("test.key", ErrorTypeMissing, "test")
	err.configContext = nil

	result := err.WithContext("key", "value")

	if result == nil {
		t.Errorf("WithContext should return non-nil")
	}

	ctx := result.Context()
	if ctx["key"] != "value" {
		t.Errorf("WithContext should initialize nil map")
	}
}

// TestConfigErrorWithConfigContextNilMap tests WithConfigContext with nil map
func TestConfigErrorWithConfigContextNilMap(t *testing.T) {
	err := NewConfigError("test.key", ErrorTypeMissing, "test")
	err.configContext = nil

	result := err.WithConfigContext("key", "value")

	if result == nil {
		t.Errorf("WithConfigContext should return non-nil")
	}

	ctx := result.ConfigContext()
	if ctx["key"] != "value" {
		t.Errorf("WithConfigContext should initialize nil map")
	}
}

// TestConfigErrorConfigContextNilMap tests ConfigContext() with nil map
func TestConfigErrorConfigContextNilMap(t *testing.T) {
	err := NewConfigError("test.key", ErrorTypeMissing, "test")
	err.configContext = nil

	ctx := err.ConfigContext()
	if ctx == nil {
		t.Errorf("ConfigContext() should return empty map, not nil")
	}
	if len(ctx) != 0 {
		t.Errorf("ConfigContext() should return empty map")
	}
}

// TestConfigErrorIsWithNonConfigError tests Is() with non-ConfigError
func TestConfigErrorIsWithNonConfigError(t *testing.T) {
	err := NewConfigError("test.key", ErrorTypeMissing, "test")

	stdErr := fmt.Errorf("standard error")
	if err.Is(stdErr) {
		t.Errorf("Is() should not match standard error")
	}
}
