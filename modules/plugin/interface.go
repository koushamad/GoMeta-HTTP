package plugin

import (
	"context"
	"encoding/json"
	"time"
)

// Plugin defines the core interface that all GoMeta plugins must implement.
// This interface provides a contract for plugin lifecycle management, execution,
// capability declaration, and metadata.
//
// Plugins are executed in separate processes using hashicorp/go-plugin for
// process isolation and RPC communication. This ensures that plugin failures
// don't crash the host application.
type Plugin interface {
	// Init initializes the plugin with its configuration.
	// Called once after the plugin is loaded and before Execute is called.
	// Plugins should perform setup tasks here (validate config, open connections, etc.).
	//
	// Returns an error if initialization fails. The plugin will be marked as
	// PluginStateError and will not be available for execution.
	Init(config *PluginConfig) error

	// Execute performs the plugin's main operation.
	// This is called by the host when the plugin needs to do work.
	// The context carries cancellation signals and deadlines.
	// The input contains type-specific data and options.
	//
	// Returns output with results, errors, warnings, and metrics.
	// Non-nil errors indicate operation failure but don't terminate the plugin.
	Execute(ctx context.Context, input *PluginInput) (*PluginOutput, error)

	// Capabilities returns the plugin's declared capabilities.
	// This tells the host what operations the plugin supports.
	// Called during plugin discovery to determine plugin features.
	//
	// Examples: code generation, validation, transformation, analysis.
	Capabilities() *PluginCapabilities

	// ProtocolVersion returns the plugin protocol version supported.
	// Used for compatibility checking between host and plugin.
	// Plugins with incompatible versions cannot be loaded.
	//
	// Current protocol version: 1
	ProtocolVersion() int

	// Metadata returns plugin identity and descriptive information.
	// This includes name, version, author, description, etc.
	// Used for plugin listing, discovery, and documentation.
	Metadata() *PluginMetadata

	// Shutdown performs cleanup before plugin termination.
	// Called when the plugin is being stopped or the host is shutting down.
	// Plugins should close connections, flush buffers, and release resources.
	//
	// Returns an error if cleanup fails. Errors are logged but don't prevent shutdown.
	Shutdown() error
}

// PluginConfig holds configuration passed to a plugin during initialization.
// The host prepares this configuration from its config files and passes it
// to the plugin's Init method.
type PluginConfig struct {
	// Name is the plugin identifier (matches metadata.Name)
	Name string `json:"name" validate:"required"`

	// Version is the expected plugin version
	Version string `json:"version" validate:"required"`

	// Options contains plugin-specific configuration as key-value pairs
	// Plugins define their own option schemas
	Options map[string]string `json:"options,omitempty"`

	// WorkDir is the working directory the plugin should use
	// Provided by host, typically under a plugin-specific subdirectory
	WorkDir string `json:"work_dir" validate:"required"`

	// LogLevel controls plugin logging verbosity
	// Valid values: "debug", "info", "warn", "error"
	LogLevel string `json:"log_level" validate:"required,oneof=debug info warn error"`

	// Timeout is the maximum execution time for plugin operations
	// Zero means no timeout
	Timeout time.Duration `json:"timeout"`

	// MaxMemory is the maximum memory the plugin should use (in bytes)
	// Zero means no limit
	MaxMemory int64 `json:"max_memory"`
}

// PluginInput represents input data passed to a plugin's Execute method.
// The host prepares this data structure before calling the plugin.
type PluginInput struct {
	// Type identifies the operation type
	// Common types: "generate", "validate", "transform", "analyze"
	// Plugins may define custom types
	Type string `json:"type" validate:"required"`

	// Data contains type-specific input data as raw JSON
	// The plugin unmarshals this into the appropriate structure
	// based on the Type field
	Data json.RawMessage `json:"data" validate:"required"`

	// Options provides additional parameters for this execution
	// These are operation-specific and supplement the Data field
	Options map[string]string `json:"options,omitempty"`

	// Context provides additional execution context
	// Examples: source file path, target output path, user identity
	Context map[string]string `json:"context,omitempty"`
}

// PluginOutput represents the result returned by a plugin's Execute method.
// This structure captures success/failure, output data, diagnostics, and metrics.
type PluginOutput struct {
	// Success indicates whether the operation completed successfully
	// true: operation succeeded (may still have warnings)
	// false: operation failed (check Errors for details)
	Success bool `json:"success"`

	// Data contains type-specific output data as raw JSON
	// The host unmarshals this into the appropriate structure
	// May be nil if Success is false
	Data json.RawMessage `json:"data,omitempty"`

	// Errors contains error messages from the operation
	// Empty if Success is true
	// May contain multiple errors if several issues occurred
	Errors []string `json:"errors,omitempty"`

	// Warnings contains warning messages
	// Warnings don't prevent success but indicate potential issues
	Warnings []string `json:"warnings,omitempty"`

	// Metrics contains execution metrics for monitoring and debugging
	// Always populated, even on failure
	Metrics *ExecutionMetrics `json:"metrics"`

	// Artifacts contains references to generated files or resources
	// Plugins register artifacts via the host interface
	// This field provides a summary of what was created
	Artifacts []Artifact `json:"artifacts,omitempty"`
}

