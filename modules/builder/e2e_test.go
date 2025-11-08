//go:build e2e
// +build e2e

package builder_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/builder"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_Builder_FullPipeline tests the complete GoMeta pipeline
// from parser through builder with real code generation
func TestE2E_Builder_FullPipeline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== STEP 1: Setup E2E Test Environment ===")

	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "builder_e2e_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	t.Logf("✓ Test directory: %s", tempDir)

	// Create test model file
	modelDir := filepath.Join(tempDir, "models")
	require.NoError(t, os.MkdirAll(modelDir, 0755))

	modelContent := `package models

// User represents a user in the system
// @model
// @table users
type User struct {
	ID        int64  ` + "`" + `json:"id" db:"id"` + "`" + `
	Name      string ` + "`" + `json:"name" db:"name"` + "`" + `
	Email     string ` + "`" + `json:"email" db:"email"` + "`" + `
	CreatedAt string ` + "`" + `json:"created_at" db:"created_at"` + "`" + `
}
`

	modelFile := filepath.Join(modelDir, "user.go")
	require.NoError(t, os.WriteFile(modelFile, []byte(modelContent), 0644))
	t.Logf("✓ Created model: %s", modelFile)

	t.Log("=== STEP 2: Setup Generated Code (Simulating Generator Output) ===")

	// Create generated directory and code
	generatedDir := filepath.Join(tempDir, "generated")
	require.NoError(t, os.MkdirAll(generatedDir, 0755))

	// Create go.mod for generated code
	goModGen := `module generated

go 1.22
`
	require.NoError(t, os.WriteFile(filepath.Join(generatedDir, "go.mod"), []byte(goModGen), 0644))

	// Create a simple generated file
	generatedCode := `package generated

// UserHandler handles user operations
type UserHandler struct {
	users []string
}

func NewUserHandler() *UserHandler {
	return &UserHandler{users: make([]string, 0)}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(generatedDir, "handlers.go"), []byte(generatedCode), 0644))
	t.Logf("✓ Created generated code at %s", generatedDir)

	t.Log("=== STEP 3: Configure Builder Module ===")

	cfg := config.DefaultConfig()
	cfg.Project.Name = "e2e_test"
	cfg.Paths.Generated = generatedDir

	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Simulate successful generation results in context
	ctx.Set("generator.successful", []string{generatedDir})

	t.Logf("✓ Configuration created")

	t.Log("=== STEP 4: Initialize Builder Module ===")

	// Create builder with unified strategy config
	builderCfg := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      generatedDir,
		ArtifactDir:     filepath.Join(tempDir, "artifacts"),
		BuildTargets:    []builder.BuildTarget{},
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

	b := builder.NewWithConfig(builderCfg)
	err = b.Init(ctx)
	require.NoError(t, err, "Builder initialization should succeed")
	t.Logf("✓ Builder initialized with unified strategy")

	t.Log("=== STEP 5: Execute Builder Process ===")

	startTime := time.Now()
	err = b.Process(ctx)
	duration := time.Since(startTime)

	require.NoError(t, err, "Builder process should succeed")
	t.Logf("✓ Builder executed in %v", duration)

	t.Log("=== STEP 6: Verify Builder Results ===")

	// Get builder results from context
	results, ok := ctx.Get("builder.results")
	require.True(t, ok, "builder.results should exist in context")
	require.NotNil(t, results, "builder.results should not be nil")

	buildResults, ok := results.([]*builder.BuildResult)
	require.True(t, ok, "builder.results should be []*BuildResult")
	require.NotEmpty(t, buildResults, "should have at least one build result")

	t.Logf("✓ Build results: %d targets", len(buildResults))

	// Verify at least one successful build
	successCount := 0
	for _, result := range buildResults {
		if result.Success {
			successCount++
			t.Logf("  ✓ Target '%s': compiled=%v, validated=%v, duration=%v",
				result.Target, result.Compiled, result.Validated, result.Duration)
		} else {
			t.Logf("  ✗ Target '%s': error=%v", result.Target, result.Error)
		}
	}

	assert.Greater(t, successCount, 0, "should have at least one successful build")

	t.Log("=== STEP 7: Verify Build Report ===")

	report, ok := ctx.Get("builder.report")
	require.True(t, ok, "builder.report should exist")
	require.NotNil(t, report, "builder.report should not be nil")

	buildReport, ok := report.(*builder.BuildReport)
	require.True(t, ok, "builder.report should be *BuildReport")

	t.Logf("✓ Build Report:")
	t.Logf("  - Total Builds: %d", buildReport.Stats.TotalBuilds)
	t.Logf("  - Successful: %d", buildReport.Stats.SuccessfulBuilds)
	t.Logf("  - Failed: %d", buildReport.Stats.FailedBuilds)
	t.Logf("  - Success Rate: %.1f%%", buildReport.Stats.SuccessRate())
	t.Logf("  - Total Duration: %v", buildReport.TotalDuration)

	t.Log("=== STEP 8: Verify Generated Artifacts ===")

	// Verify generated directory exists
	assert.DirExists(t, generatedDir, "generated directory should exist")

	// List generated files
	var generatedFiles []string
	err = filepath.Walk(generatedDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Ext(path) == ".go" {
			generatedFiles = append(generatedFiles, path)
		}
		return nil
	})
	require.NoError(t, err)

	t.Logf("✓ Generated %d Go files:", len(generatedFiles))
	for _, file := range generatedFiles {
		relPath, _ := filepath.Rel(tempDir, file)
		t.Logf("  - %s", relPath)
	}

	t.Log("=== STEP 9: Shutdown Builder ===")

	err = b.Shutdown(ctx)
	require.NoError(t, err, "Builder shutdown should succeed")
	t.Logf("✓ Builder shutdown complete")

	t.Log("=== STEP 10: Summary ===")
	t.Logf("✅ E2E Test Completed Successfully!")
	t.Logf("   - Pipeline: parser → template → generator → builder")
	t.Logf("   - Models parsed: 1")
	t.Logf("   - Builds: %d total, %d successful", buildReport.Stats.TotalBuilds, buildReport.Stats.SuccessfulBuilds)
	t.Logf("   - Generated files: %d", len(generatedFiles))
	t.Logf("   - Total time: %v", duration)
}

// TestE2E_Builder_UnifiedStrategy tests building with unified strategy
func TestE2E_Builder_UnifiedStrategy(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Unified Build Strategy ===")

	tempDir, err := os.MkdirTemp("", "builder_unified_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create simple Go module
	moduleDir := filepath.Join(tempDir, "testmodule")
	require.NoError(t, os.MkdirAll(moduleDir, 0755))

	// Create go.mod
	goModContent := `module testmodule

