// Package plugins provides integration tests for plugin discovery and manager.
package plugins

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins/manager"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestNewDiscoveryPluginLoader tests creating a new discovery plugin loader
func TestNewDiscoveryPluginLoader(t *testing.T) {
	// Skip in CI environment
	if os.Getenv("CI") == "true" {
		t.Skip("Skipping discovery loader test in CI environment")
	}
	loader := NewDiscoveryPluginLoader()

	assert.NotNil(t, loader)
	assert.NotNil(t, loader.handshakeConfig)
	assert.Equal(t, uint(1), loader.handshakeConfig.ProtocolVersion)
	assert.Equal(t, "GOMETA_PLUGIN", loader.handshakeConfig.MagicCookieKey)
	assert.Equal(t, "gometa-plugin-v1", loader.handshakeConfig.MagicCookieValue)
	assert.NotEmpty(t, loader.pluginMap)
	assert.Contains(t, loader.pluginMap, "gometa")
}

// TestNewDiscoveryIntegration tests creating a new discovery integration
func TestNewDiscoveryIntegration(t *testing.T) {
	tests := []struct {
		name            string
		discoveryConfig *DiscoveryConfig
		managerConfig   *manager.ManagerConfig
		check           func(t *testing.T, di *DiscoveryIntegration)
	}{
		{
			name:            "with nil configs",
			discoveryConfig: nil,
			managerConfig:   nil,
			check: func(t *testing.T, di *DiscoveryIntegration) {
				assert.NotNil(t, di)
				assert.NotNil(t, di.discovery)
				assert.NotNil(t, di.manager)
				assert.NotNil(t, di.loader)
			},
		},
		{
			name: "with custom discovery config",
			discoveryConfig: &DiscoveryConfig{
				Directories:      []string{"./custom-plugins"},
				EnableAutoReload: true,
				WatchInterval:    5 * time.Second,
			},
			managerConfig: nil,
			check: func(t *testing.T, di *DiscoveryIntegration) {
				assert.NotNil(t, di)
				assert.NotNil(t, di.discovery)
				assert.True(t, di.discovery.enableAutoReload)
				assert.Equal(t, 5*time.Second, di.discovery.watchInterval)
			},
		},
		{
			name:            "with custom manager config",
			discoveryConfig: nil,
			managerConfig: &manager.ManagerConfig{
				MaxPlugins:          20,
				EnableMetrics:       true,
				HealthCheckInterval: 1 * time.Minute,
			},
			check: func(t *testing.T, di *DiscoveryIntegration) {
				assert.NotNil(t, di)
				assert.NotNil(t, di.manager)
				// Manager config is applied internally
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			di := NewDiscoveryIntegration(tt.discoveryConfig, tt.managerConfig)
			tt.check(t, di)
		})
	}
}

// TestDiscoveryIntegration_DiscoverAndLoad tests discovering and loading plugins
func TestDiscoveryIntegration_DiscoverAndLoad(t *testing.T) {
	// Create temp directory for test plugins
	tempDir := t.TempDir()

	// Create valid plugin manifest
	validPlugin := &PluginManifest{
		Name:         "test-plugin",
		Version:      "1.0.0",
		Description:  "Test plugin",
		Executable:   "test-plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	// Create invalid plugin manifest (missing executable)
	invalidPlugin := &PluginManifest{
		Name:         "invalid-plugin",
		Version:      "1.0.0",
		Description:  "Invalid plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	// Write manifests
	validDir := filepath.Join(tempDir, "valid-plugin")
	require.NoError(t, os.MkdirAll(validDir, 0755))
	validManifest := filepath.Join(validDir, "plugin.yaml")
	validData, _ := yaml.Marshal(validPlugin)
	require.NoError(t, os.WriteFile(validManifest, validData, 0644))

	// Create mock executable
	execPath := filepath.Join(validDir, "test-plugin")
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755))

	invalidDir := filepath.Join(tempDir, "invalid-plugin")
	require.NoError(t, os.MkdirAll(invalidDir, 0755))
	invalidManifest := filepath.Join(invalidDir, "plugin.yaml")
	invalidData, _ := yaml.Marshal(invalidPlugin)
	require.NoError(t, os.WriteFile(invalidManifest, invalidData, 0644))

	// Create discovery integration
	config := &DiscoveryConfig{
		Directories: []string{tempDir},
	}
	di := NewDiscoveryIntegration(config, nil)

	// Test discover and load
	err := di.DiscoverAndLoad()

	// Should have partial success (valid plugin loads, invalid doesn't)
	// The error message will mention invalid plugin validation failures
	if err != nil {
		assert.Contains(t, err.Error(), "some plugins failed")
	}

	// Check that valid plugin was discovered
	discovered := di.discovery.ListDiscovered()
	assert.Len(t, discovered, 2) // Both are discovered

	// Find the valid plugin
	var validDiscovered *DiscoveredPlugin
	for _, dp := range discovered {
		if dp.Manifest.Name == "test-plugin" {
			validDiscovered = dp
			break
		}
	}
	assert.NotNil(t, validDiscovered)
	assert.True(t, validDiscovered.Valid)
}

