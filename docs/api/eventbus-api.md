# EventBus API Reference

**Status**: ✅ Complete | **Last Updated**: November 10, 2025

## Overview

The EventBus API provides a thread-safe publish-subscribe (pub/sub) event system for GoMeta modules. It enables decoupled communication between modules without direct dependencies.

This document covers:

- **EventBus**: Thread-safe event pub/sub with async dispatch
- **Event**: Event structure with metadata
- **EventHandler**: Handler function type
- **Metrics**: Event bus statistics and monitoring
- **Patterns**: Common usage patterns

All EventBus operations are thread-safe and optimized for concurrent access.

---

## Table of Contents

- [EventBus](#eventbus)
- [Event Structure](#event-structure)
- [Subscribe](#subscribe)
- [Publish](#publish)
- [PublishSync](#publishsync)
- [Metrics](#metrics)
- [Configuration](#configuration)
- [Best Practices](#best-practices)
- [Examples](#examples)
- [Troubleshooting](#troubleshooting)

---

## EventBus

The `EventBus` type manages event publishing and subscription with thread-safe operations.

### Type Definition

```go
type EventBus struct {
    subscribers map[string][]EventHandler
    mu          sync.RWMutex
    logger      *slog.Logger
    timeout     time.Duration
    metrics     *EventBusMetrics
}
```

---

### Constructor

#### NewEventBus

```go
func NewEventBus(logger *slog.Logger) *EventBus
```

Creates a new event bus instance with default 5-second handler timeout.

**Parameters**:
- `logger *slog.Logger` - Structured logger

**Returns**: `*EventBus` - Configured event bus

**Example**:
```go
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
bus := events.NewEventBus(logger)
```

**Default Settings**:
- Handler timeout: 5 seconds
- No handlers registered
- Metrics enabled

---

## Event Structure

### Event Type

```go
type Event struct {
    Name      string      // Event identifier (e.g., "parser.complete")
    Timestamp time.Time   // When the event was created
    Source    string      // Module that published the event
    Data      interface{} // Arbitrary payload data
}
```

**Fields**:
- `Name` - Event type identifier
- `Timestamp` - Creation time (auto-set on publish)
- `Source` - Publishing module name
- `Data` - Event payload (any type)

**Example**:
```go
event := Event{
    Name:      "parser.complete",
    Timestamp: time.Now(),
    Source:    "parser",
    Data:      parsedStructs,
}
```

---

### EventHandler Type

```go
type EventHandler func(Event)
```

Function type for event handlers. Handlers are called asynchronously with panic recovery.

**Example**:
```go
handler := func(event Event) {
    fmt.Printf("received %s from %s\n", event.Name, event.Source)
}
```

---

## Subscribe

```go
func (eb *EventBus) Subscribe(eventName string, handler EventHandler)
```

Registers a handler for specific events. Multiple handlers per event are supported.

**Parameters**:
- `eventName string` - Event type to listen for
- `handler EventHandler` - Function to call when event published

**Thread Safety**: Uses write lock during registration

**Example**:
```go
// Subscribe to parser completion
bus.Subscribe("parser.complete", func(event Event) {
    structs := event.Data.([]StructDef)
    fmt.Printf("parser found %d structs\n", len(structs))
})

// Multiple handlers for same event
bus.Subscribe("parser.complete", func(event Event) {
    logMetrics(event)
})
```

**Handler Execution**:
- Handlers execute in subscription order
- Each handler runs in separate goroutine
- Handlers have panic recovery
- Handlers have timeout protection (default 5s)

**Nil Handler**: Warning logged, subscription ignored

---

## Publish

```go
func (eb *EventBus) Publish(eventName string, source string, data interface{})
```

Dispatches an event to all registered handlers asynchronously (non-blocking).

**Parameters**:
- `eventName string` - Event type
- `source string` - Publishing module name
- `data interface{}` - Event payload (any type)

**Returns**: Immediately (handlers run in goroutines)

**Example**:
```go
// Publish parser completion
bus.Publish("parser.complete", "parser", parsedStructs)

// Publish with structured data
bus.Publish("module.error", "generator", map[string]interface{}{
    "error":   err.Error(),
    "file":    filename,
    "line":    lineNum,
})
```

**Behavior**:
1. Creates Event with current timestamp
2. Updates publish metrics
3. Gets handlers snapshot (read lock)
4. Copies handlers to avoid lock during dispatch
5. Launches goroutine for each handler
6. Returns immediately

**No Subscribers**: Debug message logged, no error

**Empty Name/Source**: Warning logged, continues

---

## PublishSync

```go
func (eb *EventBus) PublishSync(eventName string, source string, data interface{})
```

Dispatches an event to all registered handlers synchronously. Waits for all handlers to complete before returning.

**Parameters**:
- `eventName string` - Event type
- `source string` - Publishing module name
- `data interface{}` - Event payload

**Returns**: After all handlers complete (or timeout)

**Example**:
```go
// Publish and wait for all handlers
bus.PublishSync("critical.event", "module", data)
// All handlers have completed (or timed out)
```

**Use Cases**:
- Testing (deterministic execution order)
- Critical events that must complete before continuing
- Shutdown events

**Performance**: Slower than Publish() - use only when needed

---

## Metrics

### EventBusMetrics Type

```go
type EventBusMetrics struct {
    PublishCount atomic.Int64  // Total events published
    DeliverCount atomic.Int64  // Total handler invocations
    ErrorCount   atomic.Int64  // Total handler panics
    TimeoutCount atomic.Int64  // Total handler timeouts
}
```

All counters use atomic operations for thread-safety.

---

### GetMetrics

```go
func (eb *EventBus) GetMetrics() (published, delivered, errors, timeouts int64)
```

Returns a snapshot of current metrics.

**Returns**: Four int64 values (published, delivered, errors, timeouts)

**Example**:
```go
published, delivered, errors, timeouts := bus.GetMetrics()
fmt.Printf("Published: %d, Delivered: %d, Errors: %d, Timeouts: %d\n",
    published, delivered, errors, timeouts)
```

**Use Cases**:
- Monitoring event bus health
- Debugging event flow
- Performance analysis

---

## Configuration

### SetTimeout

```go
func (eb *EventBus) SetTimeout(d time.Duration)
```

Configures the handler execution timeout. Affects all future handler invocations.

**Parameters**:
- `d time.Duration` - Handler timeout

**Default**: 5 seconds

**Example**:
```go
// Increase timeout for slow handlers
bus.SetTimeout(30 * time.Second)

// Decrease for fast-fail
bus.SetTimeout(1 * time.Second)
```

**Effect**: Handlers exceeding timeout are logged as warnings but continue running (Go goroutines can't be force-killed safely).

---

### Clear

```go
func (eb *EventBus) Clear()
```

Removes all event handlers and resets metrics. Useful for testing.

**Warning**: Not recommended for production use.

**Example**:
```go
// In test cleanup
func TestCleanup(t *testing.T) {
    bus.Clear()
}
```

---

## Best Practices

### Event Naming

1. **Use dot-notation**: `"module.event"` format
2. **Lowercase**: `"parser.complete"` not `"Parser.Complete"`
3. **Past tense for completion**: `"parser.complete"` not `"parser.completing"`
4. **Present for ongoing**: `"data.processing"` for continuous events

**Examples**:
```go
// Good
"parser.complete"
"generator.error"
"module.initialized"
"data.validated"

// Avoid
"ParseComplete"
"gen_err"
"module_init"
```

---

### Handler Design

1. **Keep handlers fast**: Avoid long-running operations
2. **Don't panic**: Use error handling instead
3. **Don't block**: Use goroutines for slow operations
4. **Idempotent**: Handlers may be called multiple times
5. **Stateless**: Don't rely on handler execution order

**Example**:
```go
// GOOD - fast, safe handler
bus.Subscribe("event", func(event Event) {
    log.Info("event received", "name", event.Name)
})

// AVOID - slow, blocking handler
bus.Subscribe("event", func(event Event) {
    time.Sleep(10 * time.Second)  // Blocks goroutine
    doSlowOperation()
})

// BETTER - async for slow operations
bus.Subscribe("event", func(event Event) {
    go doSlowOperationAsync(event.Data)
})
```

---

### Error Handling

1. **Handlers that panic**: Logged and recovered automatically
2. **Handlers that timeout**: Logged as warning, continue running
3. **Return errors**: Can't return errors from handlers (use logging)

**Example**:
```go
bus.Subscribe("event", func(event Event) {
    defer func() {
        if r := recover(); r != nil {
            log.Error("handler panic", "panic", r)
        }
    }()

    // Your logic
})
```

---

### Performance

1. **Publish() is non-blocking**: Returns immediately
2. **PublishSync() blocks**: Use sparingly
3. **Handler parallelism**: All handlers run in parallel
4. **Metrics are atomic**: No performance overhead

---

## Examples

### Example 1: Module Communication

```go
// Parser publishes completion event
func (p *Parser) Process(ctx *Context) error {
    structs, err := p.parseFiles()
    if err != nil {
        return err
    }

    // Store results
    ctx.Set("parser.output", structs)

    // Publish event
    ctx.EventBus.Publish("parser.complete", "parser", structs)

    return nil
}

// Generator subscribes to parser events
func (g *Generator) Init(ctx *Context) error {
    ctx.EventBus.Subscribe("parser.complete", func(event Event) {
        structs := event.Data.([]StructDef)
        ctx.Logger.Info("received parsed structs", "count", len(structs))
    })

    return nil
}
```

---

### Example 2: Metrics Collection

```go
type MetricsCollector struct {
    totalEvents int64
}

func (m *MetricsCollector) Init(ctx *Context) error {
    // Subscribe to all completion events
    events := []string{
        "parser.complete",
        "generator.complete",
        "builder.complete",
    }

    for _, eventName := range events {
        ctx.EventBus.Subscribe(eventName, func(event Event) {
            atomic.AddInt64(&m.totalEvents, 1)
            ctx.Logger.Info("event captured",
                "event", event.Name,
                "source", event.Source,
                "total", atomic.LoadInt64(&m.totalEvents))
        })
    }

    return nil
}
```

---

### Example 3: Error Broadcasting

```go
func (m *MyModule) Process(ctx *Context) error {
    result, err := m.process()
    if err != nil {
        // Broadcast error to all interested modules
        ctx.EventBus.Publish("module.error", "mymodule", map[string]interface{}{
            "module": "mymodule",
            "error":  err.Error(),
            "time":   time.Now(),
        })
        return err
    }

    return nil
}

// Error logger subscribes to all errors
func (l *ErrorLogger) Init(ctx *Context) error {
    ctx.EventBus.Subscribe("module.error", func(event Event) {
        errorData := event.Data.(map[string]interface{})
        l.logError(errorData)
    })

    return nil
}
```

---

### Example 4: Progress Tracking

```go
type ProgressTracker struct {
    mu       sync.Mutex
    progress map[string]bool
}

func (p *ProgressTracker) Init(ctx *Context) error {
    p.progress = make(map[string]bool)

    // Track completion of each phase
    phases := []string{"parse", "validate", "generate", "build"}

    for _, phase := range phases {
        eventName := phase + ".complete"
        ctx.EventBus.Subscribe(eventName, func(event Event) {
            p.mu.Lock()
            p.progress[phase] = true
            completed := len(p.progress)
            total := len(phases)
            p.mu.Unlock()

            ctx.Logger.Info("progress update",
                "phase", phase,
                "completed", completed,
                "total", total,
                "percent", (completed*100)/total)
        })
    }

    return nil
}
```

---

### Example 5: Synchronous Critical Events

```go
func (m *MyModule) Shutdown(ctx *Context) error {
    // Publish shutdown event and wait for all handlers
    ctx.EventBus.PublishSync("module.shutdown", "mymodule", nil)

    // All shutdown handlers have completed
    ctx.Logger.Info("all shutdown handlers completed")

    return nil
}

// Handler for critical shutdown
func (d *Database) Init(ctx *Context) error {
    ctx.EventBus.Subscribe("module.shutdown", func(event Event) {
        // Flush database
        d.flush()
        ctx.Logger.Info("database flushed")
    })

    return nil
}
```

---

## Troubleshooting

### Problem: Handler Not Called

**Symptom**: Event published but handler doesn't execute

**Causes**:
1. Wrong event name (typo)
2. Handler registered after event published
3. Handler panicked and recovered

**Solution**:
```go
// Verify subscription
bus.Subscribe("parser.complete", func(event Event) {
    log.Info("handler called")  // Add logging
})

// Publish with correct name
bus.Publish("parser.complete", "parser", data)  // Match exactly

// Subscribe before publishing
bus.Subscribe("event", handler)
bus.Publish("event", "source", data)  // Handler will be called
```

---

### Problem: Handler Timeout

**Symptom**: Warning logged about handler timeout

**Cause**: Handler execution exceeds timeout (default 5s)

**Solution**:
```go
// Option 1: Increase timeout
bus.SetTimeout(30 * time.Second)

// Option 2: Make handler faster
bus.Subscribe("event", func(event Event) {
    // Move slow work to goroutine
    go processSlowly(event.Data)
})

// Option 3: Use async processing
bus.Subscribe("event", func(event Event) {
    select {
    case workQueue <- event.Data:
        // Queued for async processing
    default:
        log.Warn("work queue full")
    }
})
```

---

### Problem: Handler Panic

**Symptom**: Error logged about handler panic

**Cause**: Handler code panicked

**Solution**:
```go
// Panic is auto-recovered, but fix the handler
bus.Subscribe("event", func(event Event) {
    // Add nil checks
    if event.Data == nil {
        log.Warn("nil event data")
        return
    }

    // Safe type assertion
    data, ok := event.Data.(MyType)
    if !ok {
        log.Error("wrong type", "expected", "MyType", "got", fmt.Sprintf("%T", event.Data))
        return
    }

    // Your logic
})
```

---

### Problem: Events Not Ordered

**Symptom**: Events arrive in unexpected order

**Cause**: Async dispatch - handlers run in parallel

**Solution**:
```go
// Use PublishSync for ordered events
bus.PublishSync("event1", "source", data1)
bus.PublishSync("event2", "source", data2)
// event1 handlers complete before event2

// Or use channels for ordering
eventChan := make(chan Event, 100)
bus.Subscribe("event", func(event Event) {
    eventChan <- event
})

go func() {
    for event := range eventChan {
        processInOrder(event)
    }
}()
```

---

### Problem: Memory Leak

**Symptom**: Memory usage grows with events

**Cause**: Long-running handlers not completing

**Solution**:
```go
// Add timeout to handlers
bus.Subscribe("event", func(event Event) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    processWithContext(ctx, event.Data)
})

// Monitor metrics
published, delivered, errors, timeouts := bus.GetMetrics()
if delivered < published {
    log.Warn("handlers falling behind",
        "published", published,
        "delivered", delivered,
        "backlog", published-delivered)
}
```

---

## Performance Characteristics

### Publish Performance

- **Publish()**: O(n) where n = number of subscribers
- **Non-blocking**: Returns immediately
- **Goroutines**: One per handler
- **Memory**: Event copied for each handler

### Subscribe Performance

- **O(1)**: Append to slice
- **Write lock**: Brief contention

### Metrics Performance

- **Atomic operations**: No mutex overhead
- **Read metrics**: Lock-free

### Memory Usage

- **Per event**: ~100 bytes base + data size
- **Per subscriber**: ~8 bytes (function pointer)
- **Per publish**: n × event size (n = subscribers)

---

## Related Documents

- [Context API Reference](context-api.md)
- [Module API Reference](module-api.md)
- [Core API Reference](core-api.md)

---

**API Summary Table**

| Method | Thread-Safe | Blocking | Returns |
|--------|-------------|----------|---------|
| `NewEventBus(logger)` | N/A | No | `*EventBus` |
| `Subscribe(name, handler)` | ✅ | No | void |
| `Publish(name, src, data)` | ✅ | No | void |
| `PublishSync(name, src, data)` | ✅ | Yes | void |
| `SetTimeout(duration)` | ✅ | No | void |
| `GetMetrics()` | ✅ | No | `(int64, int64, int64, int64)` |
| `Clear()` | ✅ | No | void |

---

**Last Updated**: November 10, 2025
**Version**: 1.0
**Status**: Complete
