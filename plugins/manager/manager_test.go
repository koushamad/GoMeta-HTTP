package manager

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// MockPlugin is a mock implementation of the Plugin interface for testing
type MockPlugin struct {
	name         string
	version      string
	capabilities []string
	dependencies []string
	failOnStart  bool
	failOnStop   bool
}

func (mp *MockPlugin) Name() string           { return mp.name }
func (mp *MockPlugin) Version() string        { return mp.version }
func (mp *MockPlugin) Capabilities() []string { return mp.capabilities }
func (mp *MockPlugin) Dependencies() []string { return mp.dependencies }

// Helper function to create a mock plugin
func newMockPlugin(name string) *MockPlugin {
	return &MockPlugin{
		name:         name,
		version:      "1.0.0",
		capabilities: []string{"mock"},
		dependencies: []string{},
	}
}

// TestManagerCreation tests the creation of a new manager
func TestManagerCreation(t *testing.T) {
	SkipInCI(t)

	config := DefaultManagerConfig()
	m := New(config)

	if m == nil {
		t.Fatal("expected manager to be created")
	}

	if m.registry == nil {
		t.Fatal("expected registry to be initialized")
	}

	if m.state == nil {
		t.Fatal("expected state machine to be initialized")
	}

	if m.errors == nil {
		t.Fatal("expected error handler to be initialized")
	}

	if m.lifecycle == nil {
		t.Fatal("expected lifecycle manager to be initialized")
	}

	if m.metrics == nil {
		t.Fatal("expected metrics collector to be initialized")
	}

	if m.started {
		t.Fatal("expected manager to not be started initially")
	}
}

// TestPluginRegistration tests plugin registration
func TestPluginRegistration(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	plugin := newMockPlugin("test-plugin")

	// Test successful registration
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Test duplicate registration
	if err := m.Register(plugin); err == nil {
		t.Fatal("expected error for duplicate registration")
	}

	// Test retrieval
	retrieved, err := m.Get("test-plugin")
	if err != nil {
		t.Fatalf("failed to get plugin: %v", err)
	}

	if retrieved.Name() != "test-plugin" {
		t.Fatalf("expected plugin name 'test-plugin', got '%s'", retrieved.Name())
	}

	// Test listing
	plugins := m.List()
	if len(plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(plugins))
	}
}

// TestPluginUnregistration tests plugin unregistration
func TestPluginUnregistration(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	plugin := newMockPlugin("test-plugin")
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Test successful unregistration
	if err := m.Unregister("test-plugin"); err != nil {
		t.Fatalf("failed to unregister plugin: %v", err)
	}

	// Test retrieval after unregistration
	_, err := m.Get("test-plugin")
	if err == nil {
		t.Fatal("expected error when getting unregistered plugin")
	}

	// Test listing after unregistration
	plugins := m.List()
	if len(plugins) != 0 {
		t.Fatalf("expected 0 plugins, got %d", len(plugins))
	}
}

// TestPluginDependencies tests plugin dependency management
func TestPluginDependencies(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	// Register base plugin
	base := newMockPlugin("base")
	if err := m.Register(base); err != nil {
		t.Fatalf("failed to register base plugin: %v", err)
	}

	// Register dependent plugin
	dependent := newMockPlugin("dependent")
	dependent.dependencies = []string{"base"}
	if err := m.Register(dependent); err != nil {
		t.Fatalf("failed to register dependent plugin: %v", err)
	}

	// Try to register plugin with missing dependency
	invalid := newMockPlugin("invalid")
	invalid.dependencies = []string{"nonexistent"}
	if err := m.Register(invalid); err == nil {
		t.Fatal("expected error for plugin with missing dependency")
	}

	// Try to unregister base plugin while dependent exists
	if err := m.Unregister("base"); err == nil {
		t.Fatal("expected error when unregistering plugin with dependents")
	}

	// Unregister dependent first, then base
	if err := m.Unregister("dependent"); err != nil {
		t.Fatalf("failed to unregister dependent: %v", err)
	}
	if err := m.Unregister("base"); err != nil {
		t.Fatalf("failed to unregister base: %v", err)
	}
}

// TestPluginStates tests plugin state transitions
func TestPluginStates(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	plugin := newMockPlugin("test-plugin")
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Check initial state
	state := m.GetState("test-plugin")
	if state != StateUnloaded {
		t.Fatalf("expected initial state to be Unloaded, got %s", state)
	}

	// Start plugin
	if err := m.Start("test-plugin"); err != nil {
		t.Fatalf("failed to start plugin: %v", err)
	}

	// Check active state
	state = m.GetState("test-plugin")
	if state != StateActive {
		t.Fatalf("expected state to be Active after start, got %s", state)
	}

	// Stop plugin
	if err := m.Stop("test-plugin"); err != nil {
		t.Fatalf("failed to stop plugin: %v", err)
	}

	// Check stopped state
	state = m.GetState("test-plugin")
	if state != StateStopped {
		t.Fatalf("expected state to be Stopped after stop, got %s", state)
	}
}

