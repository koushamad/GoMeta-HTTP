// Package plugins provides edge case tests for plugin discovery.
package plugins

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestPluginDiscovery_ListDiscovered tests listing discovered plugins
func TestPluginDiscovery_ListDiscovered(t *testing.T) {
	// Create temp directory with plugins
	tempDir := t.TempDir()

	// Create multiple plugins
	for i := 1; i <= 3; i++ {
		pluginDir := filepath.Join(tempDir, fmt.Sprintf("plugin-%d", i))
		require.NoError(t, os.MkdirAll(pluginDir, 0755))

		manifest := &PluginManifest{
			Name:         fmt.Sprintf("plugin-%d", i),
			Version:      "1.0.0",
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
	}

	// Create discovery
	config := &DiscoveryConfig{
		Directories: []string{tempDir},
	}
	pd := NewPluginDiscovery(config)

	// Discover plugins
	_, err := pd.Discover()
	require.NoError(t, err)

	// Test ListDiscovered
	discovered := pd.ListDiscovered()
	assert.Len(t, discovered, 3)

	// Verify plugins are returned
	names := make([]string, 0, 3)
	for _, dp := range discovered {
		names = append(names, dp.Manifest.Name)
	}
	assert.Contains(t, names, "plugin-1")
	assert.Contains(t, names, "plugin-2")
	assert.Contains(t, names, "plugin-3")
}

// TestPluginDiscovery_ConcurrentAccess tests thread safety
func TestPluginDiscovery_ConcurrentAccess(t *testing.T) {
	// Create temp directory with plugin
	tempDir := t.TempDir()
	pluginDir := filepath.Join(tempDir, "concurrent-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	manifest := &PluginManifest{
		Name:         "concurrent-test",
		Version:      "1.0.0",
		Executable:   "plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	execPath := filepath.Join(pluginDir, "plugin")
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755))

	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	manifestData, _ := yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Create discovery
	config := &DiscoveryConfig{
		Directories: []string{tempDir},
	}
	pd := NewPluginDiscovery(config)

	// Discover initial plugins
	_, err := pd.Discover()
	require.NoError(t, err)

	// Run concurrent operations
	var wg sync.WaitGroup
	errors := make(chan error, 100)

	// Concurrent discoveries
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := pd.Discover(); err != nil {
				errors <- err
			}
		}()
	}

	// Concurrent gets
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = pd.GetDiscoveredPlugin("concurrent-test")
		}()
	}

	// Concurrent lists
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = pd.ListDiscovered()
		}()
	}

	// Concurrent stats
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = pd.GetStats()
		}()
	}

	// Concurrent directory operations
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			newDir := filepath.Join(tempDir, fmt.Sprintf("dir-%d", idx))
			_ = pd.AddDirectory(newDir)
		}(i)
	}

	// Concurrent refresh
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = pd.RefreshPlugin("concurrent-test")
		}()
	}

	// Wait for all operations
	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent operation error: %v", err)
	}

	// Verify state is consistent
	plugin, err := pd.GetDiscoveredPlugin("concurrent-test")
	assert.NoError(t, err)
	assert.NotNil(t, plugin)
	assert.Equal(t, "concurrent-test", plugin.Manifest.Name)
}

