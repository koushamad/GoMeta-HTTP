package observability

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// ================================================================================
// Metrics Integration Tests
//
// These tests verify end-to-end metrics collection, aggregation, and export
// across the full observability stack. They test real-world scenarios with
// actual operations (not mocks) and validate Prometheus export format.
// ================================================================================

// TestEndToEndMetricsCollection tests the complete metrics lifecycle:
// 1. Create metrics collector
// 2. Record operations across different metric types
// 3. Aggregate metrics
// 4. Export to Prometheus format
// 5. Validate export format
func TestEndToEndMetricsCollection(t *testing.T) {
	// Phase 1: Initialize metrics system
	collector := NewMetricsCollector()
	if collector == nil {
		t.Fatal("failed to create metrics collector")
	}

	// Phase 2: Simulate real operations recording metrics
	// Counter: Track total operations
	collector.IncrementCounter("operations.total", 1)
	collector.IncrementCounter("operations.total", 1)
	collector.IncrementCounter("operations.total", 1)

	// Gauge: Track current state
	collector.SetGauge("system.memory_mb", 256.5)
	collector.SetGauge("system.goroutines", 42.0)

	// Histogram: Track latency distribution
	collector.RecordHistogram("operation.duration_ms", 10.0)
	collector.RecordHistogram("operation.duration_ms", 25.0)
	collector.RecordHistogram("operation.duration_ms", 50.0)
	collector.RecordHistogram("operation.duration_ms", 100.0)
	collector.RecordHistogram("operation.duration_ms", 250.0)

	// Summary: Track request sizes
	collector.RecordSummary("request.size_bytes", 1024.0)
	collector.RecordSummary("request.size_bytes", 2048.0)
	collector.RecordSummary("request.size_bytes", 4096.0)

	// Phase 3: Verify metrics were collected
	if counter := collector.GetCounter("operations.total"); counter != 3 {
		t.Errorf("expected counter=3, got %d", counter)
	}

	if gauge := collector.GetGauge("system.memory_mb"); gauge != 256.5 {
		t.Errorf("expected gauge=256.5, got %f", gauge)
	}

	// Phase 4: Export to Prometheus format
	exporter := NewPrometheusExporter(collector)
	exporter.SetHelp("operations.total", "Total number of operations")
	exporter.SetHelp("system.memory_mb", "System memory usage in MB")
	exporter.SetHelp("operation.duration_ms", "Operation duration in milliseconds")

	output := exporter.Export()

	// Phase 5: Validate Prometheus format
	validatePrometheusFormat(t, output)

	// Verify specific metrics exist in output
	if !strings.Contains(output, "operations_total 3") {
		t.Error("counter not found in Prometheus output")
	}
	if !strings.Contains(output, "system_memory_mb 256.5") {
		t.Error("gauge not found in Prometheus output")
	}
	if !strings.Contains(output, "operation_duration_ms_count 5") {
		t.Error("histogram count not found in Prometheus output")
	}
}

// TestMetricsAcrossComponents tests metrics collection from multiple components
// simulating runtime, modules, and plugins all reporting metrics.
func TestMetricsAcrossComponents(t *testing.T) {
	collector := NewMetricsCollector()

	// Simulate runtime metrics
	collector.IncrementCounter("runtime.modules_executed", 5)
	collector.SetGauge("runtime.active_modules", 3.0)
	collector.RecordHistogram("runtime.pipeline_duration_ms", 150.0)

	// Simulate module metrics
	collector.IncrementCounter("module.parser.executions", 1)
	collector.IncrementCounter("module.generator.executions", 1)
	collector.RecordHistogram("module.parser.duration_ms", 50.0)
	collector.RecordHistogram("module.generator.duration_ms", 100.0)

	// Simulate plugin metrics
	collector.IncrementCounter("plugin.validator.executions", 2)
	collector.RecordHistogram("plugin.validator.duration_ms", 25.0)
	collector.RecordHistogram("plugin.validator.duration_ms", 30.0)

	// Verify all components' metrics are collected
	if count := collector.GetCounter("runtime.modules_executed"); count != 5 {
		t.Errorf("runtime counter: expected 5, got %d", count)
	}

	if count := collector.GetCounter("module.parser.executions"); count != 1 {
		t.Errorf("module counter: expected 1, got %d", count)
	}

	if count := collector.GetCounter("plugin.validator.executions"); count != 2 {
		t.Errorf("plugin counter: expected 2, got %d", count)
	}

	// Export and validate
	exporter := NewPrometheusExporter(collector)
	output := exporter.Export()

	// Verify all component metrics are in output
	if !strings.Contains(output, "runtime_modules_executed") {
		t.Error("runtime metrics missing from export")
	}
	if !strings.Contains(output, "module_parser_executions") {
		t.Error("module metrics missing from export")
	}
	if !strings.Contains(output, "plugin_validator_executions") {
		t.Error("plugin metrics missing from export")
	}
}

