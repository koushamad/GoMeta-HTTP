package manager

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// MetricsCollector collects metrics for plugin operations
type MetricsCollector struct {
	mu sync.RWMutex

	// Prometheus metrics
	loadTime       *prometheus.HistogramVec
	execTime       *prometheus.HistogramVec
	errorCount     *prometheus.CounterVec
	stateGauge     *prometheus.GaugeVec
	operationCount *prometheus.CounterVec

	// Internal metrics
	pluginLoadTimes   map[string][]time.Duration
	pluginExecTimes   map[string][]time.Duration
	pluginErrorCounts map[string]int64
	operationCounts   map[string]int64
	lastUpdated       time.Time
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	mc := &MetricsCollector{
		pluginLoadTimes:   make(map[string][]time.Duration),
		pluginExecTimes:   make(map[string][]time.Duration),
		pluginErrorCounts: make(map[string]int64),
		operationCounts:   make(map[string]int64),
		lastUpdated:       time.Now(),
	}

	// Initialize Prometheus metrics
	mc.initPrometheusMetrics()

	return mc
}

// initPrometheusMetrics initializes Prometheus metric collectors
func (mc *MetricsCollector) initPrometheusMetrics() {
	// Plugin load time histogram
	mc.loadTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_load_duration_seconds",
			Help:    "Time taken to load plugins",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"plugin"},
	)

	// Plugin execution time histogram
	mc.execTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_exec_duration_seconds",
			Help:    "Time taken for plugin operations",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"plugin", "operation"},
	)

	// Error counter
	mc.errorCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gometa_plugin_errors_total",
			Help: "Total number of plugin errors",
		},
		[]string{"plugin", "error_type"},
	)

	// State gauge
	mc.stateGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "gometa_plugin_state",
			Help: "Current state of plugins (0=Unloaded, 1=Loading, 2=Loaded, 3=Active, 4=Stopping, 5=Stopped, 6=Failed)",
		},
		[]string{"plugin"},
	)

	// Operation counter
	mc.operationCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gometa_plugin_operations_total",
			Help: "Total number of plugin operations",
		},
		[]string{"plugin", "operation"},
	)
}

// RecordLoadTime records the time taken to load a plugin
func (mc *MetricsCollector) RecordLoadTime(pluginName string, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Update Prometheus metric
	mc.loadTime.WithLabelValues(pluginName).Observe(duration.Seconds())

	// Store internally
	if _, exists := mc.pluginLoadTimes[pluginName]; !exists {
		mc.pluginLoadTimes[pluginName] = make([]time.Duration, 0)
	}
	mc.pluginLoadTimes[pluginName] = append(mc.pluginLoadTimes[pluginName], duration)

	// Keep only last 100 measurements
	if len(mc.pluginLoadTimes[pluginName]) > 100 {
		mc.pluginLoadTimes[pluginName] = mc.pluginLoadTimes[pluginName][1:]
	}

	mc.lastUpdated = time.Now()
}

// RecordExecTime records the execution time of a plugin operation
func (mc *MetricsCollector) RecordExecTime(pluginName, operation string, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Update Prometheus metric
	mc.execTime.WithLabelValues(pluginName, operation).Observe(duration.Seconds())

	// Store internally
	key := pluginName + ":" + operation
	if _, exists := mc.pluginExecTimes[key]; !exists {
		mc.pluginExecTimes[key] = make([]time.Duration, 0)
	}
	mc.pluginExecTimes[key] = append(mc.pluginExecTimes[key], duration)

	// Keep only last 100 measurements
	if len(mc.pluginExecTimes[key]) > 100 {
		mc.pluginExecTimes[key] = mc.pluginExecTimes[key][1:]
	}

	mc.lastUpdated = time.Now()
}

// RecordError records an error for a plugin
func (mc *MetricsCollector) RecordError(pluginName string, errorType ErrorType) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Update Prometheus metric
	mc.errorCount.WithLabelValues(pluginName, errorTypeString(errorType)).Inc()

	// Store internally
	key := pluginName + ":" + errorTypeString(errorType)
	mc.pluginErrorCounts[key]++

	mc.lastUpdated = time.Now()
}

// UpdateState updates the state gauge for a plugin
func (mc *MetricsCollector) UpdateState(pluginName string, state PluginState) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Update Prometheus metric
	mc.stateGauge.WithLabelValues(pluginName).Set(float64(state))

	mc.lastUpdated = time.Now()
}

// RecordOperation records an operation for a plugin
func (mc *MetricsCollector) RecordOperation(pluginName, operation string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Update Prometheus metric
	mc.operationCount.WithLabelValues(pluginName, operation).Inc()

	// Store internally
	key := pluginName + ":" + operation
	mc.operationCounts[key]++

	mc.lastUpdated = time.Now()
}

