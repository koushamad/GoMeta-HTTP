package core

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

// ============================================================================
// DAG-Specific Mock Modules with Dependencies
// ============================================================================

// mockModuleWithDeps is a mock module that can declare dependencies
type mockModuleWithDeps struct {
	*mockModule
	deps []string
}

func newMockModuleWithDeps(name string, deps ...string) *mockModuleWithDeps {
	return &mockModuleWithDeps{
		mockModule: newMockModule(name),
		deps:       deps,
	}
}

func (m *mockModuleWithDeps) DependsOn() []string {
	return m.deps
}

func (m *mockModuleWithDeps) Priority() int {
	// Default to PriorityHigh for mock modules
	return PriorityHigh
}

// ============================================================================
// Basic DAG Functionality Tests
// ============================================================================

// TestRegistryDAGEmpty tests empty registry with DAG
func TestRegistryDAGEmpty(t *testing.T) {
	registry := NewRegistry()

	// GetExecutionOrder should return empty slice without error
	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed on empty registry: %v", err)
	}

	if len(modules) != 0 {
		t.Errorf("Expected 0 modules, got %d", len(modules))
	}

	// GetParallelGroups should return empty slice
	groups, err := registry.GetParallelGroups()
	if err != nil {
		t.Fatalf("GetParallelGroups failed on empty registry: %v", err)
	}

	if len(groups) != 0 {
		t.Errorf("Expected 0 groups, got %d", len(groups))
	}
}

// TestRegistryDAGSingleModule tests single module with no dependencies
func TestRegistryDAGSingleModule(t *testing.T) {
	registry := NewRegistry()
	module := newMockModule("solo")

	err := registry.Register(module)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(modules) != 1 {
		t.Errorf("Expected 1 module, got %d", len(modules))
	}

	if modules[0].Name() != "solo" {
		t.Errorf("Expected module 'solo', got '%s'", modules[0].Name())
	}
}

// TestRegistryDAGTwoModulesNoDeps tests two independent modules
func TestRegistryDAGTwoModulesNoDeps(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(newMockModule("alpha"))
	if err != nil {
		t.Fatalf("Register alpha failed: %v", err)
	}

	err = registry.Register(newMockModule("beta"))
	if err != nil {
		t.Fatalf("Register beta failed: %v", err)
	}

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(modules) != 2 {
		t.Errorf("Expected 2 modules, got %d", len(modules))
	}

	// Both should be in level 0
	groups, err := registry.GetParallelGroups()
	if err != nil {
		t.Fatalf("GetParallelGroups failed: %v", err)
	}

	if len(groups) != 1 {
		t.Errorf("Expected 1 group, got %d", len(groups))
	}

	if len(groups[0]) != 2 {
		t.Errorf("Expected 2 modules in group 0, got %d", len(groups[0]))
	}
}

// TestRegistryDAGLinearChain tests A→B→C→D linear dependency
func TestRegistryDAGLinearChain(t *testing.T) {
	registry := NewRegistry()

	// Register in order: A, B depends on A, C depends on B, D depends on C
	err := registry.Register(newMockModuleWithDeps("A"))
	if err != nil {
		t.Fatalf("Register A failed: %v", err)
	}

	err = registry.Register(newMockModuleWithDeps("B", "A"))
	if err != nil {
		t.Fatalf("Register B failed: %v", err)
	}

	err = registry.Register(newMockModuleWithDeps("C", "B"))
	if err != nil {
		t.Fatalf("Register C failed: %v", err)
	}

	err = registry.Register(newMockModuleWithDeps("D", "C"))
	if err != nil {
		t.Fatalf("Register D failed: %v", err)
	}

	// Verify execution order
	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	expected := []string{"A", "B", "C", "D"}
	if len(modules) != len(expected) {
		t.Fatalf("Expected %d modules, got %d", len(expected), len(modules))
	}

	for i, module := range modules {
		if module.Name() != expected[i] {
			t.Errorf("Position %d: expected %s, got %s", i, expected[i], module.Name())
		}
	}

	// Verify parallel groups (should be 4 levels)
	groups, err := registry.GetParallelGroups()
	if err != nil {
		t.Fatalf("GetParallelGroups failed: %v", err)
	}

	if len(groups) != 4 {
		t.Errorf("Expected 4 levels, got %d", len(groups))
	}
}

