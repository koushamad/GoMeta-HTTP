package pipeline

import (
	"errors"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/observability"
)

func TestNewPipeline(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	pipeline := NewPipeline("test-pipeline", ctx)

	if pipeline == nil {
		t.Fatal("NewPipeline returned nil")
	}

	if pipeline.Name() != "test-pipeline" {
		t.Errorf("expected name 'test-pipeline', got '%s'", pipeline.Name())
	}

	if pipeline.Context() != ctx {
		t.Error("context not set correctly")
	}

	if len(pipeline.AllStages()) != 0 {
		t.Errorf("expected 0 stages in new pipeline, got %d", len(pipeline.AllStages()))
	}
}

func TestPipeline_AddStage(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test", ctx)

	module := &mockModule{name: "module"}
	stage := NewStage("test-stage", []core.Module{module})

	err := pipeline.AddStage(stage)
	if err != nil {
		t.Fatalf("AddStage failed: %v", err)
	}

	if len(pipeline.AllStages()) != 1 {
		t.Errorf("expected 1 stage, got %d", len(pipeline.AllStages()))
	}
}

func TestPipeline_GetStage(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test", ctx)

	module := &mockModule{name: "module"}
	stage := NewStage("findable", []core.Module{module})
	pipeline.AddStage(stage)

	found, ok := pipeline.GetStage("findable")
	if !ok {
		t.Fatal("expected to find stage")
	}
	if found.Name() != "findable" {
		t.Errorf("expected stage name 'findable', got '%s'", found.Name())
	}

	notFound, ok := pipeline.GetStage("nonexistent")
	if ok {
		t.Error("expected not to find nonexistent stage")
	}
	if notFound != nil {
		t.Error("expected nil stage for nonexistent")
	}
}

func TestPipeline_Execute_EmptyPipeline(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("empty", ctx)

	err := pipeline.Execute()
	if err != nil {
		t.Fatalf("empty pipeline should execute successfully: %v", err)
	}

	// Verify pipeline metadata was set
	if name, ok := ctx.Get("pipeline.name"); !ok || name != "empty" {
		t.Error("pipeline.name not set correctly")
	}

	if status, ok := ctx.Get("pipeline.status"); !ok || status != "success" {
		t.Errorf("expected status 'success', got %v", status)
	}

	if _, ok := ctx.Get("pipeline.start_time"); !ok {
		t.Error("pipeline.start_time not set")
	}

	if _, ok := ctx.Get("pipeline.end_time"); !ok {
		t.Error("pipeline.end_time not set")
	}

	if _, ok := ctx.Get("pipeline.duration"); !ok {
		t.Error("pipeline.duration not set")
	}
}

func TestPipeline_Execute_Success(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("success-pipeline", ctx)

	module1 := &mockModule{name: "module1"}
	module2 := &mockModule{name: "module2"}

	stage1 := NewStage("stage1", []core.Module{module1})
	stage2 := NewStage("stage2", []core.Module{module2})

	pipeline.AddStage(stage1)
	pipeline.AddStage(stage2)

	err := pipeline.Execute()
	if err != nil {
		t.Fatalf("pipeline execution failed: %v", err)
	}

	// Verify status
	status, _ := ctx.Get("pipeline.status")
	if status != "success" {
		t.Errorf("expected status 'success', got %v", status)
	}

	// Verify duration
	duration, ok := ctx.Get("pipeline.duration")
	if !ok {
		t.Fatal("pipeline.duration not set")
	}
	if d, ok := duration.(time.Duration); !ok || d == 0 {
		t.Error("expected non-zero duration")
	}

	// Verify metrics
	metrics := pipeline.Metrics()
	if metrics.SuccessfulStages != 2 {
		t.Errorf("expected 2 successful stages, got %d", metrics.SuccessfulStages)
	}
}

