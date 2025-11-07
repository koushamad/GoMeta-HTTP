package core

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/kousha/gometa/internal/dag"
)

// DependencyGraph manages module dependencies as a directed acyclic graph (DAG).
// It uses Kahn's algorithm for topological sorting and provides thread-safe
// concurrent access with RWMutex optimization for read-heavy workloads.
//
// Deprecated: Use internal/dag.Graph directly for new code.
// This wrapper maintains backward compatibility with existing core package usage.
type DependencyGraph struct {
	mu           sync.RWMutex
	graph        *dag.Graph            // Delegate to internal/dag package
	nodes        map[string]*GraphNode // name → node metadata
	dependencies map[string][]string   // module → its dependencies (forward edges)
	dependents   map[string][]string   // module → modules that depend on it (reverse edges)
	sorted       []string              // cached topologically sorted order
	sortedValid  bool                  // true if cached sort is still valid
}

// GraphNode represents a module in the dependency graph with metadata.
type GraphNode struct {
	Name      string   // Module name
	Module    Module   // Module instance
	DependsOn []string // Direct dependencies
	Level     int      // Execution level (0 = no dependencies)
}

// NewDependencyGraph creates a new empty dependency graph.
func NewDependencyGraph() *DependencyGraph {
	return &DependencyGraph{
		graph:        dag.NewGraph(),
		nodes:        make(map[string]*GraphNode),
		dependencies: make(map[string][]string),
		dependents:   make(map[string][]string),
		sorted:       nil,
		sortedValid:  false,
	}
}

// AddNode adds a module to the graph with its dependencies.
// This method is not thread-safe and should be called while holding a write lock.
func (g *DependencyGraph) AddNode(name string, module Module, deps []string) {
	// Normalize nil to empty slice
	if deps == nil {
		deps = []string{}
	}

	// Deduplicate dependencies
	deps = g.deduplicate(deps)

	// Create node
	node := &GraphNode{
		Name:      name,
		Module:    module,
		DependsOn: deps,
		Level:     -1, // Will be computed during level computation
	}

	g.nodes[name] = node
	g.dependencies[name] = deps

	// Build reverse edges (dependents)
	for _, dep := range deps {
		g.dependents[dep] = append(g.dependents[dep], name)
	}

	// Add to internal DAG
	g.graph.AddNode(name, module, deps)

	// Invalidate cache
	g.sortedValid = false
}

// TopologicalSort returns modules in dependency order using Kahn's algorithm.
// Time complexity: O(V + E) where V = number of modules, E = number of dependencies.
// Returns error if circular dependency is detected.
func (g *DependencyGraph) TopologicalSort() ([]string, error) {
	// Check cache first with read lock
	g.mu.RLock()
	if g.sortedValid && g.sorted != nil {
		result := make([]string, len(g.sorted))
		copy(result, g.sorted)
		g.mu.RUnlock()
		return result, nil
	}
	g.mu.RUnlock()

	// Need to compute - acquire write lock
	g.mu.Lock()
	defer g.mu.Unlock()

	// Double-check after acquiring write lock
	if g.sortedValid && g.sorted != nil {
		result := make([]string, len(g.sorted))
		copy(result, g.sorted)
		return result, nil
	}

	// Empty graph edge case
	if len(g.nodes) == 0 {
		g.sorted = []string{}
		g.sortedValid = true
		return []string{}, nil
	}

	// Kahn's Algorithm Implementation
	// Step 1: Calculate in-degrees (number of dependencies for each module)
	inDegree := make(map[string]int)
	for name := range g.nodes {
		inDegree[name] = len(g.dependencies[name])
	}

	// Step 2: Initialize queue with nodes having zero in-degree (no dependencies)
	queue := []string{}
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	// Sort queue by priority (higher priority first = lower number)
	// For same priority, maintain order (stable sort)
	g.sortQueueByPriority(queue)

	result := []string{}

	// Step 3: Process queue
	for len(queue) > 0 {
		// Take first element (maintains priority ordering)
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Process all modules that depend on current module
		dependents := g.dependents[current]
		newNodes := []string{}

		for _, dependent := range dependents {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				newNodes = append(newNodes, dependent)
			}
		}

		// Insert new nodes in priority order into the queue
		if len(newNodes) > 0 {
			// Insert each new node into queue maintaining priority order
			for _, newNode := range newNodes {
				queue = g.insertByPriority(queue, newNode)
			}
		}
	}

	// Step 4: Check for cycles
	if len(result) != len(g.nodes) {
		// Cycle detected - find and return the cycle
		cycle := g.findCycle(inDegree)
		return nil, &CircularDependencyError{Cycle: cycle}
	}

	// Cache the result
	g.sorted = result
	g.sortedValid = true

	return result, nil
}