// ExecutionMetrics captures performance metrics for a plugin execution.
// These metrics are used for monitoring, debugging, and optimization.
type ExecutionMetrics struct {
	// StartTime is when execution began
	StartTime time.Time `json:"start_time"`

	// EndTime is when execution completed
	EndTime time.Time `json:"end_time"`

	// Duration is the total execution time
	Duration time.Duration `json:"duration"`

	// LinesProcessed counts the number of lines processed
	// Applicable to parsers, validators, transformers
	LinesProcessed int `json:"lines_processed"`

	// FilesAffected counts the number of files read or written
	FilesAffected int `json:"files_affected"`

	// MemoryUsed is the peak memory usage in bytes
	// May be approximate depending on platform
	MemoryUsed int64 `json:"memory_used"`

	// CPUTime is the total CPU time used
	CPUTime time.Duration `json:"cpu_time"`
}

// Artifact represents a file or resource generated by a plugin.
// Plugins don't write files directly. Instead, they register artifacts
// via the host interface, and the host handles the actual I/O.
type Artifact struct {
	// Type identifies the artifact type
	// Common types: "source", "config", "documentation", "asset"
	Type string `json:"type" validate:"required"`

	// Path is the relative path where the artifact should be written
	// Relative to the project root or configured output directory
	Path string `json:"path" validate:"required"`

	// Size is the artifact size in bytes
	Size int64 `json:"size"`

	// Hash is a checksum of the artifact content (e.g., SHA256)
	// Used for verification and change detection
	Hash string `json:"hash,omitempty"`

	// Description provides human-readable artifact information
	Description string `json:"description,omitempty"`
}

// ValidateConfig validates a PluginConfig for correctness.
// Returns an error if any required fields are missing or invalid.
func (pc *PluginConfig) ValidateConfig() error {
	if pc.Name == "" {
		return ErrMissingPluginName
	}
	if pc.Version == "" {
		return ErrMissingPluginVersion
	}
	if pc.WorkDir == "" {
		return ErrMissingWorkDir
	}
	if pc.LogLevel == "" {
		pc.LogLevel = "info" // Default log level
	}
	if pc.LogLevel != "debug" && pc.LogLevel != "info" && pc.LogLevel != "warn" && pc.LogLevel != "error" {
		return ErrInvalidLogLevel
	}
	return nil
}

// ValidateInput validates a PluginInput for correctness.
// Returns an error if any required fields are missing or invalid.
func (pi *PluginInput) ValidateInput() error {
	if pi.Type == "" {
		return ErrMissingInputType
	}
	if pi.Data == nil || len(pi.Data) == 0 {
		return ErrMissingInputData
	}
	return nil
}

// ValidateOutput validates a PluginOutput for correctness.
// Returns an error if any required fields are missing or invalid.
func (po *PluginOutput) ValidateOutput() error {
	if po.Metrics == nil {
		return ErrMissingMetrics
	}
	if !po.Success && (po.Errors == nil || len(po.Errors) == 0) {
		return ErrMissingErrors
	}
	return nil
}

// NewExecutionMetrics creates a new ExecutionMetrics with start time set.
// Call Complete() when execution finishes to calculate duration.
func NewExecutionMetrics() *ExecutionMetrics {
	return &ExecutionMetrics{
		StartTime: time.Now(),
	}
}

// Complete marks the execution as complete and calculates duration.
func (em *ExecutionMetrics) Complete() {
	em.EndTime = time.Now()
	em.Duration = em.EndTime.Sub(em.StartTime)
}

// Common errors returned by plugin interface validation
var (
	// ErrMissingPluginName indicates PluginConfig.Name is empty
	ErrMissingPluginName = newPluginError("plugin name is required")

	// ErrMissingPluginVersion indicates PluginConfig.Version is empty
	ErrMissingPluginVersion = newPluginError("plugin version is required")

	// ErrMissingWorkDir indicates PluginConfig.WorkDir is empty
	ErrMissingWorkDir = newPluginError("work directory is required")

	// ErrInvalidLogLevel indicates PluginConfig.LogLevel is not valid
	ErrInvalidLogLevel = newPluginError("log level must be debug, info, warn, or error")

	// ErrMissingInputType indicates PluginInput.Type is empty
	ErrMissingInputType = newPluginError("input type is required")

	// ErrMissingInputData indicates PluginInput.Data is empty
	ErrMissingInputData = newPluginError("input data is required")

	// ErrMissingMetrics indicates PluginOutput.Metrics is nil
	ErrMissingMetrics = newPluginError("execution metrics are required")

	// ErrMissingErrors indicates PluginOutput.Success is false but Errors is empty
	ErrMissingErrors = newPluginError("errors are required when success is false")
)

// PluginError represents an error from the plugin system
type PluginError struct {
	Message string
}

func (e *PluginError) Error() string {
	return e.Message
}

func newPluginError(message string) *PluginError {
	return &PluginError{Message: message}
}
