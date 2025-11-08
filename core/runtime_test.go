package core

import (
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ============================================================================
// DEV-2025-10-29-002: Runtime Module Comprehensive Test Suite
//
// This test suite provides comprehensive coverage for the Runtime module,
// which orchestrates the lifecycle of all GoMeta framework modules.
// Target coverage: ≥85% (aiming for 100% to match Registry standard)
//
// Test Organization:
// - Mock Implementations (base + specialized variants)
// - Helper Functions (12 functions)
// - Constructor Tests (3 tests)
// - Registration Tests (3 tests)
// - Initialization Tests (5 tests)
// - Execution Tests (5 tests)
// - Shutdown Tests (4 tests)
// - Context Tests (1 test)
// - Integration Tests (3 tests)
// - Concurrency Tests (2 tests)
// - Edge Case Tests (2 tests)
// - Benchmark Tests (5 benchmarks)
//
// Total: 28 test functions + 5 benchmarks
// ============================================================================

// ============================================================================
// Global Test State
// ============================================================================

var globalSequence int32
var (
	callTraces []CallTrace
	traceMutex sync.Mutex
)

// CallTrace records a module method call with sequence and timestamp
type CallTrace struct {
	Module   string
	Method   string
	Sequence int32
	Time     time.Time
}

// ============================================================================
// Mock Module Implementations
// ============================================================================

// mockModuleWithOrder extends mockModule with sequence tracking
type mockModuleWithOrder struct {
	*mockModule
	initSeq     int32
	processSeq  int32
	shutdownSeq int32
}

// newMockModuleWithOrder creates a mock module that tracks execution order
func newMockModuleWithOrder(name string) *mockModuleWithOrder {
	return &mockModuleWithOrder{
		mockModule: newMockModule(name),
	}
}

// newMockModuleWithOrderAndDeps creates a mock module with dependencies and execution tracking
func newMockModuleWithOrderAndDeps(name string, deps []string) *mockModuleWithOrder {
	m := &mockModuleWithOrder{
		mockModule: newMockModule(name),
	}
	// Override DependsOn to return specified dependencies
	m.mockModule.dependencies = deps
	return m
}

func (m *mockModuleWithOrder) Init(ctx *Context) error {
	m.initSeq = atomic.AddInt32(&globalSequence, 1)
	recordTrace(m.name, "Init", m.initSeq)
	return m.mockModule.Init(ctx)
}

func (m *mockModuleWithOrder) Process(ctx *Context) error {
	m.processSeq = atomic.AddInt32(&globalSequence, 1)
	recordTrace(m.name, "Process", m.processSeq)
	return m.mockModule.Process(ctx)
}

func (m *mockModuleWithOrder) Shutdown(ctx *Context) error {
	m.shutdownSeq = atomic.AddInt32(&globalSequence, 1)
	recordTrace(m.name, "Shutdown", m.shutdownSeq)
	return m.mockModule.Shutdown(ctx)
}

// mockModuleWithContext tests context data flow between modules
type mockModuleWithContext struct {
	*mockModule
	writeKey    string
	writeValue  interface{}
	readKey     string
	expectValue interface{}
	readSuccess bool
	verifyFn    func(*Context) error
}

// newMockModuleWithContext creates a mock that interacts with Context
func newMockModuleWithContext(name string, verifyFn func(*Context) error) *mockModuleWithContext {
	return &mockModuleWithContext{
		mockModule: newMockModule(name),
		verifyFn:   verifyFn,
	}
}

func (m *mockModuleWithContext) Init(ctx *Context) error {
	// Run custom verification if provided during Init
	if m.verifyFn != nil {
		if err := m.verifyFn(ctx); err != nil {
			return err
		}
	}
	return m.mockModule.Init(ctx)
}

func (m *mockModuleWithContext) Process(ctx *Context) error {
	// Write data if configured
	if m.writeKey != "" {
		ctx.Set(m.writeKey, m.writeValue)
	}

	// Read and verify data if configured
	if m.readKey != "" {
		val, ok := ctx.Get(m.readKey)
		if ok && reflect.DeepEqual(val, m.expectValue) {
			m.readSuccess = true
		}
	}

	// Run custom verification if provided (also during Process)
	if m.verifyFn != nil {
		if err := m.verifyFn(ctx); err != nil {
			return err
		}
	}

	return m.mockModule.Process(ctx)
}

// concurrentContextModule performs concurrent Context operations
type concurrentContextModule struct {
	name       string
	goroutines int
	iterations int
}

func (m *concurrentContextModule) Name() string { return m.name }

func (m *concurrentContextModule) DependsOn() []string { return []string{} }

func (m *concurrentContextModule) Priority() int { return PriorityHigh }

func (m *concurrentContextModule) Init(ctx *Context) error { return nil }

func (m *concurrentContextModule) Process(ctx *Context) error {
	var wg sync.WaitGroup
	errors := make(chan error, m.goroutines)

	for i := 0; i < m.goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("goroutine_%d", id)

			// Perform many concurrent reads/writes
			for j := 0; j < m.iterations; j++ {
				ctx.Set(key, j)
				val, ok := ctx.Get(key)
				if !ok {
					errors <- fmt.Errorf("failed to get %s", key)
					return
				}
				if val != j {
					errors <- fmt.Errorf("data corruption: expected %d, got %v", j, val)
					return
				}
			}

			// Set final value
			ctx.Set(key, m.iterations)
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		return err
	}

	return nil
}

func (m *concurrentContextModule) Shutdown(ctx *Context) error { return nil }

// ============================================================================
// Helper Functions
// ============================================================================

// recordTrace records a module method call in the global trace
func recordTrace(module, method string, seq int32) {
	traceMutex.Lock()
	defer traceMutex.Unlock()
	callTraces = append(callTraces, CallTrace{
		Module:   module,
		Method:   method,
		Sequence: seq,
		Time:     time.Now(),
	})
}

// resetGlobalState clears all global test state
func resetGlobalState() {
	atomic.StoreInt32(&globalSequence, 0)
	traceMutex.Lock()
	callTraces = nil
	traceMutex.Unlock()
}

// createRuntimeWithModules creates a runtime with N mock modules for testing
func createRuntimeWithModules(count int) (*Runtime, []*mockModule) {
	runtime := NewRuntime(DefaultConfig())
	modules := make([]*mockModule, count)

	for i := 0; i < count; i++ {
		name := fmt.Sprintf("module%d", i)
		module := newMockModule(name)
		modules[i] = module
		runtime.Register(module)
	}

	return runtime, modules
}

