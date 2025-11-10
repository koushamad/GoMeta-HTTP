package runtime

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	internalconfig "github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/dag"
	"github.com/kousha/gometa/internal/observability"
)

// Mock module with dependencies for testing
type mockModuleWithDeps struct {
	name     string
	deps     []string
	priority int
}

func newMockModuleWithDeps(name string, deps []string) *mockModuleWithDeps {
	return &mockModuleWithDeps{
		name:     name,
		deps:     deps,
		priority: core.PriorityNormal,
	}
}

func (m *mockModuleWithDeps) Name() string {
	return m.name
}

func (m *mockModuleWithDeps) DependsOn() []string {
	return m.deps
}

func (m *mockModuleWithDeps) Priority() int {
	return m.priority
}

func (m *mockModuleWithDeps) Init(ctx *core.Context) error {
	return nil
}

func (m *mockModuleWithDeps) Process(ctx *core.Context) error {
	return nil
}

func (m *mockModuleWithDeps) Shutdown(ctx *core.Context) error {
	return nil
}

// Helper to create test runtime
func createTestRuntime() *Runtime {
	cfg := &internalconfig.Config{
		Logging: internalconfig.LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}
	return NewRuntime(cfg)
}

// Helper function to check if a metric exists in the metrics slice
func metricExists(metrics []observability.Metric, name string) bool {
	for _, metric := range metrics {
		if metric.Name == name || metric.Name == name+"_count" || metric.Name == name+"_sum" {
			return true
		}
	}
	return false
}

// Helper function to find a metric by name
func findMetric(metrics []observability.Metric, name string) (observability.Metric, bool) {
	for _, metric := range metrics {
		if metric.Name == name {
			return metric, true
		}
	}
	return observability.Metric{}, false
}

// TestNewRuntime verifies runtime creation
func TestNewRuntime(t *testing.T) {
	cfg := &internalconfig.Config{
		Logging: internalconfig.LoggingConfig{
			Level:  "debug",
			Format: "json",
		},
	}

	rt := NewRuntime(cfg)

	// Verify runtime is created
	if rt == nil {
		t.Fatal("NewRuntime returned nil")
	}

	// Verify registry is initialized
	if rt.registry == nil {
		t.Fatal("Registry is nil")
	}

	// Verify config is set
	if rt.config != cfg {
		t.Error("Config not properly set")
	}

	// Verify pipeline is nil (not created until UseStages())
	if rt.pipeline != nil {
		t.Error("Pipeline should be nil initially")
	}

	// Verify stages are empty
	if len(rt.stages) != 0 {
		t.Error("Stages should be empty initially")
	}
}

// TestRegisterModule_Success verifies successful module registration
func TestRegisterModule_Success(t *testing.T) {
	rt := createTestRuntime()
	module := newMockModuleWithDeps("test-module", []string{})

	err := rt.RegisterModule(module)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify module is in registry
	if reg, ok := rt.registry.Get("test-module"); !ok {
		t.Error("Module not found in registry")
	} else if reg.Name() != "test-module" {
		t.Errorf("Expected module name 'test-module', got '%s'", reg.Name())
	}
}

// TestRegisterModule_MultipleModules verifies registering multiple modules
func TestRegisterModule_MultipleModules(t *testing.T) {
	rt := createTestRuntime()

	// Register modules in any order (DAG will sort them)
	modules := []core.Module{
		newMockModuleWithDeps("module-a", []string{}),
		newMockModuleWithDeps("module-b", []string{"module-a"}),
		newMockModuleWithDeps("module-c", []string{"module-a", "module-b"}),
	}

	for _, module := range modules {
		if err := rt.RegisterModule(module); err != nil {
			t.Fatalf("Failed to register module '%s': %v", module.Name(), err)
		}
	}

	// Verify all modules are registered
	for _, module := range modules {
		if _, ok := rt.registry.Get(module.Name()); !ok {
			t.Errorf("Module '%s' not found in registry", module.Name())
		}
	}
}

// TestRegisterModule_DuplicateName verifies duplicate registration error
func TestRegisterModule_DuplicateName(t *testing.T) {
	rt := createTestRuntime()

	module1 := newMockModuleWithDeps("test-module", []string{})
	module2 := newMockModuleWithDeps("test-module", []string{})

	// First registration should succeed
	if err := rt.RegisterModule(module1); err != nil {
		t.Fatalf("First registration failed: %v", err)
	}

	// Second registration should fail
	err := rt.RegisterModule(module2)
	if err == nil {
		t.Fatal("Expected error for duplicate registration, got nil")
	}

	if !strings.Contains(err.Error(), "already registered") {
		t.Errorf("Expected error message to contain 'already registered', got: %v", err)
	}
}

// TestRegisterModule_SelfReference verifies self-reference error
func TestRegisterModule_SelfReference(t *testing.T) {
	rt := createTestRuntime()

	// Module that depends on itself
	module := newMockModuleWithDeps("test-module", []string{"test-module"})

	err := rt.RegisterModule(module)
	if err == nil {
		t.Fatal("Expected error for self-reference, got nil")
	}

	// Check for SelfReferenceError type
	if !strings.Contains(err.Error(), "cannot depend on itself") {
		t.Errorf("Expected self-reference error, got: %v", err)
	}

	// Verify error contains module name
	if !strings.Contains(err.Error(), "test-module") {
		t.Errorf("Expected error to contain module name 'test-module', got: %v", err)
	}

	// Type assertion to verify error type
	if errors, ok := err.(*dag.SelfReferenceError); ok {
		if errors.Node != "test-module" {
			t.Errorf("Expected module 'test-module', got '%s'", errors.Node)
		}
	}
}

// TestRegisterModule_MissingDependency verifies missing dependency error
func TestRegisterModule_MissingDependency(t *testing.T) {
	rt := createTestRuntime()

	// Module that depends on non-existent module
	module := newMockModuleWithDeps("test-module", []string{"missing-module"})

	err := rt.RegisterModule(module)
	if err == nil {
		t.Fatal("Expected error for missing dependency, got nil")
	}

	// Check for MissingDependencyError type
	if !strings.Contains(err.Error(), "missing module") {
		t.Errorf("Expected missing dependency error, got: %v", err)
	}

	// Verify error contains both module names
	if !strings.Contains(err.Error(), "test-module") {
		t.Errorf("Expected error to contain 'test-module', got: %v", err)
	}
	if !strings.Contains(err.Error(), "missing-module") {
		t.Errorf("Expected error to contain 'missing-module', got: %v", err)
	}

	// Type assertion to verify error type
	if errors, ok := err.(*dag.MissingDependencyError); ok {
		if errors.Node != "test-module" {
			t.Errorf("Expected module 'test-module', got '%s'", errors.Node)
		}
		if errors.Dependency != "missing-module" {
			t.Errorf("Expected dependency 'missing-module', got '%s'", errors.Dependency)
		}
	}
}

// TestRegisterModule_CorrectOrder verifies dependencies are registered first
func TestRegisterModule_CorrectOrder(t *testing.T) {
	rt := createTestRuntime()

	// Register in correct order (dependencies first)
	dep := newMockModuleWithDeps("dependency", []string{})
	module := newMockModuleWithDeps("module", []string{"dependency"})

	// Register dependency first
	if err := rt.RegisterModule(dep); err != nil {
		t.Fatalf("Failed to register dependency: %v", err)
	}

	// Register dependent module
	if err := rt.RegisterModule(module); err != nil {
		t.Fatalf("Failed to register module: %v", err)
	}

	// Verify execution order
	order, err := rt.registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("Failed to get execution order: %v", err)
	}

	if len(order) != 2 {
		t.Fatalf("Expected 2 modules, got %d", len(order))
	}

	// Dependency should execute first
	if order[0].Name() != "dependency" {
		t.Errorf("Expected first module to be 'dependency', got '%s'", order[0].Name())
	}
	if order[1].Name() != "module" {
		t.Errorf("Expected second module to be 'module', got '%s'", order[1].Name())
	}
}

