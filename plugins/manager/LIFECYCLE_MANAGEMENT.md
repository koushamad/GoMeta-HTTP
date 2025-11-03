---
title: "GoMeta Plugin Lifecycle Management"
type: "Guide"
description: "Comprehensive documentation for plugin lifecycle management including state machines, events, resource tracking, hooks, and health checking in GoMeta"
status: "published"
phase: "3"
priority: "P1"
created: "2025-11-01"
updated: "2025-11-02"
tags:
  - "plugin-system"
  - "lifecycle"
  - "state-machine"
  - "resource-tracking"
  - "health-checks"
  - "phase-3"
audience:
  - "developers"
  - "plugin-authors"
  - "architects"
complexity: "advanced"
dependencies:
  - "plugins/README.md"
  - "plugins/INTERFACE_SPEC.md"
  - "plugins/events/README.md"
related_documents:
  - "plugins/reload/README.md"
  - "plugins/testing/README.md"
---

# Plugin Lifecycle Management Documentation

## Overview

The Plugin Lifecycle Management system provides comprehensive control over plugin states, transitions, resource allocation, and event handling for the GoMeta plugin architecture. It implements a robust state machine with hooks, events, and resource tracking to ensure reliable plugin operation.

## Architecture

### Core Components

1. **LifecycleManager** - Base lifecycle management with state transitions
2. **EnhancedLifecycleManager** - Extended manager with events and resource tracking
3. **StateMachine** - Manages valid state transitions and validation
4. **LifecycleEventBus** - Publishes and subscribes to lifecycle events
5. **LifecycleHookManager** - Manages before/after hooks for operations
6. **ResourceTracker** - Tracks and limits resource usage per plugin

### Plugin States

```go
const (
    StateUnloaded  // Plugin is registered but not loaded
    StateLoading   // Plugin is currently being loaded
    StateLoaded    // Plugin is loaded but not active
    StateActive    // Plugin is loaded and actively running
    StateStopping  // Plugin is in the process of stopping
    StateStopped   // Plugin has been stopped
    StateFailed    // Plugin has failed and needs recovery
)
```

### Valid State Transitions

```mermaid
graph LR
    Unloaded --> Loading
    Unloaded --> Failed
    Loading --> Loaded
    Loading --> Failed
    Loaded --> Active
    Loaded --> Unloaded
    Loaded --> Failed
    Active --> Stopping
    Active --> Failed
    Stopping --> Stopped
    Stopping --> Failed
    Stopped --> Unloaded
    Stopped --> Loading
    Failed --> Unloaded
    Failed --> Loading
    Failed --> Stopped
```

## Usage

### Basic Lifecycle Management

```go
// Create lifecycle manager
registry := NewRegistry()
stateMachine := NewStateMachine()
errorHandler := NewErrorHandler()
lm := NewLifecycleManager(registry, stateMachine, errorHandler)

// Register plugin
plugin := MyPlugin{name: "example"}
registry.Register(plugin)

// Start plugin
err := lm.Start("example")
if err != nil {
    log.Fatalf("Failed to start plugin: %v", err)
}

// Stop plugin
err = lm.Stop("example")
if err != nil {
    log.Fatalf("Failed to stop plugin: %v", err)
}

// Graceful shutdown of all plugins
err = lm.Shutdown()
```

### Enhanced Lifecycle Management with Events

```go
// Create enhanced manager with configuration
config := &LifecycleConfig{
    StartTimeout:    60 * time.Second,
    StopTimeout:     30 * time.Second,
    EnableEvents:    true,
    EventBufferSize: 1000,
    EventWorkers:    4,
    AsyncEvents:     true,
    MaxMemoryMB:     1024,
    MaxCPUPercent:   80.0,
}

elm := NewEnhancedLifecycleManager(registry, stateMachine, errorHandler, config)

// Subscribe to lifecycle events
elm.eventBus.Subscribe(EventBeforeStart, func(event LifecycleEvent) {
    log.Printf("Starting plugin: %s", event.Plugin)
})

elm.eventBus.Subscribe(EventAfterStart, func(event LifecycleEvent) {
    log.Printf("Plugin started: %s", event.Plugin)
})

elm.eventBus.Subscribe(EventStartFailed, func(event LifecycleEvent) {
    log.Printf("Plugin start failed: %s, error: %v", event.Plugin, event.Error)
})

// Start with timeout
err := elm.StartWithTimeout("example")
if err != nil {
    log.Fatalf("Failed to start: %v", err)
}
```

