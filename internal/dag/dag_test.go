package dag

import (
	"strings"
	"testing"
)

// TestNewGraph tests graph creation
func TestNewGraph(t *testing.T) {
	g := NewGraph()
	if g == nil {
		t.Fatal("NewGraph() returned nil")
	}

	if g.nodes == nil {
		t.Error("nodes map not initialized")
	}

	if g.dependencies == nil {
		t.Error("dependencies map not initialized")
	}

	if g.dependents == nil {
		t.Error("dependents map not initialized")
	}
}

// TestAddNode tests adding nodes to the graph
func TestAddNode(t *testing.T) {
	g := NewGraph()

	// Add node with no dependencies
	g.AddNode("A", "data-a", []string{})

	if !g.HasNode("A") {
		t.Error("Node A was not added")
	}

	node, exists := g.GetNode("A")
	if !exists {
		t.Fatal("GetNode failed to retrieve node A")
	}

	if node.Name != "A" {
		t.Errorf("Expected name 'A', got '%s'", node.Name)
	}

	if node.Data != "data-a" {
		t.Errorf("Expected data 'data-a', got '%v'", node.Data)
	}

	if len(node.DependsOn) != 0 {
		t.Errorf("Expected 0 dependencies, got %d", len(node.DependsOn))
	}
}

// TestAddNodeWithDependencies tests adding nodes with dependencies
func TestAddNodeWithDependencies(t *testing.T) {
	g := NewGraph()

	g.AddNode("A", nil, []string{})
	g.AddNode("B", nil, []string{"A"})
	g.AddNode("C", nil, []string{"A", "B"})

	nodeC, _ := g.GetNode("C")
	if len(nodeC.DependsOn) != 2 {
		t.Errorf("Expected 2 dependencies for C, got %d", len(nodeC.DependsOn))
	}
}

// TestAddNodeDeduplicatesDependencies tests that duplicate dependencies are removed
func TestAddNodeDeduplicatesDependencies(t *testing.T) {
	g := NewGraph()

	g.AddNode("A", nil, []string{})
	g.AddNode("B", nil, []string{"A", "A", "A"})

	nodeB, _ := g.GetNode("B")
	if len(nodeB.DependsOn) != 1 {
		t.Errorf("Expected 1 dependency after deduplication, got %d", len(nodeB.DependsOn))
	}
}

// TestTopologicalSortEmptyGraph tests sorting an empty graph
func TestTopologicalSortEmptyGraph(t *testing.T) {
	g := NewGraph()

	result, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected empty result, got %d nodes", len(result))
	}
}

// TestTopologicalSortSingleNode tests sorting a graph with one node
func TestTopologicalSortSingleNode(t *testing.T) {
	g := NewGraph()
	g.AddNode("A", nil, []string{})

	result, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(result) != 1 {
		t.Errorf("Expected 1 node, got %d", len(result))
	}

	if result[0] != "A" {
		t.Errorf("Expected node 'A', got '%s'", result[0])
	}
}

// TestTopologicalSortLinearDependencies tests sorting with linear dependencies
func TestTopologicalSortLinearDependencies(t *testing.T) {
	g := NewGraph()

	// A -> B -> C
	g.AddNode("A", nil, []string{})
	g.AddNode("B", nil, []string{"A"})
	g.AddNode("C", nil, []string{"B"})

	result, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("Expected 3 nodes, got %d", len(result))
	}

	// Verify order: A must come before B, B must come before C
	aIdx, bIdx, cIdx := -1, -1, -1
	for i, name := range result {
		switch name {
		case "A":
			aIdx = i
		case "B":
			bIdx = i
		case "C":
			cIdx = i
		}
	}

	if aIdx > bIdx {
		t.Error("A must come before B")
	}

	if bIdx > cIdx {
		t.Error("B must come before C")
	}
}

// TestTopologicalSortDiamondDependencies tests sorting with diamond dependencies
func TestTopologicalSortDiamondDependencies(t *testing.T) {
	g := NewGraph()

	// Diamond: D -> B -> A, D -> C -> A
	g.AddNode("A", nil, []string{})
	g.AddNode("B", nil, []string{"A"})
	g.AddNode("C", nil, []string{"A"})
	g.AddNode("D", nil, []string{"B", "C"})

	result, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(result) != 4 {
		t.Fatalf("Expected 4 nodes, got %d", len(result))
	}

	// A must come first, D must come last
	if result[0] != "A" {
		t.Errorf("A should be first, got '%s'", result[0])
	}

	if result[3] != "D" {
		t.Errorf("D should be last, got '%s'", result[3])
	}
}

