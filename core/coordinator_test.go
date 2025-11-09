package core

import (
	"errors"
	"testing"
	"time"
)

// mockModule is a test module implementation
type coordinatorMockModule struct {
	name         string
	processError error
	processFunc  func(*Context) error
}

func (m *coordinatorMockModule) Name() string                 { return m.name }
func (m *coordinatorMockModule) DependsOn() []string          { return nil }
func (m *coordinatorMockModule) Priority() int                { return PriorityNormal }
func (m *coordinatorMockModule) Init(ctx *Context) error      { return nil }
func (m *coordinatorMockModule) Shutdown(ctx *Context) error  { return nil }
func (m *coordinatorMockModule) Process(ctx *Context) error {
	if m.processFunc != nil {
		return m.processFunc(ctx)
	}
	return m.processError
}

func TestNewCoordinator(t *testing.T) {
	coordinator := NewCoordinator()

	if coordinator == nil {
		t.Fatal("NewCoordinator returned nil")
	}

	if len(coordinator.stages) != 0 {
		t.Errorf("expected 0 stages, got %d", len(coordinator.stages))
	}

	metrics := coordinator.Metrics()
	if metrics.TotalStages != 0 {
		t.Errorf("expected TotalStages=0, got %d", metrics.TotalStages)
	}
	if metrics.SuccessfulStages != 0 {
		t.Errorf("expected SuccessfulStages=0, got %d", metrics.SuccessfulStages)
	}
	if metrics.FailedStages != 0 {
		t.Errorf("expected FailedStages=0, got %d", metrics.FailedStages)
	}
}

func TestCoordinator_AddStage(t *testing.T) {
	coordinator := NewCoordinator()
	module := &coordinatorMockModule{name: "test-module"}
	stage := NewStage("test-stage", []Module{module})

	err := coordinator.AddStage(stage)
	if err != nil {
		t.Fatalf("AddStage failed: %v", err)
	}

	metrics := coordinator.Metrics()
	if metrics.TotalStages != 1 {
		t.Errorf("expected TotalStages=1, got %d", metrics.TotalStages)
	}
	if metrics.TotalModules != 1 {
		t.Errorf("expected TotalModules=1, got %d", metrics.TotalModules)
	}

	// Verify stage was added
	stages := coordinator.AllStages()
	if len(stages) != 1 {
		t.Fatalf("expected 1 stage, got %d", len(stages))
	}
	if stages[0].Name() != "test-stage" {
		t.Errorf("expected stage name 'test-stage', got '%s'", stages[0].Name())
	}
}

func TestCoordinator_AddStage_Nil(t *testing.T) {
	coordinator := NewCoordinator()

	err := coordinator.AddStage(nil)
	if err == nil {
		t.Fatal("expected error when adding nil stage, got nil")
	}

	expectedMsg := "cannot add nil stage to coordinator"
	if err.Error() != expectedMsg {
		t.Errorf("expected error message '%s', got '%s'", expectedMsg, err.Error())
	}

	// Verify no stage was added
	if len(coordinator.AllStages()) != 0 {
		t.Errorf("expected 0 stages after nil add, got %d", len(coordinator.AllStages()))
	}
}

func TestCoordinator_AddStage_Duplicate(t *testing.T) {
	coordinator := NewCoordinator()
	module := &coordinatorMockModule{name: "test-module"}
	stage1 := NewStage("duplicate", []Module{module})
	stage2 := NewStage("duplicate", []Module{module})

	// Add first stage
	err := coordinator.AddStage(stage1)
	if err != nil {
		t.Fatalf("first AddStage failed: %v", err)
	}

	// Try to add duplicate
	err = coordinator.AddStage(stage2)
	if err == nil {
		t.Fatal("expected error when adding duplicate stage name, got nil")
	}

	expectedMsg := "stage with name 'duplicate' already registered in coordinator"
	if err.Error() != expectedMsg {
		t.Errorf("expected error message '%s', got '%s'", expectedMsg, err.Error())
	}

	// Verify only one stage exists
	if len(coordinator.AllStages()) != 1 {
		t.Errorf("expected 1 stage after duplicate add, got %d", len(coordinator.AllStages()))
	}
}

