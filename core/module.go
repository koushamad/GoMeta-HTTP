package core

// Module defines the interface that all modules must implement
type Module interface {
	// Name returns the module name
	Name() string

	// DependsOn returns the names of modules this module depends on.
	// Dependencies must be registered before this module.
	// Return an empty slice if this module has no dependencies.
	DependsOn() []string

	// Init initializes the module
	Init(ctx *Context) error

	// Process executes the module's main functionality
	Process(ctx *Context) error

	// Shutdown performs cleanup
	Shutdown(ctx *Context) error
}

// NoDependencies returns an empty dependency list for modules with no dependencies.
// This is a convenience helper for clarity in module implementations.
func NoDependencies() []string {
	return []string{}
}