// TestPluginRestart tests plugin restart functionality
func TestPluginRestart(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	plugin := newMockPlugin("test-plugin")
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Start plugin
	if err := m.Start("test-plugin"); err != nil {
		t.Fatalf("failed to start plugin: %v", err)
	}

	// Restart plugin
	if err := m.Restart("test-plugin"); err != nil {
		t.Fatalf("failed to restart plugin: %v", err)
	}

	// Check state after restart
	state := m.GetState("test-plugin")
	if state != StateActive {
		t.Fatalf("expected state to be Active after restart, got %s", state)
	}
}

// TestPluginCapabilities tests plugin capability queries
func TestPluginCapabilities(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	// Register plugins with different capabilities
	auth := newMockPlugin("auth-plugin")
	auth.capabilities = []string{"authentication", "authorization"}
	if err := m.Register(auth); err != nil {
		t.Fatalf("failed to register auth plugin: %v", err)
	}

	logging := newMockPlugin("logging-plugin")
	logging.capabilities = []string{"logging", "audit"}
	if err := m.Register(logging); err != nil {
		t.Fatalf("failed to register logging plugin: %v", err)
	}

	// Query by capability
	authPlugins := m.GetPluginsByCapability("authentication")
	if len(authPlugins) != 1 {
		t.Fatalf("expected 1 authentication plugin, got %d", len(authPlugins))
	}
	if authPlugins[0].Name() != "auth-plugin" {
		t.Fatalf("expected auth-plugin, got %s", authPlugins[0].Name())
	}

	// Query non-existent capability
	nonexistent := m.GetPluginsByCapability("nonexistent")
	if len(nonexistent) != 0 {
		t.Fatalf("expected 0 plugins for nonexistent capability, got %d", len(nonexistent))
	}
}

// TestPluginAlias tests plugin aliasing
func TestPluginAlias(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	plugin := newMockPlugin("test-plugin")
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Set alias
	if err := m.SetAlias("tp", "test-plugin"); err != nil {
		t.Fatalf("failed to set alias: %v", err)
	}

	// Get plugin by alias
	retrieved, err := m.Get("tp")
	if err != nil {
		t.Fatalf("failed to get plugin by alias: %v", err)
	}
	if retrieved.Name() != "test-plugin" {
		t.Fatalf("expected test-plugin, got %s", retrieved.Name())
	}
}

// TestConcurrentOperations tests thread-safety of concurrent operations
func TestConcurrentOperations(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	// Number of concurrent operations
	numPlugins := 50
	var wg sync.WaitGroup

	// Register plugins concurrently
	wg.Add(numPlugins)
	for i := 0; i < numPlugins; i++ {
		go func(id int) {
			defer wg.Done()
			plugin := newMockPlugin(fmt.Sprintf("plugin-%d", id))
			if err := m.Register(plugin); err != nil {
				t.Logf("failed to register plugin-%d: %v", id, err)
			}
		}(i)
	}
	wg.Wait()

	// Verify all plugins were registered
	plugins := m.List()
	if len(plugins) != numPlugins {
		t.Fatalf("expected %d plugins, got %d", numPlugins, len(plugins))
	}

	// Start plugins concurrently
	wg.Add(numPlugins)
	for i := 0; i < numPlugins; i++ {
		go func(id int) {
			defer wg.Done()
			if err := m.Start(fmt.Sprintf("plugin-%d", id)); err != nil {
				t.Logf("failed to start plugin-%d: %v", id, err)
			}
		}(i)
	}
	wg.Wait()

	// Verify all plugins are active
	for i := 0; i < numPlugins; i++ {
		state := m.GetState(fmt.Sprintf("plugin-%d", i))
		if state != StateActive {
			t.Errorf("expected plugin-%d to be Active, got %s", i, state)
		}
	}

	// Stop plugins concurrently
	wg.Add(numPlugins)
	for i := 0; i < numPlugins; i++ {
		go func(id int) {
			defer wg.Done()
			if err := m.Stop(fmt.Sprintf("plugin-%d", id)); err != nil {
				t.Logf("failed to stop plugin-%d: %v", id, err)
			}
		}(i)
	}
	wg.Wait()
}

// TestMetricsCollection tests metrics collection
func TestMetricsCollection(t *testing.T) {
	SkipInCI(t)

	config := DefaultManagerConfig()
	config.EnableMetrics = true
	m := New(config)

	plugin := newMockPlugin("test-plugin")
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Start and stop to generate metrics
	if err := m.Start("test-plugin"); err != nil {
		t.Fatalf("failed to start plugin: %v", err)
	}
	if err := m.Stop("test-plugin"); err != nil {
		t.Fatalf("failed to stop plugin: %v", err)
	}

	// Get metrics
	metrics := m.GetMetrics()

	if metrics.TotalPlugins != 1 {
		t.Errorf("expected TotalPlugins to be 1, got %d", metrics.TotalPlugins)
	}

	if metrics.TotalStarts < 1 {
		t.Errorf("expected TotalStarts to be at least 1, got %d", metrics.TotalStarts)
	}

	if metrics.TotalStops < 1 {
		t.Errorf("expected TotalStops to be at least 1, got %d", metrics.TotalStops)
	}
}

