package observability

import (
	"errors"
	"testing"

	"github.com/kousha/gometa/core"
)

// ================================================================================
// Mock Module for Testing
// ================================================================================

// mockModule is a test module implementation
type mockModuleObservability struct {
	name           string
	dependencies   []string
	priority       int
	initCalled     bool
	processCalled  bool
	shutdownCalled bool
	initError      error
	processError   error
	shutdownError  error
}

func newMockModuleObservability(name string) *mockModuleObservability {
	return &mockModuleObservability{
		name:         name,
		dependencies: []string{},
		priority:     core.PriorityNormal,
	}
}

func (m *mockModuleObservability) Name() string {
	return m.name
}

func (m *mockModuleObservability) DependsOn() []string {
	return m.dependencies
}

func (m *mockModuleObservability) Priority() int {
	return m.priority
}

func (m *mockModuleObservability) Init(ctx *core.Context) error {
	m.initCalled = true
	return m.initError
}

func (m *mockModuleObservability) Process(ctx *core.Context) error {
	m.processCalled = true
	return m.processError
}

func (m *mockModuleObservability) Shutdown(ctx *core.Context) error {
	m.shutdownCalled = true
	return m.shutdownError
}

// ================================================================================
// Module Wrapper Tests
// ================================================================================

// TestWrapModule verifies basic module wrapping
func TestWrapModule(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	module := newMockModuleObservability("test-module")
	wrapped := WrapModule(module, tracker)

	// Verify wrapped module implements interface
	if _, ok := wrapped.(core.Module); !ok {
		t.Error("wrapped module doesn't implement core.Module")
	}

	// Verify interface methods
	if wrapped.Name() != "test-module" {
		t.Error("Name() not delegated correctly")
	}
	if wrapped.Priority() != core.PriorityNormal {
		t.Error("Priority() not delegated correctly")
	}
	if len(wrapped.DependsOn()) != 0 {
		t.Error("DependsOn() not delegated correctly")
	}
}

// TestWrapModule_NilTracker verifies wrapping with nil tracker returns original
func TestWrapModule_NilTracker(t *testing.T) {
	module := newMockModuleObservability("test-module")
	wrapped := WrapModule(module, nil)

	// Should return original module (compare by name since interface comparison)
	if wrapped.Name() != module.Name() {
		t.Error("expected original module when tracker is nil")
	}
	// Verify it's actually the same instance
	if underlying := GetUnderlyingModule(wrapped); underlying != module {
		t.Error("expected same instance")
	}
}

// TestInstrumentedModule_Init verifies Init instrumentation
func TestInstrumentedModule_Init(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	module := newMockModuleObservability("test-module")
	wrapped := WrapModule(module, tracker)

	// Create context
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Call Init
	err := wrapped.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify underlying module was called
	if !module.initCalled {
		t.Error("underlying module Init not called")
	}

	// Verify metrics recorded
	totalMetric := metrics.GetCounter("module.test-module.init.total")
	if totalMetric != 1 {
		t.Errorf("expected init.total=1, got %d", totalMetric)
	}

	successMetric := metrics.GetCounter("module.test-module.init.success")
	if successMetric != 1 {
		t.Errorf("expected init.success=1, got %d", successMetric)
	}

	// Verify span created
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 span, got %d", traces.GetCompletedSpanCount())
	}
}

// TestInstrumentedModule_Process verifies Process instrumentation
func TestInstrumentedModule_Process(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	module := newMockModuleObservability("test-module")
	wrapped := WrapModule(module, tracker)

	// Create context
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Call Process
	err := wrapped.Process(ctx)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify underlying module was called
	if !module.processCalled {
		t.Error("underlying module Process not called")
	}

	// Verify metrics
	totalMetric := metrics.GetCounter("module.test-module.process.total")
	if totalMetric != 1 {
		t.Errorf("expected process.total=1, got %d", totalMetric)
	}

	// Verify span
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 span, got %d", traces.GetCompletedSpanCount())
	}
}

