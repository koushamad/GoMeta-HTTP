package plugin

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/errors"
)

// PluginManager manages the lifecycle of all plugins
type PluginManager struct {
	mu      sync.RWMutex
	plugins map[string]*ManagedPlugin
	config  *ManagerConfig
	logger  *slog.Logger
	hooks   *EventHooks
}

// NewPluginManager creates a new PluginManager instance
func NewPluginManager(config *ManagerConfig, logger *slog.Logger) *PluginManager {
	if config == nil {
		config = DefaultManagerConfig()
	}

	// Create event hooks with slog adapter
	hooks := NewEventHooks(false, &slogAdapter{logger: logger})

	return &PluginManager{
		plugins: make(map[string]*ManagedPlugin),
		config:  config,
		logger:  logger,
		hooks:   hooks,
	}
}

// slogAdapter adapts slog.Logger to the Logger interface
type slogAdapter struct {
	logger *slog.Logger
}

func (s *slogAdapter) Debug(msg string, args ...interface{}) {
	s.logger.Debug(msg, args...)
}

func (s *slogAdapter) Info(msg string, args ...interface{}) {
	s.logger.Info(msg, args...)
}

func (s *slogAdapter) Warn(msg string, args ...interface{}) {
	s.logger.Warn(msg, args...)
}

func (s *slogAdapter) Error(msg string, args ...interface{}) {
	s.logger.Error(msg, args...)
}

// DiscoverPlugins scans configured directories and returns discovered plugin names
func (pm *PluginManager) DiscoverPlugins() ([]string, error) {
	pm.logger.Info("discovering plugins", "dirs", pm.config.PluginDirs)

	result, err := DiscoverPlugins(pm.config)
	if err != nil {
		return nil, errors.WrapInternal(err, "plugin discovery failed").
			WithModule("plugin").
			WithOperation("DiscoverPlugins")
	}

	pm.logger.Info("plugin discovery completed", "summary", result.Summary())

	// Log invalid plugins
	for path, err := range result.InvalidPlugins {
		pm.logger.Warn("invalid plugin", "path", path, "error", err)
	}

	// Register discovered plugins
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pluginNames := make([]string, 0, len(result.ValidPlugins))
	for _, metadata := range result.ValidPlugins {
		// Check for nil metadata (defensive programming)
		if metadata == nil {
			pm.logger.Warn("skipping nil plugin metadata")
			continue
		}

		// Check if we've reached the plugin limit
		if pm.config.MaxPlugins > 0 && len(pm.plugins) >= pm.config.MaxPlugins {
			pm.logger.Warn("max plugins reached, skipping", "plugin", metadata.Name, "max", pm.config.MaxPlugins)
			break
		}

		// Check if plugin already exists (for hot reload scenarios)
		existingPlugin, exists := pm.plugins[metadata.Name]
		if exists {
			// Update metadata but preserve state and client
			existingPlugin.metadata = metadata
			pm.logger.Debug("plugin metadata updated", "name", metadata.Name, "version", metadata.Version, "state", existingPlugin.state)
		} else {
			// Create new managed plugin in discovered state
			managedPlugin := NewManagedPlugin(metadata)
			pm.plugins[metadata.Name] = managedPlugin
			pm.logger.Debug("plugin registered", "name", metadata.Name, "version", metadata.Version)
		}
		pluginNames = append(pluginNames, metadata.Name)
	}

	return pluginNames, nil
}

