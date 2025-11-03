---
title: "GoMeta Circular Dependency Detection"
type: "Guide"
description: "Automatic circular dependency detection using DFS and Kahn's algorithm to prevent deadlocks and ensure valid module execution order with actionable error messages"
status: "published"
phase: "1"
priority: "P1"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "dependencies"
  - "dag"
  - "algorithms"
  - "validation"
  - "error-detection"
  - "phase-1"
audience:
  - "developers"
  - "module-authors"
complexity: "advanced"
dependencies:
  - "core/dag.go"
  - "core/registry.go"
related_documents:
  - "docs/MODULE_PRIORITY_SYSTEM.md"
  - "VALIDATION.md"
---

# Circular Dependency Detection

## Overview

GoMeta's module system automatically detects circular dependencies in your module dependency graph, preventing deadlocks and ensuring valid execution order. This feature uses proven graph algorithms (DFS + Kahn's algorithm) to detect cycles early with clear, actionable error messages.

## What is a Circular Dependency?

A circular dependency occurs when modules depend on each other in a cycle:

```
Module A depends on Module B
Module B depends on Module C
Module C depends on Module A  ← Creates a cycle!
```

This prevents determining a valid execution order and must be detected before module execution begins.

## How It Works

### Detection Algorithm

GoMeta uses two complementary algorithms:

1. **Kahn's Algorithm** for topological sorting with O(V + E) complexity
2. **Depth-First Search (DFS)** to find and report the exact cycle path when detected

### Detection Points

Circular dependencies are detected at two key points:

#### 1. During Module Registration (`Register()`)

**Self-reference detection:**
```go
registry.Register(newModuleWithDeps("parser", "parser"))
// Error: module 'parser' cannot depend on itself
```

**Missing dependency detection:**
```go
registry.Register(newModuleWithDeps("generator", "parser"))
// Error: module 'generator' depends on missing module 'parser'
// Ensure 'parser' is registered before 'generator'
```

#### 2. During Execution Order Resolution (`GetExecutionOrder()`)

Full circular dependency detection happens when computing the topological sort:

```go
modules, err := registry.GetExecutionOrder()
if err != nil {
    // Circular dependency detected
    fmt.Println(err)
}
```

## Error Messages

### Simple Cycle (2 Modules)

```
Circular dependency detected
Cycle: parser → generator → parser

This means:
  - 'parser' depends on 'generator'
  - 'generator' depends on 'parser' (creates cycle)

To fix: Remove one of these dependencies to break the cycle
```

### Complex Cycle (Multiple Modules)

```
Circular dependency detected
Cycle: parser → generator → template → validator → parser

This means:
  - 'parser' depends on 'generator'
  - 'generator' depends on 'template'
  - 'template' depends on 'validator'
  - 'validator' depends on 'parser' (creates cycle)

To fix: Remove one of these dependencies to break the cycle
```

### Self-Reference

```
module 'parser' cannot depend on itself
Fix in parser module:
  func (m *parserModule) DependsOn() []string {
      return []string{} // Remove 'parser' from list
  }
```

## How to Fix Circular Dependencies

### Strategy 1: Remove Unnecessary Dependency

If one dependency in the cycle isn't truly needed, remove it:

```go
// Before: parser → generator → parser
type GeneratorModule struct{}

func (m *GeneratorModule) DependsOn() []string {
    return []string{"parser"}  // ← Remove this if not truly needed
}
```

### Strategy 2: Introduce a Third Module

Break the cycle by extracting shared functionality:

```go
// Before: A → B → A (cycle)
// After:  A → Common, B → Common (no cycle)

type CommonModule struct{}  // New shared module

func (m *CommonModule) DependsOn() []string {
    return []string{}  // No dependencies
}

type ModuleA struct{}
func (m *ModuleA) DependsOn() []string {
    return []string{"common"}  // Depend on shared module
}

type ModuleB struct{}
func (m *ModuleB) DependsOn() []string {
    return []string{"common"}  // Both depend on common
}
```

### Strategy 3: Use Context for Communication

Instead of direct module dependencies, use the shared Context:

```go
// Instead of: generator depends on parser
// Use Context to share parsed data

// In Parser module:
func (m *Parser) Process(ctx *Context) error {
    models := m.parse()
    ctx.Set("models", models)  // Share via context
    return nil
}

// In Generator module (no dependency on Parser):
func (m *Generator) Process(ctx *Context) error {
    models := ctx.Get("models")  // Read from context
    // ... generate code
    return nil
}
```

## Examples

### Example 1: Successful Registration (No Cycle)

```go
registry := NewRegistry()

// Linear dependency chain: parser → validator → generator
registry.Register(newModuleWithDeps("parser"))
registry.Register(newModuleWithDeps("validator", "parser"))
registry.Register(newModuleWithDeps("generator", "validator"))

modules, err := registry.GetExecutionOrder()
// Success: [parser, validator, generator]
```

### Example 2: Detected Cycle

```go
registry := NewRegistry()

// Create a cycle
registry.Register(newModuleWithDeps("parser"))
registry.Register(newModuleWithDeps("generator", "parser"))
registry.Register(newModuleWithDeps("template", "generator"))

// Manually create cycle for demonstration
// (In practice, Register() would prevent this)
registry.graph.dependencies["parser"] = []string{"template"}

modules, err := registry.GetExecutionOrder()
// Error: Circular dependency detected
// Cycle: parser → template → generator → parser
```

