// Package testing provides assertion utilities for plugin testing
package testing

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins"
)

// Assertions provides plugin-specific assertion methods
type Assertions struct {
	failFast bool
}

// NewAssertions creates a new assertions instance
func NewAssertions() *Assertions {
	return &Assertions{
		failFast: true,
	}
}

// SetFailFast configures whether to stop on first failure
func (a *Assertions) SetFailFast(failFast bool) {
	a.failFast = failFast
}

// AssertStatus asserts that plugin status matches expected
func (a *Assertions) AssertStatus(t *testing.T, actual, expected plugins.PluginStatus) {
	t.Helper()

	if actual.State != expected.State {
		a.fail(t, "Status state mismatch: expected %s, got %s", expected.State, actual.State)
	}

	if actual.Healthy != expected.Healthy {
		a.fail(t, "Status healthy mismatch: expected %v, got %v", expected.Healthy, actual.Healthy)
	}

	if expected.Message != "" && actual.Message != expected.Message {
		a.fail(t, "Status message mismatch: expected %s, got %s", expected.Message, actual.Message)
	}
}

// AssertHealthy asserts that a plugin is healthy
func (a *Assertions) AssertHealthy(t *testing.T, plugin plugins.ExtendedPlugin) {
	t.Helper()

	status := plugin.Status()
	if !status.Healthy {
		a.fail(t, "Plugin %s is not healthy: %s", plugin.Name(), status.Message)
	}
}

// AssertState asserts that plugin is in a specific state
func (a *Assertions) AssertState(t *testing.T, plugin plugins.ExtendedPlugin, expectedState string) {
	t.Helper()

	status := plugin.Status()
	if status.State != expectedState {
		a.fail(t, "Plugin %s state mismatch: expected %s, got %s",
			plugin.Name(), expectedState, status.State)
	}
}

// AssertMetrics asserts that plugin metrics match expected values
func (a *Assertions) AssertMetrics(t *testing.T, plugin plugins.ExtendedPlugin, expected map[string]interface{}) {
	t.Helper()

	status := plugin.Status()
	if status.Metrics == nil {
		if len(expected) > 0 {
			a.fail(t, "Plugin %s has no metrics but expected %v", plugin.Name(), expected)
		}
		return
	}

	for key, expectedValue := range expected {
		actualValue, exists := status.Metrics[key]
		if !exists {
			a.fail(t, "Plugin %s missing metric %s", plugin.Name(), key)
			continue
		}

		if !reflect.DeepEqual(actualValue, expectedValue) {
			a.fail(t, "Plugin %s metric %s mismatch: expected %v, got %v",
				plugin.Name(), key, expectedValue, actualValue)
		}
	}
}

// AssertLifecycle asserts that lifecycle events occurred in order
func (a *Assertions) AssertLifecycle(t *testing.T, actual []Event, expected []LifecycleEvent) {
	t.Helper()

	if len(actual) < len(expected) {
		a.fail(t, "Not enough lifecycle events: expected %d, got %d", len(expected), len(actual))
		return
	}

	for i, expectedEvent := range expected {
		actualEvent := actual[i]

		if !strings.HasPrefix(actualEvent.Name, expectedEvent.Type) {
			a.fail(t, "Lifecycle event %d mismatch: expected %s, got %s",
				i, expectedEvent.Type, actualEvent.Name)
		}

		if expectedEvent.Error != nil && actualEvent.Data != expectedEvent.Error {
			a.fail(t, "Lifecycle event %d error mismatch: expected %v, got %v",
				i, expectedEvent.Error, actualEvent.Data)
		}
	}
}

// AssertInitialized asserts that a plugin was initialized
func (a *Assertions) AssertInitialized(t *testing.T, harness *TestHarness) {
	t.Helper()

	if err := harness.AssertInitialized(); err != nil {
		a.fail(t, "%v", err)
	}
}

// AssertExecuted asserts that a plugin was executed n times
func (a *Assertions) AssertExecuted(t *testing.T, harness *TestHarness, times int) {
	t.Helper()

	if err := harness.AssertExecuted(times); err != nil {
		a.fail(t, "%v", err)
	}
}

// AssertCleaned asserts that a plugin was cleaned up
func (a *Assertions) AssertCleaned(t *testing.T, harness *TestHarness) {
	t.Helper()

	if err := harness.AssertCleaned(); err != nil {
		a.fail(t, "%v", err)
	}
}

// AssertOutput asserts that output matches expected
func (a *Assertions) AssertOutput(t *testing.T, actual, expected interface{}) {
	t.Helper()

	if !reflect.DeepEqual(actual, expected) {
		a.fail(t, "Output mismatch:\nExpected: %+v\nActual: %+v", expected, actual)
	}
}

// AssertOutputContains asserts that output contains a substring
func (a *Assertions) AssertOutputContains(t *testing.T, output interface{}, substring string) {
	t.Helper()

	outputStr := fmt.Sprintf("%v", output)
	if !strings.Contains(outputStr, substring) {
		a.fail(t, "Output does not contain %q: %s", substring, outputStr)
	}
}

// AssertError asserts that an error occurred and contains expected text
func (a *Assertions) AssertError(t *testing.T, err error, contains string) {
	t.Helper()

	if err == nil {
		a.fail(t, "Expected error containing %q but got nil", contains)
		return
	}

	if contains != "" && !strings.Contains(err.Error(), contains) {
		a.fail(t, "Error does not contain %q: %v", contains, err)
	}
}

// AssertNoError asserts that no error occurred
func (a *Assertions) AssertNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		a.fail(t, "Unexpected error: %v", err)
	}
}

