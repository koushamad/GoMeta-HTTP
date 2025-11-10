package observability

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"
)

// ================================================================================
// Observability Performance Benchmarks
// ================================================================================

// Benchmark metrics collection
func BenchmarkMetricsCollector_IncrementCounter(b *testing.B) {
	collector := NewMetricsCollector()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.IncrementCounter("test.counter", 1)
	}
}

func BenchmarkMetricsCollector_SetGauge(b *testing.B) {
	collector := NewMetricsCollector()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.SetGauge("test.gauge", float64(i))
	}
}

func BenchmarkMetricsCollector_RecordHistogram(b *testing.B) {
	collector := NewMetricsCollector()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.RecordHistogram("test.histogram", float64(i%1000))
	}
}

func BenchmarkMetricsCollector_RecordSummary(b *testing.B) {
	collector := NewMetricsCollector()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.RecordSummary("test.summary", float64(i%1000))
	}
}

func BenchmarkMetricsCollector_GetAllMetrics(b *testing.B) {
	collector := NewMetricsCollector()

	// Populate with metrics
	for i := 0; i < 100; i++ {
		collector.IncrementCounter("counter", 1)
		collector.SetGauge("gauge", float64(i))
		collector.RecordHistogram("histogram", float64(i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = collector.GetAllMetrics()
	}
}

// Benchmark trace collection
func BenchmarkTraceCollector_StartSpan(b *testing.B) {
	collector := NewTraceCollector(10000)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = collector.StartSpan(ctx, "test.span", SpanKindInternal)
	}
}

func BenchmarkTraceCollector_CompleteSpan(b *testing.B) {
	collector := NewTraceCollector(10000)

	// Pre-create spans
	spans := make([]*Span, b.N)
	for i := 0; i < b.N; i++ {
		ctx, span := collector.StartSpan(context.Background(), "test.span", SpanKindInternal)
		spans[i] = span
		_ = ctx
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.CompleteSpan(spans[i])
	}
}

func BenchmarkSpan_SetAttributes(b *testing.B) {
	span := &Span{
		TraceID:    "trace123",
		SpanID:     "span456",
		Attributes: make(map[string]interface{}),
	}

	attrs := map[string]interface{}{
		"key1": "value1",
		"key2": 123,
		"key3": true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		span.SetAttributes(attrs)
	}
}

func BenchmarkSpan_AddEvent(b *testing.B) {
	span := &Span{
		TraceID: "trace123",
		SpanID:  "span456",
		Events:  make([]SpanEvent, 0),
	}

	attrs := map[string]interface{}{
		"key": "value",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		span.AddEvent("test.event", attrs)
	}
}

// Benchmark performance tracker
func BenchmarkPerformanceTracker_TrackOperation(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(10000)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
			func(ctx context.Context, span *Span) error {
				return nil
			})
	}
}

func BenchmarkPerformanceTracker_TrackModuleExecution(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(10000)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracker.TrackModuleExecution(ctx, "test-module", "process",
			func(ctx context.Context, span *Span) error {
				return nil
			})
	}
}

func BenchmarkPerformanceTracker_TakeSnapshot(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(10000)
	tracker := NewPerformanceTracker(metrics, traces)

	// Create some activity
	ctx := context.Background()
	for i := 0; i < 100; i++ {
		_ = tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
			func(ctx context.Context, span *Span) error {
				return nil
			})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracker.TakeSnapshot()
	}
}

// Benchmark dashboard
func BenchmarkDashboard_GenerateReport(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(10000)
	tracker := NewPerformanceTracker(metrics, traces)

	// Create activity
	ctx := context.Background()
	for i := 0; i < 100; i++ {
		metrics.IncrementCounter("test.counter", 1)
		metrics.SetGauge("test.gauge", float64(i))
		_ = tracker.TrackModuleExecution(ctx, "test-module", "process",
			func(ctx context.Context, span *Span) error {
				time.Sleep(time.Millisecond)
				return nil
			})
	}

	dashboard := NewDashboard(tracker)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dashboard.GenerateReport()
	}
}

func BenchmarkDashboard_RenderText(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(10000)
	tracker := NewPerformanceTracker(metrics, traces)

	// Create activity
	ctx := context.Background()
	for i := 0; i < 50; i++ {
		_ = tracker.TrackModuleExecution(ctx, "test-module", "process",
			func(ctx context.Context, span *Span) error {
				return nil
			})
	}

	dashboard := NewDashboard(tracker)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dashboard.RenderText()
	}
}

func BenchmarkDashboard_RenderCompact(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(10000)
	tracker := NewPerformanceTracker(metrics, traces)

	dashboard := NewDashboard(tracker)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = dashboard.RenderCompact()
	}
}

// Benchmark Prometheus exporter
func BenchmarkPrometheusExporter_Export(b *testing.B) {
	metrics := NewMetricsCollector()

	// Populate metrics
	for i := 0; i < 50; i++ {
		metrics.IncrementCounter("http_requests_total", 1)
		metrics.SetGauge("memory_usage_bytes", float64(i*1024*1024))
		metrics.RecordHistogram("request_duration_ms", float64(i*10))
	}

	exporter := NewPrometheusExporter(metrics)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = exporter.Export()
	}
}

// Benchmark runtime metrics collection
func BenchmarkRuntimeMetricsCollector_TakeSnapshot(b *testing.B) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = collector.TakeSnapshot()
	}
}