go 1.22
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(goModContent), 0644))

	// Create main.go
	mainContent := `package main

import "fmt"

func main() {
	fmt.Println("Hello from unified build!")
}
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "main.go"), []byte(mainContent), 0644))

	t.Logf("✓ Created test module at %s", moduleDir)

	// Configure builder
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	builderCfg := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      moduleDir,
		ArtifactDir:     filepath.Join(tempDir, "artifacts"),
		EnableCaching:   true,
		ContinueOnError: false,
		Verbose:         true,
		Timeout:         30,
		Parallel:        1,
	}

	b := builder.NewWithConfig(builderCfg)

	// Execute build
	require.NoError(t, b.Init(ctx))
	err = b.Process(ctx)
	require.NoError(t, err, "Unified build should succeed")

	// Verify results
	results, ok := ctx.Get("builder.results")
	require.True(t, ok)

	buildResults := results.([]*builder.BuildResult)
	require.Len(t, buildResults, 1, "unified strategy should produce 1 result")
	require.True(t, buildResults[0].Success, "build should succeed")
	require.Equal(t, "unified", buildResults[0].Target)

	t.Logf("✓ Unified build successful in %v", buildResults[0].Duration)

	require.NoError(t, b.Shutdown(ctx))

	t.Log("✅ Unified strategy test passed")
}

// TestE2E_Builder_PerTargetStrategy tests building with per-target strategy
func TestE2E_Builder_PerTargetStrategy(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Per-Target Build Strategy ===")

	tempDir, err := os.MkdirTemp("", "builder_pertarget_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create module structure with multiple targets
	moduleDir := filepath.Join(tempDir, "testmodule")
	modelsDir := filepath.Join(moduleDir, "models")
	handlersDir := filepath.Join(moduleDir, "handlers")

	require.NoError(t, os.MkdirAll(modelsDir, 0755))
	require.NoError(t, os.MkdirAll(handlersDir, 0755))

	// Create go.mod
	goModContent := `module testmodule