func TestPipeline_Execute_Failure(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("failing-pipeline", ctx)

	module1 := &mockModule{name: "module1"}
	module2 := &mockModule{name: "module2", processError: errors.New("stage 2 failed")}

	stage1 := NewStage("stage1", []core.Module{module1})
	stage2 := NewStage("stage2", []core.Module{module2})

	pipeline.AddStage(stage1)
	pipeline.AddStage(stage2)

	err := pipeline.Execute()
	if err == nil {
		t.Fatal("expected pipeline to fail")
	}

	// Verify status
	status, _ := ctx.Get("pipeline.status")
	if status != "failed" {
		t.Errorf("expected status 'failed', got %v", status)
	}

	// Verify error was stored
	storedErr, ok := ctx.Get("pipeline.error")
	if !ok {
		t.Fatal("pipeline.error not set")
	}
	if storedErr == nil {
		t.Error("expected error to be stored")
	}

	// Verify metrics
	metrics := pipeline.Metrics()
	if metrics.FailedStages != 1 {
		t.Errorf("expected 1 failed stage, got %d", metrics.FailedStages)
	}
}

func TestPipeline_Metrics(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test", ctx)

	module := &mockModule{name: "module"}
	stage := NewStage("stage", []core.Module{module})
	pipeline.AddStage(stage)

	pipeline.Execute()

	metrics := pipeline.Metrics()

	if metrics.TotalStages != 1 {
		t.Errorf("expected TotalStages=1, got %d", metrics.TotalStages)
	}
	if metrics.SuccessfulStages != 1 {
		t.Errorf("expected SuccessfulStages=1, got %d", metrics.SuccessfulStages)
	}
	if metrics.TotalDuration == 0 {
		t.Error("expected non-zero TotalDuration")
	}
}

func TestPipeline_Summary(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("summary-test", ctx)

	module := &mockModule{name: "module"}
	stage := NewStage("stage", []core.Module{module})
	pipeline.AddStage(stage)

	pipeline.Execute()

	summary := pipeline.Summary()

	// Verify pipeline name
	if summary["pipeline_name"] != "summary-test" {
		t.Errorf("expected pipeline_name='summary-test', got %v", summary["pipeline_name"])
	}

	// Verify status
	if summary["pipeline_status"] != "success" {
		t.Errorf("expected pipeline_status='success', got %v", summary["pipeline_status"])
	}

	// Verify duration
	if _, ok := summary["pipeline_duration_ms"]; !ok {
		t.Error("expected pipeline_duration_ms in summary")
	}

	// Verify coordinator summary fields
	if summary["total_stages"] != 1 {
		t.Errorf("expected total_stages=1, got %v", summary["total_stages"])
	}
}

func TestPipeline_Reset(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test", ctx)

	module := &mockModule{name: "module"}
	stage := NewStage("stage", []core.Module{module})
	pipeline.AddStage(stage)

	// Execute first time
	pipeline.Execute()

	// Verify state was set
	status1, _ := ctx.Get("pipeline.status")
	if status1 != "success" {
		t.Error("expected initial status=success")
	}

	// Reset
	pipeline.Reset()

	// Verify context was cleared
	status2, ok := ctx.Get("pipeline.status")
	if ok && status2 != nil {
		t.Errorf("expected status to be cleared after reset, got %v", status2)
	}

	// Stages should still be present (not cleared by Reset)
	if len(pipeline.AllStages()) != 1 {
		t.Error("Reset should not clear stages")
	}
}

func TestNewPipelineBuilder(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	builder := NewPipelineBuilder("test-builder", ctx)

	if builder == nil {
		t.Fatal("NewPipelineBuilder returned nil")
	}

	if builder.name != "test-builder" {
		t.Errorf("expected name 'test-builder', got '%s'", builder.name)
	}
}

func TestPipelineBuilder_WithStage(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "module"}
	stage := NewStage("custom", []core.Module{module})

	pipeline, err := NewPipelineBuilder("test", ctx).
		WithStage(stage).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if len(pipeline.AllStages()) != 1 {
		t.Errorf("expected 1 stage, got %d", len(pipeline.AllStages()))
	}
}

