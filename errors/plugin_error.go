package errors

import (
	"fmt"
	"strings"
)

// PluginPhase represents the lifecycle phase where a plugin error occurred
type PluginPhase string

const (
	// PhasePluginLoad indicates error occurred during plugin loading
	PhasePluginLoad PluginPhase = "load"
	// PhasePluginInit indicates error occurred during plugin initialization
	PhasePluginInit PluginPhase = "init"
	// PhasePluginExecute indicates error occurred during plugin execution
	PhasePluginExecute PluginPhase = "execute"
	// PhasePluginUnload indicates error occurred during plugin unloading
	PhasePluginUnload PluginPhase = "unload"
	// PhasePluginValidation indicates error occurred during plugin validation
	PhasePluginValidation PluginPhase = "validation"
	// PhasePluginDiscovery indicates error occurred during plugin discovery
	PhasePluginDiscovery PluginPhase = "discovery"
)

// PluginError represents a plugin-specific error with rich contextual information.
// It implements the CoreError interface and provides additional plugin-specific
// fields for better diagnostics and debugging.
//
// PluginError is used when errors occur during plugin lifecycle operations:
//   - Plugin discovery and loading
//   - Plugin initialization
//   - Plugin execution
//   - Plugin unloading and cleanup
//   - Plugin dependency resolution
//   - Plugin validation
//
// Example usage:
//
//	err := NewPluginError("auth-plugin", PhasePluginLoad, ErrCodeModuleLoadFailed, "failed to load plugin")
//	err = err.WithVersion("1.2.3")
//	err = err.WithPath("/plugins/auth-plugin.so")
//	err = err.WithDependencies([]string{"crypto", "jwt"})
//	return err
type PluginError struct {
	// pluginName is the name of the plugin where the error occurred
	pluginName string

	// phase is the lifecycle phase where the error occurred
	phase PluginPhase

	// code is the error code for programmatic error handling
	code ErrorCode

	// message is the human-readable error message
	message string

	// cause is the wrapped error (if any)
	cause error

	// version is the plugin version
	version string

	// path is the plugin file path or location
	path string

	// dependencies are the plugin dependencies (if relevant to the error)
	dependencies []string

	// pluginContext contains plugin-specific contextual data
	pluginContext map[string]interface{}

	// category is the error category
	category ErrorCategory

	// recovery is the suggested recovery strategy
	recovery RecoverySuggestion

	// recoverable indicates if this error is recoverable
	recoverable bool
}

// Ensure PluginError implements required interfaces at compile time
var _ error = (*PluginError)(nil)
var _ CoreError = (*PluginError)(nil)
var _ ErrorWithContext = (*PluginError)(nil)

// NewPluginError creates a new PluginError with the specified parameters.
//
// Parameters:
//   - pluginName: Name of the plugin where the error occurred
//   - phase: Lifecycle phase where the error occurred
//   - code: Error code for programmatic handling
//   - message: Human-readable error message
//
// Returns a new PluginError with the specified parameters and default category/recovery settings.
func NewPluginError(pluginName string, phase PluginPhase, code ErrorCode, message string) *PluginError {
	return &PluginError{
		pluginName:    pluginName,
		phase:         phase,
		code:          code,
		message:       message,
		pluginContext: make(map[string]interface{}),
		category:      CategoryExternal,
		recovery:      SuggestionFallback,
		recoverable:   true,
	}
}

