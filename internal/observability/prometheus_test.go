package observability

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ================================================================================
// Prometheus Export Tests
// ================================================================================

// TestPrometheusExport_Counter verifies counter export in Prometheus format
func TestPrometheusExport_Counter(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add counter
	collector.IncrementCounter("test.counter", 42)
	exporter.SetHelp("test.counter", "Test counter metric")

	// Export
	output := exporter.Export()

	// Verify output contains HELP, TYPE, and value
	if !strings.Contains(output, "# HELP test_counter Test counter metric") {
		t.Error("missing HELP comment")
	}
	if !strings.Contains(output, "# TYPE test_counter counter") {
		t.Error("missing TYPE comment")
	}
	if !strings.Contains(output, "test_counter 42") {
		t.Errorf("missing counter value, got:\n%s", output)
	}
}

// TestPrometheusExport_CounterWithLabels verifies counter with labels
func TestPrometheusExport_CounterWithLabels(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add counter with labels
	collector.IncrementCounter("requests.total", 100)
	collector.SetLabels("requests.total", map[string]string{
		"method": "GET",
		"status": "200",
	})

	// Export
	output := exporter.Export()

	// Verify labels are formatted correctly
	// Labels should be sorted alphabetically: method, status
	expectedPattern := `requests_total{method="GET",status="200"} 100`
	if !strings.Contains(output, expectedPattern) {
		t.Errorf("labels not formatted correctly, expected pattern: %s\ngot:\n%s", expectedPattern, output)
	}
}

// TestPrometheusExport_Gauge verifies gauge export
func TestPrometheusExport_Gauge(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add gauge
	collector.SetGauge("memory.heap_mb", 128.5)
	exporter.SetHelp("memory.heap_mb", "Heap memory in megabytes")

	// Export
	output := exporter.Export()

	// Verify output
	if !strings.Contains(output, "# HELP memory_heap_mb Heap memory in megabytes") {
		t.Error("missing HELP comment")
	}
	if !strings.Contains(output, "# TYPE memory_heap_mb gauge") {
		t.Error("missing TYPE comment")
	}
	if !strings.Contains(output, "memory_heap_mb 128.5") {
		t.Errorf("missing gauge value, got:\n%s", output)
	}
}

// TestPrometheusExport_Histogram verifies histogram export with buckets
func TestPrometheusExport_Histogram(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add histogram values
	collector.RecordHistogram("request.duration", 5.0)
	collector.RecordHistogram("request.duration", 15.0)
	collector.RecordHistogram("request.duration", 150.0)
	exporter.SetHelp("request.duration", "Request duration in milliseconds")

	// Export
	output := exporter.Export()

	// Verify HELP and TYPE
	if !strings.Contains(output, "# HELP request_duration Request duration in milliseconds") {
		t.Error("missing HELP comment")
	}
	if !strings.Contains(output, "# TYPE request_duration histogram") {
		t.Error("missing TYPE comment")
	}

	// Verify buckets
	// Value 5.0 is in buckets: 5, 10, 25, ..., +Inf
	// Value 15.0 is in buckets: 25, 50, ..., +Inf (NOT 10, since 15 > 10)
	// Value 150.0 is in buckets: 250, 500, ..., +Inf
	if !strings.Contains(output, `request_duration_bucket{le="5"} 1`) {
		t.Errorf("bucket le=5 incorrect, got:\n%s", output)
	}
	if !strings.Contains(output, `request_duration_bucket{le="10"} 1`) {
		t.Errorf("bucket le=10 incorrect, got:\n%s", output)
	}
	if !strings.Contains(output, `request_duration_bucket{le="25"} 2`) {
		t.Errorf("bucket le=25 incorrect, got:\n%s", output)
	}
	if !strings.Contains(output, `request_duration_bucket{le="100"} 2`) {
		t.Errorf("bucket le=100 incorrect, got:\n%s", output)
	}
	if !strings.Contains(output, `request_duration_bucket{le="250"} 3`) {
		t.Errorf("bucket le=250 incorrect, got:\n%s", output)
	}

	// Verify +Inf bucket (should contain all values)
	if !strings.Contains(output, `request_duration_bucket{le="+Inf"} 3`) {
		t.Errorf("bucket le=+Inf incorrect, got:\n%s", output)
	}

	// Verify sum (5 + 15 + 150 = 170)
	if !strings.Contains(output, "request_duration_sum 170") {
		t.Errorf("sum incorrect, got:\n%s", output)
	}

	// Verify count
	if !strings.Contains(output, "request_duration_count 3") {
		t.Errorf("count incorrect, got:\n%s", output)
	}
}