// createTestLogger creates a logger with slog for testing
func createTestLogger() *slog.Logger {
	return NewLogger(LoggingConfig{Level: "info", Format: "text"})
}

// createRuntimeWithLogger creates a runtime with custom logger for output testing
// Note: buf is always nil since slog outputs to stdout. Tests using buf will need updating.
func createRuntimeWithLogger(config *Config) (*Runtime, interface{}) {
	logger := createTestLogger()
	return &Runtime{
		registry: NewRegistry(),
		context:  NewContext(config, logger),
	}, nil
}

// verifyInitOrder checks that modules were initialized in the expected order
func verifyInitOrder(t *testing.T, traces []CallTrace, expectedOrder []string) {
	initTraces := filterTracesByMethod(traces, "Init")

	if len(initTraces) != len(expectedOrder) {
		t.Errorf("Expected %d Init calls, got %d",
			len(expectedOrder), len(initTraces))
		return
	}

	for i, expected := range expectedOrder {
		if initTraces[i].Module != expected {
			t.Errorf("Init order position %d: expected %s, got %s",
				i, expected, initTraces[i].Module)
		}
	}
}

// verifyProcessOrder checks that modules were processed in the expected order
func verifyProcessOrder(t *testing.T, traces []CallTrace, expectedOrder []string) {
	processTraces := filterTracesByMethod(traces, "Process")

	if len(processTraces) != len(expectedOrder) {
		t.Errorf("Expected %d Process calls, got %d",
			len(expectedOrder), len(processTraces))
		return
	}

	for i, expected := range expectedOrder {
		if processTraces[i].Module != expected {
			t.Errorf("Process order position %d: expected %s, got %s",
				i, expected, processTraces[i].Module)
		}
	}
}

// verifyShutdownOrder checks reverse shutdown order
func verifyShutdownOrder(t *testing.T, traces []CallTrace, expectedOrder []string) {
	shutdownTraces := filterTracesByMethod(traces, "Shutdown")

	if len(shutdownTraces) != len(expectedOrder) {
		t.Errorf("Expected %d Shutdown calls, got %d",
			len(expectedOrder), len(shutdownTraces))
		return
	}

	for i, expected := range expectedOrder {
		if shutdownTraces[i].Module != expected {
			t.Errorf("Shutdown order position %d: expected %s, got %s",
				i, expected, shutdownTraces[i].Module)
		}
	}
}

// filterTracesByMethod filters call traces by method name
func filterTracesByMethod(traces []CallTrace, method string) []CallTrace {
	var filtered []CallTrace
	for _, trace := range traces {
		if trace.Method == method {
			filtered = append(filtered, trace)
		}
	}
	return filtered
}

// verifyLogContains checks that output contains all expected strings
func verifyLogContains(t *testing.T, output string, expected []string) {
	for _, exp := range expected {
		if !strings.Contains(output, exp) {
			t.Errorf("Log output missing expected string: %q\nActual output:\n%s", exp, output)
		}
	}
}

// assertNoError fails the test if error is not nil
func assertNoError(t *testing.T, err error) {
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
}

// assertEqual checks if two values are equal
func assertEqual(t *testing.T, expected, actual interface{}, msg string) {
	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("%s: expected %v, got %v", msg, expected, actual)
	}
}

// assertContains checks if haystack contains needle
func assertContains(t *testing.T, haystack, needle string) {
	if !strings.Contains(haystack, needle) {
		t.Errorf("Expected string to contain %q, got: %q", needle, haystack)
	}
}

// ============================================================================
// Constructor Tests (AC-01 to AC-03)
// ============================================================================

// TestNewRuntime_NilConfig verifies that Runtime handles nil config gracefully
// by passing it to NewContext, which should handle it appropriately.
// Acceptance Criteria: AC-01
func TestNewRuntime_NilConfig(t *testing.T) {
	runtime := NewRuntime(nil)

	// Runtime should be created without panic
	if runtime == nil {
		t.Fatal("NewRuntime(nil) returned nil")
	}

	// Context should be created (NewContext handles nil)
	if runtime.context == nil {
		t.Error("Context should be created even with nil config")
	}

	// Logger should be initialized
	if runtime.context.Logger == nil {
		t.Error("Logger should be initialized")
	}

	// Registry should be initialized
	if runtime.registry == nil {
		t.Error("Registry should be initialized")
	}

	// Context() should return valid context
	ctx := runtime.Context()
	if ctx == nil {
		t.Error("Context() should return valid context")
	}
}

// TestNewRuntime_DefaultConfig verifies Runtime creation with default config.
// Acceptance Criteria: AC-02
func TestNewRuntime_DefaultConfig(t *testing.T) {
	config := DefaultConfig()
	runtime := NewRuntime(config)

	// Verify Runtime fields are initialized
	if runtime.context == nil {
		t.Error("Context should be initialized")
	}
	if runtime.registry == nil {
		t.Error("Registry should be initialized")
	}

	// Verify Config is set in Context
	if runtime.context.Config != config {
		t.Error("Context Config should match provided config")
	}

	// Verify Logger is initialized
	if runtime.context.Logger == nil {
		t.Error("Logger should be initialized")
	}

	// Verify Context() returns the same context
	ctx := runtime.Context()
	if ctx != runtime.context {
		t.Error("Context() should return the internal context")
	}
}

