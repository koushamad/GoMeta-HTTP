---
title: "Prometheus Integration Setup Guide"
type: "setup-guide"
description: "Complete guide for integrating GoMeta with Prometheus monitoring, including configuration, scraping, and query examples"
audience:
  - "operators"
  - "sre"
  - "devops"
tags:
  - "prometheus"
  - "monitoring"
  - "observability"
  - "metrics"
status: "published"
version: "1.0.0"
last_updated: "2025-11-10"
---

# Prometheus Integration Setup Guide

## Overview

This guide walks you through integrating GoMeta's observability system with Prometheus for production monitoring. You'll learn how to:

1. Export metrics in Prometheus format
2. Configure Prometheus to scrape GoMeta
3. Write PromQL queries for common use cases
4. Set up alerting rules
5. Optimize for production deployments

## Prerequisites

- GoMeta with observability enabled
- Prometheus 2.x or later
- Basic understanding of Prometheus concepts (metrics, scraping, PromQL)

## Quick Start (5 Minutes)

### Step 1: Enable HTTP Metrics Endpoint

Add this to your GoMeta application:

```go
package main

import (
    "net/http"
    "github.com/kousha/gometa/internal/observability"
    "github.com/kousha/gometa/internal/runtime"
)

func main() {
    // Initialize observability
    metrics := observability.NewMetricsCollector()
    traces := observability.NewTraceCollector(10000)
    tracker := observability.NewPerformanceTracker(metrics, traces)

    // Create HTTP handlers
    handlers := observability.NewHTTPHandlers(tracker)

    // Expose metrics endpoint
    http.Handle("/metrics", handlers.MetricsHandler())

    // Start HTTP server (in goroutine)
    go func() {
        if err := http.ListenAndServe(":9090", nil); err != nil {
            log.Fatal(err)
        }
    }()

    // Initialize runtime with tracker
    rt := runtime.NewRuntime(cfg)
    rt.SetPerformanceTracker(tracker)

    // Run your application
    ctx := context.Background()
    if err := rt.Execute(ctx); err != nil {
        log.Fatal(err)
    }
}
```

### Step 2: Configure Prometheus

Create or update `prometheus.yml`:

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'gometa'
    static_configs:
      - targets: ['localhost:9090']
    scrape_interval: 10s
    scrape_timeout: 5s
```

### Step 3: Start Prometheus

```bash
# Start Prometheus
prometheus --config.file=prometheus.yml

# Access Prometheus UI
open http://localhost:9090
```

### Step 4: Verify Metrics

Visit `http://localhost:9090/graph` and query:

```promql
# Check if metrics are being scraped
up{job="gometa"}

# View all GoMeta metrics
{job="gometa"}
```

## Detailed Setup

### 1. Metrics Endpoint Configuration

#### Basic Configuration

```go
// Simple metrics endpoint
http.Handle("/metrics", handlers.MetricsHandler())
```

#### Production Configuration

```go
package main

import (
    "net/http"
    "time"
    "github.com/kousha/gometa/internal/observability"
)

func setupMetricsEndpoint(tracker *observability.PerformanceTracker) {
    handlers := observability.NewHTTPHandlers(tracker)

    // Create dedicated metrics server
    metricsServer := &http.Server{
        Addr:         ":9090",
        Handler:      nil,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Metrics endpoint
    http.Handle("/metrics", handlers.MetricsHandler())

    // Health check endpoint
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    // Dashboard endpoint
    http.Handle("/dashboard", handlers.DashboardHandler())

    // Start server
    go func() {
        if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Metrics server failed: %v", err)
        }
    }()

    log.Println("Metrics endpoint available at http://localhost:9090/metrics")
}
```

#### TLS Configuration

