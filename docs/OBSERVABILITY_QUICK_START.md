---
title: "GoMeta Observability - 5-Minute Quick Start"
type: "quickstart"
description: "Get GoMeta observability running with metrics, tracing, and dashboards in just 5 minutes"
audience:
  - "developers"
  - "operators"
tags:
  - "quickstart"
  - "observability"
  - "getting-started"
status: "published"
version: "1.0.0"
last_updated: "2025-11-10"
---

# GoMeta Observability - 5-Minute Quick Start

Get complete observability running in 5 minutes with metrics collection, distributed tracing, and visual dashboards.

## What You'll Get

✅ Metrics collection (counters, gauges, histograms)
✅ Distributed tracing with span management
✅ Performance tracking with <1% overhead
✅ Prometheus metrics export
✅ HTTP dashboard endpoint
✅ Ready for production monitoring

## Prerequisites

- Go 1.21 or later
- GoMeta installed
- 5 minutes of your time

## Step 1: Add Observability to Your Code (2 minutes)

### Basic Integration

Add this to your `main.go`:

```go
package main

import (
    "context"
    "log"
    "net/http"

    "github.com/kousha/gometa/internal/observability"
    "github.com/kousha/gometa/internal/runtime"
)

func main() {
    // 1. Create observability components
    metrics := observability.NewMetricsCollector()
    traces := observability.NewTraceCollector(10000)
    tracker := observability.NewPerformanceTracker(metrics, traces)

    // 2. Expose HTTP endpoints
    handlers := observability.NewHTTPHandlers(tracker)
    http.Handle("/metrics", handlers.MetricsHandler())
    http.Handle("/dashboard", handlers.DashboardHandler())

    // 3. Start metrics server
    go func() {
        log.Println("Metrics available at http://localhost:9090/metrics")
        log.Println("Dashboard available at http://localhost:9090/dashboard")
        if err := http.ListenAndServe(":9090", nil); err != nil {
            log.Fatal(err)
        }
    }()

    // 4. Initialize runtime with tracker
    cfg := loadConfig() // Your config loading
    rt := runtime.NewRuntime(cfg)
    rt.SetPerformanceTracker(tracker)

    // 5. Run your application (observability automatic)
    ctx := context.Background()
    if err := rt.Execute(ctx); err != nil {
        log.Fatal(err)
    }
}
```

That's it! Observability is now enabled.

## Step 2: Verify It's Working (1 minute)

### Check Metrics Endpoint

```bash
# View Prometheus metrics
curl http://localhost:9090/metrics

# Expected output:
# module_executions_total{module="parser"} 42
# module_success_total{module="parser"} 42
# module_process_duration_ms_bucket{module="parser",le="50"} 40
# ...
```

### Check Dashboard

```bash
# View JSON dashboard
curl http://localhost:9090/dashboard?format=json

# View text dashboard
curl http://localhost:9090/dashboard

# Expected output:
# ========================================
# GoMeta Observability Dashboard
# ========================================
#
# Summary
# -------
# Uptime: 1m30s
# Total Metrics: 45
# Active Spans: 3
# Completed Spans: 127
# ...
```

### Verify in Browser

1. Open http://localhost:9090/metrics
2. You should see Prometheus-format metrics
3. Open http://localhost:9090/dashboard?format=json
4. You should see JSON dashboard data

## Step 3: Add Module Tracking (1 minute)

Instrument your modules for detailed metrics:

```go
package mymodule

import (
    "context"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/observability"
)

type MyModule struct {
    *core.BaseModule
    tracker *observability.PerformanceTracker
}

func (m *MyModule) Init(ctx *core.Context) error {
    // Get tracker from context
    if trackerRaw, ok := ctx.Get("performance.tracker"); ok {
        m.tracker = trackerRaw.(*observability.PerformanceTracker)
    }
    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    // Wrap processing with automatic tracking
    stdCtx := ctx.GetStdContext()

    return m.tracker.TrackModuleExecution(stdCtx, m.Name(), "process",
        func(ctx context.Context, span *observability.Span) error {
            // Your processing logic
            result := m.doWork()

            // Add custom metrics (optional)
            if span != nil {
                span.SetAttribute("items_processed", len(result))
            }

            return nil
        })
}
```

## Step 4: Connect Prometheus (1 minute)

Create `prometheus.yml`:

```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'gometa'
    static_configs:
      - targets: ['localhost:9090']
```

Start Prometheus:

