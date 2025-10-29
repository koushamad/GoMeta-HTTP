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
		"attempt":   1,
		"retry_at":  "2024-01-01T00:00:00Z",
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
		name     string
		err      error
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
	e := NewModuleNotFound("test").(*Error)

	e = e.WithContext("attempt", 1).(*Error)
	e = e.WithContext("retry", true).(*Error)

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
	err := WrapInvalidConfig(cause, "wrapper").(*Error)

	if err.Unwrap() != cause {
		t.Errorf("unwrap should return cause")
	}
}

// TestIsMethod tests the Is method for error matching
func TestIsMethod(t *testing.T) {
	e1 := NewInvalidConfig("test").(*Error)
	e2 := NewInvalidConfig("other").(*Error)

	// Same error code should match
	if !e1.Is(e2) {
		t.Errorf("errors with same code should match")
	}

	// Different error code should not match
	e3 := NewModuleNotFound("test").(*Error)
	if e1.Is(e3) {
		t.Errorf("errors with different codes should not match")
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