```go
func setupSecureMetricsEndpoint(tracker *observability.PerformanceTracker) {
    handlers := observability.NewHTTPHandlers(tracker)

    metricsServer := &http.Server{
        Addr:         ":9443",
        Handler:      nil,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        TLSConfig: &tls.Config{
            MinVersion: tls.VersionTLS12,
        },
    }

    http.Handle("/metrics", handlers.MetricsHandler())

    go func() {
        if err := metricsServer.ListenAndServeTLS("cert.pem", "key.pem"); err != nil {
            log.Fatal(err)
        }
    }()
}
```

### 2. Prometheus Configuration

#### Basic Scrape Configuration

```yaml
scrape_configs:
  - job_name: 'gometa'
    static_configs:
      - targets: ['localhost:9090']
    scrape_interval: 15s
    scrape_timeout: 10s
    metrics_path: '/metrics'
    scheme: 'http'
```

#### Multi-Instance Configuration

```yaml
scrape_configs:
  - job_name: 'gometa-prod'
    static_configs:
      - targets:
        - 'gometa-1.example.com:9090'
        - 'gometa-2.example.com:9090'
        - 'gometa-3.example.com:9090'
        labels:
          environment: 'production'
          region: 'us-west-2'
```

#### Service Discovery (Kubernetes)

```yaml
scrape_configs:
  - job_name: 'gometa-k8s'
    kubernetes_sd_configs:
      - role: pod
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_label_app]
        action: keep
        regex: gometa
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_port]
        action: replace
        target_label: __address__
        regex: ([^:]+)(?::\d+)?;(\d+)
        replacement: $1:$2
```

#### TLS Configuration

```yaml
scrape_configs:
  - job_name: 'gometa-secure'
    static_configs:
      - targets: ['localhost:9443']
    scheme: 'https'
    tls_config:
      ca_file: '/etc/prometheus/ca.pem'
      cert_file: '/etc/prometheus/client.pem'
      key_file: '/etc/prometheus/client-key.pem'
      insecure_skip_verify: false
```

#### Authentication

```yaml
scrape_configs:
  - job_name: 'gometa-auth'
    static_configs:
      - targets: ['localhost:9090']
    basic_auth:
      username: 'prometheus'
      password: 'secure_password'
    # Or use bearer token
    # bearer_token: 'your_bearer_token'
    # Or use token file
    # bearer_token_file: '/path/to/token'
```

### 3. Metric Export Formats

#### Standard Prometheus Format

GoMeta exports metrics in standard Prometheus text format:

```
# HELP module_process_duration_ms Module processing duration in milliseconds
# TYPE module_process_duration_ms histogram
module_process_duration_ms_bucket{module="parser",le="10"} 5
module_process_duration_ms_bucket{module="parser",le="50"} 42
module_process_duration_ms_bucket{module="parser",le="100"} 98
module_process_duration_ms_bucket{module="parser",le="+Inf"} 100
module_process_duration_ms_sum{module="parser"} 3250.5
module_process_duration_ms_count{module="parser"} 100

# HELP module_executions_total Total module executions
# TYPE module_executions_total counter
module_executions_total{module="parser"} 100
module_executions_total{module="generator"} 98

# HELP runtime_goroutines Current number of goroutines
# TYPE runtime_goroutines gauge
runtime_goroutines 42
```

#### Custom Help Text

```go
exporter := observability.NewPrometheusExporter(metrics)
exporter.SetHelp("module_process_duration_ms", "Module processing duration in milliseconds")
exporter.SetHelp("module_executions_total", "Total number of module executions")
exporter.SetHelp("runtime_goroutines", "Current number of active goroutines")
```

## PromQL Query Examples

### Basic Queries

#### Current Values

```promql
# Current number of goroutines
runtime_goroutines

# Latest module execution count
module_executions_total{module="parser"}

# All metrics for specific module
{module="parser"}
```

#### Rate Calculations

```promql
# Module execution rate (ops/sec)
rate(module_executions_total[5m])

# Error rate (errors/sec)
rate(errors_total_count[5m])

# Success rate percentage
rate(module_success_total[5m]) / rate(module_executions_total[5m]) * 100
```

#### Latency Percentiles

