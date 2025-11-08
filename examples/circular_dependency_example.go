package examples

import (
	"fmt"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

// This file demonstrates circular dependency detection in the GoMeta module system.
// Run this with: go run examples/circular_dependency_example.go

// Example 1: Valid dependency chain (no cycle)
func ExampleValidDependencies() {
	fmt.Println("Example 1: Valid dependency chain")
	fmt.Println("===================================")

	registry := core.NewRegistry()

	// Register modules in dependency order
	registry.Register(newExampleModule("parser", nil))
	registry.Register(newExampleModule("validator", []string{"parser"}))
	registry.Register(newExampleModule("generator", []string{"validator"}))

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Execution order: ")
	for i, m := range modules {
		if i > 0 {
			fmt.Print(" → ")
		}
		fmt.Print(m.Name())
	}
	fmt.Println()
}

// Example 2: Self-reference error
func ExampleSelfReference() {
	fmt.Println("Example 2: Self-reference detection")
	fmt.Println("====================================")

	registry := core.NewRegistry()

	// Attempt to register module that depends on itself
	err := registry.Register(newExampleModule("parser", []string{"parser"}))
	if err != nil {
		fmt.Printf("Error detected:\n%v\n\n", err)
	}
}

// Example 3: Missing dependency error
func ExampleMissingDependency() {
	fmt.Println("Example 3: Missing dependency detection")
	fmt.Println("========================================")

	registry := core.NewRegistry()

	// Attempt to register module with missing dependency
	err := registry.Register(newExampleModule("generator", []string{"parser"}))
	if err != nil {
		fmt.Printf("Error detected:\n%v\n\n", err)
	}
}

// Example 4: Diamond pattern (valid - not a cycle)
func ExampleDiamondPattern() {
	fmt.Println("Example 4: Diamond pattern (valid)")
	fmt.Println("===================================")
	fmt.Println("Graph structure:")
	fmt.Println("      A")
	fmt.Println("     / \\")
	fmt.Println("    B   C")
	fmt.Println("     \\ /")
	fmt.Println("      D")
	fmt.Println()

	registry := core.NewRegistry()

	registry.Register(newExampleModule("A", nil))
	registry.Register(newExampleModule("B", []string{"A"}))
	registry.Register(newExampleModule("C", []string{"A"}))
	registry.Register(newExampleModule("D", []string{"B", "C"}))

	modules, err := registry.GetExecutionOrder()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Execution order: ")
	for i, m := range modules {
		if i > 0 {
			fmt.Print(" → ")
		}
		fmt.Print(m.Name())
	}
	fmt.Println()

	// Show parallel execution groups
	groups, _ := registry.GetParallelGroups()
	fmt.Println("\nParallel execution groups:")
	for i, group := range groups {
		fmt.Printf("  Level %d: ", i)
		for j, m := range group {
			if j > 0 {
				fmt.Print(", ")
			}
			fmt.Print(m.Name())
		}
		fmt.Println()
	}
	fmt.Println()
}

// Example 5: How to fix circular dependencies using Context
func ExampleFixWithContext() {
	fmt.Println("Example 5: Using Context instead of dependencies")
	fmt.Println("=================================================")
	fmt.Println("Instead of: generator depends on parser")
	fmt.Println("Use: Both share data via Context")
	fmt.Println()

	config := config.DefaultConfig()
	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)
	registry := core.NewRegistry()

	// Register modules without circular dependencies
	parser := newContextModule("parser", nil)
	generator := newContextModule("generator", nil)

	registry.Register(parser)
	registry.Register(generator)

	// Execute in order
	modules, _ := registry.GetExecutionOrder()
	for _, m := range modules {
		m.Init(ctx)
		m.Process(ctx)
	}

	// Both modules shared data via Context (no dependency needed)
	fmt.Println("Data sharing via Context successful!")
	fmt.Println()
}

// Helper: Example module implementation
type exampleModule struct {
	name string
	deps []string
}

func newExampleModule(name string, deps []string) *exampleModule {
	return &exampleModule{name: name, deps: deps}
}

func (m *exampleModule) Name() string {
	return m.name
}

func (m *exampleModule) DependsOn() []string {
	if m.deps == nil {
		return []string{}
	}
	return m.deps
}

func (m *exampleModule) Priority() int {
	return core.PriorityHigh
}

func (m *exampleModule) Init(ctx *core.Context) error {
	return nil
}

func (m *exampleModule) Process(ctx *core.Context) error {
	return nil
}

func (m *exampleModule) Shutdown(ctx *core.Context) error {
	return nil
}

// Helper: Context-based module (no dependencies, uses Context for data sharing)
type contextModule struct {
	name string
	deps []string
}

func newContextModule(name string, deps []string) *contextModule {
	return &contextModule{name: name, deps: deps}
}

func (m *contextModule) Name() string {
	return m.name
}

func (m *contextModule) DependsOn() []string {
	if m.deps == nil {
		return []string{}
	}
	return m.deps
}

func (m *contextModule) Priority() int {
	return core.PriorityHigh
}

func (m *contextModule) Init(ctx *core.Context) error {
	return nil
}

func (m *contextModule) Process(ctx *core.Context) error {
	if m.name == "parser" {
		// Parser produces data and stores in Context
		ctx.Set("models", []string{"User", "Post", "Comment"})
	} else if m.name == "generator" {
		// Generator reads data from Context (no dependency on parser)
		models, ok := ctx.Get("models")
		if ok && models != nil {
			fmt.Printf("  Generator received models: %v\n", models)
		}
	}
	return nil
}

func (m *contextModule) Shutdown(ctx *core.Context) error {
	return nil
}

// Main function to run all examples
func RunAllExamples() {
	fmt.Println("GoMeta Circular Dependency Detection Examples")
	fmt.Println("==============================================")
	fmt.Println()

	ExampleValidDependencies()
	ExampleSelfReference()
	ExampleMissingDependency()
	ExampleDiamondPattern()
	ExampleFixWithContext()
}
