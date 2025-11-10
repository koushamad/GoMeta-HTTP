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
	unloadTime     *prometheus.HistogramVec
	reloadTime     *prometheus.HistogramVec
	errorCount     *prometheus.CounterVec
	stateGauge     *prometheus.GaugeVec
	operationCount *prometheus.CounterVec

	// Internal metrics
	pluginLoadTimes   map[string][]time.Duration
	pluginExecTimes   map[string][]time.Duration
	pluginUnloadTimes map[string][]time.Duration
	pluginReloadTimes map[string][]time.Duration
	pluginErrorCounts map[string]int64
	operationCounts   map[string]int64
	lastUpdated       time.Time
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	mc := &MetricsCollector{
		pluginLoadTimes:   make(map[string][]time.Duration),
		pluginExecTimes:   make(map[string][]time.Duration),
		pluginUnloadTimes: make(map[string][]time.Duration),
		pluginReloadTimes: make(map[string][]time.Duration),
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
	// Define latency buckets optimized for plugin operations
	// Range from 1ms to 60s to capture fast and slow operations
	latencyBuckets := []float64{
		0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5,
		1.0, 2.5, 5.0, 10.0, 30.0, 60.0,
	}

	// Plugin load time histogram
	mc.loadTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_load_duration_seconds",
			Help:    "Time taken to load plugins (includes initialization)",
			Buckets: latencyBuckets,
		},
		[]string{"plugin"},
	)

	// Plugin execution time histogram
	mc.execTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_exec_duration_seconds",
			Help:    "Time taken for plugin operations (start, stop, execute)",
			Buckets: latencyBuckets,
		},
		[]string{"plugin", "operation"},
	)

	// Plugin unload time histogram
	mc.unloadTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_unload_duration_seconds",
			Help:    "Time taken to unload plugins (includes cleanup)",
			Buckets: latencyBuckets,
		},
		[]string{"plugin"},
	)

	// Plugin hot-reload time histogram
	mc.reloadTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_reload_duration_seconds",
			Help:    "Time taken to hot-reload plugins (stop + start)",
			Buckets: latencyBuckets,
		},
		[]string{"plugin"},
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

// RecordUnloadTime records the time taken to unload a plugin
func (mc *MetricsCollector) RecordUnloadTime(pluginName string, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Update Prometheus metric
	mc.unloadTime.WithLabelValues(pluginName).Observe(duration.Seconds())

	// Store internally
	if _, exists := mc.pluginUnloadTimes[pluginName]; !exists {
		mc.pluginUnloadTimes[pluginName] = make([]time.Duration, 0)
	}
	mc.pluginUnloadTimes[pluginName] = append(mc.pluginUnloadTimes[pluginName], duration)

	// Keep only last 100 measurements
	if len(mc.pluginUnloadTimes[pluginName]) > 100 {
		mc.pluginUnloadTimes[pluginName] = mc.pluginUnloadTimes[pluginName][1:]
	}

	mc.lastUpdated = time.Now()
}

