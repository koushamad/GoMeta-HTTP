package pipeline

import (
	"fmt"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/observability"
)

// Pipeline represents a complete execution pipeline with stages and modules.
// It provides a high-level interface for building and executing modular
// processing pipelines with built-in error handling, metrics, and lifecycle management.
type Pipeline struct {
	name             string
	coordinator      *Coordinator
	context          *core.Context
	metricsCollector *observability.MetricsCollector
	enableMetrics    bool
}

// NewPipeline creates a new pipeline with the given name and context.
// The pipeline uses a coordinator internally to manage stage execution.
// Metrics collection is enabled by default.
func NewPipeline(name string, ctx *core.Context) *Pipeline {
	return &Pipeline{
		name:             name,
		coordinator:      NewCoordinator(),
		context:          ctx,
		metricsCollector: observability.NewMetricsCollector(),
		enableMetrics:    true,
	}
}

// Name returns the pipeline name
func (p *Pipeline) Name() string {
	return p.name
}

// Context returns the pipeline context
func (p *Pipeline) Context() *core.Context {
	return p.context
}

// SetMetricsCollector sets a custom metrics collector for the pipeline.
//
// This allows using a shared metrics collector across multiple pipelines
// or providing a pre-configured collector.
//
// Parameters:
//   - collector: Custom metrics collector (nil to disable metrics)
//
// Example:
//
//	collector := observability.NewMetricsCollector()
//	pipeline.SetMetricsCollector(collector)
func (p *Pipeline) SetMetricsCollector(collector *observability.MetricsCollector) {
	p.metricsCollector = collector
	p.enableMetrics = (collector != nil)
}

// GetMetricsCollector returns the current metrics collector.
//
// Returns:
//   - *observability.MetricsCollector: Current collector (nil if metrics disabled)
//
// Example:
//
//	collector := pipeline.GetMetricsCollector()
//	allMetrics := collector.GetAllMetrics()
func (p *Pipeline) GetMetricsCollector() *observability.MetricsCollector {
	return p.metricsCollector
}

// AddStage adds a stage to the pipeline.
// Stages are executed in the order they are added.
func (p *Pipeline) AddStage(stage *Stage) error {
	return p.coordinator.AddStage(stage)
}

// GetStage retrieves a stage by name
func (p *Pipeline) GetStage(name string) (*Stage, bool) {
	return p.coordinator.GetStage(name)
}

// AllStages returns all registered stages
func (p *Pipeline) AllStages() []*Stage {
	return p.coordinator.AllStages()
}

// Execute runs the complete pipeline, executing all stages sequentially.
// This is the main entry point for pipeline execution.
//
// Execution flow:
//  1. Log pipeline start
//  2. Set pipeline start timestamp
//  3. Execute all stages via coordinator
//  4. Set pipeline end timestamp
//  5. Log pipeline completion
//  6. Return any errors
//
// The pipeline stops at the first stage failure unless the stage's
// OnError hook handles the error.
//
// Returns error if any stage fails (unless handled by stage's OnError hook)
func (p *Pipeline) Execute() error {
	p.context.Logger.Info("Starting pipeline execution",
		"pipeline", p.name,
		"stages", len(p.coordinator.AllStages()))

	// Record pipeline start
	startTime := time.Now()
	p.context.Set("pipeline.name", p.name)
	p.context.Set("pipeline.start_time", startTime)
	p.context.Set("pipeline.status", "running")

	// Execute all stages
	err := p.coordinator.ExecuteAll(p.context)

	// Record pipeline end
	endTime := time.Now()
	duration := endTime.Sub(startTime)
	p.context.Set("pipeline.end_time", endTime)
	p.context.Set("pipeline.duration", duration)

	if err != nil {
		p.context.Set("pipeline.status", "failed")
		p.context.Set("pipeline.error", err)

		p.context.Logger.Error("Pipeline execution failed",
			"pipeline", p.name,
			"duration", duration,
			"error", err)

		// Record failure metrics
		p.recordPipelineMetrics(duration, false)

		return fmt.Errorf("pipeline '%s' failed: %w", p.name, err)
	}

	p.context.Set("pipeline.status", "success")

	p.context.Logger.Info("Pipeline execution completed successfully",
		"pipeline", p.name,
		"duration", duration,
		"stages_executed", p.coordinator.Metrics().SuccessfulStages)

	// Record success metrics
	p.recordPipelineMetrics(duration, true)

	return nil
}

