package observability

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"
)

// ================================================================================
// Log-Trace Correlation Tests
// ================================================================================

// TestNewSpanLogger verifies span logger creation.
func TestNewSpanLogger(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	span := &Span{
		TraceID: "trace123",
		SpanID:  "span456",
	}

	spanLogger := NewSpanLogger(obsLogger, span)

	if spanLogger == nil {
		t.Fatal("span logger is nil")
	}
	if spanLogger.logger != obsLogger {
		t.Error("logger not set correctly")
	}
	if spanLogger.span != span {
		t.Error("span not set correctly")
	}
}

// TestSpanLoggerInfo verifies info logging with span correlation.
func TestSpanLoggerInfo(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	span := &Span{
		TraceID: "trace123",
		SpanID:  "span456",
		Events:  make([]SpanEvent, 0),
	}

	spanLogger := NewSpanLogger(obsLogger, span)
	spanLogger.Info("test message", "key", "value")

	// Verify log was written
	output := buf.String()
	if output == "" {
		t.Error("log not written")
	}

	// Verify event was added to span
	if len(span.Events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(span.Events))
	}

	event := span.Events[0]
	if event.Name != "log.info" {
		t.Errorf("expected log.info, got %s", event.Name)
	}
	if event.Attributes["log.message"] != "test message" {
		t.Error("message not stored in event")
	}
	if event.Attributes["key"] != "value" {
		t.Error("attribute not stored in event")
	}
}

// TestSpanLoggerAllLevels verifies all log levels.
func TestSpanLoggerAllLevels(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	obsLogger := NewObservableLogger(handler, nil)

	span := &Span{
		TraceID: "trace123",
		SpanID:  "span456",
		Events:  make([]SpanEvent, 0),
	}

	spanLogger := NewSpanLogger(obsLogger, span)

	spanLogger.Debug("debug message")
	spanLogger.Info("info message")
	spanLogger.Warn("warn message")
	spanLogger.Error("error message")

	// Verify 4 events were added
	if len(span.Events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(span.Events))
	}

	// Verify event names
	expectedNames := []string{"log.debug", "log.info", "log.warn", "log.error"}
	for i, expected := range expectedNames {
		if span.Events[i].Name != expected {
			t.Errorf("event %d: expected %s, got %s", i, expected, span.Events[i].Name)
		}
	}
}

// TestSpanLoggerWithNilSpan verifies nil span is handled.
func TestSpanLoggerWithNilSpan(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	spanLogger := NewSpanLogger(obsLogger, nil)

	// Should not panic
	spanLogger.Info("test message")

	// Log should still be written
	output := buf.String()
	if output == "" {
		t.Error("log should be written even with nil span")
	}
}

// TestNewLogCorrelationQuery verifies query creation.
func TestNewLogCorrelationQuery(t *testing.T) {
	collector := NewTraceCollector(100)
	query := NewLogCorrelationQuery(collector)

	if query == nil {
		t.Fatal("query is nil")
	}
	if query.collector != collector {
		t.Error("collector not set correctly")
	}
}

// TestFindSpansWithLogs verifies span search by log criteria.
func TestFindSpansWithLogs(t *testing.T) {
	collector := NewTraceCollector(100)
	query := NewLogCorrelationQuery(collector)

	// Create spans with different log events
	span1 := &Span{
		TraceID: "trace1",
		SpanID:  "span1",
		Events: []SpanEvent{
			{
				Name:      "log.info",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"log.level":   "info",
					"log.message": "database query executed",
				},
			},
		},
	}

	span2 := &Span{
		TraceID: "trace2",
		SpanID:  "span2",
		Events: []SpanEvent{
			{
				Name:      "log.error",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"log.level":   "error",
					"log.message": "database connection failed",
				},
			},
		},
	}

	span3 := &Span{
		TraceID: "trace3",
		SpanID:  "span3",
		Events: []SpanEvent{
			{
				Name:      "operation.start",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"operation": "process",
				},
			},
		},
	}

	// Complete spans to add them to collector
	collector.CompleteSpan(span1)
	collector.CompleteSpan(span2)
	collector.CompleteSpan(span3)

	// Find spans with error logs
	errorSpans := query.FindSpansWithLogs("error", "")
	if len(errorSpans) != 1 {
		t.Fatalf("expected 1 span with errors, got %d", len(errorSpans))
	}
	if errorSpans[0].SpanID != "span2" {
		t.Error("wrong span returned")
	}

	// Find spans with logs about database
	dbSpans := query.FindSpansWithLogs("", "database")
	if len(dbSpans) != 2 {
		t.Fatalf("expected 2 spans with database logs, got %d", len(dbSpans))
	}

	// Find spans with error logs about database
	dbErrorSpans := query.FindSpansWithLogs("error", "database")
	if len(dbErrorSpans) != 1 {
		t.Fatalf("expected 1 span with database errors, got %d", len(dbErrorSpans))
	}
	if dbErrorSpans[0].SpanID != "span2" {
		t.Error("wrong span returned")
	}
}

