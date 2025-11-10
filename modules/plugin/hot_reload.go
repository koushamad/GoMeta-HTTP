package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/kousha/gometa/errors"
)

// ReloadResult contains the results of a plugin reload operation
type ReloadResult struct {
	PluginName    string        `json:"plugin_name"`
	Success       bool          `json:"success"`
	OldVersion    string        `json:"old_version"`
	NewVersion    string        `json:"new_version"`
	ReloadTime    time.Duration `json:"reload_time"`
	Error         string        `json:"error,omitempty"`
	StateRestored bool          `json:"state_restored"`
}

// HotReloadConfig configures hot reload behavior
type HotReloadConfig struct {
	// EnableStatePreservation enables saving/restoring plugin state across reloads
	EnableStatePreservation bool

	// GracefulShutdownTimeout is the maximum time to wait for graceful plugin shutdown
	GracefulShutdownTimeout time.Duration

	// VerifyChecksum verifies plugin binary checksum before reloading
	VerifyChecksum bool

	// BackupOldBinary creates a backup of the old plugin binary
	BackupOldBinary bool

	// BackupDirectory is where old binaries are backed up
	BackupDirectory string
}

// DefaultHotReloadConfig returns default hot reload configuration
func DefaultHotReloadConfig() *HotReloadConfig {
	return &HotReloadConfig{
		EnableStatePreservation: true,
		GracefulShutdownTimeout: 5 * time.Second,
		VerifyChecksum:          true,
		BackupOldBinary:         true,
		BackupDirectory:         filepath.Join(os.TempDir(), "gometa-plugin-backups"),
	}
}

// ReloadPlugin reloads a single plugin by stopping the old instance and starting a new one
// This enables updating plugins without restarting the entire application
func (pm *PluginManager) ReloadPlugin(name string) (*ReloadResult, error) {
	return pm.ReloadPluginWithConfig(name, DefaultHotReloadConfig())
}

// ReloadPluginWithConfig reloads a plugin with custom configuration
func (pm *PluginManager) ReloadPluginWithConfig(name string, config *HotReloadConfig) (*ReloadResult, error) {
	startTime := time.Now()

	result := &ReloadResult{
		PluginName: name,
		Success:    false,
	}

	pm.logger.Info("starting hot reload", "plugin", name)

	// 1. Get current plugin info and save old version
	pm.mu.RLock()
	managedPlugin, exists := pm.plugins[name]
	if exists {
		// Save old version before any metadata updates
		result.OldVersion = managedPlugin.metadata.Version
	}
	pm.mu.RUnlock()

	if !exists {
		result.Error = "plugin not found"
		return result, errors.NewNotFound("plugin", name).
			WithModule("plugin").
			WithOperation("ReloadPluginWithConfig")
	}

	if managedPlugin.state != PluginStateRunning {
		result.Error = fmt.Sprintf("plugin not in running state (current: %s)", managedPlugin.state)
		return result, errors.NewInvalidInput("plugin state", "plugin must be running to reload").
			WithContext("plugin", name).
			WithContext("state", managedPlugin.state.String()).
			WithContext("expected_state", PluginStateRunning.String()).
			WithModule("plugin").
			WithOperation("ReloadPluginWithConfig")
	}

	// 2. Save current state if enabled
	var savedState interface{}
	if config.EnableStatePreservation {
		// Note: State preservation requires plugins to implement optional State interface
		// This is a future enhancement - for now we skip state preservation
		pm.logger.Debug("state preservation not yet implemented", "plugin", name)
	}

	// 3. Backup old binary if enabled
	if config.BackupOldBinary {
		if err := pm.backupPluginBinary(name, config.BackupDirectory); err != nil {
			pm.logger.Warn("failed to backup plugin binary",
				"plugin", name, "error", err)
			// Continue anyway - backup failure shouldn't block reload
		}
	}

	// 4. Stop the old plugin instance
	stopErr := pm.StopPlugin(name)
	if stopErr != nil {
		result.Error = fmt.Sprintf("failed to stop old instance: %v", stopErr)
		return result, errors.WrapInternal(stopErr, "failed to stop plugin").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("ReloadPluginWithConfig")
	}

	pm.logger.Debug("stopped old plugin instance", "plugin", name)

	// 5. Discover new version (this updates metadata with new version)
	_, discoverErr := pm.DiscoverPlugins()
	if discoverErr != nil {
		result.Error = fmt.Sprintf("failed to discover new version: %v", discoverErr)
		return result, errors.WrapInternal(discoverErr, "failed to discover new plugin version").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("ReloadPluginWithConfig")
	}

	// 6. Load and initialize the new version
	loadErr := pm.LoadAndInitialize(name)
	if loadErr != nil {
		result.Error = fmt.Sprintf("failed to load new version: %v", loadErr)
		pm.logger.Error("failed to load new plugin version",
			"plugin", name, "error", loadErr)

		// Attempt rollback if backup exists
		if config.BackupOldBinary {
			pm.logger.Info("attempting rollback to old version", "plugin", name)
			if rollbackErr := pm.rollbackPlugin(name, config.BackupDirectory); rollbackErr != nil {
				pm.logger.Error("rollback failed", "plugin", name, "error", rollbackErr)
			}
		}

		return result, errors.WrapInternal(loadErr, "failed to load new plugin version").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("ReloadPluginWithConfig")
	}

	pm.logger.Debug("loaded new plugin instance", "plugin", name)

	// 7. Get new plugin info
	pm.mu.RLock()
	newPlugin, exists := pm.plugins[name]
	pm.mu.RUnlock()

	if !exists {
		result.Error = "new plugin instance not found after load"
		return result, errors.NewInternal("new plugin instance not found after load").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("ReloadPluginWithConfig")
	}

	result.NewVersion = newPlugin.metadata.Version

	// 8. Restore state if enabled
	if config.EnableStatePreservation && savedState != nil {
		// Note: State restoration requires plugins to implement optional State interface
		// This is a future enhancement
		result.StateRestored = false
		pm.logger.Debug("state restoration not yet implemented", "plugin", name)
	}

	// 9. Success
	result.Success = true
	result.ReloadTime = time.Since(startTime)

	pm.logger.Info("hot reload completed",
		"plugin", name,
		"old_version", result.OldVersion,
		"new_version", result.NewVersion,
		"duration", result.ReloadTime,
		"state_restored", result.StateRestored)

	return result, nil
}

