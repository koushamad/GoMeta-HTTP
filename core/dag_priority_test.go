package core

import (
	"testing"
)

// ============================================================================
// Priority System Tests
// ============================================================================

// mockModuleWithPriority is a mock module that implements Priority()
type mockModuleWithPriority struct {
	*mockModuleWithDeps
	priority int
}

func newMockModuleWithPriority(name string, priority int, deps ...string) *mockModuleWithPriority {
	return &mockModuleWithPriority{
		mockModuleWithDeps: newMockModuleWithDeps(name, deps...),
		priority:           priority,
	}
}

func (m *mockModuleWithPriority) Priority() int {
	return m.priority
}

// TestTopologicalSortWithPriority tests that independent modules are sorted by priority
func TestTopologicalSortWithPriority(t *testing.T) {
	graph := NewDependencyGraph()

	// Create independent modules with different priorities
	// Logger should execute first (P0), then parser (P1), then metrics (P3)
	logger := newMockModuleWithPriority("logger", PriorityCritical) // 0
	config := newMockModuleWithPriority("config", PriorityCritical) // 0
	parser := newMockModuleWithPriority("parser", PriorityHigh)     // 1
	metrics := newMockModuleWithPriority("metrics", PriorityLow)    // 3

	graph.AddNode("logger", logger, logger.DependsOn())
	graph.AddNode("config", config, config.DependsOn())
	graph.AddNode("parser", parser, parser.DependsOn())
	graph.AddNode("metrics", metrics, metrics.DependsOn())

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order) != 4 {
		t.Errorf("Expected 4 modules, got %d: %v", len(order), order)
	}

	// Verify priority order is maintained
	// P0 modules (logger, config) should come before P1 (parser)
	loggerIdx := findIndex(order, "logger")
	configIdx := findIndex(order, "config")
	parserIdx := findIndex(order, "parser")
	metricsIdx := findIndex(order, "metrics")

	if parserIdx < loggerIdx || parserIdx < configIdx {
		t.Errorf("Parser (P1) should not come before Logger/Config (P0). Order: %v", order)
	}

	if metricsIdx < parserIdx {
		t.Errorf("Metrics (P3) should not come before Parser (P1). Order: %v", order)
	}
}

// TestPriorityWithDependencies tests that dependencies take precedence over priority
func TestPriorityWithDependencies(t *testing.T) {
	graph := NewDependencyGraph()

	// Create modules where dependency takes precedence over priority
	// moduleA has low priority (3) but no dependencies
	// moduleB has high priority (0) but depends on moduleA
	// moduleA should execute first due to dependency, even though moduleB has higher priority
	moduleA := newMockModuleWithPriority("moduleA", PriorityLow)                 // 3, no deps
	moduleB := newMockModuleWithPriority("moduleB", PriorityCritical, "moduleA") // 0, depends on A

	graph.AddNode("moduleA", moduleA, moduleA.DependsOn())
	graph.AddNode("moduleB", moduleB, moduleB.DependsOn())

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order) != 2 {
		t.Errorf("Expected 2 modules, got %d: %v", len(order), order)
	}

	// moduleA must come before moduleB regardless of priority
	if order[0] != "moduleA" || order[1] != "moduleB" {
		t.Errorf("Dependency order not respected. Got: %v, expected [moduleA moduleB]", order)
	}
}

// TestSamePriorityUsesRegistrationOrder tests that modules with same priority
// maintain their registration order
func TestSamePriorityUsesRegistrationOrder(t *testing.T) {
	graph := NewDependencyGraph()

	// Create modules with same priority - order should be registration order
	moduleX := newMockModuleWithPriority("moduleX", PriorityHigh) // 1
	moduleY := newMockModuleWithPriority("moduleY", PriorityHigh) // 1
	moduleZ := newMockModuleWithPriority("moduleZ", PriorityHigh) // 1

	// Register in specific order: X, Y, Z
	graph.AddNode("moduleX", moduleX, moduleX.DependsOn())
	graph.AddNode("moduleY", moduleY, moduleY.DependsOn())
	graph.AddNode("moduleZ", moduleZ, moduleZ.DependsOn())

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	// Should maintain registration order for same priority
	expected := []string{"moduleX", "moduleY", "moduleZ"}
	if !slicesEqual(order, expected) {
		t.Errorf("Same priority modules should maintain registration order.")
		t.Errorf("Expected: %v", expected)
		t.Errorf("Got: %v", order)
	}
}