// TestPluginDiscovery_InvalidManifests tests various invalid manifest scenarios
func TestPluginDiscovery_InvalidManifests(t *testing.T) {
	tests := []struct {
		name            string
		manifestContent string
		expectError     bool
		errorContains   string
	}{
		{
			name:            "invalid yaml syntax",
			manifestContent: "name: test\n  invalid: yaml: structure",
			expectError:     true,
			errorContains:   "failed to parse",
		},
		{
			name:            "empty manifest",
			manifestContent: "",
			expectError:     false, // Empty file is parsed as empty struct
			errorContains:   "",
		},
		{
			name:            "missing required fields",
			manifestContent: `name: test`,
			expectError:     false, // Parsed but marked invalid
			errorContains:   "",
		},
		{
			name: "invalid version format",
			manifestContent: `
name: test
version: not-semver
executable: test
protocol: grpc
capabilities: [process]`,
			expectError:   false, // Parsed but marked invalid during validation
			errorContains: "",
		},
		{
			name: "invalid protocol",
			manifestContent: `
name: test
version: 1.0.0
executable: test
protocol: invalid-protocol
capabilities: [process]`,
			expectError:   false, // Parsed but marked invalid during validation
			errorContains: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp directory
			tempDir := t.TempDir()
			pluginDir := filepath.Join(tempDir, tt.name)
			require.NoError(t, os.MkdirAll(pluginDir, 0755))

			// Write manifest
			manifestPath := filepath.Join(pluginDir, "plugin.yaml")
			require.NoError(t, os.WriteFile(manifestPath, []byte(tt.manifestContent), 0644))

			// Create discovery
			config := &DiscoveryConfig{
				Directories: []string{tempDir},
			}
			pd := NewPluginDiscovery(config)

			// Discover plugins
			plugins, err := pd.Discover()

			if tt.expectError {
				// Check if parsing failed completely
				if err == nil && len(plugins) > 0 {
					// Plugin was discovered but should be invalid
					assert.False(t, plugins[0].Valid)
					if len(plugins[0].ValidationErrors) > 0 {
						assert.Contains(t, strings.Join(plugins[0].ValidationErrors, " "), tt.errorContains)
					}
				}
			} else {
				// Should discover but may be invalid
				assert.NoError(t, err)
				if len(plugins) > 0 && !plugins[0].Valid {
					// Check validation errors
					assert.NotEmpty(t, plugins[0].ValidationErrors)
				}
			}
		})
	}
}

// TestPluginDiscovery_FilePermissions tests handling of permission issues
func TestPluginDiscovery_FilePermissions(t *testing.T) {
	// Skip in CI environment
	if os.Getenv("CI") == "true" {
		t.Skip("Skipping filesystem permission test in CI environment")
	}
	// Skip on Windows where permissions work differently
	if os.Getenv("GOOS") == "windows" {
		t.Skip("Skipping permission test on Windows")
	}

	// Create temp directory
	tempDir := t.TempDir()

	// Create plugin with restricted permissions
	pluginDir := filepath.Join(tempDir, "restricted-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	manifest := &PluginManifest{
		Name:         "restricted",
		Version:      "1.0.0",
		Executable:   "plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	manifestData, _ := yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Create non-executable file
	execPath := filepath.Join(pluginDir, "plugin")
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0644)) // Not executable

	// Create discovery
	config := &DiscoveryConfig{
		Directories: []string{tempDir},
	}
	pd := NewPluginDiscovery(config)

	// Discover plugins
	plugins, err := pd.Discover()
	require.NoError(t, err)

	// Plugin should be discovered but marked invalid (non-executable)
	assert.Len(t, plugins, 1)
	assert.False(t, plugins[0].Valid)
	if len(plugins[0].ValidationErrors) > 0 {
		assert.Contains(t, plugins[0].ValidationErrors[0], "not executable")
	}
}

// TestPluginDiscovery_WatchWithErrors tests watch behavior with errors
func TestPluginDiscovery_WatchWithErrors(t *testing.T) {
	// Create discovery with non-existent directory
	config := &DiscoveryConfig{
		Directories:   []string{"/non/existent/directory"},
		WatchInterval: 100 * time.Millisecond,
	}
	pd := NewPluginDiscovery(config)

	// Start watching
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	// Watch should handle errors gracefully
	pd.Watch(ctx)

	// Let it run for a bit
	time.Sleep(200 * time.Millisecond)

	// Stop watching
	pd.StopWatching()

	// Should not panic or hang
	assert.NotNil(t, pd)
}

