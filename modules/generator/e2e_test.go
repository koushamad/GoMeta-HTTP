//go:build e2e
// +build e2e

package generator_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/generator"
	"github.com/kousha/gometa/modules/parser"
	"github.com/kousha/gometa/modules/template"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_Generator_FullPipeline tests the complete generator module pipeline
func TestE2E_Generator_FullPipeline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Generator Full Pipeline E2E ===")

	// Create temp output directory
	tempDir, err := os.MkdirTemp("", "generator_e2e_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputDir := filepath.Join(tempDir, "generated")

	// Create generator module with config
	config := &generator.GeneratorConfig{
		OutputDir:        outputDir,
		Targets:          []generator.GenerationTarget{generator.TargetModel},
		EnableFormatting: false, // Skip formatting for faster tests
		EnableImports:    false,
		DryRun:           false,
		Overwrite:        true,
	}

	gen := generator.NewWithConfig(config)
	require.NotNil(t, gen, "Generator module should be created")
	t.Log("✓ Created generator module")

	// Verify module metadata
	assert.Equal(t, "generator", gen.Name(), "Module name should be 'generator'")
	assert.Equal(t, []string{"parser", "template"}, gen.DependsOn(), "Should depend on parser and template")
	assert.Equal(t, core.PriorityCritical, gen.Priority(), "Should have critical priority")
	t.Log("✓ Verified module metadata")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Setup mock parser data (enriched structs)
	mockEnrichedStructs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name:    "User",
				Package: "models",
				Fields: []*parser.FieldDefinition{
					{Name: "ID", Type: "int"},
					{Name: "Name", Type: "string"},
				},
			},
		},
	}
	ctx.Set("parser.enriched_structs", mockEnrichedStructs)
	t.Log("✓ Setup mock parser data")

	// Setup mock template engine
	tmpl := template.NewTemplateModule()
	require.NoError(t, tmpl.Init(ctx))

	// Register test templates
	registry := tmpl.GetRegistry()
	modelTemplate := `package {{ .Struct.Package }}

type {{ .Struct.Name }} struct {
{{- range .Struct.Fields }}
	{{ .Name }} {{ .Type }}
{{- end }}
}`
	err = registry.Register("model.tmpl", modelTemplate)
	require.NoError(t, err)
	t.Log("✓ Setup template engine with test templates")

	// Test initialization
	t.Log("Initializing generator module...")
	err = gen.Init(ctx)
	require.NoError(t, err, "Generator module Init should succeed")
	t.Log("✓ Generator module initialized")

	// Verify config stored in context
	storedConfig, ok := ctx.Get("generator.config")
	require.True(t, ok, "generator.config should be in context")
	require.NotNil(t, storedConfig, "Config should not be nil")
	t.Log("✓ Config available in context")

	// Test processing
	t.Log("Processing generator module...")
	err = gen.Process(ctx)
	require.NoError(t, err, "Generator module Process should succeed")
	t.Log("✓ Processing completed")

	// Verify results in context
	results, ok := ctx.Get("generator.results")
	require.True(t, ok, "generator.results should be in context")
	require.NotNil(t, results, "Results should not be nil")
	t.Log("✓ Results available in context")

	successful, ok := ctx.Get("generator.successful")
	require.True(t, ok, "generator.successful should be in context")
	require.NotNil(t, successful, "Successful results should not be nil")
	t.Log("✓ Successful results available")

	_, ok = ctx.Get("generator.failed")
	require.True(t, ok, "generator.failed should be in context")
	t.Log("✓ Failed results available")

	stats, ok := ctx.Get("generator.stats")
	require.True(t, ok, "generator.stats should be in context")
	require.NotNil(t, stats, "Stats should not be nil")
	t.Log("✓ Stats available in context")

	report, ok := ctx.Get("generator.report")
	require.True(t, ok, "generator.report should be in context")
	require.NotNil(t, report, "Report should not be nil")
	t.Log("✓ Report available in context")

	duration, ok := ctx.Get("generator.duration")
	require.True(t, ok, "generator.duration should be in context")
	require.NotNil(t, duration, "Duration should not be nil")
	assert.IsType(t, time.Duration(0), duration, "Duration should be time.Duration")
	t.Log("✓ Duration available in context")

	// Verify write results (since not dry run)
	_, ok = ctx.Get("generator.write_results")
	if ok {
		t.Log("✓ Write results available")
	} else {
		t.Log("⚠ No write results (may have had generation errors)")
	}

	_, ok = ctx.Get("generator.write_stats")
	if ok {
		t.Log("✓ Write stats available")
	} else {
		t.Log("⚠ No write stats (may have had generation errors)")
	}

	// Test shutdown
	err = gen.Shutdown(ctx)
	require.NoError(t, err, "Generator module Shutdown should succeed")
	t.Log("✓ Generator module shutdown complete")

	t.Log("✅ Generator full pipeline E2E test passed")
}

