package generator

import (
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/parser"
	"github.com/kousha/gometa/modules/template"
)

// TestGeneratorModuleInterface verifies GeneratorModule implements core.Module
func TestGeneratorModuleInterface(t *testing.T) {
	var _ core.Module = (*GeneratorModule)(nil)
}

// TestNew tests the New constructor
func TestNew(t *testing.T) {
	gen := New()

	if gen == nil {
		t.Fatal("New() returned nil")
	}

	if gen.config == nil {
		t.Fatal("config is nil")
	}

	if gen.collector == nil {
		t.Fatal("collector is nil")
	}
}

// TestNewWithConfig tests creating generator with custom config
func TestNewWithConfig(t *testing.T) {
	customConfig := &GeneratorConfig{
		OutputDir: "./custom",
		Targets:   []GenerationTarget{TargetModel, TargetHandler},
		DryRun:    true,
	}

	gen := NewWithConfig(customConfig)

	if gen == nil {
		t.Fatal("NewWithConfig() returned nil")
	}

	if gen.config != customConfig {
		t.Fatal("config not set correctly")
	}

	if gen.config.DryRun != true {
		t.Fatal("DryRun not set correctly")
	}
}

// TestGeneratorModule_Name tests the Name method
func TestGeneratorModule_Name(t *testing.T) {
	gen := New()

	if gen.Name() != "generator" {
		t.Fatalf("Expected name 'generator', got '%s'", gen.Name())
	}
}

// TestGeneratorModule_DependsOn tests the DependsOn method
func TestGeneratorModule_DependsOn(t *testing.T) {
	gen := New()

	deps := gen.DependsOn()

	expectedDeps := []string{"parser", "template"}

	if len(deps) != len(expectedDeps) {
		t.Fatalf("Expected %d dependencies, got %d", len(expectedDeps), len(deps))
	}

	// Check each dependency
	depMap := make(map[string]bool)
	for _, dep := range deps {
		depMap[dep] = true
	}

	for _, expected := range expectedDeps {
		if !depMap[expected] {
			t.Errorf("Missing expected dependency: %s", expected)
		}
	}
}

// TestGeneratorModule_Priority tests the Priority method
func TestGeneratorModule_Priority(t *testing.T) {
	gen := New()

	if gen.Priority() != core.PriorityCritical {
		t.Fatalf("Expected PriorityCritical (%d), got %d", core.PriorityCritical, gen.Priority())
	}
}

// TestGeneratorModule_Init tests initialization
func TestGeneratorModule_Init(t *testing.T) {
	gen := New()

	config := config.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	err := gen.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify config stored in context
	storedConfig, ok := ctx.Get("generator.config")
	if !ok {
		t.Fatal("generator.config not found in context")
	}

	if storedConfig != gen.config {
		t.Fatal("stored config doesn't match module config")
	}
}

// TestGeneratorModule_Init_InvalidConfig tests initialization with invalid config
func TestGeneratorModule_Init_InvalidConfig(t *testing.T) {
	invalidConfig := &GeneratorConfig{
		OutputDir: "", // Invalid: empty output dir
	}

	gen := NewWithConfig(invalidConfig)

	config := config.DefaultConfig()
	config.Paths.Generated = "" // Also make context config invalid
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	err := gen.Init(ctx)
	if err == nil {
		t.Fatal("Expected error for invalid config, got nil")
	}
}

// TestGeneratorModule_Shutdown tests shutdown
func TestGeneratorModule_Shutdown(t *testing.T) {
	gen := New()

	// Add some results to collector
	gen.collector.Add(NewGenerationResult("User", TargetModel, "model.tmpl", "/path/to/file.go", "content", time.Second))

	config := config.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	err := gen.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	// Verify collector was cleared
	if gen.collector.Count() != 0 {
		t.Fatalf("Expected collector to be cleared, got %d results", gen.collector.Count())
	}
}

// TestGeneratorModule_Process_MissingParser tests Process with missing parser data
func TestGeneratorModule_Process_MissingParser(t *testing.T) {
	gen := New()

	config := config.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	// Initialize module
	if err := gen.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Don't add parser data - should fail
	err := gen.Process(ctx)
	if err == nil {
		t.Fatal("Expected error for missing parser data, got nil")
	}
}

// TestGeneratorModule_Process_MissingTemplate tests Process with missing template engine
func TestGeneratorModule_Process_MissingTemplate(t *testing.T) {
	gen := New()

	config := config.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	// Initialize module
	if err := gen.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Add parser data but not template engine
	enrichedStructs := createTestEnrichedStructs()
	ctx.Set("parser.enriched_structs", enrichedStructs)

	err := gen.Process(ctx)
	if err == nil {
		t.Fatal("Expected error for missing template engine, got nil")
	}
}

