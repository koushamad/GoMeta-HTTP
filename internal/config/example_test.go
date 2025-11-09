package config_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kousha/gometa/internal/config"
)

func TestLoadGometaExampleYAML(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping example config test in short mode")
	}

	cfg, err := config.Load("../../gometa.example.yaml")
	if err != nil {
		t.Fatalf("Failed to load gometa.example.yaml: %v", err)
	}

	// Verify expected values from gometa.example.yaml
	if cfg.Version != "1.0" {
		t.Errorf("Expected version '1.0', got %s", cfg.Version)
	}
	if cfg.Project.Name != "myapp" {
		t.Errorf("Expected project name 'myapp', got %s", cfg.Project.Name)
	}
	if cfg.Project.Module != "github.com/user/myapp" {
		t.Errorf("Expected module 'github.com/user/myapp', got %s", cfg.Project.Module)
	}
	if cfg.Paths.Models != "./app/models" {
		t.Errorf("Expected models path './app/models', got %s", cfg.Paths.Models)
	}
	if cfg.Logging.Level != "info" {
		t.Errorf("Expected logging level 'info', got %s", cfg.Logging.Level)
	}

	t.Logf("✓ Successfully loaded and validated gometa.example.yaml")
	t.Logf("  Project: %s", cfg.Project.Name)
	t.Logf("  Module: %s", cfg.Project.Module)
	t.Logf("  Models: %s", cfg.Paths.Models)
	t.Logf("  Logging: %s/%s", cfg.Logging.Level, cfg.Logging.Format)
}

// Example_load demonstrates basic configuration loading from a YAML file.
func Example_load() {
	// Load configuration from file
	cfg, err := config.Load("gometa.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("Project: %s\n", cfg.Project.Name)
	fmt.Printf("Module: %s\n", cfg.Project.Module)
	fmt.Printf("Log Level: %s\n", cfg.Logging.Level)
}

// Example_loadWithDefaults demonstrates automatic config file discovery.
func Example_loadWithDefaults() {
	// Searches for gometa.{yaml,yml,json,toml} in current directory
	// Falls back to defaults if no file found
	cfg, err := config.LoadWithDefaults()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("Project: %s\n", cfg.Project.Name)
	fmt.Printf("Version: %s\n", cfg.Version)
}

// Example_watch demonstrates configuration hot-reloading.
func Example_watch() {
	// Load initial configuration
	cfg, err := config.Load("gometa.yaml")
	if err != nil {
		log.Fatal(err)
	}

	// Create context for lifecycle management
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Watch for configuration changes
	err = cfg.Watch(ctx, func(newCfg *config.Config) {
		fmt.Printf("Config reloaded! New version: %s\n", newCfg.Version)
		// Update application state with new configuration
	})

	if err != nil && err != context.DeadlineExceeded {
		log.Fatalf("Watch failed: %v", err)
	}
}

// Example_watchWithOptions demonstrates custom debounce duration.
func Example_watchWithOptions() {
	cfg, err := config.Load("gometa.yaml")
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Custom debounce duration (500ms instead of default 300ms)
	opts := config.WatchOptions{
		DebounceDuration: 500 * time.Millisecond,
	}

	err = cfg.WatchWithOptions(ctx, func(newCfg *config.Config) {
		fmt.Printf("Config updated: %s\n", newCfg.Version)
	}, opts)

	if err != nil && err != context.Canceled {
		log.Fatalf("Watch failed: %v", err)
	}
}

// Example_validate demonstrates configuration validation.
func Example_validate() {
	// Create config programmatically
	cfg := config.DefaultConfig()

	// Customize values
	cfg.Project.Name = "my-service"
	cfg.Project.Module = "github.com/user/my-service"
	cfg.Logging.Level = "debug"

	// Validate before use
	if err := config.Validate(cfg); err != nil {
		log.Fatalf("Invalid config: %v", err)
	}

	fmt.Println("Configuration is valid!")
}

// Example_environmentOverride demonstrates environment variable overrides.
func Example_environmentOverride() {
	// Set environment variable
	os.Setenv("GOMETA_LOGGING_LEVEL", "debug")
	defer os.Unsetenv("GOMETA_LOGGING_LEVEL")

	// Load config (environment variable overrides file value)
	cfg, err := config.Load("gometa.yaml")
	if err != nil {
		log.Fatal(err)
	}

	// Log level is now "debug" from environment variable
	fmt.Printf("Log Level: %s\n", cfg.Logging.Level)
}

// Example_reloadMetrics demonstrates monitoring config reload statistics.
func Example_reloadMetrics() {
	cfg, err := config.Load("gometa.yaml")
	if err != nil {
		log.Fatal(err)
	}

	// Start watching in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		cfg.Watch(ctx, func(newCfg *config.Config) {
			// Handle reload
		})
	}()

	// Check metrics periodically
	time.Sleep(1 * time.Second)

	count, errors, lastReload := cfg.ReloadMetrics()
	fmt.Printf("Reloads: %d, Errors: %d\n", count, errors)

	if !lastReload.IsZero() {
		fmt.Printf("Last reload: %v\n", lastReload)
	}
}

// Example_createConfigFile demonstrates creating a configuration file programmatically.
func Example_createConfigFile() {
	tmpDir := filepath.Join(os.TempDir(), "gometa-example")
	os.MkdirAll(tmpDir, 0755)
	defer os.RemoveAll(tmpDir)

	// Create required directories
	os.MkdirAll(filepath.Join(tmpDir, "models"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "generated"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "templates"), 0755)

	configContent := `version: "1.0"
project:
  name: "example-app"
  module: "github.com/user/example-app"
  root: "` + tmpDir + `"
paths:
  models: "` + filepath.Join(tmpDir, "models") + `"
  generated: "` + filepath.Join(tmpDir, "generated") + `"
  templates: "` + filepath.Join(tmpDir, "templates") + `"
logging:
  level: "info"
  format: "text"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
`

	configFile := filepath.Join(tmpDir, "gometa.yaml")
	os.WriteFile(configFile, []byte(configContent), 0644)

	// Load the created config
	cfg, err := config.Load(configFile)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("Created config for: %s\n", cfg.Project.Name)
	// Output: Created config for: example-app
}
