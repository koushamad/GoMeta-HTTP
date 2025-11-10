package errors

import (
	"fmt"
	"strings"
)

// ContextOperation represents the type of context operation where an error occurred
type ContextOperation string

const (
	// OpGet indicates error during context value retrieval
	OpGet ContextOperation = "get"
	// OpSet indicates error during context value setting
	OpSet ContextOperation = "set"
	// OpDelete indicates error during context value deletion
	OpDelete ContextOperation = "delete"
	// OpTransaction indicates error during context transaction
	OpTransaction ContextOperation = "transaction"
	// OpValidation indicates error during context validation
	OpValidation ContextOperation = "validation"
	// OpAccess indicates error during context access
	OpAccess ContextOperation = "access"
)

// ContextErrorType represents the specific type of context error
type ContextErrorType string

const (
	// ErrorTypeKeyNotFound indicates a context key was not found
	ErrorTypeKeyNotFound ContextErrorType = "key_not_found"
	// ErrorTypeTypeMismatch indicates a type mismatch when retrieving context value
	ErrorTypeContextTypeMismatch ContextErrorType = "type_mismatch"
	// ErrorTypeInvalidValue indicates an invalid value was provided
	ErrorTypeInvalidValue ContextErrorType = "invalid_value"
	// ErrorTypeTransactionFailed indicates a context transaction failed
	ErrorTypeTransactionFailed ContextErrorType = "transaction_failed"
	// ErrorTypeStateCorruption indicates context state corruption
	ErrorTypeStateCorruption ContextErrorType = "state_corruption"
	// ErrorTypeAccessDenied indicates access to context was denied
	ErrorTypeAccessDenied ContextErrorType = "access_denied"
)

// ContextError represents a context-specific error with rich contextual information.
// It implements the CoreError interface and provides additional context-specific
// fields for better diagnostics and debugging.
//
// ContextError is used when errors occur during context operations:
//   - Context value retrieval (Get)
//   - Context value setting (Set)
//   - Context value deletion (Delete)
//   - Context transactions (Begin/Commit/Rollback)
//   - Context validation
//   - Context access control
//
// Example usage:
//
//	err := NewContextError("user.profile", OpGet, ErrorTypeKeyNotFound, "user profile not found in context")
//	err = err.WithExpectedType("*UserProfile")
//	err = err.WithContextState("transaction_active", true)
//	return err
type ContextError struct {
	// contextKey is the context key where the error occurred
	contextKey string

	// operation is the context operation that failed
	operation ContextOperation

	// errorType is the specific type of context error
	errorType ContextErrorType

	// code is the error code for programmatic error handling
	code ErrorCode

	// message is the human-readable error message
	message string

	// cause is the wrapped error (if any)
	cause error

	// expectedType is the expected type of the context value
	expectedType string

	// actualType is the actual type found in context
	actualType string

	// contextState contains context state information
	contextState map[string]interface{}

	// category is the error category
	category ErrorCategory

	// recovery is the suggested recovery strategy
	recovery RecoverySuggestion

	// recoverable indicates if this error is recoverable
	recoverable bool
}

// Ensure ContextError implements required interfaces at compile time
var _ error = (*ContextError)(nil)
var _ CoreError = (*ContextError)(nil)
var _ ErrorWithContext = (*ContextError)(nil)

// NewContextError creates a new ContextError with the specified parameters.
//
// Parameters:
//   - contextKey: The context key where the error occurred
//   - operation: The context operation that failed
//   - errorType: The specific type of context error
//   - message: Human-readable error message
//
// Returns a new ContextError with the specified parameters and default settings.
func NewContextError(contextKey string, operation ContextOperation, errorType ContextErrorType, message string) *ContextError {
	return &ContextError{
		contextKey:   contextKey,
		operation:    operation,
		errorType:    errorType,
		code:         ErrCodeInternal,
		message:      message,
		contextState: make(map[string]interface{}),
		category:     CategoryInternal,
		recovery:     SuggestionFallback,
		recoverable:  true,
	}
}