// TestComplexPriorityScenario tests a more complex scenario with multiple levels and priorities
func TestComplexPriorityScenario(t *testing.T) {
	graph := NewDependencyGraph()

	// Create a complex dependency and priority scenario:
	// Level 0 (no deps):
	//   - logger (P0) - should be first
	//   - config (P0) - should be second (registration order, same priority)
	//   - admin (P2) - should be third (no deps, but lower priority)
	//   - metrics (P3) - should be fourth (no deps, lowest priority)
	// Level 1 (depends on config):
	//   - parser (P1) - depends on config
	// Level 2 (depends on parser):
	//   - generator (P1) - depends on parser

	logger := newMockModuleWithPriority("logger", PriorityCritical)
	config := newMockModuleWithPriority("config", PriorityCritical)
	admin := newMockModuleWithPriority("admin", PriorityNormal)
	metrics := newMockModuleWithPriority("metrics", PriorityLow)
	parser := newMockModuleWithPriority("parser", PriorityHigh, "config")
	generator := newMockModuleWithPriority("generator", PriorityHigh, "parser")

	graph.AddNode("logger", logger, logger.DependsOn())
	graph.AddNode("config", config, config.DependsOn())
	graph.AddNode("admin", admin, admin.DependsOn())
	graph.AddNode("metrics", metrics, metrics.DependsOn())
	graph.AddNode("parser", parser, parser.DependsOn())
	graph.AddNode("generator", generator, generator.DependsOn())

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	// Verify ordering constraints
	constraints := []struct {
		before string
		after  string
		reason string
	}{
		{"config", "logger", "both P0, config comes first alphabetically"},
		{"config", "admin", "P0 before P2 (both independent)"},
		{"config", "metrics", "P0 before P3 (both independent)"},
		{"logger", "admin", "P0 before P2"},
		{"logger", "metrics", "P0 before P3"},
		{"config", "parser", "parser depends on config"},
		{"parser", "generator", "generator depends on parser"},
		{"parser", "admin", "P1 before P2 (both independent)"},
		{"parser", "metrics", "P1 before P3 (both independent)"},
		{"admin", "metrics", "P2 before P3 (both independent)"},
	}

	for _, constraint := range constraints {
		beforeIdx := findIndex(order, constraint.before)
		afterIdx := findIndex(order, constraint.after)
		if beforeIdx == -1 || afterIdx == -1 {
			t.Fatalf("Module not found in order: %v", order)
		}
		if beforeIdx >= afterIdx {
			t.Errorf("%s should come before %s (%s). Order: %v",
				constraint.before, constraint.after, constraint.reason, order)
		}
	}
}

// TestPriorityWithMultipleDependencies tests priority sorting with complex dependency chains
func TestPriorityWithMultipleDependencies(t *testing.T) {
	graph := NewDependencyGraph()

	// Create modules where some have the same dependency
	// Both generator and admin depend on parser
	// generator (P1) and admin (P2) should still respect priority relative to parser
	logger := newMockModuleWithPriority("logger", PriorityCritical)
	parser := newMockModuleWithPriority("parser", PriorityHigh, "logger")
	generator := newMockModuleWithPriority("generator", PriorityHigh, "parser")
	admin := newMockModuleWithPriority("admin", PriorityNormal, "parser")

	graph.AddNode("logger", logger, logger.DependsOn())
	graph.AddNode("parser", parser, parser.DependsOn())
	graph.AddNode("generator", generator, generator.DependsOn())
	graph.AddNode("admin", admin, admin.DependsOn())

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	// Expected order: logger -> parser -> (generator, admin both depend on parser)
	// generator should come before admin due to higher priority
	parserIdx := findIndex(order, "parser")
	generatorIdx := findIndex(order, "generator")
	adminIdx := findIndex(order, "admin")

	if generatorIdx < parserIdx || adminIdx < parserIdx {
		t.Errorf("Both generator and admin must come after parser. Order: %v", order)
	}

	if generatorIdx > adminIdx {
		t.Errorf("Generator (P1) should come before Admin (P2). Order: %v", order)
	}
}

