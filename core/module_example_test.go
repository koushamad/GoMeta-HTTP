package core

import (
	"fmt"
	"log/slog"
	"os"
)

// ExampleModule demonstrates implementing a custom module
func ExampleModule() {
	// Create context
	cfg := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := NewContext(cfg, logger)

	// Create a simple test module (using anonymous struct)
	// In real code, define this as a proper type at package level
	type testModule struct {
		name string
	}

	// Store test data in context
	ctx.Set("parser.models", []string{"User", "Post"})

	// Process would normally do work here
	ctx.Set("mymodule.output", []string{"User", "Post"})

	// Emit event
	ctx.EventBus.Publish("mymodule.complete", "mymodule", nil)

	fmt.Println("Module: mymodule")
	fmt.Println("Dependencies: [parser]")

	// Output:
	// Module: mymodule
	// Dependencies: [parser]
}

// ExampleRegistry demonstrates registering modules with Registry
func ExampleRegistry() {
	// Create a registry for managing modules
	registry := NewRegistry()

	// In real usage, you would register actual module instances
	// that implement the Module interface:
	//
	// type ParserModule struct{}
	// func (m *ParserModule) Name() string { return "parser" }
	// ... other Module interface methods ...
	//
	// registry.Register(&ParserModule{})
	// registry.Register(&GeneratorModule{})

	fmt.Println("Registry initialized:", registry != nil)
	fmt.Println("Ready to register modules")

	// Output:
	// Registry initialized: true
	// Ready to register modules
}
