package runtime

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	internalconfig "github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/events"
	"github.com/kousha/gometa/internal/observability"
)

// Mock module for testing
type mockModule struct {
	name           string
	initErr        error
	processErr     error
	shutdownErr    error
	initPanic      bool
	processPanic   bool
	shutdownPanic  bool
	initCalled     bool
	processCalled  bool
	shutdownCalled bool
}

func newMockModule(name string) *mockModule {
	return &mockModule{
		name: name,
	}
}

func (m *mockModule) Name() string {
	return m.name
}

func (m *mockModule) DependsOn() []string {
	return []string{}
}

func (m *mockModule) Priority() int {
	return core.PriorityNormal
}

func (m *mockModule) Init(ctx *core.Context) error {
	m.initCalled = true
	if m.initPanic {
		panic("init panic")
	}
	return m.initErr
}

func (m *mockModule) Process(ctx *core.Context) error {
	m.processCalled = true
	if m.processPanic {
		panic("process panic")
	}
	return m.processErr
}

func (m *mockModule) Shutdown(ctx *core.Context) error {
	m.shutdownCalled = true
	if m.shutdownPanic {
		panic("shutdown panic")
	}
	return m.shutdownErr
}

// Helper to create test context
func createTestContext() *core.Context {
	cfg := &internalconfig.Config{
		Logging: internalconfig.LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}
	logger := core.NewLogger(cfg.Logging)
	return core.NewContext(cfg, logger)
}

// TestNewExecutor verifies executor creation
func TestNewExecutor(t *testing.T) {
	executor := NewExecutor()
	if executor == nil {
		t.Fatal("NewExecutor returned nil")
	}
}

// TestExecuteModule_Success verifies successful module execution
func TestExecuteModule_Success(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")

	metrics, err := executor.ExecuteModule(module, ctx)

	// Verify no error
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify all lifecycle methods were called
	if !module.initCalled {
		t.Error("Init() was not called")
	}
	if !module.processCalled {
		t.Error("Process() was not called")
	}
	if !module.shutdownCalled {
		t.Error("Shutdown() was not called")
	}

	// Verify metrics
	if metrics.ModuleName != "test-module" {
		t.Errorf("Expected module name 'test-module', got '%s'", metrics.ModuleName)
	}
	if !metrics.Success {
		t.Error("Expected success=true")
	}
	if metrics.Error != nil {
		t.Errorf("Expected no error in metrics, got: %v", metrics.Error)
	}
	if metrics.TotalDuration <= 0 {
		t.Error("Expected positive total duration")
	}
	if metrics.InitDuration < 0 {
		t.Error("Expected non-negative init duration")
	}
	if metrics.ProcessDuration < 0 {
		t.Error("Expected non-negative process duration")
	}
	if metrics.ShutdownDuration < 0 {
		t.Error("Expected non-negative shutdown duration")
	}
}

// TestExecuteModule_InitError verifies Init error handling
func TestExecuteModule_InitError(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.initErr = errors.New("init failed")

	metrics, err := executor.ExecuteModule(module, ctx)

	// Verify error returned
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if !strings.Contains(err.Error(), "init failed") {
		t.Errorf("Expected error message to contain 'init failed', got: %v", err)
	}

	// Verify Init was called
	if !module.initCalled {
		t.Error("Init() was not called")
	}

	// Verify Process was NOT called (Init failed)
	if module.processCalled {
		t.Error("Process() should not be called when Init fails")
	}

	// Verify Shutdown was NOT called (Init failed before Process)
	if module.shutdownCalled {
		t.Error("Shutdown() should not be called when Init fails")
	}

	// Verify metrics
	if metrics.Success {
		t.Error("Expected success=false")
	}
	if metrics.Error == nil {
		t.Error("Expected error in metrics")
	}
}

// TestExecuteModule_ProcessError verifies Process error handling
func TestExecuteModule_ProcessError(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.processErr = errors.New("process failed")

	metrics, err := executor.ExecuteModule(module, ctx)

	// Verify error returned
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if !strings.Contains(err.Error(), "process failed") {
		t.Errorf("Expected error message to contain 'process failed', got: %v", err)
	}

	// Verify all lifecycle methods were called
	if !module.initCalled {
		t.Error("Init() was not called")
	}
	if !module.processCalled {
		t.Error("Process() was not called")
	}
	// Shutdown SHOULD be called even when Process fails
	if !module.shutdownCalled {
		t.Error("Shutdown() should be called even when Process fails")
	}

	// Verify metrics
	if metrics.Success {
		t.Error("Expected success=false")
	}
	if metrics.Error == nil {
		t.Error("Expected error in metrics")
	}
}

