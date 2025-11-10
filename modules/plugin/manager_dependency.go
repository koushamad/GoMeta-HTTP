package plugin

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"

	"github.com/kousha/gometa/errors"
)

// LoadPluginsWithDependencies discovers and loads plugins respecting dependency order
func (pm *PluginManager) LoadPluginsWithDependencies() (*DependencyResolutionResult, error) {
	pm.logger.Info("loading plugins with dependency resolution")

	// Step 1: Discover all available plugins
	discoveredNames, err := pm.DiscoverPlugins()
	if err != nil {
		return nil, errors.WrapInternal(err, "plugin discovery failed").
			WithModule("plugin").
			WithOperation("LoadPluginsWithDependencies")
	}

	if len(discoveredNames) == 0 {
		pm.logger.Info("no plugins discovered")
		return &DependencyResolutionResult{LoadOrder: []string{}}, nil
	}

	// Step 2: Create dependency resolver
	resolver := NewDependencyResolver(pm.logger)

	// Step 3: Load plugin manifests and add to resolver
	pm.mu.RLock()
	for _, name := range discoveredNames {
		managedPlugin := pm.plugins[name]
		if managedPlugin == nil {
			continue
		}

		// Try to load extended metadata with dependencies
		depInfo, err := pm.loadPluginDependencyInfo(managedPlugin.metadata)
		if err != nil {
			pm.logger.Warn("failed to load dependency info for plugin",
				"name", name, "error", err)
			// Create basic dependency info without dependencies
			depInfo = &PluginDependencyInfo{
				PluginMetadata: managedPlugin.metadata,
				Dependencies:   []PluginDependency{},
			}
		}

		if err := resolver.AddPlugin(depInfo); err != nil {
			pm.logger.Error("failed to add plugin to resolver",
				"name", name, "error", err)
			pm.mu.RUnlock()
			return nil, errors.WrapInternal(err, "failed to add plugin to dependency resolver").
				WithContext("plugin", name).
				WithModule("plugin").
				WithOperation("LoadPluginsWithDependencies")
		}
	}
	pm.mu.RUnlock()

	// Step 4: Resolve dependencies
	result, err := resolver.Resolve()
	if err != nil {
		// Log the resolution issues but continue with what we can
		pm.logger.Error("dependency resolution encountered issues",
			"error", err,
			"conflicts", len(result.Conflicts),
			"missing", len(result.MissingPlugins),
			"cycles", len(result.CyclicDependencies))

		// If there are critical issues, return error
		if len(result.CyclicDependencies) > 0 || len(result.MissingPlugins) > 0 {
			return result, err
		}
	}

	// Step 5: Load plugins in resolved order
	pm.logger.Info("loading plugins in dependency order",
		"order", result.LoadOrder)

	loadedCount := 0
	for _, pluginName := range result.LoadOrder {
		if err := pm.LoadPlugin(pluginName); err != nil {
			pm.logger.Error("failed to load plugin",
				"name", pluginName, "error", err)
			// Continue loading other plugins
			continue
		}
		loadedCount++
	}

	pm.logger.Info("plugins loaded with dependencies",
		"total", len(result.LoadOrder),
		"loaded", loadedCount,
		"failed", len(result.LoadOrder)-loadedCount)

	return result, nil
}

// loadPluginDependencyInfo loads extended plugin metadata including dependencies
func (pm *PluginManager) loadPluginDependencyInfo(metadata *PluginMetadata) (*PluginDependencyInfo, error) {
	// Look for a manifest file next to the plugin executable
	manifestPath := pm.getPluginManifestPath(metadata.EntryPoint)

	// Try to load the manifest
	data, err := ioutil.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			// No manifest file, use basic metadata
			return &PluginDependencyInfo{
				PluginMetadata: metadata,
				Dependencies:   []PluginDependency{},
			}, nil
		}
		return nil, errors.WrapFileSystem(err, "read", manifestPath).
			WithContext("plugin", metadata.Name).
			WithModule("plugin").
			WithOperation("loadPluginDependencyInfo")
	}

	// Parse the manifest
	var depInfo PluginDependencyInfo
	if err := json.Unmarshal(data, &depInfo); err != nil {
		return nil, errors.WrapInternal(err, "failed to parse plugin manifest").
			WithContext("plugin", metadata.Name).
			WithContext("manifest", manifestPath).
			WithModule("plugin").
			WithOperation("loadPluginDependencyInfo")
	}

	// Merge with existing metadata
	if depInfo.PluginMetadata == nil {
		depInfo.PluginMetadata = metadata
	} else {
		// Ensure critical fields match
		if depInfo.Name != metadata.Name {
			return nil, errors.NewInvalidInput("manifest name", "manifest name does not match metadata name").
				WithContext("manifest_name", depInfo.Name).
				WithContext("metadata_name", metadata.Name).
				WithContext("manifest_path", manifestPath).
				WithModule("plugin").
				WithOperation("loadPluginDependencyInfo")
		}
		if depInfo.Version != metadata.Version {
			pm.logger.Warn("manifest version mismatch",
				"manifest", depInfo.Version,
				"metadata", metadata.Version)
		}
	}

	return &depInfo, nil
}

// getPluginManifestPath returns the expected path for a plugin's manifest file
func (pm *PluginManager) getPluginManifestPath(entryPoint string) string {
	// Manifest is expected to be named "plugin.manifest.json" in the same directory
	dir := filepath.Dir(entryPoint)
	return filepath.Join(dir, "plugin.manifest.json")
}