```promql
# 95th percentile latency
histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m]))

# 99th percentile latency
histogram_quantile(0.99, rate(module_process_duration_ms_bucket[5m]))

# Median latency (50th percentile)
histogram_quantile(0.50, rate(module_process_duration_ms_bucket[5m]))
```

### Advanced Queries

#### Top N Modules by Execution Count

```promql
# Top 5 most executed modules
topk(5, module_executions_total)

# Top 5 slowest modules (by p95 latency)
topk(5, histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m])))
```

#### Error Rate Analysis

```promql
# Error rate by module
rate(module_failure_total[5m]) by (module)

# Modules with error rate > 1%
(rate(module_failure_total[5m]) / rate(module_executions_total[5m])) > 0.01

# Total error rate across all modules
sum(rate(module_failure_total[5m]))
```

#### Resource Utilization

```promql
# Memory growth rate (MB/sec)
rate(runtime_memory_heap_mb[5m])

# Goroutine growth
rate(runtime_goroutines[5m])

# CPU utilization (if using process_cpu_seconds_total)
rate(process_cpu_seconds_total[5m]) * 100
```

#### Throughput Analysis

```promql
# Total throughput (all modules)
sum(rate(module_executions_total[5m]))

# Per-module throughput
sum(rate(module_executions_total[5m])) by (module)

# Throughput comparison (current vs 1 hour ago)
sum(rate(module_executions_total[5m])) / sum(rate(module_executions_total[5m] offset 1h))
```

#### SLO Monitoring

```promql
# Percentage of requests under 100ms (latency SLO)
sum(rate(module_process_duration_ms_bucket{le="100"}[5m])) /
sum(rate(module_process_duration_ms_count[5m])) * 100

# Success rate SLO (target: 99.9%)
sum(rate(module_success_total[5m])) /
sum(rate(module_executions_total[5m])) * 100 > 99.9
```

## Alerting Rules

### Basic Alert Rules

Create `alerts.yml`:

```yaml
groups:
  - name: gometa_alerts
    interval: 30s
    rules:
      # High error rate
      - alert: HighErrorRate
        expr: rate(errors_total_count[5m]) > 5
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"
          description: "Error rate is {{ $value }} errors/sec"

      # Module failures
      - alert: ModuleFailures
        expr: rate(module_failure_total[5m]) > 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Module {{ $labels.module }} failures detected"
          description: "Failure rate: {{ $value }} failures/sec"

      # High latency
      - alert: HighLatency
        expr: histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m])) > 1000
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High latency detected for {{ $labels.module }}"
          description: "P95 latency is {{ $value }}ms"

      # Service down
      - alert: GoMetaDown
        expr: up{job="gometa"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "GoMeta instance down"
          description: "Instance {{ $labels.instance }} is down"
```

### Advanced Alert Rules

```yaml
groups:
  - name: gometa_advanced_alerts
    interval: 30s
    rules:
      # SLO breach (success rate < 99.9%)
      - alert: SLOBreach
        expr: |
          (
            sum(rate(module_success_total[5m])) /
            sum(rate(module_executions_total[5m]))
          ) < 0.999
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "SLO breach: Success rate below 99.9%"
          description: "Current success rate: {{ $value | humanizePercentage }}"

      # Memory leak detection
      - alert: MemoryLeak
        expr: |
          (
            rate(runtime_memory_heap_mb[1h]) > 10
          ) and (
            runtime_memory_heap_mb > 1000
          )
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Possible memory leak detected"
          description: "Memory growing at {{ $value }}MB/hour"

      # Goroutine leak
      - alert: GoroutineLeak
        expr: rate(runtime_goroutines[10m]) > 10
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Goroutine leak detected"
          description: "Goroutines growing at {{ $value }}/min"

      # Sudden traffic spike
      - alert: TrafficSpike
        expr: |
          (
            sum(rate(module_executions_total[5m])) /
            sum(rate(module_executions_total[5m] offset 1h))
          ) > 2
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Traffic spike detected"
          description: "Traffic is {{ $value }}x normal"

      # Error rate spike
      - alert: ErrorSpike
        expr: |
          (
            rate(errors_total_count[5m]) /
            rate(errors_total_count[5m] offset 1h)
          ) > 3
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "Error rate spike detected"
          description: "Error rate is {{ $value }}x normal"
```