// TestTopologicalSortCircularDependency tests cycle detection
func TestTopologicalSortCircularDependency(t *testing.T) {
	g := NewGraph()

	// Cycle: A -> B -> C -> A
	g.AddNode("A", nil, []string{})
	g.AddNode("B", nil, []string{"A"})
	g.AddNode("C", nil, []string{"B"})

	// Create cycle by adding A's dependency on C
	g.dependencies["A"] = []string{"C"}
	g.dependents["C"] = append(g.dependents["C"], "A")
	g.nodes["A"].DependsOn = []string{"C"}
	g.sortedValid = false

	result, err := g.TopologicalSort()
	if err == nil {
		t.Fatal("Expected circular dependency error, got nil")
	}

	if result != nil {
		t.Error("Expected nil result for circular dependency")
	}

	circErr, ok := err.(*CircularDependencyError)
	if !ok {
		t.Fatalf("Expected CircularDependencyError, got %T", err)
	}

	if len(circErr.Cycle) == 0 {
		t.Error("Expected non-empty cycle")
	}

	// Verify error message contains "Circular dependency detected"
	if !strings.Contains(err.Error(), "Circular dependency detected") {
		t.Errorf("Error message should contain 'Circular dependency detected', got: %s", err.Error())
	}
}

// TestHasCycle tests the HasCycle method
func TestHasCycle(t *testing.T) {
	tests := []struct {
		name      string
		setupFunc func() *Graph
		wantCycle bool
	}{
		{
			name: "empty graph has no cycle",
			setupFunc: func() *Graph {
				return NewGraph()
			},
			wantCycle: false,
		},
		{
			name: "single node has no cycle",
			setupFunc: func() *Graph {
				g := NewGraph()
				g.AddNode("A", nil, []string{})
				return g
			},
			wantCycle: false,
		},
		{
			name: "linear dependencies have no cycle",
			setupFunc: func() *Graph {
				g := NewGraph()
				g.AddNode("A", nil, []string{})
				g.AddNode("B", nil, []string{"A"})
				g.AddNode("C", nil, []string{"B"})
				return g
			},
			wantCycle: false,
		},
		{
			name: "circular dependency has cycle",
			setupFunc: func() *Graph {
				g := NewGraph()
				g.AddNode("A", nil, []string{})
				g.AddNode("B", nil, []string{"A"})
				g.dependencies["A"] = []string{"B"}
				g.nodes["A"].DependsOn = []string{"B"}
				return g
			},
			wantCycle: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := tt.setupFunc()
			if got := g.HasCycle(); got != tt.wantCycle {
				t.Errorf("HasCycle() = %v, want %v", got, tt.wantCycle)
			}
		})
	}
}

// TestComputeLevels tests level computation for parallel execution
func TestComputeLevels(t *testing.T) {
	g := NewGraph()

	// Level 0: A, B (no dependencies)
	// Level 1: C (depends on A)
	// Level 2: D (depends on B and C)
	g.AddNode("A", nil, []string{})
	g.AddNode("B", nil, []string{})
	g.AddNode("C", nil, []string{"A"})
	g.AddNode("D", nil, []string{"B", "C"})

	levels := g.ComputeLevels()

	if len(levels) != 3 {
		t.Fatalf("Expected 3 levels, got %d", len(levels))
	}

	// Level 0 should have A and B
	if len(levels[0]) != 2 {
		t.Errorf("Level 0 should have 2 nodes, got %d", len(levels[0]))
	}

	// Level 1 should have C
	if len(levels[1]) != 1 {
		t.Errorf("Level 1 should have 1 node, got %d", len(levels[1]))
	}

	if levels[1][0] != "C" {
		t.Errorf("Level 1 should contain C, got %s", levels[1][0])
	}

	// Level 2 should have D
	if len(levels[2]) != 1 {
		t.Errorf("Level 2 should have 1 node, got %d", len(levels[2]))
	}

	if levels[2][0] != "D" {
		t.Errorf("Level 2 should contain D, got %s", levels[2][0])
	}
}