### Example 3: Diamond Pattern (Valid, Not a Cycle)

```go
registry := NewRegistry()

// Diamond pattern is NOT a cycle
//     A
//    / \
//   B   C
//    \ /
//     D

registry.Register(newModuleWithDeps("A"))
registry.Register(newModuleWithDeps("B", "A"))
registry.Register(newModuleWithDeps("C", "A"))
registry.Register(newModuleWithDeps("D", "B", "C"))

modules, err := registry.GetExecutionOrder()
// Success: [A, B, C, D] or [A, C, B, D]
// (B and C can run in parallel)
```

### Example 4: Handling Errors

```go
registry := NewRegistry()

// Attempt to register module with circular dependency
err := registry.Register(newModuleWithDeps("generator", "parser"))
if err != nil {
    var missingErr *MissingDependencyError
    if errors.As(err, &missingErr) {
        fmt.Printf("Missing dependency: %s requires %s\n",
            missingErr.Module, missingErr.Dependency)
        // Fix: Register parser first, then generator
    }
}

// Later, check for cycles
modules, err := registry.GetExecutionOrder()
if err != nil {
    var circularErr *CircularDependencyError
    if errors.As(err, &circularErr) {
        fmt.Printf("Cycle detected: %v\n", circularErr.Cycle)
        // Fix: Remove one dependency from the cycle
    }
}
```

## Error Types

### CircularDependencyError

Indicates a cycle in the dependency graph.

```go
type CircularDependencyError struct {
    Cycle []string // Modules involved in the cycle (e.g., ["A", "B", "C", "A"])
}
```

### MissingDependencyError

Indicates a required dependency is not registered.

```go
type MissingDependencyError struct {
    Module     string // Module that has the missing dependency
    Dependency string // The missing dependency
}
```

### SelfReferenceError

Indicates a module depends on itself.

```go
type SelfReferenceError struct {
    Module string // Module that references itself
}
```

## Best Practices

1. **Register modules in dependency order when possible**
   ```go
   registry.Register(parserModule)     // No dependencies first
   registry.Register(generatorModule)  // Then dependent modules
   ```

2. **Keep dependency chains shallow**
   - Avoid deep dependency chains (A → B → C → D → E)
   - Prefer flat structures with parallel modules

3. **Use Context for data sharing**
   - Don't create dependencies just to share data
   - Use `ctx.Set()` and `ctx.Get()` instead

4. **Validate early in development**
   ```go
   if err := registry.Validate(); err != nil {
       log.Fatal("Dependency validation failed:", err)
   }
   ```

5. **Document module dependencies**
   ```go
   // GeneratorModule depends on ParserModule and TemplateModule
   // to generate code from parsed models using templates.
   func (m *GeneratorModule) DependsOn() []string {
       return []string{"parser", "template"}
   }
   ```

## Performance

- **Time Complexity**: O(V + E) where V = modules, E = dependencies
- **Space Complexity**: O(V) for visited tracking
- **Cache**: Topological sort is cached until graph changes
- **Early Termination**: Detection stops after finding first cycle

## Testing

The circular dependency detection is thoroughly tested with:

- **Simple cycles**: 2-node cycles (A → B → A)
- **Complex cycles**: Multi-node cycles (A → B → C → D → A)
- **Self-references**: Module depending on itself (A → A)
- **Diamond patterns**: Valid non-cycle graphs
- **Large graphs**: 100+ module performance tests
- **Concurrent access**: Thread-safety validation

See `core/registry_dag_test.go` for comprehensive test suite.

## Integration with Runtime

The Runtime automatically uses dependency-aware execution:

```go
runtime := NewRuntime(config)

// Register modules in any order
runtime.Register(generatorModule)  // Depends on parser
runtime.Register(builderModule)    // Depends on generator
runtime.Register(parserModule)     // No dependencies

// Init, Run, and Shutdown use correct dependency order
runtime.Init()      // Executes: parser → generator → builder
runtime.Run()       // Same order
runtime.Shutdown()  // Reverse: builder → generator → parser
```

## Troubleshooting

### "Circular dependency detected"

**Cause**: Your modules form a cycle in the dependency graph.

**Solution**:
1. Examine the cycle path shown in the error
2. Identify which dependency is unnecessary
3. Remove that dependency or refactor to use Context

### "Missing module dependency"

**Cause**: Module depends on a module that isn't registered yet.

**Solution**: Register dependencies before their dependents:
```go
registry.Register(dependencyModule)  // First
registry.Register(dependentModule)   // Second
```

### "Module cannot depend on itself"

**Cause**: Module lists itself in DependsOn().

**Solution**: Remove self-reference from DependsOn():
```go
func (m *MyModule) DependsOn() []string {
    return []string{"other"}  // Don't include "my" here
}
```

## Related Documentation

- [Registry System](REGISTRY.md) - Module registration and lifecycle
- [Dependency Graph](DAG.md) - Graph implementation details
- [Module System](MODULES.md) - Creating and registering modules
- [Runtime Execution](RUNTIME.md) - Module execution lifecycle

## References

- **Kahn's Algorithm**: [Topological Sorting](https://en.wikipedia.org/wiki/Topological_sorting#Kahn's_algorithm)
- **DFS Cycle Detection**: [Depth-First Search](https://en.wikipedia.org/wiki/Depth-first_search)
- **Graph Theory**: [Directed Acyclic Graphs](https://en.wikipedia.org/wiki/Directed_acyclic_graph)
