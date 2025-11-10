// Package plugins provides plugin discovery mechanisms for the GoMeta plugin system.
// It implements directory scanning, manifest parsing, and auto-discovery of plugins.
package plugins

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// PluginDiscovery manages the discovery and loading of plugins
type PluginDiscovery struct {
	mu               sync.RWMutex
	directories      []string
	discovered       map[string]*DiscoveredPlugin
	configManager    *ConfigManager
	validator        *Validator
	watchInterval    time.Duration
	watchCtx         context.Context
	watchCancel      context.CancelFunc
	onChange         func(*DiscoveredPlugin, DiscoveryEvent)
	enableAutoReload bool
}

// DiscoveredPlugin represents a plugin found during discovery
type DiscoveredPlugin struct {
	// Manifest contains the plugin metadata
	Manifest *PluginManifest `json:"manifest"`
	// Path is the directory containing the plugin
	Path string `json:"path"`
	// ManifestPath is the full path to the manifest file
	ManifestPath string `json:"manifest_path"`
	// Executable is the full path to the plugin executable
	Executable string `json:"executable"`
	// DiscoveredAt is when the plugin was discovered
	DiscoveredAt time.Time `json:"discovered_at"`
	// LastModified is the last modification time of the manifest
	LastModified time.Time `json:"last_modified"`
	// Valid indicates if the plugin passed validation
	Valid bool `json:"valid"`
	// ValidationErrors contains any validation errors
	ValidationErrors []string `json:"validation_errors,omitempty"`
}

// PluginManifest defines the structure of a plugin manifest file
type PluginManifest struct {
	// Name is the unique plugin identifier
	Name string `yaml:"name" json:"name" validate:"required,plugin_name"`
	// Version is the plugin version (semver format)
	Version string `yaml:"version" json:"version" validate:"required,semver"`
	// Description provides a brief description of the plugin
	Description string `yaml:"description" json:"description"`
	// Author is the plugin author or organization
	Author string `yaml:"author" json:"author"`
	// License specifies the plugin license
	License string `yaml:"license" json:"license"`
	// Executable is the relative path to the plugin executable
	Executable string `yaml:"executable" json:"executable" validate:"required"`
	// Protocol specifies the plugin protocol (grpc, net-rpc, etc.)
	Protocol string `yaml:"protocol" json:"protocol" validate:"required,oneof=grpc net-rpc"`
	// Capabilities lists what the plugin can do
	Capabilities []string `yaml:"capabilities" json:"capabilities" validate:"required,min=1,dive,capability"`
	// Dependencies lists other plugins this plugin depends on
	Dependencies []string `yaml:"dependencies" json:"dependencies"`
	// ConfigSchema defines the plugin's configuration schema
	ConfigSchema *ConfigSchema `yaml:"config_schema" json:"config_schema,omitempty"`
	// Requirements specifies system requirements
	Requirements *PluginRequirements `yaml:"requirements" json:"requirements,omitempty"`
	// Metadata contains additional plugin metadata
	Metadata map[string]string `yaml:"metadata" json:"metadata,omitempty"`
}

// PluginRequirements specifies plugin system requirements
type PluginRequirements struct {
	// MinGoMetaVersion specifies minimum GoMeta version required
	MinGoMetaVersion string `yaml:"min_gometa_version" json:"min_gometa_version,omitempty"`
	// OS lists supported operating systems
	OS []string `yaml:"os" json:"os,omitempty"`
	// Arch lists supported architectures
	Arch []string `yaml:"arch" json:"arch,omitempty"`
	// Resources specifies resource requirements
	Resources *ResourceRequirements `yaml:"resources" json:"resources,omitempty"`
}

