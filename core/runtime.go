package core

import (
	"fmt"
	"log"
	"os"
)

// Runtime controls the full lifecycle of the framework
type Runtime struct {
	registry *Registry
	context  *Context
}

// NewRuntime creates a new runtime instance
func NewRuntime(config *Config) *Runtime {
	logger := log.New(os.Stdout, "[GoMeta] ", log.LstdFlags)

	return &Runtime{
		registry: NewRegistry(),
		context:  NewContext(config, logger),
	}
}

// Register adds a module to the runtime
func (r *Runtime) Register(module Module) error {
	return r.registry.Register(module)
}

// Init initializes all registered modules
func (r *Runtime) Init() error {
	r.context.Logger.Println("Initializing modules...")

	for _, module := range r.registry.All() {
		r.context.Logger.Printf("Initializing module: %s", module.Name())
		if err := module.Init(r.context); err != nil {
			return fmt.Errorf("failed to initialize module %s: %w", module.Name(), err)
		}
	}

	return nil
}

// Run executes all modules in sequence
func (r *Runtime) Run() error {
	r.context.Logger.Println("Running modules...")

	for _, module := range r.registry.All() {
		r.context.Logger.Printf("Processing module: %s", module.Name())
		if err := module.Process(r.context); err != nil {
			return fmt.Errorf("failed to process module %s: %w", module.Name(), err)
		}
	}

	return nil
}

// Shutdown performs cleanup for all modules
func (r *Runtime) Shutdown() error {
	r.context.Logger.Println("Shutting down modules...")

	// Shutdown in reverse order
	modules := r.registry.All()
	for i := len(modules) - 1; i >= 0; i-- {
		module := modules[i]
		r.context.Logger.Printf("Shutting down module: %s", module.Name())
		if err := module.Shutdown(r.context); err != nil {
			return fmt.Errorf("failed to shutdown module %s: %w", module.Name(), err)
		}
	}

	return nil
}

// Context returns the runtime context
func (r *Runtime) Context() *Context {
	return r.context
}