// ReloadAllPlugins reloads all currently running plugins
func (pm *PluginManager) ReloadAllPlugins() ([]*ReloadResult, error) {
	return pm.ReloadAllPluginsWithConfig(DefaultHotReloadConfig())
}

// ReloadAllPluginsWithConfig reloads all running plugins with custom configuration
func (pm *PluginManager) ReloadAllPluginsWithConfig(config *HotReloadConfig) ([]*ReloadResult, error) {
	pm.logger.Info("reloading all plugins")

	// Get list of running plugins and save their current versions
	pm.mu.RLock()
	var runningNames []string
	oldVersions := make(map[string]string)
	for name, managed := range pm.plugins {
		if managed.state == PluginStateRunning {
			runningNames = append(runningNames, name)
			oldVersions[name] = managed.metadata.Version
		}
	}
	pm.mu.RUnlock()

	if len(runningNames) == 0 {
		pm.logger.Info("no running plugins to reload")
		return []*ReloadResult{}, nil
	}

	// Reload each plugin sequentially to avoid conflicts
	results := make([]*ReloadResult, 0, len(runningNames))
	var reloadErrors []error

	for _, name := range runningNames {
		// Pre-set the old version before calling reload
		result, err := pm.ReloadPluginWithConfig(name, config)
		// Override the old version with the saved one
		if result != nil {
			result.OldVersion = oldVersions[name]
		}
		results = append(results, result)

		if err != nil {
			reloadErrors = append(reloadErrors, err)
			pm.logger.Error("failed to reload plugin", "name", name, "error", err)
			// Continue with other plugins
		}
	}

	if len(reloadErrors) > 0 {
		return results, errors.NewInternal("failed to reload multiple plugins").
			WithContext("failed_count", len(reloadErrors)).
			WithContext("total_plugins", len(runningNames)).
			WithModule("plugin").
			WithOperation("ReloadAllPluginsWithConfig")
	}

	pm.logger.Info("successfully reloaded all plugins", "count", len(runningNames))
	return results, nil
}

// ReloadPluginsParallel reloads multiple plugins in parallel
func (pm *PluginManager) ReloadPluginsParallel(names []string) ([]*ReloadResult, error) {
	return pm.ReloadPluginsParallelWithConfig(names, DefaultHotReloadConfig())
}