// TestPrometheusExport_HistogramWithLabels verifies histogram with labels
func TestPrometheusExport_HistogramWithLabels(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add histogram with labels
	collector.RecordHistogram("module.duration", 42.0)
	collector.SetLabels("module.duration", map[string]string{
		"module": "parser",
	})

	// Export
	output := exporter.Export()

	// Verify bucket labels include both 'le' and 'module'
	// Labels should be sorted: le, module
	if !strings.Contains(output, `module_duration_bucket{le="50",module="parser"}`) {
		t.Errorf("bucket labels incorrect, got:\n%s", output)
	}

	// Verify sum and count also have labels
	if !strings.Contains(output, `module_duration_sum{module="parser"}`) {
		t.Errorf("sum labels incorrect, got:\n%s", output)
	}
	if !strings.Contains(output, `module_duration_count{module="parser"}`) {
		t.Errorf("count labels incorrect, got:\n%s", output)
	}
}

// TestPrometheusExport_Summary verifies summary export
func TestPrometheusExport_Summary(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add summary values
	collector.RecordSummary("latency.ms", 10.0)
	collector.RecordSummary("latency.ms", 20.0)
	collector.RecordSummary("latency.ms", 30.0)
	exporter.SetHelp("latency.ms", "Latency in milliseconds")

	// Export
	output := exporter.Export()

	// Verify HELP and TYPE
	if !strings.Contains(output, "# HELP latency_ms Latency in milliseconds") {
		t.Error("missing HELP comment")
	}
	if !strings.Contains(output, "# TYPE latency_ms summary") {
		t.Error("missing TYPE comment")
	}

	// Verify sum (10 + 20 + 30 = 60)
	if !strings.Contains(output, "latency_ms_sum 60") {
		t.Errorf("sum incorrect, got:\n%s", output)
	}

	// Verify count
	if !strings.Contains(output, "latency_ms_count 3") {
		t.Errorf("count incorrect, got:\n%s", output)
	}
}

// TestPrometheusExport_MetricNameSanitization verifies dots are replaced with underscores
func TestPrometheusExport_MetricNameSanitization(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add metrics with dots in names
	collector.IncrementCounter("test.metric.with.dots", 1)
	collector.SetGauge("another.dotted.name", 42.0)

	// Export
	output := exporter.Export()

	// Verify dots are replaced with underscores
	if !strings.Contains(output, "test_metric_with_dots") {
		t.Errorf("metric name not sanitized, got:\n%s", output)
	}
	if !strings.Contains(output, "another_dotted_name") {
		t.Errorf("metric name not sanitized, got:\n%s", output)
	}

	// Verify original dots don't appear
	if strings.Contains(output, "test.metric.with.dots ") {
		t.Error("original metric name with dots should not appear")
	}
}

// TestPrometheusExport_LabelEscaping verifies label values are properly escaped
func TestPrometheusExport_LabelEscaping(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add metric with label value containing quotes and backslashes
	collector.IncrementCounter("test.metric", 1)
	collector.SetLabels("test.metric", map[string]string{
		"path": `C:\Program Files\test`,
		"msg":  `She said "hello"`,
	})

	// Export
	output := exporter.Export()

	// Verify backslashes are escaped
	if !strings.Contains(output, `C:\\Program Files\\test`) {
		t.Errorf("backslashes not escaped, got:\n%s", output)
	}

	// Verify quotes are escaped
	if !strings.Contains(output, `She said \"hello\"`) {
		t.Errorf("quotes not escaped, got:\n%s", output)
	}
}

