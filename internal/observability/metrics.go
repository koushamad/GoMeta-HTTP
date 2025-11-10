// Package observability provides metrics collection and monitoring for GoMeta.
//
// The observability package implements a production-ready metrics system that tracks:
//   - Module execution performance (duration, success/failure rates)
//   - Pipeline execution metrics (stage timing, throughput)
//   - Event bus activity (published/received events, latency)
//   - Resource utilization (memory, goroutines)
//   - Error rates and recovery attempts
//
// Metrics are collected in a thread-safe manner and can be exported in Prometheus format
// for integration with monitoring systems.
package observability

import (
	"fmt"
	"sync"
	"time"
)

// MetricType defines the type of metric being tracked.
type MetricType string

const (
	// MetricTypeCounter represents a monotonically increasing value.
	MetricTypeCounter MetricType = "counter"

	// MetricTypeGauge represents a point-in-time value that can go up or down.
	MetricTypeGauge MetricType = "gauge"

	// MetricTypeHistogram represents a distribution of values.
	MetricTypeHistogram MetricType = "histogram"

	// MetricTypeSummary represents quantiles and averages.
	MetricTypeSummary MetricType = "summary"
)

// MetricsCollector is the central metrics collection system.
//
// It provides a thread-safe API for recording and retrieving metrics across
// all GoMeta components. Metrics are stored in-memory and can be exported
// in various formats (Prometheus, JSON, etc.).
//
// Thread Safety:
//   All methods are thread-safe and can be called from multiple goroutines.
//
// Example:
//
//	collector := NewMetricsCollector()
//	collector.IncrementCounter("modules.executed", 1)
//	collector.RecordGauge("memory.heap_mb", 128.5)
//	collector.RecordHistogram("module.duration_ms", 150.0)
type MetricsCollector struct {
	mu         sync.RWMutex
	counters   map[string]*Counter
	gauges     map[string]*Gauge
	histograms map[string]*Histogram
	summaries  map[string]*Summary
	labels     map[string]map[string]string // metric_name -> labels
	startTime  time.Time
}

// Counter represents a monotonically increasing metric.
type Counter struct {
	mu    sync.Mutex
	value int64
}

// Gauge represents a point-in-time value.
type Gauge struct {
	mu    sync.Mutex
	value float64
}

// Histogram represents a distribution of values.
type Histogram struct {
	mu      sync.Mutex
	values  []float64
	buckets map[float64]int64 // bucket_upper_bound -> count
	sum     float64
	count   int64
}

// Summary represents quantiles and averages.
type Summary struct {
	mu      sync.Mutex
	values  []float64
	sum     float64
	count   int64
	maxSize int // Maximum number of values to keep
}

// Metric represents a single metric with its metadata.
type Metric struct {
	Name      string
	Type      MetricType
	Value     float64
	Labels    map[string]string
	Timestamp time.Time
}

// ModuleExecutionMetrics tracks module-specific execution data.
type ModuleExecutionMetrics struct {
	ModuleName       string
	ExecutionCount   int64
	SuccessCount     int64
	FailureCount     int64
	TotalDuration    time.Duration
	AverageDuration  time.Duration
	InitDuration     time.Duration
	ProcessDuration  time.Duration
	ShutdownDuration time.Duration
	LastExecuted     time.Time
	LastError        string
}

// PipelineMetrics tracks pipeline-level execution data.
type PipelineMetrics struct {
	PipelineName      string
	TotalExecutions   int64
	SuccessfulRuns    int64
	FailedRuns        int64
	TotalDuration     time.Duration
	AverageDuration   time.Duration
	ModulesExecuted   int64
	StagesCompleted   int64
	LastExecuted      time.Time
}

// EventMetrics tracks event bus activity.
type EventMetrics struct {
	EventsPublished int64
	EventsReceived  int64
	SubscriberCount int64
	AverageLatency  time.Duration
}

// SystemMetrics tracks system-level resource utilization.
type SystemMetrics struct {
	GoroutineCount int64
	HeapAllocMB    float64
	HeapInUseMB    float64
	StackInUseMB   float64
	NumGC          uint32
	LastGCTime     time.Time
}

// NewMetricsCollector creates a new MetricsCollector instance.
//
// The collector is initialized with empty metric stores and is ready
// for concurrent use.
//
// Returns:
//   - *MetricsCollector: Initialized collector ready for use
//
// Example:
//
//	collector := NewMetricsCollector()
//	defer collector.Reset() // Clean up if needed
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		counters:   make(map[string]*Counter),
		gauges:     make(map[string]*Gauge),
		histograms: make(map[string]*Histogram),
		summaries:  make(map[string]*Summary),
		labels:     make(map[string]map[string]string),
		startTime:  time.Now(),
	}
}

