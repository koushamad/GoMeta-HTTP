package plugin

import (
	"fmt"

	"github.com/kousha/gometa/core"
)

// PluginModule integrates the PluginManager into GoMeta's module system
type PluginModule struct {
	manager *PluginManager
}

// NewPluginModule creates a new plugin module instance
func NewPluginModule() *PluginModule {
	return &PluginModule{}
}

// Name returns the module name
func (p *PluginModule) Name() string {
	return "plugin"
}

// DependsOn returns the names of modules this module depends on
// Plugin module has no dependencies - it can run independently
func (p *PluginModule) DependsOn() []string {
	return core.NoDependencies()
}

// Priority returns the execution priority for this module
// Plugin system has high priority (P1) as other modules may depend on plugins
func (p *PluginModule) Priority() int {
	return core.PriorityHigh
}

// Init initializes the plugin module and creates the PluginManager
func (p *PluginModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("initializing plugin module", "module", "plugin")

	// Get plugin configuration from context
	var managerConfig *ManagerConfig
	if pluginCfg, ok := ctx.Get("config.plugin"); ok {
		if cfg, ok := pluginCfg.(*ManagerConfig); ok {
			managerConfig = cfg
		} else {
			ctx.Logger.Warn("invalid plugin config type, using defaults")
			managerConfig = DefaultManagerConfig()
		}
	} else {
		// Use default configuration
		managerConfig = DefaultManagerConfig()
		ctx.Logger.Debug("no plugin config found, using defaults")
	}

	// Check if plugin system is disabled
	if !managerConfig.Enabled {
		ctx.Logger.Info("plugin system is disabled")
		ctx.Set("plugin.enabled", false)
		return nil
	}

	// Create plugin manager
	p.manager = NewPluginManager(managerConfig, ctx.Logger)

	// Store manager in context for other modules to access
	ctx.Set("plugin.manager", p.manager)
	ctx.Set("plugin.enabled", true)

	// Discover plugins
	pluginNames, err := p.manager.DiscoverPlugins()
	if err != nil {
		ctx.Logger.Error("plugin discovery failed", "error", err)
		return fmt.Errorf("failed to discover plugins: %w", err)
	}

	// Store discovered plugin names in context
	ctx.Set("plugin.discovered", pluginNames)
	ctx.Set("plugin.count", len(pluginNames))

	// Publish discovery event
	ctx.EventBus.Publish("plugin.discovered", p.Name(), map[string]interface{}{
		"count":   len(pluginNames),
		"plugins": pluginNames,
		"dirs":    managerConfig.PluginDirs,
	})

	ctx.Logger.Info("plugin module initialized",
		"discovered", len(pluginNames),
		"dirs", len(managerConfig.PluginDirs))

	return nil
}

// Process loads and initializes all discovered plugins
func (p *PluginModule) Process(ctx *core.Context) error {
	// Check if plugin system is enabled
	if enabled, ok := ctx.Get("plugin.enabled"); !ok || !enabled.(bool) {
		ctx.Logger.Debug("plugin system disabled, skipping processing")
		return nil
	}

	ctx.Logger.Info("processing plugin module", "module", "plugin")

	// Get discovered plugins
	pluginNames, ok := ctx.Get("plugin.discovered")
	if !ok {
		ctx.Logger.Warn("no discovered plugins found in context")
		return nil
	}

	names, ok := pluginNames.([]string)
	if !ok {
		return fmt.Errorf("invalid plugin.discovered type in context")
	}

	if len(names) == 0 {
		ctx.Logger.Info("no plugins to load")
		return nil
	}

	// Load and initialize all discovered plugins
	loadedPlugins := make([]string, 0, len(names))
	failedPlugins := make(map[string]error)

	for _, name := range names {
		// Load plugin
		if err := p.manager.LoadPlugin(name); err != nil {
			ctx.Logger.Error("failed to load plugin", "name", name, "error", err)
			failedPlugins[name] = err

			// Publish error event
			ctx.EventBus.Publish("plugin.load.error", p.Name(), map[string]interface{}{
				"plugin": name,
				"error":  err.Error(),
			})
			continue
		}

		// Publish loaded event
		ctx.EventBus.Publish("plugin.loaded", p.Name(), map[string]interface{}{
			"plugin": name,
		})

		// Initialize plugin
		if err := p.manager.InitializePlugin(name); err != nil {
			ctx.Logger.Error("failed to initialize plugin", "name", name, "error", err)
			failedPlugins[name] = err

			// Publish error event
			ctx.EventBus.Publish("plugin.init.error", p.Name(), map[string]interface{}{
				"plugin": name,
				"error":  err.Error(),
			})
			continue
		}

		loadedPlugins = append(loadedPlugins, name)

		// Publish started event
		ctx.EventBus.Publish("plugin.started", p.Name(), map[string]interface{}{
			"plugin": name,
		})

		ctx.Logger.Info("plugin ready", "name", name)
	}

	// Store results in context
	ctx.Set("plugin.loaded", loadedPlugins)
	ctx.Set("plugin.loaded_count", len(loadedPlugins))
	ctx.Set("plugin.failed", failedPlugins)
	ctx.Set("plugin.failed_count", len(failedPlugins))

	// Publish completion event
	ctx.EventBus.Publish("plugin.processing.complete", p.Name(), map[string]interface{}{
		"total":  len(names),
		"loaded": len(loadedPlugins),
		"failed": len(failedPlugins),
	})

	ctx.Logger.Info("plugin processing complete",
		"total", len(names),
		"loaded", len(loadedPlugins),
		"failed", len(failedPlugins))

	// Return error if any plugins failed and strict mode is enabled
	if len(failedPlugins) > 0 {
		ctx.Logger.Warn("some plugins failed to load", "count", len(failedPlugins))
		// Don't return error - allow system to continue with available plugins
	}

	return nil
}

// Shutdown performs cleanup by stopping all plugins
func (p *PluginModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("shutting down plugin module", "module", "plugin")

	// Check if plugin system is enabled
	if enabled, ok := ctx.Get("plugin.enabled"); !ok || !enabled.(bool) {
		ctx.Logger.Debug("plugin system disabled, skipping shutdown")
		return nil
	}

	// Stop all plugins
	if p.manager != nil {
		if err := p.manager.StopAll(); err != nil {
			ctx.Logger.Error("error stopping plugins", "error", err)
			return fmt.Errorf("failed to stop plugins: %w", err)
		}

		// Publish shutdown event
		ctx.EventBus.Publish("plugin.shutdown", p.Name(), map[string]interface{}{
			"status": "complete",
		})
	}

	ctx.Logger.Info("plugin module shutdown complete")
	return nil
}

// GetManager returns the PluginManager instance (for testing)
func (p *PluginModule) GetManager() *PluginManager {
	return p.manager
}
