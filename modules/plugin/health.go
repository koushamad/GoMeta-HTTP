package plugin

import (
	"context"
	"time"

	"github.com/kousha/gometa/errors"
)

// HealthStatus represents the health status of a plugin at a point in time.
// It captures whether the plugin is healthy, when the check occurred,
// how long it took, and any errors encountered.
type HealthStatus struct {
	// Healthy indicates if the plugin is functioning correctly
	Healthy bool `json:"healthy"`

	// Timestamp is when this health check was performed
	Timestamp time.Time `json:"timestamp"`

	// Latency is how long the health check took
	Latency time.Duration `json:"latency"`

	// Error contains details if the health check failed
	// Nil if Healthy is true
	Error error `json:"error,omitempty"`

	// ProtocolVersion is the plugin's reported protocol version
	ProtocolVersion int `json:"protocol_version"`

	// Metadata is the plugin's reported metadata
	Metadata *PluginMetadata `json:"metadata,omitempty"`

	// ResponseTime is the raw RPC response time in nanoseconds
	ResponseTime int64 `json:"response_time_ns"`
}

// HealthChecker performs periodic health checks on plugins.
// It verifies that plugins are responsive and functioning correctly.
type HealthChecker struct {
	// interval is how often to perform health checks
	interval time.Duration

	// timeout is the maximum time to wait for a health check response
	timeout time.Duration
}

// NewHealthChecker creates a new health checker with the specified interval and timeout.
// The interval controls how often health checks are performed.
// The timeout controls how long to wait for each health check to complete.
func NewHealthChecker(interval, timeout time.Duration) *HealthChecker {
	if interval == 0 {
		interval = 30 * time.Second
	}
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	return &HealthChecker{
		interval: interval,
		timeout:  timeout,
	}
}

// CheckPlugin performs a health check on a plugin.
// It verifies that:
// 1. The plugin responds to RPC calls
// 2. The protocol version is supported
// 3. The plugin can return its capabilities
// 4. The response time is reasonable
//
// Returns a HealthStatus indicating the plugin's health and any errors.
func (hc *HealthChecker) CheckPlugin(plugin Plugin) (*HealthStatus, error) {
	if plugin == nil {
		err := errors.NewInvalidInput("plugin", "plugin is nil").
			WithModule("plugin").
			WithOperation("HealthChecker.CheckPlugin")
		return &HealthStatus{
			Healthy:   false,
			Timestamp: time.Now(),
			Error:     err,
		}, err
	}

	status := &HealthStatus{
		Timestamp: time.Now(),
		Healthy:   true, // Assume healthy until proven otherwise
	}

	// Create context with timeout for health check
	ctx, cancel := context.WithTimeout(context.Background(), hc.timeout)
	defer cancel()

	// Channel to receive health check result
	resultChan := make(chan error, 1)

	// Perform health checks in goroutine to respect timeout
	go func() {
		startTime := time.Now()

		// Check 1: Verify protocol version
		version := plugin.ProtocolVersion()
		status.ProtocolVersion = version
		if !IsVersionSupported(version) {
			resultChan <- errors.NewInvalidInput("protocol version", "unsupported protocol version").
				WithContext("version", version).
				WithModule("plugin").
				WithOperation("HealthChecker.CheckPlugin")
			return
		}

		// Check 2: Verify metadata is accessible
		metadata := plugin.Metadata()
		if metadata == nil {
			resultChan <- errors.NewInternal("plugin metadata is nil").
				WithModule("plugin").
				WithOperation("HealthChecker.CheckPlugin")
			return
		}
		status.Metadata = metadata

		// Check 3: Verify capabilities are accessible
		caps := plugin.Capabilities()
		if caps == nil {
			resultChan <- errors.NewInternal("plugin capabilities are nil").
				WithModule("plugin").
				WithOperation("HealthChecker.CheckPlugin")
			return
		}

		// Measure response time
		endTime := time.Now()
		status.Latency = endTime.Sub(startTime)
		status.ResponseTime = status.Latency.Nanoseconds()

		// Check if response time is reasonable (< 1 second)
		if status.Latency > 1*time.Second {
			resultChan <- errors.NewInternal("health check took too long").
				WithContext("latency", status.Latency).
				WithContext("max_latency", 1*time.Second).
				WithModule("plugin").
				WithOperation("HealthChecker.CheckPlugin")
			return
		}

		resultChan <- nil
	}()

	// Wait for result or timeout
	select {
	case err := <-resultChan:
		if err != nil {
			status.Healthy = false
			status.Error = err
			return status, err
		}
		return status, nil

	case <-ctx.Done():
		status.Healthy = false
		status.Error = errors.NewInternal("health check timeout").
			WithContext("timeout", hc.timeout).
			WithModule("plugin").
			WithOperation("HealthChecker.CheckPlugin")
		return status, status.Error
	}
}

// CheckPluginWithRetry performs a health check with retries.
// It will retry up to maxRetries times with exponential backoff.
// Returns the health status and any persistent errors.
func (hc *HealthChecker) CheckPluginWithRetry(plugin Plugin, maxRetries int) (*HealthStatus, error) {
	var lastStatus *HealthStatus
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		status, err := hc.CheckPlugin(plugin)
		lastStatus = status
		lastErr = err

		if err == nil && status.Healthy {
			return status, nil
		}

		// Don't retry on last attempt
		if attempt < maxRetries {
			// Exponential backoff: 100ms, 200ms, 400ms, etc.
			backoff := time.Duration(100<<uint(attempt)) * time.Millisecond
			time.Sleep(backoff)
		}
	}

	return lastStatus, errors.WrapInternal(lastErr, "health check failed after retries").
		WithContext("max_retries", maxRetries).
		WithModule("plugin").
		WithOperation("HealthChecker.CheckPluginWithRetry")
}

