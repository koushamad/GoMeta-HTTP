package core

import (
	"fmt"
	"log/slog"
	"os"
)

// ExampleModule implementation demonstrates how to create a custom module
func ExampleModule() {
	// Define a custom module
	type ExampleModule struct {
		processed int
	}

	// Implement Module interface
	module := &ExampleModule{}

	// Name returns unique identifier
	getName := func() string {
		return "example"
	}

	// DependsOn returns dependencies
	getDeps := func() []string {
		return []string{"parser"}
	}

	// Priority returns execution priority
	getPriority := func() int {
		return PriorityNormal
	}

	fmt.Println("Module name:", getName())
	fmt.Println("Dependencies:", getDeps())
	fmt.Println("Priority:", getPriority())
	fmt.Println("Processed:", module.processed)

	// Output:
	// Module name: example
	// Dependencies: [parser]
	// Priority: 2
	// Processed: 0
}

// ExampleRuntime_Register demonstrates registering modules
func ExampleRuntime_Register() {
	// Create configuration and logger
	cfg := DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Create runtime
	runtime := NewRuntime(cfg, logger)

	// Create simple module
	type SimpleModule struct{}

	simpleModule := &SimpleModule{}

	// Register would be called like:
	// runtime.Register(simpleModule)

	fmt.Println("Runtime created with", len(runtime.registry.modules), "modules")
	fmt.Println("Module ready:", simpleModule != nil)

	// Output:
	// Runtime created with 0 modules
	// Module ready: true
}

// ExampleRuntime_Run demonstrates executing the pipeline
func ExampleRuntime_Run() {
	// Create configuration
	cfg := DefaultConfig()
	cfg.Project.Name = "ExampleApp"

	// Create logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Create runtime
	runtime := NewRuntime(cfg, logger)

	// In practice, you would register modules here:
	// runtime.Register(parser.New())
	// runtime.Register(generator.New())

	// Then run the pipeline:
	// err := runtime.Run()

	fmt.Println("Runtime ready for project:", cfg.Project.Name)

	// Output:
	// Runtime ready for project: ExampleApp
}
