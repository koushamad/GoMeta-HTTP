package errors

import (
	"fmt"
	"strings"
)

// ModulePhase represents the lifecycle phase where a module error occurred
type ModulePhase string

const (
	// PhaseInit indicates error occurred during module initialization
	PhaseInit ModulePhase = "init"
	// PhaseProcess indicates error occurred during module processing
	PhaseProcess ModulePhase = "process"
	// PhaseShutdown indicates error occurred during module shutdown
	PhaseShutdown ModulePhase = "shutdown"
	// PhaseRegistration indicates error occurred during module registration
	PhaseRegistration ModulePhase = "registration"
	// PhaseValidation indicates error occurred during module validation
	PhaseValidation ModulePhase = "validation"
)

// ModuleError represents a module-specific error with rich contextual information.
// It implements the CoreError interface and provides additional module-specific
// fields for better diagnostics and debugging.
//
// ModuleError is used when errors occur during module lifecycle operations:
//   - Module registration and validation
//   - Module initialization (Init phase)
//   - Module processing (Process phase)
//   - Module shutdown (Shutdown phase)
//   - Module dependency resolution
//
// Example usage:
//
//	err := NewModuleError("parser", PhaseInit, ErrCodeModuleLoadFailed, "failed to load parser configuration")
//	err = err.WithDependencies([]string{"config", "logger"})
//	err = err.WithModuleContext("config_path", "/etc/parser.yaml")
//	return err
type ModuleError struct {
	// moduleName is the name of the module where the error occurred
	moduleName string

	// phase is the lifecycle phase where the error occurred
	phase ModulePhase

	// code is the error code for programmatic error handling
	code ErrorCode

	// message is the human-readable error message
	message string

	// cause is the wrapped error (if any)
	cause error

	// dependencies are the module dependencies (if relevant to the error)
	dependencies []string

	// moduleContext contains module-specific contextual data
	moduleContext map[string]interface{}

	// category is the error category
	category ErrorCategory

	// recovery is the suggested recovery strategy
	recovery RecoverySuggestion

	// recoverable indicates if this error is recoverable
	recoverable bool
}

// Ensure ModuleError implements required interfaces at compile time
var _ error = (*ModuleError)(nil)
var _ CoreError = (*ModuleError)(nil)
var _ ErrorWithContext = (*ModuleError)(nil)

// NewModuleError creates a new ModuleError with the specified parameters.
//
// Parameters:
//   - moduleName: Name of the module where the error occurred
//   - phase: Lifecycle phase where the error occurred
//   - code: Error code for programmatic handling
//   - message: Human-readable error message
//
// Returns a new ModuleError with the specified parameters and default category/recovery settings.
func NewModuleError(moduleName string, phase ModulePhase, code ErrorCode, message string) *ModuleError {
	return &ModuleError{
		moduleName:    moduleName,
		phase:         phase,
		code:          code,
		message:       message,
		moduleContext: make(map[string]interface{}),
		category:      CategoryOperational,
		recovery:      SuggestionFallback,
		recoverable:   true,
	}
}