// TestGetLogsForSpan verifies log extraction from span.
func TestGetLogsForSpan(t *testing.T) {
	collector := NewTraceCollector(100)
	query := NewLogCorrelationQuery(collector)

	now := time.Now()
	span := &Span{
		TraceID: "trace123",
		SpanID:  "span456",
		Events: []SpanEvent{
			{
				Name:      "log.info",
				Timestamp: now,
				Attributes: map[string]interface{}{
					"log.level":   "info",
					"log.message": "processing started",
					"item_count":  5,
				},
			},
			{
				Name:      "log.warn",
				Timestamp: now.Add(time.Second),
				Attributes: map[string]interface{}{
					"log.level":   "warn",
					"log.message": "rate limit approaching",
				},
			},
			{
				Name:      "operation.complete",
				Timestamp: now.Add(2 * time.Second),
				Attributes: map[string]interface{}{
					"duration": "2s",
				},
			},
		},
	}

	logs := query.GetLogsForSpan(span)

	// Should extract 2 log events (not the operation.complete)
	if len(logs) != 2 {
		t.Fatalf("expected 2 logs, got %d", len(logs))
	}

	// Verify first log
	if logs[0].Level != LogLevelInfo {
		t.Errorf("expected Info level, got %s", logs[0].Level)
	}
	if logs[0].Message != "processing started" {
		t.Errorf("expected 'processing started', got '%s'", logs[0].Message)
	}
	if logs[0].TraceID != "trace123" {
		t.Error("trace ID not set")
	}
	if logs[0].SpanID != "span456" {
		t.Error("span ID not set")
	}
	if logs[0].Fields["item_count"] != 5 {
		t.Error("field not extracted")
	}

	// Verify second log
	if logs[1].Level != LogLevelWarn {
		t.Errorf("expected Warn level, got %s", logs[1].Level)
	}
}

// TestGetLogsForTrace verifies log extraction for entire trace.
func TestGetLogsForTrace(t *testing.T) {
	collector := NewTraceCollector(100)
	query := NewLogCorrelationQuery(collector)

	traceID := "trace123"
	now := time.Now()

	// Create 2 spans in the same trace
	span1 := &Span{
		TraceID: traceID,
		SpanID:  "span1",
		Events: []SpanEvent{
			{
				Name:      "log.info",
				Timestamp: now,
				Attributes: map[string]interface{}{
					"log.level":   "info",
					"log.message": "span1 log1",
				},
			},
			{
				Name:      "log.info",
				Timestamp: now.Add(2 * time.Second),
				Attributes: map[string]interface{}{
					"log.level":   "info",
					"log.message": "span1 log2",
				},
			},
		},
	}

	span2 := &Span{
		TraceID: traceID,
		SpanID:  "span2",
		Events: []SpanEvent{
			{
				Name:      "log.debug",
				Timestamp: now.Add(time.Second),
				Attributes: map[string]interface{}{
					"log.level":   "debug",
					"log.message": "span2 log1",
				},
			},
		},
	}

	collector.CompleteSpan(span1)
	collector.CompleteSpan(span2)

	logs := query.GetLogsForTrace(traceID)

	// Should have 3 logs total
	if len(logs) != 3 {
		t.Fatalf("expected 3 logs, got %d", len(logs))
	}

	// Verify logs are sorted by timestamp
	if logs[0].Message != "span1 log1" {
		t.Error("logs not sorted correctly (expected span1 log1 first)")
	}
	if logs[1].Message != "span2 log1" {
		t.Error("logs not sorted correctly (expected span2 log1 second)")
	}
	if logs[2].Message != "span1 log2" {
		t.Error("logs not sorted correctly (expected span1 log2 third)")
	}
}

