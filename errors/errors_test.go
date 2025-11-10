package errors

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestErrorCreation tests basic error creation and properties
func TestErrorCreation(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expCode  ErrorCode
		expCat   ErrorCategory
		expRecov bool
	}{
		{
			name:     "invalid config",
			err:      NewInvalidConfig("bad config"),
			expCode:  ErrCodeInvalidConfig,
			expCat:   CategoryConfiguration,
			expRecov: false,
		},
		{
			name:     "module not found",
			err:      NewModuleNotFound("parser"),
			expCode:  ErrCodeModuleNotFound,
			expCat:   CategoryOperational,
			expRecov: true,
		},
		{
			name:     "not found",
			err:      NewNotFound("User", "123"),
			expCode:  ErrCodeNotFound,
			expCat:   CategoryOperational,
			expRecov: true,
		},
		{
			name:     "internal error",
			err:      NewInternal("something went wrong"),
			expCode:  ErrCodeInternal,
			expCat:   CategoryInternal,
			expRecov: false,
		},
		{
			name:     "file system error",
			err:      NewFileSystem("read", "/etc/config.yaml", "permission denied"),
			expCode:  ErrCodeFileSystem,
			expCat:   CategoryOperational,
			expRecov: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if Code(tt.err) != tt.expCode {
				t.Errorf("expected code %v, got %v", tt.expCode, Code(tt.err))
			}
			if Category(tt.err) != tt.expCat {
				t.Errorf("expected category %v, got %v", tt.expCat, Category(tt.err))
			}
			if IsRecoverable(tt.err) != tt.expRecov {
				t.Errorf("expected recoverable %v, got %v", tt.expRecov, IsRecoverable(tt.err))
			}
		})
	}
}

// TestErrorWrapping tests error wrapping with preservation of cause
func TestErrorWrapping(t *testing.T) {
	originalErr := fmt.Errorf("original error")

	wrappedErr := WrapInvalidConfig(originalErr, "failed to parse config")
	if wrappedErr == nil {
		t.Fatal("wrapped error should not be nil")
	}

	// Check that error is a GoMeta error by checking code
	if Code(wrappedErr) != ErrCodeInvalidConfig {
		t.Errorf("wrapped error should be a GoMeta error with correct code")
	}

	// Check unwrap
	if errors.Unwrap(wrappedErr) != originalErr {
		t.Errorf("unwrapped error should be original error")
	}
}

// TestErrorContext tests context enrichment
func TestErrorContext(t *testing.T) {
	ctx := map[string]interface{}{
		"file": "/etc/config.yaml",
		"line": 42,
	}

	err := NewInvalidConfigWithContext(
		fmt.Errorf("syntax error"),
		"failed to parse config",
		ctx,
	)

	errCtx := GetContext(err)
	if errCtx["file"] != "/etc/config.yaml" {
		t.Errorf("expected file context")
	}
	if errCtx["line"] != 42 {
		t.Errorf("expected line context")
	}
}

// TestErrorContextValue tests context value retrieval
func TestErrorContextValue(t *testing.T) {
	ctx := map[string]interface{}{
		"module":  "parser",
		"version": "1.0",
	}

	err := NewInvalidConfigWithContext(
		nil,
		"test error",
		ctx,
	)

	if GetContextValue(err, "module") != "parser" {
		t.Errorf("expected module context value")
	}

	if GetContextValue(err, "nonexistent") != nil {
		t.Errorf("expected nil for nonexistent key")
	}
}

// TestEnrichContext tests adding context to existing error
func TestEnrichContext(t *testing.T) {
	err := NewModuleNotFound("parser")
	enriched := EnrichContext(err, "attempt", 1)

	if GetContextValue(enriched, "attempt") != 1 {
		t.Errorf("expected enriched context")
	}
}

// TestEnrichContextMap tests adding multiple context fields
func TestEnrichContextMap(t *testing.T) {
	err := NewModuleNotFound("parser")
	enriched := EnrichContextMap(err, map[string]interface{}{
		"attempt":  1,
		"retry_at": "2024-01-01T00:00:00Z",
	})

	if GetContextValue(enriched, "attempt") != 1 {
		t.Errorf("expected attempt context")
	}
	if GetContextValue(enriched, "retry_at") != "2024-01-01T00:00:00Z" {
		t.Errorf("expected retry_at context")
	}
}

// TestErrorChaining tests error chain navigation
func TestErrorChaining(t *testing.T) {
	err1 := fmt.Errorf("level 1")
	err2 := WrapFileSystem(err1, "read", "/file.txt")
	err3 := WrapModuleLoadFailed(err2, "loader")

	// All error codes should be accessible through the chain
	if Code(err3) != ErrCodeModuleLoadFailed {
		t.Errorf("expected module load failed code at top level")
	}

	// Unwrap chain
	unwrapped := errors.Unwrap(err3)
	if Code(unwrapped) != ErrCodeFileSystem {
		t.Errorf("expected file system error after first unwrap")
	}

	// Chain string should show full history
	chainStr := ChainString(err3)
	if chainStr == "" {
		t.Errorf("expected non-empty chain string")
	}
}