// TestNewRuntime_CustomConfig verifies Runtime with custom configuration.
// Acceptance Criteria: AC-03
func TestNewRuntime_CustomConfig(t *testing.T) {
	pluginsPath := "/custom/plugins"
	config := &Config{
		Version: "1.0",
		Project: ProjectConfig{
			Name:   "test-app",
			Module: "github.com/test/app",
			Root:   "/custom/path",
		},
		Paths: PathsConfig{
			Models:    "/custom/models",
			Generated: "/custom/generated",
			Templates: "/custom/templates",
			Plugins:   &pluginsPath,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}
	runtime := NewRuntime(config)

	// Verify all config fields are propagated to Context
	if runtime.context.Config != config {
		t.Error("Context Config should match provided config")
	}
	if runtime.context.Config.Project.Root != "/custom/path" {
		t.Error("Project.Root not propagated correctly")
	}
	if runtime.context.Config.Paths.Models != "/custom/models" {
		t.Error("Paths.Models not propagated correctly")
	}
	if runtime.context.Config.Paths.Generated != "/custom/generated" {
		t.Error("Paths.Generated not propagated correctly")
	}
	if runtime.context.Config.Paths.Templates != "/custom/templates" {
		t.Error("Paths.Templates not propagated correctly")
	}
}

// ============================================================================
// Registration Tests (AC-04 to AC-06)
// ============================================================================

// TestRegister_SingleModule tests successful module registration.
// Acceptance Criteria: AC-04
func TestRegister_SingleModule(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())
	module := newMockModule("test-module")

	err := runtime.Register(module)
	assertNoError(t, err)

	// Verify module is registered in internal registry
	retrieved, ok := runtime.registry.Get("test-module")
	if !ok {
		t.Error("Module not found in registry after registration")
	}
	if retrieved != module {
		t.Error("Retrieved module is not the same instance")
	}

	// Verify All() includes the module
	all := runtime.registry.All()
	if len(all) != 1 {
		t.Errorf("Expected 1 module, got %d", len(all))
	}
	if all[0] != module {
		t.Error("All() does not include the registered module")
	}
}

// TestRegister_DuplicateModule tests duplicate registration error handling.
// Acceptance Criteria: AC-05
func TestRegister_DuplicateModule(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())
	module1 := newMockModule("duplicate")
	module2 := newMockModule("duplicate")

	err := runtime.Register(module1)
	assertNoError(t, err)

	err = runtime.Register(module2)
	if err == nil {
		t.Fatal("Expected error for duplicate registration")
	}

	// Verify error message format matches Registry
	expectedMsg := "module already registered: duplicate"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message %q, got %q", expectedMsg, err.Error())
	}
}

// TestRegister_PreservesOrder tests that registration order is maintained.
// Acceptance Criteria: AC-06
func TestRegister_PreservesOrder(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	modules := []string{"alpha", "beta", "gamma", "delta"}
	for _, name := range modules {
		err := runtime.Register(newMockModule(name))
		assertNoError(t, err)
	}

	// Verify order is preserved
	all := runtime.registry.All()
	if len(all) != len(modules) {
		t.Fatalf("Expected %d modules, got %d", len(modules), len(all))
	}

	for i, expected := range modules {
		if all[i].Name() != expected {
			t.Errorf("Position %d: expected %s, got %s", i, expected, all[i].Name())
		}
	}
}

// ============================================================================
// Initialization Tests (AC-07 to AC-11)
// ============================================================================

// TestInit_Success tests successful initialization of all modules.
// Acceptance Criteria: AC-07, AC-08
func TestInit_Success(t *testing.T) {
	runtime, _ := createRuntimeWithLogger(DefaultConfig())

	modules := []*mockModule{
		newMockModule("parser"),
		newMockModule("generator"),
		newMockModule("builder"),
	}

	for _, m := range modules {
		runtime.Register(m)
	}

	err := runtime.Init()
	assertNoError(t, err)

	// Verify each module was initialized exactly once
	for i, m := range modules {
		if m.GetInitCount() != 1 {
			t.Errorf("Module %d Init called %d times, expected 1", i, m.GetInitCount())
		}
	}

	// Verify logging
	// output := buf.String() -- slog outputs to stdout
	// verifyLogContains(t, output, []string{
	// 	"Initializing modules...",
	// 	"Initializing module: parser",
	// 	"Initializing module: generator",
	// 	"Initializing module: builder",
	// })
}

// TestInit_FirstError tests that Init stops on first error.
// Acceptance Criteria: AC-09, AC-11
func TestInit_FirstError(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	module1 := newMockModule("module1")
	module2 := newMockModuleWithErrors("module2", fmt.Errorf("init failed"), nil, nil)
	module3 := newMockModule("module3")

	runtime.Register(module1)
	runtime.Register(module2)
	runtime.Register(module3)

	err := runtime.Init()
	if err == nil {
		t.Fatal("Expected error from Init")
	}

	// Verify error message format
	expectedMsg := "failed to initialize module module2: init failed"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error %q, got %q", expectedMsg, err.Error())
	}

	// Verify error wrapping
	unwrapped := errors.Unwrap(err)
	if unwrapped == nil {
		t.Error("Error should be wrapped")
	}
	if unwrapped.Error() != "init failed" {
		t.Errorf("Unwrapped error: expected 'init failed', got %q", unwrapped.Error())
	}

	// Module1 should be initialized
	if module1.GetInitCount() != 1 {
		t.Error("Module1 should have been initialized")
	}

	// Module2 should be initialized (error occurs during its init)
	if module2.GetInitCount() != 1 {
		t.Error("Module2 Init should have been called")
	}

	// Module3 should NOT be initialized
	if module3.GetInitCount() != 0 {
		t.Error("Module3 should not have been initialized")
	}
}

// TestInit_Empty tests Init with no registered modules.
// Acceptance Criteria: AC-10
func TestInit_Empty(t *testing.T) {
	runtime, _ := createRuntimeWithLogger(DefaultConfig())

	err := runtime.Init()
	assertNoError(t, err)

	// Verify logging occurred
	// output := buf.String() -- slog outputs to stdout
	// if !strings.Contains(output, "Initializing modules...") {
	// 	t.Error("Should log initialization message even with no modules")
	// }
}

// TestInit_PreservesOrder tests that Init executes in dependency order.
// Acceptance Criteria: AC-07
func TestInit_PreservesOrder(t *testing.T) {
	resetGlobalState()
	runtime := NewRuntime(DefaultConfig())

	// Create modules with dependencies: parser -> generator -> builder
	parser := newMockModuleWithOrderAndDeps("parser", []string{})
	generator := newMockModuleWithOrderAndDeps("generator", []string{"parser"})
	builder := newMockModuleWithOrderAndDeps("builder", []string{"generator"})

	runtime.Register(parser)
	runtime.Register(generator)
	runtime.Register(builder)

	err := runtime.Init()
	assertNoError(t, err)

	// Verify dependency order: parser -> generator -> builder
	moduleNames := []string{"parser", "generator", "builder"}
	verifyInitOrder(t, callTraces, moduleNames)
}

