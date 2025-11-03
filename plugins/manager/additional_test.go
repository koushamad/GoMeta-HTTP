package manager

import (
	"errors"
	"testing"
	"time"
)

// TestPluginStateString tests the String() method for PluginState
func TestPluginStateString(t *testing.T) {
	SkipInCI(t)

	tests := []struct {
		state    PluginState
		expected string
	}{
		{StateUnloaded, "Unloaded"},
		{StateLoading, "Loading"},
		{StateLoaded, "Loaded"},
		{StateActive, "Active"},
		{StateStopping, "Stopping"},
		{StateStopped, "Stopped"},
		{StateFailed, "Failed"},
		{PluginState(99), "Unknown"}, // Invalid state
	}

	for _, tt := range tests {
		result := tt.state.String()
		if result != tt.expected {
			t.Errorf("State %d: expected '%s', got '%s'", tt.state, tt.expected, result)
		}
	}
}

// TestRegistryUpdateState tests the UpdateState method
func TestRegistryUpdateState(t *testing.T) {
	SkipInCI(t)

	r := NewRegistry()
	plugin := newMockPlugin("test-plugin")

	if err := r.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Test updating state
	if err := r.UpdateState("test-plugin", StateLoading, "Starting"); err != nil {
		t.Fatalf("failed to update state: %v", err)
	}

	entry, _ := r.Get("test-plugin")
	if entry.State != StateLoading {
		t.Errorf("expected state to be Loading, got %s", entry.State)
	}

	// Test updating non-existent plugin
	if err := r.UpdateState("non-existent", StateLoading, "Starting"); err == nil {
		t.Error("expected error for non-existent plugin")
	}
}

// TestRegistryRecordError tests the RecordError and ClearErrors methods
func TestRegistryRecordError(t *testing.T) {
	SkipInCI(t)

	r := NewRegistry()
	plugin := newMockPlugin("test-plugin")

	if err := r.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Record an error
	testErr := errors.New("test error")
	if err := r.RecordError("test-plugin", testErr); err != nil {
		t.Fatalf("failed to record error: %v", err)
	}

	entry, _ := r.Get("test-plugin")
	if entry.ErrorCount != 1 {
		t.Errorf("expected error count to be 1, got %d", entry.ErrorCount)
	}
	if entry.LastError == nil || entry.LastError.Error() != testErr.Error() {
		t.Errorf("expected last error to be '%v', got '%v'", testErr, entry.LastError)
	}

	// Clear errors
	if err := r.ClearErrors("test-plugin"); err != nil {
		t.Fatalf("failed to clear errors: %v", err)
	}

	entry, _ = r.Get("test-plugin")
	if entry.ErrorCount != 0 {
		t.Errorf("expected error count to be 0 after clear, got %d", entry.ErrorCount)
	}
	if entry.LastError != nil {
		t.Errorf("expected last error to be nil after clear, got %v", entry.LastError)
	}

	// Test with non-existent plugin
	if err := r.RecordError("non-existent", testErr); err == nil {
		t.Error("expected error for non-existent plugin")
	}
	if err := r.ClearErrors("non-existent"); err == nil {
		t.Error("expected error for non-existent plugin")
	}
}

// TestStateMachineCanTransition tests the CanTransition method
func TestStateMachineCanTransition(t *testing.T) {
	SkipInCI(t)

	sm := NewStateMachine()

	tests := []struct {
		from     PluginState
		to       PluginState
		expected bool
	}{
		{StateUnloaded, StateLoading, true},
		{StateUnloaded, StateActive, false},
		{StateLoading, StateLoaded, true},
		{StateLoading, StateActive, false},
		{StateActive, StateStopping, true},
		{StateActive, StateLoaded, false},
	}

	for _, tt := range tests {
		result := sm.CanTransition(tt.from, tt.to)
		if result != tt.expected {
			t.Errorf("CanTransition(%s, %s): expected %v, got %v",
				tt.from, tt.to, tt.expected, result)
		}
	}
}

// TestStateMachineRegisterHandler tests registering and using handlers
func TestStateMachineRegisterHandler(t *testing.T) {
	SkipInCI(t)

	sm := NewStateMachine()
	handlerCalled := false

	// Register a handler
	sm.RegisterHandler(StateUnloaded, StateLoading, func(entry *PluginEntry, transition StateTransition) error {
		handlerCalled = true
		return nil
	})

	// Create a plugin entry
	entry := &PluginEntry{
		Plugin: newMockPlugin("test"),
		State:  StateUnloaded,
	}

	// Perform transition
	if err := sm.Transition(entry, StateLoading, "Test transition"); err != nil {
		t.Fatalf("transition failed: %v", err)
	}

	if !handlerCalled {
		t.Error("expected handler to be called")
	}
}

