---
title: "GoMeta Metrics Dashboard Guide"
type: "operations-guide"
description: "Setup and usage guide for Grafana metrics dashboard providing comprehensive GoMeta observability"
audience:
  - "operators"
  - "developers"
  - "sre"
tags:
  - "grafana"
  - "prometheus"
  - "monitoring"
  - "observability"
  - "dashboards"
status: "published"
version: "1.0.0"
last_updated: "2025-11-10"
---

# GoMeta Metrics Dashboard

Comprehensive Grafana dashboard for monitoring GoMeta code generation framework performance, plugin operations, and system health.

## Overview

The GoMeta metrics dashboard provides real-time observability into:

- **System Overview**: Resource utilization, uptime, event activity, error rates
- **Module & Pipeline Execution**: Latency percentiles, execution rates, success rates
- **Plugin Operations**: Load times, execution duration, state tracking, error rates
- **Hot Reload Metrics**: Reload success/failure, rollback tracking, duration analysis
- **System Resources**: Memory usage, goroutine tracking, GC activity, event bus metrics

## Quick Start

### Prerequisites

1. **Prometheus** - Time-series database for metrics collection
2. **Grafana** - Visualization and dashboarding platform
3. **GoMeta with metrics enabled** - See Configuration section

### Installation Steps

#### 1. Start Prometheus

Create `prometheus.yml` configuration:

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'gometa'
    static_configs:
      - targets: ['localhost:9090']  # GoMeta metrics endpoint
    scrape_interval: 10s
```

Start Prometheus:

```bash
prometheus --config.file=prometheus.yml
```

#### 2. Enable GoMeta Metrics

Ensure GoMeta is configured to expose metrics. Add to your GoMeta configuration:

```yaml
# gometa.yaml
observability:
  metrics:
    enabled: true
    port: 9090
    path: /metrics

plugins:
  metrics_enabled: true
```

Start GoMeta:

```bash
gometa serve --config gometa.yaml
```

Verify metrics endpoint:

```bash
curl http://localhost:9090/metrics
```

You should see Prometheus-formatted metrics output.

#### 3. Import Dashboard to Grafana

**Option A: Grafana UI Import**

1. Open Grafana (default: http://localhost:3000)
2. Navigate to **Dashboards** → **Import**
3. Click **Upload JSON file**
4. Select `dashboards/gometa-metrics.json`
5. Select Prometheus data source
6. Click **Import**

**Option B: Provisioning (Automated)**

Create Grafana provisioning directory:

```bash
mkdir -p /etc/grafana/provisioning/dashboards
mkdir -p /etc/grafana/provisioning/datasources
```

Configure Prometheus data source (`/etc/grafana/provisioning/datasources/prometheus.yml`):

```yaml
apiVersion: 1

datasources:
  - name: Prometheus
    type: prometheus
    access: proxy
    url: http://localhost:9090
    isDefault: true
    editable: true
```

Configure dashboard provider (`/etc/grafana/provisioning/dashboards/gometa.yml`):

```yaml
apiVersion: 1

providers:
  - name: 'GoMeta'
    orgId: 1
    folder: 'GoMeta'
    type: file
    disableDeletion: false
    updateIntervalSeconds: 10
    allowUiUpdates: true
    options:
      path: /path/to/GoMeta-HTTP/dashboards
```

Copy dashboard JSON:

```bash
cp dashboards/gometa-metrics.json /etc/grafana/provisioning/dashboards/
```

Restart Grafana:

```bash
systemctl restart grafana-server
```

#### 4. Configure Alerts (Optional)

Import alert rules into Prometheus configuration:

```yaml
# prometheus.yml
rule_files:
  - '/path/to/GoMeta-HTTP/dashboards/alert-rules.yml'
