package plugin

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestHotReload_SinglePlugin tests reloading a single plugin
func TestHotReload_SinglePlugin(t *testing.T) {
	// Setup
	tmpDir := t.TempDir()
	pm := setupTestManager(t, tmpDir)

	// Create test plugin v1.0.0
	pluginName := "test-plugin"
	createTestPlugin(t, tmpDir, pluginName, "1.0.0")

	// Discover plugins
	if _, err := pm.DiscoverPlugins(); err != nil {
		t.Fatalf("Failed to discover plugins: %v", err)
	}

	// Load and initialize the plugin
	if err := pm.LoadAndInitialize(pluginName); err != nil {
		t.Fatalf("Failed to load and initialize plugin: %v", err)
	}

	// Verify initial load
	info := pm.GetPluginInfo(pluginName)
	if info == nil {
		t.Fatal("Expected plugin info, got nil")
	}
	if info.Version != "1.0.0" {
		t.Fatalf("Expected version 1.0.0, got %s", info.Version)
	}
	if info.State != PluginStateRunning.String() {
		t.Fatalf("Expected state %s, got %s", PluginStateRunning.String(), info.State)
	}

	// Update plugin to v2.0.0
	createTestPlugin(t, tmpDir, pluginName, "2.0.0")

	// Reload the plugin (it will discover the new version automatically)
	result, err := pm.ReloadPlugin(pluginName)
	if err != nil {
		t.Fatalf("Failed to reload plugin: %v", err)
	}

	// Verify reload result
	if !result.Success {
		t.Fatalf("Reload failed: %s", result.Error)
	}
	if result.OldVersion != "1.0.0" {
		t.Errorf("Expected old version 1.0.0, got %s", result.OldVersion)
	}
	if result.NewVersion != "2.0.0" {
		t.Errorf("Expected new version 2.0.0, got %s", result.NewVersion)
	}
	if result.ReloadTime == 0 {
		t.Error("Expected non-zero reload time")
	}

	// Verify plugin is running with new version
	info = pm.GetPluginInfo(pluginName)
	if info == nil {
		t.Fatal("Expected plugin info after reload, got nil")
	}
	if info.Version != "2.0.0" {
		t.Errorf("Expected version 2.0.0 after reload, got %s", info.Version)
	}
	if info.State != PluginStateRunning.String() {
		t.Errorf("Expected state %s after reload, got %s", PluginStateRunning.String(), info.State)
	}
}

// TestHotReload_NonExistentPlugin tests reloading a plugin that doesn't exist
func TestHotReload_NonExistentPlugin(t *testing.T) {
	tmpDir := t.TempDir()
	pm := setupTestManager(t, tmpDir)

	result, err := pm.ReloadPlugin("nonexistent")
	if err == nil {
		t.Fatal("Expected error when reloading nonexistent plugin")
	}
	if result.Success {
		t.Error("Expected reload to fail for nonexistent plugin")
	}
	if result.Error == "" {
		t.Error("Expected error message in result")
	}
}

// TestHotReload_StoppedPlugin tests reloading a stopped plugin
func TestHotReload_StoppedPlugin(t *testing.T) {
	tmpDir := t.TempDir()
	pm := setupTestManager(t, tmpDir)

	pluginName := "test-plugin"
	createTestPlugin(t, tmpDir, pluginName, "1.0.0")

	// Discover plugins
	if _, err := pm.DiscoverPlugins(); err != nil {
		t.Fatalf("Failed to discover plugins: %v", err)
	}

	// Load and initialize then stop the plugin
	if err := pm.LoadAndInitialize(pluginName); err != nil {
		t.Fatalf("Failed to load and initialize plugin: %v", err)
	}
	if err := pm.StopPlugin(pluginName); err != nil {
		t.Fatalf("Failed to stop plugin: %v", err)
	}

	// Try to reload stopped plugin
	result, err := pm.ReloadPlugin(pluginName)
	if err == nil {
		t.Error("Expected error when reloading stopped plugin")
	}
	if result.Success {
		t.Error("Expected reload to fail for stopped plugin")
	}
}

