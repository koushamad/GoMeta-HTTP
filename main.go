package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/modules/parser"
)

func main() {
	// Load configuration with validation
	config, err := core.LoadConfigWithDefaults()
	if err != nil {
		// Print validation errors to stderr before logger is available
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	// Create logger
	logger := core.NewLogger(config.Logging)

	// Create runtime
	runtime := core.NewRuntime(config)

	// Register modules
	if err := runtime.Register(parser.NewParser()); err != nil {
		logger.Error("Failed to register parser module",
			slog.Any("error", err),
			slog.String("module", "parser"),
		)
		os.Exit(1)
	}

	// Initialize
	if err := runtime.Init(); err != nil {
		logger.Error("Failed to initialize runtime",
			slog.Any("error", err),
		)
		os.Exit(1)
	}

	// Run
	if err := runtime.Run(); err != nil {
		logger.Error("Failed to run modules",
			slog.Any("error", err),
		)
		os.Exit(1)
	}

	// Shutdown
	if err := runtime.Shutdown(); err != nil {
		logger.Error("Failed to shutdown runtime",
			slog.Any("error", err),
		)
		os.Exit(1)
	}

	logger.Info("GoMeta completed successfully")
}