func TestPipelineBuilder_WithInitStage(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "init-module"}

	pipeline, err := NewPipelineBuilder("test", ctx).
		WithInitStage([]core.Module{module}).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if len(pipeline.AllStages()) != 1 {
		t.Errorf("expected 1 stage, got %d", len(pipeline.AllStages()))
	}

	stage := pipeline.AllStages()[0]
	if stage.Name() != "init" {
		t.Errorf("expected stage name 'init', got '%s'", stage.Name())
	}
}

func TestPipelineBuilder_WithValidateStage(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "validate-module"}

	pipeline, err := NewPipelineBuilder("test", ctx).
		WithValidateStage([]core.Module{module}).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	stage := pipeline.AllStages()[0]
	if stage.Name() != "validate" {
		t.Errorf("expected stage name 'validate', got '%s'", stage.Name())
	}
}

func TestPipelineBuilder_WithProcessStage(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "process-module"}

	pipeline, err := NewPipelineBuilder("test", ctx).
		WithProcessStage([]core.Module{module}).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	stage := pipeline.AllStages()[0]
	if stage.Name() != "process" {
		t.Errorf("expected stage name 'process', got '%s'", stage.Name())
	}
}

func TestPipelineBuilder_WithFinalizeStage(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "finalize-module"}

	pipeline, err := NewPipelineBuilder("test", ctx).
		WithFinalizeStage([]core.Module{module}).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	stage := pipeline.AllStages()[0]
	if stage.Name() != "finalize" {
		t.Errorf("expected stage name 'finalize', got '%s'", stage.Name())
	}
}

func TestPipelineBuilder_WithCustomStage(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := &mockModule{name: "custom-module"}
	hooks := &StageHooks{
		BeforeStage: func(ctx *core.Context) error { return nil },
	}

	pipeline, err := NewPipelineBuilder("test", ctx).
		WithCustomStage("custom", []core.Module{module}, hooks).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	stage := pipeline.AllStages()[0]
	if stage.Name() != "custom" {
		t.Errorf("expected stage name 'custom', got '%s'", stage.Name())
	}
}

func TestPipelineBuilder_CompleteBuilder(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	pipeline, err := NewPipelineBuilder("complete", ctx).
		WithInitStage([]core.Module{&mockModule{name: "init"}}).
		WithValidateStage([]core.Module{&mockModule{name: "validate"}}).
		WithProcessStage([]core.Module{&mockModule{name: "process"}}).
		WithFinalizeStage([]core.Module{&mockModule{name: "finalize"}}).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if len(pipeline.AllStages()) != 4 {
		t.Errorf("expected 4 stages, got %d", len(pipeline.AllStages()))
	}

	// Verify stage order
	expectedNames := []string{"init", "validate", "process", "finalize"}
	for i, stage := range pipeline.AllStages() {
		if stage.Name() != expectedNames[i] {
			t.Errorf("stage %d: expected name '%s', got '%s'", i, expectedNames[i], stage.Name())
		}
	}
}

func TestPipelineBuilder_EmptyModulesNotAdded(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Try to add stages with empty module lists
	pipeline, err := NewPipelineBuilder("test", ctx).
		WithInitStage(nil).
		WithValidateStage([]core.Module{}).
		WithProcessStage([]core.Module{&mockModule{name: "process"}}).
		WithFinalizeStage(nil).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Only process stage should be added
	if len(pipeline.AllStages()) != 1 {
		t.Errorf("expected 1 stage (only process), got %d", len(pipeline.AllStages()))
	}

	if pipeline.AllStages()[0].Name() != "process" {
		t.Errorf("expected stage name 'process', got '%s'", pipeline.AllStages()[0].Name())
	}
}

func TestPipelineBuilder_BuildAndExecute_Success(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	pipeline, err := NewPipelineBuilder("test", ctx).
		WithInitStage([]core.Module{&mockModule{name: "init"}}).
		BuildAndExecute()

	if err != nil {
		t.Fatalf("BuildAndExecute failed: %v", err)
	}

	if pipeline == nil {
		t.Fatal("expected non-nil pipeline from BuildAndExecute")
	}

	// Verify execution completed
	status, _ := ctx.Get("pipeline.status")
	if status != "success" {
		t.Errorf("expected status 'success', got %v", status)
	}
}