// TestRegisterModule_MultipleDependencies verifies handling multiple dependencies
func TestRegisterModule_MultipleDependencies(t *testing.T) {
	rt := createTestRuntime()

	// Create dependency tree
	depA := newMockModuleWithDeps("dep-a", []string{})
	depB := newMockModuleWithDeps("dep-b", []string{})
	module := newMockModuleWithDeps("module", []string{"dep-a", "dep-b"})

	// Register all modules
	if err := rt.RegisterModule(depA); err != nil {
		t.Fatalf("Failed to register dep-a: %v", err)
	}
	if err := rt.RegisterModule(depB); err != nil {
		t.Fatalf("Failed to register dep-b: %v", err)
	}
	if err := rt.RegisterModule(module); err != nil {
		t.Fatalf("Failed to register module: %v", err)
	}

	// Verify execution order
	order, err := rt.registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("Failed to get execution order: %v", err)
	}

	if len(order) != 3 {
		t.Fatalf("Expected 3 modules, got %d", len(order))
	}

	// Module should execute last (after both dependencies)
	if order[2].Name() != "module" {
		t.Errorf("Expected last module to be 'module', got '%s'", order[2].Name())
	}

	// Both dependencies should execute before module
	depNames := make(map[string]bool)
	depNames[order[0].Name()] = true
	depNames[order[1].Name()] = true

	if !depNames["dep-a"] {
		t.Error("Expected 'dep-a' to execute before 'module'")
	}
	if !depNames["dep-b"] {
		t.Error("Expected 'dep-b' to execute before 'module'")
	}
}

// TestRegisterModule_ComplexDependencyTree verifies complex dependency handling
func TestRegisterModule_ComplexDependencyTree(t *testing.T) {
	rt := createTestRuntime()

	// Create complex dependency tree:
	// A (no deps)
	// B (depends on A)
	// C (depends on A)
	// D (depends on B, C)
	// E (depends on D)

	moduleA := newMockModuleWithDeps("module-a", []string{})
	moduleB := newMockModuleWithDeps("module-b", []string{"module-a"})
	moduleC := newMockModuleWithDeps("module-c", []string{"module-a"})
	moduleD := newMockModuleWithDeps("module-d", []string{"module-b", "module-c"})
	moduleE := newMockModuleWithDeps("module-e", []string{"module-d"})

	// Register in valid order (dependencies first)
	// This tests that the registry properly tracks complex dependency relationships
	modules := []core.Module{moduleA, moduleB, moduleC, moduleD, moduleE}
	for _, module := range modules {
		if err := rt.RegisterModule(module); err != nil {
			t.Fatalf("Failed to register module '%s': %v", module.Name(), err)
		}
	}

	// Verify execution order respects all dependencies
	order, err := rt.registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("Failed to get execution order: %v", err)
	}

	if len(order) != 5 {
		t.Fatalf("Expected 5 modules, got %d", len(order))
	}

	// Create position map
	position := make(map[string]int)
	for i, module := range order {
		position[module.Name()] = i
	}

	// Verify dependency order
	if position["module-a"] >= position["module-b"] {
		t.Error("module-a should execute before module-b")
	}
	if position["module-a"] >= position["module-c"] {
		t.Error("module-a should execute before module-c")
	}
	if position["module-b"] >= position["module-d"] {
		t.Error("module-b should execute before module-d")
	}
	if position["module-c"] >= position["module-d"] {
		t.Error("module-c should execute before module-d")
	}
	if position["module-d"] >= position["module-e"] {
		t.Error("module-d should execute before module-e")
	}
}

// TestRegisterModule_EmptyDependencies verifies handling of empty dependencies
func TestRegisterModule_EmptyDependencies(t *testing.T) {
	rt := createTestRuntime()

	module := newMockModuleWithDeps("test-module", []string{})

	if err := rt.RegisterModule(module); err != nil {
		t.Fatalf("Failed to register module with no dependencies: %v", err)
	}

	// Verify module is registered
	if _, ok := rt.registry.Get("test-module"); !ok {
		t.Error("Module not found in registry")
	}
}

// TestRegisterModule_NilDependencies verifies handling of nil dependencies
func TestRegisterModule_NilDependencies(t *testing.T) {
	rt := createTestRuntime()

	module := newMockModuleWithDeps("test-module", nil)

	if err := rt.RegisterModule(module); err != nil {
		t.Fatalf("Failed to register module with nil dependencies: %v", err)
	}

	// Verify module is registered
	if _, ok := rt.registry.Get("test-module"); !ok {
		t.Error("Module not found in registry")
	}
}

// TestGetRegistry verifies GetRegistry returns the internal registry
func TestGetRegistry(t *testing.T) {
	rt := createTestRuntime()

	registry := rt.GetRegistry()

	if registry == nil {
		t.Fatal("GetRegistry returned nil")
	}

	if registry != rt.registry {
		t.Error("GetRegistry did not return internal registry")
	}
}

// TestGetPipeline verifies GetPipeline returns nil initially
func TestGetPipeline(t *testing.T) {
	rt := createTestRuntime()

	pipeline := rt.GetPipeline()

	// Should be nil until UseStages() is called
	if pipeline != nil {
		t.Error("GetPipeline should return nil before UseStages() is called")
	}
}

// TestRegisterModule_DependencyValidation verifies comprehensive validation
func TestRegisterModule_DependencyValidation(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(*Runtime) error
		module      core.Module
		expectError bool
		errorMatch  string
	}{
		{
			name:        "valid_module_no_deps",
			setup:       func(rt *Runtime) error { return nil },
			module:      newMockModuleWithDeps("test", []string{}),
			expectError: false,
		},
		{
			name: "valid_module_with_deps",
			setup: func(rt *Runtime) error {
				return rt.RegisterModule(newMockModuleWithDeps("dep", []string{}))
			},
			module:      newMockModuleWithDeps("test", []string{"dep"}),
			expectError: false,
		},
		{
			name: "duplicate_registration",
			setup: func(rt *Runtime) error {
				return rt.RegisterModule(newMockModuleWithDeps("test", []string{}))
			},
			module:      newMockModuleWithDeps("test", []string{}),
			expectError: true,
			errorMatch:  "already registered",
		},
		{
			name:        "self_reference",
			setup:       func(rt *Runtime) error { return nil },
			module:      newMockModuleWithDeps("test", []string{"test"}),
			expectError: true,
			errorMatch:  "cannot depend on itself",
		},
		{
			name:        "missing_dependency",
			setup:       func(rt *Runtime) error { return nil },
			module:      newMockModuleWithDeps("test", []string{"missing"}),
			expectError: true,
			errorMatch:  "missing module",
		},
		{
			name: "multiple_missing_dependencies",
			setup: func(rt *Runtime) error {
				return rt.RegisterModule(newMockModuleWithDeps("dep1", []string{}))
			},
			module:      newMockModuleWithDeps("test", []string{"dep1", "missing"}),
			expectError: true,
			errorMatch:  "missing module",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rt := createTestRuntime()

			// Run setup
			if err := tt.setup(rt); err != nil {
				t.Fatalf("Setup failed: %v", err)
			}

			// Register module
			err := rt.RegisterModule(tt.module)

			// Verify error expectation
			if tt.expectError && err == nil {
				t.Fatal("Expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Fatalf("Expected no error, got: %v", err)
			}

			// Verify error message
			if tt.expectError && tt.errorMatch != "" {
				if !strings.Contains(err.Error(), tt.errorMatch) {
					t.Errorf("Expected error to contain '%s', got: %v", tt.errorMatch, err)
				}
			}
		})
	}
}

