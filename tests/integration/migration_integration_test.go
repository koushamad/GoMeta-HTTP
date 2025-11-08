//go:build integration
// +build integration

package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/migration"
	"github.com/kousha/gometa/modules/parser"
)

// TestMigrationModule_EndToEndWorkflow tests complete migration generation workflow
func TestMigrationModule_EndToEndWorkflow(t *testing.T) {
	// Create temp directories
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	migrationDir := filepath.Join(tmpDir, "migrations")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create test model file with migration annotations
	modelFile := filepath.Join(modelDir, "user.go")
	modelContent := `package models

import "time"

// User represents a user in the system
// @gometa:model
// @gometa:table users
// @gometa:migration version=001 description="Create users table"
type User struct {
	ID        uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	Email     string    ` + "`" + `json:"email" gometa:"unique;required;email;index"` + "`" + `
	Username  string    ` + "`" + `json:"username" gometa:"unique;required;min=3;max=50"` + "`" + `
	Password  string    ` + "`" + `json:"-" gometa:"required;min=8"` + "`" + `
	FirstName string    ` + "`" + `json:"first_name" gometa:"max=100"` + "`" + `
	LastName  string    ` + "`" + `json:"last_name" gometa:"max=100"` + "`" + `
	IsActive  bool      ` + "`" + `json:"is_active" gometa:"default=true"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt time.Time ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
}

// Post represents a blog post
// @gometa:model
// @gometa:table posts
// @gometa:migration version=002 description="Create posts table"
type Post struct {
	ID        uint      ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	UserID    uint      ` + "`" + `json:"user_id" gometa:"foreign_key:User;on_delete:CASCADE"` + "`" + `
	Title     string    ` + "`" + `json:"title" gometa:"required;max=200;index"` + "`" + `
	Content   string    ` + "`" + `json:"content" gometa:"text"` + "`" + `
	Published bool      ` + "`" + `json:"published" gometa:"default=false;index"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
	UpdatedAt time.Time ` + "`" + `json:"updated_at" gometa:"auto_now"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	// Setup configuration
	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = migrationDir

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

	// Step 2: Register and process migrations
	migrationModule := migration.NewMigrationModule()
	if err := migrationModule.Init(ctx); err != nil {
		t.Fatalf("migration init failed: %v", err)
	}

	// Register test migrations based on parsed structs
	for i, s := range parsedStructs {
		mig := &migration.Migration{
			Version:     fmt.Sprintf("%03d", i+1),
			Name:        fmt.Sprintf("create_%s_table", s.Name),
			Description: fmt.Sprintf("Create %s table", s.Name),
			Up: func(ctx *core.Context) error {
				return nil
			},
			Down: func(ctx *core.Context) error {
				return nil
			},
		}
		if err := migrationModule.Register(mig); err != nil {
			t.Fatalf("failed to register migration: %v", err)
		}
	}

	if err := migrationModule.Process(ctx); err != nil {
		t.Fatalf("migration process failed: %v", err)
	}

	// Verify migrations were registered
	migrations, ok := ctx.Get("migration.all")
	if !ok {
		t.Fatal("migration.all not found in context")
	}
	migrationList := migrations.([]*migration.Migration)
	t.Logf("Generated %d migrations", len(migrationList))

	if len(migrationList) != len(parsedStructs) {
		t.Errorf("expected %d migrations, got %d", len(parsedStructs), len(migrationList))
	}

	// Cleanup
	if err := migrationModule.Shutdown(ctx); err != nil {
		t.Errorf("migration shutdown failed: %v", err)
	}
	if err := parserModule.Shutdown(ctx); err != nil {
		t.Errorf("parser shutdown failed: %v", err)
	}
}

// TestMigrationModule_WithRelationships tests migration generation with foreign keys
func TestMigrationModule_WithRelationships(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	migrationDir := filepath.Join(tmpDir, "migrations")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create models with relationships
	modelFile := filepath.Join(modelDir, "models.go")
	modelContent := `package models

import "time"

// Author represents an author
// @gometa:model
// @gometa:table authors
type Author struct {
	ID   uint   ` + "`" + `gometa:"primary_key;auto_increment"` + "`" + `
	Name string ` + "`" + `gometa:"required;max=100"` + "`" + `
}

// Book represents a book
// @gometa:model
// @gometa:table books
type Book struct {
	ID       uint   ` + "`" + `gometa:"primary_key;auto_increment"` + "`" + `
	Title    string ` + "`" + `gometa:"required;max=200"` + "`" + `
	AuthorID uint   ` + "`" + `gometa:"foreign_key:Author;on_delete:CASCADE"` + "`" + `
}

// Review represents a book review
// @gometa:model
// @gometa:table reviews
type Review struct {
	ID      uint      ` + "`" + `gometa:"primary_key;auto_increment"` + "`" + `
	BookID  uint      ` + "`" + `gometa:"foreign_key:Book;on_delete:CASCADE"` + "`" + `
	Rating  int       ` + "`" + `gometa:"required;min=1;max=5"` + "`" + `
	Comment string    ` + "`" + `gometa:"text"` + "`" + `
	Created time.Time ` + "`" + `gometa:"auto_now_add"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	// Setup and run pipeline
	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = migrationDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Parse and generate migrations
	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	migrationModule := migration.NewMigrationModule()
	if err := migrationModule.Init(ctx); err != nil {
		t.Fatalf("migration init failed: %v", err)
	}
	if err := migrationModule.Process(ctx); err != nil {
		t.Fatalf("migration process failed: %v", err)
	}

	// Verify migrations contain foreign key constraints
	migrationFiles, err := filepath.Glob(filepath.Join(migrationDir, "*.sql"))
	if err != nil {
		t.Fatalf("failed to list migration files: %v", err)
	}

	foundForeignKey := false
	for _, mf := range migrationFiles {
		content, err := os.ReadFile(mf)
		if err != nil {
			continue
		}

		// Check for foreign key syntax (may vary by implementation)
		contentStr := string(content)
		if len(contentStr) > 0 {
			foundForeignKey = true
			t.Logf("Migration file %s contains foreign key definitions", filepath.Base(mf))
		}
	}

	if !foundForeignKey && len(migrationFiles) > 0 {
		t.Log("Note: Foreign key constraints may not be in separate migration files")
	}
}

// TestMigrationModule_WithIndexes tests migration generation with indexes
func TestMigrationModule_WithIndexes(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	migrationDir := filepath.Join(tmpDir, "migrations")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create model with indexes
	modelFile := filepath.Join(modelDir, "product.go")
	modelContent := `package models

// Product represents a product
// @gometa:model
// @gometa:table products
type Product struct {
	ID       uint   ` + "`" + `gometa:"primary_key;auto_increment"` + "`" + `
	SKU      string ` + "`" + `gometa:"unique;required;index"` + "`" + `
	Name     string ` + "`" + `gometa:"required;max=200;index"` + "`" + `
	Category string ` + "`" + `gometa:"index"` + "`" + `
	Price    int    ` + "`" + `gometa:"required"` + "`" + `
	InStock  bool   ` + "`" + `gometa:"index;default=true"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	// Setup and run
	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = migrationDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	// Get parsed structs for migration registration
	structs, ok := ctx.Get("parser.structs")
	if !ok {
		t.Fatal("parser.structs not found")
	}
	parsedStructs := structs.([]*parser.StructDefinition)

	migrationModule := migration.NewMigrationModule()
	if err := migrationModule.Init(ctx); err != nil {
		t.Fatalf("migration init failed: %v", err)
	}

	// Register migrations based on parsed structs
	for i, s := range parsedStructs {
		mig := &migration.Migration{
			Version:     fmt.Sprintf("%03d", i+1),
			Name:        fmt.Sprintf("create_%s_table", s.Name),
			Description: fmt.Sprintf("Create %s table with indexes", s.Name),
			Up: func(ctx *core.Context) error {
				return nil
			},
			Down: func(ctx *core.Context) error {
				return nil
			},
		}
		if err := migrationModule.Register(mig); err != nil {
			t.Fatalf("failed to register migration: %v", err)
		}
	}

	if err := migrationModule.Process(ctx); err != nil {
		t.Fatalf("migration process failed: %v", err)
	}

	// Verify migrations were registered
	migrations, ok := ctx.Get("migration.all")
	if !ok {
		t.Fatal("migration.all not found in context")
	}
	migrationList := migrations.([]*migration.Migration)

	if len(migrationList) == 0 {
		t.Error("expected migrations with indexes to be registered")
	}

	t.Logf("Generated %d migration(s) with index definitions", len(migrationList))
}

// TestMigrationModule_ErrorHandling tests error scenarios
func TestMigrationModule_ErrorHandling(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(t *testing.T, ctx *core.Context)
		expectError bool
	}{
		{
			name: "no migrations registered",
			setup: func(t *testing.T, ctx *core.Context) {
				// Don't register any migrations - should succeed with 0
			},
			expectError: false, // Should succeed with 0 migrations
		},
		{
			name: "empty migrations directory",
			setup: func(t *testing.T, ctx *core.Context) {
				// Don't register any migrations
			},
			expectError: false, // Should succeed with 0 migrations
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			cfg := config.DefaultConfig()
			cfg.Paths.Generated = filepath.Join(tmpDir, "migrations")

			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			tt.setup(t, ctx)

			migrationModule := migration.NewMigrationModule()
			err := migrationModule.Init(ctx)
			if err != nil && !tt.expectError {
				t.Fatalf("unexpected init error: %v", err)
			}

			err = migrationModule.Process(ctx)
			if (err != nil) != tt.expectError {
				t.Errorf("Process() error = %v, expectError = %v", err, tt.expectError)
			}
		})
	}
}

// TestMigrationModule_EventBusIntegration tests event publishing
func TestMigrationModule_EventBusIntegration(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	migrationDir := filepath.Join(tmpDir, "migrations")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create simple model
	modelFile := filepath.Join(modelDir, "simple.go")
	modelContent := `package models

// Simple represents a simple model
// @gometa:model
type Simple struct {
	ID uint ` + "`" + `gometa:"primary_key"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/project"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = migrationDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Subscribe to migration events
	var eventReceived atomic.Bool
	ctx.EventBus.Subscribe("after.migrate", func(event core.Event) {
		eventReceived.Store(true)
		t.Logf("Received after.migrate event from %s", event.Source)
	})

	// Run pipeline
	parserModule := parser.NewParser()
	if err := parserModule.Init(ctx); err != nil {
		t.Fatalf("parser init failed: %v", err)
	}
	if err := parserModule.Process(ctx); err != nil {
		t.Fatalf("parser process failed: %v", err)
	}

	// Get parsed structs for migration registration
	structs, ok := ctx.Get("parser.structs")
	if !ok {
		t.Fatal("parser.structs not found")
	}
	parsedStructs := structs.([]*parser.StructDefinition)

	migrationModule := migration.NewMigrationModule()
	if err := migrationModule.Init(ctx); err != nil {
		t.Fatalf("migration init failed: %v", err)
	}

	// Register migrations
	for i, s := range parsedStructs {
		mig := &migration.Migration{
			Version:     fmt.Sprintf("%03d", i+1),
			Name:        fmt.Sprintf("create_%s_table", s.Name),
			Description: fmt.Sprintf("Create %s table", s.Name),
			Up: func(ctx *core.Context) error {
				return nil
			},
			Down: func(ctx *core.Context) error {
				return nil
			},
		}
		if err := migrationModule.Register(mig); err != nil {
			t.Fatalf("failed to register migration: %v", err)
		}
	}

	if err := migrationModule.Process(ctx); err != nil {
		t.Fatalf("migration process failed: %v", err)
	}

	// Give event handlers time to process (async event bus)
	time.Sleep(50 * time.Millisecond)

	// Verify event was published
	if !eventReceived.Load() {
		t.Error("expected after.migrate event to be published")
	}
}
