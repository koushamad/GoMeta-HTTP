package errors

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestContextErrorCreation(t *testing.T) {
	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "profile not found")

	if err.ContextKey() != "user.profile" {
		t.Errorf("expected context key 'user.profile', got '%s'", err.ContextKey())
	}

	if err.Operation() != OpGet {
		t.Errorf("expected operation OpGet, got %v", err.Operation())
	}

	if err.ErrorType() != ErrorTypeKeyNotFound {
		t.Errorf("expected error type ErrorTypeKeyNotFound, got %v", err.ErrorType())
	}
}

func TestContextErrorImplementsCoreError(t *testing.T) {
	err := NewContextError("test.key", OpGet, ErrorTypeKeyNotFound, "test")
	var coreErr CoreError = err

	if coreErr.Error() == "" {
		t.Error("Error() should return non-empty string")
	}

	if coreErr.Message() != "test" {
		t.Error("Message() should return correct message")
	}
}

func TestContextErrorHelperFunctions(t *testing.T) {
	tests := []struct {
		name         string
		createFunc   func() *ContextError
		expectedOp   ContextOperation
		expectedType ContextErrorType
	}{
		{
			name:         "NewKeyNotFoundError",
			createFunc:   func() *ContextError { return NewKeyNotFoundError("user.id") },
			expectedOp:   OpGet,
			expectedType: ErrorTypeKeyNotFound,
		},
		{
			name:         "NewTypeMismatchContextError",
			createFunc:   func() *ContextError { return NewTypeMismatchContextError("user.age", "int", "string") },
			expectedOp:   OpGet,
			expectedType: ErrorTypeContextTypeMismatch,
		},
		{
			name:         "NewInvalidContextValueError",
			createFunc:   func() *ContextError { return NewInvalidContextValueError("user.email", "invalid format") },
			expectedOp:   OpSet,
			expectedType: ErrorTypeInvalidValue,
		},
		{
			name:         "NewTransactionFailedError",
			createFunc:   func() *ContextError { return NewTransactionFailedError("rollback failed") },
			expectedOp:   OpTransaction,
			expectedType: ErrorTypeTransactionFailed,
		},
		{
			name:         "NewStateCorruptionError",
			createFunc:   func() *ContextError { return NewStateCorruptionError("data", "invalid state") },
			expectedOp:   OpValidation,
			expectedType: ErrorTypeStateCorruption,
		},
		{
			name:         "NewAccessDeniedError",
			createFunc:   func() *ContextError { return NewAccessDeniedError("admin.config", "insufficient permissions") },
			expectedOp:   OpAccess,
			expectedType: ErrorTypeAccessDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.createFunc()

			if err.Operation() != tt.expectedOp {
				t.Errorf("expected operation %v, got %v", tt.expectedOp, err.Operation())
			}

			if err.ErrorType() != tt.expectedType {
				t.Errorf("expected error type %v, got %v", tt.expectedType, err.ErrorType())
			}
		})
	}
}

func TestContextErrorMethodChaining(t *testing.T) {
	cause := fmt.Errorf("original error")

	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "test").
		WithCause(cause).
		WithExpectedType("*UserProfile").
		WithActualType("nil").
		WithContextState("transaction_active", true).
		WithContextState("retry_count", 3).
		WithRecoverable(false).
		WithCode(ErrCodeNotFound)

	if err.Cause() != cause {
		t.Error("WithCause should set cause")
	}

	if err.ExpectedType() != "*UserProfile" {
		t.Error("WithExpectedType should set expected type")
	}

	if err.ActualType() != "nil" {
		t.Error("WithActualType should set actual type")
	}

	state := err.ContextState()
	if state["transaction_active"] != true {
		t.Error("WithContextState should set context state")
	}

	if state["retry_count"] != 3 {
		t.Error("WithContextState should set context state")
	}

	if err.Recoverable() {
		t.Error("WithRecoverable should set recoverable flag")
	}

	if err.Code() != ErrCodeNotFound {
		t.Error("WithCode should set error code")
	}
}