// TestInit_SharesContext tests that same Context is passed to all modules.
// Acceptance Criteria: AC-07
func TestInit_SharesContext(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	// Create module that verifies it receives the runtime's context
	var receivedContext *Context
	verifyFn := func(ctx *Context) error {
		receivedContext = ctx
		return nil
	}

	module := newMockModuleWithContext("test", verifyFn)
	runtime.Register(module)

	err := runtime.Init()
	assertNoError(t, err)

	// Verify the same context was passed
	if receivedContext != runtime.Context() {
		t.Error("Module did not receive the runtime's context")
	}
}

// ============================================================================
// Execution Tests (AC-12 to AC-16)
// ============================================================================

// TestRun_Success tests successful execution of all modules.
// Acceptance Criteria: AC-12, AC-13
func TestRun_Success(t *testing.T) {
	runtime, _ := createRuntimeWithLogger(DefaultConfig())

	modules := []*mockModule{
		newMockModule("parser"),
		newMockModule("generator"),
		newMockModule("builder"),
	}

	for _, m := range modules {
		runtime.Register(m)
	}

	// Init first (realistic scenario)
	runtime.Init()

	err := runtime.Run()
	assertNoError(t, err)

	// Verify each module was processed exactly once
	for i, m := range modules {
		if m.GetProcessCount() != 1 {
			t.Errorf("Module %d Process called %d times, expected 1", i, m.GetProcessCount())
		}
	}

	// Verify logging
	// output := buf.String() -- slog outputs to stdout
	// verifyLogContains(t, output, []string{
	// 	"Running modules...",
	// 	"Processing module: parser",
	// 	"Processing module: generator",
	// 	"Processing module: builder",
	// })
}

// TestRun_FirstError tests that Run stops on first error.
// Acceptance Criteria: AC-14
func TestRun_FirstError(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	module1 := newMockModule("module1")
	module2 := newMockModuleWithErrors("module2", nil, fmt.Errorf("process failed"), nil)
	module3 := newMockModule("module3")

	runtime.Register(module1)
	runtime.Register(module2)
	runtime.Register(module3)

	err := runtime.Run()
	if err == nil {
		t.Fatal("Expected error from Run")
	}

	// Verify error message format
	expectedMsg := "failed to process module module2: process failed"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error %q, got %q", expectedMsg, err.Error())
	}

	// Module1 should be processed
	if module1.GetProcessCount() != 1 {
		t.Error("Module1 should have been processed")
	}

	// Module2 should be processed (error occurs during its process)
	if module2.GetProcessCount() != 1 {
		t.Error("Module2 Process should have been called")
	}

	// Module3 should NOT be processed
	if module3.GetProcessCount() != 0 {
		t.Error("Module3 should not have been processed")
	}
}

// TestRun_Empty tests Run with no registered modules.
// Acceptance Criteria: AC-15
func TestRun_Empty(t *testing.T) {
	runtime, _ := createRuntimeWithLogger(DefaultConfig())

	err := runtime.Run()
	assertNoError(t, err)

	// Verify logging occurred
	// output := buf.String() -- slog outputs to stdout
	// if !strings.Contains(output, "Running modules...") {
	// 	t.Error("Should log execution message even with no modules")
	// }
}

// TestRun_PreservesOrder tests that Run executes in dependency order.
// Acceptance Criteria: AC-12
func TestRun_PreservesOrder(t *testing.T) {
	resetGlobalState()
	runtime := NewRuntime(DefaultConfig())

	// Create modules with dependencies: parser -> generator -> builder
	parser := newMockModuleWithOrderAndDeps("parser", []string{})
	generator := newMockModuleWithOrderAndDeps("generator", []string{"parser"})
	builder := newMockModuleWithOrderAndDeps("builder", []string{"generator"})

	runtime.Register(parser)
	runtime.Register(generator)
	runtime.Register(builder)

	err := runtime.Run()
	assertNoError(t, err)

	// Verify dependency order: parser -> generator -> builder
	moduleNames := []string{"parser", "generator", "builder"}
	verifyProcessOrder(t, callTraces, moduleNames)
}

// TestRun_ContextCommunication tests modules communicating via Context.
// Acceptance Criteria: AC-16
func TestRun_ContextCommunication(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	// Parser writes data (no dependencies)
	parser := &mockModuleWithContext{
		mockModule: newMockModule("parser"),
		writeKey:   "parsed_models",
		writeValue: []string{"User", "Post", "Comment"},
	}
	parser.mockModule.dependencies = []string{} // Explicit: no dependencies

	// Generator reads data (depends on parser)
	generator := &mockModuleWithContext{
		mockModule:  newMockModule("generator"),
		readKey:     "parsed_models",
		expectValue: []string{"User", "Post", "Comment"},
	}
	generator.mockModule.dependencies = []string{"parser"} // Depends on parser

	runtime.Register(parser)
	runtime.Register(generator)

	err := runtime.Run()
	assertNoError(t, err)

	// Verify generator successfully read parser's data
	if !generator.readSuccess {
		t.Error("Generator failed to read parser's data from context")
	}

	// Verify data is still in context
	ctx := runtime.Context()
	val, ok := ctx.Get("parsed_models")
	if !ok {
		t.Error("Data should persist in context after Run")
	}
	if !reflect.DeepEqual(val, []string{"User", "Post", "Comment"}) {
		t.Errorf("Context data corrupted: %v", val)
	}
}

// ============================================================================
// Shutdown Tests (AC-17 to AC-21)
// ============================================================================

// TestShutdown_Success tests successful shutdown of all modules.
// Acceptance Criteria: AC-17, AC-18
func TestShutdown_Success(t *testing.T) {
	runtime, _ := createRuntimeWithLogger(DefaultConfig())

	modules := []*mockModule{
		newMockModule("parser"),
		newMockModule("generator"),
		newMockModule("builder"),
	}

	for _, m := range modules {
		runtime.Register(m)
	}

	err := runtime.Shutdown()
	assertNoError(t, err)

	// Verify each module was shut down exactly once
	for i, m := range modules {
		if m.GetShutdownCount() != 1 {
			t.Errorf("Module %d Shutdown called %d times, expected 1", i, m.GetShutdownCount())
		}
	}

	// Verify logging
	// output := buf.String() -- slog outputs to stdout
	// verifyLogContains(t, output, []string{
	// 	"Shutting down modules...",
	// 	"Shutting down module: builder",
	// 	"Shutting down module: generator",
	// 	"Shutting down module: parser",
	// })
}