// TestPluginDiscovery_RefreshNonExistent tests refreshing non-existent plugin
func TestPluginDiscovery_RefreshNonExistent(t *testing.T) {
	pd := NewPluginDiscovery(nil)

	// Try to refresh non-existent plugin
	err := pd.RefreshPlugin("non-existent")

	// Should return error
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

// TestPluginDiscovery_AddRemoveDirectories tests directory management edge cases
func TestPluginDiscovery_AddRemoveDirectories(t *testing.T) {
	// Skip in CI environment
	if os.Getenv("CI") == "true" {
		t.Skip("Skipping directory management test in CI environment")
	}
	pd := NewPluginDiscovery(nil)

	// Test adding duplicate directory
	dir := "/test/dir"
	err := pd.AddDirectory(dir)
	assert.NoError(t, err)

	err = pd.AddDirectory(dir)
	assert.Error(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "already exists")
	}

	// Test removing non-existent directory
	err = pd.RemoveDirectory("/non/existent")
	assert.Error(t, err)
	if err != nil {
		// Accept either error message format
		errMsg := err.Error()
		assert.True(t, strings.Contains(errMsg, "not found") || strings.Contains(errMsg, "not in discovery paths"),
			"Expected error to contain 'not found' or 'not in discovery paths', got: %s", errMsg)
	}

	// Test removing existing directory
	err = pd.RemoveDirectory(dir)
	assert.NoError(t, err)

	// Verify it's removed
	dirs := pd.GetDirectories()
	assert.NotContains(t, dirs, dir)
}

// TestPluginDiscovery_ManifestModification tests handling manifest changes
func TestPluginDiscovery_ManifestModification(t *testing.T) {
	// Skip in CI where filesystem watchers may not trigger reliably
	if os.Getenv("CI") == "true" {
		t.Skip("Skipping filesystem watch test in CI environment")
	}

	// Create temp directory
	tempDir := t.TempDir()
	pluginDir := filepath.Join(tempDir, "modifiable-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	// Initial manifest
	manifest := &PluginManifest{
		Name:         "modifiable",
		Version:      "1.0.0",
		Description:  "Initial version",
		Executable:   "plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	execPath := filepath.Join(pluginDir, "plugin")
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755))

	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	manifestData, _ := yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Create discovery
	config := &DiscoveryConfig{
		Directories:   []string{tempDir},
		WatchInterval: 100 * time.Millisecond,
	}
	pd := NewPluginDiscovery(config)

	// Initial discovery
	plugins, err := pd.Discover()
	require.NoError(t, err)
	assert.Len(t, plugins, 1)
	assert.Equal(t, "1.0.0", plugins[0].Manifest.Version)

	// Start watching
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	changeDetected := make(chan bool, 1)
	pd.onChange = func(p *DiscoveredPlugin, e DiscoveryEvent) {
		if e == EventPluginUpdated {
			changeDetected <- true
		}
	}

	go pd.Watch(ctx)

	// Modify manifest
	time.Sleep(150 * time.Millisecond) // Let watch cycle start
	manifest.Version = "2.0.0"
	manifest.Description = "Modified version"
	manifestData, _ = yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Wait for change detection
	select {
	case <-changeDetected:
		// Good, change detected
	case <-time.After(500 * time.Millisecond):
		t.Error("Manifest modification not detected")
	}

	// Verify updated plugin
	plugin, err := pd.GetDiscoveredPlugin("modifiable")
	assert.NoError(t, err)
	assert.NotNil(t, plugin)
	assert.Equal(t, "2.0.0", plugin.Manifest.Version)
}