// TestMetricsPersistenceAndAggregation verifies metrics persist across
// multiple operations and aggregate correctly.
func TestMetricsPersistenceAndAggregation(t *testing.T) {
	collector := NewMetricsCollector()

	// Phase 1: Record initial metrics
	collector.IncrementCounter("requests.total", 10)
	collector.RecordHistogram("request.latency_ms", 50.0)
	collector.RecordHistogram("request.latency_ms", 100.0)

	// Phase 2: Verify initial state
	if count := collector.GetCounter("requests.total"); count != 10 {
		t.Errorf("initial counter: expected 10, got %d", count)
	}

	// Phase 3: Record more metrics (simulating additional operations)
	collector.IncrementCounter("requests.total", 5)
	collector.RecordHistogram("request.latency_ms", 75.0)
	collector.RecordHistogram("request.latency_ms", 125.0)

	// Phase 4: Verify aggregation
	finalCount := collector.GetCounter("requests.total")
	if finalCount != 15 {
		t.Errorf("aggregated counter: expected 15, got %d", finalCount)
	}

	// Verify histogram aggregation
	collector.mu.RLock()
	histogram := collector.histograms["request.latency_ms"]
	collector.mu.RUnlock()

	histogram.mu.Lock()
	count := histogram.count
	sum := histogram.sum
	histogram.mu.Unlock()

	if count != 4 {
		t.Errorf("histogram count: expected 4, got %d", count)
	}

	expectedSum := 50.0 + 100.0 + 75.0 + 125.0
	if sum != expectedSum {
		t.Errorf("histogram sum: expected %f, got %f", expectedSum, sum)
	}

	// Phase 5: Verify persistence through export
	exporter := NewPrometheusExporter(collector)
	output := exporter.Export()

	if !strings.Contains(output, "requests_total 15") {
		t.Error("aggregated counter not persisted in export")
	}
	if !strings.Contains(output, "request_latency_ms_count 4") {
		t.Error("aggregated histogram count not persisted in export")
	}
	if !strings.Contains(output, fmt.Sprintf("request_latency_ms_sum %g", expectedSum)) {
		t.Error("aggregated histogram sum not persisted in export")
	}
}

