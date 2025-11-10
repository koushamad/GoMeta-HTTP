package generator

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/errors"
	"github.com/kousha/gometa/internal/observability"
	"github.com/kousha/gometa/modules/parser"
	"github.com/kousha/gometa/modules/template"
)

// GeneratorModule orchestrates code generation from parsed structs
type GeneratorModule struct {
	*core.BaseModule
	config    *GeneratorConfig
	collector *ResultCollector
	metrics   *observability.MetricsCollector
}

// New creates a new generator module with default configuration
func New() *GeneratorModule {
	return &GeneratorModule{
		BaseModule: core.NewBaseModule("generator").
			WithDependencies("parser", "template").
			WithPriority(core.PriorityCritical),
		config:    DefaultGeneratorConfig(),
		collector: NewResultCollector(),
	}
}

// NewWithConfig creates a generator module with custom configuration
func NewWithConfig(config *GeneratorConfig) *GeneratorModule {
	return &GeneratorModule{
		BaseModule: core.NewBaseModule("generator").
			WithDependencies("parser", "template").
			WithPriority(core.PriorityCritical),
		config:    config,
		collector: NewResultCollector(),
	}
}

// Init initializes the generator module
func (g *GeneratorModule) Init(ctx *core.Context) error {
	startTime := time.Now()
	defer func() {
		if g.metrics != nil {
			g.metrics.RecordHistogram("module.init.duration_ms", float64(time.Since(startTime).Milliseconds()))
			g.metrics.SetLabels("module.init.duration_ms", map[string]string{"module": g.Name()})
		}
	}()

	// Get metrics collector from context
	if metricsRaw, ok := ctx.Get("metrics.collector"); ok {
		if metrics, ok := metricsRaw.(*observability.MetricsCollector); ok {
			g.metrics = metrics
		}
	}

	ctx.Logger.Info("Initializing generator module",
		"module", "generator",
		"output_dir", g.config.OutputDir,
		"targets", len(g.config.Targets))

	// Load configuration from context config (only if not already set)
	if ctx.Config != nil {
		// Set migrations path from generator module config
		if migrationsPath, ok := ctx.Config.Modules.Generator.Config["migrations_path"].(string); ok && migrationsPath != "" {
			g.config.MigrationsPath = migrationsPath
			ctx.Logger.Info("Using custom migrations path", "path", migrationsPath)
		}

		// Set output dir from paths.generated (only if not already set)
		if g.config.OutputDir == "" && ctx.Config.Paths.Generated != "" {
			g.config.OutputDir = ctx.Config.Paths.Generated
		}

		// Set overwrite from generator module config
		if overwrite, ok := ctx.Config.Modules.Generator.Config["overwrite"].(bool); ok {
			g.config.Overwrite = overwrite
		}

		// Set format from generator module config
		if format, ok := ctx.Config.Modules.Generator.Config["format"].(bool); ok {
			g.config.EnableFormatting = format
			g.config.EnableImports = format
		}
	}

	// Validate configuration
	if err := g.config.Validate(); err != nil {
		ctx.Logger.Error("Invalid generator configuration", "error", err)
		return errors.WrapInvalidConfig(err, "invalid generator configuration").
			WithModule("generator").
			WithOperation("Init")
	}

	// Store config in context for other modules
	ctx.Set("generator.config", g.config)

	ctx.Logger.Info("Generator module initialized successfully",
		"migrations_path", g.config.MigrationsPath)

	return nil
}