// TestIsType tests error type matching
func TestIsType(t *testing.T) {
	err := NewModuleNotFound("test")

	if !IsType(err, ErrCodeModuleNotFound) {
		t.Errorf("expected IsType to match module not found")
	}

	if IsType(err, ErrCodeInvalidConfig) {
		t.Errorf("expected IsType to not match invalid config")
	}

	// Test with wrapped error
	wrapped := WrapModuleLoadFailed(err, "loader")
	if !IsType(wrapped, ErrCodeModuleLoadFailed) {
		t.Errorf("expected wrapped error to match")
	}
}

// TestIsCategory tests error category matching
func TestIsCategory(t *testing.T) {
	err := NewModuleNotFound("test")

	if !IsCategory(err, CategoryOperational) {
		t.Errorf("expected module not found to be operational")
	}

	if IsCategory(err, CategoryConfiguration) {
		t.Errorf("expected category not to be configuration")
	}
}

// TestMatchError tests matching against multiple error codes
func TestMatchError(t *testing.T) {
	err := NewNotFound("Resource", "123")

	if !MatchError(err, ErrCodeNotFound, ErrCodeModuleNotFound) {
		t.Errorf("expected match against error code list")
	}

	if MatchError(err, ErrCodeInvalidConfig, ErrCodeModuleLoadFailed) {
		t.Errorf("expected no match against different codes")
	}
}

// TestGetRecoverySuggestion tests recovery suggestion extraction
func TestGetRecoverySuggestion(t *testing.T) {
	recoverableErr := NewModuleNotFound("test")
	if GetRecoverySuggestion(recoverableErr) != SuggestionFallback {
		t.Errorf("expected fallback suggestion for module not found")
	}

	nonRecoverableErr := NewInvalidConfig("test")
	if GetRecoverySuggestion(nonRecoverableErr) != SuggestionFailFast {
		t.Errorf("expected fail fast suggestion for invalid config")
	}
}

// TestNilError tests handling of nil errors
func TestNilError(t *testing.T) {
	if Code(nil) != "" {
		t.Errorf("Code(nil) should return empty string")
	}

	if Category(nil) != "" {
		t.Errorf("Category(nil) should return empty string")
	}

	if GetContext(nil) != nil {
		t.Errorf("GetContext(nil) should return nil")
	}

	if IsRecoverable(nil) {
		t.Errorf("nil should not be recoverable")
	}

	if ChainString(nil) != "" {
		t.Errorf("ChainString(nil) should return empty string")
	}
}

// TestErrorMessage tests error message formatting
func TestErrorMessage(t *testing.T) {
	err := NewInvalidConfig("missing database config")
	msg := err.Error()

	if msg == "" {
		t.Errorf("error message should not be empty")
	}

	// Should contain error code
	if !contains(msg, "ERR_INVALID_CONFIG") {
		t.Errorf("error message should contain error code")
	}

	// Should contain message
	if !contains(msg, "missing database config") {
		t.Errorf("error message should contain original message")
	}
}

// TestErrorMessageWithCause tests error message with wrapped error
func TestErrorMessageWithCause(t *testing.T) {
	cause := fmt.Errorf("syntax error at line 5")
	err := WrapInvalidConfig(cause, "failed to parse YAML")

	msg := err.Error()

	// Should contain error code
	if !contains(msg, "ERR_INVALID_CONFIG") {
		t.Errorf("error message should contain error code")
	}

	// Should contain wrapper message
	if !contains(msg, "failed to parse YAML") {
		t.Errorf("error message should contain wrapper message")
	}

	// Should contain cause
	if !contains(msg, "syntax error") {
		t.Errorf("error message should contain cause")
	}
}

// TestAllErrorTypes tests that all error types can be created
func TestAllErrorTypes(t *testing.T) {
	errorCreators := []struct {
		name string
		fn   func() error
	}{
		{"InvalidConfig", func() error { return NewInvalidConfig("test") }},
		{"ModuleNotFound", func() error { return NewModuleNotFound("test") }},
		{"ModuleLoadFailed", func() error { return NewModuleLoadFailed("test", "reason") }},
		{"NotFound", func() error { return NewNotFound("type", "id") }},
		{"InvalidInput", func() error { return NewInvalidInput("field", "reason") }},
		{"Internal", func() error { return NewInternal("test") }},
		{"Database", func() error { return NewDatabase("op", "test") }},
		{"FileSystem", func() error { return NewFileSystem("read", "/path", "test") }},
		{"Unauthorized", func() error { return NewUnauthorized("resource") }},
		{"DependencyFailed", func() error { return NewDependencyFailed("dep", "reason") }},
		{"CircularDependency", func() error { return NewCircularDependency([]string{"a", "b", "a"}) }},
		{"ValidationFailed", func() error { return NewValidationFailed("entity", "reason") }},
	}

	for _, creator := range errorCreators {
		t.Run(creator.name, func(t *testing.T) {
			err := creator.fn()
			if err == nil {
				t.Errorf("error should not be nil")
			}

			code := Code(err)
			if code == "" {
				t.Errorf("error should have a code")
			}

			cat := Category(err)
			if cat == "" {
				t.Errorf("error should have a category")
			}
		})
	}
}