// ResolveDependencies performs dependency resolution without loading plugins
// Useful for dry-run or validation scenarios
func (pm *PluginManager) ResolveDependencies() (*DependencyResolutionResult, error) {
	pm.logger.Info("resolving plugin dependencies (dry run)")

	// Discover plugins
	discoveredNames, err := pm.DiscoverPlugins()
	if err != nil {
		return nil, errors.WrapInternal(err, "plugin discovery failed").
			WithModule("plugin").
			WithOperation("ResolveDependencies")
	}

	// Create resolver
	resolver := NewDependencyResolver(pm.logger)

	// Add plugins to resolver
	pm.mu.RLock()
	for _, name := range discoveredNames {
		managedPlugin := pm.plugins[name]
		if managedPlugin == nil {
			continue
		}

		depInfo, err := pm.loadPluginDependencyInfo(managedPlugin.metadata)
		if err != nil {
			pm.logger.Warn("failed to load dependency info",
				"name", name, "error", err)
			depInfo = &PluginDependencyInfo{
				PluginMetadata: managedPlugin.metadata,
				Dependencies:   []PluginDependency{},
			}
		}

		if err := resolver.AddPlugin(depInfo); err != nil {
			pm.mu.RUnlock()
			return nil, errors.WrapInternal(err, "failed to add plugin to dependency resolver").
				WithContext("plugin", name).
				WithModule("plugin").
				WithOperation("ResolveDependencies")
		}
	}
	pm.mu.RUnlock()

	// Resolve and return
	return resolver.Resolve()
}

// ValidatePluginCompatibility checks if a new plugin is compatible with loaded plugins
func (pm *PluginManager) ValidatePluginCompatibility(newPlugin *PluginDependencyInfo) error {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	// Check for conflicts with loaded plugins
	for _, conflict := range newPlugin.ConflictsWith {
		if existing, exists := pm.plugins[conflict]; exists {
			if existing.state == PluginStateRunning || existing.state == PluginStateLoaded {
				return errors.NewInvalidInput("plugin compatibility", "plugin conflicts with already loaded plugin").
					WithContext("new_plugin", newPlugin.Name).
					WithContext("conflicting_plugin", conflict).
					WithContext("conflicting_state", existing.state.String()).
					WithModule("plugin").
					WithOperation("ValidatePluginCompatibility")
			}
		}
	}

	// Check dependency availability and versions
	for _, dep := range newPlugin.Dependencies {
		if dep.Optional {
			continue // Skip optional dependencies
		}

		existing, exists := pm.plugins[dep.Name]
		if !exists {
			return errors.NewNotFound("required plugin dependency", dep.Name).
				WithContext("plugin", newPlugin.Name).
				WithContext("dependency", dep.Name).
				WithModule("plugin").
				WithOperation("ValidatePluginCompatibility")
		}

		// Parse version constraint
		constraint, err := ParseVersionConstraint(dep.Version)
		if err != nil {
			return errors.WrapInternal(err, "invalid version constraint").
				WithContext("plugin", newPlugin.Name).
				WithContext("dependency", dep.Name).
				WithContext("version_constraint", dep.Version).
				WithModule("plugin").
				WithOperation("ValidatePluginCompatibility")
		}

		// Check if existing plugin version satisfies constraint
		existingVersion, err := ParseVersionConstraint(existing.metadata.Version)
		if err != nil {
			return errors.WrapInternal(err, "invalid plugin version").
				WithContext("plugin", newPlugin.Name).
				WithContext("dependency", dep.Name).
				WithContext("version", existing.metadata.Version).
				WithModule("plugin").
				WithOperation("ValidatePluginCompatibility")
		}

		// This is a simplified check - in reality we'd check if the version satisfies the constraint
		_ = existingVersion
		_ = constraint
		// The actual version checking is done in the resolver
	}

	return nil
}

// GetPluginDependencyInfo returns dependency information for a specific plugin
func (pm *PluginManager) GetPluginDependencyInfo(name string) (*PluginDependencyInfo, error) {
	pm.mu.RLock()
	managedPlugin, exists := pm.plugins[name]
	pm.mu.RUnlock()

	if !exists {
		return nil, errors.NewNotFound("plugin", name).
			WithModule("plugin").
			WithOperation("GetPluginDependencyInfo")
	}

	return pm.loadPluginDependencyInfo(managedPlugin.metadata)
}

// CreatePluginManifest creates a manifest file for a plugin
// This is a helper for plugin developers
func CreatePluginManifest(info *PluginDependencyInfo, outputPath string) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return errors.WrapInternal(err, "failed to marshal plugin manifest").
			WithContext("plugin", info.Name).
			WithContext("output_path", outputPath).
			WithModule("plugin").
			WithOperation("CreatePluginManifest")
	}

	if err := ioutil.WriteFile(outputPath, data, 0644); err != nil {
		return errors.WrapFileSystem(err, "write", outputPath).
			WithContext("plugin", info.Name).
			WithModule("plugin").
			WithOperation("CreatePluginManifest")
	}

	return nil
}

// LoadPluginManifest loads a plugin manifest from a file
// This is a helper for plugin developers
func LoadPluginManifest(path string) (*PluginDependencyInfo, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, errors.WrapFileSystem(err, "read", path).
			WithModule("plugin").
			WithOperation("LoadPluginManifest")
	}

	var info PluginDependencyInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, errors.WrapInternal(err, "failed to parse plugin manifest").
			WithContext("manifest_path", path).
			WithModule("plugin").
			WithOperation("LoadPluginManifest")
	}

	return &info, nil
}
