package plugin

import (
	"errors"
	"testing"
	"time"

	"github.com/hashicorp/go-plugin"
)

// TestPluginStateString tests state string representation
func TestPluginStateString(t *testing.T) {
	tests := []struct {
		state    PluginState
		expected string
	}{
		{PluginStateDiscovered, "discovered"},
		{PluginStateLoading, "loading"},
		{PluginStateLoaded, "loaded"},
		{PluginStateRunning, "running"},
		{PluginStateError, "error"},
		{PluginStateStopped, "stopped"},
		{PluginState(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := tt.state.String()
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

// TestNewManagedPlugin tests ManagedPlugin creation
func TestNewManagedPlugin(t *testing.T) {
	metadata := &PluginMetadata{
		Name:       "test-plugin",
		Version:    "1.0.0",
		EntryPoint: "/tmp/test",
	}

	mp := NewManagedPlugin(metadata)

	if mp == nil {
		t.Fatal("expected non-nil ManagedPlugin")
	}

	if mp.GetMetadata().Name != "test-plugin" {
		t.Errorf("expected name 'test-plugin', got %s", mp.GetMetadata().Name)
	}

	if mp.GetState() != PluginStateDiscovered {
		t.Errorf("expected initial state to be discovered, got %s", mp.GetState())
	}

	if mp.GetClient() != nil {
		t.Error("expected client to be nil initially")
	}

	if mp.GetLastError() != nil {
		t.Error("expected no error initially")
	}

	if !mp.GetLoadedAt().IsZero() {
		t.Error("expected loadedAt to be zero initially")
	}

	if mp.GetStoppedAt() != nil {
		t.Error("expected stoppedAt to be nil initially")
	}
}

// TestManagedPluginSetState tests state updates
func TestManagedPluginSetState(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	mp.setState(PluginStateLoading)
	if mp.GetState() != PluginStateLoading {
		t.Errorf("expected loading state, got %s", mp.GetState())
	}

	mp.setState(PluginStateRunning)
	if mp.GetState() != PluginStateRunning {
		t.Errorf("expected running state, got %s", mp.GetState())
	}
}

// TestManagedPluginSetError tests error handling
func TestManagedPluginSetError(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	testError := errors.New("test error")
	mp.setError(testError)

	if mp.GetState() != PluginStateError {
		t.Errorf("expected error state, got %s", mp.GetState())
	}

	if mp.GetLastError() == nil {
		t.Fatal("expected error to be set")
	}

	if mp.GetLastError().Error() != "test error" {
		t.Errorf("expected 'test error', got %s", mp.GetLastError().Error())
	}
}

// TestManagedPluginSetClient tests client assignment
func TestManagedPluginSetClient(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	// Create a minimal plugin client (we can't fully test this without a real plugin)
	// This test just verifies the state transition logic
	mp.setClient(nil) // In real usage, this would be a real client

	if mp.GetState() != PluginStateLoaded {
		t.Errorf("expected loaded state, got %s", mp.GetState())
	}

	if mp.GetLoadedAt().IsZero() {
		t.Error("expected loadedAt to be set")
	}
}

// TestManagedPluginMarkStopped tests stopped state
func TestManagedPluginMarkStopped(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	mp.markStopped()

	if mp.GetState() != PluginStateStopped {
		t.Errorf("expected stopped state, got %s", mp.GetState())
	}

	if mp.GetStoppedAt() == nil {
		t.Error("expected stoppedAt to be set")
	}

	if mp.GetStoppedAt().After(time.Now()) {
		t.Error("stoppedAt should not be in the future")
	}
}

// TestValidateStateTransition tests state transition validation
func TestValidateStateTransition(t *testing.T) {
	tests := []struct {
		name      string
		from      PluginState
		to        PluginState
		expectErr bool
	}{
		// Valid transitions
		{"discovered to loading", PluginStateDiscovered, PluginStateLoading, false},
		{"loading to loaded", PluginStateLoading, PluginStateLoaded, false},
		{"loaded to running", PluginStateLoaded, PluginStateRunning, false},
		{"running to error", PluginStateRunning, PluginStateError, false},
		{"running to stopped", PluginStateRunning, PluginStateStopped, false},
		{"error to loading", PluginStateError, PluginStateLoading, false},
		{"stopped to loading", PluginStateStopped, PluginStateLoading, false},

		// Invalid transitions
		{"discovered to running", PluginStateDiscovered, PluginStateRunning, true},
		{"loading to running", PluginStateLoading, PluginStateRunning, true},
		{"loaded to error", PluginStateLoaded, PluginStateError, false}, // Actually valid
		{"stopped to running", PluginStateStopped, PluginStateRunning, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStateTransition(tt.from, tt.to)

			if tt.expectErr && err == nil {
				t.Error("expected error but got none")
			}

			if !tt.expectErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// TestManagedPluginIsRunning tests running state check
func TestManagedPluginIsRunning(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	if mp.IsRunning() {
		t.Error("expected IsRunning to be false initially")
	}

	mp.setState(PluginStateRunning)
	if !mp.IsRunning() {
		t.Error("expected IsRunning to be true when state is running")
	}

	mp.setState(PluginStateStopped)
	if mp.IsRunning() {
		t.Error("expected IsRunning to be false when stopped")
	}
}

// TestManagedPluginIsHealthy tests health check
func TestManagedPluginIsHealthy(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	mp.setState(PluginStateRunning)
	if !mp.IsHealthy() {
		t.Error("expected IsHealthy to be true when running without errors")
	}

	mp.setError(errors.New("test error"))
	if mp.IsHealthy() {
		t.Error("expected IsHealthy to be false when there's an error")
	}
}

// TestManagedPluginGetUptime tests uptime calculation
func TestManagedPluginGetUptime(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	// No uptime when not loaded
	if mp.GetUptime() != 0 {
		t.Error("expected 0 uptime before loading")
	}

	// Simulate loading
	mp.setClient(&plugin.Client{})
	mp.setState(PluginStateRunning)

	// Small sleep to ensure uptime > 0
	time.Sleep(10 * time.Millisecond)

	uptime := mp.GetUptime()
	if uptime <= 0 {
		t.Error("expected positive uptime when running")
	}

	// No uptime when stopped
	mp.markStopped()
	if mp.GetUptime() != 0 {
		t.Error("expected 0 uptime when stopped")
	}
}

// TestManagedPluginGetStateName tests state name retrieval
func TestManagedPluginGetStateName(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	if mp.GetStateName() != "discovered" {
		t.Errorf("expected 'discovered', got %s", mp.GetStateName())
	}

	mp.setState(PluginStateRunning)
	if mp.GetStateName() != "running" {
		t.Errorf("expected 'running', got %s", mp.GetStateName())
	}
}

// TestManagedPluginCanTransitionTo tests transition validation
func TestManagedPluginCanTransitionTo(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	// From discovered state
	if !mp.CanTransitionTo(PluginStateLoading) {
		t.Error("should be able to transition from discovered to loading")
	}

	if mp.CanTransitionTo(PluginStateRunning) {
		t.Error("should not be able to transition from discovered to running")
	}
}

// TestManagedPluginTransitionTo tests state transition
func TestManagedPluginTransitionTo(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	// Valid transition
	err := mp.TransitionTo(PluginStateLoading)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if mp.GetState() != PluginStateLoading {
		t.Errorf("expected loading state, got %s", mp.GetState())
	}

	// Invalid transition
	err = mp.TransitionTo(PluginStateDiscovered)
	if err == nil {
		t.Error("expected error for invalid transition")
	}
}

// TestManagedPluginReset tests plugin reset
func TestManagedPluginReset(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	// Set error state
	mp.setError(errors.New("test error"))

	// Mark stopped
	mp.markStopped()

	// Reset
	mp.Reset()

	if mp.GetState() != PluginStateDiscovered {
		t.Errorf("expected discovered state after reset, got %s", mp.GetState())
	}

	if mp.GetLastError() != nil {
		t.Error("expected error to be cleared after reset")
	}

	if mp.GetStoppedAt() != nil {
		t.Error("expected stoppedAt to be cleared after reset")
	}
}

// TestManagedPluginIsTerminalState tests terminal state detection
func TestManagedPluginIsTerminalState(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	if mp.IsTerminalState() {
		t.Error("discovered is not a terminal state")
	}

	mp.setState(PluginStateRunning)
	if mp.IsTerminalState() {
		t.Error("running is not a terminal state")
	}

	mp.markStopped()
	if !mp.IsTerminalState() {
		t.Error("stopped should be a terminal state")
	}
}

// TestManagedPluginNeedsRestart tests restart detection
func TestManagedPluginNeedsRestart(t *testing.T) {
	metadata := &PluginMetadata{Name: "test", Version: "1.0.0", EntryPoint: "/tmp/test"}
	mp := NewManagedPlugin(metadata)

	if mp.NeedsRestart() {
		t.Error("should not need restart initially")
	}

	mp.setError(errors.New("test error"))
	if !mp.NeedsRestart() {
		t.Error("should need restart when in error state")
	}

	mp.Reset()
	if mp.NeedsRestart() {
		t.Error("should not need restart after reset")
	}
}

// TestManagedPluginToPluginInfo tests info conversion
func TestManagedPluginToPluginInfo(t *testing.T) {
	metadata := &PluginMetadata{
		Name:         "test-plugin",
		Version:      "1.2.3",
		Capabilities: []string{"generator", "validator"},
		Config:       map[string]interface{}{"key": "value"},
	}

	mp := NewManagedPlugin(metadata)
	mp.setClient(&plugin.Client{})
	mp.setState(PluginStateRunning)

	info := mp.ToPluginInfo()

	if info.Name != "test-plugin" {
		t.Errorf("expected name 'test-plugin', got %s", info.Name)
	}

	if info.Version != "1.2.3" {
		t.Errorf("expected version '1.2.3', got %s", info.Version)
	}

	if info.State != "running" {
		t.Errorf("expected state 'running', got %s", info.State)
	}

	if len(info.Capabilities) != 2 {
		t.Errorf("expected 2 capabilities, got %d", len(info.Capabilities))
	}

	if info.Config["key"] != "value" {
		t.Error("config not properly copied")
	}

	// Test with error
	mp.setError(errors.New("test error"))
	info = mp.ToPluginInfo()
	if info.Error != "test error" {
		t.Errorf("expected error 'test error', got %s", info.Error)
	}
}

// TestDefaultManagerConfig tests default configuration
func TestDefaultManagerConfigValues(t *testing.T) {
	config := DefaultManagerConfig()

	if len(config.PluginDirs) == 0 {
		t.Error("expected default plugin directories")
	}

	if !config.Enabled {
		t.Error("expected Enabled to be true")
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

	if config.AllowedPlugins == nil {
		t.Error("expected AllowedPlugins to be initialized")
	}

	if config.BlockedPlugins == nil {
		t.Error("expected BlockedPlugins to be initialized")
	}
}
