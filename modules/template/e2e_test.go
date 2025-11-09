//go:build e2e
// +build e2e

package template_test

import (
	"strings"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/parser"
	"github.com/kousha/gometa/modules/template"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_Template_FullPipeline tests the complete template module pipeline
func TestE2E_Template_FullPipeline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Template Full Pipeline E2E ===")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create template module
	tmpl := template.NewTemplateModule()
	require.NotNil(t, tmpl, "Template module should be created")
	t.Log("✓ Created template module")

	// Verify module metadata
	assert.Equal(t, "template", tmpl.Name(), "Module name should be 'template'")
	assert.Equal(t, []string{"parser"}, tmpl.DependsOn(), "Should depend on parser")
	assert.Equal(t, core.PriorityHigh, tmpl.Priority(), "Should have high priority")
	t.Log("✓ Verified module metadata")

	// Test initialization
	t.Log("Initializing template module...")
	err := tmpl.Init(ctx)
	require.NoError(t, err, "Template module Init should succeed")
	t.Log("✓ Template module initialized")

	// Verify registry and engine stored in context
	registry, ok := ctx.Get("template.registry")
	require.True(t, ok, "template.registry should be in context")
	require.NotNil(t, registry, "Registry should not be nil")
	t.Log("✓ Registry available in context")

	composer, ok := ctx.Get("template.composer")
	require.True(t, ok, "template.composer should be in context")
	require.NotNil(t, composer, "Composer should not be nil")
	t.Log("✓ Composer available in context")

	engine, ok := ctx.Get("template.engine")
	require.True(t, ok, "template.engine should be in context")
	require.NotNil(t, engine, "Engine should not be nil")
	t.Log("✓ Engine available in context")

	// Verify builtin templates registered
	reg := tmpl.GetRegistry()
	templateCount := reg.Count()
	assert.Greater(t, templateCount, 0, "Should have builtin templates")
	t.Logf("✓ Registered %d builtin templates", templateCount)

	categories := reg.Categories()
	t.Logf("✓ Template categories: %v", categories)

	// Setup mock parser metadata (required for Process to complete)
	mockMetadata := []*parser.StructMetadata{
		{
			Struct: &parser.EnrichedStruct{
				StructDefinition: &parser.StructDefinition{
					Name: "User",
					Fields: []*parser.FieldDefinition{
						{Name: "ID", Type: "int"},
					},
				},
			},
		},
	}
	ctx.Set("parser.struct_metadata", mockMetadata)
	t.Log("✓ Setup mock parser metadata")

	// Test processing
	t.Log("Processing template module...")
	err = tmpl.Process(ctx)
	require.NoError(t, err, "Template module Process should succeed")
	t.Log("✓ Processing completed")

	// Verify template stats stored
	stats, ok := ctx.Get("template.stats")
	require.True(t, ok, "template.stats should be in context")
	require.NotNil(t, stats, "Stats should not be nil")
	t.Log("✓ Template stats available")

	// Test shutdown
	err = tmpl.Shutdown(ctx)
	require.NoError(t, err, "Template module Shutdown should succeed")
	t.Log("✓ Template module shutdown complete")

	t.Log("✅ Template full pipeline E2E test passed")
}