// TestRecoverableStatus tests recoverable flag on different error types
func TestRecoverableStatus(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		recoverable bool
	}{
		{"InvalidConfig", NewInvalidConfig("test"), false},
		{"ModuleNotFound", NewModuleNotFound("test"), true},
		{"NotFound", NewNotFound("type", "id"), true},
		{"Database", NewDatabase("op", "test"), true},
		{"FileSystem", NewFileSystem("read", "/f", "test"), true},
		{"InternalError", NewInternal("test"), false},
		{"InvalidInput", NewInvalidInput("f", "r"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if IsRecoverable(tt.err) != tt.recoverable {
				t.Errorf("expected recoverable=%v, got %v", tt.recoverable, IsRecoverable(tt.err))
			}
		})
	}
}

// TestContextCopy ensures context is copied, not referenced
func TestContextCopy(t *testing.T) {
	ctx := map[string]interface{}{
		"key": "value",
	}

	errWithCtx := NewInvalidConfigWithContext(nil, "test", ctx)

	// Modify original context
	ctx["key"] = "modified"

	// Error context should still have original value (it was copied at creation time)
	errCtx := GetContext(errWithCtx)
	if errCtx["key"] != "value" {
		t.Errorf("error context should be independent of original map, got %v", errCtx["key"])
	}
}

// TestWithContext tests the WithContext method
func TestWithContext(t *testing.T) {
	e := NewModuleNotFound("test")

	e = e.WithContext("attempt", 1)
	e = e.WithContext("retry", true)

	ctx := e.Context()
	if ctx["attempt"] != 1 {
		t.Errorf("expected attempt in context")
	}
	if ctx["retry"] != true {
		t.Errorf("expected retry in context")
	}
}

// TestUnwrap tests error unwrapping
func TestUnwrap(t *testing.T) {
	cause := fmt.Errorf("cause")
	err := WrapInvalidConfig(cause, "wrapper")

	if err.Unwrap() != cause {
		t.Errorf("unwrap should return cause")
	}
}

// TestIsMethod tests the Is method for error matching
func TestIsMethod(t *testing.T) {
	e1 := NewInvalidConfig("test")
	e2 := NewInvalidConfig("other")

	// Same error code should match
	if !e1.Is(e2) {
		t.Errorf("errors with same code should match")
	}

	// Different error code should not match
	e3 := NewModuleNotFound("test")
	if e1.Is(e3) {
		t.Errorf("errors with different codes should not match")
	}
}

// TestWrapModuleNotFound tests wrapping module not found errors
func TestWrapModuleNotFound(t *testing.T) {
	cause := fmt.Errorf("module loading failed")
	wrapped := WrapModuleNotFound(cause, "parser module not found")

	if wrapped == nil {
		t.Fatal("wrapped error should not be nil")
	}

	if Code(wrapped) != ErrCodeModuleNotFound {
		t.Errorf("expected ErrCodeModuleNotFound, got %v", Code(wrapped))
	}

	if errors.Unwrap(wrapped) != cause {
		t.Errorf("unwrapped error should be the cause")
	}

	if !IsRecoverable(wrapped) {
		t.Errorf("module not found should be recoverable")
	}
}

// TestWrapNotFound tests wrapping not found errors
func TestWrapNotFound(t *testing.T) {
	cause := fmt.Errorf("resource lookup failed")
	wrapped := WrapNotFound(cause, "User", "123")

	if wrapped == nil {
		t.Fatal("wrapped error should not be nil")
	}

	if Code(wrapped) != ErrCodeNotFound {
		t.Errorf("expected ErrCodeNotFound, got %v", Code(wrapped))
	}

	if errors.Unwrap(wrapped) != cause {
		t.Errorf("unwrapped error should be the cause")
	}

	if !IsRecoverable(wrapped) {
		t.Errorf("not found should be recoverable")
	}
}

// TestWrapInvalidInput tests wrapping invalid input errors
func TestWrapInvalidInput(t *testing.T) {
	cause := fmt.Errorf("validation failed")
	wrapped := WrapInvalidInput(cause, "email", "contains invalid format")

	if wrapped == nil {
		t.Fatal("wrapped error should not be nil")
	}

	if Code(wrapped) != ErrCodeInvalidInput {
		t.Errorf("expected ErrCodeInvalidInput, got %v", Code(wrapped))
	}

	if errors.Unwrap(wrapped) != cause {
		t.Errorf("unwrapped error should be the cause")
	}

	if IsRecoverable(wrapped) {
		t.Errorf("invalid input should not be recoverable")
	}
}

// TestWrapInternal tests wrapping internal errors
func TestWrapInternal(t *testing.T) {
	cause := fmt.Errorf("panic recovered")
	wrapped := WrapInternal(cause, "unexpected state encountered")

	if wrapped == nil {
		t.Fatal("wrapped error should not be nil")
	}

	if Code(wrapped) != ErrCodeInternal {
		t.Errorf("expected ErrCodeInternal, got %v", Code(wrapped))
	}

	if errors.Unwrap(wrapped) != cause {
		t.Errorf("unwrapped error should be the cause")
	}

	if IsRecoverable(wrapped) {
		t.Errorf("internal error should not be recoverable")
	}
}

// TestWrapDatabase tests wrapping database errors
func TestWrapDatabase(t *testing.T) {
	cause := fmt.Errorf("connection timeout")
	wrapped := WrapDatabase(cause, "read")

	if wrapped == nil {
		t.Fatal("wrapped error should not be nil")
	}

	if Code(wrapped) != ErrCodeDatabase {
		t.Errorf("expected ErrCodeDatabase, got %v", Code(wrapped))
	}

	if errors.Unwrap(wrapped) != cause {
		t.Errorf("unwrapped error should be the cause")
	}

	if !IsRecoverable(wrapped) {
		t.Errorf("database error should be recoverable")
	}
}

