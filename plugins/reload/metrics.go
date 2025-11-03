// Package reload provides metrics collection for plugin hot reload
package reload

import (
	"sync"
	"time"
)

// ReloadMetrics collects metrics for reload operations
type ReloadMetrics struct {
	mu                  sync.RWMutex
	reloadCounts        map[string]int64
	reloadSuccesses     map[string]int64
	reloadFailures      map[string]int64
	reloadDurations     map[string][]time.Duration
	rollbackCounts      map[string]int64
	rollbackSuccesses   map[string]int64
	rollbackFailures    map[string]int64
	autoReloadFailures  map[string]int64
	watchErrors         int64
	lastReloadTime      map[string]time.Time
	failureReasons      map[string]map[string]int64
	maxDurationSamples  int
}

// NewReloadMetrics creates a new reload metrics collector
func NewReloadMetrics() *ReloadMetrics {
	return &ReloadMetrics{
		reloadCounts:       make(map[string]int64),
		reloadSuccesses:    make(map[string]int64),
		reloadFailures:     make(map[string]int64),
		reloadDurations:    make(map[string][]time.Duration),
		rollbackCounts:     make(map[string]int64),
		rollbackSuccesses:  make(map[string]int64),
		rollbackFailures:   make(map[string]int64),
		autoReloadFailures: make(map[string]int64),
		lastReloadTime:     make(map[string]time.Time),
		failureReasons:     make(map[string]map[string]int64),
		maxDurationSamples: 100,
	}
}

// RecordReloadStart records the start of a reload operation
func (rm *ReloadMetrics) RecordReloadStart(pluginName string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.reloadCounts[pluginName]++
	rm.lastReloadTime[pluginName] = time.Now()
}

// RecordReloadSuccess records a successful reload
func (rm *ReloadMetrics) RecordReloadSuccess(pluginName string, duration time.Duration) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.reloadSuccesses[pluginName]++

	// Record duration
	if _, exists := rm.reloadDurations[pluginName]; !exists {
		rm.reloadDurations[pluginName] = []time.Duration{}
	}
	rm.reloadDurations[pluginName] = append(rm.reloadDurations[pluginName], duration)

	// Limit duration samples
	if len(rm.reloadDurations[pluginName]) > rm.maxDurationSamples {
		rm.reloadDurations[pluginName] = rm.reloadDurations[pluginName][1:]
	}
}

// RecordReloadFailure records a failed reload
func (rm *ReloadMetrics) RecordReloadFailure(pluginName string, reason string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.reloadFailures[pluginName]++

	// Record failure reason
	if _, exists := rm.failureReasons[pluginName]; !exists {
		rm.failureReasons[pluginName] = make(map[string]int64)
	}
	rm.failureReasons[pluginName][reason]++
}

// RecordRollbackSuccess records a successful rollback
func (rm *ReloadMetrics) RecordRollbackSuccess(pluginName string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.rollbackCounts[pluginName]++
	rm.rollbackSuccesses[pluginName]++
}

// RecordRollbackFailure records a failed rollback
func (rm *ReloadMetrics) RecordRollbackFailure(pluginName string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.rollbackCounts[pluginName]++
	rm.rollbackFailures[pluginName]++
}

// RecordAutoReloadFailure records a failed auto-reload
func (rm *ReloadMetrics) RecordAutoReloadFailure(pluginName string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.autoReloadFailures[pluginName]++
}

// RecordWatchError records a file watch error
func (rm *ReloadMetrics) RecordWatchError(error string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.watchErrors++
}

// GetMetrics returns all collected metrics
func (rm *ReloadMetrics) GetMetrics() map[string]interface{} {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	metrics := map[string]interface{}{
		"total_reloads":        rm.getTotalReloads(),
		"total_successes":      rm.getTotalSuccesses(),
		"total_failures":       rm.getTotalFailures(),
		"total_rollbacks":      rm.getTotalRollbacks(),
		"watch_errors":         rm.watchErrors,
		"success_rate":         rm.calculateSuccessRate(),
		"average_duration_ms":  rm.calculateAverageDuration(),
		"by_plugin":            rm.getPluginMetrics(),
		"failure_reasons":      rm.failureReasons,
	}

	return metrics
}

// GetPluginMetrics returns metrics for a specific plugin
func (rm *ReloadMetrics) GetPluginMetrics(pluginName string) map[string]interface{} {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	metrics := map[string]interface{}{
		"reload_count":      rm.reloadCounts[pluginName],
		"success_count":     rm.reloadSuccesses[pluginName],
		"failure_count":     rm.reloadFailures[pluginName],
		"rollback_count":    rm.rollbackCounts[pluginName],
		"auto_reload_failures": rm.autoReloadFailures[pluginName],
		"success_rate":      rm.calculatePluginSuccessRate(pluginName),
		"average_duration_ms": rm.calculatePluginAverageDuration(pluginName),
	}

	if lastReload, exists := rm.lastReloadTime[pluginName]; exists {
		metrics["last_reload"] = lastReload
		metrics["time_since_last_reload_seconds"] = time.Since(lastReload).Seconds()
	}

	if reasons, exists := rm.failureReasons[pluginName]; exists {
		metrics["failure_reasons"] = reasons
	}

	return metrics
}