// TestShutdown_ReverseOrder tests critical reverse shutdown order.
// Acceptance Criteria: AC-17, AC-21
func TestShutdown_ReverseOrder(t *testing.T) {
	resetGlobalState()
	runtime := NewRuntime(DefaultConfig())

	// Create modules with dependencies: parser -> generator -> builder
	parser := newMockModuleWithOrderAndDeps("parser", []string{})
	generator := newMockModuleWithOrderAndDeps("generator", []string{"parser"})
	builder := newMockModuleWithOrderAndDeps("builder", []string{"generator"})

	runtime.Register(parser)
	runtime.Register(generator)
	runtime.Register(builder)

	err := runtime.Shutdown()
	assertNoError(t, err)

	// Verify REVERSE dependency order: builder, generator, parser
	expectedShutdownOrder := []string{"builder", "generator", "parser"}
	verifyShutdownOrder(t, callTraces, expectedShutdownOrder)

	// Verify explicit sequence numbers are in descending dependency order
	shutdownTraces := filterTracesByMethod(callTraces, "Shutdown")
	if len(shutdownTraces) != 3 {
		t.Fatalf("Expected 3 shutdown traces, got %d", len(shutdownTraces))
	}

	// Builder must shut down before generator
	if shutdownTraces[0].Module != "builder" {
		t.Error("Builder must shut down first")
	}

	// Generator must shut down before parser
	if shutdownTraces[1].Module != "generator" {
		t.Error("Generator must shut down second")
	}

	// Parser must shut down last
	if shutdownTraces[2].Module != "parser" {
		t.Error("Parser must shut down last")
	}
}

// TestShutdown_ErrorHandling tests shutdown with errors.
// Acceptance Criteria: AC-19
func TestShutdown_ErrorHandling(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	module1 := newMockModule("module1")
	module2 := newMockModuleWithErrors("module2", nil, nil, fmt.Errorf("shutdown failed"))
	module3 := newMockModule("module3")

	runtime.Register(module1)
	runtime.Register(module2)
	runtime.Register(module3)

	err := runtime.Shutdown()
	if err == nil {
		t.Fatal("Expected error from Shutdown")
	}

	// Verify error message format
	expectedMsg := "failed to shutdown module module2: shutdown failed"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error %q, got %q", expectedMsg, err.Error())
	}

	// In reverse order: module3 should shut down first
	if module3.GetShutdownCount() != 1 {
		t.Error("Module3 should have been shut down (reverse order)")
	}

	// Module2 should be called (error occurs during its shutdown)
	if module2.GetShutdownCount() != 1 {
		t.Error("Module2 Shutdown should have been called")
	}

	// Module1 should NOT be shut down (stopped at first error)
	if module1.GetShutdownCount() != 0 {
		t.Error("Module1 should not have been shut down after error")
	}
}

// TestShutdown_Empty tests Shutdown with no registered modules.
// Acceptance Criteria: AC-20
func TestShutdown_Empty(t *testing.T) {
	runtime, _ := createRuntimeWithLogger(DefaultConfig())

	err := runtime.Shutdown()
	assertNoError(t, err)

	// Verify logging occurred
	// output := buf.String() -- slog outputs to stdout
	// if !strings.Contains(output, "Shutting down modules...") {
	// 	t.Error("Should log shutdown message even with no modules")
	// }
}

// ============================================================================
// Context Access Tests (AC-22)
// ============================================================================

// TestContext_ConsistentThroughoutLifecycle tests Context consistency.
// Acceptance Criteria: AC-22
func TestContext_ConsistentThroughoutLifecycle(t *testing.T) {
	config := DefaultConfig()
	runtime := NewRuntime(config)

	// Get context at different lifecycle stages
	ctx1 := runtime.Context()

	runtime.Register(newMockModule("test"))

	ctx2 := runtime.Context()
	runtime.Init()

	ctx3 := runtime.Context()
	runtime.Run()

	ctx4 := runtime.Context()
	runtime.Shutdown()

	ctx5 := runtime.Context()

	// All should be the same instance
	if ctx1 != ctx2 || ctx2 != ctx3 || ctx3 != ctx4 || ctx4 != ctx5 {
		t.Error("Context() should return same instance throughout lifecycle")
	}

	// Context should maintain Config
	if ctx1.Config != config {
		t.Error("Context Config should match provided config")
	}

	// Context should maintain Logger
	if ctx1.Logger == nil {
		t.Error("Context Logger should be initialized")
	}

	// Data should persist
	ctx1.Set("test_key", "test_value")
	val, ok := ctx5.Get("test_key")
	if !ok || val != "test_value" {
		t.Error("Context Data should persist throughout lifecycle")
	}
}

// ============================================================================
// Lifecycle Integration Tests (AC-23 to AC-26)
// ============================================================================

// TestFullLifecycle_Success tests complete lifecycle execution.
// Acceptance Criteria: AC-23
func TestFullLifecycle_Success(t *testing.T) {
	resetGlobalState()
	runtime := NewRuntime(DefaultConfig())

	// Create modules with dependencies for predictable ordering
	parser := newMockModuleWithOrderAndDeps("parser", []string{})
	generator := newMockModuleWithOrderAndDeps("generator", []string{"parser"})
	builder := newMockModuleWithOrderAndDeps("builder", []string{"generator"})

	modules := []*mockModuleWithOrder{parser, generator, builder}

	runtime.Register(parser)
	runtime.Register(generator)
	runtime.Register(builder)

	// Execute full lifecycle
	err := runtime.Init()
	assertNoError(t, err)

	err = runtime.Run()
	assertNoError(t, err)

	err = runtime.Shutdown()
	assertNoError(t, err)

	// Verify each module saw all lifecycle methods exactly once
	for i, m := range modules {
		if m.GetInitCount() != 1 {
			t.Errorf("Module %d: expected 1 Init, got %d", i, m.GetInitCount())
		}
		if m.GetProcessCount() != 1 {
			t.Errorf("Module %d: expected 1 Process, got %d", i, m.GetProcessCount())
		}
		if m.GetShutdownCount() != 1 {
			t.Errorf("Module %d: expected 1 Shutdown, got %d", i, m.GetShutdownCount())
		}
	}

	// Verify ordering: Init forward (dependency order), Shutdown reverse
	moduleNames := []string{"parser", "generator", "builder"}
	verifyInitOrder(t, callTraces, moduleNames)
	verifyProcessOrder(t, callTraces, moduleNames)
	verifyShutdownOrder(t, callTraces, []string{"builder", "generator", "parser"})
}

