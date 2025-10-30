package parser

import (
	"github.com/kousha/gometa/core"
)

// Parser module reads model files and extracts metadata
type Parser struct{}

// NewParser creates a new parser module
func NewParser() *Parser {
	return &Parser{}
}

// Name returns the module name
func (p *Parser) Name() string {
	return "parser"
}

// DependsOn returns the names of modules this module depends on
func (p *Parser) DependsOn() []string {
	return core.NoDependencies()
}

// Priority returns the execution priority for this module.
// Parser is a core module with high priority.
func (p *Parser) Priority() int {
	return core.PriorityHigh
}

// Init initializes the parser module
func (p *Parser) Init(ctx *core.Context) error {
	ctx.Logger.Info("Parser module initialized", "module", "parser")
	return nil
}

// Process parses model files and extracts metadata
func (p *Parser) Process(ctx *core.Context) error {
	// Publish before.parse event
	ctx.EventBus.Publish(core.EventBeforeParse, p.Name(), map[string]interface{}{
		"model_dir": ctx.Config.Paths.Models,
	})

	ctx.Logger.Info("Parsing models", "module", "parser", "directory", ctx.Config.Paths.Models)

	// Create AST parser
	astParser := NewASTParser()

	// Extract structs from models directory
	structs, err := astParser.ExtractStructsFromPackage(ctx.Config.Paths.Models)
	if err != nil {
		ctx.Logger.Error("Failed to parse models", "error", err)
		return err
	}

	ctx.Logger.Info("Successfully parsed models", "count", len(structs))

	// Store structs in context
	ctx.Set("parser.structs", structs)
	ctx.Set("parser.struct_count", len(structs))

	// For backward compatibility, also store as "models"
	models := make([]interface{}, len(structs))
	for i, s := range structs {
		models[i] = s
	}
	ctx.Set("models", models)

	// Publish after.parse event on success
	ctx.EventBus.Publish(core.EventAfterParse, p.Name(), map[string]interface{}{
		"models": models,
		"count":  len(models),
	})

	return nil
}

// Shutdown performs cleanup
func (p *Parser) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Parser module shutdown", "module", "parser")
	return nil
}
