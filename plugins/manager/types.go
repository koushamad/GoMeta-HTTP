// Package manager provides the core plugin management functionality for GoMeta.
// It implements a thread-safe plugin registry with lifecycle management,
// error recovery, and metrics collection.
package manager

import (
	"time"

	"github.com/hashicorp/go-plugin"
)

// PluginState represents the current state of a plugin in its lifecycle
type PluginState int

const (
	// StateUnloaded indicates the plugin is registered but not loaded
	StateUnloaded PluginState = iota
	// StateLoading indicates the plugin is currently being loaded
	StateLoading
	// StateLoaded indicates the plugin is loaded but not active
	StateLoaded
	// StateActive indicates the plugin is loaded and actively running
	StateActive
	// StateStopping indicates the plugin is in the process of stopping
	StateStopping
	// StateStopped indicates the plugin has been stopped
	StateStopped
	// StateFailed indicates the plugin has failed and needs recovery
	StateFailed
)

// String returns the string representation of a PluginState
func (s PluginState) String() string {
	states := []string{
		"Unloaded",
		"Loading",
		"Loaded",
		"Active",
		"Stopping",
		"Stopped",
		"Failed",
	}
	if s < 0 || int(s) >= len(states) {
		return "Unknown"
	}
	return states[s]
}

// Plugin represents a plugin that can be managed by the PluginManager
type Plugin interface {
	// Name returns the unique name of the plugin
	Name() string
	// Version returns the semantic version of the plugin
	Version() string
	// Capabilities returns a list of capabilities provided by the plugin
	Capabilities() []string
	// Dependencies returns a list of plugin names this plugin depends on
	Dependencies() []string
}

// PluginMetadata contains metadata about a plugin
type PluginMetadata struct {
	// Name is the unique identifier for the plugin
	Name string
	// Version is the semantic version string
	Version string
	// Description provides a human-readable description
	Description string
	// Author is the plugin author or organization
	Author string
	// License specifies the plugin's license
	License string
	// Capabilities lists what the plugin can do
	Capabilities []string
	// Dependencies lists required plugins
	Dependencies []string
	// LoadedAt tracks when the plugin was loaded
	LoadedAt time.Time
	// LastHealthCheck tracks the last successful health check
	LastHealthCheck time.Time
}

// PluginEntry represents a registered plugin with its state and metadata
type PluginEntry struct {
	// Plugin is the plugin interface implementation
	Plugin Plugin
	// State is the current state of the plugin
	State PluginState
	// Metadata contains plugin metadata
	Metadata PluginMetadata
	// Client is the go-plugin client for RPC communication
	Client *plugin.Client
	// RPC is the RPC client interface
	RPC interface{}
	// StateHistory tracks all state transitions
	StateHistory []StateTransition
	// ErrorCount tracks consecutive errors for circuit breaking
	ErrorCount int
	// LastError stores the most recent error
	LastError error
	// LastErrorTime tracks when the last error occurred
	LastErrorTime time.Time
}

// StateTransition represents a plugin state change
type StateTransition struct {
	// From is the previous state
	From PluginState
	// To is the new state
	To PluginState
	// Timestamp is when the transition occurred
	Timestamp time.Time
	// Reason describes why the transition happened
	Reason string
	// Error contains any error that caused the transition
	Error error
}

// PluginManager defines the interface for managing plugins
type PluginManager interface {
	// Register adds a new plugin to the manager
	Register(plugin Plugin) error
	// Unregister removes a plugin from the manager
	Unregister(name string) error
	// Get retrieves a plugin by name
	Get(name string) (Plugin, error)
	// List returns all registered plugins
	List() []Plugin
	// Start activates a plugin
	Start(name string) error
	// Stop deactivates a plugin
	Stop(name string) error
	// GetState returns the current state of a plugin
	GetState(name string) PluginState
	// GetMetrics returns metrics for all plugins
	GetMetrics() PluginMetrics
	// Shutdown gracefully shuts down all plugins
	Shutdown() error
}

// PluginMetrics contains metrics for plugin operations
type PluginMetrics struct {
	// TotalPlugins is the total number of registered plugins
	TotalPlugins int
	// ActivePlugins is the number of currently active plugins
	ActivePlugins int
	// FailedPlugins is the number of plugins in failed state
	FailedPlugins int
	// TotalStarts is the total number of plugin starts
	TotalStarts int64
	// TotalStops is the total number of plugin stops
	TotalStops int64
	// TotalErrors is the total number of errors encountered
	TotalErrors int64
	// AverageLoadTime is the average time to load a plugin in milliseconds
	AverageLoadTime float64
	// PluginStates maps plugin names to their current states
	PluginStates map[string]PluginState
	// PluginErrors maps plugin names to their error counts
	PluginErrors map[string]int
}

// ErrorType represents different types of errors that can occur
type ErrorType int

const (
	// ErrorTypeLoad indicates an error during plugin loading
	ErrorTypeLoad ErrorType = iota
	// ErrorTypeStart indicates an error during plugin startup
	ErrorTypeStart
	// ErrorTypeStop indicates an error during plugin shutdown
	ErrorTypeStop
	// ErrorTypeHealth indicates a health check failure
	ErrorTypeHealth
	// ErrorTypeCommunication indicates an RPC communication error
	ErrorTypeCommunication
	// ErrorTypeValidation indicates a validation error
	ErrorTypeValidation
)

// String returns the string representation of ErrorType
func (e ErrorType) String() string {
	switch e {
	case ErrorTypeLoad:
		return "load"
	case ErrorTypeStart:
		return "start"
	case ErrorTypeStop:
		return "stop"
	case ErrorTypeHealth:
		return "health"
	case ErrorTypeCommunication:
		return "communication"
	case ErrorTypeValidation:
		return "validation"
	default:
		return "unknown"
	}
}

// RecoveryStrategy defines how to recover from a plugin error
type RecoveryStrategy int

const (
	// RecoveryStrategyRestart attempts to restart the plugin
	RecoveryStrategyRestart RecoveryStrategy = iota
	// RecoveryStrategyDisable disables the plugin
	RecoveryStrategyDisable
	// RecoveryStrategyAlert only alerts about the error
	RecoveryStrategyAlert
	// RecoveryStrategyIgnore ignores the error
	RecoveryStrategyIgnore
)

// RetryPolicy defines the retry behavior for plugin operations
type RetryPolicy struct {
	// MaxAttempts is the maximum number of retry attempts
	MaxAttempts int
	// InitialDelay is the initial delay between retries
	InitialDelay time.Duration
	// MaxDelay is the maximum delay between retries
	MaxDelay time.Duration
	// BackoffMultiplier is the exponential backoff multiplier
	BackoffMultiplier float64
}

// DefaultRetryPolicy returns a default retry policy
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts:       3,
		InitialDelay:      100 * time.Millisecond,
		MaxDelay:          5 * time.Second,
		BackoffMultiplier: 2.0,
	}
}
