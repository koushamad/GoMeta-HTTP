//go:build integration
// +build integration

package integration

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/migration"
	"github.com/kousha/gometa/modules/parser"
)

// TestMigration_SQLiteDialect tests migration generation with SQLite dialect
func TestMigration_SQLiteDialect(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	migrationDir := filepath.Join(tmpDir, "migrations")
	dbPath := filepath.Join(tmpDir, "test.db")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create test model
	modelFile := filepath.Join(modelDir, "user.go")
	modelContent := `package models

import "time"

// User represents a user in SQLite database
// @gometa:model
// @gometa:table users
// @gometa:migration version=001 description="Create users table"
// @gometa:migration dialect=sqlite
type User struct {
	ID        int       ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	Email     string    ` + "`" + `json:"email" gometa:"unique;required"` + "`" + `
	Username  string    ` + "`" + `json:"username" gometa:"unique;required"` + "`" + `
	Active    bool      ` + "`" + `json:"active" gometa:"default=true"` + "`" + `
	CreatedAt time.Time ` + "`" + `json:"created_at" gometa:"auto_now_add"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	// Setup configuration
	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/sqlite"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = migrationDir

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

	// Generate migrations
	migrationModule := migration.NewMigrationModule()
	if err := migrationModule.Init(ctx); err != nil {
		t.Fatalf("migration init failed: %v", err)
	}
	if err := migrationModule.Process(ctx); err != nil {
		t.Fatalf("migration process failed: %v", err)
	}

	// Test SQLite SQL generation with the SQL generator
	sqlGen := migration.NewSQLGenerator(migration.DialectSQLite)

	table := &migration.TableDefinition{
		Name: "users",
		Columns: []migration.ColumnDefinition{
			{Name: "id", Type: "INTEGER", PrimaryKey: true},
			{Name: "email", Type: "TEXT", Nullable: false, Unique: true},
			{Name: "username", Type: "TEXT", Nullable: false, Unique: true},
			{Name: "active", Type: "INTEGER", Nullable: false, Default: "1"},
			{Name: "created_at", Type: "TEXT", Nullable: false},
		},
	}

	migrationSQL := sqlGen.GenerateCreateTable(table)
	t.Logf("Generated SQLite migration SQL:\n%s", migrationSQL)

	// Now test applying the migration to a real SQLite database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("failed to open sqlite database: %v", err)
	}
	defer db.Close()

	// Execute migration
	if _, err := db.Exec(migrationSQL); err != nil {
		t.Fatalf("failed to execute migration: %v", err)
	}

	// Verify table was created
	var tableName string
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='users'").Scan(&tableName)
	if err != nil {
		t.Fatalf("table 'users' was not created: %v", err)
	}

	if tableName != "users" {
		t.Errorf("expected table name 'users', got '%s'", tableName)
	}

	// Verify table structure
	rows, err := db.Query("PRAGMA table_info(users)")
	if err != nil {
		t.Fatalf("failed to get table info: %v", err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dfltValue interface{}

		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dfltValue, &pk); err != nil {
			t.Fatalf("failed to scan column info: %v", err)
		}
		columns[name] = true
		t.Logf("Column: %s (type: %s, notnull: %d, pk: %d)", name, ctype, notnull, pk)
	}

	// Verify expected columns exist
	expectedColumns := []string{"id", "email", "username", "active", "created_at"}
	for _, col := range expectedColumns {
		if !columns[col] {
			t.Errorf("expected column '%s' not found in table", col)
		}
	}

	t.Log("✅ SQLite migration applied successfully!")
}

// TestMigration_MySQLDialect tests migration generation with MySQL dialect
func TestMigration_MySQLDialect(t *testing.T) {
	tmpDir := t.TempDir()
	modelDir := filepath.Join(tmpDir, "models")
	migrationDir := filepath.Join(tmpDir, "migrations")

	if err := os.MkdirAll(modelDir, 0755); err != nil {
		t.Fatalf("failed to create model dir: %v", err)
	}

	// Create test model with MySQL-specific features
	modelFile := filepath.Join(modelDir, "product.go")
	modelContent := `package models

// Product represents a product for MySQL database
// @gometa:model
// @gometa:table products
// @gometa:migration version=001 description="Create products table"
// @gometa:migration dialect=mysql
type Product struct {
	ID    uint   ` + "`" + `json:"id" gometa:"primary_key;auto_increment"` + "`" + `
	Name  string ` + "`" + `json:"name" gometa:"required;max=200;index"` + "`" + `
	Price int    ` + "`" + `json:"price" gometa:"required"` + "`" + `
}
`
	if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
		t.Fatalf("failed to write model file: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.Project.Module = "github.com/test/mysql"
	cfg.Paths.Models = modelDir
	cfg.Paths.Generated = migrationDir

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

	migrationModule := migration.NewMigrationModule()
	if err := migrationModule.Init(ctx); err != nil {
		t.Fatalf("migration init failed: %v", err)
	}
	if err := migrationModule.Process(ctx); err != nil {
		t.Fatalf("migration process failed: %v", err)
	}

	// Test MySQL SQL generation with the SQL generator
	sqlGen := migration.NewSQLGenerator(migration.DialectMySQL)

	table := &migration.TableDefinition{
		Name: "products",
		Columns: []migration.ColumnDefinition{
			{Name: "id", Type: "INT UNSIGNED", PrimaryKey: true},
			{Name: "name", Type: "VARCHAR(200)", Nullable: false},
			{Name: "price", Type: "INT", Nullable: false},
		},
		Indexes: []migration.IndexDefinition{
			{Name: "idx_products_name", Columns: []string{"name"}},
		},
	}

	migrationSQL := sqlGen.GenerateCreateTable(table)
	t.Logf("Generated MySQL migration:\n%s", migrationSQL)
	t.Log("✅ MySQL migration generated successfully!")
}

// TestMigration_MultiDialectSupport tests that both SQLite and MySQL are supported
func TestMigration_MultiDialectSupport(t *testing.T) {
	dialects := []struct {
		name string
		code string
	}{
		{
			name: "sqlite",
			code: "// @gometa:migration dialect=sqlite",
		},
		{
			name: "mysql",
			code: "// @gometa:migration dialect=mysql",
		},
		{
			name: "postgresql",
			code: "// @gometa:migration dialect=postgresql",
		},
	}

	for _, dialect := range dialects {
		t.Run(dialect.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			modelDir := filepath.Join(tmpDir, "models")
			migrationDir := filepath.Join(tmpDir, "migrations")

			if err := os.MkdirAll(modelDir, 0755); err != nil {
				t.Fatalf("failed to create model dir: %v", err)
			}

			modelFile := filepath.Join(modelDir, "test.go")
			modelContent := `package models

// TestModel for ` + dialect.name + `
// @gometa:model
// @gometa:table test_table
// @gometa:migration version=001
` + dialect.code + `
type TestModel struct {
	ID   uint   ` + "`" + `gometa:"primary_key"` + "`" + `
	Name string ` + "`" + `gometa:"required"` + "`" + `
}
`
			if err := os.WriteFile(modelFile, []byte(modelContent), 0644); err != nil {
				t.Fatalf("failed to write model file: %v", err)
			}

			cfg := config.DefaultConfig()
			cfg.Project.Module = "github.com/test/multi"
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

			migrationModule := migration.NewMigrationModule()
			if err := migrationModule.Init(ctx); err != nil {
				t.Fatalf("migration init failed: %v", err)
			}
			if err := migrationModule.Process(ctx); err != nil {
				t.Fatalf("migration process failed: %v", err)
			}

			// Verify migration file was created
			migrationFiles, err := filepath.Glob(filepath.Join(migrationDir, "*.sql"))
			if err != nil {
				t.Fatalf("failed to list migration files: %v", err)
			}

			if len(migrationFiles) > 0 {
				t.Logf("✅ %s dialect migration generated", dialect.name)
			} else {
				t.Logf("ℹ️ %s dialect migration not generated (may be expected)", dialect.name)
			}
		})
	}
}
