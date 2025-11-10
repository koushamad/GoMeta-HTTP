// Package errors provides observability integration for error tracking.
//
// This file integrates the errors package with the observability system,
// enabling error metrics, tracing, and correlation.
package errors

import (
	"context"
	stdErrors "errors"
	"fmt"
	"sync"
	"time"

	"github.com/kousha/gometa/internal/observability"
)

// ObservabilityIntegration connects errors with the observability system.
type ObservabilityIntegration struct {
	tracker       *observability.PerformanceTracker
	metrics       *observability.MetricsCollector
	enabled       bool
	mu            sync.RWMutex
	errorRegistry map[string]*ErrorStats
}

// ErrorStats tracks statistics for a specific error type.
type ErrorStats struct {
	ErrorType    string    `json:"error_type"`
	Count        int64     `json:"count"`
	FirstSeen    time.Time `json:"first_seen"`
	LastSeen     time.Time `json:"last_seen"`
	LastMessage  string    `json:"last_message"`
	SampleTraces []string  `json:"sample_traces,omitempty"`
}

// NewObservabilityIntegration creates error observability integration.
//
// Parameters:
//   - tracker: PerformanceTracker for metrics and tracing
//
// Returns:
//   - *ObservabilityIntegration: Integration instance
//
// Example:
//
//	integration := errors.NewObservabilityIntegration(tracker)
//	integration.TrackError(ctx, err)
func NewObservabilityIntegration(tracker *observability.PerformanceTracker) *ObservabilityIntegration {
	var metrics *observability.MetricsCollector
	if tracker != nil {
		metrics = tracker.GetMetricsCollector()
	}

	return &ObservabilityIntegration{
		tracker:       tracker,
		metrics:       metrics,
		enabled:       true,
		errorRegistry: make(map[string]*ErrorStats),
	}
}

// Enable enables error tracking.
func (o *ObservabilityIntegration) Enable() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.enabled = true
}

// Disable disables error tracking.
func (o *ObservabilityIntegration) Disable() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.enabled = false
}

// IsEnabled returns whether error tracking is enabled.
func (o *ObservabilityIntegration) IsEnabled() bool {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.enabled
}

// TrackError records an error with observability context.
//
// Parameters:
//   - ctx: Context (may contain trace information)
//   - err: Error to track
//
// Records:
//   - Error count metrics by type
//   - Error event in active span (if any)
//   - Error statistics
//
// Example:
//
//	err := doSomething()
//	if err != nil {
//	    integration.TrackError(ctx, err)
//	    return err
//	}
func (o *ObservabilityIntegration) TrackError(ctx context.Context, err error) {
	if !o.IsEnabled() || err == nil {
		return
	}

	// Determine error type
	errorType := classifyError(err)

	// Record metrics
	o.recordErrorMetrics(errorType)

	// Add to error registry
	o.updateErrorRegistry(errorType, err, ctx)

	// Add error event to span if available
	o.addErrorToSpan(ctx, err, errorType)
}

// classifyError determines the error type/category.
//
// This function unwraps errors to find the underlying CoreError for accurate classification.
// This is important because errors may be wrapped multiple times (e.g., by executor),
// and we want to classify based on the root cause, not the wrapper.
func classifyError(err error) string {
	// First, try to find the most specific CoreError by unwrapping
	// This handles cases where errors are wrapped by executor or other layers
	var mostSpecificCode string
	current := err

	for current != nil {
		if coreErr, ok := current.(CoreError); ok {
			code := coreErr.Code()

			// Map error codes to classification strings
			var classification string
			switch code {
			case ErrCodeInvalidConfig:
				classification = "invalid_config"
			case ErrCodeModuleNotFound:
				classification = "module_not_found"
			case ErrCodeModuleLoadFailed:
				classification = "module_load_failed"
			case ErrCodeNotFound:
				classification = "not_found"
			case ErrCodeInvalidInput:
				classification = "invalid_input"
			case ErrCodeInternal:
				classification = "internal_error"
			case ErrCodeDatabase:
				classification = "database_error"
			case ErrCodeFileSystem:
				classification = "filesystem_error"
			case ErrCodeUnauthorized:
				classification = "unauthorized"
			case ErrCodeDependencyFailed:
				classification = "dependency_failed"
			case ErrCodeCircularDep:
				classification = "circular_dependency"
			case ErrCodeValidationFailed:
				classification = "validation_error"
			case ErrCodeCircuitOpen:
				classification = "circuit_open"
			case ErrCodeRetryExhausted:
				classification = "retry_exhausted"
			default:
				classification = string(code)
			}

			// If this is not a wrapper error (InvalidInput), use it immediately
			// InvalidInput is commonly used by executor to wrap other errors
			if code != ErrCodeInvalidInput {
				return classification
			}

			// Store InvalidInput as fallback but keep unwrapping
			if mostSpecificCode == "" {
				mostSpecificCode = classification
			}
		}

		// Try to unwrap
		unwrapped := stdErrors.Unwrap(current)
		if unwrapped == nil {
			break
		}
		current = unwrapped
	}

	// Return the most specific classification found, or "unknown_error"
	if mostSpecificCode != "" {
		return mostSpecificCode
	}

	return "unknown_error"
}