// TestPrometheusExportFormatValidation validates that the exported metrics
// conform to the Prometheus text exposition format specification.
func TestPrometheusExportFormatValidation(t *testing.T) {
	collector := NewMetricsCollector()

	// Create diverse metrics
	collector.IncrementCounter("test.counter", 42)
	collector.SetGauge("test.gauge", 3.14159)
	collector.RecordHistogram("test.histogram", 100.0)
	collector.RecordSummary("test.summary", 50.0)

	// Add labels
	collector.SetLabels("test.counter", map[string]string{
		"component": "integration",
		"version":   "1.0",
	})

	// Export with help text
	exporter := NewPrometheusExporter(collector)
	exporter.SetHelp("test.counter", "Test counter metric")
	exporter.SetHelp("test.gauge", "Test gauge metric")
	exporter.SetHelp("test.histogram", "Test histogram metric")
	exporter.SetHelp("test.summary", "Test summary metric")

	output := exporter.Export()

	// Validate format requirements
	tests := []struct {
		name     string
		check    func(string) bool
		errorMsg string
	}{
		{
			name: "HELP comments present",
			check: func(s string) bool {
				return strings.Contains(s, "# HELP test_counter Test counter metric") &&
					strings.Contains(s, "# HELP test_gauge Test gauge metric") &&
					strings.Contains(s, "# HELP test_histogram Test histogram metric") &&
					strings.Contains(s, "# HELP test_summary Test summary metric")
			},
			errorMsg: "HELP comments missing or incorrect",
		},
		{
			name: "TYPE declarations present",
			check: func(s string) bool {
				return strings.Contains(s, "# TYPE test_counter counter") &&
					strings.Contains(s, "# TYPE test_gauge gauge") &&
					strings.Contains(s, "# TYPE test_histogram histogram") &&
					strings.Contains(s, "# TYPE test_summary summary")
			},
			errorMsg: "TYPE declarations missing or incorrect",
		},
		{
			name: "Metric names sanitized",
			check: func(s string) bool {
				return strings.Contains(s, "test_counter") &&
					strings.Contains(s, "test_gauge") &&
					strings.Contains(s, "test_histogram") &&
					strings.Contains(s, "test_summary")
			},
			errorMsg: "metric names not properly sanitized (dots should be underscores)",
		},
		{
			name: "Labels formatted correctly",
			check: func(s string) bool {
				return strings.Contains(s, `{component="integration",version="1.0"}`)
			},
			errorMsg: "labels not formatted correctly",
		},
		{
			name: "Histogram buckets present",
			check: func(s string) bool {
				return strings.Contains(s, "test_histogram_bucket") &&
					strings.Contains(s, `le="+Inf"`) &&
					strings.Contains(s, "test_histogram_sum") &&
					strings.Contains(s, "test_histogram_count")
			},
			errorMsg: "histogram format incomplete (missing buckets, sum, or count)",
		},
		{
			name: "Summary format correct",
			check: func(s string) bool {
				return strings.Contains(s, "test_summary_sum") &&
					strings.Contains(s, "test_summary_count")
			},
			errorMsg: "summary format incomplete (missing sum or count)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.check(output) {
				t.Errorf("%s\nOutput:\n%s", tt.errorMsg, output)
			}
		})
	}
}

// TestConcurrentMetricsCollection tests thread-safety of metrics collection
// under concurrent load from multiple goroutines simulating parallel operations.
func TestConcurrentMetricsCollection(t *testing.T) {
	collector := NewMetricsCollector()

	var wg sync.WaitGroup
	goroutines := 20
	operationsPerGoroutine := 100

	// Phase 1: Concurrent counter increments
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				collector.IncrementCounter("concurrent.counter", 1)
			}
		}(i)
	}

	// Phase 2: Concurrent gauge updates
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				collector.SetGauge("concurrent.gauge", float64(id*operationsPerGoroutine+j))
			}
		}(i)
	}

	// Phase 3: Concurrent histogram recordings
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				collector.RecordHistogram("concurrent.histogram", float64(j))
			}
		}(i)
	}

	// Phase 4: Concurrent summary recordings
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				collector.RecordSummary("concurrent.summary", float64(j))
			}
		}(i)
	}

	// Wait for all writers to complete before starting readers
	wg.Wait()

	// Phase 5: Concurrent exports (readers) - run after writers complete
	var readWg sync.WaitGroup
	for i := 0; i < 10; i++ {
		readWg.Add(1)
		go func() {
			defer readWg.Done()
			exporter := NewPrometheusExporter(collector)
			for j := 0; j < 10; j++ {
				_ = exporter.Export()
			}
		}()
	}

	readWg.Wait()

	// Verify counter aggregation (no races)
	expectedCount := int64(goroutines * operationsPerGoroutine)
	actualCount := collector.GetCounter("concurrent.counter")
	if actualCount != expectedCount {
		t.Errorf("concurrent counter: expected %d, got %d", expectedCount, actualCount)
	}

	// Verify histogram aggregation (no races)
	collector.mu.RLock()
	histogram := collector.histograms["concurrent.histogram"]
	collector.mu.RUnlock()

	histogram.mu.Lock()
	histCount := histogram.count
	histogram.mu.Unlock()

	expectedHistCount := int64(goroutines * operationsPerGoroutine)
	if histCount != expectedHistCount {
		t.Errorf("concurrent histogram: expected count %d, got %d", expectedHistCount, histCount)
	}
}

