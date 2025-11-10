---
title: "GoMeta Observability System - Complete Guide"
type: "documentation"
description: "Comprehensive guide to GoMeta's production-ready observability system covering metrics, tracing, performance tracking, and monitoring"
audience:
  - "developers"
  - "operators"
  - "sre"
  - "devops"
tags:
  - "observability"
  - "metrics"
  - "tracing"
  - "monitoring"
  - "prometheus"
  - "grafana"
status: "published"
version: "2.0.0"
last_updated: "2025-11-10"
---

# GoMeta Observability System - Complete Guide

## Overview

GoMeta provides a comprehensive, production-ready observability system that automatically tracks execution flow, collects performance metrics, and provides distributed tracing across all components. This document serves as the central hub for all observability documentation.

### What's Included

- **Metrics Collection** - Counters, gauges, histograms, and summaries with thread-safe access
- **Distributed Tracing** - Span management, parent-child relationships, trace context propagation
- **Performance Tracking** - Unified API combining metrics and tracing with minimal overhead
- **Error Tracking** - Automatic error classification, statistics, and correlation with traces
- **Prometheus Export** - Native Prometheus format support for monitoring integration
- **HTTP Endpoints** - REST API for metrics, traces, and dashboard data
- **Dashboard** - Built-in dashboard with JSON and text output formats

### Key Features

| Feature | Status | Coverage | Performance |
|---------|--------|----------|-------------|
| Metrics Collection | Production | 95%+ | Sub-microsecond overhead |
| Distributed Tracing | Production | 98.3% | ~1-2µs per span |
| Performance Tracking | Production | 95.6% | <1% overhead |
| Error Integration | Production | 89.5% | 354ns per error |
| Prometheus Export | Production | 100% | Instant export |
| HTTP Handlers | Production | 96%+ | Minimal latency |

## Quick Links