// TestGetLogStatsForSpan verifies log statistics for span.
func TestGetLogStatsForSpan(t *testing.T) {
	collector := NewTraceCollector(100)
	query := NewLogCorrelationQuery(collector)

	now := time.Now()
	span := &Span{
		TraceID: "trace123",
		SpanID:  "span456",
		Events: []SpanEvent{
			{
				Name:      "log.debug",
				Timestamp: now,
				Attributes: map[string]interface{}{
					"log.level":   "debug",
					"log.message": "debug1",
				},
			},
			{
				Name:      "log.info",
				Timestamp: now.Add(time.Second),
				Attributes: map[string]interface{}{
					"log.level":   "info",
					"log.message": "info1",
				},
			},
			{
				Name:      "log.info",
				Timestamp: now.Add(2 * time.Second),
				Attributes: map[string]interface{}{
					"log.level":   "info",
					"log.message": "info2",
				},
			},
			{
				Name:      "log.warn",
				Timestamp: now.Add(3 * time.Second),
				Attributes: map[string]interface{}{
					"log.level":   "warn",
					"log.message": "warn1",
				},
			},
			{
				Name:      "log.error",
				Timestamp: now.Add(4 * time.Second),
				Attributes: map[string]interface{}{
					"log.level":   "error",
					"log.message": "error1",
				},
			},
		},
	}

	stats := query.GetLogStatsForSpan(span)

	if stats.TotalLogs != 5 {
		t.Errorf("expected 5 total logs, got %d", stats.TotalLogs)
	}
	if stats.DebugCount != 1 {
		t.Errorf("expected 1 debug log, got %d", stats.DebugCount)
	}
	if stats.InfoCount != 2 {
		t.Errorf("expected 2 info logs, got %d", stats.InfoCount)
	}
	if stats.WarnCount != 1 {
		t.Errorf("expected 1 warn log, got %d", stats.WarnCount)
	}
	if stats.ErrorCount != 1 {
		t.Errorf("expected 1 error log, got %d", stats.ErrorCount)
	}

	// Verify time range
	if stats.FirstLogTime.IsZero() {
		t.Error("first log time not set")
	}
	if stats.LastLogTime.IsZero() {
		t.Error("last log time not set")
	}
	if !stats.FirstLogTime.Before(stats.LastLogTime) {
		t.Error("first log time should be before last log time")
	}
}

// TestGetLogStatsForTrace verifies log statistics for trace.
func TestGetLogStatsForTrace(t *testing.T) {
	collector := NewTraceCollector(100)
	query := NewLogCorrelationQuery(collector)

	traceID := "trace123"

	span1 := &Span{
		TraceID: traceID,
		SpanID:  "span1",
		Events: []SpanEvent{
			{
				Name:      "log.error",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"log.level":   "error",
					"log.message": "error1",
				},
			},
		},
	}

	span2 := &Span{
		TraceID: traceID,
		SpanID:  "span2",
		Events: []SpanEvent{
			{
				Name:      "log.error",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"log.level":   "error",
					"log.message": "error2",
				},
			},
			{
				Name:      "log.info",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"log.level":   "info",
					"log.message": "info1",
				},
			},
		},
	}

	collector.CompleteSpan(span1)
	collector.CompleteSpan(span2)

	stats := query.GetLogStatsForTrace(traceID)

	if stats.TotalLogs != 3 {
		t.Errorf("expected 3 total logs, got %d", stats.TotalLogs)
	}
	if stats.ErrorCount != 2 {
		t.Errorf("expected 2 error logs, got %d", stats.ErrorCount)
	}
	if stats.InfoCount != 1 {
		t.Errorf("expected 1 info log, got %d", stats.InfoCount)
	}
}

