# Context API Reference

**Status**: ✅ Complete | **Last Updated**: November 10, 2025

## Overview

The Context API provides thread-safe shared state management for GoMeta modules. It enables modules to communicate, share data, and coordinate throughout the code generation pipeline.

This document covers:

- **Context**: Thread-safe key-value storage with typed access
- **Transaction**: MVCC-based atomic updates with commit/rollback
- **Typed Keys**: Type-safe generic keys for compile-time safety
- **EventBus Integration**: Pub/sub event communication
- **Standard Context Integration**: Go context.Context compatibility

All Context operations are thread-safe and optimized for concurrent access using RWMutex.

---

## Table of Contents

- [Context](#context)
  - [Constructor](#constructor)
  - [Data Storage Methods](#data-storage-methods)
  - [Typed Getters](#typed-getters)
  - [Correlation ID](#correlation-id)
  - [Standard Context Integration](#standard-context-integration)
- [Transaction](#transaction)
  - [Transaction Constructor](#transaction-constructor)
  - [Transaction Methods](#transaction-methods)
  - [Transaction Patterns](#transaction-patterns)
- [Typed Keys](#typed-keys)
  - [Key Constructor](#key-constructor)
  - [Type-Safe Operations](#type-safe-operations)
- [Best Practices](#best-practices)
- [Examples](#examples)
- [Troubleshooting](#troubleshooting)

---

## Context

The `Context` type provides thread-safe shared state for GoMeta modules. It stores key-value data, integrates with Config/Logger/EventBus, and embeds the standard library `context.Context` for trace correlation.

### Type Definition

```go
type Context struct {
    context.Context          // Embedded stdlib context
    Data     map[string]interface{}  // Key-value storage
    Config   *config.Config          // Application configuration
    Logger   *slog.Logger            // Structured logger
    EventBus *events.EventBus        // Event pub/sub system
}
```

**Fields**:
- `Data` - Exported for backward compatibility with core.Context
- `Config` - Read-only configuration (do not modify)
- `Logger` - Thread-safe structured logger
- `EventBus` - Thread-safe event bus
- `Context` - Embedded stdlib context for trace/cancellation

---

### Constructor

#### NewContext

```go
func NewContext(cfg *config.Config, logger *slog.Logger) *Context
```

Creates a new Context instance with the provided configuration and logger.

**Initialization**:
- Embedded stdlib context (context.Background())
- Empty Data map for key-value storage
- Provided Config for application settings
- Provided Logger for structured logging
- New EventBus for pub/sub communication
- Unique correlation ID for request tracking

**Parameters**:
- `cfg *config.Config` - Configuration (panics if nil)
- `logger *slog.Logger` - Structured logger (panics if nil)

**Returns**: `*Context` - Initialized context

**Example**:
```go
cfg, _ := config.Load("gometa.yaml")
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
ctx := context.NewContext(cfg, logger)
```

**Panics**: If cfg or logger is nil (fail-fast for invalid initialization)

---

### Data Storage Methods

#### Set

```go
func (c *Context) Set(key string, value interface{})
```

Stores a value in the context with the given key. Thread-safe using write lock.

**Parameters**:
- `key string` - Context key (recommended format: "module.name")
- `value interface{}` - Value to store (any type)

**Example**:
```go
ctx.Set("parser.output", parsedStructs)
ctx.Set("module.count", 42)
ctx.Set("metrics.enabled", true)
```

**Naming Convention**: Use dot-notation: `"module.key"` for namespacing

---

#### Get

```go
func (c *Context) Get(key string) (interface{}, bool)
```

Retrieves a value from the context by key. Thread-safe using read lock.

**Returns**: `(value, true)` if exists, `(nil, false)` if not found

**Example**:
```go
data, ok := ctx.Get("parser.output")
if !ok {
    return fmt.Errorf("parser output not found")
}
structs := data.([]StructDef)  // Type assertion required
```

**Thread Safety**: Multiple concurrent reads are optimized (RWMutex)

---

#### Has

```go
func (c *Context) Has(key string) bool
```

Checks if a key exists in the context. Thread-safe.

**Returns**: `true` if key exists, `false` otherwise

**Example**:
```go
if ctx.Has("parser.output") {
    // Process the output
}
```

---

#### Delete

```go
func (c *Context) Delete(key string)
```

Removes a key from the context. Thread-safe. Deleting a non-existent key is a no-op.

**Example**:
```go
ctx.Delete("temp.data")
```

**Use Case**: Clean up temporary data after processing

---

#### MustGet

```go
func (c *Context) MustGet(key string) interface{}
```

Retrieves a value or panics if not found. Use for required keys.

**Returns**: Value (panics if not found)

**Example**:
```go
config := ctx.MustGet("app.config").(*Config)
```

**Warning**: Only use when key is guaranteed to exist (e.g., after validation)

---

### Typed Getters

Context provides typed getter methods that return specific types, eliminating the need for type assertions.

#### GetString

```go
func (c *Context) GetString(key string) (string, bool)
```

Retrieves a string value.

**Returns**: `(value, true)` if found and is string, `("", false)` otherwise

**Example**:
```go
name, ok := ctx.GetString("project.name")
if !ok {
    name = "default"
}
```

---

#### GetInt

```go
func (c *Context) GetInt(key string) (int, bool)
```

Retrieves an int value.

**Returns**: `(value, true)` if found and is int, `(0, false)` otherwise

**Example**:
```go
count, ok := ctx.GetInt("item.count")
if !ok {
    count = 0
}
```

---

#### GetBool

```go
func (c *Context) GetBool(key string) (bool, bool)
```

Retrieves a bool value.

**Returns**: `(value, true)` if found and is bool, `(false, false)` otherwise

**Example**:
```go
enabled, ok := ctx.GetBool("feature.enabled")
if !ok {
    enabled = false
}
```

---

#### GetFloat64

```go
func (c *Context) GetFloat64(key string) (float64, bool)
```

Retrieves a float64 value.

**Returns**: `(value, true)` if found and is float64, `(0.0, false)` otherwise

**Example**:
```go
price, ok := ctx.GetFloat64("item.price")
if !ok {
    price = 0.0
}
```

---

#### GetStringSlice

```go
func (c *Context) GetStringSlice(key string) ([]string, bool)
```

Retrieves a []string value.

**Returns**: `(value, true)` if found and is []string, `(nil, false)` otherwise

**Example**:
```go
tags, ok := ctx.GetStringSlice("item.tags")
if !ok {
    tags = []string{}
}
```

---

#### GetStringMap

```go
func (c *Context) GetStringMap(key string) (map[string]interface{}, bool)
```

Retrieves a map[string]interface{} value.

**Returns**: `(value, true)` if found and is map, `(nil, false)` otherwise

**Example**:
```go
metadata, ok := ctx.GetStringMap("item.metadata")
if !ok {
    metadata = make(map[string]interface{})
}
```

---

### Correlation ID

Correlation IDs enable request tracing through the entire pipeline. The ID is automatically included in all log entries.

#### GetCorrelationID

```go
func (c *Context) GetCorrelationID() string
```

Returns the correlation ID for this context. Thread-safe.

**Returns**: UUID-like correlation ID (e.g., "a1b2c3d4-e5f6-7890-abcd-ef1234567890")

**Example**:
```go
correlationID := ctx.GetCorrelationID()
ctx.Logger.Info("processing request", "correlation_id", correlationID)
```

**Format**: 16-byte hex string formatted as 8-4-4-4-12 (32 characters)

---

#### SetCorrelationID

```go
func (c *Context) SetCorrelationID(id string)
```

Sets a custom correlation ID. Thread-safe. Updates the logger to include the new ID.

**Parameters**:
- `id string` - Correlation ID (empty string is ignored)

**Example**:
```go
// Propagate correlation ID from HTTP request
ctx.SetCorrelationID(r.Header.Get("X-Request-ID"))

// Or from message queue
ctx.SetCorrelationID(msg.Headers["correlation_id"])
```

**Use Case**: Propagating IDs from external systems

---

### Standard Context Integration

Context embeds `context.Context` for integration with Go's context propagation patterns including trace correlation, cancellation, and deadlines.

#### UpdateContext

```go
func (c *Context) UpdateContext(ctx context.Context)
```

Updates the embedded stdlib context. Thread-safe.

**Parameters**:
- `ctx context.Context` - New stdlib context

**Example**:
```go
traceCtx := observability.StartSpan(ctx, "operation")
ctx.UpdateContext(traceCtx)
// Now ctx embeds trace information
```

**Use Case**: Injecting trace context from observability systems

---

#### GetStdContext

```go
func (c *Context) GetStdContext() context.Context
```

Returns the embedded stdlib context. Thread-safe.

**Returns**: `context.Context` - Embedded context

**Example**:
```go
stdCtx := ctx.GetStdContext()
observability.TrackError(stdCtx, err)
```

**Use Case**: Passing to functions that expect stdlib context

---

#### WithCancel

```go
func (c *Context) WithCancel() (*Context, context.CancelFunc)
```

Creates a copy of the context with cancellation capability.

**Returns**:
- `*Context` - New context with cancellation
- `context.CancelFunc` - Function to cancel the context

**Example**:
```go
ctx, cancel := originalCtx.WithCancel()
defer cancel()

go func() {
    select {
    case <-ctx.Done():
        // Context cancelled
        return
    case result := <-processData():
        // Process result
    }
}()

// Cancel when done
cancel()
```

**Important**: Always call cancel() to release resources (use defer)

---

#### WithTimeout

```go
func (c *Context) WithTimeout(timeout time.Duration) (*Context, context.CancelFunc)
```

Creates a copy of the context with a timeout. Context automatically cancels after timeout.

**Parameters**:
- `timeout time.Duration` - Timeout duration

**Returns**:
- `*Context` - New context with timeout
- `context.CancelFunc` - Function to cancel early

**Example**:
```go
ctx, cancel := originalCtx.WithTimeout(5 * time.Second)
defer cancel()

if err := performOperation(ctx); err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        log.Error("operation timed out")
    }
}
```

---

#### WithDeadline

```go
func (c *Context) WithDeadline(deadline time.Time) (*Context, context.CancelFunc)
```

Creates a copy of the context with a deadline. Context automatically cancels at deadline.

**Parameters**:
- `deadline time.Time` - Deadline timestamp

**Returns**:
- `*Context` - New context with deadline
- `context.CancelFunc` - Function to cancel early

**Example**:
```go
deadline := time.Now().Add(10 * time.Second)
ctx, cancel := originalCtx.WithDeadline(deadline)
defer cancel()

// Use ctx for operations that must complete before deadline
```

---

## Transaction

The `Transaction` type provides MVCC (Multi-Version Concurrency Control) for atomic context updates. Transactions allow staging multiple key-value changes and committing them atomically.

### Transaction Constructor

#### BeginTransaction

```go
func (c *Context) BeginTransaction() *Transaction
```

Starts a new transaction on the context. Changes are isolated until commit.

**Returns**: `*Transaction` - New transaction instance

**Example**:
```go
tx := ctx.BeginTransaction()
defer func() {
    if !tx.IsCommitted() {
        tx.Rollback()  // Auto-rollback if not committed
    }
}()
```

---

### Transaction Methods

#### Set

```go
func (t *Transaction) Set(key string, value interface{})
```

Stages a key-value update in the transaction. Not visible to other goroutines until Commit().

**Parameters**:
- `key string` - Key to update
- `value interface{}` - Value to store

**Example**:
```go
tx.Set("parser.output", parsedData)
tx.Set("parser.count", len(parsedData))
```

**Panics**: If called after Commit() or Rollback()

---

#### Get

```go
func (t *Transaction) Get(key string) (interface{}, bool)
```

Retrieves a value from the transaction's view. Returns staged changes if present, otherwise falls back to context. Provides read-your-writes semantics.

**Returns**: `(value, true)` if exists, `(nil, false)` otherwise

**Example**:
```go
tx.Set("key", "new_value")
val, ok := tx.Get("key")  // Returns "new_value" (staged change)
```

---

#### Has

```go
func (t *Transaction) Has(key string) bool
```

Checks if a key exists in the transaction's view (staged changes + context).

**Returns**: `true` if exists, `false` otherwise

**Example**:
```go
if tx.Has("parser.output") {
    // Key exists in transaction view
}
```

---

#### Delete

```go
func (t *Transaction) Delete(key string)
```

Stages a key deletion. Not removed from context until Commit().

**Example**:
```go
tx.Delete("temp.data")
```

**Panics**: If called after Commit() or Rollback()

---

#### Commit

```go
func (t *Transaction) Commit() error
```

Applies all staged changes to the context atomically. All changes become visible to other goroutines.

**Returns**: `error` - Error if already committed or rolled back

**Example**:
```go
if err := tx.Commit(); err != nil {
    log.Fatalf("transaction commit failed: %v", err)
}
```

**Atomicity**: All changes applied in single critical section (mutex-protected)

---

#### Rollback

```go
func (t *Transaction) Rollback()
```

Discards all staged changes without applying them. Safe to call multiple times.

**Example**:
```go
if validationErr != nil {
    tx.Rollback()
    return validationErr
}
```

**Panics**: If called after Commit()

---

#### IsCommitted

```go
func (t *Transaction) IsCommitted() bool
```

Returns true if the transaction has been committed.

**Example**:
```go
if tx.IsCommitted() {
    log.Info("transaction already committed")
}
```

---

#### IsRolledBack

```go
func (t *Transaction) IsRolledBack() bool
```

Returns true if the transaction has been rolled back.

**Example**:
```go
if tx.IsRolledBack() {
    log.Info("transaction was rolled back")
}
```

---

#### Data

```go
func (t *Transaction) Data() map[string]interface{}
```

Returns a copy of the transaction's staged changes (does not include context data).

**Returns**: `map[string]interface{}` - Copy of staged changes

**Example**:
```go
changes := tx.Data()
if err := validate(changes); err != nil {
    tx.Rollback()
    return err
}
```

**Use Case**: Validation before committing

---

### Transaction Patterns

#### Pattern 1: Atomic Multi-Key Update

```go
func UpdateParserResults(ctx *Context, results ParserResults) error {
    tx := ctx.BeginTransaction()
    defer func() {
        if !tx.IsCommitted() {
            tx.Rollback()
        }
    }()

    // Stage all updates
    tx.Set("parser.output", results.Structs)
    tx.Set("parser.count", results.Count)
    tx.Set("parser.errors", results.Errors)

    // Validate before commit
    if err := validateResults(results); err != nil {
        return err  // Auto-rollback via defer
    }

    // Commit atomically
    return tx.Commit()
}
```

---

#### Pattern 2: Conditional Update with Validation

```go
func UpdateIfValid(ctx *Context, data Data) error {
    tx := ctx.BeginTransaction()

    // Stage changes
    tx.Set("data.value", data.Value)
    tx.Set("data.timestamp", time.Now())

    // Validate transaction state
    if err := validateTransaction(tx.Data()); err != nil {
        tx.Rollback()
        return fmt.Errorf("validation failed: %w", err)
    }

    // Commit if valid
    if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit failed: %w", err)
    }

    return nil
}
```

---

#### Pattern 3: Read-Modify-Write

```go
func IncrementCounter(ctx *Context, key string) error {
    tx := ctx.BeginTransaction()
    defer func() {
        if !tx.IsCommitted() {
            tx.Rollback()
        }
    }()

    // Read current value
    current, ok := tx.Get(key)
    if !ok {
        current = 0
    }

    count := current.(int)

    // Modify
    count++

    // Write
    tx.Set(key, count)

    return tx.Commit()
}
```

---

## Typed Keys

Typed keys provide compile-time type safety using Go generics. They eliminate runtime type assertions and prevent type mismatches.

### Key Constructor

#### NewKey

```go
func NewKey[T any](name string) Key[T]
```

Creates a new typed key with the given name. The type parameter T enforces the value type.

**Type Parameter**:
- `T` - Type of values stored with this key

**Parameters**:
- `name string` - Key name

**Returns**: `Key[T]` - Typed key instance

**Example**:
```go
var ParserOutputKey = NewKey[[]StructDef]("parser.output")
var UserKey = NewKey[*User]("current.user")
var CountKey = NewKey[int]("item.count")
```

**Best Practice**: Declare keys as package-level variables

---

### Type-Safe Operations

#### SetTyped

```go
func SetTyped[T any](c *Context, key Key[T], value T)
```

Stores a value using a typed key. Enforces type at compile time.

**Example**:
```go
var ConfigKey = NewKey[*Config]("app.config")
SetTyped(ctx, ConfigKey, cfg)  // Type-safe
```

**Compile Error**:
```go
SetTyped(ctx, ConfigKey, "wrong type")  // Compile error!
```

---

#### GetTyped

```go
func GetTyped[T any](c *Context, key Key[T]) (T, bool)
```

Retrieves a value using a typed key. No type assertion needed.

**Returns**: `(value, true)` if found and correct type, `(zero, false)` otherwise

**Example**:
```go
var ConfigKey = NewKey[*Config]("app.config")
cfg, ok := GetTyped(ctx, ConfigKey)  // Type-safe, no assertion
if !ok {
    log.Fatal("config not found")
}
// cfg is *Config, not interface{}
```

---

#### HasTyped

```go
func HasTyped[T any](c *Context, key Key[T]) bool
```

Checks if a typed key exists.

**Example**:
```go
if HasTyped(ctx, ParserOutputKey) {
    // Process parser output
}
```

---

#### DeleteTyped

```go
func DeleteTyped[T any](c *Context, key Key[T])
```

Removes a value using a typed key.

**Example**:
```go
DeleteTyped(ctx, TempDataKey)
```

---

## Best Practices

### Key Naming Conventions

1. **Use dot-notation**: `"module.key"` for namespacing
2. **Lowercase**: `"parser.output"` not `"Parser.Output"`
3. **Descriptive**: `"parser.struct_count"` not `"parser.c"`
4. **Consistent**: Use same prefix for module: `"parser.*"`

**Example**:
```go
ctx.Set("parser.output", structs)
ctx.Set("parser.count", len(structs))
ctx.Set("parser.errors", errors)
```

---

### Error Handling

1. **Always check Get()**: Don't assume keys exist
2. **Use typed getters**: Avoid type assertion panics
3. **MustGet() sparingly**: Only for guaranteed keys
4. **Validate types**: Check type assertions with ok-check

**Example**:
```go
// GOOD
data, ok := ctx.Get("parser.output")
if !ok {
    return fmt.Errorf("parser output not found")
}
structs, ok := data.([]StructDef)
if !ok {
    return fmt.Errorf("invalid type: expected []StructDef")
}

// BETTER
structs, ok := GetTyped(ctx, ParserOutputKey)
if !ok {
    return fmt.Errorf("parser output not found")
}
```

---

### Thread Safety

1. **All methods are thread-safe**: No external locking needed
2. **RWMutex optimized**: Multiple concurrent reads allowed
3. **Atomic operations**: Set/Get/Delete are atomic
4. **Transactions**: Use for multi-key atomicity

**Example**:
```go
// Safe to call from multiple goroutines
go func() {
    ctx.Set("key1", value1)
}()

go func() {
    val, _ := ctx.Get("key1")
}()
```

---

### Transaction Usage

1. **Always defer rollback**: Prevent partial commits
2. **Validate before commit**: Check transaction state
3. **Keep transactions short**: Minimize lock contention
4. **Don't nest transactions**: One transaction per operation

**Example**:
```go
tx := ctx.BeginTransaction()
defer func() {
    if !tx.IsCommitted() {
        tx.Rollback()  // Auto-rollback
    }
}()

// ... transaction operations ...

if err := tx.Commit(); err != nil {
    return err
}
```

---

## Examples

### Example 1: Module Data Storage

```go
func (m *Parser) Process(ctx *Context) error {
    // Parse files
    structs, err := m.parseFiles()
    if err != nil {
        return err
    }

    // Store results
    ctx.Set("parser.output", structs)
    ctx.Set("parser.count", len(structs))

    // Log with correlation ID
    ctx.Logger.Info("parsing complete",
        "struct_count", len(structs),
        "correlation_id", ctx.GetCorrelationID())

    return nil
}
```

---

### Example 2: Reading Dependency Data

```go
func (m *Generator) Process(ctx *Context) error {
    // Get parser output
    data, ok := ctx.Get("parser.output")
    if !ok {
        return fmt.Errorf("parser output not found")
    }

    // Type assertion with safety
    structs, ok := data.([]StructDef)
    if !ok {
        return fmt.Errorf("invalid parser output type")
    }

    // Generate code
    code := m.generateCode(structs)

    // Store result
    ctx.Set("generator.output", code)

    return nil
}
```

---

### Example 3: Atomic Updates with Transaction

```go
func UpdateMetrics(ctx *Context, metrics Metrics) error {
    tx := ctx.BeginTransaction()
    defer func() {
        if !tx.IsCommitted() {
            tx.Rollback()
        }
    }()

    // Stage all metric updates
    tx.Set("metrics.requests", metrics.Requests)
    tx.Set("metrics.errors", metrics.Errors)
    tx.Set("metrics.duration", metrics.Duration)
    tx.Set("metrics.timestamp", time.Now())

    // Validate metrics
    if err := validateMetrics(metrics); err != nil {
        return err  // Auto-rollback
    }

    // Commit atomically
    return tx.Commit()
}
```

---

### Example 4: Using Typed Keys

```go
// Define typed keys
var (
    ParserOutputKey = NewKey[[]StructDef]("parser.output")
    ConfigKey       = NewKey[*Config]("app.config")
    CountKey        = NewKey[int]("item.count")
)

// Type-safe storage
func StoreParserResults(ctx *Context, structs []StructDef) {
    SetTyped(ctx, ParserOutputKey, structs)
    SetTyped(ctx, CountKey, len(structs))
}

// Type-safe retrieval
func GetParserResults(ctx *Context) ([]StructDef, error) {
    structs, ok := GetTyped(ctx, ParserOutputKey)
    if !ok {
        return nil, fmt.Errorf("parser results not found")
    }
    return structs, nil
}
```

---

### Example 5: Context with Timeout

```go
func ProcessWithTimeout(ctx *Context, timeout time.Duration) error {
    // Create context with timeout
    timeoutCtx, cancel := ctx.WithTimeout(timeout)
    defer cancel()

    // Channel for result
    done := make(chan error, 1)

    // Process in goroutine
    go func() {
        done <- performLongRunningOperation(timeoutCtx)
    }()

    // Wait for completion or timeout
    select {
    case err := <-done:
        return err
    case <-timeoutCtx.Done():
        return fmt.Errorf("operation timed out after %v", timeout)
    }
}
```

---

## Troubleshooting

### Problem: Key Not Found

**Symptom**: `Get()` returns `ok=false`

**Causes**:
1. Dependency module didn't run yet
2. Dependency didn't store data
3. Wrong key name (typo)

**Solution**:
```go
// Check if key exists
if !ctx.Has("parser.output") {
    return fmt.Errorf("parser output not found - ensure parser module ran")
}

// Verify dependency in DependsOn()
func (m *MyModule) DependsOn() []string {
    return []string{"parser"}  // Declare dependency
}
```

---

### Problem: Type Assertion Panic

**Symptom**: `panic: interface conversion`

**Causes**:
1. Wrong type assertion
2. Different module stored different type
3. No ok-check on type assertion

**Solution**:
```go
// WRONG - can panic
data := ctx.Get("key")
str := data.(string)  // Panic if not string

// RIGHT - safe
data, ok := ctx.Get("key")
if !ok {
    return fmt.Errorf("key not found")
}
str, ok := data.(string)
if !ok {
    return fmt.Errorf("wrong type: expected string, got %T", data)
}

// BEST - use typed keys
str, ok := GetTyped(ctx, StringKey)
if !ok {
    return fmt.Errorf("string not found")
}
```

---

### Problem: Transaction Already Committed

**Symptom**: `error: transaction already committed`

**Cause**: Calling `Commit()` twice

**Solution**:
```go
// Check before committing
if !tx.IsCommitted() {
    if err := tx.Commit(); err != nil {
        return err
    }
}
```

---

### Problem: Data Race Detected

**Symptom**: `go test -race` reports data race

**Cause**: Accessing `ctx.Data` map directly instead of using methods

**Solution**:
```go
// WRONG - direct map access
ctx.Data["key"] = value  // Data race!

// RIGHT - use methods
ctx.Set("key", value)  // Thread-safe
```

---

### Problem: Memory Leak

**Symptom**: Memory usage grows over time

**Cause**: Large data stored in context never deleted

**Solution**:
```go
// Delete temporary data after use
func (m *MyModule) Process(ctx *Context) error {
    // Store large temporary data
    ctx.Set("temp.large_data", largeData)

    // Process it
    result := processLargeData(largeData)

    // Delete temporary data
    ctx.Delete("temp.large_data")

    // Store small result
    ctx.Set("mymodule.output", result)

    return nil
}
```

---

## Performance Considerations

### Read vs Write Performance

- **Reads**: Optimized with RWMutex (multiple concurrent reads)
- **Writes**: Exclusive lock (one writer at a time)
- **Typed Getters**: Same performance as Get() + type assertion

### Transaction Overhead

- **Small**: Single mutex lock for commit
- **Staging**: No lock contention (per-transaction map)
- **Best for**: Multiple related updates (2+ keys)
- **Avoid for**: Single key updates (use Set() directly)

### Memory Usage

- **Context**: ~200 bytes base + Data map
- **Transaction**: ~100 bytes + staged changes map
- **Correlation ID**: 32 bytes (hex string)

---

## Related Documents

- [Core API Reference](core-api.md) - Module interface and lifecycle
- [EventBus API Reference](eventbus-api.md) - Event pub/sub system
- [Module Development Guide](../development/module-development.md)
- [Architecture: Context System](../architecture/02-context-system.md)

---

**API Summary Table**

| Category | Method | Thread-Safe | Returns |
|----------|--------|-------------|---------|
| **Constructor** | `NewContext(cfg, logger)` | N/A | `*Context` |
| **Storage** | `Set(key, value)` | ✅ | void |
| | `Get(key)` | ✅ | `(interface{}, bool)` |
| | `Has(key)` | ✅ | `bool` |
| | `Delete(key)` | ✅ | void |
| | `MustGet(key)` | ✅ | `interface{}` (panics) |
| **Typed** | `GetString(key)` | ✅ | `(string, bool)` |
| | `GetInt(key)` | ✅ | `(int, bool)` |
| | `GetBool(key)` | ✅ | `(bool, bool)` |
| | `GetFloat64(key)` | ✅ | `(float64, bool)` |
| | `GetStringSlice(key)` | ✅ | `([]string, bool)` |
| | `GetStringMap(key)` | ✅ | `(map, bool)` |
| **Correlation** | `GetCorrelationID()` | ✅ | `string` |
| | `SetCorrelationID(id)` | ✅ | void |
| **StdContext** | `UpdateContext(ctx)` | ✅ | void |
| | `GetStdContext()` | ✅ | `context.Context` |
| | `WithCancel()` | ✅ | `(*Context, CancelFunc)` |
| | `WithTimeout(d)` | ✅ | `(*Context, CancelFunc)` |
| | `WithDeadline(t)` | ✅ | `(*Context, CancelFunc)` |
| **Transaction** | `BeginTransaction()` | ✅ | `*Transaction` |
| | `tx.Set(key, value)` | ✅ | void |
| | `tx.Get(key)` | ✅ | `(interface{}, bool)` |
| | `tx.Has(key)` | ✅ | `bool` |
| | `tx.Delete(key)` | ✅ | void |
| | `tx.Commit()` | ✅ | `error` |
| | `tx.Rollback()` | ✅ | void |
| | `tx.IsCommitted()` | ✅ | `bool` |
| | `tx.IsRolledBack()` | ✅ | `bool` |
| | `tx.Data()` | ✅ | `map[string]interface{}` |
| **Typed Keys** | `NewKey[T](name)` | N/A | `Key[T]` |
| | `SetTyped[T](ctx, key, val)` | ✅ | void |
| | `GetTyped[T](ctx, key)` | ✅ | `(T, bool)` |
| | `HasTyped[T](ctx, key)` | ✅ | `bool` |
| | `DeleteTyped[T](ctx, key)` | ✅ | void |

---

**Last Updated**: November 10, 2025
**Version**: 1.0
**Status**: Complete
