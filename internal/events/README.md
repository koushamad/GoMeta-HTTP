# internal/events

Event bus package for pub/sub communication between GoMeta modules.

## Package Overview

The events package provides:
- **EventBus**: Thread-safe publish/subscribe event system
- **Event**: Structured event with metadata (name, timestamp, source, data)
- **Async Publishing**: Non-blocking event delivery
- **Panic Recovery**: Automatic handler panic recovery and logging
- **Timeout Protection**: Configurable handler execution timeouts
- **Metrics**: Atomic counters for publish/deliver/error/timeout tracking
- **95.7% Test Coverage**: Comprehensive test suite with race detection

## Installation

```go
import "github.com/kousha/gometa/internal/events"
```

## Quick Start

### Basic Usage

```go
// Create event bus
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
eb := events.NewEventBus(logger)

// Subscribe to events
eb.Subscribe("user.created", func(e events.Event) {
    user := e.Data.(User)
    log.Printf("User created: %s", user.Name)
})

// Publish events
eb.Publish("user.created", "user-service", userData)
```

### Async Publishing

```go
// Non-blocking event delivery
eb.PublishAsync("order.placed", "order-service", orderData)

// Handlers run in separate goroutines
// Main thread continues immediately
```

### Multiple Handlers

```go
// Multiple handlers for same event
eb.Subscribe("payment.processed", notifyUser)
eb.Subscribe("payment.processed", updateInventory)
eb.Subscribe("payment.processed", sendReceipt)

// All handlers execute in subscription order
eb.Publish("payment.processed", "payment-service", paymentData)
```

## API Reference

### Types

#### Event

Represents a published event with metadata.

```go
type Event struct {
    Name      string      // Event identifier (e.g., "after.parse")
    Timestamp time.Time   // When the event was created
    Source    string      // Module or component that published the event
    Data      interface{} // Arbitrary payload data
}
```

#### EventHandler

Function signature for event handlers.

```go
type EventHandler func(Event)
```

#### EventBus

Main event bus managing subscriptions and publications.

```go
type EventBus struct {
    subscribers map[string][]EventHandler
    mu          sync.RWMutex
    logger      *slog.Logger
    timeout     time.Duration
    metrics     *EventBusMetrics
}
```

#### EventBusMetrics

Atomic metrics counters for monitoring.

```go
type EventBusMetrics struct {
    PublishCount atomic.Int64 // Total events published
    DeliverCount atomic.Int64 // Total handler invocations
    ErrorCount   atomic.Int64 // Total handler panics
    TimeoutCount atomic.Int64 // Total handler timeouts
}
```

### Functions

#### NewEventBus

```go
func NewEventBus(logger *slog.Logger) *EventBus
```

Creates a new event bus with default 5-second handler timeout.

**Example:**
```go
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
eb := events.NewEventBus(logger)
```

#### Subscribe

```go
func (eb *EventBus) Subscribe(eventName string, handler EventHandler)
```

Registers a handler for specific events. Multiple handlers per event are supported.

**Parameters:**
- `eventName`: Event identifier to subscribe to
- `handler`: Function to call when event is published

**Example:**
```go
eb.Subscribe("user.login", func(e events.Event) {
    user := e.Data.(User)
    fmt.Printf("User %s logged in at %v\n", user.Name, e.Timestamp)
})
```

**Notes:**
- Handlers execute in subscription order
- Thread-safe for concurrent subscriptions
- Multiple handlers can subscribe to same event

#### Publish

```go
func (eb *EventBus) Publish(eventName string, source string, data interface{})
```

Publishes an event synchronously to all registered handlers.

**Parameters:**
- `eventName`: Event identifier
- `source`: Module or component publishing the event
- `data`: Arbitrary payload data

**Example:**
```go
eb.Publish("order.created", "order-service", Order{
    ID:     "12345",
    Amount: 99.99,
})
```

**Features:**
- Synchronous delivery (blocks until all handlers complete)
- Handlers execute in subscription order
- Automatic panic recovery
- Timeout protection

#### PublishAsync

```go
func (eb *EventBus) PublishAsync(eventName string, source string, data interface{})
```

Publishes an event asynchronously. Each handler runs in its own goroutine.

**Example:**
```go
// Non-blocking - returns immediately
eb.PublishAsync("email.send", "notification-service", emailData)

// Main thread continues while handlers execute
processNextRequest()
```

**Use Cases:**
- Non-critical notifications
- Long-running handlers
- High-throughput scenarios

#### SetTimeout

```go
func (eb *EventBus) SetTimeout(timeout time.Duration)
```

Configures the handler execution timeout.

**Example:**
```go
// Set 10-second timeout for slow handlers
eb.SetTimeout(10 * time.Second)

// Handlers exceeding timeout are logged and counted
```

**Default:** 5 seconds

#### GetMetrics

```go
func (eb *EventBus) GetMetrics() EventBusMetrics
```

Returns a copy of current metrics.

**Example:**
```go
metrics := eb.GetMetrics()
fmt.Printf("Published: %d, Delivered: %d, Errors: %d, Timeouts: %d\n",
    metrics.PublishCount.Load(),
    metrics.DeliverCount.Load(),
    metrics.ErrorCount.Load(),
    metrics.TimeoutCount.Load())
```

#### Reset

```go
func (eb *EventBus) Reset()
```

Clears all subscriptions and resets metrics. Useful for testing.

**Example:**
```go
func TestMyHandler(t *testing.T) {
    eb := events.NewEventBus(logger)
    defer eb.Reset() // Clean up after test

    // Test code...
}
```

