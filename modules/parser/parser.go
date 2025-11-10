package parser

import (
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/observability"
)

// Parser module reads model files and extracts metadata
type Parser struct {
	*core.BaseModule
	metrics *observability.MetricsCollector
}

// NewParser creates a new parser module
func NewParser() *Parser {
	return &Parser{
		BaseModule: core.NewBaseModule("parser").
			WithPriority(core.PriorityHigh),
	}
}

// Init initializes the parser module
func (p *Parser) Init(ctx *core.Context) error {
	startTime := time.Now()
	defer func() {
		if p.metrics != nil {
			p.metrics.RecordHistogram("module.init.duration_ms", float64(time.Since(startTime).Milliseconds()))
			p.metrics.SetLabels("module.init.duration_ms", map[string]string{"module": p.Name()})
		}
	}()

	// Get or create metrics collector from context
	if metricsRaw, ok := ctx.Get("metrics.collector"); ok {
		if metrics, ok := metricsRaw.(*observability.MetricsCollector); ok {
			p.metrics = metrics
		}
	}
	if p.metrics == nil {
		p.metrics = observability.NewMetricsCollector()
		ctx.Set("metrics.collector", p.metrics)
	}

	ctx.Logger.Info("Parser module initialized", "module", p.Name())
	return nil
}

// Process parses model files and extracts metadata
func (p *Parser) Process(ctx *core.Context) error {
	startTime := time.Now()
	var processingErr error

	defer func() {
		duration := time.Since(startTime)
		if p.metrics != nil {
			p.metrics.RecordHistogram("module.process.duration_ms", float64(duration.Milliseconds()))
			p.metrics.SetLabels("module.process.duration_ms", map[string]string{"module": p.Name()})
			p.metrics.IncrementCounter("module.executions.total", 1)
			p.metrics.SetLabels("module.executions.total", map[string]string{"module": p.Name()})

			if processingErr != nil {
				p.metrics.IncrementCounter("module.failure.total", 1)
				p.metrics.SetLabels("module.failure.total", map[string]string{"module": p.Name()})
			} else {
				p.metrics.IncrementCounter("module.success.total", 1)
				p.metrics.SetLabels("module.success.total", map[string]string{"module": p.Name()})
			}
		}
	}()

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
		processingErr = err
		return err
	}

	ctx.Logger.Info("Successfully parsed models", "count", len(structs))

	// Record parser-specific metrics
	if p.metrics != nil {
		p.metrics.IncrementCounter("parser.structs.parsed", int64(len(structs)))
		p.metrics.SetGauge("parser.structs.count", float64(len(structs)))

		// Count total fields across all structs
		totalFields := 0
		for _, s := range structs {
			totalFields += len(s.Fields)
		}
		p.metrics.IncrementCounter("parser.fields.extracted", int64(totalFields))
		p.metrics.SetGauge("parser.fields.total", float64(totalFields))
	}

	// Store structs in context
	ctx.Set("parser.structs", structs)
	ctx.Set("parser.struct_count", len(structs))

	// Enrich structs with metadata (type classification, cardinality)
	enrichedStructs, err := EnrichMetadata(structs)
	if err != nil {
		ctx.Logger.Error("Failed to enrich metadata", "error", err)
		processingErr = err
		return err
	}

	ctx.Logger.Info("Enriched struct metadata", "count", len(enrichedStructs))

	// Detect relationships between structs
	relationshipMap := DetectRelationships(enrichedStructs)
	ctx.Logger.Info("Detected relationships", "struct_count", len(relationshipMap))

	// Record relationship metrics
	if p.metrics != nil {
		totalRelationships := 0
		for _, rels := range relationshipMap {
			if rels != nil {
				totalRelationships += len(rels.Direct) + len(rels.Reverse)
			}
		}
		p.metrics.IncrementCounter("parser.relationships.detected", int64(totalRelationships))
		p.metrics.SetGauge("parser.relationships.total", float64(totalRelationships))
	}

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
	startTime := time.Now()
	defer func() {
		if p.metrics != nil {
			p.metrics.RecordHistogram("module.shutdown.duration_ms", float64(time.Since(startTime).Milliseconds()))
			p.metrics.SetLabels("module.shutdown.duration_ms", map[string]string{"module": p.Name()})
		}
	}()

	ctx.Logger.Info("Parser module shutdown", "module", "parser")
	return nil
}