### Lifecycle Hooks

```go
// Register lifecycle hooks
elm.hookManager.RegisterBeforeStart(func(plugin string, metadata map[string]interface{}) error {
    // Perform pre-start validation
    log.Printf("Validating plugin %s before start", plugin)
    return nil
})

elm.hookManager.RegisterAfterStart(func(plugin string, metadata map[string]interface{}) error {
    // Perform post-start actions
    log.Printf("Plugin %s started successfully", plugin)
    return nil
})

elm.hookManager.RegisterBeforeStop(func(plugin string, metadata map[string]interface{}) error {
    // Perform graceful cleanup
    log.Printf("Preparing to stop plugin %s", plugin)
    return nil
})

// Register validation hooks
elm.hookManager.RegisterValidation("start", func(plugin string, operation string) error {
    // Validate plugin can be started
    if plugin == "restricted" {
        return fmt.Errorf("plugin %s is not allowed to start", plugin)
    }
    return nil
})
```

### Resource Tracking

```go
// Resource tracking is automatic with enhanced manager
// But you can also query resource usage

usage, err := elm.resourceTracker.GetUsage("example")
if err == nil {
    log.Printf("Plugin memory: %d MB", usage.MemoryBytes/(1024*1024))
    log.Printf("Plugin CPU: %.2f%%", usage.CPUPercent)
    log.Printf("Plugin connections: %d", usage.Connections)
}

// Check if plugin is within limits
err = elm.resourceTracker.CheckLimits("example")
if err != nil {
    log.Printf("Plugin exceeds resource limits: %v", err)
}

// Get resource statistics
stats := elm.resourceTracker.GetStats()
log.Printf("Total tracked plugins: %d", stats["tracked_plugins"])
```

### Health Checking

```go
// Health checks are automatic for active plugins
// You can query health status
healthy, err := lm.GetHealthStatus("example")
if err == nil {
    if healthy {
        log.Printf("Plugin is healthy")
    } else {
        log.Printf("Plugin health check failed")
    }
}

// Health check events
elm.eventBus.Subscribe(EventHealthCheckFailed, func(event LifecycleEvent) {
    log.Printf("Health check failed for %s: %v", event.Plugin, event.Error)
    // Implement custom recovery logic
})
```

### Batch Operations

```go
// Start all plugins respecting dependencies
err := lm.StartAll()
if err != nil {
    log.Fatalf("Failed to start all plugins: %v", err)
}

// Stop all plugins in reverse dependency order
err = lm.StopAll()
if err != nil {
    log.Fatalf("Failed to stop all plugins: %v", err)
}

// Graceful shutdown with timeout
err = elm.GracefulShutdown()
if err != nil {
    log.Fatalf("Graceful shutdown failed: %v", err)
}
```

## Configuration

### Lifecycle Configuration Options

```go
type LifecycleConfig struct {
    // Timeout configurations
    InitTimeout     time.Duration // Default: 30s
    StartTimeout    time.Duration // Default: 60s
    StopTimeout     time.Duration // Default: 30s
    DestroyTimeout  time.Duration // Default: 10s
    HealthTimeout   time.Duration // Default: 5s

    // Health check configurations
    HealthInterval    time.Duration // Default: 30s
    HealthMaxFailures int           // Default: 3

    // Shutdown configurations
    GracefulShutdownTimeout time.Duration // Default: 30s
    ForceKillTimeout        time.Duration // Default: 5s

    // Resource limits
    MaxMemoryMB     int64   // Default: 1024 (1GB)
    MaxCPUPercent   float64 // Default: 80.0
    MaxFileHandles  int     // Default: 1000
    MaxConnections  int     // Default: 100

    // Event configurations
    EnableEvents    bool // Default: true
    EventBufferSize int  // Default: 1000
    EventWorkers    int  // Default: 4
    AsyncEvents     bool // Default: true
}
```

