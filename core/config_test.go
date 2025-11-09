package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Helper functions for testing

// createTempConfigFile creates a temporary configuration file and returns its path
// Also creates common directories referenced in config files (models, gen, tmpl, plugins)
func createTempConfigFile(t *testing.T, filename string, content string) string {
	tmpDir := t.TempDir()

	// Create common directories that config files reference
	dirs := []string{"models", "gen", "tmpl", "plugins", "app", "generated", "templates"}
	for _, dir := range dirs {
		dirPath := filepath.Join(tmpDir, dir)
		err := os.MkdirAll(dirPath, 0755)
		if err != nil {
			t.Fatalf("Failed to create directory %s: %v", dir, err)
		}
	}

	filepath := filepath.Join(tmpDir, filename)
	err := os.WriteFile(filepath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp config file: %v", err)
	}
	return filepath
}

// changeToTempDir changes to a temporary directory and returns the original working directory
// Also creates common directories needed by default config
func changeToTempDir(t *testing.T) string {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	tmpDir := t.TempDir()
	err = os.Chdir(tmpDir)
	if err != nil {
		t.Fatalf("Failed to change to temp directory: %v", err)
	}

	// Create common directories that default config references
	dirs := []string{"app", "generated", "templates", "plugins", "models", "gen", "tmpl"}
	for _, dir := range dirs {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			t.Fatalf("Failed to create directory %s: %v", dir, err)
		}
	}

	t.Cleanup(func() {
		os.Chdir(origDir)
	})
	return tmpDir
}

// TestDefaultConfig tests that DefaultConfig returns expected defaults
func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config == nil {
		t.Fatal("DefaultConfig returned nil")
	}

	// Check version
	if config.Version != "1.0" {
		t.Errorf("Expected version 1.0, got %s", config.Version)
	}

	// Check project defaults
	if config.Project.Name != "gometa" {
		t.Errorf("Expected project name 'gometa', got %s", config.Project.Name)
	}
	if config.Project.Root != "." {
		t.Errorf("Expected project root '.', got %s", config.Project.Root)
	}

	// Check paths defaults
	if config.Paths.Models != "./app/models" {
		t.Errorf("Expected models path './app/models', got %s", config.Paths.Models)
	}
	if config.Paths.Generated != "./generated" {
		t.Errorf("Expected generated path './generated', got %s", config.Paths.Generated)
	}
	if config.Paths.Templates != "./templates" {
		t.Errorf("Expected templates path './templates', got %s", config.Paths.Templates)
	}

	// Check logging defaults
	if config.Logging.Level != "info" {
		t.Errorf("Expected logging level 'info', got %s", config.Logging.Level)
	}
	if config.Logging.Format != "text" {
		t.Errorf("Expected logging format 'text', got %s", config.Logging.Format)
	}

	// Check modules defaults
	if !config.Modules.Parser.Enabled {
		t.Error("Expected parser module to be enabled")
	}
	if !config.Modules.Generator.Enabled {
		t.Error("Expected generator module to be enabled")
	}
	if config.Modules.Builder.Enabled {
		t.Error("Expected builder module to be disabled")
	}
}

// TestLoadConfigYAML tests loading YAML configuration
func TestLoadConfigYAML(t *testing.T) {
	yamlContent := `version: "1.0"
project:
  name: "test-app"
  module: "github.com/test/app"
  root: "."
paths:
  models: "./models"
  generated: "./gen"
  templates: "./tmpl"
  plugins: "./plugins"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false
logging:
  level: "debug"
  format: "json"
plugins:
  enabled: true
  autoload: false
`

	// Create config file and change to its directory
	configPath := createTempConfigFile(t, "test.yaml", yamlContent)
	tmpDir := filepath.Dir(configPath)
	origDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	t.Cleanup(func() { os.Chdir(origDir) })

	config, err := LoadConfig(configPath)

	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if config.Project.Name != "test-app" {
		t.Errorf("Expected project name 'test-app', got %s", config.Project.Name)
	}
	if config.Logging.Level != "debug" {
		t.Errorf("Expected logging level 'debug', got %s", config.Logging.Level)
	}
	if config.Logging.Format != "json" {
		t.Errorf("Expected logging format 'json', got %s", config.Logging.Format)
	}
}

