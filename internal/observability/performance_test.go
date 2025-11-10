package observability

import (
	"context"
	"errors"
	"testing"
	"time"
)

// ================================================================================
// Performance Tracker Tests
// ================================================================================

// TestNewPerformanceTracker verifies tracker creation
func TestNewPerformanceTracker(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)

	// With both metrics and tracing
	tracker := NewPerformanceTracker(metrics, traces)
	if tracker == nil {
		t.Fatal("tracker is nil")
	}
	if !tracker.enableMetrics {
		t.Error("metrics should be enabled")
	}
	if !tracker.enableTracing {
		t.Error("tracing should be enabled")
	}

	// With only metrics
	tracker2 := NewPerformanceTracker(metrics, nil)
	if !tracker2.enableMetrics {
		t.Error("metrics should be enabled")
	}
	if tracker2.enableTracing {
		t.Error("tracing should be disabled")
	}

	// With only tracing
	tracker3 := NewPerformanceTracker(nil, traces)
	if tracker3.enableMetrics {
		t.Error("metrics should be disabled")
	}
	if !tracker3.enableTracing {
		t.Error("tracing should be enabled")
	}

	// With neither
	tracker4 := NewPerformanceTracker(nil, nil)
	if tracker4.enableMetrics {
		t.Error("metrics should be disabled")
	}
	if tracker4.enableTracing {
		t.Error("tracing should be disabled")
	}
}

// TestTrackOperation_Success verifies successful operation tracking
func TestTrackOperation_Success(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()
	executed := false

	err := tracker.TrackOperation(ctx, "test.operation", SpanKindInternal, func(ctx context.Context, span *Span) error {
		executed = true

		// Verify span is provided
		if span == nil {
			t.Error("span is nil")
		}

		// Verify trace context in ctx
		traceCtx := ExtractTraceContext(ctx)
		if traceCtx == nil {
			t.Error("trace context not in context")
		}

		return nil
	})

	// Verify execution
	if !executed {
		t.Error("operation not executed")
	}
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify metrics recorded
	total := metrics.GetCounter("test.operation.total")
	if total != 1 {
		t.Errorf("expected total=1, got %d", total)
	}

	success := metrics.GetCounter("test.operation.success")
	if success != 1 {
		t.Errorf("expected success=1, got %d", success)
	}

	failure := metrics.GetCounter("test.operation.failure")
	if failure != 0 {
		t.Errorf("expected failure=0, got %d", failure)
	}

	// Verify span completed
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 completed span, got %d", traces.GetCompletedSpanCount())
	}
}

// TestTrackOperation_Failure verifies failed operation tracking
func TestTrackOperation_Failure(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()
	expectedErr := errors.New("operation failed")

	err := tracker.TrackOperation(ctx, "test.operation", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return expectedErr
	})

	// Verify error returned
	if err != expectedErr {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	// Verify metrics recorded
	total := metrics.GetCounter("test.operation.total")
	if total != 1 {
		t.Errorf("expected total=1, got %d", total)
	}

	success := metrics.GetCounter("test.operation.success")
	if success != 0 {
		t.Errorf("expected success=0, got %d", success)
	}

	failure := metrics.GetCounter("test.operation.failure")
	if failure != 1 {
		t.Errorf("expected failure=1, got %d", failure)
	}

	// Verify span has error
	spans := traces.GetAllSpans()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	if spans[0].Status != SpanStatusError {
		t.Errorf("expected error status, got %s", spans[0].Status)
	}
	if spans[0].Error != "operation failed" {
		t.Errorf("error message incorrect: %s", spans[0].Error)
	}
}

// TestTrackOperation_MetricsOnly verifies tracking with only metrics
func TestTrackOperation_MetricsOnly(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	ctx := context.Background()

	err := tracker.TrackOperation(ctx, "test.operation", SpanKindInternal, func(ctx context.Context, span *Span) error {
		// Span should be nil when tracing disabled
		if span != nil {
			t.Error("span should be nil")
		}
		return nil
	})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify metrics recorded
	total := metrics.GetCounter("test.operation.total")
	if total != 1 {
		t.Errorf("expected total=1, got %d", total)
	}
}

// TestTrackOperation_TracingOnly verifies tracking with only tracing
func TestTrackOperation_TracingOnly(t *testing.T) {
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(nil, traces)

	ctx := context.Background()

	err := tracker.TrackOperation(ctx, "test.operation", SpanKindInternal, func(ctx context.Context, span *Span) error {
		// Span should be provided when tracing enabled
		if span == nil {
			t.Error("span is nil")
		}
		return nil
	})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify span completed
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 completed span, got %d", traces.GetCompletedSpanCount())
	}
}