func BenchmarkRuntimeMetricsCollector_RecordSnapshot(b *testing.B) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	_ = collector.TakeSnapshot()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.ForceCollection()
	}
}

// Benchmark observable logger
func BenchmarkObservableLogger_InfoContext(b *testing.B) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		obsLogger.InfoContext(ctx, "benchmark message", "key", "value")
	}
}

func BenchmarkObservableLogger_InfoContextWithTrace(b *testing.B) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	ctx := WithTraceContext(context.Background(), "trace123", "span456")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		obsLogger.InfoContext(ctx, "benchmark message", "key", "value")
	}
}

func BenchmarkObservableLogger_InfoContextWithHistory(b *testing.B) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	obsLogger.EnableHistory(1000)

	ctx := WithTraceContext(context.Background(), "trace123", "span456")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		obsLogger.InfoContext(ctx, "benchmark message", "key", "value")
	}
}

// Benchmark span logger
func BenchmarkSpanLogger_Info(b *testing.B) {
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
		spanLogger.Info("benchmark message", "key", "value")
	}
}

// Benchmark log-trace correlation
func BenchmarkLogCorrelationQuery_FindSpansWithLogs(b *testing.B) {
	collector := NewTraceCollector(10000)
	query := NewLogCorrelationQuery(collector)

	// Create spans with log events
	for i := 0; i < 100; i++ {
		span := &Span{
			TraceID: "trace",
			SpanID:  generateID(),
			Events: []SpanEvent{
				{
					Name:      "log.info",
					Timestamp: time.Now(),
					Attributes: map[string]interface{}{
						"log.level":   "info",
						"log.message": "test message",
					},
				},
			},
		}
		collector.CompleteSpan(span)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = query.FindSpansWithLogs("info", "")
	}
}

func BenchmarkLogCorrelationQuery_GetLogsForTrace(b *testing.B) {
	collector := NewTraceCollector(10000)
	query := NewLogCorrelationQuery(collector)

	traceID := "trace123"

	// Create spans with log events
	for i := 0; i < 10; i++ {
		span := &Span{
			TraceID: traceID,
			SpanID:  generateID(),
			Events: []SpanEvent{
				{
					Name:      "log.info",
					Timestamp: time.Now(),
					Attributes: map[string]interface{}{
						"log.level":   "info",
						"log.message": "test message",
					},
				},
			},
		}
		collector.CompleteSpan(span)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = query.GetLogsForTrace(traceID)
	}
}

func BenchmarkLogCorrelationQuery_GetLogStatsForTrace(b *testing.B) {
	collector := NewTraceCollector(10000)
	query := NewLogCorrelationQuery(collector)

	traceID := "trace123"

	// Create spans with log events
	for i := 0; i < 10; i++ {
		span := &Span{
			TraceID: traceID,
			SpanID:  generateID(),
			Events: []SpanEvent{
				{
					Name:      "log.info",
					Timestamp: time.Now(),
					Attributes: map[string]interface{}{
						"log.level":   "info",
						"log.message": "test message",
					},
				},
				{
					Name:      "log.error",
					Timestamp: time.Now(),
					Attributes: map[string]interface{}{
						"log.level":   "error",
						"log.message": "error message",
					},
				},
			},
		}
		collector.CompleteSpan(span)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = query.GetLogStatsForTrace(traceID)
	}
}

// Benchmark full observability stack
func BenchmarkFullStack_TrackedOperationWithLogging(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(10000)
	tracker := NewPerformanceTracker(metrics, traces)

	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, tracker)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
			func(ctx context.Context, span *Span) error {
				spanLogger := NewSpanLogger(obsLogger, span)
				spanLogger.Info("operation started")
				spanLogger.Info("processing item", "item_id", i)
				spanLogger.Info("operation completed")
				return nil
			})
	}
}

// Benchmark concurrent operations
func BenchmarkConcurrent_TrackOperation(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(100000)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
				func(ctx context.Context, span *Span) error {
					return nil
				})
		}
	})
}

func BenchmarkConcurrent_MetricsCollection(b *testing.B) {
	metrics := NewMetricsCollector()

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			metrics.IncrementCounter("concurrent.counter", 1)
			metrics.SetGauge("concurrent.gauge", float64(i))
			metrics.RecordHistogram("concurrent.histogram", float64(i%1000))
			i++
		}
	})
}

func BenchmarkConcurrent_Logging(b *testing.B) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	ctx := WithTraceContext(context.Background(), "trace123", "span456")

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			obsLogger.InfoContext(ctx, "concurrent log", "key", "value")
		}
	})
}

// Benchmark memory allocations
func BenchmarkAllocations_TrackOperation(b *testing.B) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(10000)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracker.TrackOperation(ctx, "test.operation", SpanKindInternal,
			func(ctx context.Context, span *Span) error {
				return nil
			})
	}
}

func BenchmarkAllocations_LoggingWithTrace(b *testing.B) {
	var buf bytes.Buffer
	handler := slog.NewJSONHandler(&buf, nil)
	obsLogger := NewObservableLogger(handler, nil)

	ctx := WithTraceContext(context.Background(), "trace123", "span456")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		obsLogger.InfoContext(ctx, "benchmark message", "key", "value")
	}
}

func BenchmarkAllocations_MetricsCollection(b *testing.B) {
	metrics := NewMetricsCollector()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		metrics.IncrementCounter("test.counter", 1)
		metrics.SetGauge("test.gauge", float64(i))
		metrics.RecordHistogram("test.histogram", float64(i%1000))
	}
}
