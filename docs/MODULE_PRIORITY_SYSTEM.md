---
title: "GoMeta Module Priority System"
type: "Reference"
description: "Module priority system for controlling execution order of independent modules with P0-P3 priority levels, dependency precedence, and deterministic ordering"
status: "published"
phase: "1"
priority: "P1"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "priorities"
  - "modules"
  - "execution-order"
  - "dag"
  - "scheduling"
  - "phase-1"
audience:
  - "developers"
  - "module-authors"
  - "architects"
complexity: "intermediate"
dependencies:
  - "core/module.go"
  - "core/registry.go"
  - "core/dag.go"
related_documents:
  - "docs/PRIORITY_SYSTEM_USER_GUIDE.md"
  - "docs/CIRCULAR_DEPENDENCY_DETECTION.md"
  - "docs/PIPELINE_STAGES.md"
---

# Module Priority System

## Overview

The Module Priority System allows controlling the execution order of independent modules in the GoMeta framework. When multiple modules have no dependency relationships, the priority system determines which modules execute first.

This feature enhances the Directed Acyclic Graph (DAG) based dependency resolution without breaking existing functionality. It is fully backward compatible - modules that don't implement Priority() will use a default priority.

## Key Principles

1. **Dependencies Always Win**: Dependency constraints take absolute precedence over priority. If module A depends on module B, then B will always execute before A, regardless of their priorities.

2. **Priority Determines Order**: When modules are independent (no dependencies between them), they are ordered by priority. Higher priority modules (lower numeric values) execute first.

3. **Deterministic Ordering**: Modules with the same priority are ordered alphabetically by name for deterministic, reproducible results.

## Priority Levels

Four priority levels are defined in the core package:

```go
const (
    PriorityCritical = 0  // P0: Infrastructure modules
    PriorityHigh     = 1  // P1: Core modules
    PriorityNormal   = 2  // P2: Extension modules
    PriorityLow      = 3  // P3: Optional modules
)
```

### P0 - Critical (Priority = 0)

Use for essential infrastructure modules that other modules depend on:
- Logger initialization
- Configuration loading
- Core context setup
- Database connection pools

Example:
```go
func (m *LoggerModule) Priority() int {
    return core.PriorityCritical
}
```

### P1 - High (Priority = 1)

Use for core business logic modules:
- Parser (reads and extracts model metadata)
- Generator (creates code from templates)
- Template engine
- Validation engine

Example:
```go
func (m *ParserModule) Priority() int {
    return core.PriorityHigh
}
```

### P2 - Normal (Priority = 2)

Use for extension features and optional modules:
- Policy generator (authorization rules)
- Admin UI metadata generator
- CLI command registration
- Plugin loaders

Example:
```go
func (m *AdminModule) Priority() int {
    return core.PriorityNormal
}
```

### P3 - Low (Priority = 3)

Use for optional and non-critical features:
- Metrics collection
- Performance profiling
- Debugging tools
- Cache warming

Example:
```go
func (m *MetricsModule) Priority() int {
    return core.PriorityLow
}
```

## Module Interface

All modules must implement the Module interface, which now includes the Priority() method:

```go
type Module interface {
    Name() string
    DependsOn() []string
    Priority() int  // NEW
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

## Implementation Examples

### Basic High-Priority Module

```go
package parser

import "github.com/kousha/gometa/core"

type Parser struct{}

func (p *Parser) Name() string {
    return "parser"
}

func (p *Parser) DependsOn() []string {
    return core.NoDependencies()
}

func (p *Parser) Priority() int {
    return core.PriorityHigh  // Core module
}

func (p *Parser) Init(ctx *core.Context) error {
    ctx.Logger.Info("Parser initialized")
    return nil
}

func (p *Parser) Process(ctx *core.Context) error {
    // Parse models
    return nil
}

func (p *Parser) Shutdown(ctx *core.Context) error {
    return nil
}
```

### Module with Dependencies and Custom Priority

```go
type Generator struct{}

func (g *Generator) Name() string {
    return "generator"
}

func (g *Generator) DependsOn() []string {
    return []string{"parser"}  // Depends on parser
}

func (g *Generator) Priority() int {
    return core.PriorityHigh  // Still high priority
}

func (g *Generator) Init(ctx *core.Context) error {
    // Will only be called after parser is initialized
    return nil
}

// ... rest of implementation
```

### Optional Low-Priority Module

```go
type Metrics struct{}

func (m *Metrics) Name() string {
    return "metrics"
}

func (m *Metrics) DependsOn() []string {
    return core.NoDependencies()
}

func (m *Metrics) Priority() int {
    return core.PriorityLow  // Optional feature
}

// ... rest of implementation
```

## Execution Order Determination

The Registry uses the DependencyGraph to compute execution order with priority awareness:

```go
// Get modules in topologically sorted order
// Dependencies are respected, priority determines independent module order
modules, err := registry.GetExecutionOrder()
if err != nil {
    // Handle circular dependency or other errors
}
```

### Algorithm: Priority-Aware Topological Sort

The topological sort algorithm works as follows:

1. **Initialize**: Calculate in-degree (number of dependencies) for each module
2. **Queue**: Collect all modules with in-degree 0 (no dependencies)
3. **Sort**: Sort the queue by priority (lower number = higher priority), using name as tiebreaker
4. **Process**:
   - Take the first module from the queue
   - Add to result
   - Reduce in-degree of all dependent modules
   - When a module's in-degree reaches 0, insert it into queue at correct priority position
5. **Cycle Detection**: If not all modules are processed, a cycle exists

### Example Execution

Given these modules:

| Module   | Priority | Dependencies |
|----------|----------|--------------|
| logger   | P0 (0)   | none         |
| config   | P0 (0)   | none         |
| parser   | P1 (1)   | config       |
| generator| P1 (1)   | parser       |
| metrics  | P3 (3)   | none         |

Execution order will be: `config → logger → parser → generator → metrics`

Why this order?
1. `config` and `logger` have in-degree 0 and priority 0. Alphabetically, config < logger
2. `parser` becomes available after config is processed
3. `generator` becomes available after parser is processed
4. `metrics` has priority 3 (lowest), so executes last

## API Reference

### Core Constants

```go
const (
    PriorityCritical = 0
    PriorityHigh     = 1
    PriorityNormal   = 2
    PriorityLow      = 3
)
```

### Helper Functions

```go
// DefaultPriority returns the default priority for new modules
func DefaultPriority() int {
    return PriorityHigh
}

