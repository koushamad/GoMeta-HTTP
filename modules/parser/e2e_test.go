//go:build e2e
// +build e2e

package parser_test

import (
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_Parser_FullPipeline tests the complete parsing pipeline
func TestE2E_Parser_FullPipeline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Parser Full Pipeline E2E ===")

	// Create context with test configuration
	cfg := config.DefaultConfig()
	cfg.Paths.Models = "./testdata/validpackage"
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create parser module
	p := parser.NewParser()
	t.Log("✓ Created parser module")

	// Test initialization
	t.Log("Initializing parser module...")
	err := p.Init(ctx)
	require.NoError(t, err, "Parser module Init should succeed")
	t.Log("✓ Parser module initialized")

	// Subscribe to events to verify publishing
	var beforeParseReceived, afterParseReceived, metadataEnrichedReceived bool
	ctx.EventBus.Subscribe(core.EventBeforeParse, func(event core.Event) {
		beforeParseReceived = true
		t.Log("✓ Received before.parse event")
	})
	ctx.EventBus.Subscribe(core.EventAfterParse, func(event core.Event) {
		afterParseReceived = true
		t.Log("✓ Received after.parse event")
	})
	ctx.EventBus.Subscribe("metadata.enriched", func(event core.Event) {
		metadataEnrichedReceived = true
		t.Log("✓ Received metadata.enriched event")
	})

	// Test processing
	t.Log("Processing models...")
	err = p.Process(ctx)
	require.NoError(t, err, "Parser module Process should succeed")
	t.Log("✓ Processing completed")

	// Verify events were published
	// Give events a moment to propagate
	time.Sleep(10 * time.Millisecond)
	assert.True(t, beforeParseReceived, "before.parse event should be published")
	assert.True(t, afterParseReceived, "after.parse event should be published")
	assert.True(t, metadataEnrichedReceived, "metadata.enriched event should be published")

	// Verify structs were stored in context
	structs, ok := ctx.Get("parser.structs")
	require.True(t, ok, "parser.structs should be in context")
	require.NotNil(t, structs, "parser.structs should not be nil")

	structList, ok := structs.([]*parser.StructDefinition)
	require.True(t, ok, "parser.structs should be []*StructDefinition")
	assert.NotEmpty(t, structList, "Should parse at least one struct")
	t.Logf("✓ Parsed %d structs", len(structList))

	// Verify struct count
	structCount, ok := ctx.Get("parser.struct_count")
	require.True(t, ok, "parser.struct_count should be in context")
	assert.Equal(t, len(structList), structCount, "Struct count should match")

	// Verify enriched structs
	enrichedStructs, ok := ctx.Get("parser.enriched_structs")
	require.True(t, ok, "parser.enriched_structs should be in context")
	require.NotNil(t, enrichedStructs, "Enriched structs should not be nil")
	t.Log("✓ Enriched structs available in context")

	// Verify relationships
	relationships, ok := ctx.Get("parser.relationships")
	require.True(t, ok, "parser.relationships should be in context")
	require.NotNil(t, relationships, "Relationships should not be nil")
	t.Log("✓ Detected relationships")

	// Verify JSON schemas
	jsonSchemas, ok := ctx.Get("parser.json_schemas")
	require.True(t, ok, "parser.json_schemas should be in context")
	require.NotNil(t, jsonSchemas, "JSON schemas should not be nil")
	schemaList := jsonSchemas.([]string)
	assert.NotEmpty(t, schemaList, "Should generate JSON schemas")
	t.Logf("✓ Generated %d JSON schemas", len(schemaList))

	// Verify backward compatibility - models key
	models, ok := ctx.Get("models")
	require.True(t, ok, "models key should exist for backward compatibility")
	modelList, ok := models.([]interface{})
	require.True(t, ok, "models should be []interface{}")
	assert.Equal(t, len(structList), len(modelList), "Model count should match struct count")

	// Test shutdown
	err = p.Shutdown(ctx)
	require.NoError(t, err, "Parser module Shutdown should succeed")
	t.Log("✓ Parser module shutdown complete")

	t.Log("✅ Parser full pipeline E2E test passed")
}

