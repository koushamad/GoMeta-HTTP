// Package plugins provides the core plugin system interfaces and contracts for GoMeta.
// It defines the extended plugin interface with lifecycle methods, configuration,
// and execution context for plugin implementations.
package plugins

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/core"
)

// ExtendedPlugin extends the basic Plugin interface with lifecycle and execution methods.
// All plugins must implement this interface to be compatible with GoMeta's plugin system.
type ExtendedPlugin interface {
	// Basic Plugin interface methods (inherited from manager.Plugin)
	Name() string
	Version() string
	Capabilities() []string
	Dependencies() []string

	// Lifecycle methods
	Initialize(ctx context.Context, config PluginConfig) error
	Execute(ctx context.Context, input interface{}) (interface{}, error)
	Cleanup(ctx context.Context) error

	// Health and status methods
	HealthCheck(ctx context.Context) error
	Status() PluginStatus

	// Configuration methods
	ValidateConfig(config PluginConfig) error
	GetConfigSchema() ConfigSchema
}

// PluginStatus represents the current operational status of a plugin
type PluginStatus struct {
	// State represents the current state of the plugin
	State string `json:"state,omitempty"`
	// Healthy indicates if the plugin is operating normally
	Healthy bool `json:"healthy"`
	// Message provides additional status information
	Message string `json:"message"`
	// LastCheck is the timestamp of the last health check
	LastCheck string `json:"last_check"`
	// Metrics contains plugin-specific metrics
	Metrics map[string]interface{} `json:"metrics,omitempty"`
	// UptimeSeconds represents how long the plugin has been running
	UptimeSeconds int64 `json:"uptime_seconds,omitempty"`
	// LastActivityTimestamp is the time of the last plugin activity
	LastActivityTimestamp time.Time `json:"last_activity_timestamp,omitempty"`
}

// PluginConfig represents the configuration for a plugin
type PluginConfig struct {
	// Name is the plugin name (must match plugin.Name())
	Name string `yaml:"name" json:"name" validate:"required"`
	// Version specifies the plugin version
	Version string `yaml:"version" json:"version" validate:"required,semver"`
	// Enabled determines if the plugin should be active
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Settings contains plugin-specific configuration as key-value pairs
	Settings map[string]string `yaml:"settings" json:"settings"`
	// Timeout specifies operation timeout in seconds
	Timeout int `yaml:"timeout" json:"timeout" validate:"min=1,max=300"`
	// RetryPolicy defines retry behavior for failures
	RetryPolicy *RetryConfig `yaml:"retry_policy" json:"retry_policy"`
	// Priority defines the plugin execution priority
	Priority int `yaml:"priority" json:"priority"`
	// Metadata contains additional plugin metadata
	Metadata map[string]string `yaml:"metadata" json:"metadata"`
}

// RetryConfig defines retry behavior for plugin operations
type RetryConfig struct {
	// MaxAttempts is the maximum number of retry attempts
	MaxAttempts int `yaml:"max_attempts" json:"max_attempts" validate:"min=0,max=10"`
	// InitialDelaySeconds is the initial delay between retries
	InitialDelaySeconds int `yaml:"initial_delay_seconds" json:"initial_delay_seconds" validate:"min=1,max=60"`
	// BackoffMultiplier is the exponential backoff multiplier
	BackoffMultiplier float64 `yaml:"backoff_multiplier" json:"backoff_multiplier" validate:"min=1,max=10"`
}

// ConfigSchema defines the configuration schema for a plugin
type ConfigSchema struct {
	// Description provides a human-readable description of the config
	Description string `json:"description"`
	// Required lists required configuration fields
	Required []string `json:"required"`
	// Properties defines the schema for each configuration field (deprecated, use Fields)
	Properties map[string]PropertySchema `json:"properties,omitempty"`
	// Fields defines the schema for configuration fields
	Fields []FieldSchema `json:"fields,omitempty"`
}

// FieldSchema defines the schema for a single configuration field
type FieldSchema struct {
	// Name is the field name
	Name string `json:"name"`
	// Type specifies the field type
	Type string `json:"type"`
	// Description provides field documentation
	Description string `json:"description"`
	// DefaultValue specifies the default value if not provided
	DefaultValue string `json:"default_value,omitempty"`
	// Required indicates if this field is required
	Required bool `json:"required"`
	// AllowedValues lists allowed values for this field
	AllowedValues []string `json:"allowed_values,omitempty"`
}

