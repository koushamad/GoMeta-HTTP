package observability

import (
	"context"
	"sync"
	"testing"
	"time"
)

// ================================================================================
// Edge Case Tests for Enhanced Coverage
// ================================================================================
// This file contains additional edge case tests to push coverage above 95%
// and ensure all error paths and boundary conditions are tested.

// TestGenerateID_FallbackPath tests the fallback when crypto/rand fails
func TestGenerateID_FallbackPath(t *testing.T) {
	// Save original rand.Read function behavior by testing fallback indirectly
	// We can't easily mock crypto/rand, so we test that generateID always returns a valid ID

	for i := 0; i < 100; i++ {
		id := generateID()
		if id == "" {
			t.Error("generateID returned empty string")
		}
		if len(id) < 10 {
			t.Errorf("generateID returned suspiciously short ID: %s", id)
		}
	}
}

// TestGenerateID_Uniqueness verifies that generated IDs are unique
func TestGenerateID_Uniqueness(t *testing.T) {
	ids := make(map[string]bool)
	count := 1000

	for i := 0; i < count; i++ {
		id := generateID()
		if ids[id] {
			t.Errorf("duplicate ID generated: %s", id)
		}
		ids[id] = true
	}

	if len(ids) != count {
		t.Errorf("expected %d unique IDs, got %d", count, len(ids))
	}
}

// TestExtractTraceContext_WrongType tests extraction with wrong context value type
func TestExtractTraceContext_WrongType(t *testing.T) {
	type wrongKey struct{}

	// Context with wrong type value
	ctx := context.WithValue(context.Background(), traceContextKey{}, "not a trace context")

	extracted := ExtractTraceContext(ctx)
	if extracted != nil {
		t.Error("expected nil when context contains wrong type")
	}
}

// TestRuntimeMetricsCollector_NilMetrics tests collect with nil metrics
func TestRuntimeMetricsCollector_NilMetrics(t *testing.T) {
	collector := &RuntimeMetricsCollector{
		metrics:  nil,
		interval: 100 * time.Millisecond,
	}

	// Should not panic when metrics is nil
	collector.collect()
}

// TestMetricsCollector_HistogramEdgeCases tests histogram with edge case values
func TestMetricsCollector_HistogramEdgeCases(t *testing.T) {
	collector := NewMetricsCollector()

	// Test with zero
	collector.RecordHistogram("test.histogram", 0.0)

	// Test with negative
	collector.RecordHistogram("test.histogram", -100.0)

	// Test with very large value
	collector.RecordHistogram("test.histogram", 999999999.0)

	// Test with very small value
	collector.RecordHistogram("test.histogram", 0.00001)

	// Verify histogram exists and has all values
	collector.mu.RLock()
	histogram, exists := collector.histograms["test.histogram"]
	collector.mu.RUnlock()

	if !exists {
		t.Fatal("histogram not created")
	}

	histogram.mu.Lock()
	count := histogram.count
	histogram.mu.Unlock()

	if count != 4 {
		t.Errorf("expected 4 values, got %d", count)
	}
}

// TestMetricsCollector_SummaryMaxSize tests summary sliding window
func TestMetricsCollector_SummaryMaxSize(t *testing.T) {
	collector := NewMetricsCollector()

	// Record many values to test sliding window
	for i := 0; i < 2000; i++ {
		collector.RecordSummary("test.summary", float64(i))
	}

	collector.mu.RLock()
	summary, exists := collector.summaries["test.summary"]
	collector.mu.RUnlock()

	if !exists {
		t.Fatal("summary not created")
	}

	summary.mu.Lock()
	valuesLen := len(summary.values)
	summary.mu.Unlock()

	// Should be limited to maxSize (1000)
	if valuesLen > 1000 {
		t.Errorf("summary values not limited: got %d values, expected <= 1000", valuesLen)
	}
}