// recordErrorMetrics records error metrics.
func (o *ObservabilityIntegration) recordErrorMetrics(errorType string) {
	if o.metrics == nil {
		return
	}

	// Increment total error count
	o.metrics.IncrementCounter("errors.total.count", 1)

	// Increment by error type
	metricName := fmt.Sprintf("errors.%s.count", errorType)
	o.metrics.IncrementCounter(metricName, 1)
}

// updateErrorRegistry updates error statistics.
func (o *ObservabilityIntegration) updateErrorRegistry(errorType string, err error, ctx context.Context) {
	o.mu.Lock()
	defer o.mu.Unlock()

	now := time.Now()
	stats, exists := o.errorRegistry[errorType]

	if !exists {
		stats = &ErrorStats{
			ErrorType:    errorType,
			Count:        0,
			FirstSeen:    now,
			SampleTraces: make([]string, 0, 10),
		}
		o.errorRegistry[errorType] = stats
	}

	stats.Count++
	stats.LastSeen = now
	stats.LastMessage = err.Error()

	// Store trace ID if available
	if traceCtx := observability.ExtractTraceContext(ctx); traceCtx != nil {
		if len(stats.SampleTraces) < 10 {
			stats.SampleTraces = append(stats.SampleTraces, traceCtx.TraceID)
		}
	}
}

// addErrorToSpan adds error information to the active span.
func (o *ObservabilityIntegration) addErrorToSpan(ctx context.Context, err error, errorType string) {
	if o.tracker == nil {
		return
	}

	// Get trace collector
	traces := o.tracker.GetTraceCollector()
	if traces == nil {
		return
	}

	// Get span ID from trace context
	traceCtx := observability.ExtractTraceContext(ctx)
	if traceCtx == nil {
		return
	}

	// Get span
	span, ok := traces.GetSpan(traceCtx.SpanID)
	if !ok || span == nil {
		return
	}

	// Mark span as error
	span.RecordError(err)

	// Add error event
	span.AddEvent("error.occurred", map[string]interface{}{
		"error.type":    errorType,
		"error.message": err.Error(),
	})
}

// GetErrorStats returns statistics for a specific error type.
//
// Parameters:
//   - errorType: Error type to query
//
// Returns:
//   - *ErrorStats: Error statistics
//   - bool: Whether stats exist
//
// Example:
//
//	stats, ok := integration.GetErrorStats("invalid_config")
//	if ok {
//	    fmt.Printf("Count: %d, First seen: %v\n", stats.Count, stats.FirstSeen)
//	}
func (o *ObservabilityIntegration) GetErrorStats(errorType string) (*ErrorStats, bool) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	stats, ok := o.errorRegistry[errorType]
	if !ok {
		return nil, false
	}

	// Return a copy to prevent race conditions
	statsCopy := &ErrorStats{
		ErrorType:    stats.ErrorType,
		Count:        stats.Count,
		FirstSeen:    stats.FirstSeen,
		LastSeen:     stats.LastSeen,
		LastMessage:  stats.LastMessage,
		SampleTraces: make([]string, len(stats.SampleTraces)),
	}
	copy(statsCopy.SampleTraces, stats.SampleTraces)

	return statsCopy, true
}

// GetAllErrorStats returns statistics for all error types.
//
// Returns:
//   - map[string]*ErrorStats: All error statistics
//
// Example:
//
//	allStats := integration.GetAllErrorStats()
//	for errorType, stats := range allStats {
//	    fmt.Printf("%s: %d occurrences\n", errorType, stats.Count)
//	}
func (o *ObservabilityIntegration) GetAllErrorStats() map[string]*ErrorStats {
	o.mu.RLock()
	defer o.mu.RUnlock()

	result := make(map[string]*ErrorStats, len(o.errorRegistry))
	for errorType, stats := range o.errorRegistry {
		result[errorType] = &ErrorStats{
			ErrorType:    stats.ErrorType,
			Count:        stats.Count,
			FirstSeen:    stats.FirstSeen,
			LastSeen:     stats.LastSeen,
			LastMessage:  stats.LastMessage,
			SampleTraces: make([]string, len(stats.SampleTraces)),
		}
		copy(result[errorType].SampleTraces, stats.SampleTraces)
	}

	return result
}

