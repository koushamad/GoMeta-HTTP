//go:build e2e
// +build e2e

package builder_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/modules/builder"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_Builder_FullPipeline tests the complete builder module pipeline
func TestE2E_Builder_FullPipeline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Builder Full Pipeline E2E ===")

	// Create temp directories
	tempDir, err := os.MkdirTemp("", "builder_e2e_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputPath := filepath.Join(tempDir, "generated")
	artifactPath := filepath.Join(tempDir, "artifacts")

	// Create output directory
	require.NoError(t, os.MkdirAll(outputPath, 0755))

	// Create a simple valid Go file for testing
	testGoFile := filepath.Join(outputPath, "test.go")
	testCode := `package main

func main() {
	println("Hello from builder test")
}
`
	require.NoError(t, os.WriteFile(testGoFile, []byte(testCode), 0644))
	t.Log("✓ Created test Go file")

	// Create builder module
	config := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      outputPath,
		ArtifactDir:     artifactPath,
		Timeout:         60,
		Parallel:        1,
		CleanBefore:     false,
		ContinueOnError: false,
		EnableCaching:   false,
		Verbose:         false,
	}

	module := builder.NewWithConfig(config)
	require.NotNil(t, module, "Builder module should be created")
	t.Log("✓ Created builder module")

	// Verify module metadata
	assert.Equal(t, "builder", module.Name(), "Module name should be 'builder'")
	assert.Equal(t, []string{"generator"}, module.DependsOn(), "Should depend on generator")
	assert.Equal(t, core.PriorityCritical, module.Priority(), "Should have critical priority")
	t.Log("✓ Verified module metadata")

	// Create context
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Test initialization
	t.Log("Initializing builder module...")
	err = module.Init(ctx)
	require.NoError(t, err, "Builder module Init should succeed")
	t.Log("✓ Builder module initialized")

	// Verify config stored in context
	storedConfig, ok := ctx.Get("builder.config")
	require.True(t, ok, "builder.config should be in context")
	require.NotNil(t, storedConfig, "Config should not be nil")
	t.Log("✓ Config available in context")

	// Test processing
	t.Log("Processing builder module...")
	err = module.Process(ctx)
	require.NoError(t, err, "Builder module Process should succeed")
	t.Log("✓ Processing completed")

	// Verify results in context
	results, ok := ctx.Get("builder.results")
	require.True(t, ok, "builder.results should be in context")
	require.NotNil(t, results, "Results should not be nil")
	t.Log("✓ Results available in context")

	successful, ok := ctx.Get("builder.successful")
	require.True(t, ok, "builder.successful should be in context")
	require.NotNil(t, successful, "Successful results should not be nil")
	t.Log("✓ Successful results available")

	_, ok = ctx.Get("builder.failed")
	require.True(t, ok, "builder.failed should be in context")
	t.Log("✓ Failed results available")

	stats, ok := ctx.Get("builder.stats")
	require.True(t, ok, "builder.stats should be in context")
	require.NotNil(t, stats, "Stats should not be nil")
	t.Log("✓ Stats available in context")

	report, ok := ctx.Get("builder.report")
	require.True(t, ok, "builder.report should be in context")
	require.NotNil(t, report, "Report should not be nil")
	t.Log("✓ Report available in context")

	duration, ok := ctx.Get("builder.duration")
	require.True(t, ok, "builder.duration should be in context")
	require.NotNil(t, duration, "Duration should not be nil")
	assert.IsType(t, time.Duration(0), duration, "Duration should be time.Duration")
	t.Log("✓ Duration available in context")

	// Test shutdown
	err = module.Shutdown(ctx)
	require.NoError(t, err, "Builder module Shutdown should succeed")
	t.Log("✓ Builder module shutdown complete")

	t.Log("✅ Builder full pipeline E2E test passed")
}

// TestE2E_Builder_UnifiedStrategy tests unified build strategy
func TestE2E_Builder_UnifiedStrategy(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Builder Unified Strategy E2E ===")

	// Create temp directories
	tempDir, err := os.MkdirTemp("", "builder_e2e_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputPath := filepath.Join(tempDir, "generated")
	artifactPath := filepath.Join(tempDir, "artifacts")

	// Create output directory
	require.NoError(t, os.MkdirAll(outputPath, 0755))

	// Create multiple Go files
	files := map[string]string{
		"main.go": `package main

import "fmt"

func main() {
	fmt.Println("Hello World")
}
`,
		"util.go": `package main

func helper() string {
	return "helper"
}
`,
	}

	for filename, content := range files {
		filePath := filepath.Join(outputPath, filename)
		require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))
	}
	t.Logf("✓ Created %d test Go files", len(files))

	// Create builder with unified strategy
	config := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      outputPath,
		ArtifactDir:     artifactPath,
		Timeout:         60,
		Parallel:        1,
		Verbose:         false,
	}

	module := builder.NewWithConfig(config)
	t.Log("✓ Created builder with unified strategy")

	// Create context
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Initialize and process
	require.NoError(t, module.Init(ctx))
	t.Log("✓ Initialized builder module")

	err = module.Process(ctx)
	require.NoError(t, err, "Unified build should succeed")
	t.Log("✓ Processing completed")

	// Verify results
	results, ok := ctx.Get("builder.results")
	require.True(t, ok)
	buildResults := results.([]*builder.BuildResult)
	require.NotEmpty(t, buildResults, "Should have build results")
	t.Logf("✓ Got %d build results", len(buildResults))

	// Verify stats
	stats, ok := ctx.Get("builder.stats")
	require.True(t, ok)
	buildStats := stats.(*builder.BuildStats)
	assert.Greater(t, buildStats.SuccessfulBuilds, 0, "Should have successful builds")
	t.Logf("  Successful: %d, Failed: %d", buildStats.SuccessfulBuilds, buildStats.FailedBuilds)
	t.Log("✓ Build stats verified")

	// Shutdown
	require.NoError(t, module.Shutdown(ctx))
	t.Log("✅ Builder unified strategy E2E test passed")
}