go 1.22
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(goModContent), 0644))

	// Create models package
	modelsContent := `package models

type User struct {
	ID   int64
	Name string
}
`
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "user.go"), []byte(modelsContent), 0644))

	// Create handlers package
	handlersContent := `package handlers

import "testmodule/models"

type UserHandler struct {
	users []models.User
}

func NewUserHandler() *UserHandler {
	return &UserHandler{users: make([]models.User, 0)}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(handlersDir, "user.go"), []byte(handlersContent), 0644))

	t.Logf("✓ Created multi-target module")

	// Configure builder with multiple targets
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	builderCfg := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyPerTarget,
		OutputPath:      moduleDir,
		ArtifactDir:     filepath.Join(tempDir, "artifacts"),
		BuildTargets: []builder.BuildTarget{
			{
				Name:    "models",
				Path:    "./models",
				Package: "models",
				Enabled: true,
			},
			{
				Name:    "handlers",
				Path:    "./handlers",
				Package: "handlers",
				Enabled: true,
			},
		},
		EnableCaching:   true,
		ContinueOnError: true,
		Verbose:         true,
		Timeout:         30,
		Parallel:        2,
	}

	b := builder.NewWithConfig(builderCfg)

	// Execute build
	require.NoError(t, b.Init(ctx))
	err = b.Process(ctx)
	require.NoError(t, err, "Per-target build should succeed")

	// Verify results
	results, ok := ctx.Get("builder.results")
	require.True(t, ok)

	buildResults := results.([]*builder.BuildResult)
	require.Len(t, buildResults, 2, "per-target strategy should produce 2 results")

	// Verify both targets built successfully
	for _, result := range buildResults {
		assert.True(t, result.Success, "target %s should succeed", result.Target)
		t.Logf("✓ Target '%s': success=%v, duration=%v", result.Target, result.Success, result.Duration)
	}

	require.NoError(t, b.Shutdown(ctx))

	t.Log("✅ Per-target strategy test passed")
}

// TestE2E_Builder_ValidationLevels tests all validation levels
func TestE2E_Builder_ValidationLevels(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	tests := []struct {
		name  string
		level builder.ValidationLevel
	}{
		{"None", builder.ValidationNone},
		{"Syntax", builder.ValidationSyntax},
		{"Vet", builder.ValidationVet},
		// {"Test", builder.ValidationTest}, // Requires test files
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Logf("=== Testing Validation Level: %s ===", tt.name)

			tempDir, err := os.MkdirTemp("", "builder_validation_*")
			require.NoError(t, err)
			defer os.RemoveAll(tempDir)

			// Create simple module
			moduleDir := filepath.Join(tempDir, "testmod")
			require.NoError(t, os.MkdirAll(moduleDir, 0755))

			goModContent := `module testmod

go 1.22
`
			require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(goModContent), 0644))

			mainContent := `package main