func TestPipelineBuilder_BuildAndExecute_Failure(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	failingModule := &mockModule{name: "failing", processError: errors.New("module failed")}

	pipeline, err := NewPipelineBuilder("test", ctx).
		WithInitStage([]core.Module{failingModule}).
		BuildAndExecute()

	if err == nil {
		t.Fatal("expected BuildAndExecute to fail")
	}

	// Pipeline should still be returned (even on failure)
	if pipeline == nil {
		t.Fatal("expected non-nil pipeline even on execution failure")
	}

	// Verify failure was recorded
	status, _ := ctx.Get("pipeline.status")
	if status != "failed" {
		t.Errorf("expected status 'failed', got %v", status)
	}
}

func TestPipelineBuilder_DuplicateStageError(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Try to add two init stages (same name)
	module := &mockModule{name: "module"}
	stage1 := NewInitStage([]core.Module{module})
	stage2 := NewInitStage([]core.Module{module})

	_, err := NewPipelineBuilder("test", ctx).
		WithStage(stage1).
		WithStage(stage2).
		Build()

	if err == nil {
		t.Fatal("expected error when adding duplicate stage names")
	}

	expectedSubstring := "already registered"
	if !contains(err.Error(), expectedSubstring) {
		t.Errorf("expected error to contain '%s', got '%s'", expectedSubstring, err.Error())
	}
}

func TestPipeline_EndToEnd_StandardPipeline(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Build a complete standard pipeline
	pipeline, err := NewPipelineBuilder("e2e-test", ctx).
		WithInitStage([]core.Module{&mockModule{name: "init"}}).
		WithValidateStage([]core.Module{&mockModule{name: "validate"}}).
		WithProcessStage([]core.Module{&mockModule{name: "process"}}).
		WithFinalizeStage([]core.Module{&mockModule{name: "finalize"}}).
		Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Execute pipeline
	err = pipeline.Execute()
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Verify all pipeline phases completed
	complete, _ := ctx.Get("pipeline.complete")
	if complete != true {
		t.Error("expected pipeline.complete=true")
	}

	// Verify summary
	summary := pipeline.Summary()
	if summary["successful_stages"] != 4 {
		t.Errorf("expected 4 successful stages, got %v", summary["successful_stages"])
	}

	// Verify metrics
	metrics := pipeline.Metrics()
	if metrics.ExecutedModules != 4 {
		t.Errorf("expected 4 executed modules, got %d", metrics.ExecutedModules)
	}
	if metrics.FailedStages != 0 {
		t.Errorf("expected 0 failed stages, got %d", metrics.FailedStages)
	}
}

// TestPipeline_MetricsRecordedOnSuccess verifies metrics are recorded on successful pipeline execution
func TestPipeline_MetricsRecordedOnSuccess(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test-pipeline", ctx)

	// Add a simple stage with a mock module
	module := &mockModule{name: "module-1"}
	stage := NewStage("stage-1", []core.Module{module})
	pipeline.AddStage(stage)

	// Execute pipeline
	err := pipeline.Execute()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify metrics were recorded
	collector := pipeline.GetMetricsCollector()
	if collector == nil {
		t.Fatal("expected metrics collector, got nil")
	}

	// Verify counters
	totalExecs := collector.GetCounter("pipeline.executions.total")
	if totalExecs != 1 {
		t.Errorf("expected total executions 1, got %d", totalExecs)
	}

	successCount := collector.GetCounter("pipeline.executions.success")
	if successCount != 1 {
		t.Errorf("expected success count 1, got %d", successCount)
	}

	failureCount := collector.GetCounter("pipeline.executions.failure")
	if failureCount != 0 {
		t.Errorf("expected failure count 0, got %d", failureCount)
	}

	// Verify histogram was recorded
	metrics := collector.GetAllMetrics()
	foundDuration := false
	for _, m := range metrics {
		if m.Name == "pipeline.duration_count" {
			foundDuration = true
			if m.Value != 1 {
				t.Errorf("expected duration count 1, got %f", m.Value)
			}
		}
	}
	if !foundDuration {
		t.Error("pipeline duration histogram not found")
	}

	// Verify gauges
	stagesTotal := collector.GetGauge("pipeline.stages.total")
	if stagesTotal != 1 {
		t.Errorf("expected stages.total 1, got %f", stagesTotal)
	}

	stagesSuccess := collector.GetGauge("pipeline.stages.success")
	if stagesSuccess != 1 {
		t.Errorf("expected stages.success 1, got %f", stagesSuccess)
	}
}

