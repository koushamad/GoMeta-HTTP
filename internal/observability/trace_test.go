package observability

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// ================================================================================
// Trace Context Tests
// ================================================================================

// TestInjectExtractTraceContext verifies trace context injection and extraction
func TestInjectExtractTraceContext(t *testing.T) {
	ctx := context.Background()

	// Create trace context
	traceCtx := &TraceContext{
		TraceID:  "trace123",
		SpanID:   "span456",
		ParentID: "parent789",
		Sampled:  true,
	}

	// Inject
	newCtx := InjectTraceContext(ctx, traceCtx)

	// Extract
	extracted := ExtractTraceContext(newCtx)

	// Verify
	if extracted == nil {
		t.Fatal("extracted trace context is nil")
	}
	if extracted.TraceID != "trace123" {
		t.Errorf("expected TraceID trace123, got %s", extracted.TraceID)
	}
	if extracted.SpanID != "span456" {
		t.Errorf("expected SpanID span456, got %s", extracted.SpanID)
	}
	if extracted.ParentID != "parent789" {
		t.Errorf("expected ParentID parent789, got %s", extracted.ParentID)
	}
	if !extracted.Sampled {
		t.Error("expected Sampled true")
	}
}

// TestExtractTraceContext_Nil verifies extraction from nil context
func TestExtractTraceContext_Nil(t *testing.T) {
	extracted := ExtractTraceContext(nil)
	if extracted != nil {
		t.Error("expected nil from nil context")
	}
}

// TestExtractTraceContext_NotPresent verifies extraction when not present
func TestExtractTraceContext_NotPresent(t *testing.T) {
	ctx := context.Background()
	extracted := ExtractTraceContext(ctx)
	if extracted != nil {
		t.Error("expected nil when trace context not present")
	}
}

// ================================================================================
// Span Tests
// ================================================================================

// TestStartSpan_NewTrace verifies starting a new trace
func TestStartSpan_NewTrace(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	// Start span
	newCtx, span := collector.StartSpan(ctx, "test-span", SpanKindInternal)

	// Verify span
	if span == nil {
		t.Fatal("span is nil")
	}
	if span.Name != "test-span" {
		t.Errorf("expected name test-span, got %s", span.Name)
	}
	if span.Kind != SpanKindInternal {
		t.Errorf("expected kind internal, got %s", span.Kind)
	}
	if span.TraceID == "" {
		t.Error("TraceID is empty")
	}
	if span.SpanID == "" {
		t.Error("SpanID is empty")
	}
	if span.ParentID != "" {
		t.Error("ParentID should be empty for root span")
	}
	if span.StartTime.IsZero() {
		t.Error("StartTime is zero")
	}

	// Verify context
	extracted := ExtractTraceContext(newCtx)
	if extracted == nil {
		t.Fatal("trace context not in new context")
	}
	if extracted.TraceID != span.TraceID {
		t.Error("TraceID mismatch")
	}
	if extracted.SpanID != span.SpanID {
		t.Error("SpanID mismatch")
	}

	// Verify in collector
	if collector.GetActiveSpanCount() != 1 {
		t.Errorf("expected 1 active span, got %d", collector.GetActiveSpanCount())
	}
}

// TestStartSpan_ChildSpan verifies starting a child span
func TestStartSpan_ChildSpan(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	// Start parent span
	parentCtx, parentSpan := collector.StartSpan(ctx, "parent", SpanKindInternal)

	// Start child span
	_, childSpan := collector.StartSpan(parentCtx, "child", SpanKindInternal)

	// Verify child has same trace ID
	if childSpan.TraceID != parentSpan.TraceID {
		t.Error("child should have same TraceID as parent")
	}

	// Verify child has different span ID
	if childSpan.SpanID == parentSpan.SpanID {
		t.Error("child should have different SpanID")
	}

	// Verify parent relationship
	if childSpan.ParentID != parentSpan.SpanID {
		t.Errorf("child ParentID should be parent SpanID, got %s", childSpan.ParentID)
	}

	// Verify 2 active spans
	if collector.GetActiveSpanCount() != 2 {
		t.Errorf("expected 2 active spans, got %d", collector.GetActiveSpanCount())
	}
}

// TestSpan_End verifies span ending
func TestSpan_End(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)

	// Sleep to get measurable duration
	time.Sleep(10 * time.Millisecond)

	// End span
	span.End()

	// Verify end time set
	if span.EndTime.IsZero() {
		t.Error("EndTime not set")
	}

	// Verify duration calculated
	if span.Duration == 0 {
		t.Error("Duration not calculated")
	}
	if span.Duration < 10*time.Millisecond {
		t.Errorf("Duration too short: %v", span.Duration)
	}

	// Verify default status set
	if span.Status != SpanStatusOK {
		t.Errorf("expected status OK, got %s", span.Status)
	}

	// Calling End again should be safe
	endTime1 := span.EndTime
	span.End()
	if span.EndTime != endTime1 {
		t.Error("EndTime changed on second End() call")
	}
}

