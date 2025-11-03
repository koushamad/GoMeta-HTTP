package commandreg

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/kousha/gometa/core"
)

// CommandRegModule generates CLI command registration code
type CommandRegModule struct {
	config    *Config
	generator Generator
	assembler *Assembler
	mapper    *ActionMapper
	collector *ResultCollector
}

// New creates a new command registration module with default config
func New() *CommandRegModule {
	return &CommandRegModule{
		config:    DefaultConfig(),
		assembler: NewAssembler(),
		mapper:    NewActionMapper(),
		collector: NewResultCollector(),
	}
}

// NewWithConfig creates a module with custom configuration
func NewWithConfig(config *Config) *CommandRegModule {
	return &CommandRegModule{
		config:    config,
		assembler: NewAssembler(),
		mapper:    NewActionMapper(),
		collector: NewResultCollector(),
	}
}

// Name returns the module name
func (m *CommandRegModule) Name() string {
	return "commandreg"
}

// DependsOn returns module dependencies
func (m *CommandRegModule) DependsOn() []string {
	return []string{"cli"} // Depends on CLI Module Core (PO-059)
}

// Priority returns execution priority
func (m *CommandRegModule) Priority() int {
	return core.PriorityNormal // P2
}

// Init initializes the module
func (m *CommandRegModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("Initializing command registration module",
		"framework", m.config.Framework,
		"output_dir", m.config.OutputDir)

	// Validate configuration
	if err := m.config.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Create framework-specific generator
	var err error
	m.generator, err = NewGenerator(m.config.Framework)
	if err != nil {
		return fmt.Errorf("failed to create generator: %w", err)
	}

	// Store config in context
	ctx.Set("commandreg.config", m.config)

	// Publish init event
	ctx.EventBus.Publish("commandreg.init", m.Name(), map[string]interface{}{
		"framework":  m.config.Framework,
		"output_dir": m.config.OutputDir,
	})

	ctx.Logger.Info("Command registration module initialized")
	return nil
}

// Process generates command registration code
func (m *CommandRegModule) Process(ctx *core.Context) error {
	startTime := time.Now()

	ctx.Logger.Info("Starting command registration code generation")

	// Get CLI commands from context
	commandsRaw, ok := ctx.Get("cli.commands")
	if !ok {
		return fmt.Errorf("cli.commands not found in context")
	}

	commands, ok := commandsRaw.(map[string]*Command)
	if !ok {
		return fmt.Errorf("cli.commands has invalid type: %T", commandsRaw)
	}

	if len(commands) == 0 {
		ctx.Logger.Warn("No CLI commands found to generate")
		return nil
	}

	ctx.Logger.Info("Found CLI commands", "count", len(commands))

	// Note: CLI config integration can be added when CLI module is available
	// For now, the module uses its own configuration

	// Generate code for each command
	for name, cmd := range commands {
		result := m.generateCommand(ctx, cmd)
		m.collector.Add(result)

		if result.Success {
			ctx.Logger.Info("Generated command code",
				"command", name,
				"file", result.FilePath,
				"size", result.Size)

			// Publish event
			ctx.EventBus.Publish("commandreg.command_generated", m.Name(), map[string]interface{}{
				"command":  name,
				"file":     result.FilePath,
				"size":     result.Size,
				"duration": result.Duration,
			})
		} else {
			ctx.Logger.Error("Failed to generate command",
				"command", name,
				"error", result.Error)
		}
	}

	duration := time.Since(startTime)

	// Create summary
	summary := &Summary{
		TotalCommands:  len(commands),
		GeneratedFiles: m.collector.SuccessCount(),
		FailedFiles:    m.collector.ErrorCount(),
		TotalSize:      m.collector.TotalSize(),
		ProcessingTime: duration,
		Framework:      string(m.config.Framework),
	}

	// Store results in context
	ctx.Set("commandreg.results", m.collector.GetAll())
	ctx.Set("commandreg.files", m.collector.GetSuccessful())
	ctx.Set("commandreg.failed", m.collector.GetFailed())
	ctx.Set("commandreg.summary", summary)
	ctx.Set("commandreg.duration", duration)

	// Log summary
	ctx.Logger.Info("Command registration complete",
		"total_commands", summary.TotalCommands,
		"generated_files", summary.GeneratedFiles,
		"failed_files", summary.FailedFiles,
		"total_size", summary.TotalSize,
		"duration", duration)

	// Publish complete event
	ctx.EventBus.Publish("commandreg.complete", m.Name(), map[string]interface{}{
		"summary": summary,
	})

	return nil
}

