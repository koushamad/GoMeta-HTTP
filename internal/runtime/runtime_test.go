package runtime

import (
	"strings"
	"testing"

	"github.com/kousha/gometa/core"
	internalconfig "github.com/kousha/gometa/internal/config"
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
	var selfRefErr *core.SelfReferenceError
	if !strings.Contains(err.Error(), "cannot depend on itself") {
		t.Errorf("Expected self-reference error, got: %v", err)
	}

	// Verify error contains module name
	if !strings.Contains(err.Error(), "test-module") {
		t.Errorf("Expected error to contain module name 'test-module', got: %v", err)
	}

	// Type assertion to verify error type
	if errors, ok := err.(*core.SelfReferenceError); ok {
		if errors.Module != "test-module" {
			t.Errorf("Expected module 'test-module', got '%s'", selfRefErr.Module)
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
	var missingDepErr *core.MissingDependencyError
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
	if errors, ok := err.(*core.MissingDependencyError); ok {
		if errors.Module != "test-module" {
			t.Errorf("Expected module 'test-module', got '%s'", missingDepErr.Module)
		}
		if errors.Dependency != "missing-module" {
			t.Errorf("Expected dependency 'missing-module', got '%s'", missingDepErr.Dependency)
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
			name:        "duplicate_registration",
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
