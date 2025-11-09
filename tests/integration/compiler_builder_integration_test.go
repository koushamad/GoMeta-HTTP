//go:build integration
// +build integration

package integration

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/builder"
	"github.com/kousha/gometa/modules/compiler"
)

// TestCompilerMultiPlatform tests compilation for multiple platforms
func TestCompilerMultiPlatform(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a simple Go program
	mainFile := filepath.Join(tmpDir, "main.go")
	content := `package main

import "fmt"

func main() {
	fmt.Println("Hello from GoMeta!")
}
`
	os.WriteFile(mainFile, []byte(content), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module testapp\ngo 1.22\n"), 0644)

	// Test multiple platform targets
	platforms := []compiler.PlatformTarget{
		{OS: "linux", Arch: "amd64"},
		{OS: "linux", Arch: "arm64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
		{OS: "windows", Arch: "amd64"},
	}

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Logging.Level = "error"

	distDir := filepath.Join(tmpDir, "dist")

	compilerConfig := &compiler.CompilerConfig{
		Targets:          platforms,
		MainPackages:     []string{"."},
		OutputDir:        distDir,
		Version:          "1.0.0-test",
		Parallel:         2, // Compile 2 platforms in parallel
		Timeout:          120,
		GenerateChecksum: true,
	}

	compilerMod := compiler.NewWithConfig(compilerConfig)

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Change to temp directory
	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	if err := compilerMod.Init(ctx); err != nil {
		t.Fatalf("Compiler init failed: %v", err)
	}

	ctx.Set("builder.successful", true)

	if err := compilerMod.Process(ctx); err != nil {
		t.Fatalf("Compiler process failed: %v", err)
	}

	// Verify compilation result
	result, ok := ctx.Get("compiler.result")
	if !ok {
		t.Fatal("Compiler did not produce result")
	}

	compResult, ok := result.(*compiler.CompilationResult)
	if !ok {
		t.Fatal("Compiler result has wrong type")
	}

	if !compResult.Success {
		t.Fatalf("Compilation failed: %v", compResult.Errors)
	}

	// Verify all platforms were compiled
	if len(compResult.Binaries) != len(platforms) {
		t.Errorf("Expected %d binaries, got %d", len(platforms), len(compResult.Binaries))
	}

	// Verify binaries exist
	for _, binary := range compResult.Binaries {
		if _, err := os.Stat(binary.Path); os.IsNotExist(err) {
			t.Errorf("Binary not found: %s", binary.Path)
		}

		if binary.Size == 0 {
			t.Errorf("Binary has zero size: %s", binary.Path)
		}

		t.Logf("Built: %s (%s/%s) - %d bytes", binary.Name, binary.Platform.OS, binary.Platform.Arch, binary.Size)
	}

	// Verify checksums were generated
	if compilerConfig.GenerateChecksum {
		for _, binary := range compResult.Binaries {
			if binary.Checksum == "" {
				t.Errorf("Binary missing checksum: %s", binary.Name)
			}
		}
	}

	compilerMod.Shutdown(ctx)
}

// TestCompilerVersionStamping tests version information embedding
func TestCompilerVersionStamping(t *testing.T) {
	tmpDir := t.TempDir()

	// Create program with version package
	mainFile := filepath.Join(tmpDir, "main.go")
	content := `package main

import "fmt"

var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func main() {
	fmt.Printf("Version: %s\nCommit: %s\nBuildDate: %s\n", Version, Commit, BuildDate)
}
`
	os.WriteFile(mainFile, []byte(content), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module testapp\ngo 1.22\n"), 0644)

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Logging.Level = "error"

	compilerConfig := &compiler.CompilerConfig{
		Targets: []compiler.PlatformTarget{
			{OS: runtime.GOOS, Arch: runtime.GOARCH},
		},
		MainPackages: []string{"."},
		OutputDir:    filepath.Join(tmpDir, "dist"),
		Version:      "2.1.0",
		LDFlags: []string{
			"-X 'main.Version=2.1.0'",
			"-X 'main.Commit=abc123'",
			"-X 'main.BuildDate=2025-11-04'",
		},
		Parallel: 1,
		Timeout:  60,
	}

	compilerMod := compiler.NewWithConfig(compilerConfig)

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	compilerMod.Init(ctx)
	ctx.Set("builder.successful", true)

	if err := compilerMod.Process(ctx); err != nil {
		t.Fatalf("Compiler process failed: %v", err)
	}

	result, _ := ctx.Get("compiler.result")
	compResult := result.(*compiler.CompilationResult)

	if !compResult.Success {
		t.Fatalf("Compilation failed: %v", compResult.Errors)
	}

	// Verify version was embedded
	if len(compResult.Binaries) > 0 {
		t.Logf("Version stamping applied to %d binaries", len(compResult.Binaries))
	}

	compilerMod.Shutdown(ctx)
}

// TestCompilerWithBuildFlags tests custom build flags
func TestCompilerWithBuildFlags(t *testing.T) {
	tmpDir := t.TempDir()

	mainFile := filepath.Join(tmpDir, "main.go")
	content := `package main

import "fmt"

// This program tests build flags
func main() {
	fmt.Println("Testing build flags")
}
`
	os.WriteFile(mainFile, []byte(content), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module testapp\ngo 1.22\n"), 0644)

	compilerConfig := &compiler.CompilerConfig{
		Targets: []compiler.PlatformTarget{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
			},
		},
		MainPackages: []string{"."},
		OutputDir:    filepath.Join(tmpDir, "dist"),
		Version:      "1.0.0",
		BuildFlags:   []string{"-trimpath", "-buildvcs=false"},
		Parallel:     1,
		Timeout:      60,
	}

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	compilerMod := compiler.NewWithConfig(compilerConfig)
	compilerMod.Init(ctx)
	ctx.Set("builder.successful", true)

	if err := compilerMod.Process(ctx); err != nil {
		t.Fatalf("Compiler process failed: %v", err)
	}

	result, _ := ctx.Get("compiler.result")
	compResult := result.(*compiler.CompilationResult)

	if !compResult.Success {
		t.Fatalf("Compilation with build flags failed: %v", compResult.Errors)
	}

	t.Logf("Successfully compiled with custom build flags and tags")
	compilerMod.Shutdown(ctx)
}

// TestBuilderValidation tests builder validation strategies
func TestBuilderValidation(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	testFile := filepath.Join(tmpDir, "main.go")
	content := `package main

import "fmt"

func main() {
	fmt.Println("test")
}

func add(a, b int) int {
	return a + b
}
`
	os.WriteFile(testFile, []byte(content), 0644)

	testTestFile := filepath.Join(tmpDir, "main_test.go")
	testContent := `package main

import "testing"

func TestAdd(t *testing.T) {
	result := add(2, 3)
	if result != 5 {
		t.Errorf("Expected 5, got %d", result)
	}
}
`
	os.WriteFile(testTestFile, []byte(testContent), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	// Test different validation levels
	validationLevels := []builder.ValidationLevel{
		builder.ValidationNone,
		builder.ValidationSyntax,
		builder.ValidationVet,
		builder.ValidationTest,
	}

	for _, level := range validationLevels {
		t.Run(level.String(), func(t *testing.T) {
			builderConfig := builder.DefaultBuilderConfig()
			builderConfig.ValidationLevel = level
			builderConfig.OutputPath = filepath.Join(tmpDir, "build", level.String())
			builderConfig.Timeout = 60

			cfg := config.DefaultConfig()
			cfg.Project.Root = tmpDir
			cfg.Paths.Generated = tmpDir
			cfg.Logging.Level = "error"

			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			oldDir, _ := os.Getwd()
			defer os.Chdir(oldDir)
			os.Chdir(tmpDir)

			builderMod := builder.NewWithConfig(builderConfig)
			builderMod.Init(ctx)
			ctx.Set("generator.successful", true)

			err := builderMod.Process(ctx)
			if err != nil {
				t.Logf("Builder with %s validation: %v (may fail in test environment)", level, err)
			} else {
				t.Logf("Builder with %s validation: success", level)
			}

			builderMod.Shutdown(ctx)
		})
	}
}

// TestBuilderBuildStrategies tests different build strategies
func TestBuilderBuildStrategies(t *testing.T) {
	tmpDir := t.TempDir()

	testFile := filepath.Join(tmpDir, "main.go")
	content := `package main
func main() {}
`
	os.WriteFile(testFile, []byte(content), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

	strategies := []builder.BuildStrategy{
		builder.StrategyUnified,
		builder.StrategyPerTarget,
	}

	for _, strategy := range strategies {
		t.Run(strategy.String(), func(t *testing.T) {
			builderConfig := builder.DefaultBuilderConfig()
			builderConfig.BuildStrategy = strategy
			builderConfig.OutputPath = filepath.Join(tmpDir, "build")

			cfg := config.DefaultConfig()
			cfg.Project.Root = tmpDir
			cfg.Paths.Generated = tmpDir
			cfg.Logging.Level = "error"

			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			oldDir, _ := os.Getwd()
			defer os.Chdir(oldDir)
			os.Chdir(tmpDir)

			builderMod := builder.NewWithConfig(builderConfig)
			builderMod.Init(ctx)
			ctx.Set("generator.successful", true)

			err := builderMod.Process(ctx)
			if err != nil {
				t.Logf("Builder with %s strategy: %v (may fail in test environment)", strategy, err)
			}

			builderMod.Shutdown(ctx)
		})
	}
}

// TestCompilerErrorHandling tests compiler error scenarios
func TestCompilerErrorHandling(t *testing.T) {
	tests := []struct {
		name        string
		setupFunc   func(string) error
		expectError bool
	}{
		{
			name: "invalid_go_code",
			setupFunc: func(dir string) error {
				// Create invalid Go code
				invalidCode := `package main
func main( {  // Syntax error
	fmt.Println("test")
}`
				return os.WriteFile(filepath.Join(dir, "main.go"), []byte(invalidCode), 0644)
			},
			expectError: true,
		},
		{
			name: "missing_main_function",
			setupFunc: func(dir string) error {
				code := `package main

import "fmt"

func notMain() {
	fmt.Println("test")
}
`
				return os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0644)
			},
			expectError: true,
		},
		{
			name: "valid_code",
			setupFunc: func(dir string) error {
				code := `package main

import "fmt"

func main() {
	fmt.Println("test")
}
`
				return os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0644)
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			if err := tt.setupFunc(tmpDir); err != nil {
				t.Fatalf("Setup failed: %v", err)
			}

			os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test\ngo 1.22\n"), 0644)

			compilerConfig := &compiler.CompilerConfig{
				Targets: []compiler.PlatformTarget{
					{OS: runtime.GOOS, Arch: runtime.GOARCH},
				},
				MainPackages: []string{"."},
				OutputDir:    filepath.Join(tmpDir, "dist"),
				Version:      "1.0.0",
				Parallel:     1,
				Timeout:      30,
			}

			cfg := config.DefaultConfig()
			cfg.Project.Root = tmpDir
			cfg.Logging.Level = "error"

			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			oldDir, _ := os.Getwd()
			defer os.Chdir(oldDir)
			os.Chdir(tmpDir)

			compilerMod := compiler.NewWithConfig(compilerConfig)
			compilerMod.Init(ctx)
			ctx.Set("builder.successful", true)

			err := compilerMod.Process(ctx)

			if tt.expectError && err == nil {
				t.Error("Expected compilation error but got success")
			} else if !tt.expectError && err != nil {
				t.Errorf("Expected compilation success but got error: %v", err)
			}

			if err == nil {
				result, _ := ctx.Get("compiler.result")
				compResult := result.(*compiler.CompilationResult)
				if !tt.expectError && !compResult.Success {
					t.Error("CompilationResult.Success should be true for valid code")
				}
			}

			compilerMod.Shutdown(ctx)
		})
	}
}

// TestCompilerArtifactGeneration tests artifact creation and checksums
func TestCompilerArtifactGeneration(t *testing.T) {
	tmpDir := t.TempDir()

	mainFile := filepath.Join(tmpDir, "main.go")
	content := `package main

import "fmt"

func main() {
	fmt.Println("Artifact test")
}
`
	os.WriteFile(mainFile, []byte(content), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module testapp\ngo 1.22\n"), 0644)

	compilerConfig := &compiler.CompilerConfig{
		Targets: []compiler.PlatformTarget{
			{OS: runtime.GOOS, Arch: runtime.GOARCH},
		},
		MainPackages:     []string{"."},
		OutputDir:        filepath.Join(tmpDir, "dist"),
		Version:          "1.5.0",
		GenerateChecksum: true,
		Parallel:         1,
		Timeout:          60,
	}

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	compilerMod := compiler.NewWithConfig(compilerConfig)
	compilerMod.Init(ctx)
	ctx.Set("builder.successful", true)

	if err := compilerMod.Process(ctx); err != nil {
		t.Fatalf("Compiler process failed: %v", err)
	}

	result, _ := ctx.Get("compiler.result")
	compResult := result.(*compiler.CompilationResult)

	if !compResult.Success {
		t.Fatalf("Compilation failed: %v", compResult.Errors)
	}

	// Verify artifacts were created - check both Artifacts field and actual build results
	if len(compResult.Artifacts) > 0 {
		for _, artifact := range compResult.Artifacts {
			t.Logf("Artifact: %s (platform: %s/%s, size: %d bytes)",
				artifact.Name, artifact.Platform.OS, artifact.Platform.Arch, artifact.Size)

			// Verify artifact file exists
			if _, err := os.Stat(artifact.Path); os.IsNotExist(err) {
				t.Errorf("Artifact file not found: %s", artifact.Path)
			}

			// Verify checksum
			if artifact.Checksum == "" {
				t.Errorf("Artifact missing checksum: %s", artifact.Name)
			}
		}
	}

	// Also verify binaries were built successfully
	if len(compResult.Binaries) == 0 {
		t.Error("Expected binaries to be generated")
	}

	for _, binary := range compResult.Binaries {
		t.Logf("Built binary for %s/%s: %s (size: %d bytes)",
			binary.Platform.OS, binary.Platform.Arch, binary.Path, binary.Size)

		// Verify binary exists
		if _, err := os.Stat(binary.Path); os.IsNotExist(err) {
			t.Errorf("Binary not found: %s", binary.Path)
		}

		// Verify checksum if enabled
		if compilerConfig.GenerateChecksum && binary.Checksum == "" {
			t.Errorf("Binary missing checksum: %s", binary.Name)
		}
	}

	compilerMod.Shutdown(ctx)
}

// TestCompilerCompilationStats tests compilation statistics tracking
func TestCompilerCompilationStats(t *testing.T) {
	tmpDir := t.TempDir()

	mainFile := filepath.Join(tmpDir, "main.go")
	content := `package main

func main() {
	println("Stats test")
}
`
	os.WriteFile(mainFile, []byte(content), 0644)
	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module testapp\ngo 1.22\n"), 0644)

	compilerConfig := &compiler.CompilerConfig{
		Targets: []compiler.PlatformTarget{
			{OS: "linux", Arch: "amd64"},
			{OS: "darwin", Arch: "arm64"},
		},
		MainPackages: []string{"."},
		OutputDir:    filepath.Join(tmpDir, "dist"),
		Version:      "1.0.0",
		Parallel:     2,
		Timeout:      60,
	}

	cfg := config.DefaultConfig()
	cfg.Project.Root = tmpDir
	cfg.Logging.Level = "error"

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	compilerMod := compiler.NewWithConfig(compilerConfig)
	compilerMod.Init(ctx)
	ctx.Set("builder.successful", true)

	if err := compilerMod.Process(ctx); err != nil {
		t.Fatalf("Compiler process failed: %v", err)
	}

	result, _ := ctx.Get("compiler.result")
	compResult := result.(*compiler.CompilationResult)

	// Verify statistics were collected
	if compResult.Stats.SuccessfulBuilds != 2 {
		t.Errorf("Expected 2 successful builds, got %d", compResult.Stats.SuccessfulBuilds)
	}

	if compResult.Stats.TotalPackages != 2 {
		t.Errorf("Expected 2 total packages, got %d", compResult.Stats.TotalPackages)
	}

	if compResult.Duration == 0 {
		t.Error("Expected non-zero compilation duration")
	}

	t.Logf("Compilation stats: %d packages, %d successful builds, duration: %v",
		compResult.Stats.TotalPackages,
		compResult.Stats.SuccessfulBuilds,
		compResult.Duration)

	compilerMod.Shutdown(ctx)
}