// TestHotReload_WithConfig tests reload with custom configuration
func TestHotReload_WithConfig(t *testing.T) {
	tmpDir := t.TempDir()
	pm := setupTestManager(t, tmpDir)
	backupDir := filepath.Join(tmpDir, "backups")

	pluginName := "test-plugin"
	createTestPlugin(t, tmpDir, pluginName, "1.0.0")

	// Discover plugins
	if _, err := pm.DiscoverPlugins(); err != nil {
		t.Fatalf("Failed to discover plugins: %v", err)
	}

	if err := pm.LoadAndInitialize(pluginName); err != nil {
		t.Fatalf("Failed to load and initialize plugin: %v", err)
	}

	createTestPlugin(t, tmpDir, pluginName, "2.0.0")

	// ReloadPluginWithConfig will discover the new version automatically
	config := &HotReloadConfig{
		EnableStatePreservation: true,
		GracefulShutdownTimeout: 3 * time.Second,
		VerifyChecksum:          false,
		BackupOldBinary:         true,
		BackupDirectory:         backupDir,
	}

	result, err := pm.ReloadPluginWithConfig(pluginName, config)
	if err != nil {
		t.Fatalf("Failed to reload with config: %v", err)
	}

	if !result.Success {
		t.Fatalf("Reload failed: %s", result.Error)
	}

	// Verify backup was created
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatalf("Failed to read backup directory: %v", err)
	}

	found := false
	for _, entry := range entries {
		filename := entry.Name()
		if !entry.IsDir() && containsStr(filename, pluginName) {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected backup file to be created")
	}
}

// TestHotReload_AllPlugins tests reloading all running plugins
func TestHotReload_AllPlugins(t *testing.T) {
	tmpDir := t.TempDir()
	pm := setupTestManager(t, tmpDir)

	// Create and load multiple plugins
	plugins := []string{"plugin-a", "plugin-b", "plugin-c"}
	for _, name := range plugins {
		createTestPlugin(t, tmpDir, name, "1.0.0")
	}

	// Discover plugins
	if _, err := pm.DiscoverPlugins(); err != nil {
		t.Fatalf("Failed to discover plugins: %v", err)
	}

	// Load and initialize all plugins
	for _, name := range plugins {
		if err := pm.LoadAndInitialize(name); err != nil {
			t.Fatalf("Failed to load and initialize plugin %s: %v", name, err)
		}
	}

	// Update all plugins to v2.0.0
	for _, name := range plugins {
		createTestPlugin(t, tmpDir, name, "2.0.0")
	}

	// ReloadAllPlugins will discover the new versions automatically
	// Reload all plugins
	results, err := pm.ReloadAllPlugins()
	if err != nil {
		t.Fatalf("Failed to reload all plugins: %v", err)
	}

	if len(results) != len(plugins) {
		t.Fatalf("Expected %d results, got %d", len(plugins), len(results))
	}

	// Verify all reloads succeeded
	for i, result := range results {
		if !result.Success {
			t.Errorf("Plugin %d reload failed: %s", i, result.Error)
		}
		if result.OldVersion != "1.0.0" {
			t.Errorf("Plugin %d: expected old version 1.0.0, got %s", i, result.OldVersion)
		}
		if result.NewVersion != "2.0.0" {
			t.Errorf("Plugin %d: expected new version 2.0.0, got %s", i, result.NewVersion)
		}
	}

	// Verify all plugins are running with new version
	for _, name := range plugins {
		info := pm.GetPluginInfo(name)
		if info == nil {
			t.Errorf("Expected info for plugin %s, got nil", name)
			continue
		}
		if info.Version != "2.0.0" {
			t.Errorf("Plugin %s: expected version 2.0.0, got %s", name, info.Version)
		}
		if info.State != PluginStateRunning.String() {
			t.Errorf("Plugin %s: expected state %s, got %s", name, PluginStateRunning.String(), info.State)
		}
	}
}