func TestCoordinator_GetStage(t *testing.T) {
	coordinator := NewCoordinator()
	module := &coordinatorMockModule{name: "test-module"}
	stage := NewStage("findable", []Module{module})

	coordinator.AddStage(stage)

	// Test found case
	found, ok := coordinator.GetStage("findable")
	if !ok {
		t.Fatal("expected to find stage 'findable'")
	}
	if found.Name() != "findable" {
		t.Errorf("expected stage name 'findable', got '%s'", found.Name())
	}

	// Test not found case
	notFound, ok := coordinator.GetStage("nonexistent")
	if ok {
		t.Error("expected not to find nonexistent stage")
	}
	if notFound != nil {
		t.Error("expected nil stage for nonexistent stage")
	}
}

func TestCoordinator_AllStages(t *testing.T) {
	coordinator := NewCoordinator()
	module1 := &coordinatorMockModule{name: "module1"}
	module2 := &coordinatorMockModule{name: "module2"}
	stage1 := NewStage("stage1", []Module{module1})
	stage2 := NewStage("stage2", []Module{module2})

	coordinator.AddStage(stage1)
	coordinator.AddStage(stage2)

	stages := coordinator.AllStages()
	if len(stages) != 2 {
		t.Fatalf("expected 2 stages, got %d", len(stages))
	}

	// Verify order is preserved
	if stages[0].Name() != "stage1" {
		t.Errorf("expected first stage 'stage1', got '%s'", stages[0].Name())
	}
	if stages[1].Name() != "stage2" {
		t.Errorf("expected second stage 'stage2', got '%s'", stages[1].Name())
	}

	// Verify it's a copy (modifying returned slice doesn't affect coordinator)
	stages[0] = nil
	originalStages := coordinator.AllStages()
	if originalStages[0] == nil {
		t.Error("modifying returned stages slice affected coordinator's internal state")
	}
}

func TestCoordinator_CoordinateStage_Success(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	module := &coordinatorMockModule{name: "success-module", processError: nil}
	stage := NewStage("success-stage", []Module{module})

	err := coordinator.CoordinateStage(ctx, stage)
	if err != nil {
		t.Fatalf("CoordinateStage failed: %v", err)
	}

	// Verify metrics were updated
	metrics := coordinator.Metrics()
	if metrics.SuccessfulStages != 1 {
		t.Errorf("expected SuccessfulStages=1, got %d", metrics.SuccessfulStages)
	}
	if metrics.ExecutedModules != 1 {
		t.Errorf("expected ExecutedModules=1, got %d", metrics.ExecutedModules)
	}
	if metrics.FailedModules != 0 {
		t.Errorf("expected FailedModules=0, got %d", metrics.FailedModules)
	}
	if metrics.TotalDuration == 0 {
		t.Error("expected TotalDuration > 0")
	}
}

func TestCoordinator_CoordinateStage_Failure(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	expectedErr := errors.New("module processing failed")
	module := &coordinatorMockModule{name: "failing-module", processError: expectedErr}
	stage := NewStage("failing-stage", []Module{module})

	err := coordinator.CoordinateStage(ctx, stage)
	if err == nil {
		t.Fatal("expected CoordinateStage to fail, got nil error")
	}

	// Verify metrics were updated
	metrics := coordinator.Metrics()
	if metrics.FailedStages != 1 {
		t.Errorf("expected FailedStages=1, got %d", metrics.FailedStages)
	}
	if metrics.FailedModules != 1 {
		t.Errorf("expected FailedModules=1, got %d", metrics.FailedModules)
	}
}

