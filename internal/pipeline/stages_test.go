package pipeline

import (
	"errors"
	"strings"
	"testing"

	"github.com/kousha/gometa/core"
)

// contains checks if a string contains a substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

func TestNewInitStage(t *testing.T) {
	module := &mockModule{name: "init-module"}
	modules := []core.Module{module}

	stage := NewInitStage(modules)

	if stage == nil {
		t.Fatal("NewInitStage returned nil")
	}

	if stage.Name() != "init" {
		t.Errorf("expected stage name 'init', got '%s'", stage.Name())
	}

	if len(stage.Modules()) != 1 {
		t.Errorf("expected 1 module, got %d", len(stage.Modules()))
	}
}

func TestNewInitStage_BeforeHook(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "module"}
	stage := NewInitStage([]core.Module{module})

	// Execute stage to trigger hooks
	err := stage.Execute(ctx)
	if err != nil {
		t.Fatalf("stage execution failed: %v", err)
	}

	// Verify BeforeStage hook set phase
	phase, ok := ctx.Get("pipeline.phase")
	if !ok {
		t.Fatal("expected pipeline.phase to be set")
	}
	if phase != "init" {
		t.Errorf("expected phase 'init', got '%v'", phase)
	}
}

func TestNewInitStage_OnError(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create module that fails
	expectedErr := errors.New("init module failed")
	module := &mockModule{name: "failing-module", processError: expectedErr}
	stage := NewInitStage([]core.Module{module})

	// Execute should fail because OnError hook returns error
	err := stage.Execute(ctx)
	if err == nil {
		t.Fatal("expected error from init stage, got nil")
	}

	// Error should be wrapped by OnError hook
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error chain to include original error")
	}
}

func TestNewValidateStage(t *testing.T) {
	module := &mockModule{name: "validate-module"}
	modules := []core.Module{module}

	stage := NewValidateStage(modules)

	if stage == nil {
		t.Fatal("NewValidateStage returned nil")
	}

	if stage.Name() != "validate" {
		t.Errorf("expected stage name 'validate', got '%s'", stage.Name())
	}

	if len(stage.Modules()) != 1 {
		t.Errorf("expected 1 module, got %d", len(stage.Modules()))
	}
}

func TestNewValidateStage_Success(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "module"}
	stage := NewValidateStage([]core.Module{module})

	err := stage.Execute(ctx)
	if err != nil {
		t.Fatalf("stage execution failed: %v", err)
	}

	// Verify phase was set
	phase, ok := ctx.Get("pipeline.phase")
	if !ok {
		t.Fatal("expected pipeline.phase to be set")
	}
	if phase != "validate" {
		t.Errorf("expected phase 'validate', got '%v'", phase)
	}

	// Verify validated flag was set
	validated, ok := ctx.Get("pipeline.validated")
	if !ok {
		t.Fatal("expected pipeline.validated to be set")
	}
	if validated != true {
		t.Errorf("expected validated=true, got %v", validated)
	}
}

func TestNewValidateStage_OnError(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	expectedErr := errors.New("validation failed")
	module := &mockModule{name: "module", processError: expectedErr}
	stage := NewValidateStage([]core.Module{module})

	err := stage.Execute(ctx)
	if err == nil {
		t.Fatal("expected error from validate stage, got nil")
	}

	// Error should be wrapped by OnError hook
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error chain to include original error")
	}
}

func TestNewProcessStage(t *testing.T) {
	module := &mockModule{name: "process-module"}
	modules := []core.Module{module}

	stage := NewProcessStage(modules)

	if stage == nil {
		t.Fatal("NewProcessStage returned nil")
	}

	if stage.Name() != "process" {
		t.Errorf("expected stage name 'process', got '%s'", stage.Name())
	}

	if len(stage.Modules()) != 1 {
		t.Errorf("expected 1 module, got %d", len(stage.Modules()))
	}
}

func TestNewProcessStage_RequiresValidation(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "module"}
	stage := NewProcessStage([]core.Module{module})

	// Execute without validation flag should fail
	err := stage.Execute(ctx)
	if err == nil {
		t.Fatal("expected error when validation not completed, got nil")
	}

	// Error is wrapped by BeforeStage hook failure
	expectedSubstring := "processing stage requires validation to complete first"
	if !contains(err.Error(), expectedSubstring) {
		t.Errorf("expected error to contain '%s', got '%s'", expectedSubstring, err.Error())
	}
}