```

Reload Prometheus:

```bash
curl -X POST http://localhost:9090/-/reload
```

Or restart Prometheus.

## Dashboard Sections

### 1. System Overview

**Metrics displayed:**
- Active Goroutines
- Heap Memory (MB)
- GC Rate (per second)
- Uptime
- Total Events Published
- Error Rate (per second)

**Use cases:**
- Quick health check
- Identify resource leaks
- Monitor overall system stability

**Thresholds:**
- Memory: Yellow >100MB, Red >200MB
- Errors: Red >1 error/sec

### 2. Module & Pipeline Execution

**Panels:**

1. **Module Execution Latency (p50/p95/p99)**
   - Tracks percentile latencies for module execution
   - Helps identify slow modules
   - Target: p95 <5000ms

2. **Module Execution Rate (per sec)**
   - Shows throughput of each module
   - Useful for capacity planning
   - Stacked by module name

3. **Module Success Rate**
   - Percentage of successful executions
   - Broken down by module
   - Target: >95% success rate

4. **Module Failure Rate by Type**
   - Tracks failures categorized by error type
   - Helps identify common failure modes
   - Stacked area chart

**Alerts configured:**
- HighModuleLatency: p95 >5000ms for 5 minutes
- LowModuleSuccessRate: <95% for 5 minutes
- ModuleExecutionFailures: >0.05 failures/sec

### 3. Plugin Operations

**Panels:**

1. **Plugin Load Duration (p50/p95)**
   - Time to load plugins
   - Per-plugin breakdown
   - Useful for startup optimization

2. **Plugin Operation Duration p95**
   - 95th percentile for plugin operations
   - By plugin and operation type
   - Helps identify slow operations

3. **Plugin States Distribution**
   - Pie chart of plugin states
   - States: Unloaded(0), Loading(1), Loaded(2), Active(3), Stopping(4), Stopped(5), Failed(6)
   - Quick visual health check

4. **Plugin Error Rate by Type**
   - Errors categorized by type: load, start, stop, health, communication, validation
   - Stacked area chart
   - Helps prioritize fixes

5. **Plugin Operations Rate**
   - Throughput of plugin operations
   - By plugin and operation
   - Capacity planning metric

**Alerts configured:**
- PluginLoadFailures: >0.01 failures/sec for 2 minutes
- PluginFailedState: Any plugin in state 6 (Failed)
- HighPluginLatency: p95 >10s for 5 minutes

### 4. Hot Reload Metrics

**Panels:**

1. **Total Reloads** (Stat)
   - Cumulative reload count
   - Single number display

2. **Successful Reloads** (Stat)
   - Cumulative success count

3. **Failed Reloads** (Stat)
   - Cumulative failure count
   - Red if >1

4. **Total Rollbacks** (Stat)
   - Number of rollbacks performed
   - Yellow if >1

5. **Reload Duration p95 by Plugin**
   - Time to complete reload
   - Per-plugin breakdown
   - Useful for optimization

6. **Reload Success Rate by Plugin**
   - Percentage successful reloads
   - Per-plugin line graph
   - Target: >80%

**Alerts configured:**
- HighReloadFailureRate: >20% failure rate for 3 minutes
- PluginRollbackOccurred: Any rollback event
- AutoReloadFailures: >0.01 failures/sec for 5 minutes
- FileWatchErrors: >0.05 errors/sec for 2 minutes

### 5. System Resources

**Panels:**

1. **Memory Usage**
   - Heap Alloc, Heap In Use, Stack In Use
   - Multi-line time series
   - Helps identify memory leaks

2. **Active Goroutines**
   - Number of running goroutines
   - Detect goroutine leaks
   - Target: <1000 for normal operation

3. **Garbage Collection Rate**
   - GC runs per second
   - High rate indicates memory pressure
   - Target: <10/sec

4. **Event Bus Activity**
   - Events published vs received
   - Detect event processing bottlenecks
   - Should be balanced

**Alerts configured:**
- HighMemoryUsage: >500MB for 5 minutes
- CriticalMemoryUsage: >1000MB for 2 minutes
- GoroutineLeak: >1000 goroutines for 10 minutes
- HighGCPressure: >10 GC/sec for 5 minutes

## Alert Rules

### Severity Levels

- **Info**: Informational events (e.g., rollback occurred)
- **Warning**: Potential issues requiring attention (e.g., high latency)
- **Critical**: Immediate action required (e.g., failed plugin state)

### Alert Categories

1. **System Alerts** (`gometa_system_alerts`)
   - High/Critical error rates
   - High/Critical memory usage
   - Goroutine leaks

2. **Module Alerts** (`gometa_module_alerts`)
   - Module execution failures
   - Low success rates
   - High latency

3. **Plugin Alerts** (`gometa_plugin_alerts`)
   - Plugin load failures
   - Failed plugin states
   - High operation latency

4. **Reload Alerts** (`gometa_reload_alerts`)
   - High reload failure rates
   - Rollback events
   - Auto-reload failures
   - File watch errors

5. **Performance Alerts** (`gometa_performance_alerts`)
   - High GC pressure
   - Event bus latency
   - Low event throughput

### Alert Notification Setup

Configure Alertmanager or Grafana alerting to send notifications:

**Example Alertmanager configuration:**

```yaml
# alertmanager.yml
route:
  receiver: 'slack-notifications'
  group_by: ['alertname', 'severity']
  group_wait: 10s
  group_interval: 5m
  repeat_interval: 3h