// TestLoadConfigJSON tests loading JSON configuration
func TestLoadConfigJSON(t *testing.T) {
	jsonContent := `{
  "version": "1.0",
  "project": {
    "name": "json-app",
    "module": "github.com/test/json",
    "root": "."
  },
  "paths": {
    "models": "./models",
    "generated": "./gen",
    "templates": "./tmpl",
    "plugins": "./plugins"
  },
  "modules": {
    "parser": {
      "enabled": true,
      "config": {}
    },
    "generator": {
      "enabled": true,
      "config": {}
    },
    "builder": {
      "enabled": false,
      "config": {}
    }
  },
  "logging": {
    "level": "warn",
    "format": "text"
  },
  "plugins": {
    "enabled": false,
    "autoload": false
  }
}
`

	// Create config file and change to its directory
	configPath := createTempConfigFile(t, "test.json", jsonContent)
	tmpDir := filepath.Dir(configPath)
	origDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	t.Cleanup(func() { os.Chdir(origDir) })

	config, err := LoadConfig(configPath)

	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if config.Project.Name != "json-app" {
		t.Errorf("Expected project name 'json-app', got %s", config.Project.Name)
	}
	if config.Logging.Level != "warn" {
		t.Errorf("Expected logging level 'warn', got %s", config.Logging.Level)
	}
}

// TestLoadConfigTOML tests loading TOML configuration
func TestLoadConfigTOML(t *testing.T) {
	tomlContent := `version = "1.0"

[project]
name = "toml-app"
module = "github.com/test/toml"
root = "."

[paths]
models = "./models"
generated = "./gen"
templates = "./tmpl"
plugins = "./plugins"

[modules.parser]
enabled = true

[modules.generator]
enabled = true

[modules.builder]
enabled = false

[logging]
level = "error"
format = "json"

[plugins]
enabled = false
autoload = false
`

	// Create config file and change to its directory
	configPath := createTempConfigFile(t, "test.toml", tomlContent)
	tmpDir := filepath.Dir(configPath)
	origDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	t.Cleanup(func() { os.Chdir(origDir) })

	config, err := LoadConfig(configPath)

	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if config.Project.Name != "toml-app" {
		t.Errorf("Expected project name 'toml-app', got %s", config.Project.Name)
	}
	if config.Logging.Level != "error" {
		t.Errorf("Expected logging level 'error', got %s", config.Logging.Level)
	}
}

// TestLoadConfigMissingFile tests loading from non-existent file
func TestLoadConfigMissingFile(t *testing.T) {
	_, err := LoadConfig("/nonexistent/path/to/config.yaml")

	if err == nil {
		t.Fatal("Expected error for missing file, got nil")
	}

	if err.Error() == "" {
		t.Error("Error message is empty")
	}
}

// TestLoadConfigInvalidYAML tests loading invalid YAML file
func TestLoadConfigInvalidYAML(t *testing.T) {
	invalidYAML := `version: "1.0"
project:
  name: test-app
  module: github.com/test/app
  root: .
paths:
  models: ./models
  invalid indentation here
`

	configPath := createTempConfigFile(t, "invalid.yaml", invalidYAML)
	_, err := LoadConfig(configPath)

	if err == nil {
		t.Fatal("Expected error for invalid YAML, got nil")
	}
}

// TestLoadConfigWithDefaults tests LoadConfigWithDefaults with no file
func TestLoadConfigWithDefaults(t *testing.T) {
	_ = changeToTempDir(t)

	config, err := LoadConfigWithDefaults()

	if err != nil {
		t.Fatalf("LoadConfigWithDefaults failed: %v", err)
	}

	if config == nil {
		t.Fatal("LoadConfigWithDefaults returned nil")
	}

	// Should return default values
	if config.Project.Name != "gometa" {
		t.Errorf("Expected project name 'gometa', got %s", config.Project.Name)
	}
	if config.Paths.Models != "./app/models" {
		t.Errorf("Expected models path './app/models', got %s", config.Paths.Models)
	}
}

