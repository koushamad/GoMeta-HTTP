package admin

import (
	"fmt"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/modules/parser"
)

// AdminModule generates admin panel metadata from parsed structs
type AdminModule struct {
	config *AdminConfig
}

// New creates a new admin module with default configuration
func New() *AdminModule {
	return &AdminModule{
		config: DefaultAdminConfig(),
	}
}

// NewWithConfig creates an admin module with custom configuration
func NewWithConfig(config *AdminConfig) *AdminModule {
	return &AdminModule{
		config: config,
	}
}

// Name returns the module name
func (a *AdminModule) Name() string {
	return "admin"
}

// DependsOn returns the names of modules this module depends on
func (a *AdminModule) DependsOn() []string {
	return []string{"parser"} // template is optional
}

// Priority returns the execution priority for this module.
// Admin is an extension module with normal priority.
func (a *AdminModule) Priority() int {
	return core.PriorityNormal // P2
}

// Init initializes the admin module
func (a *AdminModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("Initializing admin module",
		"module", "admin",
		"output_format", a.config.OutputFormat,
		"include_relationships", a.config.IncludeRelationships,
		"include_actions", a.config.IncludeActions)

	// Validate configuration
	if err := a.config.Validate(); err != nil {
		ctx.Logger.Error("Invalid admin configuration", "error", err)
		return fmt.Errorf("invalid admin configuration: %w", err)
	}

	// Store config in context for other modules
	ctx.Set("admin.config", a.config)

	// Publish init event
	ctx.EventBus.Publish("admin.init", a.Name(), map[string]interface{}{
		"config": a.config,
	})

	ctx.Logger.Info("Admin module initialized successfully")

	return nil
}

// Process generates admin metadata from parsed structs
func (a *AdminModule) Process(ctx *core.Context) error {
	startTime := time.Now()

	ctx.Logger.Info("Starting admin metadata generation", "module", "admin")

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

	// Initialize metadata map
	metadataMap := make(map[string]*AdminMetadata)

	if len(enrichedStructs) == 0 {
		ctx.Logger.Warn("No structs found to generate admin metadata")
		// Store empty metadata and summary
		summary := &AdminSummary{
			EntityCount:       0,
			FieldCount:        0,
			ActionCount:       0,
			RelationshipCount: 0,
			ProcessingTime:    0,
		}
		ctx.Set("admin.metadata", metadataMap)
		ctx.Set("admin.summary", summary)
		ctx.Set("admin.entity_count", 0)
		ctx.Set("admin.field_count", 0)
		ctx.Set("admin.action_count", 0)
		return nil
	}

	ctx.Logger.Info("Found enriched structs for admin metadata", "count", len(enrichedStructs))

	// metadataMap already initialized above
	totalFields := 0
	totalActions := 0
	totalRelationships := 0

	for _, enrichedStruct := range enrichedStructs {
		if enrichedStruct == nil || enrichedStruct.StructDefinition == nil {
			ctx.Logger.Warn("Skipping nil struct")
			continue
		}

		structName := enrichedStruct.StructDefinition.Name
		ctx.Logger.Info("Generating admin metadata", "struct", structName)

		// Generate metadata
		metadata, err := GenerateAdminMetadata(enrichedStruct, a.config)
		if err != nil {
			ctx.Logger.Error("Failed to generate admin metadata",
				"struct", structName,
				"error", err)
			continue
		}

		metadataMap[structName] = metadata

		// Update counters
		totalFields += len(metadata.Fields)
		totalActions += len(metadata.Actions)
		totalRelationships += len(metadata.Relationships)

		ctx.Logger.Info("Successfully generated admin metadata",
			"struct", structName,
			"fields", len(metadata.Fields),
			"actions", len(metadata.Actions),
			"relationships", len(metadata.Relationships))

		// Publish entity processed event
		ctx.EventBus.Publish("admin.entity_processed", a.Name(), map[string]interface{}{
			"entity_name":        structName,
			"field_count":        len(metadata.Fields),
			"action_count":       len(metadata.Actions),
			"relationship_count": len(metadata.Relationships),
		})
	}

	processingTime := time.Since(startTime)

	// Create summary
	summary := &AdminSummary{
		EntityCount:       len(metadataMap),
		FieldCount:        totalFields,
		ActionCount:       totalActions,
		RelationshipCount: totalRelationships,
		ProcessingTime:    processingTime,
	}

	// Store results in context
	ctx.Set("admin.metadata", metadataMap)
	ctx.Set("admin.summary", summary)
	ctx.Set("admin.entity_count", len(metadataMap))
	ctx.Set("admin.field_count", totalFields)
	ctx.Set("admin.action_count", totalActions)

	// Log summary
	ctx.Logger.Info("Admin metadata generation completed",
		"total_entities", len(metadataMap),
		"total_fields", totalFields,
		"total_actions", totalActions,
		"total_relationships", totalRelationships,
		"processing_time", processingTime)

	// Publish completion event
	ctx.EventBus.Publish("admin.complete", a.Name(), map[string]interface{}{
		"total_entities":      len(metadataMap),
		"total_fields":        totalFields,
		"total_actions":       totalActions,
		"total_relationships": totalRelationships,
		"processing_time":     processingTime,
	})

	return nil
}

// Shutdown performs cleanup
func (a *AdminModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Shutting down admin module", "module", "admin")
	return nil
}

// GetConfig returns the admin configuration
func (a *AdminModule) GetConfig() *AdminConfig {
	return a.config
}