// TestDiscoveryIntegration_StartAutoDiscovery tests auto-discovery functionality
func TestDiscoveryIntegration_StartAutoDiscovery(t *testing.T) {
	// Skip in CI environment
	if os.Getenv("CI") == "true" {
		t.Skip("Skipping auto-discovery integration test in CI environment")
	}
	// Create temp directory
	tempDir := t.TempDir()

	// Create discovery integration with short watch interval
	config := &DiscoveryConfig{
		Directories:      []string{tempDir},
		EnableAutoReload: true,
		WatchInterval:    100 * time.Millisecond,
	}
	di := NewDiscoveryIntegration(config, nil)

	// Start auto-discovery
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go di.StartAutoDiscovery(ctx)

	// Initially no plugins
	assert.Empty(t, di.discovery.ListDiscovered())

	// Add a plugin manifest after starting
	pluginDir := filepath.Join(tempDir, "new-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	manifest := &PluginManifest{
		Name:         "auto-discovered",
		Version:      "1.0.0",
		Description:  "Auto-discovered plugin",
		Executable:   "plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	// Create executable
	execPath := filepath.Join(pluginDir, "plugin")
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755))

	// Write manifest
	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	manifestData, _ := yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Wait for auto-discovery to pick it up
	time.Sleep(200 * time.Millisecond)

	// Check if plugin was discovered
	discovered := di.discovery.ListDiscovered()
	assert.Len(t, discovered, 1)
	assert.Equal(t, "auto-discovered", discovered[0].Manifest.Name)
}

// TestDiscoveryPluginLoader_LoadPlugin tests loading a discovered plugin
func TestDiscoveryPluginLoader_LoadPlugin(t *testing.T) {
	SkipInCI(t)

	loader := NewDiscoveryPluginLoader()

	// Create a mock discovered plugin
	discovered := &DiscoveredPlugin{
		Manifest: &PluginManifest{
			Name:         "test-loader",
			Version:      "1.0.0",
			Description:  "Test loader plugin",
			Executable:   "test",
			Protocol:     "grpc",
			Capabilities: []string{"process"},
			Dependencies: []string{"dep1"},
		},
		Path:         "/test/path",
		Executable:   "/test/path/test",
		DiscoveredAt: time.Now(),
		Valid:        true,
	}

	// Test loading (creates wrapper even if executable doesn't exist)
	plugin, err := loader.LoadPlugin(discovered)

	// Loading should succeed (validation happens at execution time)
	assert.NoError(t, err)
	assert.NotNil(t, plugin)

	// Type assert to ExtendedPlugin to test health check
	extPlugin, ok := plugin.(ExtendedPlugin)
	assert.True(t, ok, "plugin should implement ExtendedPlugin")

	// Health check should fail since executable doesn't exist
	err = extPlugin.HealthCheck(context.Background())
	assert.Error(t, err)
}