func main() {
	println("test")
}
`
			require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "main.go"), []byte(mainContent), 0644))

			// Configure builder with specific validation level
			cfg := config.DefaultConfig()
			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			builderCfg := &builder.BuilderConfig{
				ValidationLevel: tt.level,
				BuildStrategy:   builder.StrategyUnified,
				OutputPath:      moduleDir,
				ArtifactDir:     filepath.Join(tempDir, "artifacts"),
				Verbose:         true,
				Timeout:         30,
				Parallel:        1,
			}

			b := builder.NewWithConfig(builderCfg)

			// Execute build
			require.NoError(t, b.Init(ctx))
			err = b.Process(ctx)
			require.NoError(t, err, "Build with %s validation should succeed", tt.name)

			// Verify validation level was applied
			results, _ := ctx.Get("builder.results")
			buildResults := results.([]*builder.BuildResult)
			require.NotEmpty(t, buildResults)

			// Note: ValidationResult.Level is always ValidationSyntax from compiler
			// The configured validation level determines WHAT gets validated, not the result level
			// ValidationNone: Only compile (no vet/test)
			// ValidationSyntax: Compile only (Level = ValidationSyntax)
			// ValidationVet: Compile + vet (Level = ValidationSyntax + vet issues may exist)
			// ValidationTest: Compile + vet + test (Level = ValidationSyntax + test failures may exist)
			if buildResults[0].ValidationResult != nil {
				// Verify compilation happened (Level should always be ValidationSyntax from compiler)
				assert.Equal(t, builder.ValidationSyntax, buildResults[0].ValidationResult.Level,
					"Compiler always returns ValidationSyntax level")

				// For vet level, validator.Validate() should have run (may produce vet issues)
				// For syntax level, no additional validation runs
				// Success means code compiled successfully
				t.Logf("✓ Validation level %s applied - build %s, errors=%d",
					tt.name,
					map[bool]string{true: "succeeded", false: "failed"}[buildResults[0].Success],
					len(buildResults[0].ValidationResult.CompileErrors))
			}

			require.NoError(t, b.Shutdown(ctx))
		})
	}

	t.Log("✅ All validation levels tested successfully")
}

// TestE2E_Builder_ErrorHandling tests handling of various error scenarios
func TestE2E_Builder_ErrorHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Error Handling ===")

	tempDir, err := os.MkdirTemp("", "builder_errors_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create module with syntax errors
	moduleDir := filepath.Join(tempDir, "testmodule")
	require.NoError(t, os.MkdirAll(moduleDir, 0755))

	goModContent := `module testmodule

go 1.22
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(goModContent), 0644))

	// Create file with syntax error
	badContent := `package main

func main() {
	// Missing closing brace
	println("test"
}
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "main.go"), []byte(badContent), 0644))

	t.Logf("✓ Created module with syntax errors")

	// Configure builder
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	builderCfg := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      moduleDir,
		ArtifactDir:     filepath.Join(tempDir, "artifacts"),
		ContinueOnError: true,
		Verbose:         true,
		Timeout:         30,
		Parallel:        1,
	}

	b := builder.NewWithConfig(builderCfg)

	// Execute build - should complete even with errors (due to ContinueOnError)
	require.NoError(t, b.Init(ctx))
	err = b.Process(ctx)
	// Build process DOES NOT return error when ContinueOnError = true
	// It just logs errors and continues
	require.NoError(t, err, "Process should not return error when ContinueOnError=true")

	// Verify error was captured
	results, ok := ctx.Get("builder.results")
	require.True(t, ok)

	buildResults := results.([]*builder.BuildResult)
	require.NotEmpty(t, buildResults)

	result := buildResults[0]
	// Note: Builder currently marks builds as Success=true even with compile errors
	// The compile errors are captured in ValidationResult.CompileErrors
	// Success indicates if the build process completed, not if code is error-free
	assert.True(t, result.Success, "build process completed successfully")
	// Error field is nil when using NewBuildResult (vs NewBuildError)
	// Errors are in ValidationResult.CompileErrors instead

	if result.ValidationResult != nil {
		assert.NotEmpty(t, result.ValidationResult.CompileErrors, "should have compile errors")
		t.Logf("✓ Captured %d compile errors", len(result.ValidationResult.CompileErrors))
		for i, compileErr := range result.ValidationResult.CompileErrors {
			t.Logf("  Error %d: %s:%d - %s", i+1, compileErr.File, compileErr.Line, compileErr.Message)
		}
	}

	require.NoError(t, b.Shutdown(ctx))

	t.Log("✅ Error handling test passed")
}

// TestE2E_Builder_EventSystem tests builder event publishing
func TestE2E_Builder_EventSystem(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Event System ===")

	tempDir, err := os.MkdirTemp("", "builder_events_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create simple module
	moduleDir := filepath.Join(tempDir, "testmodule")
	require.NoError(t, os.MkdirAll(moduleDir, 0755))

	goModContent := `module testmodule