// generateCommand generates code for a single command
func (m *CommandRegModule) generateCommand(
	ctx *core.Context,
	cmd *Command,
) *GenerationResult {
	startTime := time.Now()

	// Generate command code
	commandCode, err := m.generator.GenerateCommand(cmd)
	if err != nil {
		return NewError(cmd.Name, fmt.Errorf("failed to generate command: %w", err), time.Since(startTime))
	}

	// Generate flags
	flagsCode, err := m.generator.GenerateFlags(cmd.Name, cmd.Flags)
	if err != nil {
		return NewError(cmd.Name, fmt.Errorf("failed to generate flags: %w", err), time.Since(startTime))
	}

	// Generate subcommands if any
	var subcommandsCode string
	if len(cmd.Subcommands) > 0 {
		subcmds := make([]*Command, 0, len(cmd.Subcommands))
		subcmds = append(subcmds, cmd.Subcommands...)
		subcommandsCode, err = m.generator.GenerateSubcommands(cmd.Name, subcmds)
		if err != nil {
			return NewError(cmd.Name, fmt.Errorf("failed to generate subcommands: %w", err), time.Since(startTime))
		}
	}

	// Generate action handler
	actionCode := m.mapper.GenerateAction(cmd.Action, cmd.Name)

	// Get framework imports
	imports := m.generator.GetImports()

	// Assemble complete file
	code := m.assembler.Assemble(&AssemblyInput{
		CommandCode:     commandCode,
		FlagsCode:       flagsCode,
		SubcommandsCode: subcommandsCode,
		ActionCode:      actionCode,
		Imports:         imports,
		PackageName:     m.config.PackageName,
		Framework:       m.config.Framework,
	})

	// Validate syntax if enabled
	if m.config.EnableValidation {
		if err := m.assembler.ValidateSyntax(code); err != nil {
			ctx.Logger.Warn("Generated code has syntax errors",
				"command", cmd.Name,
				"error", err)
			// Continue with unvalidated code
		}
	}

	// Format code if enabled
	if m.config.EnableFormatting {
		formatted, formatErr := m.assembler.Format(code)
		if formatErr != nil {
			ctx.Logger.Warn("Code formatting failed",
				"command", cmd.Name,
				"error", formatErr)
			// Continue with unformatted code
		} else {
			code = formatted
		}
	}

	// Generate file path
	filePath := m.generateFilePath(cmd)

	return NewResult(cmd.Name, filePath, code, time.Since(startTime))
}

// generateFilePath creates output file path for command
func (m *CommandRegModule) generateFilePath(cmd *Command) string {
	filename := toSnakeCase(cmd.Name) + "_command.go"
	return filepath.Join(m.config.OutputDir, filename)
}

// Shutdown performs cleanup
func (m *CommandRegModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Shutting down command registration module")
	m.collector.Clear()
	return nil
}

// GetConfig returns the module configuration
func (m *CommandRegModule) GetConfig() *Config {
	return m.config
}

// GetCollector returns the result collector
func (m *CommandRegModule) GetCollector() *ResultCollector {
	return m.collector
}

// GetGenerator returns the framework generator
func (m *CommandRegModule) GetGenerator() Generator {
	return m.generator
}
