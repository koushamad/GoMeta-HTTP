package observability

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ================================================================================
// HTTP Handlers Tests
// ================================================================================

// TestNewHTTPHandlers verifies handler creation
func TestNewHTTPHandlers(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	handlers := NewHTTPHandlers(tracker)

	if handlers == nil {
		t.Fatal("handlers is nil")
	}
	if handlers.tracker != tracker {
		t.Error("tracker not set correctly")
	}
	if handlers.prometheus == nil {
		t.Error("prometheus exporter not initialized")
	}
	if handlers.dashboard == nil {
		t.Error("dashboard not initialized")
	}
}

// TestMetricsHandler verifies Prometheus metrics endpoint
func TestMetricsHandler(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	// Add some metrics
	metrics.IncrementCounter("test.counter", 42)
	metrics.SetGauge("test.gauge", 3.14)

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()

	handlers.MetricsHandler()(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/plain") {
		t.Errorf("expected text/plain content type, got %s", contentType)
	}

	body := w.Body.String()
	if !strings.Contains(body, "test_counter") {
		t.Error("metrics output doesn't contain test_counter")
	}
	if !strings.Contains(body, "test_gauge") {
		t.Error("metrics output doesn't contain test_gauge")
	}
}

// TestDashboardHandler_JSON verifies JSON dashboard output
func TestDashboardHandler_JSON(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Add some activity
	ctx := context.Background()
	tracker.TrackOperation(ctx, "test-op", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return nil
	})

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodGet, "/dashboard?format=json", nil)
	w := httptest.NewRecorder()

	handlers.DashboardHandler()(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		t.Errorf("expected application/json content type, got %s", contentType)
	}

	// Parse JSON response
	var report DashboardReport
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	// Verify report structure
	if report.Timestamp.IsZero() {
		t.Error("timestamp not set")
	}
	if report.Summary.CompletedSpans != 1 {
		t.Errorf("expected 1 completed span, got %d", report.Summary.CompletedSpans)
	}
}

// TestDashboardHandler_Text verifies text dashboard output
func TestDashboardHandler_Text(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodGet, "/dashboard?format=text", nil)
	w := httptest.NewRecorder()

	handlers.DashboardHandler()(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/plain") {
		t.Errorf("expected text/plain content type, got %s", contentType)
	}

	body := w.Body.String()
	if !strings.Contains(body, "GoMeta Observability Dashboard") {
		t.Error("text output doesn't contain dashboard title")
	}
	if !strings.Contains(body, "Metrics Summary") {
		t.Error("text output doesn't contain metrics summary")
	}
}

// TestDashboardHandler_Compact verifies compact dashboard output
func TestDashboardHandler_Compact(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodGet, "/dashboard?format=compact", nil)
	w := httptest.NewRecorder()

	handlers.DashboardHandler()(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	// Compact output should be single line
	if strings.Count(body, "\n") > 1 {
		t.Error("compact output should be single line")
	}
	if !strings.Contains(body, "Uptime:") {
		t.Error("compact output doesn't contain uptime")
	}
}

// TestDashboardHandler_AcceptHeader verifies Accept header handling
func TestDashboardHandler_AcceptHeader(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	handlers := NewHTTPHandlers(tracker)

	// Test with Accept: application/json
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()

	handlers.DashboardHandler()(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		t.Errorf("expected JSON response for Accept: application/json, got %s", contentType)
	}
}

// TestDashboardHandler_InvalidFormat verifies error for invalid format
func TestDashboardHandler_InvalidFormat(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodGet, "/dashboard?format=invalid", nil)
	w := httptest.NewRecorder()

	handlers.DashboardHandler()(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// TestDashboardHandler_MethodNotAllowed verifies POST is rejected
func TestDashboardHandler_MethodNotAllowed(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodPost, "/dashboard", nil)
	w := httptest.NewRecorder()

	handlers.DashboardHandler()(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", w.Code)
	}
}

// TestHealthHandler verifies health check endpoint
func TestHealthHandler(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Add some activity
	ctx := context.Background()
	tracker.TrackOperation(ctx, "test-op", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return nil
	})

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	handlers.HealthHandler()(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		t.Errorf("expected application/json content type, got %s", contentType)
	}

	// Parse JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	// Verify response structure
	if status, ok := response["status"].(string); !ok || status == "" {
		t.Error("status not in response")
	}
	if _, ok := response["timestamp"]; !ok {
		t.Error("timestamp not in response")
	}
	if _, ok := response["metrics_count"]; !ok {
		t.Error("metrics_count not in response")
	}
}

// TestHealthHandler_MethodNotAllowed verifies POST is rejected
func TestHealthHandler_MethodNotAllowed(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	w := httptest.NewRecorder()

	handlers.HealthHandler()(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", w.Code)
	}
}

// TestTracesHandler verifies traces endpoint
func TestTracesHandler(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Create some traces
	ctx := context.Background()
	tracker.TrackOperation(ctx, "test-op-1", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return nil
	})
	tracker.TrackOperation(ctx, "test-op-2", SpanKindInternal, func(ctx context.Context, span *Span) error {
		return nil
	})

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodGet, "/traces", nil)
	w := httptest.NewRecorder()

	handlers.TracesHandler()(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		t.Errorf("expected application/json content type, got %s", contentType)
	}

	// Parse JSON response
	var response []map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	// Verify traces returned
	if len(response) != 2 {
		t.Errorf("expected 2 traces, got %d", len(response))
	}

	// Verify trace structure
	for _, trace := range response {
		if _, ok := trace["trace_id"]; !ok {
			t.Error("trace_id not in trace")
		}
		if _, ok := trace["span_id"]; !ok {
			t.Error("span_id not in trace")
		}
		if _, ok := trace["name"]; !ok {
			t.Error("name not in trace")
		}
	}
}