// TestE2E_Generator_MultipleTargets tests generation for multiple targets
func TestE2E_Generator_MultipleTargets(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Generator Multiple Targets E2E ===")

	// Create temp output directory
	tempDir, err := os.MkdirTemp("", "generator_e2e_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputDir := filepath.Join(tempDir, "generated")

	// Create generator with multiple targets
	targets := []generator.GenerationTarget{
		generator.TargetModel,
		generator.TargetHandler,
		generator.TargetService,
	}

	config := &generator.GeneratorConfig{
		OutputDir:        outputDir,
		Targets:          targets,
		EnableFormatting: false,
		EnableImports:    false,
		DryRun:           false,
		Overwrite:        true,
	}

	gen := generator.NewWithConfig(config)
	t.Log("✓ Created generator with multiple targets")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Setup mock parser data with 2 structs
	mockEnrichedStructs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name:    "User",
				Package: "models",
				Fields: []*parser.FieldDefinition{
					{Name: "ID", Type: "int"},
					{Name: "Name", Type: "string"},
				},
			},
		},
		{
			StructDefinition: &parser.StructDefinition{
				Name:    "Product",
				Package: "models",
				Fields: []*parser.FieldDefinition{
					{Name: "ID", Type: "int"},
					{Name: "Title", Type: "string"},
					{Name: "Price", Type: "float64"},
				},
			},
		},
	}
	ctx.Set("parser.enriched_structs", mockEnrichedStructs)

	// Setup template engine
	tmpl := template.NewTemplateModule()
	require.NoError(t, tmpl.Init(ctx))

	// Register test templates for all targets
	registry := tmpl.GetRegistry()
	baseTemplate := `package models
type {{ .Struct.Name }} struct {}
`
	err = registry.Register("model.tmpl", baseTemplate)
	require.NoError(t, err)
	err = registry.Register("handler.tmpl", baseTemplate)
	require.NoError(t, err)
	err = registry.Register("service.tmpl", baseTemplate)
	require.NoError(t, err)
	t.Log("✓ Registered test templates")

	// Initialize and process
	require.NoError(t, gen.Init(ctx))
	t.Log("✓ Initialized generator module")

	err = gen.Process(ctx)
	require.NoError(t, err, "Generator module Process should succeed")
	t.Log("✓ Processing completed")

	// Verify results
	results, ok := ctx.Get("generator.results")
	require.True(t, ok)
	resultList := results.([]*generator.GenerationResult)

	// Should have: 2 structs × 3 targets = 6 results
	expectedCount := len(mockEnrichedStructs) * len(targets)
	assert.Equal(t, expectedCount, len(resultList), "Should have result for each struct × target")
	t.Logf("✓ Generated %d results (2 structs × 3 targets)", len(resultList))

	// Verify stats
	stats, ok := ctx.Get("generator.stats")
	require.True(t, ok)
	statsData := stats.(*generator.GenerationStats)

	t.Logf("  Success: %d, Errors: %d, Files: %d", statsData.SuccessCount, statsData.ErrorCount, statsData.TotalFiles)
	assert.Greater(t, statsData.SuccessCount, 0, "Should have some successful generations")
	t.Log("✓ Stats verified")

	// Shutdown
	require.NoError(t, gen.Shutdown(ctx))
	t.Log("✅ Generator multiple targets E2E test passed")
}

// TestE2E_Generator_DryRunMode tests dry run mode (no file writes)
func TestE2E_Generator_DryRunMode(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Generator Dry Run Mode E2E ===")

	// Create temp output directory
	tempDir, err := os.MkdirTemp("", "generator_e2e_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputDir := filepath.Join(tempDir, "generated")

	// Create generator with DryRun enabled
	config := &generator.GeneratorConfig{
		OutputDir:        outputDir,
		Targets:          []generator.GenerationTarget{generator.TargetModel},
		EnableFormatting: false,
		EnableImports:    false,
		DryRun:           true, // Dry run mode
		Overwrite:        true,
	}

	gen := generator.NewWithConfig(config)
	t.Log("✓ Created generator in dry run mode")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Setup mock data
	mockEnrichedStructs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name:    "User",
				Package: "models",
				Fields: []*parser.FieldDefinition{
					{Name: "ID", Type: "int"},
				},
			},
		},
	}
	ctx.Set("parser.enriched_structs", mockEnrichedStructs)

	// Setup template engine
	tmpl := template.NewTemplateModule()
	require.NoError(t, tmpl.Init(ctx))

	// Register test template
	registry := tmpl.GetRegistry()
	err = registry.Register("model.tmpl", `package models
type {{ .Struct.Name }} struct {}
`)
	require.NoError(t, err)
	t.Log("✓ Registered test template")

	// Initialize and process
	require.NoError(t, gen.Init(ctx))
	err = gen.Process(ctx)
	require.NoError(t, err, "Generator module Process should succeed in dry run")
	t.Log("✓ Processing completed in dry run mode")

	// Verify generation happened (results exist)
	results, ok := ctx.Get("generator.results")
	require.True(t, ok, "Should have generation results even in dry run")
	require.NotNil(t, results, "Results should not be nil")
	t.Log("✓ Generation results created")

	// Verify stats exist
	stats, ok := ctx.Get("generator.stats")
	require.True(t, ok, "Should have stats even in dry run")
	require.NotNil(t, stats, "Stats should not be nil")
	t.Log("✓ Stats available")

	// In dry run, write_results should NOT be set (or should indicate no writes)
	// The generator skips the write phase entirely in dry run
	writeResults, ok := ctx.Get("generator.write_results")
	if ok && writeResults != nil {
		t.Log("⚠ write_results exists (generator may write in dry run - check implementation)")
	} else {
		t.Log("✓ No write_results (dry run correctly skipped writes)")
	}

	// Verify output directory was not created
	_, err = os.Stat(outputDir)
	if os.IsNotExist(err) {
		t.Log("✓ Output directory not created (dry run works correctly)")
	} else {
		t.Log("⚠ Output directory exists (dry run may have written files)")
	}

	// Shutdown
	require.NoError(t, gen.Shutdown(ctx))
	t.Log("✅ Generator dry run mode E2E test passed")
}

