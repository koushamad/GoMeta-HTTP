package errors

// ErrorCode represents a machine-readable error code for categorization and programmatic handling
type ErrorCode string

// Error code constants for all GoMeta-specific errors
const (
	ErrCodeInvalidConfig    ErrorCode = "ERR_INVALID_CONFIG"
	ErrCodeModuleNotFound   ErrorCode = "ERR_MODULE_NOT_FOUND"
	ErrCodeModuleLoadFailed ErrorCode = "ERR_MODULE_LOAD_FAILED"
	ErrCodeNotFound         ErrorCode = "ERR_NOT_FOUND"
	ErrCodeInvalidInput     ErrorCode = "ERR_INVALID_INPUT"
	ErrCodeInternal         ErrorCode = "ERR_INTERNAL"
	ErrCodeDatabase         ErrorCode = "ERR_DATABASE"
	ErrCodeFileSystem       ErrorCode = "ERR_FILE_SYSTEM"
	ErrCodeUnauthorized     ErrorCode = "ERR_UNAUTHORIZED"
	ErrCodeDependencyFailed ErrorCode = "ERR_DEPENDENCY_FAILED"
	ErrCodeCircularDep      ErrorCode = "ERR_CIRCULAR_DEPENDENCY"
	ErrCodeValidationFailed ErrorCode = "ERR_VALIDATION_FAILED"
	ErrCodeCircuitOpen      ErrorCode = "ERR_CIRCUIT_OPEN"
	ErrCodeRetryExhausted   ErrorCode = "ERR_RETRY_EXHAUSTED"
)

// ErrorCategory represents the category of an error for handling and recovery decisions
type ErrorCategory string

const (
	// CategoryOperational: Errors that represent operational issues (e.g., file not found)
	CategoryOperational ErrorCategory = "operational"
	// CategoryConfiguration: Errors related to configuration issues
	CategoryConfiguration ErrorCategory = "configuration"
	// CategoryLogical: Errors in application logic (e.g., invalid input)
	CategoryLogical ErrorCategory = "logical"
	// CategoryExternal: Errors from external dependencies or systems
	CategoryExternal ErrorCategory = "external"
	// CategoryInternal: Internal framework errors
	CategoryInternal ErrorCategory = "internal"
)

// RecoverySuggestion provides guidance on whether an error is recoverable
type RecoverySuggestion string

const (
	// SuggestionFailFast: Error is not recoverable, fail immediately
	SuggestionFailFast RecoverySuggestion = "fail_fast"
	// SuggestionRetry: Error might be recoverable with retry
	SuggestionRetry RecoverySuggestion = "retry"
	// SuggestionFallback: Error allows graceful fallback/degradation
	SuggestionFallback RecoverySuggestion = "fallback"
	// SuggestionLog: Error should be logged but application can continue
	SuggestionLog RecoverySuggestion = "log"
)

// CoreError is the fundamental error interface for GoMeta.
// All GoMeta errors must implement this interface to ensure consistent error handling
// across the framework. It provides the minimum set of methods needed for robust
// error diagnostics and error chain support.
//
// This interface extends the standard Go error interface with:
//   - Code(): Machine-readable error code for programmatic error handling
//   - Message(): Human-readable error message without error code prefix
//   - Unwrap(): Error chain support for error wrapping (errors.Is/As compatibility)
//
// Example implementation:
//
//	type MyError struct {
//	    code    ErrorCode
//	    message string
//	    cause   error
//	}
//
//	func (e *MyError) Error() string { return fmt.Sprintf("%s: %s", e.code, e.message) }
//	func (e *MyError) Code() ErrorCode { return e.code }
//	func (e *MyError) Message() string { return e.message }
//	func (e *MyError) Unwrap() error { return e.cause }
type CoreError interface {
	error // Standard Go error interface (provides Error() string method)

	// Code returns the machine-readable error code for programmatic handling.
	// Error codes allow callers to identify specific error types without
	// relying on error message string matching.
	Code() ErrorCode

	// Message returns the human-readable error message without any formatting
	// or error code prefix. This is useful for displaying clean error messages
	// to end users or in logs where the code is displayed separately.
	Message() string

	// Unwrap returns the wrapped error (if any) to support error chains.
	// This enables compatibility with Go 1.13+ error wrapping and allows
	// errors.Is() and errors.As() to work correctly with GoMeta errors.
	// Returns nil if this error does not wrap another error.
	Unwrap() error
}

// ErrorWithContext represents an error that can carry contextual information
// beyond the core error data. This extends CoreError with additional methods
// for error categorization, recovery suggestions, and dynamic context.
type ErrorWithContext interface {
	CoreError // Extends CoreError with core error methods

	// Category returns the category of this error for classification
	Category() ErrorCategory

	// Cause returns the wrapped error (alias for Unwrap for backwards compatibility)
	Cause() error

	// Context returns the contextual data associated with this error
	Context() map[string]interface{}

	// WithContext adds contextual information to the error
	WithContext(key string, value interface{}) ErrorWithContext

	// Recovery returns the suggested recovery strategy for this error
	Recovery() RecoverySuggestion
}

// ErrorMetadata provides metadata about an error for analysis and logging
type ErrorMetadata struct {
	Code        ErrorCode
	Category    ErrorCategory
	Recoverable bool
	Message     string
	StackTrace  string
}
