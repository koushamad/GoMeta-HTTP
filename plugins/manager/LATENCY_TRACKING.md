# Plugin Manager Latency Tracking

This document describes the latency tracking capabilities added to the plugin manager for comprehensive performance monitoring.

## Overview

The plugin manager now tracks latency for all plugin lifecycle operations:
- **Load latency**: Time to load and initialize a plugin
- **Execute latency**: Time for plugin operations (start, stop, execute)
- **Unload latency**: Time to unload and cleanup a plugin
- **Hot-reload latency**: Total time for restart (stop + start)

All latency metrics support histogram analysis with percentile calculations (p50, p95, p99) to identify performance outliers and trends.

## Metrics Architecture

### Histogram Buckets

Latency metrics use optimized histogram buckets ranging from 1ms to 60s:

```go
latencyBuckets := []float64{
    0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5,
    1.0, 2.5, 5.0, 10.0, 30.0, 60.0,
}
```

These buckets capture:
- Fast operations: 1-100ms (plugin start/stop)
- Medium operations: 100ms-5s (complex initialization)
- Slow operations: 5-60s (large plugin loads, network operations)

### Prometheus Metrics

The following Prometheus metrics are exposed:

#### Load Latency
```
gometa_plugin_load_duration_seconds{plugin="plugin_name"}
```
Tracks time taken to load and initialize plugins.

#### Execute Latency
```
gometa_plugin_exec_duration_seconds{plugin="plugin_name", operation="start|stop|execute"}
```
Tracks time for plugin operations.

#### Unload Latency
```
gometa_plugin_unload_duration_seconds{plugin="plugin_name"}
```
Tracks time to unload and cleanup plugins.

#### Hot-Reload Latency
```
gometa_plugin_reload_duration_seconds{plugin="plugin_name"}
```
Tracks total time for plugin restart (stop + start).

## API Usage

### Recording Latency

The manager automatically records latency for all operations:

```go
// Load latency (automatic in Start())
manager.Start("my-plugin")  // Records load time

// Execute latency (automatic in operations)
manager.Stop("my-plugin")   // Records stop time

// Unload latency (automatic in Unregister())
manager.Unregister("my-plugin")  // Records unload time

// Hot-reload latency (automatic in Restart())
manager.Restart("my-plugin")  // Records reload time
```

### Retrieving Latency Metrics

#### Get Percentiles for Specific Operation

```go
// Get load latency percentiles
percentiles := manager.metrics.GetLatencyPercentiles("my-plugin", "load")

fmt.Printf("Load latency p50: %.2f ms\n", percentiles["p50"])
fmt.Printf("Load latency p95: %.2f ms\n", percentiles["p95"])
fmt.Printf("Load latency p99: %.2f ms\n", percentiles["p99"])
fmt.Printf("Average: %.2f ms\n", percentiles["avg"])
fmt.Printf("Min: %.2f ms\n", percentiles["min"])
fmt.Printf("Max: %.2f ms\n", percentiles["max"])
fmt.Printf("Count: %.0f\n", percentiles["count"])
```

#### Get All Latency Metrics for Plugin

```go
// Get comprehensive latency metrics
metrics := manager.metrics.GetAllLatencyMetrics("my-plugin")

// Access load metrics
if loadMetrics, ok := metrics["load"].(map[string]interface{}); ok {
    fmt.Printf("Load p50: %.2f ms\n", loadMetrics["p50_ms"])
    fmt.Printf("Load p95: %.2f ms\n", loadMetrics["p95_ms"])
    fmt.Printf("Load p99: %.2f ms\n", loadMetrics["p99_ms"])
    fmt.Printf("Load avg: %.2f ms\n", loadMetrics["avg_ms"])
}

// Access unload metrics
if unloadMetrics, ok := metrics["unload"].(map[string]interface{}); ok {
    fmt.Printf("Unload p50: %.2f ms\n", unloadMetrics["p50_ms"])
}

// Access reload metrics
if reloadMetrics, ok := metrics["reload"].(map[string]interface{}); ok {
    fmt.Printf("Reload p50: %.2f ms\n", reloadMetrics["p50_ms"])
}

// Access operation-specific metrics
if operations, ok := metrics["operations"].(map[string]interface{}); ok {
    if startMetrics, ok := operations["start"].(map[string]interface{}); ok {
        fmt.Printf("Start p95: %.2f ms\n", startMetrics["p95_ms"])
    }
}
```