// IncrementCounter increments a counter metric by the given delta.
//
// Counters are monotonically increasing values used for tracking cumulative
// counts like total requests, errors, or executions.
//
// Parameters:
//   - name: Metric name (e.g., "modules.executed.total")
//   - delta: Amount to increment (typically 1)
//
// Thread-safe: Can be called concurrently.
//
// Example:
//
//	collector.IncrementCounter("modules.executed", 1)
//	collector.IncrementCounter("errors.total", 1)
func (mc *MetricsCollector) IncrementCounter(name string, delta int64) {
	mc.mu.Lock()
	counter, exists := mc.counters[name]
	if !exists {
		counter = &Counter{}
		mc.counters[name] = counter
	}
	mc.mu.Unlock()

	counter.mu.Lock()
	counter.value += delta
	counter.mu.Unlock()
}

// SetGauge sets a gauge metric to the specified value.
//
// Gauges represent point-in-time values that can increase or decrease,
// such as memory usage, active connections, or queue depth.
//
// Parameters:
//   - name: Metric name (e.g., "memory.heap_mb")
//   - value: Current value
//
// Thread-safe: Can be called concurrently.
//
// Example:
//
//	collector.SetGauge("memory.heap_mb", 128.5)
//	collector.SetGauge("goroutines.active", 42.0)
func (mc *MetricsCollector) SetGauge(name string, value float64) {
	mc.mu.Lock()
	gauge, exists := mc.gauges[name]
	if !exists {
		gauge = &Gauge{}
		mc.gauges[name] = gauge
	}
	mc.mu.Unlock()

	gauge.mu.Lock()
	gauge.value = value
	gauge.mu.Unlock()
}

// RecordHistogram records a value in a histogram metric.
//
// Histograms track the distribution of values and are useful for
// percentile calculations (p50, p95, p99) of latencies or sizes.
//
// Parameters:
//   - name: Metric name (e.g., "module.duration_ms")
//   - value: Value to record
//
// Thread-safe: Can be called concurrently.
//
// Example:
//
//	collector.RecordHistogram("module.duration_ms", 150.0)
//	collector.RecordHistogram("request.size_bytes", 2048.0)
func (mc *MetricsCollector) RecordHistogram(name string, value float64) {
	mc.mu.Lock()
	histogram, exists := mc.histograms[name]
	if !exists {
		histogram = &Histogram{
			values:  make([]float64, 0),
			buckets: make(map[float64]int64),
		}
		mc.histograms[name] = histogram
	}
	mc.mu.Unlock()

	histogram.mu.Lock()
	histogram.values = append(histogram.values, value)
	histogram.sum += value
	histogram.count++

	// Update buckets (standard Prometheus buckets)
	buckets := []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000}
	for _, bucket := range buckets {
		if value <= bucket {
			histogram.buckets[bucket]++
		}
	}
	histogram.mu.Unlock()
}

// RecordSummary records a value in a summary metric.
//
// Summaries calculate quantiles (percentiles) and averages over a
// sliding window of recent values.
//
// Parameters:
//   - name: Metric name (e.g., "module.latency_ms")
//   - value: Value to record
//
// Thread-safe: Can be called concurrently.
//
// Example:
//
//	collector.RecordSummary("module.latency_ms", 42.5)
func (mc *MetricsCollector) RecordSummary(name string, value float64) {
	mc.mu.Lock()
	summary, exists := mc.summaries[name]
	if !exists {
		summary = &Summary{
			values:  make([]float64, 0),
			maxSize: 1000, // Keep last 1000 values
		}
		mc.summaries[name] = summary
	}
	mc.mu.Unlock()

	summary.mu.Lock()
	summary.values = append(summary.values, value)
	summary.sum += value
	summary.count++

	// Limit size (sliding window)
	if len(summary.values) > summary.maxSize {
		// Remove oldest value
		removed := summary.values[0]
		summary.values = summary.values[1:]
		summary.sum -= removed
		summary.count--
	}
	summary.mu.Unlock()
}

// SetLabels sets labels for a metric.
//
// Labels provide additional dimensions for metrics (e.g., module name,
// error type, stage name). They enable filtering and grouping in
// monitoring systems.
//
// Parameters:
//   - name: Metric name
//   - labels: Key-value pairs for labels
//
// Thread-safe: Can be called concurrently.
//
// Example:
//
//	collector.SetLabels("module.duration", map[string]string{
//	    "module": "parser",
//	    "phase": "process",
//	})
func (mc *MetricsCollector) SetLabels(name string, labels map[string]string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.labels[name] = labels
}

