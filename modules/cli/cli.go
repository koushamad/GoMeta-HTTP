package cli

import (
	"fmt"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/modules/parser"
)

// CLIModule generates CLI metadata from parsed structs
type CLIModule struct {
	config *CLIConfig
}

// New creates a new CLI module with default configuration
func New() *CLIModule {
	return &CLIModule{
		config: DefaultCLIConfig(),
	}
}

// NewWithConfig creates a CLI module with custom configuration
func NewWithConfig(config *CLIConfig) *CLIModule {
	return &CLIModule{
		config: config,
	}
}

// Name returns the module name
func (c *CLIModule) Name() string {
	return "cli"
}

// DependsOn returns module dependencies
func (c *CLIModule) DependsOn() []string {
	return []string{"parser"} // Needs parsed struct data
}

// Priority returns module execution priority
func (c *CLIModule) Priority() int {
	return core.PriorityNormal // P2
}

// Init initializes the CLI module
func (c *CLIModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("Initializing CLI module",
		"module", "cli",
		"framework", c.config.Framework,
		"output_format", c.config.OutputFormat)

	// Validate configuration
	if err := c.config.Validate(); err != nil {
		ctx.Logger.Error("Invalid CLI configuration", "error", err)
		return fmt.Errorf("invalid CLI configuration: %w", err)
	}

	// Store config in context
	ctx.Set("cli.config", c.config)

	// Create CLI registry
	registry := NewCLIRegistry()
	ctx.Set("cli.registry", registry)

	// Publish init event
	ctx.EventBus.Publish("cli.init", c.Name(), map[string]interface{}{
		"config": c.config,
	})

	ctx.Logger.Info("CLI module initialized successfully")
	return nil
}

// Process generates CLI metadata from parsed structs
func (c *CLIModule) Process(ctx *core.Context) error {
	startTime := time.Now()

	ctx.Logger.Info("Starting CLI metadata generation", "module", "cli")

	// Get enriched structs from parser
	enrichedStructsRaw, ok := ctx.Get("parser.enriched_structs")
	if !ok {
		err := fmt.Errorf("parser.enriched_structs not found in context")
		ctx.Logger.Error("Failed to get parsed structs", "error", err)
		return err
	}

	enrichedStructs, ok := enrichedStructsRaw.([]*parser.EnrichedStruct)
	if !ok {
		err := fmt.Errorf("parser.enriched_structs has invalid type: %T", enrichedStructsRaw)
		ctx.Logger.Error("Invalid enriched structs type", "error", err)
		return err
	}

	if len(enrichedStructs) == 0 {
		ctx.Logger.Warn("No structs found to generate CLI metadata")
		summary := &CLISummary{
			CommandCount:   0,
			FlagCount:      0,
			ProcessingTime: 0,
		}
		ctx.Set("cli.commands", make(map[string]*Command))
		ctx.Set("cli.summary", summary)
		ctx.Set("cli.command_count", 0)
		ctx.Set("cli.flag_count", 0)
		return nil
	}

	ctx.Logger.Info("Found enriched structs for CLI metadata", "count", len(enrichedStructs))

	// Get CLI registry
	registryRaw, ok := ctx.Get("cli.registry")
	if !ok {
		return fmt.Errorf("CLI registry not found in context")
	}
	registry := registryRaw.(*CLIRegistry)

	// Parse CLI annotations and generate metadata
	totalCommands := 0
	totalFlags := 0

	for _, enrichedStruct := range enrichedStructs {
		if enrichedStruct == nil || enrichedStruct.StructDefinition == nil {
			ctx.Logger.Warn("Skipping nil struct")
			continue
		}

		structName := enrichedStruct.StructDefinition.Name

		// Extract CLI annotations
		cliAnnotations := ExtractCLIAnnotations(enrichedStruct)
		if cliAnnotations == nil {
			ctx.Logger.Debug("No CLI annotations found", "struct", structName)
			continue
		}

		ctx.Logger.Info("Generating CLI metadata", "struct", structName)

		// Generate command metadata
		command, err := GenerateCommand(enrichedStruct, cliAnnotations, c.config)
		if err != nil {
			ctx.Logger.Error("Failed to generate command",
				"struct", structName,
				"error", err)
			continue
		}

		// Register command
		if err := registry.Register(command); err != nil {
			ctx.Logger.Error("Failed to register command",
				"command", command.Name,
				"error", err)
			continue
		}

		totalCommands++
		totalFlags += len(command.Flags)

		ctx.Logger.Info("Successfully generated CLI command",
			"struct", structName,
			"command", command.Name,
			"flags", len(command.Flags),
			"subcommands", len(command.Subcommands))

		// Publish command processed event
		ctx.EventBus.Publish("cli.command_processed", c.Name(), map[string]interface{}{
			"command":     command.Name,
			"flag_count":  len(command.Flags),
			"subcommands": len(command.Subcommands),
		})
	}

	processingTime := time.Since(startTime)

	// Get all commands from registry
	commands := registry.GetAll()

	// Create summary
	summary := &CLISummary{
		CommandCount:   totalCommands,
		FlagCount:      totalFlags,
		ProcessingTime: processingTime,
	}

	// Store results in context
	ctx.Set("cli.commands", commands)
	ctx.Set("cli.summary", summary)
	ctx.Set("cli.command_count", totalCommands)
	ctx.Set("cli.flag_count", totalFlags)

	// Log summary
	ctx.Logger.Info("CLI metadata generation completed",
		"total_commands", totalCommands,
		"total_flags", totalFlags,
		"processing_time", processingTime)

	// Publish completion event
	ctx.EventBus.Publish("cli.complete", c.Name(), map[string]interface{}{
		"total_commands":  totalCommands,
		"total_flags":     totalFlags,
		"processing_time": processingTime,
	})

	return nil
}

// Shutdown performs cleanup
func (c *CLIModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Shutting down CLI module", "module", "cli")
	return nil
}

// GetConfig returns the CLI configuration
func (c *CLIModule) GetConfig() *CLIConfig {
	return c.config
}
