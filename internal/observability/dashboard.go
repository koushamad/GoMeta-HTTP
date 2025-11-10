// Package observability provides metrics dashboard and visualization.
//
// This file implements a programmatic dashboard for displaying metrics
// and performance data in various formats (text, JSON, structured).
package observability

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Dashboard provides metrics visualization and summary.
type Dashboard struct {
	tracker *PerformanceTracker
}

// NewDashboard creates a new metrics dashboard.
//
// Parameters:
//   - tracker: Performance tracker with metrics/traces
//
// Returns:
//   - *Dashboard: Initialized dashboard
//
// Example:
//
//	dashboard := NewDashboard(tracker)
//	report := dashboard.GenerateReport()
//	fmt.Println(report)
func NewDashboard(tracker *PerformanceTracker) *Dashboard {
	return &Dashboard{
		tracker: tracker,
	}
}

// DashboardReport contains dashboard data.
type DashboardReport struct {
	Timestamp      time.Time                `json:"timestamp"`
	Uptime         string                   `json:"uptime"`
	Summary        DashboardSummary         `json:"summary"`
	Metrics        DashboardMetrics         `json:"metrics"`
	Traces         DashboardTraces          `json:"traces"`
	TopModules     []ModuleStats            `json:"top_modules"`
	TopOperations  []OperationStats         `json:"top_operations"`
}

// DashboardSummary contains high-level summary.
type DashboardSummary struct {
	TotalMetrics      int     `json:"total_metrics"`
	ActiveSpans       int     `json:"active_spans"`
	CompletedSpans    int     `json:"completed_spans"`
	UptimeSeconds     float64 `json:"uptime_seconds"`
}

// DashboardMetrics contains metrics breakdown.
type DashboardMetrics struct {
	Counters   int `json:"counters"`
	Gauges     int `json:"gauges"`
	Histograms int `json:"histograms"`
	Summaries  int `json:"summaries"`
}

// DashboardTraces contains tracing summary.
type DashboardTraces struct {
	TotalTraces    int     `json:"total_traces"`
	ActiveTraces   int     `json:"active_traces"`
	AverageSpans   float64 `json:"average_spans_per_trace"`
	ErrorRate      float64 `json:"error_rate"`
}

// ModuleStats contains per-module statistics.
type ModuleStats struct {
	ModuleName      string  `json:"module_name"`
	Executions      int64   `json:"executions"`
	Successes       int64   `json:"successes"`
	Failures        int64   `json:"failures"`
	SuccessRate     float64 `json:"success_rate"`
	AverageDuration float64 `json:"average_duration_ms"`
}

// OperationStats contains per-operation statistics.
type OperationStats struct {
	OperationName   string  `json:"operation_name"`
	TotalCalls      int64   `json:"total_calls"`
	SuccessRate     float64 `json:"success_rate"`
	AverageDuration float64 `json:"average_duration_ms"`
}

// GenerateReport generates a complete dashboard report.
//
// Returns:
//   - *DashboardReport: Complete report with all metrics
func (d *Dashboard) GenerateReport() *DashboardReport {
	snapshot := d.tracker.TakeSnapshot()

	report := &DashboardReport{
		Timestamp: snapshot.Timestamp,
		Uptime:    d.formatDuration(time.Duration(snapshot.UptimeSeconds) * time.Second),
		Summary: DashboardSummary{
			TotalMetrics:   snapshot.TotalMetrics,
			ActiveSpans:    snapshot.ActiveSpans,
			CompletedSpans: snapshot.CompletedSpans,
			UptimeSeconds:  snapshot.UptimeSeconds,
		},
	}

	// Collect metrics breakdown
	if d.tracker.GetMetricsCollector() != nil {
		report.Metrics = d.getMetricsBreakdown()
	}

	// Collect traces breakdown
	if d.tracker.GetTraceCollector() != nil {
		report.Traces = d.getTracesBreakdown()
	}

	// Collect module stats
	report.TopModules = d.getTopModules(10)

	// Collect operation stats
	report.TopOperations = d.getTopOperations(10)

	return report
}

// getMetricsBreakdown returns metrics breakdown by type.
func (d *Dashboard) getMetricsBreakdown() DashboardMetrics {
	collector := d.tracker.GetMetricsCollector()
	if collector == nil {
		return DashboardMetrics{}
	}

	metrics := collector.GetAllMetrics()
	breakdown := DashboardMetrics{}

	for _, metric := range metrics {
		switch metric.Type {
		case MetricTypeCounter:
			breakdown.Counters++
		case MetricTypeGauge:
			breakdown.Gauges++
		case MetricTypeHistogram:
			breakdown.Histograms++
		case MetricTypeSummary:
			breakdown.Summaries++
		}
	}

	return breakdown
}