// TestComputeLevelsEmptyGraph tests level computation for empty graph
func TestComputeLevelsEmptyGraph(t *testing.T) {
	g := NewGraph()

	levels := g.ComputeLevels()

	if len(levels) != 0 {
		t.Errorf("Expected 0 levels for empty graph, got %d", len(levels))
	}
}

// TestInvalidateCache tests cache invalidation
func TestInvalidateCache(t *testing.T) {
	g := NewGraph()
	g.AddNode("A", nil, []string{})

	// First sort - should compute
	result1, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("First sort failed: %v", err)
	}

	if !g.sortedValid {
		t.Error("Cache should be valid after first sort")
	}

	// Second sort - should use cache
	result2, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("Second sort failed: %v", err)
	}

	if len(result1) != len(result2) {
		t.Error("Cached result should match first result")
	}

	// Invalidate cache
	g.InvalidateCache()

	if g.sortedValid {
		t.Error("Cache should be invalid after invalidation")
	}

	// Third sort - should recompute
	result3, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("Third sort failed: %v", err)
	}

	if len(result1) != len(result3) {
		t.Error("Recomputed result should match first result")
	}
}

// TestCircularDependencyError tests error formatting
func TestCircularDependencyError(t *testing.T) {
	tests := []struct {
		name       string
		cycle      []string
		wantSubstr string
	}{
		{
			name:       "empty cycle",
			cycle:      []string{},
			wantSubstr: "circular dependency detected",
		},
		{
			name:       "simple cycle",
			cycle:      []string{"A", "B", "A"},
			wantSubstr: "A → B → A",
		},
		{
			name:       "three node cycle",
			cycle:      []string{"A", "B", "C", "A"},
			wantSubstr: "A → B → C → A",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &CircularDependencyError{Cycle: tt.cycle}
			errMsg := err.Error()

			if !strings.Contains(errMsg, tt.wantSubstr) {
				t.Errorf("Error message should contain '%s', got: %s", tt.wantSubstr, errMsg)
			}
		})
	}
}

// TestMissingDependencyError tests missing dependency error formatting
func TestMissingDependencyError(t *testing.T) {
	err := &MissingDependencyError{
		Node:       "B",
		Dependency: "A",
	}

	errMsg := err.Error()

	if !strings.Contains(errMsg, "B") {
		t.Error("Error message should contain node name 'B'")
	}

	if !strings.Contains(errMsg, "A") {
		t.Error("Error message should contain dependency name 'A'")
	}

	if !strings.Contains(errMsg, "missing") {
		t.Error("Error message should contain 'missing'")
	}
}

// TestSelfReferenceError tests self-reference error formatting
func TestSelfReferenceError(t *testing.T) {
	err := &SelfReferenceError{
		Node: "A",
	}

	errMsg := err.Error()

	if !strings.Contains(errMsg, "A") {
		t.Error("Error message should contain node name 'A'")
	}

	if !strings.Contains(errMsg, "cannot depend on itself") {
		t.Error("Error message should contain 'cannot depend on itself'")
	}
}

// TestConcurrentAccess tests thread-safe concurrent access
func TestConcurrentAccess(t *testing.T) {
	g := NewGraph()
	g.AddNode("A", nil, []string{})
	g.AddNode("B", nil, []string{"A"})

	// Run multiple goroutines that read from the graph
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			_, err := g.TopologicalSort()
			if err != nil {
				t.Errorf("Concurrent TopologicalSort failed: %v", err)
			}
			g.HasNode("A")
			g.GetNode("B")
			g.ComputeLevels()
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestComplexDependencyGraph tests a more complex dependency graph
func TestComplexDependencyGraph(t *testing.T) {
	g := NewGraph()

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

	result, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(result) != 6 {
		t.Fatalf("Expected 6 nodes, got %d", len(result))
	}

	// Build index map
	index := make(map[string]int)
	for i, name := range result {
		index[name] = i
	}

	// Verify all dependencies are satisfied
	verifyBefore := func(dep, node string) {
		if index[dep] >= index[node] {
			t.Errorf("%s must come before %s", dep, node)
		}
	}

	verifyBefore("A", "C")
	verifyBefore("A", "D")
	verifyBefore("B", "D")
	verifyBefore("C", "E")
	verifyBefore("D", "E")
	verifyBefore("E", "F")
}
