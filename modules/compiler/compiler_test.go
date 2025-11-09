package compiler

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

func TestCompilerModule_Name(t *testing.T) {
	module := New()
	if got := module.Name(); got != "compiler" {
		t.Errorf("Name() = %v, want %v", got, "compiler")
	}
}

func TestCompilerModule_DependsOn(t *testing.T) {
	module := New()
	deps := module.DependsOn()

	if len(deps) != 1 {
		t.Errorf("DependsOn() length = %v, want %v", len(deps), 1)
	}

	if deps[0] != "builder" {
		t.Errorf("DependsOn()[0] = %v, want %v", deps[0], "builder")
	}
}

func TestCompilerModule_Priority(t *testing.T) {
	module := New()
	if got := module.Priority(); got != core.PriorityCritical {
		t.Errorf("Priority() = %v, want %v", got, core.PriorityCritical)
	}
}

func TestCompilerModule_Init(t *testing.T) {
	// Create temp directory for output
	tmpDir := t.TempDir()

	module := NewWithConfig(&CompilerConfig{
		Targets: []PlatformTarget{
			{OS: "linux", Arch: "amd64"},
		},
		MainPackages: []string{"."},
		OutputDir:    filepath.Join(tmpDir, "dist"),
		Version:      "1.0.0",
		BuildFlags:   []string{"-trimpath"},
		Parallel:     2,
	})

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Verify output directory was created
	if _, err := os.Stat(module.config.OutputDir); os.IsNotExist(err) {
		t.Errorf("Output directory was not created")
	}

	// Verify stamper was initialized
	if module.stamper == nil {
		t.Error("Version stamper was not initialized")
	}

	// Verify executor was initialized
	if module.executor == nil {
		t.Error("Build executor was not initialized")
	}
}

func TestCompilerModule_InitWithInvalidConfig(t *testing.T) {
	module := NewWithConfig(&CompilerConfig{
		Targets:      []PlatformTarget{}, // Empty - should fail validation
		MainPackages: []string{"."},
		OutputDir:    "dist",
	})

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	if err := module.Init(ctx); err == nil {
		t.Error("Init() expected error for empty targets, got nil")
	}
}

func TestCompilerModule_Process(t *testing.T) {
	// This test requires a real Go project, so we'll create a minimal one
	tmpDir := t.TempDir()

	// Create a simple main.go
	mainGo := filepath.Join(tmpDir, "main.go")
	content := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	if err := os.WriteFile(mainGo, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create main.go: %v", err)
	}

	// Create go.mod
	goMod := filepath.Join(tmpDir, "go.mod")
	modContent := `module testapp

go 1.22
`
	if err := os.WriteFile(goMod, []byte(modContent), 0644); err != nil {
		t.Fatalf("Failed to create go.mod: %v", err)
	}

	distDir := filepath.Join(tmpDir, "dist")

	module := NewWithConfig(&CompilerConfig{
		Targets: []PlatformTarget{
			{OS: "linux", Arch: "amd64"},
		},
		MainPackages: []string{"."},
		OutputDir:    distDir,
		Version:      "1.0.0-test",
		BuildFlags:   []string{"-trimpath"},
		Parallel:     1,
		Timeout:      60,
	})

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Change to temp directory for build
	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	// Initialize
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Process
	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	// Verify result was stored in context
	resultData, ok := ctx.Get("compiler.result")
	if !ok {
		t.Fatal("compiler.result not found in context")
	}

	result, ok := resultData.(*CompilationResult)
	if !ok {
		t.Fatal("compiler.result has wrong type")
	}

	// Verify compilation was successful
	if !result.Success {
		t.Errorf("Compilation failed: %v", result.Errors)
	}

	// Verify binaries were created
	if len(result.Binaries) == 0 {
		t.Error("No binaries were created")
	}

	// Verify binary file exists
	for _, binary := range result.Binaries {
		if _, err := os.Stat(binary.Path); os.IsNotExist(err) {
			t.Errorf("Binary file does not exist: %s", binary.Path)
		}
	}

	// Verify statistics
	if result.Stats.SuccessfulBuilds != 1 {
		t.Errorf("SuccessfulBuilds = %d, want 1", result.Stats.SuccessfulBuilds)
	}

	if result.Stats.TotalSize == 0 {
		t.Error("TotalSize is 0, expected > 0")
	}
}

func TestCompilerModule_ProcessWithMissingPackage(t *testing.T) {
	tmpDir := t.TempDir()

	module := NewWithConfig(&CompilerConfig{
		Targets: []PlatformTarget{
			{OS: "linux", Arch: "amd64"},
		},
		MainPackages:    []string{"/nonexistent/package"},
		OutputDir:       filepath.Join(tmpDir, "dist"),
		Version:         "1.0.0",
		Parallel:        1,
		ContinueOnError: false, // Fail fast
	})

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	// Process should fail
	if err := module.Process(ctx); err == nil {
		t.Error("Process() expected error for nonexistent package, got nil")
	}
}

func TestCompilerModule_ProcessMultiplePlatforms(t *testing.T) {
	// Create a simple Go project
	tmpDir := t.TempDir()

	mainGo := filepath.Join(tmpDir, "main.go")
	content := `package main

func main() {}
`
	if err := os.WriteFile(mainGo, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create main.go: %v", err)
	}

	goMod := filepath.Join(tmpDir, "go.mod")
	modContent := `module testapp

go 1.22
`
	if err := os.WriteFile(goMod, []byte(modContent), 0644); err != nil {
		t.Fatalf("Failed to create go.mod: %v", err)
	}

	distDir := filepath.Join(tmpDir, "dist")

	module := NewWithConfig(&CompilerConfig{
		Targets: []PlatformTarget{
			{OS: "linux", Arch: "amd64"},
			{OS: "darwin", Arch: "amd64"},
			{OS: "windows", Arch: "amd64"},
		},
		MainPackages: []string{"."},
		OutputDir:    distDir,
		Version:      "1.0.0",
		Parallel:     2,
		Timeout:      120,
	})

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Change to temp directory for build
	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	// Verify result
	resultData, _ := ctx.Get("compiler.result")
	result := resultData.(*CompilationResult)

	// Should have 3 binaries (one per platform)
	if len(result.Binaries) != 3 {
		t.Errorf("Expected 3 binaries, got %d", len(result.Binaries))
	}

	// Verify each platform was built
	platforms := make(map[string]bool)
	for _, binary := range result.Binaries {
		platforms[binary.Platform.String()] = true
	}

	expected := []string{"linux/amd64", "darwin/amd64", "windows/amd64"}
	for _, platform := range expected {
		if !platforms[platform] {
			t.Errorf("Platform %s was not built", platform)
		}
	}
}

func TestCompilerModule_Shutdown(t *testing.T) {
	module := New()

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	if err := module.Shutdown(ctx); err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}
}

func TestNew(t *testing.T) {
	module := New()

	if module == nil {
		t.Fatal("New() returned nil")
	}

	if module.config == nil {
		t.Error("Default config was not set")
	}
}

func TestNewWithConfig(t *testing.T) {
	config := &CompilerConfig{
		Targets: []PlatformTarget{
			{OS: "linux", Arch: "amd64"},
		},
		MainPackages: []string{"."},
		OutputDir:    "dist",
	}

	module := NewWithConfig(config)

	if module == nil {
		t.Fatal("NewWithConfig() returned nil")
	}

	if module.config != config {
		t.Error("Custom config was not set")
	}
}
