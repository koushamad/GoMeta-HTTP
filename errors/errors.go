package errors

import (
	"fmt"
	"strings"
)

// Error represents a structured GoMeta error with context and error chaining support
type Error struct {
	code        ErrorCode
	component   string
	message     string
	severity    Severity
	cause       error
	context     map[string]interface{}
	category    ErrorCategory
	recovery    RecoverySuggestion
	recoverable bool
}

// Ensure Error implements required interfaces at compile time
var _ error = (*Error)(nil)
var _ CoreError = (*Error)(nil)

// Error implements the error interface
func (e *Error) Error() string {
	var parts []string

	// Add error code and message
	parts = append(parts, fmt.Sprintf("%s: %s", e.code, e.message))

	// Add context if present
	if len(e.context) > 0 {
		var ctxParts []string
		for k, v := range e.context {
			ctxParts = append(ctxParts, fmt.Sprintf("%s=%v", k, v))
		}
		parts = append(parts, fmt.Sprintf("[%s]", strings.Join(ctxParts, ", ")))
	}

	// Add cause if present
	if e.cause != nil {
		parts = append(parts, fmt.Sprintf("(cause: %v)", e.cause))
	}

	return strings.Join(parts, " ")
}

// Unwrap implements the error unwrapping protocol for error chains
// This allows errors.Is and errors.Unwrap to work with our custom errors
func (e *Error) Unwrap() error {
	return e.cause
}

// Is implements the error matching protocol for error types
// This allows errors.Is to check if an error matches a specific type
func (e *Error) Is(target error) bool {
	if te, ok := target.(*Error); ok {
		return e.code == te.code
	}
	return false
}

// Code returns the error code (implements CoreError)
func (e *Error) Code() ErrorCode {
	return e.code
}

// Component returns the component where the error occurred (implements CoreError)
func (e *Error) Component() string {
	if e.component == "" {
		return "core"
	}
	return e.component
}

// Message returns the human-readable error message without error code prefix (implements CoreError)
// This provides clean error messages for display to users or structured logging.
func (e *Error) Message() string {
	return e.message
}

// Severity returns the error severity level (implements CoreError)
func (e *Error) Severity() Severity {
	if e.severity == "" {
		return SeverityError
	}
	return e.severity
}

// Context returns the error context map (implements CoreError)
// Returns a copy to prevent external modification.
func (e *Error) Context() map[string]interface{} {
	if e.context == nil {
		return make(map[string]interface{})
	}
	// Return a copy to prevent external modification
	ctx := make(map[string]interface{})
	for k, v := range e.context {
		ctx[k] = v
	}
	return ctx
}

// Category returns the error category
func (e *Error) Category() ErrorCategory {
	return e.category
}

// Cause returns the wrapped error (alias for Unwrap, for backwards compatibility)
func (e *Error) Cause() error {
	return e.cause
}

// WithContext adds or updates contextual information.
// Context values are included in the Error() output for better diagnostics.
// Returns the Error for method chaining.
//
// Example:
//
//	err := NewModuleNotFound("parser").
//	    WithContext("attempt", 1).
//	    WithContext("search_path", "/usr/local/modules")
//	// Error() output: "ERR_MODULE_NOT_FOUND: module 'parser' not found [attempt=1, search_path=/usr/local/modules]"
func (e *Error) WithContext(key string, value interface{}) *Error {
	if e.context == nil {
		e.context = make(map[string]interface{})
	}
	e.context[key] = value
	return e
}

// WithCause sets the cause (wrapped error) for this error
func (e *Error) WithCause(cause error) *Error {
	e.cause = cause
	return e
}

// WithDependencies adds dependency information to error context
func (e *Error) WithDependencies(deps []string) *Error {
	return e.WithContext("dependencies", deps)
}

// Typed context helper methods for common use cases

// WithModule adds module name to error context
func (e *Error) WithModule(module string) *Error {
	return e.WithContext("module", module)
}

// WithFile adds file path to error context
func (e *Error) WithFile(file string) *Error {
	return e.WithContext("file", file)
}

// WithLine adds line number to error context
func (e *Error) WithLine(line int) *Error {
	return e.WithContext("line", line)
}

// WithOperation adds operation name to error context
func (e *Error) WithOperation(operation string) *Error {
	return e.WithContext("operation", operation)
}

// WithUser adds user identifier to error context
func (e *Error) WithUser(user string) *Error {
	return e.WithContext("user", user)
}

// WithPath adds file/resource path to error context
func (e *Error) WithPath(path string) *Error {
	return e.WithContext("path", path)
}

// WithRequest adds request ID to error context
func (e *Error) WithRequest(requestID string) *Error {
	return e.WithContext("request_id", requestID)
}

// Recovery returns the recovery suggestion
func (e *Error) Recovery() RecoverySuggestion {
	return e.recovery
}