// Reset resets all metrics
func (rm *ReloadMetrics) Reset() {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.reloadCounts = make(map[string]int64)
	rm.reloadSuccesses = make(map[string]int64)
	rm.reloadFailures = make(map[string]int64)
	rm.reloadDurations = make(map[string][]time.Duration)
	rm.rollbackCounts = make(map[string]int64)
	rm.rollbackSuccesses = make(map[string]int64)
	rm.rollbackFailures = make(map[string]int64)
	rm.autoReloadFailures = make(map[string]int64)
	rm.watchErrors = 0
	rm.lastReloadTime = make(map[string]time.Time)
	rm.failureReasons = make(map[string]map[string]int64)
}

// ResetPlugin resets metrics for a specific plugin
func (rm *ReloadMetrics) ResetPlugin(pluginName string) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	delete(rm.reloadCounts, pluginName)
	delete(rm.reloadSuccesses, pluginName)
	delete(rm.reloadFailures, pluginName)
	delete(rm.reloadDurations, pluginName)
	delete(rm.rollbackCounts, pluginName)
	delete(rm.rollbackSuccesses, pluginName)
	delete(rm.rollbackFailures, pluginName)
	delete(rm.autoReloadFailures, pluginName)
	delete(rm.lastReloadTime, pluginName)
	delete(rm.failureReasons, pluginName)
}

// getTotalReloads returns the total number of reloads
func (rm *ReloadMetrics) getTotalReloads() int64 {
	var total int64
	for _, count := range rm.reloadCounts {
		total += count
	}
	return total
}

// getTotalSuccesses returns the total number of successful reloads
func (rm *ReloadMetrics) getTotalSuccesses() int64 {
	var total int64
	for _, count := range rm.reloadSuccesses {
		total += count
	}
	return total
}

// getTotalFailures returns the total number of failed reloads
func (rm *ReloadMetrics) getTotalFailures() int64 {
	var total int64
	for _, count := range rm.reloadFailures {
		total += count
	}
	return total
}

// getTotalRollbacks returns the total number of rollbacks
func (rm *ReloadMetrics) getTotalRollbacks() int64 {
	var total int64
	for _, count := range rm.rollbackCounts {
		total += count
	}
	return total
}

// calculateSuccessRate calculates the overall success rate
func (rm *ReloadMetrics) calculateSuccessRate() float64 {
	total := rm.getTotalReloads()
	if total == 0 {
		return 0.0
	}
	successes := rm.getTotalSuccesses()
	return float64(successes) / float64(total) * 100.0
}

// calculatePluginSuccessRate calculates success rate for a plugin
func (rm *ReloadMetrics) calculatePluginSuccessRate(pluginName string) float64 {
	total := rm.reloadCounts[pluginName]
	if total == 0 {
		return 0.0
	}
	successes := rm.reloadSuccesses[pluginName]
	return float64(successes) / float64(total) * 100.0
}

// calculateAverageDuration calculates the average reload duration
func (rm *ReloadMetrics) calculateAverageDuration() float64 {
	var totalDuration time.Duration
	var count int

	for _, durations := range rm.reloadDurations {
		for _, d := range durations {
			totalDuration += d
			count++
		}
	}

	if count == 0 {
		return 0.0
	}

	avgDuration := totalDuration / time.Duration(count)
	return float64(avgDuration.Milliseconds())
}

// calculatePluginAverageDuration calculates average duration for a plugin
func (rm *ReloadMetrics) calculatePluginAverageDuration(pluginName string) float64 {
	durations, exists := rm.reloadDurations[pluginName]
	if !exists || len(durations) == 0 {
		return 0.0
	}

	var totalDuration time.Duration
	for _, d := range durations {
		totalDuration += d
	}

	avgDuration := totalDuration / time.Duration(len(durations))
	return float64(avgDuration.Milliseconds())
}

// getPluginMetrics returns per-plugin metrics
func (rm *ReloadMetrics) getPluginMetrics() map[string]interface{} {
	pluginMetrics := make(map[string]interface{})

	// Get list of all plugins
	plugins := make(map[string]bool)
	for plugin := range rm.reloadCounts {
		plugins[plugin] = true
	}

	// Build metrics for each plugin
	for plugin := range plugins {
		pluginMetrics[plugin] = rm.GetPluginMetrics(plugin)
	}

	return pluginMetrics
}