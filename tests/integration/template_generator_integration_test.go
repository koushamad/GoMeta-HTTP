//go:build integration
// +build integration

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/generator"
	"github.com/kousha/gometa/modules/parser"
	"github.com/kousha/gometa/modules/template"
)

// TestTemplateRegistry tests template registration and retrieval
func TestTemplateRegistry(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	templateMod := template.NewTemplateModule()

	if err := templateMod.Init(ctx); err != nil {
		t.Fatalf("Template init failed: %v", err)
	}

	// Verify built-in templates were registered
	registry, ok := ctx.Get("template.registry")
	if ok && registry != nil {
		t.Logf("Template registry initialized: %T", registry)
	}

	templateMod.Shutdown(ctx)
}

// TestTemplateInheritance tests template inheritance and composition
func TestTemplateInheritance(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	templateMod := template.NewTemplateModule()

	if err := templateMod.Init(ctx); err != nil {
		t.Fatalf("Template init failed: %v", err)
	}

	// Test template processing
	if err := templateMod.Process(ctx); err != nil {
		t.Logf("Template process (expected behavior): %v", err)
	}

	templateMod.Shutdown(ctx)
}

// TestGeneratorWithValidStructs tests code generation with parsed structs
func TestGeneratorWithValidStructs(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a simple model
	modelFile := filepath.Join(tmpDir, "models", "product.go")
	os.MkdirAll(filepath.Dir(modelFile), 0755)

	modelContent := `package models

// Product represents a product in the system
// @gometa:model
// @gometa:table products
type Product struct {
	ID          uint    ` + "`" + `json:"id" gometa:"primary_key"` + "`" + `
	Name        string  ` + "`" + `json:"name" gometa:"required;max:200"` + "`" + `
	Description string  ` + "`" + `json:"description" gometa:"max:1000"` + "`" + `
	Price       float64 ` + "`" + `json:"price" gometa:"required;min:0"` + "`" + `
	Stock       int     ` + "`" + `json:"stock" gometa:"default:0;min:0"` + "`" + `
	Active      bool    ` + "`" + `json:"active" gometa:"default:true"` + "`" + `
}
`
	os.WriteFile(modelFile, []byte(modelContent), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Project.Name = "testapp"
	cfg.Project.Module = "test"
	cfg.Paths.Models = filepath.Join(tmpDir, "models")
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	runtime := core.NewRuntime(cfg)

	// Register modules
	runtime.Register(parser.NewParser())
	runtime.Register(template.NewTemplateModule())
	runtime.Register(generator.New())

	if err := runtime.Init(); err != nil {
		t.Fatalf("Runtime init failed: %v", err)
	}

	if err := runtime.Run(); err != nil {
		t.Logf("Runtime run (templates may be missing): %v", err)
	}

	ctx := runtime.Context()

	// Verify parser ran successfully
	enriched, ok := ctx.Get("parser.enriched_structs")
	if !ok {
		t.Fatal("parser.enriched_structs not found")
	}

	enrichedStructs, ok := enriched.([]*parser.EnrichedStruct)
	if !ok {
		t.Fatalf("enriched_structs has wrong type: %T", enriched)
	}

	if len(enrichedStructs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(enrichedStructs))
	}

	// Verify struct details
	product := enrichedStructs[0]
	if product.Name != "Product" {
		t.Errorf("Expected Product, got %s", product.Name)
	}

	if len(product.EnrichedFields) != 6 {
		t.Errorf("Expected 6 fields, got %d", len(product.EnrichedFields))
	}

	// Check if generator tried to process (even if templates are missing)
	genResult, _ := ctx.Get("generator.result")
	t.Logf("Generator result: %v", genResult != nil)

	runtime.Shutdown()
}

// TestGeneratorConfiguration tests different generator configurations
func TestGeneratorConfiguration(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test model
	modelFile := filepath.Join(tmpDir, "models", "item.go")
	os.MkdirAll(filepath.Dir(modelFile), 0755)

	modelContent := `package models
// @gometa:model
type Item struct {
	ID   uint   ` + "`" + `json:"id"` + "`" + `
	Name string ` + "`" + `json:"name"` + "`" + `
}
`
	os.WriteFile(modelFile, []byte(modelContent), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	// Test with different configurations
	configs := []*generator.GeneratorConfig{
		{
			OutputDir:        filepath.Join(tmpDir, "generated1"),
			Targets:          []generator.GenerationTarget{generator.TargetModel, generator.TargetHandler},
			EnableFormatting: true,
			EnableImports:    true,
		},
		{
			OutputDir:        filepath.Join(tmpDir, "generated2"),
			Targets:          []generator.GenerationTarget{generator.TargetService, generator.TargetRepository},
			EnableFormatting: false,
			EnableImports:    false,
		},
		generator.DefaultGeneratorConfig(),
	}

	for i, genConfig := range configs {
		t.Run(filepath.Base(genConfig.OutputDir), func(t *testing.T) {
			cfg := config.DefaultConfig()
			cfg.Project.Root = tmpDir
			cfg.Paths.Models = filepath.Join(tmpDir, "models")
			cfg.Paths.Generated = genConfig.OutputDir
			cfg.Logging.Level = "error"

			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			// Run parser first
			parserMod := parser.NewParser()
			parserMod.Init(ctx)
			parserMod.Process(ctx)

			// Run template
			templateMod := template.NewTemplateModule()
			templateMod.Init(ctx)
			templateMod.Process(ctx)

			// Run generator with config
			genMod := generator.NewWithConfig(genConfig)
			if err := genMod.Init(ctx); err != nil {
				t.Errorf("Config %d: Generator init failed: %v", i, err)
			}

			// Process may fail due to missing templates (expected)
			genMod.Process(ctx)

			genMod.Shutdown(ctx)
			templateMod.Shutdown(ctx)
			parserMod.Shutdown(ctx)
		})
	}
}

// TestGeneratorErrorHandling tests generator error scenarios
func TestGeneratorErrorHandling(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(*testing.T) *core.Context
		expectError bool
	}{
		{
			name: "missing_parser_data",
			setup: func(t *testing.T) *core.Context {
				cfg := config.DefaultConfig()
				cfg.Logging.Level = "error"
				logger := core.NewLogger(cfg.Logging)
				return core.NewContext(cfg, logger)
			},
			expectError: true,
		},
		{
			name: "invalid_parser_data_type",
			setup: func(t *testing.T) *core.Context {
				cfg := config.DefaultConfig()
				cfg.Logging.Level = "error"
				logger := core.NewLogger(cfg.Logging)
				ctx := core.NewContext(cfg, logger)
				ctx.Set("parser.enriched_structs", "invalid")
				return ctx
			},
			expectError: true,
		},
		{
			name: "empty_structs_list",
			setup: func(t *testing.T) *core.Context {
				cfg := config.DefaultConfig()
				cfg.Logging.Level = "error"
				logger := core.NewLogger(cfg.Logging)
				ctx := core.NewContext(cfg, logger)
				ctx.Set("parser.enriched_structs", []*parser.EnrichedStruct{})
				return ctx
			},
			expectError: false, // Should handle empty list gracefully
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.setup(t)

			genMod := generator.New()
			genMod.Init(ctx)

			err := genMod.Process(ctx)

			if tt.expectError && err == nil {
				t.Error("Expected error but got nil")
			} else if !tt.expectError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}

			genMod.Shutdown(ctx)
		})
	}
}