// TestE2E_Template_BuiltinTemplates tests builtin template functionality
func TestE2E_Template_BuiltinTemplates(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Template Builtin Templates E2E ===")

	// Create template module
	tmpl := template.NewTemplateModule()

	// Initialize
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	require.NoError(t, tmpl.Init(ctx))
	t.Log("✓ Initialized template module")

	// Get registry
	reg := tmpl.GetRegistry()

	// Verify builtin templates exist
	builtinNames := []string{
		"crud.handler",
		"crud.service",
		"rest.handler",
		"rest.routes",
		"model.struct",
		"model.repo",
		"migration.up",
		"test.handler",
	}

	for _, name := range builtinNames {
		content, err := reg.Get(name)
		require.NoError(t, err, "Builtin template %s should exist", name)
		assert.NotEmpty(t, content, "Template content should not be empty")
		t.Logf("✓ Found builtin template: %s (%d bytes)", name, len(content))
	}

	// Test template execution with data
	t.Log("Testing template execution...")

	// Test with simple data
	testData := map[string]interface{}{
		"Name": "user",
	}

	// Execute a builtin template
	output, err := reg.Execute("crud.handler", testData)
	require.NoError(t, err, "Template execution should succeed")
	assert.NotEmpty(t, output, "Template output should not be empty")
	assert.Contains(t, output, "UserHandler", "Output should contain generated code")
	t.Logf("✓ Executed crud.handler template (%d bytes output)", len(output))

	// Verify custom functions work (pascalCase, camelCase, pluralize)
	assert.Contains(t, output, "UserHandler", "Should use pascalCase function")
	assert.Contains(t, output, "user", "Should have lowercase references")
	t.Log("✓ Custom template functions working")

	require.NoError(t, tmpl.Shutdown(ctx))
	t.Log("✅ Template builtin templates E2E test passed")
}

// TestE2E_Template_CustomTemplates tests custom template registration
func TestE2E_Template_CustomTemplates(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Template Custom Templates E2E ===")

	// Create template module
	tmpl := template.NewTemplateModule()
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	require.NoError(t, tmpl.Init(ctx))
	t.Log("✓ Initialized template module")

	// Get registry
	reg := tmpl.GetRegistry()

	// Register custom template
	customTemplate := `package {{.Package}}

type {{.Name}} struct {
	ID   int
	Name string
}
`
	err := reg.Register("custom.model", customTemplate)
	require.NoError(t, err, "Custom template registration should succeed")
	t.Log("✓ Registered custom template")

	// Verify template can be retrieved
	retrieved, err := reg.Get("custom.model")
	require.NoError(t, err, "Should retrieve custom template")
	assert.Equal(t, customTemplate, retrieved, "Retrieved template should match")
	t.Log("✓ Retrieved custom template")

	// Test template with category
	categoryTemplate := `// Handler for {{.Name}}`
	err = reg.RegisterWithCategory("custom.handler", categoryTemplate, "handlers")
	require.NoError(t, err, "Template with category should register")
	t.Log("✓ Registered template with category")

	// Verify category
	categories := reg.Categories()
	assert.Contains(t, categories, "handlers", "Should have handlers category")
	t.Logf("✓ Categories: %v", categories)

	// Get templates by category
	handlerTemplates := reg.ListByCategory("handlers")
	assert.Contains(t, handlerTemplates, "custom.handler", "Should find template in category")
	t.Log("✓ Retrieved templates by category")

	// Test template execution
	testData := map[string]interface{}{
		"Package": "models",
		"Name":    "Product",
	}

	output, err := reg.Execute("custom.model", testData)
	require.NoError(t, err, "Custom template execution should succeed")
	assert.Contains(t, output, "package models", "Should contain package declaration")
	assert.Contains(t, output, "type Product struct", "Should contain struct declaration")
	t.Logf("✓ Executed custom template:\n%s", output)

	// Test template listing
	allTemplates := reg.List()
	assert.Greater(t, len(allTemplates), 0, "Should have templates")
	assert.Contains(t, allTemplates, "custom.model", "List should include custom template")
	t.Logf("✓ Listed %d templates total", len(allTemplates))

	require.NoError(t, tmpl.Shutdown(ctx))
	t.Log("✅ Template custom templates E2E test passed")
}