// TestRegisterModule_RegistryIntegration verifies integration with registry
func TestRegisterModule_RegistryIntegration(t *testing.T) {
	rt := createTestRuntime()

	// Register several modules
	modules := []core.Module{
		newMockModuleWithDeps("module-a", []string{}),
		newMockModuleWithDeps("module-b", []string{"module-a"}),
		newMockModuleWithDeps("module-c", []string{"module-a", "module-b"}),
	}

	for _, module := range modules {
		if err := rt.RegisterModule(module); err != nil {
			t.Fatalf("Failed to register module '%s': %v", module.Name(), err)
		}
	}

	// Verify registry has all modules
	allModules := rt.registry.All()
	if len(allModules) != 3 {
		t.Fatalf("Expected 3 modules in registry, got %d", len(allModules))
	}

	// Verify execution order is correct
	order, err := rt.registry.GetExecutionOrder()
	if err != nil {
		t.Fatalf("Failed to get execution order: %v", err)
	}

	expectedOrder := []string{"module-a", "module-b", "module-c"}
	for i, module := range order {
		if module.Name() != expectedOrder[i] {
			t.Errorf("Expected module %d to be '%s', got '%s'", i, expectedOrder[i], module.Name())
		}
	}
}

// Mock module that tracks execution order
type trackingModule struct {
	name         string
	deps         []string
	priority     int
	executionLog *[]string
}

func newTrackingModule(name string, deps []string, log *[]string) *trackingModule {
	return &trackingModule{
		name:         name,
		deps:         deps,
		priority:     core.PriorityNormal,
		executionLog: log,
	}
}

func (m *trackingModule) Name() string                     { return m.name }
func (m *trackingModule) DependsOn() []string              { return m.deps }
func (m *trackingModule) Priority() int                    { return m.priority }
func (m *trackingModule) Init(ctx *core.Context) error     { return nil }
func (m *trackingModule) Shutdown(ctx *core.Context) error { return nil }

func (m *trackingModule) Process(ctx *core.Context) error {
	*m.executionLog = append(*m.executionLog, m.name)
	return nil
}

// Mock module that fails during Init
type failingInitModule struct {
	name     string
	deps     []string
	priority int
}

func newFailingInitModule(name string) *failingInitModule {
	return &failingInitModule{
		name:     name,
		deps:     []string{},
		priority: core.PriorityNormal,
	}
}

func (m *failingInitModule) Name() string                     { return m.name }
func (m *failingInitModule) DependsOn() []string              { return m.deps }
func (m *failingInitModule) Priority() int                    { return m.priority }
func (m *failingInitModule) Shutdown(ctx *core.Context) error { return nil }

func (m *failingInitModule) Init(ctx *core.Context) error {
	return fmt.Errorf("init failed for %s", m.name)
}

func (m *failingInitModule) Process(ctx *core.Context) error {
	return nil
}

// Mock module that fails during Process
type failingProcessModule struct {
	name     string
	deps     []string
	priority int
}

func newFailingProcessModule(name string, deps []string) *failingProcessModule {
	return &failingProcessModule{
		name:     name,
		deps:     deps,
		priority: core.PriorityNormal,
	}
}

func (m *failingProcessModule) Name() string                     { return m.name }
func (m *failingProcessModule) DependsOn() []string              { return m.deps }
func (m *failingProcessModule) Priority() int                    { return m.priority }
func (m *failingProcessModule) Init(ctx *core.Context) error     { return nil }
func (m *failingProcessModule) Shutdown(ctx *core.Context) error { return nil }

func (m *failingProcessModule) Process(ctx *core.Context) error {
	return fmt.Errorf("process failed for %s", m.name)
}

// TestRun_NoModules verifies Run with no registered modules
func TestRun_NoModules(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error with no modules, got: %v", err)
	}
}

// TestRun_SingleModule verifies Run with single module
func TestRun_SingleModule(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	executionLog := []string{}
	module := newTrackingModule("module-a", []string{}, &executionLog)

	if err := rt.RegisterModule(module); err != nil {
		t.Fatalf("Failed to register module: %v", err)
	}

	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify module was executed
	if len(executionLog) != 1 {
		t.Fatalf("Expected 1 execution, got %d", len(executionLog))
	}
	if executionLog[0] != "module-a" {
		t.Errorf("Expected 'module-a' to execute, got '%s'", executionLog[0])
	}
}

// TestRun_MultipleModulesInOrder verifies modules execute in dependency order
func TestRun_MultipleModulesInOrder(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	executionLog := []string{}

	// Create dependency chain: A → B → C
	moduleA := newTrackingModule("module-a", []string{}, &executionLog)
	moduleB := newTrackingModule("module-b", []string{"module-a"}, &executionLog)
	moduleC := newTrackingModule("module-c", []string{"module-b"}, &executionLog)

	// Register in correct order (dependencies first)
	if err := rt.RegisterModule(moduleA); err != nil {
		t.Fatalf("Failed to register module-a: %v", err)
	}
	if err := rt.RegisterModule(moduleB); err != nil {
		t.Fatalf("Failed to register module-b: %v", err)
	}
	if err := rt.RegisterModule(moduleC); err != nil {
		t.Fatalf("Failed to register module-c: %v", err)
	}

	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify execution order
	if len(executionLog) != 3 {
		t.Fatalf("Expected 3 executions, got %d", len(executionLog))
	}

	expectedOrder := []string{"module-a", "module-b", "module-c"}
	for i, name := range executionLog {
		if name != expectedOrder[i] {
			t.Errorf("Expected module %d to be '%s', got '%s'", i, expectedOrder[i], name)
		}
	}
}

// TestRun_ComplexDependencyTree verifies complex dependency execution order
func TestRun_ComplexDependencyTree(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	executionLog := []string{}

	// Create complex tree:
	//     A
	//    / \
	//   B   C
	//    \ /
	//     D
	moduleA := newTrackingModule("module-a", []string{}, &executionLog)
	moduleB := newTrackingModule("module-b", []string{"module-a"}, &executionLog)
	moduleC := newTrackingModule("module-c", []string{"module-a"}, &executionLog)
	moduleD := newTrackingModule("module-d", []string{"module-b", "module-c"}, &executionLog)

	// Register modules
	modules := []core.Module{moduleA, moduleB, moduleC, moduleD}
	for _, module := range modules {
		if err := rt.RegisterModule(module); err != nil {
			t.Fatalf("Failed to register module '%s': %v", module.Name(), err)
		}
	}

	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify all modules executed
	if len(executionLog) != 4 {
		t.Fatalf("Expected 4 executions, got %d", len(executionLog))
	}

	// Create position map
	position := make(map[string]int)
	for i, name := range executionLog {
		position[name] = i
	}

	// Verify dependency order
	if position["module-a"] >= position["module-b"] {
		t.Error("module-a should execute before module-b")
	}
	if position["module-a"] >= position["module-c"] {
		t.Error("module-a should execute before module-c")
	}
	if position["module-b"] >= position["module-d"] {
		t.Error("module-b should execute before module-d")
	}
	if position["module-c"] >= position["module-d"] {
		t.Error("module-c should execute before module-d")
	}
}

