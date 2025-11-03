package plugins

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestNewPluginDiscovery tests creating a new discovery instance
func TestNewPluginDiscovery(t *testing.T) {
	tests := []struct {
		name   string
		config *DiscoveryConfig
		check  func(t *testing.T, pd *PluginDiscovery)
	}{
		{
			name:   "default config",
			config: nil,
			check: func(t *testing.T, pd *PluginDiscovery) {
				assert.NotNil(t, pd)
				assert.NotEmpty(t, pd.directories)
				assert.False(t, pd.enableAutoReload)
				assert.Equal(t, 30*time.Second, pd.watchInterval)
			},
		},
		{
			name: "custom config",
			config: &DiscoveryConfig{
				Directories:      []string{"./test-plugins"},
				EnableAutoReload: true,
				WatchInterval:    10 * time.Second,
			},
			check: func(t *testing.T, pd *PluginDiscovery) {
				assert.NotNil(t, pd)
				assert.True(t, pd.enableAutoReload)
				assert.Equal(t, 10*time.Second, pd.watchInterval)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pd := NewPluginDiscovery(tt.config)
			tt.check(t, pd)
		})
	}
}

// TestPluginDiscovery_Discover tests plugin discovery
func TestPluginDiscovery_Discover(t *testing.T) {
	// Create temporary test directory structure
	tmpDir := t.TempDir()

	// Create test plugin directories
	plugin1Dir := filepath.Join(tmpDir, "plugin1")
	plugin2Dir := filepath.Join(tmpDir, "plugin2")
	invalidDir := filepath.Join(tmpDir, "invalid")

	require.NoError(t, os.MkdirAll(plugin1Dir, 0755))
	require.NoError(t, os.MkdirAll(plugin2Dir, 0755))
	require.NoError(t, os.MkdirAll(invalidDir, 0755))

	// Create valid plugin manifests
	plugin1Manifest := &PluginManifest{
		Name:         "test-plugin-1",
		Version:      "1.0.0",
		Description:  "Test plugin 1",
		Executable:   "./test-plugin",
		Protocol:     "grpc",
		Capabilities: []string{"test", "validation"},
		Dependencies: []string{},
	}

	plugin2Manifest := &PluginManifest{
		Name:         "test-plugin-2",
		Version:      "2.0.0",
		Description:  "Test plugin 2",
		Executable:   "./test-plugin",
		Protocol:     "net-rpc",
		Capabilities: []string{"generation"},
		Dependencies: []string{"test-plugin-1"},
	}

	// Write manifests
	writeManifest(t, filepath.Join(plugin1Dir, "plugin.yaml"), plugin1Manifest)
	writeManifest(t, filepath.Join(plugin2Dir, "manifest.yaml"), plugin2Manifest)

	// Create executables
	require.NoError(t, os.WriteFile(filepath.Join(plugin1Dir, "test-plugin"), []byte("#!/bin/sh\n"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(plugin2Dir, "test-plugin"), []byte("#!/bin/sh\n"), 0755))

	// Create invalid manifest (missing required fields)
	invalidManifest := map[string]interface{}{
		"name": "invalid-plugin",
		// Missing version, executable, protocol, capabilities
	}
	writeInvalidManifest(t, filepath.Join(invalidDir, "plugin.yaml"), invalidManifest)

	// Create discovery with test directory
	config := &DiscoveryConfig{
		Directories:      []string{tmpDir},
		EnableAutoReload: false,
		WatchInterval:    1 * time.Second,
	}
	pd := NewPluginDiscovery(config)

	// Discover plugins
	plugins, err := pd.Discover()
	assert.NoError(t, err)

	// Count valid plugins
	validCount := 0
	for _, p := range plugins {
		if p.Valid {
			validCount++
		}
	}
	assert.Equal(t, 2, validCount, "Should have 2 valid plugins")

	// Verify plugin 1
	plugin1, err := pd.GetDiscoveredPlugin("test-plugin-1")
	require.NoError(t, err)
	assert.Equal(t, "test-plugin-1", plugin1.Manifest.Name)
	assert.Equal(t, "1.0.0", plugin1.Manifest.Version)
	assert.True(t, plugin1.Valid)
	assert.Empty(t, plugin1.ValidationErrors)

	// Verify plugin 2
	plugin2, err := pd.GetDiscoveredPlugin("test-plugin-2")
	require.NoError(t, err)
	assert.Equal(t, "test-plugin-2", plugin2.Manifest.Name)
	assert.Equal(t, "2.0.0", plugin2.Manifest.Version)
	assert.True(t, plugin2.Valid)
}

// TestPluginDiscovery_ValidationErrors tests handling of invalid plugins
func TestPluginDiscovery_ValidationErrors(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name          string
		manifest      *PluginManifest
		expectError   bool
		errorContains string
	}{
		{
			name: "missing name",
			manifest: &PluginManifest{
				Version:      "1.0.0",
				Executable:   "./plugin",
				Protocol:     "grpc",
				Capabilities: []string{"test"},
			},
			expectError:   true,
			errorContains: "name is required",
		},
		{
			name: "missing version",
			manifest: &PluginManifest{
				Name:         "test-plugin",
				Executable:   "./plugin",
				Protocol:     "grpc",
				Capabilities: []string{"test"},
			},
			expectError:   true,
			errorContains: "version is required",
		},
		{
			name: "missing executable",
			manifest: &PluginManifest{
				Name:         "test-plugin",
				Version:      "1.0.0",
				Protocol:     "grpc",
				Capabilities: []string{"test"},
			},
			expectError:   true,
			errorContains: "executable is required",
		},
		{
			name: "invalid protocol",
			manifest: &PluginManifest{
				Name:         "test-plugin",
				Version:      "1.0.0",
				Executable:   "./plugin",
				Protocol:     "invalid",
				Capabilities: []string{"test"},
			},
			expectError:   true,
			errorContains: "invalid protocol",
		},
		{
			name: "missing capabilities",
			manifest: &PluginManifest{
				Name:       "test-plugin",
				Version:    "1.0.0",
				Executable: "./plugin",
				Protocol:   "grpc",
			},
			expectError:   true,
			errorContains: "at least one capability",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pd := NewPluginDiscovery(&DiscoveryConfig{
				Directories: []string{tmpDir},
			})

			err := pd.validateManifest(tt.manifest)
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorContains)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestPluginDiscovery_DirectoryManagement tests adding and removing directories
func TestPluginDiscovery_DirectoryManagement(t *testing.T) {
	tmpDir1 := t.TempDir()
	tmpDir2 := t.TempDir()

	pd := NewPluginDiscovery(&DiscoveryConfig{
		Directories: []string{tmpDir1},
	})

	// Check initial directories
	dirs := pd.GetDirectories()
	assert.Contains(t, dirs, tmpDir1)

	// Add new directory
	err := pd.AddDirectory(tmpDir2)
	assert.NoError(t, err)

	dirs = pd.GetDirectories()
	assert.Contains(t, dirs, tmpDir2)

	// Try adding duplicate
	err = pd.AddDirectory(tmpDir2)
	assert.Error(t, err) // Should return error for duplicate directory

	// Remove directory
	err = pd.RemoveDirectory(tmpDir2)
	assert.NoError(t, err)

	dirs = pd.GetDirectories()
	assert.NotContains(t, dirs, tmpDir2)

	// Try removing non-existent directory
	err = pd.RemoveDirectory("/non/existent")
	assert.Error(t, err)
}

// TestPluginDiscovery_Watch tests directory watching functionality
func TestPluginDiscovery_Watch(t *testing.T) {
	tmpDir := t.TempDir()
	pluginDir := filepath.Join(tmpDir, "watch-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Track discovery events (with mutex for race-free access)
	var mu sync.Mutex
	events := make([]DiscoveryEvent, 0)
	eventPlugins := make([]*DiscoveredPlugin, 0)

	config := &DiscoveryConfig{
		Directories:      []string{tmpDir},
		EnableAutoReload: true,
		WatchInterval:    100 * time.Millisecond,
		OnChange: func(plugin *DiscoveredPlugin, event DiscoveryEvent) {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, event)
			eventPlugins = append(eventPlugins, plugin)
		},
	}

	pd := NewPluginDiscovery(config)

	// Start watching in background
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	watchDone := make(chan error)
	go func() {
		watchDone <- pd.Watch(ctx)
	}()

	// Wait for initial scan
	time.Sleep(200 * time.Millisecond)

	// Add a new plugin
	manifest := &PluginManifest{
		Name:         "watch-test",
		Version:      "1.0.0",
		Executable:   "./plugin",
		Protocol:     "grpc",
		Capabilities: []string{"test"},
	}
	writeManifest(t, filepath.Join(pluginDir, "plugin.yaml"), manifest)
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin"), []byte("#!/bin/sh\n"), 0755))

	// Wait for discovery
	time.Sleep(300 * time.Millisecond)

	// Check that plugin was discovered
	mu.Lock()
	discoveryFound := false
	for _, e := range events {
		if e == EventPluginDiscovered {
			discoveryFound = true
			break
		}
	}
	mu.Unlock()
	assert.True(t, discoveryFound, "expected EventPluginDiscovered")

	// Update the manifest
	manifest.Version = "2.0.0"
	writeManifest(t, filepath.Join(pluginDir, "plugin.yaml"), manifest)

	// Wait for update detection
	time.Sleep(300 * time.Millisecond)

	// Check for update event
	mu.Lock()
	updateFound := false
	for _, e := range events {
		if e == EventPluginUpdated {
			updateFound = true
			break
		}
	}
	mu.Unlock()
	assert.True(t, updateFound, "expected EventPluginUpdated")

	// Stop watching
	pd.StopWatching()
	<-watchDone
}

// TestPluginDiscovery_RefreshPlugin tests refreshing a specific plugin
func TestPluginDiscovery_RefreshPlugin(t *testing.T) {
	tmpDir := t.TempDir()
	pluginDir := filepath.Join(tmpDir, "refresh-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Create initial manifest
	manifest := &PluginManifest{
		Name:         "refresh-test",
		Version:      "1.0.0",
		Executable:   "./plugin",
		Protocol:     "grpc",
		Capabilities: []string{"test"},
	}
	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	writeManifest(t, manifestPath, manifest)
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin"), []byte("#!/bin/sh\n"), 0755))

	pd := NewPluginDiscovery(&DiscoveryConfig{
		Directories: []string{tmpDir},
	})

	// Initial discovery
	_, err := pd.Discover()
	require.NoError(t, err)

	// Get original plugin
	original, err := pd.GetDiscoveredPlugin("refresh-test")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", original.Manifest.Version)

	// Update manifest
	manifest.Version = "2.0.0"
	writeManifest(t, manifestPath, manifest)

	// Refresh the plugin
	err = pd.RefreshPlugin("refresh-test")
	require.NoError(t, err)

	// Check updated plugin
	updated, err := pd.GetDiscoveredPlugin("refresh-test")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", updated.Manifest.Version)
}

// TestPluginDiscovery_GetStats tests statistics collection
func TestPluginDiscovery_GetStats(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple plugins with different protocols and capabilities
	plugins := []struct {
		name         string
		protocol     string
		capabilities []string
	}{
		{"plugin1", "grpc", []string{"test", "validation"}},
		{"plugin2", "grpc", []string{"generation"}},
		{"plugin3", "net-rpc", []string{"test", "generation"}},
	}

	for _, p := range plugins {
		pluginDir := filepath.Join(tmpDir, p.name)
		require.NoError(t, os.MkdirAll(pluginDir, 0755))

		manifest := &PluginManifest{
			Name:         p.name,
			Version:      "1.0.0",
			Executable:   "./plugin",
			Protocol:     p.protocol,
			Capabilities: p.capabilities,
		}
		writeManifest(t, filepath.Join(pluginDir, "plugin.yaml"), manifest)
		require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin"), []byte("#!/bin/sh\n"), 0755))
	}

	pd := NewPluginDiscovery(&DiscoveryConfig{
		Directories: []string{tmpDir},
	})

	_, err := pd.Discover()
	require.NoError(t, err)

	stats := pd.GetStats()
	assert.Equal(t, 3, stats["total_discovered"])
	assert.Equal(t, 3, stats["valid_plugins"])
	assert.Equal(t, 0, stats["invalid_plugins"])

	protocols := stats["protocols"].(map[string]int)
	assert.Equal(t, 2, protocols["grpc"])
	assert.Equal(t, 1, protocols["net-rpc"])

	capabilities := stats["capabilities"].(map[string]int)
	assert.Equal(t, 2, capabilities["test"])
	assert.Equal(t, 2, capabilities["generation"])
	assert.Equal(t, 1, capabilities["validation"])
}

// TestPluginManifest_ConfigSchema tests plugin configuration schema
func TestPluginManifest_ConfigSchema(t *testing.T) {
	tmpDir := t.TempDir()
	pluginDir := filepath.Join(tmpDir, "schema-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Create manifest with config schema
	manifest := &PluginManifest{
		Name:         "schema-test",
		Version:      "1.0.0",
		Executable:   "./plugin",
		Protocol:     "grpc",
		Capabilities: []string{"test"},
		ConfigSchema: &ConfigSchema{
			Description: "Test plugin configuration",
			Required:    []string{"api_key"},
			Fields: []FieldSchema{
				{
					Name:        "api_key",
					Type:        "string",
					Description: "API key for authentication",
					Required:    true,
				},
				{
					Name:         "timeout",
					Type:         "integer",
					Description:  "Operation timeout in seconds",
					DefaultValue: "30",
					Required:     false,
				},
				{
					Name:          "log_level",
					Type:          "string",
					Description:   "Logging level",
					DefaultValue:  "info",
					AllowedValues: []string{"debug", "info", "warn", "error"},
					Required:      false,
				},
			},
		},
	}

	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	writeManifest(t, manifestPath, manifest)
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin"), []byte("#!/bin/sh\n"), 0755))

	pd := NewPluginDiscovery(&DiscoveryConfig{
		Directories: []string{tmpDir},
	})

	plugins, err := pd.Discover()
	require.NoError(t, err)
	assert.Len(t, plugins, 1)

	plugin := plugins[0]
	assert.NotNil(t, plugin.Manifest.ConfigSchema)
	assert.Equal(t, "Test plugin configuration", plugin.Manifest.ConfigSchema.Description)
	assert.Contains(t, plugin.Manifest.ConfigSchema.Required, "api_key")
	assert.Len(t, plugin.Manifest.ConfigSchema.Fields, 3)
}

// TestPluginManifest_Requirements tests plugin requirements
func TestPluginManifest_Requirements(t *testing.T) {
	tmpDir := t.TempDir()
	pluginDir := filepath.Join(tmpDir, "requirements-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Create manifest with requirements
	manifest := &PluginManifest{
		Name:         "requirements-test",
		Version:      "1.0.0",
		Executable:   "./plugin",
		Protocol:     "grpc",
		Capabilities: []string{"test"},
		Requirements: &PluginRequirements{
			MinGoMetaVersion: "1.2.0",
			OS:               []string{"linux", "darwin"},
			Arch:             []string{"amd64", "arm64"},
			Resources: &ResourceRequirements{
				MinMemoryMB:    512,
				MinCPUCores:    2.0,
				MinDiskSpaceMB: 100,
			},
		},
	}

	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	writeManifest(t, manifestPath, manifest)
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin"), []byte("#!/bin/sh\n"), 0755))

	pd := NewPluginDiscovery(&DiscoveryConfig{
		Directories: []string{tmpDir},
	})

	plugins, err := pd.Discover()
	require.NoError(t, err)
	assert.Len(t, plugins, 1)

	plugin := plugins[0]
	assert.NotNil(t, plugin.Manifest.Requirements)
	assert.Equal(t, "1.2.0", plugin.Manifest.Requirements.MinGoMetaVersion)
	assert.Contains(t, plugin.Manifest.Requirements.OS, "linux")
	assert.Contains(t, plugin.Manifest.Requirements.Arch, "amd64")
	assert.Equal(t, 512, plugin.Manifest.Requirements.Resources.MinMemoryMB)
}

// TestDiscoveryConfig_Defaults tests default configuration
func TestDiscoveryConfig_Defaults(t *testing.T) {
	config := DefaultDiscoveryConfig()

	assert.NotNil(t, config)
	assert.NotEmpty(t, config.Directories)
	assert.False(t, config.EnableAutoReload)
	assert.Equal(t, 30*time.Second, config.WatchInterval)
	assert.Nil(t, config.OnChange)
}

// TestPluginDiscovery_MissingExecutable tests handling of missing executables
func TestPluginDiscovery_MissingExecutable(t *testing.T) {
	tmpDir := t.TempDir()
	pluginDir := filepath.Join(tmpDir, "missing-exec")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Create manifest without creating the executable
	manifest := &PluginManifest{
		Name:         "missing-exec-test",
		Version:      "1.0.0",
		Executable:   "./non-existent",
		Protocol:     "grpc",
		Capabilities: []string{"test"},
	}
	writeManifest(t, filepath.Join(pluginDir, "plugin.yaml"), manifest)

	pd := NewPluginDiscovery(&DiscoveryConfig{
		Directories: []string{tmpDir},
	})

	plugins, err := pd.Discover()
	assert.NoError(t, err)    // Discovery succeeds but plugin is marked invalid
	assert.Len(t, plugins, 0) // No valid plugins found
}

// TestPluginDiscovery_EmptyDirectory tests discovery in empty directory
func TestPluginDiscovery_EmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	pd := NewPluginDiscovery(&DiscoveryConfig{
		Directories: []string{tmpDir},
	})

	plugins, err := pd.Discover()
	assert.NoError(t, err)
	assert.Empty(t, plugins)
}

// TestPluginDiscovery_NonExistentDirectory tests discovery with non-existent directory
func TestPluginDiscovery_NonExistentDirectory(t *testing.T) {
	pd := NewPluginDiscovery(&DiscoveryConfig{
		Directories: []string{"/non/existent/directory"},
	})

	plugins, err := pd.Discover()
	assert.NoError(t, err) // Should not error, just skip
	assert.Empty(t, plugins)
}

// Helper functions

func writeManifest(t *testing.T, path string, manifest *PluginManifest) {
	data, err := yaml.Marshal(manifest)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0644))
}

func writeInvalidManifest(t *testing.T, path string, data interface{}) {
	bytes, err := yaml.Marshal(data)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, bytes, 0644))
}