// TestMetricsWithRealOperations simulates real GoMeta operations and verifies
// metrics are collected correctly throughout the operation lifecycle.
func TestMetricsWithRealOperations(t *testing.T) {
	collector := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(collector, traces)

	// Simulate a real module operation
	ctx := context.Background()
	moduleName := "parser"

	err := tracker.TrackOperation(ctx, moduleName+".process", SpanKindInternal,
		func(ctx context.Context, span *Span) error {
			// Simulate module work
			time.Sleep(10 * time.Millisecond)

			// Module records its own metrics
			collector.IncrementCounter("module."+moduleName+".executions", 1)
			collector.RecordHistogram("module."+moduleName+".duration_ms", 10.0)

			return nil
		})

	if err != nil {
		t.Fatalf("TrackOperation failed: %v", err)
	}

	// Verify operation metrics
	if count := collector.GetCounter("module.parser.executions"); count != 1 {
		t.Errorf("module execution counter: expected 1, got %d", count)
	}

	// Verify trace was created
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 completed span, got %d", traces.GetCompletedSpanCount())
	}

	// Export and validate
	exporter := NewPrometheusExporter(collector)
	output := exporter.Export()

	if !strings.Contains(output, "module_parser_executions 1") {
		t.Error("real operation metrics not found in export")
	}
}

// TestMetricsLabelsInExport verifies labels are correctly propagated to
// Prometheus export format.
func TestMetricsLabelsInExport(t *testing.T) {
	collector := NewMetricsCollector()

	// Record metrics with labels
	collector.IncrementCounter("requests.total", 10)
	collector.SetLabels("requests.total", map[string]string{
		"method":   "GET",
		"endpoint": "/api/v1/users",
		"status":   "200",
	})

	collector.IncrementCounter("requests.errors", 2)
	collector.SetLabels("requests.errors", map[string]string{
		"method":   "POST",
		"endpoint": "/api/v1/users",
		"status":   "500",
		"error":    "internal_error",
	})

	// Export
	exporter := NewPrometheusExporter(collector)
	output := exporter.Export()

	// Verify labels in output (sorted by key)
	if !strings.Contains(output, `requests_total{endpoint="/api/v1/users",method="GET",status="200"} 10`) {
		t.Error("labels not correctly formatted in counter export")
	}

	if !strings.Contains(output, `requests_errors{endpoint="/api/v1/users",error="internal_error",method="POST",status="500"} 2`) {
		t.Error("labels not correctly formatted in error counter export")
	}
}

// TestMetricsHistogramBuckets verifies histogram buckets are correctly
// populated and exported in Prometheus format.
func TestMetricsHistogramBuckets(t *testing.T) {
	collector := NewMetricsCollector()

	// Record values that fall into different buckets
	values := []float64{0.5, 3.0, 7.0, 15.0, 35.0, 75.0, 150.0, 300.0, 600.0, 1500.0, 3000.0, 8000.0}
	for _, v := range values {
		collector.RecordHistogram("latency.distribution", v)
	}

	// Export
	exporter := NewPrometheusExporter(collector)
	output := exporter.Export()

	// Verify buckets are cumulative and correct (just check key buckets exist)
	requiredBuckets := []string{
		`latency_distribution_bucket{le="1"}`,
		`latency_distribution_bucket{le="10"}`,
		`latency_distribution_bucket{le="100"}`,
		`latency_distribution_bucket{le="1000"}`,
		`latency_distribution_bucket{le="10000"}`,
		`latency_distribution_bucket{le="+Inf"}`,
		`latency_distribution_sum`,
		`latency_distribution_count`,
	}

	for _, bucket := range requiredBuckets {
		if !strings.Contains(output, bucket) {
			t.Errorf("bucket not found in output: %s\nFull output:\n%s", bucket, output)
		}
	}

	// Verify sum and count
	expectedSum := 0.0
	for _, v := range values {
		expectedSum += v
	}

	if !strings.Contains(output, fmt.Sprintf("latency_distribution_sum %g", expectedSum)) {
		t.Error("histogram sum not correct in export")
	}

	if !strings.Contains(output, "latency_distribution_count 12") {
		t.Error("histogram count not correct in export")
	}
}