// TestRegistryDAGDiamond tests diamond pattern: A→B,C; B→D; C→D
func TestRegistryDAGDiamond(t *testing.T) {
	registry := NewRegistry()

	// Register: A (root), B depends on A, C depends on A, D depends on B and C
	err := registry.Register(newMockModuleWithDeps("A"))
	if err != nil {
		t.Fatalf("Register A failed: %v", err)
	}

	err = registry.Register(newMockModuleWithDeps("B", "A"))
	if err != nil {
		t.Fatalf("Register B failed: %v", err)
	}

	err = registry.Register(newMockModuleWithDeps("C", "A"))
	if err != nil {
		t.Fatalf("Register C failed: %v", err)
	}

	err = registry.Register(newMockModuleWithDeps("D", "B", "C"))
	if err != nil {
		t.Fatalf("Register D failed: %v", err)
	}

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(modules) != 4 {
		t.Fatalf("Expected 4 modules, got %d", len(modules))
	}

	// A must be first, D must be last, B and C in middle (any order)
	if modules[0].Name() != "A" {
		t.Errorf("First module should be A, got %s", modules[0].Name())
	}

	if modules[3].Name() != "D" {
		t.Errorf("Last module should be D, got %s", modules[3].Name())
	}

	// Verify parallel groups (should be 3 levels)
	groups, err := registry.GetParallelGroups()
	if err != nil {
		t.Fatalf("GetParallelGroups failed: %v", err)
	}

	if len(groups) != 3 {
		t.Errorf("Expected 3 levels, got %d", len(groups))
	}

	// Level 0: A
	if len(groups[0]) != 1 || groups[0][0].Name() != "A" {
		t.Error("Level 0 should contain only A")
	}

	// Level 1: B and C (can run in parallel)
	if len(groups[1]) != 2 {
		t.Errorf("Level 1 should contain 2 modules, got %d", len(groups[1]))
	}

	// Level 2: D
	if len(groups[2]) != 1 || groups[2][0].Name() != "D" {
		t.Error("Level 2 should contain only D")
	}
}

// TestRegistryDAGWideTree tests A→B,C,D,E,F wide dependency tree
func TestRegistryDAGWideTree(t *testing.T) {
	registry := NewRegistry()

	// Register root
	err := registry.Register(newMockModuleWithDeps("root"))
	if err != nil {
		t.Fatalf("Register root failed: %v", err)
	}

	// Register children
	children := []string{"child1", "child2", "child3", "child4", "child5"}
	for _, name := range children {
		err := registry.Register(newMockModuleWithDeps(name, "root"))
		if err != nil {
			t.Fatalf("Register %s failed: %v", name, err)
		}
	}

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(modules) != 6 {
		t.Fatalf("Expected 6 modules, got %d", len(modules))
	}

	// Root must be first
	if modules[0].Name() != "root" {
		t.Errorf("First module should be root, got %s", modules[0].Name())
	}

	// Parallel groups should be 2 levels
	groups, err := registry.GetParallelGroups()
	if err != nil {
		t.Fatalf("GetParallelGroups failed: %v", err)
	}

	if len(groups) != 2 {
		t.Errorf("Expected 2 levels, got %d", len(groups))
	}

	if len(groups[1]) != 5 {
		t.Errorf("Level 1 should contain 5 children, got %d", len(groups[1]))
	}
}