// LoadPlugin loads a plugin by starting its process and establishing RPC connection
func (pm *PluginManager) LoadPlugin(name string) error {
	pm.mu.Lock()
	managedPlugin, exists := pm.plugins[name]
	pm.mu.Unlock()

	if !exists {
		return errors.NewNotFound("plugin", name).
			WithModule("plugin").
			WithOperation("LoadPlugin")
	}

	// Check if already loaded or running
	if managedPlugin.state == PluginStateLoaded || managedPlugin.state == PluginStateRunning {
		pm.logger.Debug("plugin already loaded", "name", name, "state", managedPlugin.state)
		return nil
	}

	// Emit before load event
	_ = pm.hooks.Emit(context.Background(), NewEvent(EventBeforeLoad, name))

	// Transition to loading state
	if err := managedPlugin.TransitionTo(PluginStateLoading); err != nil {
		return errors.WrapInternal(err, "cannot load plugin in current state").
			WithContext("plugin", name).
			WithContext("state", managedPlugin.state.String()).
			WithModule("plugin").
			WithOperation("LoadPlugin")
	}

	pm.logger.Info("loading plugin", "name", name, "path", managedPlugin.metadata.EntryPoint)

	// Create security sandbox if enabled
	if pm.config.SecurityEnabled {
		policy := managedPlugin.metadata.SecurityPolicy
		if policy == nil {
			policy = pm.config.DefaultSecurityPolicy
		}
		if policy == nil {
			policy = DefaultSecurityPolicy()
		}

		managedPlugin.sandbox = NewSecuritySandbox(policy)

		// Start resource monitoring
		if err := managedPlugin.sandbox.StartMonitoring(name); err != nil {
			pm.logger.Warn("failed to start resource monitoring", "plugin", name, "error", err)
		}

		pm.logger.Debug("security sandbox created", "plugin", name, "network_enabled", policy.NetworkEnabled)
	}

	// Create plugin client with timeout
	client, err := pm.createPluginClient(managedPlugin.metadata)
	if err != nil {
		managedPlugin.setError(err)
		return errors.WrapInternal(err, "failed to create plugin client").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("LoadPlugin")
	}

	// Store client and transition to loaded state
	pm.mu.Lock()
	managedPlugin.setClient(client)
	pm.mu.Unlock()

	pm.logger.Info("plugin loaded successfully", "name", name)

	// Emit after load event
	_ = pm.hooks.Emit(context.Background(), NewEvent(EventAfterLoad, name))

	return nil
}

// createPluginClient creates a hashicorp/go-plugin client for the given plugin
func (pm *PluginManager) createPluginClient(metadata *PluginMetadata) (*plugin.Client, error) {
	// Create hashicorp logger adapter
	// Use os.Stderr as output since slog.Handler is not an io.Writer
	hcLogger := hclog.New(&hclog.LoggerOptions{
		Name:   fmt.Sprintf("plugin-%s", metadata.Name),
		Output: os.Stderr,
		Level:  hclog.Debug,
	})

	// Configure plugin client
	clientConfig := &plugin.ClientConfig{
		HandshakeConfig:  HandshakeConfig, // Use the global HandshakeConfig from rpc.go
		Plugins:          PluginMap,       // Use the global PluginMap from rpc.go
		Cmd:              exec.Command(metadata.EntryPoint),
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolNetRPC},
		Logger:           hcLogger,
		StartTimeout:     pm.config.LoadTimeout,
	}

	// Create and start the plugin client
	client := plugin.NewClient(clientConfig)

	// Wait for RPC connection with timeout
	rpcClient, err := client.Client()
	if err != nil {
		client.Kill()
		return nil, errors.WrapInternal(err, "failed to get RPC client").
			WithContext("plugin", metadata.Name).
			WithModule("plugin").
			WithOperation("createPluginClient")
	}

	// Verify connection is alive
	if err := rpcClient.Ping(); err != nil {
		client.Kill()
		return nil, errors.WrapInternal(err, "plugin ping failed").
			WithContext("plugin", metadata.Name).
			WithModule("plugin").
			WithOperation("createPluginClient")
	}

	return client, nil
}

// InitializePlugin transitions a loaded plugin to running state
func (pm *PluginManager) InitializePlugin(name string) error {
	pm.mu.Lock()
	managedPlugin, exists := pm.plugins[name]
	pm.mu.Unlock()

	if !exists {
		return errors.NewNotFound("plugin", name).
			WithModule("plugin").
			WithOperation("InitializePlugin")
	}

	if managedPlugin.state != PluginStateLoaded {
		return errors.NewInvalidInput("plugin state", "plugin must be loaded before initialization").
			WithContext("plugin", name).
			WithContext("current_state", managedPlugin.state.String()).
			WithContext("expected_state", PluginStateLoaded.String()).
			WithModule("plugin").
			WithOperation("InitializePlugin")
	}

	pm.logger.Info("initializing plugin", "name", name)

	// Transition to running state
	if err := managedPlugin.TransitionTo(PluginStateRunning); err != nil {
		return errors.WrapInternal(err, "failed to transition to running state").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("InitializePlugin")
	}

	pm.logger.Info("plugin initialized successfully", "name", name)
	return nil
}