// TestInstrumentedModule_Shutdown verifies Shutdown instrumentation
func TestInstrumentedModule_Shutdown(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	module := newMockModuleObservability("test-module")
	wrapped := WrapModule(module, tracker)

	// Create context
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Call Shutdown
	err := wrapped.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	// Verify underlying module was called
	if !module.shutdownCalled {
		t.Error("underlying module Shutdown not called")
	}

	// Verify metrics
	totalMetric := metrics.GetCounter("module.test-module.shutdown.total")
	if totalMetric != 1 {
		t.Errorf("expected shutdown.total=1, got %d", totalMetric)
	}

	// Verify span
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 span, got %d", traces.GetCompletedSpanCount())
	}
}

// TestInstrumentedModule_ErrorPropagation verifies error handling
func TestInstrumentedModule_ErrorPropagation(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	module := newMockModuleObservability("test-module")
	testError := errors.New("module load failed")
	module.processError = testError
	wrapped := WrapModule(module, tracker)

	// Create context
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Call Process (should fail)
	err := wrapped.Process(ctx)
	if err != testError {
		t.Fatalf("expected test error, got %v", err)
	}

	// Verify failure metrics
	failureMetric := metrics.GetCounter("module.test-module.process.failure")
	if failureMetric != 1 {
		t.Errorf("expected process.failure=1, got %d", failureMetric)
	}

	// Verify span has error
	spans := traces.GetAllSpans()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	if spans[0].Status != SpanStatusError {
		t.Error("span should have error status")
	}
}

// TestInstrumentModules verifies bulk instrumentation
func TestInstrumentModules(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Create multiple modules
	modules := []core.Module{
		newMockModuleObservability("module-1"),
		newMockModuleObservability("module-2"),
		newMockModuleObservability("module-3"),
	}

	// Instrument all
	instrumented := InstrumentModules(modules, tracker)

	// Verify count
	if len(instrumented) != 3 {
		t.Fatalf("expected 3 modules, got %d", len(instrumented))
	}

	// Verify all are wrapped
	for i, module := range instrumented {
		if _, ok := module.(*InstrumentedModule); !ok {
			t.Errorf("module %d not wrapped", i)
		}
	}

	// Verify they work
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	for _, module := range instrumented {
		if err := module.Init(ctx); err != nil {
			t.Errorf("Init failed: %v", err)
		}
	}

	// Verify 3 spans created
	if traces.GetCompletedSpanCount() != 3 {
		t.Errorf("expected 3 spans, got %d", traces.GetCompletedSpanCount())
	}
}

// TestInstrumentModules_NilTracker verifies nil tracker handling
func TestInstrumentModules_NilTracker(t *testing.T) {
	modules := []core.Module{
		newMockModuleObservability("module-1"),
		newMockModuleObservability("module-2"),
	}

	// Instrument with nil tracker
	instrumented := InstrumentModules(modules, nil)

	// Should return original modules
	for i := range modules {
		if instrumented[i] != modules[i] {
			t.Error("expected original modules when tracker is nil")
		}
	}
}

// TestDefaultModuleInstrumentationConfig verifies default config
func TestDefaultModuleInstrumentationConfig(t *testing.T) {
	config := DefaultModuleInstrumentationConfig()

	if !config.EnableMetrics {
		t.Error("metrics should be enabled by default")
	}
	if !config.EnableTracing {
		t.Error("tracing should be enabled by default")
	}
	if len(config.IncludeModules) != 0 {
		t.Error("include list should be empty (all modules)")
	}
	if len(config.ExcludeModules) != 0 {
		t.Error("exclude list should be empty")
	}
}

