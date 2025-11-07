# Core API Reference

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Overview

The core package provides the foundational framework APIs for GoMeta-HTTP.

## Runtime

### NewRuntime

```go
func NewRuntime() *Runtime
```

Creates a new runtime instance for module orchestration.

**Example**:
```go
runtime := core.NewRuntime()
```

### Runtime.RegisterModule

```go
func (r *Runtime) RegisterModule(module Module) error
```

Registers a module with the runtime. Modules are sorted by dependencies before execution.

**Parameters**:
- `module`: Module to register

**Returns**: Error if module already registered or invalid

**Example**:
```go
parser := parser.NewParser()
runtime.RegisterModule(parser)
```

### Runtime.Run

```go
func (r *Runtime) Run() error
```

Executes the registered modules in dependency order.

**Returns**: Error if any module fails

**Example**:
```go
if err := runtime.Run(); err != nil {
    log.Fatal(err)
}
```

### Runtime.UseStages

```go
func (r *Runtime) UseStages() *Runtime
```

Enables stage-based execution instead of linear execution.

**Returns**: Runtime for method chaining

**Example**:
```go
runtime := core.NewRuntime().UseStages()
```

---

## Module Interface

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

### Name

```go
Name() string
```

Returns unique module name.

### Priority

```go
Priority() int
```

Returns module priority (0-100). Higher priority modules initialize first.

**Constants**:
```go
const (
    PriorityHighest = 100
    PriorityHigh    = 75
    PriorityNormal  = 50
    PriorityLow     = 25
    PriorityLowest  = 0
)
```

### Dependencies

```go
Dependencies() []string
```

Returns list of module names this module depends on.

### Init

```go
Init(ctx *Context) error
```

Initializes the module. Called once before processing.

### Process

```go
Process(ctx *Context) error
```

Executes module logic. Called after all dependencies have processed.

### Shutdown

```go
Shutdown(ctx *Context) error
```

Cleans up module resources. Called in reverse dependency order.

---

## Context

### NewContext

```go
func NewContext() *Context
```

Creates a new context instance.

**Example**:
```go
ctx := core.NewContext()
```

### Context.Set

```go
func (c *Context) Set(key string, value interface{})
```

Stores a value in context.

**Parameters**:
- `key`: Context key (recommended format: "module.name")
- `value`: Value to store (any type)

**Example**:
```go
ctx.Set("parser.ast", ast)
```

### Context.Get

```go
func (c *Context) Get(key string) interface{}
```

Retrieves a value from context.

**Parameters**:
- `key`: Context key

**Returns**: Stored value or nil if not found

**Example**:
```go
ast := ctx.Get("parser.ast").(*types.AST)
```

### Context.Has

```go
func (c *Context) Has(key string) bool
```

Checks if key exists in context.

**Example**:
```go
if ctx.Has("parser.ast") {
    // Use AST
}
```

### Context.Delete

```go
func (c *Context) Delete(key string)
```

Removes a key from context.

### Context.BeginTransaction

```go
func (c *Context) BeginTransaction() *Transaction
```

Starts a new MVCC transaction.

**Returns**: Transaction object

**Example**:
```go
tx := ctx.BeginTransaction()
tx.Set("key", value)
if err != nil {
    tx.Rollback()
    return err
}
tx.Commit()
```

---

## EventBus

### EventBus.Publish

```go
func (e *EventBus) Publish(topic string, event Event) error
```

Publishes an event to all subscribers.

**Parameters**:
- `topic`: Event topic
- `event`: Event data

**Example**:
```go
ctx.EventBus.Publish("parser.complete", &Event{
    Type: "parser.complete",
    Data: ast,
})
```

### EventBus.Subscribe

```go
func (e *EventBus) Subscribe(topic string, handler func(Event)) error
```

Subscribes to events on a topic.

**Parameters**:
- `topic`: Event topic (supports wildcards: `*`, `**`)
- `handler`: Event handler function

**Example**:
```go
ctx.EventBus.Subscribe("parser.*", func(evt Event) {
    log.Printf("Parser event: %s", evt.Type)
})
```

### EventBus.Unsubscribe

```go
func (e *EventBus) Unsubscribe(topic string, handler func(Event)) error
```

Unsubscribes from a topic.

---

## Config

### LoadConfig

```go
func LoadConfig(path string) (*Config, error)
```

Loads configuration from YAML file.

**Parameters**:
- `path`: Path to `gometa.yaml`

**Returns**: Config object or error

**Example**:
```go
cfg, err := core.LoadConfig("gometa.yaml")
if err != nil {
    log.Fatal(err)
}
```

### Config.Validate

```go
func (c *Config) Validate() error
```

Validates configuration.

**Returns**: Error if configuration is invalid

---

## Logger

```go
type Logger interface {
    Debug(msg string, args ...interface{})
    Info(msg string, args ...interface{})
    Warn(msg string, args ...interface{})
    Error(msg string, args ...interface{})
}
```

### Context.Logger

Access logger from context:

```go
ctx.Logger.Info("processing module",
    "module", m.Name(),
    "priority", m.Priority(),
)
```

---

## DAG

### NewDAG

```go
func NewDAG() *DAG
```

Creates a new dependency graph.

### DAG.AddNode

```go
func (d *DAG) AddNode(name string, deps []string) error
```

Adds a node with dependencies.

**Returns**: Error if circular dependency detected

### DAG.Sort

```go
func (d *DAG) Sort() ([]string, error)
```

Performs topological sort using Kahn's algorithm.

**Returns**: Ordered node names or error if cycle exists

**Example**:
```go
dag := core.NewDAG()
dag.AddNode("generator", []string{"parser", "template"})
dag.AddNode("parser", []string{})
dag.AddNode("template", []string{})

sorted, err := dag.Sort()
// Returns: ["parser", "template", "generator"]
```

---

## Related Documents

- [Core System Architecture](../architecture/01-core-system.md)
- [Module Development Guide](../development/module-development.md)
- [Context API](./context-api.md)

---

*For implementation details, see `core/*.go`*