```bash
# Download Prometheus (if not installed)
# https://prometheus.io/download/

# Start Prometheus
prometheus --config.file=prometheus.yml

# Access Prometheus UI
open http://localhost:9090
```

Query your metrics:

```promql
# Module execution rate
rate(module_executions_total[5m])

# Module success rate
sum(rate(module_success_total[5m])) / sum(rate(module_executions_total[5m])) * 100

# P95 latency
histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m]))
```

## What Metrics Are Collected?

### Automatic Metrics (No Code Changes)

When you run your application, these metrics are automatically collected:

| Metric | Type | Description |
|--------|------|-------------|
| `module_executions_total` | Counter | Total module executions |
| `module_success_total` | Counter | Successful executions |
| `module_failure_total` | Counter | Failed executions |
| `module_process_duration_ms` | Histogram | Processing latency |
| `errors_total_count` | Counter | Total errors |
| `runtime_goroutines` | Gauge | Active goroutines |
| `runtime_memory_heap_mb` | Gauge | Heap memory usage |

### Viewing Metrics

**Command Line**:
```bash
curl http://localhost:9090/metrics | grep module_executions_total
```

**Prometheus UI**:
```promql
{job="gometa"}
```

**Dashboard**:
```bash
curl http://localhost:9090/dashboard?format=json
```

## Quick Examples

### Example 1: Track Custom Operation

```go
tracker := getPerformanceTracker()

err := tracker.TrackOperation(ctx, "custom.operation",
    observability.SpanKindInternal,
    func(ctx context.Context, span *observability.Span) error {
        // Your operation
        result, err := doSomething()

        // Add attributes
        if span != nil {
            span.SetAttribute("result_size", len(result))
        }

        return err
    })
```

### Example 2: Query Metrics

```go
metrics := tracker.GetMetricsCollector()

// Get counter value
executionCount := metrics.GetCounter("module.executions.total")
fmt.Printf("Executions: %d\n", executionCount)

// Get histogram percentile
p95, err := metrics.GetHistogramPercentile("module.process.duration_ms", 0.95)
if err == nil {
    fmt.Printf("P95 Latency: %.2fms\n", p95)
}

// Get all metrics
allMetrics := metrics.GetAllMetrics()
for _, metric := range allMetrics {
    fmt.Printf("%s: %v\n", metric.Name, metric.Value)
}
```

### Example 3: Access Traces

```go
traces := tracker.GetTraceCollector()

// Get span
span, found := traces.GetSpan(spanID)
if found {
    fmt.Printf("Duration: %v\n", span.Duration)
    fmt.Printf("Status: %s\n", span.Status)
}

// Get all spans for a trace
spans := traces.GetTraceSpans(traceID)
for _, span := range spans {
    fmt.Printf("%s: %v\n", span.Name, span.Duration)
}
```

## Common Patterns

### Pattern 1: Module with Metrics

```go
type MyModule struct {
    *core.BaseModule
    tracker *observability.PerformanceTracker
}

func (m *MyModule) Init(ctx *core.Context) error {
    if trackerRaw, ok := ctx.Get("performance.tracker"); ok {
        m.tracker = trackerRaw.(*observability.PerformanceTracker)
    }
    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    return m.tracker.TrackModuleExecution(
        ctx.GetStdContext(),
        m.Name(),
        "process",
        m.doProcess,
    )
}

func (m *MyModule) doProcess(ctx context.Context, span *observability.Span) error {
    // Your logic here
    return nil
}
```

### Pattern 2: HTTP Server with Metrics

```go
func main() {
    tracker := setupObservability()

    http.HandleFunc("/api/process", func(w http.ResponseWriter, r *http.Request) {
        err := tracker.TrackOperation(r.Context(), "api.process",
            observability.SpanKindServer,
            func(ctx context.Context, span *observability.Span) error {
                return handleProcess(w, r)
            })
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
        }
    })
}
```

### Pattern 3: Background Job with Metrics

```go
func runBackgroundJob(tracker *observability.PerformanceTracker) {
    ticker := time.NewTicker(1 * time.Minute)
    defer ticker.Stop()

    for range ticker.C {
        ctx := context.Background()
        err := tracker.TrackOperation(ctx, "job.cleanup",
            observability.SpanKindInternal,
            func(ctx context.Context, span *observability.Span) error {
                return performCleanup()
            })
        if err != nil {
            log.Printf("Cleanup failed: %v", err)
        }
    }
}
```