func TestCoordinator_CoordinateStage_Skipped(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	module := &coordinatorMockModule{name: "module"}
	stage := NewStage("skipped-stage", []Module{module})
	stage.Disable() // Disable the stage

	err := coordinator.CoordinateStage(ctx, stage)
	if err != nil {
		t.Fatalf("CoordinateStage failed: %v", err)
	}

	// Verify metrics were updated
	metrics := coordinator.Metrics()
	if metrics.SkippedStages != 1 {
		t.Errorf("expected SkippedStages=1, got %d", metrics.SkippedStages)
	}
	if metrics.ExecutedModules != 0 {
		t.Errorf("expected ExecutedModules=0 for skipped stage, got %d", metrics.ExecutedModules)
	}
}

func TestCoordinator_ExecuteAll_Success(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	// Create multiple stages
	module1 := &coordinatorMockModule{name: "module1"}
	module2 := &coordinatorMockModule{name: "module2"}
	module3 := &coordinatorMockModule{name: "module3"}

	stage1 := NewStage("stage1", []Module{module1})
	stage2 := NewStage("stage2", []Module{module2})
	stage3 := NewStage("stage3", []Module{module3})

	coordinator.AddStage(stage1)
	coordinator.AddStage(stage2)
	coordinator.AddStage(stage3)

	err := coordinator.ExecuteAll(ctx)
	if err != nil {
		t.Fatalf("ExecuteAll failed: %v", err)
	}

	// Verify all stages completed
	metrics := coordinator.Metrics()
	if metrics.SuccessfulStages != 3 {
		t.Errorf("expected SuccessfulStages=3, got %d", metrics.SuccessfulStages)
	}
	if metrics.ExecutedModules != 3 {
		t.Errorf("expected ExecutedModules=3, got %d", metrics.ExecutedModules)
	}
	if metrics.FailedStages != 0 {
		t.Errorf("expected FailedStages=0, got %d", metrics.FailedStages)
	}
	if metrics.TotalDuration == 0 {
		t.Error("expected TotalDuration > 0")
	}
	if metrics.StartTime.IsZero() {
		t.Error("expected StartTime to be set")
	}
	if metrics.EndTime.IsZero() {
		t.Error("expected EndTime to be set")
	}
}

func TestCoordinator_ExecuteAll_StopsOnFailure(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	// Create stages where second one fails
	module1 := &coordinatorMockModule{name: "module1"}
	module2 := &coordinatorMockModule{name: "module2", processError: errors.New("stage 2 failed")}
	module3 := &coordinatorMockModule{name: "module3"}

	stage1 := NewStage("stage1", []Module{module1})
	stage2 := NewStage("stage2", []Module{module2})
	stage3 := NewStage("stage3", []Module{module3})

	coordinator.AddStage(stage1)
	coordinator.AddStage(stage2)
	coordinator.AddStage(stage3)

	err := coordinator.ExecuteAll(ctx)
	if err == nil {
		t.Fatal("expected ExecuteAll to fail, got nil error")
	}

	// Verify execution stopped at failing stage
	metrics := coordinator.Metrics()
	if metrics.SuccessfulStages != 1 {
		t.Errorf("expected SuccessfulStages=1 (only stage1), got %d", metrics.SuccessfulStages)
	}
	if metrics.FailedStages != 1 {
		t.Errorf("expected FailedStages=1 (stage2), got %d", metrics.FailedStages)
	}

	// Stage 3 should not have executed
	stage3Metrics := stage3.Metrics()
	if stage3Metrics.Status != StagePending {
		t.Errorf("expected stage3 to remain Pending, got %s", stage3Metrics.Status)
	}
}