// TestPrometheusExport_MixedMetrics verifies exporting multiple metric types
func TestPrometheusExport_MixedMetrics(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add various metrics
	collector.IncrementCounter("requests.total", 100)
	collector.SetGauge("memory.mb", 256.0)
	collector.RecordHistogram("duration.ms", 50.0)
	collector.RecordSummary("latency.ms", 25.0)

	// Export
	output := exporter.Export()

	// Verify all metrics are present
	if !strings.Contains(output, "requests_total 100") {
		t.Error("counter missing")
	}
	if !strings.Contains(output, "memory_mb 256") {
		t.Error("gauge missing")
	}
	if !strings.Contains(output, "duration_ms_count 1") {
		t.Error("histogram missing")
	}
	if !strings.Contains(output, "latency_ms_count 1") {
		t.Error("summary missing")
	}

	// Verify TYPE comments for each
	if !strings.Contains(output, "# TYPE requests_total counter") {
		t.Error("counter TYPE missing")
	}
	if !strings.Contains(output, "# TYPE memory_mb gauge") {
		t.Error("gauge TYPE missing")
	}
	if !strings.Contains(output, "# TYPE duration_ms histogram") {
		t.Error("histogram TYPE missing")
	}
	if !strings.Contains(output, "# TYPE latency_ms summary") {
		t.Error("summary TYPE missing")
	}
}

// TestPrometheusExport_EmptyCollector verifies exporting from empty collector
func TestPrometheusExport_EmptyCollector(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Export with no metrics
	output := exporter.Export()

	// Should be empty
	if strings.TrimSpace(output) != "" {
		t.Errorf("expected empty output, got:\n%s", output)
	}
}

// TestPrometheusExport_WithoutHelp verifies export works without help text
func TestPrometheusExport_WithoutHelp(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add metric without setting help
	collector.IncrementCounter("test.counter", 1)

	// Export
	output := exporter.Export()

	// Should not have HELP comment, but should have TYPE and value
	if strings.Contains(output, "# HELP test_counter") {
		t.Error("unexpected HELP comment")
	}
	if !strings.Contains(output, "# TYPE test_counter counter") {
		t.Error("missing TYPE comment")
	}
	if !strings.Contains(output, "test_counter 1") {
		t.Error("missing counter value")
	}
}

// TestPrometheusExport_DeterministicOutput verifies output is deterministic
func TestPrometheusExport_DeterministicOutput(t *testing.T) {
	// Create two identical collectors
	collector1 := NewMetricsCollector()
	collector2 := NewMetricsCollector()

	// Add metrics in different orders
	collector1.IncrementCounter("zebra", 1)
	collector1.IncrementCounter("alpha", 2)
	collector1.IncrementCounter("beta", 3)

	collector2.IncrementCounter("alpha", 2)
	collector2.IncrementCounter("zebra", 1)
	collector2.IncrementCounter("beta", 3)

	// Export
	exporter1 := NewPrometheusExporter(collector1)
	exporter2 := NewPrometheusExporter(collector2)

	output1 := exporter1.Export()
	output2 := exporter2.Export()

	// Outputs should be identical (sorted)
	if output1 != output2 {
		t.Errorf("output not deterministic:\nOutput 1:\n%s\n\nOutput 2:\n%s", output1, output2)
	}

	// Verify alphabetical ordering
	lines := strings.Split(output1, "\n")
	var metricLines []string
	for _, line := range lines {
		if !strings.HasPrefix(line, "#") && strings.TrimSpace(line) != "" {
			metricLines = append(metricLines, line)
		}
	}

	// Should see alpha, beta, zebra (alphabetical)
	if len(metricLines) < 3 {
		t.Fatal("not enough metric lines")
	}
	if !strings.HasPrefix(metricLines[0], "alpha") {
		t.Errorf("expected alpha first, got: %s", metricLines[0])
	}
	if !strings.HasPrefix(metricLines[1], "beta") {
		t.Errorf("expected beta second, got: %s", metricLines[1])
	}
	if !strings.HasPrefix(metricLines[2], "zebra") {
		t.Errorf("expected zebra third, got: %s", metricLines[2])
	}
}

