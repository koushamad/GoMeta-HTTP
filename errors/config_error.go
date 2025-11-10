package errors

import (
	"fmt"
	"strings"
)

// ConfigSource represents the source of a configuration value
type ConfigSource string

const (
	// SourceFile indicates config came from a configuration file
	SourceFile ConfigSource = "file"
	// SourceEnv indicates config came from environment variables
	SourceEnv ConfigSource = "environment"
	// SourceDefault indicates config is using default values
	SourceDefault ConfigSource = "default"
	// SourceCLI indicates config came from command-line flags
	SourceCLI ConfigSource = "cli"
	// SourceUnknown indicates config source is unknown
	SourceUnknown ConfigSource = "unknown"
)

// ConfigErrorType represents the specific type of configuration error
type ConfigErrorType string

const (
	// ErrorTypeMissing indicates a required configuration is missing
	ErrorTypeMissing ConfigErrorType = "missing"
	// ErrorTypeInvalid indicates a configuration value is invalid
	ErrorTypeInvalid ConfigErrorType = "invalid"
	// ErrorTypeTypeMismatch indicates a type mismatch in configuration
	ErrorTypeTypeMismatch ConfigErrorType = "type_mismatch"
	// ErrorTypeValidation indicates a validation failure
	ErrorTypeValidation ConfigErrorType = "validation"
	// ErrorTypeParsing indicates a parsing error
	ErrorTypeParsing ConfigErrorType = "parsing"
	// ErrorTypeConflict indicates conflicting configuration values
	ErrorTypeConflict ConfigErrorType = "conflict"
)

// ConfigError represents a configuration-specific error with rich contextual information.
// It implements the CoreError interface and provides additional configuration-specific
// fields for better diagnostics and debugging.
//
// ConfigError is used when errors occur during configuration operations:
//   - Configuration file parsing
//   - Configuration validation
//   - Missing or invalid configuration values
//   - Type mismatches in configuration
//   - Conflicting configuration values
//
// Example usage:
//
//	err := NewConfigError("database.host", ErrorTypeMissing, "database host is required")
//	err = err.WithSource(SourceFile, "/etc/gometa/config.yaml")
//	err = err.WithExpectedType("string")
//	return err
type ConfigError struct {
	// configKey is the configuration key where the error occurred
	configKey string

	// errorType is the specific type of configuration error
	errorType ConfigErrorType

	// code is the error code for programmatic error handling
	code ErrorCode

	// message is the human-readable error message
	message string

	// cause is the wrapped error (if any)
	cause error

	// source is the configuration source where the error occurred
	source ConfigSource

	// sourcePath is the path to the configuration source (file path, env var name, etc.)
	sourcePath string

	// expectedValue is the expected value or type
	expectedValue interface{}

	// actualValue is the actual value found
	actualValue interface{}

	// configContext contains configuration-specific contextual data
	configContext map[string]interface{}

	// category is the error category
	category ErrorCategory

	// recovery is the suggested recovery strategy
	recovery RecoverySuggestion

	// recoverable indicates if this error is recoverable
	recoverable bool
}

// Ensure ConfigError implements required interfaces at compile time
var _ error = (*ConfigError)(nil)
var _ CoreError = (*ConfigError)(nil)
var _ ErrorWithContext = (*ConfigError)(nil)

// NewConfigError creates a new ConfigError with the specified parameters.
//
// Parameters:
//   - configKey: The configuration key where the error occurred
//   - errorType: The specific type of configuration error
//   - message: Human-readable error message
//
// Returns a new ConfigError with the specified parameters and default settings.
func NewConfigError(configKey string, errorType ConfigErrorType, message string) *ConfigError {
	return &ConfigError{
		configKey:     configKey,
		errorType:     errorType,
		code:          ErrCodeInvalidConfig,
		message:       message,
		source:        SourceUnknown,
		configContext: make(map[string]interface{}),
		category:      CategoryConfiguration,
		recovery:      SuggestionFailFast,
		recoverable:   false,
	}
}

