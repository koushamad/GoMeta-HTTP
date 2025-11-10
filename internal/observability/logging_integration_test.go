package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// ================================================================================
// Logging Integration Tests
// ================================================================================

// TestNewObservableLogger verifies logger creation.
func TestNewObservableLogger(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metrics, traces)

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, tracker)

	if obsLogger == nil {
		t.Fatal("logger is nil")
	}
	if obsLogger.handler != handler {
		t.Error("handler not set correctly")
	}
	if obsLogger.tracker != tracker {
		t.Error("tracker not set correctly")
	}
	if obsLogger.metrics != metrics {
		t.Error("metrics not set correctly")
	}
}

// TestNewObservableLoggerNilTracker verifies nil tracker is handled.
func TestNewObservableLoggerNilTracker(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	if obsLogger == nil {
		t.Fatal("logger is nil")
	}
	if obsLogger.tracker != nil {
		t.Error("tracker should be nil")
	}
	if obsLogger.metrics != nil {
		t.Error("metrics should be nil when tracker is nil")
	}
}

// TestInfoContextWithoutTrace verifies logging without trace context.
func TestInfoContextWithoutTrace(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	ctx := context.Background()
	obsLogger.InfoContext(ctx, "test message", "key", "value")

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Error("message not logged")
	}
	if !strings.Contains(output, "\"key\":\"value\"") {
		t.Error("key-value pair not logged")
	}
}

// TestInfoContextWithTrace verifies trace ID injection.
func TestInfoContextWithTrace(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	ctx := WithTraceContext(context.Background(), "trace123", "span456")
	obsLogger.InfoContext(ctx, "test message", "key", "value")

	output := buf.String()
	if !strings.Contains(output, "trace123") {
		t.Error("trace ID not injected")
	}
	if !strings.Contains(output, "span456") {
		t.Error("span ID not injected")
	}
	if !strings.Contains(output, "test message") {
		t.Error("message not logged")
	}
}

// TestAllLogLevels verifies all log levels work.
func TestAllLogLevels(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	obsLogger := NewObservableLogger(handler, nil)

	ctx := context.Background()

	obsLogger.DebugContext(ctx, "debug message")
	obsLogger.InfoContext(ctx, "info message")
	obsLogger.WarnContext(ctx, "warn message")
	obsLogger.ErrorContext(ctx, "error message")

	output := buf.String()

	// Check all messages are present
	if !strings.Contains(output, "debug message") {
		t.Error("debug message not logged")
	}
	if !strings.Contains(output, "info message") {
		t.Error("info message not logged")
	}
	if !strings.Contains(output, "warn message") {
		t.Error("warn message not logged")
	}
	if !strings.Contains(output, "error message") {
		t.Error("error message not logged")
	}
}

// TestLogMetricsCollection verifies log metrics are collected.
func TestLogMetricsCollection(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metrics, traces)

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, tracker)

	ctx := context.Background()

	// Log at different levels
	obsLogger.DebugContext(ctx, "debug")
	obsLogger.DebugContext(ctx, "debug2")
	obsLogger.InfoContext(ctx, "info")
	obsLogger.InfoContext(ctx, "info2")
	obsLogger.InfoContext(ctx, "info3")
	obsLogger.WarnContext(ctx, "warn")
	obsLogger.ErrorContext(ctx, "error")

	// Verify metrics were recorded
	logMetrics := GetLogMetrics(metrics)

	if logMetrics.DebugCount != 2 {
		t.Errorf("expected 2 debug logs, got %d", logMetrics.DebugCount)
	}
	if logMetrics.InfoCount != 3 {
		t.Errorf("expected 3 info logs, got %d", logMetrics.InfoCount)
	}
	if logMetrics.WarnCount != 1 {
		t.Errorf("expected 1 warn log, got %d", logMetrics.WarnCount)
	}
	if logMetrics.ErrorCount != 1 {
		t.Errorf("expected 1 error log, got %d", logMetrics.ErrorCount)
	}
	if logMetrics.TotalCount != 7 {
		t.Errorf("expected 7 total logs, got %d", logMetrics.TotalCount)
	}
}