// AssertExecutionTime asserts that execution time is within limit
func (a *Assertions) AssertExecutionTime(t *testing.T, duration, maxDuration time.Duration) {
	t.Helper()

	if duration > maxDuration {
		a.fail(t, "Execution time %v exceeds limit %v", duration, maxDuration)
	}
}

// AssertMemoryUsage asserts that memory usage is within limit
func (a *Assertions) AssertMemoryUsage(t *testing.T, bytes, maxBytes int64) {
	t.Helper()

	if bytes > maxBytes {
		a.fail(t, "Memory usage %d bytes exceeds limit %d bytes", bytes, maxBytes)
	}
}

// AssertEventOccurred asserts that a specific event occurred
func (a *Assertions) AssertEventOccurred(t *testing.T, events []Event, eventName string) {
	t.Helper()

	for _, event := range events {
		if event.Name == eventName {
			return // Event found
		}
	}

	a.fail(t, "Event %q did not occur", eventName)
}

// AssertEventOrder asserts that events occurred in a specific order
func (a *Assertions) AssertEventOrder(t *testing.T, events []Event, expectedOrder []string) {
	t.Helper()

	eventIndex := 0
	for _, expectedName := range expectedOrder {
		found := false
		for i := eventIndex; i < len(events); i++ {
			if events[i].Name == expectedName {
				eventIndex = i + 1
				found = true
				break
			}
		}

		if !found {
			a.fail(t, "Event %q not found in expected position", expectedName)
		}
	}
}

// AssertConfigValid asserts that a configuration is valid
func (a *Assertions) AssertConfigValid(t *testing.T, plugin plugins.ExtendedPlugin, config plugins.PluginConfig) {
	t.Helper()

	if err := plugin.ValidateConfig(config); err != nil {
		a.fail(t, "Config validation failed: %v", err)
	}
}

// AssertConfigInvalid asserts that a configuration is invalid
func (a *Assertions) AssertConfigInvalid(t *testing.T, plugin plugins.ExtendedPlugin, config plugins.PluginConfig) {
	t.Helper()

	if err := plugin.ValidateConfig(config); err == nil {
		a.fail(t, "Expected config validation to fail but it passed")
	}
}

// AssertDependenciesResolved asserts that dependencies are properly resolved
func (a *Assertions) AssertDependenciesResolved(t *testing.T, plugin plugins.ExtendedPlugin, registry *MockRegistry) {
	t.Helper()

	deps := plugin.Dependencies()
	for _, dep := range deps {
		if _, err := registry.Get(dep); err != nil {
			a.fail(t, "Dependency %q not resolved: %v", dep, err)
		}
	}
}

// AssertCapability asserts that a plugin has a specific capability
func (a *Assertions) AssertCapability(t *testing.T, plugin plugins.ExtendedPlugin, capability string) {
	t.Helper()

	capabilities := plugin.Capabilities()
	for _, cap := range capabilities {
		if cap == capability {
			return // Capability found
		}
	}

	a.fail(t, "Plugin %s does not have capability %q", plugin.Name(), capability)
}

// AssertVersion asserts that plugin version matches expected
func (a *Assertions) AssertVersion(t *testing.T, plugin plugins.ExtendedPlugin, expectedVersion string) {
	t.Helper()

	actualVersion := plugin.Version()
	if actualVersion != expectedVersion {
		a.fail(t, "Plugin %s version mismatch: expected %s, got %s",
			plugin.Name(), expectedVersion, actualVersion)
	}
}

// AssertSchemaValid asserts that config schema is valid
func (a *Assertions) AssertSchemaValid(t *testing.T, plugin plugins.ExtendedPlugin) {
	t.Helper()

	schema := plugin.GetConfigSchema()

	if schema.Description == "" {
		a.fail(t, "Plugin %s config schema missing description", plugin.Name())
	}

	if len(schema.Fields) == 0 && len(schema.Properties) == 0 {
		a.fail(t, "Plugin %s config schema has no fields defined", plugin.Name())
	}

	// Validate field definitions
	for _, field := range schema.Fields {
		if field.Name == "" {
			a.fail(t, "Plugin %s has field with empty name", plugin.Name())
		}
		if field.Type == "" {
			a.fail(t, "Plugin %s field %s missing type", plugin.Name(), field.Name)
		}
		if field.Description == "" {
			a.fail(t, "Plugin %s field %s missing description", plugin.Name(), field.Name)
		}
	}
}

// fail handles test failure based on failFast setting
func (a *Assertions) fail(t *testing.T, format string, args ...interface{}) {
	t.Helper()

	if a.failFast {
		t.Fatalf(format, args...)
	} else {
		t.Errorf(format, args...)
	}
}

// AssertionGroup allows grouping multiple assertions
type AssertionGroup struct {
	t          *testing.T
	assertions *Assertions
	errors     []string
}

// NewAssertionGroup creates a new assertion group
func NewAssertionGroup(t *testing.T) *AssertionGroup {
	return &AssertionGroup{
		t:          t,
		assertions: &Assertions{failFast: false},
		errors:     []string{},
	}
}

// Assert adds an assertion to the group
func (g *AssertionGroup) Assert(assertion func()) {
	// Capture any errors from the assertion
	assertion()
}

// Evaluate evaluates all assertions and fails if any failed
func (g *AssertionGroup) Evaluate() {
	if len(g.errors) > 0 {
		g.t.Fatalf("Assertion group failed with %d errors:\n%s",
			len(g.errors), strings.Join(g.errors, "\n"))
	}
}