// TestExecuteModule_ShutdownError verifies Shutdown error handling
func TestExecuteModule_ShutdownError(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.shutdownErr = errors.New("shutdown failed")

	metrics, err := executor.ExecuteModule(module, ctx)

	// Verify error returned
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if !strings.Contains(err.Error(), "shutdown failed") {
		t.Errorf("Expected error message to contain 'shutdown failed', got: %v", err)
	}

	// Verify all lifecycle methods were called
	if !module.initCalled {
		t.Error("Init() was not called")
	}
	if !module.processCalled {
		t.Error("Process() was not called")
	}
	if !module.shutdownCalled {
		t.Error("Shutdown() was not called")
	}

	// Verify metrics
	if metrics.Success {
		t.Error("Expected success=false")
	}
	if metrics.Error == nil {
		t.Error("Expected error in metrics")
	}
}

// TestExecuteModule_ProcessAndShutdownError verifies both Process and Shutdown failing
func TestExecuteModule_ProcessAndShutdownError(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.processErr = errors.New("process failed")
	module.shutdownErr = errors.New("shutdown failed")

	metrics, err := executor.ExecuteModule(module, ctx)

	// Verify error returned (should be process error, shutdown error is logged)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if !strings.Contains(err.Error(), "process failed") {
		t.Errorf("Expected error message to contain 'process failed', got: %v", err)
	}

	// Verify all lifecycle methods were called
	if !module.initCalled {
		t.Error("Init() was not called")
	}
	if !module.processCalled {
		t.Error("Process() was not called")
	}
	if !module.shutdownCalled {
		t.Error("Shutdown() was not called")
	}

	// Verify metrics
	if metrics.Success {
		t.Error("Expected success=false")
	}
	if metrics.Error == nil {
		t.Error("Expected error in metrics")
	}
}

// TestExecuteModule_InitPanic verifies panic recovery in Init
func TestExecuteModule_InitPanic(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.initPanic = true

	metrics, err := executor.ExecuteModule(module, ctx)

	// Verify error returned (panic converted to error)
	if err == nil {
		t.Fatal("Expected error from panic, got nil")
	}
	if !strings.Contains(err.Error(), "panic") {
		t.Errorf("Expected error message to contain 'panic', got: %v", err)
	}

	// Verify Init was called (it panicked)
	if !module.initCalled {
		t.Error("Init() was not called")
	}

	// Verify Process was NOT called (Init panicked)
	if module.processCalled {
		t.Error("Process() should not be called when Init panics")
	}

	// Verify metrics
	if metrics.Success {
		t.Error("Expected success=false")
	}
	if metrics.Error == nil {
		t.Error("Expected error in metrics")
	}
}

// TestExecuteModule_ProcessPanic verifies panic recovery in Process
func TestExecuteModule_ProcessPanic(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.processPanic = true

	metrics, err := executor.ExecuteModule(module, ctx)

	// Verify error returned (panic converted to error)
	if err == nil {
		t.Fatal("Expected error from panic, got nil")
	}
	if !strings.Contains(err.Error(), "panic") {
		t.Errorf("Expected error message to contain 'panic', got: %v", err)
	}

	// Verify Init and Process were called
	if !module.initCalled {
		t.Error("Init() was not called")
	}
	if !module.processCalled {
		t.Error("Process() was not called")
	}

	// Verify Shutdown was still called (even after panic)
	if !module.shutdownCalled {
		t.Error("Shutdown() should be called even when Process panics")
	}

	// Verify metrics
	if metrics.Success {
		t.Error("Expected success=false")
	}
	if metrics.Error == nil {
		t.Error("Expected error in metrics")
	}
}