func TestNewProcessStage_Success(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Set validation flag
	ctx.Set("pipeline.validated", true)

	module := &mockModule{name: "module"}
	stage := NewProcessStage([]core.Module{module})

	err := stage.Execute(ctx)
	if err != nil {
		t.Fatalf("stage execution failed: %v", err)
	}

	// Verify phase was set
	phase, ok := ctx.Get("pipeline.phase")
	if !ok {
		t.Fatal("expected pipeline.phase to be set")
	}
	if phase != "process" {
		t.Errorf("expected phase 'process', got '%v'", phase)
	}

	// Verify processed flag was set
	processed, ok := ctx.Get("pipeline.processed")
	if !ok {
		t.Fatal("expected pipeline.processed to be set")
	}
	if processed != true {
		t.Errorf("expected processed=true, got %v", processed)
	}
}

func TestNewProcessStage_OnError(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Set validation flag
	ctx.Set("pipeline.validated", true)

	expectedErr := errors.New("processing failed")
	module := &mockModule{name: "module", processError: expectedErr}
	stage := NewProcessStage([]core.Module{module})

	err := stage.Execute(ctx)
	if err == nil {
		t.Fatal("expected error from process stage, got nil")
	}

	// Error should be wrapped by OnError hook
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error chain to include original error")
	}
}

func TestNewFinalizeStage(t *testing.T) {
	module := &mockModule{name: "finalize-module"}
	modules := []core.Module{module}

	stage := NewFinalizeStage(modules)

	if stage == nil {
		t.Fatal("NewFinalizeStage returned nil")
	}

	if stage.Name() != "finalize" {
		t.Errorf("expected stage name 'finalize', got '%s'", stage.Name())
	}

	if len(stage.Modules()) != 1 {
		t.Errorf("expected 1 module, got %d", len(stage.Modules()))
	}
}

func TestNewFinalizeStage_Success(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Set processed flag
	ctx.Set("pipeline.processed", true)

	module := &mockModule{name: "module"}
	stage := NewFinalizeStage([]core.Module{module})

	err := stage.Execute(ctx)
	if err != nil {
		t.Fatalf("stage execution failed: %v", err)
	}

	// Verify phase was set
	phase, ok := ctx.Get("pipeline.phase")
	if !ok {
		t.Fatal("expected pipeline.phase to be set")
	}
	if phase != "finalize" {
		t.Errorf("expected phase 'finalize', got '%v'", phase)
	}

	// Verify complete flag was set
	complete, ok := ctx.Get("pipeline.complete")
	if !ok {
		t.Fatal("expected pipeline.complete to be set")
	}
	if complete != true {
		t.Errorf("expected complete=true, got %v", complete)
	}
}

func TestNewFinalizeStage_WarnsWithoutProcessing(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Don't set processed flag - should log warning but continue
	module := &mockModule{name: "module"}
	stage := NewFinalizeStage([]core.Module{module})

	err := stage.Execute(ctx)
	if err != nil {
		t.Fatalf("stage should succeed even without processing flag: %v", err)
	}

	// Stage should still complete
	complete, ok := ctx.Get("pipeline.complete")
	if !ok {
		t.Fatal("expected pipeline.complete to be set")
	}
	if complete != true {
		t.Errorf("expected complete=true, got %v", complete)
	}
}

func TestNewFinalizeStage_OnError_ContinuesOnError(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Set processed flag
	ctx.Set("pipeline.processed", true)

	// Create module that fails
	module := &mockModule{name: "module", processError: errors.New("finalize error")}
	stage := NewFinalizeStage([]core.Module{module})

	// Execute should succeed because finalize OnError returns nil (best effort)
	err := stage.Execute(ctx)
	if err != nil {
		t.Fatalf("expected finalize to continue on error, got: %v", err)
	}

	// Verify stage completed (despite module error)
	metrics := stage.Metrics()
	if metrics.Status != StageSuccess {
		t.Errorf("expected stage status Success (OnError handled it), got %s", metrics.Status)
	}
}

