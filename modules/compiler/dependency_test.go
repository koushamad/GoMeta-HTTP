package compiler

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDependencyResolver_New tests resolver creation
func TestDependencyResolver_New(t *testing.T) {
	tests := []struct {
		name        string
		projectRoot string
		wantErr     bool
	}{
		{
			name:        "valid project root",
			projectRoot: "/tmp/test-project",
			wantErr:     false,
		},
		{
			name:        "empty project root",
			projectRoot: "",
			wantErr:     false, // Should use current directory
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := NewDependencyResolver(tt.projectRoot)
			if resolver == nil {
				t.Fatal("expected non-nil resolver")
			}

			if resolver.projectRoot == "" && tt.projectRoot != "" {
				t.Errorf("projectRoot not set correctly")
			}

			if resolver.packages == nil {
				t.Error("packages map not initialized")
			}

			if resolver.graph == nil {
				t.Error("graph not initialized")
			}

			if resolver.analyzed {
				t.Error("resolver should not be analyzed on creation")
			}
		})
	}
}

// TestDependencyResolver_Analyze tests complete dependency analysis
func TestDependencyResolver_Analyze(t *testing.T) {
	// Create test project structure
	tmpDir := t.TempDir()

	// Create go.mod
	goModContent := `module github.com/test/project

go 1.24

require (
	github.com/example/dep v1.0.0
)
`
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goModContent), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create package structure
	pkgADir := filepath.Join(tmpDir, "pkg", "a")
	if err := os.MkdirAll(pkgADir, 0755); err != nil {
		t.Fatalf("failed to create pkg/a: %v", err)
	}

	pkgAContent := `package a

import "fmt"

func Hello() {
	fmt.Println("Hello from A")
}
`
	if err := os.WriteFile(filepath.Join(pkgADir, "a.go"), []byte(pkgAContent), 0644); err != nil {
		t.Fatalf("failed to create a.go: %v", err)
	}

	// Create package B that depends on A
	pkgBDir := filepath.Join(tmpDir, "pkg", "b")
	if err := os.MkdirAll(pkgBDir, 0755); err != nil {
		t.Fatalf("failed to create pkg/b: %v", err)
	}

	pkgBContent := `package b

import "github.com/test/project/pkg/a"

func UseA() {
	a.Hello()
}
`
	if err := os.WriteFile(filepath.Join(pkgBDir, "b.go"), []byte(pkgBContent), 0644); err != nil {
		t.Fatalf("failed to create b.go: %v", err)
	}

	// Test analysis
	resolver := NewDependencyResolver(tmpDir)
	err := resolver.Analyze()

	if err != nil {
		t.Fatalf("Analyze() failed: %v", err)
	}

	if !resolver.analyzed {
		t.Error("resolver should be marked as analyzed")
	}

	if len(resolver.packages) == 0 {
		t.Error("expected packages to be discovered")
	}

	if resolver.goMod == nil {
		t.Error("go.mod should be parsed")
	}
}

// TestDependencyResolver_BuildOrder tests build order computation
func TestDependencyResolver_BuildOrder(t *testing.T) {
	resolver := &DependencyResolver{
		projectRoot: "/test",
		packages:    make(map[string]*PackageInfo),
		graph:       NewPackageDependencyGraph(),
		analyzed:    false,
	}

	// Add packages manually
	pkgA := &PackageInfo{
		ImportPath: "github.com/test/a",
		Name:       "a",
		Imports:    []string{},
		Internal:   true,
	}
	pkgB := &PackageInfo{
		ImportPath: "github.com/test/b",
		Name:       "b",
		Imports:    []string{"github.com/test/a"},
		Internal:   true,
	}
	pkgC := &PackageInfo{
		ImportPath: "github.com/test/c",
		Name:       "c",
		Imports:    []string{"github.com/test/a", "github.com/test/b"},
		Internal:   true,
	}

	resolver.packages["github.com/test/a"] = pkgA
	resolver.packages["github.com/test/b"] = pkgB
	resolver.packages["github.com/test/c"] = pkgC

	// Add to graph
	resolver.graph.AddNode(pkgA)
	resolver.graph.AddNode(pkgB)
	resolver.graph.AddNode(pkgC)

	if err := resolver.graph.AddEdge("github.com/test/b", "github.com/test/a"); err != nil {
		t.Fatalf("AddEdge failed: %v", err)
	}
	if err := resolver.graph.AddEdge("github.com/test/c", "github.com/test/a"); err != nil {
		t.Fatalf("AddEdge failed: %v", err)
	}
	if err := resolver.graph.AddEdge("github.com/test/c", "github.com/test/b"); err != nil {
		t.Fatalf("AddEdge failed: %v", err)
	}

	resolver.analyzed = true

	// Compute build order from the graph
	if err := resolver.computeBuildOrder(); err != nil {
		t.Fatalf("computeBuildOrder() failed: %v", err)
	}

	// Get build order
	order, err := resolver.BuildOrder()
	if err != nil {
		t.Fatalf("BuildOrder() failed: %v", err)
	}

	if len(order) != 3 {
		t.Errorf("expected 3 packages, got %d", len(order))
	}

	// Verify A comes before B and C
	aIdx := findIndex(order, "github.com/test/a")
	bIdx := findIndex(order, "github.com/test/b")
	cIdx := findIndex(order, "github.com/test/c")

	if aIdx == -1 || bIdx == -1 || cIdx == -1 {
		t.Fatal("missing packages in build order")
	}

	if aIdx > bIdx {
		t.Error("package A should come before B")
	}
	if aIdx > cIdx {
		t.Error("package A should come before C")
	}
	if bIdx > cIdx {
		t.Error("package B should come before C")
	}
}

