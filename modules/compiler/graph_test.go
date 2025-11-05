package compiler

import (
	"fmt"
	"testing"
)

// TestPackageDependencyGraph_New tests graph creation
func TestPackageDependencyGraph_New(t *testing.T) {
	graph := NewPackageDependencyGraph()

	if graph == nil {
		t.Fatal("expected non-nil graph")
	}

	if graph.nodes == nil {
		t.Error("nodes map not initialized")
	}

	if graph.edges == nil {
		t.Error("edges map not initialized")
	}

	if graph.reverseEdges == nil {
		t.Error("reverseEdges map not initialized")
	}

	if graph.sortedValid {
		t.Error("new graph should not have valid sort")
	}
}

// TestPackageDependencyGraph_AddNode tests adding nodes
func TestPackageDependencyGraph_AddNode(t *testing.T) {
	graph := NewPackageDependencyGraph()

	pkg := &PackageInfo{
		ImportPath: "github.com/test/pkg",
		Name:       "pkg",
		Imports:    []string{},
	}

	graph.AddNode(pkg)

	if len(graph.nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(graph.nodes))
	}

	node, ok := graph.nodes["github.com/test/pkg"]
	if !ok {
		t.Fatal("node not found")
	}

	if node.ImportPath != pkg.ImportPath {
		t.Error("node import path mismatch")
	}

	if node.Package != pkg {
		t.Error("node package reference incorrect")
	}

	if node.Level != -1 {
		t.Errorf("node level should be -1, got %d", node.Level)
	}
}

// TestPackageDependencyGraph_AddEdge tests adding edges
func TestPackageDependencyGraph_AddEdge(t *testing.T) {
	graph := NewPackageDependencyGraph()

	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	pkgB := &PackageInfo{ImportPath: "b", Name: "b"}

	graph.AddNode(pkgA)
	graph.AddNode(pkgB)

	// Add edge: A depends on B
	err := graph.AddEdge("a", "b")
	if err != nil {
		t.Fatalf("AddEdge failed: %v", err)
	}

	// Verify forward edge
	if deps, ok := graph.edges["a"]; !ok || len(deps) != 1 || deps[0] != "b" {
		t.Error("forward edge not added correctly")
	}

	// Verify reverse edge
	if deps, ok := graph.reverseEdges["b"]; !ok || len(deps) != 1 || deps[0] != "a" {
		t.Error("reverse edge not added correctly")
	}

	// Verify cache invalidated
	if graph.sortedValid {
		t.Error("cache should be invalidated after adding edge")
	}
}

// TestPackageDependencyGraph_AddEdge_NonExistentNode tests error handling
func TestPackageDependencyGraph_AddEdge_NonExistentNode(t *testing.T) {
	graph := NewPackageDependencyGraph()

	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	graph.AddNode(pkgA)

	// Try to add edge to non-existent node
	err := graph.AddEdge("a", "nonexistent")
	if err == nil {
		t.Error("expected error for non-existent dependency")
	}
}

// TestPackageDependencyGraph_TopologicalSort_Simple tests basic sorting
func TestPackageDependencyGraph_TopologicalSort_Simple(t *testing.T) {
	graph := NewPackageDependencyGraph()

	// Create linear dependency: A → B → C
	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	pkgB := &PackageInfo{ImportPath: "b", Name: "b"}
	pkgC := &PackageInfo{ImportPath: "c", Name: "c"}

	graph.AddNode(pkgA)
	graph.AddNode(pkgB)
	graph.AddNode(pkgC)

	graph.AddEdge("b", "a") // B depends on A
	graph.AddEdge("c", "b") // C depends on B

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order) != 3 {
		t.Errorf("expected 3 packages, got %d", len(order))
	}

	// Find indices
	aIdx := findIndex(order, "a")
	bIdx := findIndex(order, "b")
	cIdx := findIndex(order, "c")

	// Verify order
	if aIdx > bIdx {
		t.Error("A should come before B")
	}
	if bIdx > cIdx {
		t.Error("B should come before C")
	}
}

// TestPackageDependencyGraph_TopologicalSort_Diamond tests diamond dependency
func TestPackageDependencyGraph_TopologicalSort_Diamond(t *testing.T) {
	graph := NewPackageDependencyGraph()

	// Diamond: A ← B ← D
	//          A ← C ← D
	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	pkgB := &PackageInfo{ImportPath: "b", Name: "b"}
	pkgC := &PackageInfo{ImportPath: "c", Name: "c"}
	pkgD := &PackageInfo{ImportPath: "d", Name: "d"}

	graph.AddNode(pkgA)
	graph.AddNode(pkgB)
	graph.AddNode(pkgC)
	graph.AddNode(pkgD)

	graph.AddEdge("b", "a") // B depends on A
	graph.AddEdge("c", "a") // C depends on A
	graph.AddEdge("d", "b") // D depends on B
	graph.AddEdge("d", "c") // D depends on C

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order) != 4 {
		t.Errorf("expected 4 packages, got %d", len(order))
	}

	// Find indices
	aIdx := findIndex(order, "a")
	bIdx := findIndex(order, "b")
	cIdx := findIndex(order, "c")
	dIdx := findIndex(order, "d")

	// Verify A comes first
	if aIdx > bIdx || aIdx > cIdx || aIdx > dIdx {
		t.Error("A should come before all others")
	}

	// Verify D comes last
	if dIdx < bIdx || dIdx < cIdx {
		t.Error("D should come after B and C")
	}
}

