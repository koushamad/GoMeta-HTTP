# GoMeta Observability Deployment Configurations

This directory contains deployment configurations for GoMeta's observability stack.

## Files

### grafana-dashboard.json
Grafana dashboard configuration for visualizing GoMeta metrics and traces.

**Panels:**
- Request Rate: HTTP request throughput
- Error Rate: Error log rate with alerting
- Response Time: p95 and p50 latency percentiles
- Memory Usage: Heap allocation and system memory
- Goroutines: Active goroutine count
- GC Pause Duration: Garbage collection pause times
- Log Counts: Log volume by level (debug/info/warn/error)
- Module Execution Time: Average module execution duration
- Active Spans: Current active trace spans
- Completed Spans: Total completed trace spans
- Plugin Call Latency: p95 plugin call latency
- Traces with Errors: Traces containing error logs

**Import Instructions:**
1. Open Grafana UI
2. Navigate to Dashboards → Import
3. Upload `grafana-dashboard.json`
4. Select Prometheus data source
5. Click Import

### alert-rules.yaml
Prometheus Alertmanager alert rules for GoMeta observability.

**Alert Groups:**

1. **gometa_availability** - Service availability alerts
   - HighErrorRate: Error rate exceeds threshold
   - ServiceDown: Service is unreachable

2. **gometa_performance** - Performance degradation alerts
   - HighLatency: Request latency is high
   - SlowModuleExecution: Slow module execution
   - HighPluginLatency: High plugin call latency

3. **gometa_resources** - Resource usage alerts
   - HighMemoryUsage: Memory usage is high
   - MemoryLeak: Potential memory leak detected
   - HighGoroutineCount: Excessive goroutines
   - HighGCPauseDuration: Long GC pauses

4. **gometa_traces** - Distributed tracing alerts
   - TracesWithErrors: Multiple traces with errors
   - HighActiveSpanCount: Too many active spans

5. **gometa_logging** - Logging health alerts
   - HighWarningRate: Excessive warnings
   - NoLogs: No logs being generated

6. **gometa_business_metrics** - Business logic alerts
   - LowThroughput: Low request rate
   - ModuleFailure: Module execution failures
   - PluginFailure: Plugin call failures

**Deployment Instructions:**
```yaml
# Add to Prometheus configuration (prometheus.yml)
rule_files:
  - /path/to/alert-rules.yaml

# Restart Prometheus
systemctl restart prometheus
```

## Prerequisites

### Prometheus
```bash
# Install Prometheus
wget https://github.com/prometheus/prometheus/releases/latest/download/prometheus-*.tar.gz
tar xvfz prometheus-*.tar.gz
cd prometheus-*

# Configure scrape target
cat >> prometheus.yml <<EOF
scrape_configs:
  - job_name: 'gometa'
    static_configs:
      - targets: ['localhost:9090']
    scrape_interval: 5s
EOF

# Start Prometheus
./prometheus --config.file=prometheus.yml
```

### Grafana
```bash
# Install Grafana
wget https://dl.grafana.com/oss/release/grafana-*.tar.gz
tar -zxvf grafana-*.tar.gz
cd grafana-*

# Start Grafana
./bin/grafana-server web
```

Access Grafana at http://localhost:3000 (default credentials: admin/admin)

### Alertmanager
```bash
# Install Alertmanager
wget https://github.com/prometheus/alertmanager/releases/latest/download/alertmanager-*.tar.gz
tar xvfz alertmanager-*.tar.gz
cd alertmanager-*

# Configure (alertmanager.yml)
cat > alertmanager.yml <<EOF
global:
  resolve_timeout: 5m

route:
  group_by: ['alertname', 'component']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 1h
  receiver: 'default'

receivers:
  - name: 'default'
    webhook_configs:
      - url: 'http://localhost:5001/'
EOF

# Start Alertmanager
./alertmanager --config.file=alertmanager.yml
```

## GoMeta Configuration

Enable observability HTTP server in GoMeta configuration:

```yaml
# gometa.yaml
observability:
  enabled: true
  export:
    http_server:
      enabled: true
      address: ":9090"
    prometheus:
      enabled: true
      path: "/metrics"
```

Start GoMeta with observability enabled:
```bash
./gometa --config gometa.yaml
```

## Metrics Endpoints

Once GoMeta is running with observability enabled:

- **Metrics**: http://localhost:9090/metrics (Prometheus format)
- **Dashboard**: http://localhost:9090/dashboard (JSON)
- **Dashboard Text**: http://localhost:9090/dashboard?format=text
- **Dashboard Compact**: http://localhost:9090/dashboard?format=compact
- **Health**: http://localhost:9090/health
- **Traces**: http://localhost:9090/traces

## Verification

### Test Prometheus Scraping
```bash
# Check if Prometheus is scraping GoMeta
curl http://localhost:9090/api/v1/targets | jq '.data.activeTargets[] | select(.labels.job=="gometa")'
```

### Test Alertmanager
```bash
# Check active alerts
curl http://localhost:9093/api/v1/alerts | jq '.'
```

### Test Grafana
1. Open http://localhost:3000
2. Navigate to Dashboards
3. Open "GoMeta Observability Dashboard"
4. Verify panels are loading data

## Customization

### Add Custom Metrics to Dashboard
Edit `grafana-dashboard.json` and add a new panel:
```json
{
  "id": 13,
  "title": "Your Custom Metric",
  "type": "graph",
  "gridPos": {"h": 8, "w": 12, "x": 0, "y": 40},
  "targets": [
    {
      "expr": "your_custom_metric",
      "legendFormat": "Your Metric",
      "refId": "A"
    }
  ]
}
```

### Add Custom Alert Rules
Edit `alert-rules.yaml` and add a new rule:
```yaml
- name: custom_alerts
  interval: 30s
  rules:
    - alert: CustomAlert
      expr: your_metric > threshold
      for: 5m
      labels:
        severity: warning
      annotations:
        summary: "Your alert summary"
        description: "Your alert description"
```

## Troubleshooting

### Metrics Not Appearing
1. Verify GoMeta observability is enabled
2. Check Prometheus scrape configuration
3. Verify GoMeta is exposing `/metrics` endpoint:
   ```bash
   curl http://localhost:9090/metrics
   ```

### Alerts Not Firing
1. Check Prometheus alert rules are loaded:
   ```bash
   curl http://localhost:9090/api/v1/rules
   ```
2. Verify Alertmanager is configured
3. Check alert conditions match your metrics

### Dashboard Not Loading
1. Verify Grafana Prometheus data source is configured
2. Check metric names match GoMeta exported metrics
3. Verify time range in dashboard settings

## Production Deployment

For production deployments, consider:

1. **High Availability**: Run multiple Prometheus/Grafana/Alertmanager instances
2. **Persistent Storage**: Configure Prometheus retention and Grafana database
3. **Security**: Enable authentication and TLS for all endpoints
4. **Scaling**: Use Prometheus federation for multi-instance deployments
5. **Backup**: Regular backups of Grafana dashboards and Prometheus data

## References

- [Prometheus Documentation](https://prometheus.io/docs/)
- [Grafana Documentation](https://grafana.com/docs/)
- [Alertmanager Documentation](https://prometheus.io/docs/alerting/latest/alertmanager/)
- [GoMeta Observability Documentation](../../docs/observability/)