// TestSpan_SetAttribute verifies setting attributes
func TestSpan_SetAttribute(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)

	// Set attributes
	span.SetAttribute("key1", "value1")
	span.SetAttribute("key2", 42)
	span.SetAttribute("key3", true)

	// Verify
	if span.Attributes["key1"] != "value1" {
		t.Error("key1 not set")
	}
	if span.Attributes["key2"] != 42 {
		t.Error("key2 not set")
	}
	if span.Attributes["key3"] != true {
		t.Error("key3 not set")
	}
}

// TestSpan_SetAttributes verifies setting multiple attributes
func TestSpan_SetAttributes(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)

	// Set attributes
	attrs := map[string]interface{}{
		"module": "parser",
		"phase":  "init",
		"count":  10,
	}
	span.SetAttributes(attrs)

	// Verify
	if span.Attributes["module"] != "parser" {
		t.Error("module not set")
	}
	if span.Attributes["phase"] != "init" {
		t.Error("phase not set")
	}
	if span.Attributes["count"] != 10 {
		t.Error("count not set")
	}
}

// TestSpan_AddEvent verifies adding events
func TestSpan_AddEvent(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)

	// Add events
	span.AddEvent("cache_hit", map[string]interface{}{
		"key": "user:123",
	})
	span.AddEvent("validation_passed", nil)

	// Verify
	if len(span.Events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(span.Events))
	}

	event1 := span.Events[0]
	if event1.Name != "cache_hit" {
		t.Error("event1 name incorrect")
	}
	if event1.Attributes["key"] != "user:123" {
		t.Error("event1 attributes incorrect")
	}
	if event1.Timestamp.IsZero() {
		t.Error("event1 timestamp not set")
	}

	event2 := span.Events[1]
	if event2.Name != "validation_passed" {
		t.Error("event2 name incorrect")
	}
}

// TestSpan_SetStatus verifies setting status
func TestSpan_SetStatus(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)

	// Set error status
	span.SetStatus(SpanStatusError, "something went wrong")

	// Verify
	if span.Status != SpanStatusError {
		t.Errorf("expected status error, got %s", span.Status)
	}
	if span.Error != "something went wrong" {
		t.Errorf("error message incorrect: %s", span.Error)
	}
}

// TestSpan_RecordError verifies recording errors
func TestSpan_RecordError(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)

	// Record error
	err := errors.New("test error")
	span.RecordError(err)

	// Verify
	if span.Status != SpanStatusError {
		t.Error("status not set to error")
	}
	if span.Error != "test error" {
		t.Errorf("error message incorrect: %s", span.Error)
	}
	if span.Attributes["error"] != true {
		t.Error("error attribute not set")
	}
	if span.Attributes["error.message"] != "test error" {
		t.Error("error.message attribute not set")
	}

	// Recording nil error should be safe
	span.RecordError(nil)
}

// ================================================================================
// Collector Tests
// ================================================================================

// TestCompleteSpan verifies completing spans
func TestCompleteSpan(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)
	span.End()

	// Should be active
	if collector.GetActiveSpanCount() != 1 {
		t.Error("expected 1 active span")
	}
	if collector.GetCompletedSpanCount() != 0 {
		t.Error("expected 0 completed spans")
	}

	// Complete span
	collector.CompleteSpan(span)

	// Should be completed
	if collector.GetActiveSpanCount() != 0 {
		t.Error("expected 0 active spans")
	}
	if collector.GetCompletedSpanCount() != 1 {
		t.Error("expected 1 completed span")
	}
}

// TestGetSpan verifies retrieving spans
func TestGetSpan(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)

	// Get active span
	retrieved, found := collector.GetSpan(span.SpanID)
	if !found {
		t.Fatal("span not found")
	}
	if retrieved.SpanID != span.SpanID {
		t.Error("wrong span retrieved")
	}

	// Complete and get again
	span.End()
	collector.CompleteSpan(span)

	retrieved, found = collector.GetSpan(span.SpanID)
	if !found {
		t.Fatal("completed span not found")
	}
	if retrieved.SpanID != span.SpanID {
		t.Error("wrong span retrieved")
	}

	// Get non-existent span
	_, found = collector.GetSpan("nonexistent")
	if found {
		t.Error("nonexistent span found")
	}
}

// TestGetTraceSpans verifies retrieving all spans in a trace
func TestGetTraceSpans(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	// Create parent and children in same trace
	parentCtx, parent := collector.StartSpan(ctx, "parent", SpanKindInternal)
	_, child1 := collector.StartSpan(parentCtx, "child1", SpanKindInternal)
	_, child2 := collector.StartSpan(parentCtx, "child2", SpanKindInternal)

	// End and complete all
	parent.End()
	child1.End()
	child2.End()
	collector.CompleteSpan(parent)
	collector.CompleteSpan(child1)
	collector.CompleteSpan(child2)

	// Get trace spans
	spans := collector.GetTraceSpans(parent.TraceID)

	// Verify
	if len(spans) != 3 {
		t.Fatalf("expected 3 spans, got %d", len(spans))
	}

	// Verify all have same trace ID
	for _, span := range spans {
		if span.TraceID != parent.TraceID {
			t.Error("span has different TraceID")
		}
	}

	// Get non-existent trace
	spans = collector.GetTraceSpans("nonexistent")
	if len(spans) != 0 {
		t.Errorf("expected empty slice, got %d spans", len(spans))
	}
}

