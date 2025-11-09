package core

import "fmt"

// CoreError represents errors that occur in core GoMeta operations
// such as configuration loading, runtime execution, and registry management.
// It provides structured error information with operation context.
type CoreError struct {
	operation string
	message   string
	cause     error
	context   map[string]interface{}
}

// ModuleError represents errors that occur during module lifecycle operations
// (Init, Process, Shutdown). It provides structured error information with
// module name and lifecycle phase context.
type ModuleError struct {
	moduleName string
	phase      string
	message    string
	cause      error
	context    map[string]interface{}
}

// NewCoreError creates a new CoreError with the specified operation, message, and optional cause.
//
// Parameters:
//   - operation: The core operation that failed (e.g., "LoadConfig", "ExecutePipeline", "RegisterModule")
//   - message: A human-readable error message describing what went wrong
//   - cause: The underlying error that caused this error (can be nil)
//
// Example:
//
//	err := NewCoreError("LoadConfig", "failed to parse configuration file", parseErr).
//	    WithContext("file", "gometa.yaml")
func NewCoreError(operation, message string, cause error) *CoreError {
	return &CoreError{
		operation: operation,
		message:   message,
		cause:     cause,
		context:   make(map[string]interface{}),
	}
}

// NewModuleError creates a new ModuleError with the specified module name, phase, message, and optional cause.
//
// Parameters:
//   - moduleName: The name of the module that encountered the error
//   - phase: The lifecycle phase where the error occurred ("Init", "Process", "Shutdown")
//   - message: A human-readable error message describing what went wrong
//   - cause: The underlying error that caused this error (can be nil)
//
// Example:
//
//	err := NewModuleError("parser", "Init", "failed to initialize AST parser", initErr).
//	    WithContext("config_key", "parser.enabled")
func NewModuleError(moduleName, phase, message string, cause error) *ModuleError {
	return &ModuleError{
		moduleName: moduleName,
		phase:      phase,
		message:    message,
		cause:      cause,
		context:    make(map[string]interface{}),
	}
}

// Error implements the error interface for CoreError
func (e *CoreError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("core error [%s]: %s: %v", e.operation, e.message, e.cause)
	}
	return fmt.Sprintf("core error [%s]: %s", e.operation, e.message)
}

// Error implements the error interface for ModuleError
func (e *ModuleError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("module error [%s.%s]: %s: %v", e.moduleName, e.phase, e.message, e.cause)
	}
	return fmt.Sprintf("module error [%s.%s]: %s", e.moduleName, e.phase, e.message)
}

// Operation returns the operation name for this CoreError
func (e *CoreError) Operation() string {
	return e.operation
}

// ModuleName returns the module name for this ModuleError
func (e *ModuleError) ModuleName() string {
	return e.moduleName
}

// Phase returns the lifecycle phase for this ModuleError
func (e *ModuleError) Phase() string {
	return e.phase
}

// Unwrap returns the underlying cause error for CoreError.
// This allows errors.Is and errors.As to work with error chains.
func (e *CoreError) Unwrap() error {
	return e.cause
}

// Unwrap returns the underlying cause error for ModuleError.
// This allows errors.Is and errors.As to work with error chains.
func (e *ModuleError) Unwrap() error {
	return e.cause
}

// WithContext adds contextual information to the CoreError.
// It returns the error itself to allow method chaining.
//
// Example:
//
//	err := NewCoreError("LoadConfig", "parse failed", parseErr).
//	    WithContext("file", "gometa.yaml").
//	    WithContext("line", 42)
func (e *CoreError) WithContext(key string, value interface{}) *CoreError {
	if e.context == nil {
		e.context = make(map[string]interface{})
	}
	e.context[key] = value
	return e
}

// WithContext adds contextual information to the ModuleError.
// It returns the error itself to allow method chaining.
//
// Example:
//
//	err := NewModuleError("parser", "Process", "parsing failed", parseErr).
//	    WithContext("file", "models/user.go").
//	    WithContext("struct", "User")
func (e *ModuleError) WithContext(key string, value interface{}) *ModuleError {
	if e.context == nil {
		e.context = make(map[string]interface{})
	}
	e.context[key] = value
	return e
}

// Context returns a copy of the contextual information map for CoreError.
// The returned map is a copy to prevent external modification.
func (e *CoreError) Context() map[string]interface{} {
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

// Context returns a copy of the contextual information map for ModuleError.
// The returned map is a copy to prevent external modification.
func (e *ModuleError) Context() map[string]interface{} {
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
