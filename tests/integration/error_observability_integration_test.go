// Package integration provides end-to-end integration tests.
package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/errors"
	internalconfig "github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/observability"
	"github.com/kousha/gometa/internal/runtime"
)

// ================================================================================
// Error Observability Integration Tests
// ================================================================================
//
// These tests verify end-to-end integration of error observability with the
// runtime system, demonstrating automatic error tracking, metrics collection,
// and trace correlation.

// TestErrorObservability_RuntimeIntegration verifies error tracking during runtime execution.
func TestErrorObservability_RuntimeIntegration(t *testing.T) {
	// Setup: Create runtime with observability enabled
	cfg := internalconfig.DefaultConfig()
	log := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, log)

	rt := runtime.NewRuntime(cfg)

	// Create modules that will fail with different error types
	failingModule1 := &MockFailingModule{
		name:      "module-config-error",
		errorFunc: func() error { return errors.NewInvalidConfig("invalid configuration") },
	}
	failingModule2 := &MockFailingModule{
		name:      "module-input-error",
		errorFunc: func() error { return errors.NewInvalidInput("field", "invalid input") },
	}
	failingModule3 := &MockFailingModule{
		name:      "module-internal-error",
		errorFunc: func() error { return errors.NewInternal("internal failure") },
	}

	// Register modules
	if err := rt.RegisterModule(failingModule1); err != nil {
		t.Fatalf("failed to register module1: %v", err)
	}
	if err := rt.RegisterModule(failingModule2); err != nil {
		t.Fatalf("failed to register module2: %v", err)
	}
	if err := rt.RegisterModule(failingModule3); err != nil {
		t.Fatalf("failed to register module3: %v", err)
	}

	// Enable error collection to track all errors
	rt.EnableErrorCollection()

	// Execute runtime (will collect all errors)
	err := rt.Run(ctx)
	if err == nil {
		t.Fatal("expected runtime to fail with collected errors")
	}

	// Verify error observability integration captured all errors
	errorIntegration := rt.GetErrorIntegration()
	if errorIntegration == nil {
		t.Fatal("error integration is nil")
	}

	// Check that all error types were tracked
	allStats := errorIntegration.GetAllErrorStats()
	if len(allStats) != 3 {
		t.Errorf("expected 3 error types tracked, got %d", len(allStats))
	}

	// Verify individual error type statistics
	configStats, ok := errorIntegration.GetErrorStats("invalid_config")
	if !ok {
		t.Error("invalid_config error not tracked")
	} else if configStats.Count != 1 {
		t.Errorf("expected invalid_config count 1, got %d", configStats.Count)
	}

	inputStats, ok := errorIntegration.GetErrorStats("invalid_input")
	if !ok {
		t.Error("invalid_input error not tracked")
	} else if inputStats.Count != 1 {
		t.Errorf("expected invalid_input count 1, got %d", inputStats.Count)
	}

	internalStats, ok := errorIntegration.GetErrorStats("internal_error")
	if !ok {
		t.Error("internal_error not tracked")
	} else if internalStats.Count != 1 {
		t.Errorf("expected internal_error count 1, got %d", internalStats.Count)
	}

	// Verify metrics were recorded
	metricsCollector := rt.GetMetricsCollector()
	if metricsCollector == nil {
		t.Fatal("metrics collector is nil")
	}

	totalErrors := metricsCollector.GetCounter("errors.total.count")
	if totalErrors != 3 {
		t.Errorf("expected total error count 3, got %d", totalErrors)
	}

	configErrorMetric := metricsCollector.GetCounter("errors.invalid_config.count")
	if configErrorMetric != 1 {
		t.Errorf("expected invalid_config metric 1, got %d", configErrorMetric)
	}
}

