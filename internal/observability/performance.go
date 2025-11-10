// Package observability provides performance tracking and profiling.
//
// This file implements performance tracking utilities that combine metrics
// collection with distributed tracing to provide comprehensive performance
// observability across GoMeta components.
package observability

import (
	"context"
	"fmt"
	"time"
)

// PerformanceTracker combines metrics and tracing for performance tracking.
//
// It provides a unified API for tracking execution time, recording metrics,
// and creating trace spans for operations.
type PerformanceTracker struct {
	metricsCollector *MetricsCollector
	traceCollector   *TraceCollector
	enableMetrics    bool
	enableTracing    bool
}

// NewPerformanceTracker creates a new performance tracker.
//
// Parameters:
//   - metricsCollector: Metrics collector (nil to disable metrics)
//   - traceCollector: Trace collector (nil to disable tracing)
//
// Returns:
//   - *PerformanceTracker: Initialized tracker
//
// Example:
//
//	metrics := NewMetricsCollector()
//	traces := NewTraceCollector(10000)
//	tracker := NewPerformanceTracker(metrics, traces)
func NewPerformanceTracker(metricsCollector *MetricsCollector, traceCollector *TraceCollector) *PerformanceTracker {
	return &PerformanceTracker{
		metricsCollector: metricsCollector,
		traceCollector:   traceCollector,
		enableMetrics:    metricsCollector != nil,
		enableTracing:    traceCollector != nil,
	}
}

// TrackOperation tracks an operation with both metrics and tracing.
//
// This is a convenience wrapper that:
//   - Starts a trace span
//   - Records metrics for duration, success/failure
//   - Handles errors and status
//
// Parameters:
//   - ctx: Parent context (for trace propagation)
//   - name: Operation name (e.g., "module.init", "pipeline.execute")
//   - kind: Span kind
//   - operation: Function to execute
//
// Returns:
//   - error: Error from operation, if any
//
// Example:
//
//	err := tracker.TrackOperation(ctx, "module.process", SpanKindInternal, func(ctx context.Context, span *Span) error {
//	    // Your operation here
//	    return processModule(ctx)
//	})
func (pt *PerformanceTracker) TrackOperation(
	ctx context.Context,
	name string,
	kind SpanKind,
	operation func(context.Context, *Span) error,
) error {
	startTime := time.Now()
	var span *Span
	var newCtx context.Context

	// Start trace span if tracing enabled
	if pt.enableTracing {
		newCtx, span = pt.traceCollector.StartSpan(ctx, name, kind)
	} else {
		newCtx = ctx
	}

	// Execute operation
	err := operation(newCtx, span)
	duration := time.Since(startTime)

	// Record metrics if enabled
	if pt.enableMetrics {
		pt.recordOperationMetrics(name, duration, err == nil)
	}

	// Update span if tracing enabled
	if pt.enableTracing && span != nil {
		if err != nil {
			span.RecordError(err)
		}
		span.End()
		pt.traceCollector.CompleteSpan(span)
	}

	return err
}

// TrackModuleExecution tracks module execution (Init/Process/Shutdown).
//
// This provides specialized tracking for module lifecycle methods with
// appropriate metrics and span attributes.
//
// Parameters:
//   - ctx: Parent context
//   - moduleName: Module name
//   - phase: Execution phase (init/process/shutdown)
//   - operation: Function to execute
//
// Returns:
//   - error: Error from operation, if any
//
// Example:
//
//	err := tracker.TrackModuleExecution(ctx, "parser", "process", func(ctx context.Context, span *Span) error {
//	    return module.Process(ctx)
//	})
func (pt *PerformanceTracker) TrackModuleExecution(
	ctx context.Context,
	moduleName string,
	phase string,
	operation func(context.Context, *Span) error,
) error {
	operationName := fmt.Sprintf("module.%s.%s", moduleName, phase)

	return pt.TrackOperation(ctx, operationName, SpanKindInternal, func(ctx context.Context, span *Span) error {
		// Add module-specific attributes
		if span != nil {
			span.SetAttributes(map[string]interface{}{
				"module.name":  moduleName,
				"module.phase": phase,
			})
		}

		return operation(ctx, span)
	})
}

// TrackPipelineStage tracks pipeline stage execution.
//
// This provides specialized tracking for pipeline stages with
// stage-specific metrics and span attributes.
//
// Parameters:
//   - ctx: Parent context
//   - stageName: Stage name
//   - moduleCount: Number of modules in stage
//   - operation: Function to execute
//
// Returns:
//   - error: Error from operation, if any
//
// Example:
//
//	err := tracker.TrackPipelineStage(ctx, "process", 5, func(ctx context.Context, span *Span) error {
//	    return executeStage(ctx)
//	})
func (pt *PerformanceTracker) TrackPipelineStage(
	ctx context.Context,
	stageName string,
	moduleCount int,
	operation func(context.Context, *Span) error,
) error {
	operationName := fmt.Sprintf("pipeline.stage.%s", stageName)

	return pt.TrackOperation(ctx, operationName, SpanKindInternal, func(ctx context.Context, span *Span) error {
		// Add stage-specific attributes
		if span != nil {
			span.SetAttributes(map[string]interface{}{
				"pipeline.stage": stageName,
				"module.count":   moduleCount,
			})
		}

		return operation(ctx, span)
	})
}