## Troubleshooting

### Metrics Not Appearing

**Problem**: `/metrics` endpoint returns empty or no data

**Solution**:
1. Ensure observability is initialized:
   ```go
   tracker := observability.NewPerformanceTracker(metrics, traces)
   ```
2. Verify HTTP server is running:
   ```bash
   curl http://localhost:9090/metrics
   ```
3. Run your application to generate metrics

### Module Metrics Missing

**Problem**: Module-specific metrics not showing

**Solution**:
1. Ensure tracker is passed to modules:
   ```go
   ctx.Set("performance.tracker", tracker)
   ```
2. Verify module retrieves tracker in `Init()`:
   ```go
   trackerRaw, ok := ctx.Get("performance.tracker")
   ```
3. Use `TrackModuleExecution()` in `Process()`

### Prometheus Not Scraping

**Problem**: Prometheus shows target as DOWN

**Solution**:
1. Check metrics endpoint is accessible:
   ```bash
   curl http://localhost:9090/metrics
   ```
2. Verify `prometheus.yml` has correct target
3. Check Prometheus logs for errors
4. Ensure no firewall blocking port 9090

## Next Steps

### 1. Set Up Grafana Dashboards

See [GRAFANA_DASHBOARDS.md](GRAFANA_DASHBOARDS.md) for:
- Pre-built dashboard templates
- Custom panel configuration
- Alerting setup

### 2. Configure Alerting

See [PROMETHEUS_SETUP.md](PROMETHEUS_SETUP.md) for:
- Alert rule examples
- Notification channels
- SLO monitoring

### 3. Explore Advanced Features

See [OBSERVABILITY.md](OBSERVABILITY.md) for:
- Complete API reference
- Advanced configuration
- Performance optimization
- Production deployment guide

## Production Checklist

Before deploying to production:

- [ ] Observability initialized in `main()`
- [ ] Metrics endpoint exposed (`:9090/metrics`)
- [ ] All modules using `TrackModuleExecution()`
- [ ] Prometheus configured and scraping
- [ ] Grafana dashboards imported
- [ ] Alerts configured
- [ ] Health check endpoint added
- [ ] TLS configured for metrics endpoint (recommended)
- [ ] Metrics retention policy set
- [ ] Monitoring team notified

## Quick Reference

### Essential Code Snippets

**Initialize Observability**:
```go
metrics := observability.NewMetricsCollector()
traces := observability.NewTraceCollector(10000)
tracker := observability.NewPerformanceTracker(metrics, traces)
```

**Expose HTTP Endpoints**:
```go
handlers := observability.NewHTTPHandlers(tracker)
http.Handle("/metrics", handlers.MetricsHandler())
```

**Track Module Execution**:
```go
tracker.TrackModuleExecution(ctx, moduleName, "process", operation)
```

**Query Metrics**:
```go
value := metrics.GetCounter("metric.name")
p95, _ := metrics.GetHistogramPercentile("latency", 0.95)
```

### Essential PromQL Queries

```promql
# Throughput
rate(module_executions_total[5m])

# Success rate
sum(rate(module_success_total[5m])) / sum(rate(module_executions_total[5m])) * 100

# P95 latency
histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m]))

# Error rate
rate(errors_total_count[5m])
```

### Essential Endpoints

- **Metrics**: http://localhost:9090/metrics
- **Dashboard (JSON)**: http://localhost:9090/dashboard?format=json
- **Dashboard (Text)**: http://localhost:9090/dashboard
- **Health**: http://localhost:9090/health

## Support

- **Full Documentation**: [OBSERVABILITY.md](OBSERVABILITY.md)
- **Prometheus Setup**: [PROMETHEUS_SETUP.md](PROMETHEUS_SETUP.md)
- **Grafana Dashboards**: [GRAFANA_DASHBOARDS.md](GRAFANA_DASHBOARDS.md)
- **Troubleshooting**: [OBSERVABILITY_TROUBLESHOOTING.md](OBSERVABILITY_TROUBLESHOOTING.md)
- **Examples**: `internal/observability/*_test.go`

## Success!

You now have complete observability running with:
- ✅ Metrics collection
- ✅ Distributed tracing
- ✅ Performance tracking
- ✅ Prometheus export
- ✅ HTTP dashboard

Total setup time: **5 minutes**

---

**Generated with [Claude Code](https://claude.com/claude-code)**

**Co-Authored-By**: Claude <noreply@anthropic.com>
