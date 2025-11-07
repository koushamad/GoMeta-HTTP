# internal/dag

Directed Acyclic Graph (DAG) package for dependency resolution and topological sorting in GoMeta.

## Package Overview

This package provides a thread-safe DAG implementation for managing module dependencies with automatic cycle detection and topological sorting using Kahn's algorithm.

## Features

- **Topological Sorting**: O(V+E) Kahn's algorithm for dependency ordering
- **Cycle Detection**: Automatic detection with detailed cycle path reporting
- **Parallel Execution Groups**: ComputeLevels() for identifying parallelizable tasks
- **Thread-Safe**: All operations protected with sync.RWMutex
- **Priority Support**: Sort nodes by priority when no dependency constraints exist
- **Comprehensive Error Types**: CircularDependencyError, MissingDependencyError, SelfReferenceError

## Usage

```go
import "github.com/kousha/gometa/internal/dag"

// Create graph
g := dag.NewGraph()

// Add nodes with dependencies
g.AddNode("A", moduleA, []string{})           // No dependencies
g.AddNode("B", moduleB, []string{"A"})        // Depends on A
g.AddNode("C", moduleC, []string{"A", "B"})   // Depends on A and B

// Get topological sort (execution order)
order, err := g.TopologicalSort()
if err != nil {
    // Handle circular dependency
    if circErr, ok := err.(*dag.CircularDependencyError); ok {
        fmt.Printf("Cycle detected: %v\n", circErr.Cycle)
    }
    return err
}

// Execute in order
for _, name := range order {
    node, _ := g.GetNode(name)
    // Process node...
}
```

## Parallel Execution

```go
// Get groups that can run in parallel
levels := g.ComputeLevels()

for levelNum, levelNodes := range levels {
    fmt.Printf("Level %d (can run in parallel):\n", levelNum)

    // All nodes in this level can execute concurrently
    var wg sync.WaitGroup
    for _, nodeName := range levelNodes {
        wg.Add(1)
        go func(name string) {
            defer wg.Done()
            node, _ := g.GetNode(name)
            // Process node...
        }(nodeName)
    }
    wg.Wait()
}
```

## API Reference

### Graph Creation
- `NewGraph()` - Create new DAG instance

### Node Operations
- `AddNode(name, data, deps)` - Add node with dependencies
- `GetNode(name)` - Retrieve node by name
- `HasNode(name)` - Check if node exists

### Sorting & Analysis
- `TopologicalSort()` - Get dependency-ordered list of node names
- `HasCycle()` - Check for circular dependencies
- `ComputeLevels()` - Get nodes grouped by dependency level

### Cache Management
- `InvalidateCache()` - Force recomputation on next sort

## Error Types

```go
// Circular dependency detected
type CircularDependencyError struct {
    Cycle []string  // Path showing the cycle
}

// Missing dependency
type MissingDependencyError struct {
    Node       string  // Node that has missing dependency
    Dependency string  // The missing dependency
}

// Self-reference
type SelfReferenceError struct {
    Node string  // Node that references itself
}
```

## Status

✅ **Complete** - Migrated from core/dag.go with full test coverage (18 tests, 95.2% coverage)

## Testing

```bash
go test ./internal/dag -v
go test ./internal/dag -race  # Race condition testing
```

All tests pass with zero race conditions detected.

## Performance

- Topological Sort: O(V + E) time complexity
- Cycle Detection: O(V + E) time complexity
- Thread-safe with RWMutex optimization for read-heavy workloads
- Cached results for repeated sorting (invalidated on graph changes)

## Related

- Public API: `core/dag.go` provides backward compatibility wrapper
- Used by: `core/registry.go` for module dependency resolution
- Phase 1 Core Foundation Refactoring
