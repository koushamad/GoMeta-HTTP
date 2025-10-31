// Package plugins provides integration between plugin discovery and manager.
package plugins

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/plugins/manager"
)

// DiscoveryIntegration provides integration between discovery and manager
type DiscoveryIntegration struct {
	discovery *PluginDiscovery
	manager   *manager.Manager
	loader    *DiscoveryPluginLoader
}

// DiscoveryPluginLoader handles loading discovered plugins into the manager
type DiscoveryPluginLoader struct {
	handshakeConfig plugin.HandshakeConfig
	pluginMap       map[string]plugin.Plugin
}

// NewDiscoveryPluginLoader creates a new discovery plugin loader
func NewDiscoveryPluginLoader() *DiscoveryPluginLoader {
	return &DiscoveryPluginLoader{
		handshakeConfig: plugin.HandshakeConfig{
			ProtocolVersion:  1,
			MagicCookieKey:   "GOMETA_PLUGIN",
			MagicCookieValue: "gometa-plugin-v1",
		},
		pluginMap: map[string]plugin.Plugin{
			"gometa": &GoMetaPlugin{},
		},
	}
}

// NewDiscoveryIntegration creates a new discovery integration
func NewDiscoveryIntegration(discoveryConfig *DiscoveryConfig, managerConfig *manager.ManagerConfig) *DiscoveryIntegration {
	if discoveryConfig == nil {
		discoveryConfig = DefaultDiscoveryConfig()
	}
	if managerConfig == nil {
		managerConfig = manager.DefaultManagerConfig()
	}

	return &DiscoveryIntegration{
		discovery: NewPluginDiscovery(discoveryConfig),
		manager:   manager.New(managerConfig),
		loader:    NewDiscoveryPluginLoader(),
	}
}

// DiscoverAndLoad discovers plugins and loads them into the manager
func (di *DiscoveryIntegration) DiscoverAndLoad() error {
	// Discover plugins
	plugins, err := di.discovery.Discover()
	if err != nil {
		return fmt.Errorf("discovery failed: %w", err)
	}

	// Load each valid plugin
	var loadErrors []error
	for _, discoveredPlugin := range plugins {
		if !discoveredPlugin.Valid {
			continue // Skip invalid plugins
		}

		// Create plugin instance from discovered plugin
		plugin, err := di.loader.LoadPlugin(discoveredPlugin)
		if err != nil {
			loadErrors = append(loadErrors, fmt.Errorf("failed to load %s: %w",
				discoveredPlugin.Manifest.Name, err))
			continue
		}

		// Register with manager
		if err := di.manager.Register(plugin); err != nil {
			loadErrors = append(loadErrors, fmt.Errorf("failed to register %s: %w",
				discoveredPlugin.Manifest.Name, err))
			continue
		}
	}

	if len(loadErrors) > 0 {
		return fmt.Errorf("some plugins failed to load: %v", loadErrors)
	}

	return nil
}

// StartAutoDiscovery starts automatic plugin discovery
func (di *DiscoveryIntegration) StartAutoDiscovery(ctx context.Context) error {
	// Enable auto-reload in discovery
	di.discovery.enableAutoReload = true

	// Set onChange handler to auto-load new plugins
	di.discovery.onChange = func(plugin *DiscoveredPlugin, event DiscoveryEvent) {
		di.handleDiscoveryEvent(plugin, event)
	}

	// Start watching
	return di.discovery.Watch(ctx)
}

// handleDiscoveryEvent handles plugin discovery events
func (di *DiscoveryIntegration) handleDiscoveryEvent(discoveredPlugin *DiscoveredPlugin, event DiscoveryEvent) {
	switch event {
	case EventPluginDiscovered:
		// Load and register new plugin
		if discoveredPlugin.Valid {
			plugin, err := di.loader.LoadPlugin(discoveredPlugin)
			if err == nil {
				_ = di.manager.Register(plugin)
			}
		}

	case EventPluginUpdated:
		// Reload updated plugin
		if err := di.reloadPlugin(discoveredPlugin); err != nil {
			// Log error but don't fail
			fmt.Printf("Failed to reload plugin %s: %v\n", discoveredPlugin.Manifest.Name, err)
		}

	case EventPluginRemoved:
		// Unregister removed plugin
		_ = di.manager.Unregister(discoveredPlugin.Manifest.Name)

	case EventPluginInvalid:
		// Log invalid plugin
		fmt.Printf("Invalid plugin %s: %v\n",
			discoveredPlugin.ManifestPath, discoveredPlugin.ValidationErrors)
	}
}

// reloadPlugin reloads an updated plugin
func (di *DiscoveryIntegration) reloadPlugin(discoveredPlugin *DiscoveredPlugin) error {
	// Stop existing plugin
	if err := di.manager.Stop(discoveredPlugin.Manifest.Name); err != nil {
		// Plugin might not be running
		_ = err
	}

	// Unregister old version
	if err := di.manager.Unregister(discoveredPlugin.Manifest.Name); err != nil {
		// Plugin might not be registered
		_ = err
	}

	// Load new version
	plugin, err := di.loader.LoadPlugin(discoveredPlugin)
	if err != nil {
		return fmt.Errorf("failed to load updated plugin: %w", err)
	}

	// Register new version
	if err := di.manager.Register(plugin); err != nil {
		return fmt.Errorf("failed to register updated plugin: %w", err)
	}

	// Start if it was running before
	return di.manager.Start(discoveredPlugin.Manifest.Name)
}