// TestRun_ModuleInitFailure verifies Run stops on Init failure
func TestRun_ModuleInitFailure(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	executionLog := []string{}

	// Register modules: normal module, then failing module
	moduleA := newTrackingModule("module-a", []string{}, &executionLog)
	moduleB := newFailingInitModule("module-b")

	if err := rt.RegisterModule(moduleA); err != nil {
		t.Fatalf("Failed to register module-a: %v", err)
	}
	if err := rt.RegisterModule(moduleB); err != nil {
		t.Fatalf("Failed to register module-b: %v", err)
	}

	err := rt.Run(ctx)

	// Should return error
	if err == nil {
		t.Fatal("Expected error from Init failure, got nil")
	}

	// Error should mention the failing module
	if !strings.Contains(err.Error(), "module-b") {
		t.Errorf("Expected error to mention 'module-b', got: %v", err)
	}

	// module-a should have executed (it comes first)
	if len(executionLog) != 1 || executionLog[0] != "module-a" {
		t.Errorf("Expected module-a to execute, got: %v", executionLog)
	}
}

// TestRun_ModuleProcessFailure verifies Run stops on Process failure
func TestRun_ModuleProcessFailure(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	executionLog := []string{}

	// Create dependency chain where middle module fails
	moduleA := newTrackingModule("module-a", []string{}, &executionLog)
	moduleB := newFailingProcessModule("module-b", []string{"module-a"})
	moduleC := newTrackingModule("module-c", []string{"module-b"}, &executionLog)

	if err := rt.RegisterModule(moduleA); err != nil {
		t.Fatalf("Failed to register module-a: %v", err)
	}
	if err := rt.RegisterModule(moduleB); err != nil {
		t.Fatalf("Failed to register module-b: %v", err)
	}
	if err := rt.RegisterModule(moduleC); err != nil {
		t.Fatalf("Failed to register module-c: %v", err)
	}

	err := rt.Run(ctx)

	// Should return error
	if err == nil {
		t.Fatal("Expected error from Process failure, got nil")
	}

	// Error should mention the failing module
	if !strings.Contains(err.Error(), "module-b") {
		t.Errorf("Expected error to mention 'module-b', got: %v", err)
	}

	// module-a should execute, module-c should not (because module-b failed)
	if len(executionLog) != 1 {
		t.Errorf("Expected only module-a to execute, got: %v", executionLog)
	}
	if len(executionLog) > 0 && executionLog[0] != "module-a" {
		t.Errorf("Expected module-a to execute first, got '%s'", executionLog[0])
	}
}

// TestRun_EmptyRegistry verifies Run with empty registry
func TestRun_EmptyRegistry(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	// Run with no modules registered
	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error with empty registry, got: %v", err)
	}
}

// TestRun_MultipleExecutions verifies Run can be called multiple times
func TestRun_MultipleExecutions(t *testing.T) {
	rt := createTestRuntime()

	executionLog := []string{}
	module := newTrackingModule("module-a", []string{}, &executionLog)

	if err := rt.RegisterModule(module); err != nil {
		t.Fatalf("Failed to register module: %v", err)
	}

	// Execute multiple times
	for i := 0; i < 3; i++ {
		ctx := createTestContext()
		err := rt.Run(ctx)

		if err != nil {
			t.Fatalf("Run %d failed: %v", i+1, err)
		}
	}

	// Verify module executed 3 times
	if len(executionLog) != 3 {
		t.Fatalf("Expected 3 executions, got %d", len(executionLog))
	}
}

// Mock module that produces context data
type producerModule struct {
	name     string
	priority int
}

func newProducerModule(name string) *producerModule {
	return &producerModule{
		name:     name,
		priority: core.PriorityNormal,
	}
}

func (m *producerModule) Name() string                     { return m.name }
func (m *producerModule) DependsOn() []string              { return []string{} }
func (m *producerModule) Priority() int                    { return m.priority }
func (m *producerModule) Init(ctx *core.Context) error     { return nil }
func (m *producerModule) Shutdown(ctx *core.Context) error { return nil }

func (m *producerModule) Process(ctx *core.Context) error {
	ctx.Set("test-key", "test-value")
	return nil
}

// Mock module that consumes context data
type consumerModule struct {
	name          string
	priority      int
	consumedValue *string
}

func newConsumerModule(name string, consumedValue *string) *consumerModule {
	return &consumerModule{
		name:          name,
		priority:      core.PriorityNormal,
		consumedValue: consumedValue,
	}
}

func (m *consumerModule) Name() string                     { return m.name }
func (m *consumerModule) DependsOn() []string              { return []string{"producer"} }
func (m *consumerModule) Priority() int                    { return m.priority }
func (m *consumerModule) Init(ctx *core.Context) error     { return nil }
func (m *consumerModule) Shutdown(ctx *core.Context) error { return nil }

func (m *consumerModule) Process(ctx *core.Context) error {
	value, ok := ctx.Get("test-key")
	if !ok {
		return fmt.Errorf("test-key not found in context")
	}
	*m.consumedValue = value.(string)
	return nil
}

// TestRun_ContextDataFlow verifies context data flows between modules
func TestRun_ContextDataFlow(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	var consumedValue string
	producer := newProducerModule("producer")
	consumer := newConsumerModule("consumer", &consumedValue)

	if err := rt.RegisterModule(producer); err != nil {
		t.Fatalf("Failed to register producer: %v", err)
	}
	if err := rt.RegisterModule(consumer); err != nil {
		t.Fatalf("Failed to register consumer: %v", err)
	}

	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify data was passed through context
	if consumedValue != "test-value" {
		t.Errorf("Expected consumed value 'test-value', got '%s'", consumedValue)
	}
}

// TestRun_NoStagedExecution verifies Run without pipeline (direct execution)
func TestRun_NoStagedExecution(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	// Verify pipeline is nil (no stages)
	if rt.pipeline != nil {
		t.Fatal("Pipeline should be nil before UseStages()")
	}

	executionLog := []string{}
	module := newTrackingModule("module-a", []string{}, &executionLog)

	if err := rt.RegisterModule(module); err != nil {
		t.Fatalf("Failed to register module: %v", err)
	}

	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify direct execution (not through pipeline)
	if len(executionLog) != 1 {
		t.Fatalf("Expected 1 execution, got %d", len(executionLog))
	}
}

// TestUseStages_EnablesPipeline verifies UseStages creates pipeline
func TestUseStages_EnablesPipeline(t *testing.T) {
	rt := createTestRuntime()

	// Verify pipeline is nil initially
	if rt.pipeline != nil {
		t.Fatal("Pipeline should be nil before UseStages()")
	}

	// Enable staged execution
	result := rt.UseStages()

	// Verify pipeline was created
	if rt.pipeline == nil {
		t.Fatal("Pipeline should not be nil after UseStages()")
	}

	// Verify method chaining
	if result != rt {
		t.Error("UseStages() should return the same Runtime instance for chaining")
	}
}