// TestWrapDependencyFailed tests wrapping dependency failed errors
func TestWrapDependencyFailed(t *testing.T) {
	cause := fmt.Errorf("module initialization failed")
	wrapped := WrapDependencyFailed(cause, "database module dependency")

	if wrapped == nil {
		t.Fatal("wrapped error should not be nil")
	}

	if Code(wrapped) != ErrCodeDependencyFailed {
		t.Errorf("expected ErrCodeDependencyFailed, got %v", Code(wrapped))
	}

	if errors.Unwrap(wrapped) != cause {
		t.Errorf("unwrapped error should be the cause")
	}

	if !IsRecoverable(wrapped) {
		t.Errorf("dependency failed should be recoverable")
	}
}

// TestWrapValidationFailed tests wrapping validation failed errors
func TestWrapValidationFailed(t *testing.T) {
	cause := fmt.Errorf("schema validation error")
	wrapped := WrapValidationFailed(cause, "User", "entity validation failed")

	if wrapped == nil {
		t.Fatal("wrapped error should not be nil")
	}

	if Code(wrapped) != ErrCodeValidationFailed {
		t.Errorf("expected ErrCodeValidationFailed, got %v", Code(wrapped))
	}

	if errors.Unwrap(wrapped) != cause {
		t.Errorf("unwrapped error should be the cause")
	}

	if IsRecoverable(wrapped) {
		t.Errorf("validation failed should not be recoverable")
	}
}

// TestCauseMethod tests the Cause method on Error
func TestCauseMethod(t *testing.T) {
	cause := fmt.Errorf("original cause")
	err := WrapInvalidConfig(cause, "wrapped message")

	retrievedCause := err.Cause()

	if retrievedCause != cause {
		t.Errorf("Cause() should return the original cause")
	}

	// Test Cause on error without wrapped cause
	err2 := NewInvalidConfig("test message")
	if err2.Cause() != nil {
		t.Errorf("Cause() should return nil for error with no wrapped cause")
	}
}

// TestWrapFunctionChaining tests chaining multiple Wrap functions
func TestWrapFunctionChaining(t *testing.T) {
	cause := fmt.Errorf("connection refused")
	wrapped1 := WrapDatabase(cause, "query")
	wrapped2 := WrapDependencyFailed(wrapped1, "database module")

	if Code(wrapped2) != ErrCodeDependencyFailed {
		t.Errorf("expected top-level code to be dependency failed")
	}

	// Unwrap once
	unwrapped := errors.Unwrap(wrapped2)
	if Code(unwrapped) != ErrCodeDatabase {
		t.Errorf("expected unwrapped to be database error")
	}

	// Unwrap again
	unwrapped2 := errors.Unwrap(unwrapped)
	if unwrapped2 != cause {
		t.Errorf("expected final unwrap to be original cause")
	}
}