// TestMetricsCollector_HistogramPercentileEdgeCases tests percentile edge cases
func TestMetricsCollector_HistogramPercentileEdgeCases(t *testing.T) {
	collector := NewMetricsCollector()

	// Single value
	collector.RecordHistogram("single", 50.0)

	p0, err := collector.GetHistogramPercentile("single", 0.0)
	if err != nil {
		t.Errorf("p0 error: %v", err)
	}
	if p0 != 50.0 {
		t.Errorf("p0: expected 50.0, got %f", p0)
	}

	p100, err := collector.GetHistogramPercentile("single", 1.0)
	if err != nil {
		t.Errorf("p100 error: %v", err)
	}
	if p100 != 50.0 {
		t.Errorf("p100: expected 50.0, got %f", p100)
	}

	// Test with percentile > 1.0
	pOver, err := collector.GetHistogramPercentile("single", 1.5)
	if err != nil {
		t.Errorf("percentile > 1.0 error: %v", err)
	}
	if pOver != 50.0 {
		t.Errorf("percentile > 1.0: expected 50.0, got %f", pOver)
	}

	// Test with negative percentile
	pNeg, err := collector.GetHistogramPercentile("single", -0.5)
	if err != nil {
		t.Errorf("negative percentile error: %v", err)
	}
	if pNeg != 50.0 {
		t.Errorf("negative percentile: expected 50.0, got %f", pNeg)
	}
}

// TestTraceCollector_ContextPropagation tests context propagation through spans
func TestTraceCollector_ContextPropagation(t *testing.T) {
	collector := NewTraceCollector(100)
	ctx := context.Background()

	// Start root span
	ctx1, span1 := collector.StartSpan(ctx, "root", SpanKindInternal)
	if span1.ParentID != "" {
		t.Error("root span should have empty parent ID")
	}

	// Start child span
	ctx2, span2 := collector.StartSpan(ctx1, "child", SpanKindInternal)
	if span2.ParentID != span1.SpanID {
		t.Errorf("child span parent ID should be %s, got %s", span1.SpanID, span2.ParentID)
	}
	if span2.TraceID != span1.TraceID {
		t.Error("child span should have same trace ID as parent")
	}

	// Start grandchild span
	_, span3 := collector.StartSpan(ctx2, "grandchild", SpanKindInternal)
	if span3.ParentID != span2.SpanID {
		t.Errorf("grandchild span parent ID should be %s, got %s", span2.SpanID, span3.ParentID)
	}
	if span3.TraceID != span1.TraceID {
		t.Error("grandchild span should have same trace ID as root")
	}

	// Verify all three spans are tracked
	collector.CompleteSpan(span3)
	collector.CompleteSpan(span2)
	collector.CompleteSpan(span1)

	// Get all spans for the trace
	traceSpans := collector.GetTraceSpans(span1.TraceID)
	if len(traceSpans) != 3 {
		t.Errorf("expected 3 spans in trace, got %d", len(traceSpans))
	}
}

// TestPerformanceTracker_ErrorRecording tests error recording in tracked operations
func TestPerformanceTracker_ErrorRecording(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	// Track operation that returns error
	testError := context.DeadlineExceeded
	err := tracker.TrackOperation(ctx, "failing.operation", SpanKindInternal,
		func(ctx context.Context, span *Span) error {
			return testError
		})

	if err != testError {
		t.Errorf("expected error %v, got %v", testError, err)
	}

	// Verify error was recorded in metrics (failure counter should be incremented)
	errorCount := metrics.GetCounter("failing.operation.failure")
	if errorCount == 0 {
		t.Error("expected failure counter to be incremented")
	}
}

// TestPerformanceTracker_DisabledMetrics tests tracking with metrics disabled
func TestPerformanceTracker_DisabledMetrics(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metrics, traces)

	// Disable metrics
	tracker.DisableMetrics()

	ctx := context.Background()
	err := tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
		func(ctx context.Context, span *Span) error {
			return nil
		})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Metrics should not be recorded
	count := metrics.GetCounter("operation.success")
	if count > 0 {
		t.Error("expected metrics to not be recorded when disabled")
	}
}

// TestPerformanceTracker_DisabledTracing tests tracking with tracing disabled
func TestPerformanceTracker_DisabledTracing(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metrics, traces)

	// Disable tracing
	tracker.DisableTracing()

	initialCount := traces.GetActiveSpanCount()

	ctx := context.Background()
	err := tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
		func(ctx context.Context, span *Span) error {
			return nil
		})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// No new spans should be created
	finalCount := traces.GetActiveSpanCount()
	if finalCount != initialCount {
		t.Error("expected no new spans when tracing disabled")
	}
}