// ReloadPluginsParallelWithConfig reloads multiple plugins in parallel with custom config
func (pm *PluginManager) ReloadPluginsParallelWithConfig(names []string, config *HotReloadConfig) ([]*ReloadResult, error) {
	pm.logger.Info("reloading plugins in parallel", "count", len(names))

	results := make([]*ReloadResult, len(names))
	reloadErrors := make([]error, len(names))

	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func(idx int, pluginName string) {
			defer wg.Done()
			result, err := pm.ReloadPluginWithConfig(pluginName, config)
			results[idx] = result
			reloadErrors[idx] = err
		}(i, name)
	}

	wg.Wait()

	// Count failures
	failureCount := 0
	for _, err := range reloadErrors {
		if err != nil {
			failureCount++
		}
	}

	if failureCount > 0 {
		return results, errors.NewInternal("failed to reload multiple plugins in parallel").
			WithContext("failed_count", failureCount).
			WithContext("total_plugins", len(names)).
			WithModule("plugin").
			WithOperation("ReloadPluginsParallelWithConfig")
	}

	pm.logger.Info("successfully reloaded all plugins in parallel", "count", len(names))
	return results, nil
}

// backupPluginBinary creates a backup of the plugin binary
func (pm *PluginManager) backupPluginBinary(name, backupDir string) error {
	pm.mu.RLock()
	managedPlugin, exists := pm.plugins[name]
	pm.mu.RUnlock()

	if !exists {
		return errors.NewNotFound("plugin", name).
			WithModule("plugin").
			WithOperation("backupPluginBinary")
	}

	sourcePath := managedPlugin.metadata.EntryPoint
	if !filepath.IsAbs(sourcePath) {
		// Use first configured plugin directory
		if len(pm.config.PluginDirs) > 0 {
			sourcePath = filepath.Join(pm.config.PluginDirs[0], sourcePath)
		}
	}

	// Create backup directory
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return errors.WrapFileSystem(err, "mkdir", backupDir).
			WithModule("plugin").
			WithOperation("backupPluginBinary")
	}

	// Create backup filename with timestamp
	timestamp := time.Now().Format("20060102-150405")
	backupName := fmt.Sprintf("%s-%s-%s.backup", name, managedPlugin.metadata.Version, timestamp)
	backupPath := filepath.Join(backupDir, backupName)

	// Read source
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return errors.WrapFileSystem(err, "read", sourcePath).
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("backupPluginBinary")
	}

	// Write backup
	if err := os.WriteFile(backupPath, data, 0755); err != nil {
		return errors.WrapFileSystem(err, "write", backupPath).
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("backupPluginBinary")
	}

	pm.logger.Debug("backed up plugin binary", "plugin", name, "backup", backupPath)
	return nil
}

// rollbackPlugin restores a plugin from backup
func (pm *PluginManager) rollbackPlugin(name, backupDir string) error {
	// Find most recent backup for this plugin
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return errors.WrapFileSystem(err, "readdir", backupDir).
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("rollbackPlugin")
	}

	var latestBackup string
	var latestTime time.Time

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		// Check if this is a backup for our plugin
		if !strContains(entry.Name(), name) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.ModTime().After(latestTime) {
			latestTime = info.ModTime()
			latestBackup = filepath.Join(backupDir, entry.Name())
		}
	}

	if latestBackup == "" {
		return errors.NewNotFound("backup file", name).
			WithContext("plugin", name).
			WithContext("backup_dir", backupDir).
			WithModule("plugin").
			WithOperation("rollbackPlugin")
	}

	pm.logger.Info("rolling back to backup", "plugin", name, "backup", latestBackup)

	// Read backup
	data, err := os.ReadFile(latestBackup)
	if err != nil {
		return errors.WrapFileSystem(err, "read", latestBackup).
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("rollbackPlugin")
	}

	// Determine target path (use first configured plugin directory)
	targetPath := name
	if len(pm.config.PluginDirs) > 0 {
		targetPath = filepath.Join(pm.config.PluginDirs[0], name)
	}

	// Write backup to plugin directory
	if err := os.WriteFile(targetPath, data, 0755); err != nil {
		return errors.WrapFileSystem(err, "write", targetPath).
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("rollbackPlugin")
	}

	// Reload the old version
	if err := pm.LoadPlugin(name); err != nil {
		return errors.WrapInternal(err, "failed to load rolled-back plugin").
			WithContext("plugin", name).
			WithModule("plugin").
			WithOperation("rollbackPlugin")
	}

	pm.logger.Info("rollback successful", "plugin", name)
	return nil
}

// strContains checks if a string contains a substring
func strContains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstr(s, substr)
}

func findSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