// GetPlugin retrieves a managed plugin by name
func (pm *PluginManager) GetPlugin(name string) (*ManagedPlugin, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	managedPlugin, exists := pm.plugins[name]
	if !exists {
		return nil, errors.NewNotFound("plugin", name).
			WithModule("plugin").
			WithOperation("GetPlugin")
	}

	return managedPlugin, nil
}

// ListPlugins returns metadata for all registered plugins
func (pm *PluginManager) ListPlugins() []*PluginInfo {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	infos := make([]*PluginInfo, 0, len(pm.plugins))
	for _, managedPlugin := range pm.plugins {
		infos = append(infos, managedPlugin.ToPluginInfo())
	}

	return infos
}

// GetPluginInfo returns metadata for a specific plugin
func (pm *PluginManager) GetPluginInfo(name string) *PluginInfo {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	managedPlugin, exists := pm.plugins[name]
	if !exists {
		return nil
	}

	return managedPlugin.ToPluginInfo()
}

// StopPlugin stops a single plugin and cleans up resources
func (pm *PluginManager) StopPlugin(name string) error {
	pm.mu.Lock()
	managedPlugin, exists := pm.plugins[name]
	pm.mu.Unlock()

	if !exists {
		return errors.NewNotFound("plugin", name).
			WithModule("plugin").
			WithOperation("StopPlugin")
	}

	if managedPlugin.state == PluginStateStopped {
		pm.logger.Debug("plugin already stopped", "name", name)
		return nil
	}

	// Emit before shutdown event
	_ = pm.hooks.Emit(context.Background(), NewEvent(EventBeforeShutdown, name))

	pm.logger.Info("stopping plugin", "name", name)

	// Stop security monitoring if enabled
	if pm.config.SecurityEnabled && managedPlugin.sandbox != nil {
		if err := managedPlugin.sandbox.StopMonitoring(name); err != nil {
			pm.logger.Warn("failed to stop security monitoring", "plugin", name, "error", err)
		}

		// Log security violations if any
		violations := managedPlugin.sandbox.GetViolations()
		if len(violations) > 0 {
			pm.logger.Warn("plugin had security violations", "plugin", name, "count", len(violations))
			for _, v := range violations {
				pm.logger.Debug("security violation", "type", v.Type, "message", v.Message, "timestamp", v.Timestamp)
			}
		}
	}

	// Kill the plugin process
	if managedPlugin.client != nil {
		managedPlugin.client.Kill()
	}

	// Mark as stopped
	pm.mu.Lock()
	managedPlugin.markStopped()
	pm.mu.Unlock()

	pm.logger.Info("plugin stopped", "name", name)

	// Emit after shutdown event
	_ = pm.hooks.Emit(context.Background(), NewEvent(EventAfterShutdown, name))

	return nil
}

// StopAll stops all plugins gracefully
func (pm *PluginManager) StopAll() error {
	pm.logger.Info("stopping all plugins")

	pm.mu.RLock()
	names := make([]string, 0, len(pm.plugins))
	for name := range pm.plugins {
		names = append(names, name)
	}
	pm.mu.RUnlock()

	var stopErrors []error
	for _, name := range names {
		if err := pm.StopPlugin(name); err != nil {
			stopErrors = append(stopErrors, err)
			pm.logger.Error("failed to stop plugin", "name", name, "error", err)
		}
	}

	if len(stopErrors) > 0 {
		return errors.NewInternal("failed to stop multiple plugins").
			WithContext("failed_count", len(stopErrors)).
			WithContext("total_plugins", len(names)).
			WithModule("plugin").
			WithOperation("StopAll")
	}

	pm.logger.Info("all plugins stopped")
	return nil
}