// Metrics returns the pipeline metrics from the coordinator
func (p *Pipeline) Metrics() CoordinatorMetrics {
	return p.coordinator.Metrics()
}

// Summary returns a detailed summary of the pipeline execution
func (p *Pipeline) Summary() map[string]interface{} {
	summary := p.coordinator.Summary()
	summary["pipeline_name"] = p.name

	// Add pipeline-level context data if available
	if status, ok := p.context.Get("pipeline.status"); ok {
		summary["pipeline_status"] = status
	}
	if duration, ok := p.context.Get("pipeline.duration"); ok {
		if d, ok := duration.(time.Duration); ok {
			summary["pipeline_duration_ms"] = d.Milliseconds()
		}
	}

	return summary
}

// Reset resets the pipeline for reuse.
// This clears all metrics and coordinator state but preserves
// the stage configuration.
func (p *Pipeline) Reset() {
	// Clear pipeline context data
	p.context.Set("pipeline.status", nil)
	p.context.Set("pipeline.start_time", nil)
	p.context.Set("pipeline.end_time", nil)
	p.context.Set("pipeline.duration", nil)
	p.context.Set("pipeline.error", nil)

	// Note: We don't reset the coordinator here because that would
	// clear the stages. If you want to reset stages, create a new pipeline.
}

// recordPipelineMetrics records pipeline execution metrics to the metrics collector.
//
// This method records comprehensive metrics for pipeline execution:
//   - Counters: Total executions, successes, failures
//   - Histograms: Pipeline duration
//   - Gauges: Stage and module counts
//   - Labels: Pipeline name for dimensional filtering
//
// Metrics are only recorded if metrics collection is enabled and a collector is configured.
//
// Metrics Format:
//   - pipeline.executions.total{pipeline="name"} - Total execution count
//   - pipeline.executions.success{pipeline="name"} - Successful execution count
//   - pipeline.executions.failure{pipeline="name"} - Failed execution count
//   - pipeline.duration{pipeline="name"} - Pipeline execution duration (histogram)
//   - pipeline.stages.total{pipeline="name"} - Total stages executed (gauge)
//   - pipeline.stages.success{pipeline="name"} - Successful stages (gauge)
//   - pipeline.stages.failed{pipeline="name"} - Failed stages (gauge)
//   - pipeline.modules.executed{pipeline="name"} - Modules executed (gauge)
//   - pipeline.modules.failed{pipeline="name"} - Failed modules (gauge)
//
// Parameters:
//   - duration: Pipeline execution duration
//   - success: Whether execution completed successfully
//
// Example:
//
//	p.recordPipelineMetrics(duration, true)
func (p *Pipeline) recordPipelineMetrics(duration time.Duration, success bool) {
	// Skip if metrics disabled
	if !p.enableMetrics || p.metricsCollector == nil {
		return
	}

	// Set labels for this pipeline
	labels := map[string]string{
		"pipeline": p.name,
	}

	// Record total executions counter
	p.metricsCollector.IncrementCounter("pipeline.executions.total", 1)
	p.metricsCollector.SetLabels("pipeline.executions.total", labels)

	// Record success or failure counter
	if success {
		p.metricsCollector.IncrementCounter("pipeline.executions.success", 1)
		p.metricsCollector.SetLabels("pipeline.executions.success", labels)
	} else {
		p.metricsCollector.IncrementCounter("pipeline.executions.failure", 1)
		p.metricsCollector.SetLabels("pipeline.executions.failure", labels)
	}

	// Record duration histogram (in milliseconds)
	p.metricsCollector.RecordHistogram("pipeline.duration", float64(duration.Milliseconds()))
	p.metricsCollector.SetLabels("pipeline.duration", labels)

	// Record pipeline metrics from coordinator
	coordMetrics := p.coordinator.Metrics()

	// Record stage metrics as gauges
	p.metricsCollector.SetGauge("pipeline.stages.total", float64(coordMetrics.TotalStages))
	p.metricsCollector.SetLabels("pipeline.stages.total", labels)

	p.metricsCollector.SetGauge("pipeline.stages.success", float64(coordMetrics.SuccessfulStages))
	p.metricsCollector.SetLabels("pipeline.stages.success", labels)

	p.metricsCollector.SetGauge("pipeline.stages.failed", float64(coordMetrics.FailedStages))
	p.metricsCollector.SetLabels("pipeline.stages.failed", labels)

	// Record module metrics as gauges
	p.metricsCollector.SetGauge("pipeline.modules.executed", float64(coordMetrics.ExecutedModules))
	p.metricsCollector.SetLabels("pipeline.modules.executed", labels)

	p.metricsCollector.SetGauge("pipeline.modules.failed", float64(coordMetrics.FailedModules))
	p.metricsCollector.SetLabels("pipeline.modules.failed", labels)
}