// BatchHealthCheck performs health checks on multiple plugins concurrently.
// Returns a map of plugin names to their health status.
// Useful for checking the health of all loaded plugins at once.
func (hc *HealthChecker) BatchHealthCheck(plugins map[string]Plugin) map[string]*HealthStatus {
	results := make(map[string]*HealthStatus)
	resultsChan := make(chan struct {
		name   string
		status *HealthStatus
	}, len(plugins))

	// Launch health checks concurrently
	for name, plugin := range plugins {
		go func(n string, p Plugin) {
			status, _ := hc.CheckPlugin(p)
			resultsChan <- struct {
				name   string
				status *HealthStatus
			}{name: n, status: status}
		}(name, plugin)
	}

	// Collect results
	for i := 0; i < len(plugins); i++ {
		result := <-resultsChan
		results[result.name] = result.status
	}

	return results
}

// GetInterval returns the health check interval
func (hc *HealthChecker) GetInterval() time.Duration {
	return hc.interval
}

// GetTimeout returns the health check timeout
func (hc *HealthChecker) GetTimeout() time.Duration {
	return hc.timeout
}

// SetInterval updates the health check interval
func (hc *HealthChecker) SetInterval(interval time.Duration) {
	if interval > 0 {
		hc.interval = interval
	}
}

// SetTimeout updates the health check timeout
func (hc *HealthChecker) SetTimeout(timeout time.Duration) {
	if timeout > 0 {
		hc.timeout = timeout
	}
}

// HealthReport provides a summary of plugin health over time
type HealthReport struct {
	// PluginName is the name of the plugin
	PluginName string `json:"plugin_name"`

	// TotalChecks is the total number of health checks performed
	TotalChecks int `json:"total_checks"`

	// SuccessfulChecks is the number of successful health checks
	SuccessfulChecks int `json:"successful_checks"`

	// FailedChecks is the number of failed health checks
	FailedChecks int `json:"failed_checks"`

	// AverageLatency is the average health check latency
	AverageLatency time.Duration `json:"average_latency"`

	// MaxLatency is the maximum health check latency observed
	MaxLatency time.Duration `json:"max_latency"`

	// MinLatency is the minimum health check latency observed
	MinLatency time.Duration `json:"min_latency"`

	// LastCheck is the most recent health status
	LastCheck *HealthStatus `json:"last_check,omitempty"`

	// FirstCheckTime is when the first health check was performed
	FirstCheckTime time.Time `json:"first_check_time"`

	// LastCheckTime is when the most recent health check was performed
	LastCheckTime time.Time `json:"last_check_time"`

	// CurrentlyHealthy indicates if the plugin is currently healthy
	CurrentlyHealthy bool `json:"currently_healthy"`
}

// HealthMonitor tracks plugin health over time and generates reports
type HealthMonitor struct {
	pluginName       string
	totalChecks      int
	successfulChecks int
	failedChecks     int
	totalLatency     time.Duration
	maxLatency       time.Duration
	minLatency       time.Duration
	lastCheck        *HealthStatus
	firstCheckTime   time.Time
	lastCheckTime    time.Time
}

// NewHealthMonitor creates a new health monitor for a plugin
func NewHealthMonitor(pluginName string) *HealthMonitor {
	return &HealthMonitor{
		pluginName: pluginName,
		minLatency: time.Hour, // Initialize to high value
	}
}

// RecordCheck records a health check result
func (hm *HealthMonitor) RecordCheck(status *HealthStatus) {
	if hm.firstCheckTime.IsZero() {
		hm.firstCheckTime = status.Timestamp
	}

	hm.totalChecks++
	hm.lastCheckTime = status.Timestamp
	hm.lastCheck = status

	if status.Healthy {
		hm.successfulChecks++
	} else {
		hm.failedChecks++
	}

	// Update latency statistics
	hm.totalLatency += status.Latency
	if status.Latency > hm.maxLatency {
		hm.maxLatency = status.Latency
	}
	if status.Latency < hm.minLatency {
		hm.minLatency = status.Latency
	}
}

// GetReport generates a health report
func (hm *HealthMonitor) GetReport() *HealthReport {
	avgLatency := time.Duration(0)
	if hm.totalChecks > 0 {
		avgLatency = hm.totalLatency / time.Duration(hm.totalChecks)
	}

	currentlyHealthy := false
	if hm.lastCheck != nil {
		currentlyHealthy = hm.lastCheck.Healthy
	}

	return &HealthReport{
		PluginName:       hm.pluginName,
		TotalChecks:      hm.totalChecks,
		SuccessfulChecks: hm.successfulChecks,
		FailedChecks:     hm.failedChecks,
		AverageLatency:   avgLatency,
		MaxLatency:       hm.maxLatency,
		MinLatency:       hm.minLatency,
		LastCheck:        hm.lastCheck,
		FirstCheckTime:   hm.firstCheckTime,
		LastCheckTime:    hm.lastCheckTime,
		CurrentlyHealthy: currentlyHealthy,
	}
}

// Reset resets the health monitor statistics
func (hm *HealthMonitor) Reset() {
	hm.totalChecks = 0
	hm.successfulChecks = 0
	hm.failedChecks = 0
	hm.totalLatency = 0
	hm.maxLatency = 0
	hm.minLatency = time.Hour
	hm.lastCheck = nil
	hm.firstCheckTime = time.Time{}
	hm.lastCheckTime = time.Time{}
}
