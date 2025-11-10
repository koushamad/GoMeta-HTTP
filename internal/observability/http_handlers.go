// Package observability provides HTTP handlers for exposing observability data.
//
// This file implements HTTP endpoints for metrics, traces, and dashboard access.
package observability

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// HTTPHandlers provides HTTP endpoints for observability data.
type HTTPHandlers struct {
	tracker    *PerformanceTracker
	prometheus *PrometheusExporter
	dashboard  *Dashboard
}

// NewHTTPHandlers creates HTTP handlers for observability.
//
// Parameters:
//   - tracker: Performance tracker with metrics and traces
//
// Returns:
//   - *HTTPHandlers: Initialized handlers
//
// Example:
//
//	handlers := NewHTTPHandlers(tracker)
//	http.Handle("/metrics", handlers.MetricsHandler())
//	http.Handle("/dashboard", handlers.DashboardHandler())
func NewHTTPHandlers(tracker *PerformanceTracker) *HTTPHandlers {
	metricsCollector := tracker.GetMetricsCollector()
	prometheus := NewPrometheusExporter(metricsCollector)
	dashboard := NewDashboard(tracker)

	return &HTTPHandlers{
		tracker:    tracker,
		prometheus: prometheus,
		dashboard:  dashboard,
	}
}

// MetricsHandler returns HTTP handler for Prometheus metrics endpoint.
//
// Returns:
//   - http.HandlerFunc: Handler for /metrics endpoint
//
// The handler returns metrics in Prometheus text exposition format:
//   - Content-Type: text/plain; version=0.0.4
//   - Format: # HELP, # TYPE, metric_name{labels} value
//
// Example:
//
//	http.Handle("/metrics", handlers.MetricsHandler())
func (h *HTTPHandlers) MetricsHandler() http.HandlerFunc {
	return h.prometheus.Handler()
}

// DashboardHandler returns HTTP handler for dashboard data.
//
// Returns:
//   - http.HandlerFunc: Handler for /dashboard endpoint
//
// Supports multiple output formats via Accept header or ?format= query:
//   - application/json: Full dashboard report as JSON
//   - text/plain: Formatted text dashboard
//   - text/html: HTML dashboard (future)
//
// Example:
//
//	http.Handle("/dashboard", handlers.DashboardHandler())
//	// GET /dashboard?format=json
//	// GET /dashboard (returns text by default)
func (h *HTTPHandlers) DashboardHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Determine output format
		format := r.URL.Query().Get("format")
		if format == "" {
			// Check Accept header
			accept := r.Header.Get("Accept")
			if strings.Contains(accept, "application/json") {
				format = "json"
			} else {
				format = "text"
			}
		}

		switch format {
		case "json":
			h.serveDashboardJSON(w, r)
		case "text":
			h.serveDashboardText(w, r)
		case "compact":
			h.serveDashboardCompact(w, r)
		default:
			http.Error(w, "Invalid format. Supported: json, text, compact", http.StatusBadRequest)
		}
	}
}

// serveDashboardJSON serves dashboard data as JSON.
func (h *HTTPHandlers) serveDashboardJSON(w http.ResponseWriter, r *http.Request) {
	report := h.dashboard.GenerateReport()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		http.Error(w, fmt.Sprintf("Failed to encode JSON: %v", err), http.StatusInternalServerError)
	}
}

// serveDashboardText serves dashboard as formatted text.
func (h *HTTPHandlers) serveDashboardText(w http.ResponseWriter, r *http.Request) {
	text := h.dashboard.RenderText()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(text))
}

// serveDashboardCompact serves dashboard as compact one-line summary.
func (h *HTTPHandlers) serveDashboardCompact(w http.ResponseWriter, r *http.Request) {
	compact := h.dashboard.RenderCompact()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(compact))
}

// HealthHandler returns HTTP handler for health check endpoint.
//
// Returns:
//   - http.HandlerFunc: Handler for /health endpoint
//
// Returns:
//   - 200 OK: System is healthy
//   - 503 Service Unavailable: System has issues
//
// Response format (JSON):
//
//	{
//	  "status": "healthy",
//	  "timestamp": "2025-11-10T09:30:00Z",
//	  "metrics_count": 42,
//	  "active_spans": 3,
//	  "error_rate": 0.5
//	}
//
// Example:
//
//	http.Handle("/health", handlers.HealthHandler())
func (h *HTTPHandlers) HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		snapshot := h.tracker.TakeSnapshot()

		// Determine health status
		status := "healthy"
		statusCode := http.StatusOK

		// Consider unhealthy if error rate > 10%
		errorRate := 0.0
		if snapshot.CompletedSpans > 0 {
			// This is a simplified check - in production you'd track errors separately
			errorRate = 0.0 // Placeholder - would need error tracking
		}

		if errorRate > 10.0 {
			status = "degraded"
			statusCode = http.StatusServiceUnavailable
		}

		response := map[string]interface{}{
			"status":        status,
			"timestamp":     snapshot.Timestamp,
			"metrics_count": snapshot.TotalMetrics,
			"active_spans":  snapshot.ActiveSpans,
			"error_rate":    errorRate,
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(statusCode)

		encoder := json.NewEncoder(w)
		if err := encoder.Encode(response); err != nil {
			http.Error(w, fmt.Sprintf("Failed to encode JSON: %v", err), http.StatusInternalServerError)
		}
	}
}