// TestExecuteModule_ShutdownPanic verifies panic recovery in Shutdown
func TestExecuteModule_ShutdownPanic(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.shutdownPanic = true

	metrics, err := executor.ExecuteModule(module, ctx)

	// Verify error returned (panic converted to error)
	if err == nil {
		t.Fatal("Expected error from panic, got nil")
	}
	if !strings.Contains(err.Error(), "panic") {
		t.Errorf("Expected error message to contain 'panic', got: %v", err)
	}

	// Verify all lifecycle methods were called
	if !module.initCalled {
		t.Error("Init() was not called")
	}
	if !module.processCalled {
		t.Error("Process() was not called")
	}
	if !module.shutdownCalled {
		t.Error("Shutdown() was not called")
	}

	// Verify metrics
	if metrics.Success {
		t.Error("Expected success=false")
	}
	if metrics.Error == nil {
		t.Error("Expected error in metrics")
	}
}

// TestExecuteModule_EventPublishing verifies execution events are published
func TestExecuteModule_EventPublishing(t *testing.T) {
	// Test success event
	t.Run("success_event", func(t *testing.T) {
		ctx := createTestContext()
		executor := NewExecutor()
		module := newMockModule("test-module")
		done := make(chan bool, 1)

		ctx.EventBus.Subscribe("module.success", func(event events.Event) {
			eventData, ok := event.Data.(map[string]interface{})
			if !ok {
				t.Error("Event data is not map[string]interface{}")
				return
			}
			if eventData["module"] != "test-module" {
				t.Errorf("Expected module 'test-module', got %v", eventData["module"])
			}
			if eventData["status"] != "success" {
				t.Errorf("Expected status 'success', got %v", eventData["status"])
			}
			done <- true
		})

		_, err := executor.ExecuteModule(module, ctx)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		// Wait for event with timeout
		select {
		case <-done:
			// Success
		case <-time.After(100 * time.Millisecond):
			t.Error("Success event was not received within timeout")
		}
	})

	// Test failure event
	t.Run("process_failed_event", func(t *testing.T) {
		ctx := createTestContext()
		executor := NewExecutor()
		module := newMockModule("test-module")
		module.processErr = errors.New("process failed")
		done := make(chan bool, 1)

		ctx.EventBus.Subscribe("module.process_failed", func(event events.Event) {
			eventData, ok := event.Data.(map[string]interface{})
			if !ok {
				t.Error("Event data is not map[string]interface{}")
				return
			}
			if eventData["module"] != "test-module" {
				t.Errorf("Expected module 'test-module', got %v", eventData["module"])
			}
			if eventData["status"] != "process_failed" {
				t.Errorf("Expected status 'process_failed', got %v", eventData["status"])
			}
			done <- true
		})

		_, err := executor.ExecuteModule(module, ctx)
		if err == nil {
			t.Fatal("Expected error, got nil")
		}

		// Wait for event with timeout
		select {
		case <-done:
			// Success
		case <-time.After(100 * time.Millisecond):
			t.Error("Process failed event was not received within timeout")
		}
	})

	// Test panic event
	t.Run("panic_event", func(t *testing.T) {
		ctx := createTestContext()
		executor := NewExecutor()
		module := newMockModule("test-module")
		module.processPanic = true
		panicDone := make(chan bool, 1)
		failedDone := make(chan bool, 1)

		ctx.EventBus.Subscribe("module.panic", func(event events.Event) {
			eventData, ok := event.Data.(map[string]interface{})
			if !ok {
				t.Error("Event data is not map[string]interface{}")
				return
			}
			if eventData["module"] != "test-module" {
				t.Errorf("Expected module 'test-module', got %v", eventData["module"])
			}
			if eventData["phase"] != "Process" {
				t.Errorf("Expected phase 'Process', got %v", eventData["phase"])
			}
			panicDone <- true
		})

		ctx.EventBus.Subscribe("module.process_failed", func(event events.Event) {
			failedDone <- true
		})

		_, err := executor.ExecuteModule(module, ctx)
		if err == nil {
			t.Fatal("Expected error from panic, got nil")
		}

		// Wait for both events with timeout
		panicReceived := false
		failedReceived := false

		for i := 0; i < 2; i++ {
			select {
			case <-panicDone:
				panicReceived = true
			case <-failedDone:
				failedReceived = true
			case <-time.After(100 * time.Millisecond):
				// Timeout
			}
		}

		if !panicReceived {
			t.Error("Panic event was not received")
		}
		if !failedReceived {
			t.Error("Failed event was not received")
		}
	})
}

