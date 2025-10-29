package errors

// ErrorCode represents a machine-readable error code for categorization and programmatic handling
type ErrorCode string

// Error code constants for all GoMeta-specific errors
const (
	ErrCodeInvalidConfig     ErrorCode = "ERR_INVALID_CONFIG"
	ErrCodeModuleNotFound    ErrorCode = "ERR_MODULE_NOT_FOUND"
	ErrCodeModuleLoadFailed  ErrorCode = "ERR_MODULE_LOAD_FAILED"
	ErrCodeNotFound          ErrorCode = "ERR_NOT_FOUND"
	ErrCodeInvalidInput      ErrorCode = "ERR_INVALID_INPUT"
	ErrCodeInternal          ErrorCode = "ERR_INTERNAL"
	ErrCodeDatabase          ErrorCode = "ERR_DATABASE"
	ErrCodeFileSystem        ErrorCode = "ERR_FILE_SYSTEM"
	ErrCodeUnauthorized      ErrorCode = "ERR_UNAUTHORIZED"
	ErrCodeDependencyFailed  ErrorCode = "ERR_DEPENDENCY_FAILED"
	ErrCodeCircularDep       ErrorCode = "ERR_CIRCULAR_DEPENDENCY"
	ErrCodeValidationFailed  ErrorCode = "ERR_VALIDATION_FAILED"
	ErrCodeCircuitOpen       ErrorCode = "ERR_CIRCUIT_OPEN"
	ErrCodeRetryExhausted    ErrorCode = "ERR_RETRY_EXHAUSTED"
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

// ErrorWithContext represents an error that can carry contextual information
type ErrorWithContext interface {
	error
	Code() ErrorCode
	Category() ErrorCategory
	Cause() error
	Context() map[string]interface{}
	WithContext(key string, value interface{}) ErrorWithContext
	Recovery() RecoverySuggestion
}

// ErrorMetadata provides metadata about an error for analysis and logging
type ErrorMetadata struct {
	Code       ErrorCode
	Category   ErrorCategory
	Recoverable bool
	Message    string
	StackTrace string
}