// TestModuleInstrumentationConfig_ShouldInstrument verifies filtering
func TestModuleInstrumentationConfig_ShouldInstrument(t *testing.T) {
	tests := []struct {
		name       string
		config     *ModuleInstrumentationConfig
		moduleName string
		expected   bool
	}{
		{
			name:       "default config - all modules",
			config:     DefaultModuleInstrumentationConfig(),
			moduleName: "any-module",
			expected:   true,
		},
		{
			name: "exclude specific module",
			config: &ModuleInstrumentationConfig{
				ExcludeModules: []string{"parser"},
			},
			moduleName: "parser",
			expected:   false,
		},
		{
			name: "exclude doesn't match",
			config: &ModuleInstrumentationConfig{
				ExcludeModules: []string{"parser"},
			},
			moduleName: "generator",
			expected:   true,
		},
		{
			name: "include specific module",
			config: &ModuleInstrumentationConfig{
				IncludeModules: []string{"parser", "generator"},
			},
			moduleName: "parser",
			expected:   true,
		},
		{
			name: "include doesn't match",
			config: &ModuleInstrumentationConfig{
				IncludeModules: []string{"parser"},
			},
			moduleName: "generator",
			expected:   false,
		},
		{
			name: "exclude overrides include",
			config: &ModuleInstrumentationConfig{
				IncludeModules: []string{"parser"},
				ExcludeModules: []string{"parser"},
			},
			moduleName: "parser",
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.config.shouldInstrument(tt.moduleName)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestInstrumentModulesSelective verifies selective instrumentation
func TestInstrumentModulesSelective(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Create modules
	modules := []core.Module{
		newMockModuleObservability("parser"),
		newMockModuleObservability("generator"),
		newMockModuleObservability("compiler"),
	}

	// Config to only instrument parser and generator
	config := &ModuleInstrumentationConfig{
		IncludeModules: []string{"parser", "generator"},
	}

	// Instrument selectively
	instrumented := InstrumentModulesSelective(modules, tracker, config)

	// Verify parser is wrapped
	if _, ok := instrumented[0].(*InstrumentedModule); !ok {
		t.Error("parser should be wrapped")
	}

	// Verify generator is wrapped
	if _, ok := instrumented[1].(*InstrumentedModule); !ok {
		t.Error("generator should be wrapped")
	}

	// Verify compiler is not wrapped
	if _, ok := instrumented[2].(*InstrumentedModule); ok {
		t.Error("compiler should not be wrapped")
	}
}

// TestInstrumentModulesSelective_NilConfig verifies default config usage
func TestInstrumentModulesSelective_NilConfig(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	modules := []core.Module{
		newMockModuleObservability("module-1"),
	}

	// Use nil config - should use defaults
	instrumented := InstrumentModulesSelective(modules, tracker, nil)

	// Should be wrapped (default is all modules)
	if _, ok := instrumented[0].(*InstrumentedModule); !ok {
		t.Error("module should be wrapped with default config")
	}
}

// TestGetUnderlyingModule verifies unwrapping
func TestGetUnderlyingModule(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	original := newMockModuleObservability("test-module")
	wrapped := WrapModule(original, tracker)

	// Unwrap
	unwrapped := GetUnderlyingModule(wrapped)

	// Should get original module (compare names)
	if unwrapped.Name() != original.Name() {
		t.Error("unwrapped module name mismatch")
	}

	// Type assertion should work
	if mock, ok := unwrapped.(*mockModuleObservability); !ok {
		t.Error("unwrapped module is not correct type")
	} else if mock != original {
		t.Error("unwrapped is not the same instance")
	}
}

// TestGetUnderlyingModule_NotWrapped verifies unwrapping non-wrapped module
func TestGetUnderlyingModule_NotWrapped(t *testing.T) {
	module := newMockModuleObservability("test-module")

	// Unwrap non-wrapped module
	unwrapped := GetUnderlyingModule(module)

	// Should return same module (compare names)
	if unwrapped.Name() != module.Name() {
		t.Error("expected same module name for non-wrapped input")
	}

	// Should be same instance
	if mock, ok := unwrapped.(*mockModuleObservability); !ok {
		t.Error("module is not correct type")
	} else if mock != module {
		t.Error("not the same instance")
	}
}

// ================================================================================
// Integration Tests
// ================================================================================

// TestCompleteModuleLifecycle verifies full lifecycle with instrumentation
func TestCompleteModuleLifecycle(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	module := newMockModuleObservability("test-module")
	wrapped := WrapModule(module, tracker)

	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Full lifecycle
	if err := wrapped.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if err := wrapped.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}
	if err := wrapped.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	// Verify all phases called
	if !module.initCalled || !module.processCalled || !module.shutdownCalled {
		t.Error("not all lifecycle methods called")
	}

	// Verify 3 spans (one per phase)
	if traces.GetCompletedSpanCount() != 3 {
		t.Errorf("expected 3 spans, got %d", traces.GetCompletedSpanCount())
	}

	// Verify metrics for all phases
	phases := []string{"init", "process", "shutdown"}
	for _, phase := range phases {
		metricName := "module.test-module." + phase + ".total"
		count := metrics.GetCounter(metricName)
		if count != 1 {
			t.Errorf("expected %s=1, got %d", metricName, count)
		}
	}
}