## Events

### Available Lifecycle Events

- `EventBeforeInit` - Fired before plugin initialization
- `EventAfterInit` - Fired after successful initialization
- `EventInitFailed` - Fired when initialization fails
- `EventBeforeStart` - Fired before plugin start
- `EventAfterStart` - Fired after successful start
- `EventStartFailed` - Fired when start fails
- `EventBeforeStop` - Fired before plugin stop
- `EventAfterStop` - Fired after successful stop
- `EventStopFailed` - Fired when stop fails
- `EventBeforeDestroy` - Fired before plugin destruction
- `EventAfterDestroy` - Fired after successful destruction
- `EventDestroyFailed` - Fired when destruction fails
- `EventHealthCheckPassed` - Fired when health check passes
- `EventHealthCheckFailed` - Fired when health check fails
- `EventStateTransition` - Fired on any state transition
- `EventResourceAllocated` - Fired when resources are allocated
- `EventResourceReleased` - Fired when resources are released
- `EventRecoveryStarted` - Fired when recovery begins
- `EventRecoveryCompleted` - Fired when recovery completes
- `EventRecoveryFailed` - Fired when recovery fails

### Event Subscription

```go
// Subscribe to specific event type
bus.Subscribe(EventBeforeStart, func(event LifecycleEvent) {
    // Handle event
})

// Subscribe to all events
bus.SubscribeAll(func(event LifecycleEvent) {
    // Handle any event
    switch event.Type {
    case EventBeforeStart:
        // ...
    case EventHealthCheckFailed:
        // ...
    }
})
```

## Error Handling

### Circuit Breaker

The system includes circuit breaker functionality to prevent cascading failures:

```go
// Circuit breaker states
- CircuitClosed   // Normal operation
- CircuitOpen     // Blocking all calls
- CircuitHalfOpen // Limited calls for testing

// Circuit breaker opens after 5 consecutive failures by default
// Resets after 30 seconds of no failures
```

### Recovery Strategies

```go
// Available recovery strategies
RecoveryStrategyRestart // Restart the plugin
RecoveryStrategyDisable // Disable the plugin
RecoveryStrategyAlert   // Alert about the error
RecoveryStrategyIgnore  // Ignore the error

// Set custom recovery strategy
errorHandler.SetRecoveryStrategy(ErrorTypeHealth, RecoveryStrategyRestart)
```

### Retry Policy

```go
// Configure retry policy
policy := RetryPolicy{
    MaxAttempts:       3,
    InitialDelay:      100 * time.Millisecond,
    MaxDelay:          5 * time.Second,
    BackoffMultiplier: 2.0,
}
errorHandler.SetRetryPolicy(policy)
```

## Monitoring

### Get Statistics

```go
// Get lifecycle statistics
stats := elm.GetEnhancedStats()

// Contains:
// - Resource usage per plugin
// - Hook counts
// - Event handler counts
// - Health check status
// - State transition history
// - Error counts
// - Circuit breaker states
```

### Metrics

The system tracks:
- Plugin start/stop counts
- State transition counts
- Error counts by type
- Resource usage over time
- Health check success rates
- Average operation durations

## Best Practices

1. **Always use timeouts**: Configure appropriate timeouts for all operations
2. **Register cleanup hooks**: Use before/after stop hooks for graceful cleanup
3. **Monitor resources**: Set appropriate resource limits and monitor usage
4. **Handle events asynchronously**: Use async events for better performance
5. **Implement health checks**: Ensure plugins implement proper health checking
6. **Use validation hooks**: Validate operations before execution
7. **Configure recovery strategies**: Set appropriate recovery for different error types
8. **Track metrics**: Monitor lifecycle metrics for operational insights

## Thread Safety