// TestTrackModuleExecution verifies module execution tracking
func TestTrackModuleExecution(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()
	phases := []string{"init", "process", "shutdown"}

	for _, phase := range phases {
		err := tracker.TrackModuleExecution(ctx, "test-module", phase, func(ctx context.Context, span *Span) error {
			// Verify span has module attributes
			if span == nil {
				t.Error("span is nil")
				return nil
			}

			if span.Attributes["module.name"] != "test-module" {
				t.Error("module.name attribute not set")
			}
			if span.Attributes["module.phase"] != phase {
				t.Errorf("module.phase should be %s", phase)
			}

			return nil
		})

		if err != nil {
			t.Errorf("phase %s failed: %v", phase, err)
		}
	}

	// Verify 3 spans (one per phase)
	if traces.GetCompletedSpanCount() != 3 {
		t.Errorf("expected 3 spans, got %d", traces.GetCompletedSpanCount())
	}

	// Verify metrics for each phase
	for _, phase := range phases {
		metricName := "module.test-module." + phase
		total := metrics.GetCounter(metricName + ".total")
		if total != 1 {
			t.Errorf("expected %s.total=1, got %d", metricName, total)
		}
	}
}

// TestTrackPipelineStage verifies pipeline stage tracking
func TestTrackPipelineStage(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	err := tracker.TrackPipelineStage(ctx, "process", 5, func(ctx context.Context, span *Span) error {
		// Verify span has stage attributes
		if span == nil {
			t.Error("span is nil")
			return nil
		}

		if span.Attributes["pipeline.stage"] != "process" {
			t.Error("pipeline.stage attribute not set")
		}
		if span.Attributes["module.count"] != 5 {
			t.Error("module.count attribute not set")
		}

		return nil
	})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify span completed
	spans := traces.GetAllSpans()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	if spans[0].Name != "pipeline.stage.process" {
		t.Errorf("span name incorrect: %s", spans[0].Name)
	}

	// Verify metrics
	total := metrics.GetCounter("pipeline.stage.process.total")
	if total != 1 {
		t.Errorf("expected total=1, got %d", total)
	}
}

// TestTrackRuntimeExecution verifies runtime execution tracking
func TestTrackRuntimeExecution(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()
	modes := []string{"pipeline", "direct"}

	for _, mode := range modes {
		err := tracker.TrackRuntimeExecution(ctx, mode, 10, func(ctx context.Context, span *Span) error {
			// Verify span has runtime attributes
			if span == nil {
				t.Error("span is nil")
				return nil
			}

			if span.Attributes["runtime.mode"] != mode {
				t.Error("runtime.mode attribute not set")
			}
			if span.Attributes["runtime.modules"] != 10 {
				t.Error("runtime.modules attribute not set")
			}

			// Verify span kind is server
			if span.Kind != SpanKindServer {
				t.Errorf("expected server kind, got %s", span.Kind)
			}

			return nil
		})

		if err != nil {
			t.Errorf("mode %s failed: %v", mode, err)
		}
	}

	// Verify 2 spans (one per mode)
	if traces.GetCompletedSpanCount() != 2 {
		t.Errorf("expected 2 spans, got %d", traces.GetCompletedSpanCount())
	}
}

// TestEnableDisableMetrics verifies metrics enable/disable
func TestEnableDisableMetrics(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	// Initially enabled
	if !tracker.enableMetrics {
		t.Error("metrics should be enabled initially")
	}

	// Disable
	tracker.DisableMetrics()
	if tracker.enableMetrics {
		t.Error("metrics should be disabled")
	}

	// Track operation - should not record metrics
	ctx := context.Background()
	tracker.TrackOperation(ctx, "test", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return nil
	})

	// Verify no metrics
	total := metrics.GetCounter("test.total")
	if total != 0 {
		t.Error("metrics should not be recorded when disabled")
	}

	// Re-enable
	tracker.EnableMetrics()
	if !tracker.enableMetrics {
		t.Error("metrics should be enabled")
	}

	// Track operation - should record metrics
	tracker.TrackOperation(ctx, "test2", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return nil
	})

	total = metrics.GetCounter("test2.total")
	if total != 1 {
		t.Error("metrics should be recorded when enabled")
	}
}

// TestEnableDisableTracing verifies tracing enable/disable
func TestEnableDisableTracing(t *testing.T) {
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(nil, traces)

	// Initially enabled
	if !tracker.enableTracing {
		t.Error("tracing should be enabled initially")
	}

	// Disable
	tracker.DisableTracing()
	if tracker.enableTracing {
		t.Error("tracing should be disabled")
	}

	// Track operation - should not create span
	ctx := context.Background()
	tracker.TrackOperation(ctx, "test", SpanKindInternal, func(ctx context.Context, span *Span) error {
		if span != nil {
			t.Error("span should be nil when tracing disabled")
		}
		return nil
	})

	// Verify no spans
	if traces.GetCompletedSpanCount() != 0 {
		t.Error("spans should not be created when disabled")
	}

	// Re-enable
	tracker.EnableTracing()
	if !tracker.enableTracing {
		t.Error("tracing should be enabled")
	}

	// Track operation - should create span
	tracker.TrackOperation(ctx, "test2", SpanKindInternal, func(ctx context.Context, span *Span) error {
		if span == nil {
			t.Error("span should not be nil when tracing enabled")
		}
		return nil
	})

	if traces.GetCompletedSpanCount() != 1 {
		t.Error("span should be created when enabled")
	}
}

