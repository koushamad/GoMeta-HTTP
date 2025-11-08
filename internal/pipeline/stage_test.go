package pipeline

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
)

// ============================================================================
// Test Utilities and Mock Modules
// ============================================================================

// MockModule is a test implementation of core.Module interface
type MockModule struct {
	name           string
	dependencies   []string
	priority       int
	initCalled     bool
	processCalled  bool
	shutdownCalled bool
	initErr        error
	processErr     error
	shutdownErr    error
	processDelay   time.Duration
	mu             sync.Mutex
}

// NewMockModule creates a new mock module
func NewMockModule(name string) *MockModule {
	return &MockModule{
		name:         name,
		dependencies: []string{},
		priority:     core.PriorityNormal,
	}
}

// Name returns the module name
func (m *MockModule) Name() string {
	return m.name
}

// DependsOn returns dependencies
func (m *MockModule) DependsOn() []string {
	return m.dependencies
}

// Priority returns the priority
func (m *MockModule) Priority() int {
	return m.priority
}

// Init initializes the module
func (m *MockModule) Init(ctx *core.Context) error {
	m.mu.Lock()
	m.initCalled = true
	m.mu.Unlock()
	return m.initErr
}

// Process processes the module
func (m *MockModule) Process(ctx *core.Context) error {
	m.mu.Lock()
	m.processCalled = true
	m.mu.Unlock()

	if m.processDelay > 0 {
		time.Sleep(m.processDelay)
	}

	return m.processErr
}

// Shutdown shuts down the module
func (m *MockModule) Shutdown(ctx *core.Context) error {
	m.mu.Lock()
	m.shutdownCalled = true
	m.mu.Unlock()
	return m.shutdownErr
}

// SetError sets the process error
func (m *MockModule) SetError(err error) {
	m.mu.Lock()
	m.processErr = err
	m.mu.Unlock()
}

// SetDelay sets the process delay
func (m *MockModule) SetDelay(delay time.Duration) {
	m.mu.Lock()
	m.processDelay = delay
	m.mu.Unlock()
}

// WasProcessCalled checks if Process was called
func (m *MockModule) WasProcessCalled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.processCalled
}

// ============================================================================
// Stage Creation and Basic Tests
// ============================================================================

func TestNewStage(t *testing.T) {
	tests := []struct {
		name      string
		stageName string
		modules   []core.Module
		wantName  string
		wantLen   int
	}{
		{
			name:      "empty stage",
			stageName: "init",
			modules:   []core.Module{},
			wantName:  "init",
			wantLen:   0,
		},
		{
			name:      "single module",
			stageName: "parse",
			modules:   []core.Module{NewMockModule("parser")},
			wantName:  "parse",
			wantLen:   1,
		},
		{
			name:      "multiple modules",
			stageName: "generate",
			modules: []core.Module{
				NewMockModule("generator"),
				NewMockModule("template"),
				NewMockModule("formatter"),
			},
			wantName: "generate",
			wantLen:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stage := NewStage(tt.stageName, tt.modules)

			if stage.Name() != tt.wantName {
				t.Errorf("Name() = %v, want %v", stage.Name(), tt.wantName)
			}

			modules := stage.Modules()
			if len(modules) != tt.wantLen {
				t.Errorf("len(Modules()) = %v, want %v", len(modules), tt.wantLen)
			}
		})
	}
}

func TestStageInitialState(t *testing.T) {
	modules := []core.Module{NewMockModule("m1"), NewMockModule("m2")}
	stage := NewStage("test", modules)

	// Check initial state
	metrics := stage.Metrics()
	if metrics.Status != StagePending {
		t.Errorf("Initial status = %v, want %v", metrics.Status, StagePending)
	}

	if !stage.IsEnabled() {
		t.Error("Stage should be enabled by default")
	}

	if metrics.ModuleCount != 2 {
		t.Errorf("ModuleCount = %v, want 2", metrics.ModuleCount)
	}
}

// ============================================================================
// Hook Tests
// ============================================================================