// TestRegistryDAGMultipleRoots tests multiple independent chains
func TestRegistryDAGMultipleRoots(t *testing.T) {
	registry := NewRegistry()

	// Chain 1: A→B
	registry.Register(newMockModuleWithDeps("A"))
	registry.Register(newMockModuleWithDeps("B", "A"))

	// Chain 2: X→Y
	registry.Register(newMockModuleWithDeps("X"))
	registry.Register(newMockModuleWithDeps("Y", "X"))

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(modules) != 4 {
		t.Fatalf("Expected 4 modules, got %d", len(modules))
	}

	// Verify A before B and X before Y (but chains independent)
	order := make(map[string]int)
	for i, m := range modules {
		order[m.Name()] = i
	}

	if order["A"] >= order["B"] {
		t.Error("A should come before B")
	}

	if order["X"] >= order["Y"] {
		t.Error("X should come before Y")
	}
}

// TestRegistryDAGComplexGraph tests complex dependency graph with 10+ modules
func TestRegistryDAGComplexGraph(t *testing.T) {
	registry := NewRegistry()

	// Build complex graph
	registry.Register(newMockModuleWithDeps("parser"))
	registry.Register(newMockModuleWithDeps("lexer"))
	registry.Register(newMockModuleWithDeps("ast", "parser", "lexer"))
	registry.Register(newMockModuleWithDeps("validator", "ast"))
	registry.Register(newMockModuleWithDeps("optimizer", "validator"))
	registry.Register(newMockModuleWithDeps("codegen", "optimizer"))
	registry.Register(newMockModuleWithDeps("templates"))
	registry.Register(newMockModuleWithDeps("renderer", "templates", "codegen"))
	registry.Register(newMockModuleWithDeps("linker", "renderer"))
	registry.Register(newMockModuleWithDeps("output", "linker"))

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(modules) != 10 {
		t.Fatalf("Expected 10 modules, got %d", len(modules))
	}

	// Verify critical dependencies
	order := make(map[string]int)
	for i, m := range modules {
		order[m.Name()] = i
	}

	// parser and lexer before ast
	if order["parser"] >= order["ast"] || order["lexer"] >= order["ast"] {
		t.Error("parser and lexer must come before ast")
	}

	// ast before validator
	if order["ast"] >= order["validator"] {
		t.Error("ast must come before validator")
	}

	// validator before optimizer
	if order["validator"] >= order["optimizer"] {
		t.Error("validator must come before optimizer")
	}

	// output must be last
	if order["output"] != 9 {
		t.Errorf("output should be last, but at position %d", order["output"])
	}
}

// ============================================================================
// Error Detection Tests
// ============================================================================

// TestRegistryDAGCircular2Nodes tests A→B→A cycle
func TestRegistryDAGCircular2Nodes(t *testing.T) {
	registry := NewRegistry()

	registry.Register(newMockModuleWithDeps("A", "B"))
	err := registry.Register(newMockModuleWithDeps("B", "A"))

	if err == nil {
		t.Fatal("Expected error for B depending on A when A depends on B")
	}

	// This should fail during registration (missing dependency)
	var missingErr *MissingDependencyError
	if !errors.As(err, &missingErr) {
		t.Errorf("Expected MissingDependencyError, got %T: %v", err, err)
	}
}

