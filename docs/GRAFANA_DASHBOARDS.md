---
title: "Grafana Dashboard Setup Guide"
type: "setup-guide"
description: "Complete guide for creating and configuring Grafana dashboards for GoMeta observability visualization"
audience:
  - "operators"
  - "sre"
  - "devops"
tags:
  - "grafana"
  - "visualization"
  - "dashboards"
  - "monitoring"
status: "published"
version: "1.0.0"
last_updated: "2025-11-10"
---

# Grafana Dashboard Setup Guide

## Overview

This guide provides step-by-step instructions for setting up Grafana dashboards to visualize GoMeta observability data. You'll learn how to:

1. Connect Grafana to Prometheus
2. Create dashboards with essential panels
3. Configure alerting and notifications
4. Use provided dashboard templates
5. Customize for your specific needs

## Prerequisites

- Grafana 9.x or later installed
- Prometheus configured to scrape GoMeta metrics (see [PROMETHEUS_SETUP.md](PROMETHEUS_SETUP.md))
- GoMeta with observability enabled

## Quick Start (10 Minutes)

### Step 1: Add Prometheus Data Source

1. Open Grafana UI (default: http://localhost:3000)
2. Navigate to Configuration → Data Sources
3. Click "Add data source"
4. Select "Prometheus"
5. Configure:
   - **Name**: `GoMeta-Prometheus`
   - **URL**: `http://localhost:9090`
   - **Scrape interval**: `15s`
6. Click "Save & Test"

### Step 2: Import Dashboard Template

1. Navigate to Dashboards → Import
2. Upload `grafana-dashboard-gometa.json` (provided below)
3. Select Prometheus data source
4. Click "Import"

### Step 3: Verify Data

1. Open the imported dashboard
2. Verify panels show data
3. Adjust time range if needed

## Dashboard Templates

### Complete GoMeta Dashboard

Save this as `grafana-dashboard-gometa.json`:

```json
{
  "dashboard": {
    "title": "GoMeta Observability",
    "uid": "gometa-observability",
    "version": 1,
    "timezone": "browser",
    "refresh": "30s",
    "time": {
      "from": "now-1h",
      "to": "now"
    },
    "tags": ["gometa", "observability"],
    "panels": [
      {
        "id": 1,
        "title": "Module Execution Rate",
        "type": "graph",
        "gridPos": {"x": 0, "y": 0, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "sum(rate(module_executions_total[5m])) by (module)",
            "legendFormat": "{{module}}",
            "refId": "A"
          }
        ],
        "yaxes": [
          {
            "label": "ops/sec",
            "format": "ops"
          }
        ]
      },
      {
        "id": 2,
        "title": "Module Success Rate",
        "type": "graph",
        "gridPos": {"x": 12, "y": 0, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "sum(rate(module_success_total[5m])) by (module) / sum(rate(module_executions_total[5m])) by (module) * 100",
            "legendFormat": "{{module}}",
            "refId": "A"
          }
        ],
        "yaxes": [
          {
            "label": "Success Rate %",
            "format": "percent",
            "min": 0,
            "max": 100
          }
        ]
      },
      {
        "id": 3,
        "title": "Module Latency (P95)",
        "type": "graph",
        "gridPos": {"x": 0, "y": 8, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m]))",
            "legendFormat": "{{module}} P95",
            "refId": "A"
          }
        ],
        "yaxes": [
          {
            "label": "Latency (ms)",
            "format": "ms"
          }
        ]
      },
      {
        "id": 4,
        "title": "Error Rate",
        "type": "graph",
        "gridPos": {"x": 12, "y": 8, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "sum(rate(errors_total_count[5m]))",
            "legendFormat": "Total Errors",
            "refId": "A"
          },
          {
            "expr": "sum(rate(module_failure_total[5m])) by (module)",
            "legendFormat": "{{module}} Failures",
            "refId": "B"
          }
        ],
        "yaxes": [
          {
            "label": "errors/sec",
            "format": "ops"
          }
        ]
      },
      {
        "id": 5,
        "title": "Resource Utilization",
        "type": "graph",
        "gridPos": {"x": 0, "y": 16, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "runtime_memory_heap_mb",
            "legendFormat": "Heap Memory (MB)",
            "refId": "A"
          },
          {
            "expr": "runtime_goroutines",
            "legendFormat": "Goroutines",
            "refId": "B"
          }
        ],
        "yaxes": [
          {
            "label": "Value"
          }
        ]
      },
      {
        "id": 6,
        "title": "Top Modules by Execution Count",
        "type": "bargauge",
        "gridPos": {"x": 12, "y": 16, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "topk(10, module_executions_total)",
            "legendFormat": "{{module}}",
            "refId": "A"
          }
        ]
      }
    ]
  }
}
```

### Module Performance Dashboard

Save as `grafana-dashboard-module-performance.json`:

```json
{
  "dashboard": {
    "title": "GoMeta Module Performance",
    "uid": "gometa-module-performance",
    "version": 1,
    "timezone": "browser",
    "refresh": "30s",
    "templating": {
      "list": [
        {
          "name": "module",
          "type": "query",
          "datasource": "GoMeta-Prometheus",
          "query": "label_values(module_executions_total, module)",
          "multi": true,
          "includeAll": true
        }
      ]
    },
    "panels": [
      {
        "id": 1,
        "title": "Module Latency Distribution",
        "type": "heatmap",
        "gridPos": {"x": 0, "y": 0, "w": 24, "h": 10},
        "targets": [
          {
            "expr": "sum(rate(module_process_duration_ms_bucket{module=~\"$module\"}[5m])) by (le)",
            "format": "heatmap",
            "refId": "A"
          }
        ]
      },
      {
        "id": 2,
        "title": "Module Latency Percentiles",
        "type": "graph",
        "gridPos": {"x": 0, "y": 10, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "histogram_quantile(0.50, rate(module_process_duration_ms_bucket{module=~\"$module\"}[5m]))",
            "legendFormat": "P50",
            "refId": "A"
          },
          {
            "expr": "histogram_quantile(0.95, rate(module_process_duration_ms_bucket{module=~\"$module\"}[5m]))",
            "legendFormat": "P95",
            "refId": "B"
          },
          {
            "expr": "histogram_quantile(0.99, rate(module_process_duration_ms_bucket{module=~\"$module\"}[5m]))",
            "legendFormat": "P99",
            "refId": "C"
          }
        ]
      },
      {
        "id": 3,
        "title": "Module Throughput",
        "type": "stat",
        "gridPos": {"x": 12, "y": 10, "w": 6, "h": 4},
        "targets": [
          {
            "expr": "sum(rate(module_executions_total{module=~\"$module\"}[5m]))",
            "refId": "A"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "ops",
            "decimals": 2
          }
        }
      },
      {
        "id": 4,
        "title": "Module Success Rate",
        "type": "stat",
        "gridPos": {"x": 18, "y": 10, "w": 6, "h": 4},
        "targets": [
          {
            "expr": "sum(rate(module_success_total{module=~\"$module\"}[5m])) / sum(rate(module_executions_total{module=~\"$module\"}[5m])) * 100",
            "refId": "A"
          }
        ],
        "fieldConfig": {
          "defaults": {
            "unit": "percent",
            "min": 0,
            "max": 100,
            "thresholds": {
              "mode": "absolute",
              "steps": [
                {"value": 0, "color": "red"},
                {"value": 95, "color": "yellow"},
                {"value": 99, "color": "green"}
              ]
            }
          }
        }
      }
    ]
  }
}
```

### Error Tracking Dashboard

Save as `grafana-dashboard-errors.json`:

```json
{
  "dashboard": {
    "title": "GoMeta Error Tracking",
    "uid": "gometa-errors",
    "version": 1,
    "panels": [
      {
        "id": 1,
        "title": "Error Rate Over Time",
        "type": "graph",
        "gridPos": {"x": 0, "y": 0, "w": 24, "h": 8},
        "targets": [
          {
            "expr": "sum(rate(errors_total_count[5m]))",
            "legendFormat": "Total Errors",
            "refId": "A"
          }
        ],
        "alert": {
          "conditions": [
            {
              "evaluator": {
                "params": [5],
                "type": "gt"
              },
              "operator": {
                "type": "and"
              },
              "query": {
                "params": ["A", "5m", "now"]
              },
              "reducer": {
                "params": [],
                "type": "avg"
              },
              "type": "query"
            }
          ],
          "executionErrorState": "alerting",
          "for": "5m",
          "frequency": "1m",
          "message": "Error rate exceeds 5 errors/sec",
          "name": "High Error Rate",
          "noDataState": "no_data"
        }
      },
      {
        "id": 2,
        "title": "Errors by Type",
        "type": "piechart",
        "gridPos": {"x": 0, "y": 8, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "sum by (error_type) (errors_total_count)",
            "legendFormat": "{{error_type}}",
            "refId": "A"
          }
        ]
      },
      {
        "id": 3,
        "title": "Top Errors",
        "type": "table",
        "gridPos": {"x": 12, "y": 8, "w": 12, "h": 8},
        "targets": [
          {
            "expr": "topk(10, rate(errors_total_count[5m]))",
            "format": "table",
            "refId": "A"
          }
        ]
      }
    ]
  }
}
```

## Creating Custom Panels

### 1. Time Series Graph

**Use case**: Show metric values over time

```
Panel Type: Time series
Query: rate(module_executions_total[5m])
Legend: {{module}}
Y-axis: Operations/sec
```

### 2. Stat Panel

**Use case**: Show current value or rate

```
Panel Type: Stat
Query: sum(rate(module_executions_total[5m]))
Unit: ops
Thresholds:
  - 0-10: Red
  - 10-50: Yellow
  - 50+: Green
```

### 3. Gauge Panel

**Use case**: Show percentage or ratio

```
Panel Type: Gauge
Query: sum(rate(module_success_total[5m])) / sum(rate(module_executions_total[5m])) * 100
Unit: percent (0-100)
Min: 0
Max: 100
Thresholds:
  - 0-95: Red
  - 95-99: Yellow
  - 99-100: Green
```

### 4. Bar Gauge

**Use case**: Compare multiple values

```
Panel Type: Bar gauge
Query: topk(10, module_executions_total)
Orientation: Horizontal
Display mode: Gradient
```

### 5. Heatmap

**Use case**: Show latency distribution

```
Panel Type: Heatmap
Query: sum(rate(module_process_duration_ms_bucket[5m])) by (le)
Format: Heatmap
Legend: Show
```

### 6. Table

**Use case**: Show detailed metrics

```
Panel Type: Table
Query: module_executions_total
Columns:
  - Module
  - Executions
  - Success Rate
  - P95 Latency
Transform: Outer join
```

## Panel Configuration Examples

### Module Throughput Panel

```yaml
Title: Module Throughput
Type: Time series
Query:
  - sum(rate(module_executions_total[5m])) by (module)
Legend:
  - Format: {{module}}
  - Placement: Bottom
Y-axis:
  - Label: Operations/sec
  - Unit: ops
  - Min: 0
Thresholds:
  - None
```

### Success Rate Gauge

```yaml
Title: Overall Success Rate
Type: Gauge
Query:
  - sum(rate(module_success_total[5m])) / sum(rate(module_executions_total[5m])) * 100
Display:
  - Unit: percent (0-100)
  - Min: 0
  - Max: 100
  - Decimals: 2
Thresholds:
  - 0-95%: Red (Critical)
  - 95-99%: Yellow (Warning)
  - 99-100%: Green (OK)
```

### Latency Heatmap

```yaml
Title: Request Latency Distribution
Type: Heatmap
Query:
  - sum(rate(module_process_duration_ms_bucket[5m])) by (le)
Format: Heatmap
Color Scheme: Spectral
Y-axis:
  - Label: Latency (ms)
  - Log Base: 2
```

## Variables and Templating

### Module Variable

Add module selection dropdown:

```yaml
Variable:
  Name: module
  Type: Query
  Data source: GoMeta-Prometheus
  Query: label_values(module_executions_total, module)
  Multi-value: true
  Include All: true
  Refresh: On Dashboard Load
```

Usage in queries:
```promql
rate(module_executions_total{module=~"$module"}[5m])
```

### Time Range Variable

```yaml
Variable:
  Name: interval
  Type: Interval
  Values: 1m,5m,10m,30m,1h
  Auto: true
```

Usage in queries:
```promql
rate(module_executions_total[$interval])
```

### Environment Variable

```yaml
Variable:
  Name: env
  Type: Custom
  Values: dev,staging,prod
  Multi-value: false
```

## Alerting Configuration

### Configure Grafana Alerts

#### 1. High Error Rate Alert

```yaml
Alert Name: High Error Rate
Condition:
  - Query: sum(rate(errors_total_count[5m]))
  - Evaluator: IS ABOVE 5
  - For: 5m
Notifications:
  - Send to: team-notifications
Message: Error rate is {{value}} errors/sec
```

#### 2. Module Failure Alert

```yaml
Alert Name: Module Failures
Condition:
  - Query: sum(rate(module_failure_total[5m])) by (module)
  - Evaluator: IS ABOVE 0
  - For: 2m
Notifications:
  - Send to: team-notifications
Message: Module {{module}} is failing at {{value}} failures/sec
```

#### 3. High Latency Alert

```yaml
Alert Name: High Latency
Condition:
  - Query: histogram_quantile(0.95, rate(module_process_duration_ms_bucket[5m]))
  - Evaluator: IS ABOVE 1000
  - For: 5m
Notifications:
  - Send to: team-notifications
Message: P95 latency is {{value}}ms (threshold: 1000ms)
```

### Notification Channels

#### Slack Integration

```yaml
Name: team-slack
Type: Slack
Webhook URL: https://hooks.slack.com/services/XXX/YYY/ZZZ
Channel: #alerts
Username: Grafana
Icon: 🚨
```

#### Email Notifications

```yaml
Name: team-email
Type: Email
Addresses: team@example.com, oncall@example.com
```

#### PagerDuty Integration

```yaml
Name: pagerduty
Type: PagerDuty
Integration Key: YOUR_INTEGRATION_KEY
Severity: critical
```

## Dashboard Organization

### Folder Structure

```
GoMeta/
├── Overview/
│   └── GoMeta Observability (main dashboard)
├── Modules/
│   ├── Module Performance
│   └── Module Comparison
├── Errors/
│   ├── Error Tracking
│   └── Error Analysis
├── Performance/
│   ├── Latency Analysis
│   └── Throughput Analysis
└── Resources/
    ├── Memory & CPU
    └── Goroutines
```

### Dashboard Tags

Use tags for organization:
- `gometa`
- `production`
- `staging`
- `modules`
- `errors`
- `performance`

## Best Practices

### 1. Use Consistent Time Ranges

```yaml
Default Time Range: Last 1 hour
Refresh: 30 seconds
Quick Ranges:
  - Last 5 minutes
  - Last 15 minutes
  - Last 1 hour
  - Last 6 hours
  - Last 24 hours
```

### 2. Organize Panels Logically

```
Row 1: High-level metrics (throughput, success rate)
Row 2: Latency metrics (P50, P95, P99)
Row 3: Error metrics
Row 4: Resource utilization
Row 5: Detailed breakdowns
```

### 3. Use Meaningful Colors

```yaml
Success: Green (#73BF69)
Warning: Yellow (#F2CC0C)
Error: Red (#E24D42)
Info: Blue (#1F78C1)
```

### 4. Add Panel Descriptions

```yaml
Panel: Module Throughput
Description: |
  Shows the rate of module executions per second.
  Aggregated using 5-minute rate calculation.
  Values are summed by module name.
```

### 5. Set Appropriate Y-axis Ranges

```yaml
# Auto-scale for dynamic metrics
Y-axis: Auto

# Fixed range for percentages
Y-axis:
  Min: 0
  Max: 100

# Log scale for exponential data
Y-axis:
  Scale: Log (base 10)
```

## Advanced Features

### 1. Dashboard Links

Link related dashboards:

```yaml
Links:
  - Title: Module Details
    Type: Dashboard
    URL: /d/gometa-module-performance
  - Title: Error Analysis
    Type: Dashboard
    URL: /d/gometa-errors
```

### 2. Annotations

Mark important events:

```yaml
Annotation:
  Name: Deployments
  Data source: GoMeta-Prometheus
  Query: changes(runtime_uptime[5m]) > 0
  Color: Blue
  Icon: Deployment
```

### 3. Panel Transformations

Transform query results:

```yaml
Transformations:
  - Type: Organize fields
    Rename:
      - module → Module Name
      - value → Execution Count
  - Type: Sort by
    Field: Execution Count
    Order: Descending
```

### 4. Overrides

Customize series display:

```yaml
Overrides:
  - Matcher: Series name = parser
    Properties:
      - Color: Green
      - Line width: 2
  - Matcher: Series name = generator
    Properties:
      - Color: Blue
      - Line width: 2
```

## Troubleshooting

### No Data in Panels

**Problem**: Panels show "No data"

**Solutions**:

1. Verify Prometheus data source is working:
   ```
   Configuration → Data Sources → Test
   ```

2. Check query syntax in Query Inspector (panel menu → Inspect → Query)

3. Verify time range includes data:
   ```promql
   # Check if any metrics exist
   {job="gometa"}
   ```

4. Ensure Prometheus is scraping GoMeta:
   ```
   Prometheus UI → Status → Targets
   ```

### Slow Dashboard Loading

**Problem**: Dashboard takes long to load

**Solutions**:

1. Reduce query time ranges:
   ```promql
   # Instead of [1h]
   rate(module_executions_total[5m])
   ```

2. Use recording rules (see [PROMETHEUS_SETUP.md](PROMETHEUS_SETUP.md))

3. Limit number of series:
   ```promql
   # Use topk to limit results
   topk(10, module_executions_total)
   ```

4. Increase dashboard cache time:
   ```yaml
   Dashboard Settings → General → Cache timeout: 60s
   ```

### Alert Not Firing

**Problem**: Alert configured but not triggering

**Solutions**:

1. Test alert query in Explore:
   ```
   Explore → Select query → Run
   ```

2. Check alert rule status:
   ```
   Alerting → Alert rules → Check state
   ```

3. Verify threshold values are correct

4. Check notification channel is configured correctly

## Production Checklist

- [ ] Prometheus data source configured and tested
- [ ] Main observability dashboard imported
- [ ] Module performance dashboard imported
- [ ] Error tracking dashboard imported
- [ ] Variables configured (module, environment)
- [ ] Alerts configured for critical metrics
- [ ] Notification channels set up (Slack, email, PagerDuty)
- [ ] Dashboard folders organized
- [ ] Permissions configured (viewer, editor, admin)
- [ ] Dashboard snapshots enabled for incident review
- [ ] Dashboard versioning enabled
- [ ] Backup strategy for dashboards

## Examples Repository

Complete dashboard examples available at:
```
/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/examples/grafana/
├── gometa-overview.json
├── module-performance.json
├── error-tracking.json
└── resource-monitoring.json
```

## References

- [Grafana Documentation](https://grafana.com/docs/)
- [Dashboard Best Practices](https://grafana.com/docs/grafana/latest/best-practices/best-practices-for-creating-dashboards/)
- [Prometheus Data Source](https://grafana.com/docs/grafana/latest/datasources/prometheus/)
- [GoMeta Observability Guide](OBSERVABILITY.md)
- [Prometheus Setup Guide](PROMETHEUS_SETUP.md)

---

**Generated with [Claude Code](https://claude.com/claude-code)**

**Co-Authored-By**: Claude <noreply@anthropic.com>
