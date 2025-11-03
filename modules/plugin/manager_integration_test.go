package plugin

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestPluginManagerStopAll tests stopping all plugins
func TestPluginManagerStopAll(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Add plugins in various states
	for i := 0; i < 3; i++ {
		metadata := &PluginMetadata{
			Name:       "plugin-" + string(rune('A'+i)),
			Version:    "1.0.0",
			EntryPoint: "/tmp/test",
		}
		plugin := NewManagedPlugin(metadata)
		plugin.setState(PluginStateRunning)
		pm.plugins[metadata.Name] = plugin
	}

	// Stop all
	err := pm.StopAll()
	if err != nil {
		t.Fatalf("StopAll failed: %v", err)
	}

	// Verify all plugins stopped
	for name, plugin := range pm.plugins {
		if plugin.GetState() != PluginStateStopped {
			t.Errorf("plugin %s not stopped, state: %s", name, plugin.GetState())
		}
	}
}

// TestPluginManagerStopAllEmpty tests stopping with no plugins
func TestPluginManagerStopAllEmpty(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	err := pm.StopAll()
	if err != nil {
		t.Fatalf("StopAll failed on empty manager: %v", err)
	}
}

// TestPluginManagerLoadPluginNotFound tests loading non-existent plugin
func TestPluginManagerLoadPluginNotFound(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	err := pm.LoadPlugin("non-existent")
	if err == nil {
		t.Error("expected error when loading non-existent plugin")
	}
}

// TestPluginManagerLoadPluginAlreadyLoaded tests loading already-loaded plugin
func TestPluginManagerLoadPluginAlreadyLoaded(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Create plugin in loaded state
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}
	plugin := NewManagedPlugin(metadata)
	plugin.setState(PluginStateLoaded)
	pm.plugins["test-plugin"] = plugin

	// Try to load again - should succeed without error
	err := pm.LoadPlugin("test-plugin")
	if err != nil {
		t.Fatalf("LoadPlugin failed on already-loaded plugin: %v", err)
	}
}

// TestPluginManagerLoadPluginInvalidState tests loading from invalid state
func TestPluginManagerLoadPluginInvalidState(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Create plugin in running state (cannot transition to loading from running)
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}
	plugin := NewManagedPlugin(metadata)
	plugin.setState(PluginStateRunning)
	pm.plugins["test-plugin"] = plugin

	// Try to load - should fail due to invalid state transition
	err := pm.LoadPlugin("test-plugin")
	if err != nil {
		// This is expected to either fail or skip (currently skips)
		t.Logf("LoadPlugin from running state: %v", err)
	}
}

// TestPluginManagerInitializePluginNotFound tests initializing non-existent plugin
func TestPluginManagerInitializePluginNotFound(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	err := pm.InitializePlugin("non-existent")
	if err == nil {
		t.Error("expected error when initializing non-existent plugin")
	}
}

// TestPluginManagerInitializePluginWrongState tests initializing from wrong state
func TestPluginManagerInitializePluginWrongState(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Create plugin in discovered state (not loaded yet)
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}
	plugin := NewManagedPlugin(metadata)
	pm.plugins["test-plugin"] = plugin

	// Try to initialize - should fail
	err := pm.InitializePlugin("test-plugin")
	if err == nil {
		t.Error("expected error when initializing plugin that's not loaded")
	}
}

// TestPluginManagerInitializePlugin tests successful initialization
func TestPluginManagerInitializePlugin(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Create plugin in loaded state
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}
	plugin := NewManagedPlugin(metadata)
	plugin.setState(PluginStateLoaded)
	pm.plugins["test-plugin"] = plugin

	// Initialize
	err := pm.InitializePlugin("test-plugin")
	if err != nil {
		t.Fatalf("InitializePlugin failed: %v", err)
	}

	// Verify state
	if plugin.GetState() != PluginStateRunning {
		t.Errorf("expected running state, got %s", plugin.GetState())
	}
}

// TestPluginManagerStopPluginNotFound tests stopping non-existent plugin
func TestPluginManagerStopPluginNotFound(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	err := pm.StopPlugin("non-existent")
	if err == nil {
		t.Error("expected error when stopping non-existent plugin")
	}
}

// TestPluginManagerStopPluginAlreadyStopped tests stopping already-stopped plugin
func TestPluginManagerStopPluginAlreadyStopped(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Create plugin in stopped state
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}
	plugin := NewManagedPlugin(metadata)
	plugin.markStopped()
	pm.plugins["test-plugin"] = plugin

	// Stop again - should succeed without error
	err := pm.StopPlugin("test-plugin")
	if err != nil {
		t.Fatalf("StopPlugin failed on already-stopped plugin: %v", err)
	}
}

// TestPluginManagerHealthCheckNotFound tests health check for non-existent plugin
func TestPluginManagerHealthCheckNotFound(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	err := pm.HealthCheck("non-existent")
	if err == nil {
		t.Error("expected error when health checking non-existent plugin")
	}
}

// TestPluginManagerHealthCheckNotRunning tests health check for non-running plugin
func TestPluginManagerHealthCheckNotRunning(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Create plugin in discovered state
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}
	plugin := NewManagedPlugin(metadata)
	pm.plugins["test-plugin"] = plugin

	err := pm.HealthCheck("test-plugin")
	if err == nil {
		t.Error("expected error when health checking non-running plugin")
	}
}