// ResetStats clears all error statistics.
//
// Example:
//
//	integration.ResetStats()
func (o *ObservabilityIntegration) ResetStats() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.errorRegistry = make(map[string]*ErrorStats)
}

// GetTopErrors returns the top N most frequent error types.
//
// Parameters:
//   - n: Number of top errors to return
//
// Returns:
//   - []*ErrorStats: Top error statistics
//
// Example:
//
//	topErrors := integration.GetTopErrors(5)
//	for _, stats := range topErrors {
//	    fmt.Printf("%s: %d\n", stats.ErrorType, stats.Count)
//	}
func (o *ObservabilityIntegration) GetTopErrors(n int) []*ErrorStats {
	o.mu.RLock()
	defer o.mu.RUnlock()

	// Collect all stats
	allStats := make([]*ErrorStats, 0, len(o.errorRegistry))
	for _, stats := range o.errorRegistry {
		allStats = append(allStats, stats)
	}

	// Sort by count (descending)
	sortErrorStatsByCount(allStats)

	// Return top N
	if n > len(allStats) {
		n = len(allStats)
	}

	result := make([]*ErrorStats, n)
	for i := 0; i < n; i++ {
		result[i] = &ErrorStats{
			ErrorType:    allStats[i].ErrorType,
			Count:        allStats[i].Count,
			FirstSeen:    allStats[i].FirstSeen,
			LastSeen:     allStats[i].LastSeen,
			LastMessage:  allStats[i].LastMessage,
			SampleTraces: make([]string, len(allStats[i].SampleTraces)),
		}
		copy(result[i].SampleTraces, allStats[i].SampleTraces)
	}

	return result
}

// sortErrorStatsByCount sorts error stats by count (descending).
func sortErrorStatsByCount(stats []*ErrorStats) {
	// Simple bubble sort - sufficient for small datasets
	n := len(stats)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if stats[j].Count < stats[j+1].Count {
				stats[j], stats[j+1] = stats[j+1], stats[j]
			}
		}
	}
}

// GetErrorRate calculates error rate over a time window.
//
// Parameters:
//   - errorType: Error type to calculate rate for (empty = all errors)
//   - window: Time window to consider
//
// Returns:
//   - float64: Errors per second
//
// Example:
//
//	rate := integration.GetErrorRate("invalid_config", 5*time.Minute)
//	fmt.Printf("Error rate: %.2f errors/sec\n", rate)
func (o *ObservabilityIntegration) GetErrorRate(errorType string, window time.Duration) float64 {
	o.mu.RLock()
	defer o.mu.RUnlock()

	now := time.Now()
	cutoff := now.Add(-window)

	var count int64
	if errorType == "" {
		// All errors
		for _, stats := range o.errorRegistry {
			if stats.LastSeen.After(cutoff) {
				count += stats.Count
			}
		}
	} else {
		// Specific error type
		if stats, ok := o.errorRegistry[errorType]; ok {
			if stats.LastSeen.After(cutoff) {
				count = stats.Count
			}
		}
	}

	// Calculate rate
	seconds := window.Seconds()
	if seconds == 0 {
		return 0
	}

	return float64(count) / seconds
}

// Global integration instance (optional convenience)
var globalIntegration *ObservabilityIntegration
var globalMu sync.RWMutex

// SetGlobalIntegration sets the global error observability integration.
//
// Parameters:
//   - integration: Integration instance
//
// Example:
//
//	errors.SetGlobalIntegration(integration)
//	// Now errors.Track(ctx, err) will use this integration
func SetGlobalIntegration(integration *ObservabilityIntegration) {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalIntegration = integration
}

// GetGlobalIntegration returns the global integration instance.
//
// Returns:
//   - *ObservabilityIntegration: Global integration (may be nil)
func GetGlobalIntegration() *ObservabilityIntegration {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return globalIntegration
}

// Track is a convenience function that uses the global integration.
//
// Parameters:
//   - ctx: Context
//   - err: Error to track
//
// Example:
//
//	err := doSomething()
//	if err != nil {
//	    errors.Track(ctx, err)
//	    return err
//	}
func Track(ctx context.Context, err error) {
	integration := GetGlobalIntegration()
	if integration != nil {
		integration.TrackError(ctx, err)
	}
}