// TestTakeSnapshot verifies performance snapshot
func TestTakeSnapshot(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Create some activity
	ctx := context.Background()
	tracker.TrackOperation(ctx, "op1", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return nil
	})

	// Take snapshot
	snapshot := tracker.TakeSnapshot()

	// Verify snapshot
	if snapshot == nil {
		t.Fatal("snapshot is nil")
	}
	if snapshot.Timestamp.IsZero() {
		t.Error("timestamp not set")
	}
	if snapshot.CompletedSpans != 1 {
		t.Errorf("expected 1 completed span, got %d", snapshot.CompletedSpans)
	}
	if snapshot.TotalMetrics == 0 {
		t.Error("expected some metrics")
	}
}

// TestGetCollectors verifies getting collectors
func TestGetCollectors(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	if tracker.GetMetricsCollector() != metrics {
		t.Error("metrics collector mismatch")
	}
	if tracker.GetTraceCollector() != traces {
		t.Error("trace collector mismatch")
	}
}

// ================================================================================
// Utility Function Tests
// ================================================================================

// TestMeasureDuration verifies duration measurement
func TestMeasureDuration(t *testing.T) {
	executed := false

	duration, err := MeasureDuration(func() error {
		executed = true
		time.Sleep(10 * time.Millisecond)
		return nil
	})

	if !executed {
		t.Error("operation not executed")
	}
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if duration < 10*time.Millisecond {
		t.Errorf("duration too short: %v", duration)
	}
}

// TestMeasureDuration_WithError verifies duration measurement with error
func TestMeasureDuration_WithError(t *testing.T) {
	expectedErr := errors.New("test error")

	duration, err := MeasureDuration(func() error {
		time.Sleep(10 * time.Millisecond)
		return expectedErr
	})

	if err != expectedErr {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}
	if duration < 10*time.Millisecond {
		t.Errorf("duration too short: %v", duration)
	}
}

// TestOperationTimer verifies operation timer
func TestOperationTimer(t *testing.T) {
	timer := NewOperationTimer("test-op")

	// Check initial state
	if timer.name != "test-op" {
		t.Error("name not set")
	}
	if timer.stopped {
		t.Error("should not be stopped initially")
	}

	// Sleep and check elapsed
	time.Sleep(10 * time.Millisecond)
	elapsed := timer.Elapsed()
	if elapsed < 10*time.Millisecond {
		t.Errorf("elapsed too short: %v", elapsed)
	}

	// Stop and verify
	duration := timer.Stop()
	if duration < 10*time.Millisecond {
		t.Errorf("duration too short: %v", duration)
	}
	if !timer.stopped {
		t.Error("timer not stopped")
	}

	// Calling Stop again should return 0
	duration2 := timer.Stop()
	if duration2 != 0 {
		t.Errorf("second Stop() should return 0, got %v", duration2)
	}
}

// TestOperationTimer_DeferPattern verifies defer pattern
func TestOperationTimer_DeferPattern(t *testing.T) {
	var duration time.Duration

	func() {
		timer := NewOperationTimer("test")
		defer func() { duration = timer.Stop() }()

		time.Sleep(10 * time.Millisecond)
	}()

	if duration < 10*time.Millisecond {
		t.Errorf("duration too short: %v", duration)
	}
}

// ================================================================================
// Integration Tests
// ================================================================================

// TestFullTrackingWorkflow verifies complete tracking workflow
func TestFullTrackingWorkflow(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	// Simulate runtime execution with nested operations
	err := tracker.TrackRuntimeExecution(ctx, "pipeline", 3, func(ctx context.Context, runtimeSpan *Span) error {
		// Track pipeline stage
		return tracker.TrackPipelineStage(ctx, "process", 3, func(ctx context.Context, stageSpan *Span) error {
			// Track module executions
			for i := 1; i <= 3; i++ {
				moduleName := "module-" + string(rune('0'+i))
				err := tracker.TrackModuleExecution(ctx, moduleName, "process", func(ctx context.Context, moduleSpan *Span) error {
					// Simulate work
					time.Sleep(1 * time.Millisecond)
					return nil
				})
				if err != nil {
					return err
				}
			}
			return nil
		})
	})

	if err != nil {
		t.Fatalf("workflow failed: %v", err)
	}

	// Verify spans created (1 runtime + 1 stage + 3 modules = 5)
	completedSpans := traces.GetCompletedSpanCount()
	if completedSpans != 5 {
		t.Errorf("expected 5 spans, got %d", completedSpans)
	}

	// Verify all spans in same trace
	spans := traces.GetAllSpans()
	traceID := spans[0].TraceID
	for _, span := range spans {
		if span.TraceID != traceID {
			t.Error("spans should all have same trace ID")
		}
	}

	// Verify metrics recorded for all operations
	runtimeTotal := metrics.GetCounter("runtime.execute.pipeline.total")
	if runtimeTotal != 1 {
		t.Errorf("expected runtime total=1, got %d", runtimeTotal)
	}

	stageTotal := metrics.GetCounter("pipeline.stage.process.total")
	if stageTotal != 1 {
		t.Errorf("expected stage total=1, got %d", stageTotal)
	}
}