// TestPipeline_MetricsRecordedOnFailure verifies metrics are recorded on pipeline failure
func TestPipeline_MetricsRecordedOnFailure(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test-pipeline", ctx)

	// Add a failing module
	module := &mockModule{name: "failing-module", processError: errors.New("process failed")}
	stage := NewStage("stage-1", []core.Module{module})
	pipeline.AddStage(stage)

	// Execute pipeline
	err := pipeline.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	// Verify metrics were recorded
	collector := pipeline.GetMetricsCollector()

	totalExecs := collector.GetCounter("pipeline.executions.total")
	if totalExecs != 1 {
		t.Errorf("expected total executions 1, got %d", totalExecs)
	}

	successCount := collector.GetCounter("pipeline.executions.success")
	if successCount != 0 {
		t.Errorf("expected success count 0, got %d", successCount)
	}

	failureCount := collector.GetCounter("pipeline.executions.failure")
	if failureCount != 1 {
		t.Errorf("expected failure count 1, got %d", failureCount)
	}

	// Verify failed stages gauge
	stagesFailed := collector.GetGauge("pipeline.stages.failed")
	if stagesFailed != 1 {
		t.Errorf("expected stages.failed 1, got %f", stagesFailed)
	}
}

// TestPipeline_MetricsMultipleExecutions verifies metrics accumulate across multiple executions
func TestPipeline_MetricsMultipleExecutions(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test-pipeline", ctx)

	// Add a simple stage
	module := &mockModule{name: "module-1"}
	stage := NewStage("stage-1", []core.Module{module})
	pipeline.AddStage(stage)

	// Execute pipeline 3 times
	for i := 0; i < 3; i++ {
		err := pipeline.Execute()
		if err != nil {
			t.Fatalf("execution %d failed: %v", i, err)
		}
		pipeline.Reset() // Reset pipeline state for next execution
	}

	// Verify metrics
	collector := pipeline.GetMetricsCollector()
	totalExecs := collector.GetCounter("pipeline.executions.total")
	if totalExecs != 3 {
		t.Errorf("expected total executions 3, got %d", totalExecs)
	}

	successCount := collector.GetCounter("pipeline.executions.success")
	if successCount != 3 {
		t.Errorf("expected success count 3, got %d", successCount)
	}

	// Verify histogram count
	metrics := collector.GetAllMetrics()
	for _, m := range metrics {
		if m.Name == "pipeline.duration_count" {
			if m.Value != 3 {
				t.Errorf("expected duration count 3, got %f", m.Value)
			}
		}
	}
}

// TestPipeline_MetricsDisabled verifies no metrics are recorded when disabled
func TestPipeline_MetricsDisabled(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test-pipeline", ctx)
	pipeline.SetMetricsCollector(nil) // Disable metrics

	module := &mockModule{name: "module-1"}
	stage := NewStage("stage-1", []core.Module{module})
	pipeline.AddStage(stage)

	err := pipeline.Execute()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify metrics collector is nil
	collector := pipeline.GetMetricsCollector()
	if collector != nil {
		t.Error("expected metrics collector to be nil when disabled")
	}
}