func TestContextErrorContext(t *testing.T) {
	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "test").
		WithExpectedType("*UserProfile").
		WithActualType("nil").
		WithContextState("transaction_id", "tx-123")

	ctx := err.Context()

	if ctx["context_key"] != "user.profile" {
		t.Error("Context should include context_key")
	}

	if ctx["operation"] != "get" {
		t.Error("Context should include operation")
	}

	if ctx["error_type"] != "key_not_found" {
		t.Error("Context should include error_type")
	}

	if ctx["expected_type"] != "*UserProfile" {
		t.Error("Context should include expected_type")
	}

	if ctx["actual_type"] != "nil" {
		t.Error("Context should include actual_type")
	}

	if ctx["transaction_id"] != "tx-123" {
		t.Error("Context should include context state")
	}
}

func TestContextErrorIs(t *testing.T) {
	err1 := NewKeyNotFoundError("key1")
	err2 := NewKeyNotFoundError("key2")

	// Same error code should match
	if !err1.Is(err2) {
		t.Error("errors with same code should match")
	}

	// Test with errors.Is
	target := NewContextError("any", OpGet, ErrorTypeKeyNotFound, "any").WithCode(ErrCodeNotFound)
	if !errors.Is(err1, target) {
		t.Error("errors.Is should work with ContextError")
	}
}

func TestContextErrorFormatting(t *testing.T) {
	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "profile not found").
		WithExpectedType("*UserProfile").
		WithActualType("nil")

	errStr := err.Error()

	expectedParts := []string{
		"context_key=user.profile",
		"operation=get",
		"error_type=key_not_found",
		"expected_type=*UserProfile",
		"actual_type=nil",
		"profile not found",
	}

	for _, part := range expectedParts {
		if !strings.Contains(errStr, part) {
			t.Errorf("error string should contain '%s', got: %s", part, errStr)
		}
	}
}

func TestContextErrorUnwrap(t *testing.T) {
	cause := fmt.Errorf("root cause")
	err := NewContextError("test.key", OpGet, ErrorTypeKeyNotFound, "test").WithCause(cause)

	if err.Unwrap() != cause {
		t.Error("Unwrap should return the original cause")
	}

	if errors.Unwrap(err) != cause {
		t.Error("errors.Unwrap should work with ContextError")
	}
}

func TestContextErrorOperations(t *testing.T) {
	operations := []ContextOperation{OpGet, OpSet, OpDelete, OpTransaction, OpValidation, OpAccess}

	for _, op := range operations {
		t.Run(string(op), func(t *testing.T) {
			err := NewContextError("test.key", op, ErrorTypeKeyNotFound, "test")

			if err.Operation() != op {
				t.Errorf("expected operation %v, got %v", op, err.Operation())
			}

			ctx := err.Context()
			if ctx["operation"] != string(op) {
				t.Error("context should include operation")
			}
		})
	}
}

func TestContextErrorTypes(t *testing.T) {
	errorTypes := []ContextErrorType{
		ErrorTypeKeyNotFound,
		ErrorTypeContextTypeMismatch,
		ErrorTypeInvalidValue,
		ErrorTypeTransactionFailed,
		ErrorTypeStateCorruption,
		ErrorTypeAccessDenied,
	}

	for _, errorType := range errorTypes {
		t.Run(string(errorType), func(t *testing.T) {
			err := NewContextError("test.key", OpGet, errorType, "test")

			if err.ErrorType() != errorType {
				t.Errorf("expected error type %v, got %v", errorType, err.ErrorType())
			}

			ctx := err.Context()
			if ctx["error_type"] != string(errorType) {
				t.Error("context should include error_type")
			}
		})
	}
}