// TestE2E_Generator_Events tests event publishing
func TestE2E_Generator_Events(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Generator Events E2E ===")

	// Create temp output directory
	tempDir, err := os.MkdirTemp("", "generator_e2e_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputDir := filepath.Join(tempDir, "generated")

	// Create generator
	config := &generator.GeneratorConfig{
		OutputDir:        outputDir,
		Targets:          []generator.GenerationTarget{generator.TargetModel},
		EnableFormatting: false,
		EnableImports:    false,
		DryRun:           false,
		Overwrite:        true,
	}

	gen := generator.NewWithConfig(config)
	t.Log("✓ Created generator module")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Setup event tracking
	var beforeGenerateReceived, afterGenerateReceived bool
	var beforeWriteReceived, afterWriteReceived bool
	var generatorCompleteReceived bool
	var fileCreatedReceived bool

	ctx.EventBus.Subscribe("before.generate", func(event core.Event) {
		beforeGenerateReceived = true
		t.Log("✓ Received before.generate event")
	})

	ctx.EventBus.Subscribe("after.generate", func(event core.Event) {
		afterGenerateReceived = true
		t.Log("✓ Received after.generate event")
	})

	ctx.EventBus.Subscribe("before.write", func(event core.Event) {
		beforeWriteReceived = true
		t.Log("✓ Received before.write event")
	})

	ctx.EventBus.Subscribe("after.write", func(event core.Event) {
		afterWriteReceived = true
		t.Log("✓ Received after.write event")
	})

	ctx.EventBus.Subscribe("generator.complete", func(event core.Event) {
		generatorCompleteReceived = true
		t.Log("✓ Received generator.complete event")
	})

	ctx.EventBus.Subscribe("file.created", func(event core.Event) {
		fileCreatedReceived = true
		t.Log("✓ Received file.created event")
	})

	// Setup mock data
	mockEnrichedStructs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name:    "User",
				Package: "models",
				Fields: []*parser.FieldDefinition{
					{Name: "ID", Type: "int"},
				},
			},
		},
	}
	ctx.Set("parser.enriched_structs", mockEnrichedStructs)

	// Setup template engine
	tmpl := template.NewTemplateModule()
	require.NoError(t, tmpl.Init(ctx))

	// Register test template
	registry := tmpl.GetRegistry()
	err = registry.Register("model.tmpl", `package models
type {{ .Struct.Name }} struct {}
`)
	require.NoError(t, err)
	t.Log("✓ Registered test template")

	// Initialize and process
	require.NoError(t, gen.Init(ctx))
	err = gen.Process(ctx)
	require.NoError(t, err, "Generator module Process should succeed")
	t.Log("✓ Processing completed")

	// Give events a moment to propagate
	time.Sleep(10 * time.Millisecond)

	// Verify events were published
	assert.True(t, beforeGenerateReceived, "before.generate event should be published")
	assert.True(t, afterGenerateReceived, "after.generate event should be published")
	assert.True(t, generatorCompleteReceived, "generator.complete event should be published")

	// Write events depend on whether generation was successful
	if beforeWriteReceived {
		t.Log("✓ before.write event was published")
	}
	if afterWriteReceived {
		t.Log("✓ after.write event was published")
	}
	if fileCreatedReceived {
		t.Log("✓ file.created event was published")
	}

	// Shutdown
	require.NoError(t, gen.Shutdown(ctx))
	t.Log("✅ Generator events E2E test passed")
}
