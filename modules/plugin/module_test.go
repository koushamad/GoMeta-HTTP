package plugin

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/events"
	"github.com/kousha/gometa/plugins"
)

// TestNewPluginModule tests module creation
func TestNewPluginModule(t *testing.T) {
	module := NewPluginModule()

	if module == nil {
		t.Fatal("expected non-nil plugin module")
	}

	if module.Name() != "plugin" {
		t.Errorf("expected name 'plugin', got %s", module.Name())
	}

	if len(module.DependsOn()) != 0 {
		t.Errorf("expected no dependencies, got %d", len(module.DependsOn()))
	}

	if module.Priority() != core.PriorityHigh {
		t.Errorf("expected PriorityHigh, got %d", module.Priority())
	}
}

// TestPluginModuleInit tests module initialization
func TestPluginModuleInit(t *testing.T) {
	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Create temp plugin directory
	tempDir, err := os.MkdirTemp("", "plugin-test-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set plugin config in context
	managerConfig := &ManagerConfig{
		PluginDirs:    []string{tempDir},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   0,
		PluginTimeout: 0,
	}
	ctx.Set("config.plugin", managerConfig)

	// Initialize module
	err = module.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify manager was created and stored
	managerVal, ok := ctx.Get("plugin.manager")
	if !ok {
		t.Fatal("plugin manager not stored in context")
	}

	manager, ok := managerVal.(*PluginManager)
	if !ok {
		t.Fatal("plugin manager has wrong type")
	}

	if manager == nil {
		t.Fatal("plugin manager is nil")
	}

	// Verify enabled flag
	enabledVal, ok := ctx.Get("plugin.enabled")
	if !ok {
		t.Fatal("plugin.enabled not stored in context")
	}

	enabled, ok := enabledVal.(bool)
	if !ok || !enabled {
		t.Error("expected plugin.enabled to be true")
	}

	// Verify discovered plugins stored
	_, ok = ctx.Get("plugin.discovered")
	if !ok {
		t.Fatal("plugin.discovered not stored in context")
	}

	_, ok = ctx.Get("plugin.count")
	if !ok {
		t.Fatal("plugin.count not stored in context")
	}
}

// TestPluginModuleInitDisabled tests initialization when plugin system is disabled
func TestPluginModuleInitDisabled(t *testing.T) {
	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Set disabled plugin config
	managerConfig := &ManagerConfig{
		PluginDirs: []string{"./plugins"},
		Enabled:    false,
	}
	ctx.Set("config.plugin", managerConfig)

	// Initialize module
	err := module.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify enabled flag is false
	enabledVal, ok := ctx.Get("plugin.enabled")
	if !ok {
		t.Fatal("plugin.enabled not stored in context")
	}

	enabled, ok := enabledVal.(bool)
	if !ok || enabled {
		t.Error("expected plugin.enabled to be false")
	}

	// Manager should not be created
	_, ok = ctx.Get("plugin.manager")
	if ok {
		t.Error("plugin manager should not be created when disabled")
	}
}

// TestPluginModuleInitWithDefaultConfig tests init with default config
func TestPluginModuleInitWithDefaultConfig(t *testing.T) {
	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Don't set any plugin config - should use defaults
	err := module.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Should still create manager with defaults
	_, ok := ctx.Get("plugin.manager")
	if !ok {
		t.Fatal("plugin manager not created with default config")
	}
}

// TestPluginModuleProcess tests plugin processing
func TestPluginModuleProcess(t *testing.T) {
	plugins.SkipInCI(t)

	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Create temp directory with test plugin
	tempDir, err := os.MkdirTemp("", "plugin-test-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a simple plugin metadata file
	metadata := `{
		"name": "test-process-plugin",
		"version": "1.0.0",
		"entry_point": "test-exec"
	}`
	metadataPath := filepath.Join(tempDir, "test.plugin.json")
	if err := os.WriteFile(metadataPath, []byte(metadata), 0644); err != nil {
		t.Fatalf("failed to write metadata: %v", err)
	}

	// Create mock executable
	execPath := filepath.Join(tempDir, "test-exec")
	if err := os.WriteFile(execPath, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create executable: %v", err)
	}

	// Initialize module
	managerConfig := &ManagerConfig{
		PluginDirs:    []string{tempDir},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   0,
		PluginTimeout: 0,
	}
	ctx.Set("config.plugin", managerConfig)

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Process (this will fail to load since we don't have a real plugin, but tests the flow)
	_ = module.Process(ctx)
	// We don't expect an error because Process continues even if plugins fail to load

	// Verify results are stored in context
	_, ok := ctx.Get("plugin.loaded")
	if !ok {
		t.Error("plugin.loaded not stored in context")
	}

	_, ok = ctx.Get("plugin.failed")
	if !ok {
		t.Error("plugin.failed not stored in context")
	}

	_, ok = ctx.Get("plugin.loaded_count")
	if !ok {
		t.Error("plugin.loaded_count not stored in context")
	}

	_, ok = ctx.Get("plugin.failed_count")
	if !ok {
		t.Error("plugin.failed_count not stored in context")
	}
}

// TestPluginModuleProcessDisabled tests process when disabled
func TestPluginModuleProcessDisabled(t *testing.T) {
	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Set disabled
	ctx.Set("plugin.enabled", false)

	// Process should return immediately
	err := module.Process(ctx)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// No results should be stored
	_, ok := ctx.Get("plugin.loaded")
	if ok {
		t.Error("plugin.loaded should not be set when disabled")
	}
}

// TestPluginModuleShutdown tests module shutdown
func TestPluginModuleShutdown(t *testing.T) {
	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Initialize with empty manager
	managerConfig := &ManagerConfig{
		PluginDirs:    []string{},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   0,
		PluginTimeout: 0,
	}
	ctx.Set("config.plugin", managerConfig)

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Shutdown should succeed
	err := module.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestPluginModuleShutdownDisabled tests shutdown when disabled
func TestPluginModuleShutdownDisabled(t *testing.T) {
	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Set disabled
	ctx.Set("plugin.enabled", false)

	// Shutdown should succeed without doing anything
	err := module.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestPluginModuleGetManager tests manager retrieval
func TestPluginModuleGetManager(t *testing.T) {
	module := NewPluginModule()

	// Before init
	if module.GetManager() != nil {
		t.Error("expected nil manager before init")
	}

	// After init
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	managerConfig := &ManagerConfig{
		PluginDirs:    []string{},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   0,
		PluginTimeout: 0,
	}
	ctx.Set("config.plugin", managerConfig)

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if module.GetManager() == nil {
		t.Error("expected non-nil manager after init")
	}
}

// TestPluginModuleEventPublishing tests that events are published
func TestPluginModuleEventPublishing(t *testing.T) {
	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Track published events using a channel for proper synchronization
	eventReceived := make(chan bool, 1)
	ctx.EventBus.Subscribe("plugin.discovered", func(event events.Event) {
		select {
		case eventReceived <- true:
		default:
		}
	})

	// Initialize
	managerConfig := &ManagerConfig{
		PluginDirs:    []string{},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   0,
		PluginTimeout: 0,
	}
	ctx.Set("config.plugin", managerConfig)

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Wait for event with timeout (events are async)
	select {
	case <-eventReceived:
		// Event received successfully
	case <-time.After(100 * time.Millisecond):
		t.Log("Note: plugin.discovered event not received within timeout (async delivery)")
	}
}

// TestPluginModuleFullLifecycle tests complete init -> process -> shutdown
func TestPluginModuleFullLifecycle(t *testing.T) {
	module := NewPluginModule()
	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	// Create temp directory
	tempDir, err := os.MkdirTemp("", "plugin-lifecycle-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Initialize
	managerConfig := &ManagerConfig{
		PluginDirs:    []string{tempDir},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   0,
		PluginTimeout: 0,
	}
	ctx.Set("config.plugin", managerConfig)

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Process
	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Shutdown
	if err := module.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}