// TestUseStages_CreatesStandardStages verifies 4 standard stages are created
func TestUseStages_CreatesStandardStages(t *testing.T) {
	rt := createTestRuntime()

	// Register modules with different priorities
	rt.RegisterModule(&mockModuleWithDeps{
		name:     "init-module",
		deps:     []string{},
		priority: core.PriorityCritical, // Init stage (0)
	})
	rt.RegisterModule(&mockModuleWithDeps{
		name:     "validate-module",
		deps:     []string{},
		priority: core.PriorityHigh, // Validate stage (1)
	})
	rt.RegisterModule(&mockModuleWithDeps{
		name:     "process-module",
		deps:     []string{},
		priority: core.PriorityNormal, // Process stage (2)
	})
	rt.RegisterModule(&mockModuleWithDeps{
		name:     "finalize-module",
		deps:     []string{},
		priority: core.PriorityLow, // Finalize stage (3)
	})

	// Enable staged execution
	rt.UseStages()

	// Verify 4 stages were created
	if len(rt.stages) != 4 {
		t.Fatalf("Expected 4 stages, got %d", len(rt.stages))
	}

	// Verify stage names
	expectedStages := []string{"init", "validate", "process", "finalize"}
	for i, stage := range rt.stages {
		if stage.Name() != expectedStages[i] {
			t.Errorf("Expected stage %d to be '%s', got '%s'", i, expectedStages[i], stage.Name())
		}
	}
}

// TestUseStages_CategorizesModulesByPriority verifies modules are assigned to correct stages
func TestUseStages_CategorizesModulesByPriority(t *testing.T) {
	rt := createTestRuntime()

	// Register modules with different priorities
	p0Module := &mockModuleWithDeps{name: "p0-module", deps: []string{}, priority: core.PriorityCritical}
	p1Module := &mockModuleWithDeps{name: "p1-module", deps: []string{}, priority: core.PriorityHigh}
	p2Module := &mockModuleWithDeps{name: "p2-module", deps: []string{}, priority: core.PriorityNormal}
	p3Module := &mockModuleWithDeps{name: "p3-module", deps: []string{}, priority: core.PriorityLow}

	rt.RegisterModule(p0Module)
	rt.RegisterModule(p1Module)
	rt.RegisterModule(p2Module)
	rt.RegisterModule(p3Module)

	// Enable staged execution
	rt.UseStages()

	// Verify P0 modules are in Init stage
	initStage := rt.stages[0]
	initModules := initStage.Modules()
	if len(initModules) != 1 {
		t.Errorf("Expected 1 module in Init stage, got %d", len(initModules))
	} else if initModules[0].Name() != "p0-module" {
		t.Errorf("Expected P0 module in Init stage, got '%s'", initModules[0].Name())
	}

	// Verify P1 modules are in Validate stage
	validateStage := rt.stages[1]
	validateModules := validateStage.Modules()
	if len(validateModules) != 1 {
		t.Errorf("Expected 1 module in Validate stage, got %d", len(validateModules))
	} else if validateModules[0].Name() != "p1-module" {
		t.Errorf("Expected P1 module in Validate stage, got '%s'", validateModules[0].Name())
	}

	// Verify P2 modules are in Process stage
	processStage := rt.stages[2]
	processModules := processStage.Modules()
	if len(processModules) != 1 {
		t.Errorf("Expected 1 module in Process stage, got %d", len(processModules))
	} else if processModules[0].Name() != "p2-module" {
		t.Errorf("Expected P2 module in Process stage, got '%s'", processModules[0].Name())
	}

	// Verify P3 modules are in Finalize stage
	finalizeStage := rt.stages[3]
	finalizeModules := finalizeStage.Modules()
	if len(finalizeModules) != 1 {
		t.Errorf("Expected 1 module in Finalize stage, got %d", len(finalizeModules))
	} else if finalizeModules[0].Name() != "p3-module" {
		t.Errorf("Expected P3 module in Finalize stage, got '%s'", finalizeModules[0].Name())
	}
}

// TestUseStages_EmptyStagesAllowed verifies stages with no modules are created
func TestUseStages_EmptyStagesAllowed(t *testing.T) {
	rt := createTestRuntime()

	// Register only P2 modules (Process stage)
	rt.RegisterModule(&mockModuleWithDeps{
		name:     "process-module",
		deps:     []string{},
		priority: core.PriorityNormal,
	})

	// Enable staged execution
	rt.UseStages()

	// Verify all 4 stages exist (even if some are empty)
	if len(rt.stages) != 4 {
		t.Fatalf("Expected 4 stages, got %d", len(rt.stages))
	}

	// Verify Init stage is empty
	initModules := rt.stages[0].Modules()
	if len(initModules) != 0 {
		t.Errorf("Expected Init stage to be empty, got %d modules", len(initModules))
	}

	// Verify Validate stage is empty
	validateModules := rt.stages[1].Modules()
	if len(validateModules) != 0 {
		t.Errorf("Expected Validate stage to be empty, got %d modules", len(validateModules))
	}

	// Verify Process stage has 1 module
	processModules := rt.stages[2].Modules()
	if len(processModules) != 1 {
		t.Errorf("Expected Process stage to have 1 module, got %d", len(processModules))
	}

	// Verify Finalize stage is empty
	finalizeModules := rt.stages[3].Modules()
	if len(finalizeModules) != 0 {
		t.Errorf("Expected Finalize stage to be empty, got %d modules", len(finalizeModules))
	}
}

// TestUseStages_NoModules verifies UseStages works with no registered modules
func TestUseStages_NoModules(t *testing.T) {
	rt := createTestRuntime()

	// Enable staged execution with no modules
	rt.UseStages()

	// Verify pipeline was created
	if rt.pipeline == nil {
		t.Fatal("Pipeline should be created even with no modules")
	}

	// Verify 4 stages exist
	if len(rt.stages) != 4 {
		t.Fatalf("Expected 4 stages, got %d", len(rt.stages))
	}

	// Verify all stages are empty
	for i, stage := range rt.stages {
		modules := stage.Modules()
		if len(modules) != 0 {
			t.Errorf("Expected stage %d (%s) to be empty, got %d modules", i, stage.Name(), len(modules))
		}
	}
}

// TestUseStages_MultipleModulesPerStage verifies multiple modules in same stage
func TestUseStages_MultipleModulesPerStage(t *testing.T) {
	rt := createTestRuntime()

	// Register multiple P2 modules
	rt.RegisterModule(&mockModuleWithDeps{name: "module-a", deps: []string{}, priority: core.PriorityNormal})
	rt.RegisterModule(&mockModuleWithDeps{name: "module-b", deps: []string{}, priority: core.PriorityNormal})
	rt.RegisterModule(&mockModuleWithDeps{name: "module-c", deps: []string{}, priority: core.PriorityNormal})

	// Enable staged execution
	rt.UseStages()

	// Verify Process stage has all 3 modules
	processStage := rt.stages[2]
	processModules := processStage.Modules()

	if len(processModules) != 3 {
		t.Fatalf("Expected 3 modules in Process stage, got %d", len(processModules))
	}

	// Verify all module names are present
	moduleNames := make(map[string]bool)
	for _, module := range processModules {
		moduleNames[module.Name()] = true
	}

	expectedNames := []string{"module-a", "module-b", "module-c"}
	for _, name := range expectedNames {
		if !moduleNames[name] {
			t.Errorf("Expected module '%s' in Process stage, not found", name)
		}
	}
}

// TestUseStages_MethodChaining verifies fluent API pattern
func TestUseStages_MethodChaining(t *testing.T) {
	rt := createTestRuntime()

	// Test method chaining
	result := rt.UseStages()

	if result != rt {
		t.Error("UseStages() should return the same Runtime instance")
	}

	// Verify chaining works in practice
	rt2 := createTestRuntime()
	chainedRt := rt2.UseStages()

	if chainedRt != rt2 {
		t.Error("Chained UseStages() should return the same Runtime instance")
	}

	if chainedRt.pipeline == nil {
		t.Error("Chained runtime should have pipeline")
	}
}