// TestLogMetricsWithNilCollector verifies nil metrics is safe.
func TestLogMetricsWithNilCollector(t *testing.T) {
	logMetrics := GetLogMetrics(nil)

	if logMetrics == nil {
		t.Fatal("logMetrics is nil")
	}
	if logMetrics.TotalCount != 0 {
		t.Error("expected zero metrics")
	}
}

// TestLogHistory verifies log history collection.
func TestLogHistory(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	obsLogger.EnableHistory(10)

	ctx := WithTraceContext(context.Background(), "trace123", "span456")

	obsLogger.InfoContext(ctx, "message 1", "key1", "value1")
	obsLogger.WarnContext(ctx, "message 2", "key2", "value2")
	obsLogger.ErrorContext(ctx, "message 3", "key3", "value3")

	history := obsLogger.GetHistory()

	if len(history) != 3 {
		t.Fatalf("expected 3 history entries, got %d", len(history))
	}

	// Verify first entry
	if history[0].Level != LogLevelInfo {
		t.Errorf("expected Info level, got %s", history[0].Level)
	}
	if history[0].Message != "message 1" {
		t.Errorf("expected 'message 1', got '%s'", history[0].Message)
	}
	if history[0].TraceID != "trace123" {
		t.Errorf("expected trace123, got %s", history[0].TraceID)
	}
	if history[0].SpanID != "span456" {
		t.Errorf("expected span456, got %s", history[0].SpanID)
	}
	if history[0].Fields["key1"] != "value1" {
		t.Error("field not stored correctly")
	}

	// Verify second entry
	if history[1].Level != LogLevelWarn {
		t.Errorf("expected Warn level, got %s", history[1].Level)
	}

	// Verify third entry
	if history[2].Level != LogLevelError {
		t.Errorf("expected Error level, got %s", history[2].Level)
	}
}

// TestLogHistoryMaxSize verifies history size limit.
func TestLogHistoryMaxSize(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	obsLogger.EnableHistory(5) // Limit to 5 entries

	ctx := context.Background()

	// Log 10 messages
	for i := 0; i < 10; i++ {
		obsLogger.InfoContext(ctx, "message", "index", i)
	}

	history := obsLogger.GetHistory()

	// Should only retain last 5
	if len(history) != 5 {
		t.Fatalf("expected 5 history entries (max), got %d", len(history))
	}

	// Verify it's the last 5 (indices 5-9)
	if history[0].Fields["index"].(int) != 5 {
		t.Error("history should contain last 5 entries")
	}
}

// TestLogHistoryDisabled verifies history can be disabled.
func TestLogHistoryDisabled(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	// History disabled by default
	ctx := context.Background()
	obsLogger.InfoContext(ctx, "message 1")

	history := obsLogger.GetHistory()
	if len(history) != 0 {
		t.Error("history should be empty when disabled")
	}

	// Enable then disable
	obsLogger.EnableHistory(10)
	obsLogger.InfoContext(ctx, "message 2")

	history = obsLogger.GetHistory()
	if len(history) != 1 {
		t.Error("history should have 1 entry")
	}

	obsLogger.DisableHistory()
	obsLogger.InfoContext(ctx, "message 3")

	history = obsLogger.GetHistory()
	// Should still have 1 entry (new one not added)
	if len(history) != 1 {
		t.Error("history should not grow when disabled")
	}
}

// TestClearHistory verifies history can be cleared.
func TestClearHistory(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	obsLogger.EnableHistory(10)

	ctx := context.Background()
	obsLogger.InfoContext(ctx, "message 1")
	obsLogger.InfoContext(ctx, "message 2")

	history := obsLogger.GetHistory()
	if len(history) != 2 {
		t.Fatal("expected 2 history entries")
	}

	obsLogger.ClearHistory()

	history = obsLogger.GetHistory()
	if len(history) != 0 {
		t.Error("history should be empty after clear")
	}
}

// TestWithTraceContext verifies trace context injection.
func TestWithTraceContext(t *testing.T) {
	ctx := context.Background()

	// Add trace context
	ctx = WithTraceContext(ctx, "trace_abc", "span_xyz")

	// Extract trace ID
	traceID := GetTraceIDFromContext(ctx)
	if traceID != "trace_abc" {
		t.Errorf("expected 'trace_abc', got '%s'", traceID)
	}

	// Extract span ID
	spanID := GetSpanIDFromContext(ctx)
	if spanID != "span_xyz" {
		t.Errorf("expected 'span_xyz', got '%s'", spanID)
	}
}