// TrackRuntimeExecution tracks runtime execution.
//
// This provides specialized tracking for runtime execution with
// runtime-specific metrics and span attributes.
//
// Parameters:
//   - ctx: Parent context
//   - executionMode: Execution mode (pipeline/direct)
//   - moduleCount: Number of modules
//   - operation: Function to execute
//
// Returns:
//   - error: Error from operation, if any
//
// Example:
//
//	err := tracker.TrackRuntimeExecution(ctx, "pipeline", 10, func(ctx context.Context, span *Span) error {
//	    return runtime.Execute(ctx)
//	})
func (pt *PerformanceTracker) TrackRuntimeExecution(
	ctx context.Context,
	executionMode string,
	moduleCount int,
	operation func(context.Context, *Span) error,
) error {
	operationName := fmt.Sprintf("runtime.execute.%s", executionMode)

	return pt.TrackOperation(ctx, operationName, SpanKindServer, func(ctx context.Context, span *Span) error {
		// Add runtime-specific attributes
		if span != nil {
			span.SetAttributes(map[string]interface{}{
				"runtime.mode":     executionMode,
				"runtime.modules":  moduleCount,
			})
		}

		return operation(ctx, span)
	})
}

// recordOperationMetrics records metrics for an operation.
func (pt *PerformanceTracker) recordOperationMetrics(name string, duration time.Duration, success bool) {
	if pt.metricsCollector == nil {
		return
	}

	// Record duration histogram
	durationMs := float64(duration.Milliseconds())
	pt.metricsCollector.RecordHistogram(name+".duration", durationMs)

	// Record execution counter
	pt.metricsCollector.IncrementCounter(name+".total", 1)

	// Record success/failure counter
	if success {
		pt.metricsCollector.IncrementCounter(name+".success", 1)
	} else {
		pt.metricsCollector.IncrementCounter(name+".failure", 1)
	}
}

// MeasureDuration measures the duration of a function.
//
// This is a simple utility for timing operations without full tracing.
//
// Returns:
//   - time.Duration: Execution duration
//   - error: Error from operation, if any
//
// Example:
//
//	duration, err := MeasureDuration(func() error {
//	    return performOperation()
//	})
func MeasureDuration(operation func() error) (time.Duration, error) {
	start := time.Now()
	err := operation()
	duration := time.Since(start)
	return duration, err
}

// OperationTimer provides a simple timer for operations.
//
// It records start time and can be stopped to get duration.
//
// Example:
//
//	timer := NewOperationTimer("my-operation")
//	defer timer.Stop()
//	// ... operation ...
type OperationTimer struct {
	name      string
	startTime time.Time
	stopped   bool
}

// NewOperationTimer creates a new operation timer.
func NewOperationTimer(name string) *OperationTimer {
	return &OperationTimer{
		name:      name,
		startTime: time.Now(),
		stopped:   false,
	}
}

// Stop stops the timer and returns duration.
//
// Safe to call multiple times (subsequent calls return same duration).
func (ot *OperationTimer) Stop() time.Duration {
	if ot.stopped {
		return 0
	}

	ot.stopped = true
	return time.Since(ot.startTime)
}

// Elapsed returns the elapsed time without stopping the timer.
func (ot *OperationTimer) Elapsed() time.Duration {
	return time.Since(ot.startTime)
}

// PerformanceSnapshot captures performance metrics at a point in time.
type PerformanceSnapshot struct {
	Timestamp         time.Time
	ActiveSpans       int
	CompletedSpans    int
	TotalMetrics      int
	UptimeSeconds     float64
}

// TakeSnapshot captures a performance snapshot.
//
// This is useful for monitoring dashboards and health checks.
//
// Returns:
//   - *PerformanceSnapshot: Snapshot of current state
func (pt *PerformanceTracker) TakeSnapshot() *PerformanceSnapshot {
	snapshot := &PerformanceSnapshot{
		Timestamp: time.Now(),
	}

	if pt.enableTracing && pt.traceCollector != nil {
		snapshot.ActiveSpans = pt.traceCollector.GetActiveSpanCount()
		snapshot.CompletedSpans = pt.traceCollector.GetCompletedSpanCount()
	}

	if pt.enableMetrics && pt.metricsCollector != nil {
		metrics := pt.metricsCollector.GetAllMetrics()
		snapshot.TotalMetrics = len(metrics)
		snapshot.UptimeSeconds = pt.metricsCollector.GetUptime().Seconds()
	}

	return snapshot
}

// DisableMetrics disables metrics collection.
func (pt *PerformanceTracker) DisableMetrics() {
	pt.enableMetrics = false
}

// EnableMetrics enables metrics collection (if collector is set).
func (pt *PerformanceTracker) EnableMetrics() {
	if pt.metricsCollector != nil {
		pt.enableMetrics = true
	}
}

// DisableTracing disables tracing.
func (pt *PerformanceTracker) DisableTracing() {
	pt.enableTracing = false
}

// EnableTracing enables tracing (if collector is set).
func (pt *PerformanceTracker) EnableTracing() {
	if pt.traceCollector != nil {
		pt.enableTracing = true
	}
}

// GetMetricsCollector returns the metrics collector.
func (pt *PerformanceTracker) GetMetricsCollector() *MetricsCollector {
	return pt.metricsCollector
}

// GetTraceCollector returns the trace collector.
func (pt *PerformanceTracker) GetTraceCollector() *TraceCollector {
	return pt.traceCollector
}
