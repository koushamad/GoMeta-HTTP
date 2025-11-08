package builder

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

func TestBuilderModuleInterface(t *testing.T) {
	builder := New()

	// Test Name
	if builder.Name() != "builder" {
		t.Errorf("Name() = %s, want 'builder'", builder.Name())
	}

	// Test DependsOn
	deps := builder.DependsOn()
	if len(deps) != 1 || deps[0] != "generator" {
		t.Errorf("DependsOn() = %v, want ['generator']", deps)
	}

	// Test Priority
	if builder.Priority() != core.PriorityCritical {
		t.Errorf("Priority() = %d, want %d", builder.Priority(), core.PriorityCritical)
	}
}

func TestBuilderInit(t *testing.T) {
	// Create test directory
	tempDir := t.TempDir()

	// Create builder with custom config
	config := DefaultBuilderConfig()
	config.OutputPath = filepath.Join(tempDir, "build")
	config.ArtifactDir = filepath.Join(tempDir, "artifacts")

	builder := NewWithConfig(config)

	// Create context
	ctx := createTestContext(t)

	// Test Init
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Verify directories were created
	if _, err := os.Stat(config.OutputPath); os.IsNotExist(err) {
		t.Errorf("OutputPath was not created: %s", config.OutputPath)
	}

	if _, err := os.Stat(config.GetArtifactPath()); os.IsNotExist(err) {
		t.Errorf("ArtifactDir was not created: %s", config.GetArtifactPath())
	}

	// Verify config was stored in context
	storedConfig, ok := ctx.Get("builder.config")
	if !ok {
		t.Error("Config was not stored in context")
	}
	if storedConfig != config {
		t.Error("Stored config does not match original config")
	}
}

func TestBuilderInitInvalidConfig(t *testing.T) {
	// Create builder with invalid config
	config := &BuilderConfig{
		ValidationLevel: ValidationVet,
		BuildStrategy:   StrategyPerTarget,
		OutputPath:      "", // Invalid: empty path
		ArtifactDir:     "artifacts",
		Timeout:         300,
		Parallel:        4,
	}

	builder := NewWithConfig(config)
	ctx := createTestContext(t)

	// Test Init should fail
	if err := builder.Init(ctx); err == nil {
		t.Error("Init() should have failed with invalid config")
	}
}

func TestBuilderProcess(t *testing.T) {
	// Create test directory
	tempDir := t.TempDir()

	// Create a valid Go file to build
	testFile := filepath.Join(tempDir, "test.go")
	testCode := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Create builder with custom config
	config := DefaultBuilderConfig()
	config.OutputPath = tempDir
	config.ArtifactDir = filepath.Join(tempDir, "artifacts")
	config.BuildStrategy = StrategyUnified
	config.ValidationLevel = ValidationSyntax

	builder := NewWithConfig(config)
	ctx := createTestContext(t)

	// Init
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Process
	if err := builder.Process(ctx); err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	// Verify results were stored in context
	results, ok := ctx.Get("builder.results")
	if !ok {
		t.Error("Results were not stored in context")
	}

	resultList, ok := results.([]*BuildResult)
	if !ok || len(resultList) == 0 {
		t.Error("Results have wrong type or are empty")
	}
}

func TestBuilderProcessPerTarget(t *testing.T) {
	// Create test directory
	tempDir := t.TempDir()

	// Create target directories
	target1Dir := filepath.Join(tempDir, "target1")
	target2Dir := filepath.Join(tempDir, "target2")

	if err := os.MkdirAll(target1Dir, 0755); err != nil {
		t.Fatalf("Failed to create target1 directory: %v", err)
	}
	if err := os.MkdirAll(target2Dir, 0755); err != nil {
		t.Fatalf("Failed to create target2 directory: %v", err)
	}

	// Create valid Go files in each target
	testCode := `package testpkg

type Model struct {
	ID int64
}
`
	if err := os.WriteFile(filepath.Join(target1Dir, "model1.go"), []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(target2Dir, "model2.go"), []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Create builder with custom config
	config := DefaultBuilderConfig()
	config.OutputPath = tempDir
	config.ArtifactDir = filepath.Join(tempDir, "artifacts")
	config.BuildStrategy = StrategyPerTarget
	config.ValidationLevel = ValidationSyntax
	config.AddTarget("target1", target1Dir, "testpkg", true)
	config.AddTarget("target2", target2Dir, "testpkg", true)

	builder := NewWithConfig(config)
	ctx := createTestContext(t)

	// Init
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Process
	if err := builder.Process(ctx); err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	// Verify results
	results, ok := ctx.Get("builder.results")
	if !ok {
		t.Fatal("Results were not stored in context")
	}

	resultList, ok := results.([]*BuildResult)
	if !ok {
		t.Fatal("Results have wrong type")
	}

	if len(resultList) != 2 {
		t.Errorf("Expected 2 results, got %d", len(resultList))
	}
}

func TestBuilderShutdown(t *testing.T) {
	builder := New()
	ctx := createTestContext(t)

	// Add some test results
	builder.collector.Add(NewBuildResult("test", "", nil, 0))

	// Test Shutdown
	if err := builder.Shutdown(ctx); err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}

	// Verify collector was cleared
	if !builder.collector.IsEmpty() {
		t.Error("Collector was not cleared after shutdown")
	}
}

func TestBuilderGetters(t *testing.T) {
	config := DefaultBuilderConfig()
	builder := NewWithConfig(config)

	// Test GetConfig
	if builder.GetConfig() != config {
		t.Error("GetConfig() returned wrong config")
	}

	// Test GetCollector
	if builder.GetCollector() == nil {
		t.Error("GetCollector() returned nil")
	}

	// Initialize to get compiler, validator, and artifact manager
	ctx := createTestContext(t)
	tempDir := t.TempDir()
	config.OutputPath = tempDir
	config.ArtifactDir = filepath.Join(tempDir, "artifacts")

	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Test GetCompiler
	if builder.GetCompiler() == nil {
		t.Error("GetCompiler() returned nil after init")
	}

	// Test GetValidator
	if builder.GetValidator() == nil {
		t.Error("GetValidator() returned nil after init")
	}

	// Test GetArtifactManager
	if builder.GetArtifactManager() == nil {
		t.Error("GetArtifactManager() returned nil after init")
	}
}

// Helper function to create test context
func createTestContext(t *testing.T) *core.Context {
	t.Helper()

	config := config.DefaultConfig()
	config.Logging.Level = "error" // Reduce noise in tests

	logger := core.NewLogger(config.Logging)
	ctx := core.NewContext(config, logger)

	return ctx
}