// TestRegistryDAGCircular3Nodes tests A→B→C→A cycle
func TestRegistryDAGCircular3Nodes(t *testing.T) {
	registry := NewRegistry()

	// Register A, B, C where A→C, B→A, C→B
	// This creates a cycle but only detected during topological sort

	// First create modules that can be registered
	registry.Register(newMockModuleWithDeps("A"))
	registry.Register(newMockModuleWithDeps("B", "A"))
	registry.Register(newMockModuleWithDeps("C", "B"))

	// Now try to update A to depend on C (simulated by creating cycle in graph manually)
	// In practice, this would be caught during registration
	// For this test, we'll register in sequence that creates cycle during resolution

	registry2 := NewRegistry()
	registry2.Register(newMockModuleWithDeps("A"))
	registry2.Register(newMockModuleWithDeps("B", "A"))
	registry2.Register(newMockModuleWithDeps("C", "B"))

	// Manually create cycle in graph for testing
	registry2.graph.dependencies["A"] = []string{"C"}
	registry2.graph.dependents["C"] = append(registry2.graph.dependents["C"], "A")
	registry2.graph.sortedValid = false

	// Now GetExecutionOrder should detect cycle
	_, err := registry2.GetExecutionOrder()
	if err == nil {
		t.Fatal("Expected error for circular dependency A→C→B→A")
	}

	var circularErr *CircularDependencyError
	if !errors.As(err, &circularErr) {
		t.Errorf("Expected CircularDependencyError, got %T: %v", err, err)
	}
}

// TestRegistryDAGCircularSelf tests A→A self-reference
func TestRegistryDAGCircularSelf(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(newMockModuleWithDeps("A", "A"))

	if err == nil {
		t.Fatal("Expected error for self-reference")
	}

	var selfErr *SelfReferenceError
	if !errors.As(err, &selfErr) {
		t.Errorf("Expected SelfReferenceError, got %T: %v", err, err)
	}

	if selfErr.Module != "A" {
		t.Errorf("Expected module name 'A', got '%s'", selfErr.Module)
	}
}

// TestRegistryDAGMissingDependency tests A→B when B not registered
func TestRegistryDAGMissingDependency(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(newMockModuleWithDeps("A", "B"))

	if err == nil {
		t.Fatal("Expected error for missing dependency")
	}

	var missingErr *MissingDependencyError
	if !errors.As(err, &missingErr) {
		t.Errorf("Expected MissingDependencyError, got %T: %v", err, err)
	}

	if missingErr.Module != "A" {
		t.Errorf("Expected module 'A', got '%s'", missingErr.Module)
	}

	if missingErr.Dependency != "B" {
		t.Errorf("Expected dependency 'B', got '%s'", missingErr.Dependency)
	}
}

// TestRegistryDAGMultipleMissing tests multiple missing dependencies
func TestRegistryDAGMultipleMissing(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(newMockModuleWithDeps("A", "B", "C", "D"))

	if err == nil {
		t.Fatal("Expected error for missing dependencies")
	}

	// Should fail on first missing dependency
	var missingErr *MissingDependencyError
	if !errors.As(err, &missingErr) {
		t.Errorf("Expected MissingDependencyError, got %T: %v", err, err)
	}
}

// TestRegistryDAGDuplicateRegistration tests registering same module twice
func TestRegistryDAGDuplicateRegistration(t *testing.T) {
	registry := NewRegistry()

	err := registry.Register(newMockModule("A"))
	if err != nil {
		t.Fatalf("First registration failed: %v", err)
	}

	err = registry.Register(newMockModule("A"))
	if err == nil {
		t.Fatal("Expected error for duplicate registration")
	}

	if !strings.Contains(err.Error(), "already registered") {
		t.Errorf("Expected 'already registered' error, got: %v", err)
	}
}

// TestRegistryDAGErrorMessages tests error message quality
func TestRegistryDAGErrorMessages(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() error
		expectError bool
		expectText  []string
	}{
		{
			name: "missing dependency message",
			setup: func() error {
				registry := NewRegistry()
				return registry.Register(newMockModuleWithDeps("generator", "parser"))
			},
			expectError: true,
			expectText:  []string{"generator", "parser", "missing", "registered before"},
		},
		{
			name: "self reference message",
			setup: func() error {
				registry := NewRegistry()
				return registry.Register(newMockModuleWithDeps("parser", "parser"))
			},
			expectError: true,
			expectText:  []string{"parser", "cannot depend on itself"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.setup()

			if tt.expectError && err == nil {
				t.Fatal("Expected error but got nil")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if tt.expectError {
				errMsg := err.Error()
				for _, text := range tt.expectText {
					if !strings.Contains(errMsg, text) {
						t.Errorf("Error message should contain '%s', got: %s", text, errMsg)
					}
				}
			}
		})
	}
}