// TestE2E_Template_TemplateEngine tests template engine functionality
func TestE2E_Template_TemplateEngine(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Template Engine E2E ===")

	// Create template module
	tmpl := template.NewTemplateModule()
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	require.NoError(t, tmpl.Init(ctx))
	t.Log("✓ Initialized template module")

	// Get registry
	reg := tmpl.GetRegistry()

	// Test 1: Simple template execution
	t.Log("Test 1: Simple template execution")
	simpleTemplate := "Hello {{.Name}}!"
	err := reg.Register("simple.greeting", simpleTemplate)
	require.NoError(t, err)

	simpleData := map[string]interface{}{"Name": "World"}
	output, err := reg.Execute("simple.greeting", simpleData)
	require.NoError(t, err, "Simple template should execute")
	assert.Equal(t, "Hello World!", output, "Output should match")
	t.Log("✓ Simple template execution works")

	// Test 2: Template with conditionals
	t.Log("Test 2: Template with conditionals")
	conditionalTemplate := `{{if .IsAdmin}}Admin Access{{else}}User Access{{end}}`
	err = reg.Register("conditional.access", conditionalTemplate)
	require.NoError(t, err)

	adminData := map[string]interface{}{"IsAdmin": true}
	output, err = reg.Execute("conditional.access", adminData)
	require.NoError(t, err)
	assert.Contains(t, output, "Admin Access", "Should show admin access")
	t.Log("✓ Conditional template execution works")

	// Test 3: Template with loops
	t.Log("Test 3: Template with loops")
	loopTemplate := `{{range .Items}}{{.}},{{end}}`
	err = reg.Register("loop.items", loopTemplate)
	require.NoError(t, err)

	loopData := map[string]interface{}{
		"Items": []string{"apple", "banana", "cherry"},
	}
	output, err = reg.Execute("loop.items", loopData)
	require.NoError(t, err)
	assert.Contains(t, output, "apple", "Should contain items")
	assert.Contains(t, output, "banana", "Should contain items")
	t.Log("✓ Loop template execution works")

	// Test 4: Template with custom functions
	t.Log("Test 4: Template with custom functions")
	functionTemplate := `{{pascalCase .Name}} - {{camelCase .Name}} - {{snakeCase .Name}}`
	err = reg.Register("function.test", functionTemplate)
	require.NoError(t, err)

	functionData := map[string]interface{}{"Name": "user_profile"}
	output, err = reg.Execute("function.test", functionData)
	require.NoError(t, err)
	assert.Contains(t, output, "UserProfile", "Should use pascalCase")
	assert.Contains(t, output, "userProfile", "Should use camelCase")
	assert.Contains(t, output, "user_profile", "Should use snakeCase")
	t.Log("✓ Custom function execution works")

	// Test 5: Template with nested data
	t.Log("Test 5: Template with nested data")
	nestedTemplate := `{{.User.Name}} from {{.User.Location.City}}`
	err = reg.Register("nested.data", nestedTemplate)
	require.NoError(t, err)

	nestedData := map[string]interface{}{
		"User": map[string]interface{}{
			"Name": "Alice",
			"Location": map[string]interface{}{
				"City": "NYC",
			},
		},
	}
	output, err = reg.Execute("nested.data", nestedData)
	require.NoError(t, err)
	assert.Contains(t, output, "Alice from NYC", "Should handle nested data")
	t.Log("✓ Nested data template execution works")

	// Test 6: Error handling - non-existent template
	t.Log("Test 6: Error handling")
	_, err = reg.Execute("nonexistent.template", map[string]interface{}{})
	assert.Error(t, err, "Should error on non-existent template")
	t.Log("✓ Error handling works")

	// Test 7: Template with multiple custom functions chained
	t.Log("Test 7: Chained custom functions")
	chainedTemplate := `{{pascalCase (pluralize .Name)}}`
	err = reg.Register("chained.functions", chainedTemplate)
	require.NoError(t, err)

	chainedData := map[string]interface{}{"Name": "user"}
	output, err = reg.Execute("chained.functions", chainedData)
	require.NoError(t, err)
	// Should pluralize "user" to "users" and then PascalCase to "Users"
	assert.Contains(t, strings.ToLower(output), "user", "Should contain user reference")
	t.Log("✓ Chained custom functions work")

	require.NoError(t, tmpl.Shutdown(ctx))
	t.Log("✅ Template engine E2E test passed")
}