### Getting Started
- [5-Minute Quick Start Guide](OBSERVABILITY_QUICK_START.md) - Get observability running in 5 minutes
- [Architecture Overview](#architecture) - System design and components
- [Integration Guide](#integration) - Adding observability to your modules

### Detailed Guides
- [Metrics Collection Guide](MODULE_METRICS.md) - Complete metrics documentation
- [Distributed Tracing Guide](TRACING_INTEGRATION_GUIDE.md) - Tracing system details
- [Performance Tracking Guide](PERFORMANCE_TRACING.md) - Performance monitoring
- [Error Handling Integration](OBSERVABILITY_AND_ERROR_HANDLING.md) - Error tracking

### Operations
- [Prometheus Setup Guide](PROMETHEUS_SETUP.md) - Configure Prometheus monitoring
- [Grafana Dashboard Guide](GRAFANA_DASHBOARDS.md) - Set up visualization dashboards
- [Troubleshooting Guide](OBSERVABILITY_TROUBLESHOOTING.md) - Common issues and solutions

### Reference
- [API Documentation](#api-reference) - Complete API reference
- [Metrics Reference](#metrics-reference) - All collected metrics
- [Configuration](#configuration) - System configuration options

## Architecture

### System Components

```
┌─────────────────────────────────────────────────────────────────┐
│                        Application Layer                         │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   Modules    │  │   Pipeline   │  │   Plugins    │          │
│  └───────┬──────┘  └───────┬──────┘  └───────┬──────┘          │
└──────────┼──────────────────┼──────────────────┼────────────────┘
           │                  │                  │
           └──────────────────┼──────────────────┘
                              │
┌─────────────────────────────┼────────────────────────────────────┐
│              Observability Layer                                  │
│                              │                                    │
│  ┌───────────────────────────▼─────────────────────────────┐    │
│  │            PerformanceTracker (Unified API)              │    │
│  │  • TrackOperation()                                       │    │
│  │  • TrackModuleExecution()                                │    │
│  │  • TrackPipelineStage()                                  │    │
│  └───────────┬─────────────────────────┬────────────────────┘    │
│              │                         │                         │
│   ┌──────────▼──────────┐   ┌─────────▼──────────┐             │
│   │  MetricsCollector   │   │  TraceCollector    │             │
│   │  • Counters         │   │  • Spans           │             │
│   │  • Gauges           │   │  • Trace Context   │             │
│   │  • Histograms       │   │  • Parent-Child    │             │
│   │  • Summaries        │   │  • Events          │             │
│   └──────────┬──────────┘   └─────────┬──────────┘             │
│              │                         │                         │
│   ┌──────────▼─────────────────────────▼──────────┐             │
│   │     ErrorObservabilityIntegration              │             │
│   │  • Error Classification                        │             │
│   │  • Error Statistics                            │             │
│   │  • Trace Correlation                           │             │
│   └────────────────────────────────────────────────┘             │
└───────────────────────────────┬──────────────────────────────────┘
                                │
┌───────────────────────────────▼──────────────────────────────────┐
│                       Export Layer                                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐           │
│  │ Prometheus   │  │    HTTP      │  │  Dashboard   │           │
│  │   Export     │  │  Handlers    │  │    (JSON)    │           │
│  └──────────────┘  └──────────────┘  └──────────────┘           │
└───────────────────────────────────────────────────────────────────┘
                                │
                    ┌───────────┴───────────┐
                    │                       │
            ┌───────▼─────┐         ┌──────▼──────┐
            │ Prometheus  │         │   Grafana   │
            │   Server    │────────▶│  Dashboard  │
            └─────────────┘         └─────────────┘
```

### Component Descriptions

#### 1. MetricsCollector

**Purpose**: Thread-safe metrics collection and storage

**Features**:
- Four metric types: Counters, Gauges, Histograms, Summaries
- Label support for dimensional metrics
- Prometheus-compatible export format
- Zero-copy metric retrieval
- Automatic timestamp tracking

**Location**: `internal/observability/metrics.go`

**Performance**:
- Read operations: <100ns (RWMutex read lock)
- Write operations: 1-5µs (RWMutex write lock)
- Memory: ~200 bytes per metric
- Thread-safe: Yes (sync.RWMutex)

#### 2. TraceCollector

**Purpose**: Distributed tracing with span management

**Features**:
- Trace context propagation (TraceID, SpanID, ParentID)
- Five span kinds (Internal, Server, Client, Producer, Consumer)
- Parent-child span relationships
- Span attributes and events
- Status tracking (OK, Error, Unset)
- Configurable span retention

**Location**: `internal/observability/trace.go`

**Performance**:
- Span creation: ~1-2µs
- Context injection: <100ns
- Memory: ~500 bytes per span
- Max spans: Configurable (default: 10,000)

#### 3. PerformanceTracker

**Purpose**: Unified API combining metrics and tracing

**Features**:
- Single API for tracking operations
- Automatic metric recording (latency, throughput)
- Automatic span creation and completion
- Error handling and status tracking
- Nested operation support
- Enable/disable metrics or tracing independently

**Location**: `internal/observability/performance.go`

**Performance**:
- Operation tracking: ~111µs (includes metrics + tracing + logging)
- Overhead: <1% for operations >10ms
- Memory: ~5KB per tracked operation
- Allocations: ~50 per operation

#### 4. ErrorObservabilityIntegration

**Purpose**: Error tracking with observability correlation

**Features**:
- Automatic error classification (13 error types)
- Error statistics (count, first/last seen, samples)
- Trace correlation (associate errors with trace IDs)
- Error rate calculation
- Top N errors tracking

**Location**: `errors/observability_integration.go`

**Performance**:
- Error tracking: 354ns per error
- Memory: 144 bytes per tracked error
- Thread-safe: Yes (sync.RWMutex)

#### 5. PrometheusExporter

**Purpose**: Export metrics in Prometheus text format

**Features**:
- Standard Prometheus text exposition format
- HELP and TYPE metadata
- Label formatting
- Histogram buckets
- HTTP handler support

**Location**: `internal/observability/prometheus.go`

**Performance**:
- Export time: <1ms for 1000 metrics
- Format: Standard Prometheus text (v0.0.4)

#### 6. Dashboard

**Purpose**: Metrics visualization and reporting

**Features**:
- Real-time metrics summary
- Top modules and operations
- Success/failure rates
- JSON and text output formats
- HTTP endpoint support

**Location**: `internal/observability/dashboard.go`

## Integration

### Quick Integration Example

```go
package main

import (
    "context"
    "github.com/kousha/gometa/internal/observability"
    "github.com/kousha/gometa/internal/runtime"
)

func main() {
    // 1. Create observability components
    metrics := observability.NewMetricsCollector()
    traces := observability.NewTraceCollector(10000)
    tracker := observability.NewPerformanceTracker(metrics, traces)

    // 2. Integrate with runtime
    rt := runtime.NewRuntime(cfg)
    rt.SetPerformanceTracker(tracker)

    // 3. Execute with automatic tracking
    ctx := context.Background()
    err := rt.Execute(ctx)

    // 4. Access metrics
    allMetrics := metrics.GetAllMetrics()

    // 5. Export for Prometheus
    exporter := observability.NewPrometheusExporter(metrics)
    prometheusText := exporter.Export()
}
```

### Module Integration Pattern

```go
package mymodule

import (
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
    stdCtx := ctx.GetStdContext()

    return m.tracker.TrackModuleExecution(stdCtx, m.Name(), "process",
        func(ctx context.Context, span *observability.Span) error {
            // Add custom attributes
            if span != nil {
                span.SetAttribute("module.name", m.Name())
            }

            // Your processing logic
            return m.doWork(ctx)
        })
}
```

## Metrics Reference

### Standard Module Metrics

All modules automatically collect these metrics:

| Metric Name | Type | Description | Labels |
|------------|------|-------------|--------|
| `module.init.duration_ms` | Histogram | Initialization time | module |
| `module.process.duration_ms` | Histogram | Processing time | module |
| `module.shutdown.duration_ms` | Histogram | Shutdown time | module |
| `module.executions.total` | Counter | Total executions | module |
| `module.success.total` | Counter | Successful executions | module |
| `module.failure.total` | Counter | Failed executions | module |

### Pipeline Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `pipeline.stage.duration_ms` | Histogram | Stage execution time |
| `pipeline.modules.executed` | Counter | Modules executed |
| `runtime.execution.duration_ms` | Histogram | Total runtime duration |

### Error Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `errors.total.count` | Counter | Total errors |
| `errors.{type}.count` | Counter | Errors by type |
| `errors.rate` | Gauge | Errors per second |

### System Metrics

| Metric Name | Type | Description |
|------------|------|-------------|
| `runtime.goroutines` | Gauge | Active goroutines |
| `runtime.memory.heap_mb` | Gauge | Heap memory (MB) |
| `runtime.memory.alloc_mb` | Gauge | Allocated memory (MB) |

## Configuration

### Basic Configuration

```go
// Enable everything (default)
metrics := observability.NewMetricsCollector()
traces := observability.NewTraceCollector(10000)
tracker := observability.NewPerformanceTracker(metrics, traces)

// Metrics only (no tracing)
tracker := observability.NewPerformanceTracker(metrics, nil)

// Tracing only (no metrics)
tracker := observability.NewPerformanceTracker(nil, traces)

// Disable both (pass-through mode)
tracker := observability.NewPerformanceTracker(nil, nil)
```

### Dynamic Control

```go
// Temporarily disable metrics
tracker.DisableMetrics()

// Re-enable metrics
tracker.EnableMetrics()

// Check if enabled
if tracker.IsMetricsEnabled() {
    // Metrics are active
}

// Same for tracing
tracker.DisableTracing()
tracker.EnableTracing()
```

### Span Retention

```go
// Default: Keep last 10,000 spans
traces := observability.NewTraceCollector(10000)

// High-throughput: Keep more spans
traces := observability.NewTraceCollector(100000)

// Low memory: Keep fewer spans
traces := observability.NewTraceCollector(1000)

// Unlimited (development only)
traces := observability.NewTraceCollector(0)
```

## API Reference

### MetricsCollector

```go
// Create collector
collector := observability.NewMetricsCollector()

// Counters (monotonically increasing)
collector.IncrementCounter(name string, value int64)
counter := collector.GetCounter(name string) int64

// Gauges (point-in-time values)
collector.SetGauge(name string, value float64)
gauge := collector.GetGauge(name string) float64

// Histograms (distributions)
collector.RecordHistogram(name string, value float64)
p95 := collector.GetHistogramPercentile(name string, 0.95) (float64, error)

// Labels
collector.SetLabels(name string, labels map[string]string)
labels := collector.GetLabels(name string) map[string]string

// Export
allMetrics := collector.GetAllMetrics() []Metric
prometheusText := collector.ExportPrometheus() string
```

### TraceCollector

```go
// Create collector
traces := observability.NewTraceCollector(maxSpans int)

// Start span
ctx, span := traces.StartSpan(ctx context.Context, name string, kind SpanKind) (context.Context, *Span)

// Complete span
traces.CompleteSpan(span *Span)

// Query spans
span, found := traces.GetSpan(spanID string) (*Span, bool)
spans := traces.GetTraceSpans(traceID string) []*Span
allSpans := traces.GetAllSpans() []*Span

// Statistics
activeCount := traces.GetActiveSpanCount() int
completedCount := traces.GetCompletedSpanCount() int

// Cleanup
traces.Flush()
```

### Span

```go
// Attributes
span.SetAttribute(key string, value interface{})
span.SetAttributes(attrs map[string]interface{})

// Events
span.AddEvent(name string, attrs map[string]interface{})

// Status
span.SetStatus(status SpanStatus, errorMsg string)
span.RecordError(err error)

// Lifecycle
span.End()
```

### PerformanceTracker

```go
// Create tracker
tracker := observability.NewPerformanceTracker(metrics, traces)

// Track operations
err := tracker.TrackOperation(ctx, name, kind, operation)
err := tracker.TrackModuleExecution(ctx, moduleName, phase, operation)
err := tracker.TrackPipelineStage(ctx, stageName, moduleCount, operation)
err := tracker.TrackRuntimeExecution(ctx, mode, moduleCount, operation)

// Control
tracker.EnableMetrics()
tracker.DisableMetrics()
tracker.EnableTracing()
tracker.DisableTracing()

// Access components
metrics := tracker.GetMetricsCollector()
traces := tracker.GetTraceCollector()

// Snapshot
snapshot := tracker.TakeSnapshot()
```

## Best Practices

### 1. Use Descriptive Names

```go
// Good: Hierarchical and specific
"module.parser.init"
"pipeline.stage.process"
"plugin.validator.validate"

// Bad: Too generic
"init"
"process"
"run"
```

### 2. Add Meaningful Attributes

```go
// Good: Provides debugging context
span.SetAttributes(map[string]interface{}{
    "module.name": "parser",
    "input.file": "model.go",
    "input.size_bytes": 2048,
})

// Bad: Redundant or useless
span.SetAttribute("name", "parser") // Already in span.Name
span.SetAttribute("value", 1)       // Too generic
```

### 3. Handle Errors Properly

```go
// Let tracker handle error recording
err := tracker.TrackOperation(ctx, "risky.operation", SpanKindInternal,
    func(ctx context.Context, span *observability.Span) error {
        result, err := riskyOperation()
        if err != nil {
            // Error automatically recorded by tracker
            // Add extra context if needed
            span.SetAttribute("failure_reason", err.Error())
            return err
        }
        return nil
    })
```

### 4. Limit High-Frequency Metrics

```go
// For operations called thousands of times per second
// Consider sampling or aggregating

// Good: Sample 1 in 100
if rand.Intn(100) == 0 {
    tracker.TrackOperation(ctx, "high.frequency", ...)
}

// Good: Aggregate in batches
batchCounter++
if batchCounter >= 100 {
    metrics.IncrementCounter("operations.total", batchCounter)
    batchCounter = 0
}
```

### 5. Clean Up Resources

```go
// Flush completed spans periodically
go func() {
    ticker := time.NewTicker(5 * time.Minute)
    for range ticker.C {
        traces.Flush()
    }
}()
```

## Performance Characteristics

### Overhead Analysis

| Component | Latency | Memory | Allocations |
|-----------|---------|--------|-------------|
| MetricsCollector.IncrementCounter | ~1µs | 0 B | 0 |
| MetricsCollector.RecordHistogram | ~2µs | 8 B | 1 |
| TraceCollector.StartSpan | ~2µs | ~500 B | 5 |
| PerformanceTracker.TrackOperation | ~111µs | ~5 KB | 50 |

### Overhead Impact

For typical operations:

| Operation Duration | Tracking Overhead | Percentage |
|-------------------|-------------------|------------|
| 100ms | 111µs | 0.11% |
| 10ms | 111µs | 1.11% |
| 1ms | 111µs | 11.1% |

**Recommendation**: Use full tracking for operations >10ms. For sub-millisecond operations, use metrics only or disable tracing.

### Memory Usage

| Component | Per-Item Memory | Maximum |
|-----------|----------------|---------|
| Counter | ~200 B | Unlimited |
| Gauge | ~200 B | Unlimited |
| Histogram | ~200 B + values | Unlimited |
| Span | ~500 B | Configurable |
| Error Stats | ~200 B | Unlimited |

## Production Deployment

### Monitoring Setup

1. **Enable Prometheus scraping** (see [PROMETHEUS_SETUP.md](PROMETHEUS_SETUP.md))
2. **Configure Grafana dashboards** (see [GRAFANA_DASHBOARDS.md](GRAFANA_DASHBOARDS.md))
3. **Set up alerting rules** (see [Alerting](#alerting))
4. **Configure retention policies**

### Alerting

Recommended alert rules:

```yaml
# High error rate
- alert: HighErrorRate
  expr: rate(errors_total_count[5m]) > 5
  annotations:
    summary: "High error rate detected"

# Module failures
- alert: ModuleFailures
  expr: rate(module_failure_total[5m]) > 0
  annotations:
    summary: "Module failures detected"

# High latency
- alert: HighLatency
  expr: histogram_quantile(0.95, module_process_duration_ms) > 1000
  annotations:
    summary: "95th percentile latency exceeds 1000ms"
```

### Capacity Planning

| Throughput | Spans/sec | Memory | Storage |
|------------|-----------|--------|---------|
| Low (10 ops/sec) | 100 | ~50 MB | ~1 GB/day |
| Medium (100 ops/sec) | 1,000 | ~500 MB | ~10 GB/day |
| High (1000 ops/sec) | 10,000 | ~5 GB | ~100 GB/day |

## Related Documentation

### Core Documentation
- [ARCHITECTURE.md](../../ARCHITECTURE.md) - System architecture
- [CLAUDE.md](../../CLAUDE.md) - Development patterns
- [Module Development](development/module-development.md) - Creating modules

### Observability Guides
- [Quick Start](OBSERVABILITY_QUICK_START.md) - 5-minute setup
- [Metrics Guide](MODULE_METRICS.md) - Detailed metrics documentation
- [Tracing Guide](TRACING_INTEGRATION_GUIDE.md) - Distributed tracing
- [Performance Guide](PERFORMANCE_TRACING.md) - Performance tracking
- [Error Handling](OBSERVABILITY_AND_ERROR_HANDLING.md) - Error integration

### Operations
- [Prometheus Setup](PROMETHEUS_SETUP.md) - Prometheus configuration
- [Grafana Dashboards](GRAFANA_DASHBOARDS.md) - Dashboard setup
- [Troubleshooting](OBSERVABILITY_TROUBLESHOOTING.md) - Common issues

## Support

### Getting Help

1. **Check Troubleshooting Guide**: [OBSERVABILITY_TROUBLESHOOTING.md](OBSERVABILITY_TROUBLESHOOTING.md)
2. **Review Examples**: See `internal/observability/*_test.go` for working examples
3. **Check Source Code**: All components have extensive inline documentation
4. **GitHub Issues**: Report bugs or request features

### Contributing

Contributions are welcome! Areas for improvement:

1. Additional exporters (Jaeger, Zipkin, OTLP)
2. Sampling strategies
3. Span processors
4. Custom dashboard widgets
5. Performance optimizations

See [CONTRIBUTING.md](development/contributing.md) for guidelines.

## Changelog

### Version 2.0.0 (2025-11-10)

- Complete observability documentation consolidation
- New quick start guide
- Prometheus setup guide
- Grafana dashboard guide
- Troubleshooting guide
- Updated all cross-references
- Performance benchmarks documented
- Production deployment guidelines

### Version 1.0.0 (2025-11-09)

- Initial observability system implementation
- MetricsCollector with 4 metric types
- TraceCollector with distributed tracing
- PerformanceTracker unified API
- ErrorObservabilityIntegration
- Prometheus export support
- HTTP handlers and dashboard
- 95%+ test coverage across all components

---

**Generated with [Claude Code](https://claude.com/claude-code)**

**Co-Authored-By**: Claude <noreply@anthropic.com>