// GetPluginMetrics returns metrics for a specific plugin
func (mc *MetricsCollector) GetPluginMetrics(pluginName string) map[string]interface{} {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	metrics := map[string]interface{}{
		"name": pluginName,
	}

	// Load times
	if loadTimes, exists := mc.pluginLoadTimes[pluginName]; exists && len(loadTimes) > 0 {
		avgLoadTime := calculateAverageDuration(loadTimes)
		metrics["avg_load_time_ms"] = avgLoadTime.Milliseconds()
		metrics["load_count"] = len(loadTimes)
	}

	// Execution times
	execMetrics := make(map[string]interface{})
	for key, times := range mc.pluginExecTimes {
		if len(key) > len(pluginName)+1 && key[:len(pluginName)] == pluginName {
			operation := key[len(pluginName)+1:]
			if len(times) > 0 {
				avgTime := calculateAverageDuration(times)
				execMetrics[operation] = map[string]interface{}{
					"avg_time_ms": avgTime.Milliseconds(),
					"count":       len(times),
				}
			}
		}
	}
	if len(execMetrics) > 0 {
		metrics["operations"] = execMetrics
	}

	// Error counts
	errorMetrics := make(map[string]int64)
	for key, count := range mc.pluginErrorCounts {
		if len(key) > len(pluginName)+1 && key[:len(pluginName)] == pluginName {
			errorType := key[len(pluginName)+1:]
			errorMetrics[errorType] = count
		}
	}
	if len(errorMetrics) > 0 {
		metrics["errors"] = errorMetrics
		totalErrors := int64(0)
		for _, count := range errorMetrics {
			totalErrors += count
		}
		metrics["total_errors"] = totalErrors
	}

	// Operation counts
	opCounts := make(map[string]int64)
	for key, count := range mc.operationCounts {
		if len(key) > len(pluginName)+1 && key[:len(pluginName)] == pluginName {
			operation := key[len(pluginName)+1:]
			opCounts[operation] = count
		}
	}
	if len(opCounts) > 0 {
		metrics["operation_counts"] = opCounts
	}

	return metrics
}

// GetAllMetrics returns metrics for all plugins
func (mc *MetricsCollector) GetAllMetrics() PluginMetrics {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	metrics := PluginMetrics{
		PluginStates: make(map[string]PluginState),
		PluginErrors: make(map[string]int),
	}

	// Count unique plugins
	plugins := make(map[string]bool)
	for key := range mc.pluginLoadTimes {
		plugins[key] = true
	}
	for key := range mc.pluginExecTimes {
		if idx := indexOf(key, ":"); idx > 0 {
			plugins[key[:idx]] = true
		}
	}
	metrics.TotalPlugins = len(plugins)

	// Calculate average load time
	var totalLoadTime time.Duration
	var totalLoads int
	for _, times := range mc.pluginLoadTimes {
		for _, t := range times {
			totalLoadTime += t
			totalLoads++
		}
	}
	if totalLoads > 0 {
		metrics.AverageLoadTime = float64(totalLoadTime.Milliseconds()) / float64(totalLoads)
	}

	// Count total operations
	for key, count := range mc.operationCounts {
		if idx := indexOf(key, ":"); idx > 0 {
			operation := key[idx+1:]
			if operation == "start" {
				metrics.TotalStarts += count
			} else if operation == "stop" {
				metrics.TotalStops += count
			}
		}
	}

	// Count total errors
	for _, count := range mc.pluginErrorCounts {
		metrics.TotalErrors += count
	}

	// Count errors per plugin
	for key, count := range mc.pluginErrorCounts {
		if idx := indexOf(key, ":"); idx > 0 {
			plugin := key[:idx]
			metrics.PluginErrors[plugin] += int(count)
		}
	}

	return metrics
}

// Reset resets all metrics
func (mc *MetricsCollector) Reset() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.pluginLoadTimes = make(map[string][]time.Duration)
	mc.pluginExecTimes = make(map[string][]time.Duration)
	mc.pluginErrorCounts = make(map[string]int64)
	mc.operationCounts = make(map[string]int64)
	mc.lastUpdated = time.Now()
}

// GetSummary returns a summary of all metrics
func (mc *MetricsCollector) GetSummary() map[string]interface{} {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	summary := map[string]interface{}{
		"last_updated": mc.lastUpdated,
	}

	// Plugin count
	plugins := make(map[string]bool)
	for key := range mc.pluginLoadTimes {
		plugins[key] = true
	}
	summary["plugin_count"] = len(plugins)

	// Total operations
	totalOps := int64(0)
	for _, count := range mc.operationCounts {
		totalOps += count
	}
	summary["total_operations"] = totalOps

	// Total errors
	totalErrors := int64(0)
	for _, count := range mc.pluginErrorCounts {
		totalErrors += count
	}
	summary["total_errors"] = totalErrors

	// Error rate
	if totalOps > 0 {
		summary["error_rate"] = float64(totalErrors) / float64(totalOps)
	} else {
		summary["error_rate"] = 0.0
	}

	// Average load time
	var totalLoadTime time.Duration
	var totalLoads int
	for _, times := range mc.pluginLoadTimes {
		for _, t := range times {
			totalLoadTime += t
			totalLoads++
		}
	}
	if totalLoads > 0 {
		summary["avg_load_time_ms"] = totalLoadTime.Milliseconds() / int64(totalLoads)
	}

	// Top errors
	topErrors := make([]map[string]interface{}, 0)
	for key, count := range mc.pluginErrorCounts {
		if count > 0 {
			parts := splitOnce(key, ":")
			if len(parts) == 2 {
				topErrors = append(topErrors, map[string]interface{}{
					"plugin":     parts[0],
					"error_type": parts[1],
					"count":      count,
				})
			}
		}
	}
	if len(topErrors) > 0 {
		summary["top_errors"] = topErrors
	}

	return summary
}

// Helper functions

func calculateAverageDuration(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}

	var total time.Duration
	for _, d := range durations {
		total += d
	}

	return total / time.Duration(len(durations))
}

func errorTypeString(errorType ErrorType) string {
	switch errorType {
	case ErrorTypeLoad:
		return "load"
	case ErrorTypeStart:
		return "start"
	case ErrorTypeStop:
		return "stop"
	case ErrorTypeHealth:
		return "health"
	case ErrorTypeCommunication:
		return "communication"
	case ErrorTypeValidation:
		return "validation"
	default:
		return "unknown"
	}
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func splitOnce(s, sep string) []string {
	idx := indexOf(s, sep)
	if idx < 0 {
		return []string{s}
	}
	return []string{s[:idx], s[idx+len(sep):]}
}