// Error implements the standard error interface.
// Returns a formatted error string with config key, error type, and message.
func (e *ConfigError) Error() string {
	var parts []string

	// Build error message with config context
	parts = append(parts, fmt.Sprintf("config_key=%s", e.configKey))
	parts = append(parts, fmt.Sprintf("error_type=%s", e.errorType))

	// Add source information if present
	if e.source != SourceUnknown {
		if e.sourcePath != "" {
			parts = append(parts, fmt.Sprintf("source=%s (%s)", e.source, e.sourcePath))
		} else {
			parts = append(parts, fmt.Sprintf("source=%s", e.source))
		}
	}

	// Add expected/actual value information if present
	if e.expectedValue != nil {
		parts = append(parts, fmt.Sprintf("expected=%v", e.expectedValue))
	}
	if e.actualValue != nil {
		parts = append(parts, fmt.Sprintf("actual=%v", e.actualValue))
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
func (e *ConfigError) Code() ErrorCode {
	return e.code
}

// Component returns the component name (implements CoreError).
// For ConfigError, this is always "config" as it represents configuration operations.
func (e *ConfigError) Component() string {
	return "config"
}

// Message returns the human-readable error message without formatting (implements CoreError).
func (e *ConfigError) Message() string {
	return e.message
}

// Severity returns the error severity (implements CoreError).
func (e *ConfigError) Severity() Severity {
	// Configuration errors are typically critical
	return SeverityError
}

// Unwrap returns the wrapped error for error chain support (implements CoreError).
func (e *ConfigError) Unwrap() error {
	return e.cause
}

// Category returns the error category (implements ErrorWithContext).
func (e *ConfigError) Category() ErrorCategory {
	return e.category
}

// Cause returns the wrapped error (alias for Unwrap, implements ErrorWithContext).
func (e *ConfigError) Cause() error {
	return e.cause
}

// Context returns the configuration-specific context map (implements ErrorWithContext).
// Returns a copy to prevent external modification.
func (e *ConfigError) Context() map[string]interface{} {
	ctx := make(map[string]interface{})

	// Add configuration-specific fields
	ctx["config_key"] = e.configKey
	ctx["error_type"] = string(e.errorType)

	if e.source != SourceUnknown {
		ctx["source"] = string(e.source)
	}
	if e.sourcePath != "" {
		ctx["source_path"] = e.sourcePath
	}
	if e.expectedValue != nil {
		ctx["expected"] = e.expectedValue
	}
	if e.actualValue != nil {
		ctx["actual"] = e.actualValue
	}

	// Merge config context
	for k, v := range e.configContext {
		ctx[k] = v
	}

	return ctx
}

// WithContext adds contextual information to the error (implements ErrorWithContext).
func (e *ConfigError) WithContext(key string, value interface{}) ErrorWithContext {
	if e.configContext == nil {
		e.configContext = make(map[string]interface{})
	}
	e.configContext[key] = value
	return e
}

// Recovery returns the suggested recovery strategy (implements ErrorWithContext).
func (e *ConfigError) Recovery() RecoverySuggestion {
	return e.recovery
}

// Recoverable returns whether this error is recoverable.
func (e *ConfigError) Recoverable() bool {
	return e.recoverable
}

// WithCause sets the wrapped error (cause) for error chaining.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithCause(cause error) *ConfigError {
	e.cause = cause
	return e
}

// WithSource sets the configuration source and source path.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithSource(source ConfigSource, sourcePath string) *ConfigError {
	e.source = source
	e.sourcePath = sourcePath
	return e
}

// WithExpected sets the expected value or type.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithExpected(expected interface{}) *ConfigError {
	e.expectedValue = expected
	return e
}

// WithActual sets the actual value found.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithActual(actual interface{}) *ConfigError {
	e.actualValue = actual
	return e
}

// WithExpectedType is a convenience method to set expected type as a string.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithExpectedType(typeName string) *ConfigError {
	e.expectedValue = fmt.Sprintf("type:%s", typeName)
	return e
}

// WithActualType is a convenience method to set actual type as a string.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithActualType(typeName string) *ConfigError {
	e.actualValue = fmt.Sprintf("type:%s", typeName)
	return e
}

// WithConfigContext adds configuration-specific contextual data.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithConfigContext(key string, value interface{}) *ConfigError {
	if e.configContext == nil {
		e.configContext = make(map[string]interface{})
	}
	e.configContext[key] = value
	return e
}