// TestPackageDependencyGraph_TopologicalSort_Cycle tests cycle detection
func TestPackageDependencyGraph_TopologicalSort_Cycle(t *testing.T) {
	graph := NewPackageDependencyGraph()

	// Circular: A → B → C → A
	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	pkgB := &PackageInfo{ImportPath: "b", Name: "b"}
	pkgC := &PackageInfo{ImportPath: "c", Name: "c"}

	graph.AddNode(pkgA)
	graph.AddNode(pkgB)
	graph.AddNode(pkgC)

	graph.AddEdge("a", "b")
	graph.AddEdge("b", "c")
	graph.AddEdge("c", "a")

	_, err := graph.TopologicalSort()
	if err == nil {
		t.Fatal("expected error for circular dependency")
	}

	if _, ok := err.(*CircularImportError); !ok {
		t.Errorf("expected CircularImportError, got %T", err)
	}
}

// TestPackageDependencyGraph_ComputeLevels tests level computation
func TestPackageDependencyGraph_ComputeLevels(t *testing.T) {
	graph := NewPackageDependencyGraph()

	// Create dependency levels:
	// Level 0: A (no deps)
	// Level 1: B (depends on A)
	// Level 2: C (depends on B)
	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	pkgB := &PackageInfo{ImportPath: "b", Name: "b"}
	pkgC := &PackageInfo{ImportPath: "c", Name: "c"}

	graph.AddNode(pkgA)
	graph.AddNode(pkgB)
	graph.AddNode(pkgC)

	graph.AddEdge("b", "a")
	graph.AddEdge("c", "b")

	levels := graph.ComputeLevels()

	if len(levels) != 3 {
		t.Errorf("expected 3 levels, got %d", len(levels))
	}

	// Verify level 0 contains A
	if len(levels[0]) != 1 || levels[0][0] != "a" {
		t.Error("level 0 should contain only A")
	}

	// Verify level 1 contains B
	if len(levels[1]) != 1 || levels[1][0] != "b" {
		t.Error("level 1 should contain only B")
	}

	// Verify level 2 contains C
	if len(levels[2]) != 1 || levels[2][0] != "c" {
		t.Error("level 2 should contain only C")
	}

	// Verify node levels updated
	if graph.nodes["a"].Level != 0 {
		t.Errorf("node A should have level 0, got %d", graph.nodes["a"].Level)
	}
	if graph.nodes["b"].Level != 1 {
		t.Errorf("node B should have level 1, got %d", graph.nodes["b"].Level)
	}
	if graph.nodes["c"].Level != 2 {
		t.Errorf("node C should have level 2, got %d", graph.nodes["c"].Level)
	}
}

// TestPackageDependencyGraph_FindCycles tests cycle detection
func TestPackageDependencyGraph_FindCycles(t *testing.T) {
	graph := NewPackageDependencyGraph()

	// Create cycle
	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	pkgB := &PackageInfo{ImportPath: "b", Name: "b"}

	graph.AddNode(pkgA)
	graph.AddNode(pkgB)

	graph.AddEdge("a", "b")
	graph.AddEdge("b", "a")

	cycles, err := graph.FindCycles()
	if err == nil {
		t.Fatal("expected to find cycle")
	}

	if len(cycles) == 0 {
		t.Fatal("expected at least one cycle")
	}

	// Verify cycle contains both packages
	cycle := cycles[0]
	if len(cycle) < 2 {
		t.Errorf("expected cycle length >= 2, got %d", len(cycle))
	}
}

// TestPackageDependencyGraph_GetBuildOrder tests build order retrieval
func TestPackageDependencyGraph_GetBuildOrder(t *testing.T) {
	graph := NewPackageDependencyGraph()

	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	pkgB := &PackageInfo{ImportPath: "b", Name: "b"}

	graph.AddNode(pkgA)
	graph.AddNode(pkgB)

	graph.AddEdge("b", "a")

	// First call computes and caches
	order1, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	// Second call should return cached result
	order2, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order1) != len(order2) {
		t.Error("cached result should match first result")
	}

	for i := range order1 {
		if order1[i] != order2[i] {
			t.Error("cached order mismatch")
		}
	}
}

