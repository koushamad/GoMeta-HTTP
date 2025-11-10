package manager

import (
	"context"
	"fmt"
	"time"

	"github.com/kousha/gometa/internal/observability"
)

// ObservabilityIntegration integrates plugin manager with unified observability system.
//
// This bridges the plugin manager's metrics with the core observability infrastructure,
// enabling:
// - Unified metrics collection across all components
// - Distributed tracing for plugin operations
// - Integration with the observability dashboard
// - Consistent latency tracking
type ObservabilityIntegration struct {
	tracker *observability.PerformanceTracker
	enabled bool
}

// NewObservabilityIntegration creates a new observability integration.
//
// Parameters:
//   - tracker: Performance tracker from core observability system
//
// Returns:
//   - *ObservabilityIntegration: Initialized integration
func NewObservabilityIntegration(tracker *observability.PerformanceTracker) *ObservabilityIntegration {
	return &ObservabilityIntegration{
		tracker: tracker,
		enabled: tracker != nil,
	}
}

// TrackPluginLoad tracks plugin loading with distributed tracing.
//
// Parameters:
//   - ctx: Context for trace propagation
//   - pluginName: Name of the plugin being loaded
//   - loadFunc: Function that performs the load operation
//
// Returns:
//   - error: Any error from the load operation
//
// Example:
//
//	err := integration.TrackPluginLoad(ctx, "validator", func(ctx context.Context) error {
//	    return plugin.Load()
//	})
func (oi *ObservabilityIntegration) TrackPluginLoad(
	ctx context.Context,
	pluginName string,
	loadFunc func(context.Context) error,
) error {
	if !oi.enabled {
		return loadFunc(ctx)
	}

	operationName := "plugin.load." + pluginName
	return oi.tracker.TrackOperation(ctx, operationName, observability.SpanKindInternal,
		func(ctx context.Context, span *observability.Span) error {
			if span != nil {
				span.SetAttributes(map[string]interface{}{
					"plugin.name":      pluginName,
					"plugin.operation": "load",
				})
			}
			return loadFunc(ctx)
		})
}

// TrackPluginStart tracks plugin start with distributed tracing.
//
// Parameters:
//   - ctx: Context for trace propagation
//   - pluginName: Name of the plugin being started
//   - startFunc: Function that performs the start operation
//
// Returns:
//   - error: Any error from the start operation
func (oi *ObservabilityIntegration) TrackPluginStart(
	ctx context.Context,
	pluginName string,
	startFunc func(context.Context) error,
) error {
	if !oi.enabled {
		return startFunc(ctx)
	}

	operationName := "plugin.start." + pluginName
	return oi.tracker.TrackOperation(ctx, operationName, observability.SpanKindInternal,
		func(ctx context.Context, span *observability.Span) error {
			if span != nil {
				span.SetAttributes(map[string]interface{}{
					"plugin.name":      pluginName,
					"plugin.operation": "start",
				})
			}
			return startFunc(ctx)
		})
}

// TrackPluginStop tracks plugin stop with distributed tracing.
//
// Parameters:
//   - ctx: Context for trace propagation
//   - pluginName: Name of the plugin being stopped
//   - stopFunc: Function that performs the stop operation
//
// Returns:
//   - error: Any error from the stop operation
func (oi *ObservabilityIntegration) TrackPluginStop(
	ctx context.Context,
	pluginName string,
	stopFunc func(context.Context) error,
) error {
	if !oi.enabled {
		return stopFunc(ctx)
	}

	operationName := "plugin.stop." + pluginName
	return oi.tracker.TrackOperation(ctx, operationName, observability.SpanKindInternal,
		func(ctx context.Context, span *observability.Span) error {
			if span != nil {
				span.SetAttributes(map[string]interface{}{
					"plugin.name":      pluginName,
					"plugin.operation": "stop",
				})
			}
			return stopFunc(ctx)
		})
}

// TrackPluginCall tracks plugin RPC call with distributed tracing.
//
// Parameters:
//   - ctx: Context for trace propagation
//   - pluginName: Name of the plugin
//   - method: RPC method being called
//   - callFunc: Function that performs the RPC call
//
// Returns:
//   - error: Any error from the call operation
//
// Example:
//
//	err := integration.TrackPluginCall(ctx, "validator", "Validate", func(ctx context.Context) error {
//	    return plugin.Validate(data)
//	})
func (oi *ObservabilityIntegration) TrackPluginCall(
	ctx context.Context,
	pluginName string,
	method string,
	callFunc func(context.Context) error,
) error {
	if !oi.enabled {
		return callFunc(ctx)
	}

	operationName := "plugin.call." + pluginName + "." + method
	return oi.tracker.TrackOperation(ctx, operationName, observability.SpanKindClient,
		func(ctx context.Context, span *observability.Span) error {
			if span != nil {
				span.SetAttributes(map[string]interface{}{
					"plugin.name":      pluginName,
					"plugin.operation": "call",
					"plugin.method":    method,
					"rpc.system":       "grpc",
				})
			}
			return callFunc(ctx)
		})
}

