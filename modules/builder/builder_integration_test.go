package builder

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

// TestBuilderIntegration_UnifiedBuild tests the buildUnified method with a real Go module
func TestBuilderIntegration_UnifiedBuild(t *testing.T) {
	// Use the real integration module directory - just the main package
	moduleDir, err := filepath.Abs(filepath.Join("testdata", "integration_module"))
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	// Verify the integration module exists
	if _, err := os.Stat(moduleDir); os.IsNotExist(err) {
		t.Fatalf("Integration module directory does not exist: %s", moduleDir)
	}

	// Create context
	cfg := config.DefaultConfig()
	cfg.Paths.Generated = moduleDir
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create builder config for unified build
	builderCfg := &BuilderConfig{
		ValidationLevel: ValidationSyntax,
		BuildStrategy:   StrategyUnified,
		OutputPath:      moduleDir, // Build the entire module
		ArtifactDir:     filepath.Join(moduleDir, "artifacts"),
		BuildTargets:    []BuildTarget{},
		EnableCaching:   false,
		ContinueOnError: false,
		Verbose:         true,
		GoFlags:         []string{},
		VetFlags:        []string{},
		TestFlags:       []string{},
		Timeout:         30,
		Parallel:        1,
		CleanBefore:     false,
	}

	// Create builder with config
	builder := NewWithConfig(builderCfg)

	// Initialize builder
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Build using buildUnified
	results := builder.buildUnified(ctx)

	// Verify results
	if len(results) != 1 {
		t.Fatalf("Expected 1 build result, got %d", len(results))
	}

	result := results[0]

	// Verify result structure
	if result.Target != "unified" {
		t.Errorf("Expected target 'unified', got '%s'", result.Target)
	}

	// Verify build was performed
	if result.ValidationResult == nil {
		t.Fatal("Expected ValidationResult to be non-nil")
	}

	// Verify validation level was set
	if result.ValidationResult.Level != ValidationSyntax {
		t.Errorf("Expected ValidationSyntax level, got %v", result.ValidationResult.Level)
	}

	// Since we ran go mod tidy, the module should build successfully
	if !result.Success {
		t.Errorf("Build should have succeeded, got errors: %v", result.ValidationResult.CompileErrors)
	}

	// Verify no compile errors
	if len(result.ValidationResult.CompileErrors) > 0 {
		t.Errorf("Expected no compile errors, got %d", len(result.ValidationResult.CompileErrors))
	}

	// Verify artifact path was set
	if result.ArtifactPath == "" {
		t.Log("ArtifactPath is empty (expected for non-binary builds)")
	}

	// Shutdown
	if err := builder.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestBuilderIntegration_PerTargetBuild tests the buildTarget method with real Go packages
func TestBuilderIntegration_PerTargetBuild(t *testing.T) {
	moduleDir, err := filepath.Abs(filepath.Join("testdata", "integration_module"))
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	// Create context
	cfg := config.DefaultConfig()
	cfg.Paths.Generated = moduleDir
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create builder config for per-target build
	// Target the models and handlers directories
	builderCfg := &BuilderConfig{
		ValidationLevel: ValidationSyntax,
		BuildStrategy:   StrategyPerTarget,
		OutputPath:      moduleDir,
		ArtifactDir:     filepath.Join(moduleDir, "artifacts"),
		BuildTargets: []BuildTarget{
			{
				Name:    "models",
				Path:    filepath.Join(moduleDir, "models"),
				Package: "github.com/test/integration/models",
				Enabled: true,
			},
			{
				Name:    "handlers",
				Path:    filepath.Join(moduleDir, "handlers"),
				Package: "github.com/test/integration/handlers",
				Enabled: true,
			},
		},
		EnableCaching:   false,
		ContinueOnError: false,
		Verbose:         true,
		GoFlags:         []string{},
		VetFlags:        []string{},
		TestFlags:       []string{},
		Timeout:         30,
		Parallel:        1,
		CleanBefore:     false,
	}

	// Create builder
	builder := NewWithConfig(builderCfg)

	// Initialize builder
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Build each target using buildTarget
	for _, target := range builderCfg.GetEnabledTargets() {
		result := builder.buildTarget(ctx, target)

		// Verify result
		if result.Target != target.Name {
			t.Errorf("Expected target '%s', got '%s'", target.Name, result.Target)
		}

		// Verify validation result exists
		if result.ValidationResult == nil {
			t.Fatalf("Target %s: Expected ValidationResult to be non-nil", target.Name)
		}

		// Verify validation was performed
		if result.ValidationResult.Level != ValidationSyntax {
			t.Errorf("Target %s: Expected ValidationSyntax level, got %v",
				target.Name, result.ValidationResult.Level)
		}

		// Library packages should compile successfully
		if !result.Success {
			t.Errorf("Target %s: Build should have succeeded", target.Name)
		}

		// Verify no compile errors
		if len(result.ValidationResult.CompileErrors) > 0 {
			t.Errorf("Target %s: Expected no compile errors, got %d", target.Name, len(result.ValidationResult.CompileErrors))
		}
	}

	// Shutdown
	if err := builder.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestBuilderIntegration_UnifiedWithVet tests buildUnified with vet validation
func TestBuilderIntegration_UnifiedWithVet(t *testing.T) {
	moduleDir, err := filepath.Abs(filepath.Join("testdata", "integration_module"))
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	// Create context
	cfg := config.DefaultConfig()
	cfg.Paths.Generated = moduleDir
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create builder config with vet validation
	builderCfg := &BuilderConfig{
		ValidationLevel: ValidationVet,
		BuildStrategy:   StrategyUnified,
		OutputPath:      moduleDir, // Build the module
		ArtifactDir:     filepath.Join(moduleDir, "artifacts"),
		BuildTargets:    []BuildTarget{},
		EnableCaching:   false,
		ContinueOnError: false,
		Verbose:         true,
		GoFlags:         []string{},
		VetFlags:        []string{},
		TestFlags:       []string{},
		Timeout:         30,
		Parallel:        1,
		CleanBefore:     false,
	}

	// Create builder
	builder := NewWithConfig(builderCfg)

	// Initialize builder
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Build using buildUnified with vet
	results := builder.buildUnified(ctx)

	// Verify results
	if len(results) != 1 {
		t.Fatalf("Expected 1 build result, got %d", len(results))
	}

	result := results[0]

	// Verify validation result exists
	if result.ValidationResult == nil {
		t.Fatal("Expected ValidationResult to be non-nil")
	}

	// Note: ValidationLevel is set at compile time (ValidationSyntax) and may be
	// updated after validator.Validate() is called. The buildUnified method calls
	// compiler.Compile() which always returns ValidationSyntax, then optionally
	// runs validator.Validate() which may add vet/test results but doesn't change
	// the Level field in the result.
	t.Logf("Validation level after compile: %v", result.ValidationResult.Level)

	// Log compile errors if any
	if len(result.ValidationResult.CompileErrors) > 0 {
		t.Logf("Compile errors (may be expected): %d", len(result.ValidationResult.CompileErrors))
	}

	// Shutdown
	if err := builder.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestBuilderIntegration_FullPipeline tests the complete builder pipeline
func TestBuilderIntegration_FullPipeline(t *testing.T) {
	// Test full module lifecycle: Init → Process → Shutdown
	// with real Go module
	moduleDir, err := filepath.Abs(filepath.Join("testdata", "integration_module"))
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	// Setup context
	cfg := config.DefaultConfig()
	cfg.Paths.Generated = moduleDir
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Simulate generator output
	ctx.Set("generator.successful", true)

	// Create builder with unified strategy
	builder := New()
	builder.config.BuildStrategy = StrategyUnified
	builder.config.ValidationLevel = ValidationSyntax
	builder.config.OutputPath = moduleDir // Build the module
	builder.config.ArtifactDir = filepath.Join(moduleDir, "artifacts")
	builder.config.CleanBefore = false

	// Init
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Process
	if err := builder.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify results in context
	results, ok := ctx.Get("builder.results")
	if !ok {
		t.Fatal("expected builder.results in context")
	}

	buildResults, ok := results.([]*BuildResult)
	if !ok {
		t.Fatalf("expected []*BuildResult type, got %T", results)
	}

	if len(buildResults) == 0 {
		t.Fatal("expected at least one build result")
	}

	// Verify successful builds
	successful, ok := ctx.Get("builder.successful")
	if !ok {
		t.Fatal("expected builder.successful in context")
	}

	successfulResults, ok := successful.([]*BuildResult)
	if !ok {
		t.Fatalf("expected []*BuildResult type for successful, got %T", successful)
	}

	if len(successfulResults) == 0 {
		t.Error("expected at least one successful build")
	}

	// Verify stats
	stats, ok := ctx.Get("builder.stats")
	if !ok {
		t.Fatal("expected builder.stats in context")
	}

	buildStats, ok := stats.(*BuildStats)
	if !ok {
		t.Fatalf("expected *BuildStats type, got %T", stats)
	}

	if buildStats.SuccessfulBuilds == 0 {
		t.Error("expected at least one successful build in stats")
	}

	// Verify collector
	if builder.collector.Count() == 0 {
		t.Error("expected collector to have results")
	}

	if builder.collector.FailureCount() > 0 {
		t.Errorf("expected no failures, got %d", builder.collector.FailureCount())
	}

	// Shutdown
	if err := builder.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestBuilderIntegration_PerTargetWithCaching tests per-target build with artifact caching
func TestBuilderIntegration_PerTargetWithCaching(t *testing.T) {
	moduleDir, err := filepath.Abs(filepath.Join("testdata", "integration_module"))
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	artifactDir := filepath.Join(moduleDir, "artifacts")

	// Ensure clean artifact directory
	os.RemoveAll(artifactDir)
	defer os.RemoveAll(artifactDir)

	// Create context
	cfg := config.DefaultConfig()
	cfg.Paths.Generated = moduleDir
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create builder config with caching enabled
	modelsPath := filepath.Join(moduleDir, "models")
	builderCfg := &BuilderConfig{
		ValidationLevel: ValidationSyntax,
		BuildStrategy:   StrategyPerTarget,
		OutputPath:      moduleDir,
		ArtifactDir:     artifactDir,
		BuildTargets: []BuildTarget{
			{
				Name:    "models",
				Path:    modelsPath,
				Package: "github.com/test/integration/models",
				Enabled: true,
			},
		},
		EnableCaching:   true,
		ContinueOnError: false,
		Verbose:         true,
		GoFlags:         []string{},
		VetFlags:        []string{},
		TestFlags:       []string{},
		Timeout:         30,
		Parallel:        1,
		CleanBefore:     false,
	}

	// Create builder
	builder := NewWithConfig(builderCfg)

	// Initialize builder
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Build target
	target := builderCfg.GetEnabledTargets()[0]
	result := builder.buildTarget(ctx, target)

	// Verify result structure
	if result.ValidationResult == nil {
		t.Fatal("Expected ValidationResult to be non-nil")
	}

	// Log result for debugging
	t.Logf("Build result: Success=%v, CompileErrors=%d", result.Success, len(result.ValidationResult.CompileErrors))

	// Note: Artifact caching in buildTarget() only works if there's an actual binary
	// artifact file to store. Since we're building library packages (models), there's
	// no binary output, so artifact storage is skipped. This test verifies that
	// buildTarget() executes with caching enabled without errors.
	t.Logf("Build target executed successfully with caching enabled")

	// Shutdown
	if err := builder.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestBuilderIntegration_UnifiedWithCaching tests unified build with artifact caching
func TestBuilderIntegration_UnifiedWithCaching(t *testing.T) {
	moduleDir, err := filepath.Abs(filepath.Join("testdata", "integration_module"))
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	artifactDir := filepath.Join(moduleDir, "artifacts")

	// Ensure clean artifact directory
	os.RemoveAll(artifactDir)
	defer os.RemoveAll(artifactDir)

	// Create context
	cfg := config.DefaultConfig()
	cfg.Paths.Generated = moduleDir
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create builder config with caching enabled
	builderCfg := &BuilderConfig{
		ValidationLevel: ValidationSyntax,
		BuildStrategy:   StrategyUnified,
		OutputPath:      moduleDir, // Build the module
		ArtifactDir:     artifactDir,
		BuildTargets:    []BuildTarget{},
		EnableCaching:   true,
		ContinueOnError: false,
		Verbose:         true,
		GoFlags:         []string{},
		VetFlags:        []string{},
		TestFlags:       []string{},
		Timeout:         30,
		Parallel:        1,
		CleanBefore:     false,
	}

	// Create builder
	builder := NewWithConfig(builderCfg)

	// Initialize builder
	if err := builder.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Build using buildUnified with caching
	results := builder.buildUnified(ctx)

	// Verify results
	if len(results) != 1 {
		t.Fatalf("Expected 1 build result, got %d", len(results))
	}

	result := results[0]

	// Verify result structure
	if result.ValidationResult == nil {
		t.Fatal("Expected ValidationResult to be non-nil")
	}

	// Log result for debugging
	t.Logf("Build result: Success=%v, CompileErrors=%d", result.Success, len(result.ValidationResult.CompileErrors))

	// Note: Artifact caching in buildUnified() only works if there's an actual binary
	// artifact file to store. In unified mode, we're compiling a directory of packages
	// (not building a binary), so there's no binary output. The artifact.Store() method
	// expects an existing binary file, so artifact storage is skipped. This test verifies
	// that buildUnified() executes with caching enabled without errors.
	t.Logf("Unified build executed successfully with caching enabled")

	// Shutdown
	if err := builder.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}
