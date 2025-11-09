package pipeline

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/kousha/gometa/core"
)

// CoordinatorMetrics tracks execution statistics for the entire pipeline
type CoordinatorMetrics struct {
	TotalStages      int
	SuccessfulStages int
	FailedStages     int
	SkippedStages    int
	TotalDuration    time.Duration
	TotalModules     int
	ExecutedModules  int
	FailedModules    int
	StartTime        time.Time
	EndTime          time.Time
	mu               sync.RWMutex
}

// Coordinator manages pipeline execution and coordinates multiple stages.
// It provides centralized control over stage execution, error handling,
// and metrics collection across the entire pipeline.
type Coordinator struct {
	stages  []*Stage
	metrics *CoordinatorMetrics
	mu      sync.RWMutex
}

// NewCoordinator creates a new pipeline coordinator
func NewCoordinator() *Coordinator {
	return &Coordinator{
		stages: make([]*Stage, 0),
		metrics: &CoordinatorMetrics{
			TotalStages:      0,
			SuccessfulStages: 0,
			FailedStages:     0,
			SkippedStages:    0,
			TotalDuration:    0,
			TotalModules:     0,
			ExecutedModules:  0,
			FailedModules:    0,
		},
	}
}

// AddStage adds a stage to the coordinator.
// Stages are executed in the order they are added.
// Returns error if stage is nil or stage with same name already exists.
func (c *Coordinator) AddStage(stage *Stage) error {
	if stage == nil {
		return fmt.Errorf("cannot add nil stage to coordinator")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Check for duplicate stage names
	for _, existing := range c.stages {
		if existing.Name() == stage.Name() {
			return fmt.Errorf("stage with name '%s' already registered in coordinator", stage.Name())
		}
	}

	c.stages = append(c.stages, stage)
	c.metrics.TotalStages++
	c.metrics.TotalModules += len(stage.Modules())

	return nil
}

// GetStage retrieves a stage by name.
// Returns the stage and true if found, nil and false otherwise.
func (c *Coordinator) GetStage(name string) (*Stage, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, stage := range c.stages {
		if stage.Name() == name {
			return stage, true
		}
	}
	return nil, false
}

// AllStages returns a copy of all registered stages
func (c *Coordinator) AllStages() []*Stage {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stages := make([]*Stage, len(c.stages))
	copy(stages, c.stages)
	return stages
}

// CoordinateStage executes a single stage and updates coordinator metrics.
// This method is the central coordination point for stage execution.
// It handles stage execution, error tracking, and metrics aggregation.
//
// Returns error if stage execution fails (unless handled by stage's OnError hook)
func (c *Coordinator) CoordinateStage(ctx *core.Context, stage *Stage) error {
	// Log stage coordination start
	ctx.Logger.Info("Coordinating stage execution",
		slog.String("stage", stage.Name()),
		slog.Int("module_count", len(stage.Modules())))

	// Execute the stage
	err := stage.Execute(ctx)

	// Update coordinator metrics based on stage outcome
	stageMetrics := stage.Metrics()

	c.metrics.mu.Lock()
	defer c.metrics.mu.Unlock()

	// Aggregate stage metrics
	c.metrics.TotalDuration += stageMetrics.Duration
	c.metrics.ExecutedModules += stageMetrics.ModulesExecuted
	c.metrics.FailedModules += stageMetrics.ModulesFailed

	// Update stage status counters
	switch stageMetrics.Status {
	case StageSuccess:
		c.metrics.SuccessfulStages++
		ctx.Logger.Info("Stage coordination successful",
			slog.String("stage", stage.Name()),
			slog.Duration("duration", stageMetrics.Duration),
			slog.Int("modules_executed", stageMetrics.ModulesExecuted))
	case StageFailed:
		c.metrics.FailedStages++
		ctx.Logger.Error("Stage coordination failed",
			slog.String("stage", stage.Name()),
			slog.Duration("duration", stageMetrics.Duration),
			slog.Any("error", err))
	case StageSkipped:
		c.metrics.SkippedStages++
		ctx.Logger.Info("Stage coordination skipped",
			slog.String("stage", stage.Name()),
			slog.String("reason", "stage disabled"))
	}

	return err
}

// ExecuteAll executes all registered stages sequentially in the order they were added.
// Execution stops at the first stage failure unless the stage's OnError hook handles it.
//
// Returns error if any stage fails (unless error is handled by that stage's OnError hook)
func (c *Coordinator) ExecuteAll(ctx *core.Context) error {
	c.metrics.mu.Lock()
	c.metrics.StartTime = time.Now()
	c.metrics.mu.Unlock()

	ctx.Logger.Info("Starting pipeline coordination",
		slog.Int("total_stages", len(c.stages)),
		slog.Int("total_modules", c.metrics.TotalModules))

	stages := c.AllStages()

	for i, stage := range stages {
		ctx.Logger.Info("Coordinating stage",
			slog.Int("stage_number", i+1),
			slog.Int("total_stages", len(stages)),
			slog.String("stage_name", stage.Name()))

		if err := c.CoordinateStage(ctx, stage); err != nil {
			c.metrics.mu.Lock()
			c.metrics.EndTime = time.Now()
			c.metrics.TotalDuration = c.metrics.EndTime.Sub(c.metrics.StartTime)
			c.metrics.mu.Unlock()

			ctx.Logger.Error("Pipeline coordination failed",
				slog.String("failed_stage", stage.Name()),
				slog.Int("stage_number", i+1),
				slog.Duration("total_duration", c.metrics.TotalDuration),
				slog.Any("error", err))

			return fmt.Errorf("pipeline coordination failed at stage '%s': %w", stage.Name(), err)
		}
	}

	c.metrics.mu.Lock()
	c.metrics.EndTime = time.Now()
	c.metrics.TotalDuration = c.metrics.EndTime.Sub(c.metrics.StartTime)
	c.metrics.mu.Unlock()

	ctx.Logger.Info("Pipeline coordination completed successfully",
		slog.Int("successful_stages", c.metrics.SuccessfulStages),
		slog.Int("skipped_stages", c.metrics.SkippedStages),
		slog.Int("executed_modules", c.metrics.ExecutedModules),
		slog.Duration("total_duration", c.metrics.TotalDuration))

	return nil
}

// Metrics returns a copy of the coordinator metrics
func (c *Coordinator) Metrics() CoordinatorMetrics {
	c.metrics.mu.RLock()
	defer c.metrics.mu.RUnlock()

	return CoordinatorMetrics{
		TotalStages:      c.metrics.TotalStages,
		SuccessfulStages: c.metrics.SuccessfulStages,
		FailedStages:     c.metrics.FailedStages,
		SkippedStages:    c.metrics.SkippedStages,
		TotalDuration:    c.metrics.TotalDuration,
		TotalModules:     c.metrics.TotalModules,
		ExecutedModules:  c.metrics.ExecutedModules,
		FailedModules:    c.metrics.FailedModules,
		StartTime:        c.metrics.StartTime,
		EndTime:          c.metrics.EndTime,
	}
}

// Summary returns a detailed summary of pipeline execution
func (c *Coordinator) Summary() map[string]interface{} {
	c.metrics.mu.RLock()
	defer c.metrics.mu.RUnlock()

	stageDetails := make([]map[string]interface{}, 0, len(c.stages))
	for _, stage := range c.stages {
		metrics := stage.Metrics()
		stageDetails = append(stageDetails, map[string]interface{}{
			"name":             metrics.Name,
			"status":           string(metrics.Status),
			"duration_ms":      metrics.Duration.Milliseconds(),
			"modules_executed": metrics.ModulesExecuted,
			"modules_failed":   metrics.ModulesFailed,
			"modules_total":    metrics.ModuleCount,
		})
	}

	return map[string]interface{}{
		"total_stages":           c.metrics.TotalStages,
		"successful_stages":      c.metrics.SuccessfulStages,
		"failed_stages":          c.metrics.FailedStages,
		"skipped_stages":         c.metrics.SkippedStages,
		"total_duration_ms":      c.metrics.TotalDuration.Milliseconds(),
		"total_modules":          c.metrics.TotalModules,
		"total_executed_modules": c.metrics.ExecutedModules,
		"total_failed_modules":   c.metrics.FailedModules,
		"stages":                 stageDetails,
	}
}

// Reset resets all coordinator metrics to zero and clears stage list.
// This is useful for reusing the coordinator for multiple pipeline runs.
func (c *Coordinator) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.stages = make([]*Stage, 0)

	c.metrics.mu.Lock()
	defer c.metrics.mu.Unlock()

	c.metrics.TotalStages = 0
	c.metrics.SuccessfulStages = 0
	c.metrics.FailedStages = 0
	c.metrics.SkippedStages = 0
	c.metrics.TotalDuration = 0
	c.metrics.TotalModules = 0
	c.metrics.ExecutedModules = 0
	c.metrics.FailedModules = 0
	c.metrics.StartTime = time.Time{}
	c.metrics.EndTime = time.Time{}
}