// TestLoadConfigWithDefaultsYAMLFile tests LoadConfigWithDefaults with gometa.yaml
func TestLoadConfigWithDefaultsYAMLFile(t *testing.T) {
	tmpDir := changeToTempDir(t)

	yamlContent := `version: "1.0"
project:
  name: "found-app"
  module: "github.com/test/found"
  root: "."
paths:
  models: "./models"
  generated: "./gen"
  templates: "./tmpl"
  plugins: "./plugins"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false
logging:
  level: "info"
  format: "text"
plugins:
  enabled: false
  autoload: false
`

	os.WriteFile(filepath.Join(tmpDir, "gometa.yaml"), []byte(yamlContent), 0644)

	config, err := LoadConfigWithDefaults()

	if err != nil {
		t.Fatalf("LoadConfigWithDefaults failed: %v", err)
	}

	if config.Project.Name != "found-app" {
		t.Errorf("Expected project name 'found-app', got %s", config.Project.Name)
	}
}

// TestValidateValidConfig tests validation of valid configuration
func TestValidateValidConfig(t *testing.T) {
	changeToTempDir(t)

	config := DefaultConfig()
	err := config.Validate()

	if err != nil {
		t.Fatalf("Validation failed for valid config: %v", err)
	}
}

// TestValidateMissingVersion tests validation with missing version
func TestValidateMissingVersion(t *testing.T) {
	config := DefaultConfig()
	config.Version = ""

	err := config.Validate()

	if err == nil {
		t.Fatal("Expected validation error for missing version")
	}
}

// TestValidateMissingProjectRoot tests validation with missing project root
func TestValidateMissingProjectRoot(t *testing.T) {
	config := DefaultConfig()
	config.Project.Root = ""

	err := config.Validate()

	if err == nil {
		t.Fatal("Expected validation error for missing project root")
	}
}

// TestValidateMissingPath tests validation with missing path fields
func TestValidateMissingPath(t *testing.T) {
	config := DefaultConfig()
	config.Paths.Models = ""

	err := config.Validate()

	if err == nil {
		t.Fatal("Expected validation error for missing models path")
	}
}

// TestValidateInvalidLoggingLevel tests validation with invalid logging level
func TestValidateInvalidLoggingLevel(t *testing.T) {
	config := DefaultConfig()
	config.Logging.Level = "invalid-level"

	err := config.Validate()

	if err == nil {
		t.Fatal("Expected validation error for invalid logging level")
	}
}

// TestValidateInvalidLoggingFormat tests validation with invalid logging format
func TestValidateInvalidLoggingFormat(t *testing.T) {
	config := DefaultConfig()
	config.Logging.Format = "invalid-format"

	err := config.Validate()

	if err == nil {
		t.Fatal("Expected validation error for invalid logging format")
	}
}

// TestValidateValidLoggingLevels tests all valid logging levels
func TestValidateValidLoggingLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error"}

	for _, level := range levels {
		t.Run(fmt.Sprintf("level_%s", level), func(t *testing.T) {
			changeToTempDir(t)

			config := DefaultConfig()
			config.Logging.Level = level

			err := config.Validate()

			if err != nil {
				t.Fatalf("Validation failed for valid level '%s': %v", level, err)
			}
		})
	}
}

// TestValidateValidLoggingFormats tests all valid logging formats
func TestValidateValidLoggingFormats(t *testing.T) {
	formats := []string{"text", "json"}

	for _, format := range formats {
		t.Run(fmt.Sprintf("format_%s", format), func(t *testing.T) {
			changeToTempDir(t)

			config := DefaultConfig()
			config.Logging.Format = format

			err := config.Validate()

			if err != nil {
				t.Fatalf("Validation failed for valid format '%s': %v", format, err)
			}
		})
	}
}

// Note: Tests for isValidLogLevel, isValidLogFormat, and isValidPath have been removed
// as these functions were deprecated in favor of go-playground/validator custom validators.
// See validators_test.go for new validator tests.