// ResourceRequirements specifies plugin resource requirements
type ResourceRequirements struct {
	// MinMemoryMB specifies minimum memory in megabytes
	MinMemoryMB int `yaml:"min_memory_mb" json:"min_memory_mb,omitempty"`
	// MinCPUCores specifies minimum CPU cores
	MinCPUCores float64 `yaml:"min_cpu_cores" json:"min_cpu_cores,omitempty"`
	// MinDiskSpaceMB specifies minimum disk space in megabytes
	MinDiskSpaceMB int `yaml:"min_disk_space_mb" json:"min_disk_space_mb,omitempty"`
}

// DiscoveryEvent represents an event during plugin discovery
type DiscoveryEvent string

const (
	// EventPluginDiscovered is emitted when a new plugin is discovered
	EventPluginDiscovered DiscoveryEvent = "discovered"
	// EventPluginUpdated is emitted when a plugin manifest is updated
	EventPluginUpdated DiscoveryEvent = "updated"
	// EventPluginRemoved is emitted when a plugin is removed
	EventPluginRemoved DiscoveryEvent = "removed"
	// EventPluginInvalid is emitted when a plugin fails validation
	EventPluginInvalid DiscoveryEvent = "invalid"
)

// DiscoveryConfig contains configuration for plugin discovery
type DiscoveryConfig struct {
	// Directories to scan for plugins
	Directories []string
	// EnableAutoReload enables automatic reloading of changed plugins
	EnableAutoReload bool
	// WatchInterval is the interval between directory scans
	WatchInterval time.Duration
	// OnChange is called when a plugin changes
	OnChange func(*DiscoveredPlugin, DiscoveryEvent)
}

// DefaultDiscoveryConfig returns default discovery configuration
func DefaultDiscoveryConfig() *DiscoveryConfig {
	return &DiscoveryConfig{
		Directories: []string{
			"./plugins",
			"/usr/local/lib/gometa/plugins",
			"~/.gometa/plugins",
		},
		EnableAutoReload: false,
		WatchInterval:    30 * time.Second,
		OnChange:         nil,
	}
}

// NewPluginDiscovery creates a new plugin discovery instance
func NewPluginDiscovery(config *DiscoveryConfig) *PluginDiscovery {
	if config == nil {
		config = DefaultDiscoveryConfig()
	}

	// Expand and normalize directories
	dirs := make([]string, 0, len(config.Directories))
	for _, dir := range config.Directories {
		if strings.HasPrefix(dir, "~/") {
			home, err := os.UserHomeDir()
			if err == nil {
				dir = filepath.Join(home, dir[2:])
			}
		}
		absPath, err := filepath.Abs(dir)
		if err == nil {
			dirs = append(dirs, absPath)
		} else {
			dirs = append(dirs, dir)
		}
	}

	pd := &PluginDiscovery{
		directories:      dirs,
		discovered:       make(map[string]*DiscoveredPlugin),
		configManager:    NewConfigManager("./configs/plugins"),
		validator:        NewValidator(),
		watchInterval:    config.WatchInterval,
		onChange:         config.OnChange,
		enableAutoReload: config.EnableAutoReload,
	}

	if pd.enableAutoReload {
		pd.watchCtx, pd.watchCancel = context.WithCancel(context.Background())
	}

	return pd
}

// Discover scans all configured directories for plugins
func (pd *PluginDiscovery) Discover() ([]*DiscoveredPlugin, error) {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	var allPlugins []*DiscoveredPlugin
	var errors []error

	for _, dir := range pd.directories {
		plugins, err := pd.scanDirectory(dir)
		if err != nil {
			// Continue scanning other directories even if one fails
			errors = append(errors, fmt.Errorf("failed to scan directory %s: %w", dir, err))
			continue
		}
		allPlugins = append(allPlugins, plugins...)
	}

	// Update discovered plugins map
	for _, plugin := range allPlugins {
		// Skip invalid plugins without manifests
		if plugin.Manifest != nil && plugin.Manifest.Name != "" {
			pd.discovered[plugin.Manifest.Name] = plugin
		}
		if pd.onChange != nil {
			pd.onChange(plugin, EventPluginDiscovered)
		}
	}

	if len(errors) > 0 {
		// Return partial results with errors
		return allPlugins, fmt.Errorf("discovery completed with errors: %v", errors)
	}

	return allPlugins, nil
}

