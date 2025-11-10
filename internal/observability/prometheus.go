// Package observability provides Prometheus format metrics export.
//
// This file implements the Prometheus text exposition format as specified in:
// https://prometheus.io/docs/instrumenting/exposition_formats/
package observability

import (
	"bytes"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// PrometheusExporter handles exporting metrics in Prometheus text format.
type PrometheusExporter struct {
	collector *MetricsCollector
	help      map[string]string // metric_name -> help text
}

// NewPrometheusExporter creates a new Prometheus exporter.
//
// Parameters:
//   - collector: The MetricsCollector to export from
//
// Returns:
//   - *PrometheusExporter: Initialized exporter ready for use
//
// Example:
//
//	collector := NewMetricsCollector()
//	exporter := NewPrometheusExporter(collector)
//	output := exporter.Export()
func NewPrometheusExporter(collector *MetricsCollector) *PrometheusExporter {
	return &PrometheusExporter{
		collector: collector,
		help:      make(map[string]string),
	}
}

// SetHelp sets the help text for a metric.
//
// Help text provides human-readable descriptions for metrics and appears
// in the Prometheus format output as HELP comments.
//
// Parameters:
//   - name: Metric name
//   - help: Help text description
//
// Example:
//
//	exporter.SetHelp("modules.executed.total", "Total number of modules executed")
func (pe *PrometheusExporter) SetHelp(name, help string) {
	pe.help[name] = help
}

// Export exports all metrics in Prometheus text format.
//
// The output follows the Prometheus text exposition format:
//   - HELP comments describe each metric
//   - TYPE comments specify the metric type
//   - Labels are formatted as key="value" pairs
//   - Histograms include buckets, _sum, and _count
//
// Returns:
//   - string: Prometheus-formatted metrics output
//
// Example:
//
//	output := exporter.Export()
//	// Output includes:
//	// # HELP modules_executed_total Total number of modules executed
//	// # TYPE modules_executed_total counter
//	// modules_executed_total{module="parser"} 42
func (pe *PrometheusExporter) Export() string {
	var buf bytes.Buffer

	pe.collector.mu.RLock()
	defer pe.collector.mu.RUnlock()

	// Export counters
	pe.exportCounters(&buf)

	// Export gauges
	pe.exportGauges(&buf)

	// Export histograms
	pe.exportHistograms(&buf)

	// Export summaries
	pe.exportSummaries(&buf)

	return buf.String()
}

// exportCounters exports all counter metrics.
func (pe *PrometheusExporter) exportCounters(buf *bytes.Buffer) {
	// Get sorted counter names for deterministic output
	names := make([]string, 0, len(pe.collector.counters))
	for name := range pe.collector.counters {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		counter := pe.collector.counters[name]
		promName := sanitizeMetricName(name)

		// Write HELP comment
		if help, exists := pe.help[name]; exists {
			fmt.Fprintf(buf, "# HELP %s %s\n", promName, help)
		}

		// Write TYPE comment
		fmt.Fprintf(buf, "# TYPE %s counter\n", promName)

		// Write metric value
		counter.mu.Lock()
		value := counter.value
		counter.mu.Unlock()

		labels := pe.collector.labels[name]
		fmt.Fprintf(buf, "%s%s %d\n", promName, formatLabels(labels), value)
		buf.WriteString("\n")
	}
}

// exportGauges exports all gauge metrics.
func (pe *PrometheusExporter) exportGauges(buf *bytes.Buffer) {
	// Get sorted gauge names for deterministic output
	names := make([]string, 0, len(pe.collector.gauges))
	for name := range pe.collector.gauges {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		gauge := pe.collector.gauges[name]
		promName := sanitizeMetricName(name)

		// Write HELP comment
		if help, exists := pe.help[name]; exists {
			fmt.Fprintf(buf, "# HELP %s %s\n", promName, help)
		}

		// Write TYPE comment
		fmt.Fprintf(buf, "# TYPE %s gauge\n", promName)

		// Write metric value
		gauge.mu.Lock()
		value := gauge.value
		gauge.mu.Unlock()

		labels := pe.collector.labels[name]
		fmt.Fprintf(buf, "%s%s %g\n", promName, formatLabels(labels), value)
		buf.WriteString("\n")
	}
}

// exportHistograms exports all histogram metrics.
func (pe *PrometheusExporter) exportHistograms(buf *bytes.Buffer) {
	// Get sorted histogram names for deterministic output
	names := make([]string, 0, len(pe.collector.histograms))
	for name := range pe.collector.histograms {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		histogram := pe.collector.histograms[name]
		promName := sanitizeMetricName(name)

		// Write HELP comment
		if help, exists := pe.help[name]; exists {
			fmt.Fprintf(buf, "# HELP %s %s\n", promName, help)
		}

		// Write TYPE comment
		fmt.Fprintf(buf, "# TYPE %s histogram\n", promName)

		histogram.mu.Lock()
		buckets := histogram.buckets
		sum := histogram.sum
		count := histogram.count
		histogram.mu.Unlock()

		labels := pe.collector.labels[name]
		baseLabels := copyLabels(labels)

		// Export buckets
		bucketBounds := []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000}
		for _, bound := range bucketBounds {
			bucketLabels := copyLabels(baseLabels)
			bucketLabels["le"] = fmt.Sprintf("%g", bound)
			bucketCount := buckets[bound]
			fmt.Fprintf(buf, "%s_bucket%s %d\n", promName, formatLabels(bucketLabels), bucketCount)
		}

		// Export +Inf bucket
		infLabels := copyLabels(baseLabels)
		infLabels["le"] = "+Inf"
		fmt.Fprintf(buf, "%s_bucket%s %d\n", promName, formatLabels(infLabels), count)

		// Export sum
		fmt.Fprintf(buf, "%s_sum%s %g\n", promName, formatLabels(baseLabels), sum)

		// Export count
		fmt.Fprintf(buf, "%s_count%s %d\n", promName, formatLabels(baseLabels), count)
		buf.WriteString("\n")
	}
}