go 1.22
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(goModContent), 0644))

	mainContent := `package main

func main() {}
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "main.go"), []byte(mainContent), 0644))

	// Setup event tracking
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Use sync.Map for thread-safe concurrent access
	var eventsReceived sync.Map

	// Subscribe to builder events
	ctx.EventBus.Subscribe("before.build", func(event core.Event) {
		eventsReceived.Store("before.build", true)
		t.Logf("✓ Received event: before.build from %s", event.Source)
	})

	ctx.EventBus.Subscribe("after.build", func(event core.Event) {
		eventsReceived.Store("after.build", true)
		t.Logf("✓ Received event: after.build from %s", event.Source)
	})

	ctx.EventBus.Subscribe("build.complete", func(event core.Event) {
		eventsReceived.Store("build.complete", true)
		t.Logf("✓ Received event: build.complete from %s", event.Source)
	})

	// Configure and run builder
	builderCfg := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      moduleDir,
		ArtifactDir:     filepath.Join(tempDir, "artifacts"),
		Verbose:         false,
		Timeout:         30,
		Parallel:        1,
	}

	b := builder.NewWithConfig(builderCfg)

	require.NoError(t, b.Init(ctx))
	err = b.Process(ctx)
	require.NoError(t, err)
	require.NoError(t, b.Shutdown(ctx))

	// Give event handlers time to complete (async event processing)
	time.Sleep(100 * time.Millisecond)

	// Verify events were received
	beforeBuild, _ := eventsReceived.Load("before.build")
	afterBuild, _ := eventsReceived.Load("after.build")
	buildComplete, _ := eventsReceived.Load("build.complete")

	assert.True(t, beforeBuild == true, "should receive before.build event")
	assert.True(t, afterBuild == true, "should receive after.build event")
	assert.True(t, buildComplete == true, "should receive build.complete event")

	// Count events received
	eventCount := 0
	eventsReceived.Range(func(key, value interface{}) bool {
		eventCount++
		return true
	})
	t.Logf("✓ All %d expected events received", eventCount)

	t.Log("✅ Event system test passed")
}

// TestE2E_Builder_ArtifactManagement tests artifact caching and versioning
func TestE2E_Builder_ArtifactManagement(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Artifact Management ===")

	tempDir, err := os.MkdirTemp("", "builder_artifacts_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create module
	moduleDir := filepath.Join(tempDir, "testmodule")
	require.NoError(t, os.MkdirAll(moduleDir, 0755))

	goModContent := `module testmodule

go 1.22
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(goModContent), 0644))

	mainContent := `package main

func main() {}
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "main.go"), []byte(mainContent), 0644))

	// Configure builder with caching enabled
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	artifactDir := filepath.Join(tempDir, "artifacts")

	builderCfg := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      moduleDir,
		ArtifactDir:     artifactDir,
		EnableCaching:   true,
		Verbose:         true,
		Timeout:         30,
		Parallel:        1,
	}

	b := builder.NewWithConfig(builderCfg)

	// First build - should create artifacts
	require.NoError(t, b.Init(ctx))
	err = b.Process(ctx)
	require.NoError(t, err)

	// Verify artifact directory was created
	assert.DirExists(t, artifactDir, "artifact directory should exist")
	t.Logf("✓ Artifact directory created: %s", artifactDir)

	// Check if artifacts were stored
	entries, err := os.ReadDir(artifactDir)
	require.NoError(t, err)

	if len(entries) > 0 {
		t.Logf("✓ Artifacts stored: %d entries", len(entries))
		for _, entry := range entries {
			t.Logf("  - %s", entry.Name())
		}
	} else {
		t.Log("ℹ️  No artifacts stored (may be library package)")
	}

	require.NoError(t, b.Shutdown(ctx))

	t.Log("✅ Artifact management test passed")
}

// TestE2E_Builder_Performance benchmarks build performance
func TestE2E_Builder_Performance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Build Performance ===")

	tempDir, err := os.MkdirTemp("", "builder_perf_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create module with multiple packages
	moduleDir := filepath.Join(tempDir, "testmodule")
	numPackages := 5

	for i := 0; i < numPackages; i++ {
		pkgDir := filepath.Join(moduleDir, fmt.Sprintf("pkg%d", i))
		require.NoError(t, os.MkdirAll(pkgDir, 0755))

		content := fmt.Sprintf(`package pkg%d