// Process executes the generator module's main functionality
func (g *GeneratorModule) Process(ctx *core.Context) error {
	startTime := time.Now()
	var processingErr error

	defer func() {
		duration := time.Since(startTime)
		if g.metrics != nil {
			g.metrics.RecordHistogram("module.process.duration_ms", float64(duration.Milliseconds()))
			g.metrics.SetLabels("module.process.duration_ms", map[string]string{"module": g.Name()})
			g.metrics.IncrementCounter("module.executions.total", 1)
			g.metrics.SetLabels("module.executions.total", map[string]string{"module": g.Name()})

			if processingErr != nil {
				g.metrics.IncrementCounter("module.failure.total", 1)
				g.metrics.SetLabels("module.failure.total", map[string]string{"module": g.Name()})
			} else {
				g.metrics.IncrementCounter("module.success.total", 1)
				g.metrics.SetLabels("module.success.total", map[string]string{"module": g.Name()})
			}
		}
	}()

	ctx.Logger.Info("Starting code generation",
		"module", "generator",
		"targets", g.config.Targets)

	// Publish before.generate event
	ctx.EventBus.Publish("before.generate", g.Name(), map[string]interface{}{
		"output_dir": g.config.OutputDir,
		"targets":    g.config.Targets,
		"dry_run":    g.config.DryRun,
	})

	// Get enriched structs from parser
	enrichedStructsRaw, ok := ctx.Get("parser.enriched_structs")
	if !ok {
		err := errors.NewNotFound("parser output", "context").
			WithContext("key", "parser.enriched_structs").
			WithModule("generator").
			WithOperation("Process").
			WithDependencies([]string{"parser"})
		ctx.Logger.Error("Failed to get parsed structs", "error", err)
		processingErr = err
		return err
	}

	enrichedStructs, ok := enrichedStructsRaw.([]*parser.EnrichedStruct)
	if !ok {
		err := errors.NewInvalidInput("parser.enriched_structs", "invalid type").
			WithContext("expected_type", "[]*parser.EnrichedStruct").
			WithContext("actual_type", fmt.Sprintf("%T", enrichedStructsRaw)).
			WithModule("generator").
			WithOperation("Process")
		ctx.Logger.Error("Invalid enriched structs type", "error", err)
		processingErr = err
		return err
	}

	if len(enrichedStructs) == 0 {
		ctx.Logger.Warn("No structs found to generate code from")
		return nil
	}

	ctx.Logger.Info("Found enriched structs for generation", "count", len(enrichedStructs))

	// Get struct metadata (includes relationships)
	structMetadataRaw, ok := ctx.Get("parser.struct_metadata")
	if !ok {
		ctx.Logger.Warn("parser.struct_metadata not found, proceeding without relationships")
	}

	var structMetadata []*parser.StructMetadata
	if structMetadataRaw != nil {
		structMetadata, _ = structMetadataRaw.([]*parser.StructMetadata)
	}

	// Create metadata lookup map
	metadataMap := make(map[string]*parser.StructMetadata)
	for _, meta := range structMetadata {
		if meta != nil && meta.Struct != nil {
			metadataMap[meta.Struct.Name] = meta
		}
	}

	// Get template engine from context
	engineRaw, ok := ctx.Get("template.engine")
	if !ok {
		err := errors.NewNotFound("template engine", "context").
			WithContext("key", "template.engine").
			WithModule("generator").
			WithOperation("Process").
			WithDependencies([]string{"template"})
		ctx.Logger.Error("Failed to get template engine", "error", err)
		processingErr = err
		return err
	}

	engine, ok := engineRaw.(*template.Engine)
	if !ok {
		err := errors.NewInvalidInput("template.engine", "invalid type").
			WithContext("expected_type", "*template.Engine").
			WithContext("actual_type", fmt.Sprintf("%T", engineRaw)).
			WithModule("generator").
			WithOperation("Process")
		ctx.Logger.Error("Invalid template engine type", "error", err)
		processingErr = err
		return err
	}

	// Generate code for each struct and each target
	for _, enrichedStruct := range enrichedStructs {
		if enrichedStruct == nil || enrichedStruct.StructDefinition == nil {
			ctx.Logger.Warn("Skipping nil struct")
			continue
		}

		structName := enrichedStruct.StructDefinition.Name
		ctx.Logger.Info("Generating code for struct", "struct", structName)

		// Get metadata for this struct (if available)
		metadata := metadataMap[structName]

		// Generate for each enabled target
		for _, target := range g.config.Targets {
			result := g.generateForTarget(ctx, engine, enrichedStruct, metadata, target)
			g.collector.Add(result)

			if result.Success {
				ctx.Logger.Info("Successfully generated code",
					"struct", structName,
					"target", target,
					"file", result.FilePath,
					"size", result.Size,
					"duration", result.Duration)
			} else {
				ctx.Logger.Error("Failed to generate code",
					"struct", structName,
					"target", target,
					"error", result.Error,
					"duration", result.Duration)
			}
		}
	}

	endTime := time.Now()
	duration := endTime.Sub(startTime)

	// Create generation report
	report := NewGenerationReport(g.collector, startTime, endTime)

	// Store results in context
	ctx.Set("generator.results", g.collector.GetAll())
	ctx.Set("generator.successful", g.collector.GetSuccessful())
	ctx.Set("generator.failed", g.collector.GetFailed())
	ctx.Set("generator.stats", g.collector.GetStats())
	ctx.Set("generator.report", report)
	ctx.Set("generator.duration", duration)

	// Log summary
	stats := g.collector.GetStats()
	ctx.Logger.Info("Code generation completed",
		"total_structs", len(enrichedStructs),
		"total_targets", len(g.config.Targets),
		"total_generations", g.collector.Count(),
		"successful", stats.SuccessCount,
		"failed", stats.ErrorCount,
		"files", stats.TotalFiles,
		"total_size", stats.TotalSize,
		"duration", duration,
		"success_rate", fmt.Sprintf("%.1f%%", stats.SuccessRate()))

	// Record generator-specific metrics
	if g.metrics != nil {
		g.metrics.IncrementCounter("generator.files.generated", int64(stats.SuccessCount))
		g.metrics.IncrementCounter("generator.files.failed", int64(stats.ErrorCount))
		g.metrics.IncrementCounter("generator.bytes.written", int64(stats.TotalSize))
		g.metrics.SetGauge("generator.success_rate", stats.SuccessRate())
		g.metrics.IncrementCounter("generator.templates.executed", int64(g.collector.Count()))
	}

	// Publish after.generate event
	ctx.EventBus.Publish("after.generate", g.Name(), map[string]interface{}{
		"total_generations": g.collector.Count(),
		"successful":        stats.SuccessCount,
		"failed":            stats.ErrorCount,
		"files":             stats.TotalFiles,
		"total_size":        stats.TotalSize,
		"duration":          duration,
		"success_rate":      stats.SuccessRate(),
	})

	// Write generated files to disk (if not dry run)
	if !g.config.DryRun {
		ctx.Logger.Info("Writing generated files to disk", "count", stats.SuccessCount)

		// Publish before.write event
		ctx.EventBus.Publish("before.write", g.Name(), map[string]interface{}{
			"file_count": stats.SuccessCount,
			"output_dir": g.config.OutputDir,
		})

		// Create file writer with configuration
		writerConfig := &WriterConfig{
			BasePath:         g.config.OutputDir,
			ConflictStrategy: ConflictOverwrite,
			CreateDirs:       true,
			AtomicWrites:     true,
			BackupExtension:  ".bak",
			FilePermissions:  0644,
			DirPermissions:   0755,
		}

		// Use backup strategy if overwrite is disabled
		if !g.config.Overwrite {
			writerConfig.ConflictStrategy = ConflictBackup
		}

		writer := NewFileWriter(writerConfig)

		// Write all successful results
		successfulResults := g.collector.GetSuccessful()
		writeResults, writeErr := writer.WriteBatch(successfulResults)

		if writeErr != nil {
			ctx.Logger.Error("Failed to write some files", "error", writeErr)
		}

		// Store write results in context
		ctx.Set("generator.write_results", writeResults)
		ctx.Set("generator.write_stats", writer.GetStats())

		// Log write summary
		writeStats := writer.GetStats()
		ctx.Logger.Info("File writing completed",
			"total_files", writeStats.TotalFiles,
			"created", writeStats.Created,
			"overwritten", writeStats.Overwritten,
			"backed_up", writeStats.BackedUp,
			"skipped", writeStats.Skipped,
			"errors", writeStats.Errors,
			"total_bytes", writeStats.TotalBytes,
			"duration", writeStats.Duration,
			"success_rate", fmt.Sprintf("%.1f%%", writeStats.SuccessRate()))

		// Publish after.write event
		ctx.EventBus.Publish("after.write", g.Name(), map[string]interface{}{
			"write_results": writeResults,
			"write_stats":   writeStats,
		})

		// Publish files.written event with detailed results
		ctx.EventBus.Publish("files.written", g.Name(), map[string]interface{}{
			"results": writeResults,
			"stats":   writeStats,
		})

		// Emit individual file events
		for _, writeResult := range writeResults {
			if writeResult == nil {
				continue
			}

			if writeResult.Error != nil {
				ctx.EventBus.Publish("file.error", g.Name(), map[string]interface{}{
					"path":  writeResult.Path,
					"error": writeResult.Error,
				})
			} else {
				switch writeResult.Action {
				case ActionCreated:
					ctx.EventBus.Publish("file.created", g.Name(), map[string]interface{}{
						"path":     writeResult.Path,
						"size":     writeResult.Size,
						"duration": writeResult.Duration,
					})
				case ActionSkipped:
					ctx.EventBus.Publish("file.skipped", g.Name(), map[string]interface{}{
						"path": writeResult.Path,
					})
				case ActionOverwritten:
					ctx.EventBus.Publish("file.overwritten", g.Name(), map[string]interface{}{
						"path":     writeResult.Path,
						"size":     writeResult.Size,
						"duration": writeResult.Duration,
					})
				case ActionBackedUp:
					ctx.EventBus.Publish("file.backed_up", g.Name(), map[string]interface{}{
						"path":     writeResult.Path,
						"size":     writeResult.Size,
						"duration": writeResult.Duration,
					})
				}
			}
		}

		if writeStats.Errors > 0 {
			ctx.Logger.Warn("Some files failed to write", "error_count", writeStats.Errors)
		}
	} else {
		ctx.Logger.Info("Dry run mode - skipping file writes")
	}

	// Publish completion event with results
	ctx.EventBus.Publish("generator.complete", g.Name(), map[string]interface{}{
		"results": g.collector.GetAll(),
		"stats":   stats,
		"report":  report,
	})

	// Return error if any generation failed
	if g.collector.HasErrors() {
		ctx.Logger.Warn("Some generations failed", "error_count", stats.ErrorCount)
		// Don't return error - allow pipeline to continue
		// Individual errors are stored in results
	}

	return nil
}

