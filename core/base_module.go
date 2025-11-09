package core

import "fmt"

// BaseModule provides default implementations for the Module interface.
// Module developers can embed BaseModule to reduce boilerplate code and
// override only the methods they need to customize.
//
// BaseModule provides sensible defaults:
//   - Init() and Shutdown() are no-ops (return nil)
//   - Process() panics with a helpful message (must be overridden)
//   - Name(), DependsOn(), and Priority() return configured values
//
// Example usage:
//
//	type MyModule struct {
//	    *BaseModule
//	    // your fields
//	}
//
//	func NewMyModule() *MyModule {
//	    return &MyModule{
//	        BaseModule: NewBaseModule("mymodule").
//	            WithDependencies("parser").
//	            WithPriority(PriorityHigh),
//	    }
//	}
//
//	// Only override Process - Init/Shutdown use defaults
//	func (m *MyModule) Process(ctx *Context) error {
//	    // Your implementation here
//	    ctx.Logger.Info("Processing", "module", m.Name())
//	    return nil
//	}
//
// Benefits:
//   - Reduces boilerplate for simple modules
//   - Enforces implementation of Process() (panics if not overridden)
//   - Provides fluent API for configuration
//   - Thread-safe and immutable after construction
type BaseModule struct {
	name         string
	dependencies []string
	priority     int
}

// NewBaseModule creates a new BaseModule with the given name.
// The module is initialized with:
//   - No dependencies (empty slice)
//   - PriorityNormal priority level
//
// Use the fluent API methods (WithDependencies, WithPriority) to customize:
//
//	base := NewBaseModule("mymodule").
//	    WithDependencies("parser", "generator").
//	    WithPriority(PriorityHigh)
func NewBaseModule(name string) *BaseModule {
	return &BaseModule{
		name:         name,
		dependencies: []string{},
		priority:     PriorityNormal,
	}
}

// WithDependencies sets the module dependencies and returns the BaseModule
// for method chaining. This replaces any previously set dependencies.
//
// Example:
//
//	base := NewBaseModule("mymodule").WithDependencies("parser", "generator")
//
// If called multiple times, the last call wins:
//
//	base := NewBaseModule("mymodule").
//	    WithDependencies("parser").        // Ignored
//	    WithDependencies("generator")      // Used
func (m *BaseModule) WithDependencies(deps ...string) *BaseModule {
	if deps == nil {
		m.dependencies = []string{}
	} else {
		m.dependencies = make([]string, len(deps))
		copy(m.dependencies, deps)
	}
	return m
}

// WithPriority sets the module priority and returns the BaseModule
// for method chaining. This replaces any previously set priority.
//
// Example:
//
//	base := NewBaseModule("mymodule").WithPriority(PriorityHigh)
//
// Priority constants:
//   - PriorityCritical (0): Infrastructure modules
//   - PriorityHigh (1): Core business logic
//   - PriorityNormal (2): Extension features (default)
//   - PriorityLow (3): Optional features
func (m *BaseModule) WithPriority(priority int) *BaseModule {
	m.priority = priority
	return m
}

// Name returns the module name configured during construction.
// This implements the Module interface.
func (m *BaseModule) Name() string {
	return m.name
}

// DependsOn returns the module dependencies configured via WithDependencies.
// Returns a copy of the internal slice to prevent external modification.
// This implements the Module interface.
func (m *BaseModule) DependsOn() []string {
	// Return a copy to prevent external modification
	deps := make([]string, len(m.dependencies))
	copy(deps, m.dependencies)
	return deps
}

// Priority returns the module priority configured via WithPriority.
// Default is PriorityNormal if not explicitly set.
// This implements the Module interface.
func (m *BaseModule) Priority() int {
	return m.priority
}

// Init is a no-op implementation that always returns nil.
// Modules can override this method if they need initialization logic.
// This implements the Module interface.
func (m *BaseModule) Init(ctx *Context) error {
	return nil
}

// Process panics with a helpful message because BaseModule should never
// be used directly - modules must override this method with their own
// implementation.
//
// This is intentional: Process() is the only required method that modules
// must implement. By panicking, we provide immediate feedback during
// development if a module forgets to override Process().
//
// This implements the Module interface.
func (m *BaseModule) Process(ctx *Context) error {
	panic(fmt.Sprintf("BaseModule.Process() called for module %q - Process() must be implemented by embedding module", m.name))
}

// Shutdown is a no-op implementation that always returns nil.
// Modules can override this method if they need cleanup logic.
// This implements the Module interface.
func (m *BaseModule) Shutdown(ctx *Context) error {
	return nil
}