// TestExecuteModule_Metrics verifies metrics are tracked correctly
func TestExecuteModule_Metrics(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()

	// Create a module that takes some time
	module := newMockModule("test-module")

	metrics, err := executor.ExecuteModule(module, ctx)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify metrics structure
	if metrics.ModuleName != "test-module" {
		t.Errorf("Expected module name 'test-module', got '%s'", metrics.ModuleName)
	}

	// Verify timing metrics are reasonable
	if metrics.TotalDuration <= 0 {
		t.Error("Expected positive total duration")
	}

	// Total should be sum of individual phases (approximately)
	sum := metrics.InitDuration + metrics.ProcessDuration + metrics.ShutdownDuration
	// Allow for small timing variance
	if metrics.TotalDuration < sum || metrics.TotalDuration > sum+10*time.Millisecond {
		t.Errorf("Total duration (%v) should be approximately sum of phases (%v)",
			metrics.TotalDuration, sum)
	}

	// Verify success flag
	if !metrics.Success {
		t.Error("Expected success=true")
	}

	// Verify no error
	if metrics.Error != nil {
		t.Errorf("Expected no error, got: %v", metrics.Error)
	}
}

// TestExecuteModule_ConcurrentExecution verifies executor is thread-safe
func TestExecuteModule_ConcurrentExecution(t *testing.T) {
	executor := NewExecutor()
	concurrency := 10

	// Create done channel
	done := make(chan bool, concurrency)
	errors := make(chan error, concurrency)

	// Execute multiple modules concurrently
	for i := 0; i < concurrency; i++ {
		go func(id int) {
			ctx := createTestContext()
			module := newMockModule(fmt.Sprintf("module-%d", id))

			_, err := executor.ExecuteModule(module, ctx)
			if err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Wait for all executions to complete
	for i := 0; i < concurrency; i++ {
		<-done
	}

	// Check for errors
	close(errors)
	for err := range errors {
		t.Errorf("Concurrent execution error: %v", err)
	}
}

// TestSafeExecute_PanicRecovery verifies panic recovery in safeExecute
func TestSafeExecute_PanicRecovery(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()

	// Test panic recovery
	err := executor.safeExecute("test-module", "Test", func() error {
		panic("test panic")
	}, ctx)

	if err == nil {
		t.Fatal("Expected error from panic, got nil")
	}

	if !strings.Contains(err.Error(), "panic") {
		t.Errorf("Expected error message to contain 'panic', got: %v", err)
	}
}

// TestSafeExecute_NormalExecution verifies safeExecute with no panic
func TestSafeExecute_NormalExecution(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()

	// Test normal execution (no panic, no error)
	err := executor.safeExecute("test-module", "Test", func() error {
		return nil
	}, ctx)

	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	// Test normal execution with error
	testErr := errors.New("test error")
	err = executor.safeExecute("test-module", "Test", func() error {
		return testErr
	}, ctx)

	if err != testErr {
		t.Errorf("Expected error %v, got: %v", testErr, err)
	}
}

// TestExecuteModule_MetricsRecordedOnSuccess verifies metrics are recorded on successful execution
func TestExecuteModule_MetricsRecordedOnSuccess(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")

	// Execute module
	_, err := executor.ExecuteModule(module, ctx)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify metrics were recorded
	collector := executor.GetMetricsCollector()
	if collector == nil {
		t.Fatal("Expected metrics collector, got nil")
	}

	// Verify counters
	totalExecs := collector.GetCounter("module.executions.total")
	if totalExecs != 1 {
		t.Errorf("Expected total executions 1, got %d", totalExecs)
	}

	successCount := collector.GetCounter("module.executions.success")
	if successCount != 1 {
		t.Errorf("Expected success count 1, got %d", successCount)
	}

	failureCount := collector.GetCounter("module.executions.failure")
	if failureCount != 0 {
		t.Errorf("Expected failure count 0, got %d", failureCount)
	}

	// Verify histograms were recorded (should have count > 0)
	metrics := collector.GetAllMetrics()
	foundInitDuration := false
	foundProcessDuration := false
	foundShutdownDuration := false
	foundTotalDuration := false

	for _, m := range metrics {
		if m.Name == "module.duration.init_count" {
			foundInitDuration = true
			if m.Value != 1 {
				t.Errorf("Expected init duration count 1, got %f", m.Value)
			}
		}
		if m.Name == "module.duration.process_count" {
			foundProcessDuration = true
			if m.Value != 1 {
				t.Errorf("Expected process duration count 1, got %f", m.Value)
			}
		}
		if m.Name == "module.duration.shutdown_count" {
			foundShutdownDuration = true
			if m.Value != 1 {
				t.Errorf("Expected shutdown duration count 1, got %f", m.Value)
			}
		}
		if m.Name == "module.duration.total_count" {
			foundTotalDuration = true
			if m.Value != 1 {
				t.Errorf("Expected total duration count 1, got %f", m.Value)
			}
		}
	}

	if !foundInitDuration {
		t.Error("Init duration histogram not found")
	}
	if !foundProcessDuration {
		t.Error("Process duration histogram not found")
	}
	if !foundShutdownDuration {
		t.Error("Shutdown duration histogram not found")
	}
	if !foundTotalDuration {
		t.Error("Total duration histogram not found")
	}
}

// TestExecuteModule_MetricsRecordedOnInitFailure verifies metrics are recorded on init failure
func TestExecuteModule_MetricsRecordedOnInitFailure(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.initErr = errors.New("init failed")

	// Execute module
	_, err := executor.ExecuteModule(module, ctx)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	// Verify metrics were recorded
	collector := executor.GetMetricsCollector()
	totalExecs := collector.GetCounter("module.executions.total")
	if totalExecs != 1 {
		t.Errorf("Expected total executions 1, got %d", totalExecs)
	}

	successCount := collector.GetCounter("module.executions.success")
	if successCount != 0 {
		t.Errorf("Expected success count 0, got %d", successCount)
	}

	failureCount := collector.GetCounter("module.executions.failure")
	if failureCount != 1 {
		t.Errorf("Expected failure count 1, got %d", failureCount)
	}

	// Verify init duration was recorded (process and shutdown should be 0 or very small)
	metrics := collector.GetAllMetrics()
	foundInitDuration := false
	for _, m := range metrics {
		if m.Name == "module.duration.init_count" {
			foundInitDuration = true
			if m.Value != 1 {
				t.Errorf("Expected init duration count 1, got %f", m.Value)
			}
		}
	}

	if !foundInitDuration {
		t.Error("Init duration histogram not found")
	}
}

// TestExecuteModule_MetricsRecordedOnProcessFailure verifies metrics are recorded on process failure
func TestExecuteModule_MetricsRecordedOnProcessFailure(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")
	module.processErr = errors.New("process failed")

	// Execute module
	_, err := executor.ExecuteModule(module, ctx)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	// Verify metrics were recorded
	collector := executor.GetMetricsCollector()
	totalExecs := collector.GetCounter("module.executions.total")
	if totalExecs != 1 {
		t.Errorf("Expected total executions 1, got %d", totalExecs)
	}

	failureCount := collector.GetCounter("module.executions.failure")
	if failureCount != 1 {
		t.Errorf("Expected failure count 1, got %d", failureCount)
	}
}

// TestExecuteModule_MetricsMultipleExecutions verifies metrics accumulate across multiple executions
func TestExecuteModule_MetricsMultipleExecutions(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()

	// Execute 3 successful modules
	for i := 0; i < 3; i++ {
		module := newMockModule(fmt.Sprintf("module-%d", i))
		_, err := executor.ExecuteModule(module, ctx)
		if err != nil {
			t.Fatalf("Execution %d failed: %v", i, err)
		}
	}

	// Execute 2 failing modules
	for i := 0; i < 2; i++ {
		module := newMockModule(fmt.Sprintf("failing-module-%d", i))
		module.processErr = errors.New("process failed")
		_, _ = executor.ExecuteModule(module, ctx)
	}

	// Verify metrics
	collector := executor.GetMetricsCollector()
	totalExecs := collector.GetCounter("module.executions.total")
	if totalExecs != 5 {
		t.Errorf("Expected total executions 5, got %d", totalExecs)
	}

	successCount := collector.GetCounter("module.executions.success")
	if successCount != 3 {
		t.Errorf("Expected success count 3, got %d", successCount)
	}

	failureCount := collector.GetCounter("module.executions.failure")
	if failureCount != 2 {
		t.Errorf("Expected failure count 2, got %d", failureCount)
	}

	// Verify histogram counts (should be 5 total)
	metrics := collector.GetAllMetrics()
	for _, m := range metrics {
		if m.Name == "module.duration.total_count" {
			if m.Value != 5 {
				t.Errorf("Expected total duration count 5, got %f", m.Value)
			}
		}
	}
}

// TestExecuteModule_MetricsDisabled verifies no metrics are recorded when disabled
func TestExecuteModule_MetricsDisabled(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	executor.SetMetricsCollector(nil) // Disable metrics

	module := newMockModule("test-module")
	_, err := executor.ExecuteModule(module, ctx)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify metrics collector is nil
	collector := executor.GetMetricsCollector()
	if collector != nil {
		t.Error("Expected metrics collector to be nil when disabled")
	}
}

// TestExecuteModule_MetricsLabels verifies labels are set correctly
func TestExecuteModule_MetricsLabels(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	moduleName := "test-module"
	module := newMockModule(moduleName)

	_, err := executor.ExecuteModule(module, ctx)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify labels were set
	collector := executor.GetMetricsCollector()
	metrics := collector.GetAllMetrics()

	foundLabeledMetric := false
	for _, m := range metrics {
		if m.Labels != nil && m.Labels["module"] == moduleName {
			foundLabeledMetric = true
			break
		}
	}

	if !foundLabeledMetric {
		t.Error("Expected to find metric with module label, found none")
	}
}

// TestSetMetricsCollector verifies custom metrics collector can be set
func TestSetMetricsCollector(t *testing.T) {
	executor := NewExecutor()

	// Create custom collector
	customCollector := newMockMetricsCollector()
	executor.SetMetricsCollector(customCollector.collector)

	// Verify it was set
	if executor.GetMetricsCollector() != customCollector.collector {
		t.Error("Expected custom collector to be set")
	}

	// Verify metrics are enabled
	if !executor.enableMetrics {
		t.Error("Expected metrics to be enabled")
	}

	// Disable metrics by setting nil
	executor.SetMetricsCollector(nil)
	if executor.GetMetricsCollector() != nil {
		t.Error("Expected collector to be nil")
	}

	if executor.enableMetrics {
		t.Error("Expected metrics to be disabled")
	}
}

// TestExecuteModule_MetricsDurationAccuracy verifies duration metrics are reasonably accurate
func TestExecuteModule_MetricsDurationAccuracy(t *testing.T) {
	ctx := createTestContext()
	executor := NewExecutor()
	module := newMockModule("test-module")

	// Execute module
	startTime := time.Now()
	metrics, err := executor.ExecuteModule(module, ctx)
	actualDuration := time.Since(startTime)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify recorded duration is close to actual duration
	// Allow for some variance (e.g., 10ms overhead for metrics recording)
	if metrics.TotalDuration > actualDuration+10*time.Millisecond {
		t.Errorf("Recorded duration %v exceeds actual duration %v by more than 10ms",
			metrics.TotalDuration, actualDuration)
	}

	// Verify histogram recorded a reasonable value (in milliseconds)
	collector := executor.GetMetricsCollector()
	histMetrics := collector.GetAllMetrics()
	foundTotalDuration := false

	for _, m := range histMetrics {
		if m.Name == "module.duration.total_sum" {
			foundTotalDuration = true
			// Value should be in milliseconds and non-negative (can be 0 for very fast executions)
			if m.Value < 0 {
				t.Errorf("Expected non-negative duration, got %f ms", m.Value)
			}
			// Only check upper bound if actual duration is measurable
			if actualDuration.Milliseconds() > 0 && m.Value > float64(actualDuration.Milliseconds())+10 {
				t.Errorf("Recorded duration %f ms exceeds actual duration %d ms by more than 10ms",
					m.Value, actualDuration.Milliseconds())
			}
		}
	}

	if !foundTotalDuration {
		t.Error("Total duration sum not found in metrics")
	}
}

// Mock metrics collector for testing
type mockMetricsCollector struct {
	collector *observability.MetricsCollector
}

func newMockMetricsCollector() *mockMetricsCollector {
	return &mockMetricsCollector{
		collector: observability.NewMetricsCollector(),
	}
}