func TestNewCustomStage(t *testing.T) {
	module := &mockModule{name: "custom-module"}
	modules := []core.Module{module}

	customHooks := &StageHooks{
		BeforeStage: func(ctx *core.Context) error {
			ctx.Set("custom.before", true)
			return nil
		},
		AfterStage: func(ctx *core.Context) error {
			ctx.Set("custom.after", true)
			return nil
		},
		OnError: func(ctx *core.Context, err error) error {
			return err // Propagate errors
		},
	}

	stage := NewCustomStage("custom-stage", modules, customHooks)

	if stage == nil {
		t.Fatal("NewCustomStage returned nil")
	}

	if stage.Name() != "custom-stage" {
		t.Errorf("expected stage name 'custom-stage', got '%s'", stage.Name())
	}

	if len(stage.Modules()) != 1 {
		t.Errorf("expected 1 module, got %d", len(stage.Modules()))
	}
}

func TestNewCustomStage_HooksExecute(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "module"}

	customHooks := &StageHooks{
		BeforeStage: func(ctx *core.Context) error {
			ctx.Set("custom.before", "executed")
			return nil
		},
		AfterStage: func(ctx *core.Context) error {
			ctx.Set("custom.after", "executed")
			return nil
		},
	}

	stage := NewCustomStage("custom", []core.Module{module}, customHooks)

	err := stage.Execute(ctx)
	if err != nil {
		t.Fatalf("stage execution failed: %v", err)
	}

	// Verify custom hooks executed
	before, ok := ctx.Get("custom.before")
	if !ok || before != "executed" {
		t.Error("BeforeStage hook did not execute")
	}

	after, ok := ctx.Get("custom.after")
	if !ok || after != "executed" {
		t.Error("AfterStage hook did not execute")
	}
}

func TestNewCustomStage_NilHooks(t *testing.T) {
	module := &mockModule{name: "module"}
	stage := NewCustomStage("custom", []core.Module{module}, nil)

	if stage == nil {
		t.Fatal("NewCustomStage with nil hooks returned nil")
	}

	// Should work with nil hooks
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	err := stage.Execute(ctx)
	if err != nil {
		t.Fatalf("stage with nil hooks failed: %v", err)
	}
}

func TestStandardPipeline(t *testing.T) {
	initModules := []core.Module{&mockModule{name: "init1"}, &mockModule{name: "init2"}}
	validateModules := []core.Module{&mockModule{name: "validate1"}}
	processModules := []core.Module{&mockModule{name: "process1"}, &mockModule{name: "process2"}}
	finalizeModules := []core.Module{&mockModule{name: "finalize1"}}

	coordinator := StandardPipeline(initModules, validateModules, processModules, finalizeModules)

	if coordinator == nil {
		t.Fatal("StandardPipeline returned nil")
	}

	// Verify all 4 stages were added
	stages := coordinator.AllStages()
	if len(stages) != 4 {
		t.Fatalf("expected 4 stages, got %d", len(stages))
	}

	// Verify stage order and names
	expectedNames := []string{"init", "validate", "process", "finalize"}
	for i, stage := range stages {
		if stage.Name() != expectedNames[i] {
			t.Errorf("stage %d: expected name '%s', got '%s'", i, expectedNames[i], stage.Name())
		}
	}

	// Verify module counts
	if len(stages[0].Modules()) != 2 {
		t.Errorf("init stage: expected 2 modules, got %d", len(stages[0].Modules()))
	}
	if len(stages[1].Modules()) != 1 {
		t.Errorf("validate stage: expected 1 module, got %d", len(stages[1].Modules()))
	}
	if len(stages[2].Modules()) != 2 {
		t.Errorf("process stage: expected 2 modules, got %d", len(stages[2].Modules()))
	}
	if len(stages[3].Modules()) != 1 {
		t.Errorf("finalize stage: expected 1 module, got %d", len(stages[3].Modules()))
	}
}

func TestStandardPipeline_EmptyStages(t *testing.T) {
	// Test with some stages empty
	initModules := []core.Module{&mockModule{name: "init1"}}
	var validateModules []core.Module // Empty
	processModules := []core.Module{&mockModule{name: "process1"}}
	var finalizeModules []core.Module // Empty

	coordinator := StandardPipeline(initModules, validateModules, processModules, finalizeModules)

	stages := coordinator.AllStages()
	// Should only have 2 stages (init and process)
	if len(stages) != 2 {
		t.Fatalf("expected 2 stages (only non-empty), got %d", len(stages))
	}

	if stages[0].Name() != "init" {
		t.Errorf("first stage: expected 'init', got '%s'", stages[0].Name())
	}
	if stages[1].Name() != "process" {
		t.Errorf("second stage: expected 'process', got '%s'", stages[1].Name())
	}
}

