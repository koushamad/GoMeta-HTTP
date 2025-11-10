package manager

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	maxMeasurements = 100 // Keep last 100 measurements per metric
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

	// Internal metrics storage
	pluginLoadTimes   map[string][]time.Duration
	pluginExecTimes   map[string][]time.Duration
	pluginUnloadTimes map[string][]time.Duration
	pluginReloadTimes map[string][]time.Duration
	pluginErrorCounts map[string]int64
	operationCounts   map[string]int64
	lastUpdated       time.Time
}

// latencyBuckets defines histogram buckets optimized for plugin operations
// Range from 1ms to 60s to capture both fast and slow operations
var latencyBuckets = []float64{
	0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5,
	1.0, 2.5, 5.0, 10.0, 30.0, 60.0,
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

	mc.initPrometheusMetrics()
	return mc
}

// initPrometheusMetrics initializes Prometheus metric collectors
func (mc *MetricsCollector) initPrometheusMetrics() {
	mc.loadTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_load_duration_seconds",
			Help:    "Time taken to load plugins (includes initialization)",
			Buckets: latencyBuckets,
		},
		[]string{"plugin"},
	)

	mc.execTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_exec_duration_seconds",
			Help:    "Time taken for plugin operations (start, stop, execute)",
			Buckets: latencyBuckets,
		},
		[]string{"plugin", "operation"},
	)

	mc.unloadTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_unload_duration_seconds",
			Help:    "Time taken to unload plugins (includes cleanup)",
			Buckets: latencyBuckets,
		},
		[]string{"plugin"},
	)

	mc.reloadTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gometa_plugin_reload_duration_seconds",
			Help:    "Time taken to hot-reload plugins (stop + start)",
			Buckets: latencyBuckets,
		},
		[]string{"plugin"},
	)

	mc.errorCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gometa_plugin_errors_total",
			Help: "Total number of plugin errors",
		},
		[]string{"plugin", "error_type"},
	)

	mc.stateGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "gometa_plugin_state",
			Help: "Current state of plugins (0=Unloaded, 1=Loading, 2=Loaded, 3=Active, 4=Stopping, 5=Stopped, 6=Failed)",
		},
		[]string{"plugin"},
	)

	mc.operationCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gometa_plugin_operations_total",
			Help: "Total number of plugin operations",
		},
		[]string{"plugin", "operation"},
	)
}

// recordDuration is a helper that records duration metrics with automatic trimming
func (mc *MetricsCollector) recordDuration(storage map[string][]time.Duration, key string, duration time.Duration) {
	if _, exists := storage[key]; !exists {
		storage[key] = make([]time.Duration, 0, maxMeasurements)
	}

	storage[key] = append(storage[key], duration)

	// Keep only last maxMeasurements
	if len(storage[key]) > maxMeasurements {
		storage[key] = storage[key][1:]
	}

	mc.lastUpdated = time.Now()
}

// RecordLoadTime records the time taken to load a plugin
func (mc *MetricsCollector) RecordLoadTime(pluginName string, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.loadTime.WithLabelValues(pluginName).Observe(duration.Seconds())
	mc.recordDuration(mc.pluginLoadTimes, pluginName, duration)
}

// RecordExecTime records the execution time of a plugin operation
func (mc *MetricsCollector) RecordExecTime(pluginName, operation string, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.execTime.WithLabelValues(pluginName, operation).Observe(duration.Seconds())
	key := pluginName + ":" + operation
	mc.recordDuration(mc.pluginExecTimes, key, duration)
}

// RecordUnloadTime records the time taken to unload a plugin
func (mc *MetricsCollector) RecordUnloadTime(pluginName string, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.unloadTime.WithLabelValues(pluginName).Observe(duration.Seconds())
	mc.recordDuration(mc.pluginUnloadTimes, pluginName, duration)
}

// RecordReloadTime records the time taken to hot-reload a plugin
func (mc *MetricsCollector) RecordReloadTime(pluginName string, duration time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.reloadTime.WithLabelValues(pluginName).Observe(duration.Seconds())
	mc.recordDuration(mc.pluginReloadTimes, pluginName, duration)
}

// RecordError records an error for a plugin
func (mc *MetricsCollector) RecordError(pluginName string, errorType ErrorType) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	errTypeStr := errorType.String()
	mc.errorCount.WithLabelValues(pluginName, errTypeStr).Inc()

	key := pluginName + ":" + errTypeStr
	mc.pluginErrorCounts[key]++
	mc.lastUpdated = time.Now()
}

// UpdateState updates the state gauge for a plugin
func (mc *MetricsCollector) UpdateState(pluginName string, state PluginState) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.stateGauge.WithLabelValues(pluginName).Set(float64(state))
	mc.lastUpdated = time.Now()
}

