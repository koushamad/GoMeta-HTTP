// Package testing provides test harness functionality for isolated plugin testing
package testing

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/kousha/gometa/plugins"
)

// TestHarness provides an isolated environment for testing plugins
type TestHarness struct {
	Plugin         plugins.ExtendedPlugin
	Manager        *MockPluginManager
	Context        context.Context
	Config         plugins.PluginConfig
	Logger         *TestLogger
	Metrics        *TestMetrics
	RecordedEvents []Event
	ExpectedEvents []Event
	framework      *Framework

	// State tracking
	initialized bool
	executed    int
	cleaned     bool
	state       PluginState
	mu          sync.RWMutex
}

// PluginState represents the current state of a plugin in the harness
type PluginState struct {
	Status       string
	LastExecuted time.Time
	ExecuteCount int
	Errors       []error
	Outputs      []interface{}
}

// Initialize initializes the plugin with the given configuration
func (h *TestHarness) Initialize(config plugins.PluginConfig) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.initialized {
		return fmt.Errorf("plugin already initialized")
	}

	h.Config = config
	h.recordEvent("initialize.start", nil)

	if err := h.Plugin.Initialize(h.Context, config); err != nil {
		h.recordEvent("initialize.error", err)
		h.state.Errors = append(h.state.Errors, err)
		return err
	}

	h.initialized = true
	h.state.Status = "initialized"
	h.recordEvent("initialize.complete", nil)
	h.Logger.Info("Plugin initialized", "name", h.Plugin.Name())

	return nil
}

// Execute executes the plugin with the given input
func (h *TestHarness) Execute(input interface{}) (interface{}, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.initialized {
		return nil, fmt.Errorf("plugin not initialized")
	}

	h.recordEvent("execute.start", input)
	h.state.LastExecuted = time.Now()

	output, err := h.Plugin.Execute(h.Context, input)
	if err != nil {
		h.recordEvent("execute.error", err)
		h.state.Errors = append(h.state.Errors, err)
		h.Logger.Error("Plugin execution failed", "error", err)
		return nil, err
	}

	h.executed++
	h.state.ExecuteCount = h.executed
	h.state.Outputs = append(h.state.Outputs, output)
	h.recordEvent("execute.complete", output)
	h.Logger.Info("Plugin executed", "name", h.Plugin.Name(), "count", h.executed)

	// Record metrics
	h.Metrics.Record("execute_count", float64(h.executed))
	h.Metrics.Record("last_execute_time", float64(time.Now().Unix()))

	return output, nil
}

// Cleanup performs plugin cleanup
func (h *TestHarness) Cleanup() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.cleaned {
		return fmt.Errorf("plugin already cleaned up")
	}

	if !h.initialized {
		return fmt.Errorf("plugin not initialized")
	}

	h.recordEvent("cleanup.start", nil)

	if err := h.Plugin.Cleanup(h.Context); err != nil {
		h.recordEvent("cleanup.error", err)
		h.state.Errors = append(h.state.Errors, err)
		return err
	}

	h.cleaned = true
	h.state.Status = "cleaned"
	h.recordEvent("cleanup.complete", nil)
	h.Logger.Info("Plugin cleaned up", "name", h.Plugin.Name())

	return nil
}

// GetState returns the current plugin state
func (h *TestHarness) GetState() PluginState {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.state
}

// GetLogs returns all recorded log entries
func (h *TestHarness) GetLogs() []LogEntry {
	return h.Logger.GetLogs()
}

// GetMetrics returns all recorded metrics
func (h *TestHarness) GetMetrics() map[string]interface{} {
	return h.Metrics.GetAll()
}

// recordEvent records an event for later verification
func (h *TestHarness) recordEvent(name string, data interface{}) {
	event := Event{
		Name:      name,
		Source:    h.Plugin.Name(),
		Timestamp: time.Now(),
		Data:      data,
	}
	h.RecordedEvents = append(h.RecordedEvents, event)
}