// exportSummaries exports all summary metrics.
func (pe *PrometheusExporter) exportSummaries(buf *bytes.Buffer) {
	// Get sorted summary names for deterministic output
	names := make([]string, 0, len(pe.collector.summaries))
	for name := range pe.collector.summaries {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		summary := pe.collector.summaries[name]
		promName := sanitizeMetricName(name)

		// Write HELP comment
		if help, exists := pe.help[name]; exists {
			fmt.Fprintf(buf, "# HELP %s %s\n", promName, help)
		}

		// Write TYPE comment
		fmt.Fprintf(buf, "# TYPE %s summary\n", promName)

		summary.mu.Lock()
		sum := summary.sum
		count := summary.count
		summary.mu.Unlock()

		labels := pe.collector.labels[name]

		// Export sum
		fmt.Fprintf(buf, "%s_sum%s %g\n", promName, formatLabels(labels), sum)

		// Export count
		fmt.Fprintf(buf, "%s_count%s %d\n", promName, formatLabels(labels), count)
		buf.WriteString("\n")
	}
}

// sanitizeMetricName converts a metric name to Prometheus format.
//
// Prometheus metric names must match [a-zA-Z_:][a-zA-Z0-9_:]*
// This function replaces dots with underscores.
func sanitizeMetricName(name string) string {
	return strings.ReplaceAll(name, ".", "_")
}

// formatLabels formats labels in Prometheus format: {key1="value1",key2="value2"}
//
// If no labels, returns empty string.
// Labels are sorted by key for deterministic output.
func formatLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}

	// Sort keys for deterministic output
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build label string
	var parts []string
	for _, k := range keys {
		v := labels[k]
		// Escape quotes and backslashes in values
		v = strings.ReplaceAll(v, "\\", "\\\\")
		v = strings.ReplaceAll(v, "\"", "\\\"")
		parts = append(parts, fmt.Sprintf("%s=\"%s\"", k, v))
	}

	return "{" + strings.Join(parts, ",") + "}"
}

// copyLabels creates a copy of a labels map.
func copyLabels(labels map[string]string) map[string]string {
	if labels == nil {
		return make(map[string]string)
	}

	copy := make(map[string]string, len(labels))
	for k, v := range labels {
		copy[k] = v
	}
	return copy
}

// Handler returns an HTTP handler that exports metrics in Prometheus format.
//
// This handler is compatible with Prometheus scraping and can be registered
// at any HTTP path (commonly /metrics).
//
// Returns:
//   - http.HandlerFunc: Handler that serves Prometheus metrics
//
// Example:
//
//	collector := NewMetricsCollector()
//	exporter := NewPrometheusExporter(collector)
//	http.Handle("/metrics", exporter.Handler())
//	http.ListenAndServe(":9090", nil)
func (pe *PrometheusExporter) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Export metrics
		output := pe.Export()

		// Set content type for Prometheus
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

		// Write output
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(output))
	}
}
