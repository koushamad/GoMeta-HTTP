package core

import (
	"fmt"
	"sync"

	"github.com/kousha/gometa/internal/dag"
)

// Registry manages module registration and dependency resolution.
// This is a compatibility layer that uses internal/dag for dependency management.
// The full Registry implementation will be moved to internal/registry in a future task.
type Registry struct {
	mu      sync.RWMutex
	modules map[string]Module
	graph   *dag.Graph
}

// NewRegistry creates a new module registry.
func NewRegistry() *Registry {
	return &Registry{
		modules: make(map[string]Module),
		graph:   dag.NewGraph(),
	}
}

// Register adds a module to the registry with dependency validation.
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
			return &dag.SelfReferenceError{Node: name}
		}
	}

	// Check for missing dependencies
	for _, dep := range deps {
		if _, exists := r.modules[dep]; !exists {
			return &dag.MissingDependencyError{
				Node:       name,
				Dependency: dep,
			}
		}
	}

	// Add to modules map
	r.modules[name] = module

	// Add dependencies to graph
	r.graph.AddNode(name, module, deps)

	return nil
}

// Get retrieves a module by name.
func (r *Registry) Get(name string) (Module, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	module, ok := r.modules[name]
	return module, ok
}

// All returns all registered modules.
func (r *Registry) All() []Module {
	r.mu.RLock()
	defer r.mu.RUnlock()

	modules := make([]Module, 0, len(r.modules))
	for _, module := range r.modules {
		modules = append(modules, module)
	}
	return modules
}

// GetExecutionOrder returns modules in topologically sorted order based on dependencies.
func (r *Registry) GetExecutionOrder() ([]Module, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Get topologically sorted names from DAG
	order, err := r.graph.TopologicalSort()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve module dependencies: %w", err)
	}

	// Convert names to module instances
	modules := make([]Module, 0, len(order))
	for _, name := range order {
		if module, ok := r.modules[name]; ok {
			modules = append(modules, module)
		}
	}

	return modules, nil
}

// GetParallelGroups returns modules grouped by dependency level for parallel execution.
func (r *Registry) GetParallelGroups() ([][]Module, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Get dependency levels from DAG
	levels := r.graph.ComputeLevels()

	// Convert to module slices
	groups := make([][]Module, len(levels))
	for i, levelNames := range levels {
		group := make([]Module, 0, len(levelNames))
		for _, name := range levelNames {
			if module, ok := r.modules[name]; ok {
				group = append(group, module)
			}
		}
		groups[i] = group
	}

	return groups, nil
}