// TestMetricsReset verifies that metrics can be reset and don't leak between tests.
func TestMetricsReset(t *testing.T) {
	collector := NewMetricsCollector()

	// Record metrics
	collector.IncrementCounter("test.counter", 100)
	collector.SetGauge("test.gauge", 42.0)
	collector.RecordHistogram("test.histogram", 100.0)
	collector.RecordSummary("test.summary", 50.0)

	// Verify metrics exist
	if collector.GetCounter("test.counter") != 100 {
		t.Fatal("metrics not recorded before reset")
	}

	// Reset
	collector.Reset()

	// Verify all metrics cleared
	if collector.GetCounter("test.counter") != 0 {
		t.Error("counter not cleared after reset")
	}

	if collector.GetGauge("test.gauge") != 0.0 {
		t.Error("gauge not cleared after reset")
	}

	// Verify no metrics in export
	exporter := NewPrometheusExporter(collector)
	output := exporter.Export()

	if strings.Contains(output, "test_counter") {
		t.Error("metrics still present in export after reset")
	}
}

// TestMetricsIntegrationWithPerformanceTracker tests full integration between
// metrics collector and performance tracker for end-to-end metrics collection.
func TestMetricsIntegrationWithPerformanceTracker(t *testing.T) {
	collector := NewMetricsCollector()
	traces := NewTraceCollector(100)
	tracker := NewPerformanceTracker(collector, traces)

	ctx := context.Background()

	// Track multiple operations
	operations := []string{"parse", "validate", "generate", "write"}
	for _, op := range operations {
		err := tracker.TrackOperation(ctx, "module."+op, SpanKindInternal,
			func(ctx context.Context, span *Span) error {
				time.Sleep(5 * time.Millisecond)
				collector.IncrementCounter("module."+op+".executions", 1)
				return nil
			})

		if err != nil {
			t.Fatalf("TrackOperation(%s) failed: %v", op, err)
		}
	}

	// Verify all operations tracked
	for _, op := range operations {
		if count := collector.GetCounter("module." + op + ".executions"); count != 1 {
			t.Errorf("operation %s: expected 1 execution, got %d", op, count)
		}
	}

	// Verify traces created
	if traces.GetCompletedSpanCount() != len(operations) {
		t.Errorf("expected %d completed spans, got %d", len(operations), traces.GetCompletedSpanCount())
	}

	// Export and validate all metrics present
	exporter := NewPrometheusExporter(collector)
	output := exporter.Export()

	for _, op := range operations {
		metricName := "module_" + op + "_executions"
		if !strings.Contains(output, metricName) {
			t.Errorf("metric %s not found in export", metricName)
		}
	}
}

// ================================================================================
// Helper Functions
// ================================================================================

// validatePrometheusFormat performs basic validation of Prometheus format compliance.
func validatePrometheusFormat(t *testing.T, output string) {
	t.Helper()

	if output == "" {
		t.Fatal("Prometheus output is empty")
	}

	lines := strings.Split(output, "\n")
	if len(lines) < 3 {
		t.Fatal("Prometheus output has too few lines")
	}

	// Check for required format elements
	hasHelp := false
	hasType := false
	hasMetric := false

	for _, line := range lines {
		if strings.HasPrefix(line, "# HELP ") {
			hasHelp = true
		}
		if strings.HasPrefix(line, "# TYPE ") {
			hasType = true
		}
		if line != "" && !strings.HasPrefix(line, "#") {
			hasMetric = true
		}
	}

	if !hasHelp {
		t.Error("Prometheus output missing HELP comments")
	}
	if !hasType {
		t.Error("Prometheus output missing TYPE declarations")
	}
	if !hasMetric {
		t.Error("Prometheus output missing metric values")
	}
}