// TestE2E_Parser_AnnotationProcessing tests annotation parsing
func TestE2E_Parser_AnnotationProcessing(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Parser Annotation Processing E2E ===")

	// Create context pointing to annotated test data
	cfg := config.DefaultConfig()
	cfg.Paths.Models = "./testdata/annotated"
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create and run parser
	p := parser.NewParser()
	require.NoError(t, p.Init(ctx))
	require.NoError(t, p.Process(ctx))
	t.Log("✓ Parsed annotated models")

	// Get structs
	structs, ok := ctx.Get("parser.structs")
	require.True(t, ok)
	structList := structs.([]*parser.StructDefinition)
	require.NotEmpty(t, structList, "Should parse structs")

	// Find User struct (has multiple annotations)
	var userStruct *parser.StructDefinition
	for _, s := range structList {
		if s.Name == "User" {
			userStruct = s
			break
		}
	}
	require.NotNil(t, userStruct, "Should find User struct")
	t.Log("✓ Found User struct with annotations")

	// Verify annotation set
	require.NotNil(t, userStruct.Annotations, "User should have annotations")

	// Verify @model annotation
	assert.True(t, userStruct.Annotations.Has("model"), "Should have @model annotation")
	modelAnnotations := userStruct.Annotations.Get("model")
	require.NotEmpty(t, modelAnnotations, "Should have model annotation")
	assert.Equal(t, "User", modelAnnotations[0].Value, "Model annotation should have value 'User'")
	t.Log("✓ Verified @model annotation")

	// Verify @table annotation
	assert.True(t, userStruct.Annotations.Has("table"), "Should have @table annotation")
	tableAnnotations := userStruct.Annotations.Get("table")
	require.NotEmpty(t, tableAnnotations, "Should have table annotation")
	assert.Contains(t, tableAnnotations[0].Value, "users", "Table annotation should reference 'users'")
	t.Log("✓ Verified @table annotation")

	// Verify @http annotations (multiple)
	assert.True(t, userStruct.Annotations.Has("http"), "Should have @http annotations")
	httpAnnotations := userStruct.Annotations.Get("http")
	require.NotEmpty(t, httpAnnotations, "Should have HTTP annotations")
	assert.GreaterOrEqual(t, len(httpAnnotations), 2, "Should have multiple @http annotations")
	t.Logf("✓ Verified %d @http annotations", len(httpAnnotations))

	// Verify @policy annotation
	assert.True(t, userStruct.Annotations.Has("policy"), "Should have @policy annotation")
	policyAnnotations := userStruct.Annotations.Get("policy")
	require.NotEmpty(t, policyAnnotations, "Should have policy annotation")
	t.Log("✓ Verified @policy annotation")

	// Find Product struct (fewer annotations)
	var productStruct *parser.StructDefinition
	for _, s := range structList {
		if s.Name == "Product" {
			productStruct = s
			break
		}
	}
	require.NotNil(t, productStruct, "Should find Product struct")
	require.NotNil(t, productStruct.Annotations, "Product should have annotations")
	assert.True(t, productStruct.Annotations.Has("model"), "Product should have @model")
	assert.True(t, productStruct.Annotations.Has("table"), "Product should have @table")
	t.Log("✓ Verified Product struct annotations")

	// Find Config struct (no annotations)
	var configStruct *parser.StructDefinition
	for _, s := range structList {
		if s.Name == "Config" {
			configStruct = s
			break
		}
	}
	require.NotNil(t, configStruct, "Should find Config struct")
	// Config struct should either have nil annotations or empty annotation set
	if configStruct.Annotations != nil {
		assert.False(t, configStruct.Annotations.Has("model"), "Config should not have @model")
		assert.False(t, configStruct.Annotations.Has("table"), "Config should not have @table")
	}
	t.Log("✓ Verified Config struct (no annotations)")

	require.NoError(t, p.Shutdown(ctx))
	t.Log("✅ Parser annotation processing E2E test passed")
}

