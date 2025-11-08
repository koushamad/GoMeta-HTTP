# internal/dag

Directed Acyclic Graph (DAG) package for dependency resolution and topological sorting.

## Package Overview

The dag package provides:
- **Graph**: Thread-safe DAG data structure with RWMutex optimization
- **Topological Sort**: Kahn's algorithm for O(V+E) dependency ordering
- **Cycle Detection**: Automatic circular dependency detection with detailed error messages
- **Level Computation**: Groups nodes by dependency depth for parallel execution
- **Zero Dependencies**: Standard library only

## Installation

```go
import "github.com/kousha/gometa/internal/dag"
```

## Quick Start

### Basic Usage

```go
// Create a new graph
g := dag.NewGraph()

// Add nodes with dependencies
g.AddNode("A", dataA, []string{})           // No dependencies
g.AddNode("B", dataB, []string{"A"})        // Depends on A
g.AddNode("C", dataC, []string{"A", "B"})   // Depends on A and B

// Get topologically sorted order
order, err := g.TopologicalSort()
if err != nil {
    // Handle circular dependency error
    log.Fatal(err)
}

// Process nodes in dependency order
for _, nodeName := range order {
    node, _ := g.GetNode(nodeName)
    // Process node.Data
}
```

### Cycle Detection

```go
g := dag.NewGraph()

// Create cycle: A -> B -> C -> A
g.AddNode("A", nil, []string{})
g.AddNode("B", nil, []string{"A"})
g.AddNode("C", nil, []string{"B"})

// Manually create cycle (normally detected automatically)
g.dependencies["A"] = []string{"C"}

// Check for cycles
if g.HasCycle() {
    fmt.Println("Cycle detected!")
}

// Or get detailed error from TopologicalSort
_, err := g.TopologicalSort()
if circErr, ok := err.(*dag.CircularDependencyError); ok {
    fmt.Println(circErr.Error())
    // Output:
    // Circular dependency detected
    // Cycle: A → C → B → A
    //
    // This means:
    //   - 'A' depends on 'C'
    //   - 'C' depends on 'B'
    //   - 'B' depends on 'A' (creates cycle)
    //
    // To fix: Remove one of these dependencies to break the cycle
}
```

### Level Computation for Parallel Execution

```go
g := dag.NewGraph()

// Level 0: A, B (no dependencies)
g.AddNode("A", nil, []string{})
g.AddNode("B", nil, []string{})

// Level 1: C (depends on A)
g.AddNode("C", nil, []string{"A"})

// Level 2: D (depends on B and C)
g.AddNode("D", nil, []string{"B", "C"})

// Compute levels
levels := g.ComputeLevels()
// levels[0] = ["A", "B"]  // Can run in parallel
// levels[1] = ["C"]       // Run after level 0
// levels[2] = ["D"]       // Run after level 1

// Execute each level in parallel
for levelNum, levelNodes := range levels {
    fmt.Printf("Level %d: %v\n", levelNum, levelNodes)

    // Process all nodes in this level concurrently
    var wg sync.WaitGroup
    for _, nodeName := range levelNodes {
        wg.Add(1)
        go func(name string) {
            defer wg.Done()
            node, _ := g.GetNode(name)
            // Process node.Data
        }(nodeName)
    }
    wg.Wait() // Wait for level to complete before next level
}
```

## API Reference

### Types

#### Graph

Main DAG data structure with thread-safe operations.

```go
type Graph struct {
    // Thread-safe with sync.RWMutex
    mu           sync.RWMutex
    nodes        map[string]*Node
    dependencies map[string][]string
    dependents   map[string][]string
    sorted       []string
    sortedValid  bool
}
```

#### Node

Represents a node in the dependency graph.

```go
type Node struct {
    Name      string      // Node name
    Data      interface{} // Arbitrary data
    DependsOn []string    // Direct dependencies
    Level     int         // Execution level (0 = no dependencies)
}
```

### Functions

#### NewGraph

```go
func NewGraph() *Graph
```

Creates a new empty dependency graph.

**Example:**
```go
g := dag.NewGraph()
```

#### AddNode

```go
func (g *Graph) AddNode(name string, data interface{}, deps []string)
```

Adds a node to the graph with its dependencies.

**Parameters:**
- `name`: Unique identifier for the node
- `data`: Arbitrary data to store (typically a Module)
- `deps`: List of node names this node depends on

**Example:**
```go
g.AddNode("parser", parserModule, []string{})
g.AddNode("generator", generatorModule, []string{"parser"})
```

