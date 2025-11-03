// Package testing provides comprehensive testing utilities for GoMeta plugin developers.
// It includes test harnesses, mocks, fixtures, assertions, benchmarking, and coverage tools.
package testing

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins"
)

// TestFramework provides the main interface for plugin testing utilities
type TestFramework interface {
	// Core testing methods
	NewTestSuite(name string) *TestSuite
	NewHarness(plugin plugins.ExtendedPlugin) *TestHarness

	// Mock providers
	MockPluginManager() *MockPluginManager
	MockContext() *MockContext
	MockRegistry() *MockRegistry
	MockEventBus() *MockEventBus

	// Fixture providers
	FixturePlugin(name string) plugins.ExtendedPlugin
	FixtureConfig(name string) plugins.PluginConfig
	FixtureInput(name string) interface{}

	// Assertion helpers
	AssertStatus(t *testing.T, plugin plugins.ExtendedPlugin, expected plugins.PluginStatus)
	AssertLifecycle(t *testing.T, plugin plugins.ExtendedPlugin, events []LifecycleEvent)
	AssertOutput(t *testing.T, actual, expected interface{})

	// Performance testing
	Benchmark(plugin plugins.ExtendedPlugin, opts BenchmarkOptions) *BenchmarkResult

	// Coverage reporting
	CoverageReport(plugin plugins.ExtendedPlugin) *CoverageReport
}

// Framework implements TestFramework interface
type Framework struct {
	suites     map[string]*TestSuite
	harnesses  map[string]*TestHarness
	assertions *Assertions
	benchmarks *BenchmarkRunner
	coverage   *CoverageCollector
}

// NewFramework creates a new testing framework instance
func NewFramework() *Framework {
	return &Framework{
		suites:     make(map[string]*TestSuite),
		harnesses:  make(map[string]*TestHarness),
		assertions: NewAssertions(),
		benchmarks: NewBenchmarkRunner(),
		coverage:   NewCoverageCollector(),
	}
}

// NewTestSuite creates a new test suite
func (f *Framework) NewTestSuite(name string) *TestSuite {
	suite := &TestSuite{
		Name:       name,
		Tests:      []TestCase{},
		Benchmarks: []BenchmarkCase{},
		framework:  f,
	}
	f.suites[name] = suite
	return suite
}

// NewHarness creates a new test harness for a plugin
func (f *Framework) NewHarness(plugin plugins.ExtendedPlugin) *TestHarness {
	harness := &TestHarness{
		Plugin:         plugin,
		Manager:        f.MockPluginManager(),
		Context:        context.Background(),
		Logger:         NewTestLogger(),
		Metrics:        NewTestMetrics(),
		RecordedEvents: []Event{},
		ExpectedEvents: []Event{},
		framework:      f,
	}
	f.harnesses[plugin.Name()] = harness
	return harness
}

// MockPluginManager returns a mock plugin manager
func (f *Framework) MockPluginManager() *MockPluginManager {
	return NewMockPluginManager()
}

// MockContext returns a mock context
func (f *Framework) MockContext() *MockContext {
	return NewMockContext()
}

// MockRegistry returns a mock registry
func (f *Framework) MockRegistry() *MockRegistry {
	return NewMockRegistry()
}

// MockEventBus returns a mock event bus
func (f *Framework) MockEventBus() *MockEventBus {
	return NewMockEventBus()
}

// FixturePlugin returns a fixture plugin for testing
func (f *Framework) FixturePlugin(name string) plugins.ExtendedPlugin {
	switch name {
	case "simple":
		return NewSimpleFixturePlugin()
	case "complex":
		return NewComplexFixturePlugin()
	case "failing":
		return NewFailingFixturePlugin()
	default:
		return NewSimpleFixturePlugin()
	}
}

// FixtureConfig returns a fixture configuration
func (f *Framework) FixtureConfig(name string) plugins.PluginConfig {
	switch name {
	case "valid":
		return plugins.PluginConfig{
			Name:    "test-plugin",
			Version: "1.0.0",
			Enabled: true,
			Timeout: 30,
			Settings: map[string]string{
				"key1": "value1",
				"key2": "value2",
			},
		}
	case "invalid":
		return plugins.PluginConfig{
			Name:    "", // Invalid: empty name
			Version: "invalid-version",
			Timeout: -1, // Invalid: negative timeout
		}
	case "minimal":
		return plugins.PluginConfig{
			Name:    "minimal",
			Version: "1.0.0",
			Enabled: true,
		}
	default:
		return plugins.PluginConfig{}
	}
}