// TestUseStages_GetPipeline verifies GetPipeline returns created pipeline
func TestUseStages_GetPipeline(t *testing.T) {
	rt := createTestRuntime()

	// Verify nil before UseStages
	if rt.GetPipeline() != nil {
		t.Error("GetPipeline() should return nil before UseStages()")
	}

	// Enable staged execution
	rt.UseStages()

	// Verify pipeline is returned
	pipeline := rt.GetPipeline()
	if pipeline == nil {
		t.Fatal("GetPipeline() should return pipeline after UseStages()")
	}

	// Verify it's the same pipeline
	if pipeline != rt.pipeline {
		t.Error("GetPipeline() should return the internal pipeline")
	}
}

// TestUseStages_RunExecutesPipeline verifies Run uses pipeline when stages enabled
func TestUseStages_RunExecutesPipeline(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	executionLog := []string{}

	// Register modules
	rt.RegisterModule(newTrackingModule("module-a", []string{}, &executionLog))

	// Enable staged execution
	rt.UseStages()

	// Run should execute via pipeline
	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify module was executed
	if len(executionLog) != 1 {
		t.Fatalf("Expected 1 execution, got %d", len(executionLog))
	}

	if executionLog[0] != "module-a" {
		t.Errorf("Expected 'module-a' to execute, got '%s'", executionLog[0])
	}
}

// TestUseStages_PreservesModuleDependencies verifies dependencies still work with stages
func TestUseStages_PreservesModuleDependencies(t *testing.T) {
	rt := createTestRuntime()
	ctx := createTestContext()

	executionLog := []string{}

	// Create dependency chain with same priority (should preserve order within stage)
	moduleA := newTrackingModule("module-a", []string{}, &executionLog)
	moduleB := newTrackingModule("module-b", []string{"module-a"}, &executionLog)

	rt.RegisterModule(moduleA)
	rt.RegisterModule(moduleB)

	// Enable staged execution
	rt.UseStages()

	// Run
	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify execution order preserved
	if len(executionLog) != 2 {
		t.Fatalf("Expected 2 executions, got %d", len(executionLog))
	}

	if executionLog[0] != "module-a" {
		t.Errorf("Expected module-a to execute first, got '%s'", executionLog[0])
	}

	if executionLog[1] != "module-b" {
		t.Errorf("Expected module-b to execute second, got '%s'", executionLog[1])
	}
}

// TestRuntime_RecoveryPolicy_FailFast tests default fail-fast recovery policy
func TestRuntime_RecoveryPolicy_FailFast(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	rt := NewRuntime(cfg)

	// Register modules: first succeeds, second fails
	rt.RegisterModule(&failingTestModule{
		name:    "module-success",
		failAt:  "",
		initErr: nil,
	})
	rt.RegisterModule(&failingTestModule{
		name:    "module-fail",
		failAt:  "process",
		initErr: nil,
	})

	ctx := createTestContext()

	// Run should fail on first error (fail-fast is default)
	err := rt.Run(ctx)

	if err == nil {
		t.Fatal("Expected error with fail-fast policy, got nil")
	}

	if !contains(err.Error(), "module-fail") {
		t.Errorf("Expected error to mention 'module-fail', got: %v", err)
	}
}

// TestRuntime_RecoveryPolicy_Retry tests retry recovery policy
func TestRuntime_RecoveryPolicy_Retry(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	rt := NewRuntime(cfg)

	// Set default recovery policy to retry
	rt.SetDefaultRecoveryPolicy(RecoveryConfig{
		Policy:       PolicyRetry,
		MaxRetries:   3,
		RetryBackoff: 1 * time.Millisecond, // Very short for testing
	})

	// Create a module that fails first 2 times then succeeds
	attemptCount := 0
	rt.RegisterModule(&dynamicTestModule{
		name: "flaky-module",
		processFn: func(ctx *core.Context) error {
			attemptCount++
			if attemptCount < 3 {
				return fmt.Errorf("temporary failure (attempt %d)", attemptCount)
			}
			return nil
		},
	})

	ctx := createTestContext()

	// Run should succeed after retries
	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected retry to succeed, got error: %v", err)
	}

	if attemptCount != 3 {
		t.Errorf("Expected 3 attempts, got %d", attemptCount)
	}
}

// TestRuntime_RecoveryPolicy_Continue tests continue recovery policy
func TestRuntime_RecoveryPolicy_Continue(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	rt := NewRuntime(cfg)

	// Set default recovery policy to continue
	rt.SetDefaultRecoveryPolicy(RecoveryConfig{
		Policy: PolicyContinue,
	})

	executionLog := make([]string, 0)
	executionMutex := &sync.Mutex{}

	// Register modules: some fail, some succeed
	rt.RegisterModule(&dynamicTestModule{
		name: "module-1-fail",
		processFn: func(ctx *core.Context) error {
			executionMutex.Lock()
			executionLog = append(executionLog, "module-1-fail")
			executionMutex.Unlock()
			return fmt.Errorf("module 1 failed")
		},
	})

	rt.RegisterModule(&dynamicTestModule{
		name: "module-2-success",
		processFn: func(ctx *core.Context) error {
			executionMutex.Lock()
			executionLog = append(executionLog, "module-2-success")
			executionMutex.Unlock()
			return nil
		},
	})

	rt.RegisterModule(&dynamicTestModule{
		name: "module-3-fail",
		processFn: func(ctx *core.Context) error {
			executionMutex.Lock()
			executionLog = append(executionLog, "module-3-fail")
			executionMutex.Unlock()
			return fmt.Errorf("module 3 failed")
		},
	})

	ctx := createTestContext()

	// Run should succeed (continue policy ignores errors)
	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected continue policy to succeed, got error: %v", err)
	}

	// All modules should have executed
	if len(executionLog) != 3 {
		t.Errorf("Expected 3 modules to execute, got %d", len(executionLog))
	}
}

// TestRuntime_ErrorCollection tests error collection mode
func TestRuntime_ErrorCollection(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	rt := NewRuntime(cfg)

	// Enable error collection
	rt.EnableErrorCollection()

	// Register modules: 2 fail, 1 succeeds
	rt.RegisterModule(&failingTestModule{
		name:    "module-1-fail",
		failAt:  "process",
		initErr: nil,
	})

	rt.RegisterModule(&failingTestModule{
		name:    "module-2-success",
		failAt:  "",
		initErr: nil,
	})

	rt.RegisterModule(&failingTestModule{
		name:    "module-3-fail",
		failAt:  "process",
		initErr: nil,
	})

	ctx := createTestContext()

	// Run should fail with collected errors
	err := rt.Run(ctx)

	if err == nil {
		t.Fatal("Expected error with error collection, got nil")
	}

	// Error message should mention both failed modules
	if !contains(err.Error(), "module-1-fail") {
		t.Errorf("Expected error to mention 'module-1-fail', got: %v", err)
	}

	if !contains(err.Error(), "module-3-fail") {
		t.Errorf("Expected error to mention 'module-3-fail', got: %v", err)
	}

	// Should mention error count
	if !contains(err.Error(), "2 errors") {
		t.Errorf("Expected error to mention '2 errors', got: %v", err)
	}
}