// PipelineBuilder provides a fluent interface for building pipelines.
// This makes it easier to construct complex pipelines with multiple stages.
type PipelineBuilder struct {
	name    string
	ctx     *core.Context
	stages  []*Stage
	autoAdd bool // Automatically add standard stages
}

// NewPipelineBuilder creates a new pipeline builder
func NewPipelineBuilder(name string, ctx *core.Context) *PipelineBuilder {
	return &PipelineBuilder{
		name:    name,
		ctx:     ctx,
		stages:  make([]*Stage, 0),
		autoAdd: false,
	}
}

// WithStage adds a stage to the builder
func (b *PipelineBuilder) WithStage(stage *Stage) *PipelineBuilder {
	b.stages = append(b.stages, stage)
	return b
}

// WithInitStage adds an init stage with the given modules
func (b *PipelineBuilder) WithInitStage(modules []core.Module) *PipelineBuilder {
	if len(modules) > 0 {
		b.stages = append(b.stages, NewInitStage(modules))
	}
	return b
}

// WithValidateStage adds a validate stage with the given modules
func (b *PipelineBuilder) WithValidateStage(modules []core.Module) *PipelineBuilder {
	if len(modules) > 0 {
		b.stages = append(b.stages, NewValidateStage(modules))
	}
	return b
}

// WithProcessStage adds a process stage with the given modules
func (b *PipelineBuilder) WithProcessStage(modules []core.Module) *PipelineBuilder {
	if len(modules) > 0 {
		b.stages = append(b.stages, NewProcessStage(modules))
	}
	return b
}

// WithFinalizeStage adds a finalize stage with the given modules
func (b *PipelineBuilder) WithFinalizeStage(modules []core.Module) *PipelineBuilder {
	if len(modules) > 0 {
		b.stages = append(b.stages, NewFinalizeStage(modules))
	}
	return b
}

// WithCustomStage adds a custom stage with the given name, modules, and hooks
func (b *PipelineBuilder) WithCustomStage(name string, modules []core.Module, hooks *StageHooks) *PipelineBuilder {
	if len(modules) > 0 {
		b.stages = append(b.stages, NewCustomStage(name, modules, hooks))
	}
	return b
}

// Build constructs the pipeline from the builder configuration
func (b *PipelineBuilder) Build() (*Pipeline, error) {
	pipeline := NewPipeline(b.name, b.ctx)

	for _, stage := range b.stages {
		if err := pipeline.AddStage(stage); err != nil {
			return nil, fmt.Errorf("failed to add stage '%s': %w", stage.Name(), err)
		}
	}

	return pipeline, nil
}

// BuildAndExecute builds the pipeline and immediately executes it.
// This is a convenience method for simple use cases.
func (b *PipelineBuilder) BuildAndExecute() (*Pipeline, error) {
	pipeline, err := b.Build()
	if err != nil {
		return nil, err
	}

	if err := pipeline.Execute(); err != nil {
		return pipeline, err
	}

	return pipeline, nil
}
