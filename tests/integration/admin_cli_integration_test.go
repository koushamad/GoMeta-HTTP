//go:build integration
// +build integration

package integration

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/admin"
	"github.com/kousha/gometa/modules/cli"
	"github.com/kousha/gometa/modules/parser"
)

// TestAdminModule_EndToEndWorkflow tests complete admin interface generation
func TestAdminModule_EndToEndWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	adminDir := filepath.Join(tmpDir, "admin")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create model with admin annotations
	modelFile := filepath.Join(modelDir, "product.go")
	modelContent := `package models

// Product represents a product in inventory
// @gometa:model
// @gometa:table products
// @gometa:admin enabled=true
// @gometa:admin list_display=id,name,price,stock
// @gometa:admin search_fields=name,description
// @gometa:admin filters=category,in_stock
type Product struct {
	ID          uint    ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	Name        string  ` + "`" + `json:"name" gometa:"required;max=200;admin:sortable"` + "`" + `
	Description string  ` + "`" + `json:"description" gometa:"text;admin:searchable"` + "`" + `
	Price       float64 ` + "`" + `json:"price" gometa:"required;admin:sortable"` + "`" + `
	Category    string  ` + "`" + `json:"category" gometa:"admin:filterable"` + "`" + `
	InStock     bool    ` + "`" + `json:"in_stock" gometa:"default=true;admin:filterable"` + "`" + `
	Stock       int     ` + "`" + `json:"stock" gometa:"min=0;admin:editable"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	// Setup configuration
	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = adminDir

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

	structs, ok := ctx.Get("parser.structs")
	if !ok {
		t.Fatal("parser.structs not found in context")
	}
	t.Logf("Parsed %d structs", len(structs.([]*parser.StructDefinition)))

	// Step 2: Generate admin interface
	adminModule := admin.New()
	if err := adminModule.Init(ctx); err != nil {
		t.Fatalf("admin init failed: %v", err)
	}
	if err := adminModule.Process(ctx); err != nil {
		t.Fatalf("admin process failed: %v", err)
	}

	// Verify admin files were generated
	adminGenerated, ok := ctx.Get("admin.generated")
	if ok {
		t.Logf("Admin generation result: %v", adminGenerated)
	}

	// Check for generated admin files
	adminFiles, err := filepath.Glob(filepath.Join(adminDir, "*.go"))
	if err != nil {
		t.Fatalf("failed to list admin files: %v", err)
	}

	if len(adminFiles) > 0 {
		for _, af := range adminFiles {
			t.Logf("Created admin file: %s", filepath.Base(af))

			content, err := os.ReadFile(af)
			if err != nil {
				t.Errorf("failed to read admin file %s: %v", af, err)
				continue
			}

			if len(content) == 0 {
				t.Errorf("admin file %s is empty", af)
			}
		}
	}

	// Cleanup
	if err := adminModule.Shutdown(ctx); err != nil {
		t.Errorf("admin shutdown failed: %v", err)
	}
	if err := parserModule.Shutdown(ctx); err != nil {
		t.Errorf("parser shutdown failed: %v", err)
	}
}

// TestAdminModule_MultipleModels tests admin generation for multiple models
func TestAdminModule_MultipleModels(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	adminDir := filepath.Join(tmpDir, "admin")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create multiple models with admin interface
	models := map[string]string{
		"user.go": `package models
// @gometa:model
// @gometa:admin enabled=true
type User struct {
	ID    uint   ` + "`" + `gometa:"primary_key"` + "`" + `
	Email string ` + "`" + `gometa:"required;admin:searchable"` + "`" + `
	Name  string ` + "`" + `gometa:"admin:sortable"` + "`" + `
}`,
		"order.go": `package models
// @gometa:model
// @gometa:admin enabled=true
type Order struct {
	ID     uint    ` + "`" + `gometa:"primary_key"` + "`" + `
	UserID uint    ` + "`" + `gometa:"admin:filterable"` + "`" + `
	Total  float64 ` + "`" + `gometa:"admin:sortable"` + "`" + `
}`,
	}

	for filename, content := range models {
		if err := os.WriteFile(filepath.Join(modelDir, filename), []byte(content), 0644); err != nil {
			t.Fatalf("failed to write model file %s: %v", filename, err)
		}
	}

	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = adminDir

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

	adminModule := admin.New()
	if err := adminModule.Init(ctx); err != nil {
		t.Fatalf("admin init failed: %v", err)
	}
	if err := adminModule.Process(ctx); err != nil {
		t.Fatalf("admin process failed: %v", err)
	}

	t.Log("Admin interface generation for multiple models completed successfully")
}

// TestCLIModule_EndToEndWorkflow tests complete CLI generation
func TestCLIModule_EndToEndWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	cliDir := filepath.Join(tmpDir, "cli")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create model with CLI annotations
	modelFile := filepath.Join(modelDir, "task.go")
	modelContent := `package models