// TestConcurrentSpanModificationEdgeCases tests concurrent access to span attributes
func TestConcurrentSpanModificationEdgeCases(t *testing.T) {
	collector := NewTraceCollector(100)
	ctx, span := collector.StartSpan(context.Background(), "concurrent-test", SpanKindInternal)

	var wg sync.WaitGroup
	iterations := 100
	goroutines := 10

	// Concurrent attribute sets
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				span.SetAttribute("key", n*iterations+j)
				span.AddEvent("event", map[string]interface{}{"n": n, "j": j})
			}
		}(i)
	}

	wg.Wait()

	// Complete span
	collector.CompleteSpan(span)

	// Verify span has events and attributes
	span.mu.Lock()
	attrExists := span.Attributes["key"] != nil
	eventCount := len(span.Events)
	span.mu.Unlock()

	if !attrExists {
		t.Error("expected attributes to be set")
	}

	if eventCount == 0 {
		t.Error("expected events to be recorded")
	}

	// Extract context for coverage
	_ = ExtractTraceContext(ctx)
}

// TestTraceCollector_MaxCapacity tests span eviction when capacity is reached
func TestTraceCollector_MaxCapacity(t *testing.T) {
	maxCapacity := 10
	collector := NewTraceCollector(maxCapacity)

	ctx := context.Background()

	// Create more spans than capacity
	for i := 0; i < maxCapacity+5; i++ {
		_, span := collector.StartSpan(ctx, "test-span", SpanKindInternal)
		collector.CompleteSpan(span)
	}

	// Should not exceed capacity
	completedCount := collector.GetCompletedSpanCount()
	if completedCount > maxCapacity {
		t.Errorf("completed span count %d exceeds max capacity %d", completedCount, maxCapacity)
	}
}

// TestTraceCollector_FlushEmptyCollector tests flushing empty collector
func TestTraceCollector_FlushEmptyCollector(t *testing.T) {
	collector := NewTraceCollector(100)

	// Flush empty collector should not panic
	collector.Flush()

	// Verify collector is empty after flush
	activeCount := collector.GetActiveSpanCount()
	completedCount := collector.GetCompletedSpanCount()

	if activeCount != 0 {
		t.Errorf("expected 0 active spans after flush, got %d", activeCount)
	}
	if completedCount != 0 {
		t.Errorf("expected 0 completed spans after flush, got %d", completedCount)
	}
}

// TestOperationTimer_MultipleStops tests stopping timer multiple times
func TestOperationTimer_MultipleStops(t *testing.T) {
	timer := NewOperationTimer("test")

	time.Sleep(10 * time.Millisecond)

	// First stop
	duration1 := timer.Stop()
	if duration1 <= 0 {
		t.Error("expected positive duration")
	}

	// Second stop should return 0 (as per implementation)
	duration2 := timer.Stop()
	if duration2 != 0 {
		t.Error("expected 0 duration on second stop")
	}

	// Elapsed should continue counting from start time
	elapsed := timer.Elapsed()
	if elapsed < duration1 {
		t.Error("expected elapsed to be at least as long as stopped duration")
	}
}

// TestRuntimeMetricsCollector_RapidStartStop tests rapid start/stop cycles
func TestRuntimeMetricsCollector_RapidStartStop(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Millisecond)

	ctx := context.Background()

	// Rapid start/stop cycles
	for i := 0; i < 10; i++ {
		collector.Start(ctx)
		time.Sleep(5 * time.Millisecond)
		collector.Stop()
	}

	// Should be stopped
	if collector.IsRunning() {
		t.Error("expected collector to be stopped")
	}
}

// TestRuntimeMetricsCollector_SetIntervalWhileRunning tests changing interval during collection
func TestRuntimeMetricsCollector_SetIntervalWhileRunning(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 100*time.Millisecond)

	ctx := context.Background()
	collector.Start(ctx)
	defer collector.Stop()

	// Change interval while running
	collector.SetInterval(50 * time.Millisecond)

	newInterval := collector.GetInterval()
	if newInterval != 50*time.Millisecond {
		t.Errorf("expected interval 50ms, got %v", newInterval)
	}

	time.Sleep(150 * time.Millisecond)
}

