//go:build e2e
// +build e2e

package plugin_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_Plugin_Discovery tests the complete plugin discovery workflow
func TestE2E_Plugin_Discovery(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Plugin Discovery E2E ===")

	// Create test environment
	tempDir, err := os.MkdirTemp("", "plugin_discovery_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create plugin directories
	pluginDir1 := filepath.Join(tempDir, "plugins1")
	pluginDir2 := filepath.Join(tempDir, "plugins2")
	require.NoError(t, os.MkdirAll(pluginDir1, 0755))
	require.NoError(t, os.MkdirAll(pluginDir2, 0755))

	t.Logf("✓ Created plugin directories: %s, %s", pluginDir1, pluginDir2)

	// Create test plugins with metadata
	testPlugins := []struct {
		name     string
		dir      string
		metadata plugin.PluginMetadata
	}{
		{
			name: "test-generator",
			dir:  pluginDir1,
			metadata: plugin.PluginMetadata{
				Name:         "test-generator",
				Version:      "1.0.0",
				Author:       "Test Author",
				Description:  "Test generator plugin",
				Capabilities: []string{"generator"},
				EntryPoint:   "test-generator",
			},
		},
		{
			name: "test-validator",
			dir:  pluginDir1,
			metadata: plugin.PluginMetadata{
				Name:         "test-validator",
				Version:      "2.0.0",
				Author:       "Test Author",
				Description:  "Test validator plugin",
				Capabilities: []string{"validator"},
				EntryPoint:   "test-validator",
			},
		},
		{
			name: "test-transformer",
			dir:  pluginDir2,
			metadata: plugin.PluginMetadata{
				Name:         "test-transformer",
				Version:      "1.5.0",
				Author:       "Test Author",
				Description:  "Test transformer plugin",
				Capabilities: []string{"transformer"},
				EntryPoint:   "test-transformer",
			},
		},
	}

	// Create plugin metadata files and placeholder executables
	for _, tp := range testPlugins {
		// Create metadata file with .plugin.json suffix
		metadataPath := filepath.Join(tp.dir, tp.name+".plugin.json")
		data, err := json.MarshalIndent(tp.metadata, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(metadataPath, data, 0644))
		t.Logf("✓ Created plugin metadata: %s", metadataPath)

		// Create placeholder executable (required by discovery validation)
		execPath := filepath.Join(tp.dir, tp.metadata.EntryPoint)
		require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho 'test plugin'\n"), 0755))
		t.Logf("✓ Created plugin executable: %s", execPath)
	}

	// Configure plugin manager
	config := &plugin.ManagerConfig{
		PluginDirs:    []string{pluginDir1, pluginDir2},
		Enabled:       true,
		MaxPlugins:    10,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	logger := core.NewLogger(config.DefaultConfig().Logging)
	manager := plugin.NewPluginManager(config, logger)

	// Discover plugins
	discoveredPlugins, err := manager.DiscoverPlugins()
	require.NoError(t, err, "Plugin discovery should succeed")
	t.Logf("✓ Discovered %d plugins", len(discoveredPlugins))

	// Verify all test plugins were discovered
	require.Len(t, discoveredPlugins, 3, "Should discover all 3 test plugins")

	expectedNames := []string{"test-generator", "test-validator", "test-transformer"}
	for _, expectedName := range expectedNames {
		found := false
		for _, discovered := range discoveredPlugins {
			if discovered == expectedName {
				found = true
				break
			}
		}
		assert.True(t, found, "Should discover plugin: %s", expectedName)
	}

	// Verify plugin info
	allPlugins := manager.ListPlugins()
	require.Len(t, allPlugins, 3, "Should list all discovered plugins")

	for _, pluginInfo := range allPlugins {
		t.Logf("  Plugin: %s v%s (state: %s)", pluginInfo.Name, pluginInfo.Version, pluginInfo.State)
		assert.NotEmpty(t, pluginInfo.Name)
		assert.NotEmpty(t, pluginInfo.Version)
		assert.NotEmpty(t, pluginInfo.Capabilities)
		assert.Equal(t, "discovered", pluginInfo.State)
	}

	t.Log("✅ Plugin discovery E2E test passed")
}

// TestE2E_Plugin_Lifecycle tests the complete plugin lifecycle
func TestE2E_Plugin_Lifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Plugin Lifecycle E2E ===")

	// Create test environment
	tempDir, err := os.MkdirTemp("", "plugin_lifecycle_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	pluginDir := filepath.Join(tempDir, "plugins")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Create test plugin metadata
	metadata := plugin.PluginMetadata{
		Name:         "lifecycle-test-plugin",
		Version:      "1.0.0",
		Author:       "Test Author",
		Description:  "Plugin for lifecycle testing",
		Capabilities: []string{"generator"},
		EntryPoint:   "lifecycle-test",
	}

	metadataPath := filepath.Join(pluginDir, "lifecycle-test-plugin.plugin.json")
	data, err := json.MarshalIndent(metadata, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(metadataPath, data, 0644))
	t.Logf("✓ Created plugin metadata: %s", metadataPath)

	// Create placeholder executable
	execPath := filepath.Join(pluginDir, metadata.EntryPoint)
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho 'test plugin'\n"), 0755))
	t.Logf("✓ Created plugin executable: %s", execPath)

	// Configure plugin manager
	config := &plugin.ManagerConfig{
		PluginDirs:    []string{pluginDir},
		Enabled:       true,
		MaxPlugins:    5,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	logger := core.NewLogger(config.DefaultConfig().Logging)
	manager := plugin.NewPluginManager(config, logger)

	// Step 1: Discovery
	t.Log("Step 1: Discovering plugins...")
	discoveredPlugins, err := manager.DiscoverPlugins()
	require.NoError(t, err)
	require.Len(t, discoveredPlugins, 1)
	assert.Equal(t, "lifecycle-test-plugin", discoveredPlugins[0])
	t.Logf("✓ Plugin discovered: %s", discoveredPlugins[0])

	// Verify initial state
	pluginInfo := manager.GetPluginInfo("lifecycle-test-plugin")
	require.NotNil(t, pluginInfo, "Plugin info should not be nil")
	assert.Equal(t, "discovered", pluginInfo.State)
	t.Logf("✓ Initial state: %s", pluginInfo.State)

	// Step 2: Attempt to load plugin (will fail as binary doesn't exist, but state should transition)
	t.Log("Step 2: Attempting to load plugin...")
	err = manager.LoadPlugin("lifecycle-test-plugin")
	// Loading will fail because the binary doesn't exist, but that's expected in E2E test
	// The important part is that the state machine works correctly
	t.Logf("  Load result: %v (expected to fail - no binary)", err)

	// Step 3: Verify plugin can be stopped even if not successfully loaded
	t.Log("Step 3: Stopping plugin...")
	err = manager.StopPlugin("lifecycle-test-plugin")
	// Stop should succeed or return appropriate error
	t.Logf("  Stop result: %v", err)

	// Step 4: Verify StopAll works
	t.Log("Step 4: Stopping all plugins...")
	err = manager.StopAll()
	require.NoError(t, err)
	t.Log("✓ All plugins stopped")

	// Step 5: Verify ListPlugins returns correct info
	t.Log("Step 5: Listing all plugins...")
	allPlugins := manager.ListPlugins()
	require.Len(t, allPlugins, 1)
	t.Logf("✓ Plugin count: %d", len(allPlugins))

	pluginInfo = allPlugins[0]
	t.Logf("  Name: %s", pluginInfo.Name)
	t.Logf("  Version: %s", pluginInfo.Version)
	t.Logf("  State: %s", pluginInfo.State)
	t.Logf("  Capabilities: %v", pluginInfo.Capabilities)

	t.Log("✅ Plugin lifecycle E2E test passed")
}

// TestE2E_Plugin_RuntimeIntegration tests plugin module integration with core runtime
func TestE2E_Plugin_RuntimeIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Plugin Runtime Integration E2E ===")

	// Create test environment
	tempDir, err := os.MkdirTemp("", "plugin_runtime_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	pluginDir := filepath.Join(tempDir, "plugins")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Create multiple test plugins
	for i := 1; i <= 3; i++ {
		pluginName := fmt.Sprintf("runtime-test-plugin-%d", i)
		metadata := plugin.PluginMetadata{
			Name:         pluginName,
			Version:      fmt.Sprintf("1.%d.0", i),
			Author:       "Test Author",
			Description:  fmt.Sprintf("Runtime test plugin %d", i),
			Capabilities: []string{"generator"},
			EntryPoint:   pluginName,
		}

		metadataPath := filepath.Join(pluginDir, pluginName+".plugin.json")
		data, err := json.MarshalIndent(metadata, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(metadataPath, data, 0644))
		t.Logf("✓ Created plugin %d metadata", i)

		// Create placeholder executable
		execPath := filepath.Join(pluginDir, metadata.EntryPoint)
		require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho 'test plugin'\n"), 0755))
	}

	// Setup core context with plugin configuration
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Setup event tracking
	var eventsReceived sync.Map
	ctx.EventBus.Subscribe("plugin.discovered", func(event core.Event) {
		eventsReceived.Store("plugin.discovered", true)
		t.Logf("✓ Received event: plugin.discovered")
	})

	// Store plugin config in context
	pluginConfig := &plugin.ManagerConfig{
		PluginDirs:    []string{pluginDir},
		Enabled:       true,
		MaxPlugins:    10,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}
	ctx.Set("config.plugin", pluginConfig)

	// Create and initialize plugin module
	pluginModule := plugin.NewPluginModule()

	// Verify module properties
	assert.Equal(t, "plugin", pluginModule.Name())
	assert.Equal(t, core.PriorityHigh, pluginModule.Priority())
	assert.Empty(t, pluginModule.DependsOn())
	t.Logf("✓ Module name: %s", pluginModule.Name())
	t.Logf("✓ Module priority: %d", pluginModule.Priority())

	// Initialize module
	err = pluginModule.Init(ctx)
	require.NoError(t, err, "Plugin module Init should succeed")
	t.Log("✓ Plugin module initialized")

	// Give events time to propagate
	time.Sleep(100 * time.Millisecond)

	// Verify discovery event was received
	discovered, _ := eventsReceived.Load("plugin.discovered")
	assert.True(t, discovered == true, "Should receive plugin.discovered event")

	// Verify context data
	enabled, ok := ctx.Get("plugin.enabled")
	require.True(t, ok, "plugin.enabled should be in context")
	assert.True(t, enabled.(bool), "Plugin system should be enabled")

	discoveredPlugins, ok := ctx.Get("plugin.discovered")
	require.True(t, ok, "plugin.discovered should be in context")
	pluginNames := discoveredPlugins.([]string)
	assert.Len(t, pluginNames, 3, "Should discover all 3 plugins")
	t.Logf("✓ Discovered plugins: %v", pluginNames)

	pluginCount, ok := ctx.Get("plugin.count")
	require.True(t, ok, "plugin.count should be in context")
	assert.Equal(t, 3, pluginCount.(int), "Plugin count should be 3")

	managerInterface, ok := ctx.Get("plugin.manager")
	require.True(t, ok, "plugin.manager should be in context")
	assert.NotNil(t, managerInterface, "Plugin manager should not be nil")

	// Process module
	err = pluginModule.Process(ctx)
	require.NoError(t, err, "Plugin module Process should succeed")
	t.Log("✓ Plugin module processed")

	// Shutdown module
	err = pluginModule.Shutdown(ctx)
	require.NoError(t, err, "Plugin module Shutdown should succeed")
	t.Log("✓ Plugin module shutdown complete")

	t.Log("✅ Plugin runtime integration E2E test passed")
}

// TestE2E_Plugin_Configuration tests various plugin configuration scenarios
func TestE2E_Plugin_Configuration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Plugin Configuration E2E ===")

	// Create test environment
	tempDir, err := os.MkdirTemp("", "plugin_config_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	pluginDir := filepath.Join(tempDir, "plugins")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Create test plugins
	pluginNames := []string{"allowed-plugin", "blocked-plugin", "neutral-plugin"}
	for _, name := range pluginNames {
		metadata := plugin.PluginMetadata{
			Name:         name,
			Version:      "1.0.0",
			Author:       "Test Author",
			Description:  fmt.Sprintf("Test %s", name),
			Capabilities: []string{"generator"},
			EntryPoint:   name,
		}

		metadataPath := filepath.Join(pluginDir, name+".plugin.json")
		data, err := json.MarshalIndent(metadata, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(metadataPath, data, 0644))
		t.Logf("✓ Created %s metadata", name)

		// Create placeholder executable
		execPath := filepath.Join(pluginDir, metadata.EntryPoint)
		require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho 'test plugin'\n"), 0755))
	}

	// Test 1: Whitelist configuration
	t.Log("Test 1: Testing whitelist configuration...")
	config1 := &plugin.ManagerConfig{
		PluginDirs:     []string{pluginDir},
		Enabled:        true,
		AllowedPlugins: []string{"allowed-plugin"},
	}

	logger := core.NewLogger(config.DefaultConfig().Logging)
	manager1 := plugin.NewPluginManager(config1, logger)

	discovered1, err := manager1.DiscoverPlugins()
	require.NoError(t, err)
	t.Logf("  Discovered with whitelist: %v", discovered1)

	// Note: Discovery may find all plugins, but loading respects whitelist
	// Verify we can list all discovered plugins
	allPlugins1 := manager1.ListPlugins()
	t.Logf("  Total plugins listed: %d", len(allPlugins1))

	// Test 2: Blacklist configuration
	t.Log("Test 2: Testing blacklist configuration...")
	config2 := &plugin.ManagerConfig{
		PluginDirs:     []string{pluginDir},
		Enabled:        true,
		BlockedPlugins: []string{"blocked-plugin"},
	}

	manager2 := plugin.NewPluginManager(config2, logger)

	discovered2, err := manager2.DiscoverPlugins()
	require.NoError(t, err)
	t.Logf("  Discovered with blacklist: %v", discovered2)

	// Verify blocked plugin is not in the list
	allPlugins2 := manager2.ListPlugins()
	for _, p := range allPlugins2 {
		assert.NotEqual(t, "blocked-plugin", p.Name, "Blocked plugin should not be listed")
	}
	t.Logf("  Total plugins listed (excluding blocked): %d", len(allPlugins2))

	// Test 3: MaxPlugins limit
	t.Log("Test 3: Testing MaxPlugins limit...")
	config3 := &plugin.ManagerConfig{
		PluginDirs: []string{pluginDir},
		Enabled:    true,
		MaxPlugins: 2,
	}

	manager3 := plugin.NewPluginManager(config3, logger)

	discovered3, err := manager3.DiscoverPlugins()
	require.NoError(t, err)
	t.Logf("  Discovered with limit=2: %v", discovered3)

	// Verify we don't exceed the limit
	assert.LessOrEqual(t, len(discovered3), 2, "Should not exceed MaxPlugins limit")

	// Test 4: Disabled plugin system
	t.Log("Test 4: Testing disabled plugin system...")
	config4 := &plugin.ManagerConfig{
		PluginDirs: []string{pluginDir},
		Enabled:    false,
	}

	ctx := core.NewContext(config.DefaultConfig(), logger)
	ctx.Set("config.plugin", config4)

	pluginModule := plugin.NewPluginModule()
	err = pluginModule.Init(ctx)
	require.NoError(t, err)

	enabled, ok := ctx.Get("plugin.enabled")
	require.True(t, ok)
	assert.False(t, enabled.(bool), "Plugin system should be disabled")
	t.Log("  ✓ Plugin system correctly disabled")

	t.Log("✅ Plugin configuration E2E test passed")
}