### Manual Recording (Advanced)

For custom instrumentation:

```go
// Record load time manually
start := time.Now()
// ... plugin load logic ...
manager.metrics.RecordLoadTime("my-plugin", time.Since(start))

// Record unload time manually
start = time.Now()
// ... plugin unload logic ...
manager.metrics.RecordUnloadTime("my-plugin", time.Since(start))

// Record reload time manually
start = time.Now()
// ... plugin reload logic ...
manager.metrics.RecordReloadTime("my-plugin", time.Since(start))

// Record execution time manually
start = time.Now()
// ... plugin execution logic ...
manager.metrics.RecordExecTime("my-plugin", "custom_op", time.Since(start))
```

## Data Retention

The metrics collector maintains a sliding window of the **last 100 measurements** for each operation type per plugin. This provides:
- Reasonable memory footprint
- Recent performance history
- Sufficient samples for percentile accuracy

Older measurements are automatically discarded when the limit is reached.

## Percentile Calculation

Percentiles are calculated using linear interpolation:

- **p50 (median)**: 50% of operations complete faster
- **p95**: 95% of operations complete faster (identifies slow operations)
- **p99**: 99% of operations complete faster (identifies outliers)

### Example Interpretation

```
Plugin: my-plugin
Load Latency:
  p50: 50ms   (typical case)
  p95: 200ms  (slow cases)
  p99: 500ms  (outliers, potential issues)
```

If p99 is significantly higher than p95, investigate:
- Resource contention
- Network delays
- Initialization bottlenecks

## Integration with Observability

Latency metrics integrate with the GoMeta observability package:

### Prometheus Export

All histogram metrics are automatically exported in Prometheus format:

```
# HELP gometa_plugin_load_duration_seconds Time taken to load plugins
# TYPE gometa_plugin_load_duration_seconds histogram
gometa_plugin_load_duration_seconds_bucket{plugin="my-plugin",le="0.001"} 0
gometa_plugin_load_duration_seconds_bucket{plugin="my-plugin",le="0.005"} 2
gometa_plugin_load_duration_seconds_bucket{plugin="my-plugin",le="0.01"} 5
...
gometa_plugin_load_duration_seconds_sum{plugin="my-plugin"} 1.234
gometa_plugin_load_duration_seconds_count{plugin="my-plugin"} 10
```

### Querying in Prometheus

```promql
# Average load time over 5 minutes
rate(gometa_plugin_load_duration_seconds_sum[5m]) /
rate(gometa_plugin_load_duration_seconds_count[5m])

# p95 load latency
histogram_quantile(0.95,
  rate(gometa_plugin_load_duration_seconds_bucket[5m])
)

# p99 reload latency by plugin
histogram_quantile(0.99,
  sum by (plugin, le) (
    rate(gometa_plugin_reload_duration_seconds_bucket[5m])
  )
)
```

## Performance Considerations

### Overhead

Latency tracking adds minimal overhead:
- Recording: O(1) mutex lock + append
- Storage: ~800 bytes per plugin per operation type (100 samples × 8 bytes)
- Percentile calculation: O(n log n) sorting (max 100 items)

### Concurrency

All metrics operations are thread-safe:
- Read-write mutexes for concurrent access
- No data races (verified with `go test -race`)
- Safe for concurrent plugin operations

## Monitoring Best Practices

### Set Alerts

Configure alerts for latency anomalies:

```yaml
# Alert if p95 load latency exceeds 5s
- alert: PluginLoadSlow
  expr: |
    histogram_quantile(0.95,
      rate(gometa_plugin_load_duration_seconds_bucket[5m])
    ) > 5
  annotations:
    summary: "Plugin {{ $labels.plugin }} loading slowly"

# Alert if p99 reload latency exceeds 10s
- alert: PluginReloadSlow
  expr: |
    histogram_quantile(0.99,
      rate(gometa_plugin_reload_duration_seconds_bucket[5m])
    ) > 10
  annotations:
    summary: "Plugin {{ $labels.plugin }} reload too slow"
```

### Dashboard Panels

Create Grafana dashboards:

```json
{
  "title": "Plugin Load Latency (p95)",
  "targets": [
    {
      "expr": "histogram_quantile(0.95, rate(gometa_plugin_load_duration_seconds_bucket[5m]))"
    }
  ]
}
```