// PropertySchema defines the schema for a single configuration property
type PropertySchema struct {
	// Type specifies the property type (string, number, boolean, array, object)
	Type string `json:"type"`
	// Description provides field documentation
	Description string `json:"description"`
	// Default specifies the default value if not provided
	Default interface{} `json:"default,omitempty"`
	// Required indicates if this field is required
	Required bool `json:"required"`
	// Enum lists allowed values for this property
	Enum []interface{} `json:"enum,omitempty"`
	// Min specifies minimum value for numeric types
	Min *float64 `json:"min,omitempty"`
	// Max specifies maximum value for numeric types
	Max *float64 `json:"max,omitempty"`
	// Pattern specifies regex pattern for string validation
	Pattern string `json:"pattern,omitempty"`
}

// PluginContext provides execution context for plugins
type PluginContext struct {
	// CoreContext is the GoMeta core context
	CoreContext *core.Context
	// Logger provides structured logging
	Logger Logger
	// Metadata contains plugin metadata
	Metadata map[string]string
	// RequestID is a unique identifier for the current request
	RequestID string
}

// Logger defines the logging interface for plugins
type Logger interface {
	Debug(msg string, keysAndValues ...interface{})
	Info(msg string, keysAndValues ...interface{})
	Warn(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
}

// PluginHandshake is used to verify plugin compatibility
var PluginHandshake = plugin.HandshakeConfig{
	ProtocolVersion:  2,
	MagicCookieKey:   "GOMETA_PLUGIN",
	MagicCookieValue: "gometa-plugin-v2",
}

// PluginMap defines the mapping between plugin names and RPC implementations
type PluginMap map[string]plugin.Plugin

// VersionConstraint defines version compatibility rules
type VersionConstraint struct {
	// MinVersion is the minimum supported version
	MinVersion string `json:"min_version"`
	// MaxVersion is the maximum supported version
	MaxVersion string `json:"max_version"`
	// RequireExact requires an exact version match
	RequireExact bool `json:"require_exact"`
}

// ValidateVersion checks if a version satisfies the constraint
func (vc *VersionConstraint) ValidateVersion(version string) error {
	// Implementation will use semantic version comparison
	// This is a placeholder for the actual implementation
	if vc.RequireExact && version != vc.MinVersion {
		return fmt.Errorf("exact version %s required, got %s", vc.MinVersion, version)
	}
	// Add semantic version comparison logic here
	return nil
}

// PluginCapability represents a capability provided by a plugin
type PluginCapability string

// Common plugin capabilities
const (
	// CapabilityGenerate indicates the plugin can generate code
	CapabilityGenerate PluginCapability = "generate"
	// CapabilityValidate indicates the plugin can validate models
	CapabilityValidate PluginCapability = "validate"
	// CapabilityTransform indicates the plugin can transform data
	CapabilityTransform PluginCapability = "transform"
	// CapabilityAnalyze indicates the plugin can analyze code
	CapabilityAnalyze PluginCapability = "analyze"
	// CapabilityMigrate indicates the plugin can handle migrations
	CapabilityMigrate PluginCapability = "migrate"
	// CapabilityTest indicates the plugin can generate tests
	CapabilityTest PluginCapability = "test"
	// CapabilityDocument indicates the plugin can generate documentation
	CapabilityDocument PluginCapability = "document"
)

// PluginRegistry defines the interface for plugin registration and discovery
type PluginRegistry interface {
	// Register adds a plugin to the registry
	Register(plugin ExtendedPlugin) error
	// Unregister removes a plugin from the registry
	Unregister(name string) error
	// Get retrieves a plugin by name
	Get(name string) (ExtendedPlugin, error)
	// List returns all registered plugins
	List() []ExtendedPlugin
	// GetByCapability returns plugins with a specific capability
	GetByCapability(capability PluginCapability) []ExtendedPlugin
}

// PluginLoader defines the interface for loading plugins
type PluginLoader interface {
	// Load loads a plugin from a given path
	Load(path string) (ExtendedPlugin, error)
	// LoadAll loads all plugins from a directory
	LoadAll(directory string) ([]ExtendedPlugin, error)
	// Unload unloads a plugin
	Unload(name string) error
}

// PluginExecutor defines the interface for executing plugins
type PluginExecutor interface {
	// Execute runs a plugin with the given input
	Execute(ctx context.Context, pluginName string, input interface{}) (interface{}, error)
	// ExecuteAll runs multiple plugins in sequence
	ExecuteAll(ctx context.Context, pluginNames []string, input interface{}) (map[string]interface{}, error)
	// ExecuteParallel runs multiple plugins in parallel
	ExecuteParallel(ctx context.Context, pluginNames []string, input interface{}) (map[string]interface{}, error)
}
