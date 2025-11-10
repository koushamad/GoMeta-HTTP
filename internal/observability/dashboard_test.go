package observability

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// ================================================================================
// Dashboard Tests
// ================================================================================

// TestNewDashboard verifies dashboard creation
func TestNewDashboard(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	dashboard := NewDashboard(tracker)

	if dashboard == nil {
		t.Fatal("dashboard is nil")
	}
	if dashboard.tracker != tracker {
		t.Error("tracker not set correctly")
	}
}

// TestGenerateReport verifies report generation
func TestGenerateReport(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Add some activity
	ctx := context.Background()
	tracker.TrackModuleExecution(ctx, "parser", "process", func(ctx context.Context, span *Span) error {
		return nil
	})
	tracker.TrackModuleExecution(ctx, "generator", "process", func(ctx context.Context, span *Span) error {
		return nil
	})

	dashboard := NewDashboard(tracker)
	report := dashboard.GenerateReport()

	// Verify report structure
	if report == nil {
		t.Fatal("report is nil")
	}
	if report.Timestamp.IsZero() {
		t.Error("timestamp not set")
	}
	if report.Uptime == "" {
		t.Error("uptime not set")
	}
	if report.Summary.TotalMetrics == 0 {
		t.Error("expected some metrics")
	}
	if report.Summary.CompletedSpans != 2 {
		t.Errorf("expected 2 completed spans, got %d", report.Summary.CompletedSpans)
	}
}

// TestDashboardMetricsBreakdown verifies metrics breakdown
func TestDashboardMetricsBreakdown(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	// Add various metric types
	metrics.IncrementCounter("test.counter", 1)
	metrics.SetGauge("test.gauge", 42.0)
	metrics.RecordHistogram("test.histogram", 100.0)
	metrics.RecordSummary("test.summary", 50.0)

	dashboard := NewDashboard(tracker)
	report := dashboard.GenerateReport()

	// Verify breakdown
	if report.Metrics.Counters == 0 {
		t.Error("expected some counters")
	}
	if report.Metrics.Gauges == 0 {
		t.Error("expected some gauges")
	}
	// Note: Histograms create _count and _sum metrics
	if report.Metrics.Histograms == 0 {
		t.Error("expected some histograms")
	}
}

// TestDashboardTracesBreakdown verifies traces breakdown
func TestDashboardTracesBreakdown(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	// Create multiple traces
	for i := 0; i < 3; i++ {
		tracker.TrackOperation(ctx, "test-op", SpanKindInternal, func(ctx context.Context, span *Span) error {
			return nil
		})
	}

	// Create an error span
	tracker.TrackOperation(ctx, "test-op-error", SpanKindInternal, func(ctx context.Context, span *Span) error {
		if span != nil {
			span.RecordError(context.DeadlineExceeded)
		}
		return context.DeadlineExceeded
	})

	dashboard := NewDashboard(tracker)
	report := dashboard.GenerateReport()

	// Verify traces breakdown
	if report.Traces.TotalTraces == 0 {
		t.Error("expected some traces")
	}
	if report.Summary.CompletedSpans != 4 {
		t.Errorf("expected 4 completed spans, got %d", report.Summary.CompletedSpans)
	}
	if report.Traces.ErrorRate == 0 {
		t.Error("expected non-zero error rate")
	}
	if report.Traces.ErrorRate > 50 {
		t.Errorf("error rate too high: %.2f%%", report.Traces.ErrorRate)
	}
}

// TestGetTopModules verifies top modules ranking
func TestGetTopModules(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	// Execute modules with different frequencies
	for i := 0; i < 5; i++ {
		tracker.TrackModuleExecution(ctx, "parser", "process", func(ctx context.Context, span *Span) error {
			return nil
		})
	}
	for i := 0; i < 3; i++ {
		tracker.TrackModuleExecution(ctx, "generator", "process", func(ctx context.Context, span *Span) error {
			return nil
		})
	}
	tracker.TrackModuleExecution(ctx, "compiler", "process", func(ctx context.Context, span *Span) error {
		return nil
	})

	dashboard := NewDashboard(tracker)
	report := dashboard.GenerateReport()

	// Verify top modules
	if len(report.TopModules) == 0 {
		t.Fatal("expected some modules")
	}

	// Parser should be first (most executions)
	if report.TopModules[0].ModuleName != "parser" {
		t.Errorf("expected parser first, got %s", report.TopModules[0].ModuleName)
	}
	if report.TopModules[0].Executions < 5 {
		t.Errorf("expected parser executions >= 5, got %d", report.TopModules[0].Executions)
	}

	// All should have 100% success rate
	for _, mod := range report.TopModules {
		if mod.SuccessRate != 100.0 {
			t.Errorf("expected 100%% success for %s, got %.2f%%", mod.ModuleName, mod.SuccessRate)
		}
	}
}