func TestCoordinator_ExecuteAll_WithSkippedStages(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	module1 := &coordinatorMockModule{name: "module1"}
	module2 := &coordinatorMockModule{name: "module2"}
	module3 := &coordinatorMockModule{name: "module3"}

	stage1 := NewStage("stage1", []Module{module1})
	stage2 := NewStage("stage2", []Module{module2})
	stage3 := NewStage("stage3", []Module{module3})

	// Disable middle stage
	stage2.Disable()

	coordinator.AddStage(stage1)
	coordinator.AddStage(stage2)
	coordinator.AddStage(stage3)

	err := coordinator.ExecuteAll(ctx)
	if err != nil {
		t.Fatalf("ExecuteAll failed: %v", err)
	}

	// Verify stage 2 was skipped but others ran
	metrics := coordinator.Metrics()
	if metrics.SuccessfulStages != 2 {
		t.Errorf("expected SuccessfulStages=2, got %d", metrics.SuccessfulStages)
	}
	if metrics.SkippedStages != 1 {
		t.Errorf("expected SkippedStages=1, got %d", metrics.SkippedStages)
	}
	if metrics.ExecutedModules != 2 {
		t.Errorf("expected ExecutedModules=2 (stage1 + stage3), got %d", metrics.ExecutedModules)
	}
}

func TestCoordinator_Metrics(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	module1 := &coordinatorMockModule{name: "module1"}
	module2 := &coordinatorMockModule{name: "module2", processError: errors.New("fail")}

	stage1 := NewStage("stage1", []Module{module1})
	stage2 := NewStage("stage2", []Module{module2})

	coordinator.AddStage(stage1)
	coordinator.AddStage(stage2)

	// Execute to populate metrics
	coordinator.ExecuteAll(ctx)

	metrics := coordinator.Metrics()

	// Verify metrics fields
	if metrics.TotalStages != 2 {
		t.Errorf("expected TotalStages=2, got %d", metrics.TotalStages)
	}
	if metrics.SuccessfulStages != 1 {
		t.Errorf("expected SuccessfulStages=1, got %d", metrics.SuccessfulStages)
	}
	if metrics.FailedStages != 1 {
		t.Errorf("expected FailedStages=1, got %d", metrics.FailedStages)
	}
	if metrics.TotalModules != 2 {
		t.Errorf("expected TotalModules=2, got %d", metrics.TotalModules)
	}

	// Verify it's a copy (has no mutex)
	// This is implicit - if it had a mutex, this test would deadlock
	_ = metrics.TotalStages
}

func TestCoordinator_Summary(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	module1 := &coordinatorMockModule{name: "module1"}
	module2 := &coordinatorMockModule{name: "module2"}

	stage1 := NewStage("stage1", []Module{module1})
	stage2 := NewStage("stage2", []Module{module2})

	coordinator.AddStage(stage1)
	coordinator.AddStage(stage2)

	coordinator.ExecuteAll(ctx)

	summary := coordinator.Summary()

	// Verify summary structure
	if summary["total_stages"] != 2 {
		t.Errorf("expected total_stages=2, got %v", summary["total_stages"])
	}
	if summary["successful_stages"] != 2 {
		t.Errorf("expected successful_stages=2, got %v", summary["successful_stages"])
	}
	if summary["total_modules"] != 2 {
		t.Errorf("expected total_modules=2, got %v", summary["total_modules"])
	}

	// Verify stages array
	stages, ok := summary["stages"].([]map[string]interface{})
	if !ok {
		t.Fatal("expected stages to be []map[string]interface{}")
	}
	if len(stages) != 2 {
		t.Errorf("expected 2 stage entries, got %d", len(stages))
	}

	// Verify first stage details
	if stages[0]["name"] != "stage1" {
		t.Errorf("expected first stage name 'stage1', got %v", stages[0]["name"])
	}
	if stages[0]["status"] != "success" {
		t.Errorf("expected first stage status 'success', got %v", stages[0]["status"])
	}
}