// generateForTarget generates code for a single struct and target
func (g *GeneratorModule) generateForTarget(
	ctx *core.Context,
	engine *template.Engine,
	enrichedStruct *parser.EnrichedStruct,
	metadata *parser.StructMetadata,
	target GenerationTarget,
) *GenerationResult {
	startTime := time.Now()

	structName := enrichedStruct.StructDefinition.Name

	// Get template name for target
	templateName := g.config.GetTemplateName(target)

	// Check if template exists
	if !engine.TemplateExists(templateName) {
		err := errors.NewNotFound("template", templateName).
			WithContext("target", string(target)).
			WithContext("template_name", templateName).
			WithContext("struct", structName).
			WithModule("generator").
			WithOperation("generateForTarget")
		return NewGenerationError(structName, target, templateName, err, time.Since(startTime))
	}

	// Create generation context
	genCtx := NewGenerationContext(enrichedStruct, metadata, target)

	// Add project configuration to generation context
	if ctx.Config != nil {
		genCtx.SetConfig("project_name", ctx.Config.Project.Name)
		genCtx.SetConfig("package_name", ctx.Config.Project.Module)
		genCtx.SetConfig("db_dialect", ctx.Config.Database.Dialect)
	}

	// Execute template
	content, err := engine.Execute(templateName, genCtx)
	if err != nil {
		return NewGenerationError(structName, target, templateName, err, time.Since(startTime))
	}

	// Format the generated code if formatting is enabled
	if g.config.EnableFormatting || g.config.EnableImports {
		formatted, formatErr := g.formatCode(content, target)
		if formatErr != nil {
			ctx.Logger.Warn("Code formatting failed, using unformatted code",
				"struct", structName,
				"target", target,
				"error", formatErr)
			// Continue with unformatted code
		} else {
			content = formatted
			ctx.Logger.Debug("Code formatted successfully",
				"struct", structName,
				"target", target)
		}
	}

	// Generate output file path
	filePath := g.generateFilePath(structName, target)

	// Create successful result
	result := NewGenerationResult(
		structName,
		target,
		templateName,
		filePath,
		content,
		time.Since(startTime),
	)

	// Add metadata
	hasRelationships := false
	if metadata != nil && metadata.Relationships != nil {
		hasRelationships = len(metadata.Relationships.Direct) > 0 || len(metadata.Relationships.Reverse) > 0
	}
	result.Metadata["has_relationships"] = hasRelationships
	result.Metadata["field_count"] = len(enrichedStruct.EnrichedFields)
	result.Metadata["dry_run"] = g.config.DryRun

	return result
}

