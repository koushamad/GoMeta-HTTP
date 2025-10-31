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

	// Enrich structs with metadata (type classification, cardinality)
	enrichedStructs, err := EnrichMetadata(structs)
	if err != nil {
		ctx.Logger.Error("Failed to enrich metadata", "error", err)
		return err
	}

	ctx.Logger.Info("Enriched struct metadata", "count", len(enrichedStructs))

	// Detect relationships between structs
	relationshipMap := DetectRelationships(enrichedStructs)
	ctx.Logger.Info("Detected relationships", "struct_count", len(relationshipMap))

	// Create struct metadata with relationships
	structMetadata := make([]*StructMetadata, 0, len(enrichedStructs))
	jsonSchemas := make([]string, 0, len(enrichedStructs))

	for _, enrichedStruct := range enrichedStructs {
		metadata := &StructMetadata{
			Struct:        enrichedStruct,
			Relationships: relationshipMap[enrichedStruct.Name],
		}

		// Serialize to JSON
		jsonStr, jsonErr := ToJSONString(metadata)
		if jsonErr != nil {
			ctx.Logger.Warn("Failed to serialize struct to JSON", "struct", enrichedStruct.Name, "error", jsonErr)
			continue
		}

		structMetadata = append(structMetadata, metadata)
		jsonSchemas = append(jsonSchemas, jsonStr)
	}

	// Store enriched data in context
	ctx.Set("parser.enriched_structs", enrichedStructs)
	ctx.Set("parser.struct_metadata", structMetadata)
	ctx.Set("parser.json_schemas", jsonSchemas)
	ctx.Set("parser.relationships", relationshipMap)

	// For backward compatibility, also store as "models"
	models := make([]interface{}, len(structs))
	for i, s := range structs {
		models[i] = s
	}
	ctx.Set("models", models)

	// Publish metadata.enriched event
	ctx.EventBus.Publish("metadata.enriched", p.Name(), map[string]interface{}{
		"enriched_count":     len(enrichedStructs),
		"relationship_count": len(relationshipMap),
		"json_schemas":       len(jsonSchemas),
	})

	// Publish after.parse event on success
	ctx.EventBus.Publish(core.EventAfterParse, p.Name(), map[string]interface{}{
		"models":           models,
		"count":            len(models),
		"enriched_structs": len(enrichedStructs),
		"json_schemas":     len(jsonSchemas),
	})

	return nil
}

// Shutdown performs cleanup
func (p *Parser) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Parser module shutdown", "module", "parser")
	return nil
}
