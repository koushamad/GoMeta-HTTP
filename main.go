package main

import (
	"fmt"
	"os"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/modules/parser"
)

func main() {
	// Create configuration
	config := core.DefaultConfig()

	// Create runtime
	runtime := core.NewRuntime(config)

	// Register modules
	if err := runtime.Register(parser.NewParser()); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to register parser module: %v\n", err)
		os.Exit(1)
	}

	// Initialize
	if err := runtime.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize: %v\n", err)
		os.Exit(1)
	}

	// Run
	if err := runtime.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to run: %v\n", err)
		os.Exit(1)
	}

	// Shutdown
	if err := runtime.Shutdown(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to shutdown: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("GoMeta completed successfully!")
}
