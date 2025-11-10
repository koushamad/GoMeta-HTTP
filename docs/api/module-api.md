# Module System API Reference

**Status**: ✅ Complete | **Last Updated**: November 10, 2025

## Overview

The Module System API provides the foundation for creating, registering, and executing GoMeta modules. It includes the Module interface, Registry for dependency management, and DAG-based dependency resolution.

This document covers:

- **Module Interface**: Core interface that all modules must implement
- **Registry**: Module registration and dependency validation
- **DAG (Directed Acyclic Graph)**: Dependency resolution and cycle detection
- **Priority System**: Execution ordering for independent modules
- **Lifecycle Management**: Init → Process → Shutdown phases

All module APIs are designed for thread-safety, modularity, and production use.

---

## Table of Contents

- [Module Interface](#module-interface)
- [Registry API](#registry-api)
- [DAG API](#dag-api)
- [Priority Constants](#priority-constants)
- [Lifecycle Methods](#lifecycle-methods)
- [Dependency Resolution](#dependency-resolution)
- [Error Types](#error-types)
- [Best Practices](#best-practices)
- [Examples](#examples)

---

## Module Interface

The `Module` interface defines the contract that all GoMeta modules must implement.

### Interface Definition

```go
type Module interface {
    // Name returns the unique module identifier
    Name() string

    // DependsOn returns the names of modules this module depends on.
    // Dependencies must be registered before this module.
    // Return an empty slice if this module has no dependencies.
    DependsOn() []string

    // Priority returns the priority level for module execution ordering.
    // When multiple modules are independent (no dependency relationships),
    // modules with higher priority (lower numeric value) execute first.
    // Dependencies always take precedence over priority.
    Priority() int

    // Init initializes the module
    Init(ctx *Context) error

    // Process executes the module's main functionality
    Process(ctx *Context) error

    // Shutdown performs cleanup
    Shutdown(ctx *Context) error
}
```

---

### Name()

```go
func (m *MyModule) Name() string
```

Returns the unique module identifier used for dependency resolution, logging, and registration.

**Returns**: `string` - Unique module name

**Naming Convention**:
- Use lowercase
- Use hyphens for multi-word names
- Keep short but descriptive

**Example**:
```go
func (m *Parser) Name() string {
    return "parser"
}

func (m *APIGenerator) Name() string {
    return "api-generator"
}
```

**Requirements**:
- Must be unique across all registered modules
- Cannot be empty string
- Must remain constant (don't change based on state)

---

### DependsOn()

```go
func (m *MyModule) DependsOn() []string
```

Returns the names of modules this module depends on. The runtime uses this for DAG-based dependency resolution.

**Returns**: `[]string` - Slice of module names (empty if no dependencies)

**Example**:
```go
// Module with dependencies
func (m *APIGenerator) DependsOn() []string {
    return []string{"parser", "template-engine"}
}

// Module with no dependencies
func (m *Parser) DependsOn() []string {
    return []string{}
}
```

**Dependency Resolution**:
- Dependencies are automatically ordered via topological sort
- Circular dependencies are detected and rejected
- Self-references are not allowed
- Missing dependencies cause registration errors

**Important**: Dependencies override priority. If A depends on B, B always runs first regardless of priority levels.

---

### Priority()

```go
func (m *MyModule) Priority() int
```

Returns the priority level for execution ordering among independent modules.

**Returns**: `int` - Priority level (0-3)

**Priority Levels**:
```go
const (
    PriorityCritical = 0  // Infrastructure (logging, config)
    PriorityHigh     = 1  // Core logic (parser, generator)
    PriorityNormal   = 2  // Extensions (policy, admin, cli)
    PriorityLow      = 3  // Optional (metrics, profiling)
)
```

**Example**:
```go
func (m *Parser) Priority() int {
    return core.PriorityHigh  // Core module
}

func (m *MetricsCollector) Priority() int {
    return core.PriorityLow  // Optional feature
}
```

**Important**: Priority only affects ordering among independent modules. Dependencies always take precedence.

---

### Init()

```go
func (m *MyModule) Init(ctx *Context) error
```

Initializes the module. Called once before processing begins.

**Parameters**:
- `ctx *Context` - Shared context with config, logger, event bus

**Returns**: `error` - Initialization error (stops pipeline if non-nil)

**Use Cases**:
- Load module-specific configuration
- Validate dependencies
- Establish connections
- Allocate resources

**Example**:
```go
func (m *MyModule) Init(ctx *Context) error {
    ctx.Logger.Info("initializing mymodule")

    // Load configuration
    cfg, ok := ctx.Config.Modules["mymodule"]
    if !ok {
        return fmt.Errorf("mymodule config not found")
    }

    // Validate config
    if err := m.validateConfig(cfg); err != nil {
        return fmt.Errorf("invalid config: %w", err)
    }

    return nil
}
```

**Best Practices**:
- Keep initialization fast (< 100ms)
- Don't assume dependency data exists yet
- Use structured logging
- Return descriptive errors

---

### Process()

```go
func (m *MyModule) Process(ctx *Context) error
```

Executes the module's main functionality. Called after all dependencies complete.

**Parameters**:
- `ctx *Context` - Shared context with dependency outputs

**Returns**: `error` - Processing error (stops pipeline if non-nil)

**Use Cases**:
- Read data from dependencies (via Context)
- Perform core module logic
- Write results to Context
- Publish events

**Example**:
```go
func (m *APIGenerator) Process(ctx *Context) error {
    ctx.Logger.Info("processing API generation")

    // Get dependency output
    parserData, ok := ctx.Get("parser.output")
    if !ok {
        return fmt.Errorf("parser output not found")
    }

    // Type assertion with safety
    structs, ok := parserData.([]StructDef)
    if !ok {
        return fmt.Errorf("invalid parser output type")
    }

    // Generate code
    apiCode, err := m.generateAPI(structs)
    if err != nil {
        return fmt.Errorf("failed to generate API: %w", err)
    }

    // Store result
    ctx.Set("api-generator.output", apiCode)

    // Publish event
    ctx.EventBus.Publish("api.generated", "api-generator", apiCode)

    ctx.Logger.Info("API generation complete",
        "endpoints_count", len(apiCode.Endpoints))

    return nil
}
```

**Best Practices**:
- Always check if dependency data exists
- Use type assertions safely with ok-check
- Store results with clear naming: `"module.output"`
- Emit events for completion: `"module.complete"`
- Log progress with structured fields

---

### Shutdown()

```go
func (m *MyModule) Shutdown(ctx *Context) error
```

Performs cleanup after module execution. Called in reverse dependency order.

**Parameters**:
- `ctx *Context` - Shared context for cleanup

**Returns**: `error` - Cleanup error (logged but doesn't stop shutdown)

**Use Cases**:
- Close connections
- Flush buffers
- Release resources
- Final logging

**Example**:
```go
func (m *DatabaseModule) Shutdown(ctx *Context) error {
    ctx.Logger.Info("shutting down database module")

    if m.conn != nil {
        if err := m.conn.Close(); err != nil {
            ctx.Logger.Error("failed to close connection", "error", err)
            return err
        }
    }

    ctx.Logger.Info("database module shutdown complete")
    return nil
}
```

**Best Practices**:
- Don't assume context data still exists
- Log errors but attempt to clean up everything
- Don't panic in Shutdown (return errors)
- Keep shutdown fast (< 1s)

---

## Registry API

The `Registry` manages module registration and dependency validation.

### Constructor

```go
func NewRegistry() *Registry
```

Creates a new module registry with empty module map and DAG.

**Returns**: `*Registry` - Initialized registry

**Example**:
```go
registry := core.NewRegistry()
```

---

### Register

```go
func (r *Registry) Register(module Module) error
```

Registers a module with dependency validation.

**Parameters**:
- `module Module` - Module to register

**Returns**: `error` - Registration error

**Validation Checks**:
1. Duplicate name detection
2. Self-reference validation
3. Missing dependency detection
4. DAG node creation

**Example**:
```go
registry := core.NewRegistry()

// Register in any order - DAG handles dependencies
if err := registry.Register(generator.New()); err != nil {
    log.Fatal(err)  // Might fail if parser not registered
}

if err := registry.Register(parser.New()); err != nil {
    log.Fatal(err)
}
```

**Error Cases**:
- Module with same name already registered
- Module depends on itself
- Module depends on unregistered module

---

### Get

```go
func (r *Registry) Get(name string) (Module, bool)
```

Retrieves a module by name.

**Parameters**:
- `name string` - Module name

**Returns**: `(Module, true)` if found, `(nil, false)` otherwise

**Example**:
```go
parser, ok := registry.Get("parser")
if !ok {
    log.Fatal("parser not registered")
}
```

---

### All

```go
func (r *Registry) All() []Module
```

Returns all registered modules (unordered).

**Returns**: `[]Module` - All modules

**Example**:
```go
modules := registry.All()
for _, module := range modules {
    fmt.Printf("Module: %s\n", module.Name())
}
```

---

### GetExecutionOrder

```go
func (r *Registry) GetExecutionOrder() ([]Module, error)
```

Returns modules in topologically sorted order based on dependencies.

**Returns**: `([]Module, nil)` on success, `(nil, error)` if circular dependency

**Example**:
```go
modules, err := registry.GetExecutionOrder()
if err != nil {
    log.Fatalf("circular dependency: %v", err)
}

for i, module := range modules {
    fmt.Printf("%d. %s\n", i+1, module.Name())
}
```

**Algorithm**: Kahn's algorithm for topological sort (O(V+E))

---

### GetParallelGroups

```go
func (r *Registry) GetParallelGroups() ([][]Module, error)
```

Returns modules grouped by dependency level for parallel execution.

**Returns**: `[][]Module` - Groups where each inner slice can execute in parallel

**Example**:
```go
groups, err := registry.GetParallelGroups()
if err != nil {
    log.Fatal(err)
}

for level, group := range groups {
    fmt.Printf("Level %d:\n", level)
    for _, module := range group {
        fmt.Printf("  - %s\n", module.Name())
    }
}
```

**Level Definition**:
- Level 0: Modules with no dependencies
- Level N: Modules depending only on levels 0..N-1

---

## DAG API

The DAG (Directed Acyclic Graph) provides dependency resolution and cycle detection.

### Graph Type

```go
type Graph struct {
    // Internal fields (thread-safe with RWMutex)
}
```

---

### NewGraph

```go
func NewGraph() *Graph
```

Creates a new empty dependency graph.

**Returns**: `*Graph` - Empty graph

**Example**:
```go
graph := dag.NewGraph()
```

---

### AddNode

```go
func (g *Graph) AddNode(name string, data interface{}, deps []string)
```

Adds a node to the graph with its dependencies.

**Parameters**:
- `name string` - Node name
- `data interface{}` - Node data (typically Module)
- `deps []string` - Dependency names

**Example**:
```go
graph.AddNode("parser", parserModule, []string{})
graph.AddNode("generator", genModule, []string{"parser"})
```

**Note**: Not thread-safe. Callers must hold write lock.

---

### TopologicalSort

```go
func (g *Graph) TopologicalSort() ([]string, error)
```

Returns nodes in dependency order using Kahn's algorithm.

**Returns**: `([]string, nil)` on success, `(nil, *CircularDependencyError)` if cycle

**Time Complexity**: O(V + E) where V = nodes, E = edges

**Example**:
```go
order, err := graph.TopologicalSort()
if err != nil {
    if cycleErr, ok := err.(*dag.CircularDependencyError); ok {
        fmt.Printf("Cycle: %v\n", cycleErr.Cycle)
    }
    log.Fatal(err)
}

fmt.Printf("Execution order: %v\n", order)
```

**Caching**: Results are cached until graph changes

---

### ComputeLevels

```go
func (g *Graph) ComputeLevels() [][]string
```

Groups nodes by dependency depth for parallel execution.

**Returns**: `[][]string` - Node names grouped by level

**Example**:
```go
levels := graph.ComputeLevels()
for i, level := range levels {
    fmt.Printf("Level %d: %v\n", i, level)
}
```

---

### HasCycle

```go
func (g *Graph) HasCycle() bool
```

Checks if the graph contains a circular dependency.

**Returns**: `true` if cycle exists, `false` otherwise

**Example**:
```go
if graph.HasCycle() {
    log.Fatal("circular dependency detected")
}
```

---

## Priority Constants

```go
const (
    // PriorityCritical: Infrastructure modules (logging, config)
    PriorityCritical = 0

    // PriorityHigh: Core business logic (parser, generator)
    PriorityHigh = 1

    // PriorityNormal: Extension features (policy, admin, cli)
    PriorityNormal = 2

    // PriorityLow: Optional features (metrics, profiling)
    PriorityLow = 3
)
```

**Usage Guidelines**:
- Default to `PriorityNormal` unless specific reason
- `PriorityCritical` is rare - only true infrastructure
- Priority doesn't override dependencies
- Document why you chose a specific priority

---

## Lifecycle Methods

### Lifecycle Order

```
1. Registration Phase
   └─→ Registry.Register() for each module

2. Dependency Resolution Phase
   └─→ DAG.TopologicalSort()

3. Execution Phase (for each module in order):
   ├─→ Init()
   ├─→ Process()
   └─→ Shutdown() (reverse order)
```

### Example Lifecycle

```go
// 1. Create registry
registry := core.NewRegistry()

// 2. Register modules
registry.Register(parser.New())
registry.Register(generator.New())
registry.Register(builder.New())

// 3. Get execution order
modules, err := registry.GetExecutionOrder()
// Order: parser → generator → builder

// 4. Execute lifecycle
for _, module := range modules {
    if err := module.Init(ctx); err != nil {
        log.Fatal(err)
    }
}

for _, module := range modules {
    if err := module.Process(ctx); err != nil {
        log.Fatal(err)
    }
}

// Shutdown in reverse order
for i := len(modules) - 1; i >= 0; i-- {
    if err := modules[i].Shutdown(ctx); err != nil {
        log.Error("shutdown error", "module", modules[i].Name(), "error", err)
    }
}
```

---

## Dependency Resolution

### How Dependencies Work

1. **Declaration**: Module declares dependencies in `DependsOn()`
2. **Validation**: Registry validates all dependencies exist
3. **Resolution**: DAG computes execution order via topological sort
4. **Execution**: Modules run in dependency order

### Example

```
Modules:
- Parser (no dependencies)
- Validator (depends on: parser)
- Generator (depends on: parser, validator)
- Builder (depends on: generator)

Dependency Graph:
Parser → Validator → Generator → Builder
   └────────────────→┘

Execution Order:
1. Parser
2. Validator
3. Generator
4. Builder
```

---

## Error Types

### CircularDependencyError

```go
type CircularDependencyError struct {
    Cycle []string
}
```

Indicates a cycle in the dependency graph.

**Example Error Message**:
```
Circular dependency detected
Cycle: A → B → C → A

This means:
  - 'A' depends on 'B'
  - 'B' depends on 'C'
  - 'C' depends on 'A' (creates cycle)

To fix: Remove one of these dependencies to break the cycle
```

---

### MissingDependencyError

```go
type MissingDependencyError struct {
    Node       string
    Dependency string
}
```

Indicates a required dependency is not registered.

**Example Error Message**:
```
module 'api-generator' depends on missing module 'parser'
Ensure 'parser' is registered before 'api-generator'
```

---

### SelfReferenceError

```go
type SelfReferenceError struct {
    Node string
}
```

Indicates a node depends on itself.

**Example Error Message**:
```
module 'parser' cannot depend on itself
Remove 'parser' from its dependency list
```

---

## Best Practices

### Module Design

1. **Single Responsibility**: One module = one purpose
2. **Explicit Dependencies**: Declare all dependencies in `DependsOn()`
3. **No Circular Dependencies**: Design acyclic dependency graph
4. **Minimal Dependencies**: Fewer dependencies = better testability
5. **Idempotent Operations**: Process() should be repeatable

### Registration

1. **Register Dependencies First**: Though order doesn't matter for DAG
2. **Validate Early**: Check for cycles before execution
3. **Handle Errors**: Don't ignore registration errors
4. **Log Registration**: Track which modules are loaded

### Dependency Management

1. **Avoid Deep Chains**: Keep dependency chains shallow
2. **Use Events**: Prefer EventBus over dependencies when possible
3. **Document Dependencies**: Explain why each dependency is needed
4. **Test Isolation**: Test modules independently when possible

---

## Examples

### Example 1: Simple Module

```go
package mymodule

import "github.com/kousha/gometa/core"

type MyModule struct{}

func New() *MyModule {
    return &MyModule{}
}

func (m *MyModule) Name() string {
    return "mymodule"
}

func (m *MyModule) DependsOn() []string {
    return []string{"parser"}
}

func (m *MyModule) Priority() int {
    return core.PriorityNormal
}

func (m *MyModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("initializing mymodule")
    return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
    // Get parser output
    data, ok := ctx.Get("parser.output")
    if !ok {
        return fmt.Errorf("parser output not found")
    }

    // Process data
    result := m.processData(data)

    // Store result
    ctx.Set("mymodule.output", result)

    return nil
}

func (m *MyModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("shutting down mymodule")
    return nil
}

func (m *MyModule) processData(data interface{}) interface{} {
    // Implementation
    return data
}
```

### Example 2: Module Registration

```go
func main() {
    // Create registry
    registry := core.NewRegistry()

    // Register modules (order doesn't matter)
    modules := []core.Module{
        parser.New(),
        validator.New(),
        generator.New(),
        builder.New(),
    }

    for _, module := range modules {
        if err := registry.Register(module); err != nil {
            log.Fatalf("failed to register %s: %v", module.Name(), err)
        }
        log.Printf("registered module: %s", module.Name())
    }

    // Get execution order
    ordered, err := registry.GetExecutionOrder()
    if err != nil {
        log.Fatalf("dependency resolution failed: %v", err)
    }

    log.Printf("execution order: %v", moduleNames(ordered))
}

func moduleNames(modules []core.Module) []string {
    names := make([]string, len(modules))
    for i, m := range modules {
        names[i] = m.Name()
    }
    return names
}
```

### Example 3: Parallel Execution

```go
func executeParallel(ctx *core.Context, registry *core.Registry) error {
    // Get parallel groups
    groups, err := registry.GetParallelGroups()
    if err != nil {
        return err
    }

    // Execute each level sequentially, modules within level in parallel
    for level, group := range groups {
        log.Printf("executing level %d with %d modules", level, len(group))

        // Execute group in parallel
        var wg sync.WaitGroup
        errChan := make(chan error, len(group))

        for _, module := range group {
            wg.Add(1)
            go func(m core.Module) {
                defer wg.Done()
                if err := m.Process(ctx); err != nil {
                    errChan <- fmt.Errorf("module %s failed: %w", m.Name(), err)
                }
            }(module)
        }

        wg.Wait()
        close(errChan)

        // Check for errors
        for err := range errChan {
            return err
        }
    }

    return nil
}
```

---

## Related Documents

- [Core API Reference](core-api.md)
- [Context API Reference](context-api.md)
- [EventBus API Reference](eventbus-api.md)
- [Circular Dependency Detection](../CIRCULAR_DEPENDENCY_DETECTION.md)
- [Module Priority System](../MODULE_PRIORITY_SYSTEM.md)

---

**Last Updated**: November 10, 2025
**Version**: 1.0
**Status**: Complete