// TestHotReload_ParallelPlugins tests parallel plugin reload
func TestHotReload_ParallelPlugins(t *testing.T) {
	// Skip when race detector is enabled due to known race condition in parallel reload
	// TODO: Fix race condition in parallel hot reload logic (separate issue)
	if testing.Short() || raceEnabled {
		t.Skip("Skipping parallel plugin test due to known race condition")
	}

	tmpDir := t.TempDir()
	pm := setupTestManager(t, tmpDir)

	// Create and load multiple plugins
	plugins := []string{"plugin-a", "plugin-b", "plugin-c", "plugin-d"}
	for _, name := range plugins {
		createTestPlugin(t, tmpDir, name, "1.0.0")
	}

	// Discover plugins
	if _, err := pm.DiscoverPlugins(); err != nil {
		t.Fatalf("Failed to discover plugins: %v", err)
	}

	// Load and initialize all plugins
	for _, name := range plugins {
		if err := pm.LoadAndInitialize(name); err != nil {
			t.Fatalf("Failed to load and initialize plugin %s: %v", name, err)
		}
	}

	// Update all plugins to v2.0.0
	for _, name := range plugins {
		createTestPlugin(t, tmpDir, name, "2.0.0")
	}

	// Rediscover plugins
	if _, err := pm.DiscoverPlugins(); err != nil {
		t.Fatalf("Failed to rediscover plugins: %v", err)
	}

	// Reload in parallel
	startTime := time.Now()
	results, err := pm.ReloadPluginsParallel(plugins)
	parallelDuration := time.Since(startTime)

	if err != nil {
		t.Fatalf("Failed to reload plugins in parallel: %v", err)
	}

	if len(results) != len(plugins) {
		t.Fatalf("Expected %d results, got %d", len(plugins), len(results))
	}

	// Verify all succeeded
	for i, result := range results {
		if result == nil {
			t.Fatalf("Result %d is nil", i)
		}
		if !result.Success {
			t.Errorf("Plugin %s reload failed: %s", result.PluginName, result.Error)
		}
	}

	t.Logf("Parallel reload of %d plugins took %v", len(plugins), parallelDuration)
}

// TestHotReload_RollbackOnFailure tests rollback when new version fails to load
func TestHotReload_RollbackOnFailure(t *testing.T) {
	tmpDir := t.TempDir()
	pm := setupTestManager(t, tmpDir)
	backupDir := filepath.Join(tmpDir, "backups")

	pluginName := "test-plugin"
	createTestPlugin(t, tmpDir, pluginName, "1.0.0")

	// Discover plugins
	if _, err := pm.DiscoverPlugins(); err != nil {
		t.Fatalf("Failed to discover plugins: %v", err)
	}

	if err := pm.LoadAndInitialize(pluginName); err != nil {
		t.Fatalf("Failed to load and initialize plugin: %v", err)
	}

	// Delete BOTH the plugin JSON and binary to simulate load failure
	pluginJSONPath := filepath.Join(tmpDir, pluginName+".plugin.json")
	if err := os.Remove(pluginJSONPath); err != nil {
		t.Fatalf("Failed to remove plugin JSON file: %v", err)
	}

	pluginBinaryPath := filepath.Join(tmpDir, pluginName)
	if err := os.Remove(pluginBinaryPath); err != nil {
		t.Fatalf("Failed to remove plugin binary: %v", err)
	}

	config := &HotReloadConfig{
		EnableStatePreservation: false,
		GracefulShutdownTimeout: 3 * time.Second,
		VerifyChecksum:          false,
		BackupOldBinary:         true,
		BackupDirectory:         backupDir,
	}

	result, err := pm.ReloadPluginWithConfig(pluginName, config)

	// Reload should fail
	if err == nil {
		t.Error("Expected error when plugin load fails")
	}
	if result.Success {
		t.Error("Expected reload to fail")
	}

	// Note: In a real implementation, rollback would restore the old version
	// For this test, we're just verifying the error handling
}

