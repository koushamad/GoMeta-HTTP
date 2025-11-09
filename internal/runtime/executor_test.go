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