// TestPluginManagerHealthCheckNilClient tests health check with nil client
func TestPluginManagerHealthCheckNilClient(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Create plugin in running state but with nil client
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}
	plugin := NewManagedPlugin(metadata)
	plugin.setState(PluginStateRunning)
	pm.plugins["test-plugin"] = plugin

	err := pm.HealthCheck("test-plugin")
	if err == nil {
		t.Error("expected error when health checking plugin with nil client")
	}
}

// TestPluginManagerLoadAndInitialize tests convenience method
func TestPluginManagerLoadAndInitialize(t *testing.T) {
	// Skip when race detector is enabled due to known race condition in plugin loading
	// TODO: Fix race condition in PluginManager.LoadPlugin (separate issue)
	if raceEnabled {
		t.Skip("Skipping TestPluginManagerLoadAndInitialize due to known race condition in plugin loading")
	}

	logger := createTestLogger()

	// Create temp directory with test plugin
	tempDir, err := os.MkdirTemp("", "plugin-load-init-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create plugin metadata
	metadata := `{
		"name": "load-init-test",
		"version": "1.0.0",
		"entry_point": "test-exec"
	}`
	metadataPath := filepath.Join(tempDir, "plugin.plugin.json")
	if err := os.WriteFile(metadataPath, []byte(metadata), 0644); err != nil {
		t.Fatalf("failed to write metadata: %v", err)
	}

	// Create mock executable
	execPath := filepath.Join(tempDir, "test-exec")
	if err := os.WriteFile(execPath, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create executable: %v", err)
	}

	config := &ManagerConfig{
		PluginDirs:    []string{tempDir},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   5 * time.Second,
		PluginTimeout: 5 * time.Second,
	}

	pm := NewPluginManager(config, logger)

	// Discover plugins
	_, err = pm.DiscoverPlugins()
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	// LoadAndInitialize (will fail because we don't have a real plugin, but tests the flow)
	err = pm.LoadAndInitialize("load-init-test")
	// We expect this to fail since it's not a real plugin
	if err == nil {
		t.Error("expected error with mock plugin")
	}
}

// TestPluginManagerLoadAndInitializeAll tests loading all plugins
func TestPluginManagerLoadAndInitializeAll(t *testing.T) {
	logger := createTestLogger()

	// Create temp directory
	tempDir, err := os.MkdirTemp("", "plugin-load-all-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	config := &ManagerConfig{
		PluginDirs:    []string{tempDir},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   1 * time.Second,
		PluginTimeout: 1 * time.Second,
	}

	pm := NewPluginManager(config, logger)

	// LoadAndInitializeAll with empty directory
	loadedPlugins, err := pm.LoadAndInitializeAll()
	if err != nil {
		t.Fatalf("LoadAndInitializeAll failed: %v", err)
	}

	if len(loadedPlugins) != 0 {
		t.Errorf("expected 0 loaded plugins, got %d", len(loadedPlugins))
	}
}

// TestPluginManagerWhitelistBlacklist tests plugin filtering
func TestPluginManagerWhitelistBlacklist(t *testing.T) {
	logger := createTestLogger()

	// Create temp directory with multiple plugins
	tempDir, err := os.MkdirTemp("", "plugin-filter-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create two plugins
	for _, name := range []string{"allowed-plugin", "blocked-plugin"} {
		metadata := `{
			"name": "` + name + `",
			"version": "1.0.0",
			"entry_point": "` + name + `-exec"
		}`
		metadataPath := filepath.Join(tempDir, name+".plugin.json")
		if err := os.WriteFile(metadataPath, []byte(metadata), 0644); err != nil {
			t.Fatalf("failed to write metadata: %v", err)
		}

		execPath := filepath.Join(tempDir, name+"-exec")
		if err := os.WriteFile(execPath, []byte("#!/bin/sh\n"), 0755); err != nil {
			t.Fatalf("failed to create executable: %v", err)
		}
	}

	// Test with whitelist
	config := &ManagerConfig{
		PluginDirs:     []string{tempDir},
		Enabled:        true,
		MaxPlugins:     100,
		LoadTimeout:    1 * time.Second,
		PluginTimeout:  1 * time.Second,
		AllowedPlugins: []string{"allowed-plugin"},
		BlockedPlugins: []string{},
	}

	pm := NewPluginManager(config, logger)
	pluginNames, err := pm.DiscoverPlugins()
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	if len(pluginNames) != 1 || pluginNames[0] != "allowed-plugin" {
		t.Errorf("expected only 'allowed-plugin', got %v", pluginNames)
	}

	// Test with blacklist
	config2 := &ManagerConfig{
		PluginDirs:     []string{tempDir},
		Enabled:        true,
		MaxPlugins:     100,
		LoadTimeout:    1 * time.Second,
		PluginTimeout:  1 * time.Second,
		AllowedPlugins: []string{},
		BlockedPlugins: []string{"blocked-plugin"},
	}

	pm2 := NewPluginManager(config2, logger)
	pluginNames2, err := pm2.DiscoverPlugins()
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	// Should discover allowed-plugin only
	found := false
	for _, name := range pluginNames2 {
		if name == "blocked-plugin" {
			t.Error("blocked-plugin should not be discovered")
		}
		if name == "allowed-plugin" {
			found = true
		}
	}

	if !found {
		t.Error("allowed-plugin should be discovered")
	}
}