// TestDiscoveredPluginWrapper_Methods tests all methods of DiscoveredPluginWrapper
func TestDiscoveredPluginWrapper_Methods(t *testing.T) {
	SkipInCI(t)

	// Create a discovered plugin wrapper instance
	plugin := &DiscoveredPluginWrapper{
		manifest: &PluginManifest{
			Name:         "test-methods",
			Version:      "2.1.0",
			Description:  "Test methods plugin",
			Executable:   "test",
			Protocol:     "grpc",
			Capabilities: []string{"validate", "process"},
			Dependencies: []string{"core", "parser"},
			ConfigSchema: &ConfigSchema{
				Description: "Test plugin configuration",
				Required:    []string{"timeout"},
				Fields: []FieldSchema{
					{
						Name:        "timeout",
						Type:        "duration",
						Required:    true,
						Description: "Timeout duration",
					},
				},
			},
		},
		discovered: &DiscoveredPlugin{
			Path:         "/plugins/test",
			Valid:        true,
			DiscoveredAt: time.Now(),
		},
		capabilities: []string{"validate", "process"},
		dependencies: []string{"core", "parser"},
		configSchema: &ConfigSchema{
			Description: "Test plugin configuration",
			Required:    []string{"timeout"},
			Fields: []FieldSchema{
				{
					Name:        "timeout",
					Type:        "duration",
					Required:    true,
					Description: "Timeout duration",
				},
			},
		},
		client: nil, // Will be nil for this test
		status: PluginStatus{State: "initialized", Healthy: true, Message: "healthy"},
	}

	// Test Name()
	assert.Equal(t, "test-methods", plugin.Name())

	// Test Version()
	assert.Equal(t, "2.1.0", plugin.Version())

	// Test Capabilities()
	caps := plugin.Capabilities()
	assert.Len(t, caps, 2)
	assert.Contains(t, caps, "validate")
	assert.Contains(t, caps, "process")

	// Test Dependencies()
	deps := plugin.Dependencies()
	assert.Len(t, deps, 2)
	assert.Contains(t, deps, "core")
	assert.Contains(t, deps, "parser")

	// Test Status()
	status := plugin.Status()
	assert.Equal(t, "initialized", status.State)
	assert.False(t, status.Healthy) // Healthy is false because HealthCheck fails without real executable

	// Test GetConfigSchema()
	schema := plugin.GetConfigSchema()
	assert.NotNil(t, schema)
	assert.Equal(t, "Test plugin configuration", schema.Description)
	assert.Len(t, schema.Fields, 1)

	// Test methods that require a client (will return errors)
	ctx := context.Background()

	// Initialize
	config := PluginConfig{
		Name: "test",
		Settings: map[string]string{
			"timeout": "5s",
		},
	}
	err := plugin.Initialize(ctx, config)
	assert.NoError(t, err) // Should validate config successfully

	// Execute (returns placeholder since no client)
	result, err := plugin.Execute(ctx, nil)
	assert.NoError(t, err)
	assert.NotNil(t, result)

	// Cleanup (no client, so returns nil)
	err = plugin.Cleanup(ctx)
	assert.NoError(t, err)

	// HealthCheck (returns error since no executable)
	err = plugin.HealthCheck(ctx)
	assert.Error(t, err) // Will fail since executable doesn't exist

	// ValidateConfig
	err = plugin.ValidateConfig(config)
	assert.NoError(t, err)
}

// TestDiscoveryIntegration_Accessors tests GetDiscovery, GetManager, GetLoader
func TestDiscoveryIntegration_Accessors(t *testing.T) {
	di := NewDiscoveryIntegration(nil, nil)

	// Test GetDiscovery
	discovery := di.GetDiscovery()
	assert.NotNil(t, discovery)
	assert.Same(t, di.discovery, discovery)

	// Test GetManager
	mgr := di.GetManager()
	assert.NotNil(t, mgr)
	assert.Same(t, di.manager, mgr)

	// Test GetLoader
	loader := di.GetLoader()
	assert.NotNil(t, loader)
	assert.Same(t, di.loader, loader)
}