### Configure Alertmanager

Update `prometheus.yml`:

```yaml
alerting:
  alertmanagers:
    - static_configs:
        - targets: ['localhost:9093']

rule_files:
  - 'alerts.yml'
```

Create `alertmanager.yml`:

```yaml
global:
  resolve_timeout: 5m

route:
  group_by: ['alertname', 'cluster']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 12h
  receiver: 'team-notifications'

receivers:
  - name: 'team-notifications'
    email_configs:
      - to: 'team@example.com'
        from: 'alertmanager@example.com'
        smarthost: 'smtp.example.com:587'
        auth_username: 'alertmanager@example.com'
        auth_password: 'password'
    slack_configs:
      - api_url: 'https://hooks.slack.com/services/XXX/YYY/ZZZ'
        channel: '#alerts'
        title: 'GoMeta Alert'
        text: '{{ range .Alerts }}{{ .Annotations.summary }}{{ end }}'
```

## Recording Rules

Optimize frequently-used queries with recording rules:

```yaml
groups:
  - name: gometa_recording_rules
    interval: 30s
    rules:
      # Pre-aggregate module throughput
      - record: job:module_executions:rate5m
        expr: sum(rate(module_executions_total[5m])) by (job, module)

      # Pre-calculate p95 latency
      - record: job:module_latency:p95
        expr: histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m]))

      # Pre-calculate success rate
      - record: job:module_success_rate:ratio
        expr: |
          sum(rate(module_success_total[5m])) by (job, module) /
          sum(rate(module_executions_total[5m])) by (job, module)

      # Pre-calculate error rate
      - record: job:errors:rate5m
        expr: sum(rate(errors_total_count[5m])) by (job)
```

## Performance Optimization

### 1. Scrape Interval Tuning

```yaml
# High-frequency monitoring (more load)
scrape_interval: 5s

# Standard monitoring (recommended)
scrape_interval: 15s

# Low-frequency monitoring (less load)
scrape_interval: 30s
```

### 2. Metric Retention

Configure Prometheus retention:

```bash
# 15 days retention (default)
prometheus --storage.tsdb.retention.time=15d

# 30 days retention
prometheus --storage.tsdb.retention.time=30d

# Size-based retention (100GB)
prometheus --storage.tsdb.retention.size=100GB
```

### 3. Metric Filtering

Drop unused metrics:

```yaml
scrape_configs:
  - job_name: 'gometa'
    static_configs:
      - targets: ['localhost:9090']
    metric_relabel_configs:
      # Drop metrics matching pattern
      - source_labels: [__name__]
        regex: 'go_.*'  # Drop Go runtime metrics
        action: drop
      # Keep only specific modules
      - source_labels: [module]
        regex: 'parser|generator'
        action: keep
```

### 4. Query Optimization

```promql
# BAD: Expensive aggregation
sum(rate(module_process_duration_ms_bucket[5m])) by (module, le)

# GOOD: Use recording rule
job:module_latency:p95{module="parser"}

# BAD: Large time range
rate(module_executions_total[24h])

# GOOD: Smaller range
rate(module_executions_total[5m])
```

## Troubleshooting

### Metrics Not Appearing

**Problem**: Prometheus shows no metrics from GoMeta

**Solutions**:

1. Check metrics endpoint is accessible:
   ```bash
   curl http://localhost:9090/metrics
   ```

2. Verify Prometheus configuration:
   ```bash
   promtool check config prometheus.yml
   ```

3. Check Prometheus targets:
   ```
   Visit: http://localhost:9090/targets
   Look for: UP status for gometa job
   ```

4. Check GoMeta logs for HTTP server errors