// VerifyEvents verifies that expected events occurred
func (h *TestHarness) VerifyEvents() error {
	if len(h.ExpectedEvents) == 0 {
		return nil
	}

	if len(h.RecordedEvents) < len(h.ExpectedEvents) {
		return fmt.Errorf("expected %d events but only recorded %d",
			len(h.ExpectedEvents), len(h.RecordedEvents))
	}

	for i, expected := range h.ExpectedEvents {
		if i >= len(h.RecordedEvents) {
			return fmt.Errorf("missing expected event: %s", expected.Name)
		}

		recorded := h.RecordedEvents[i]
		if recorded.Name != expected.Name {
			return fmt.Errorf("event mismatch at position %d: expected %s, got %s",
				i, expected.Name, recorded.Name)
		}
	}

	return nil
}

// ExpectEvent adds an expected event
func (h *TestHarness) ExpectEvent(name string) {
	h.ExpectedEvents = append(h.ExpectedEvents, Event{
		Name:      name,
		Timestamp: time.Now(),
	})
}

// Reset resets the harness for reuse
func (h *TestHarness) Reset() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.initialized = false
	h.executed = 0
	h.cleaned = false
	h.RecordedEvents = []Event{}
	h.ExpectedEvents = []Event{}
	h.state = PluginState{}
	h.Logger.Reset()
	h.Metrics.Reset()
}

// WithContext sets a custom context for the harness
func (h *TestHarness) WithContext(ctx context.Context) *TestHarness {
	h.Context = ctx
	return h
}

// WithTimeout sets a timeout context for the harness
func (h *TestHarness) WithTimeout(timeout time.Duration) *TestHarness {
	ctx, cancel := context.WithTimeout(h.Context, timeout)
	h.Context = ctx

	// Store cancel function for cleanup
	go func() {
		<-ctx.Done()
		cancel()
	}()

	return h
}

// SimulateFailure simulates a failure condition
func (h *TestHarness) SimulateFailure(failureType string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	switch failureType {
	case "initialize":
		h.initialized = false
		h.state.Status = "initialization_failed"
	case "execute":
		h.state.Status = "execution_failed"
		h.state.Errors = append(h.state.Errors, fmt.Errorf("simulated execution failure"))
	case "cleanup":
		h.cleaned = false
		h.state.Status = "cleanup_failed"
	case "timeout":
		h.Context = context.Background() // Replace with cancelled context
		ctx, cancel := context.WithCancel(h.Context)
		cancel()
		h.Context = ctx
	}

	h.recordEvent(fmt.Sprintf("failure.%s", failureType), nil)
}

// AssertInitialized asserts that the plugin was initialized
func (h *TestHarness) AssertInitialized() error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if !h.initialized {
		return fmt.Errorf("plugin was not initialized")
	}
	return nil
}

// AssertExecuted asserts that the plugin was executed n times
func (h *TestHarness) AssertExecuted(times int) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if h.executed != times {
		return fmt.Errorf("expected %d executions but got %d", times, h.executed)
	}
	return nil
}

// AssertCleaned asserts that the plugin was cleaned up
func (h *TestHarness) AssertCleaned() error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if !h.cleaned {
		return fmt.Errorf("plugin was not cleaned up")
	}
	return nil
}

// AssertNoErrors asserts that no errors occurred
func (h *TestHarness) AssertNoErrors() error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.state.Errors) > 0 {
		return fmt.Errorf("unexpected errors: %v", h.state.Errors)
	}
	return nil
}

// GetLastOutput returns the last execution output
func (h *TestHarness) GetLastOutput() interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.state.Outputs) == 0 {
		return nil
	}
	return h.state.Outputs[len(h.state.Outputs)-1]
}

// GetAllOutputs returns all execution outputs
func (h *TestHarness) GetAllOutputs() []interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.state.Outputs
}

// ValidateHealthCheck validates the plugin's health check
func (h *TestHarness) ValidateHealthCheck() error {
	if err := h.Plugin.HealthCheck(h.Context); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	status := h.Plugin.Status()
	if !status.Healthy {
		return fmt.Errorf("plugin unhealthy: %s", status.Message)
	}

	h.recordEvent("health_check.success", status)
	return nil
}

// ValidateConfigSchema validates the plugin's configuration schema
func (h *TestHarness) ValidateConfigSchema() error {
	schema := h.Plugin.GetConfigSchema()

	if schema.Description == "" {
		return fmt.Errorf("config schema missing description")
	}

	if len(schema.Fields) == 0 && len(schema.Properties) == 0 {
		return fmt.Errorf("config schema has no fields defined")
	}

	h.recordEvent("config_schema.validated", schema)
	return nil
}