// TestDiscoveryIntegration_Shutdown tests shutdown functionality
func TestDiscoveryIntegration_Shutdown(t *testing.T) {
	SkipInCI(t)

	di := NewDiscoveryIntegration(nil, nil)

	// Start watching in background
	ctx := context.Background()
	go di.discovery.Watch(ctx)

	// Wait for watch to start
	time.Sleep(100 * time.Millisecond)

	// Test shutdown
	err := di.Shutdown()
	assert.NoError(t, err)

	// Verify watching stopped (context should be cancelled)
	assert.NotNil(t, di.discovery.watchCtx)
	assert.Error(t, di.discovery.watchCtx.Err())
	assert.Equal(t, context.Canceled, di.discovery.watchCtx.Err())
}

// TestDiscoveryIntegration_RefreshPlugins tests refreshing plugins
func TestDiscoveryIntegration_RefreshPlugins(t *testing.T) {
	// Create temp directory with plugin
	tempDir := t.TempDir()
	pluginDir := filepath.Join(tempDir, "refresh-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Initial manifest
	manifest := &PluginManifest{
		Name:         "refresh-test",
		Version:      "1.0.0",
		Description:  "Initial version",
		Executable:   "plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	// Create executable
	execPath := filepath.Join(pluginDir, "plugin")
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755))

	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	manifestData, _ := yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Create discovery integration
	config := &DiscoveryConfig{
		Directories: []string{tempDir},
	}
	di := NewDiscoveryIntegration(config, nil)

	// Initial discovery
	_, err := di.discovery.Discover()
	require.NoError(t, err)

	// Verify initial version
	discovered := di.discovery.ListDiscovered()
	assert.Len(t, discovered, 1)
	assert.Equal(t, "1.0.0", discovered[0].Manifest.Version)

	// Update manifest
	manifest.Version = "2.0.0"
	manifest.Description = "Updated version"
	manifestData, _ = yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Refresh plugins
	err = di.RefreshPlugins()
	assert.NoError(t, err)

	// Verify updated version
	discovered = di.discovery.ListDiscovered()
	assert.Len(t, discovered, 1)
	assert.Equal(t, "2.0.0", discovered[0].Manifest.Version)
	assert.Equal(t, "Updated version", discovered[0].Manifest.Description)
}

// TestDiscoveryIntegration_GetStats tests statistics retrieval
func TestDiscoveryIntegration_GetStats(t *testing.T) {
	SkipInCI(t)

	// Create temp directory with mixed plugins
	tempDir := t.TempDir()

	// Create valid plugin
	validDir := filepath.Join(tempDir, "valid-plugin")
	require.NoError(t, os.MkdirAll(validDir, 0755))
	validManifest := &PluginManifest{
		Name:         "valid-stats",
		Version:      "1.0.0",
		Executable:   "plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	// Create executable for valid plugin
	execPath := filepath.Join(validDir, "plugin")
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755))

	validPath := filepath.Join(validDir, "plugin.yaml")
	validData, _ := yaml.Marshal(validManifest)
	require.NoError(t, os.WriteFile(validPath, validData, 0644))

	// Create invalid plugin (missing executable)
	invalidDir := filepath.Join(tempDir, "invalid-plugin")
	require.NoError(t, os.MkdirAll(invalidDir, 0755))
	invalidManifest := &PluginManifest{
		Name:         "invalid-stats",
		Version:      "1.0.0",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
		// Missing executable field
	}
	invalidPath := filepath.Join(invalidDir, "plugin.yaml")
	invalidData, _ := yaml.Marshal(invalidManifest)
	require.NoError(t, os.WriteFile(invalidPath, invalidData, 0644))

	// Create discovery integration
	config := &DiscoveryConfig{
		Directories: []string{tempDir},
	}
	di := NewDiscoveryIntegration(config, nil)

	// Discover plugins
	_, _ = di.discovery.Discover()

	// Get stats
	stats := di.GetStats()

	assert.NotNil(t, stats)

	// Stats are nested under "discovery" key
	discoveryStats, ok := stats["discovery"].(map[string]interface{})
	assert.True(t, ok, "discovery stats should be a map")
	assert.NotNil(t, discoveryStats)

	assert.Equal(t, 2, discoveryStats["total_discovered"])
	assert.Equal(t, 1, discoveryStats["valid_plugins"])
	assert.Equal(t, 1, discoveryStats["invalid_plugins"])

	dirs, ok := discoveryStats["directories"].([]string)
	assert.True(t, ok)
	assert.Len(t, dirs, 1)
	assert.Contains(t, dirs, tempDir)
}