receivers:
  - name: 'slack-notifications'
    slack_configs:
      - api_url: 'YOUR_SLACK_WEBHOOK_URL'
        channel: '#gometa-alerts'
        title: 'GoMeta Alert: {{ .GroupLabels.alertname }}'
        text: '{{ range .Alerts }}{{ .Annotations.description }}{{ end }}'
```

## Metrics Reference

### Core Observability Metrics

| Metric Name | Type | Labels | Description |
|-------------|------|--------|-------------|
| `gometa_modules_executed_total` | Counter | `module` | Total module executions |
| `gometa_modules_success_total` | Counter | `module` | Successful module executions |
| `gometa_modules_failure_total` | Counter | `module`, `error_type` | Failed module executions |
| `gometa_module_duration_ms` | Histogram | `module` | Module execution duration |
| `gometa_errors_total` | Counter | `error_type` | Total errors |
| `gometa_events_published_total` | Counter | `event_type` | Events published |
| `gometa_events_received_total` | Counter | `event_type` | Events received |
| `gometa_goroutines_active` | Gauge | - | Active goroutines |
| `gometa_memory_heap_mb` | Gauge | - | Heap memory (MB) |
| `gometa_memory_heap_in_use_mb` | Gauge | - | Heap memory in use (MB) |
| `gometa_memory_stack_in_use_mb` | Gauge | - | Stack memory in use (MB) |
| `gometa_gc_runs_total` | Counter | - | Total GC runs |

### Plugin Manager Metrics

| Metric Name | Type | Labels | Description |
|-------------|------|--------|-------------|
| `gometa_plugin_load_duration_seconds` | Histogram | `plugin` | Plugin load time |
| `gometa_plugin_exec_duration_seconds` | Histogram | `plugin`, `operation` | Plugin operation duration |
| `gometa_plugin_errors_total` | Counter | `plugin`, `error_type` | Plugin errors |
| `gometa_plugin_state` | Gauge | `plugin` | Plugin state (0-6) |
| `gometa_plugin_operations_total` | Counter | `plugin`, `operation` | Plugin operations count |

### Reload Metrics

| Metric Name | Type | Labels | Description |
|-------------|------|--------|-------------|
| `gometa_reload_count_total` | Counter | `plugin` | Total reload attempts |
| `gometa_reload_success_total` | Counter | `plugin` | Successful reloads |
| `gometa_reload_failure_total` | Counter | `plugin` | Failed reloads |
| `gometa_reload_duration_ms` | Histogram | `plugin` | Reload duration |
| `gometa_rollback_total` | Counter | `plugin` | Rollback count |
| `gometa_auto_reload_failures_total` | Counter | `plugin` | Auto-reload failures |
| `gometa_watch_errors_total` | Counter | - | File watch errors |

## Customization

### Adding Custom Panels

1. Edit dashboard in Grafana UI
2. Add new panel with desired visualization
3. Configure Prometheus queries using metrics from reference
4. Export updated JSON
5. Save to `dashboards/gometa-metrics.json`

### Modifying Alert Thresholds

Edit `dashboards/alert-rules.yml`:

```yaml
# Example: Change high memory threshold from 500MB to 750MB
- alert: HighMemoryUsage
  expr: gometa_memory_heap_mb > 750  # Changed from 500
  for: 5m