// TracesHandler returns HTTP handler for trace data endpoint.
//
// Returns:
//   - http.HandlerFunc: Handler for /traces endpoint
//
// Supports query parameters:
//   - trace_id: Filter by trace ID
//   - limit: Limit number of traces returned (default: 100)
//   - status: Filter by status (unset, ok, error)
//
// Response format (JSON array of traces):
//
//	[
//	  {
//	    "trace_id": "abc123",
//	    "span_id": "def456",
//	    "name": "operation",
//	    "start_time": "2025-11-10T09:30:00Z",
//	    "duration_ms": 123.45,
//	    "status": "ok"
//	  }
//	]
//
// Example:
//
//	http.Handle("/traces", handlers.TracesHandler())
//	// GET /traces?trace_id=abc123
//	// GET /traces?status=error&limit=50
func (h *HTTPHandlers) TracesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		traceCollector := h.tracker.GetTraceCollector()
		if traceCollector == nil {
			http.Error(w, "Tracing not enabled", http.StatusServiceUnavailable)
			return
		}

		// Parse query parameters
		traceID := r.URL.Query().Get("trace_id")
		statusFilter := r.URL.Query().Get("status")

		var spans []*Span
		if traceID != "" {
			// Get spans for specific trace
			spans = traceCollector.GetTraceSpans(traceID)
		} else {
			// Get all spans
			spans = traceCollector.GetAllSpans()
		}

		// Filter by status if requested
		if statusFilter != "" {
			filtered := make([]*Span, 0)
			for _, span := range spans {
				statusStr := strings.ToLower(string(span.Status))
				if strings.Contains(statusStr, strings.ToLower(statusFilter)) {
					filtered = append(filtered, span)
				}
			}
			spans = filtered
		}

		// Convert spans to JSON-friendly format
		response := make([]map[string]interface{}, len(spans))
		for i, span := range spans {
			response[i] = map[string]interface{}{
				"trace_id":    span.TraceID,
				"span_id":     span.SpanID,
				"parent_id":   span.ParentID,
				"name":        span.Name,
				"start_time":  span.StartTime,
				"end_time":    span.EndTime,
				"duration_ms": span.Duration.Milliseconds(),
				"status":      string(span.Status),
				"kind":        string(span.Kind),
				"attributes":  span.Attributes,
				"events":      span.Events,
				"error":       span.Error,
			}
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)

		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(response); err != nil {
			http.Error(w, fmt.Sprintf("Failed to encode JSON: %v", err), http.StatusInternalServerError)
		}
	}
}

// RegisterHandlers registers all observability handlers with an HTTP mux.
//
// Parameters:
//   - mux: HTTP ServeMux to register handlers with
//   - prefix: URL prefix for all handlers (e.g., "/api/v1")
//
// Registers the following endpoints:
//   - {prefix}/metrics: Prometheus metrics
//   - {prefix}/dashboard: Dashboard data
//   - {prefix}/health: Health check
//   - {prefix}/traces: Trace data
//
// Example:
//
//	mux := http.NewServeMux()
//	handlers.RegisterHandlers(mux, "/api/v1")
//	// Accessible at /api/v1/metrics, /api/v1/dashboard, etc.
func (h *HTTPHandlers) RegisterHandlers(mux *http.ServeMux, prefix string) {
	// Ensure prefix has no trailing slash
	prefix = strings.TrimSuffix(prefix, "/")

	mux.Handle(prefix+"/metrics", h.MetricsHandler())
	mux.Handle(prefix+"/dashboard", h.DashboardHandler())
	mux.Handle(prefix+"/health", h.HealthHandler())
	mux.Handle(prefix+"/traces", h.TracesHandler())
}

// NewDefaultServer creates a standalone HTTP server for observability.
//
// Parameters:
//   - tracker: Performance tracker with metrics and traces
//   - addr: Address to listen on (e.g., ":8080")
//
// Returns:
//   - *http.Server: Configured HTTP server
//
// The server exposes endpoints at the root level:
//   - /metrics: Prometheus metrics
//   - /dashboard: Dashboard data
//   - /health: Health check
//   - /traces: Trace data
//
// Example:
//
//	server := NewDefaultServer(tracker, ":9090")
//	log.Fatal(server.ListenAndServe())
func NewDefaultServer(tracker *PerformanceTracker, addr string) *http.Server {
	handlers := NewHTTPHandlers(tracker)
	mux := http.NewServeMux()

	mux.Handle("/metrics", handlers.MetricsHandler())
	mux.Handle("/dashboard", handlers.DashboardHandler())
	mux.Handle("/health", handlers.HealthHandler())
	mux.Handle("/traces", handlers.TracesHandler())

	return &http.Server{
		Addr:    addr,
		Handler: mux,
	}
}