// TestGetTopOperations verifies top operations ranking
func TestGetTopOperations(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	// Execute operations with different frequencies
	for i := 0; i < 10; i++ {
		tracker.TrackOperation(ctx, "frequent-op", SpanKindInternal, func(ctx context.Context, span *Span) error {
			return nil
		})
	}
	for i := 0; i < 3; i++ {
		tracker.TrackOperation(ctx, "rare-op", SpanKindInternal, func(ctx context.Context, span *Span) error {
			return nil
		})
	}

	dashboard := NewDashboard(tracker)
	report := dashboard.GenerateReport()

	// Verify top operations
	if len(report.TopOperations) == 0 {
		t.Fatal("expected some operations")
	}

	// frequent-op should be first
	if report.TopOperations[0].OperationName != "frequent-op" {
		t.Errorf("expected frequent-op first, got %s", report.TopOperations[0].OperationName)
	}
	if report.TopOperations[0].TotalCalls != 10 {
		t.Errorf("expected 10 calls, got %d", report.TopOperations[0].TotalCalls)
	}
}

// TestRenderText verifies text rendering
func TestRenderText(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Add some activity
	ctx := context.Background()
	tracker.TrackModuleExecution(ctx, "parser", "process", func(ctx context.Context, span *Span) error {
		return nil
	})

	dashboard := NewDashboard(tracker)
	text := dashboard.RenderText()

	// Verify output contains expected sections
	if !strings.Contains(text, "GoMeta Observability Dashboard") {
		t.Error("missing dashboard title")
	}
	if !strings.Contains(text, "Metrics Summary:") {
		t.Error("missing metrics summary")
	}
	if !strings.Contains(text, "Tracing Summary:") {
		t.Error("missing tracing summary")
	}
	if !strings.Contains(text, "Uptime:") {
		t.Error("missing uptime")
	}
	if !strings.Contains(text, "Timestamp:") {
		t.Error("missing timestamp")
	}
}

// TestRenderJSON verifies JSON rendering
func TestRenderJSON(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	dashboard := NewDashboard(tracker)
	jsonStr, err := dashboard.RenderJSON()

	if err != nil {
		t.Fatalf("RenderJSON failed: %v", err)
	}

	// Verify valid JSON
	var report DashboardReport
	if err := json.Unmarshal([]byte(jsonStr), &report); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Verify structure
	if report.Timestamp.IsZero() {
		t.Error("timestamp not in JSON")
	}
	if report.Uptime == "" {
		t.Error("uptime not in JSON")
	}
}

// TestRenderCompact verifies compact rendering
func TestRenderCompact(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Add some activity
	ctx := context.Background()
	tracker.TrackOperation(ctx, "test", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return nil
	})

	dashboard := NewDashboard(tracker)
	compact := dashboard.RenderCompact()

	// Verify one-line format
	if strings.Count(compact, "\n") > 0 {
		t.Error("compact output should be single line")
	}
	if !strings.Contains(compact, "Uptime:") {
		t.Error("missing uptime")
	}
	if !strings.Contains(compact, "Metrics:") {
		t.Error("missing metrics count")
	}
	if !strings.Contains(compact, "Traces:") {
		t.Error("missing traces count")
	}
	if !strings.Contains(compact, "Spans:") {
		t.Error("missing spans count")
	}
	if !strings.Contains(compact, "Error Rate:") {
		t.Error("missing error rate")
	}
}