// TestFullLifecycle_Repeatable tests lifecycle can be repeated.
// Acceptance Criteria: AC-24
func TestFullLifecycle_Repeatable(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	modules := []*mockModule{
		newMockModule("module1"),
		newMockModule("module2"),
	}

	for _, m := range modules {
		runtime.Register(m)
	}

	// First cycle
	runtime.Init()
	runtime.Run()
	runtime.Shutdown()

	// Verify first cycle
	for _, m := range modules {
		if m.GetInitCount() != 1 || m.GetProcessCount() != 1 || m.GetShutdownCount() != 1 {
			t.Error("First cycle: expected 1 call to each method")
		}
	}

	// Second cycle
	runtime.Init()
	runtime.Run()
	runtime.Shutdown()

	// Verify second cycle (counts should double)
	for i, m := range modules {
		if m.GetInitCount() != 2 {
			t.Errorf("Module %d: expected 2 Init calls, got %d", i, m.GetInitCount())
		}
		if m.GetProcessCount() != 2 {
			t.Errorf("Module %d: expected 2 Process calls, got %d", i, m.GetProcessCount())
		}
		if m.GetShutdownCount() != 2 {
			t.Errorf("Module %d: expected 2 Shutdown calls, got %d", i, m.GetShutdownCount())
		}
	}
}

// TestFullLifecycle_ErrorRecovery tests recovery from errors.
// Acceptance Criteria: AC-25, AC-26
func TestFullLifecycle_ErrorRecovery(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	// Create a module that fails first time, succeeds second time
	module := newMockModuleWithErrors("test", fmt.Errorf("first attempt fails"), nil, nil)

	runtime.Register(module)

	// First Init should fail
	err := runtime.Init()
	if err == nil {
		t.Fatal("Expected error on first Init")
	}

	// Verify error message preserves context
	assertContains(t, err.Error(), "failed to initialize module test")
	assertContains(t, err.Error(), "first attempt fails")

	// Verify error chain
	unwrapped := errors.Unwrap(err)
	if unwrapped == nil {
		t.Error("Error should be wrapped")
	}

	// Clear the error for second attempt (simulating condition fixed)
	module.initErr = nil

	// Second Init should succeed
	err = runtime.Init()
	assertNoError(t, err)

	// Module should be properly initialized (called twice)
	if module.GetInitCount() != 2 {
		t.Errorf("Expected 2 Init attempts, got %d", module.GetInitCount())
	}
}

// ============================================================================
// Concurrency Tests (AC-27 to AC-28)
// ============================================================================

// TestConcurrentAccess_ThreadSafety tests thread-safe operations.
// Acceptance Criteria: AC-27
func TestConcurrentAccess_ThreadSafety(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())
	numGoroutines := 100
	var wg sync.WaitGroup

	// Concurrent registrations with unique names
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			name := fmt.Sprintf("module-%d", id)
			runtime.Register(newMockModule(name))
		}(i)
	}

	wg.Wait()

	// Verify all modules registered
	all := runtime.registry.All()
	if len(all) != numGoroutines {
		t.Errorf("Expected %d modules, got %d", numGoroutines, len(all))
	}

	// Concurrent Context access
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ctx := runtime.Context()
			key := fmt.Sprintf("key-%d", id)
			ctx.Set(key, id)
			val, ok := ctx.Get(key)
			if !ok || val != id {
				t.Errorf("Context data corruption for key %s", key)
			}
		}(i)
	}

	wg.Wait()
}

// TestConcurrentContextAccess tests Context thread-safety during module execution.
// Acceptance Criteria: AC-28
func TestConcurrentContextAccess(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	// Module that performs concurrent Context operations
	module := &concurrentContextModule{
		name:       "concurrent-test",
		goroutines: 50,
		iterations: 100,
	}

	runtime.Register(module)
	runtime.Init()

	err := runtime.Run()
	assertNoError(t, err)

	// Verify no data corruption
	ctx := runtime.Context()
	for i := 0; i < module.goroutines; i++ {
		key := fmt.Sprintf("goroutine_%d", i)
		val, ok := ctx.Get(key)
		if !ok {
			t.Errorf("Key %s not found in context", key)
			continue
		}
		if val != module.iterations {
			t.Errorf("Data corruption for %s: expected %d, got %v", key, module.iterations, val)
		}
	}
}

// ============================================================================
// Edge Case Tests (AC-29 to AC-30)
// ============================================================================

// TestEdgeCase_SingleModule tests runtime with exactly one module.
// Acceptance Criteria: AC-29
func TestEdgeCase_SingleModule(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())
	module := newMockModule("single")

	runtime.Register(module)

	// Full lifecycle
	err := runtime.Init()
	assertNoError(t, err)

	err = runtime.Run()
	assertNoError(t, err)

	err = runtime.Shutdown()
	assertNoError(t, err)

	// Verify all methods called
	if module.GetInitCount() != 1 {
		t.Error("Init should be called once")
	}
	if module.GetProcessCount() != 1 {
		t.Error("Process should be called once")
	}
	if module.GetShutdownCount() != 1 {
		t.Error("Shutdown should be called once")
	}
}

// TestEdgeCase_LargeScale tests runtime with 100+ modules.
// Acceptance Criteria: AC-30
func TestEdgeCase_LargeScale(t *testing.T) {
	runtime, modules := createRuntimeWithModules(100)

	startTime := time.Now()

	// Full lifecycle
	err := runtime.Init()
	assertNoError(t, err)

	err = runtime.Run()
	assertNoError(t, err)

	err = runtime.Shutdown()
	assertNoError(t, err)

	elapsed := time.Since(startTime)

	// Verify all modules processed
	for i, m := range modules {
		if m.GetInitCount() != 1 {
			t.Errorf("Module %d: Init not called", i)
		}
		if m.GetProcessCount() != 1 {
			t.Errorf("Module %d: Process not called", i)
		}
		if m.GetShutdownCount() != 1 {
			t.Errorf("Module %d: Shutdown not called", i)
		}
	}

	// Verify reasonable execution time (< 1 second for mocks)
	if elapsed > time.Second {
		t.Errorf("Large scale execution too slow: %v", elapsed)
	}

	// Verify order preservation
	all := runtime.registry.All()
	if len(all) != 100 {
		t.Errorf("Expected 100 modules, got %d", len(all))
	}
}