// RecordOperation records an operation for a plugin
func (mc *MetricsCollector) RecordOperation(pluginName, operation string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.operationCount.WithLabelValues(pluginName, operation).Inc()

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
		metrics["avg_load_time_ms"] = calculateAverage(loadTimes).Milliseconds()
		metrics["load_count"] = len(loadTimes)
	}

	// Execution times
	execMetrics := mc.extractPluginMetrics(pluginName, mc.pluginExecTimes)
	if len(execMetrics) > 0 {
		metrics["operations"] = execMetrics
	}

	// Error counts
	errorMetrics := mc.extractPluginCounts(pluginName, mc.pluginErrorCounts)
	if len(errorMetrics) > 0 {
		metrics["errors"] = errorMetrics
		metrics["total_errors"] = sumCounts(errorMetrics)
	}

	// Operation counts
	opCounts := mc.extractPluginCounts(pluginName, mc.operationCounts)
	if len(opCounts) > 0 {
		metrics["operation_counts"] = opCounts
	}

	return metrics
}

// extractPluginMetrics extracts metrics for a specific plugin from a duration map
func (mc *MetricsCollector) extractPluginMetrics(pluginName string, durations map[string][]time.Duration) map[string]interface{} {
	prefix := pluginName + ":"
	metrics := make(map[string]interface{})

	for key, times := range durations {
		if !strings.HasPrefix(key, prefix) || len(times) == 0 {
			continue
		}

		operation := strings.TrimPrefix(key, prefix)
		metrics[operation] = map[string]interface{}{
			"avg_time_ms": calculateAverage(times).Milliseconds(),
			"count":       len(times),
		}
	}

	return metrics
}

// extractPluginCounts extracts counts for a specific plugin from a count map
func (mc *MetricsCollector) extractPluginCounts(pluginName string, counts map[string]int64) map[string]int64 {
	prefix := pluginName + ":"
	result := make(map[string]int64)

	for key, count := range counts {
		if strings.HasPrefix(key, prefix) {
			operation := strings.TrimPrefix(key, prefix)
			result[operation] = count
		}
	}

	return result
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
	plugins := mc.collectUniquePlugins()
	metrics.TotalPlugins = len(plugins)

	// Calculate average load time
	metrics.AverageLoadTime = mc.calculateTotalAverageLoadTime()

	// Count operations
	for key, count := range mc.operationCounts {
		if operation := extractOperation(key); operation != "" {
			switch operation {
			case "start":
				metrics.TotalStarts += count
			case "stop":
				metrics.TotalStops += count
			}
		}
	}

	// Count errors
	metrics.TotalErrors = sumInt64Values(mc.pluginErrorCounts)

	// Errors per plugin
	for key, count := range mc.pluginErrorCounts {
		if plugin := extractPlugin(key); plugin != "" {
			metrics.PluginErrors[plugin] += int(count)
		}
	}

	return metrics
}

// collectUniquePlugins returns a set of all unique plugin names
func (mc *MetricsCollector) collectUniquePlugins() map[string]bool {
	plugins := make(map[string]bool)

	for key := range mc.pluginLoadTimes {
		plugins[key] = true
	}

	for key := range mc.pluginExecTimes {
		if plugin := extractPlugin(key); plugin != "" {
			plugins[plugin] = true
		}
	}

	return plugins
}

// calculateTotalAverageLoadTime calculates the average load time across all plugins
func (mc *MetricsCollector) calculateTotalAverageLoadTime() float64 {
	var totalLoadTime time.Duration
	var totalLoads int

	for _, times := range mc.pluginLoadTimes {
		for _, t := range times {
			totalLoadTime += t
			totalLoads++
		}
	}

	if totalLoads == 0 {
		return 0
	}

	return float64(totalLoadTime.Milliseconds()) / float64(totalLoads)
}

// GetLatencyPercentiles returns latency percentiles for a specific plugin and operation type
func (mc *MetricsCollector) GetLatencyPercentiles(pluginName, operationType string) map[string]float64 {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	durations := mc.getDurationsForOperation(pluginName, operationType)

	if len(durations) == 0 {
		return map[string]float64{
			"p50": 0, "p95": 0, "p99": 0,
			"count": 0, "min": 0, "max": 0, "avg": 0,
		}
	}

	sorted := make([]time.Duration, len(durations))
	copy(sorted, durations)
	sortDurations(sorted)

	return map[string]float64{
		"p50":   calculatePercentile(sorted, 0.50).Seconds() * 1000,
		"p95":   calculatePercentile(sorted, 0.95).Seconds() * 1000,
		"p99":   calculatePercentile(sorted, 0.99).Seconds() * 1000,
		"count": float64(len(durations)),
		"min":   sorted[0].Seconds() * 1000,
		"max":   sorted[len(sorted)-1].Seconds() * 1000,
		"avg":   calculateAverage(durations).Seconds() * 1000,
	}
}

// getDurationsForOperation retrieves duration data for a specific operation type
func (mc *MetricsCollector) getDurationsForOperation(pluginName, operationType string) []time.Duration {
	switch operationType {
	case "load":
		return mc.pluginLoadTimes[pluginName]
	case "unload":
		return mc.pluginUnloadTimes[pluginName]
	case "reload":
		return mc.pluginReloadTimes[pluginName]
	default:
		key := pluginName + ":" + operationType
		return mc.pluginExecTimes[key]
	}
}