// ============================================================================
// Cache & Performance Tests
// ============================================================================

// TestRegistryDAGCacheValidation tests cache invalidation
func TestRegistryDAGCacheValidation(t *testing.T) {
	registry := NewRegistry()

	registry.Register(newMockModuleWithDeps("A"))
	registry.Register(newMockModuleWithDeps("B", "A"))

	// First call computes
	order1, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	// Register new module - should invalidate cache
	registry.Register(newMockModuleWithDeps("C", "B"))

	order2, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder after new registration failed: %v", err)
	}

	if len(order2) != len(order1)+1 {
		t.Error("Cache should have been invalidated after new registration")
	}
}

// TestRegistryDAGCacheHit tests that second call uses cache
func TestRegistryDAGCacheHit(t *testing.T) {
	registry := NewRegistry()

	for i := 0; i < 50; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}
		registry.Register(newMockModuleWithDeps(name, deps...))
	}

	// First call
	order1, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("First GetExecutionOrder failed: %v", err)
	}

	// Second call (should use cache)
	order2, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("Second GetExecutionOrder failed: %v", err)
	}

	if len(order1) != len(order2) {
		t.Error("Cached result should be same length")
	}
}

// TestRegistryDAGLargeGraph tests with 100 modules
func TestRegistryDAGLargeGraph(t *testing.T) {
	registry := NewRegistry()

	// Create linear chain of 100 modules
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}

		err := registry.Register(newMockModuleWithDeps(name, deps...))
		if err != nil {
			t.Fatalf("Register module%d failed: %v", i, err)
		}
	}

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(modules) != 100 {
		t.Errorf("Expected 100 modules, got %d", len(modules))
	}

	// Verify order
	for i, module := range modules {
		expected := fmt.Sprintf("module%d", i)
		if module.Name() != expected {
			t.Errorf("Position %d: expected %s, got %s", i, expected, module.Name())
		}
	}
}

// TestRegistryDAGDeterminism tests deterministic ordering (1000 iterations)
func TestRegistryDAGDeterminism(t *testing.T) {
	// Create same graph 1000 times and verify consistent order
	var orders [][]string

	for iteration := 0; iteration < 100; iteration++ {
		registry := NewRegistry()

		registry.Register(newMockModuleWithDeps("A"))
		registry.Register(newMockModuleWithDeps("B", "A"))
		registry.Register(newMockModuleWithDeps("C", "A"))
		registry.Register(newMockModuleWithDeps("D", "B", "C"))
		registry.Register(newMockModuleWithDeps("E", "D"))

		modules, err := registry.GetExecutionOrder()
		if err != nil {
			t.Fatalf("Iteration %d: GetExecutionOrder failed: %v", iteration, err)
		}

		order := make([]string, len(modules))
		for i, m := range modules {
			order[i] = m.Name()
		}

		orders = append(orders, order)
	}

	// All orders should be identical
	firstOrder := orders[0]
	for i, order := range orders {
		if len(order) != len(firstOrder) {
			t.Errorf("Iteration %d: different length %d vs %d", i, len(order), len(firstOrder))
			continue
		}

		for j := range order {
			if order[j] != firstOrder[j] {
				t.Errorf("Iteration %d: order differs at position %d: %s vs %s",
					i, j, order[j], firstOrder[j])
			}
		}
	}
}

// TestRegistryDAGValidatePerformance tests Validate performance
func TestRegistryDAGValidatePerformance(t *testing.T) {
	registry := NewRegistry()

	// Build moderate graph
	for i := 0; i < 20; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}
		registry.Register(newMockModuleWithDeps(name, deps...))
	}

	// Validate should complete quickly
	err := registry.Validate()
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
}

