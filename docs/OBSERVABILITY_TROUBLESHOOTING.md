---
title: "GoMeta Observability Troubleshooting Guide"
type: "troubleshooting"
description: "Comprehensive troubleshooting guide for common GoMeta observability issues with solutions and debugging strategies"
audience:
  - "developers"
  - "operators"
  - "sre"
tags:
  - "troubleshooting"
  - "debugging"
  - "observability"
  - "support"
status: "published"
version: "1.0.0"
last_updated: "2025-11-10"
---

# GoMeta Observability Troubleshooting Guide

This guide provides solutions to common observability issues, debugging strategies, and best practices for maintaining healthy monitoring systems.

## Table of Contents

1. [Metrics Issues](#metrics-issues)
2. [Tracing Issues](#tracing-issues)
3. [Performance Issues](#performance-issues)
4. [Integration Issues](#integration-issues)
5. [Prometheus Issues](#prometheus-issues)
6. [Grafana Issues](#grafana-issues)
7. [Error Tracking Issues](#error-tracking-issues)
8. [Production Issues](#production-issues)

---

## Metrics Issues

### Issue: No Metrics Appearing

**Symptoms**:
- `/metrics` endpoint returns empty response
- Prometheus shows no data
- Dashboard shows "No data"

**Diagnosis**:
```bash
# Check if metrics endpoint is accessible
curl http://localhost:9090/metrics

# Check if HTTP server is running
netstat -an | grep 9090

# Check application logs for errors
tail -f /var/log/gometa/app.log
```

**Solutions**:

1. **Verify observability initialization**:
   ```go
   // Ensure this is in main()
   metrics := observability.NewMetricsCollector()
   tracker := observability.NewPerformanceTracker(metrics, traces)
   handlers := observability.NewHTTPHandlers(tracker)
   http.Handle("/metrics", handlers.MetricsHandler())
   ```

2. **Verify HTTP server is started**:
   ```go
   go func() {
       if err := http.ListenAndServe(":9090", nil); err != nil {
           log.Fatal(err) // This will exit if port is taken
       }
   }()
   ```

3. **Check port conflicts**:
   ```bash
   # Find what's using port 9090
   lsof -i :9090

   # Use different port if needed
   http.ListenAndServe(":9091", nil)
   ```

### Issue: Metrics Not Updating

**Symptoms**:
- Metrics endpoint returns data but values don't change
- Counters stay at 0
- Histograms empty

**Diagnosis**:
```go
// Add debug logging
metrics := tracker.GetMetricsCollector()
log.Printf("Total metrics: %d", len(metrics.GetAllMetrics()))

// Check specific metric
count := metrics.GetCounter("module.executions.total")
log.Printf("Execution count: %d", count)
```

**Solutions**:

1. **Verify metrics are being recorded**:
   ```go
   // In module code, add logging
   func (m *MyModule) Process(ctx *core.Context) error {
       log.Println("Module processing started")
       err := m.tracker.TrackModuleExecution(...)
       log.Printf("Tracking result: %v", err)
       return err
   }
   ```

2. **Ensure tracker is passed to modules**:
   ```go
   // In runtime initialization
   ctx.Set("performance.tracker", tracker)

   // In module Init()
   trackerRaw, ok := ctx.Get("performance.tracker")
   if !ok {
       log.Println("WARNING: Tracker not found in context")
   }
   ```

3. **Check for nil tracker**:
   ```go
   func (m *MyModule) Process(ctx *core.Context) error {
       if m.tracker == nil {
           log.Println("ERROR: Tracker is nil!")
           return fmt.Errorf("tracker not initialized")
       }
       return m.tracker.TrackModuleExecution(...)
   }
   ```

### Issue: High Cardinality Metrics

**Symptoms**:
- Prometheus consuming excessive memory
- Slow query performance
- "Too many metrics" errors

**Diagnosis**:
```promql
# Count unique metric series
count({__name__=~".+"})

# Find high-cardinality metrics
topk(10, count by (__name__)({__name__=~".+"}))
```

**Solutions**:

1. **Avoid unbounded label values**:
   ```go
   // BAD: User ID as label (unbounded)
   metrics.IncrementCounter("requests", map[string]string{
       "user_id": userID, // Potentially millions of values
   })

   // GOOD: Request type as label (bounded)
   metrics.IncrementCounter("requests", map[string]string{
       "type": requestType, // Limited set of values
   })
   ```

2. **Use metric relabeling**:
   ```yaml
   # prometheus.yml
   metric_relabel_configs:
     - source_labels: [__name__]
       regex: 'high_cardinality_.*'
       action: drop
   ```

3. **Aggregate before recording**:
   ```go
   // Instead of per-item metrics
   for _, item := range items {
       metrics.IncrementCounter("item.processed") // High cardinality
   }

   // Aggregate first
   count := len(items)
   metrics.IncrementCounter("items.batch.processed", count)
   ```

### Issue: Missing Metric Labels

**Symptoms**:
- Metrics appear without expected labels
- Cannot filter by module/operation

**Diagnosis**:
```bash
# Check metric format
curl http://localhost:9090/metrics | grep module_executions_total

# Expected: module_executions_total{module="parser"} 42
# Problem: module_executions_total 42
```

**Solutions**:

1. **Set labels when recording metrics**:
   ```go
   // Correct way
   metrics.IncrementCounter("module.executions.total", 1)
   metrics.SetLabels("module.executions.total", map[string]string{
       "module": moduleName,
   })

   // Or use helper that sets labels automatically
   metrics.IncrementCounterWithLabels("module.executions.total", 1, map[string]string{
       "module": moduleName,
   })
   ```

2. **Verify label setting in module code**:
   ```go
   func (m *MyModule) Process(ctx *core.Context) error {
       return m.tracker.TrackModuleExecution(
           ctx.GetStdContext(),
           m.Name(), // This becomes a label
           "process",
           m.doProcess,
       )
   }
   ```

---

## Tracing Issues

### Issue: Spans Not Appearing

**Symptoms**:
- No trace data available
- `GetSpan()` returns not found
- Active span count stays at 0

**Diagnosis**:
```go
traces := tracker.GetTraceCollector()
log.Printf("Active spans: %d", traces.GetActiveSpanCount())
log.Printf("Completed spans: %d", traces.GetCompletedSpanCount())
```

**Solutions**:

1. **Verify tracing is enabled**:
   ```go
   // Ensure traces collector is created
   traces := observability.NewTraceCollector(10000)
   tracker := observability.NewPerformanceTracker(metrics, traces)

   // NOT like this (disables tracing)
   tracker := observability.NewPerformanceTracker(metrics, nil)
   ```

2. **Ensure spans are completed**:
   ```go
   ctx, span := traces.StartSpan(ctx, "operation", SpanKindInternal)
   defer span.End()                // IMPORTANT: End the span
   defer traces.CompleteSpan(span) // IMPORTANT: Mark as complete

   // Do work...
   ```

3. **Check span retention limit**:
   ```go
   // If limit is too small, old spans are evicted
   traces := observability.NewTraceCollector(10000)

   // Increase if needed
   traces := observability.NewTraceCollector(100000)
   ```

### Issue: Broken Trace Hierarchy

**Symptoms**:
- Child spans not linked to parents
- Spans appear as separate traces
- ParentID is empty

**Diagnosis**:
```go
span, _ := traces.GetSpan(spanID)
log.Printf("TraceID: %s", span.TraceID)
log.Printf("ParentID: %s", span.ParentID) // Should not be empty for child spans
```

**Solutions**:

1. **Ensure context is propagated**:
   ```go
   // CORRECT: Pass context from parent
   ctx, parentSpan := traces.StartSpan(ctx, "parent", SpanKindInternal)
   err := childOperation(ctx) // Pass ctx, not context.Background()

   // WRONG: Creates new context (loses trace)
   ctx, parentSpan := traces.StartSpan(ctx, "parent", SpanKindInternal)
   err := childOperation(context.Background()) // Lost trace context!
   ```

2. **Use tracker's TrackOperation**:
   ```go
   // Automatic context propagation
   tracker.TrackOperation(ctx, "parent", SpanKindInternal,
       func(ctx context.Context, span *Span) error {
           // ctx already has trace context
           return tracker.TrackOperation(ctx, "child", SpanKindInternal,
               func(ctx context.Context, span *Span) error {
                   // Automatically linked to parent
                   return nil
               })
       })
   ```

### Issue: Trace Context Lost

**Symptoms**:
- Trace IDs not available in logs
- Cannot correlate errors with traces
- TraceContext is nil

**Diagnosis**:
```go
traceCtx := observability.ExtractTraceContext(ctx)
if traceCtx == nil {
    log.Println("No trace context in context!")
} else {
    log.Printf("TraceID: %s, SpanID: %s", traceCtx.TraceID, traceCtx.SpanID)
}
```

**Solutions**:

1. **Use UpdateContext for core.Context**:
   ```go
   // When using core.Context with tracing
   stdCtx := ctx.GetStdContext()
   stdCtx, span := traces.StartSpan(stdCtx, "operation", SpanKindInternal)

   // Inject back into core.Context
   ctx.UpdateContext(stdCtx)
   ```

2. **Ensure stdlib context.Context is used**:
   ```go
   // TrackOperation expects context.Context, not core.Context
   stdCtx := coreCtx.GetStdContext()
   tracker.TrackOperation(stdCtx, "operation", ...)
   ```

---

## Performance Issues

### Issue: High Memory Usage

**Symptoms**:
- Application memory growing continuously
- OOM (Out of Memory) errors
- Slow garbage collection

**Diagnosis**:
```bash
# Check memory usage
ps aux | grep gometa

# Take heap profile
curl http://localhost:6060/debug/pprof/heap > heap.prof
go tool pprof heap.prof

# Check for leaks
go tool pprof -alloc_space heap.prof
```

**Solutions**:

1. **Reduce span retention**:
   ```go
   // Default: 10,000 spans (~5MB)
   traces := observability.NewTraceCollector(10000)

   // Reduce for lower memory
   traces := observability.NewTraceCollector(1000) // ~500KB

   // Or disable if not needed
   tracker := observability.NewPerformanceTracker(metrics, nil)
   ```

2. **Flush completed spans periodically**:
   ```go
   go func() {
       ticker := time.NewTicker(5 * time.Minute)
       defer ticker.Stop()
       for range ticker.C {
           traces.Flush()
       }
   }()
   ```

3. **Limit histogram retention**:
   ```go
   // Histograms store all values
   // For high-frequency operations, consider sampling
   if rand.Intn(100) < 10 { // Sample 10%
       metrics.RecordHistogram("operation.duration", duration)
   }
   ```

### Issue: High CPU Usage

**Symptoms**:
- CPU usage >80%
- Slow response times
- High system load

**Diagnosis**:
```bash
# Take CPU profile
curl http://localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof
go tool pprof cpu.prof

# Check for hot paths
go tool pprof -http=:8080 cpu.prof
```

**Solutions**:

1. **Reduce metrics collection frequency**:
   ```go
   // Instead of tracking every operation
   tracker.TrackOperation(ctx, "high.frequency.op", ...)

   // Sample 1 in 100
   if rand.Intn(100) == 0 {
       tracker.TrackOperation(ctx, "high.frequency.op", ...)
   }
   ```

2. **Disable tracing for hot paths**:
   ```go
   // Disable tracing temporarily
   tracker.DisableTracing()

   // Only track with metrics
   tracker.TrackOperation(ctx, "hot.path", ...) // Only metrics, no spans

   // Re-enable later
   tracker.EnableTracing()
   ```

3. **Use recording rules in Prometheus**:
   ```yaml
   # Pre-aggregate expensive queries
   - record: job:module_latency:p95
     expr: histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m]))
   ```

### Issue: Tracking Overhead Too High

**Symptoms**:
- Operations 10-20% slower with tracking
- Latency increased noticeably

**Diagnosis**:
```go
// Measure overhead
start := time.Now()
tracker.TrackOperation(ctx, "operation", SpanKindInternal, operation)
overhead := time.Since(start)
log.Printf("Tracking overhead: %v", overhead)
```

**Solutions**:

1. **Check operation duration**:
   ```go
   // Tracking overhead is ~111µs
   // For 10ms operation: 111µs / 10ms = 1.11% (acceptable)
   // For 100µs operation: 111µs / 100µs = 111% (too high!)

   // Solution: Don't track sub-millisecond operations
   if expectedDuration > 1*time.Millisecond {
       tracker.TrackOperation(...)
   }
   ```

2. **Use metrics only for hot paths**:
   ```go
   // Create lightweight tracker (metrics only)
   lightTracker := observability.NewPerformanceTracker(metrics, nil)

   // Use for hot paths
   lightTracker.TrackOperation(ctx, "hot.path", ...)
   ```

3. **Reduce attribute complexity**:
   ```go
   // Expensive: Computing attributes
   span.SetAttribute("computed_value", expensiveComputation())

   // Cheap: Static attributes
   span.SetAttribute("module", moduleName)
   ```

---

## Integration Issues

### Issue: Runtime Not Passing Tracker

**Symptoms**:
- Modules can't access tracker
- `ctx.Get("performance.tracker")` returns false

**Diagnosis**:
```go
// In module Init()
trackerRaw, ok := ctx.Get("performance.tracker")
log.Printf("Tracker found: %v", ok)
```

**Solutions**:

1. **Set tracker in context before module execution**:
   ```go
   // In runtime initialization
   rt := runtime.NewRuntime(cfg)
   rt.SetPerformanceTracker(tracker)

   // Or manually
   ctx.Set("performance.tracker", tracker)
   ```

2. **Verify SetPerformanceTracker implementation**:
   ```go
   // In runtime.go
   func (r *Runtime) SetPerformanceTracker(tracker *observability.PerformanceTracker) {
       r.tracker = tracker
       // IMPORTANT: Also set in context
       r.ctx.Set("performance.tracker", tracker)
   }
   ```

### Issue: Context Conversion Errors

**Symptoms**:
- Type assertion panics
- "cannot convert context" errors

**Solutions**:

1. **Use correct context type**:
   ```go
   // For TrackOperation, use stdlib context.Context
   stdCtx := coreCtx.GetStdContext()
   tracker.TrackOperation(stdCtx, "operation", ...)

   // NOT core.Context directly
   tracker.TrackOperation(coreCtx, "operation", ...) // ERROR!
   ```

2. **Add helper method to core.Context**:
   ```go
   // In core/context.go
   func (c *Context) GetStdContext() context.Context {
       if c.Context != nil {
           return c.Context
       }
       return context.Background()
   }
   ```

---

## Prometheus Issues

### Issue: Prometheus Not Scraping

**Symptoms**:
- Target shows as DOWN in Prometheus UI
- No metrics in Prometheus
- `up{job="gometa"} == 0`

**Diagnosis**:
```bash
# Test metrics endpoint manually
curl http://localhost:9090/metrics

# Check Prometheus targets
curl http://localhost:9090/api/v1/targets

# Check Prometheus logs
tail -f /var/log/prometheus/prometheus.log
```

**Solutions**:

1. **Verify target configuration**:
   ```yaml
   # prometheus.yml
   scrape_configs:
     - job_name: 'gometa'
       static_configs:
         - targets: ['localhost:9090'] # Correct host and port
       scrape_interval: 15s
       scrape_timeout: 10s
   ```

2. **Check network connectivity**:
   ```bash
   # From Prometheus host
   telnet localhost 9090

   # Or use curl
   curl -v http://localhost:9090/metrics
   ```

3. **Check firewall rules**:
   ```bash
   # Allow port 9090
   sudo ufw allow 9090/tcp

   # Or for specific IP
   sudo ufw allow from 10.0.0.1 to any port 9090
   ```

### Issue: Scrape Timeouts

**Symptoms**:
- Prometheus logs show "context deadline exceeded"
- Intermittent data gaps
- Target health flapping

**Diagnosis**:
```promql
# Check scrape duration
scrape_duration_seconds{job="gometa"}

# Should be < scrape_timeout (default 10s)
```

**Solutions**:

1. **Increase scrape timeout**:
   ```yaml
   scrape_configs:
     - job_name: 'gometa'
       scrape_timeout: 30s # Increase from 10s
   ```

2. **Reduce metric cardinality** (see High Cardinality section)

3. **Optimize metric export**:
   ```go
   // Cache exported metrics for short duration
   var (
       cachedMetrics string
       cacheTime     time.Time
       cacheDuration = 5 * time.Second
       cacheMutex    sync.RWMutex
   )

   http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
       cacheMutex.RLock()
       if time.Since(cacheTime) < cacheDuration {
           w.Write([]byte(cachedMetrics))
           cacheMutex.RUnlock()
           return
       }
       cacheMutex.RUnlock()

       cacheMutex.Lock()
       cachedMetrics = exporter.Export()
       cacheTime = time.Now()
       cacheMutex.Unlock()

       w.Write([]byte(cachedMetrics))
   })
   ```

### Issue: Incorrect Metric Values

**Symptoms**:
- Counters decreasing
- Rates incorrect
- Unexpected values

**Diagnosis**:
```promql
# Check raw counter values
module_executions_total

# Check rate calculation
rate(module_executions_total[5m])

# Compare with application logs
```

**Solutions**:

1. **Don't reset counters**:
   ```go
   // WRONG: Resetting counter
   metrics.SetCounter("executions", 0) // DON'T DO THIS

   // RIGHT: Only increment
   metrics.IncrementCounter("executions", 1)
   ```

2. **Use correct metric types**:
   ```go
   // Use Counter for monotonically increasing values
   metrics.IncrementCounter("requests.total", 1)

   // Use Gauge for values that can go up and down
   metrics.SetGauge("active.connections", count)

   // Use Histogram for distributions
   metrics.RecordHistogram("request.duration", duration)
   ```

3. **Handle application restarts**:
   ```promql
   # Use rate() which handles counter resets
   rate(module_executions_total[5m])

   # NOT increase() for long time ranges
   increase(module_executions_total[24h]) # Can be wrong after restart
   ```

---

## Grafana Issues

### Issue: Panels Show "No Data"

**Symptoms**:
- Grafana panels empty
- Query returns no results
- "No data" message displayed

**Diagnosis**:
```bash
# Test query in Prometheus
curl -G http://localhost:9090/api/v1/query \
  --data-urlencode 'query=module_executions_total'

# Test in Grafana Explore
# Navigate to Explore → Enter query → Run
```

**Solutions**:

1. **Verify data source connection**:
   ```
   Grafana → Configuration → Data Sources → Test
   ```

2. **Check time range**:
   ```
   # Ensure time range includes data
   # Try "Last 1 hour" or "Last 24 hours"
   ```

3. **Verify query syntax**:
   ```promql
   # Good: Valid PromQL
   rate(module_executions_total[5m])

   # Bad: Invalid syntax
   module_executions_total[5m] # Missing aggregation
   ```

4. **Check metric name**:
   ```promql
   # List all available metrics
   {job="gometa"}

   # Verify your metric exists
   {__name__=~"module_.*"}
   ```

### Issue: Dashboard Import Fails

**Symptoms**:
- JSON import errors
- "Invalid dashboard" message
- Missing panels after import

**Solutions**:

1. **Validate JSON syntax**:
   ```bash
   # Use jq to validate
   jq . dashboard.json

   # Should return formatted JSON or error
   ```

2. **Check Grafana version compatibility**:
   ```json
   {
     "dashboard": {
       "schemaVersion": 36 // Must match Grafana version
     }
   }
   ```

3. **Remove UIDs if importing to different instance**:
   ```json
   {
     "dashboard": {
       "uid": null // Remove or set to null
     }
   }
   ```

### Issue: Alerts Not Firing

**Symptoms**:
- Alert rule shows OK but should be alerting
- No notifications received
- Alert state stuck

**Diagnosis**:
```
Grafana → Alerting → Alert Rules → Check state
Prometheus → Alerts → Check rules
```

**Solutions**:

1. **Verify alert condition**:
   ```
   # Test query returns expected value
   rate(errors_total_count[5m]) > 5

   # Check "for" duration
   for: 5m # Alert fires after 5 minutes
   ```

2. **Check notification channel**:
   ```
   Grafana → Alerting → Notification channels → Test
   ```

3. **Verify alert is enabled**:
   ```
   Alert rule → State: Alerting (not Paused)
   ```

---

## Error Tracking Issues

### Issue: Errors Not Being Tracked

**Symptoms**:
- `errors_total_count` stays at 0
- Error statistics empty
- No error traces

**Diagnosis**:
```go
errorIntegration := rt.GetErrorIntegration()
if errorIntegration == nil {
    log.Println("Error integration not initialized")
}

stats := errorIntegration.GetAllErrorStats()
log.Printf("Total error types tracked: %d", len(stats))
```

**Solutions**:

1. **Verify error integration is enabled**:
   ```go
   // In runtime initialization
   tracker := observability.NewPerformanceTracker(metrics, traces)
   errorIntegration := errors.NewObservabilityIntegration(tracker)
   errors.SetGlobalIntegration(errorIntegration)
   ```

2. **Use typed errors**:
   ```go
   // Tracked automatically
   return errors.NewInvalidInput("field", "validation failed")

   // NOT tracked
   return fmt.Errorf("validation failed") // Plain error
   ```

3. **Ensure errors are returned**:
   ```go
   // GOOD: Error tracked
   if err != nil {
       return err
   }

   // BAD: Error logged but not tracked
   if err != nil {
       log.Println(err)
       return nil // Lost!
   }
   ```

### Issue: Error Correlation Missing

**Symptoms**:
- Errors not associated with trace IDs
- Cannot find which trace caused error

**Solutions**:

1. **Use context with trace**:
   ```go
   // Ensure context has trace information
   err := tracker.TrackOperation(ctx, "operation", SpanKindInternal,
       func(ctx context.Context, span *Span) error {
           // Errors here automatically correlated
           return performOperation()
       })
   ```

2. **Manually track with context**:
   ```go
   err := performOperation()
   if err != nil {
       errors.Track(ctx, err) // Uses trace from context
       return err
   }
   ```

---

## Production Issues

### Issue: Metrics Endpoint High Latency

**Symptoms**:
- `/metrics` endpoint slow (>1s)
- Prometheus scrapes timing out
- High CPU during scrapes

**Solutions**:

1. **Implement caching** (see Scrape Timeouts section)

2. **Reduce metric count**:
   ```go
   // Drop unused metrics
   exporter.DropMetric("rarely_used_metric")
   ```

3. **Use gzip compression**:
   ```go
   http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
       w.Header().Set("Content-Encoding", "gzip")
       gz := gzip.NewWriter(w)
       defer gz.Close()
       gz.Write([]byte(exporter.Export()))
   })
   ```

### Issue: Monitoring System Overwhelmed

**Symptoms**:
- Prometheus out of memory
- Grafana slow
- Queries timing out

**Solutions**:

1. **Reduce scrape frequency**:
   ```yaml
   scrape_interval: 30s # Instead of 15s
   ```

2. **Use federation**:
   ```yaml
   # Aggregate multiple Prometheus instances
   - job_name: 'federate'
     scrape_interval: 30s
     honor_labels: true
     metrics_path: '/federate'
     params:
       'match[]':
         - '{job="gometa"}'
     static_configs:
       - targets:
         - 'prometheus-1:9090'
         - 'prometheus-2:9090'
   ```

3. **Implement tiered retention**:
   ```bash
   # Short retention with full detail
   prometheus --storage.tsdb.retention.time=7d

   # Long retention with aggregated data (use recording rules)
   ```

### Issue: Observability Data Loss

**Symptoms**:
- Gaps in metrics
- Missing traces
- Incomplete dashboards

**Solutions**:

1. **Enable persistent storage**:
   ```bash
   # Prometheus with persistent volume
   prometheus --storage.tsdb.path=/var/lib/prometheus
   ```

2. **Configure replication**:
   ```yaml
   # Use multiple Prometheus instances
   # Send metrics to both
   ```

3. **Monitor monitoring system**:
   ```promql
   # Alert if Prometheus not scraping
   up{job="gometa"} == 0

   # Alert if Prometheus disk full
   prometheus_tsdb_storage_blocks_bytes / prometheus_tsdb_storage_bytes_total > 0.9
   ```

---

## Debugging Techniques

### Enable Debug Logging

```go
// Set log level to debug
logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelDebug,
}))

// Log observability operations
tracker.TrackOperation(ctx, "operation", SpanKindInternal,
    func(ctx context.Context, span *Span) error {
        logger.Debug("Operation started", "span_id", span.SpanID)
        defer logger.Debug("Operation completed", "span_id", span.SpanID)
        return operation()
    })
```

### Inspect Metrics Programmatically

```go
// Get all metrics
allMetrics := metrics.GetAllMetrics()
for _, metric := range allMetrics {
    log.Printf("%s: %v (type: %s, labels: %v)",
        metric.Name, metric.Value, metric.Type, metric.Labels)
}

// Get specific metric
value := metrics.GetCounter("module.executions.total")
log.Printf("Executions: %d", value)

// Get histogram percentiles
p50, _ := metrics.GetHistogramPercentile("latency", 0.50)
p95, _ := metrics.GetHistogramPercentile("latency", 0.95)
p99, _ := metrics.GetHistogramPercentile("latency", 0.99)
log.Printf("Latency: P50=%.2f, P95=%.2f, P99=%.2f", p50, p95, p99)
```

### Inspect Traces

```go
// Get all active spans
traces := tracker.GetTraceCollector()
activeCount := traces.GetActiveSpanCount()
log.Printf("Active spans: %d", activeCount)

// Get specific span
span, found := traces.GetSpan(spanID)
if found {
    log.Printf("Span: %s", span.Name)
    log.Printf("Duration: %v", span.Duration)
    log.Printf("Status: %s", span.Status)
    log.Printf("Attributes: %v", span.Attributes)
}

// Get all spans for a trace
spans := traces.GetTraceSpans(traceID)
for _, span := range spans {
    log.Printf("  %s: %v (parent: %s)",
        span.Name, span.Duration, span.ParentID)
}
```

### Test Observability Locally

```go
func TestObservability(t *testing.T) {
    // Create test observability stack
    metrics := observability.NewMetricsCollector()
    traces := observability.NewTraceCollector(0) // Unlimited for testing
    tracker := observability.NewPerformanceTracker(metrics, traces)

    // Run test operation
    ctx := context.Background()
    err := tracker.TrackOperation(ctx, "test.operation",
        observability.SpanKindInternal,
        func(ctx context.Context, span *observability.Span) error {
            span.SetAttribute("test", true)
            return nil
        })

    require.NoError(t, err)

    // Verify metrics
    count := metrics.GetCounter("test.operation.total")
    assert.Equal(t, int64(1), count)

    // Verify spans
    allSpans := traces.GetAllSpans()
    assert.Len(t, allSpans, 1)
    assert.Equal(t, "test.operation", allSpans[0].Name)
}
```

## Getting Help

### Documentation

- [Main Observability Guide](OBSERVABILITY.md)
- [Quick Start Guide](OBSERVABILITY_QUICK_START.md)
- [Prometheus Setup](PROMETHEUS_SETUP.md)
- [Grafana Dashboards](GRAFANA_DASHBOARDS.md)

### Code Examples

- `internal/observability/*_test.go` - Comprehensive test examples
- `examples/observability/` - Working code samples

### Support Channels

1. **GitHub Issues**: Report bugs and request features
2. **Documentation**: Check guides for common patterns
3. **Tests**: Review test files for usage examples

### Reporting Issues

When reporting issues, include:

1. **Version information**:
   ```bash
   go version
   git describe --tags
   ```

2. **Configuration**:
   ```go
   // How observability is initialized
   ```

3. **Minimal reproduction**:
   ```go
   // Smallest code that reproduces issue
   ```

4. **Logs and errors**:
   ```
   // Relevant log output
   // Stack traces
   ```

5. **Environment**:
   ```
   OS: Ubuntu 22.04
   Prometheus version: 2.45.0
   Grafana version: 9.5.0
   ```

---

## Quick Reference

### Common Commands

```bash
# Check metrics endpoint
curl http://localhost:9090/metrics

# Check dashboard
curl http://localhost:9090/dashboard?format=json

# Test Prometheus connectivity
curl http://localhost:9090/api/v1/query?query=up

# Check port usage
lsof -i :9090

# Take heap profile
curl http://localhost:6060/debug/pprof/heap > heap.prof

# Take CPU profile
curl http://localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof
```

### Common PromQL Queries

```promql
# Check if target is up
up{job="gometa"}

# List all metrics
{job="gometa"}

# Check scrape duration
scrape_duration_seconds{job="gometa"}

# Count unique metrics
count({__name__=~".+"})

# Find high-cardinality metrics
topk(10, count by (__name__)({__name__=~".+"}))
```

### Emergency Fixes

**Metrics Not Updating**: Restart application
```bash
systemctl restart gometa
```

**Prometheus Not Scraping**: Check connectivity
```bash
curl http://localhost:9090/metrics
```

**High Memory**: Flush spans
```go
traces.Flush()
```

**High CPU**: Disable tracing temporarily
```go
tracker.DisableTracing()
```

---

**Generated with [Claude Code](https://claude.com/claude-code)**

**Co-Authored-By**: Claude <noreply@anthropic.com>