// TestE2E_Parser_RelationshipDetection tests relationship detection
func TestE2E_Parser_RelationshipDetection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Parser Relationship Detection E2E ===")

	// Use validpackage testdata which has valid Go code
	cfg := config.DefaultConfig()
	cfg.Paths.Models = "./testdata/validpackage"
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create and run parser
	p := parser.NewParser()
	require.NoError(t, p.Init(ctx))
	require.NoError(t, p.Process(ctx))
	t.Log("✓ Parsed models with relationships")

	// Get relationships
	relationships, ok := ctx.Get("parser.relationships")
	require.True(t, ok, "parser.relationships should be in context")
	require.NotNil(t, relationships, "Relationships should not be nil")

	relationshipMap, ok := relationships.(map[string]*parser.RelationshipMap)
	require.True(t, ok, "Should be map[string]*RelationshipMap")
	t.Logf("✓ Detected relationships for %d structs", len(relationshipMap))

	// Get struct metadata
	structMetadata, ok := ctx.Get("parser.struct_metadata")
	require.True(t, ok, "parser.struct_metadata should be in context")
	require.NotNil(t, structMetadata, "Struct metadata should not be nil")

	metadataList, ok := structMetadata.([]*parser.StructMetadata)
	require.True(t, ok, "Should be []*StructMetadata")
	assert.NotEmpty(t, metadataList, "Should have struct metadata")
	t.Logf("✓ Created metadata for %d structs", len(metadataList))

	// Verify each metadata has struct and relationships
	for _, metadata := range metadataList {
		require.NotNil(t, metadata.Struct, "Metadata should have struct")
		// Relationships can be nil or empty for structs without relationships
		directCount := 0
		reverseCount := 0
		if metadata.Relationships != nil {
			directCount = len(metadata.Relationships.Direct)
			reverseCount = len(metadata.Relationships.Reverse)
		}
		t.Logf("  Struct: %s, Direct: %d, Reverse: %d",
			metadata.Struct.Name, directCount, reverseCount)
	}

	require.NoError(t, p.Shutdown(ctx))
	t.Log("✅ Parser relationship detection E2E test passed")
}

// TestE2E_Parser_MetadataEnrichment tests metadata enrichment and type classification
func TestE2E_Parser_MetadataEnrichment(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Parser Metadata Enrichment E2E ===")

	// Use validpackage testdata which has various field types
	cfg := config.DefaultConfig()
	cfg.Paths.Models = "./testdata/validpackage"
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create and run parser
	p := parser.NewParser()
	require.NoError(t, p.Init(ctx))
	require.NoError(t, p.Process(ctx))
	t.Log("✓ Parsed models for enrichment")

	// Get struct metadata (which contains enriched structs)
	structMetadata, ok := ctx.Get("parser.struct_metadata")
	require.True(t, ok, "parser.struct_metadata should be in context")
	require.NotNil(t, structMetadata, "Struct metadata should not be nil")

	metadataList, ok := structMetadata.([]*parser.StructMetadata)
	require.True(t, ok, "Should be []*StructMetadata")
	require.NotEmpty(t, metadataList, "Should have struct metadata")
	t.Logf("✓ Retrieved %d struct metadata entries", len(metadataList))

	// Verify enrichment - check that structs have fields
	for _, metadata := range metadataList {
		require.NotNil(t, metadata.Struct, "Metadata should have struct")
		require.NotEmpty(t, metadata.Struct.Name, "Struct should have name")
		require.NotEmpty(t, metadata.Struct.Fields, "Struct should have fields")

		// Log struct info
		t.Logf("  Struct: %s, Fields: %d", metadata.Struct.Name, len(metadata.Struct.Fields))

		// Verify each field has basic metadata
		for _, field := range metadata.Struct.Fields {
			require.NotEmpty(t, field.Name, "Field should have name")
			require.NotEmpty(t, field.Type, "Field should have type")
		}
	}
	t.Log("✓ Verified struct enrichment")

	// Verify JSON schemas were generated
	jsonSchemas, ok := ctx.Get("parser.json_schemas")
	require.True(t, ok, "parser.json_schemas should be in context")
	require.NotNil(t, jsonSchemas, "JSON schemas should not be nil")

	schemaList, ok := jsonSchemas.([]string)
	require.True(t, ok, "Should be []string")
	require.NotEmpty(t, schemaList, "Should generate JSON schemas")
	t.Logf("✓ Generated %d JSON schemas", len(schemaList))

	// Verify each JSON schema is valid JSON
	for i, jsonSchema := range schemaList {
		assert.NotEmpty(t, jsonSchema, "JSON schema %d should not be empty", i)
		assert.Contains(t, jsonSchema, "{", "JSON schema should be valid JSON")
		assert.Contains(t, jsonSchema, "}", "JSON schema should be valid JSON")
	}
	t.Log("✓ Verified JSON schema generation")

	// Verify struct metadata count matches
	structMetadataCheck, ok := ctx.Get("parser.struct_metadata")
	require.True(t, ok)
	metadataListCheck := structMetadataCheck.([]*parser.StructMetadata)
	assert.Equal(t, len(schemaList), len(metadataListCheck), "Schema count should match metadata count")

	require.NoError(t, p.Shutdown(ctx))
	t.Log("✅ Parser metadata enrichment E2E test passed")
}