// getTracesBreakdown returns tracing summary.
func (d *Dashboard) getTracesBreakdown() DashboardTraces {
	collector := d.tracker.GetTraceCollector()
	if collector == nil {
		return DashboardTraces{}
	}

	spans := collector.GetAllSpans()

	// Count unique traces
	traceIDs := make(map[string]bool)
	errorCount := 0

	for _, span := range spans {
		traceIDs[span.TraceID] = true
		if span.Status == SpanStatusError {
			errorCount++
		}
	}

	totalSpans := len(spans)
	totalTraces := len(traceIDs)

	averageSpans := 0.0
	if totalTraces > 0 {
		averageSpans = float64(totalSpans) / float64(totalTraces)
	}

	errorRate := 0.0
	if totalSpans > 0 {
		errorRate = float64(errorCount) / float64(totalSpans) * 100
	}

	return DashboardTraces{
		TotalTraces:  totalTraces,
		ActiveTraces: collector.GetActiveSpanCount(),
		AverageSpans: averageSpans,
		ErrorRate:    errorRate,
	}
}

// getTopModules returns top modules by execution count.
func (d *Dashboard) getTopModules(limit int) []ModuleStats {
	collector := d.tracker.GetMetricsCollector()
	if collector == nil {
		return []ModuleStats{}
	}

	// Collect module metrics
	moduleStats := make(map[string]*ModuleStats)
	metrics := collector.GetAllMetrics()

	for _, metric := range metrics {
		// Look for module metrics (format: module.{name}.{phase}.{metric})
		if strings.HasPrefix(metric.Name, "module.") {
			parts := strings.Split(metric.Name, ".")
			if len(parts) >= 4 {
				moduleName := parts[1]
				phase := parts[2]
				metricType := parts[3]

				if _, exists := moduleStats[moduleName]; !exists {
					moduleStats[moduleName] = &ModuleStats{
						ModuleName: moduleName,
					}
				}

				stat := moduleStats[moduleName]

				// Aggregate across all phases
				if metricType == "total" {
					stat.Executions += int64(metric.Value)
				} else if metricType == "success" {
					stat.Successes += int64(metric.Value)
				} else if metricType == "failure" {
					stat.Failures += int64(metric.Value)
				} else if metricType == "duration" && strings.Contains(metric.Name, "_sum") {
					// Duration histogram sum
					if stat.Executions > 0 {
						stat.AverageDuration = metric.Value / float64(stat.Executions)
					}
				}

				// Calculate success rate
				total := stat.Successes + stat.Failures
				if total > 0 {
					stat.SuccessRate = float64(stat.Successes) / float64(total) * 100
				}

				// Update phase-specific tracking
				_ = phase // Used for aggregation above
			}
		}
	}

	// Convert to slice and sort
	stats := make([]ModuleStats, 0, len(moduleStats))
	for _, stat := range moduleStats {
		stats = append(stats, *stat)
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Executions > stats[j].Executions
	})

	if len(stats) > limit {
		stats = stats[:limit]
	}

	return stats
}

// getTopOperations returns top operations by call count.
func (d *Dashboard) getTopOperations(limit int) []OperationStats {
	collector := d.tracker.GetMetricsCollector()
	if collector == nil {
		return []OperationStats{}
	}

	// Collect operation metrics
	opStats := make(map[string]*OperationStats)
	metrics := collector.GetAllMetrics()

	for _, metric := range metrics {
		// Look for operation metrics (any .total, .success, .failure, .duration)
		if strings.HasSuffix(metric.Name, ".total") {
			opName := strings.TrimSuffix(metric.Name, ".total")

			if _, exists := opStats[opName]; !exists {
				opStats[opName] = &OperationStats{
					OperationName: opName,
				}
			}

			opStats[opName].TotalCalls = int64(metric.Value)
		}
	}

	// Get success/failure rates
	for opName, stat := range opStats {
		successMetric := opName + ".success"
		failureMetric := opName + ".failure"

		var successes, failures int64
		for _, metric := range metrics {
			if metric.Name == successMetric {
				successes = int64(metric.Value)
			} else if metric.Name == failureMetric {
				failures = int64(metric.Value)
			}
		}

		total := successes + failures
		if total > 0 {
			stat.SuccessRate = float64(successes) / float64(total) * 100
		}
	}

	// Convert to slice and sort
	stats := make([]OperationStats, 0, len(opStats))
	for _, stat := range opStats {
		stats = append(stats, *stat)
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].TotalCalls > stats[j].TotalCalls
	})

	if len(stats) > limit {
		stats = stats[:limit]
	}

	return stats
}