// FixtureInput returns fixture input data
func (f *Framework) FixtureInput(name string) interface{} {
	switch name {
	case "simple":
		return map[string]interface{}{
			"action": "process",
			"data":   "test data",
		}
	case "complex":
		return map[string]interface{}{
			"action": "transform",
			"data": map[string]interface{}{
				"nested": map[string]string{
					"key": "value",
				},
				"array": []int{1, 2, 3},
			},
		}
	case "empty":
		return nil
	default:
		return "default input"
	}
}

// AssertStatus asserts the plugin status matches expected
func (f *Framework) AssertStatus(t *testing.T, plugin plugins.ExtendedPlugin, expected plugins.PluginStatus) {
	t.Helper()
	actual := plugin.Status()
	f.assertions.AssertStatus(t, actual, expected)
}

// AssertLifecycle asserts lifecycle events occurred in order
func (f *Framework) AssertLifecycle(t *testing.T, plugin plugins.ExtendedPlugin, events []LifecycleEvent) {
	t.Helper()
	harness := f.harnesses[plugin.Name()]
	if harness == nil {
		t.Fatal("no harness found for plugin")
	}
	f.assertions.AssertLifecycle(t, harness.RecordedEvents, events)
}

// AssertOutput asserts the output matches expected
func (f *Framework) AssertOutput(t *testing.T, actual, expected interface{}) {
	t.Helper()
	f.assertions.AssertOutput(t, actual, expected)
}

// Benchmark runs performance benchmarks on a plugin
func (f *Framework) Benchmark(plugin plugins.ExtendedPlugin, opts BenchmarkOptions) *BenchmarkResult {
	return f.benchmarks.Run(plugin, opts)
}

// CoverageReport generates a coverage report for plugin tests
func (f *Framework) CoverageReport(plugin plugins.ExtendedPlugin) *CoverageReport {
	return f.coverage.Report(plugin.Name())
}

// LifecycleEvent represents a plugin lifecycle event
type LifecycleEvent struct {
	Type      string
	Timestamp time.Time
	Data      interface{}
	Error     error
}

// Event represents a recorded event
type Event struct {
	Name      string
	Source    string
	Timestamp time.Time
	Data      interface{}
}

// BenchmarkOptions configures benchmark execution
type BenchmarkOptions struct {
	Iterations  int
	Parallelism int
	WarmupRuns  int
	Input       interface{}
	Timeout     time.Duration
}

// Helper functions for common testing scenarios

// RunPluginLifecycle runs a complete plugin lifecycle test
func RunPluginLifecycle(t *testing.T, plugin plugins.ExtendedPlugin, config plugins.PluginConfig, input interface{}) (interface{}, error) {
	t.Helper()

	ctx := context.Background()

	// Initialize
	if err := plugin.Initialize(ctx, config); err != nil {
		return nil, fmt.Errorf("initialization failed: %w", err)
	}

	// Execute
	output, err := plugin.Execute(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("execution failed: %w", err)
	}

	// Cleanup
	if err := plugin.Cleanup(ctx); err != nil {
		return output, fmt.Errorf("cleanup failed: %w", err)
	}

	return output, nil
}

// ValidatePluginConfig validates a plugin's configuration
func ValidatePluginConfig(t *testing.T, plugin plugins.ExtendedPlugin, config plugins.PluginConfig) {
	t.Helper()

	if err := plugin.ValidateConfig(config); err != nil {
		t.Errorf("config validation failed: %v", err)
	}

	schema := plugin.GetConfigSchema()
	if schema.Description == "" {
		t.Error("plugin config schema missing description")
	}
}

// TestPluginHealthCheck tests a plugin's health check functionality
func TestPluginHealthCheck(t *testing.T, plugin plugins.ExtendedPlugin) {
	t.Helper()

	ctx := context.Background()
	if err := plugin.HealthCheck(ctx); err != nil {
		t.Errorf("health check failed: %v", err)
	}

	status := plugin.Status()
	if !status.Healthy {
		t.Errorf("plugin unhealthy: %s", status.Message)
	}
}

// ComparePluginOutputs compares two plugin outputs for equality
func ComparePluginOutputs(t *testing.T, actual, expected interface{}) bool {
	t.Helper()

	framework := NewFramework()
	framework.AssertOutput(t, actual, expected)
	return true
}