**Notes:**
- Automatically deduplicates dependencies
- Builds reverse dependency edges for efficient traversal
- Invalidates cached topological sort

#### GetNode

```go
func (g *Graph) GetNode(name string) (*Node, bool)
```

Retrieves a node by name. Thread-safe with RLock.

**Returns:**
- `*Node`: The node if found
- `bool`: True if node exists, false otherwise

**Example:**
```go
node, exists := g.GetNode("parser")
if exists {
    fmt.Println(node.Data)
}
```

#### HasNode

```go
func (g *Graph) HasNode(name string) bool
```

Checks if a node exists in the graph. Thread-safe with RLock.

**Example:**
```go
if g.HasNode("parser") {
    fmt.Println("Parser module registered")
}
```

#### TopologicalSort

```go
func (g *Graph) TopologicalSort() ([]string, error)
```

Returns nodes in dependency order using Kahn's algorithm.

**Time Complexity:** O(V + E) where V = nodes, E = dependencies

**Returns:**
- `[]string`: Ordered list of node names
- `error`: CircularDependencyError if cycle detected

**Example:**
```go
order, err := g.TopologicalSort()
if err != nil {
    log.Fatal(err)
}

for _, nodeName := range order {
    // Process in dependency order
}
```

**Features:**
- Cached results for performance
- Automatic cycle detection
- Deterministic ordering

#### HasCycle

```go
func (g *Graph) HasCycle() bool
```

Checks if the graph contains a circular dependency.

**Example:**
```go
if g.HasCycle() {
    fmt.Println("Circular dependency detected!")
}
```

#### ComputeLevels

```go
func (g *Graph) ComputeLevels() [][]string
```

Groups nodes by dependency depth for parallel execution.

**Returns:** Slice of slices where each inner slice contains node names at that level.

**Example:**
```go
levels := g.ComputeLevels()
// levels[0] = nodes with no dependencies
// levels[1] = nodes depending only on level 0
// levels[N] = nodes depending only on levels 0..N-1
```

#### InvalidateCache

```go
func (g *Graph) InvalidateCache()
```

Invalidates the cached topological sort result.

**When to use:** After external modifications to the graph structure.

**Example:**
```go
g.InvalidateCache()
```

### Error Types

#### CircularDependencyError

```go
type CircularDependencyError struct {
    Cycle []string // Nodes involved in the cycle
}
```

Indicates a cycle in the dependency graph with detailed explanation.

**Error Message Format:**
```
Circular dependency detected
Cycle: A → B → C → A

This means:
  - 'A' depends on 'B'
  - 'B' depends on 'C'
  - 'C' depends on 'A' (creates cycle)

To fix: Remove one of these dependencies to break the cycle
```

#### MissingDependencyError

```go
type MissingDependencyError struct {
    Node       string // Node with missing dependency
    Dependency string // The missing dependency
}
```

Indicates a required dependency is not registered.

#### SelfReferenceError

```go
type SelfReferenceError struct {
    Node string // Node that references itself
}
```

Indicates a node depends on itself.

## Configuration

No configuration required - works out of the box.

## Advanced Usage

### Concurrent Graph Access

The Graph type is thread-safe for concurrent reads and writes:

```go
g := dag.NewGraph()

// Safe to call from multiple goroutines
var wg sync.WaitGroup

for i := 0; i < 10; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        g.TopologicalSort()
        g.HasNode("A")
        g.GetNode("B")
        g.ComputeLevels()
    }()
}

wg.Wait()
```

### Diamond Dependencies

```go
g := dag.NewGraph()

// Diamond: D depends on B and C, both depend on A
//     A
//    / \
//   B   C
//    \ /
//     D

g.AddNode("A", nil, []string{})
g.AddNode("B", nil, []string{"A"})
g.AddNode("C", nil, []string{"A"})
g.AddNode("D", nil, []string{"B", "C"})

order, _ := g.TopologicalSort()
// Possible orders: [A, B, C, D] or [A, C, B, D]
// Both are valid - A must be first, D must be last
```

### Complex Dependency Graph

```go
g := dag.NewGraph()

// Complex graph:
// A, B (no deps)
// C (deps: A)
// D (deps: A, B)
// E (deps: C, D)
// F (deps: E)

g.AddNode("A", nil, []string{})
g.AddNode("B", nil, []string{})
g.AddNode("C", nil, []string{"A"})
g.AddNode("D", nil, []string{"A", "B"})
g.AddNode("E", nil, []string{"C", "D"})
g.AddNode("F", nil, []string{"E"})

order, _ := g.TopologicalSort()
// Guarantees:
// - A before C, D, E, F
// - B before D, E, F
// - C before E, F
// - D before E, F
// - E before F
```