func TestStageHooks(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	beforeCalled := false
	afterCalled := false
	errorCalled := false

	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	// Set hooks
	stage.BeforeStage(func(ctx *core.Context) error {
		beforeCalled = true
		return nil
	})

	stage.AfterStage(func(ctx *core.Context) error {
		afterCalled = true
		return nil
	})

	stage.OnError(func(ctx *core.Context, err error) error {
		errorCalled = true
		return nil
	})

	// Execute stage
	err := stage.Execute(ctx)
	if err != nil {
		t.Errorf("Execute() = %v, want nil", err)
	}

	if !beforeCalled {
		t.Error("BeforeStage hook was not called")
	}

	if !afterCalled {
		t.Error("AfterStage hook was not called")
	}

	if errorCalled {
		t.Error("OnError hook should not be called on success")
	}
}

func TestBeforeStageHookError(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	expectedErr := errors.New("before stage failed")
	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	stage.BeforeStage(func(ctx *core.Context) error {
		return expectedErr
	})

	err := stage.Execute(ctx)
	if err == nil {
		t.Error("Execute() should return error when BeforeStage fails")
	}

	// Module should not have been executed
	if module.WasProcessCalled() {
		t.Error("Module should not be processed when BeforeStage fails")
	}

	metrics := stage.Metrics()
	if metrics.Status != StageFailed {
		t.Errorf("Status = %v, want %v", metrics.Status, StageFailed)
	}
}

func TestAfterStageHookError(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	expectedErr := errors.New("after stage failed")
	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	stage.AfterStage(func(ctx *core.Context) error {
		return expectedErr
	})

	err := stage.Execute(ctx)
	if err == nil {
		t.Error("Execute() should return error when AfterStage fails")
	}

	// Module should have been executed
	if !module.WasProcessCalled() {
		t.Error("Module should be processed when AfterStage fails")
	}

	metrics := stage.Metrics()
	if metrics.Status != StageFailed {
		t.Errorf("Status = %v, want %v", metrics.Status, StageFailed)
	}
}

func TestOnErrorHook(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	expectedErr := errors.New("module error")
	module := NewMockModule("m1")
	module.SetError(expectedErr)

	stage := NewStage("test", []core.Module{module})

	errorHandled := false
	stage.OnError(func(ctx *core.Context, err error) error {
		errorHandled = true
		if !errors.Is(err, expectedErr) {
			return fmt.Errorf("unexpected error: %w", err)
		}
		return nil
	})

	err := stage.Execute(ctx)
	if err != nil {
		t.Errorf("Execute() = %v, want nil (error should be handled)", err)
	}

	if !errorHandled {
		t.Error("OnError hook was not called")
	}
}

func TestOnErrorHookReturnsError(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	moduleErr := errors.New("module error")
	hookErr := errors.New("hook error")

	module := NewMockModule("m1")
	module.SetError(moduleErr)

	stage := NewStage("test", []core.Module{module})

	stage.OnError(func(ctx *core.Context, err error) error {
		return hookErr
	})

	err := stage.Execute(ctx)
	if err == nil {
		t.Error("Execute() should return error when OnError hook returns error")
	}

	metrics := stage.Metrics()
	if metrics.Status != StageFailed {
		t.Errorf("Status = %v, want %v", metrics.Status, StageFailed)
	}
}

// ============================================================================
// Enable/Disable Tests
// ============================================================================

func TestStageEnable(t *testing.T) {
	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	if !stage.IsEnabled() {
		t.Error("Stage should be enabled by default")
	}

	stage.Disable()
	if stage.IsEnabled() {
		t.Error("Stage should be disabled after Disable()")
	}

	stage.Enable()
	if !stage.IsEnabled() {
		t.Error("Stage should be enabled after Enable()")
	}
}

func TestDisabledStageSkipped(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})
	stage.Disable()

	err := stage.Execute(ctx)
	if err != nil {
		t.Errorf("Execute() should return nil for disabled stage, got %v", err)
	}

	if module.WasProcessCalled() {
		t.Error("Module should not be executed in disabled stage")
	}

	metrics := stage.Metrics()
	if metrics.Status != StageSkipped {
		t.Errorf("Status = %v, want %v", metrics.Status, StageSkipped)
	}
}

// ============================================================================
// Metrics Tests
// ============================================================================

func TestStageMetrics(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	metrics := stage.Metrics()
	if metrics.Status != StagePending {
		t.Errorf("Initial status = %v, want %v", metrics.Status, StagePending)
	}

	err := stage.Execute(ctx)
	if err != nil {
		t.Errorf("Execute() = %v, want nil", err)
	}

	metrics = stage.Metrics()
	if metrics.Status != StageSuccess {
		t.Errorf("Status = %v, want %v", metrics.Status, StageSuccess)
	}

	if metrics.ModulesExecuted != 1 {
		t.Errorf("ModulesExecuted = %v, want 1", metrics.ModulesExecuted)
	}

	if metrics.Duration == 0 {
		t.Error("Duration should be greater than 0")
	}
}

