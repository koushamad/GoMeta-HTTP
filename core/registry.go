package core

import (
	"fmt"
	"sync"
)

// Registry manages module registration and lifecycle with dependency resolution.
type Registry struct {
	mu      sync.RWMutex
	modules map[string]Module
	order   []string
	graph   *DependencyGraph // DAG for dependency resolution
}

// NewRegistry creates a new module registry with dependency support.
func NewRegistry() *Registry {
	return &Registry{
		modules: make(map[string]Module),
		order:   make([]string, 0),
		graph:   NewDependencyGraph(),
	}
}

// Register adds a module to the registry with dependency validation.
// Returns error if:
// - Module name is already registered
// - Module depends on itself (self-reference)
// - Module depends on a module that is not registered
func (r *Registry) Register(module Module) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := module.Name()

	// Check for duplicate registration
	if _, exists := r.modules[name]; exists {
		return fmt.Errorf("module already registered: %s", name)
	}

	// Get and validate dependencies
	deps := module.DependsOn()

	// Check for self-reference
	for _, dep := range deps {
		if dep == name {
			return &SelfReferenceError{Module: name}
		}
	}

	// Check that all dependencies exist
	for _, dep := range deps {
		if _, exists := r.modules[dep]; !exists {
			return &MissingDependencyError{
				Module:     name,
				Dependency: dep,
			}
		}
	}

	// All validation passed - add module
	r.modules[name] = module
	r.order = append(r.order, name)

	// Add to dependency graph
	r.graph.AddNode(name, module, deps)

	return nil
}

// Get retrieves a module by name
func (r *Registry) Get(name string) (Module, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	module, ok := r.modules[name]
	return module, ok
}

// All returns all registered modules in registration order.
// For dependency-aware execution, use GetExecutionOrder() instead.
func (r *Registry) All() []Module {
	r.mu.RLock()
	defer r.mu.RUnlock()

	modules := make([]Module, 0, len(r.order))
	for _, name := range r.order {
		modules = append(modules, r.modules[name])
	}
	return modules
}

// GetExecutionOrder returns modules in topologically sorted order based on dependencies.
// This ensures that all dependencies are executed before their dependents.
// Returns error if circular dependency is detected.
func (r *Registry) GetExecutionOrder() ([]Module, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Get topologically sorted names
	order, err := r.graph.TopologicalSort()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve module dependencies: %w", err)
	}

	// Convert names to module instances
	modules := make([]Module, len(order))
	for i, name := range order {
		modules[i] = r.modules[name]
	}

	return modules, nil
}

// GetParallelGroups returns modules grouped by dependency level.
// Modules in the same group can potentially be executed in parallel.
// Level 0: modules with no dependencies
// Level N: modules depending only on modules from levels 0 to N-1
func (r *Registry) GetParallelGroups() ([][]Module, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Get levels from graph
	levels := r.graph.ComputeLevels()

	// Convert to module slices
	groups := make([][]Module, len(levels))
	for i, levelNames := range levels {
		group := make([]Module, len(levelNames))
		for j, name := range levelNames {
			group[j] = r.modules[name]
		}
		groups[i] = group
	}

	return groups, nil
}

// Validate checks the registry for dependency errors without modifying state.
// Returns error if circular dependencies exist.
func (r *Registry) Validate() error {
	_, err := r.GetExecutionOrder()
	return err
}