func TestWrapContextError(t *testing.T) {
	cause := fmt.Errorf("original error")
	err := WrapContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "wrapper message", cause)

	if err.Cause() != cause {
		t.Error("WrapContextError should set cause")
	}

	if err.Message() != "wrapper message" {
		t.Error("WrapContextError should set message")
	}

	if err.ContextKey() != "user.profile" {
		t.Error("WrapContextError should set context key")
	}

	errStr := err.Error()
	if !strings.Contains(errStr, "original error") {
		t.Error("wrapped error string should include cause")
	}
}

// TestContextErrorComponent tests the Component() method
func TestContextErrorComponent(t *testing.T) {
	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "test")

	component := err.Component()
	if component != "context" {
		t.Errorf("Component() should return 'context', got %s", component)
	}
}

// TestContextErrorSeverity tests the Severity() method
func TestContextErrorSeverity(t *testing.T) {
	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "test")

	severity := err.Severity()
	if severity != SeverityError {
		t.Errorf("Severity() should return SeverityError, got %s", severity)
	}
}

// TestContextErrorCategory tests the Category() method
func TestContextErrorCategory(t *testing.T) {
	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "test")

	category := err.Category()
	if category != CategoryInternal {
		t.Errorf("Category() should return CategoryInternal, got %s", category)
	}
}

// TestContextErrorWithContextNilMap tests WithContext with nil contextState
func TestContextErrorWithContextNilMap(t *testing.T) {
	err := NewContextError("test.key", OpGet, ErrorTypeKeyNotFound, "test")
	err.contextState = nil

	result := err.WithContext("key", "value")

	if result == nil {
		t.Errorf("WithContext should return non-nil")
	}

	ctx := result.Context()
	if ctx["key"] != "value" {
		t.Errorf("WithContext should initialize nil map")
	}
}

// TestContextErrorRecovery tests the Recovery() method
func TestContextErrorRecovery(t *testing.T) {
	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "test")

	recovery := err.Recovery()
	if recovery != SuggestionFallback {
		t.Errorf("Recovery() should return SuggestionFallback, got %s", recovery)
	}
}

// TestContextErrorWithContextStateNilMap tests WithContextState with nil map
func TestContextErrorWithContextStateNilMap(t *testing.T) {
	err := NewContextError("test.key", OpGet, ErrorTypeKeyNotFound, "test")
	err.contextState = nil

	result := err.WithContextState("key", "value")

	if result == nil {
		t.Errorf("WithContextState should return non-nil")
	}

	ctx := result.ContextState()
	if ctx["key"] != "value" {
		t.Errorf("WithContextState should initialize nil map")
	}
}

// TestContextErrorWithCategory tests the WithCategory() method
func TestContextErrorWithCategory(t *testing.T) {
	err := NewContextError("test.key", OpGet, ErrorTypeKeyNotFound, "test")

	result := err.WithCategory(CategoryOperational)

	if result == nil {
		t.Errorf("WithCategory should return non-nil")
	}

	category := result.Category()
	if category != CategoryOperational {
		t.Errorf("WithCategory should update category, got %s", category)
	}
}

// TestContextErrorContextStateNilMap tests ContextState() with nil map
func TestContextErrorContextStateNilMap(t *testing.T) {
	err := NewContextError("test.key", OpGet, ErrorTypeKeyNotFound, "test")
	err.contextState = nil

	ctx := err.ContextState()
	if ctx == nil {
		t.Errorf("ContextState() should return empty map, not nil")
	}
	if len(ctx) != 0 {
		t.Errorf("ContextState() should return empty map")
	}
}

// TestContextErrorIsWithNonContextError tests Is() with non-ContextError
func TestContextErrorIsWithNonContextError(t *testing.T) {
	err := NewContextError("test.key", OpGet, ErrorTypeKeyNotFound, "test")

	stdErr := fmt.Errorf("standard error")
	if err.Is(stdErr) {
		t.Errorf("Is() should not match standard error")
	}
}