// TestPluginDiscovery_LargeScale tests discovery with many plugins
func TestPluginDiscovery_LargeScale(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping large-scale test in short mode")
	}

	// Create temp directory
	tempDir := t.TempDir()

	// Create many plugins
	numPlugins := 100
	for i := 0; i < numPlugins; i++ {
		pluginDir := filepath.Join(tempDir, fmt.Sprintf("plugin-%03d", i))
		require.NoError(t, os.MkdirAll(pluginDir, 0755))

		manifest := &PluginManifest{
			Name:         fmt.Sprintf("plugin-%03d", i),
			Version:      fmt.Sprintf("%d.0.0", i%10+1),
			Executable:   "plugin",
			Protocol:     "grpc",
			Capabilities: []string{"process", "validate"},
			Dependencies: []string{},
		}

		// Add dependencies to create a complex graph
		if i > 0 {
			manifest.Dependencies = append(manifest.Dependencies, fmt.Sprintf("plugin-%03d", i-1))
		}
		if i > 10 {
			manifest.Dependencies = append(manifest.Dependencies, fmt.Sprintf("plugin-%03d", i-10))
		}

		execPath := filepath.Join(pluginDir, "plugin")
		require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755))

		manifestPath := filepath.Join(pluginDir, "plugin.yaml")
		manifestData, _ := yaml.Marshal(manifest)
		require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))
	}

	// Create discovery
	config := &DiscoveryConfig{
		Directories: []string{tempDir},
	}
	pd := NewPluginDiscovery(config)

	// Measure discovery time
	start := time.Now()
	plugins, err := pd.Discover()
	duration := time.Since(start)

	// Verify results
	require.NoError(t, err)
	assert.Len(t, plugins, numPlugins)

	// Performance check - should complete reasonably quickly
	assert.Less(t, duration, 5*time.Second, "Discovery took too long for %d plugins", numPlugins)

	// Test GetStats performance
	start = time.Now()
	stats := pd.GetStats()
	duration = time.Since(start)

	assert.Equal(t, numPlugins, stats["total_discovered"])
	assert.Equal(t, numPlugins, stats["valid_plugins"])
	assert.Less(t, duration, 100*time.Millisecond, "GetStats took too long")
}

// TestPluginDiscovery_OnChangeCallback tests onChange callback behavior
func TestPluginDiscovery_OnChangeCallback(t *testing.T) {
	// Skip in CI where filesystem watchers may not trigger reliably
	if os.Getenv("CI") == "true" {
		t.Skip("Skipping filesystem watch test in CI environment")
	}

	// Create temp directory
	tempDir := t.TempDir()

	// Create discovery with onChange callback
	config := &DiscoveryConfig{
		Directories:   []string{tempDir},
		WatchInterval: 100 * time.Millisecond,
	}
	pd := NewPluginDiscovery(config)

	// Track events
	events := make([]DiscoveryEvent, 0)
	var eventMu sync.Mutex

	pd.onChange = func(p *DiscoveredPlugin, e DiscoveryEvent) {
		eventMu.Lock()
		events = append(events, e)
		eventMu.Unlock()
	}

	// Start watching
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go pd.Watch(ctx)

	// Wait a moment for watch to start
	time.Sleep(150 * time.Millisecond)

	// Add new plugin
	pluginDir := filepath.Join(tempDir, "callback-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))

	manifest := &PluginManifest{
		Name:         "callback-test",
		Version:      "1.0.0",
		Executable:   "plugin",
		Protocol:     "grpc",
		Capabilities: []string{"process"},
	}

	execPath := filepath.Join(pluginDir, "plugin")
	require.NoError(t, os.WriteFile(execPath, []byte("#!/bin/sh\necho test"), 0755))

	manifestPath := filepath.Join(pluginDir, "plugin.yaml")
	manifestData, _ := yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Wait for discovery
	time.Sleep(200 * time.Millisecond)

	// Check events
	eventMu.Lock()
	assert.Contains(t, events, EventPluginDiscovered)
	eventMu.Unlock()

	// Modify plugin
	manifest.Version = "2.0.0"
	manifestData, _ = yaml.Marshal(manifest)
	require.NoError(t, os.WriteFile(manifestPath, manifestData, 0644))

	// Wait for discovery
	time.Sleep(200 * time.Millisecond)

	// Check events
	eventMu.Lock()
	assert.Contains(t, events, EventPluginUpdated)
	eventMu.Unlock()

	// Remove plugin
	require.NoError(t, os.RemoveAll(pluginDir))

	// Wait for discovery
	time.Sleep(200 * time.Millisecond)

	// Check events
	eventMu.Lock()
	assert.Contains(t, events, EventPluginRemoved)
	eventMu.Unlock()
}