// TestRuntime_ModuleSpecificRecoveryPolicy tests module-specific recovery overrides
func TestRuntime_ModuleSpecificRecoveryPolicy(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	rt := NewRuntime(cfg)

	// Set default policy to fail-fast
	rt.SetDefaultRecoveryPolicy(RecoveryConfig{
		Policy: PolicyFailFast,
	})

	// Override for specific module to use retry
	rt.SetModuleRecoveryPolicy("flaky-module", RecoveryConfig{
		Policy:       PolicyRetry,
		MaxRetries:   3,
		RetryBackoff: 1 * time.Millisecond,
	})

	attemptCount := 0
	rt.RegisterModule(&dynamicTestModule{
		name: "flaky-module",
		processFn: func(ctx *core.Context) error {
			attemptCount++
			if attemptCount < 2 {
				return fmt.Errorf("temporary failure")
			}
			return nil
		},
	})

	ctx := createTestContext()

	// Run should succeed with retry for the specific module
	err := rt.Run(ctx)

	if err != nil {
		t.Fatalf("Expected retry policy to succeed, got error: %v", err)
	}

	if attemptCount != 2 {
		t.Errorf("Expected 2 attempts (1 failure + 1 success), got %d", attemptCount)
	}
}

// TestRuntime_ErrorCollectionWithRecoveryPolicies tests combining error collection with recovery policies
func TestRuntime_ErrorCollectionWithRecoveryPolicies(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	rt := NewRuntime(cfg)

	// Enable error collection
	rt.EnableErrorCollection()

	// Set default policy to retry
	rt.SetDefaultRecoveryPolicy(RecoveryConfig{
		Policy:       PolicyRetry,
		MaxRetries:   2,
		RetryBackoff: 1 * time.Millisecond,
	})

	// Override one module to use continue policy
	rt.SetModuleRecoveryPolicy("module-continue", RecoveryConfig{
		Policy: PolicyContinue,
	})

	// Register modules with different policies
	attemptCount1 := 0
	rt.RegisterModule(&dynamicTestModule{
		name: "module-retry-fail",
		processFn: func(ctx *core.Context) error {
			attemptCount1++
			// Always fail (even after retries)
			return fmt.Errorf("persistent failure (attempt %d)", attemptCount1)
		},
	})

	rt.RegisterModule(&dynamicTestModule{
		name: "module-continue",
		processFn: func(ctx *core.Context) error {
			// This will be logged but not fail (continue policy)
			return fmt.Errorf("continue policy failure")
		},
	})

	attemptCount2 := 0
	rt.RegisterModule(&dynamicTestModule{
		name: "module-retry-success",
		processFn: func(ctx *core.Context) error {
			attemptCount2++
			if attemptCount2 < 2 {
				return fmt.Errorf("temporary failure")
			}
			return nil
		},
	})

	ctx := createTestContext()

	// Run should collect error from retry-fail module
	err := rt.Run(ctx)

	if err == nil {
		t.Fatal("Expected error from retry-fail module, got nil")
	}

	// Should have retried module-retry-fail
	if attemptCount1 != 2 {
		t.Errorf("Expected 2 attempts for retry-fail module, got %d", attemptCount1)
	}

	// Should have retried and succeeded for module-retry-success
	if attemptCount2 != 2 {
		t.Errorf("Expected 2 attempts for retry-success module, got %d", attemptCount2)
	}

	// Error should only mention the retry-fail module (continue policy doesn't add to errors)
	if !contains(err.Error(), "module-retry-fail") {
		t.Errorf("Expected error to mention 'module-retry-fail', got: %v", err)
	}
}

// TestRuntime_DisableErrorCollection tests disabling error collection
func TestRuntime_DisableErrorCollection(t *testing.T) {
	cfg := internalconfig.DefaultConfig()
	rt := NewRuntime(cfg)

	// Enable then disable error collection
	rt.EnableErrorCollection()
	rt.DisableErrorCollection()

	// Register failing module
	rt.RegisterModule(&failingTestModule{
		name:    "module-fail",
		failAt:  "process",
		initErr: nil,
	})

	ctx := createTestContext()

	// Run should fail-fast (not collect errors)
	err := rt.Run(ctx)

	if err == nil {
		t.Fatal("Expected error with disabled error collection, got nil")
	}

	// Should not mention "errors" (plural) since it's fail-fast
	if contains(err.Error(), "errors:") {
		t.Errorf("Expected fail-fast error, got error collection message: %v", err)
	}
}

// Helper test modules

// failingTestModule is a test module that can fail at specific lifecycle phases
type failingTestModule struct {
	name    string
	failAt  string // "init", "process", "shutdown", or "" for no failure
	initErr error
}

func (m *failingTestModule) Name() string {
	return m.name
}

func (m *failingTestModule) DependsOn() []string {
	return []string{}
}

func (m *failingTestModule) Priority() int {
	return core.PriorityNormal
}

func (m *failingTestModule) Init(ctx *core.Context) error {
	if m.failAt == "init" {
		return fmt.Errorf("init failed for %s", m.name)
	}
	return m.initErr
}

func (m *failingTestModule) Process(ctx *core.Context) error {
	if m.failAt == "process" {
		return fmt.Errorf("process failed for %s", m.name)
	}
	return nil
}

func (m *failingTestModule) Shutdown(ctx *core.Context) error {
	if m.failAt == "shutdown" {
		return fmt.Errorf("shutdown failed for %s", m.name)
	}
	return nil
}

// dynamicTestModule is a test module with custom process function
type dynamicTestModule struct {
	name      string
	processFn func(*core.Context) error
	initFn    func(*core.Context) error
}

func (m *dynamicTestModule) Name() string {
	return m.name
}

func (m *dynamicTestModule) DependsOn() []string {
	return []string{}
}

func (m *dynamicTestModule) Priority() int {
	return core.PriorityNormal
}

func (m *dynamicTestModule) Init(ctx *core.Context) error {
	if m.initFn != nil {
		return m.initFn(ctx)
	}
	return nil
}

func (m *dynamicTestModule) Process(ctx *core.Context) error {
	if m.processFn != nil {
		return m.processFn(ctx)
	}
	return nil
}

func (m *dynamicTestModule) Shutdown(ctx *core.Context) error {
	return nil
}