// TestErrorObservability_ErrorRates verifies error rate calculation.
func TestErrorObservability_ErrorRates(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	log := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, log)

	rt := runtime.NewRuntime(cfg)

	// Create 10 modules that will fail with same error type
	for i := 0; i < 10; i++ {
		module := &MockFailingModule{
			name:      fmt.Sprintf("module-%d", i),
			errorFunc: func() error { return errors.NewInvalidConfig("config error") },
		}
		if err := rt.RegisterModule(module); err != nil {
			t.Fatalf("failed to register module %d: %v", i, err)
		}
	}

	rt.EnableErrorCollection()

	// Execute runtime
	_ = rt.Run(ctx)

	// Get error integration
	errorIntegration := rt.GetErrorIntegration()

	// Calculate error rate over 1 second window
	rate := errorIntegration.GetErrorRate("invalid_config", 1*time.Second)

	// Should be 10 errors per second
	if rate != 10.0 {
		t.Errorf("expected error rate 10.0/sec, got %.2f/sec", rate)
	}

	// Calculate rate for all errors
	totalRate := errorIntegration.GetErrorRate("", 1*time.Second)
	if totalRate != 10.0 {
		t.Errorf("expected total error rate 10.0/sec, got %.2f/sec", totalRate)
	}
}

// TestErrorObservability_TopErrors verifies top errors retrieval.
func TestErrorObservability_TopErrors(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	log := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, log)

	rt := runtime.NewRuntime(cfg)

	// Create modules with different error frequencies
	// 10 config errors
	for i := 0; i < 10; i++ {
		module := &MockFailingModule{
			name:      fmt.Sprintf("module-config-%d", i),
			errorFunc: func() error { return errors.NewInvalidConfig("config error") },
		}
		rt.RegisterModule(module)
	}

	// 5 input errors
	for i := 0; i < 5; i++ {
		module := &MockFailingModule{
			name:      fmt.Sprintf("module-input-%d", i),
			errorFunc: func() error { return errors.NewInvalidInput("field", "input error") },
		}
		rt.RegisterModule(module)
	}

	// 2 internal errors
	for i := 0; i < 2; i++ {
		module := &MockFailingModule{
			name:      fmt.Sprintf("module-internal-%d", i),
			errorFunc: func() error { return errors.NewInternal("internal error") },
		}
		rt.RegisterModule(module)
	}

	rt.EnableErrorCollection()
	_ = rt.Run(ctx)

	// Get top 3 errors
	errorIntegration := rt.GetErrorIntegration()
	topErrors := errorIntegration.GetTopErrors(3)

	if len(topErrors) != 3 {
		t.Fatalf("expected 3 top errors, got %d", len(topErrors))
	}

	// Verify ordering by frequency
	if topErrors[0].ErrorType != "invalid_config" || topErrors[0].Count != 10 {
		t.Errorf("expected 1st: invalid_config with 10, got %s with %d", topErrors[0].ErrorType, topErrors[0].Count)
	}
	if topErrors[1].ErrorType != "invalid_input" || topErrors[1].Count != 5 {
		t.Errorf("expected 2nd: invalid_input with 5, got %s with %d", topErrors[1].ErrorType, topErrors[1].Count)
	}
	if topErrors[2].ErrorType != "internal_error" || topErrors[2].Count != 2 {
		t.Errorf("expected 3rd: internal_error with 2, got %s with %d", topErrors[2].ErrorType, topErrors[2].Count)
	}
}

// TestErrorObservability_PerformanceTracker verifies performance tracker integration.
func TestErrorObservability_PerformanceTracker(t *testing.T) {
	cfg := internalconfig.DefaultConfig()

	rt := runtime.NewRuntime(cfg)

	// Get performance tracker
	tracker := rt.GetPerformanceTracker()
	if tracker == nil {
		t.Fatal("performance tracker is nil")
	}

	// Get error integration
	errorIntegration := rt.GetErrorIntegration()
	if errorIntegration == nil {
		t.Fatal("error integration is nil")
	}

	// Track a custom operation with an error
	err := tracker.TrackOperation(context.Background(), "test.operation", observability.SpanKindInternal,
		func(ctx context.Context, span *observability.Span) error {
			testErr := errors.NewInvalidInput("field", "test error")
			errorIntegration.TrackError(ctx, testErr)
			return testErr
		})

	if err == nil {
		t.Fatal("expected error from tracked operation")
	}

	// Verify error was tracked
	stats, ok := errorIntegration.GetErrorStats("invalid_input")
	if !ok {
		t.Fatal("error not tracked via performance tracker")
	}
	if stats.Count != 1 {
		t.Errorf("expected error count 1, got %d", stats.Count)
	}

	// Verify metrics were recorded
	metricsCollector := rt.GetMetricsCollector()
	totalErrors := metricsCollector.GetCounter("errors.total.count")
	if totalErrors != 1 {
		t.Errorf("expected total error count 1, got %d", totalErrors)
	}
}

