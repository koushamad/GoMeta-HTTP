// Package plugins provides error types for the plugin system
package plugins

import (
	"fmt"
	"time"

	"github.com/kousha/gometa/plugins/manager"
)

// PluginError represents a base error type for plugin-related errors
type PluginError struct {
	// PluginName is the name of the plugin that caused the error
	PluginName string
	// ErrorType indicates the type of error
	ErrorType manager.ErrorType
	// Message provides a human-readable error message
	Message string
	// Cause is the underlying error
	Cause error
	// Timestamp is when the error occurred
	Timestamp time.Time
	// Context provides additional error context
	Context map[string]interface{}
}

// Error implements the error interface
func (e *PluginError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %s (caused by: %v)", e.PluginName, ErrorTypeToString(e.ErrorType), e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s: %s", e.PluginName, ErrorTypeToString(e.ErrorType), e.Message)
}

// Unwrap returns the underlying error
func (e *PluginError) Unwrap() error {
	return e.Cause
}

// NewPluginError creates a new plugin error
func NewPluginError(pluginName string, errorType manager.ErrorType, message string, cause error) *PluginError {
	return &PluginError{
		PluginName: pluginName,
		ErrorType:  errorType,
		Message:    message,
		Cause:      cause,
		Timestamp:  time.Now(),
		Context:    make(map[string]interface{}),
	}
}

// WithContext adds context to the error
func (e *PluginError) WithContext(key string, value interface{}) *PluginError {
	e.Context[key] = value
	return e
}

// ErrorTypeToString returns a string representation of ErrorType
func ErrorTypeToString(et manager.ErrorType) string {
	types := map[manager.ErrorType]string{
		manager.ErrorTypeLoad:          "LoadError",
		manager.ErrorTypeStart:         "StartError",
		manager.ErrorTypeStop:          "StopError",
		manager.ErrorTypeHealth:        "HealthCheckError",
		manager.ErrorTypeCommunication: "CommunicationError",
		manager.ErrorTypeValidation:    "ValidationError",
	}
	if s, ok := types[et]; ok {
		return s
	}
	return "UnknownError"
}

// ValidationError represents a configuration validation error
type ValidationError struct {
	// Field is the configuration field that failed validation
	Field string
	// Value is the invalid value
	Value interface{}
	// Constraint describes the validation constraint that was violated
	Constraint string
	// Message provides additional details
	Message string
}

// Error implements the error interface
func (e *ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation failed for field '%s': %s (value: %v, constraint: %s)",
			e.Field, e.Message, e.Value, e.Constraint)
	}
	return fmt.Sprintf("validation failed: %s", e.Message)
}

// ConfigurationError represents a configuration-related error
type ConfigurationError struct {
	// ConfigFile is the path to the configuration file
	ConfigFile string
	// Field is the specific field that has an issue
	Field string
	// Message describes the error
	Message string
	// Cause is the underlying error
	Cause error
}

// Error implements the error interface
func (e *ConfigurationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("configuration error in %s (field: %s): %s", e.ConfigFile, e.Field, e.Message)
	}
	return fmt.Sprintf("configuration error in %s: %s", e.ConfigFile, e.Message)
}

// Unwrap returns the underlying error
func (e *ConfigurationError) Unwrap() error {
	return e.Cause
}

// DependencyError represents a plugin dependency error
type DependencyError struct {
	// PluginName is the plugin with the dependency issue
	PluginName string
	// DependencyName is the missing or incompatible dependency
	DependencyName string
	// RequiredVersion is the required version (if applicable)
	RequiredVersion string
	// ActualVersion is the actual version found (if applicable)
	ActualVersion string
	// Message provides additional details
	Message string
}

// Error implements the error interface
func (e *DependencyError) Error() string {
	if e.RequiredVersion != "" && e.ActualVersion != "" {
		return fmt.Sprintf("dependency error for %s: %s requires %s version %s, but %s found",
			e.PluginName, e.DependencyName, e.DependencyName, e.RequiredVersion, e.ActualVersion)
	}
	return fmt.Sprintf("dependency error for %s: %s", e.PluginName, e.Message)
}

// ExecutionError represents an error during plugin execution
type ExecutionError struct {
	// PluginName is the plugin that failed to execute
	PluginName string
	// Method is the method that failed (e.g., "Initialize", "Execute")
	Method string
	// Input is the input that caused the failure
	Input interface{}
	// Message describes the error
	Message string
	// Cause is the underlying error
	Cause error
	// Duration is how long the execution took before failing
	Duration time.Duration
}