### Log Analysis

Correlate high latency with errors:

```go
if p99 := manager.metrics.GetLatencyPercentiles("my-plugin", "load")["p99"]; p99 > 5000 {
    logger.Warn("high load latency detected",
        "plugin", "my-plugin",
        "p99_ms", p99,
        "threshold_ms", 5000,
    )
}
```

## Troubleshooting

### High Load Latency

**Symptoms**: p95/p99 load latency > 5s

**Possible Causes**:
- Large plugin binaries
- Network delays (if loading from remote)
- Disk I/O bottlenecks
- Resource contention

**Investigation**:
```go
// Check all latency metrics
metrics := manager.metrics.GetAllLatencyMetrics("slow-plugin")
fmt.Printf("Load distribution: %+v\n", metrics["load"])

// Check for errors
pluginMetrics := manager.metrics.GetPluginMetrics("slow-plugin")
fmt.Printf("Errors: %+v\n", pluginMetrics["errors"])
```

### High Reload Latency

**Symptoms**: p95/p99 reload latency significantly higher than load + unload

**Possible Causes**:
- Slow cleanup in stop phase
- Resource leaks preventing restart
- State synchronization delays

**Investigation**:
```go
// Compare operation latencies
loadP95 := manager.metrics.GetLatencyPercentiles("plugin", "load")["p95"]
unloadP95 := manager.metrics.GetLatencyPercentiles("plugin", "unload")["p95"]
reloadP95 := manager.metrics.GetLatencyPercentiles("plugin", "reload")["p95"]

// Reload should be approximately load + unload
expected := loadP95 + unloadP95
if reloadP95 > expected*1.5 {
    logger.Warn("reload latency exceeds expected",
        "reload_ms", reloadP95,
        "expected_ms", expected,
    )
}
```

### Percentile Spikes

**Symptoms**: p99 much higher than p95

**Investigation**:
```go
percentiles := manager.metrics.GetLatencyPercentiles("plugin", "load")

// Check spread
spread := percentiles["p99"] - percentiles["p95"]
if spread > percentiles["p95"] {
    logger.Warn("high latency variance",
        "plugin", "plugin",
        "p95_ms", percentiles["p95"],
        "p99_ms", percentiles["p99"],
        "spread_ms", spread,
    )
}
```

## Testing

### Unit Tests

The latency tracking feature includes comprehensive tests:

```bash
# Run latency tests
go test -v -run TestLatency ./plugins/manager/

# Run with race detection
go test -race -run TestLatency ./plugins/manager/

# Check coverage
go test -coverprofile=coverage.out ./plugins/manager/
go tool cover -func=coverage.out | grep -E '(metrics.go|latency)'
```

### Load Testing

Simulate high-load scenarios:

```go
func BenchmarkLatencyRecording(b *testing.B) {
    mc := NewMetricsCollector()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        mc.RecordLoadTime("plugin", 100*time.Millisecond)
    }
}

func BenchmarkPercentileCalculation(b *testing.B) {
    mc := NewMetricsCollector()

    // Populate with 100 samples
    for i := 0; i < 100; i++ {
        mc.RecordLoadTime("plugin", time.Duration(i)*time.Millisecond)
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        mc.GetLatencyPercentiles("plugin", "load")
    }
}
```

## Future Enhancements

Potential improvements for latency tracking:

1. **Configurable bucket sizes**: Allow custom latency buckets per plugin
2. **Time-based retention**: Keep last N minutes instead of last N samples
3. **Latency SLOs**: Define and track Service Level Objectives
4. **Automatic anomaly detection**: Alert on statistical outliers
5. **Latency breakdown**: Track sub-operations within load/unload
6. **Cross-plugin comparison**: Compare latency across plugin types

## References

- Plugin Manager: `plugins/manager/manager.go`
- Metrics Implementation: `plugins/manager/metrics.go`
- Test Suite: `plugins/manager/latency_test.go`
- Observability Integration: `internal/observability/`
- Prometheus Documentation: https://prometheus.io/docs/concepts/metric_types/#histogram

---

**Last Updated**: 2025-11-10
**Feature**: Issue #488 - Add latency tracking to plugin manager
**Coverage**: 87.0% (exceeds 85% target)
**Status**: Implemented and tested