// Recoverable returns whether this error is recoverable
func (e *Error) Recoverable() bool {
	return e.recoverable
}

// newError creates a new Error with the specified parameters
func newError(code ErrorCode, message string, category ErrorCategory, recovery RecoverySuggestion, recoverable bool) *Error {
	return &Error{
		code:        code,
		component:   "core", // Default component
		message:     message,
		severity:    SeverityError, // Default severity
		category:    category,
		recovery:    recovery,
		recoverable: recoverable,
		context:     make(map[string]interface{}),
	}
}

// NewInvalidConfig creates a new invalid configuration error
func NewInvalidConfig(message string) *Error {
	return newError(
		ErrCodeInvalidConfig,
		message,
		CategoryConfiguration,
		SuggestionFailFast,
		false,
	)
}

// WrapInvalidConfig wraps an error as an invalid configuration error
func WrapInvalidConfig(cause error, message string) *Error {
	e := newError(
		ErrCodeInvalidConfig,
		message,
		CategoryConfiguration,
		SuggestionFailFast,
		false,
	)
	e.cause = cause
	return e
}

// NewInvalidConfigWithContext creates an invalid config error with context
func NewInvalidConfigWithContext(cause error, message string, ctx map[string]interface{}) *Error {
	e := newError(
		ErrCodeInvalidConfig,
		message,
		CategoryConfiguration,
		SuggestionFailFast,
		false,
	)
	e.cause = cause
	// Copy context to avoid external modifications
	for k, v := range ctx {
		e.context[k] = v
	}
	return e
}

// NewModuleNotFound creates a new module not found error
func NewModuleNotFound(moduleName string) *Error {
	e := newError(
		ErrCodeModuleNotFound,
		fmt.Sprintf("module '%s' not found", moduleName),
		CategoryOperational,
		SuggestionFallback,
		true,
	)
	e.context["module"] = moduleName
	return e
}

// WrapModuleNotFound wraps an error as a module not found error
func WrapModuleNotFound(cause error, moduleName string) *Error {
	e := newError(
		ErrCodeModuleNotFound,
		fmt.Sprintf("module '%s' not found", moduleName),
		CategoryOperational,
		SuggestionFallback,
		true,
	)
	e.cause = cause
	e.context["module"] = moduleName
	return e
}

// NewModuleLoadFailed creates a new module load failed error
func NewModuleLoadFailed(moduleName string, reason string) *Error {
	e := newError(
		ErrCodeModuleLoadFailed,
		fmt.Sprintf("failed to load module '%s': %s", moduleName, reason),
		CategoryOperational,
		SuggestionFailFast,
		false,
	)
	e.context["module"] = moduleName
	e.context["reason"] = reason
	return e
}

// WrapModuleLoadFailed wraps an error as a module load failed error
func WrapModuleLoadFailed(cause error, moduleName string) *Error {
	e := newError(
		ErrCodeModuleLoadFailed,
		fmt.Sprintf("failed to load module '%s'", moduleName),
		CategoryOperational,
		SuggestionFailFast,
		false,
	)
	e.cause = cause
	e.context["module"] = moduleName
	return e
}

// NewNotFound creates a new not found error for a resource
func NewNotFound(resourceType, identifier string) *Error {
	e := newError(
		ErrCodeNotFound,
		fmt.Sprintf("%s '%s' not found", resourceType, identifier),
		CategoryOperational,
		SuggestionFallback,
		true,
	)
	e.context["resource_type"] = resourceType
	e.context["identifier"] = identifier
	return e
}

// WrapNotFound wraps an error as a not found error
func WrapNotFound(cause error, resourceType, identifier string) *Error {
	e := newError(
		ErrCodeNotFound,
		fmt.Sprintf("%s '%s' not found", resourceType, identifier),
		CategoryOperational,
		SuggestionFallback,
		true,
	)
	e.cause = cause
	e.context["resource_type"] = resourceType
	e.context["identifier"] = identifier
	return e
}

// NewInvalidInput creates a new invalid input error
func NewInvalidInput(fieldName, reason string) *Error {
	e := newError(
		ErrCodeInvalidInput,
		fmt.Sprintf("invalid input: %s (%s)", fieldName, reason),
		CategoryLogical,
		SuggestionFailFast,
		false,
	)
	e.context["field"] = fieldName
	e.context["reason"] = reason
	return e
}

// WrapInvalidInput wraps an error as an invalid input error
func WrapInvalidInput(cause error, fieldName, reason string) *Error {
	e := newError(
		ErrCodeInvalidInput,
		fmt.Sprintf("invalid input: %s (%s)", fieldName, reason),
		CategoryLogical,
		SuggestionFailFast,
		false,
	)
	e.cause = cause
	e.context["field"] = fieldName
	e.context["reason"] = reason
	return e
}