// Error implements the standard error interface.
// Returns a formatted error string with context key, operation, error type, and message.
func (e *ContextError) Error() string {
	var parts []string

	// Build error message with context info
	parts = append(parts, fmt.Sprintf("context_key=%s", e.contextKey))
	parts = append(parts, fmt.Sprintf("operation=%s", e.operation))
	parts = append(parts, fmt.Sprintf("error_type=%s", e.errorType))

	// Add type information if present
	if e.expectedType != "" {
		parts = append(parts, fmt.Sprintf("expected_type=%s", e.expectedType))
	}
	if e.actualType != "" {
		parts = append(parts, fmt.Sprintf("actual_type=%s", e.actualType))
	}

	// Add message
	parts = append(parts, e.message)

	// Add cause if present
	if e.cause != nil {
		return fmt.Sprintf("%s (cause: %v)", strings.Join(parts, " "), e.cause)
	}

	return strings.Join(parts, " ")
}

// Code returns the error code (implements CoreError).
func (e *ContextError) Code() ErrorCode {
	return e.code
}

// Component returns the component name (implements CoreError).
// For ContextError, this is always "context" as it represents context operations.
func (e *ContextError) Component() string {
	return "context"
}

// Message returns the human-readable error message without formatting (implements CoreError).
func (e *ContextError) Message() string {
	return e.message
}

// Severity returns the error severity (implements CoreError).
func (e *ContextError) Severity() Severity {
	// Context errors are typically errors, but could vary based on type
	return SeverityError
}

// Unwrap returns the wrapped error for error chain support (implements CoreError).
func (e *ContextError) Unwrap() error {
	return e.cause
}

// Category returns the error category (implements ErrorWithContext).
func (e *ContextError) Category() ErrorCategory {
	return e.category
}

// Cause returns the wrapped error (alias for Unwrap, implements ErrorWithContext).
func (e *ContextError) Cause() error {
	return e.cause
}

// Context returns the context-specific context map (implements ErrorWithContext).
// Returns a copy to prevent external modification.
func (e *ContextError) Context() map[string]interface{} {
	ctx := make(map[string]interface{})

	// Add context-specific fields
	ctx["context_key"] = e.contextKey
	ctx["operation"] = string(e.operation)
	ctx["error_type"] = string(e.errorType)

	if e.expectedType != "" {
		ctx["expected_type"] = e.expectedType
	}
	if e.actualType != "" {
		ctx["actual_type"] = e.actualType
	}

	// Merge context state
	for k, v := range e.contextState {
		ctx[k] = v
	}

	return ctx
}

// WithContext adds contextual information to the error (implements ErrorWithContext).
func (e *ContextError) WithContext(key string, value interface{}) ErrorWithContext {
	if e.contextState == nil {
		e.contextState = make(map[string]interface{})
	}
	e.contextState[key] = value
	return e
}

// Recovery returns the suggested recovery strategy (implements ErrorWithContext).
func (e *ContextError) Recovery() RecoverySuggestion {
	return e.recovery
}

// Recoverable returns whether this error is recoverable.
func (e *ContextError) Recoverable() bool {
	return e.recoverable
}

// WithCause sets the wrapped error (cause) for error chaining.
// Returns the ContextError for method chaining.
func (e *ContextError) WithCause(cause error) *ContextError {
	e.cause = cause
	return e
}

// WithExpectedType sets the expected type.
// Returns the ContextError for method chaining.
func (e *ContextError) WithExpectedType(expectedType string) *ContextError {
	e.expectedType = expectedType
	return e
}

// WithActualType sets the actual type found.
// Returns the ContextError for method chaining.
func (e *ContextError) WithActualType(actualType string) *ContextError {
	e.actualType = actualType
	return e
}

// WithContextState adds context state information.
// Returns the ContextError for method chaining.
func (e *ContextError) WithContextState(key string, value interface{}) *ContextError {
	if e.contextState == nil {
		e.contextState = make(map[string]interface{})
	}
	e.contextState[key] = value
	return e
}

// WithCategory sets the error category.
// Returns the ContextError for method chaining.
func (e *ContextError) WithCategory(category ErrorCategory) *ContextError {
	e.category = category
	return e
}

// WithRecovery sets the recovery suggestion.
// Returns the ContextError for method chaining.
func (e *ContextError) WithRecovery(recovery RecoverySuggestion) *ContextError {
	e.recovery = recovery
	return e
}

