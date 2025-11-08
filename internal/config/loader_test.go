package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoad tests loading configuration from a specific YAML file
func TestLoad(t *testing.T) {
	// Create a temporary YAML file
	yamlContent := `version: "1.0"
project:
  name: "test-app"
  module: "github.com/test/app"
  root: "."
paths:
  models: "./app/models"
  generated: "./generated"
  templates: "./templates"
logging:
  level: "info"
  format: "text"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
plugins:
  enabled: false
`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.yaml")
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	// Load the config
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Verify loaded values
	if cfg.Project.Name != "test-app" {
		t.Errorf("Expected project name 'test-app', got %s", cfg.Project.Name)
	}
	if cfg.Project.Module != "github.com/test/app" {
		t.Errorf("Expected module 'github.com/test/app', got %s", cfg.Project.Module)
	}
	if cfg.Logging.Level != "info" {
		t.Errorf("Expected logging level 'info', got %s", cfg.Logging.Level)
	}
}

// TestLoadEmptyPath tests that Load returns error for empty path
func TestLoadEmptyPath(t *testing.T) {
	_, err := Load("")
	if err == nil {
		t.Fatal("Expected error for empty path, got nil")
	}

	expectedMsg := "configuration path cannot be empty"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
	}
}

// TestLoadNonexistentFile tests error handling for missing file
func TestLoadNonexistentFile(t *testing.T) {
	_, err := Load("/nonexistent/path/to/config.yaml")
	if err == nil {
		t.Fatal("Expected error for nonexistent file, got nil")
	}
}

// TestLoadWithDefaults tests automatic file discovery
func TestLoadWithDefaults(t *testing.T) {
	// Change to temporary directory
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(origDir)

	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change to temp directory: %v", err)
	}

	// Test 1: No config file (should use defaults)
	cfg, err := LoadWithDefaults()
	if err != nil {
		t.Fatalf("LoadWithDefaults() failed with no config file: %v", err)
	}
	if cfg.Project.Name != "gometa" {
		t.Errorf("Expected default project name 'gometa', got %s", cfg.Project.Name)
	}

	// Test 2: With gometa.yaml file
	yamlContent := `version: "1.0"
project:
  name: "found-app"
  module: "github.com/test/found"
  root: "."
paths:
  models: "./app/models"
  generated: "./generated"
  templates: "./templates"
logging:
  level: "debug"
  format: "json"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
plugins:
  enabled: false
`

	if err := os.WriteFile("gometa.yaml", []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to create gometa.yaml: %v", err)
	}

	cfg2, err := LoadWithDefaults()
	if err != nil {
		t.Fatalf("LoadWithDefaults() failed with gometa.yaml: %v", err)
	}
	if cfg2.Project.Name != "found-app" {
		t.Errorf("Expected project name 'found-app', got %s", cfg2.Project.Name)
	}
	if cfg2.Logging.Level != "debug" {
		t.Errorf("Expected logging level 'debug', got %s", cfg2.Logging.Level)
	}
}

// TestDefaultConfig tests that DefaultConfig returns expected defaults
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	// Check version
	if cfg.Version != "1.0" {
		t.Errorf("Expected version '1.0', got %s", cfg.Version)
	}

	// Check project defaults
	if cfg.Project.Name != "gometa" {
		t.Errorf("Expected project name 'gometa', got %s", cfg.Project.Name)
	}
	if cfg.Project.Module != "github.com/kousha/gometa" {
		t.Errorf("Expected module 'github.com/kousha/gometa', got %s", cfg.Project.Module)
	}
	if cfg.Project.Root != "." {
		t.Errorf("Expected project root '.', got %s", cfg.Project.Root)
	}

	// Check paths defaults
	if cfg.Paths.Models != "./app/models" {
		t.Errorf("Expected models path './app/models', got %s", cfg.Paths.Models)
	}
	if cfg.Paths.Generated != "./generated" {
		t.Errorf("Expected generated path './generated', got %s", cfg.Paths.Generated)
	}

	// Check logging defaults
	if cfg.Logging.Level != "info" {
		t.Errorf("Expected logging level 'info', got %s", cfg.Logging.Level)
	}
	if cfg.Logging.Format != "text" {
		t.Errorf("Expected logging format 'text', got %s", cfg.Logging.Format)
	}

	// Check modules defaults
	if cfg.Modules.Parser == nil || !cfg.Modules.Parser.Enabled {
		t.Error("Expected parser module to be enabled")
	}
	if cfg.Modules.Generator == nil || !cfg.Modules.Generator.Enabled {
		t.Error("Expected generator module to be enabled")
	}
	if cfg.Modules.Builder != nil && cfg.Modules.Builder.Enabled {
		t.Error("Expected builder module to be disabled")
	}
}

// TestEnvironmentVariableOverride tests that env vars override config file
func TestEnvironmentVariableOverride(t *testing.T) {
	yamlContent := `version: "1.0"
project:
  name: "original-app"
  module: "github.com/test/app"
  root: "."
paths:
  models: "./app/models"
  generated: "./generated"
  templates: "./templates"
logging:
  level: "info"
  format: "text"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
plugins:
  enabled: false
`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.yaml")
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	// Set environment variable
	os.Setenv("GOMETA_PROJECT_NAME", "env-override-app")
	defer os.Unsetenv("GOMETA_PROJECT_NAME")

	// Load config
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Verify environment variable override
	if cfg.Project.Name != "env-override-app" {
		t.Errorf("Expected project name 'env-override-app' (from env var), got %s", cfg.Project.Name)
	}
}

// TestLoadJSON tests loading JSON configuration
func TestLoadJSON(t *testing.T) {
	jsonContent := `{
  "version": "1.0",
  "project": {
    "name": "json-app",
    "module": "github.com/test/json",
    "root": "."
  },
  "paths": {
    "models": "./app/models",
    "generated": "./generated",
    "templates": "./templates"
  },
  "logging": {
    "level": "warn",
    "format": "text"
  },
  "modules": {
    "parser": {
      "enabled": true
    },
    "generator": {
      "enabled": true
    }
  },
  "plugins": {
    "enabled": false
  }
}`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.json")
	if err := os.WriteFile(configPath, []byte(jsonContent), 0644); err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Project.Name != "json-app" {
		t.Errorf("Expected project name 'json-app', got %s", cfg.Project.Name)
	}
	if cfg.Logging.Level != "warn" {
		t.Errorf("Expected logging level 'warn', got %s", cfg.Logging.Level)
	}
}

// TestLoadInvalidYAML tests error handling for invalid YAML syntax
func TestLoadInvalidYAML(t *testing.T) {
	invalidYAML := `version: "1.0"
project:
  name: test-app
  invalid indentation here
`

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.yaml")
	if err := os.WriteFile(configPath, []byte(invalidYAML), 0644); err != nil {
		t.Fatalf("Failed to create invalid config file: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("Expected error for invalid YAML, got nil")
	}
}

// BenchmarkLoad benchmarks configuration loading from file
func BenchmarkLoad(b *testing.B) {
	yamlContent := `version: "1.0"
project:
  name: "test-app"
  module: "github.com/test/app"
  root: "."
paths:
  models: "./app/models"
  generated: "./generated"
  templates: "./templates"
logging:
  level: "info"
  format: "text"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
plugins:
  enabled: false
`

	tmpDir := b.TempDir()
	configPath := filepath.Join(tmpDir, "benchmark.yaml")
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		b.Fatalf("Failed to create benchmark config file: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Load(configPath)
	}
}

// BenchmarkDefaultConfig benchmarks DefaultConfig creation
func BenchmarkDefaultConfig(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = DefaultConfig()
	}
}
