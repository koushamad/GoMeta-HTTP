//go:build e2e
// +build e2e

package e2e

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// E2ETestEnvironment represents a complete E2E test environment
type E2ETestEnvironment struct {
	T       *testing.T
	TmpDir  string
	Paths   map[string]string
	DB      *sql.DB
	DBPath  string
	Cleanup func()
}

// NewE2EEnvironment creates a new E2E test environment
func NewE2EEnvironment(t *testing.T, projectName string) *E2ETestEnvironment {
	tmpDir := t.TempDir()

	paths := map[string]string{
		"root":       tmpDir,
		"models":     filepath.Join(tmpDir, "models"),
		"generated":  filepath.Join(tmpDir, "generated"),
		"migrations": filepath.Join(tmpDir, "migrations"),
		"api":        filepath.Join(tmpDir, "api"),
		"cli":        filepath.Join(tmpDir, "cli"),
		"admin":      filepath.Join(tmpDir, "admin"),
		"policies":   filepath.Join(tmpDir, "policies"),
		"db":         filepath.Join(tmpDir, "db"),
		"dist":       filepath.Join(tmpDir, "dist"),
	}

	// Create all directories
	for name, path := range paths {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatalf("failed to create %s directory: %v", name, err)
		}
	}

	// Setup database
	dbPath := filepath.Join(paths["db"], fmt.Sprintf("%s.db", projectName))
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Enable foreign key constraints (SQLite has them disabled by default)
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("failed to enable foreign keys: %v", err)
	}

	env := &E2ETestEnvironment{
		T:      t,
		TmpDir: tmpDir,
		Paths:  paths,
		DB:     db,
		DBPath: dbPath,
	}

	env.Cleanup = func() {
		if db != nil {
			db.Close()
		}
	}

	return env
}

// CreateModel writes a model file to the models directory
func (env *E2ETestEnvironment) CreateModel(filename, content string) string {
	modelPath := filepath.Join(env.Paths["models"], filename)
	if err := os.WriteFile(modelPath, []byte(content), 0644); err != nil {
		env.T.Fatalf("failed to write model file %s: %v", filename, err)
	}
	env.T.Logf("✓ Created model: %s", filename)
	return modelPath
}

// CreateGoMod creates a go.mod file for the test project
func (env *E2ETestEnvironment) CreateGoMod(moduleName string) string {
	content := fmt.Sprintf(`module %s

go 1.22

require (
	github.com/kousha/gometa v0.1.0
	github.com/mattn/go-sqlite3 v1.14.18
)
`, moduleName)

	goModPath := filepath.Join(env.TmpDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte(content), 0644); err != nil {
		env.T.Fatalf("failed to write go.mod: %v", err)
	}
	env.T.Logf("✓ Created go.mod for %s", moduleName)
	return goModPath
}

// CreateConfig creates a gometa.yaml configuration file
func (env *E2ETestEnvironment) CreateConfig() string {
	content := fmt.Sprintf(`project:
  name: testapp
  module: testapp
  root: %s

paths:
  models: %s
  generated: %s
  migrations: %s

logging:
  level: error
  format: json
`, env.TmpDir, env.Paths["models"], env.Paths["generated"], env.Paths["migrations"])

	configPath := filepath.Join(env.TmpDir, "gometa.yaml")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		env.T.Fatalf("failed to write config: %v", err)
	}
	env.T.Log("✓ Created gometa.yaml")
	return configPath
}

// RunMigration executes a SQL migration file
func (env *E2ETestEnvironment) RunMigration(migrationSQL string) error {
	_, err := env.DB.Exec(migrationSQL)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}
	env.T.Log("✓ Migration executed successfully")
	return nil
}

// RunMigrationFile executes a SQL migration from a file
func (env *E2ETestEnvironment) RunMigrationFile(filename string) error {
	content, err := os.ReadFile(filepath.Join(env.Paths["migrations"], filename))
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}
	return env.RunMigration(string(content))
}

// ExecuteSQL executes arbitrary SQL and returns the result
func (env *E2ETestEnvironment) ExecuteSQL(query string, args ...interface{}) (sql.Result, error) {
	return env.DB.Exec(query, args...)
}

// QuerySQL executes a query and returns rows
func (env *E2ETestEnvironment) QuerySQL(query string, args ...interface{}) (*sql.Rows, error) {
	return env.DB.Query(query, args...)
}