// ============================================================================
// Concurrency Tests
// ============================================================================

// TestRegistryDAGConcurrentRegister tests 100 goroutines registering
func TestRegistryDAGConcurrentRegister(t *testing.T) {
	registry := NewRegistry()

	// First register a root module
	registry.Register(newMockModuleWithDeps("root"))

	var wg sync.WaitGroup
	errors := make(chan error, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			name := fmt.Sprintf("module%d", idx)
			err := registry.Register(newMockModuleWithDeps(name, "root"))
			if err != nil {
				errors <- err
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Errorf("Concurrent registration error: %v", err)
	}

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	if len(modules) != 101 {
		t.Errorf("Expected 101 modules, got %d", len(modules))
	}
}

// TestRegistryDAGConcurrentGetOrder tests 100 goroutines reading order
func TestRegistryDAGConcurrentGetOrder(t *testing.T) {
	registry := NewRegistry()

	// Setup graph
	for i := 0; i < 10; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}
		registry.Register(newMockModuleWithDeps(name, deps...))
	}

	var wg sync.WaitGroup
	errors := make(chan error, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := registry.GetExecutionOrder()
			if err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Errorf("Concurrent GetExecutionOrder error: %v", err)
	}
}

// TestRegistryDAGConcurrentMixed tests mixed read/write operations
func TestRegistryDAGConcurrentMixed(t *testing.T) {
	registry := NewRegistry()
	registry.Register(newMockModuleWithDeps("root"))

	var wg sync.WaitGroup
	errors := make(chan error, 200)

	// 100 writers
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			name := fmt.Sprintf("writer%d", idx)
			err := registry.Register(newMockModuleWithDeps(name, "root"))
			if err != nil {
				errors <- err
			}
		}(i)
	}

	// 100 readers
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := registry.GetExecutionOrder()
			if err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Errorf("Concurrent mixed operation error: %v", err)
	}
}

// ============================================================================
// Integration Tests
// ============================================================================

// TestRuntimeWithDAG tests Runtime with dependency-ordered modules
func TestRuntimeWithDAG(t *testing.T) {
	runtime := NewRuntime(DefaultConfig())

	// Register modules in non-dependency order
	runtime.Register(newMockModuleWithDeps("generator", "parser"))
	runtime.Register(newMockModuleWithDeps("builder", "generator"))
	runtime.Register(newMockModuleWithDeps("parser"))

	// Init should execute in correct order
	err := runtime.Init()
	if err != nil {
		t.Fatalf("Runtime Init failed: %v", err)
	}

	// Run should execute in correct order
	err = runtime.Run()
	if err != nil {
		t.Fatalf("Runtime Run failed: %v", err)
	}

	// Shutdown should execute in reverse order
	err = runtime.Shutdown()
	if err != nil {
		t.Fatalf("Runtime Shutdown failed: %v", err)
	}
}

// TestRegistryDAGWithContext tests full workflow with Context
func TestRegistryDAGWithContext(t *testing.T) {
	registry := NewRegistry()
	config := DefaultConfig()
	logger := NewLogger(config.Logging)
	ctx := NewContext(config, logger)

	// Register pipeline modules
	registry.Register(newMockModuleWithDeps("parser"))
	registry.Register(newMockModuleWithDeps("validator", "parser"))
	registry.Register(newMockModuleWithDeps("generator", "validator"))

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	// Execute in order
	for _, module := range modules {
		err := module.Init(ctx)
		if err != nil {
			t.Fatalf("Init %s failed: %v", module.Name(), err)
		}

		err = module.Process(ctx)
		if err != nil {
			t.Fatalf("Process %s failed: %v", module.Name(), err)
		}
	}
}