// formatCode formats generated code based on the target type
func (g *GeneratorModule) formatCode(content string, target GenerationTarget) (string, error) {
	// Determine code type based on target
	var codeType CodeType
	switch target {
	case TargetModel, TargetHandler, TargetService, TargetRepository, TargetValidator, TargetDTO, TargetTest:
		codeType = CodeTypeGo
	case TargetMigration:
		// Migrations could be SQL or Go, check content
		if strings.Contains(content, "package ") {
			codeType = CodeTypeGo
		} else {
			codeType = CodeTypeSQL
		}
	default:
		codeType = CodeTypeGo
	}

	// Create formatter options
	opts := &FormatOptions{
		Type:         codeType,
		UseGoimports: g.config.EnableImports,
		LocalPrefix:  "github.com/kousha/gometa",
		SkipOnError:  true, // Don't fail generation if formatting fails
	}

	formatter := NewFormatter(opts)
	result, err := formatter.Format(content)
	if err != nil {
		return content, errors.WrapInternal(err, "formatting failed").
			WithModule("generator").
			WithOperation("formatGeneratedCode")
	}

	if !result.Formatted {
		return content, errors.NewInternal("code was not formatted").
			WithContext("formatter_error", result.Error).
			WithModule("generator").
			WithOperation("formatGeneratedCode")
	}

	return result.Content, nil
}