// TestLifecycleHooks tests lifecycle hooks
func TestLifecycleHooks(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	var (
		beforeStartCalled bool
		afterStartCalled  bool
		beforeStopCalled  bool
		afterStopCalled   bool
		// onErrorCalled     bool // Removed unused variable for now
	)

	hooks := &LifecycleHooks{
		BeforeStart: func(p Plugin) error {
			beforeStartCalled = true
			return nil
		},
		AfterStart: func(p Plugin) {
			afterStartCalled = true
		},
		BeforeStop: func(p Plugin) error {
			beforeStopCalled = true
			return nil
		},
		AfterStop: func(p Plugin) {
			afterStopCalled = true
		},
		OnError: func(p Plugin, err error) {
			// onErrorCalled = true // To be tested in a separate test case
		},
	}

	m.SetHooks(hooks)

	plugin := newMockPlugin("test-plugin")
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Start plugin
	if err := m.Start("test-plugin"); err != nil {
		t.Fatalf("failed to start plugin: %v", err)
	}

	if !beforeStartCalled {
		t.Error("expected BeforeStart hook to be called")
	}
	if !afterStartCalled {
		t.Error("expected AfterStart hook to be called")
	}

	// Stop plugin
	if err := m.Stop("test-plugin"); err != nil {
		t.Fatalf("failed to stop plugin: %v", err)
	}

	if !beforeStopCalled {
		t.Error("expected BeforeStop hook to be called")
	}
	if !afterStopCalled {
		t.Error("expected AfterStop hook to be called")
	}
}

// TestStateHistory tests state transition history
func TestStateHistory(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	plugin := newMockPlugin("test-plugin")
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Perform state transitions
	if err := m.Start("test-plugin"); err != nil {
		t.Fatalf("failed to start plugin: %v", err)
	}
	if err := m.Stop("test-plugin"); err != nil {
		t.Fatalf("failed to stop plugin: %v", err)
	}

	// Get state history
	history, err := m.GetStateHistory("test-plugin")
	if err != nil {
		t.Fatalf("failed to get state history: %v", err)
	}

	// Verify we have transitions recorded
	if len(history) < 2 {
		t.Fatalf("expected at least 2 state transitions, got %d", len(history))
	}

	// Verify first transition is registration
	if history[0].Reason != "Plugin registered" {
		t.Errorf("expected first transition reason to be 'Plugin registered', got '%s'", history[0].Reason)
	}
}

// TestMaxPluginsLimit tests the maximum plugins limit
func TestMaxPluginsLimit(t *testing.T) {
	SkipInCI(t)

	config := DefaultManagerConfig()
	config.MaxPlugins = 2
	m := New(config)

	// Register plugins up to limit
	for i := 0; i < 2; i++ {
		plugin := newMockPlugin(fmt.Sprintf("plugin-%d", i))
		if err := m.Register(plugin); err != nil {
			t.Fatalf("failed to register plugin-%d: %v", i, err)
		}
	}

	// Try to register one more
	plugin := newMockPlugin("plugin-extra")
	if err := m.Register(plugin); err == nil {
		t.Fatal("expected error when exceeding max plugins limit")
	}
}

// TestShutdown tests graceful shutdown
func TestShutdown(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	// Register and start multiple plugins
	for i := 0; i < 3; i++ {
		plugin := newMockPlugin(fmt.Sprintf("plugin-%d", i))
		if err := m.Register(plugin); err != nil {
			t.Fatalf("failed to register plugin-%d: %v", i, err)
		}
		if err := m.Start(fmt.Sprintf("plugin-%d", i)); err != nil {
			t.Fatalf("failed to start plugin-%d: %v", i, err)
		}
	}

	// Shutdown
	done := make(chan error, 1)
	go func() {
		done <- m.Shutdown()
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown timed out")
	}

	// Verify all plugins are stopped
	for i := 0; i < 3; i++ {
		state := m.GetState(fmt.Sprintf("plugin-%d", i))
		if state != StateStopped {
			t.Errorf("expected plugin-%d to be Stopped after shutdown, got %s", i, state)
		}
	}
}

// TestValidateDependencies tests dependency validation
func TestValidateDependencies(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	// Register plugins with valid dependencies
	base := newMockPlugin("base")
	if err := m.Register(base); err != nil {
		t.Fatalf("failed to register base: %v", err)
	}

	dependent := newMockPlugin("dependent")
	dependent.dependencies = []string{"base"}
	if err := m.Register(dependent); err != nil {
		t.Fatalf("failed to register dependent: %v", err)
	}

	// Validate should pass
	if err := m.ValidateDependencies(); err != nil {
		t.Fatalf("dependency validation failed: %v", err)
	}
}

// TestGetStats tests comprehensive statistics
func TestGetStats(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	plugin := newMockPlugin("test-plugin")
	if err := m.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	stats := m.GetStats()

	// Check for expected keys
	expectedKeys := []string{"started", "config", "registry", "errors", "lifecycle", "metrics", "plugins_by_state"}
	for _, key := range expectedKeys {
		if _, exists := stats[key]; !exists {
			t.Errorf("expected stats to contain key '%s'", key)
		}
	}
}