// TestWrapWithNilCause tests Wrap functions with nil cause
func TestWrapWithNilCause(t *testing.T) {
	// Some Wrap functions might accept nil cause - test their behavior
	wrapped := WrapInvalidInput(nil, "field", "empty input provided")

	if wrapped == nil {
		t.Fatal("wrapped error should not be nil even with nil cause")
	}

	if Code(wrapped) != ErrCodeInvalidInput {
		t.Errorf("expected ErrCodeInvalidInput")
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// TestCoreErrorInterface tests that Error implements CoreError interface
func TestCoreErrorInterface(t *testing.T) {
	// Create a test error
	err := NewInvalidConfig("test config error")

	// Verify it implements CoreError interface
	var coreErr CoreError
	var ok bool
	coreErr, ok = error(err).(CoreError)
	if !ok {
		t.Fatal("Error should implement CoreError interface")
	}

	// Test Error() method (standard Go error)
	errorStr := coreErr.Error()
	if errorStr == "" {
		t.Error("Error() should return non-empty string")
	}
	if !contains(errorStr, "ERR_INVALID_CONFIG") {
		t.Error("Error() should contain error code")
	}
	if !contains(errorStr, "test config error") {
		t.Error("Error() should contain message")
	}

	// Test Code() method
	code := coreErr.Code()
	if code != ErrCodeInvalidConfig {
		t.Errorf("Code() expected %s, got %s", ErrCodeInvalidConfig, code)
	}

	// Test Message() method
	message := coreErr.Message()
	if message != "test config error" {
		t.Errorf("Message() expected 'test config error', got '%s'", message)
	}

	// Test Unwrap() method (should return nil for error without cause)
	unwrapped := coreErr.Unwrap()
	if unwrapped != nil {
		t.Error("Unwrap() should return nil for error without cause")
	}
}

// TestCoreErrorMessage tests the Message() method specifically
func TestCoreErrorMessage(t *testing.T) {
	tests := []struct {
		name            string
		err             error
		expectedMessage string
	}{
		{
			name:            "InvalidConfig",
			err:             NewInvalidConfig("invalid database configuration"),
			expectedMessage: "invalid database configuration",
		},
		{
			name:            "ModuleNotFound",
			err:             NewModuleNotFound("parser"),
			expectedMessage: "module 'parser' not found",
		},
		{
			name:            "NotFound",
			err:             NewNotFound("User", "123"),
			expectedMessage: "User '123' not found",
		},
		{
			name:            "InvalidInput",
			err:             NewInvalidInput("email", "invalid format"),
			expectedMessage: "invalid input: email (invalid format)",
		},
		{
			name:            "Internal",
			err:             NewInternal("unexpected state"),
			expectedMessage: "unexpected state",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			coreErr, ok := tt.err.(CoreError)
			if !ok {
				t.Fatal("error should implement CoreError")
			}

			message := coreErr.Message()
			if message != tt.expectedMessage {
				t.Errorf("Message() expected '%s', got '%s'", tt.expectedMessage, message)
			}

			// Verify Message() returns clean message without error code prefix
			if contains(message, "ERR_") {
				t.Error("Message() should not contain error code prefix")
			}
		})
	}
}

// TestCoreErrorUnwrap tests the Unwrap() method with error chains
func TestCoreErrorUnwrap(t *testing.T) {
	// Test with wrapped error
	cause := fmt.Errorf("original cause")
	wrappedErr := WrapInvalidConfig(cause, "configuration parsing failed")

	coreErr, ok := error(wrappedErr).(CoreError)
	if !ok {
		t.Fatal("wrapped error should implement CoreError")
	}

	// Test Unwrap() returns the cause
	unwrapped := coreErr.Unwrap()
	if unwrapped != cause {
		t.Errorf("Unwrap() should return original cause, got %v", unwrapped)
	}

	// Test with error without cause
	simpleErr := NewInvalidConfig("simple error")
	coreErr2, ok := error(simpleErr).(CoreError)
	if !ok {
		t.Fatal("simple error should implement CoreError")
	}

	unwrapped2 := coreErr2.Unwrap()
	if unwrapped2 != nil {
		t.Error("Unwrap() should return nil for error without cause")
	}
}

// TestCoreErrorCode tests the Code() method across error types
func TestCoreErrorCode(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		expectedCode ErrorCode
	}{
		{"InvalidConfig", NewInvalidConfig("test"), ErrCodeInvalidConfig},
		{"ModuleNotFound", NewModuleNotFound("test"), ErrCodeModuleNotFound},
		{"ModuleLoadFailed", NewModuleLoadFailed("test", "reason"), ErrCodeModuleLoadFailed},
		{"NotFound", NewNotFound("type", "id"), ErrCodeNotFound},
		{"InvalidInput", NewInvalidInput("field", "reason"), ErrCodeInvalidInput},
		{"Internal", NewInternal("test"), ErrCodeInternal},
		{"Database", NewDatabase("op", "test"), ErrCodeDatabase},
		{"FileSystem", NewFileSystem("read", "/path", "test"), ErrCodeFileSystem},
		{"Unauthorized", NewUnauthorized("resource"), ErrCodeUnauthorized},
		{"DependencyFailed", NewDependencyFailed("dep", "reason"), ErrCodeDependencyFailed},
		{"CircularDependency", NewCircularDependency([]string{"a", "b"}), ErrCodeCircularDep},
		{"ValidationFailed", NewValidationFailed("entity", "reason"), ErrCodeValidationFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			coreErr, ok := tt.err.(CoreError)
			if !ok {
				t.Fatal("error should implement CoreError interface")
			}

			code := coreErr.Code()
			if code != tt.expectedCode {
				t.Errorf("Code() expected %s, got %s", tt.expectedCode, code)
			}
		})
	}
}

// TestCoreErrorInterfaceHierarchy tests the interface hierarchy
func TestCoreErrorInterfaceHierarchy(t *testing.T) {
	err := NewInvalidConfig("test")

	// Should implement error interface (Go standard)
	var stdErr error
	stdErr, ok := error(err).(error)
	if !ok {
		t.Fatal("should implement error interface")
	}
	if stdErr.Error() == "" {
		t.Error("Error() should return non-empty string")
	}

	// Should implement CoreError interface
	var coreErr CoreError
	coreErr, ok = error(err).(CoreError)
	if !ok {
		t.Fatal("should implement CoreError interface")
	}
	if coreErr.Code() == "" {
		t.Error("Code() should return non-empty code")
	}

	// Note: *Error no longer implements ErrorWithContext interface by design.
	// This is intentional to enable better method chaining with concrete *Error type.
	// ModuleError, PluginError, ConfigError, and ContextError still implement ErrorWithContext.

	// Verify *Error has all the methods even without implementing the interface
	if err.Code() != coreErr.Code() {
		t.Error("*Error.Code() should match CoreError.Code()")
	}
	if err.Message() != coreErr.Message() {
		t.Error("*Error.Message() should match CoreError.Message()")
	}

	// *Error has additional methods even without the interface
	category := err.Category()
	if category == "" {
		t.Error("Category() should return non-empty category")
	}

	recovery := err.Recovery()
	if recovery == "" {
		t.Error("Recovery() should return non-empty suggestion")
	}
}