// findCycle finds a cycle in the graph using DFS on nodes that still have dependencies.
// This is called after Kahn's algorithm fails, indicating a cycle exists.
func (g *DependencyGraph) findCycle(inDegree map[string]int) []string {
	// Find nodes that are part of the cycle (still have dependencies)
	cycleNodes := []string{}
	for name, degree := range inDegree {
		if degree > 0 {
			cycleNodes = append(cycleNodes, name)
		}
	}

	if len(cycleNodes) == 0 {
		return []string{"unknown"}
	}

	// Use DFS to find actual cycle path
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	path := []string{}

	var dfs func(node string) []string
	dfs = func(node string) []string {
		visited[node] = true
		recStack[node] = true
		path = append(path, node)

		for _, dep := range g.dependencies[node] {
			if !visited[dep] {
				if cycle := dfs(dep); cycle != nil {
					return cycle
				}
			} else if recStack[dep] {
				// Found cycle - extract it from path
				cycleStart := -1
				for i, n := range path {
					if n == dep {
						cycleStart = i
						break
					}
				}
				if cycleStart >= 0 {
					return append(path[cycleStart:], dep)
				}
			}
		}

		path = path[:len(path)-1]
		recStack[node] = false
		return nil
	}

	// Start DFS from first cycle node
	for _, node := range cycleNodes {
		if !visited[node] {
			if cycle := dfs(node); cycle != nil {
				return cycle
			}
		}
	}

	// Fallback - return all cycle nodes
	return cycleNodes
}

// ComputeLevels groups modules by dependency depth for parallel execution.
// Level 0: modules with no dependencies
// Level N: modules that depend only on modules in levels 0..N-1
// Returns slice of slices where each inner slice contains module names at that level.
func (g *DependencyGraph) ComputeLevels() [][]string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.nodes) == 0 {
		return [][]string{}
	}

	// Initialize levels
	levels := make(map[string]int)
	for name := range g.nodes {
		levels[name] = -1
	}

	// Level 0: modules with no dependencies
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

// InvalidateCache invalidates the cached topological sort result.
func (g *DependencyGraph) InvalidateCache() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sortedValid = false
	g.graph.InvalidateCache()
}

// deduplicate removes duplicate dependencies from a slice.
func (g *DependencyGraph) deduplicate(deps []string) []string {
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

// Error Types

// CircularDependencyError indicates a cycle in the dependency graph.
type CircularDependencyError struct {
	Cycle []string // Modules involved in the cycle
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
	Module     string // Module that has the missing dependency
	Dependency string // The missing dependency
}

// Error returns a helpful error message with registration instructions.
func (e *MissingDependencyError) Error() string {
	return fmt.Sprintf("module '%s' depends on missing module '%s'\n"+
		"Ensure '%s' is registered before '%s':\n"+
		"  registry.Register(%sModule)\n"+
		"  registry.Register(%sModule)",
		e.Module, e.Dependency, e.Dependency, e.Module, e.Dependency, e.Module)
}

// SelfReferenceError indicates a module depends on itself.
type SelfReferenceError struct {
	Module string // Module that references itself
}

// Error returns an error message with fix instructions for self-reference.
func (e *SelfReferenceError) Error() string {
	return fmt.Sprintf("module '%s' cannot depend on itself\n"+
		"Fix in %s module:\n"+
		"  func (m *%sModule) DependsOn() []string {\n"+
		"      return []string{} // Remove '%s' from list\n"+
		"  }",
		e.Module, e.Module, strings.Title(e.Module), e.Module)
}

// sortQueueByPriority sorts a queue of module names by priority (in-place).
// Modules with higher priority (lower numeric value) are sorted first.
// For modules with the same priority, alphabetical order is used as tiebreaker.
func (g *DependencyGraph) sortQueueByPriority(queue []string) {
	// Sort by priority first, then alphabetically for tiebreaking
	sort.Slice(queue, func(i, j int) bool {
		nameI := queue[i]
		nameJ := queue[j]

		// Get nodes - they should exist in the graph
		nodeI, existsI := g.nodes[nameI]
		nodeJ, existsJ := g.nodes[nameJ]

		// Fallback to name order if nodes don't exist
		if !existsI || !existsJ {
			return nameI < nameJ
		}

		// Primary sort: by priority (lower numeric = higher priority)
		priorityI := nodeI.Module.Priority()
		priorityJ := nodeJ.Module.Priority()

		if priorityI != priorityJ {
			return priorityI < priorityJ
		}

		// Secondary sort: alphabetical (tiebreaker for same priority)
		return nameI < nameJ
	})
}

// insertByPriority inserts a module name into a priority-ordered queue at the correct position.
// The queue is assumed to already be sorted by priority. Returns the updated queue.
func (g *DependencyGraph) insertByPriority(queue []string, node string) []string {
	nodeModule, exists := g.nodes[node]
	if !exists {
		// If node doesn't exist, append it (shouldn't happen in normal operation)
		return append(queue, node)
	}

	nodePriority := nodeModule.Module.Priority()

	// Find the correct insertion position
	insertIdx := len(queue) // Default: append at end
	for i, queueNode := range queue {
		queueModule, qExists := g.nodes[queueNode]
		if !qExists {
			continue
		}

		queuePriority := queueModule.Module.Priority()

		// If queue node has higher priority (higher number), insert before it
		if queuePriority > nodePriority {
			insertIdx = i
			break
		}

		// If same priority, use alphabetical order
		if queuePriority == nodePriority && queueNode > node {
			insertIdx = i
			break
		}
	}

	// Insert node at correct position
	queue = append(queue[:insertIdx], append([]string{node}, queue[insertIdx:]...)...)
	return queue
}