// TestPipeline_MetricsLabels verifies labels are set correctly
func TestPipeline_MetricsLabels(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipelineName := "labeled-pipeline"
	pipeline := NewPipeline(pipelineName, ctx)

	module := &mockModule{name: "module-1"}
	stage := NewStage("stage-1", []core.Module{module})
	pipeline.AddStage(stage)

	err := pipeline.Execute()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify labels were set
	collector := pipeline.GetMetricsCollector()
	metrics := collector.GetAllMetrics()

	foundLabeledMetric := false
	for _, m := range metrics {
		if m.Labels != nil && m.Labels["pipeline"] == pipelineName {
			foundLabeledMetric = true
			break
		}
	}

	if !foundLabeledMetric {
		t.Error("expected to find metric with pipeline label, found none")
	}
}

// TestSetMetricsCollectorPipeline verifies custom metrics collector can be set
func TestSetMetricsCollectorPipeline(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test-pipeline", ctx)

	// Create custom collector
	customCollector := observability.NewMetricsCollector()
	pipeline.SetMetricsCollector(customCollector)

	// Verify it was set
	if pipeline.GetMetricsCollector() != customCollector {
		t.Error("expected custom collector to be set")
	}

	// Verify metrics are enabled
	if !pipeline.enableMetrics {
		t.Error("expected metrics to be enabled")
	}

	// Disable metrics by setting nil
	pipeline.SetMetricsCollector(nil)
	if pipeline.GetMetricsCollector() != nil {
		t.Error("expected collector to be nil")
	}

	if pipeline.enableMetrics {
		t.Error("expected metrics to be disabled")
	}
}

// TestPipeline_MetricsStageAndModuleCounts verifies stage and module metrics
func TestPipeline_MetricsStageAndModuleCounts(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("multi-stage-pipeline", ctx)

	// Add 3 stages with 2 modules each
	for i := 0; i < 3; i++ {
		modules := []core.Module{
			&mockModule{name: "module-1"},
			&mockModule{name: "module-2"},
		}
		stage := NewStage("stage-"+string(rune(i+'0')), modules)
		pipeline.AddStage(stage)
	}

	err := pipeline.Execute()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify metrics
	collector := pipeline.GetMetricsCollector()

	stagesTotal := collector.GetGauge("pipeline.stages.total")
	if stagesTotal != 3 {
		t.Errorf("expected stages.total 3, got %f", stagesTotal)
	}

	modulesExecuted := collector.GetGauge("pipeline.modules.executed")
	if modulesExecuted != 6 {
		t.Errorf("expected modules.executed 6, got %f", modulesExecuted)
	}
}

// TestPipeline_MetricsDurationAccuracy verifies duration metrics are reasonably accurate
func TestPipeline_MetricsDurationAccuracy(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	pipeline := NewPipeline("test-pipeline", ctx)

	module := &mockModule{name: "module-1"}
	stage := NewStage("stage-1", []core.Module{module})
	pipeline.AddStage(stage)

	// Execute pipeline
	startTime := time.Now()
	err := pipeline.Execute()
	actualDuration := time.Since(startTime)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify histogram recorded a reasonable value (in milliseconds)
	collector := pipeline.GetMetricsCollector()
	histMetrics := collector.GetAllMetrics()
	foundTotalDuration := false

	for _, m := range histMetrics {
		if m.Name == "pipeline.duration_sum" {
			foundTotalDuration = true
			// Value should be in milliseconds and non-negative
			if m.Value < 0 {
				t.Errorf("expected non-negative duration, got %f ms", m.Value)
			}
			// Only check upper bound if actual duration is measurable
			if actualDuration.Milliseconds() > 0 && m.Value > float64(actualDuration.Milliseconds())+50 {
				t.Errorf("recorded duration %f ms exceeds actual duration %d ms by more than 50ms",
					m.Value, actualDuration.Milliseconds())
			}
		}
	}

	if !foundTotalDuration {
		t.Error("pipeline duration sum not found in metrics")
	}
}