// GetAllLatencyMetrics returns all latency metrics for a specific plugin
func (mc *MetricsCollector) GetAllLatencyMetrics(pluginName string) map[string]interface{} {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	metrics := map[string]interface{}{
		"plugin": pluginName,
	}

	// Add latency metrics for each operation type
	if latency := mc.calculateLatencyMetrics(mc.pluginLoadTimes[pluginName]); latency != nil {
		metrics["load"] = latency
	}

	if latency := mc.calculateLatencyMetrics(mc.pluginUnloadTimes[pluginName]); latency != nil {
		metrics["unload"] = latency
	}

	if latency := mc.calculateLatencyMetrics(mc.pluginReloadTimes[pluginName]); latency != nil {
		metrics["reload"] = latency
	}

	// Execution times by operation
	execMetrics := mc.calculateExecLatencyMetrics(pluginName)
	if len(execMetrics) > 0 {
		metrics["operations"] = execMetrics
	}

	return metrics
}

// calculateLatencyMetrics computes latency statistics from duration samples
func (mc *MetricsCollector) calculateLatencyMetrics(times []time.Duration) map[string]interface{} {
	if len(times) == 0 {
		return nil
	}

	sorted := make([]time.Duration, len(times))
	copy(sorted, times)
	sortDurations(sorted)

	return map[string]interface{}{
		"p50_ms": calculatePercentile(sorted, 0.50).Seconds() * 1000,
		"p95_ms": calculatePercentile(sorted, 0.95).Seconds() * 1000,
		"p99_ms": calculatePercentile(sorted, 0.99).Seconds() * 1000,
		"avg_ms": calculateAverage(times).Seconds() * 1000,
		"count":  len(times),
	}
}

// calculateExecLatencyMetrics computes execution latency for all operations of a plugin
func (mc *MetricsCollector) calculateExecLatencyMetrics(pluginName string) map[string]interface{} {
	prefix := pluginName + ":"
	execMetrics := make(map[string]interface{})

	for key, times := range mc.pluginExecTimes {
		if !strings.HasPrefix(key, prefix) || len(times) == 0 {
			continue
		}

		operation := strings.TrimPrefix(key, prefix)
		if latency := mc.calculateLatencyMetrics(times); latency != nil {
			execMetrics[operation] = latency
		}
	}

	return execMetrics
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
	summary["plugin_count"] = len(mc.collectUniquePlugins())

	// Total operations
	totalOps := sumInt64Values(mc.operationCounts)
	summary["total_operations"] = totalOps

	// Total errors
	totalErrors := sumInt64Values(mc.pluginErrorCounts)
	summary["total_errors"] = totalErrors

	// Error rate
	if totalOps > 0 {
		summary["error_rate"] = float64(totalErrors) / float64(totalOps)
	} else {
		summary["error_rate"] = 0.0
	}

	// Average load time
	if avgLoadTime := mc.calculateTotalAverageLoadTime(); avgLoadTime > 0 {
		summary["avg_load_time_ms"] = avgLoadTime
	}

	// Top errors
	if topErrors := mc.buildTopErrorsList(); len(topErrors) > 0 {
		summary["top_errors"] = topErrors
	}

	return summary
}

// buildTopErrorsList creates a list of top errors across all plugins
func (mc *MetricsCollector) buildTopErrorsList() []map[string]interface{} {
	topErrors := make([]map[string]interface{}, 0)

	for key, count := range mc.pluginErrorCounts {
		if count == 0 {
			continue
		}

		parts := strings.SplitN(key, ":", 2)
		if len(parts) != 2 {
			continue
		}

		topErrors = append(topErrors, map[string]interface{}{
			"plugin":     parts[0],
			"error_type": parts[1],
			"count":      count,
		})
	}

	return topErrors
}

// Helper functions

// calculateAverage computes the average of a slice of durations
func calculateAverage(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}

	var total time.Duration
	for _, d := range durations {
		total += d
	}

	return total / time.Duration(len(durations))
}

// extractPlugin extracts the plugin name from a "plugin:operation" key
func extractPlugin(key string) string {
	if idx := strings.IndexByte(key, ':'); idx > 0 {
		return key[:idx]
	}
	return ""
}

// extractOperation extracts the operation from a "plugin:operation" key
func extractOperation(key string) string {
	if idx := strings.IndexByte(key, ':'); idx >= 0 && idx < len(key)-1 {
		return key[idx+1:]
	}
	return ""
}

// sumCounts sums all values in a map[string]int64
func sumCounts(counts map[string]int64) int64 {
	var total int64
	for _, count := range counts {
		total += count
	}
	return total
}

// sumInt64Values sums all values in a map[string]int64
func sumInt64Values(m map[string]int64) int64 {
	var total int64
	for _, v := range m {
		total += v
	}
	return total
}

// sortDurations sorts a slice of time.Duration values in ascending order using sort.Slice
func sortDurations(durations []time.Duration) {
	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})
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