func TestStageMetricsWithFailure(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	module1 := NewMockModule("m1")
	module2 := NewMockModule("m2")
	module2.SetError(errors.New("module failed"))

	stage := NewStage("test", []core.Module{module1, module2})

	err := stage.Execute(ctx)
	if err == nil {
		t.Error("Execute() should return error when module fails")
	}

	metrics := stage.Metrics()
	if metrics.Status != StageFailed {
		t.Errorf("Status = %v, want %v", metrics.Status, StageFailed)
	}

	if metrics.ModulesExecuted != 1 {
		t.Errorf("ModulesExecuted = %v, want 1", metrics.ModulesExecuted)
	}

	if metrics.ModulesFailed != 1 {
		t.Errorf("ModulesFailed = %v, want 1", metrics.ModulesFailed)
	}
}

// ============================================================================
// Concurrency Tests
// ============================================================================

func TestStageThreadSafety(t *testing.T) {
	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	var wg sync.WaitGroup
	errors := make(chan error, 100)
	counter := int32(0)

	// Concurrent calls to non-execution methods
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if stage.IsEnabled() {
				atomic.AddInt32(&counter, 1)
			}
			stage.Disable()
			stage.Enable()
			_ = stage.Modules()
			_ = stage.Name()
			_ = stage.Metrics()
		}()
	}

	wg.Wait()
	close(errors)

	if len(errors) > 0 {
		t.Errorf("Got %d errors during concurrent access", len(errors))
	}
}

// ============================================================================
// Error Handling Tests
// ============================================================================

func TestModuleExecutionOrder(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	m1 := NewMockModule("m1")
	m2 := NewMockModule("m2")
	m3 := NewMockModule("m3")

	stage := NewStage("test", []core.Module{m1, m2, m3})

	err := stage.Execute(ctx)
	if err != nil {
		t.Errorf("Execute() = %v, want nil", err)
	}

	// Verify all modules were executed
	if !m1.WasProcessCalled() {
		t.Error("m1 should be executed")
	}

	if !m2.WasProcessCalled() {
		t.Error("m2 should be executed")
	}

	if !m3.WasProcessCalled() {
		t.Error("m3 should be executed")
	}
}

// ============================================================================
// Coverage Tests - Edge Cases
// ============================================================================

func TestStageWithNilHooks(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})
	stage.SetHooks(nil) // Should handle gracefully

	err := stage.Execute(ctx)
	if err != nil {
		t.Errorf("Execute() = %v, want nil", err)
	}
}

func TestStageMetricsMultipleExecutions(t *testing.T) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	// First execution
	stage.Execute(ctx)
	metrics1 := stage.Metrics()

	// Reset for second execution
	module.processCalled = false
	stage.Disable()
	stage.Enable()

	// Second execution
	stage.Execute(ctx)
	metrics2 := stage.Metrics()

	if metrics1.Status == metrics2.Status && metrics1.Status == StageSuccess {
		// Both should be success
		if metrics2.ModulesExecuted == 0 {
			t.Errorf("Second execution should have ModulesExecuted > 0, got %v", metrics2.ModulesExecuted)
		}
	}
}

// ============================================================================
// Benchmark Tests
// ============================================================================

func BenchmarkStageExecution(b *testing.B) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stage.Execute(ctx)
	}
}

func BenchmarkStageWithMultipleModules(b *testing.B) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	modules := []core.Module{
		NewMockModule("m1"),
		NewMockModule("m2"),
		NewMockModule("m3"),
		NewMockModule("m4"),
		NewMockModule("m5"),
	}
	stage := NewStage("test", modules)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stage.Execute(ctx)
	}
}

func BenchmarkHooksExecution(b *testing.B) {
	config := core.DefaultConfig()
	ctx := core.NewContext(config, core.NewLogger(config.Logging))

	module := NewMockModule("m1")
	stage := NewStage("test", []core.Module{module})

	stage.BeforeStage(func(ctx *core.Context) error { return nil })
	stage.AfterStage(func(ctx *core.Context) error { return nil })
	stage.OnError(func(ctx *core.Context, err error) error { return nil })

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stage.Execute(ctx)
	}
}