// TestPrometheusExport_LabelSorting verifies labels are sorted
func TestPrometheusExport_LabelSorting(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add metric with multiple labels
	collector.IncrementCounter("test", 1)
	collector.SetLabels("test", map[string]string{
		"zebra": "z",
		"alpha": "a",
		"beta":  "b",
	})

	// Export
	output := exporter.Export()

	// Labels should appear in alphabetical order: alpha, beta, zebra
	expectedPattern := `test{alpha="a",beta="b",zebra="z"} 1`
	if !strings.Contains(output, expectedPattern) {
		t.Errorf("labels not sorted, expected pattern: %s\ngot:\n%s", expectedPattern, output)
	}
}

// ================================================================================
// Helper Function Tests
// ================================================================================

// TestSanitizeMetricName verifies metric name sanitization
func TestSanitizeMetricName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", "simple"},
		{"with.dots", "with_dots"},
		{"multiple.dots.here", "multiple_dots_here"},
		{"already_underscored", "already_underscored"},
		{"mixed.dots_and_underscores", "mixed_dots_and_underscores"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := sanitizeMetricName(tt.input)
			if result != tt.expected {
				t.Errorf("sanitizeMetricName(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestFormatLabels verifies label formatting
func TestFormatLabels(t *testing.T) {
	tests := []struct {
		name     string
		labels   map[string]string
		expected string
	}{
		{
			name:     "no labels",
			labels:   nil,
			expected: "",
		},
		{
			name:     "empty labels",
			labels:   map[string]string{},
			expected: "",
		},
		{
			name:     "single label",
			labels:   map[string]string{"key": "value"},
			expected: `{key="value"}`,
		},
		{
			name:     "multiple labels",
			labels:   map[string]string{"a": "1", "b": "2"},
			expected: `{a="1",b="2"}`,
		},
		{
			name:     "labels with quotes",
			labels:   map[string]string{"msg": `say "hello"`},
			expected: `{msg="say \"hello\""}`,
		},
		{
			name:     "labels with backslashes",
			labels:   map[string]string{"path": `C:\test`},
			expected: `{path="C:\\test"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatLabels(tt.labels)
			if result != tt.expected {
				t.Errorf("formatLabels() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// TestCopyLabels verifies label copying
func TestCopyLabels(t *testing.T) {
	// Test with nil
	copy1 := copyLabels(nil)
	if copy1 == nil {
		t.Error("copyLabels(nil) should return empty map, not nil")
	}

	// Test with labels
	original := map[string]string{"a": "1", "b": "2"}
	copy2 := copyLabels(original)

	// Modify copy
	copy2["c"] = "3"
	copy2["a"] = "modified"

	// Verify original unchanged
	if original["a"] != "1" {
		t.Error("original map was modified")
	}
	if _, exists := original["c"]; exists {
		t.Error("original map was modified")
	}
}

// ================================================================================
// HTTP Handler Tests
// ================================================================================

// TestPrometheusHandler verifies HTTP handler returns metrics
func TestPrometheusHandler(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Add some metrics
	collector.IncrementCounter("http.requests", 42)
	collector.SetGauge("memory.mb", 128.0)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()

	// Call handler
	handler := exporter.Handler()
	handler(w, req)

	// Verify response
	resp := w.Result()
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	// Check content type
	contentType := resp.Header.Get("Content-Type")
	expectedType := "text/plain; version=0.0.4; charset=utf-8"
	if contentType != expectedType {
		t.Errorf("expected content type %q, got %q", expectedType, contentType)
	}

	// Check body contains metrics
	body := w.Body.String()
	if !strings.Contains(body, "http_requests 42") {
		t.Errorf("expected counter in response, got:\n%s", body)
	}
	if !strings.Contains(body, "memory_mb 128") {
		t.Errorf("expected gauge in response, got:\n%s", body)
	}
}

// TestPrometheusHandler_EmptyMetrics verifies handler works with no metrics
func TestPrometheusHandler_EmptyMetrics(t *testing.T) {
	collector := NewMetricsCollector()
	exporter := NewPrometheusExporter(collector)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()

	// Call handler
	handler := exporter.Handler()
	handler(w, req)

	// Verify response
	resp := w.Result()
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	// Body should be empty
	body := w.Body.String()
	if strings.TrimSpace(body) != "" {
		t.Errorf("expected empty body, got:\n%s", body)
	}
}