// TestE2E_Builder_ValidationLevels tests different validation levels
func TestE2E_Builder_ValidationLevels(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Builder Validation Levels E2E ===")

	// Test validation levels
	validationTests := []struct {
		name  string
		level builder.ValidationLevel
	}{
		{"None", builder.ValidationNone},
		{"Syntax", builder.ValidationSyntax},
		{"Vet", builder.ValidationVet},
	}

	for _, tt := range validationTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Logf("Testing validation level: %s", tt.level.String())

			// Create temp directories
			tempDir, err := os.MkdirTemp("", "builder_e2e_*")
			require.NoError(t, err)
			defer os.RemoveAll(tempDir)

			outputPath := filepath.Join(tempDir, "generated")
			artifactPath := filepath.Join(tempDir, "artifacts")

			// Create output directory
			require.NoError(t, os.MkdirAll(outputPath, 0755))

			// Create a simple valid Go file
			testGoFile := filepath.Join(outputPath, "test.go")
			testCode := `package main

func main() {
	println("test")
}
`
			require.NoError(t, os.WriteFile(testGoFile, []byte(testCode), 0644))

			// Create builder with specific validation level
			config := &builder.BuilderConfig{
				ValidationLevel: tt.level,
				BuildStrategy:   builder.StrategyUnified,
				OutputPath:      outputPath,
				ArtifactDir:     artifactPath,
				Timeout:         60,
				Parallel:        1,
				Verbose:         false,
			}

			module := builder.NewWithConfig(config)

			// Create context
			cfg := core.DefaultConfig()
			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			// Initialize and process
			require.NoError(t, module.Init(ctx))
			err = module.Process(ctx)
			require.NoError(t, err, "Build should succeed with validation level: %s", tt.level.String())
			t.Logf("✓ Build completed with %s validation", tt.level.String())

			// Verify results exist
			_, ok := ctx.Get("builder.results")
			require.True(t, ok, "Should have results for %s", tt.level.String())

			// Shutdown
			require.NoError(t, module.Shutdown(ctx))
		})
	}

	t.Log("✅ Builder validation levels E2E test passed")
}

// TestE2E_Builder_Events tests event publishing
func TestE2E_Builder_Events(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Builder Events E2E ===")

	// Create temp directories
	tempDir, err := os.MkdirTemp("", "builder_e2e_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputPath := filepath.Join(tempDir, "generated")
	artifactPath := filepath.Join(tempDir, "artifacts")

	// Create output directory
	require.NoError(t, os.MkdirAll(outputPath, 0755))

	// Create a simple valid Go file
	testGoFile := filepath.Join(outputPath, "test.go")
	testCode := `package main

func main() {
	println("test")
}
`
	require.NoError(t, os.WriteFile(testGoFile, []byte(testCode), 0644))
	t.Log("✓ Created test Go file")

	// Create builder module
	config := &builder.BuilderConfig{
		ValidationLevel: builder.ValidationSyntax,
		BuildStrategy:   builder.StrategyUnified,
		OutputPath:      outputPath,
		ArtifactDir:     artifactPath,
		Timeout:         60,
		Parallel:        1,
		Verbose:         false,
	}

	module := builder.NewWithConfig(config)
	t.Log("✓ Created builder module")

	// Create context
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Setup event tracking with mutex for race-free access
	var mu sync.Mutex
	var beforeBuildReceived, afterBuildReceived bool
	var buildCompleteReceived bool

	ctx.EventBus.Subscribe("before.build", func(event core.Event) {
		mu.Lock()
		defer mu.Unlock()
		beforeBuildReceived = true
		t.Log("✓ Received before.build event")
	})

	ctx.EventBus.Subscribe("after.build", func(event core.Event) {
		mu.Lock()
		defer mu.Unlock()
		afterBuildReceived = true
		t.Log("✓ Received after.build event")
	})

	ctx.EventBus.Subscribe("build.complete", func(event core.Event) {
		mu.Lock()
		defer mu.Unlock()
		buildCompleteReceived = true
		t.Log("✓ Received build.complete event")
	})

	// Initialize and process
	require.NoError(t, module.Init(ctx))
	err = module.Process(ctx)
	require.NoError(t, err, "Build should succeed")
	t.Log("✓ Processing completed")

	// Give events a moment to propagate
	time.Sleep(10 * time.Millisecond)

	// Verify events were published (with mutex protection)
	mu.Lock()
	beforeReceived := beforeBuildReceived
	afterReceived := afterBuildReceived
	completeReceived := buildCompleteReceived
	mu.Unlock()

	assert.True(t, beforeReceived, "before.build event should be published")
	assert.True(t, afterReceived, "after.build event should be published")
	assert.True(t, completeReceived, "build.complete event should be published")
	t.Log("✓ All build events published")

	// Shutdown
	require.NoError(t, module.Shutdown(ctx))
	t.Log("✅ Builder events E2E test passed")
}