// TestDependencyResolver_DetectCycles tests circular import detection
func TestDependencyResolver_DetectCycles(t *testing.T) {
	resolver := &DependencyResolver{
		projectRoot: "/test",
		packages:    make(map[string]*PackageInfo),
		graph:       NewPackageDependencyGraph(),
		analyzed:    false,
	}

	// Create circular dependency: A → B → C → A
	pkgA := &PackageInfo{
		ImportPath: "github.com/test/a",
		Name:       "a",
		Imports:    []string{"github.com/test/b"},
		Internal:   true,
	}
	pkgB := &PackageInfo{
		ImportPath: "github.com/test/b",
		Name:       "b",
		Imports:    []string{"github.com/test/c"},
		Internal:   true,
	}
	pkgC := &PackageInfo{
		ImportPath: "github.com/test/c",
		Name:       "c",
		Imports:    []string{"github.com/test/a"},
		Internal:   true,
	}

	resolver.packages["github.com/test/a"] = pkgA
	resolver.packages["github.com/test/b"] = pkgB
	resolver.packages["github.com/test/c"] = pkgC

	resolver.graph.AddNode(pkgA)
	resolver.graph.AddNode(pkgB)
	resolver.graph.AddNode(pkgC)

	resolver.graph.AddEdge("github.com/test/a", "github.com/test/b")
	resolver.graph.AddEdge("github.com/test/b", "github.com/test/c")
	resolver.graph.AddEdge("github.com/test/c", "github.com/test/a")

	// Attempt to compute build order (should fail)
	_, err := resolver.graph.TopologicalSort()

	if err == nil {
		t.Fatal("expected error for circular dependency")
	}

	if _, ok := err.(*CircularImportError); !ok {
		t.Errorf("expected CircularImportError, got %T", err)
	}

	// Test DetectCycles method
	cycles, err := resolver.DetectCycles()
	// DetectCycles returns an error when cycles are found (CircularImportError)
	if err == nil {
		t.Fatal("expected error when cycles are detected")
	}
	if _, ok := err.(*CircularImportError); !ok {
		t.Errorf("expected CircularImportError from DetectCycles, got %T", err)
	}

	if len(cycles) == 0 {
		t.Fatal("expected to detect cycle")
	}

	// Verify cycle contains our packages
	cycle := cycles[0]
	if len(cycle) < 3 {
		t.Errorf("expected cycle of length >= 3, got %d", len(cycle))
	}
}

// TestDependencyResolver_GetPackage tests package retrieval
func TestDependencyResolver_GetPackage(t *testing.T) {
	resolver := &DependencyResolver{
		projectRoot: "/test",
		packages:    make(map[string]*PackageInfo),
		graph:       NewPackageDependencyGraph(),
	}

	pkg := &PackageInfo{
		ImportPath: "github.com/test/pkg",
		Name:       "pkg",
	}
	resolver.packages["github.com/test/pkg"] = pkg

	// Test existing package
	retrieved, ok := resolver.GetPackage("github.com/test/pkg")
	if !ok {
		t.Fatal("expected to find package")
	}
	if retrieved.ImportPath != pkg.ImportPath {
		t.Error("retrieved wrong package")
	}

	// Test non-existent package
	_, ok = resolver.GetPackage("github.com/test/nonexistent")
	if ok {
		t.Error("should not find non-existent package")
	}
}