// NoDependencies is a convenience helper for modules with no dependencies
func NoDependencies() []string {
    return []string{}
}
```

### Registry Methods

```go
// GetExecutionOrder returns modules in dependency and priority order
func (r *Registry) GetExecutionOrder() ([]Module, error)

// GetParallelGroups returns modules grouped by dependency level
// Modules in the same group can potentially execute in parallel
func (r *Registry) GetParallelGroups() ([][]Module, error)

// Validate checks for dependency errors without executing
func (r *Registry) Validate() error
```

## Best Practices

### 1. Use Priority Sparingly

Prefer explicit dependencies over priority. Dependencies are more maintainable and explicit:

```go
// Good: Explicit dependency
func (m *Generator) DependsOn() []string {
    return []string{"parser"}
}

// Avoid: Relying only on priority
func (m *Generator) DependsOn() []string {
    return []string{}  // No dependency, relying on priority alone
}
```

### 2. Choose Appropriate Priority Levels

Match priority to module type:

```go
// Infrastructure module - should be Critical
func (m *Logger) Priority() int {
    return core.PriorityCritical
}

// Core feature - should be High
func (m *Parser) Priority() int {
    return core.PriorityHigh
}

// Extension feature - should be Normal
func (m *Admin) Priority() int {
    return core.PriorityNormal
}

// Optional feature - should be Low
func (m *Cache) Priority() int {
    return core.PriorityLow
}
```

### 3. Document Priority Decisions

Add comments explaining why a specific priority was chosen:

```go
func (m *Database) Priority() int {
    // Critical: Many modules depend on database connection pool
    // Must initialize before parser and other data-dependent modules
    return core.PriorityCritical
}
```

### 4. Test Priority Ordering

Write tests to verify priority-based execution order:

```go
func TestModuleExecutionOrder(t *testing.T) {
    registry := core.NewRegistry()

    // Register modules
    registry.Register(&LoggerModule{})
    registry.Register(&ParserModule{})
    registry.Register(&MetricsModule{})

    // Get execution order
    modules, err := registry.GetExecutionOrder()
    if err != nil {
        t.Fatalf("Failed to get execution order: %v", err)
    }

    // Verify priority-based order
    if modules[0].Name() != "logger" {
        t.Errorf("Logger should execute first")
    }
}
```

### 5. Avoid Priority Cycles

While priority itself can't create cycles (dependencies do that), ensure priority choices don't conflict with logical module flow:

```go
// Avoid: Metrics tries to use parser data but has higher priority
type Metrics struct{}

func (m *Metrics) Priority() int {
    return core.PriorityHigh  // Should be PriorityLow
}

func (m *Metrics) Process(ctx *core.Context) error {
    // Tries to read parser output, but parser hasn't run yet!
    models := ctx.Get("models")
}
```

## Performance Characteristics

The priority system adds minimal overhead:

- **Time Complexity**: O(V + E + V log V) where V = modules, E = dependencies
  - Topological sort: O(V + E)
  - Priority sorting: O(V log V)
- **Space Complexity**: O(V + E) for graph representation

Benchmarks show:

```
BenchmarkPrioritySorting-8: 377.9 ns/op
BenchmarkDependencyResolutionWithPriority-8: 43.41 ns/op
```

The overhead is negligible for typical use cases (< 100 modules).

## Compatibility

### Backward Compatibility

The priority system is fully backward compatible. Existing code continues to work:

- Modules without Priority() will cause a compile error that's easy to fix (just add the method)
- Old registrations continue to work after adding Priority()
- Dependencies are always respected, so behavior is predictable

### Migration Guide

To add priority support to existing modules:

```go
// Before
func (m *MyModule) DependsOn() []string {
    return []string{}
}

// After - just add this method
func (m *MyModule) Priority() int {
    return core.PriorityHigh  // Or appropriate level
}
```

## Troubleshooting

### Module Executes Out of Order

**Problem**: A module executes before another module that has no explicit dependency on it.

**Cause**: Priority ordering is working as designed. Modules execute in priority order when independent.

**Solution**: Add explicit dependency if order matters:

```go
func (m *MyModule) DependsOn() []string {
    return []string{"other-module"}  // Make dependency explicit
}
```

### Circular Dependency Error

**Problem**: Getting "circular dependency detected" error even though priority seems right.

**Cause**: Circular dependencies are detected and reported. They're independent of priority.

**Solution**: Review your dependencies and remove the cycle:

```
parser → validator → template → parser (cycle!)
```

### Performance Issues

**Problem**: Module execution is slow.

**Cause**: Unlikely from priority system. More likely: module implementation or dependencies.

**Solution**: Use GetParallelGroups() to identify modules that can run in parallel.

## See Also

- [Dependency Graph Documentation](./DAG_SYSTEM.md)
- [Circular Dependency Detection](./CIRCULAR_DEPENDENCY_DETECTION.md)
- [Module System Architecture](./ARCHITECTURE.md)