// WithCategory sets the error category.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithCategory(category ErrorCategory) *ConfigError {
	e.category = category
	return e
}

// WithRecovery sets the recovery suggestion.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithRecovery(recovery RecoverySuggestion) *ConfigError {
	e.recovery = recovery
	return e
}

// WithRecoverable sets whether this error is recoverable.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithRecoverable(recoverable bool) *ConfigError {
	e.recoverable = recoverable
	return e
}

// WithCode sets the error code.
// Returns the ConfigError for method chaining.
func (e *ConfigError) WithCode(code ErrorCode) *ConfigError {
	e.code = code
	return e
}

// ConfigKey returns the configuration key where the error occurred.
func (e *ConfigError) ConfigKey() string {
	return e.configKey
}

// ErrorType returns the specific type of configuration error.
func (e *ConfigError) ErrorType() ConfigErrorType {
	return e.errorType
}

// Source returns the configuration source.
func (e *ConfigError) Source() ConfigSource {
	return e.source
}

// SourcePath returns the path to the configuration source.
func (e *ConfigError) SourcePath() string {
	return e.sourcePath
}

// Expected returns the expected value or type.
func (e *ConfigError) Expected() interface{} {
	return e.expectedValue
}

// Actual returns the actual value found.
func (e *ConfigError) Actual() interface{} {
	return e.actualValue
}

// ConfigContext returns the configuration-specific context data.
func (e *ConfigError) ConfigContext() map[string]interface{} {
	if e.configContext == nil {
		return make(map[string]interface{})
	}
	// Return a copy to prevent external modification
	ctx := make(map[string]interface{})
	for k, v := range e.configContext {
		ctx[k] = v
	}
	return ctx
}

// Is implements error matching for errors.Is support.
// Two ConfigErrors match if they have the same error code.
func (e *ConfigError) Is(target error) bool {
	if te, ok := target.(*ConfigError); ok {
		return e.code == te.code
	}
	return false
}

// Helper functions for creating common configuration errors

// NewMissingConfigError creates a ConfigError for missing configuration values.
func NewMissingConfigError(configKey string) *ConfigError {
	message := fmt.Sprintf("required configuration '%s' is missing", configKey)
	return NewConfigError(configKey, ErrorTypeMissing, message).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewInvalidConfigError creates a ConfigError for invalid configuration values.
func NewInvalidConfigError(configKey, reason string) *ConfigError {
	message := fmt.Sprintf("configuration '%s' is invalid: %s", configKey, reason)
	return NewConfigError(configKey, ErrorTypeInvalid, message).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewTypeMismatchConfigError creates a ConfigError for type mismatch errors.
func NewTypeMismatchConfigError(configKey, expectedType, actualType string) *ConfigError {
	message := fmt.Sprintf("configuration '%s' has wrong type", configKey)
	return NewConfigError(configKey, ErrorTypeTypeMismatch, message).
		WithExpectedType(expectedType).
		WithActualType(actualType).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewValidationConfigError creates a ConfigError for validation failures.
func NewValidationConfigError(configKey, validationMessage string) *ConfigError {
	message := fmt.Sprintf("configuration '%s' failed validation: %s", configKey, validationMessage)
	return NewConfigError(configKey, ErrorTypeValidation, message).
		WithCode(ErrCodeValidationFailed).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewParsingConfigError creates a ConfigError for parsing errors.
func NewParsingConfigError(sourcePath, reason string) *ConfigError {
	message := fmt.Sprintf("failed to parse configuration: %s", reason)
	return NewConfigError("", ErrorTypeParsing, message).
		WithSource(SourceFile, sourcePath).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// NewConflictConfigError creates a ConfigError for conflicting configuration values.
func NewConflictConfigError(key1, key2, reason string) *ConfigError {
	message := fmt.Sprintf("conflicting configuration values: %s", reason)
	return NewConfigError(key1, ErrorTypeConflict, message).
		WithConfigContext("conflicting_key", key2).
		WithRecoverable(false).
		WithRecovery(SuggestionFailFast)
}

// WrapConfigError wraps an existing error as a ConfigError.
func WrapConfigError(configKey string, errorType ConfigErrorType, message string, cause error) *ConfigError {
	return NewConfigError(configKey, errorType, message).WithCause(cause)
}