### High Cardinality

**Problem**: Too many unique metric label combinations

**Solutions**:

1. Limit label values:
   ```go
   // BAD: User ID as label (unbounded cardinality)
   metrics.IncrementCounter("requests", map[string]string{
       "user_id": userID,
   })

   // GOOD: Request type as label (bounded cardinality)
   metrics.IncrementCounter("requests", map[string]string{
       "type": requestType,  // Limited values
   })
   ```

2. Use relabel configs to drop high-cardinality labels:
   ```yaml
   metric_relabel_configs:
     - regex: 'user_id|session_id'
       action: labeldrop
   ```

### Scrape Timeouts

**Problem**: `context deadline exceeded` errors

**Solutions**:

1. Increase scrape timeout:
   ```yaml
   scrape_configs:
     - job_name: 'gometa'
       scrape_timeout: 30s  # Increase from 10s
   ```

2. Reduce metric cardinality (see above)

3. Optimize metric export code

### Memory Usage

**Problem**: Prometheus consuming too much memory

**Solutions**:

1. Reduce retention period:
   ```bash
   prometheus --storage.tsdb.retention.time=7d
   ```

2. Limit metric cardinality

3. Use recording rules to pre-aggregate

4. Increase scrape interval

## Production Checklist

- [ ] Metrics endpoint exposed on dedicated port
- [ ] TLS enabled for metrics endpoint
- [ ] Authentication configured
- [ ] Prometheus scraping successfully
- [ ] Alert rules configured
- [ ] Alertmanager configured
- [ ] Grafana dashboards set up (see [GRAFANA_DASHBOARDS.md](GRAFANA_DASHBOARDS.md))
- [ ] Recording rules for expensive queries
- [ ] Retention period configured
- [ ] Backup strategy for Prometheus data
- [ ] Monitoring Prometheus itself (meta-monitoring)

## Examples

### Complete Production Setup

```go
package main

import (
    "context"
    "crypto/tls"
    "log"
    "net/http"
    "time"

    "github.com/kousha/gometa/internal/observability"
    "github.com/kousha/gometa/internal/runtime"
)

func main() {
    // Initialize observability
    metrics := observability.NewMetricsCollector()
    traces := observability.NewTraceCollector(10000)
    tracker := observability.NewPerformanceTracker(metrics, traces)

    // Setup metrics endpoint
    setupMetricsServer(tracker)

    // Initialize runtime
    cfg := loadConfig()
    rt := runtime.NewRuntime(cfg)
    rt.SetPerformanceTracker(tracker)

    // Run application
    ctx := context.Background()
    if err := rt.Execute(ctx); err != nil {
        log.Fatal(err)
    }
}

func setupMetricsServer(tracker *observability.PerformanceTracker) {
    handlers := observability.NewHTTPHandlers(tracker)

    // Configure TLS
    tlsConfig := &tls.Config{
        MinVersion: tls.VersionTLS12,
        CipherSuites: []uint16{
            tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
            tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
        },
    }

    server := &http.Server{
        Addr:         ":9443",
        Handler:      nil,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  60 * time.Second,
        TLSConfig:    tlsConfig,
    }

    // Metrics endpoint
    http.Handle("/metrics", handlers.MetricsHandler())

    // Health check
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    // Start server
    go func() {
        log.Println("Starting metrics server on :9443")
        if err := server.ListenAndServeTLS("cert.pem", "key.pem"); err != nil {
            log.Fatalf("Metrics server failed: %v", err)
        }
    }()
}
```

## References

- [Prometheus Documentation](https://prometheus.io/docs/)
- [PromQL Basics](https://prometheus.io/docs/prometheus/latest/querying/basics/)
- [Best Practices](https://prometheus.io/docs/practices/naming/)
- [GoMeta Observability Guide](OBSERVABILITY.md)

---

**Generated with [Claude Code](https://claude.com/claude-code)**

**Co-Authored-By**: Claude <noreply@anthropic.com>