// TestGeneratorModule_Process_Success tests successful generation
func TestGeneratorModule_Process_Success(t *testing.T) {
	gen := New()

	config := config.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	// Initialize module
	if err := gen.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Create and store enriched structs
	enrichedStructs := createTestEnrichedStructs()
	ctx.Set("parser.enriched_structs", enrichedStructs)
	ctx.Set("parser.struct_metadata", createTestStructMetadata(enrichedStructs))

	// Create and store template engine with test templates
	engine := template.NewEngine()
	for _, target := range gen.config.Targets {
		templateName := gen.config.GetTemplateName(target)
		err := engine.LoadTemplate(templateName, createTestTemplate(target))
		if err != nil {
			t.Fatalf("Failed to load template %s: %v", templateName, err)
		}
	}
	ctx.Set("template.engine", engine)

	// Process
	err := gen.Process(ctx)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify results stored in context
	results, ok := ctx.Get("generator.results")
	if !ok {
		t.Fatal("generator.results not found in context")
	}

	resultList, ok := results.([]*GenerationResult)
	if !ok {
		t.Fatal("generator.results has wrong type")
	}

	// Should have results for each struct and each target
	expectedCount := len(enrichedStructs) * len(gen.config.Targets)
	if len(resultList) != expectedCount {
		t.Fatalf("Expected %d results, got %d", expectedCount, len(resultList))
	}

	// Verify stats
	stats, ok := ctx.Get("generator.stats")
	if !ok {
		t.Fatal("generator.stats not found in context")
	}

	genStats, ok := stats.(*GenerationStats)
	if !ok {
		t.Fatal("generator.stats has wrong type")
	}

	if genStats.SuccessCount != expectedCount {
		t.Fatalf("Expected %d successful generations, got %d", expectedCount, genStats.SuccessCount)
	}
}

// TestGeneratorModule_Process_EmptyStructs tests Process with empty struct list
func TestGeneratorModule_Process_EmptyStructs(t *testing.T) {
	gen := New()

	config := config.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	// Initialize module
	if err := gen.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Set empty struct list
	ctx.Set("parser.enriched_structs", []*parser.EnrichedStruct{})

	// Create template engine
	engine := template.NewEngine()
	ctx.Set("template.engine", engine)

	// Process should succeed but do nothing
	err := gen.Process(ctx)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify no results
	if gen.collector.Count() > 0 {
		t.Fatalf("Expected 0 results for empty structs, got %d", gen.collector.Count())
	}
}

// TestGenerateForTarget tests generation for a single target
func TestGenerateForTarget(t *testing.T) {
	gen := New()

	config := config.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	// Create test data
	enrichedStruct := createTestEnrichedStruct("User")
	metadata := &parser.StructMetadata{Struct: enrichedStruct}

	// Create template engine
	engine := template.NewEngine()
	templateName := gen.config.GetTemplateName(TargetModel)
	err := engine.LoadTemplate(templateName, createTestTemplate(TargetModel))
	if err != nil {
		t.Fatalf("Failed to load template: %v", err)
	}

	// Generate
	result := gen.generateForTarget(ctx, engine, enrichedStruct, metadata, TargetModel)

	if result == nil {
		t.Fatal("generateForTarget returned nil")
	}

	if !result.Success {
		t.Fatalf("Generation failed: %v", result.Error)
	}

	if result.StructName != "User" {
		t.Fatalf("Expected struct name 'User', got '%s'", result.StructName)
	}

	if result.Target != TargetModel {
		t.Fatalf("Expected target 'model', got '%s'", result.Target)
	}

	if result.Content == "" {
		t.Fatal("Generated content is empty")
	}

	if result.FilePath == "" {
		t.Fatal("File path is empty")
	}
}

// TestGenerateForTarget_TemplateNotFound tests generation with missing template
func TestGenerateForTarget_TemplateNotFound(t *testing.T) {
	gen := New()

	config := config.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(config, logger)

	enrichedStruct := createTestEnrichedStruct("User")
	metadata := &parser.StructMetadata{Struct: enrichedStruct}

	// Create empty template engine (no templates loaded)
	engine := template.NewEngine()

	result := gen.generateForTarget(ctx, engine, enrichedStruct, metadata, TargetModel)

	if result == nil {
		t.Fatal("generateForTarget returned nil")
	}

	if result.Success {
		t.Fatal("Expected generation to fail with missing template")
	}

	if result.Error == nil {
		t.Fatal("Expected error for missing template")
	}
}