// generateFilePath generates the output file path for a struct and target
func (g *GeneratorModule) generateFilePath(structName string, target GenerationTarget) string {
	// Convert struct name to snake_case for filename
	filename := toSnakeCase(structName)

	// Add target-specific suffix
	var suffix string
	switch target {
	case TargetModel:
		suffix = "_model"
	case TargetHandler:
		suffix = "_handler"
	case TargetService:
		suffix = "_service"
	case TargetMigration:
		suffix = "_migration"
	case TargetRepository:
		suffix = "_repository"
	case TargetValidator:
		suffix = "_validator"
	case TargetDTO:
		suffix = "_dto"
	case TargetTest:
		suffix = "_test"
	default:
		suffix = "_" + string(target)
	}

	// Use appropriate file extension based on target
	var extension string
	switch target {
	case TargetMigration:
		extension = ".sql"
	default:
		extension = ".go"
	}

	filename = filename + suffix + extension

	// Build relative path using iraven/DDD structure
	// DDD structure: domain/{entity}/{filename}
	// All files go directly in the entity folder (flat structure)
	if target == TargetMigration {
		// Use custom migrations path if set, otherwise default
		migrationsPath := g.config.MigrationsPath
		if migrationsPath == "" {
			migrationsPath = "migrations"
		}
		return filepath.Join(migrationsPath, filename)
	}

	// For other targets, files go directly in the entity folder
	entityName := toSnakeCase(structName)
	return filepath.Join(entityName, filename)
}

// Shutdown performs cleanup
func (g *GeneratorModule) Shutdown(ctx *core.Context) error {
	startTime := time.Now()
	defer func() {
		if g.metrics != nil {
			g.metrics.RecordHistogram("module.shutdown.duration_ms", float64(time.Since(startTime).Milliseconds()))
			g.metrics.SetLabels("module.shutdown.duration_ms", map[string]string{"module": g.Name()})
		}
	}()

	ctx.Logger.Info("Shutting down generator module",
		"module", "generator",
		"total_results", g.collector.Count())

	// Clear collector
	g.collector.Clear()

	ctx.Logger.Info("Generator module shutdown complete")

	return nil
}

// GetConfig returns the generator configuration
func (g *GeneratorModule) GetConfig() *GeneratorConfig {
	return g.config
}

// GetCollector returns the result collector
func (g *GeneratorModule) GetCollector() *ResultCollector {
	return g.collector
}

// toSnakeCase converts CamelCase to snake_case
func toSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	var result []rune
	for i, r := range s {
		if i > 0 && isUpper(r) {
			result = append(result, '_')
		}
		result = append(result, toLower(r))
	}

	return string(result)
}

// isUpper checks if a rune is uppercase
func isUpper(r rune) bool {
	return r >= 'A' && r <= 'Z'
}

// toLower converts a rune to lowercase
func toLower(r rune) rune {
	if isUpper(r) {
		return r + ('a' - 'A')
	}
	return r
}