// GetCounter retrieves the current value of a counter.
//
// Returns 0 if the counter doesn't exist.
//
// Thread-safe: Can be called concurrently.
func (mc *MetricsCollector) GetCounter(name string) int64 {
	mc.mu.RLock()
	counter, exists := mc.counters[name]
	mc.mu.RUnlock()

	if !exists {
		return 0
	}

	counter.mu.Lock()
	defer counter.mu.Unlock()
	return counter.value
}

// GetGauge retrieves the current value of a gauge.
//
// Returns 0.0 if the gauge doesn't exist.
//
// Thread-safe: Can be called concurrently.
func (mc *MetricsCollector) GetGauge(name string) float64 {
	mc.mu.RLock()
	gauge, exists := mc.gauges[name]
	mc.mu.RUnlock()

	if !exists {
		return 0.0
	}

	gauge.mu.Lock()
	defer gauge.mu.Unlock()
	return gauge.value
}

// GetHistogramPercentile calculates a percentile from a histogram.
//
// Parameters:
//   - name: Histogram name
//   - percentile: Percentile to calculate (0.0 to 1.0, e.g., 0.95 for p95)
//
// Returns:
//   - float64: Calculated percentile value
//   - error: Error if histogram doesn't exist or has no values
//
// Thread-safe: Can be called concurrently.
//
// Example:
//
//	p95, err := collector.GetHistogramPercentile("module.duration_ms", 0.95)
//	if err == nil {
//	    fmt.Printf("p95 latency: %.2f ms\n", p95)
//	}
func (mc *MetricsCollector) GetHistogramPercentile(name string, percentile float64) (float64, error) {
	mc.mu.RLock()
	histogram, exists := mc.histograms[name]
	mc.mu.RUnlock()

	if !exists {
		return 0, fmt.Errorf("histogram '%s' not found", name)
	}

	histogram.mu.Lock()
	defer histogram.mu.Unlock()

	if len(histogram.values) == 0 {
		return 0, fmt.Errorf("histogram '%s' has no values", name)
	}

	// Simple percentile calculation (for production, use more efficient algorithm)
	index := int(float64(len(histogram.values)-1) * percentile)
	if index < 0 {
		index = 0
	}
	if index >= len(histogram.values) {
		index = len(histogram.values) - 1
	}

	return histogram.values[index], nil
}

// GetAllMetrics returns all metrics as a list.
//
// This is useful for exporting metrics to external systems or
// generating reports.
//
// Thread-safe: Can be called concurrently.
//
// Returns:
//   - []Metric: List of all metrics with current values
func (mc *MetricsCollector) GetAllMetrics() []Metric {
	metrics := make([]Metric, 0)
	now := time.Now()

	mc.mu.RLock()
	defer mc.mu.RUnlock()

	// Collect counters
	for name, counter := range mc.counters {
		counter.mu.Lock()
		value := counter.value
		counter.mu.Unlock()

		metrics = append(metrics, Metric{
			Name:      name,
			Type:      MetricTypeCounter,
			Value:     float64(value),
			Labels:    mc.labels[name],
			Timestamp: now,
		})
	}

	// Collect gauges
	for name, gauge := range mc.gauges {
		gauge.mu.Lock()
		value := gauge.value
		gauge.mu.Unlock()

		metrics = append(metrics, Metric{
			Name:      name,
			Type:      MetricTypeGauge,
			Value:     value,
			Labels:    mc.labels[name],
			Timestamp: now,
		})
	}

	// Collect histograms (report count and sum)
	for name, histogram := range mc.histograms {
		histogram.mu.Lock()
		count := histogram.count
		sum := histogram.sum
		histogram.mu.Unlock()

		metrics = append(metrics, Metric{
			Name:      name + "_count",
			Type:      MetricTypeHistogram,
			Value:     float64(count),
			Labels:    mc.labels[name],
			Timestamp: now,
		})

		metrics = append(metrics, Metric{
			Name:      name + "_sum",
			Type:      MetricTypeHistogram,
			Value:     sum,
			Labels:    mc.labels[name],
			Timestamp: now,
		})
	}

	return metrics
}

// Reset clears all metrics.
//
// This is primarily useful for testing. In production, metrics should
// typically not be reset.
//
// Thread-safe: Can be called concurrently.
func (mc *MetricsCollector) Reset() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.counters = make(map[string]*Counter)
	mc.gauges = make(map[string]*Gauge)
	mc.histograms = make(map[string]*Histogram)
	mc.summaries = make(map[string]*Summary)
	mc.labels = make(map[string]map[string]string)
	mc.startTime = time.Now()
}

// GetUptime returns the time since the metrics collector was created.
//
// Thread-safe: Can be called concurrently.
func (mc *MetricsCollector) GetUptime() time.Duration {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	return time.Since(mc.startTime)
}