// TestGenerateFilePath tests file path generation
func TestGenerateFilePath(t *testing.T) {
	gen := New()

	tests := []struct {
		structName     string
		target         GenerationTarget
		expectedSuffix string
	}{
		{"User", TargetModel, "user_model.go"},
		{"BlogPost", TargetHandler, "blog_post_handler.go"},
		{"OrderItem", TargetService, "order_item_service.go"},
		{"Product", TargetRepository, "product_repository.go"},
	}

	for _, tt := range tests {
		t.Run(tt.structName+"_"+string(tt.target), func(t *testing.T) {
			filePath := gen.generateFilePath(tt.structName, tt.target)

			if filePath == "" {
				t.Fatal("generateFilePath returned empty string")
			}

			// Check that file path contains expected suffix
			if len(filePath) < len(tt.expectedSuffix) {
				t.Fatalf("File path too short: %s", filePath)
			}

			// Check suffix
			suffix := filePath[len(filePath)-len(tt.expectedSuffix):]
			if suffix != tt.expectedSuffix {
				t.Fatalf("Expected suffix '%s', got '%s'", tt.expectedSuffix, suffix)
			}
		})
	}
}

// TestToSnakeCase tests snake_case conversion
func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"User", "user"},
		{"BlogPost", "blog_post"},
		{"OrderItem", "order_item"},
		{"HTTPRequest", "h_t_t_p_request"},
		{"", ""},
		{"a", "a"},
		{"ABC", "a_b_c"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toSnakeCase(tt.input)
			if result != tt.expected {
				t.Fatalf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

// TestGetConfig tests GetConfig method
func TestGetConfig(t *testing.T) {
	customConfig := DefaultGeneratorConfig()
	customConfig.OutputDir = "./custom"

	gen := NewWithConfig(customConfig)

	config := gen.GetConfig()

	if config != customConfig {
		t.Fatal("GetConfig returned wrong config")
	}

	if config.OutputDir != "./custom" {
		t.Fatalf("Expected output dir './custom', got '%s'", config.OutputDir)
	}
}

// TestGetCollector tests GetCollector method
func TestGetCollector(t *testing.T) {
	gen := New()

	collector := gen.GetCollector()

	if collector != gen.collector {
		t.Fatal("GetCollector returned wrong collector")
	}

	if collector == nil {
		t.Fatal("GetCollector returned nil")
	}
}

// Helper functions

// createTestEnrichedStructs creates test enriched structs
func createTestEnrichedStructs() []*parser.EnrichedStruct {
	return []*parser.EnrichedStruct{
		createTestEnrichedStruct("User"),
		createTestEnrichedStruct("Post"),
	}
}

// createTestEnrichedStruct creates a single test enriched struct
func createTestEnrichedStruct(name string) *parser.EnrichedStruct {
	return &parser.EnrichedStruct{
		StructDefinition: &parser.StructDefinition{
			Name:       name,
			Package:    "models",
			File:       "models/" + name + ".go",
			IsExported: true,
			Fields: []*parser.FieldDefinition{
				{
					Name:       "ID",
					Type:       "int64",
					IsExported: true,
					Tags: map[string]string{
						"json": "id",
						"db":   "id",
					},
				},
				{
					Name:       "Name",
					Type:       "string",
					IsExported: true,
					Tags: map[string]string{
						"json": "name",
						"db":   "name",
					},
				},
			},
		},
		EnrichedFields: []*parser.EnrichedField{
			{
				FieldDefinition: &parser.FieldDefinition{
					Name:       "ID",
					Type:       "int64",
					IsExported: true,
				},
				TypeInfo: &parser.TypeInfo{
					Classification: parser.TypePrimitive,
					Cardinality:    parser.CardinalitySingle,
					PrimitiveType:  "int64",
				},
			},
			{
				FieldDefinition: &parser.FieldDefinition{
					Name:       "Name",
					Type:       "string",
					IsExported: true,
				},
				TypeInfo: &parser.TypeInfo{
					Classification: parser.TypePrimitive,
					Cardinality:    parser.CardinalitySingle,
					PrimitiveType:  "string",
				},
			},
		},
		TypeInfo: map[string]*parser.TypeInfo{
			"ID": {
				Classification: parser.TypePrimitive,
				Cardinality:    parser.CardinalitySingle,
				PrimitiveType:  "int64",
			},
			"Name": {
				Classification: parser.TypePrimitive,
				Cardinality:    parser.CardinalitySingle,
				PrimitiveType:  "string",
			},
		},
	}
}

// createTestStructMetadata creates test struct metadata
func createTestStructMetadata(enrichedStructs []*parser.EnrichedStruct) []*parser.StructMetadata {
	metadata := make([]*parser.StructMetadata, len(enrichedStructs))
	for i, es := range enrichedStructs {
		metadata[i] = &parser.StructMetadata{
			Struct: es,
			Relationships: &parser.RelationshipMap{
				Direct:  make([]*parser.Relationship, 0),
				Reverse: make([]*parser.Relationship, 0),
			},
		}
	}
	return metadata
}

// createTestTemplate creates a simple test template for a target
func createTestTemplate(target GenerationTarget) string {
	return `// Generated code for {{.Struct.Name}}
package generated

type {{.Struct.Name}} struct {
{{- range .Struct.Fields}}
    {{.Name}} {{.Type}}
{{- end}}
}
`
}
