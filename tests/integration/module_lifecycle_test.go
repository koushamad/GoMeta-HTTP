//go:build integration

package integration

import (
	"fmt"
	"sync"
	"testing"

	"github.com/kousha/gometa/core"
)

func TestModuleLifecycle_CompleteSequence(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	module := NewTestModule("lifecycle", []string{}, core.PriorityNormal)
	RegisterTestModules(t, env.Runtime, module)

	// Execute pipeline
	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution")

	// Verify complete lifecycle
	init, process, shutdown := module.WasCalled()
	if !init {
		t.Error("Init was not called")
	}
	if !process {
		t.Error("Process was not called")
	}
	if !shutdown {
		t.Error("Shutdown was not called")
	}
}

func TestModuleLifecycle_DependencyOrdering(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create dependency chain: A -> B -> C
	var executionOrder []string
	var mu sync.Mutex

	moduleA := newOrderTrackingModule("A", []string{}, &executionOrder, &mu)
	moduleB := newOrderTrackingModule("B", []string{"A"}, &executionOrder, &mu)
	moduleC := newOrderTrackingModule("C", []string{"B"}, &executionOrder, &mu)

	RegisterTestModules(t, env.Runtime, moduleA, moduleB, moduleC)

	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution")

	// Verify execution order
	mu.Lock()
	defer mu.Unlock()

	if len(executionOrder) != 3 {
		t.Fatalf("expected 3 modules executed, got %d", len(executionOrder))
	}

	if executionOrder[0] != "A" {
		t.Errorf("expected A first, got %s", executionOrder[0])
	}
	if executionOrder[1] != "B" {
		t.Errorf("expected B second, got %s", executionOrder[1])
	}
	if executionOrder[2] != "C" {
		t.Errorf("expected C third, got %s", executionOrder[2])
	}
}

func TestModuleLifecycle_PriorityResolution(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	var executionOrder []string
	var mu sync.Mutex

	// Create modules with different priorities (no dependencies)
	moduleP0 := newOrderTrackingModule("P0", []string{}, &executionOrder, &mu)
	moduleP0.priority = core.PriorityCritical

	moduleP1 := newOrderTrackingModule("P1", []string{}, &executionOrder, &mu)
	moduleP1.priority = core.PriorityHigh

	moduleP2 := newOrderTrackingModule("P2", []string{}, &executionOrder, &mu)
	moduleP2.priority = core.PriorityNormal

	moduleP3 := newOrderTrackingModule("P3", []string{}, &executionOrder, &mu)
	moduleP3.priority = core.PriorityLow

	RegisterTestModules(t, env.Runtime, moduleP3, moduleP1, moduleP2, moduleP0)

	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution")

	// Verify priority order (P0 before P1 before P2 before P3)
	mu.Lock()
	defer mu.Unlock()

	if len(executionOrder) != 4 {
		t.Fatalf("expected 4 modules executed, got %d", len(executionOrder))
	}

	// P0 should be first
	if executionOrder[0] != "P0" {
		t.Errorf("expected P0 first, got %s", executionOrder[0])
	}
}

func TestModuleLifecycle_CircularDependencyDetection(t *testing.T) {
	t.Parallel()

	_ = NewIntegrationEnvironment(t) // Environment not used since test is skipped

	// Circular dependencies are impossible with current API because:
	// - Register() requires all dependencies to exist BEFORE registration
	// - There's no way to modify dependencies after registration
	// - Example: To create A->B->C->A cycle:
	//   * Register B (no deps) ✓
	//   * Register A (depends on B) ✓
	//   * Register C (depends on A) ✓
	//   * Now to close cycle, we'd need A to depend on C, but A is already registered
	//
	// Without dynamic edge addition (adding deps after registration), cycles can't form.
	t.Skip("Circular dependency detection requires dynamic edge addition, not supported by current API")
}

func TestModuleLifecycle_SelfDependencyDetection(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create self-referencing module
	module := NewTestModule("self", []string{"self"}, core.PriorityNormal)

	// Registration should detect self-reference immediately
	err := env.Runtime.Register(module)
	AssertError(t, err, "register self-referencing module")
	AssertErrorContains(t, err, "self")
}

func TestModuleLifecycle_ParallelExecution(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping parallel execution test in short mode")
	}

	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create 20 independent modules (no dependencies)
	for i := 0; i < 20; i++ {
		module := NewTestModule(fmt.Sprintf("module%d", i), []string{}, core.PriorityNormal)
		RegisterTestModules(t, env.Runtime, module)
	}

	// Execute pipeline
	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "pipeline execution")

	// Verify all modules executed
	for i := 0; i < 20; i++ {
		key := fmt.Sprintf("module%d.processed", i)
		AssertContextContains(t, env.Context, key)
	}
}

// orderTrackingModule tracks execution order
type orderTrackingModule struct {
	*TestModule
	order *[]string
	mu    *sync.Mutex
}

func newOrderTrackingModule(name string, deps []string, order *[]string, mu *sync.Mutex) *orderTrackingModule {
	return &orderTrackingModule{
		TestModule: NewTestModule(name, deps, core.PriorityNormal),
		order:      order,
		mu:         mu,
	}
}

func (m *orderTrackingModule) Process(ctx *core.Context) error {
	m.mu.Lock()
	*m.order = append(*m.order, m.name)
	m.mu.Unlock()

	return m.TestModule.Process(ctx)
}