// QueryRowSQL executes a query that returns a single row
func (env *E2ETestEnvironment) QueryRowSQL(query string, args ...interface{}) *sql.Row {
	return env.DB.QueryRow(query, args...)
}

// CountRows returns the count of rows from a table
func (env *E2ETestEnvironment) CountRows(table string) int {
	var count int
	err := env.DB.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
	if err != nil {
		env.T.Fatalf("failed to count rows in %s: %v", table, err)
	}
	return count
}

// VerifyTableExists checks if a table exists in the database
func (env *E2ETestEnvironment) VerifyTableExists(tableName string) bool {
	var count int
	query := "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?"
	err := env.DB.QueryRow(query, tableName).Scan(&count)
	if err != nil {
		env.T.Fatalf("failed to check table existence: %v", err)
	}
	return count > 0
}

// CompileGo attempts to compile Go code in a directory
func (env *E2ETestEnvironment) CompileGo(packagePath string) error {
	cmd := exec.Command("go", "build", "-o", filepath.Join(env.Paths["dist"], "app"), packagePath)
	cmd.Dir = env.TmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compilation failed: %w\nOutput: %s", err, string(output))
	}
	env.T.Log("✓ Compilation successful")
	return nil
}

// RunCommand executes a command in the project directory
func (env *E2ETestEnvironment) RunCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = env.TmpDir
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// WaitForCondition waits for a condition to be true with timeout
func (env *E2ETestEnvironment) WaitForCondition(condition func() bool, timeout time.Duration, description string) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("timeout waiting for: %s", description)
}

// CreateMigration creates a migration SQL file
func (env *E2ETestEnvironment) CreateMigration(version, description, sql string) string {
	filename := fmt.Sprintf("%s_%s.sql", version, description)
	content := fmt.Sprintf("-- Migration: %s_%s\n-- Generated by GoMeta\n\n%s\n", version, description, sql)

	migrationPath := filepath.Join(env.Paths["migrations"], filename)
	if err := os.WriteFile(migrationPath, []byte(content), 0644); err != nil {
		env.T.Fatalf("failed to write migration file: %v", err)
	}
	env.T.Logf("✓ Created migration: %s", filename)
	return migrationPath
}

// CreateFile creates an arbitrary file in the test environment
func (env *E2ETestEnvironment) CreateFile(relativePath, content string) string {
	fullPath := filepath.Join(env.TmpDir, relativePath)
	dir := filepath.Dir(fullPath)

	// Ensure directory exists
	if err := os.MkdirAll(dir, 0755); err != nil {
		env.T.Fatalf("failed to create directory %s: %v", dir, err)
	}

	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		env.T.Fatalf("failed to write file %s: %v", relativePath, err)
	}
	return fullPath
}

// AssertFileExists checks if a file exists and fails the test if not
func (env *E2ETestEnvironment) AssertFileExists(relativePath string) {
	fullPath := filepath.Join(env.TmpDir, relativePath)
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		env.T.Errorf("expected file does not exist: %s", relativePath)
	}
}

// AssertFileContains checks if a file contains a specific string
func (env *E2ETestEnvironment) AssertFileContains(relativePath, expected string) {
	fullPath := filepath.Join(env.TmpDir, relativePath)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		env.T.Fatalf("failed to read file %s: %v", relativePath, err)
	}

	if !contains(string(content), expected) {
		env.T.Errorf("file %s does not contain expected string: %s", relativePath, expected)
	}
}

// Benchmark measures the execution time of a function
func (env *E2ETestEnvironment) Benchmark(name string, fn func()) time.Duration {
	start := time.Now()
	fn()
	elapsed := time.Since(start)
	env.T.Logf("⏱️  Benchmark '%s': %v", name, elapsed)
	return elapsed
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// LogSection logs a section header
func (env *E2ETestEnvironment) LogSection(title string) {
	env.T.Logf("\n=== %s ===", title)
}

// LogSuccess logs a success message
func (env *E2ETestEnvironment) LogSuccess(message string, args ...interface{}) {
	env.T.Logf("✓ "+message, args...)
}

// LogInfo logs an info message
func (env *E2ETestEnvironment) LogInfo(message string, args ...interface{}) {
	env.T.Logf("ℹ️  "+message, args...)
}
