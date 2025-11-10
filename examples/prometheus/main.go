// Package main demonstrates Prometheus metrics export in GoMeta.
//
// This example shows how to:
//   - Set up a metrics collector
//   - Create a Prometheus exporter
//   - Register an HTTP handler for /metrics
//   - Record various metric types
//   - Access metrics via HTTP
//
// Usage:
//
//	go run examples/prometheus/main.go
//	curl http://localhost:8080/metrics
package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/kousha/gometa/internal/observability"
)

var (
	collector *observability.MetricsCollector
	exporter  *observability.PrometheusExporter
)

func init() {
	// Initialize metrics collector
	collector = observability.NewMetricsCollector()

	// Create Prometheus exporter
	exporter = observability.NewPrometheusExporter(collector)

	// Configure HELP text for metrics
	exporter.SetHelp("gometa_http_requests_total", "Total number of HTTP requests")
	exporter.SetHelp("gometa_http_request_duration_seconds", "HTTP request duration in seconds")
	exporter.SetHelp("gometa_http_errors_total", "Total number of HTTP errors")
	exporter.SetHelp("gometa_active_connections", "Number of active HTTP connections")
	exporter.SetHelp("gometa_memory_heap_bytes", "Simulated heap memory usage in bytes")
	exporter.SetHelp("gometa_processing_latency_ms", "Processing latency in milliseconds")
}

func main() {
	// Register Prometheus metrics endpoint
	http.Handle("/metrics", exporter.Handler())

	// Register application endpoints
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/api/health", healthHandler)
	http.HandleFunc("/api/data", dataHandler)
	http.HandleFunc("/api/slow", slowHandler)
	http.HandleFunc("/api/error", errorHandler)

	// Start background metrics updater
	go updateSystemMetrics()

	// Start HTTP server
	addr := ":8080"
	fmt.Printf("Starting server on %s\n", addr)
	fmt.Printf("Metrics available at http://localhost%s/metrics\n", addr)
	fmt.Printf("Try:\n")
	fmt.Printf("  curl http://localhost%s/\n", addr)
	fmt.Printf("  curl http://localhost%s/api/health\n", addr)
	fmt.Printf("  curl http://localhost%s/api/data\n", addr)
	fmt.Printf("  curl http://localhost%s/metrics\n", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// indexHandler serves the index page
func indexHandler(w http.ResponseWriter, r *http.Request) {
	trackRequest("/", r.Method, func() error {
		fmt.Fprintf(w, "GoMeta Prometheus Example\n\n")
		fmt.Fprintf(w, "Endpoints:\n")
		fmt.Fprintf(w, "  GET  /              - This page\n")
		fmt.Fprintf(w, "  GET  /api/health    - Health check\n")
		fmt.Fprintf(w, "  GET  /api/data      - Fetch data\n")
		fmt.Fprintf(w, "  GET  /api/slow      - Slow endpoint\n")
		fmt.Fprintf(w, "  GET  /api/error     - Error endpoint\n")
		fmt.Fprintf(w, "  GET  /metrics       - Prometheus metrics\n")
		return nil
	})
}

// healthHandler serves health status
func healthHandler(w http.ResponseWriter, r *http.Request) {
	trackRequest("/api/health", r.Method, func() error {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status": "healthy", "uptime": %d}`, int(collector.GetUptime().Seconds()))
		return nil
	})
}

// dataHandler simulates data retrieval
func dataHandler(w http.ResponseWriter, r *http.Request) {
	trackRequest("/api/data", r.Method, func() error {
		// Simulate processing time
		processingTime := time.Duration(rand.Intn(100)) * time.Millisecond
		time.Sleep(processingTime)

		// Record processing latency
		collector.RecordHistogram("gometa.processing.latency_ms", float64(processingTime.Milliseconds()))
		collector.SetLabels("gometa.processing.latency_ms", map[string]string{
			"endpoint": "/api/data",
		})

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"data": [1, 2, 3], "count": 3}`)
		return nil
	})
}

// slowHandler simulates a slow endpoint
func slowHandler(w http.ResponseWriter, r *http.Request) {
	trackRequest("/api/slow", r.Method, func() error {
		// Simulate slow processing
		time.Sleep(500 * time.Millisecond)

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"message": "slow response"}`)
		return nil
	})
}

// errorHandler simulates an error
func errorHandler(w http.ResponseWriter, r *http.Request) {
	trackRequest("/api/error", r.Method, func() error {
		// Track error
		collector.IncrementCounter("gometa.http.errors.total", 1)
		collector.SetLabels("gometa.http.errors.total", map[string]string{
			"endpoint": "/api/error",
			"type":     "simulated",
		})

		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `{"error": "simulated error"}`)
		return fmt.Errorf("simulated error")
	})
}

// trackRequest tracks metrics for an HTTP request
func trackRequest(endpoint, method string, handler func() error) {
	start := time.Now()

	// Track active connections
	collector.SetGauge("gometa.active.connections", collector.GetGauge("gometa.active.connections")+1)
	defer func() {
		collector.SetGauge("gometa.active.connections", collector.GetGauge("gometa.active.connections")-1)
	}()

	// Execute handler
	err := handler()

	// Record duration
	duration := time.Since(start).Seconds()
	collector.RecordHistogram("gometa.http.request.duration_seconds", duration)
	collector.SetLabels("gometa.http.request.duration_seconds", map[string]string{
		"endpoint": endpoint,
		"method":   method,
	})

	// Track request count
	status := "200"
	if err != nil {
		status = "500"
	}

	collector.IncrementCounter("gometa.http.requests.total", 1)
	collector.SetLabels("gometa.http.requests.total", map[string]string{
		"endpoint": endpoint,
		"method":   method,
		"status":   status,
	})
}

// updateSystemMetrics periodically updates system-level metrics
func updateSystemMetrics() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// Simulate memory usage (random between 50MB - 200MB)
		heapMB := rand.Float64()*150 + 50
		heapBytes := heapMB * 1024 * 1024

		collector.SetGauge("gometa.memory.heap_bytes", heapBytes)

		// Record latency summary
		latency := rand.Float64()*50 + 10
		collector.RecordSummary("gometa.processing.latency_ms", latency)
	}
}
