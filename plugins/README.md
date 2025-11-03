---
title: "GoMeta Plugin System Overview"
type: "Guide"
description: "Comprehensive overview of GoMeta's plugin architecture using HashiCorp go-plugin for process isolation, lifecycle management, hot-reload, and extensibility"
status: "published"
phase: "3"
priority: "P1"
created: "2025-10-30"
updated: "2025-11-02"
tags:
  - "plugin-system"
  - "architecture"
  - "rpc"
  - "process-isolation"
  - "extensibility"
  - "phase-3"
audience:
  - "developers"
  - "plugin-authors"
  - "architects"
complexity: "advanced"
dependencies:
  - "modules/plugin/README.md"
related_documents:
  - "plugins/INTERFACE_SPEC.md"
  - "plugins/RPC_IMPLEMENTATION.md"
  - "plugins/DISCOVERY.md"
  - "plugins/events/README.md"
  - "plugins/reload/README.md"
  - "plugins/testing/README.md"
  - "plugins/manager/LIFECYCLE_MANAGEMENT.md"
---

# GoMeta Plugin System

## Overview

The GoMeta Plugin System provides a robust, extensible plugin architecture using HashiCorp's go-plugin for RPC-based process isolation. This ensures plugin crashes don't affect the host process and enables hot-reload capabilities.

## Features

- **Process Isolation**: Each plugin runs in its own process for safety
- **Lifecycle Management**: Complete plugin lifecycle with state machine
- **Error Recovery**: Circuit breaker pattern with automatic recovery
- **Thread-Safe Operations**: Concurrent plugin operations without race conditions
- **Metrics Collection**: Prometheus-compatible metrics for monitoring
- **Health Checking**: Automatic health monitoring with configurable intervals
- **Dependency Management**: Automatic dependency resolution and ordering
- **Hot Reload**: Support for plugin updates without downtime

## Architecture

```text
┌─────────────────────────────────────────┐
│         Plugin Manager Core              │
├─────────────────────────────────────────┤
│                                          │
│  ┌──────────┐    ┌───────────────┐     │
│  │ Registry │───▶│ State Machine │     │
│  └──────────┘    └───────────────┘     │
│        │                │               │
│        ▼                ▼               │
│  ┌──────────┐    ┌───────────────┐     │
│  │Lifecycle │───▶│Error Handler  │     │
│  │ Manager  │    └───────────────┘     │
│  └──────────┘           │               │
│        │                ▼               │
│        ▼         ┌───────────────┐     │
│  ┌──────────┐───▶│    Metrics    │     │
│  │ go-plugin│    └───────────────┘     │
│  │   RPC    │                           │
│  └──────────┘                           │
└──────────┼──────────────────────────────┘
           │
    ┌──────┼──────┐
    ▼      ▼      ▼
┌────────┐ ┌────────┐ ┌────────┐
│Plugin 1│ │Plugin 2│ │Plugin 3│
└────────┘ └────────┘ └────────┘
```

## Quick Start

### 1. Create a Plugin

```go
package main

import (
    "github.com/kousha/gometa/plugins/manager"
)

type MyPlugin struct {
    name    string
    version string
}

func (p *MyPlugin) Name() string       { return p.name }
func (p *MyPlugin) Version() string    { return p.version }
func (p *MyPlugin) Capabilities() []string {
    return []string{"validation", "transformation"}
}
func (p *MyPlugin) Dependencies() []string {
    return []string{} // No dependencies
}

func NewMyPlugin() *MyPlugin {
    return &MyPlugin{
        name:    "my-plugin",
        version: "1.0.0",
    }
}
```

### 2. Register and Start Plugin

```go
// Create plugin manager
config := manager.DefaultManagerConfig()
mgr := manager.New(config)

// Register plugin
plugin := NewMyPlugin()
if err := mgr.Register(plugin); err != nil {
    log.Fatal(err)
}

// Start plugin
if err := mgr.Start("my-plugin"); err != nil {
    log.Fatal(err)
}

// Check plugin state
state := mgr.GetState("my-plugin")
fmt.Printf("Plugin state: %s\n", state)
```