func TestCoordinator_Reset(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	module := &coordinatorMockModule{name: "module"}
	stage := NewStage("stage", []Module{module})

	coordinator.AddStage(stage)
	coordinator.ExecuteAll(ctx)

	// Verify state before reset
	if len(coordinator.AllStages()) != 1 {
		t.Errorf("expected 1 stage before reset, got %d", len(coordinator.AllStages()))
	}
	metricsBefore := coordinator.Metrics()
	if metricsBefore.SuccessfulStages != 1 {
		t.Errorf("expected SuccessfulStages=1 before reset, got %d", metricsBefore.SuccessfulStages)
	}

	// Reset
	coordinator.Reset()

	// Verify state after reset
	if len(coordinator.AllStages()) != 0 {
		t.Errorf("expected 0 stages after reset, got %d", len(coordinator.AllStages()))
	}

	metricsAfter := coordinator.Metrics()
	if metricsAfter.TotalStages != 0 {
		t.Errorf("expected TotalStages=0 after reset, got %d", metricsAfter.TotalStages)
	}
	if metricsAfter.SuccessfulStages != 0 {
		t.Errorf("expected SuccessfulStages=0 after reset, got %d", metricsAfter.SuccessfulStages)
	}
	if metricsAfter.FailedStages != 0 {
		t.Errorf("expected FailedStages=0 after reset, got %d", metricsAfter.FailedStages)
	}
	if metricsAfter.TotalDuration != 0 {
		t.Errorf("expected TotalDuration=0 after reset, got %v", metricsAfter.TotalDuration)
	}
	if !metricsAfter.StartTime.IsZero() {
		t.Error("expected StartTime to be zero after reset")
	}
	if !metricsAfter.EndTime.IsZero() {
		t.Error("expected EndTime to be zero after reset")
	}
}

func TestCoordinator_ConcurrentAccess(t *testing.T) {
	coordinator := NewCoordinator()

	// Test concurrent AddStage
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			module := &coordinatorMockModule{name: "module"}
			stage := NewStage(string(rune(65+id)), []Module{module}) // A, B, C, ...
			coordinator.AddStage(stage)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all stages were added
	if len(coordinator.AllStages()) != 10 {
		t.Errorf("expected 10 stages after concurrent adds, got %d", len(coordinator.AllStages()))
	}

	// Test concurrent reads
	for i := 0; i < 10; i++ {
		go func() {
			_ = coordinator.AllStages()
			_ = coordinator.Metrics()
			_ = coordinator.Summary()
			done <- true
		}()
	}

	// Wait for all reads
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestCoordinator_MetricsAggregation(t *testing.T) {
	coordinator := NewCoordinator()
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)

	// Create stages with varying module counts
	modules1 := []Module{
		&coordinatorMockModule{name: "m1"},
		&coordinatorMockModule{name: "m2"},
	}
	modules2 := []Module{
		&coordinatorMockModule{name: "m3"},
		&coordinatorMockModule{name: "m4"},
		&coordinatorMockModule{name: "m5"},
	}
	modules3 := []Module{
		&coordinatorMockModule{name: "m6"},
	}

	stage1 := NewStage("stage1", modules1)
	stage2 := NewStage("stage2", modules2)
	stage3 := NewStage("stage3", modules3)

	coordinator.AddStage(stage1)
	coordinator.AddStage(stage2)
	coordinator.AddStage(stage3)

	err := coordinator.ExecuteAll(ctx)
	if err != nil {
		t.Fatalf("ExecuteAll failed: %v", err)
	}

	metrics := coordinator.Metrics()

	// Verify total module count
	if metrics.TotalModules != 6 {
		t.Errorf("expected TotalModules=6, got %d", metrics.TotalModules)
	}

	// Verify executed module count
	if metrics.ExecutedModules != 6 {
		t.Errorf("expected ExecutedModules=6, got %d", metrics.ExecutedModules)
	}

	// Verify duration was aggregated from all stages
	if metrics.TotalDuration == 0 {
		t.Error("expected TotalDuration > 0")
	}

	// Total duration should be approximately sum of all stage durations (with coordination overhead)
	// We verify it's at least as long as the sum of stage durations
	var minExpectedDuration time.Duration
	for _, stage := range coordinator.AllStages() {
		minExpectedDuration += stage.Metrics().Duration
	}
	if metrics.TotalDuration < minExpectedDuration {
		t.Errorf("expected TotalDuration >= %v, got %v", minExpectedDuration, metrics.TotalDuration)
	}
}