All lifecycle management operations are thread-safe:
- State transitions are synchronized
- Resource tracking uses read/write locks
- Event publishing is thread-safe
- Hook execution is synchronized

## Testing

The lifecycle management system is extensively tested with:
- 84.4% code coverage
- Unit tests for all components
- Integration tests for workflows
- Concurrent operation tests
- Timeout and error scenario tests

## Migration Guide

For existing plugins using the basic lifecycle manager:

1. Replace `NewLifecycleManager` with `NewEnhancedLifecycleManager`
2. Add lifecycle configuration
3. Subscribe to relevant events
4. Register appropriate hooks
5. Monitor resource usage
6. Update error handling strategies

## Troubleshooting

### Common Issues

1. **Plugin won't start**
   - Check dependencies are active
   - Verify circuit breaker is not open
   - Check resource limits
   - Review validation hooks

2. **Plugin keeps failing**
   - Check health check configuration
   - Review error logs
   - Adjust recovery strategy
   - Increase resource limits if needed

3. **Timeouts occurring**
   - Increase timeout values in config
   - Check plugin startup time
   - Review network connectivity
   - Check system resources

4. **Resource limits exceeded**
   - Increase limits in configuration
   - Optimize plugin resource usage
   - Check for resource leaks
   - Monitor usage patterns

## Performance Considerations

- Event processing: Use async mode for high-throughput scenarios
- Hook execution: Keep hooks lightweight and fast
- Health checks: Configure appropriate intervals to avoid overhead
- Resource tracking: Updates are lightweight but frequent polling should be avoided

## Future Enhancements

Planned improvements include:
- Dynamic resource limit adjustment
- Plugin dependency graph visualization
- Automatic performance profiling
- Enhanced recovery strategies
- Distributed plugin management
- Plugin versioning support

## API Reference

See code documentation for detailed API reference:
- `lifecycle.go` - Base lifecycle management
- `lifecycle_enhanced.go` - Enhanced features
- `lifecycle_events.go` - Event system
- `state.go` - State machine
- `types.go` - Type definitions

## Support

For issues or questions:
1. Check this documentation
2. Review test cases for examples
3. Check error messages and logs
4. File an issue with reproduction steps

---

## Recent Updates (PR #200)

### Enhanced Lifecycle Features

PR #200 added comprehensive lifecycle enhancements:

#### Event System Integration
- Full integration with new plugin event system
- Event dispatcher with async publishing
- Event filtering for selective subscriptions
- Buffer management with overflow protection
- Worker pools for concurrent event processing

See [plugins/events/README.md](../../plugins/events/README.md) for event system documentation.

#### Enhanced Testing
- New lifecycle test suites added
- Integration tests for enhanced features
- Additional test coverage for error scenarios
- Performance benchmarking for lifecycle operations

See [plugins/testing/README.md](../../plugins/testing/README.md) for testing framework documentation.

#### Hot Reload Support
- Lifecycle management during hot reload operations
- State preservation across plugin reloads
- Event publishing for reload lifecycle events
- Health verification after reload

See [plugins/reload/README.md](../../plugins/reload/README.md) for hot reload documentation.

#### Quality Improvements
- All errcheck warnings resolved
- Proper error logging throughout lifecycle operations
- Improved error handling in cleanup code paths
- Enhanced test coverage for edge cases

### Breaking Changes

None - all enhancements are backward compatible with existing lifecycle management code.

### Migration Notes

To use the new enhanced features:

1. **Event System**: Subscribe to lifecycle events for monitoring
   ```go
   elm.eventBus.Subscribe("plugin.*", handler)
   ```

2. **Hot Reload**: Use HotReloadManager for zero-downtime updates
   ```go
   hrm.ReloadPlugin(pluginName)
   ```

3. **Testing**: Use new testing framework for comprehensive plugin tests
   ```go
   framework.NewHarness(plugin)
   ```

---

**Last Updated**: November 2, 2025
**PR #200**: Enhanced lifecycle management with events, testing, and hot reload
**Status**: ✅ Production Ready