// TestEnvironmentVariableOverrides tests that environment variables override config
func TestEnvironmentVariableOverrides(t *testing.T) {
	yamlContent := `version: "1.0"
project:
  name: "original-app"
  module: "github.com/test/app"
  root: "."
paths:
  models: "./models"
  generated: "./gen"
  templates: "./tmpl"
  plugins: "./plugins"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false
logging:
  level: "info"
  format: "text"
plugins:
  enabled: false
  autoload: false
`

	// Create config file and change to its directory
	configPath := createTempConfigFile(t, "test.yaml", yamlContent)
	tmpDir := filepath.Dir(configPath)
	origDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	t.Cleanup(func() { os.Chdir(origDir) })

	// Set environment variable to override
	os.Setenv("GOMETA_PROJECT_NAME", "env-override-app")
	defer os.Unsetenv("GOMETA_PROJECT_NAME")

	config, err := LoadConfig(configPath)

	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if config.Project.Name != "env-override-app" {
		t.Errorf("Expected project name 'env-override-app' (from env var), got %s", config.Project.Name)
	}
}

// TestEnvironmentVariableLoggingLevel tests environment variable override for logging level
func TestEnvironmentVariableLoggingLevel(t *testing.T) {
	yamlContent := `version: "1.0"
project:
  name: "test-app"
  module: "github.com/test/app"
  root: "."
paths:
  models: "./models"
  generated: "./gen"
  templates: "./tmpl"
  plugins: "./plugins"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false
logging:
  level: "info"
  format: "text"
plugins:
  enabled: false
  autoload: false
`

	// Create config file and change to its directory
	configPath := createTempConfigFile(t, "test.yaml", yamlContent)
	tmpDir := filepath.Dir(configPath)
	origDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	t.Cleanup(func() { os.Chdir(origDir) })

	// Set environment variable to override logging level
	os.Setenv("GOMETA_LOGGING_LEVEL", "debug")
	defer os.Unsetenv("GOMETA_LOGGING_LEVEL")

	config, err := LoadConfig(configPath)

	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if config.Logging.Level != "debug" {
		t.Errorf("Expected logging level 'debug' (from env var), got %s", config.Logging.Level)
	}
}

// TestBackwardCompatibility tests that existing code using DefaultConfig still works
func TestBackwardCompatibility(t *testing.T) {
	// Old way of getting config should still work
	oldConfig := DefaultConfig()

	if oldConfig == nil {
		t.Fatal("DefaultConfig returned nil")
	}

	// All existing fields should still be accessible
	if oldConfig.Project.Root == "" {
		t.Error("ProjectRoot is empty")
	}
	if oldConfig.Paths.Models == "" {
		t.Error("ModelDir is empty")
	}
	if oldConfig.Paths.Generated == "" {
		t.Error("GeneratedDir is empty")
	}
	if oldConfig.Paths.Templates == "" {
		t.Error("TemplatesDir is empty")
	}
}

// TestMultipleEnvironmentVariables tests multiple environment variable overrides
func TestMultipleEnvironmentVariables(t *testing.T) {
	yamlContent := `version: "1.0"
project:
  name: "test-app"
  module: "github.com/test/app"
  root: "."
paths:
  models: "./models"
  generated: "./gen"
  templates: "./tmpl"
  plugins: "./plugins"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false
logging:
  level: "info"
  format: "text"
plugins:
  enabled: false
  autoload: false
`

	// Create config file and change to its directory
	configPath := createTempConfigFile(t, "test.yaml", yamlContent)
	tmpDir := filepath.Dir(configPath)
	origDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	t.Cleanup(func() { os.Chdir(origDir) })

	// Set multiple environment variables
	os.Setenv("GOMETA_PROJECT_NAME", "env-app")
	os.Setenv("GOMETA_LOGGING_LEVEL", "error")
	os.Setenv("GOMETA_LOGGING_FORMAT", "json")
	defer func() {
		os.Unsetenv("GOMETA_PROJECT_NAME")
		os.Unsetenv("GOMETA_LOGGING_LEVEL")
		os.Unsetenv("GOMETA_LOGGING_FORMAT")
	}()

	config, err := LoadConfig(configPath)

	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if config.Project.Name != "env-app" {
		t.Errorf("Expected project name 'env-app', got %s", config.Project.Name)
	}
	if config.Logging.Level != "error" {
		t.Errorf("Expected logging level 'error', got %s", config.Logging.Level)
	}
	if config.Logging.Format != "json" {
		t.Errorf("Expected logging format 'json', got %s", config.Logging.Format)
	}
}