// WithRecoverable sets whether this error is recoverable.
// Returns the ContextError for method chaining.
func (e *ContextError) WithRecoverable(recoverable bool) *ContextError {
	e.recoverable = recoverable
	return e
}

// WithCode sets the error code.
// Returns the ContextError for method chaining.
func (e *ContextError) WithCode(code ErrorCode) *ContextError {
	e.code = code
	return e
}

// ContextKey returns the context key where the error occurred.
func (e *ContextError) ContextKey() string {
	return e.contextKey
}

// Operation returns the context operation that failed.
func (e *ContextError) Operation() ContextOperation {
	return e.operation
}

// ErrorType returns the specific type of context error.
func (e *ContextError) ErrorType() ContextErrorType {
	return e.errorType
}

// ExpectedType returns the expected type.
func (e *ContextError) ExpectedType() string {
	return e.expectedType
}

// ActualType returns the actual type found.
func (e *ContextError) ActualType() string {
	return e.actualType
}

// ContextState returns the context state information.
func (e *ContextError) ContextState() map[string]interface{} {
	if e.contextState == nil {
		return make(map[string]interface{})
	}
	// Return a copy to prevent external modification
	state := make(map[string]interface{})
	for k, v := range e.contextState {
		state[k] = v
	}
	return state
}

// Is implements error matching for errors.Is support.
// Two ContextErrors match if they have the same error code.
func (e *ContextError) Is(target error) bool {
	if te, ok := target.(*ContextError); ok {
		return e.code == te.code
	}
	return false
}

// Helper functions for creating common context errors

// NewKeyNotFoundError creates a ContextError for context key not found errors.
func NewKeyNotFoundError(contextKey string) *ContextError {
	message := fmt.Sprintf("context key '%s' not found", contextKey)
	return NewContextError(contextKey, OpGet, ErrorTypeKeyNotFound, message).
		WithCode(ErrCodeNotFound).
		WithRecoverable(true).
		WithRecovery(SuggestionFallback)
}

// NewTypeMismatchContextError creates a ContextError for type mismatch errors.
func NewTypeMismatchContextError(contextKey, expectedType, actualType string) *ContextError {
	message := fmt.Sprintf("context key '%s' has wrong type", contextKey)
	return NewContextError(contextKey, OpGet, ErrorTypeContextTypeMismatch, message).
		WithExpectedType(expectedType).
		WithActualType(actualType).
		WithCode(ErrCodeInvalidInput).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewInvalidContextValueError creates a ContextError for invalid value errors.
func NewInvalidContextValueError(contextKey, reason string) *ContextError {
	message := fmt.Sprintf("invalid value for context key '%s': %s", contextKey, reason)
	return NewContextError(contextKey, OpSet, ErrorTypeInvalidValue, message).
		WithCode(ErrCodeInvalidInput).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewTransactionFailedError creates a ContextError for transaction failures.
func NewTransactionFailedError(reason string) *ContextError {
	message := fmt.Sprintf("context transaction failed: %s", reason)
	return NewContextError("", OpTransaction, ErrorTypeTransactionFailed, message).
		WithCode(ErrCodeInternal).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewStateCorruptionError creates a ContextError for state corruption errors.
func NewStateCorruptionError(contextKey, reason string) *ContextError {
	message := fmt.Sprintf("context state corruption detected: %s", reason)
	return NewContextError(contextKey, OpValidation, ErrorTypeStateCorruption, message).
		WithCode(ErrCodeInternal).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewAccessDeniedError creates a ContextError for access denied errors.
func NewAccessDeniedError(contextKey, reason string) *ContextError {
	message := fmt.Sprintf("access denied to context key '%s': %s", contextKey, reason)
	return NewContextError(contextKey, OpAccess, ErrorTypeAccessDenied, message).
		WithCode(ErrCodeUnauthorized).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// WrapContextError wraps an existing error as a ContextError.
func WrapContextError(contextKey string, operation ContextOperation, errorType ContextErrorType, message string, cause error) *ContextError {
	return NewContextError(contextKey, operation, errorType, message).WithCause(cause)
}