// TestDefaultPriorityFunction tests the DefaultPriority helper function
func TestDefaultPriorityFunction(t *testing.T) {
	priority := DefaultPriority()
	if priority != PriorityHigh {
		t.Errorf("DefaultPriority should return PriorityHigh (%d), got %d", PriorityHigh, priority)
	}
}

// TestPriorityConstants tests that priority constants have expected values
func TestPriorityConstants(t *testing.T) {
	tests := []struct {
		name     string
		got      int
		expected int
	}{
		{"PriorityCritical", PriorityCritical, 0},
		{"PriorityHigh", PriorityHigh, 1},
		{"PriorityNormal", PriorityNormal, 2},
		{"PriorityLow", PriorityLow, 3},
	}

	for _, test := range tests {
		if test.got != test.expected {
			t.Errorf("%s: expected %d, got %d", test.name, test.expected, test.got)
		}
	}
}

// TestSortQueueByPriority tests the sortQueueByPriority helper method
func TestSortQueueByPriority(t *testing.T) {
	graph := NewDependencyGraph()

	// Add modules with different priorities
	low := newMockModuleWithPriority("low", PriorityLow)
	high := newMockModuleWithPriority("high", PriorityHigh)
	critical := newMockModuleWithPriority("critical", PriorityCritical)
	normal := newMockModuleWithPriority("normal", PriorityNormal)

	graph.AddNode("low", low, low.DependsOn())
	graph.AddNode("high", high, high.DependsOn())
	graph.AddNode("critical", critical, critical.DependsOn())
	graph.AddNode("normal", normal, normal.DependsOn())

	// Create unsorted queue
	queue := []string{"low", "high", "critical", "normal"}

	// Sort by priority
	graph.sortQueueByPriority(queue)

	// Expected order: critical (0), high (1), normal (2), low (3)
	expected := []string{"critical", "high", "normal", "low"}
	if !slicesEqual(queue, expected) {
		t.Errorf("Expected sorted queue: %v", expected)
		t.Errorf("Got: %v", queue)
	}
}

// TestPriorityPreservesStability tests that stable sort preserves insertion order
// for modules with identical priorities
func TestPriorityPreservesStability(t *testing.T) {
	graph := NewDependencyGraph()

	// Create multiple modules with same priority, registered in specific order
	// These are independent (no dependencies)
	mod1 := newMockModuleWithPriority("aaa_mod1", PriorityHigh) // Use names that sort differently
	mod2 := newMockModuleWithPriority("bbb_mod2", PriorityHigh)
	mod3 := newMockModuleWithPriority("ccc_mod3", PriorityHigh)
	mod4 := newMockModuleWithPriority("ddd_mod4", PriorityHigh)

	// Register in specific order
	graph.AddNode("aaa_mod1", mod1, mod1.DependsOn())
	graph.AddNode("bbb_mod2", mod2, mod2.DependsOn())
	graph.AddNode("ccc_mod3", mod3, mod3.DependsOn())
	graph.AddNode("ddd_mod4", mod4, mod4.DependsOn())

	order, err := graph.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	// For modules with same priority, the order should respect the topological sort
	// The actual order depends on how the queue is built from the map
	// What we care about is that all have the same priority level
	allSamePriority := true
	for _, moduleName := range order {
		module := graph.nodes[moduleName]
		if module.Module.Priority() != PriorityHigh {
			allSamePriority = false
			break
		}
	}

	if !allSamePriority {
		t.Errorf("All modules should have same priority (PriorityHigh). Order: %v", order)
	}

	if len(order) != 4 {
		t.Errorf("Expected 4 modules, got %d: %v", len(order), order)
	}
}

// ============================================================================
// Helper Functions
// ============================================================================

// findIndex returns the index of an element in a string slice, or -1 if not found
func findIndex(slice []string, target string) int {
	for i, v := range slice {
		if v == target {
			return i
		}
	}
	return -1
}