## Testing

### Unit Tests

```bash
# Run tests
go test ./internal/dag/...

# With coverage
go test -cover ./internal/dag/...

# With race detection
go test -race ./internal/dag/...

# Verbose output
go test -v ./internal/dag/...
```

### Coverage

Current coverage: **95.2%**

Test suite includes:
- Basic graph operations
- Topological sorting
- Cycle detection (simple and complex)
- Level computation
- Concurrent access
- Error formatting
- Edge cases (empty graph, single node, etc.)

## Performance

### Time Complexity

| Operation | Complexity | Notes |
|-----------|------------|-------|
| AddNode | O(D) | D = number of dependencies |
| GetNode | O(1) | Hash map lookup |
| HasNode | O(1) | Hash map lookup |
| TopologicalSort | O(V + E) | V = nodes, E = edges (Kahn's algorithm) |
| ComputeLevels | O(V * E) | Worst case, iterative level computation |
| HasCycle | O(V + E) | DFS-based cycle detection |

### Space Complexity

| Structure | Complexity | Notes |
|-----------|------------|-------|
| Graph storage | O(V + E) | Nodes + edges |
| Sorted cache | O(V) | Cached topological order |
| Levels cache | O(V) | Level assignments |

### Optimization Features

- **Cached Sorting**: TopologicalSort caches results for repeated calls
- **RWMutex**: Read-heavy workloads use RLock for concurrent access
- **Deduplication**: Automatically removes duplicate dependencies
- **Deterministic Output**: Stable sorting within levels

## Best Practices

### 1. Use Descriptive Node Names

```go
// Good: Clear, descriptive names
g.AddNode("parser", parserModule, []string{})
g.AddNode("validator", validatorModule, []string{"parser"})

// Avoid: Generic names
g.AddNode("m1", module1, []string{})
g.AddNode("m2", module2, []string{"m1"})
```

### 2. Declare Dependencies Explicitly

```go
// Good: Clear dependency declaration
g.AddNode("generator", gen, []string{"parser", "validator"})

// Avoid: Implicit dependencies
g.AddNode("generator", gen, []string{})
// Assumes parser and validator already ran
```

### 3. Check for Cycles Early

```go
// Good: Validate after building graph
g.AddNode("A", nil, []string{})
g.AddNode("B", nil, []string{"A"})
g.AddNode("C", nil, []string{"B"})

if g.HasCycle() {
    log.Fatal("Cycle detected - fix dependencies")
}
```

### 4. Use ComputeLevels for Parallelism

```go
// Good: Process independent nodes in parallel
levels := g.ComputeLevels()
for _, levelNodes := range levels {
    // Process levelNodes concurrently
}

// Avoid: Sequential processing when parallel is safe
order, _ := g.TopologicalSort()
for _, node := range order {
    // Processes sequentially even when parallel possible
}
```

### 5. Handle Errors Gracefully

```go
// Good: Specific error handling
order, err := g.TopologicalSort()
if err != nil {
    if circErr, ok := err.(*dag.CircularDependencyError); ok {
        log.Printf("Cycle: %v", circErr.Cycle)
        return fmt.Errorf("fix circular dependency: %w", err)
    }
    return err
}

// Avoid: Generic error handling
order, err := g.TopologicalSort()
if err != nil {
    log.Fatal(err) // Loses cycle information
}
```

## Migration from core/dag

If migrating from `core.DependencyGraph`:

```go
// Old (core package)
import "github.com/kousha/gometa/core"

graph := core.NewDependencyGraph()
graph.AddNode("A", moduleA, []string{})

// New (internal/dag package)
import "github.com/kousha/gometa/internal/dag"

graph := dag.NewGraph()
graph.AddNode("A", moduleA, []string{})

// API is identical, only import path changed
```

## Dependencies

- Standard library only
- No external dependencies

## License

Part of GoMeta-HTTP project.

## Contributing

See main project CONTRIBUTING.md for guidelines.

---

**Package**: internal/dag
**Version**: 1.0.0
**Coverage**: 95.2%
**Test Count**: 18 unit tests
**Last Updated**: 2025-11-07

Part of Phase 1 Core Foundation Refactoring.