### 3. Handle Plugin Lifecycle

```go
// Set lifecycle hooks
mgr.SetHooks(&manager.LifecycleHooks{
    BeforeStart: func(p manager.Plugin) error {
        log.Printf("Starting plugin: %s", p.Name())
        return nil
    },
    AfterStart: func(p manager.Plugin) {
        log.Printf("Plugin started: %s", p.Name())
    },
    OnError: func(p manager.Plugin, err error) {
        log.Printf("Plugin error: %s - %v", p.Name(), err)
    },
})

// Restart plugin
if err := mgr.Restart("my-plugin"); err != nil {
    log.Fatal(err)
}

// Graceful shutdown
if err := mgr.Shutdown(); err != nil {
    log.Fatal(err)
}
```

## Plugin States

The plugin system uses a state machine with the following states:

| State | Description | Valid Transitions |
|-------|-------------|------------------|
| `Unloaded` | Plugin registered but not loaded | `Loading`, `Failed` |
| `Loading` | Plugin is being loaded | `Loaded`, `Failed` |
| `Loaded` | Plugin loaded but not active | `Active`, `Unloaded`, `Failed` |
| `Active` | Plugin is running | `Stopping`, `Failed` |
| `Stopping` | Plugin is shutting down | `Stopped`, `Failed` |
| `Stopped` | Plugin has stopped | `Unloaded`, `Loading` |
| `Failed` | Plugin encountered an error | `Unloaded`, `Loading`, `Stopped` |

## Configuration

```go
type ManagerConfig struct {
    // Maximum number of plugins (default: 100)
    MaxPlugins int

    // Health check interval (default: 30s)
    HealthCheckInterval time.Duration

    // Shutdown timeout (default: 30s)
    ShutdownTimeout time.Duration

    // Enable Prometheus metrics (default: true)
    EnableMetrics bool

    // Enable automatic health checks (default: true)
    EnableHealthChecks bool

    // Retry policy for failed operations
    RetryPolicy RetryPolicy
}

// Custom configuration
config := &manager.ManagerConfig{
    MaxPlugins:          50,
    HealthCheckInterval: 60 * time.Second,
    ShutdownTimeout:     60 * time.Second,
    EnableMetrics:       true,
    EnableHealthChecks:  true,
    RetryPolicy: manager.RetryPolicy{
        MaxAttempts:       5,
        InitialDelay:      100 * time.Millisecond,
        MaxDelay:          10 * time.Second,
        BackoffMultiplier: 2.0,
    },
}
mgr := manager.New(config)
```

## Error Handling

The plugin system implements sophisticated error handling:

### Circuit Breaker

Prevents cascading failures by temporarily disabling failing plugins:

```go
// Circuit breaker automatically opens after 5 consecutive failures
// It transitions to half-open after 30 seconds to test recovery
// Fully closes after 3 successful operations in half-open state
```

### Recovery Strategies

| Strategy | Description | Use Case |
|----------|-------------|----------|
| `RecoveryStrategyRestart` | Automatically restart the plugin | Transient errors |
| `RecoveryStrategyDisable` | Disable the plugin | Critical errors |
| `RecoveryStrategyAlert` | Alert only, no action | Monitoring |
| `RecoveryStrategyIgnore` | Ignore the error | Non-critical errors |

### Custom Error Handling

```go
// Register error callback
mgr.SetHooks(&manager.LifecycleHooks{
    OnError: func(p manager.Plugin, err error) {
        // Custom error handling
        if isCritical(err) {
            alertOps(p.Name(), err)
        }
    },
})

// Manual circuit breaker reset
mgr.ResetCircuitBreaker("my-plugin")
```

## Metrics

The plugin system exports Prometheus-compatible metrics:

| Metric | Type | Description |
|--------|------|-------------|
| `gometa_plugin_load_duration_seconds` | Histogram | Plugin load time |
| `gometa_plugin_exec_duration_seconds` | Histogram | Operation execution time |
| `gometa_plugin_errors_total` | Counter | Total errors by type |
| `gometa_plugin_state` | Gauge | Current plugin state |
| `gometa_plugin_operations_total` | Counter | Total operations by type |