// TestStateMachineRegisterValidator tests registering validators
func TestStateMachineRegisterValidator(t *testing.T) {
	SkipInCI(t)

	sm := NewStateMachine()
	validatorCalled := false

	// Register a validator
	sm.RegisterValidator("test-validator", func(entry *PluginEntry, from, to PluginState) error {
		validatorCalled = true
		if to == StateFailed {
			return errors.New("cannot transition to failed")
		}
		return nil
	})

	// Create a plugin entry
	entry := &PluginEntry{
		Plugin: newMockPlugin("test"),
		State:  StateUnloaded,
	}

	// Try transition that should fail validation
	if err := sm.Transition(entry, StateFailed, "Test"); err == nil {
		t.Error("expected transition to fail validation")
	}

	if !validatorCalled {
		t.Error("expected validator to be called")
	}
}

// TestStateMachineGetValidTransitions tests getting valid transitions
func TestStateMachineGetValidTransitions(t *testing.T) {
	SkipInCI(t)

	sm := NewStateMachine()

	transitions := sm.GetValidTransitions(StateUnloaded)
	expectedCount := 2 // Loading and Failed
	if len(transitions) != expectedCount {
		t.Errorf("expected %d valid transitions from Unloaded, got %d", expectedCount, len(transitions))
	}

	// Check that Loading is a valid transition
	hasLoading := false
	for _, state := range transitions {
		if state == StateLoading {
			hasLoading = true
			break
		}
	}
	if !hasLoading {
		t.Error("expected Loading to be a valid transition from Unloaded")
	}
}

// TestStateMachineForceTransition tests forcing a transition
func TestStateMachineForceTransition(t *testing.T) {
	SkipInCI(t)

	sm := NewStateMachine()

	entry := &PluginEntry{
		Plugin:       newMockPlugin("test"),
		State:        StateUnloaded,
		StateHistory: []StateTransition{},
	}

	// Force an invalid transition
	sm.ForceTransition(entry, StateActive, "Emergency transition")

	if entry.State != StateActive {
		t.Errorf("expected state to be Active after force transition, got %s", entry.State)
	}

	if len(entry.StateHistory) != 1 {
		t.Errorf("expected 1 state transition in history, got %d", len(entry.StateHistory))
	}

	if !contains(entry.StateHistory[0].Reason, "FORCED") {
		t.Error("expected transition reason to contain 'FORCED'")
	}
}

// TestStateMachineGetStateStats tests getting state statistics
func TestStateMachineGetStateStats(t *testing.T) {
	SkipInCI(t)

	sm := NewStateMachine()

	entry := &PluginEntry{
		Plugin: newMockPlugin("test"),
		State:  StateActive,
		StateHistory: []StateTransition{
			{From: StateUnloaded, To: StateLoading, Timestamp: time.Now().Add(-2 * time.Minute)},
			{From: StateLoading, To: StateLoaded, Timestamp: time.Now().Add(-1 * time.Minute)},
			{From: StateLoaded, To: StateActive, Timestamp: time.Now()},
		},
		ErrorCount: 2,
	}

	stats := sm.GetStateStats(entry)

	if stats == nil {
		t.Fatal("expected stats to be non-nil")
	}

	if stats["current_state"] != "Active" {
		t.Errorf("expected current state to be Active, got %v", stats["current_state"])
	}

	if stats["total_transitions"] != 3 {
		t.Errorf("expected 3 transitions, got %v", stats["total_transitions"])
	}

	if stats["error_count"] != 2 {
		t.Errorf("expected error count to be 2, got %v", stats["error_count"])
	}
}

// TestErrorHandlerCircuitBreaker tests circuit breaker functionality
func TestErrorHandlerCircuitBreaker(t *testing.T) {
	SkipInCI(t)

	eh := NewErrorHandler()

	// Simulate multiple errors to trip the circuit breaker
	for i := 0; i < 6; i++ {
		recovery := eh.HandleError("test-plugin", errors.New("error"), ErrorTypeStart)
		// Circuit breaker trips at 5 failures (default maxFailures)
		if i < 4 && recovery == RecoveryStrategyDisable {
			t.Errorf("circuit breaker tripped too early at error %d", i+1)
		}
		if i >= 4 && recovery != RecoveryStrategyDisable {
			t.Errorf("circuit breaker should be open after %d errors", i+1)
		}
	}

	// Check circuit breaker state
	state := eh.GetCircuitBreakerState("test-plugin")
	if state != CircuitOpen {
		t.Errorf("expected circuit to be open, got %v", state)
	}

	// Reset circuit breaker
	eh.ResetCircuitBreaker("test-plugin")
	state = eh.GetCircuitBreakerState("test-plugin")
	if state != CircuitClosed {
		t.Errorf("expected circuit to be closed after reset, got %v", state)
	}

	// Test recording success
	eh.RecordSuccess("test-plugin")
	// This should not cause any errors
}