// TestCoreErrorWithErrorsIsAndAs tests compatibility with errors.Is and errors.As
func TestCoreErrorWithErrorsIsAndAs(t *testing.T) {
	// Create error chain
	cause := fmt.Errorf("connection refused")
	dbErr := WrapDatabase(cause, "query")
	depErr := WrapDependencyFailed(dbErr, "database")

	// Test errors.Is for matching error codes
	target := NewDependencyFailed("any", "any")
	if !errors.Is(depErr, target) {
		t.Error("errors.Is should work with CoreError errors")
	}

	// Test errors.Unwrap chain
	unwrapped := errors.Unwrap(depErr)
	if unwrapped == nil {
		t.Fatal("errors.Unwrap should work with CoreError")
	}

	// Verify unwrapped is the database error
	if Code(unwrapped) != ErrCodeDatabase {
		t.Error("unwrapped error should be database error")
	}

	// Test errors.As for type assertion
	var coreErr CoreError
	if !errors.As(depErr, &coreErr) {
		t.Fatal("errors.As should work with CoreError interface")
	}

	if coreErr.Code() != ErrCodeDependencyFailed {
		t.Error("errors.As should extract correct error type")
	}
}

// TestCoreErrorCompilationCheck ensures Error type satisfies CoreError at compile time
func TestCoreErrorCompilationCheck(t *testing.T) {
	// This test verifies that the compile-time check works
	// The actual check is in errors.go: var _ CoreError = (*Error)(nil)
	// If Error doesn't implement CoreError, this won't compile

	err := NewInvalidConfig("test")

	// Runtime check for additional validation
	_, ok := error(err).(CoreError)
	if !ok {
		t.Fatal("Error type must implement CoreError interface")
	}
}

// TestWithContextInErrorOutput tests that context appears in Error() output
func TestWithContextInErrorOutput(t *testing.T) {
	tests := []struct {
		name          string
		err           *Error
		expectedParts []string
		notExpected   []string
	}{
		{
			name: "single context value",
			err: NewModuleNotFound("parser").
				WithContext("attempt", 1),
			expectedParts: []string{
				"ERR_MODULE_NOT_FOUND",
				"module 'parser' not found",
				"attempt=1",
			},
			notExpected: []string{},
		},
		{
			name: "multiple context values",
			err: NewModuleNotFound("parser").
				WithContext("attempt", 1).
				WithContext("search_path", "/usr/local/modules").
				WithContext("retry", true),
			expectedParts: []string{
				"ERR_MODULE_NOT_FOUND",
				"module 'parser' not found",
				"attempt=1",
				"search_path=/usr/local/modules",
				"retry=true",
			},
			notExpected: []string{},
		},
		{
			name: "context with string values",
			err: NewInvalidConfig("database config").
				WithContext("file", "/etc/config.yaml").
				WithContext("line", 42),
			expectedParts: []string{
				"ERR_INVALID_CONFIG",
				"database config",
				"file=/etc/config.yaml",
				"line=42",
			},
			notExpected: []string{},
		},
		{
			name: "no context",
			err:  NewInternal("unexpected error"),
			expectedParts: []string{
				"ERR_INTERNAL",
				"unexpected error",
			},
			notExpected: []string{"[", "]", "="}, // No context brackets or key=value
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errStr := tt.err.Error()

			// Check expected parts are present
			for _, part := range tt.expectedParts {
				if !contains(errStr, part) {
					t.Errorf("Error() output missing expected part: %q\nGot: %s", part, errStr)
				}
			}

			// Check unexpected parts are not present
			for _, part := range tt.notExpected {
				if contains(errStr, part) {
					t.Errorf("Error() output contains unexpected part: %q\nGot: %s", part, errStr)
				}
			}
		})
	}
}

// TestWithContextChaining tests fluent API method chaining
func TestWithContextChaining(t *testing.T) {
	err := NewModuleNotFound("parser").
		WithContext("attempt", 1).
		WithContext("retry", true).
		WithContext("timeout", "30s").
		WithModule("test-module").
		WithFile("/path/to/file.go").
		WithLine(123)

	// Verify all context values are present
	ctx := err.Context()

	if ctx["attempt"] != 1 {
		t.Errorf("expected attempt=1, got %v", ctx["attempt"])
	}
	if ctx["retry"] != true {
		t.Errorf("expected retry=true, got %v", ctx["retry"])
	}
	if ctx["timeout"] != "30s" {
		t.Errorf("expected timeout=30s, got %v", ctx["timeout"])
	}
	if ctx["module"] != "test-module" {
		t.Errorf("expected module=test-module, got %v", ctx["module"])
	}
	if ctx["file"] != "/path/to/file.go" {
		t.Errorf("expected file=/path/to/file.go, got %v", ctx["file"])
	}
	if ctx["line"] != 123 {
		t.Errorf("expected line=123, got %v", ctx["line"])
	}

	// Verify all context appears in Error() output
	errStr := err.Error()
	if !contains(errStr, "attempt=1") {
		t.Errorf("Error() missing attempt=1")
	}
	if !contains(errStr, "retry=true") {
		t.Errorf("Error() missing retry=true")
	}
	if !contains(errStr, "timeout=30s") {
		t.Errorf("Error() missing timeout=30s")
	}
	if !contains(errStr, "module=test-module") {
		t.Errorf("Error() missing module=test-module")
	}
	if !contains(errStr, "file=/path/to/file.go") {
		t.Errorf("Error() missing file=/path/to/file.go")
	}
	if !contains(errStr, "line=123") {
		t.Errorf("Error() missing line=123")
	}
}