func TestStandardPipeline_AllEmpty(t *testing.T) {
	coordinator := StandardPipeline(nil, nil, nil, nil)

	if coordinator == nil {
		t.Fatal("StandardPipeline with all nil returned nil coordinator")
	}

	stages := coordinator.AllStages()
	if len(stages) != 0 {
		t.Errorf("expected 0 stages with all nil inputs, got %d", len(stages))
	}
}

func TestStandardPipeline_EndToEnd(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create modules for each stage
	initModule := &mockModule{name: "init-module"}
	validateModule := &mockModule{name: "validate-module"}
	processModule := &mockModule{name: "process-module"}
	finalizeModule := &mockModule{name: "finalize-module"}

	coordinator := StandardPipeline(
		[]core.Module{initModule},
		[]core.Module{validateModule},
		[]core.Module{processModule},
		[]core.Module{finalizeModule},
	)

	// Execute full pipeline
	err := coordinator.ExecuteAll(ctx)
	if err != nil {
		t.Fatalf("pipeline execution failed: %v", err)
	}

	// Verify all phases completed
	phase, _ := ctx.Get("pipeline.phase")
	if phase != "finalize" {
		t.Errorf("expected final phase 'finalize', got '%v'", phase)
	}

	validated, _ := ctx.Get("pipeline.validated")
	if validated != true {
		t.Error("expected pipeline.validated=true")
	}

	processed, _ := ctx.Get("pipeline.processed")
	if processed != true {
		t.Error("expected pipeline.processed=true")
	}

	complete, _ := ctx.Get("pipeline.complete")
	if complete != true {
		t.Error("expected pipeline.complete=true")
	}

	// Verify metrics
	metrics := coordinator.Metrics()
	if metrics.SuccessfulStages != 4 {
		t.Errorf("expected 4 successful stages, got %d", metrics.SuccessfulStages)
	}
	if metrics.ExecutedModules != 4 {
		t.Errorf("expected 4 executed modules, got %d", metrics.ExecutedModules)
	}
}

func TestStandardPipeline_StopsOnValidationFailure(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	initModule := &mockModule{name: "init-module"}
	validateModule := &mockModule{name: "validate-module", processError: errors.New("validation error")}
	processModule := &mockModule{name: "process-module"}
	finalizeModule := &mockModule{name: "finalize-module"}

	coordinator := StandardPipeline(
		[]core.Module{initModule},
		[]core.Module{validateModule},
		[]core.Module{processModule},
		[]core.Module{finalizeModule},
	)

	err := coordinator.ExecuteAll(ctx)
	if err == nil {
		t.Fatal("expected pipeline to fail on validation error")
	}

	// Verify pipeline stopped at validation
	metrics := coordinator.Metrics()
	if metrics.SuccessfulStages != 1 {
		t.Errorf("expected 1 successful stage (init only), got %d", metrics.SuccessfulStages)
	}
	if metrics.FailedStages != 1 {
		t.Errorf("expected 1 failed stage (validate), got %d", metrics.FailedStages)
	}

	// Process and finalize should not have run
	processed, _ := ctx.Get("pipeline.processed")
	if processed == true {
		t.Error("process stage should not have run after validation failure")
	}

	complete, _ := ctx.Get("pipeline.complete")
	if complete == true {
		t.Error("finalize stage should not have run after validation failure")
	}
}

func TestStandardPipeline_FinalizeContinuesOnError(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	initModule := &mockModule{name: "init-module"}
	validateModule := &mockModule{name: "validate-module"}
	processModule := &mockModule{name: "process-module"}
	// Finalize module fails
	finalizeModule := &mockModule{name: "finalize-module", processError: errors.New("finalize error")}

	coordinator := StandardPipeline(
		[]core.Module{initModule},
		[]core.Module{validateModule},
		[]core.Module{processModule},
		[]core.Module{finalizeModule},
	)

	// Pipeline should succeed despite finalize error (best effort)
	err := coordinator.ExecuteAll(ctx)
	if err != nil {
		t.Fatalf("pipeline should succeed despite finalize error: %v", err)
	}

	// Verify all stages ran
	metrics := coordinator.Metrics()
	if metrics.SuccessfulStages != 4 {
		t.Errorf("expected 4 successful stages (finalize OnError handles error), got %d", metrics.SuccessfulStages)
	}

	// Pipeline should still be marked complete
	complete, _ := ctx.Get("pipeline.complete")
	if complete != true {
		t.Error("expected pipeline.complete=true despite finalize module error")
	}
}