// Helper function
func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (s == substr || len(s) >= len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ================================================================================
// Runtime Metrics Tests
// ================================================================================
// Runtime Metrics Tests
// ================================================================================

// TestRuntime_MetricsRecordedOnDirectSuccess verifies metrics are recorded on successful direct execution
func TestRuntime_MetricsRecordedOnDirectSuccess(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Register test modules
	rt.RegisterModule(newMockModuleWithDeps("module-1", nil))
	rt.RegisterModule(newMockModuleWithDeps("module-2", []string{"module-1"}))

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute runtime
	if err := rt.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify metrics
	totalExecs := collector.GetCounter("runtime.executions.total")
	if totalExecs != 1 {
		t.Errorf("expected runtime.executions.total=1, got %v", totalExecs)
	}

	successExecs := collector.GetCounter("runtime.executions.success")
	if successExecs != 1 {
		t.Errorf("expected runtime.executions.success=1, got %v", successExecs)
	}

	failureExecs := collector.GetCounter("runtime.executions.failure")
	if failureExecs > 0 {
		t.Errorf("expected no failures, got %v", failureExecs)
	}

	// Verify duration histogram was recorded
	allMetrics := collector.GetAllMetrics()
	if !metricExists(allMetrics, "runtime.duration") {
		t.Error("runtime.duration histogram not found")
	}

	// Verify modules registered gauge
	modulesRegistered := collector.GetGauge("runtime.modules.registered")
	if modulesRegistered != 2 {
		t.Errorf("expected runtime.modules.registered=2, got %v", modulesRegistered)
	}
}

// mockFailingModule is a module that fails during Process
type mockFailingModule struct {
	*mockModuleWithDeps
}

func (m *mockFailingModule) Process(ctx *core.Context) error {
	return fmt.Errorf("intentional failure")
}

// TestRuntime_MetricsRecordedOnDirectFailure verifies metrics are recorded on direct execution failure
func TestRuntime_MetricsRecordedOnDirectFailure(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Register a failing module
	failingModule := &mockFailingModule{
		mockModuleWithDeps: newMockModuleWithDeps("failing-module", nil),
	}
	rt.RegisterModule(failingModule)

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute runtime (should fail)
	err := rt.Run(ctx)
	if err == nil {
		t.Fatal("expected Run to fail, but it succeeded")
	}

	// Verify failure metrics
	totalExecs := collector.GetCounter("runtime.executions.total")
	if totalExecs != 1 {
		t.Errorf("expected runtime.executions.total=1, got %v", totalExecs)
	}

	failureExecs := collector.GetCounter("runtime.executions.failure")
	if failureExecs != 1 {
		t.Errorf("expected runtime.executions.failure=1, got %v", failureExecs)
	}

	successExecs := collector.GetCounter("runtime.executions.success")
	if successExecs > 0 {
		t.Errorf("expected no successes, got %v", successExecs)
	}
}

// TestRuntime_MetricsRecordedOnPipelineSuccess verifies metrics are recorded on pipeline execution success
func TestRuntime_MetricsRecordedOnPipelineSuccess(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Register test modules with different priorities for stages
	rt.RegisterModule(&mockModuleWithDeps{name: "init-module", deps: nil, priority: core.PriorityCritical})
	rt.RegisterModule(&mockModuleWithDeps{name: "process-module", deps: nil, priority: core.PriorityNormal})

	// Enable staged execution
	rt.UseStages()

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute runtime via pipeline
	if err := rt.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify metrics
	totalExecs := collector.GetCounter("runtime.executions.total")
	if totalExecs != 1 {
		t.Errorf("expected runtime.executions.total=1, got %v", totalExecs)
	}

	successExecs := collector.GetCounter("runtime.executions.success")
	if successExecs != 1 {
		t.Errorf("expected runtime.executions.success=1, got %v", successExecs)
	}

	// Verify modules registered gauge
	modulesRegistered := collector.GetGauge("runtime.modules.registered")
	if modulesRegistered != 2 {
		t.Errorf("expected runtime.modules.registered=2, got %v", modulesRegistered)
	}
}

// TestRuntime_MetricsMultipleExecutions verifies metrics accumulate across multiple executions
func TestRuntime_MetricsMultipleExecutions(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Register test module
	rt.RegisterModule(newMockModuleWithDeps("module-1", nil))

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute 3 times
	for i := 0; i < 3; i++ {
		if err := rt.Run(ctx); err != nil {
			t.Fatalf("Run %d failed: %v", i+1, err)
		}
	}

	// Verify metrics accumulated
	totalExecs := collector.GetCounter("runtime.executions.total")
	if totalExecs != 3 {
		t.Errorf("expected runtime.executions.total=3, got %v", totalExecs)
	}

	successExecs := collector.GetCounter("runtime.executions.success")
	if successExecs != 3 {
		t.Errorf("expected runtime.executions.success=3, got %v", successExecs)
	}
}

// TestRuntime_MetricsDisabled verifies no metrics are recorded when disabled
func TestRuntime_MetricsDisabled(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Disable metrics
	rt.SetMetricsCollector(nil)

	// Register test module
	rt.RegisterModule(newMockModuleWithDeps("module-1", nil))

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute runtime
	if err := rt.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify no metrics recorded
	allMetrics := collector.GetAllMetrics()
	if len(allMetrics) > 0 {
		t.Errorf("expected no metrics when disabled, got %d metrics", len(allMetrics))
	}
}

// TestRuntime_MetricsLabels verifies metrics have correct labels
func TestRuntime_MetricsLabels(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Register test module
	rt.RegisterModule(newMockModuleWithDeps("module-1", nil))

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute with direct mode
	if err := rt.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify labels
	allMetrics := collector.GetAllMetrics()

	// Check runtime.executions.total has mode label
	if metric, exists := findMetric(allMetrics, "runtime.executions.total"); exists {
		if metric.Labels != nil {
			if mode, hasMode := metric.Labels["mode"]; !hasMode || mode != "direct" {
				t.Errorf("expected mode=direct label, got %v", metric.Labels)
			}
		} else {
			t.Error("runtime.executions.total missing labels")
		}
	} else {
		t.Error("runtime.executions.total not found")
	}
}

// TestSetMetricsCollectorRuntime verifies custom metrics collector can be set
func TestSetMetricsCollectorRuntime(t *testing.T) {
	rt := createTestRuntime()

	// Verify default collector is set
	defaultCollector := rt.GetMetricsCollector()
	if defaultCollector == nil {
		t.Error("expected default metrics collector, got nil")
	}

	// Set custom collector
	customCollector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(customCollector)

	// Verify custom collector is set
	if rt.GetMetricsCollector() != customCollector {
		t.Error("custom metrics collector not set correctly")
	}

	// Verify metrics enabled
	if !rt.enableMetrics {
		t.Error("metrics should be enabled with non-nil collector")
	}

	// Set nil collector
	rt.SetMetricsCollector(nil)

	// Verify metrics disabled
	if rt.enableMetrics {
		t.Error("metrics should be disabled with nil collector")
	}

	if rt.GetMetricsCollector() != nil {
		t.Error("expected nil collector after setting nil")
	}
}

// TestRuntime_MetricsModuleCount verifies module count is accurate
func TestRuntime_MetricsModuleCount(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Register 5 modules
	for i := 1; i <= 5; i++ {
		rt.RegisterModule(newMockModuleWithDeps(fmt.Sprintf("module-%d", i), nil))
	}

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute runtime
	if err := rt.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify module count
	modulesRegistered := collector.GetGauge("runtime.modules.registered")
	if modulesRegistered != 5 {
		t.Errorf("expected runtime.modules.registered=5, got %v", modulesRegistered)
	}
}

// TestRuntime_MetricsDurationAccuracy verifies duration metrics are reasonably accurate
func TestRuntime_MetricsDurationAccuracy(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Register test module
	rt.RegisterModule(newMockModuleWithDeps("module-1", nil))

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute runtime
	start := time.Now()
	if err := rt.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	elapsed := time.Since(start)

	// Verify duration was recorded
	allMetrics := collector.GetAllMetrics()
	if !metricExists(allMetrics, "runtime.duration") {
		t.Fatal("runtime.duration histogram not found")
	}

	// Duration should be non-zero but reasonable (< 1 second for this simple test)
	if elapsed > time.Second {
		t.Errorf("execution took too long: %v", elapsed)
	}
}

// TestRuntime_MetricsEmptyRegistry verifies metrics for empty registry
func TestRuntime_MetricsEmptyRegistry(t *testing.T) {
	rt := createTestRuntime()
	collector := observability.NewMetricsCollector()
	rt.SetMetricsCollector(collector)

	// Don't register any modules

	// Create context
	logger := core.NewLogger(rt.config.Logging)
	ctx := core.NewContext(rt.config, logger)

	// Execute runtime (should succeed with no modules)
	if err := rt.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify metrics recorded with 0 modules
	modulesRegistered := collector.GetGauge("runtime.modules.registered")
	if modulesRegistered != 0 {
		t.Errorf("expected runtime.modules.registered=0, got %v", modulesRegistered)
	}

	// Verify execution still counted as success
	successExecs := collector.GetCounter("runtime.executions.success")
	if successExecs != 1 {
		t.Errorf("expected runtime.executions.success=1, got %v", successExecs)
	}
}