// Error implements the standard error interface.
// Returns a formatted error string with plugin name, phase, code, and message.
func (e *PluginError) Error() string {
	var parts []string

	// Build error message with plugin context
	parts = append(parts, fmt.Sprintf("plugin=%s", e.pluginName))
	parts = append(parts, fmt.Sprintf("phase=%s", e.phase))
	parts = append(parts, fmt.Sprintf("code=%s", e.code))

	// Add version if present
	if e.version != "" {
		parts = append(parts, fmt.Sprintf("version=%s", e.version))
	}

	// Add path if present
	if e.path != "" {
		parts = append(parts, fmt.Sprintf("path=%s", e.path))
	}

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
func (e *PluginError) Code() ErrorCode {
	return e.code
}

// Component returns the component name (implements CoreError).
// For PluginError, this is the plugin name.
func (e *PluginError) Component() string {
	return e.pluginName
}

// Message returns the human-readable error message without formatting (implements CoreError).
func (e *PluginError) Message() string {
	return e.message
}

// Severity returns the error severity (implements CoreError).
func (e *PluginError) Severity() Severity {
	// Plugin errors are typically errors, but some may be warnings
	return SeverityError
}

// Unwrap returns the wrapped error for error chain support (implements CoreError).
func (e *PluginError) Unwrap() error {
	return e.cause
}

// Category returns the error category (implements ErrorWithContext).
func (e *PluginError) Category() ErrorCategory {
	return e.category
}

// Cause returns the wrapped error (alias for Unwrap, implements ErrorWithContext).
func (e *PluginError) Cause() error {
	return e.cause
}

// Context returns the plugin-specific context map (implements ErrorWithContext).
// Returns a copy to prevent external modification.
func (e *PluginError) Context() map[string]interface{} {
	ctx := make(map[string]interface{})

	// Add plugin-specific fields
	ctx["plugin"] = e.pluginName
	ctx["phase"] = string(e.phase)

	if e.version != "" {
		ctx["version"] = e.version
	}
	if e.path != "" {
		ctx["path"] = e.path
	}
	if len(e.dependencies) > 0 {
		ctx["dependencies"] = e.dependencies
	}

	// Merge plugin context
	for k, v := range e.pluginContext {
		ctx[k] = v
	}

	return ctx
}

// WithContext adds contextual information to the error (implements ErrorWithContext).
func (e *PluginError) WithContext(key string, value interface{}) ErrorWithContext {
	if e.pluginContext == nil {
		e.pluginContext = make(map[string]interface{})
	}
	e.pluginContext[key] = value
	return e
}

// Recovery returns the suggested recovery strategy (implements ErrorWithContext).
func (e *PluginError) Recovery() RecoverySuggestion {
	return e.recovery
}

// Recoverable returns whether this error is recoverable.
func (e *PluginError) Recoverable() bool {
	return e.recoverable
}

// WithCause sets the wrapped error (cause) for error chaining.
// Returns the PluginError for method chaining.
func (e *PluginError) WithCause(cause error) *PluginError {
	e.cause = cause
	return e
}

// WithVersion sets the plugin version.
// Returns the PluginError for method chaining.
func (e *PluginError) WithVersion(version string) *PluginError {
	e.version = version
	return e
}

// WithPath sets the plugin file path or location.
// Returns the PluginError for method chaining.
func (e *PluginError) WithPath(path string) *PluginError {
	e.path = path
	return e
}

// WithDependencies sets the plugin dependencies relevant to this error.
// Returns the PluginError for method chaining.
func (e *PluginError) WithDependencies(dependencies []string) *PluginError {
	e.dependencies = dependencies
	return e
}

// WithPluginContext adds plugin-specific contextual data.
// Returns the PluginError for method chaining.
func (e *PluginError) WithPluginContext(key string, value interface{}) *PluginError {
	if e.pluginContext == nil {
		e.pluginContext = make(map[string]interface{})
	}
	e.pluginContext[key] = value
	return e
}

// WithCategory sets the error category.
// Returns the PluginError for method chaining.
func (e *PluginError) WithCategory(category ErrorCategory) *PluginError {
	e.category = category
	return e
}

// WithRecovery sets the recovery suggestion.
// Returns the PluginError for method chaining.
func (e *PluginError) WithRecovery(recovery RecoverySuggestion) *PluginError {
	e.recovery = recovery
	return e
}

// WithRecoverable sets whether this error is recoverable.
// Returns the PluginError for method chaining.
func (e *PluginError) WithRecoverable(recoverable bool) *PluginError {
	e.recoverable = recoverable
	return e
}

// PluginName returns the name of the plugin where the error occurred.
func (e *PluginError) PluginName() string {
	return e.pluginName
}

// Phase returns the lifecycle phase where the error occurred.
func (e *PluginError) Phase() PluginPhase {
	return e.phase
}

// Version returns the plugin version.
func (e *PluginError) Version() string {
	return e.version
}

// Path returns the plugin file path or location.
func (e *PluginError) Path() string {
	return e.path
}

// Dependencies returns the plugin dependencies (if relevant to the error).
func (e *PluginError) Dependencies() []string {
	if e.dependencies == nil {
		return []string{}
	}
	// Return a copy to prevent external modification
	deps := make([]string, len(e.dependencies))
	copy(deps, e.dependencies)
	return deps
}

// PluginContext returns the plugin-specific context data.
func (e *PluginError) PluginContext() map[string]interface{} {
	if e.pluginContext == nil {
		return make(map[string]interface{})
	}
	// Return a copy to prevent external modification
	ctx := make(map[string]interface{})
	for k, v := range e.pluginContext {
		ctx[k] = v
	}
	return ctx
}

// Is implements error matching for errors.Is support.
// Two PluginErrors match if they have the same error code.
func (e *PluginError) Is(target error) bool {
	if te, ok := target.(*PluginError); ok {
		return e.code == te.code
	}
	return false
}

// Helper functions for creating common plugin errors

// NewPluginLoadError creates a PluginError for plugin loading errors.
func NewPluginLoadError(pluginName, path, message string) *PluginError {
	return NewPluginError(pluginName, PhasePluginLoad, ErrCodeModuleLoadFailed, message).
		WithPath(path).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewPluginInitError creates a PluginError for plugin initialization errors.
func NewPluginInitError(pluginName, message string) *PluginError {
	return NewPluginError(pluginName, PhasePluginInit, ErrCodeModuleLoadFailed, message).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewPluginExecuteError creates a PluginError for plugin execution errors.
func NewPluginExecuteError(pluginName, message string) *PluginError {
	return NewPluginError(pluginName, PhasePluginExecute, ErrCodeInternal, message).
		WithRecoverable(true).
		WithRecovery(SuggestionRetry)
}

// NewPluginUnloadError creates a PluginError for plugin unloading errors.
func NewPluginUnloadError(pluginName, message string) *PluginError {
	return NewPluginError(pluginName, PhasePluginUnload, ErrCodeInternal, message).
		WithRecoverable(false).
		WithRecovery(SuggestionLog)
}

// NewPluginNotFoundError creates a PluginError for plugin not found errors.
func NewPluginNotFoundError(pluginName, searchPath string) *PluginError {
	message := fmt.Sprintf("plugin '%s' not found", pluginName)
	return NewPluginError(pluginName, PhasePluginDiscovery, ErrCodeModuleNotFound, message).
		WithPluginContext("search_path", searchPath).
		WithRecoverable(true).
		WithRecovery(SuggestionFallback)
}

// NewPluginDependencyError creates a PluginError for plugin dependency errors.
func NewPluginDependencyError(pluginName string, missingDeps []string) *PluginError {
	message := fmt.Sprintf("plugin missing dependencies: %s", strings.Join(missingDeps, ", "))
	return NewPluginError(pluginName, PhasePluginValidation, ErrCodeDependencyFailed, message).
		WithDependencies(missingDeps).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewPluginValidationError creates a PluginError for plugin validation errors.
func NewPluginValidationError(pluginName, validationMessage string) *PluginError {
	message := fmt.Sprintf("plugin validation failed: %s", validationMessage)
	return NewPluginError(pluginName, PhasePluginValidation, ErrCodeValidationFailed, message).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// WrapPluginError wraps an existing error as a PluginError.
func WrapPluginError(pluginName string, phase PluginPhase, code ErrorCode, message string, cause error) *PluginError {
	return NewPluginError(pluginName, phase, code, message).WithCause(cause)
}