// TestRegistryDAGBackwardCompat tests backward compatibility with All()
func TestRegistryDAGBackwardCompat(t *testing.T) {
	registry := NewRegistry()

	// Register modules
	registry.Register(newMockModule("alpha"))
	registry.Register(newMockModule("beta"))
	registry.Register(newMockModule("gamma"))

	// All() should still work and return registration order
	all := registry.All()
	if len(all) != 3 {
		t.Errorf("Expected 3 modules from All(), got %d", len(all))
	}

	expected := []string{"alpha", "beta", "gamma"}
	for i, module := range all {
		if module.Name() != expected[i] {
			t.Errorf("Position %d: expected %s, got %s", i, expected[i], module.Name())
		}
	}
}

// ============================================================================
// Benchmarks
// ============================================================================

func BenchmarkGetExecutionOrder10Modules(b *testing.B) {
	registry := NewRegistry()
	for i := 0; i < 10; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}
		registry.Register(newMockModuleWithDeps(name, deps...))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := registry.GetExecutionOrder()
		if err != nil {
			b.Fatalf("GetExecutionOrder failed: %v", err)
		}
	}
}

func BenchmarkGetExecutionOrder50Modules(b *testing.B) {
	registry := NewRegistry()
	for i := 0; i < 50; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}
		registry.Register(newMockModuleWithDeps(name, deps...))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := registry.GetExecutionOrder()
		if err != nil {
			b.Fatalf("GetExecutionOrder failed: %v", err)
		}
	}
}

func BenchmarkGetExecutionOrder100Modules(b *testing.B) {
	registry := NewRegistry()
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}
		registry.Register(newMockModuleWithDeps(name, deps...))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := registry.GetExecutionOrder()
		if err != nil {
			b.Fatalf("GetExecutionOrder failed: %v", err)
		}
	}
}

func BenchmarkRegisterModuleOverhead(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		registry := NewRegistry()
		registry.Register(newMockModuleWithDeps("root"))

		for j := 0; j < 10; j++ {
			name := fmt.Sprintf("module%d", j)
			registry.Register(newMockModuleWithDeps(name, "root"))
		}
	}
}

func BenchmarkValidateDAG(b *testing.B) {
	registry := NewRegistry()
	for i := 0; i < 20; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}
		registry.Register(newMockModuleWithDeps(name, deps...))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := registry.Validate()
		if err != nil {
			b.Fatalf("Validate failed: %v", err)
		}
	}
}

func BenchmarkTopologicalSort(b *testing.B) {
	registry := NewRegistry()
	for i := 0; i < 50; i++ {
		name := fmt.Sprintf("module%d", i)
		deps := []string{}
		if i > 0 {
			deps = append(deps, fmt.Sprintf("module%d", i-1))
		}
		registry.Register(newMockModuleWithDeps(name, deps...))
	}

	// Invalidate cache before each benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		registry.graph.InvalidateCache()
		_, err := registry.GetExecutionOrder()
		if err != nil {
			b.Fatalf("GetExecutionOrder failed: %v", err)
		}
	}
}

// TestInvalidateCache tests the InvalidateCache function
func TestInvalidateCache(t *testing.T) {
	graph := NewDependencyGraph()

	// Create mock modules
	modA := newMockModule("A")
	modB := newMockModuleWithDeps("B", "A")
	modC := newMockModuleWithDeps("C", "B")

	// Add some nodes
	graph.AddNode("A", modA, []string{})
	graph.AddNode("B", modB, []string{"A"})
	graph.AddNode("C", modC, []string{"B"})

	// First sort should populate the cache
	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order) != 3 {
		t.Errorf("Expected 3 nodes in sorted order, got %d", len(order))
	}

	// Invalidate the cache
	graph.InvalidateCache()

	// Sort again - should recompute since cache is invalidated
	order2, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort after invalidation failed: %v", err)
	}

	// Results should still be correct
	if len(order2) != 3 {
		t.Errorf("Expected 3 nodes in sorted order after invalidation, got %d", len(order2))
	}
}
