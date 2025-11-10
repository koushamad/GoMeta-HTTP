package dag

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Graph manages a directed acyclic graph (DAG) for dependency resolution.
// It uses Kahn's algorithm for topological sorting and provides thread-safe
// concurrent access with RWMutex optimization for read-heavy workloads.
type Graph struct {
	mu           sync.RWMutex
	nodes        map[string]*Node    // name → node metadata
	dependencies map[string][]string // node → its dependencies (forward edges)
	dependents   map[string][]string // node → nodes that depend on it (reverse edges)
	sorted       []string            // cached topologically sorted order
	sortedValid  bool                // true if cached sort is still valid
}

// Node represents a node in the dependency graph with metadata.
type Node struct {
	Name      string      // Node name
	Data      interface{} // Node data (typically a Module)
	DependsOn []string    // Direct dependencies
	Level     int         // Execution level (0 = no dependencies)
}

// NewGraph creates a new empty dependency graph.
func NewGraph() *Graph {
	return &Graph{
		nodes:        make(map[string]*Node),
		dependencies: make(map[string][]string),
		dependents:   make(map[string][]string),
		sorted:       nil,
		sortedValid:  false,
	}
}

// AddNode adds a node to the graph with its dependencies.
// This method is not thread-safe and should be called while holding a write lock.
func (g *Graph) AddNode(name string, data interface{}, deps []string) {
	// Normalize nil to empty slice
	if deps == nil {
		deps = []string{}
	}

	// Deduplicate dependencies
	deps = g.deduplicate(deps)

	// Create node
	node := &Node{
		Name:      name,
		Data:      data,
		DependsOn: deps,
		Level:     -1, // Will be computed during level computation
	}

	g.nodes[name] = node
	g.dependencies[name] = deps

	// Build reverse edges (dependents)
	for _, dep := range deps {
		g.dependents[dep] = append(g.dependents[dep], name)
	}

	// Invalidate cache
	g.sortedValid = false
}

// GetNode retrieves a node by name.
// Returns the node and true if found, nil and false otherwise.
func (g *Graph) GetNode(name string) (*Node, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	node, exists := g.nodes[name]
	return node, exists
}

// HasNode checks if a node exists in the graph.
func (g *Graph) HasNode(name string) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()

	_, exists := g.nodes[name]
	return exists
}

// InvalidateCache invalidates the cached topological sort result.
func (g *Graph) InvalidateCache() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sortedValid = false
}

// deduplicate removes duplicate dependencies from a slice.
func (g *Graph) deduplicate(deps []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	for _, dep := range deps {
		if !seen[dep] {
			seen[dep] = true
			result = append(result, dep)
		}
	}
	return result
}

// ComputeLevels groups nodes by dependency depth for parallel execution.
// Level 0: nodes with no dependencies
// Level N: nodes that depend only on nodes in levels 0..N-1
// Returns slice of slices where each inner slice contains node names at that level.
func (g *Graph) ComputeLevels() [][]string {
	g.mu.Lock()
	defer g.mu.Unlock()

	if len(g.nodes) == 0 {
		return [][]string{}
	}

	// Initialize levels
	levels := make(map[string]int)
	for name := range g.nodes {
		levels[name] = -1
	}

	// Level 0: nodes with no dependencies
	for name, deps := range g.dependencies {
		if len(deps) == 0 {
			levels[name] = 0
			g.nodes[name].Level = 0
		}
	}

	// Iteratively compute levels
	changed := true
	for changed {
		changed = false

		for name, currentLevel := range levels {
			if currentLevel >= 0 {
				continue // Already computed
			}

			// Check if all dependencies have levels
			maxDepLevel := -1
			allDepsHaveLevel := true

			for _, dep := range g.dependencies[name] {
				depLevel, exists := levels[dep]
				if !exists || depLevel < 0 {
					allDepsHaveLevel = false
					break
				}
				if depLevel > maxDepLevel {
					maxDepLevel = depLevel
				}
			}

			if allDepsHaveLevel {
				levels[name] = maxDepLevel + 1
				g.nodes[name].Level = maxDepLevel + 1
				changed = true
			}
		}
	}

	// Group by level
	maxLevel := 0
	for _, level := range levels {
		if level > maxLevel {
			maxLevel = level
		}
	}

	result := make([][]string, maxLevel+1)
	for name, level := range levels {
		if level >= 0 {
			result[level] = append(result[level], name)
		}
	}

	// Sort within each level for determinism
	for i := range result {
		sort.Strings(result[i])
	}

	return result
}

// Error Types

// CircularDependencyError indicates a cycle in the dependency graph.
type CircularDependencyError struct {
	Cycle []string // Nodes involved in the cycle
}

// Error returns a human-readable error message with cycle visualization.
func (e *CircularDependencyError) Error() string {
	if len(e.Cycle) == 0 {
		return "circular dependency detected"
	}

	// Format: A → B → C → A
	cycleStr := strings.Join(e.Cycle, " → ")

	// Build detailed explanation
	var explanation strings.Builder
	explanation.WriteString(fmt.Sprintf("Circular dependency detected\nCycle: %s\n\n", cycleStr))

	// Add "This means:" section explaining each dependency
	if len(e.Cycle) > 1 {
		explanation.WriteString("This means:\n")
		for i := 0; i < len(e.Cycle)-1; i++ {
			from := e.Cycle[i]
			to := e.Cycle[i+1]

			// Special handling for the cycle-closing edge
			if i == len(e.Cycle)-2 && to == e.Cycle[0] {
				explanation.WriteString(fmt.Sprintf("  - '%s' depends on '%s' (creates cycle)\n", from, to))
			} else {
				explanation.WriteString(fmt.Sprintf("  - '%s' depends on '%s'\n", from, to))
			}
		}
		explanation.WriteString("\n")
	}

	// Add fix suggestion
	explanation.WriteString("To fix: Remove one of these dependencies to break the cycle")

	return explanation.String()
}

// MissingDependencyError indicates a required dependency is not registered.
type MissingDependencyError struct {
	Node       string // Node that has the missing dependency
	Dependency string // The missing dependency
}

// Error returns a helpful error message with registration instructions.
func (e *MissingDependencyError) Error() string {
	return fmt.Sprintf("module '%s' depends on missing module '%s'\n"+
		"Ensure '%s' is registered before '%s'",
		e.Node, e.Dependency, e.Dependency, e.Node)
}

// SelfReferenceError indicates a node depends on itself.
type SelfReferenceError struct {
	Node string // Node that references itself
}

// Error returns an error message with fix instructions for self-reference.
func (e *SelfReferenceError) Error() string {
	return fmt.Sprintf("module '%s' cannot depend on itself\n"+
		"Remove '%s' from its dependency list",
		e.Node, e.Node)
}