// TestFindTracesWithErrorLogs verifies finding traces with errors.
func TestFindTracesWithErrorLogs(t *testing.T) {
	collector := NewTraceCollector(100)
	query := NewLogCorrelationQuery(collector)

	// Trace 1: has error logs
	span1 := &Span{
		TraceID: "trace1",
		SpanID:  "span1",
		Events: []SpanEvent{
			{
				Name:      "log.error",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"log.level":   "error",
					"log.message": "error occurred",
				},
			},
		},
	}

	// Trace 2: no error logs
	span2 := &Span{
		TraceID: "trace2",
		SpanID:  "span2",
		Events: []SpanEvent{
			{
				Name:      "log.info",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"log.level":   "info",
					"log.message": "all good",
				},
			},
		},
	}

	// Trace 3: has error logs
	span3 := &Span{
		TraceID: "trace3",
		SpanID:  "span3",
		Events: []SpanEvent{
			{
				Name:      "log.error",
				Timestamp: time.Now(),
				Attributes: map[string]interface{}{
					"log.level":   "error",
					"log.message": "another error",
				},
			},
		},
	}

	collector.CompleteSpan(span1)
	collector.CompleteSpan(span2)
	collector.CompleteSpan(span3)

	traceIDs := query.FindTracesWithErrorLogs()

	if len(traceIDs) != 2 {
		t.Fatalf("expected 2 traces with errors, got %d", len(traceIDs))
	}

	// Verify both error traces are found (order may vary)
	foundTrace1 := false
	foundTrace3 := false
	for _, tid := range traceIDs {
		if tid == "trace1" {
			foundTrace1 = true
		}
		if tid == "trace3" {
			foundTrace3 = true
		}
	}

	if !foundTrace1 || !foundTrace3 {
		t.Error("expected to find trace1 and trace3")
	}
}

// TestIntegrationSpanLoggerWithQuery verifies full integration.
func TestIntegrationSpanLoggerWithQuery(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metrics, collector)

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, tracker)

	query := NewLogCorrelationQuery(collector)

	// Create a traced operation
	ctx := context.Background()
	err := tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
		func(ctx context.Context, span *Span) error {
			// Create span logger
			spanLogger := NewSpanLogger(obsLogger, span)

			// Log various messages
			spanLogger.Info("operation started")
			spanLogger.Debug("processing items", "count", 5)
			spanLogger.Warn("slow performance detected")
			spanLogger.Error("partial failure occurred", "failed_items", 2)

			return nil
		})

	if err != nil {
		t.Fatalf("TrackOperation failed: %v", err)
	}

	// Wait a moment for span to be completed
	time.Sleep(10 * time.Millisecond)

	// Find spans with error logs
	errorSpans := query.FindSpansWithLogs("error", "")
	if len(errorSpans) != 1 {
		t.Fatalf("expected 1 span with errors, got %d", len(errorSpans))
	}

	// Get logs for the span
	logs := query.GetLogsForSpan(errorSpans[0])
	if len(logs) != 4 {
		t.Fatalf("expected 4 logs, got %d", len(logs))
	}

	// Get log stats
	stats := query.GetLogStatsForSpan(errorSpans[0])
	if stats.ErrorCount != 1 {
		t.Errorf("expected 1 error, got %d", stats.ErrorCount)
	}
	if stats.WarnCount != 1 {
		t.Errorf("expected 1 warning, got %d", stats.WarnCount)
	}
	if stats.InfoCount != 1 {
		t.Errorf("expected 1 info, got %d", stats.InfoCount)
	}
	if stats.DebugCount != 1 {
		t.Errorf("expected 1 debug, got %d", stats.DebugCount)
	}
}

// Benchmark span logging
func BenchmarkSpanLoggerInfo(b *testing.B) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	span := &Span{
		TraceID: "trace123",
		SpanID:  "span456",
		Events:  make([]SpanEvent, 0, b.N),
	}

	spanLogger := NewSpanLogger(obsLogger, span)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		spanLogger.Info("benchmark message", "iteration", i)
	}
}
