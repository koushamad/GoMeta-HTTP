package core

// Module defines the interface that all modules must implement
type Module interface {
	// Name returns the module name
	Name() string

	// DependsOn returns the names of modules this module depends on.
	// Dependencies must be registered before this module.
	// Return an empty slice if this module has no dependencies.
	DependsOn() []string

	// Priority returns the priority level for module execution ordering.
	// When multiple modules are independent (no dependency relationships),
	// modules with higher priority (lower numeric value) execute first.
	// Dependencies always take precedence over priority.
	//
	// Priority levels:
	// - PriorityCritical (0): Infrastructure modules (logging, config)
	// - PriorityHigh (1): Core modules (parser, generator)
	// - PriorityNormal (2): Extension modules (policy, admin, cli)
	// - PriorityLow (3): Optional modules (metrics, profiling)
	Priority() int

	// Init initializes the module
	Init(ctx *Context) error

	// Process executes the module's main functionality
	Process(ctx *Context) error

	// Shutdown performs cleanup
	Shutdown(ctx *Context) error
}

// Priority level constants for module execution ordering.
// Lower numbers = higher priority = execute first (when no dependency constraints).
const (
	// PriorityCritical is used for infrastructure modules that others depend on:
	// logging setup, configuration loading, core context initialization
	PriorityCritical = 0

	// PriorityHigh is used for core business logic modules:
	// parser, generator, template engine
	PriorityHigh = 1

	// PriorityNormal is used for extension features:
	// policy generator, admin UI generator, CLI generator
	PriorityNormal = 2

	// PriorityLow is used for optional features:
	// metrics collection, performance profiling, debugging tools
	PriorityLow = 3
)

// NoDependencies returns an empty dependency list for modules with no dependencies.
// This is a convenience helper for clarity in module implementations.
func NoDependencies() []string {
	return []string{}
}

// DefaultPriority returns the default priority for modules that don't specify one.
// Default is PriorityHigh, suitable for most core modules.
func DefaultPriority() int {
	return PriorityHigh
}