```

Reload Prometheus configuration:

```bash
curl -X POST http://localhost:9090/-/reload
```

### Adding Custom Alerts

Add new rule to appropriate group in `alert-rules.yml`:

```yaml
groups:
  - name: gometa_custom_alerts
    interval: 30s
    rules:
      - alert: CustomMetricThreshold
        expr: your_custom_metric > threshold
        for: duration
        labels:
          severity: warning
          component: custom
        annotations:
          summary: "Alert summary"
          description: "Alert description with {{ $value }}"
```

## Troubleshooting

### Dashboard shows "No data"

**Cause**: Prometheus not scraping GoMeta metrics

**Solution**:
1. Verify GoMeta metrics endpoint: `curl http://localhost:9090/metrics`
2. Check Prometheus targets: http://localhost:9090/targets
3. Verify Prometheus scrape config includes GoMeta endpoint
4. Check firewall/network connectivity

### Metrics missing or incomplete

**Cause**: GoMeta metrics not enabled or partially implemented

**Solution**:
1. Check GoMeta configuration has `observability.metrics.enabled: true`
2. Verify all expected metrics in `/metrics` endpoint
3. Review GoMeta logs for metric collection errors
4. Ensure all features (plugins, reload) are enabled

### High cardinality warnings

**Cause**: Too many unique label combinations

**Solution**:
1. Limit number of plugins/modules (high cardinality labels)
2. Use recording rules to pre-aggregate metrics
3. Adjust Prometheus retention policy
4. Consider using Thanos or Cortex for long-term storage

### Alerts not firing

**Cause**: Alert rules not loaded or thresholds not met

**Solution**:
1. Check Prometheus rules: http://localhost:9090/rules
2. Verify `rule_files` in prometheus.yml
3. Check alert evaluation: http://localhost:9090/alerts
4. Review Alertmanager configuration
5. Test queries in Prometheus UI

## Performance Optimization

### Reduce Query Load

1. **Increase scrape interval**: Change from 10s to 30s for less frequent updates
2. **Use recording rules**: Pre-calculate expensive queries
3. **Limit dashboard refresh**: Set to 30s or 1m instead of 10s
4. **Use longer time ranges**: Aggregate over 5m instead of 1m

Example recording rule:

```yaml
# prometheus.yml
groups:
  - name: gometa_recordings
    interval: 30s
    rules:
      - record: job:gometa_module_latency_p95:5m
        expr: histogram_quantile(0.95, rate(gometa_module_duration_ms_bucket[5m]))
```

### Optimize Metric Collection

1. **Disable unused metrics**: Configure GoMeta to skip metric types not needed
2. **Use metric relabeling**: Drop unnecessary labels in Prometheus
3. **Adjust histogram buckets**: Optimize for your latency distribution

## Best Practices

1. **Set up alerts for critical metrics**: Don't wait for dashboard review
2. **Use annotations**: Mark deployments, incidents on dashboard timeline
3. **Regular dashboard reviews**: Weekly review for anomalies
4. **Baseline metrics**: Know your normal operating ranges
5. **Test in staging**: Validate dashboard with realistic load
6. **Document custom changes**: Track modifications for team knowledge
7. **Version control**: Keep dashboard JSON in git with GoMeta code
8. **Monitor the monitors**: Set up meta-alerts for Prometheus/Grafana health

## Support & Resources

- **GoMeta Documentation**: See `ARCHITECTURE.md` for system design
- **Metrics Implementation**: `internal/observability/metrics.go`
- **Prometheus Docs**: https://prometheus.io/docs/
- **Grafana Docs**: https://grafana.com/docs/
- **Alert Examples**: `dashboards/alert-rules.yml`

## Version History

- **v1.0.0** (2025-11-10): Initial dashboard release
  - 31 panels across 5 sections
  - 20+ alert rules
  - Support for all Phase 3 metrics (#484, #485, #486)

---

**Last Updated**: 2025-11-10
**Maintained By**: GoMeta Development Team
**Related Issues**: #484, #485, #486, #487