// TrackPluginHealthCheck tracks plugin health check with distributed tracing.
//
// Parameters:
//   - ctx: Context for trace propagation
//   - pluginName: Name of the plugin
//   - checkFunc: Function that performs the health check
//
// Returns:
//   - error: Any error from the health check
func (oi *ObservabilityIntegration) TrackPluginHealthCheck(
	ctx context.Context,
	pluginName string,
	checkFunc func(context.Context) error,
) error {
	if !oi.enabled {
		return checkFunc(ctx)
	}

	operationName := "plugin.health." + pluginName
	return oi.tracker.TrackOperation(ctx, operationName, observability.SpanKindInternal,
		func(ctx context.Context, span *observability.Span) error {
			if span != nil {
				span.SetAttributes(map[string]interface{}{
					"plugin.name":      pluginName,
					"plugin.operation": "health_check",
				})
			}
			return checkFunc(ctx)
		})
}

// RecordPluginMetrics records plugin-specific metrics to the unified system.
//
// This should be called periodically to sync plugin manager metrics
// with the core observability system.
//
// Parameters:
//   - pluginName: Name of the plugin
//   - metrics: Plugin metrics from the plugin manager
func (oi *ObservabilityIntegration) RecordPluginMetrics(pluginName string, metrics map[string]interface{}) {
	if !oi.enabled {
		return
	}

	metricsCollector := oi.tracker.GetMetricsCollector()
	if metricsCollector == nil {
		return
	}

	// Record load count
	if loadCount, ok := metrics["load_count"].(int); ok {
		metricsCollector.IncrementCounter("plugin."+pluginName+".loads", int64(loadCount))
	}

	// Record average load time
	if avgLoadTime, ok := metrics["avg_load_time_ms"].(int64); ok {
		metricsCollector.RecordHistogram("plugin."+pluginName+".load_time", float64(avgLoadTime))
	}

	// Record operations
	if operations, ok := metrics["operations"].(map[string]interface{}); ok {
		for opName, opData := range operations {
			if opMap, ok := opData.(map[string]interface{}); ok {
				// Record operation count
				if count, ok := opMap["count"].(int); ok {
					metricsCollector.IncrementCounter("plugin."+pluginName+"."+opName+".calls", int64(count))
				}

				// Record operation latency
				if avgTime, ok := opMap["avg_time_ms"].(int64); ok {
					metricsCollector.RecordHistogram("plugin."+pluginName+"."+opName+".latency", float64(avgTime))
				}
			}
		}
	}

	// Record errors
	if totalErrors, ok := metrics["total_errors"].(int64); ok && totalErrors > 0 {
		metricsCollector.IncrementCounter("plugin."+pluginName+".errors", totalErrors)
	}
}

// MeasurePluginLatency measures latency of a plugin operation and records it.
//
// Parameters:
//   - pluginName: Name of the plugin
//   - operation: Operation name
//   - fn: Function to measure
//
// Returns:
//   - time.Duration: Duration of the operation
//   - error: Any error from the operation
//
// Example:
//
//	duration, err := integration.MeasurePluginLatency("validator", "validate", func() error {
//	    return plugin.Validate(data)
//	})
func (oi *ObservabilityIntegration) MeasurePluginLatency(
	pluginName string,
	operation string,
	fn func() error,
) (time.Duration, error) {
	if !oi.enabled {
		start := time.Now()
		err := fn()
		return time.Since(start), err
	}

	// Use standalone MeasureDuration function
	duration, err := observability.MeasureDuration(fn)

	// Record to metrics if available
	if oi.tracker.GetMetricsCollector() != nil {
		metricName := "plugin." + pluginName + "." + operation + ".latency"
		oi.tracker.GetMetricsCollector().RecordHistogram(metricName, float64(duration.Milliseconds()))
	}

	return duration, err
}

// GetTracker returns the underlying performance tracker.
//
// Returns:
//   - *observability.PerformanceTracker: The tracker instance
func (oi *ObservabilityIntegration) GetTracker() *observability.PerformanceTracker {
	return oi.tracker
}

// IsEnabled returns whether observability integration is enabled.
//
// Returns:
//   - bool: True if enabled
func (oi *ObservabilityIntegration) IsEnabled() bool {
	return oi.enabled
}

// PluginManagerObservability wraps the plugin manager with observability.
//
// This provides a higher-level integration that automatically tracks
// all plugin operations without requiring explicit instrumentation.
type PluginManagerObservability struct {
	manager     *Manager
	integration *ObservabilityIntegration
}