// TestGetTraceIDFromNilContext verifies nil context handling.
func TestGetTraceIDFromNilContext(t *testing.T) {
	traceID := GetTraceIDFromContext(nil)
	if traceID != "" {
		t.Error("expected empty trace ID for nil context")
	}

	spanID := GetSpanIDFromContext(nil)
	if spanID != "" {
		t.Error("expected empty span ID for nil context")
	}
}

// TestGetTraceIDFromEmptyContext verifies empty context handling.
func TestGetTraceIDFromEmptyContext(t *testing.T) {
	ctx := context.Background()

	traceID := GetTraceIDFromContext(ctx)
	if traceID != "" {
		t.Error("expected empty trace ID for empty context")
	}

	spanID := GetSpanIDFromContext(ctx)
	if spanID != "" {
		t.Error("expected empty span ID for empty context")
	}
}

// TestLogEntryJSONSerialization verifies log entry can be serialized.
func TestLogEntryJSONSerialization(t *testing.T) {
	entry := &LogEntry{
		Timestamp: time.Now(),
		Level:     LogLevelInfo,
		Message:   "test message",
		TraceID:   "trace123",
		SpanID:    "span456",
		Fields: map[string]interface{}{
			"key1": "value1",
			"key2": 42,
		},
	}

	data, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded LogEntry
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Message != "test message" {
		t.Error("message not preserved")
	}
	if decoded.TraceID != "trace123" {
		t.Error("trace ID not preserved")
	}
}

// TestConcurrentLogging verifies thread safety.
func TestConcurrentLogging(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metrics, traces)

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, tracker)

	obsLogger.EnableHistory(1000)

	ctx := WithTraceContext(context.Background(), "trace123", "span456")

	// Log concurrently
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				obsLogger.InfoContext(ctx, "concurrent log", "goroutine", id, "iteration", j)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify metrics
	logMetrics := GetLogMetrics(metrics)
	if logMetrics.InfoCount != 1000 {
		t.Errorf("expected 1000 info logs, got %d", logMetrics.InfoCount)
	}

	// Verify history (last 1000)
	history := obsLogger.GetHistory()
	if len(history) != 1000 {
		t.Errorf("expected 1000 history entries, got %d", len(history))
	}
}

// TestIntegrationWithPerformanceTracker verifies full integration.
func TestIntegrationWithPerformanceTracker(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metrics, traces)

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, tracker)

	obsLogger.EnableHistory(100)

	// Create a traced operation
	ctx := context.Background()
	err := tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
		func(ctx context.Context, span *Span) error {
			// Extract trace context from span
			if span != nil {
				ctx = WithTraceContext(ctx, span.TraceID, span.SpanID)
			}

			// Log within the operation
			obsLogger.InfoContext(ctx, "operation started")
			time.Sleep(10 * time.Millisecond)
			obsLogger.InfoContext(ctx, "operation completed")

			return nil
		})

	if err != nil {
		t.Fatalf("TrackOperation failed: %v", err)
	}

	// Verify logs were created
	logMetrics := GetLogMetrics(metrics)
	if logMetrics.InfoCount != 2 {
		t.Errorf("expected 2 info logs, got %d", logMetrics.InfoCount)
	}

	// Verify history contains trace information
	history := obsLogger.GetHistory()
	if len(history) != 2 {
		t.Fatalf("expected 2 history entries, got %d", len(history))
	}

	for _, entry := range history {
		if entry.TraceID == "" {
			t.Error("log entry should have trace ID")
		}
		if entry.SpanID == "" {
			t.Error("log entry should have span ID")
		}
	}

	// Verify traces were created
	completedSpans := traces.GetCompletedSpanCount()
	if completedSpans != 1 {
		t.Errorf("expected 1 completed span, got %d", completedSpans)
	}
}

// Benchmark logging with trace context
func BenchmarkInfoContextWithTrace(b *testing.B) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	ctx := WithTraceContext(context.Background(), "trace123", "span456")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		obsLogger.InfoContext(ctx, "benchmark message", "key", "value")
	}
}

// Benchmark logging without trace context
func BenchmarkInfoContextWithoutTrace(b *testing.B) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		obsLogger.InfoContext(ctx, "benchmark message", "key", "value")
	}
}