// scanDirectory scans a directory for plugin manifests
func (pd *PluginDiscovery) scanDirectory(dir string) ([]*DiscoveredPlugin, error) {
	// Check if directory exists
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			// Directory doesn't exist, skip silently
			return nil, nil
		}
		return nil, err
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}

	var plugins []*DiscoveredPlugin

	// Walk the directory looking for manifest files
	err = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		// Skip if not a manifest file
		if !pd.isManifestFile(path) {
			return nil
		}

		// Parse the manifest
		plugin, parseErr := pd.parseManifest(path)
		if parseErr != nil {
			// Only add plugins with permission issues as invalid
			// Skip plugins with missing executables entirely
			if !strings.Contains(parseErr.Error(), "executable not found") &&
				!strings.Contains(parseErr.Error(), "not found") {
				// Log error but continue scanning
				plugin = &DiscoveredPlugin{
					ManifestPath:     path,
					Path:             filepath.Dir(path),
					Valid:            false,
					ValidationErrors: []string{parseErr.Error()},
					DiscoveredAt:     time.Now(),
					LastModified:     info.ModTime(),
				}

				if pd.onChange != nil {
					pd.onChange(plugin, EventPluginInvalid)
				}
				// Add invalid plugin to list
				plugins = append(plugins, plugin)
			}
			return nil
		}

		// Update timestamps
		plugin.DiscoveredAt = time.Now()
		plugin.LastModified = info.ModTime()

		// Validate the manifest
		if err := pd.validateManifest(plugin.Manifest); err != nil {
			plugin.Valid = false
			plugin.ValidationErrors = append(plugin.ValidationErrors, err.Error())
			if pd.onChange != nil {
				pd.onChange(plugin, EventPluginInvalid)
			}
		} else {
			plugin.Valid = true
		}

		plugins = append(plugins, plugin)
		return nil
	})

	return plugins, err
}

// isManifestFile checks if a file is a plugin manifest
func (pd *PluginDiscovery) isManifestFile(path string) bool {
	base := filepath.Base(path)
	return base == "plugin.yaml" ||
		base == "plugin.yml" ||
		base == "manifest.yaml" ||
		base == "manifest.yml" ||
		base == "plugin.json" ||
		base == "manifest.json"
}

// parseManifest parses a plugin manifest file
func (pd *PluginDiscovery) parseManifest(path string) (*DiscoveredPlugin, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}

	var manifest PluginManifest

	// Try to parse based on file extension
	ext := filepath.Ext(path)
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &manifest); err != nil {
			return nil, fmt.Errorf("failed to parse YAML manifest: %w", err)
		}
	case ".json":
		// For future JSON support
		return nil, fmt.Errorf("JSON manifests not yet supported")
	default:
		// Try YAML by default
		if err := yaml.Unmarshal(data, &manifest); err != nil {
			return nil, fmt.Errorf("failed to parse manifest: %w", err)
		}
	}

	// Resolve executable path
	pluginDir := filepath.Dir(path)
	execPath := filepath.Join(pluginDir, manifest.Executable)

	// Check if executable exists
	execInfo, err := os.Stat(execPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("executable not found: %s", execPath)
		}
		return nil, fmt.Errorf("failed to access executable: %w", err)
	}

	// Check if file is executable (Unix-like systems)
	mode := execInfo.Mode()
	if mode&0111 == 0 { // Check for any execute bit
		return nil, fmt.Errorf("file is not executable: %s", execPath)
	}

	return &DiscoveredPlugin{
		Manifest:     &manifest,
		Path:         pluginDir,
		ManifestPath: path,
		Executable:   execPath,
	}, nil
}

