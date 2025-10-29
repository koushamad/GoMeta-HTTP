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

// Init initializes the parser module
func (p *Parser) Init(ctx *core.Context) error {
	ctx.Logger.Println("Parser module initialized")
	return nil
}

// Process parses model files and extracts metadata
func (p *Parser) Process(ctx *core.Context) error {
	ctx.Logger.Println("Parsing models...")
	// TODO: Implement model parsing logic
	// For now, just set empty models
	ctx.Set("models", []interface{}{})
	return nil
}

// Shutdown performs cleanup
func (p *Parser) Shutdown(ctx *core.Context) error {
	ctx.Logger.Println("Parser module shutdown")
	return nil
}