// RenderText renders the dashboard as formatted text.
//
// Returns:
//   - string: Text representation of dashboard
func (d *Dashboard) RenderText() string {
	report := d.GenerateReport()
	var buf strings.Builder

	// Header
	buf.WriteString("╔══════════════════════════════════════════════════════════════╗\n")
	buf.WriteString("║          GoMeta Observability Dashboard                      ║\n")
	buf.WriteString("╚══════════════════════════════════════════════════════════════╝\n")
	buf.WriteString("\n")

	// Summary
	buf.WriteString(fmt.Sprintf("Timestamp: %s\n", report.Timestamp.Format(time.RFC3339)))
	buf.WriteString(fmt.Sprintf("Uptime:    %s\n", report.Uptime))
	buf.WriteString("\n")

	// Metrics Summary
	buf.WriteString("Metrics Summary:\n")
	buf.WriteString(fmt.Sprintf("  Total Metrics:    %d\n", report.Summary.TotalMetrics))
	buf.WriteString(fmt.Sprintf("  Counters:         %d\n", report.Metrics.Counters))
	buf.WriteString(fmt.Sprintf("  Gauges:           %d\n", report.Metrics.Gauges))
	buf.WriteString(fmt.Sprintf("  Histograms:       %d\n", report.Metrics.Histograms))
	buf.WriteString(fmt.Sprintf("  Summaries:        %d\n", report.Metrics.Summaries))
	buf.WriteString("\n")

	// Traces Summary
	buf.WriteString("Tracing Summary:\n")
	buf.WriteString(fmt.Sprintf("  Total Traces:     %d\n", report.Traces.TotalTraces))
	buf.WriteString(fmt.Sprintf("  Active Traces:    %d\n", report.Traces.ActiveTraces))
	buf.WriteString(fmt.Sprintf("  Completed Spans:  %d\n", report.Summary.CompletedSpans))
	buf.WriteString(fmt.Sprintf("  Active Spans:     %d\n", report.Summary.ActiveSpans))
	buf.WriteString(fmt.Sprintf("  Avg Spans/Trace:  %.2f\n", report.Traces.AverageSpans))
	buf.WriteString(fmt.Sprintf("  Error Rate:       %.2f%%\n", report.Traces.ErrorRate))
	buf.WriteString("\n")

	// Top Modules
	if len(report.TopModules) > 0 {
		buf.WriteString("Top Modules (by executions):\n")
		buf.WriteString("  Module          Executions  Success Rate  Avg Duration\n")
		buf.WriteString("  ─────────────────────────────────────────────────────────\n")
		for _, mod := range report.TopModules {
			buf.WriteString(fmt.Sprintf("  %-15s %-11d %.2f%%       %.2fms\n",
				mod.ModuleName, mod.Executions, mod.SuccessRate, mod.AverageDuration))
		}
		buf.WriteString("\n")
	}

	// Top Operations
	if len(report.TopOperations) > 0 {
		buf.WriteString("Top Operations (by calls):\n")
		buf.WriteString("  Operation                      Calls       Success Rate\n")
		buf.WriteString("  ──────────────────────────────────────────────────────────\n")
		for _, op := range report.TopOperations {
			name := op.OperationName
			if len(name) > 30 {
				name = name[:27] + "..."
			}
			buf.WriteString(fmt.Sprintf("  %-30s %-11d %.2f%%\n",
				name, op.TotalCalls, op.SuccessRate))
		}
	}

	return buf.String()
}

// RenderJSON renders the dashboard as JSON.
//
// Returns:
//   - string: JSON representation of dashboard
//   - error: Marshaling error, if any
func (d *Dashboard) RenderJSON() (string, error) {
	report := d.GenerateReport()
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// RenderCompact renders a compact one-line summary.
//
// Returns:
//   - string: Compact summary
//
// Example:
//
//	"Uptime: 1h23m | Metrics: 42 | Traces: 15 | Spans: 127 | Error Rate: 2.1%"
func (d *Dashboard) RenderCompact() string {
	report := d.GenerateReport()
	return fmt.Sprintf("Uptime: %s | Metrics: %d | Traces: %d | Spans: %d | Error Rate: %.1f%%",
		report.Uptime,
		report.Summary.TotalMetrics,
		report.Traces.TotalTraces,
		report.Summary.CompletedSpans,
		report.Traces.ErrorRate)
}

// formatDuration formats a duration for display.
func (d *Dashboard) formatDuration(duration time.Duration) string {
	if duration < time.Minute {
		return fmt.Sprintf("%.0fs", duration.Seconds())
	} else if duration < time.Hour {
		totalSeconds := int(duration.Seconds())
		minutes := totalSeconds / 60
		seconds := totalSeconds % 60
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	} else if duration < 24*time.Hour {
		totalMinutes := int(duration.Minutes())
		hours := totalMinutes / 60
		minutes := totalMinutes % 60
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else {
		totalHours := int(duration.Hours())
		days := totalHours / 24
		hours := totalHours % 24
		return fmt.Sprintf("%dd %dh", days, hours)
	}
}

// GetMetricValue retrieves a specific metric value for dashboard widgets.
//
// Parameters:
//   - name: Metric name
//
// Returns:
//   - float64: Metric value
//   - bool: True if found
func (d *Dashboard) GetMetricValue(name string) (float64, bool) {
	collector := d.tracker.GetMetricsCollector()
	if collector == nil {
		return 0, false
	}

	// Try counter
	if val := collector.GetCounter(name); val != 0 {
		return float64(val), true
	}

	// Try gauge
	if val := collector.GetGauge(name); val != 0 {
		return val, true
	}

	return 0, false
}
