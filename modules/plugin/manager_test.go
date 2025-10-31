package plugin

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// createTestLogger creates a logger for testing
func createTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
}

// TestNewPluginManager tests PluginManager creation
func TestNewPluginManager(t *testing.T) {
	logger := createTestLogger()

	tests := []struct {
		name   string
		config *ManagerConfig
	}{
		{
			name:   "with default config",
			config: DefaultManagerConfig(),
		},
		{
			name:   "with nil config",
			config: nil,
		},
		{
			name: "with custom config",
			config: &ManagerConfig{
				PluginDirs:    []string{"./plugins", "./custom"},
				Enabled:       true,
				MaxPlugins:    50,
				LoadTimeout:   15 * time.Second,
				PluginTimeout: 5 * time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pm := NewPluginManager(tt.config, logger)

			if pm == nil {
				t.Fatal("expected non-nil PluginManager")
			}

			if pm.logger == nil {
				t.Fatal("expected logger to be set")
			}

			if pm.plugins == nil {
				t.Fatal("expected plugins map to be initialized")
			}

			if pm.config == nil {
				t.Fatal("expected config to be set")
			}
		})
	}
}

// TestPluginManagerDiscoverPlugins tests plugin discovery
func TestPluginManagerDiscoverPlugins(t *testing.T) {
	logger := createTestLogger()

	// Get testdata directory
	testdataDir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatalf("failed to get testdata path: %v", err)
	}

	// Create mock executables for valid plugins
	mockExec1 := filepath.Join(testdataDir, "test-generator")
	mockExec2 := filepath.Join(testdataDir, "transformer-binary")

	// Create empty files to simulate executables
	if err := os.WriteFile(mockExec1, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create mock executable: %v", err)
	}
	defer os.Remove(mockExec1)

	if err := os.WriteFile(mockExec2, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create mock executable: %v", err)
	}
	defer os.Remove(mockExec2)

	config := &ManagerConfig{
		PluginDirs:    []string{testdataDir},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	pm := NewPluginManager(config, logger)

	pluginNames, err := pm.DiscoverPlugins()
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	// Should discover 2 valid plugins (invalid-plugin will fail validation)
	if len(pluginNames) != 2 {
		t.Errorf("expected 2 plugins, got %d: %v", len(pluginNames), pluginNames)
	}

	// Check if plugins are registered
	for _, name := range pluginNames {
		if !pm.HasPlugin(name) {
			t.Errorf("plugin %s not registered", name)
		}

		plugin, err := pm.GetPlugin(name)
		if err != nil {
			t.Errorf("failed to get plugin %s: %v", name, err)
		}

		if plugin.GetState() != PluginStateDiscovered {
			t.Errorf("expected plugin %s to be in discovered state, got %s",
				name, plugin.GetState())
		}
	}
}

// TestPluginManagerDiscoverPluginsWithLimit tests plugin limit enforcement
func TestPluginManagerDiscoverPluginsWithLimit(t *testing.T) {
	logger := createTestLogger()

	testdataDir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatalf("failed to get testdata path: %v", err)
	}

	// Create mock executables
	mockExec1 := filepath.Join(testdataDir, "test-generator")
	mockExec2 := filepath.Join(testdataDir, "transformer-binary")

	if err := os.WriteFile(mockExec1, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create mock executable: %v", err)
	}
	defer os.Remove(mockExec1)

	if err := os.WriteFile(mockExec2, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create mock executable: %v", err)
	}
	defer os.Remove(mockExec2)

	config := &ManagerConfig{
		PluginDirs:    []string{testdataDir},
		Enabled:       true,
		MaxPlugins:    1, // Limit to 1 plugin
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	pm := NewPluginManager(config, logger)

	pluginNames, err := pm.DiscoverPlugins()
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	// Should only register 1 plugin due to limit
	if len(pluginNames) != 1 {
		t.Errorf("expected 1 plugin due to limit, got %d", len(pluginNames))
	}

	if pm.Count() != 1 {
		t.Errorf("expected 1 registered plugin, got %d", pm.Count())
	}
}