// TestPackageDependencyGraph_InvalidateCache tests cache invalidation
func TestPackageDependencyGraph_InvalidateCache(t *testing.T) {
	graph := NewPackageDependencyGraph()

	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	graph.AddNode(pkgA)

	// Compute sort (caches result)
	_, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if !graph.sortedValid {
		t.Error("cache should be valid after sort")
	}

	// Invalidate cache
	graph.InvalidateCache()

	if graph.sortedValid {
		t.Error("cache should be invalid after invalidation")
	}
}

// TestPackageDependencyGraph_EmptyGraph tests empty graph handling
func TestPackageDependencyGraph_EmptyGraph(t *testing.T) {
	graph := NewPackageDependencyGraph()

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort should succeed for empty graph: %v", err)
	}

	if len(order) != 0 {
		t.Errorf("expected empty order for empty graph, got %d", len(order))
	}

	levels := graph.ComputeLevels()
	if len(levels) != 0 {
		t.Errorf("expected empty levels for empty graph, got %d", len(levels))
	}
}

// TestPackageDependencyGraph_SelfLoop tests self-loop detection
func TestPackageDependencyGraph_SelfLoop(t *testing.T) {
	graph := NewPackageDependencyGraph()

	pkgA := &PackageInfo{ImportPath: "a", Name: "a"}
	graph.AddNode(pkgA)

	// Try to add self-loop
	err := graph.AddEdge("a", "a")
	if err == nil {
		t.Error("expected error for self-loop")
	}
}

// TestPackageDependencyGraph_Determinism tests reproducible ordering
func TestPackageDependencyGraph_Determinism(t *testing.T) {
	// Create graph with multiple independent nodes
	// Verify same order is returned on multiple calls

	graph := NewPackageDependencyGraph()

	for i := 0; i < 5; i++ {
		pkg := &PackageInfo{
			ImportPath: string(rune('a' + i)),
			Name:       string(rune('a' + i)),
		}
		graph.AddNode(pkg)
	}

	// Get order multiple times
	orders := make([][]string, 3)
	for i := 0; i < 3; i++ {
		graph.InvalidateCache() // Force recomputation
		order, err := graph.TopologicalSort()
		if err != nil {
			t.Fatalf("TopologicalSort failed: %v", err)
		}
		orders[i] = order
	}

	// Verify all orders are identical
	for i := 1; i < len(orders); i++ {
		if len(orders[0]) != len(orders[i]) {
			t.Error("order length mismatch")
		}
		for j := range orders[0] {
			if orders[0][j] != orders[i][j] {
				t.Errorf("non-deterministic order: run 0[%d]=%s, run %d[%d]=%s",
					j, orders[0][j], i, j, orders[i][j])
			}
		}
	}
}

// Benchmark tests
func BenchmarkPackageDependencyGraph_AddNode(b *testing.B) {
	graph := NewPackageDependencyGraph()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pkg := &PackageInfo{
			ImportPath: "pkg" + string(rune('a'+i%26)),
			Name:       "pkg",
		}
		graph.AddNode(pkg)
	}
}

func BenchmarkPackageDependencyGraph_TopologicalSort_Linear(b *testing.B) {
	// Benchmark with linear dependency chain
	graph := NewPackageDependencyGraph()

	// Create 100 packages with linear dependencies
	for i := 0; i < 100; i++ {
		pkg := &PackageInfo{
			ImportPath: fmt.Sprintf("pkg%c%d", 'a'+i%26, i),
			Name:       "pkg",
		}
		graph.AddNode(pkg)
		if i > 0 {
			prev := fmt.Sprintf("pkg%c%d", 'a'+(i-1)%26, i-1)
			graph.AddEdge(pkg.ImportPath, prev)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		graph.InvalidateCache()
		_, err := graph.TopologicalSort()
		if err != nil {
			b.Fatalf("TopologicalSort failed: %v", err)
		}
	}
}

func BenchmarkPackageDependencyGraph_ComputeLevels(b *testing.B) {
	graph := NewPackageDependencyGraph()

	// Create 50 packages with complex dependencies
	for i := 0; i < 50; i++ {
		pkg := &PackageInfo{
			ImportPath: fmt.Sprintf("pkg%c%d", 'a'+i%26, i),
			Name:       "pkg",
		}
		graph.AddNode(pkg)

		// Add dependencies to previous packages
		if i > 0 {
			prev := fmt.Sprintf("pkg%c%d", 'a'+(i-1)%26, i-1)
			graph.AddEdge(pkg.ImportPath, prev)
		}
		if i > 1 {
			prev := fmt.Sprintf("pkg%c%d", 'a'+(i-2)%26, i-2)
			graph.AddEdge(pkg.ImportPath, prev)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = graph.ComputeLevels()
	}
}