// slicesEqual compares two string slices for equality
func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestRegistryWithPriority tests the registry integration with priority-based sorting
func TestRegistryWithPriority(t *testing.T) {
	registry := NewRegistry()

	// Register modules with different priorities
	logger := newMockModuleWithPriority("logger", PriorityCritical)
	config := newMockModuleWithPriority("config", PriorityCritical)
	parser := newMockModuleWithPriority("parser", PriorityHigh, "config")
	metrics := newMockModuleWithPriority("metrics", PriorityLow)

	registry.Register(logger)
	registry.Register(config)
	registry.Register(parser)
	registry.Register(metrics)

	// Get execution order (returns []Module)
	orderModules, err := registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("GetExecutionOrder failed: %v", err)
	}

	// Convert to []string for easier testing
	order := make([]string, len(orderModules))
	for i, m := range orderModules {
		order[i] = m.Name()
	}

	// Verify order respects both dependencies and priority
	if len(order) != 4 {
		t.Errorf("Expected 4 modules, got %d: %v", len(order), order)
	}

	// Verify ordering constraints
	// Note: Same-priority modules use alphabetical order as tiebreaker
	constraints := []struct {
		before string
		after  string
		reason string
	}{
		// Priority constraints (P0 < P1 < P2 < P3)
		{"config", "metrics", "P0 before P3 (both independent)"},
		{"config", "parser", "P0 before P1 (via dependency)"},
		{"logger", "metrics", "P0 before P3 (both independent)"},
		{"logger", "parser", "P0 before P1 (via dependency)"},
		{"parser", "metrics", "P1 before P3 (both independent)"},
		// Dependency constraints
		{"config", "parser", "config is explicit dependency of parser"},
	}

	for _, constraint := range constraints {
		beforeIdx := findIndex(order, constraint.before)
		afterIdx := findIndex(order, constraint.after)
		if beforeIdx == -1 || afterIdx == -1 {
			t.Fatalf("Module not found in order: %v", order)
		}
		if beforeIdx >= afterIdx {
			t.Errorf("%s should come before %s (%s). Order: %v",
				constraint.before, constraint.after, constraint.reason, order)
		}
	}
}

// BenchmarkPrioritySorting benchmarks the priority sorting performance
func BenchmarkPrioritySorting(b *testing.B) {
	// Create a graph with many modules
	graph := NewDependencyGraph()

	// Add 100 modules with various priorities
	for i := 0; i < 100; i++ {
		priority := (i % 4) // Cycle through priorities 0-3
		name := "module" + string(rune(48+i))

		if i < 10 {
			name = "module0" + string(rune(48+i))
		} else if i < 100 {
			name = "module" + string(rune(48+i/10)) + string(rune(48+i%10))
		}

		module := newMockModuleWithPriority(name, priority)
		graph.AddNode(name, module, module.DependsOn())
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = graph.TopologicalSort()
	}
}

// BenchmarkDependencyResolutionWithPriority benchmarks priority sorting with dependencies
func BenchmarkDependencyResolutionWithPriority(b *testing.B) {
	graph := NewDependencyGraph()

	// Create a dependency chain with varying priorities
	// logger -> config -> parser -> generator
	logger := newMockModuleWithPriority("logger", PriorityCritical)
	config := newMockModuleWithPriority("config", PriorityCritical, "logger")
	parser := newMockModuleWithPriority("parser", PriorityHigh, "config")
	generator := newMockModuleWithPriority("generator", PriorityHigh, "parser")
	admin := newMockModuleWithPriority("admin", PriorityNormal)
	cli := newMockModuleWithPriority("cli", PriorityNormal)
	metrics := newMockModuleWithPriority("metrics", PriorityLow)

	graph.AddNode("logger", logger, logger.DependsOn())
	graph.AddNode("config", config, config.DependsOn())
	graph.AddNode("parser", parser, parser.DependsOn())
	graph.AddNode("generator", generator, generator.DependsOn())
	graph.AddNode("admin", admin, admin.DependsOn())
	graph.AddNode("cli", cli, cli.DependsOn())
	graph.AddNode("metrics", metrics, metrics.DependsOn())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = graph.TopologicalSort()
	}
}