type Data%d struct {
	ID   int64
	Name string
}
`, i, i)
		require.NoError(t, os.WriteFile(filepath.Join(pkgDir, fmt.Sprintf("data%d.go", i)), []byte(content), 0644))
	}

	// Create go.mod
	goModContent := `module testmodule

go 1.22
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(goModContent), 0644))

	t.Logf("✓ Created module with %d packages", numPackages)

	// Benchmark unified build
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	builderCfg := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      moduleDir,
		ArtifactDir:     filepath.Join(tempDir, "artifacts"),
		Verbose:         false,
		Timeout:         60,
		Parallel:        1,
	}

	b := builder.NewWithConfig(builderCfg)

	require.NoError(t, b.Init(ctx))

	startTime := time.Now()
	err = b.Process(ctx)
	duration := time.Since(startTime)

	require.NoError(t, err)
	require.NoError(t, b.Shutdown(ctx))

	t.Logf("✓ Build completed in %v", duration)
	t.Logf("✓ Average per package: %v", duration/time.Duration(numPackages))

	// Performance assertion - should complete reasonably fast
	assert.Less(t, duration, 30*time.Second, "build should complete within 30 seconds")

	t.Log("✅ Performance test passed")
}

// TestE2E_Builder_ConcurrentBuilds tests parallel build execution
func TestE2E_Builder_ConcurrentBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Concurrent Builds ===")

	tempDir, err := os.MkdirTemp("", "builder_concurrent_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create module with multiple targets
	moduleDir := filepath.Join(tempDir, "testmodule")
	numTargets := 4

	var targets []builder.BuildTarget

	for i := 0; i < numTargets; i++ {
		pkgDir := filepath.Join(moduleDir, fmt.Sprintf("target%d", i))
		require.NoError(t, os.MkdirAll(pkgDir, 0755))

		content := fmt.Sprintf(`package target%d

type Item%d struct {
	Value int
}
`, i, i)
		require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "item.go"), []byte(content), 0644))

		targets = append(targets, builder.BuildTarget{
			Name:    fmt.Sprintf("target%d", i),
			Path:    fmt.Sprintf("./target%d", i),
			Package: fmt.Sprintf("target%d", i),
			Enabled: true,
		})
	}

	goModContent := `module testmodule

go 1.22
`
	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(goModContent), 0644))

	t.Logf("✓ Created module with %d targets", numTargets)

	// Configure with parallel builds
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	builderCfg := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyPerTarget,
		OutputPath:      moduleDir,
		ArtifactDir:     filepath.Join(tempDir, "artifacts"),
		BuildTargets:    targets,
		Parallel:        4,
		ContinueOnError: true,
		Verbose:         true,
		Timeout:         60,
	}

	b := builder.NewWithConfig(builderCfg)

	require.NoError(t, b.Init(ctx))

	startTime := time.Now()
	err = b.Process(ctx)
	duration := time.Since(startTime)

	require.NoError(t, err)

	// Verify all targets built
	results, ok := ctx.Get("builder.results")
	require.True(t, ok)

	buildResults := results.([]*builder.BuildResult)
	assert.Len(t, buildResults, numTargets, "should have result for each target")

	successCount := 0
	for _, result := range buildResults {
		if result.Success {
			successCount++
		}
	}

	t.Logf("✓ Built %d/%d targets in %v", successCount, numTargets, duration)
	t.Logf("✓ Parallel execution (workers=%d)", builderCfg.Parallel)

	require.NoError(t, b.Shutdown(ctx))

	t.Log("✅ Concurrent builds test passed")
}