// HealthCheck verifies a plugin is healthy and responsive
func (pm *PluginManager) HealthCheck(name string) error {
	pm.mu.RLock()
	managedPlugin, exists := pm.plugins[name]
	pm.mu.RUnlock()

	if !exists {
		return errors.NewNotFound("plugin", name).
			WithModule("plugin").
			WithOperation("HealthCheck")
	}

	if managedPlugin.state != PluginStateRunning {
		return errors.NewInvalidInput("plugin state", "plugin is not running").
			WithContext("plugin", name).
			WithContext("state", managedPlugin.state.String()).
			WithContext("expected_state", PluginStateRunning.String()).
			WithModule("plugin").
			WithOperation("HealthCheck")
	}

	if managedPlugin.client == nil {
		return errors.NewInternal("plugin client is nil").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("HealthCheck")
	}

	// Check if plugin process is still alive
	if managedPlugin.client.Exited() {
		processExitErr := errors.NewInternal("plugin process exited unexpectedly").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("HealthCheck")
		managedPlugin.setError(processExitErr)
		return processExitErr
	}

	// Try to ping the RPC client
	rpcClient, err := managedPlugin.client.Client()
	if err != nil {
		wrappedErr := errors.WrapInternal(err, "failed to get RPC client for health check").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("HealthCheck")
		managedPlugin.setError(wrappedErr)
		return wrappedErr
	}

	if err := rpcClient.Ping(); err != nil {
		wrappedErr := errors.WrapInternal(err, "plugin ping failed").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("HealthCheck")
		managedPlugin.setError(wrappedErr)
		return wrappedErr
	}

	return nil
}

// GetStats returns statistics about managed plugins
func (pm *PluginManager) GetStats() map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	stats := map[string]interface{}{
		"total_plugins": len(pm.plugins),
		"by_state":      make(map[string]int),
		"max_plugins":   pm.config.MaxPlugins,
		"enabled":       pm.config.Enabled,
	}

	stateCount := make(map[string]int)
	for _, managedPlugin := range pm.plugins {
		stateCount[managedPlugin.state.String()]++
	}

	stats["by_state"] = stateCount
	return stats
}

// LoadAndInitialize is a convenience method that loads and initializes a plugin
func (pm *PluginManager) LoadAndInitialize(name string) error {
	if err := pm.LoadPlugin(name); err != nil {
		return errors.WrapInternal(err, "failed to load plugin").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("LoadAndInitialize")
	}

	if err := pm.InitializePlugin(name); err != nil {
		return errors.WrapInternal(err, "failed to initialize plugin").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("LoadAndInitialize")
	}

	return nil
}

// LoadAndInitializeAll discovers, loads, and initializes all plugins
func (pm *PluginManager) LoadAndInitializeAll() ([]string, error) {
	// Discover plugins
	pluginNames, err := pm.DiscoverPlugins()
	if err != nil {
		return nil, errors.WrapInternal(err, "plugin discovery failed").
			WithModule("plugin").
			WithOperation("LoadAndInitializeAll")
	}

	if len(pluginNames) == 0 {
		pm.logger.Info("no plugins discovered")
		return pluginNames, nil
	}

	// Load and initialize each plugin
	loadedPlugins := make([]string, 0, len(pluginNames))
	for _, name := range pluginNames {
		if err := pm.LoadAndInitialize(name); err != nil {
			pm.logger.Error("failed to load/initialize plugin", "name", name, "error", err)
			continue
		}

		loadedPlugins = append(loadedPlugins, name)
		pm.logger.Info("plugin ready", "name", name)
	}

	pm.logger.Info("plugin initialization complete",
		"total", len(pluginNames),
		"loaded", len(loadedPlugins),
		"failed", len(pluginNames)-len(loadedPlugins))

	return loadedPlugins, nil
}

// GetConfig returns the manager configuration (read-only)
func (pm *PluginManager) GetConfig() *ManagerConfig {
	return pm.config
}

// SetTimeout updates the plugin RPC timeout
func (pm *PluginManager) SetTimeout(timeout time.Duration) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.config.PluginTimeout = timeout
	pm.logger.Info("plugin timeout updated", "timeout", timeout)
}

// Count returns the number of registered plugins
func (pm *PluginManager) Count() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return len(pm.plugins)
}

// HasPlugin checks if a plugin is registered
func (pm *PluginManager) HasPlugin(name string) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	_, exists := pm.plugins[name]
	return exists
}

// GetHooks returns the event hooks manager for subscribing to plugin events
func (pm *PluginManager) GetHooks() *EventHooks {
	return pm.hooks
}
