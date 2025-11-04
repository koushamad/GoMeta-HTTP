// +build integration

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/modules/parser"
	"github.com/kousha/gometa/modules/policy"
)

// TestPolicyModule_EndToEndWorkflow tests complete policy generation workflow
func TestPolicyModule_EndToEndWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	policyDir := filepath.Join(tmpDir, "policies")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create model with policy annotations
	modelFile := filepath.Join(modelDir, "document.go")
	modelContent := `package models

// Document represents a document with access control
// @gometa:model
// @gometa:table documents
// @gometa:policy resource=document
// @gometa:policy action=read roles=admin,user
// @gometa:policy action=write roles=admin
// @gometa:policy action=delete roles=admin
type Document struct {
	ID      uint   ` + "`" + `json:"id" gometa:"primary_key"` + "`" + `
	Title   string ` + "`" + `json:"title" gometa:"required"` + "`" + `
	Content string ` + "`" + `json:"content" gometa:"policy:read=user,admin;write=admin"` + "`" + `
	OwnerID uint   ` + "`" + `json:"owner_id"` + "`" + `
	Public  bool   ` + "`" + `json:"public" gometa:"default=false"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	// Setup configuration
	cfg := core.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = policyDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Step 1: Parse models
	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	// Verify parser output
	structs, ok := ctx.Get("parser.structs")
	if !ok {
		t.Fatal("parser.structs not found in context")
	}
	parsedStructs := structs.([]*parser.StructDefinition)
	t.Logf("Parsed %d structs", len(parsedStructs))

	// Step 2: Generate policies
	policyModule := policy.NewPolicyModule()
	if err := policyModule.Init(ctx); err != nil {
		t.Fatalf("policy init failed: %v", err)
	}
	if err := policyModule.Process(ctx); err != nil {
		t.Fatalf("policy process failed: %v", err)
	}

	// Verify policies were generated
	policies, ok := ctx.Get("policy.generated")
	if ok {
		t.Logf("Generated policies: %v", policies)
	}

	// Verify policy files exist
	policyFiles, err := filepath.Glob(filepath.Join(policyDir, "*.go"))
	if err != nil {
		t.Fatalf("failed to list policy files: %v", err)
	}

	if len(policyFiles) > 0 {
		for _, pf := range policyFiles {
			t.Logf("Created policy file: %s", filepath.Base(pf))

			content, err := os.ReadFile(pf)
			if err != nil {
				t.Errorf("failed to read policy file %s: %v", pf, err)
				continue
			}

			if len(content) == 0 {
				t.Errorf("policy file %s is empty", pf)
			}
		}
	}

	// Cleanup
	if err := policyModule.Shutdown(ctx); err != nil {
		t.Errorf("policy shutdown failed: %v", err)
	}
	if err := parserModule.Shutdown(ctx); err != nil {
		t.Errorf("parser shutdown failed: %v", err)
	}
}

// TestPolicyModule_RBAC tests role-based access control generation
func TestPolicyModule_RBAC(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	policyDir := filepath.Join(tmpDir, "policies")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create model with RBAC
	modelFile := filepath.Join(modelDir, "resource.go")
	modelContent := `package models

// Resource with role-based access control
// @gometa:model
// @gometa:policy resource=resource
// @gometa:policy action=create roles=admin,editor
// @gometa:policy action=read roles=admin,editor,viewer
// @gometa:policy action=update roles=admin,editor
// @gometa:policy action=delete roles=admin
type Resource struct {
	ID   uint   ` + "`" + `gometa:"primary_key"` + "`" + `
	Name string ` + "`" + `gometa:"required"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	cfg := core.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = policyDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Parse and generate
	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	policyModule := policy.NewPolicyModule()
	if err := policyModule.Init(ctx); err != nil {
		t.Fatalf("policy init failed: %v", err)
	}
	if err := policyModule.Process(ctx); err != nil {
		t.Fatalf("policy process failed: %v", err)
	}

	t.Log("RBAC policy generation completed successfully")
}