// TestCircuitBreakerCanExecute tests the CanExecute method
func TestCircuitBreakerCanExecute(t *testing.T) {
	SkipInCI(t)

	cb := &CircuitBreaker{
		name:             "test",
		maxFailures:      3,
		state:            CircuitClosed,
		resetTimeout:     1 * time.Second,
		maxHalfOpenCalls: 2,
	}

	// Should be able to execute when closed
	if !cb.CanExecute() {
		t.Error("expected CanExecute to return true when circuit is closed")
	}

	// Open the circuit
	cb.state = CircuitOpen
	cb.lastFailureTime = time.Now()

	// Should not execute when open and timeout not reached
	if cb.CanExecute() {
		t.Error("expected CanExecute to return false when circuit is open")
	}

	// Simulate timeout passed
	cb.lastFailureTime = time.Now().Add(-2 * time.Second)
	if !cb.CanExecute() {
		t.Error("expected CanExecute to return true when timeout passed")
	}
}

// TestMetricsCollectorOperations tests metrics collector operations
func TestMetricsCollectorOperations(t *testing.T) {
	SkipInCI(t)

	mc := NewMetricsCollector()

	// Record operations
	mc.RecordLoadTime("plugin1", 100*time.Millisecond)
	mc.RecordExecTime("plugin1", "start", 50*time.Millisecond)
	mc.RecordError("plugin1", ErrorTypeStart)
	mc.UpdateState("plugin1", StateActive)
	mc.RecordOperation("plugin1", "start")

	// Get plugin metrics
	metrics := mc.GetPluginMetrics("plugin1")

	if metrics["name"] != "plugin1" {
		t.Errorf("expected plugin name to be plugin1, got %v", metrics["name"])
	}

	// Get all metrics
	allMetrics := mc.GetAllMetrics()
	if allMetrics.TotalErrors != 1 {
		t.Errorf("expected total errors to be 1, got %d", allMetrics.TotalErrors)
	}

	// Get summary
	summary := mc.GetSummary()
	if summary["total_errors"] != int64(1) {
		t.Errorf("expected total errors in summary to be 1, got %v", summary["total_errors"])
	}

	// Reset metrics
	mc.Reset()

	// Verify reset
	metrics = mc.GetPluginMetrics("plugin1")
	if _, exists := metrics["load_count"]; exists {
		t.Error("expected metrics to be reset")
	}
}

// TestLifecycleManagerHealthCheck tests health check functionality
func TestLifecycleManagerHealthCheck(t *testing.T) {
	SkipInCI(t)

	registry := NewRegistry()
	sm := NewStateMachine()
	eh := NewErrorHandler()
	lm := NewLifecycleManager(registry, sm, eh)

	plugin := newMockPlugin("test-plugin")
	registry.Register(plugin)

	// Get health status for non-existent health check
	healthy, err := lm.GetHealthStatus("test-plugin")
	if err == nil {
		t.Error("expected error for plugin without health check")
	}
	if healthy {
		t.Error("expected unhealthy status for plugin without health check")
	}
}

// TestManagerWithNilConfig tests manager creation with nil config
func TestManagerWithNilConfig(t *testing.T) {
	SkipInCI(t)

	m := New(nil)
	if m == nil {
		t.Fatal("expected manager to be created with default config")
	}
	if m.config == nil {
		t.Fatal("expected config to be set to defaults")
	}
}

// TestManagerStartAllStopAll tests StartAll and StopAll operations
func TestManagerStartAllStopAll(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	// Register multiple plugins with dependencies
	base := newMockPlugin("base")
	m.Register(base)

	dependent1 := newMockPlugin("dependent1")
	dependent1.dependencies = []string{"base"}
	m.Register(dependent1)

	dependent2 := newMockPlugin("dependent2")
	dependent2.dependencies = []string{"base"}
	m.Register(dependent2)

	// Start all plugins
	if err := m.StartAll(); err != nil {
		t.Fatalf("StartAll failed: %v", err)
	}

	// Check all are active
	if m.GetState("base") != StateActive {
		t.Error("expected base to be active")
	}
	if m.GetState("dependent1") != StateActive {
		t.Error("expected dependent1 to be active")
	}
	if m.GetState("dependent2") != StateActive {
		t.Error("expected dependent2 to be active")
	}

	// Try to start again (should fail)
	if err := m.StartAll(); err == nil {
		t.Error("expected error when starting already started manager")
	}

	// Stop all plugins
	if err := m.StopAll(); err != nil {
		t.Fatalf("StopAll failed: %v", err)
	}

	// Check all are stopped
	if m.GetState("base") != StateStopped {
		t.Error("expected base to be stopped")
	}
}

// TestManagerIsStarted tests the IsStarted method
func TestManagerIsStarted(t *testing.T) {
	SkipInCI(t)

	m := New(DefaultManagerConfig())

	if m.IsStarted() {
		t.Error("expected manager to not be started initially")
	}

	plugin := newMockPlugin("test")
	m.Register(plugin)
	m.StartAll()

	if !m.IsStarted() {
		t.Error("expected manager to be started after StartAll")
	}

	m.StopAll()

	if m.IsStarted() {
		t.Error("expected manager to not be started after StopAll")
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr ||
		len(s) > len(substr) && contains(s[1:], substr)
}
