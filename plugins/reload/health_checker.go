// Package reload provides health checking for plugin hot reload
package reload

import (
	"context"
	"sync"
	"time"
)

// HealthChecker performs health checks on plugins
type HealthChecker interface {
	// CheckHealth checks if a plugin is healthy
	CheckHealth(ctx context.Context, pluginName string) (bool, error)
	// ScheduleHealthCheck schedules periodic health checks
	ScheduleHealthCheck(pluginName string, interval time.Duration)
	// StopHealthCheck stops health checks for a plugin
	StopHealthCheck(pluginName string)
	// GetHealthHistory returns health check history
	GetHealthHistory(pluginName string) []HealthCheckResult
}

// DefaultHealthChecker is the default implementation
type DefaultHealthChecker struct {
	mu              sync.RWMutex
	healthHistory   map[string][]HealthCheckResult
	scheduledChecks map[string]context.CancelFunc
	maxHistorySize  int
}

// HealthCheckResult represents the result of a health check
type HealthCheckResult struct {
	// Timestamp is when the check was performed
	Timestamp time.Time `json:"timestamp"`
	// Healthy indicates if the plugin was healthy
	Healthy bool `json:"healthy"`
	// ResponseTime is how long the check took
	ResponseTime time.Duration `json:"response_time"`
	// Error contains any error message
	Error string `json:"error,omitempty"`
	// Details contains additional check details
	Details map[string]interface{} `json:"details,omitempty"`
}

// NewHealthChecker creates a new health checker
func NewHealthChecker() HealthChecker {
	return &DefaultHealthChecker{
		healthHistory:   make(map[string][]HealthCheckResult),
		scheduledChecks: make(map[string]context.CancelFunc),
		maxHistorySize:  50,
	}
}

// CheckHealth checks if a plugin is healthy
func (hc *DefaultHealthChecker) CheckHealth(ctx context.Context, pluginName string) (bool, error) {
	startTime := time.Now()

	// In a real implementation, this would call the plugin's HealthCheck method
	// For now, we simulate a health check
	healthy := true
	var checkErr error

	// Simulate health check delay
	time.Sleep(10 * time.Millisecond)

	// Record result
	result := HealthCheckResult{
		Timestamp:    startTime,
		Healthy:      healthy,
		ResponseTime: time.Since(startTime),
		Details:      make(map[string]interface{}),
	}

	if checkErr != nil {
		result.Error = checkErr.Error()
		healthy = false
	}

	// Add to history
	hc.addToHistory(pluginName, result)

	return healthy, checkErr
}

// ScheduleHealthCheck schedules periodic health checks
func (hc *DefaultHealthChecker) ScheduleHealthCheck(pluginName string, interval time.Duration) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	// Stop existing scheduled check if any
	if cancel, exists := hc.scheduledChecks[pluginName]; exists {
		cancel()
	}

	// Create context for scheduled checks
	ctx, cancel := context.WithCancel(context.Background())
	hc.scheduledChecks[pluginName] = cancel

	// Start periodic health checks
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = hc.CheckHealth(ctx, pluginName)
			}
		}
	}()
}

// StopHealthCheck stops health checks for a plugin
func (hc *DefaultHealthChecker) StopHealthCheck(pluginName string) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	if cancel, exists := hc.scheduledChecks[pluginName]; exists {
		cancel()
		delete(hc.scheduledChecks, pluginName)
	}
}

// GetHealthHistory returns health check history
func (hc *DefaultHealthChecker) GetHealthHistory(pluginName string) []HealthCheckResult {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	history, exists := hc.healthHistory[pluginName]
	if !exists {
		return []HealthCheckResult{}
	}

	// Return copy of history
	result := make([]HealthCheckResult, len(history))
	copy(result, history)
	return result
}

// addToHistory adds a health check result to history
func (hc *DefaultHealthChecker) addToHistory(pluginName string, result HealthCheckResult) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	if _, exists := hc.healthHistory[pluginName]; !exists {
		hc.healthHistory[pluginName] = []HealthCheckResult{}
	}

	hc.healthHistory[pluginName] = append(hc.healthHistory[pluginName], result)

	// Trim history if needed
	if len(hc.healthHistory[pluginName]) > hc.maxHistorySize {
		hc.healthHistory[pluginName] = hc.healthHistory[pluginName][1:]
	}
}