// TestTracesHandler_FilterByTraceID verifies trace ID filtering
func TestTracesHandler_FilterByTraceID(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Create a trace
	ctx := context.Background()
	var traceID string
	tracker.TrackOperation(ctx, "test-op", SpanKindInternal, func(ctx context.Context, span *Span) error {
		if span != nil {
			traceID = span.TraceID
		}
		return nil
	})

	handlers := NewHTTPHandlers(tracker)

	// Request with trace_id filter
	req := httptest.NewRequest(http.MethodGet, "/traces?trace_id="+traceID, nil)
	w := httptest.NewRecorder()

	handlers.TracesHandler()(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	// Parse response
	var response []map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	// Should have exactly 1 trace
	if len(response) != 1 {
		t.Errorf("expected 1 trace, got %d", len(response))
	}
}

// TestTracesHandler_NoTracingEnabled verifies error when tracing disabled
func TestTracesHandler_NoTracingEnabled(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil) // No trace collector

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodGet, "/traces", nil)
	w := httptest.NewRecorder()

	handlers.TracesHandler()(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", w.Code)
	}
}

// TestTracesHandler_MethodNotAllowed verifies POST is rejected
func TestTracesHandler_MethodNotAllowed(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	handlers := NewHTTPHandlers(tracker)

	req := httptest.NewRequest(http.MethodPost, "/traces", nil)
	w := httptest.NewRecorder()

	handlers.TracesHandler()(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", w.Code)
	}
}

// TestRegisterHandlers verifies handler registration
func TestRegisterHandlers(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	handlers := NewHTTPHandlers(tracker)
	mux := http.NewServeMux()

	handlers.RegisterHandlers(mux, "/api/v1")

	// Test each endpoint
	endpoints := []string{
		"/api/v1/metrics",
		"/api/v1/dashboard",
		"/api/v1/health",
		"/api/v1/traces",
	}

	for _, endpoint := range endpoints {
		req := httptest.NewRequest(http.MethodGet, endpoint, nil)
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, req)

		// Should not be 404
		if w.Code == http.StatusNotFound {
			t.Errorf("endpoint %s not registered", endpoint)
		}
	}
}

// TestRegisterHandlers_WithTrailingSlash verifies prefix normalization
func TestRegisterHandlers_WithTrailingSlash(t *testing.T) {
	metrics := NewMetricsCollector()
	tracker := NewPerformanceTracker(metrics, nil)

	handlers := NewHTTPHandlers(tracker)
	mux := http.NewServeMux()

	// Register with trailing slash
	handlers.RegisterHandlers(mux, "/api/v1/")

	// Should still work without trailing slash
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code == http.StatusNotFound {
		t.Error("endpoint not registered correctly with trailing slash")
	}
}

// TestNewDefaultServer verifies standalone server creation
func TestNewDefaultServer(t *testing.T) {
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	server := NewDefaultServer(tracker, ":8080")

	if server == nil {
		t.Fatal("server is nil")
	}
	if server.Addr != ":8080" {
		t.Errorf("expected addr :8080, got %s", server.Addr)
	}
	if server.Handler == nil {
		t.Error("handler not set")
	}
}

// TestEndToEndHTTPWorkflow verifies complete HTTP workflow
func TestEndToEndHTTPWorkflow(t *testing.T) {
	// Setup
	metrics := NewMetricsCollector()
	traces := NewTraceCollector(0)
	tracker := NewPerformanceTracker(metrics, traces)

	// Simulate some activity
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		tracker.TrackOperation(ctx, "test-op", SpanKindInternal, func(ctx context.Context, span *Span) error {
			metrics.IncrementCounter("test.requests", 1)
			return nil
		})
	}

	// Create handlers
	handlers := NewHTTPHandlers(tracker)
	mux := http.NewServeMux()
	handlers.RegisterHandlers(mux, "")

	// Test metrics endpoint
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("metrics endpoint failed: %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "test_requests") {
		t.Error("metrics don't contain test_requests")
	}

	// Test dashboard endpoint
	req = httptest.NewRequest(http.MethodGet, "/dashboard?format=json", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("dashboard endpoint failed: %d", w.Code)
	}

	var report DashboardReport
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil {
		t.Fatalf("failed to parse dashboard JSON: %v", err)
	}
	if report.Summary.CompletedSpans != 5 {
		t.Errorf("expected 5 completed spans, got %d", report.Summary.CompletedSpans)
	}

	// Test health endpoint
	req = httptest.NewRequest(http.MethodGet, "/health", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("health endpoint failed: %d", w.Code)
	}

	// Test traces endpoint
	req = httptest.NewRequest(http.MethodGet, "/traces", nil)
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("traces endpoint failed: %d", w.Code)
	}

	var tracesList []map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &tracesList); err != nil {
		t.Fatalf("failed to parse traces JSON: %v", err)
	}
	if len(tracesList) != 5 {
		t.Errorf("expected 5 traces, got %d", len(tracesList))
	}
}
