package core

// Module defines the interface that all modules must implement
type Module interface {
	// Name returns the module name
	Name() string

	// Init initializes the module
	Init(ctx *Context) error

	// Process executes the module's main functionality
	Process(ctx *Context) error

	// Shutdown performs cleanup
	Shutdown(ctx *Context) error
}
