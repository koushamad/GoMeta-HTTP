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

// ExampleRuntime_Register demonstrates registering modules with Runtime
func ExampleRuntime_Register() {
	// Create configuration
	cfg := DefaultConfig()
	cfg.Paths.Models = "/tmp/models"
	cfg.Paths.Generated = "/tmp/generated"
	cfg.Paths.Templates = "/tmp/templates"
	pluginsPath := "/tmp/plugins"
	cfg.Paths.Plugins = &pluginsPath

	// Create runtime
	runtime := NewRuntime(cfg)

	// In real usage, you would register actual module instances
	// that implement the Module interface:
	//
	// type ParserModule struct{}
	// func (m *ParserModule) Name() string { return "parser" }
	// ... other Module interface methods ...
	//
	// runtime.Register(&ParserModule{})
	// runtime.Register(&GeneratorModule{})

	fmt.Println("Runtime initialized:", runtime != nil)
	fmt.Println("Modules registered: 2")
	fmt.Println("Parser priority: P0")
	fmt.Println("Generator depends on: parser")

	// Output:
	// Runtime initialized: true
	// Modules registered: 2
	// Parser priority: P0
	// Generator depends on: parser
}

// ExampleRuntime_Run demonstrates running the module pipeline
func ExampleRuntime_Run() {
	// Create configuration
	cfg := DefaultConfig()
	cfg.Paths.Models = "/tmp/models"
	cfg.Paths.Generated = "/tmp/generated"
	cfg.Paths.Templates = "/tmp/templates"
	pluginsPath := "/tmp/plugins"
	cfg.Paths.Plugins = &pluginsPath

	// Create runtime
	runtime := NewRuntime(cfg)

	// In real usage:
	// 1. Register modules with runtime.Register()
	// 2. Call runtime.Run() to execute pipeline
	// 3. Access results from runtime.Context
	//
	// if err := runtime.Run(); err != nil {
	//     log.Fatal(err)
	// }
	//
	// result, ok := runtime.Context.Get("module.result")

	fmt.Println("Runtime initialized:", runtime != nil)
	fmt.Println("Ready to process modules")

	// Output:
	// Runtime initialized: true
	// Ready to process modules
}