// TestDependencyResolver_AnalyzedFlag tests analyzed flag
func TestDependencyResolver_AnalyzedFlag(t *testing.T) {
	tmpDir := t.TempDir()

	resolver := NewDependencyResolver(tmpDir)

	// Initially should not be analyzed
	if resolver.analyzed {
		t.Error("new resolver should not be analyzed")
	}

	// After calling BuildOrder before Analyze, should error
	_, err := resolver.BuildOrder()
	if err == nil {
		t.Error("expected error when calling BuildOrder before Analyze")
	}
}

// TestDependencyResolver_ParallelAnalysis tests thread-safety
func TestDependencyResolver_ParallelAnalysis(t *testing.T) {
	// This tests that multiple goroutines can call BuildOrder() safely
	resolver := &DependencyResolver{
		projectRoot: "/test",
		packages:    make(map[string]*PackageInfo),
		graph:       NewPackageDependencyGraph(),
		analyzed:    false,
	}

	pkg := &PackageInfo{
		ImportPath: "github.com/test/pkg",
		Name:       "pkg",
		Imports:    []string{},
		Internal:   true,
	}
	resolver.packages["github.com/test/pkg"] = pkg
	resolver.graph.AddNode(pkg)
	resolver.analyzed = true

	// Call BuildOrder from multiple goroutines
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			_, err := resolver.BuildOrder()
			if err != nil {
				t.Errorf("BuildOrder() failed: %v", err)
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestDependencyResolver_EmptyProject tests handling of empty project
func TestDependencyResolver_EmptyProject(t *testing.T) {
	tmpDir := t.TempDir()

	// Create empty go.mod
	goModContent := `module github.com/test/empty

go 1.24
`
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goModContent), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	resolver := NewDependencyResolver(tmpDir)
	err := resolver.Analyze()

	// Should succeed even with no packages
	if err != nil {
		t.Errorf("Analyze() should succeed for empty project: %v", err)
	}

	order, err := resolver.BuildOrder()
	if err != nil {
		t.Errorf("BuildOrder() should succeed for empty project: %v", err)
	}

	if len(order) != 0 {
		t.Errorf("expected empty build order, got %d packages", len(order))
	}
}

// Helper function to find index of string in slice
func findIndex(slice []string, value string) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1
}

// Benchmark tests
func BenchmarkDependencyResolver_Analyze(b *testing.B) {
	tmpDir := b.TempDir()

	// Create minimal go.mod
	goModContent := `module github.com/test/bench

go 1.24
`
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goModContent), 0644); err != nil {
		b.Fatalf("failed to create go.mod: %v", err)
	}

	// Create a few packages
	for i := 0; i < 5; i++ {
		pkgDir := filepath.Join(tmpDir, "pkg", string(rune('a'+i)))
		if err := os.MkdirAll(pkgDir, 0755); err != nil {
			b.Fatalf("failed to create package dir: %v", err)
		}

		content := `package ` + string(rune('a'+i)) + `

func Hello() {}
`
		if err := os.WriteFile(filepath.Join(pkgDir, string(rune('a'+i))+".go"), []byte(content), 0644); err != nil {
			b.Fatalf("failed to create file: %v", err)
		}
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		resolver := NewDependencyResolver(tmpDir)
		if err := resolver.Analyze(); err != nil {
			b.Fatalf("Analyze() failed: %v", err)
		}
	}
}

func BenchmarkDependencyResolver_BuildOrder(b *testing.B) {
	resolver := &DependencyResolver{
		projectRoot: "/test",
		packages:    make(map[string]*PackageInfo),
		graph:       NewPackageDependencyGraph(),
		analyzed:    true,
	}

	// Create 100 packages with linear dependencies
	for i := 0; i < 100; i++ {
		pkg := &PackageInfo{
			ImportPath: "github.com/test/pkg" + string(rune('a'+i%26)),
			Name:       "pkg" + string(rune('a'+i%26)),
			Imports:    []string{},
			Internal:   true,
		}
		if i > 0 {
			pkg.Imports = []string{"github.com/test/pkg" + string(rune('a'+(i-1)%26))}
		}
		resolver.packages[pkg.ImportPath] = pkg
		resolver.graph.AddNode(pkg)
		if i > 0 {
			resolver.graph.AddEdge(pkg.ImportPath, resolver.packages["github.com/test/pkg"+string(rune('a'+(i-1)%26))].ImportPath)
		}
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := resolver.BuildOrder()
		if err != nil {
			b.Fatalf("BuildOrder() failed: %v", err)
		}
	}
}