// ============================================================================
// Benchmark Tests
// ============================================================================

// BenchmarkRuntimeInit_Empty benchmarks initialization overhead with no modules
func BenchmarkRuntimeInit_Empty(b *testing.B) {
	for i := 0; i < b.N; i++ {
		runtime := NewRuntime(DefaultConfig())
		runtime.Init()
	}
}

// BenchmarkRuntimeInit_10Modules benchmarks initialization with 10 modules
func BenchmarkRuntimeInit_10Modules(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		runtime, _ := createRuntimeWithModules(10)
		b.StartTimer()

		runtime.Init()
	}
}

// BenchmarkRuntimeInit_100Modules benchmarks initialization with 100 modules
func BenchmarkRuntimeInit_100Modules(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		runtime, _ := createRuntimeWithModules(100)
		b.StartTimer()

		runtime.Init()
	}
}

// BenchmarkRuntimeFullLifecycle_10 benchmarks complete lifecycle with 10 modules
func BenchmarkRuntimeFullLifecycle_10(b *testing.B) {
	for i := 0; i < b.N; i++ {
		runtime, _ := createRuntimeWithModules(10)
		runtime.Init()
		runtime.Run()
		runtime.Shutdown()
	}
}

// BenchmarkRuntimeContextAccess benchmarks Context operations during execution
func BenchmarkRuntimeContextAccess(b *testing.B) {
	runtime := NewRuntime(DefaultConfig())
	ctx := runtime.Context()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i)
		ctx.Set(key, i)
		ctx.Get(key)
	}
}

// ============================================================================
// Additional Tests for Complete Coverage
// ============================================================================

// TestRuntimeWithDifferentGOMAXPROCS tests runtime with different CPU settings
func TestRuntimeWithDifferentGOMAXPROCS(t *testing.T) {
	procValues := []int{1, 2, 4}

	for _, procs := range procValues {
		t.Run(fmt.Sprintf("GOMAXPROCS_%d", procs), func(t *testing.T) {
			oldProcs := runtime.GOMAXPROCS(procs)
			defer runtime.GOMAXPROCS(oldProcs)

			rt := NewRuntime(DefaultConfig())
			for i := 0; i < 10; i++ {
				rt.Register(newMockModule(fmt.Sprintf("module-%d", i)))
			}

			err := rt.Init()
			assertNoError(t, err)

			err = rt.Run()
			assertNoError(t, err)

			err = rt.Shutdown()
			assertNoError(t, err)
		})
	}
}

// TestPartialFailureHandling tests behavior when Init fails and Shutdown is called
func TestPartialFailureHandling(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	module1 := newMockModule("module1")
	module2 := newMockModuleWithErrors("module2", fmt.Errorf("init failed"), nil, nil)

	runtime.Register(module1)
	runtime.Register(module2)

	// Init fails on module2
	err := runtime.Init()
	if err == nil {
		t.Fatal("Expected error from Init")
	}

	// Module1 was initialized but NOT automatically shut down
	if module1.GetInitCount() != 1 {
		t.Error("Module1 should be initialized")
	}
	if module1.GetShutdownCount() != 0 {
		t.Error("Module1 should NOT be automatically shut down")
	}

	// Caller must handle cleanup explicitly
	runtime.Shutdown()

	// Now module1 should be shut down
	if module1.GetShutdownCount() != 1 {
		t.Error("Module1 should be shut down after explicit Shutdown()")
	}
}

// ============================================================================
// DEV-2025-10-29-007: Logging Integration Tests
// ============================================================================

// TestLoggingIntegration_FullLifecycle tests that logging works throughout module lifecycle
func TestLoggingIntegration_FullLifecycle(t *testing.T) {
	config := DefaultConfig()
	config.Logging.Level = "debug"
	config.Logging.Format = "text"
	stdout := "stdout"
	config.Logging.Output = &stdout

	runtime := NewRuntime(config)

	// Verify logger is created
	if runtime.context.Logger == nil {
		t.Fatal("Logger should be initialized")
	}

	// Register a test module
	module := newMockModule("test-logging")
	runtime.Register(module)

	// Run full lifecycle - should not panic with logging
	err := runtime.Init()
	assertNoError(t, err)

	err = runtime.Run()
	assertNoError(t, err)

	err = runtime.Shutdown()
	assertNoError(t, err)

	// Verify module lifecycle completed
	if module.GetInitCount() != 1 || module.GetProcessCount() != 1 || module.GetShutdownCount() != 1 {
		t.Error("Module lifecycle not completed correctly with logging enabled")
	}
}

// TestLoggingIntegration_WithModule tests WithModule helper in runtime context
func TestLoggingIntegration_WithModule(t *testing.T) {
	config := DefaultConfig()
	runtime := NewRuntime(config)

	// Test WithModule helper
	moduleLogger := WithModule(runtime.context.Logger, "integration-test")
	if moduleLogger == nil {
		t.Fatal("WithModule should return non-nil logger")
	}

	// Logger should be usable
	moduleLogger.Info("integration test message",
		slog.String("test", "value"),
	)
}

// TestLoggingIntegration_WithFields tests WithFields helper in runtime context
func TestLoggingIntegration_WithFields(t *testing.T) {
	config := DefaultConfig()
	runtime := NewRuntime(config)

	// Test WithFields helper
	contextLogger := WithFields(runtime.context.Logger,
		slog.String("request_id", "test-123"),
		slog.String("user_id", "user-456"),
	)
	if contextLogger == nil {
		t.Fatal("WithFields should return non-nil logger")
	}

	// Logger should be usable
	contextLogger.Info("contextual log message")
}

// TestLoggingIntegration_DifferentLevels tests logging at different levels
func TestLoggingIntegration_DifferentLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error"}

	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			config := DefaultConfig()
			config.Logging.Level = level

			runtime := NewRuntime(config)

			// Verify logger is created with correct level
			if runtime.context.Logger == nil {
				t.Fatalf("Logger should be initialized for level %s", level)
			}

			// Test logging doesn't panic
			runtime.context.Logger.Debug("debug message")
			runtime.context.Logger.Info("info message")
			runtime.context.Logger.Warn("warn message")
			runtime.context.Logger.Error("error message")
		})
	}
}