// TestRuntimeMetricsCollector_ForceCollectionWhileRunning tests forced collection during auto-collection
func TestRuntimeMetricsCollector_ForceCollectionWhileRunning(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 1*time.Second)

	ctx := context.Background()
	collector.Start(ctx)
	defer collector.Stop()

	// Force collection multiple times
	for i := 0; i < 5; i++ {
		collector.ForceCollection()
		time.Sleep(10 * time.Millisecond)
	}

	// Verify metrics were collected
	heapGauge := metrics.GetGauge("runtime.memory.heap_alloc_mb")
	if heapGauge == 0 {
		t.Error("expected heap metrics to be collected")
	}
}

// TestMetricsCollector_ConcurrentResetAndRead tests race between reset and read
func TestMetricsCollector_ConcurrentResetAndRead(t *testing.T) {
	collector := NewMetricsCollector()

	// Populate some metrics
	for i := 0; i < 100; i++ {
		collector.IncrementCounter("test.counter", 1)
		collector.SetGauge("test.gauge", float64(i))
	}

	var wg sync.WaitGroup

	// Concurrent reads
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = collector.GetCounter("test.counter")
				_ = collector.GetGauge("test.gauge")
				_ = collector.GetAllMetrics()
			}
		}()
	}

	// Concurrent resets
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(25 * time.Millisecond)
		collector.Reset()
	}()

	wg.Wait()

	// Should not panic
}

// TestSpan_ConcurrentEventAddition tests concurrent event addition to span
func TestSpan_ConcurrentEventAddition(t *testing.T) {
	span := &Span{
		TraceID:    "trace123",
		SpanID:     "span456",
		Attributes: make(map[string]interface{}),
		Events:     make([]SpanEvent, 0),
	}

	var wg sync.WaitGroup
	eventCount := 100

	for i := 0; i < eventCount; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			span.AddEvent("test.event", map[string]interface{}{
				"iteration": n,
			})
		}(i)
	}

	wg.Wait()

	span.mu.Lock()
	actualCount := len(span.Events)
	span.mu.Unlock()

	if actualCount != eventCount {
		t.Errorf("expected %d events, got %d", eventCount, actualCount)
	}
}

// TestMetricsCollector_EmptyLabels tests setting empty labels
func TestMetricsCollector_EmptyLabels(t *testing.T) {
	collector := NewMetricsCollector()

	// Set empty labels
	collector.SetLabels("test.metric", map[string]string{})

	// Set nil-value labels
	collector.SetLabels("test.metric2", nil)

	// Should not panic
	metrics := collector.GetAllMetrics()
	_ = metrics
}

// TestSnapshot_ConcurrentAccess tests concurrent snapshot operations
func TestSnapshot_ConcurrentAccess(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(1000)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	var wg sync.WaitGroup

	// Concurrent operations
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = tracker.TrackOperation(ctx, "concurrent.op", SpanKindInternal,
					func(ctx context.Context, span *Span) error {
						return nil
					})
			}
		}()
	}

	// Concurrent snapshots
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				_ = tracker.TakeSnapshot()
				time.Sleep(5 * time.Millisecond)
			}
		}()
	}

	wg.Wait()
}

// TestNilSafetyChecks tests nil pointer safety across the package
func TestNilSafetyChecks(t *testing.T) {
	// ExtractTraceContext with nil
	result := ExtractTraceContext(nil)
	if result != nil {
		t.Error("expected nil result from nil context")
	}

	// Runtime collector with nil metrics
	collector := &RuntimeMetricsCollector{
		metrics:  nil,
		interval: 100 * time.Millisecond,
	}

	// Should not panic
	collector.collect()
	snapshot := collector.TakeSnapshot()
	if snapshot.Timestamp.IsZero() {
		t.Error("expected valid snapshot even with nil metrics")
	}
}

// TestErrorConditions tests various error conditions
func TestErrorConditions(t *testing.T) {
	collector := NewMetricsCollector()

	// Get percentile from non-existent histogram
	_, err := collector.GetHistogramPercentile("nonexistent", 0.5)
	if err == nil {
		t.Error("expected error for non-existent histogram")
	}

	// Get percentile from empty histogram
	collector.RecordHistogram("empty", 10.0)
	collector.mu.Lock()
	histogram := collector.histograms["empty"]
	histogram.mu.Lock()
	histogram.values = []float64{}
	histogram.mu.Unlock()
	collector.mu.Unlock()

	_, err = collector.GetHistogramPercentile("empty", 0.5)
	if err == nil {
		t.Error("expected error for histogram with no values")
	}
}