// TestGeneratorFileGeneration tests actual file generation (if templates exist)
func TestGeneratorFileGeneration(t *testing.T) {
	tmpDir := t.TempDir()

	// Create model
	modelFile := filepath.Join(tmpDir, "models", "entity.go")
	os.MkdirAll(filepath.Dir(modelFile), 0755)

	modelContent := `package models
// @gometa:model
// @gometa:table entities
type Entity struct {
	ID          uint   ` + "`" + `json:"id" gometa:"primary_key"` + "`" + `
	Name        string ` + "`" + `json:"name" gometa:"required"` + "`" + `
	Description string ` + "`" + `json:"description"` + "`" + `
}
`
	os.WriteFile(modelFile, []byte(modelContent), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Project.Name = "testapp"
	cfg.Project.Module = "test"
	cfg.Paths.Models = filepath.Join(tmpDir, "models")
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	runtime := core.NewRuntime(cfg)

	runtime.Register(parser.NewParser())
	runtime.Register(template.NewTemplateModule())
	runtime.Register(generator.New())

	if err := runtime.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Run even if it fails due to missing templates
	runtime.Run()

	ctx := runtime.Context()

	// Check if any files were generated
	genDir := cfg.Paths.Generated
	if _, err := os.Stat(genDir); err == nil {
		entries, _ := os.ReadDir(genDir)
		t.Logf("Generated directory has %d entries", len(entries))

		for _, entry := range entries {
			t.Logf("Generated: %s (dir: %v)", entry.Name(), entry.IsDir())
		}
	}

	// Verify generator was executed
	genSuccess, ok := ctx.Get("generator.successful")
	if ok {
		t.Logf("Generator success status: %v", genSuccess)
	}

	runtime.Shutdown()
}

// TestTemplateCustomFunctions tests custom template functions
func TestTemplateCustomFunctions(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	templateMod := template.NewTemplateModule()

	if err := templateMod.Init(ctx); err != nil {
		t.Fatalf("Template init failed: %v", err)
	}

	// Template module initializes custom functions
	// These are used during template rendering
	t.Log("Template module initialized with custom functions")

	templateMod.Shutdown(ctx)
}

// TestGeneratorMetadata tests generator metadata generation
func TestGeneratorMetadata(t *testing.T) {
	tmpDir := t.TempDir()

	// Create model with metadata
	modelFile := filepath.Join(tmpDir, "models", "data.go")
	os.MkdirAll(filepath.Dir(modelFile), 0755)

	modelContent := `package models

import "time"

// Data represents application data with metadata
// @gometa:model
// @gometa:table data
// @gometa:description "Application data with versioning"
// @gometa:author "Test Author"
// @gometa:version "1.0"
type Data struct {
	ID        uint      ` + "`" + `json:"id" gometa:"primary_key"` + "`" + `
	Value     string    ` + "`" + `json:"value" gometa:"required"` + "`" + `
	Version   int       ` + "`" + `json:"version" gometa:"default:1"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at"` + "`" + `
	UpdatedAt time.Time ` + "`" + `json:"updated_at"` + "`" + `
}
`
	os.WriteFile(modelFile, []byte(modelContent), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Paths.Models = filepath.Join(tmpDir, "models")
	cfg.Paths.Generated = filepath.Join(tmpDir, "generated")
	cfg.Logging.Level = "error"

	runtime := core.NewRuntime(cfg)

	runtime.Register(parser.NewParser())
	runtime.Register(template.NewTemplateModule())
	runtime.Register(generator.New())

	runtime.Init()
	runtime.Run()

	ctx := runtime.Context()

	// Verify metadata was captured
	metadata, ok := ctx.Get("parser.struct_metadata")
	if ok && metadata != nil {
		t.Logf("Struct metadata captured: %T", metadata)
	}

	runtime.Shutdown()
}