// NewInternal creates a new internal error
func NewInternal(message string) *Error {
	return newError(
		ErrCodeInternal,
		message,
		CategoryInternal,
		SuggestionFailFast,
		false,
	)
}

// WrapInternal wraps an error as an internal error
func WrapInternal(cause error, message string) *Error {
	e := newError(
		ErrCodeInternal,
		message,
		CategoryInternal,
		SuggestionFailFast,
		false,
	)
	e.cause = cause
	return e
}

// NewDatabase creates a new database error
func NewDatabase(operation, message string) *Error {
	e := newError(
		ErrCodeDatabase,
		fmt.Sprintf("database error during %s: %s", operation, message),
		CategoryExternal,
		SuggestionRetry,
		true,
	)
	e.context["operation"] = operation
	return e
}

// WrapDatabase wraps an error as a database error
func WrapDatabase(cause error, operation string) *Error {
	e := newError(
		ErrCodeDatabase,
		fmt.Sprintf("database error during %s", operation),
		CategoryExternal,
		SuggestionRetry,
		true,
	)
	e.cause = cause
	e.context["operation"] = operation
	return e
}

// NewFileSystem creates a new file system error
func NewFileSystem(operation, filePath, message string) *Error {
	e := newError(
		ErrCodeFileSystem,
		fmt.Sprintf("file system error during %s: %s", operation, message),
		CategoryOperational,
		SuggestionRetry,
		true,
	)
	e.context["operation"] = operation
	e.context["file_path"] = filePath
	return e
}

// WrapFileSystem wraps an error as a file system error
func WrapFileSystem(cause error, operation, filePath string) *Error {
	e := newError(
		ErrCodeFileSystem,
		fmt.Sprintf("file system error during %s on %s", operation, filePath),
		CategoryOperational,
		SuggestionRetry,
		true,
	)
	e.cause = cause
	e.context["operation"] = operation
	e.context["file_path"] = filePath
	return e
}

// NewUnauthorized creates a new unauthorized error
func NewUnauthorized(resource string) *Error {
	e := newError(
		ErrCodeUnauthorized,
		fmt.Sprintf("unauthorized access to %s", resource),
		CategoryLogical,
		SuggestionFailFast,
		false,
	)
	e.context["resource"] = resource
	return e
}

// NewDependencyFailed creates a new dependency failed error
func NewDependencyFailed(dependencyName, reason string) *Error {
	e := newError(
		ErrCodeDependencyFailed,
		fmt.Sprintf("dependency '%s' failed: %s", dependencyName, reason),
		CategoryOperational,
		SuggestionFallback,
		true,
	)
	e.context["dependency"] = dependencyName
	e.context["reason"] = reason
	return e
}

// WrapDependencyFailed wraps an error as a dependency failed error
func WrapDependencyFailed(cause error, dependencyName string) *Error {
	e := newError(
		ErrCodeDependencyFailed,
		fmt.Sprintf("dependency '%s' failed", dependencyName),
		CategoryOperational,
		SuggestionFallback,
		true,
	)
	e.cause = cause
	e.context["dependency"] = dependencyName
	return e
}

// NewCircularDependency creates a new circular dependency error
func NewCircularDependency(chain []string) *Error {
	e := newError(
		ErrCodeCircularDep,
		fmt.Sprintf("circular dependency detected: %v", chain),
		CategoryLogical,
		SuggestionFailFast,
		false,
	)
	e.context["dependency_chain"] = chain
	return e
}

// NewValidationFailed creates a new validation error
func NewValidationFailed(subject, reason string) *Error {
	e := newError(
		ErrCodeValidationFailed,
		fmt.Sprintf("validation failed for %s: %s", subject, reason),
		CategoryLogical,
		SuggestionFailFast,
		false,
	)
	e.context["subject"] = subject
	e.context["reason"] = reason
	return e
}

// WrapValidationFailed wraps an error as a validation error
func WrapValidationFailed(cause error, subject, reason string) *Error {
	e := newError(
		ErrCodeValidationFailed,
		fmt.Sprintf("validation failed for %s: %s", subject, reason),
		CategoryLogical,
		SuggestionFailFast,
		false,
	)
	e.cause = cause
	e.context["subject"] = subject
	e.context["reason"] = reason
	return e
}

// NewCircuitOpenError creates a new circuit breaker open error
// This error is recoverable - the caller should retry after the reset timeout
func NewCircuitOpenError(breakerName string) *Error {
	e := newError(
		ErrCodeCircuitOpen,
		fmt.Sprintf("circuit breaker '%s' is open", breakerName),
		CategoryOperational,
		SuggestionRetry,
		true, // Recoverable: can retry after reset timeout
	)
	e.context["breaker"] = breakerName
	return e
}