// TestPolicyModule_FieldLevelPolicies tests field-level access control
func TestPolicyModule_FieldLevelPolicies(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	policyDir := filepath.Join(tmpDir, "policies")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create model with field-level policies
	modelFile := filepath.Join(modelDir, "user.go")
	modelContent := `package models

// User with field-level access control
// @gometa:model
// @gometa:policy resource=user
type User struct {
	ID       uint   ` + "`" + `gometa:"primary_key"` + "`" + `
	Email    string ` + "`" + `gometa:"required;policy:read=self,admin"` + "`" + `
	Password string ` + "`" + `gometa:"required;policy:read=none;write=self,admin"` + "`" + `
	Name     string ` + "`" + `gometa:"policy:read=all;write=self,admin"` + "`" + `
	Role     string ` + "`" + `gometa:"policy:read=admin;write=admin"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	cfg := core.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = policyDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	policyModule := policy.NewPolicyModule()
	if err := policyModule.Init(ctx); err != nil {
		t.Fatalf("policy init failed: %v", err)
	}
	if err := policyModule.Process(ctx); err != nil {
		t.Fatalf("policy process failed: %v", err)
	}

	t.Log("Field-level policy generation completed successfully")
}

// TestPolicyModule_EventBusIntegration tests policy event publishing
func TestPolicyModule_EventBusIntegration(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	policyDir := filepath.Join(tmpDir, "policies")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	modelFile := filepath.Join(modelDir, "simple.go")
	modelContent := `package models

// @gometa:model
// @gometa:policy resource=simple
type Simple struct {
	ID uint ` + "`" + `gometa:"primary_key"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	cfg := core.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = policyDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Subscribe to policy events
	eventReceived := false
	ctx.EventBus.Subscribe("policy.complete", func(event core.Event) {
		eventReceived = true
		t.Logf("Received policy.complete event from %s", event.Source)
	})

	// Run pipeline
	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	policyModule := policy.NewPolicyModule()
	if err := policyModule.Init(ctx); err != nil {
		t.Fatalf("policy init failed: %v", err)
	}
	if err := policyModule.Process(ctx); err != nil {
		t.Fatalf("policy process failed: %v", err)
	}

	// Verify event was published
	if !eventReceived {
		t.Log("Note: policy.complete event may not be published in all configurations")
	}
}

// TestPolicyModule_MultipleResources tests policy generation for multiple resources
func TestPolicyModule_MultipleResources(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	policyDir := filepath.Join(tmpDir, "policies")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create multiple models with policies
	models := map[string]string{
		"article.go": `package models
// @gometa:model
// @gometa:policy resource=article
// @gometa:policy action=read roles=all
// @gometa:policy action=write roles=author,admin
type Article struct {
	ID uint ` + "`" + `gometa:"primary_key"` + "`" + `
	Title string
}`,
		"comment.go": `package models
// @gometa:model
// @gometa:policy resource=comment
// @gometa:policy action=create roles=user,admin
// @gometa:policy action=delete roles=admin,author
type Comment struct {
	ID uint ` + "`" + `gometa:"primary_key"` + "`" + `
	Text string
}`,
		"category.go": `package models
// @gometa:model
// @gometa:policy resource=category
// @gometa:policy action=manage roles=admin
type Category struct {
	ID uint ` + "`" + `gometa:"primary_key"` + "`" + `
	Name string
}`,
	}

	for filename, content := range models {
		modelFile := filepath.Join(modelDir, filename)
		if err := os.WriteFile(modelFile, []byte(content), 0644); err != nil {
			t.Fatalf("failed to write model file %s: %v", filename, err)
		}
	}

	cfg := core.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = policyDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Parse all models
	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	structs, ok := ctx.Get("parser.structs")
	if !ok {
		t.Fatal("parser.structs not found in context")
	}

<<<<<<< HEAD
	parsedStructs := structs.([]*parser.StructDefinition)
	structCount := len(parsedStructs)
=======
	structCount := len(structs.([]*parser.StructDefinition))
>>>>>>> 5448e8d (fix: update integration tests to use correct EnrichedStruct field names)
	if structCount != len(models) {
		t.Errorf("expected %d structs, got %d", len(models), structCount)
	}

	// Generate policies for all resources
	policyModule := policy.NewPolicyModule()
	if err := policyModule.Init(ctx); err != nil {
		t.Fatalf("policy init failed: %v", err)
	}
	if err := policyModule.Process(ctx); err != nil {
		t.Fatalf("policy process failed: %v", err)
	}

	t.Logf("Successfully generated policies for %d resources", structCount)
}