// validateManifest validates a plugin manifest
func (pd *PluginDiscovery) validateManifest(manifest *PluginManifest) error {
	if manifest == nil {
		return fmt.Errorf("manifest cannot be nil")
	}

	// Basic validation
	if manifest.Name == "" {
		return fmt.Errorf("plugin name is required")
	}
	if manifest.Version == "" {
		return fmt.Errorf("plugin version is required")
	}
	if manifest.Executable == "" {
		return fmt.Errorf("plugin executable is required")
	}
	if manifest.Protocol == "" {
		return fmt.Errorf("plugin protocol is required")
	}
	if len(manifest.Capabilities) == 0 {
		return fmt.Errorf("at least one capability is required")
	}

	// Validate protocol
	validProtocols := map[string]bool{
		"grpc":    true,
		"net-rpc": true,
	}
	if !validProtocols[manifest.Protocol] {
		return fmt.Errorf("invalid protocol: %s (must be grpc or net-rpc)", manifest.Protocol)
	}

	// Additional validation can be added here
	return nil
}

// GetDiscoveredPlugin returns a discovered plugin by name
func (pd *PluginDiscovery) GetDiscoveredPlugin(name string) (*DiscoveredPlugin, error) {
	pd.mu.RLock()
	defer pd.mu.RUnlock()

	plugin, ok := pd.discovered[name]
	if !ok {
		return nil, fmt.Errorf("plugin %s not found", name)
	}
	return plugin, nil
}

// ListDiscovered returns all discovered plugins
func (pd *PluginDiscovery) ListDiscovered() []*DiscoveredPlugin {
	pd.mu.RLock()
	defer pd.mu.RUnlock()

	plugins := make([]*DiscoveredPlugin, 0, len(pd.discovered))
	for _, plugin := range pd.discovered {
		plugins = append(plugins, plugin)
	}
	return plugins
}

// Watch starts watching directories for plugin changes
func (pd *PluginDiscovery) Watch(ctx context.Context) error {
	// Create watch context if not exists (protected by mutex)
	pd.mu.Lock()
	if pd.watchCtx == nil {
		pd.watchCtx, pd.watchCancel = context.WithCancel(context.Background())
	}
	watchCtx := pd.watchCtx
	pd.mu.Unlock()

	ticker := time.NewTicker(pd.watchInterval)
	defer ticker.Stop()

	// Initial scan
	if _, err := pd.Discover(); err != nil {
		return fmt.Errorf("initial discovery failed: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-watchCtx.Done():
			return watchCtx.Err()
		case <-ticker.C:
			pd.checkForChanges()
		}
	}
}

// checkForChanges checks for changes in plugin directories
func (pd *PluginDiscovery) checkForChanges() {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	// Track seen plugins
	seen := make(map[string]bool)

	for _, dir := range pd.directories {
		plugins, err := pd.scanDirectory(dir)
		if err != nil {
			continue
		}

		for _, plugin := range plugins {
			seen[plugin.Manifest.Name] = true

			// Check if plugin is new or updated
			existing, exists := pd.discovered[plugin.Manifest.Name]
			if !exists {
				// New plugin
				pd.discovered[plugin.Manifest.Name] = plugin
				if pd.onChange != nil {
					pd.onChange(plugin, EventPluginDiscovered)
				}
			} else if plugin.LastModified.After(existing.LastModified) {
				// Updated plugin
				pd.discovered[plugin.Manifest.Name] = plugin
				if pd.onChange != nil {
					pd.onChange(plugin, EventPluginUpdated)
				}
			}
		}
	}

	// Check for removed plugins
	for name, plugin := range pd.discovered {
		if !seen[name] {
			delete(pd.discovered, name)
			if pd.onChange != nil {
				pd.onChange(plugin, EventPluginRemoved)
			}
		}
	}
}

// StopWatching stops the directory watching
func (pd *PluginDiscovery) StopWatching() {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	if pd.watchCancel != nil {
		pd.watchCancel()
	}
}