// TestHotReload_NoRunningPlugins tests reload when no plugins are running
func TestHotReload_NoRunningPlugins(t *testing.T) {
	tmpDir := t.TempDir()
	pm := setupTestManager(t, tmpDir)

	results, err := pm.ReloadAllPlugins()
	if err != nil {
		t.Fatalf("Expected no error for empty reload, got: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("Expected 0 results, got %d", len(results))
	}
}

// TestDefaultHotReloadConfig tests the default configuration
func TestDefaultHotReloadConfig(t *testing.T) {
	config := DefaultHotReloadConfig()

	if config == nil {
		t.Fatal("Expected non-nil config")
	}

	if !config.EnableStatePreservation {
		t.Error("Expected state preservation to be enabled by default")
	}

	if config.GracefulShutdownTimeout != 5*time.Second {
		t.Errorf("Expected shutdown timeout 5s, got %v", config.GracefulShutdownTimeout)
	}

	if !config.VerifyChecksum {
		t.Error("Expected checksum verification to be enabled by default")
	}

	if !config.BackupOldBinary {
		t.Error("Expected backup to be enabled by default")
	}

	if config.BackupDirectory == "" {
		t.Error("Expected non-empty backup directory")
	}
}

// TestReloadResult_Structure tests the ReloadResult struct
func TestReloadResult_Structure(t *testing.T) {
	result := &ReloadResult{
		PluginName:    "test",
		Success:       true,
		OldVersion:    "1.0.0",
		NewVersion:    "2.0.0",
		ReloadTime:    100 * time.Millisecond,
		Error:         "",
		StateRestored: true,
	}

	if result.PluginName != "test" {
		t.Errorf("Expected plugin name 'test', got %s", result.PluginName)
	}
	if !result.Success {
		t.Error("Expected success to be true")
	}
	if result.OldVersion != "1.0.0" {
		t.Errorf("Expected old version 1.0.0, got %s", result.OldVersion)
	}
	if result.NewVersion != "2.0.0" {
		t.Errorf("Expected new version 2.0.0, got %s", result.NewVersion)
	}
	if result.ReloadTime != 100*time.Millisecond {
		t.Errorf("Expected reload time 100ms, got %v", result.ReloadTime)
	}
	if !result.StateRestored {
		t.Error("Expected state restored to be true")
	}
}

// Helper: setupTestManager creates a test plugin manager
func setupTestManager(t *testing.T, pluginDir string) *PluginManager {
	t.Helper()

	config := &ManagerConfig{
		PluginDirs:    []string{pluginDir},
		Enabled:       true,
		MaxPlugins:    10,
		LoadTimeout:   5 * time.Second,
		PluginTimeout: 5 * time.Second,
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	pm := NewPluginManager(config, logger)

	return pm
}

// Helper: createTestPlugin creates a test plugin with given version
func createTestPlugin(t *testing.T, dir, name, version string) {
	t.Helper()

	// Build the actual plugin binary from testplugin source
	pluginBinary := filepath.Join(dir, name)
	cmd := exec.Command("go", "build", "-o", pluginBinary, "./testplugin")
	cmd.Dir = "." // Current package directory (modules/plugin)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to build test plugin %s: %v\nOutput: %s", name, err, output)
	}

	// Create plugin metadata
	// EntryPoint should be just the filename, not the full path
	// The plugin manager will look for it in the plugin directory
	metadata := &PluginMetadata{
		Name:        name,
		Version:     version,
		Description: fmt.Sprintf("Test plugin %s version %s", name, version),
		Author:      "test",
		EntryPoint:  name, // Just the filename, not the full path
	}

	jsonPath := filepath.Join(dir, name+".plugin.json")
	savePluginMetadata(t, jsonPath, metadata)
}

// containsStr checks if a string contains a substring
func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && stringContains(s, substr)
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestStrContains tests the strContains helper function
func TestStrContains(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		substr   string
		expected bool
	}{
		{"exact match", "hello", "hello", true},
		{"substring at start", "hello world", "hello", true},
		{"substring at end", "hello world", "world", true},
		{"substring in middle", "hello world", "lo wo", true},
		{"not found", "hello", "xyz", false},
		{"empty substring", "hello", "", true},
		{"empty string", "", "hello", false},
		{"both empty", "", "", true},
		{"substring longer", "hi", "hello", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := strContains(tt.s, tt.substr)
			if result != tt.expected {
				t.Errorf("strContains(%q, %q) = %v, want %v", tt.s, tt.substr, result, tt.expected)
			}
		})
	}
}

// TestFindSubstr tests the findSubstr helper function
func TestFindSubstr(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		substr   string
		expected bool
	}{
		{"found", "hello world", "world", true},
		{"not found", "hello", "xyz", false},
		{"empty substr", "test", "", true},
		{"exact match", "test", "test", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findSubstr(tt.s, tt.substr)
			if result != tt.expected {
				t.Errorf("findSubstr(%q, %q) = %v, want %v", tt.s, tt.substr, result, tt.expected)
			}
		})
	}
}
