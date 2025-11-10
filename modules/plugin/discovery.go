package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kousha/gometa/errors"
)

// DiscoveryResult holds the results of plugin discovery
type DiscoveryResult struct {
	// PluginsFound is the total number of plugins discovered
	PluginsFound int

	// ValidPlugins contains successfully validated plugin metadata
	ValidPlugins []*PluginMetadata

	// InvalidPlugins maps path to error for plugins that failed validation
	InvalidPlugins map[string]error

	// SkippedPaths contains paths that were skipped (not plugins)
	SkippedPaths []string
}

// DiscoverPlugins searches configured directories for plugin executables and metadata
func DiscoverPlugins(config *ManagerConfig) (*DiscoveryResult, error) {
	result := &DiscoveryResult{
		ValidPlugins:   make([]*PluginMetadata, 0),
		InvalidPlugins: make(map[string]error),
		SkippedPaths:   make([]string, 0),
	}

	if !config.Enabled {
		return result, nil
	}

	for _, dir := range config.PluginDirs {
		if err := discoverInDirectory(dir, config, result); err != nil {
			// Log but continue with other directories
			continue
		}
	}

	result.PluginsFound = len(result.ValidPlugins) + len(result.InvalidPlugins)
	return result, nil
}

// discoverInDirectory scans a single directory for plugins
func discoverInDirectory(dir string, config *ManagerConfig, result *DiscoveryResult) error {
	// Check if directory exists
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return errors.NewNotFound("plugin directory", dir).
				WithModule("plugin").
				WithOperation("discoverInDirectory")
		}
		return errors.WrapFileSystem(err, "stat", dir).
			WithContext("directory", dir).
			WithModule("plugin").
			WithOperation("discoverInDirectory")
	}

	if !info.IsDir() {
		return errors.NewInvalidInput("plugin path", "path is not a directory").
			WithContext("path", dir).
			WithModule("plugin").
			WithOperation("discoverInDirectory")
	}

	// Read directory entries
	entries, err := os.ReadDir(dir)
	if err != nil {
		return errors.WrapFileSystem(err, "read", dir).
			WithContext("directory", dir).
			WithModule("plugin").
			WithOperation("discoverInDirectory")
	}

	// Scan for plugin metadata files
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		// Look for .plugin.json metadata files
		if !strings.HasSuffix(entry.Name(), ".plugin.json") {
			result.SkippedPaths = append(result.SkippedPaths, entry.Name())
			continue
		}

		metadataPath := filepath.Join(dir, entry.Name())
		metadata, err := loadPluginMetadata(metadataPath)
		if err != nil {
			result.InvalidPlugins[metadataPath] = err
			continue
		}

		// Check for nil metadata (defensive programming)
		if metadata == nil {
			result.InvalidPlugins[metadataPath] = errors.NewInternal("plugin metadata is nil").
				WithContext("metadata_path", metadataPath).
				WithModule("plugin").
				WithOperation("discoverInDirectory")
			continue
		}

		// Validate plugin executable exists
		execPath := filepath.Join(dir, metadata.EntryPoint)
		if _, err := os.Stat(execPath); err != nil {
			result.InvalidPlugins[metadataPath] = errors.NewNotFound("plugin executable", execPath).
				WithContext("metadata_path", metadataPath).
				WithContext("entry_point", metadata.EntryPoint).
				WithModule("plugin").
				WithOperation("discoverInDirectory")
			continue
		}

		// Make entry point absolute
		metadata.EntryPoint = execPath

		// Check against whitelist/blacklist
		if !isPluginAllowed(metadata.Name, config) {
			result.SkippedPaths = append(result.SkippedPaths, metadataPath)
			continue
		}

		result.ValidPlugins = append(result.ValidPlugins, metadata)
	}

	return nil
}

// loadPluginMetadata reads and parses a plugin metadata file
func loadPluginMetadata(path string) (*PluginMetadata, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.WrapFileSystem(err, "read", path).
			WithContext("metadata_path", path).
			WithModule("plugin").
			WithOperation("loadPluginMetadata")
	}

	var metadata PluginMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, errors.WrapInternal(err, "failed to parse metadata JSON").
			WithContext("metadata_path", path).
			WithModule("plugin").
			WithOperation("loadPluginMetadata")
	}

	// Validate required fields
	if metadata.Name == "" {
		return nil, errors.NewInvalidInput("plugin name", "plugin name is required").
			WithContext("metadata_path", path).
			WithModule("plugin").
			WithOperation("loadPluginMetadata")
	}
	if metadata.Version == "" {
		return nil, errors.NewInvalidInput("plugin version", "plugin version is required").
			WithContext("metadata_path", path).
			WithContext("plugin_name", metadata.Name).
			WithModule("plugin").
			WithOperation("loadPluginMetadata")
	}
	if metadata.EntryPoint == "" {
		return nil, errors.NewInvalidInput("plugin entry point", "plugin entry point is required").
			WithContext("metadata_path", path).
			WithContext("plugin_name", metadata.Name).
			WithModule("plugin").
			WithOperation("loadPluginMetadata")
	}

	return &metadata, nil
}

// isPluginAllowed checks if a plugin passes whitelist/blacklist filters
func isPluginAllowed(name string, config *ManagerConfig) bool {
	// Check blacklist first
	for _, blocked := range config.BlockedPlugins {
		if name == blocked {
			return false
		}
	}

	// If whitelist is empty, allow all (except blocked)
	if len(config.AllowedPlugins) == 0 {
		return true
	}

	// Check whitelist
	for _, allowed := range config.AllowedPlugins {
		if name == allowed {
			return true
		}
	}

	return false
}

// FindPluginByName searches discovery results for a specific plugin
func (dr *DiscoveryResult) FindPluginByName(name string) *PluginMetadata {
	for _, metadata := range dr.ValidPlugins {
		if metadata.Name == name {
			return metadata
		}
	}
	return nil
}

// HasErrors returns true if any plugins failed to load
func (dr *DiscoveryResult) HasErrors() bool {
	return len(dr.InvalidPlugins) > 0
}

// GetErrorCount returns the number of plugins that failed validation
func (dr *DiscoveryResult) GetErrorCount() int {
	return len(dr.InvalidPlugins)
}

// GetValidCount returns the number of valid plugins discovered
func (dr *DiscoveryResult) GetValidCount() int {
	return len(dr.ValidPlugins)
}

// Summary returns a human-readable summary of discovery results
func (dr *DiscoveryResult) Summary() string {
	return fmt.Sprintf("Found %d plugins (%d valid, %d invalid, %d skipped)",
		dr.PluginsFound,
		len(dr.ValidPlugins),
		len(dr.InvalidPlugins),
		len(dr.SkippedPaths))
}
