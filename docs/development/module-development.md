# Module Development Guide

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Overview

This guide walks you through creating a new module for GoMeta-HTTP.

## Module Interface

All modules must implement the `core.Module` interface:

```go
type Module interface {
    Name() string
    Priority() int
    Dependencies() []string
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

## Creating a New Module

### 1. Create Module Directory

```bash
mkdir -p modules/mymodule
cd modules/mymodule
```

### 2. Implement Module Interface

**File**: `modules/mymodule/mymodule.go`

```go
package mymodule

import "github.com/iRavenIO/GoMeta-HTTP/core"

type MyModule struct {
    config *Config
}

func NewMyModule(cfg *Config) *MyModule {
    return &MyModule{config: cfg}
}

func (m *MyModule) Name() string {
    return "mymodule"
}

func (m *MyModule) Priority() int {
    return core.PriorityNormal
}

func (m *MyModule) Dependencies() []string {
    // Return names of modules this depends on
    return []string{"parser"}
}

func (m *MyModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("initializing mymodule")

    // Store configuration in context
    ctx.Set("mymodule.config", m.config)

    // Subscribe to events
    ctx.EventBus.Subscribe("parser.complete", m.onParserComplete)

    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    ctx.Logger.Info("processing mymodule")

    // Retrieve data from context
    ast := ctx.Get("parser.ast")

    // Do work
    result := m.doWork(ast)

    // Store result
    ctx.Set("mymodule.result", result)

    // Publish event
    ctx.EventBus.Publish("mymodule.complete", &Event{
        Type: "mymodule.complete",
        Data: result,
    })

    return nil
}

func (m *MyModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("shutting down mymodule")
    // Cleanup resources
    return nil
}

func (m *MyModule) onParserComplete(evt core.Event) {
    // Handle event
}

func (m *MyModule) doWork(data interface{}) interface{} {
    // Implementation
    return nil
}
```

### 3. Create Configuration

**File**: `modules/mymodule/config.go`

```go
package mymodule

import "time"

type Config struct {
    Enabled bool
    Timeout time.Duration
    Options map[string]interface{}
}

func DefaultConfig() *Config {
    return &Config{
        Enabled: true,
        Timeout: 30 * time.Second,
        Options: make(map[string]interface{}),
    }
}

func (c *Config) Validate() error {
    if c.Timeout <= 0 {
        return fmt.Errorf("timeout must be positive")
    }
    return nil
}
```

### 4. Add Tests

**File**: `modules/mymodule/mymodule_test.go`

```go
package mymodule

import (
    "testing"
    "github.com/iRavenIO/GoMeta-HTTP/core"
)

func TestMyModule_Init(t *testing.T) {
    cfg := DefaultConfig()
    module := NewMyModule(cfg)
    ctx := core.NewContext()

    err := module.Init(ctx)
    if err != nil {
        t.Fatalf("Init failed: %v", err)
    }

    // Verify configuration stored
    stored := ctx.Get("mymodule.config")
    if stored == nil {
        t.Fatal("Config not stored in context")
    }
}

func TestMyModule_Process(t *testing.T) {
    cfg := DefaultConfig()
    module := NewMyModule(cfg)
    ctx := core.NewContext()

    // Setup context
    module.Init(ctx)

    // Run process
    err := module.Process(ctx)
    if err != nil {
        t.Fatalf("Process failed: %v", err)
    }

    // Verify result
    result := ctx.Get("mymodule.result")
    if result == nil {
        t.Fatal("Result not stored")
    }
}
```

### 5. Register Module

**File**: `cmd/gometa/main.go` (or wherever runtime is created)

```go
import "github.com/iRavenIO/GoMeta-HTTP/modules/mymodule"

func main() {
    runtime := core.NewRuntime()

    // Register module
    cfg := mymodule.DefaultConfig()
    runtime.RegisterModule(mymodule.NewMyModule(cfg))

    // ... other modules

    runtime.Run()
}
```

## Module Priorities

```go
const (
    PriorityHighest = 100
    PriorityHigh    = 75
    PriorityNormal  = 50
    PriorityLow     = 25
    PriorityLowest  = 0
)
```

Higher priority modules initialize first (unless dependencies override).

## Context Patterns

### Storing Data

```go
ctx.Set("mymodule.data", myData)
```

### Retrieving Data

```go
data := ctx.Get("mymodule.data")
typedData := data.(*MyType) // Type assertion
```

### Using Transactions

```go
tx := ctx.BeginTransaction()
tx.Set("key", value)
if err != nil {
    tx.Rollback()
    return err
}
tx.Commit()
```

## Event Patterns

### Publishing Events

```go
ctx.EventBus.Publish("mymodule.event", &Event{
    Type: "mymodule.event",
    Data: eventData,
})
```

### Subscribing to Events

```go
ctx.EventBus.Subscribe("parser.complete", func(evt Event) {
    // Handle event
})
```

## Best Practices

1. **Single Responsibility**: Module should do one thing well
2. **Clear Dependencies**: Only depend on what you need
3. **Context Contracts**: Document what you store/retrieve
4. **Event Documentation**: Document events you publish/consume
5. **Error Handling**: Return descriptive errors
6. **Testing**: Test Init, Process, Shutdown separately
7. **Logging**: Use ctx.Logger for all logging

## Common Pitfalls

- **Circular Dependencies**: Will cause DAG resolution to fail
- **Missing Initialization**: Not storing config in context
- **Type Assertions**: Always check type assertions
- **Event Leaks**: Unsubscribe from events in Shutdown
- **Nil Checks**: Always check ctx.Get() results

## Related Documents

- [Architecture Overview](../architecture/00-overview.md)
- [Module System](../architecture/02-module-system.md)
- [Core API Reference](../api/core-api.md)

---

*See existing modules in `modules/` for examples.*