// TestGetAllSpans verifies retrieving all completed spans
func TestGetAllSpans(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	// Create multiple spans
	_, span1 := collector.StartSpan(ctx, "span1", SpanKindInternal)
	_, span2 := collector.StartSpan(ctx, "span2", SpanKindInternal)

	span1.End()
	span2.End()
	collector.CompleteSpan(span1)
	collector.CompleteSpan(span2)

	// Get all spans
	spans := collector.GetAllSpans()

	// Verify
	if len(spans) != 2 {
		t.Fatalf("expected 2 spans, got %d", len(spans))
	}
}

// TestMaxSpansLimit verifies max spans eviction
func TestMaxSpansLimit(t *testing.T) {
	collector := NewTraceCollector(5) // Max 5 spans
	ctx := context.Background()

	// Create 10 spans
	for i := 0; i < 10; i++ {
		_, span := collector.StartSpan(ctx, "test", SpanKindInternal)
		span.End()
		collector.CompleteSpan(span)
		time.Sleep(1 * time.Millisecond) // Ensure different timestamps
	}

	// Should only have 5 completed spans
	count := collector.GetCompletedSpanCount()
	if count != 5 {
		t.Errorf("expected 5 completed spans, got %d", count)
	}

	// Oldest spans should be evicted
	// (we can't easily verify which ones without tracking IDs)
}

// TestFlush verifies flushing all spans
func TestFlush(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	// Create spans
	_, span1 := collector.StartSpan(ctx, "span1", SpanKindInternal)
	_, _ = collector.StartSpan(ctx, "span2", SpanKindInternal)
	span1.End()
	collector.CompleteSpan(span1)

	// Verify counts
	if collector.GetActiveSpanCount() != 1 {
		t.Error("expected 1 active span")
	}
	if collector.GetCompletedSpanCount() != 1 {
		t.Error("expected 1 completed span")
	}

	// Flush
	collector.Flush()

	// Verify empty
	if collector.GetActiveSpanCount() != 0 {
		t.Error("active spans not flushed")
	}
	if collector.GetCompletedSpanCount() != 0 {
		t.Error("completed spans not flushed")
	}
}

// ================================================================================
// Concurrency Tests
// ================================================================================

// TestConcurrentSpanCreation verifies concurrent span creation
func TestConcurrentSpanCreation(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	var wg sync.WaitGroup
	spanCount := 100

	for i := 0; i < spanCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, span := collector.StartSpan(ctx, "test", SpanKindInternal)
			span.SetAttribute("test", "value")
			span.AddEvent("test_event", nil)
			span.End()
			collector.CompleteSpan(span)
		}()
	}

	wg.Wait()

	// Verify all spans completed
	if collector.GetCompletedSpanCount() != spanCount {
		t.Errorf("expected %d completed spans, got %d", spanCount, collector.GetCompletedSpanCount())
	}
}

// TestConcurrentSpanModification verifies concurrent span modification
func TestConcurrentSpanModification(t *testing.T) {
	collector := NewTraceCollector(0)
	ctx := context.Background()

	_, span := collector.StartSpan(ctx, "test", SpanKindInternal)

	var wg sync.WaitGroup

	// Concurrent attribute sets
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			span.SetAttribute("key", i)
		}(i)
	}

	// Concurrent event adds
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			span.AddEvent("event", map[string]interface{}{"i": i})
		}(i)
	}

	wg.Wait()

	// Verify no data races (test passes if no panic)
	if len(span.Events) != 50 {
		t.Errorf("expected 50 events, got %d", len(span.Events))
	}
}

// ================================================================================
// Span Kind Tests
// ================================================================================

// TestSpanKinds verifies all span kinds
func TestSpanKinds(t *testing.T) {
	kinds := []SpanKind{
		SpanKindInternal,
		SpanKindServer,
		SpanKindClient,
		SpanKindProducer,
		SpanKindConsumer,
	}

	collector := NewTraceCollector(0)
	ctx := context.Background()

	for _, kind := range kinds {
		_, span := collector.StartSpan(ctx, "test", kind)
		if span.Kind != kind {
			t.Errorf("expected kind %s, got %s", kind, span.Kind)
		}
	}
}

// ================================================================================
// ID Generation Tests
// ================================================================================

// TestGenerateID verifies ID generation produces unique IDs
func TestGenerateID(t *testing.T) {
	ids := make(map[string]bool)

	// Generate 1000 IDs
	for i := 0; i < 1000; i++ {
		id := generateID()

		if id == "" {
			t.Fatal("generated empty ID")
		}

		if ids[id] {
			t.Fatalf("duplicate ID generated: %s", id)
		}

		ids[id] = true
	}
}
