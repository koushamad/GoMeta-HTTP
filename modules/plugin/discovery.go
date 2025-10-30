package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
			return fmt.Errorf("plugin directory does not exist: %s", dir)
		}
		return fmt.Errorf("failed to stat plugin directory %s: %w", dir, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("plugin path is not a directory: %s", dir)
	}

	// Read directory entries
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read plugin directory %s: %w", dir, err)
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
			result.InvalidPlugins[metadataPath] = fmt.Errorf("plugin metadata is nil")
			continue
		}

		// Validate plugin executable exists
		execPath := filepath.Join(dir, metadata.EntryPoint)
		if _, err := os.Stat(execPath); err != nil {
			result.InvalidPlugins[metadataPath] = fmt.Errorf("plugin executable not found: %s", execPath)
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
		return nil, fmt.Errorf("failed to read metadata file: %w", err)
	}

	var metadata PluginMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse metadata JSON: %w", err)
	}

	// Validate required fields
	if metadata.Name == "" {
		return nil, fmt.Errorf("plugin name is required")
	}
	if metadata.Version == "" {
		return nil, fmt.Errorf("plugin version is required")
	}
	if metadata.EntryPoint == "" {
		return nil, fmt.Errorf("plugin entry point is required")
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