## Advanced Usage

### Panic Recovery

Handlers that panic are automatically recovered:

```go
eb.Subscribe("risky.operation", func(e events.Event) {
    panic("oops!") // Recovered automatically
})

eb.Publish("risky.operation", "source", nil)
// Other handlers still execute
// Panic is logged, error count incremented
```

### Timeout Handling

Long-running handlers are automatically timed out:

```go
eb.SetTimeout(100 * time.Millisecond)

eb.Subscribe("slow.task", func(e events.Event) {
    time.Sleep(500 * time.Millisecond) // Exceeds timeout
})

eb.Publish("slow.task", "source", nil)
// Handler is cancelled after timeout
// Timeout count incremented
```

### Event Ordering

Handlers execute in subscription order:

```go
order := []int{}

eb.Subscribe("test", func(e events.Event) { order = append(order, 1) })
eb.Subscribe("test", func(e events.Event) { order = append(order, 2) })
eb.Subscribe("test", func(e events.Event) { order = append(order, 3) })

eb.Publish("test", "source", nil)
// order == [1, 2, 3]
```

### Concurrent Publishing

Safe for concurrent use:

```go
var wg sync.WaitGroup

for i := 0; i < 100; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        eb.Publish("concurrent.event", "source", id)
    }(i)
}

wg.Wait()
```

### Type-Safe Event Data

Use type assertions for payload data:

```go
type UserLoginEvent struct {
    UserID    string
    IPAddress string
    Timestamp time.Time
}

eb.Subscribe("user.login", func(e events.Event) {
    data, ok := e.Data.(UserLoginEvent)
    if !ok {
        log.Error("Invalid event data type")
        return
    }

    fmt.Printf("User %s logged in from %s\n", data.UserID, data.IPAddress)
})

eb.Publish("user.login", "auth-service", UserLoginEvent{
    UserID:    "user123",
    IPAddress: "192.168.1.1",
    Timestamp: time.Now(),
})
```

## Testing

### Unit Tests

```bash
# Run tests
go test ./internal/events/...

# With coverage
go test -cover ./internal/events/...

# With race detection
go test -race ./internal/events/...

# Verbose output
go test -v ./internal/events/...
```

### Coverage

Current coverage: **95.7%**

Test suite includes:
- Basic publish/subscribe operations
- Multiple handlers per event
- Async publishing
- Panic recovery
- Timeout handling
- Concurrent access
- Event ordering
- Metrics tracking
- Reset functionality

### Example Test

```go
func TestEventBus(t *testing.T) {
    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    eb := events.NewEventBus(logger)

    var received events.Event
    eb.Subscribe("test.event", func(e events.Event) {
        received = e
    })

    eb.Publish("test.event", "test-source", "test-data")

    if received.Name != "test.event" {
        t.Errorf("Expected 'test.event', got '%s'", received.Name)
    }
}
```

## Performance

### Benchmarks

```bash
go test -bench=. ./internal/events/...
```

### Time Complexity

| Operation | Complexity | Notes |
|-----------|------------|-------|
| Subscribe | O(1) | Append to slice |
| Publish | O(H) | H = number of handlers |
| PublishAsync | O(H) | H = number of handlers (concurrent) |

### Memory

- Minimal overhead per event
- Handler slices grow dynamically
- Metrics use atomic operations (no locks)

## Best Practices

### 1. Use Descriptive Event Names

```go
// Good: Clear, hierarchical names
eb.Publish("user.created", source, data)
eb.Publish("order.payment.processed", source, data)

// Avoid: Generic names
eb.Publish("event1", source, data)
```

### 2. Include Source Information

```go
// Good: Identifies event origin
eb.Publish("error.occurred", "database-module", error)

// Avoid: Generic source
eb.Publish("error.occurred", "unknown", error)
```

### 3. Use Async for Non-Critical Events

```go
// Non-critical: Use async
eb.PublishAsync("metrics.collected", source, metrics)

// Critical: Use sync
eb.Publish("transaction.committed", source, txData)
```

### 4. Handle Panics Gracefully

```go
eb.Subscribe("risky.op", func(e events.Event) {
    defer func() {
        if r := recover(); r != nil {
            // Already logged by EventBus, but add custom logic
            customRecovery(r)
        }
    }()

    riskyOperation()
})
```

### 5. Monitor Metrics

```go
// Periodically check metrics
go func() {
    ticker := time.NewTicker(1 * time.Minute)
    for range ticker.C {
        metrics := eb.GetMetrics()
        if metrics.ErrorCount.Load() > 100 {
            alert("High event bus error rate")
        }
    }
}()
```

## Migration from core/eventbus

If migrating from `core.EventBus`:

```go
// Old (core package)
import "github.com/kousha/gometa/core"

ctx := core.NewContext(config, logger)
ctx.EventBus.Publish("event", "source", data)

// New (internal/events) - but core still works!
import "github.com/kousha/gometa/internal/events"

// Type aliases in core mean no code changes needed
// ctx.EventBus is still *events.EventBus via alias
```

**Backward Compatibility:** 100% - all existing code continues to work.

## Dependencies

- Standard library only
- `log/slog` for structured logging
- `sync` and `sync/atomic` for concurrency
- No external dependencies

## License

Part of GoMeta-HTTP project.

## Contributing

See main project CONTRIBUTING.md for guidelines.

---

**Package**: internal/events
**Version**: 1.0.0
**Coverage**: 95.7%
**Test Count**: 20 unit tests
**Last Updated**: 2025-11-07

Part of Phase 1: Core Foundation Refactoring.