### Accessing Metrics

```go
// Get metrics for all plugins
metrics := mgr.GetMetrics()
fmt.Printf("Active plugins: %d\n", metrics.ActivePlugins)
fmt.Printf("Failed plugins: %d\n", metrics.FailedPlugins)
fmt.Printf("Average load time: %.2fms\n", metrics.AverageLoadTime)

// Get detailed statistics
stats := mgr.GetStats()
fmt.Printf("Statistics: %+v\n", stats)
```

## Dependency Management

Plugins can declare dependencies which are automatically resolved:

```go
type DependentPlugin struct {
    // ...
}

func (p *DependentPlugin) Dependencies() []string {
    return []string{"auth-plugin", "logging-plugin"}
}

// The manager ensures dependencies are started before this plugin
// and stopped after this plugin during shutdown
```

## Advanced Usage

### Plugin Capabilities

Query plugins by capability:

```go
// Find all plugins providing authentication
authPlugins := mgr.GetPluginsByCapability("authentication")
for _, plugin := range authPlugins {
    fmt.Printf("Auth plugin: %s\n", plugin.Name())
}
```

### Plugin Aliases

Create shortcuts for plugin names:

```go
// Set an alias
mgr.SetAlias("auth", "authentication-plugin-v2")

// Use the alias
if err := mgr.Start("auth"); err != nil {
    log.Fatal(err)
}
```

### State History

Track plugin state transitions:

```go
history, err := mgr.GetStateHistory("my-plugin")
if err != nil {
    log.Fatal(err)
}

for _, transition := range history {
    fmt.Printf("%s -> %s at %v: %s\n",
        transition.From, transition.To,
        transition.Timestamp, transition.Reason)
}
```

### Bulk Operations

Start or stop all plugins:

```go
// Start all registered plugins
if err := mgr.StartAll(); err != nil {
    log.Fatal(err)
}

// Stop all active plugins
if err := mgr.StopAll(); err != nil {
    log.Fatal(err)
}
```

## Testing

The plugin manager includes comprehensive test coverage (82.3%):

```bash
# Run tests
go test ./plugins/manager/

# Run with race detection
go test -race ./plugins/manager/

# Generate coverage report
go test -coverprofile=coverage.out ./plugins/manager/
go tool cover -html=coverage.out
```

## Performance Considerations

- **Startup Time**: Plugins start in parallel when no dependencies exist
- **Memory**: Each plugin runs in its own process with separate memory space
- **Communication**: RPC overhead for plugin communication (~1-5ms per call)
- **Health Checks**: Configurable intervals to balance responsiveness vs overhead

## Best Practices

1. **Always Define Dependencies**: Explicitly declare plugin dependencies
2. **Handle Errors Gracefully**: Implement proper error handling in plugins
3. **Use Circuit Breakers**: Leverage automatic circuit breakers for resilience
4. **Monitor Metrics**: Track plugin performance and errors
5. **Test Thoroughly**: Test plugin interactions and edge cases
6. **Document Capabilities**: Clearly document what each plugin provides
7. **Version Plugins**: Use semantic versioning for plugin compatibility

## Troubleshooting

### Plugin Won't Start

1. Check dependencies are registered and active
2. Verify circuit breaker isn't open: `mgr.ResetCircuitBreaker("plugin-name")`
3. Check error logs for specific failure reasons
4. Ensure plugin implements all required interface methods

### High Memory Usage

1. Check for memory leaks in plugin implementation
2. Monitor plugin metrics for unusual patterns
3. Consider implementing plugin recycling

### Plugin Crashes

1. Plugin runs in separate process, so host is protected
2. Check state history for crash patterns
3. Implement health checks to detect unhealthy plugins
4. Use recovery strategies to auto-restart if appropriate

## API Reference

See [API Documentation](./API.md) for complete API reference.

## Examples

See [Examples](./examples/) directory for complete working examples.

## Contributing

Please read [CONTRIBUTING.md](../CONTRIBUTING.md) for contribution guidelines.

## License

This project is licensed under the MIT License - see [LICENSE](../LICENSE) file.