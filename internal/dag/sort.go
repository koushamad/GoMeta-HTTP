package dag

import "sort"

// TopologicalSort returns nodes in dependency order using Kahn's algorithm.
// Time complexity: O(V + E) where V = number of nodes, E = number of dependencies.
// Returns error if circular dependency is detected.
func (g *Graph) TopologicalSort() ([]string, error) {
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
	// Step 1: Calculate in-degrees (number of dependencies for each node)
	inDegree := make(map[string]int)
	for name := range g.nodes {
		inDegree[name] = len(g.dependencies[name])
	}

	// Step 2: Initialize queue with nodes having zero in-degree (no dependencies)
	// Sort nodes to ensure deterministic ordering
	queue := []string{}
	var zeroDepNodes []string
	for name, degree := range inDegree {
		if degree == 0 {
			zeroDepNodes = append(zeroDepNodes, name)
		}
	}
	sort.Strings(zeroDepNodes)
	queue = append(queue, zeroDepNodes...)

	result := []string{}

	// Step 3: Process queue
	for len(queue) > 0 {
		// Take first element
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Process all nodes that depend on current node
		dependents := g.dependents[current]

		for _, dependent := range dependents {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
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
func (g *Graph) findCycle(inDegree map[string]int) []string {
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

// HasCycle checks if the graph contains a circular dependency.
// Returns true if a cycle is detected, false otherwise.
func (g *Graph) HasCycle() bool {
	_, err := g.TopologicalSort()
	if err != nil {
		if _, ok := err.(*CircularDependencyError); ok {
			return true
		}
	}
	return false
}