// RecordReloadTime records the time taken to hot-reload a plugin
func (mc *MetricsCollector) RecordReloadTime(pluginName string, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Update Prometheus metric
	mc.reloadTime.WithLabelValues(pluginName).Observe(duration.Seconds())

	// Store internally
	if _, exists := mc.pluginReloadTimes[pluginName]; !exists {
		mc.pluginReloadTimes[pluginName] = make([]time.Duration, 0)
	}
	mc.pluginReloadTimes[pluginName] = append(mc.pluginReloadTimes[pluginName], duration)

	// Keep only last 100 measurements
	if len(mc.pluginReloadTimes[pluginName]) > 100 {
		mc.pluginReloadTimes[pluginName] = mc.pluginReloadTimes[pluginName][1:]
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

// GetLatencyPercentiles returns latency percentiles for a specific plugin and operation type
func (mc *MetricsCollector) GetLatencyPercentiles(pluginName, operationType string) map[string]float64 {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	var durations []time.Duration

	switch operationType {
	case "load":
		durations = mc.pluginLoadTimes[pluginName]
	case "unload":
		durations = mc.pluginUnloadTimes[pluginName]
	case "reload":
		durations = mc.pluginReloadTimes[pluginName]
	default:
		// For exec operations, use the key format
		key := pluginName + ":" + operationType
		durations = mc.pluginExecTimes[key]
	}

	if len(durations) == 0 {
		return map[string]float64{
			"p50":   0,
			"p95":   0,
			"p99":   0,
			"count": 0,
		}
	}

	// Sort durations for percentile calculation
	sorted := make([]time.Duration, len(durations))
	copy(sorted, durations)
	sortDurations(sorted)

	return map[string]float64{
		"p50":   calculatePercentile(sorted, 0.50).Seconds() * 1000, // Convert to ms
		"p95":   calculatePercentile(sorted, 0.95).Seconds() * 1000,
		"p99":   calculatePercentile(sorted, 0.99).Seconds() * 1000,
		"count": float64(len(durations)),
		"min":   sorted[0].Seconds() * 1000,
		"max":   sorted[len(sorted)-1].Seconds() * 1000,
		"avg":   calculateAverageDuration(durations).Seconds() * 1000,
	}
}

// GetAllLatencyMetrics returns all latency metrics for a specific plugin
func (mc *MetricsCollector) GetAllLatencyMetrics(pluginName string) map[string]interface{} {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	metrics := map[string]interface{}{
		"plugin": pluginName,
	}

	// Load latency
	if loadTimes, exists := mc.pluginLoadTimes[pluginName]; exists && len(loadTimes) > 0 {
		sorted := make([]time.Duration, len(loadTimes))
		copy(sorted, loadTimes)
		sortDurations(sorted)
		metrics["load"] = map[string]interface{}{
			"p50_ms": calculatePercentile(sorted, 0.50).Seconds() * 1000,
			"p95_ms": calculatePercentile(sorted, 0.95).Seconds() * 1000,
			"p99_ms": calculatePercentile(sorted, 0.99).Seconds() * 1000,
			"avg_ms": calculateAverageDuration(loadTimes).Seconds() * 1000,
			"count":  len(loadTimes),
		}
	}

	// Unload latency
	if unloadTimes, exists := mc.pluginUnloadTimes[pluginName]; exists && len(unloadTimes) > 0 {
		sorted := make([]time.Duration, len(unloadTimes))
		copy(sorted, unloadTimes)
		sortDurations(sorted)
		metrics["unload"] = map[string]interface{}{
			"p50_ms": calculatePercentile(sorted, 0.50).Seconds() * 1000,
			"p95_ms": calculatePercentile(sorted, 0.95).Seconds() * 1000,
			"p99_ms": calculatePercentile(sorted, 0.99).Seconds() * 1000,
			"avg_ms": calculateAverageDuration(unloadTimes).Seconds() * 1000,
			"count":  len(unloadTimes),
		}
	}

	// Reload latency
	if reloadTimes, exists := mc.pluginReloadTimes[pluginName]; exists && len(reloadTimes) > 0 {
		sorted := make([]time.Duration, len(reloadTimes))
		copy(sorted, reloadTimes)
		sortDurations(sorted)
		metrics["reload"] = map[string]interface{}{
			"p50_ms": calculatePercentile(sorted, 0.50).Seconds() * 1000,
			"p95_ms": calculatePercentile(sorted, 0.95).Seconds() * 1000,
			"p99_ms": calculatePercentile(sorted, 0.99).Seconds() * 1000,
			"avg_ms": calculateAverageDuration(reloadTimes).Seconds() * 1000,
			"count":  len(reloadTimes),
		}
	}

	// Execution times by operation
	execMetrics := make(map[string]interface{})
	for key, times := range mc.pluginExecTimes {
		if len(key) > len(pluginName)+1 && key[:len(pluginName)] == pluginName {
			operation := key[len(pluginName)+1:]
			if len(times) > 0 {
				sorted := make([]time.Duration, len(times))
				copy(sorted, times)
				sortDurations(sorted)
				execMetrics[operation] = map[string]interface{}{
					"p50_ms": calculatePercentile(sorted, 0.50).Seconds() * 1000,
					"p95_ms": calculatePercentile(sorted, 0.95).Seconds() * 1000,
					"p99_ms": calculatePercentile(sorted, 0.99).Seconds() * 1000,
					"avg_ms": calculateAverageDuration(times).Seconds() * 1000,
					"count":  len(times),
				}
			}
		}
	}
	if len(execMetrics) > 0 {
		metrics["operations"] = execMetrics
	}

	return metrics
}

// Reset resets all metrics
func (mc *MetricsCollector) Reset() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.pluginLoadTimes = make(map[string][]time.Duration)
	mc.pluginExecTimes = make(map[string][]time.Duration)
	mc.pluginUnloadTimes = make(map[string][]time.Duration)
	mc.pluginReloadTimes = make(map[string][]time.Duration)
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

// sortDurations sorts a slice of time.Duration values in ascending order
func sortDurations(durations []time.Duration) {
	// Simple bubble sort for small slices (we keep max 100 items)
	n := len(durations)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if durations[j] > durations[j+1] {
				durations[j], durations[j+1] = durations[j+1], durations[j]
			}
		}
	}
}

// calculatePercentile calculates the percentile value from sorted durations
func calculatePercentile(sortedDurations []time.Duration, percentile float64) time.Duration {
	if len(sortedDurations) == 0 {
		return 0
	}

	if percentile <= 0 {
		return sortedDurations[0]
	}
	if percentile >= 1 {
		return sortedDurations[len(sortedDurations)-1]
	}

	// Calculate index for percentile
	index := percentile * float64(len(sortedDurations)-1)
	lowerIndex := int(index)
	upperIndex := lowerIndex + 1

	if upperIndex >= len(sortedDurations) {
		return sortedDurations[lowerIndex]
	}

	// Linear interpolation between two closest values
	fraction := index - float64(lowerIndex)
	lower := float64(sortedDurations[lowerIndex])
	upper := float64(sortedDurations[upperIndex])
	value := lower + fraction*(upper-lower)

	return time.Duration(value)
}