// Error implements the error interface
func (e *ExecutionError) Error() string {
	return fmt.Sprintf("execution error in %s.%s after %v: %s",
		e.PluginName, e.Method, e.Duration, e.Message)
}

// Unwrap returns the underlying error
func (e *ExecutionError) Unwrap() error {
	return e.Cause
}

// TimeoutError represents a plugin operation timeout
type TimeoutError struct {
	// PluginName is the plugin that timed out
	PluginName string
	// Operation is the operation that timed out
	Operation string
	// Timeout is the configured timeout duration
	Timeout time.Duration
	// Message provides additional details
	Message string
}

// Error implements the error interface
func (e *TimeoutError) Error() string {
	return fmt.Sprintf("timeout error in %s: %s exceeded %v timeout: %s",
		e.PluginName, e.Operation, e.Timeout, e.Message)
}

// CommunicationError represents an RPC communication error
type CommunicationError struct {
	// PluginName is the plugin involved in the communication
	PluginName string
	// Method is the RPC method that failed
	Method string
	// Message describes the error
	Message string
	// Cause is the underlying error
	Cause error
}

// Error implements the error interface
func (e *CommunicationError) Error() string {
	return fmt.Sprintf("communication error with %s (method: %s): %s",
		e.PluginName, e.Method, e.Message)
}

// Unwrap returns the underlying error
func (e *CommunicationError) Unwrap() error {
	return e.Cause
}

// VersionError represents a version compatibility error
type VersionError struct {
	// PluginName is the plugin with the version issue
	PluginName string
	// RequiredVersion is the required version
	RequiredVersion string
	// ActualVersion is the actual version
	ActualVersion string
	// Message provides additional details
	Message string
}

// Error implements the error interface
func (e *VersionError) Error() string {
	return fmt.Sprintf("version error for %s: required %s, got %s: %s",
		e.PluginName, e.RequiredVersion, e.ActualVersion, e.Message)
}

// CircularDependencyError represents a circular dependency detection
type CircularDependencyError struct {
	// Cycle describes the dependency cycle
	Cycle []string
	// Message provides additional details
	Message string
}

// Error implements the error interface
func (e *CircularDependencyError) Error() string {
	cycleStr := ""
	for i, plugin := range e.Cycle {
		if i > 0 {
			cycleStr += " -> "
		}
		cycleStr += plugin
	}
	return fmt.Sprintf("circular dependency detected: %s: %s", cycleStr, e.Message)
}

// NotFoundError represents a plugin not found error
type NotFoundError struct {
	// PluginName is the plugin that was not found
	PluginName string
	// SearchPath is where the plugin was searched for
	SearchPath string
	// Message provides additional details
	Message string
}

// Error implements the error interface
func (e *NotFoundError) Error() string {
	if e.SearchPath != "" {
		return fmt.Sprintf("plugin %s not found in %s: %s", e.PluginName, e.SearchPath, e.Message)
	}
	return fmt.Sprintf("plugin %s not found: %s", e.PluginName, e.Message)
}

// StateError represents an invalid plugin state transition
type StateError struct {
	// PluginName is the plugin with the state issue
	PluginName string
	// CurrentState is the current plugin state
	CurrentState string
	// RequestedOperation is the operation that was attempted
	RequestedOperation string
	// Message provides additional details
	Message string
}

// Error implements the error interface
func (e *StateError) Error() string {
	return fmt.Sprintf("state error for %s: cannot %s in %s state: %s",
		e.PluginName, e.RequestedOperation, e.CurrentState, e.Message)
}

// ErrorCollection represents multiple errors
type ErrorCollection struct {
	// Errors is the collection of errors
	Errors []error
	// Message provides context for the error collection
	Message string
}

// Error implements the error interface
func (e *ErrorCollection) Error() string {
	if len(e.Errors) == 0 {
		return e.Message
	}
	return fmt.Sprintf("%s (%d errors): %v", e.Message, len(e.Errors), e.Errors[0])
}

// Add adds an error to the collection
func (e *ErrorCollection) Add(err error) {
	if err != nil {
		e.Errors = append(e.Errors, err)
	}
}

// HasErrors returns true if there are any errors
func (e *ErrorCollection) HasErrors() bool {
	return len(e.Errors) > 0
}

// Count returns the number of errors
func (e *ErrorCollection) Count() int {
	return len(e.Errors)
}