// TestLoadConfigWithDefaultsEmptyDir tests LoadConfigWithDefaults in empty directory
func TestLoadConfigWithDefaultsEmptyDir(t *testing.T) {
	_ = changeToTempDir(t)

	// No configuration files in this directory
	config, err := LoadConfigWithDefaults()

	if err != nil {
		t.Fatalf("LoadConfigWithDefaults failed: %v", err)
	}

	if config == nil {
		t.Fatal("LoadConfigWithDefaults returned nil config")
	}

	// Should have defaults
	if config.Version == "" {
		t.Error("Version is empty")
	}
	if config.Paths.Models == "" {
		t.Error("Models path is empty")
	}
}

// TestConfigStructFields tests that all required config fields are accessible
func TestConfigStructFields(t *testing.T) {
	config := DefaultConfig()

	// Test all config fields are set
	if config.Version == "" {
		t.Error("Version field not set")
	}
	if config.Project.Name == "" {
		t.Error("Project.Name field not set")
	}
	if config.Project.Module == "" {
		t.Error("Project.Module field not set")
	}
	if config.Project.Root == "" {
		t.Error("Project.Root field not set")
	}
	if config.Paths.Models == "" {
		t.Error("Paths.Models field not set")
	}
	if config.Paths.Generated == "" {
		t.Error("Paths.Generated field not set")
	}
	if config.Paths.Templates == "" {
		t.Error("Paths.Templates field not set")
	}
	if config.Paths.Plugins == nil || *config.Paths.Plugins == "" {
		t.Error("Paths.Plugins field not set")
	}
	if config.Logging.Level == "" {
		t.Error("Logging.Level field not set")
	}
	if config.Logging.Format == "" {
		t.Error("Logging.Format field not set")
	}
}

// Benchmark tests

// BenchmarkDefaultConfig benchmarks DefaultConfig creation
func BenchmarkDefaultConfig(b *testing.B) {
	for i := 0; i < b.N; i++ {
		DefaultConfig()
	}
}

// BenchmarkLoadConfig benchmarks configuration loading from file
func BenchmarkLoadConfig(b *testing.B) {
	yamlContent := `version: "1.0"
project:
  name: "test-app"
  module: "github.com/test/app"
  root: "."
paths:
  models: "./models"
  generated: "./gen"
  templates: "./tmpl"
  plugins: "./plugins"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false
logging:
  level: "info"
  format: "text"
plugins:
  enabled: false
  autoload: false
`

	tmpDir := b.TempDir()
	configPath := filepath.Join(tmpDir, "gometa.yaml")
	os.WriteFile(configPath, []byte(yamlContent), 0644)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		LoadConfig(configPath)
	}
}

// BenchmarkValidate benchmarks configuration validation
func BenchmarkValidate(b *testing.B) {
	config := DefaultConfig()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		config.Validate()
	}
}

// TestConfigWatch tests the Watch function which is not yet implemented
func TestConfigWatch(t *testing.T) {
	config := DefaultConfig()

	// Call the Watch function with a context and callback
	ctx := context.Background()
	err := config.Watch(ctx, func(c *Config) {
		// This callback should not be called since Watch is not implemented
		t.Error("Watch callback should not be called for unimplemented feature")
	})

	// Should return an error indicating it's not implemented
	if err == nil {
		t.Fatal("Expected error from unimplemented Watch function")
	}

	// Verify the error message (config package returns metadata error)
	expectedMsg := "cannot watch config: metadata not set (was config loaded via Load()?)"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
	}
}