// TestErrorObservability_GlobalIntegration verifies global error tracking convenience API.
func TestErrorObservability_GlobalIntegration(t *testing.T) {
	cfg := internalconfig.DefaultConfig()

	rt := runtime.NewRuntime(cfg)

	// The runtime automatically sets global integration
	globalIntegration := errors.GetGlobalIntegration()
	if globalIntegration == nil {
		t.Fatal("global integration not set by runtime")
	}

	// Verify it's the same instance as runtime's integration
	runtimeIntegration := rt.GetErrorIntegration()
	if globalIntegration != runtimeIntegration {
		t.Error("global integration doesn't match runtime integration")
	}

	// Use global convenience function
	testErr := errors.NewInvalidConfig("test error")
	errors.Track(context.Background(), testErr)

	// Verify error was tracked
	stats, ok := globalIntegration.GetErrorStats("invalid_config")
	if !ok {
		t.Fatal("error not tracked via global Track()")
	}
	if stats.Count != 1 {
		t.Errorf("expected error count 1, got %d", stats.Count)
	}
}

// TestErrorObservability_StatisticsAccuracy verifies accurate error statistics.
func TestErrorObservability_StatisticsAccuracy(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	log := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, log)

	rt := runtime.NewRuntime(cfg)

	module := &MockFailingModule{
		name:      "test-module",
		errorFunc: func() error { return errors.NewInvalidConfig("test error") },
	}
	rt.RegisterModule(module)

	// Execute runtime multiple times
	beforeTime := time.Now()
	rt.Run(ctx)
	afterTime := time.Now()

	// Get error statistics
	errorIntegration := rt.GetErrorIntegration()
	stats, ok := errorIntegration.GetErrorStats("invalid_config")
	if !ok {
		t.Fatal("error stats not found")
	}

	// Verify statistics
	if stats.ErrorType != "invalid_config" {
		t.Errorf("expected error type invalid_config, got %s", stats.ErrorType)
	}
	if stats.Count != 1 {
		t.Errorf("expected count 1, got %d", stats.Count)
	}
	if stats.FirstSeen.Before(beforeTime) || stats.FirstSeen.After(afterTime) {
		t.Error("FirstSeen timestamp is incorrect")
	}
	if stats.LastSeen.Before(beforeTime) || stats.LastSeen.After(afterTime) {
		t.Error("LastSeen timestamp is incorrect")
	}
	// Error message now includes module context from executor wrapping
	expectedMsg := "module 'test-module' process: ERR_INVALID_CONFIG: test error"
	if stats.LastMessage != expectedMsg {
		t.Errorf("expected last message: %s, got: %s", expectedMsg, stats.LastMessage)
	}
}

// ================================================================================
// Mock Modules for Testing
// ================================================================================

// MockFailingModule is a test module that always fails with a specific error.
type MockFailingModule struct {
	name      string
	errorFunc func() error
}

func (m *MockFailingModule) Name() string {
	return m.name
}

func (m *MockFailingModule) DependsOn() []string {
	return []string{}
}

func (m *MockFailingModule) Priority() int {
	return 2 // Normal priority
}

func (m *MockFailingModule) Init(ctx *core.Context) error {
	return nil
}

func (m *MockFailingModule) Process(ctx *core.Context) error {
	return m.errorFunc()
}

func (m *MockFailingModule) Shutdown(ctx *core.Context) error {
	return nil
}