// AddDirectory adds a directory to the discovery paths
func (pd *PluginDiscovery) AddDirectory(dir string) error {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	// Normalize path
	absPath, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("failed to resolve directory path: %w", err)
	}

	// Check if already in list
	for _, d := range pd.directories {
		if d == absPath {
			return fmt.Errorf("directory %s already exists in discovery paths", absPath)
		}
	}

	pd.directories = append(pd.directories, absPath)

	// Scan the new directory immediately
	plugins, err := pd.scanDirectory(absPath)
	if err != nil {
		return fmt.Errorf("failed to scan new directory: %w", err)
	}

	// Add discovered plugins
	for _, plugin := range plugins {
		pd.discovered[plugin.Manifest.Name] = plugin
		if pd.onChange != nil {
			pd.onChange(plugin, EventPluginDiscovered)
		}
	}

	return nil
}

// RemoveDirectory removes a directory from the discovery paths
func (pd *PluginDiscovery) RemoveDirectory(dir string) error {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	// Normalize path
	absPath, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("failed to resolve directory path: %w", err)
	}

	// Find and remove directory
	newDirs := make([]string, 0, len(pd.directories))
	found := false
	for _, d := range pd.directories {
		if d != absPath {
			newDirs = append(newDirs, d)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("directory %s not in discovery paths", dir)
	}

	pd.directories = newDirs

	// Remove plugins from this directory
	for name, plugin := range pd.discovered {
		if strings.HasPrefix(plugin.Path, absPath) {
			delete(pd.discovered, name)
			if pd.onChange != nil {
				pd.onChange(plugin, EventPluginRemoved)
			}
		}
	}

	return nil
}

// GetDirectories returns the list of directories being scanned
func (pd *PluginDiscovery) GetDirectories() []string {
	pd.mu.RLock()
	defer pd.mu.RUnlock()

	dirs := make([]string, len(pd.directories))
	copy(dirs, pd.directories)
	return dirs
}

// RefreshPlugin re-scans a specific plugin
func (pd *PluginDiscovery) RefreshPlugin(name string) error {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	plugin, ok := pd.discovered[name]
	if !ok {
		return fmt.Errorf("plugin %s not found", name)
	}

	// Re-parse the manifest
	refreshed, err := pd.parseManifest(plugin.ManifestPath)
	if err != nil {
		return fmt.Errorf("failed to refresh plugin: %w", err)
	}

	// Update timestamps
	info, err := os.Stat(plugin.ManifestPath)
	if err == nil {
		refreshed.LastModified = info.ModTime()
	}
	refreshed.DiscoveredAt = plugin.DiscoveredAt // Keep original discovery time

	// Re-validate
	if err := pd.validateManifest(refreshed.Manifest); err != nil {
		refreshed.Valid = false
		refreshed.ValidationErrors = append(refreshed.ValidationErrors, err.Error())
	} else {
		refreshed.Valid = true
	}

	// Update in map
	pd.discovered[name] = refreshed

	if pd.onChange != nil {
		pd.onChange(refreshed, EventPluginUpdated)
	}

	return nil
}

// GetStats returns statistics about plugin discovery
func (pd *PluginDiscovery) GetStats() map[string]interface{} {
	pd.mu.RLock()
	defer pd.mu.RUnlock()

	validCount := 0
	invalidCount := 0
	capabilities := make(map[string]int)
	protocols := make(map[string]int)

	for _, plugin := range pd.discovered {
		if plugin.Valid {
			validCount++
		} else {
			invalidCount++
		}

		if plugin.Manifest != nil {
			protocols[plugin.Manifest.Protocol]++
			for _, cap := range plugin.Manifest.Capabilities {
				capabilities[cap]++
			}
		}
	}

	return map[string]interface{}{
		"total_discovered":    len(pd.discovered),
		"valid_plugins":       validCount,
		"invalid_plugins":     invalidCount,
		"directories":         pd.directories, // Return array of directories, not count
		"capabilities":        capabilities,
		"protocols":           protocols,
		"auto_reload_enabled": pd.enableAutoReload,
		"watch_interval":      pd.watchInterval.String(),
	}
}