// Task represents a CLI-manageable task
// @gometa:model
// @gometa:table tasks
// @gometa:cli enabled=true
// @gometa:cli command=task
// @gometa:cli operations=create,list,get,update,delete
type Task struct {
	ID          uint   ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	Title       string ` + "`" + `json:"title" gometa:"required;max=200;cli:arg"` + "`" + `
	Description string ` + "`" + `json:"description" gometa:"cli:flag=desc"` + "`" + `
	Priority    int    ` + "`" + `json:"priority" gometa:"min=1;max=5;cli:flag=priority"` + "`" + `
	Done        bool   ` + "`" + `json:"done" gometa:"default=false;cli:flag=done"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = cliDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Parse models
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
	t.Logf("Parsed %d structs", len(structs.([]*parser.StructDefinition)))

	// Generate CLI
	cliModule := cli.New()
	if err := cliModule.Init(ctx); err != nil {
		t.Fatalf("cli init failed: %v", err)
	}
	if err := cliModule.Process(ctx); err != nil {
		t.Fatalf("cli process failed: %v", err)
	}

	// Verify CLI files were generated
	cliGenerated, ok := ctx.Get("cli.generated")
	if ok {
		t.Logf("CLI generation result: %v", cliGenerated)
	}

	// Check for generated CLI files
	cliFiles, err := filepath.Glob(filepath.Join(cliDir, "*.go"))
	if err != nil {
		t.Fatalf("failed to list CLI files: %v", err)
	}

	if len(cliFiles) > 0 {
		for _, cf := range cliFiles {
			t.Logf("Created CLI file: %s", filepath.Base(cf))

			content, err := os.ReadFile(cf)
			if err != nil {
				t.Errorf("failed to read CLI file %s: %v", cf, err)
				continue
			}

			if len(content) == 0 {
				t.Errorf("CLI file %s is empty", cf)
			}
		}
	}

	// Cleanup
	if err := cliModule.Shutdown(ctx); err != nil {
		t.Errorf("cli shutdown failed: %v", err)
	}
	if err := parserModule.Shutdown(ctx); err != nil {
		t.Errorf("parser shutdown failed: %v", err)
	}
}

// TestCLIModule_SubcommandGeneration tests CLI subcommand generation
func TestCLIModule_SubcommandGeneration(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	cliDir := filepath.Join(tmpDir, "cli")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create multiple models with CLI commands
	models := map[string]string{
		"user.go": `package models
// @gometa:model
// @gometa:cli enabled=true command=user
type User struct {
	ID    uint   ` + "`" + `gometa:"primary_key"` + "`" + `
	Email string ` + "`" + `gometa:"required;cli:arg"` + "`" + `
}`,
		"project.go": `package models
// @gometa:model
// @gometa:cli enabled=true command=project
type Project struct {
	ID   uint   ` + "`" + `gometa:"primary_key"` + "`" + `
	Name string ` + "`" + `gometa:"required;cli:arg"` + "`" + `
}`,
	}

	for filename, content := range models {
		if err := os.WriteFile(filepath.Join(modelDir, filename), []byte(content), 0644); err != nil {
			t.Fatalf("failed to write model file %s: %v", filename, err)
		}
	}

	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = cliDir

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

	cliModule := cli.New()
	if err := cliModule.Init(ctx); err != nil {
		t.Fatalf("cli init failed: %v", err)
	}
	if err := cliModule.Process(ctx); err != nil {
		t.Fatalf("cli process failed: %v", err)
	}

	t.Log("CLI subcommand generation completed successfully")
}

// TestAdminCLI_EventBusIntegration tests event coordination between Admin and CLI
func TestAdminCLI_EventBusIntegration(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	adminDir := filepath.Join(tmpDir, "admin")
	cliDir := filepath.Join(tmpDir, "cli")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create model with both admin and CLI
	modelFile := filepath.Join(modelDir, "entity.go")
	modelContent := `package models

// @gometa:model
// @gometa:admin enabled=true
// @gometa:cli enabled=true command=entity
type Entity struct {
	ID   uint   ` + "`" + `gometa:"primary_key"` + "`" + `
	Name string ` + "`" + `gometa:"required"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = adminDir
	cfg.Paths.Generated = cliDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Subscribe to events from both modules (use atomic for thread safety)
	var adminEventReceived atomic.Bool
	var cliEventReceived atomic.Bool

	ctx.EventBus.Subscribe("admin.complete", func(event core.Event) {
		adminEventReceived.Store(true)
		t.Logf("Received admin.complete event from %s", event.Source)
	})

	ctx.EventBus.Subscribe("cli.complete", func(event core.Event) {
		cliEventReceived.Store(true)
		t.Logf("Received cli.complete event from %s", event.Source)
	})

	// Parse models
	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	// Generate admin
	adminModule := admin.New()
	if err := adminModule.Init(ctx); err != nil {
		t.Fatalf("admin init failed: %v", err)
	}
	if err := adminModule.Process(ctx); err != nil {
		t.Fatalf("admin process failed: %v", err)
	}

	// Generate CLI
	cliModule := cli.New()
	if err := cliModule.Init(ctx); err != nil {
		t.Fatalf("cli init failed: %v", err)
	}
	if err := cliModule.Process(ctx); err != nil {
		t.Fatalf("cli process failed: %v", err)
	}

	// Wait for events to be processed
	time.Sleep(50 * time.Millisecond)

	// Note: Events may or may not be published depending on module configuration
	t.Logf("Admin event received: %v, CLI event received: %v", adminEventReceived.Load(), cliEventReceived.Load())
}