// TestGetMetricValue verifies metric value retrieval
func TestGetMetricValue(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	// Add metrics
	metrics.IncrementCounter("test.counter", 42)
	metrics.SetGauge("test.gauge", 3.14)

	dashboard := NewDashboard(tracker)

	// Get counter
	val, found := dashboard.GetMetricValue("test.counter")
	if !found {
		t.Error("counter not found")
	}
	if val != 42 {
		t.Errorf("expected 42, got %f", val)
	}

	// Get gauge
	val, found = dashboard.GetMetricValue("test.gauge")
	if !found {
		t.Error("gauge not found")
	}
	if val != 3.14 {
		t.Errorf("expected 3.14, got %f", val)
	}

	// Get non-existent
	_, found = dashboard.GetMetricValue("nonexistent")
	if found {
		t.Error("nonexistent metric should not be found")
	}
}

// TestDashboardWithNoData verifies dashboard with empty data
func TestDashboardWithNoData(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	dashboard := NewDashboard(tracker)
	report := dashboard.GenerateReport()

	// Should not crash with empty data
	if report == nil {
		t.Fatal("report is nil")
	}
	if len(report.TopModules) != 0 {
		t.Error("expected empty top modules")
	}
	if len(report.TopOperations) != 0 {
		t.Error("expected empty top operations")
	}

	// Text rendering should work
	text := dashboard.RenderText()
	if text == "" {
		t.Error("text rendering returned empty string")
	}

	// JSON rendering should work
	jsonStr, err := dashboard.RenderJSON()
	if err != nil {
		t.Errorf("JSON rendering failed: %v", err)
	}
	if jsonStr == "" {
		t.Error("JSON rendering returned empty string")
	}

	// Compact rendering should work
	compact := dashboard.RenderCompact()
	if compact == "" {
		t.Error("compact rendering returned empty string")
	}
}

// TestDashboardWithNilCollectors verifies dashboard with nil collectors
func TestDashboardWithNilCollectors(t *testing.T) {
	// Tracker with nil collectors
	tracker := NewPerformanceTracker(nil, nil)

	dashboard := NewDashboard(tracker)
	report := dashboard.GenerateReport()

	// Should not crash
	if report == nil {
		t.Fatal("report is nil")
	}

	// Metrics breakdown should be zero
	if report.Metrics.Counters != 0 {
		t.Error("expected zero counters")
	}

	// Traces breakdown should be zero
	if report.Traces.TotalTraces != 0 {
		t.Error("expected zero traces")
	}
}

// TestFormatDuration verifies duration formatting
func TestFormatDuration(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)
	dashboard := NewDashboard(tracker)

	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{
			name:     "seconds",
			duration: 30 * time.Second,
			expected: "30s",
		},
		{
			name:     "minutes",
			duration: 2*time.Minute + 30*time.Second,
			expected: "2m 30s",
		},
		{
			name:     "hours",
			duration: 1*time.Hour + 30*time.Minute,
			expected: "1h 30m",
		},
		{
			name:     "days",
			duration: 2*24*time.Hour + 3*time.Hour,
			expected: "2d 3h",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatted := dashboard.formatDuration(tt.duration)
			if formatted != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, formatted)
			}
		})
	}
}

// TestModuleStatsCalculation verifies module statistics calculation
func TestModuleStatsCalculation(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	ctx := context.Background()

	// Execute module with successes and failures
	for i := 0; i < 8; i++ {
		tracker.TrackModuleExecution(ctx, "test-module", "process", func(ctx context.Context, span *Span) error {
			return nil // Success
		})
	}

	for i := 0; i < 2; i++ {
		tracker.TrackModuleExecution(ctx, "test-module", "process", func(ctx context.Context, span *Span) error {
			return context.DeadlineExceeded // Failure
		})
	}

	dashboard := NewDashboard(tracker)
	report := dashboard.GenerateReport()

	// Find test-module stats
	var stats *ModuleStats
	for i := range report.TopModules {
		if report.TopModules[i].ModuleName == "test-module" {
			stats = &report.TopModules[i]
			break
		}
	}

	if stats == nil {
		t.Fatal("test-module not found in top modules")
	}

	// Verify calculations
	if stats.Successes != 8 {
		t.Errorf("expected 8 successes, got %d", stats.Successes)
	}
	if stats.Failures != 2 {
		t.Errorf("expected 2 failures, got %d", stats.Failures)
	}

	expectedRate := 80.0 // 8/10 * 100
	if stats.SuccessRate != expectedRate {
		t.Errorf("expected success rate %.2f%%, got %.2f%%", expectedRate, stats.SuccessRate)
	}
}