// LoadPlugin loads a discovered plugin
func (pl *DiscoveryPluginLoader) LoadPlugin(discovered *DiscoveredPlugin) (manager.Plugin, error) {
	if discovered == nil || discovered.Manifest == nil {
		return nil, fmt.Errorf("invalid discovered plugin")
	}

	manifest := discovered.Manifest

	// Create plugin client configuration
	clientConfig := &plugin.ClientConfig{
		HandshakeConfig:  pl.handshakeConfig,
		Plugins:          pl.pluginMap,
		Cmd:              nil, // Will be set based on executable
		AllowedProtocols: []plugin.Protocol{},
	}

	// Configure protocol
	switch manifest.Protocol {
	case "grpc":
		clientConfig.AllowedProtocols = append(clientConfig.AllowedProtocols, plugin.ProtocolGRPC)
	case "net-rpc":
		clientConfig.AllowedProtocols = append(clientConfig.AllowedProtocols, plugin.ProtocolNetRPC)
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", manifest.Protocol)
	}

	// Create a wrapper that implements the Plugin interface
	wrapper := &DiscoveredPluginWrapper{
		manifest:     manifest,
		discovered:   discovered,
		clientConfig: clientConfig,
		capabilities: manifest.Capabilities,
		dependencies: manifest.Dependencies,
		configSchema: manifest.ConfigSchema,
	}

	return wrapper, nil
}

// DiscoveredPluginWrapper wraps a discovered plugin to implement the Plugin interface
type DiscoveredPluginWrapper struct {
	manifest     *PluginManifest
	discovered   *DiscoveredPlugin
	clientConfig *plugin.ClientConfig
	client       *plugin.Client
	capabilities []string
	dependencies []string
	configSchema *ConfigSchema
	status       PluginStatus
}

// Name returns the plugin name
func (dpw *DiscoveredPluginWrapper) Name() string {
	return dpw.manifest.Name
}

// Version returns the plugin version
func (dpw *DiscoveredPluginWrapper) Version() string {
	return dpw.manifest.Version
}

// Capabilities returns the plugin capabilities
func (dpw *DiscoveredPluginWrapper) Capabilities() []string {
	return dpw.capabilities
}

// Dependencies returns the plugin dependencies
func (dpw *DiscoveredPluginWrapper) Dependencies() []string {
	return dpw.dependencies
}

// Initialize initializes the plugin
func (dpw *DiscoveredPluginWrapper) Initialize(ctx context.Context, config PluginConfig) error {
	// Initialize would start the plugin process here
	// For now, we'll just validate the config
	if dpw.configSchema != nil {
		// Validate config against schema if available
		validator := NewValidator()
		return validator.ValidateConfigAgainstSchema(&config, *dpw.configSchema)
	}
	return nil
}

// Execute executes the plugin
func (dpw *DiscoveredPluginWrapper) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	// This would communicate with the plugin process
	// For now, return a placeholder
	return map[string]interface{}{
		"plugin":  dpw.manifest.Name,
		"version": dpw.manifest.Version,
		"input":   input,
		"status":  "executed",
	}, nil
}

// Cleanup cleans up the plugin
func (dpw *DiscoveredPluginWrapper) Cleanup(ctx context.Context) error {
	if dpw.client != nil {
		dpw.client.Kill()
		dpw.client = nil
	}
	return nil
}

// HealthCheck checks plugin health
func (dpw *DiscoveredPluginWrapper) HealthCheck(ctx context.Context) error {
	// Check if executable still exists
	if _, err := os.Stat(dpw.discovered.Executable); err != nil {
		return fmt.Errorf("executable not found: %w", err)
	}
	return nil
}

// Status returns the plugin status
func (dpw *DiscoveredPluginWrapper) Status() PluginStatus {
	dpw.status.LastCheck = time.Now().Format(time.RFC3339)
	dpw.status.Healthy = dpw.HealthCheck(context.Background()) == nil
	return dpw.status
}

// ValidateConfig validates plugin configuration
func (dpw *DiscoveredPluginWrapper) ValidateConfig(config PluginConfig) error {
	if dpw.configSchema != nil {
		validator := NewValidator()
		return validator.ValidateConfigAgainstSchema(&config, *dpw.configSchema)
	}
	return nil
}

// GetConfigSchema returns the plugin's configuration schema
func (dpw *DiscoveredPluginWrapper) GetConfigSchema() ConfigSchema {
	if dpw.configSchema != nil {
		return *dpw.configSchema
	}
	return ConfigSchema{}
}

// GetDiscovery returns the plugin discovery instance
func (di *DiscoveryIntegration) GetDiscovery() *PluginDiscovery {
	return di.discovery
}

// GetManager returns the plugin manager instance
func (di *DiscoveryIntegration) GetManager() *manager.Manager {
	return di.manager
}

// GetLoader returns the plugin loader instance
func (di *DiscoveryIntegration) GetLoader() *DiscoveryPluginLoader {
	return di.loader
}

// Shutdown shuts down the discovery integration
func (di *DiscoveryIntegration) Shutdown() error {
	// Stop watching
	di.discovery.StopWatching()

	// Shutdown manager
	return di.manager.Shutdown()
}

// RefreshPlugins refreshes all discovered plugins
func (di *DiscoveryIntegration) RefreshPlugins() error {
	discovered := di.discovery.ListDiscovered()

	for _, plugin := range discovered {
		if err := di.discovery.RefreshPlugin(plugin.Manifest.Name); err != nil {
			return fmt.Errorf("failed to refresh %s: %w", plugin.Manifest.Name, err)
		}
	}

	return nil
}

// GetStats returns combined statistics from discovery and manager
func (di *DiscoveryIntegration) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"discovery": di.discovery.GetStats(),
		"manager":   di.manager.GetStats(),
	}
}
