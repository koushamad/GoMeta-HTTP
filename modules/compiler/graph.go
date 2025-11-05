package compiler

import (
	"fmt"
	"sort"
	"sync"
)

// PackageDependencyGraph represents package dependencies as a directed acyclic graph (DAG)
type PackageDependencyGraph struct {
	mu           sync.RWMutex
	nodes        map[string]*PackageNode // importPath → node
	edges        map[string][]string     // importPath → dependencies (forward edges)
	reverseEdges map[string][]string     // importPath → dependents (reverse edges)
	sorted       []string                // cached topologically sorted order
	sortedValid  bool                    // true if cached sort is still valid
}

// NewPackageDependencyGraph creates a new empty dependency graph
func NewPackageDependencyGraph() *PackageDependencyGraph {
	return &PackageDependencyGraph{
		nodes:        make(map[string]*PackageNode),
		edges:        make(map[string][]string),
		reverseEdges: make(map[string][]string),
		sorted:       nil,
		sortedValid:  false,
	}
}

// AddNode adds a package to the graph
func (g *PackageDependencyGraph) AddNode(pkg *PackageInfo) {
	g.mu.Lock()
	defer g.mu.Unlock()

	node := &PackageNode{
		ImportPath:   pkg.ImportPath,
		Path:         pkg.ImportPath,
		Name:         pkg.Name,
		Package:      pkg,
		Dependencies: []string{},
		Dependents:   []string{},
		Level:        -1,
		BuildOrder:   -1,
		IsMain:       pkg.Main,
	}

	g.nodes[pkg.ImportPath] = node

	// Initialize empty edge lists if not exist
	if _, ok := g.edges[pkg.ImportPath]; !ok {
		g.edges[pkg.ImportPath] = []string{}
	}
	if _, ok := g.reverseEdges[pkg.ImportPath]; !ok {
		g.reverseEdges[pkg.ImportPath] = []string{}
	}

	// Invalidate cache
	g.sortedValid = false
}

// AddEdge adds a dependency edge (from depends on to)
func (g *PackageDependencyGraph) AddEdge(from, to string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Check both nodes exist
	if _, ok := g.nodes[from]; !ok {
		return fmt.Errorf("source node '%s' not found", from)
	}
	if _, ok := g.nodes[to]; !ok {
		return fmt.Errorf("dependency node '%s' not found", to)
	}

	// Prevent self-loops
	if from == to {
		return fmt.Errorf("package '%s' cannot depend on itself", from)
	}

	// Add forward edge
	g.edges[from] = append(g.edges[from], to)
	g.nodes[from].Dependencies = append(g.nodes[from].Dependencies, to)

	// Add reverse edge
	g.reverseEdges[to] = append(g.reverseEdges[to], from)
	g.nodes[to].Dependents = append(g.nodes[to].Dependents, from)

	// Invalidate cache
	g.sortedValid = false

	return nil
}

// TopologicalSort returns packages in dependency order using Kahn's algorithm
func (g *PackageDependencyGraph) TopologicalSort() ([]string, error) {
	// Check cache with read lock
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
	// Step 1: Calculate in-degrees
	inDegree := make(map[string]int)
	for name := range g.nodes {
		inDegree[name] = len(g.edges[name])
	}

	// Step 2: Initialize queue with nodes having zero in-degree
	queue := []string{}
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	// Sort queue alphabetically for determinism
	sort.Strings(queue)

	result := []string{}

	// Step 3: Process queue
	for len(queue) > 0 {
		// Take first element
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Process all packages that depend on current
		dependents := g.reverseEdges[current]
		newNodes := []string{}

		for _, dependent := range dependents {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				newNodes = append(newNodes, dependent)
			}
		}

		// Add new nodes to queue in sorted order
		if len(newNodes) > 0 {
			sort.Strings(newNodes)
			queue = append(queue, newNodes...)
			sort.Strings(queue)
		}
	}

	// Step 4: Check for cycles
	if len(result) != len(g.nodes) {
		cycle := g.findCycle(inDegree)
		return nil, &CircularImportError{Cycle: cycle}
	}

	// Cache result
	g.sorted = result
	g.sortedValid = true

	return result, nil
}

// findCycle finds a cycle in the graph using DFS
func (g *PackageDependencyGraph) findCycle(inDegree map[string]int) []string {
	// Find nodes that are part of a cycle (still have dependencies)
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

		for _, dep := range g.edges[node] {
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

// ComputeLevels groups packages by dependency depth
func (g *PackageDependencyGraph) ComputeLevels() [][]string {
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

	// Level 0: packages with no dependencies
	for name, deps := range g.edges {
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

			for _, dep := range g.edges[name] {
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

// FindCycles attempts to find all cycles in the graph
func (g *PackageDependencyGraph) FindCycles() ([][]string, error) {
	_, err := g.TopologicalSort()
	if err != nil {
		if circErr, ok := err.(*CircularImportError); ok {
			return [][]string{circErr.Cycle}, err
		}
		return nil, err
	}
	return [][]string{}, nil
}

// GetBuildOrder returns the computed build order (calls TopologicalSort)
func (g *PackageDependencyGraph) GetBuildOrder() []string {
	order, _ := g.TopologicalSort()
	return order
}

// InvalidateCache invalidates the cached topological sort result
func (g *PackageDependencyGraph) InvalidateCache() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sortedValid = false
}