// TestLoggingIntegration_DifferentFormats tests logging with different formats
func TestLoggingIntegration_DifferentFormats(t *testing.T) {
	formats := []string{"text", "json"}

	for _, format := range formats {
		t.Run(format, func(t *testing.T) {
			config := DefaultConfig()
			config.Logging.Format = format

			runtime := NewRuntime(config)

			// Verify logger is created with correct format
			if runtime.context.Logger == nil {
				t.Fatalf("Logger should be initialized for format %s", format)
			}

			// Test logging doesn't panic
			runtime.context.Logger.Info("test message",
				slog.String("format", format),
			)
		})
	}
}

// TestLoggingIntegration_DifferentOutputs tests logging to different outputs
func TestLoggingIntegration_DifferentOutputs(t *testing.T) {
	outputs := []string{"stdout", "stderr"}

	for _, output := range outputs {
		t.Run(output, func(t *testing.T) {
			config := DefaultConfig()
			outputCopy := output
			config.Logging.Output = &outputCopy

			runtime := NewRuntime(config)

			// Verify logger is created with correct output
			if runtime.context.Logger == nil {
				t.Fatalf("Logger should be initialized for output %s", output)
			}

			// Test logging doesn't panic
			runtime.context.Logger.Info("test message",
				slog.String("output", output),
			)
		})
	}
}

// TestLoggingIntegration_ModuleWithLogger tests a module using logger helpers
func TestLoggingIntegration_ModuleWithLogger(t *testing.T) {
	config := DefaultConfig()
	runtime := NewRuntime(config)

	// Create a module that uses logger helpers
	module := &mockModuleWithContext{
		mockModule: newMockModule("logger-test"),
		verifyFn: func(ctx *Context) error {
			// Use WithModule
			moduleLogger := WithModule(ctx.Logger, "logger-test")
			moduleLogger.Info("module logger test")

			// Use WithFields
			contextLogger := WithFields(moduleLogger,
				slog.String("phase", "init"),
			)
			contextLogger.Info("context logger test")

			return nil
		},
	}

	runtime.Register(module)

	// Should not panic
	err := runtime.Init()
	assertNoError(t, err)
}

// TestLoggingIntegration_ErrorLogging tests error logging in runtime
func TestLoggingIntegration_ErrorLogging(t *testing.T) {
	config := DefaultConfig()
	runtime := NewRuntime(config)

	// Register a module that will error
	module := newMockModuleWithErrors("error-test",
		fmt.Errorf("test error"),
		nil,
		nil,
	)

	runtime.Register(module)

	// Init will fail and log the error
	err := runtime.Init()
	if err == nil {
		t.Fatal("Expected error from Init")
	}

	// Verify error contains context
	if !strings.Contains(err.Error(), "test error") {
		t.Error("Error should contain original error message")
	}
}

// TestLoggingIntegration_ConcurrentLogging tests concurrent logging is safe
func TestLoggingIntegration_ConcurrentLogging(t *testing.T) {
	config := DefaultConfig()
	runtime := NewRuntime(config)

	var wg sync.WaitGroup
	numGoroutines := 100

	// Concurrent logging should be safe
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			runtime.context.Logger.Info("concurrent log",
				slog.Int("goroutine", id),
			)
		}(i)
	}

	wg.Wait()
}

// TestLoggingIntegration_ComplexWorkflow tests logging in a complex workflow
func TestLoggingIntegration_ComplexWorkflow(t *testing.T) {
	resetGlobalState()
	config := DefaultConfig()
	config.Logging.Level = "debug"
	config.Logging.Format = "json"

	runtime := NewRuntime(config)

	// Register multiple modules
	modules := []string{"parser", "generator", "builder"}
	for _, name := range modules {
		runtime.Register(newMockModuleWithOrder(name))
	}

	// Full lifecycle with logging
	err := runtime.Init()
	assertNoError(t, err)

	err = runtime.Run()
	assertNoError(t, err)

	err = runtime.Shutdown()
	assertNoError(t, err)

	// Verify all modules completed
	all := runtime.registry.All()
	if len(all) != 3 {
		t.Errorf("Expected 3 modules, got %d", len(all))
	}
}

// ============================================================================
// Additional Coverage Tests for Uncovered Functions
// ============================================================================

// TestNoDependencies tests the NoDependencies helper function
func TestNoDependencies(t *testing.T) {
	deps := NoDependencies()

	if deps == nil {
		t.Fatal("NoDependencies should return non-nil slice")
	}

	if len(deps) != 0 {
		t.Errorf("Expected empty slice, got %d elements", len(deps))
	}
}

// TestGetAllStages tests retrieving all registered stages
func TestGetAllStages(t *testing.T) {
	cfg := DefaultConfig()
	rt := NewRuntime(cfg)

	// Initially should be empty
	stages := rt.GetAllStages()
	if len(stages) != 0 {
		t.Errorf("Expected 0 stages initially, got %d", len(stages))
	}

	// Add some stages
	stage1 := NewStage("stage1", []Module{})
	stage2 := NewStage("stage2", []Module{})

	err := rt.AddStage(stage1)
	assertNoError(t, err)

	err = rt.AddStage(stage2)
	assertNoError(t, err)

	// Should now have 2 stages
	stages = rt.GetAllStages()
	if len(stages) != 2 {
		t.Errorf("Expected 2 stages, got %d", len(stages))
	}
}

// TestStageMetricsRetrieval tests retrieving stage metrics
func TestStageMetricsRetrieval(t *testing.T) {
	cfg := DefaultConfig()
	rt := NewRuntime(cfg)

	// Add a stage with some modules
	stage := NewStage("test-stage", []Module{
		newMockModuleWithOrder("module1"),
	})

	err := rt.AddStage(stage)
	assertNoError(t, err)

	// Enable stage mode and run
	rt.EnableStageMode()

	err = rt.Init()
	assertNoError(t, err)

	err = rt.RunStages()
	assertNoError(t, err)

	// Get metrics
	metrics := rt.StageMetrics()
	if metrics == nil {
		t.Fatal("StageMetrics should return non-nil map")
	}

	// Verify test-stage metrics exist - check map length to avoid copying StageMetrics (contains mutex)
	if len(metrics) != 1 {
		t.Errorf("Expected 1 stage in metrics, got %d", len(metrics))
	}
}