// TestWithContextPreservesErrorChain tests that context doesn't break error chains
func TestWithContextPreservesErrorChain(t *testing.T) {
	cause := fmt.Errorf("original error")
	wrapped := WrapInvalidConfig(cause, "config parse failed").
		WithContext("file", "/etc/config.yaml").
		WithContext("line", 10)

	// Verify error chain is preserved
	if errors.Unwrap(wrapped) != cause {
		t.Errorf("error chain broken after WithContext")
	}

	// Verify context appears in Error() output
	errStr := wrapped.Error()
	if !contains(errStr, "file=/etc/config.yaml") {
		t.Errorf("Error() missing context file")
	}
	if !contains(errStr, "line=10") {
		t.Errorf("Error() missing context line")
	}

	// Verify cause also appears
	if !contains(errStr, "cause:") {
		t.Errorf("Error() missing cause")
	}
	if !contains(errStr, "original error") {
		t.Errorf("Error() missing original error text")
	}
}

// TestWithContextOverwrite tests that context values can be overwritten
func TestWithContextOverwrite(t *testing.T) {
	err := NewModuleNotFound("parser").
		WithContext("attempt", 1).
		WithContext("attempt", 2). // Overwrite
		WithContext("attempt", 3)  // Overwrite again

	ctx := err.Context()
	if ctx["attempt"] != 3 {
		t.Errorf("expected attempt=3 (last value), got %v", ctx["attempt"])
	}

	errStr := err.Error()
	if !contains(errStr, "attempt=3") {
		t.Errorf("Error() should show last context value: attempt=3")
	}
}

// TestWithContextTypes tests various types of context values
func TestWithContextTypes(t *testing.T) {
	err := NewInternal("test error").
		WithContext("string", "value").
		WithContext("int", 42).
		WithContext("bool", true).
		WithContext("float", 3.14).
		WithContext("nil", nil).
		WithContext("slice", []string{"a", "b", "c"}).
		WithContext("map", map[string]int{"x": 1, "y": 2})

	ctx := err.Context()

	// Verify all types are stored correctly
	if ctx["string"] != "value" {
		t.Errorf("string value incorrect")
	}
	if ctx["int"] != 42 {
		t.Errorf("int value incorrect")
	}
	if ctx["bool"] != true {
		t.Errorf("bool value incorrect")
	}
	if ctx["float"] != 3.14 {
		t.Errorf("float value incorrect")
	}
	if ctx["nil"] != nil {
		t.Errorf("nil value incorrect")
	}

	// Verify all values appear in Error() output
	errStr := err.Error()
	if !contains(errStr, "string=value") {
		t.Errorf("Error() missing string value")
	}
	if !contains(errStr, "int=42") {
		t.Errorf("Error() missing int value")
	}
	if !contains(errStr, "bool=true") {
		t.Errorf("Error() missing bool value")
	}
	if !contains(errStr, "float=3.14") {
		t.Errorf("Error() missing float value")
	}
}

// TestWithContextEmptyError tests WithContext on error with empty message
func TestWithContextEmptyError(t *testing.T) {
	err := NewInternal("").
		WithContext("key", "value")

	errStr := err.Error()

	// Even with empty message, context should appear
	if !contains(errStr, "key=value") {
		t.Errorf("Error() should contain context even with empty message")
	}
}

// TestContextIsolation tests that context is isolated between error instances
func TestContextIsolation(t *testing.T) {
	err1 := NewModuleNotFound("parser").
		WithContext("attempt", 1)

	err2 := NewModuleNotFound("parser").
		WithContext("attempt", 2)

	ctx1 := err1.Context()
	ctx2 := err2.Context()

	if ctx1["attempt"] == ctx2["attempt"] {
		t.Errorf("context should be isolated between error instances")
	}

	if ctx1["attempt"] != 1 {
		t.Errorf("err1 context should have attempt=1")
	}
	if ctx2["attempt"] != 2 {
		t.Errorf("err2 context should have attempt=2")
	}
}

// TestTypedContextHelpers tests the typed context helper methods
func TestTypedContextHelpers(t *testing.T) {
	// Test all typed context helper methods
	err := NewModuleNotFound("parser").
		WithModule("test-module").
		WithFile("/path/to/file.go").
		WithLine(42).
		WithOperation("parse").
		WithUser("testuser").
		WithPath("/data/path").
		WithRequest("req-123")

	ctx := err.Context()

	// Verify all context values
	if ctx["module"] != "test-module" {
		t.Errorf("expected module=test-module, got %v", ctx["module"])
	}
	if ctx["file"] != "/path/to/file.go" {
		t.Errorf("expected file=/path/to/file.go, got %v", ctx["file"])
	}
	if ctx["line"] != 42 {
		t.Errorf("expected line=42, got %v", ctx["line"])
	}
	if ctx["operation"] != "parse" {
		t.Errorf("expected operation=parse, got %v", ctx["operation"])
	}
	if ctx["user"] != "testuser" {
		t.Errorf("expected user=testuser, got %v", ctx["user"])
	}
	if ctx["path"] != "/data/path" {
		t.Errorf("expected path=/data/path, got %v", ctx["path"])
	}
	if ctx["request_id"] != "req-123" {
		t.Errorf("expected request_id=req-123, got %v", ctx["request_id"])
	}

	// Verify they all appear in Error() output
	errStr := err.Error()
	if !contains(errStr, "module=test-module") {
		t.Errorf("Error() missing module")
	}
	if !contains(errStr, "file=/path/to/file.go") {
		t.Errorf("Error() missing file")
	}
	if !contains(errStr, "line=42") {
		t.Errorf("Error() missing line")
	}
	if !contains(errStr, "operation=parse") {
		t.Errorf("Error() missing operation")
	}
	if !contains(errStr, "user=testuser") {
		t.Errorf("Error() missing user")
	}
	if !contains(errStr, "path=/data/path") {
		t.Errorf("Error() missing path")
	}
	if !contains(errStr, "request_id=req-123") {
		t.Errorf("Error() missing request_id")
	}
}