// TestPluginManagerGetPlugin tests plugin retrieval
func TestPluginManagerGetPlugin(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Test getting non-existent plugin
	_, err := pm.GetPlugin("non-existent")
	if err == nil {
		t.Error("expected error when getting non-existent plugin")
	}

	// Create and register a mock plugin
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}

	pm.plugins["test-plugin"] = NewManagedPlugin(metadata)

	// Test getting existing plugin
	plugin, err := pm.GetPlugin("test-plugin")
	if err != nil {
		t.Fatalf("failed to get plugin: %v", err)
	}

	if plugin.GetMetadata().Name != "test-plugin" {
		t.Errorf("expected plugin name 'test-plugin', got %s", plugin.GetMetadata().Name)
	}
}

// TestPluginManagerListPlugins tests listing all plugins
func TestPluginManagerListPlugins(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Initially empty
	infos := pm.ListPlugins()
	if len(infos) != 0 {
		t.Errorf("expected 0 plugins, got %d", len(infos))
	}

	// Add mock plugins
	for i := 0; i < 3; i++ {
		metadata := &PluginMetadata{
			Name:       "plugin-" + string(rune('A'+i)),
			Version:    "1.0.0",
			EntryPoint: "/tmp/test",
		}
		pm.plugins[metadata.Name] = NewManagedPlugin(metadata)
	}

	infos = pm.ListPlugins()
	if len(infos) != 3 {
		t.Errorf("expected 3 plugins, got %d", len(infos))
	}

	// Verify info contents
	for _, info := range infos {
		if info.Name == "" {
			t.Error("plugin info missing name")
		}
		if info.Version == "" {
			t.Error("plugin info missing version")
		}
		if info.State == "" {
			t.Error("plugin info missing state")
		}
	}
}

// TestPluginManagerGetStats tests statistics retrieval
func TestPluginManagerGetStats(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Add plugins in different states
	metadata1 := &PluginMetadata{Name: "plugin1", Version: "1.0.0", EntryPoint: "/tmp/p1"}
	plugin1 := NewManagedPlugin(metadata1)
	plugin1.setState(PluginStateDiscovered)
	pm.plugins["plugin1"] = plugin1

	metadata2 := &PluginMetadata{Name: "plugin2", Version: "1.0.0", EntryPoint: "/tmp/p2"}
	plugin2 := NewManagedPlugin(metadata2)
	plugin2.setState(PluginStateRunning)
	pm.plugins["plugin2"] = plugin2

	metadata3 := &PluginMetadata{Name: "plugin3", Version: "1.0.0", EntryPoint: "/tmp/p3"}
	plugin3 := NewManagedPlugin(metadata3)
	plugin3.setState(PluginStateError)
	pm.plugins["plugin3"] = plugin3

	stats := pm.GetStats()

	// Check total count
	totalPlugins, ok := stats["total_plugins"].(int)
	if !ok || totalPlugins != 3 {
		t.Errorf("expected 3 total plugins, got %v", stats["total_plugins"])
	}

	// Check state breakdown
	byState, ok := stats["by_state"].(map[string]int)
	if !ok {
		t.Fatal("expected by_state to be map[string]int")
	}

	if byState["discovered"] != 1 {
		t.Errorf("expected 1 discovered plugin, got %d", byState["discovered"])
	}
	if byState["running"] != 1 {
		t.Errorf("expected 1 running plugin, got %d", byState["running"])
	}
	if byState["error"] != 1 {
		t.Errorf("expected 1 error plugin, got %d", byState["error"])
	}
}

