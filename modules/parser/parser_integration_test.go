package parser

import (
	"log/slog"
	"os"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

// TestParserModuleIntegration tests the full parser module lifecycle
func TestParserModuleIntegration(t *testing.T) {
	// Create test configuration
	config := config.DefaultConfig()
	// Point to our test data
	config.Paths.Models = "testdata/validpackage"

	// Create logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Create context
	ctx := core.NewContext(config, logger)

	// Create parser module
	parser := NewParser()

	// Test Init
	if err := parser.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Test Process
	if err := parser.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify structs were stored in context
	structs, ok := ctx.Get("parser.structs")
	if !ok {
		t.Fatal("parser.structs not found in context")
	}

	structList, ok := structs.([]*StructDefinition)
	if !ok {
		t.Fatal("parser.structs is not []*StructDefinition")
	}

	if len(structList) != 2 {
		t.Fatalf("Expected 2 structs, got %d", len(structList))
	}

	// Verify backward compatibility - models key
	models, ok := ctx.Get("models")
	if !ok {
		t.Fatal("models not found in context")
	}

	modelList, ok := models.([]interface{})
	if !ok {
		t.Fatal("models is not []interface{}")
	}

	if len(modelList) != 2 {
		t.Fatalf("Expected 2 models, got %d", len(modelList))
	}

	// Test Shutdown
	if err := parser.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestParserModuleWithInvalidPath tests error handling with invalid path
func TestParserModuleWithInvalidPath(t *testing.T) {
	// Create test configuration with invalid path
	config := config.DefaultConfig()
	config.Paths.Models = "/nonexistent/path"

	// Create logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Create context
	ctx := core.NewContext(config, logger)

	// Create parser module
	parser := NewParser()

	// Init should succeed
	if err := parser.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Process should fail with invalid path
	if err := parser.Process(ctx); err == nil {
		t.Fatal("Expected error for invalid path")
	}
}