// WrapManagerWithObservability wraps a plugin manager with observability.
//
// Parameters:
//   - manager: Plugin manager to wrap
//   - tracker: Performance tracker
//
// Returns:
//   - *PluginManagerObservability: Wrapped manager
func WrapManagerWithObservability(
	manager *Manager,
	tracker *observability.PerformanceTracker,
) *PluginManagerObservability {
	return &PluginManagerObservability{
		manager:     manager,
		integration: NewObservabilityIntegration(tracker),
	}
}

// LoadPlugin loads a plugin with observability tracking.
//
// Parameters:
//   - ctx: Context for trace propagation
//   - pluginName: Name of the plugin to load
//
// Returns:
//   - error: Any error from the load operation
func (pmo *PluginManagerObservability) LoadPlugin(ctx context.Context, pluginName string) error {
	return pmo.integration.TrackPluginLoad(ctx, pluginName, func(ctx context.Context) error {
		// Check if plugin exists
		entry, err := pmo.manager.registry.Get(pluginName)
		if err != nil {
			return fmt.Errorf("plugin not found: %s: %w", pluginName, err)
		}
		if entry == nil {
			return fmt.Errorf("plugin not found: %s", pluginName)
		}

		// For load tracking, we just record the time - actual loading is done by lifecycle.Start
		startTime := time.Now()

		// Plugin loading happens during Start in this codebase
		// Record metrics for consistency with the plugin manager's interface
		duration := time.Since(startTime)
		if pmo.manager.config.EnableMetrics {
			pmo.manager.metrics.RecordLoadTime(pluginName, duration)
		}

		return nil
	})
}

// StartPlugin starts a plugin with observability tracking.
//
// Parameters:
//   - ctx: Context for trace propagation
//   - pluginName: Name of the plugin to start
//
// Returns:
//   - error: Any error from the start operation
func (pmo *PluginManagerObservability) StartPlugin(ctx context.Context, pluginName string) error {
	return pmo.integration.TrackPluginStart(ctx, pluginName, func(ctx context.Context) error {
		// Check if plugin exists
		entry, err := pmo.manager.registry.Get(pluginName)
		if err != nil {
			return fmt.Errorf("plugin not found: %s: %w", pluginName, err)
		}
		if entry == nil {
			return fmt.Errorf("plugin not found: %s", pluginName)
		}

		startTime := time.Now()
		err = pmo.manager.lifecycle.Start(pluginName)
		duration := time.Since(startTime)

		// Record to plugin manager's metrics
		if pmo.manager.config.EnableMetrics {
			pmo.manager.metrics.RecordExecTime(pluginName, "start", duration)
			pmo.manager.metrics.RecordOperation(pluginName, "start")
		}

		return err
	})
}

// StopPlugin stops a plugin with observability tracking.
//
// Parameters:
//   - ctx: Context for trace propagation
//   - pluginName: Name of the plugin to stop
//
// Returns:
//   - error: Any error from the stop operation
func (pmo *PluginManagerObservability) StopPlugin(ctx context.Context, pluginName string) error {
	return pmo.integration.TrackPluginStop(ctx, pluginName, func(ctx context.Context) error {
		// Check if plugin exists
		entry, err := pmo.manager.registry.Get(pluginName)
		if err != nil {
			return fmt.Errorf("plugin not found: %s: %w", pluginName, err)
		}
		if entry == nil {
			return fmt.Errorf("plugin not found: %s", pluginName)
		}

		startTime := time.Now()
		err = pmo.manager.lifecycle.Stop(pluginName)
		duration := time.Since(startTime)

		// Record to plugin manager's metrics
		if pmo.manager.config.EnableMetrics {
			pmo.manager.metrics.RecordExecTime(pluginName, "stop", duration)
			pmo.manager.metrics.RecordOperation(pluginName, "stop")
		}

		return err
	})
}

// GetManager returns the underlying plugin manager.
//
// Returns:
//   - *Manager: The manager instance
func (pmo *PluginManagerObservability) GetManager() *Manager {
	return pmo.manager
}

// GetIntegration returns the observability integration.
//
// Returns:
//   - *ObservabilityIntegration: The integration instance
func (pmo *PluginManagerObservability) GetIntegration() *ObservabilityIntegration {
	return pmo.integration
}

// SyncMetrics syncs all plugin metrics to the unified observability system.
//
// This should be called periodically to ensure plugin manager metrics
// are visible in the observability dashboard.
func (pmo *PluginManagerObservability) SyncMetrics() {
	if !pmo.manager.config.EnableMetrics {
		return
	}

	// Get all plugins
	plugins := pmo.manager.registry.List()
	for _, entry := range plugins {
		if entry == nil {
			continue
		}

		pluginName := entry.Metadata.Name

		// Get metrics for this plugin
		metrics := pmo.manager.metrics.GetPluginMetrics(pluginName)

		// Record to unified system
		pmo.integration.RecordPluginMetrics(pluginName, metrics)
	}
}