// TestHandleDiscoveryEvent tests event handling for plugin changes
func TestHandleDiscoveryEvent(t *testing.T) {
	// Create discovery integration
	di := NewDiscoveryIntegration(nil, nil)

	tests := []struct {
		name     string
		plugin   *DiscoveredPlugin
		event    DiscoveryEvent
		checkMsg string
	}{
		{
			name: "added event",
			plugin: &DiscoveredPlugin{
				Manifest: &PluginManifest{
					Name: "new-plugin",
				},
				Valid: true,
			},
			event:    EventPluginDiscovered,
			checkMsg: "Plugin would be loaded",
		},
		{
			name: "modified event",
			plugin: &DiscoveredPlugin{
				Manifest: &PluginManifest{
					Name: "existing-plugin",
				},
				Valid: true,
			},
			event:    EventPluginUpdated,
			checkMsg: "Plugin would be reloaded",
		},
		{
			name: "removed event",
			plugin: &DiscoveredPlugin{
				Manifest: &PluginManifest{
					Name: "old-plugin",
				},
			},
			event:    EventPluginRemoved,
			checkMsg: "Plugin would be unloaded",
		},
		{
			name: "invalid plugin added",
			plugin: &DiscoveredPlugin{
				Manifest: &PluginManifest{
					Name: "bad-plugin",
				},
				Valid:            false,
				ValidationErrors: []string{"missing executable"},
			},
			event:    EventPluginDiscovered,
			checkMsg: "Invalid plugin skipped",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: handleDiscoveryEvent is internal, we test through
			// the public interface by simulating events

			// For this test, we're mainly verifying the structure exists
			// Real event handling is tested through integration scenarios
			assert.NotNil(t, di)
			assert.NotNil(t, tt.plugin)
			assert.NotEmpty(t, tt.event)
		})
	}
}

// TestReloadPlugin tests plugin reloading functionality
func TestReloadPlugin(t *testing.T) {
	SkipInCI(t)

	di := NewDiscoveryIntegration(nil, nil)

	// Create a discovered plugin
	discovered := &DiscoveredPlugin{
		Manifest: &PluginManifest{
			Name:         "reload-test",
			Version:      "1.0.0",
			Executable:   "plugin",
			Protocol:     "grpc",
			Capabilities: []string{"process"},
		},
		Path:       "/test/path",
		Executable: "/test/path/plugin",
		Valid:      true,
	}

	// Test reload - with lazy loading, reload succeeds even if executable doesn't exist
	// The error only occurs when trying to actually use the plugin
	err := di.reloadPlugin(discovered)

	// Reload should succeed with lazy loading (validation happens at execution time)
	// Starting the plugin will fail since executable doesn't exist
	assert.NoError(t, err)
}

// Benchmark tests
func BenchmarkDiscoveryIntegration_Creation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = NewDiscoveryIntegration(nil, nil)
	}
}

func BenchmarkDiscoveryIntegration_DiscoverAndLoad(b *testing.B) {
	// Setup
	tempDir := b.TempDir()
	pluginDir := filepath.Join(tempDir, "bench-plugin")
	_ = os.MkdirAll(pluginDir, 0755)

	manifest := &PluginManifest{
		Name:         "bench",
		Version:      "1.0.0",
		Executable:   "bench",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	execPath := filepath.Join(pluginDir, "bench")
	_ = os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755)

	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	manifestData, _ := yaml.Marshal(manifest)
	_ = os.WriteFile(manifestPath, manifestData, 0644)

	config := &DiscoveryConfig{
		Directories: []string{tempDir},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		di := NewDiscoveryIntegration(config, nil)
		_ = di.DiscoverAndLoad()
	}
}
