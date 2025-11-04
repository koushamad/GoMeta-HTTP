package plugin

import (
	"time"

	"github.com/hashicorp/go-plugin"
)

// PluginState represents the current state of a plugin in its lifecycle
type PluginState int

const (
	// PluginStateDiscovered means the plugin was found on disk but not loaded
	PluginStateDiscovered PluginState = iota

	// PluginStateLoading means the plugin is currently being loaded
	PluginStateLoading

	// PluginStateLoaded means the plugin binary is loaded and client created
	PluginStateLoaded

	// PluginStateRunning means the plugin is initialized and operational
	PluginStateRunning

	// PluginStateError means the plugin encountered an error
	PluginStateError

	// PluginStateStopped means the plugin has been stopped/unloaded
	PluginStateStopped
)

// String returns the human-readable name of the plugin state
func (s PluginState) String() string {
	switch s {
	case PluginStateDiscovered:
		return "discovered"
	case PluginStateLoading:
		return "loading"
	case PluginStateLoaded:
		return "loaded"
	case PluginStateRunning:
		return "running"
	case PluginStateError:
		return "error"
	case PluginStateStopped:
		return "stopped"
	default:
		return "unknown"
	}
}

// PluginMetadata describes a plugin's identity and capabilities
type PluginMetadata struct {
	// Name is the unique identifier for this plugin
	Name string `json:"name" validate:"required"`

	// Version follows semantic versioning (e.g., "1.0.0")
	Version string `json:"version" validate:"required"`

	// Author is the plugin creator/maintainer
	Author string `json:"author"`

	// Description explains what the plugin does
	Description string `json:"description"`

	// Capabilities lists what features this plugin provides
	// Examples: "generator", "validator", "transformer"
	Capabilities []string `json:"capabilities"`

	// EntryPoint is the path to the plugin executable
	EntryPoint string `json:"entry_point" validate:"required"`

	// Config holds plugin-specific configuration (optional)
	Config map[string]interface{} `json:"config,omitempty"`

	// SecurityPolicy defines custom security constraints for this plugin
	// If nil, the default policy from ManagerConfig is used
	SecurityPolicy *SecurityPolicy `json:"security_policy,omitempty"`
}

// ManagedPlugin represents a plugin under management by PluginManager
type ManagedPlugin struct {
	// metadata contains plugin identity and capabilities
	metadata *PluginMetadata

	// state tracks the current lifecycle state
	state PluginState

	// client is the hashicorp/go-plugin client for RPC communication
	client *plugin.Client

	// lastError stores the most recent error encountered
	lastError error

	// loadedAt records when the plugin was successfully loaded
	loadedAt time.Time

	// stoppedAt records when the plugin was stopped (nil if still running)
	stoppedAt *time.Time

	// sandbox provides security enforcement for this plugin
	sandbox *SecuritySandbox
}

// GetMetadata returns the plugin's metadata (read-only)
func (mp *ManagedPlugin) GetMetadata() *PluginMetadata {
	return mp.metadata
}

// GetState returns the current plugin state
func (mp *ManagedPlugin) GetState() PluginState {
	return mp.state
}

// GetClient returns the underlying go-plugin client
func (mp *ManagedPlugin) GetClient() *plugin.Client {
	return mp.client
}

// GetLastError returns the most recent error (nil if none)
func (mp *ManagedPlugin) GetLastError() error {
	return mp.lastError
}

// GetLoadedAt returns when the plugin was loaded
func (mp *ManagedPlugin) GetLoadedAt() time.Time {
	return mp.loadedAt
}

// GetStoppedAt returns when the plugin was stopped (nil if still running)
func (mp *ManagedPlugin) GetStoppedAt() *time.Time {
	return mp.stoppedAt
}

// IsRunning returns true if the plugin is in running state
func (mp *ManagedPlugin) IsRunning() bool {
	return mp.state == PluginStateRunning
}

// IsHealthy returns true if the plugin is running without errors
func (mp *ManagedPlugin) IsHealthy() bool {
	return mp.state == PluginStateRunning && mp.lastError == nil
}

// ManagerConfig configures the PluginManager behavior
type ManagerConfig struct {
	// PluginDirs contains directories to search for plugins
	PluginDirs []string `json:"plugin_dirs" validate:"required,min=1"`

	// Enabled controls whether plugin system is active
	Enabled bool `json:"enabled"`

	// MaxPlugins limits the number of plugins that can be loaded
	// Zero or negative means unlimited
	MaxPlugins int `json:"max_plugins"`

	// SecurityEnabled controls whether security sandbox is enforced
	SecurityEnabled bool `json:"security_enabled"`

	// DefaultSecurityPolicy is the default security policy for plugins
	// Individual plugins can override with their own policies
	DefaultSecurityPolicy *SecurityPolicy `json:"default_security_policy,omitempty"`

	// LoadTimeout is the maximum time to wait for a plugin to load
	LoadTimeout time.Duration `json:"load_timeout"`

	// PluginTimeout is the maximum time for plugin RPC calls
	PluginTimeout time.Duration `json:"plugin_timeout"`

	// AllowedPlugins is a whitelist of plugin names (empty = all allowed)
	AllowedPlugins []string `json:"allowed_plugins,omitempty"`

	// BlockedPlugins is a blacklist of plugin names
	BlockedPlugins []string `json:"blocked_plugins,omitempty"`
}

// DefaultManagerConfig returns sensible defaults for PluginManager
func DefaultManagerConfig() *ManagerConfig {
	return &ManagerConfig{
		PluginDirs:            []string{"./plugins"},
		Enabled:               true,
		MaxPlugins:            100,
		LoadTimeout:           30 * time.Second,
		PluginTimeout:         10 * time.Second,
		AllowedPlugins:        []string{},
		BlockedPlugins:        []string{},
		SecurityEnabled:       true, // Security enabled by default for safety
		DefaultSecurityPolicy: DefaultSecurityPolicy(),
	}
}

// PluginInfo provides summary information about a plugin
type PluginInfo struct {
	Name         string                 `json:"name"`
	Version      string                 `json:"version"`
	State        string                 `json:"state"`
	Capabilities []string               `json:"capabilities"`
	LoadedAt     time.Time              `json:"loaded_at"`
	StoppedAt    *time.Time             `json:"stopped_at,omitempty"`
	Error        string                 `json:"error,omitempty"`
	Config       map[string]interface{} `json:"config,omitempty"`
}

// ToPluginInfo converts a ManagedPlugin to PluginInfo for external consumption
func (mp *ManagedPlugin) ToPluginInfo() *PluginInfo {
	info := &PluginInfo{
		Name:         mp.metadata.Name,
		Version:      mp.metadata.Version,
		State:        mp.state.String(),
		Capabilities: mp.metadata.Capabilities,
		LoadedAt:     mp.loadedAt,
		StoppedAt:    mp.stoppedAt,
		Config:       mp.metadata.Config,
	}

	if mp.lastError != nil {
		info.Error = mp.lastError.Error()
	}

	return info
}