// TestErrorComponentMethod tests the Component() method
func TestErrorComponentMethod(t *testing.T) {
	err := NewInvalidConfig("test")

	component := err.Component()
	if component != "core" {
		t.Errorf("expected component=core, got %s", component)
	}
}

// TestErrorSeverityMethod tests the Severity() method
func TestErrorSeverityMethod(t *testing.T) {
	err := NewInvalidConfig("test")

	severity := err.Severity()
	if severity != SeverityError {
		t.Errorf("expected severity=error, got %s", severity)
	}
}

// TestWithCauseMethod tests the WithCause() method
func TestWithCauseMethod(t *testing.T) {
	cause := fmt.Errorf("original error")
	err := NewInvalidConfig("config error").
		WithCause(cause)

	if err.Cause() != cause {
		t.Errorf("WithCause() should set the cause")
	}

	if errors.Unwrap(err) != cause {
		t.Errorf("Unwrap() should return the cause")
	}

	errStr := err.Error()
	if !contains(errStr, "cause:") {
		t.Errorf("Error() should include cause")
	}
}

// TestWithDependenciesMethod tests the WithDependencies() method
func TestWithDependenciesMethod(t *testing.T) {
	deps := []string{"parser", "logger", "config"}
	err := NewModuleNotFound("test").
		WithDependencies(deps)

	ctx := err.Context()
	depsVal, ok := ctx["dependencies"]
	if !ok {
		t.Errorf("dependencies should be in context")
	}

	depsSlice, ok := depsVal.([]string)
	if !ok {
		t.Errorf("dependencies should be []string")
	}

	if len(depsSlice) != 3 {
		t.Errorf("expected 3 dependencies, got %d", len(depsSlice))
	}
}

// TestErrorIsMethodWithNonError tests Is() method with non-Error types
func TestErrorIsMethodWithNonError(t *testing.T) {
	e1 := NewInvalidConfig("test")

	// Test Is() with standard error (should not match)
	stdErr := fmt.Errorf("standard error")
	if e1.Is(stdErr) {
		t.Errorf("Error.Is() should not match standard error")
	}
}

// TestErrorComponentWithEmptyString tests Component() with empty component
func TestErrorComponentWithEmptyString(t *testing.T) {
	err := newError(ErrCodeInternal, "test", CategoryInternal, SuggestionFailFast, false)
	err.component = "" // Set to empty string

	component := err.Component()
	if component != "core" {
		t.Errorf("Component() should return 'core' for empty component, got %s", component)
	}
}

// TestErrorSeverityWithEmptyString tests Severity() with empty severity
func TestErrorSeverityWithEmptyString(t *testing.T) {
	err := newError(ErrCodeInternal, "test", CategoryInternal, SuggestionFailFast, false)
	err.severity = "" // Set to empty string

	severity := err.Severity()
	if severity != SeverityError {
		t.Errorf("Severity() should return SeverityError for empty severity, got %s", severity)
	}
}

// TestErrorContextWithNilMap tests Context() with nil context map
func TestErrorContextWithNilMap(t *testing.T) {
	err := newError(ErrCodeInternal, "test", CategoryInternal, SuggestionFailFast, false)
	err.context = nil // Set to nil

	ctx := err.Context()
	if ctx == nil {
		t.Errorf("Context() should return empty map, not nil")
	}
	if len(ctx) != 0 {
		t.Errorf("Context() should return empty map for nil context")
	}
}

// TestWithContextOnNilMap tests WithContext() when context map is nil
func TestWithContextOnNilMap(t *testing.T) {
	err := newError(ErrCodeInternal, "test", CategoryInternal, SuggestionFailFast, false)
	err.context = nil // Set to nil

	err = err.WithContext("key", "value")

	ctx := err.Context()
	if ctx["key"] != "value" {
		t.Errorf("WithContext() should initialize nil context map")
	}
}

// TestNewCircuitOpenError tests circuit breaker error creation
func TestNewCircuitOpenError(t *testing.T) {
	err := NewCircuitOpenError("database-breaker")

	if err.Code() != ErrCodeCircuitOpen {
		t.Errorf("expected ErrCodeCircuitOpen, got %s", err.Code())
	}

	if !err.Recoverable() {
		t.Errorf("circuit open error should be recoverable")
	}

	if err.Recovery() != SuggestionRetry {
		t.Errorf("circuit open error should suggest retry")
	}

	ctx := err.Context()
	if ctx["breaker"] != "database-breaker" {
		t.Errorf("expected breaker context")
	}
}