// Error implements the standard error interface.
// Returns a formatted error string with module name, phase, code, and message.
func (e *ModuleError) Error() string {
	var parts []string

	// Build error message with module context
	parts = append(parts, fmt.Sprintf("module=%s", e.moduleName))
	parts = append(parts, fmt.Sprintf("phase=%s", e.phase))
	parts = append(parts, fmt.Sprintf("code=%s", e.code))

	// Add dependencies if present
	if len(e.dependencies) > 0 {
		parts = append(parts, fmt.Sprintf("dependencies=[%s]", strings.Join(e.dependencies, ", ")))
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
func (e *ModuleError) Code() ErrorCode {
	return e.code
}

// Component returns the component name (implements CoreError).
// For ModuleError, this is the module name.
func (e *ModuleError) Component() string {
	return e.moduleName
}

// Message returns the human-readable error message without formatting (implements CoreError).
func (e *ModuleError) Message() string {
	return e.message
}

// Severity returns the error severity (implements CoreError).
func (e *ModuleError) Severity() Severity {
	// Module errors are typically critical
	return SeverityError
}

// Context returns the error context map (implements CoreError).
// Returns a copy to prevent external modification.
func (e *ModuleError) Context() map[string]interface{} {
	ctx := make(map[string]interface{})

	// Add module-specific fields
	ctx["module"] = e.moduleName
	ctx["phase"] = string(e.phase)

	if len(e.dependencies) > 0 {
		ctx["dependencies"] = e.dependencies
	}

	// Merge module context
	for k, v := range e.moduleContext {
		ctx[k] = v
	}

	return ctx
}

// Unwrap returns the wrapped error for error chain support (implements CoreError).
func (e *ModuleError) Unwrap() error {
	return e.cause
}

// Category returns the error category (implements ErrorWithContext).
func (e *ModuleError) Category() ErrorCategory {
	return e.category
}

// Cause returns the wrapped error (alias for Unwrap, implements ErrorWithContext).
func (e *ModuleError) Cause() error {
	return e.cause
}

// WithContext adds contextual information to the error (implements ErrorWithContext).
func (e *ModuleError) WithContext(key string, value interface{}) ErrorWithContext {
	if e.moduleContext == nil {
		e.moduleContext = make(map[string]interface{})
	}
	e.moduleContext[key] = value
	return e
}

// Recovery returns the suggested recovery strategy (implements ErrorWithContext).
func (e *ModuleError) Recovery() RecoverySuggestion {
	return e.recovery
}

// Recoverable returns whether this error is recoverable.
func (e *ModuleError) Recoverable() bool {
	return e.recoverable
}

// WithCause sets the wrapped error (cause) for error chaining.
// Returns the ModuleError for method chaining.
func (e *ModuleError) WithCause(cause error) *ModuleError {
	e.cause = cause
	return e
}

// WithDependencies sets the module dependencies relevant to this error.
// Returns the ModuleError for method chaining.
func (e *ModuleError) WithDependencies(dependencies []string) *ModuleError {
	e.dependencies = dependencies
	return e
}

// WithModuleContext adds module-specific contextual data.
// Returns the ModuleError for method chaining.
func (e *ModuleError) WithModuleContext(key string, value interface{}) *ModuleError {
	if e.moduleContext == nil {
		e.moduleContext = make(map[string]interface{})
	}
	e.moduleContext[key] = value
	return e
}

// WithCategory sets the error category.
// Returns the ModuleError for method chaining.
func (e *ModuleError) WithCategory(category ErrorCategory) *ModuleError {
	e.category = category
	return e
}

// WithRecovery sets the recovery suggestion.
// Returns the ModuleError for method chaining.
func (e *ModuleError) WithRecovery(recovery RecoverySuggestion) *ModuleError {
	e.recovery = recovery
	return e
}

// WithRecoverable sets whether this error is recoverable.
// Returns the ModuleError for method chaining.
func (e *ModuleError) WithRecoverable(recoverable bool) *ModuleError {
	e.recoverable = recoverable
	return e
}

// ModuleName returns the name of the module where the error occurred.
func (e *ModuleError) ModuleName() string {
	return e.moduleName
}

// Phase returns the lifecycle phase where the error occurred.
func (e *ModuleError) Phase() ModulePhase {
	return e.phase
}

// Dependencies returns the module dependencies (if relevant to the error).
func (e *ModuleError) Dependencies() []string {
	if e.dependencies == nil {
		return []string{}
	}
	// Return a copy to prevent external modification
	deps := make([]string, len(e.dependencies))
	copy(deps, e.dependencies)
	return deps
}

// ModuleContext returns the module-specific context data.
func (e *ModuleError) ModuleContext() map[string]interface{} {
	if e.moduleContext == nil {
		return make(map[string]interface{})
	}
	// Return a copy to prevent external modification
	ctx := make(map[string]interface{})
	for k, v := range e.moduleContext {
		ctx[k] = v
	}
	return ctx
}

// Is implements error matching for errors.Is support.
// Two ModuleErrors match if they have the same error code.
func (e *ModuleError) Is(target error) bool {
	if te, ok := target.(*ModuleError); ok {
		return e.code == te.code
	}
	return false
}

// Helper functions for creating common module errors

// NewModuleInitError creates a ModuleError for initialization phase errors.
func NewModuleInitError(moduleName, message string) *ModuleError {
	return NewModuleError(moduleName, PhaseInit, ErrCodeModuleLoadFailed, message).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewModuleProcessError creates a ModuleError for processing phase errors.
func NewModuleProcessError(moduleName, message string) *ModuleError {
	return NewModuleError(moduleName, PhaseProcess, ErrCodeInternal, message).
		WithRecoverable(true).
		WithRecovery(SuggestionRetry)
}

// NewModuleShutdownError creates a ModuleError for shutdown phase errors.
func NewModuleShutdownError(moduleName, message string) *ModuleError {
	return NewModuleError(moduleName, PhaseShutdown, ErrCodeInternal, message).
		WithRecoverable(false).
		WithRecovery(SuggestionLog)
}

// NewModuleDependencyError creates a ModuleError for dependency resolution errors.
func NewModuleDependencyError(moduleName string, missingDeps []string) *ModuleError {
	message := fmt.Sprintf("missing dependencies: %s", strings.Join(missingDeps, ", "))
	return NewModuleError(moduleName, PhaseValidation, ErrCodeDependencyFailed, message).
		WithDependencies(missingDeps).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewModuleNotFoundError creates a ModuleError for module not found errors.
func NewModuleNotFoundError(moduleName string) *ModuleError {
	message := fmt.Sprintf("module '%s' not found", moduleName)
	return NewModuleError(moduleName, PhaseRegistration, ErrCodeModuleNotFound, message).
		WithRecoverable(true).
		WithRecovery(SuggestionFallback)
}

// WrapModuleError wraps an existing error as a ModuleError.
func WrapModuleError(moduleName string, phase ModulePhase, code ErrorCode, message string, cause error) *ModuleError {
	return NewModuleError(moduleName, phase, code, message).WithCause(cause)
}