// TestPluginManagerHasPlugin tests plugin existence check
func TestPluginManagerHasPlugin(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Non-existent plugin
	if pm.HasPlugin("non-existent") {
		t.Error("HasPlugin returned true for non-existent plugin")
	}

	// Add plugin
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	pm.plugins["test"] = NewManagedPlugin(metadata)

	// Existing plugin
	if !pm.HasPlugin("test") {
		t.Error("HasPlugin returned false for existing plugin")
	}
}

// TestPluginManagerCount tests plugin count
func TestPluginManagerCount(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	if pm.Count() != 0 {
		t.Errorf("expected count 0, got %d", pm.Count())
	}

	// Add plugins
	for i := 0; i < 5; i++ {
		metadata := &PluginMetadata{
			Name:       "plugin-" + string(rune('A'+i)),
			Version:    "1.0.0",
			EntryPoint: "/tmp/test",
		}
		pm.plugins[metadata.Name] = NewManagedPlugin(metadata)
	}

	if pm.Count() != 5 {
		t.Errorf("expected count 5, got %d", pm.Count())
	}
}

// TestPluginManagerSetTimeout tests timeout configuration
func TestPluginManagerSetTimeout(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	originalTimeout := pm.config.PluginTimeout

	newTimeout := 20 * time.Second
	pm.SetTimeout(newTimeout)

	if pm.config.PluginTimeout != newTimeout {
		t.Errorf("expected timeout %v, got %v", newTimeout, pm.config.PluginTimeout)
	}

	if pm.config.PluginTimeout == originalTimeout {
		t.Error("timeout was not updated")
	}
}

// TestPluginManagerGetConfig tests configuration retrieval
func TestPluginManagerGetConfig(t *testing.T) {
	logger := createTestLogger()

	config := &ManagerConfig{
		PluginDirs:    []string{"./test"},
		Enabled:       true,
		MaxPlugins:    42,
		LoadTimeout:   15 * time.Second,
		PluginTimeout: 8 * time.Second,
	}

	pm := NewPluginManager(config, logger)

	retrievedConfig := pm.GetConfig()
	if retrievedConfig == nil {
		t.Fatal("GetConfig returned nil")
	}

	if retrievedConfig.MaxPlugins != 42 {
		t.Errorf("expected MaxPlugins 42, got %d", retrievedConfig.MaxPlugins)
	}

	if retrievedConfig.LoadTimeout != 15*time.Second {
		t.Errorf("expected LoadTimeout 15s, got %v", retrievedConfig.LoadTimeout)
	}
}

// TestPluginManagerConcurrentAccess tests thread safety
func TestPluginManagerConcurrentAccess(t *testing.T) {
	logger := createTestLogger()
	pm := NewPluginManager(DefaultManagerConfig(), logger)

	// Add some plugins
	for i := 0; i < 10; i++ {
		metadata := &PluginMetadata{
			Name:       "plugin-" + string(rune('A'+i)),
			Version:    "1.0.0",
			EntryPoint: "/tmp/test",
		}
		pm.plugins[metadata.Name] = NewManagedPlugin(metadata)
	}

	// Concurrent reads and writes
	done := make(chan bool)

	// Concurrent readers
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				_ = pm.ListPlugins()
				_ = pm.GetStats()
				_ = pm.Count()
				_ = pm.HasPlugin("plugin-A")
			}
			done <- true
		}()
	}

	// Wait for completion
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestDefaultManagerConfig tests default configuration
func TestDefaultManagerConfig(t *testing.T) {
	config := DefaultManagerConfig()

	if config == nil {
		t.Fatal("DefaultManagerConfig returned nil")
	}

	if len(config.PluginDirs) == 0 {
		t.Error("expected at least one plugin directory")
	}

	if !config.Enabled {
		t.Error("expected Enabled to be true by default")
	}

	if config.MaxPlugins <= 0 {
		t.Error("expected positive MaxPlugins")
	}

	if config.LoadTimeout <= 0 {
		t.Error("expected positive LoadTimeout")
	}

	if config.PluginTimeout <= 0 {
		t.Error("expected positive PluginTimeout")
	}
}
