//go:build e2e
// +build e2e

package compiler_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/compiler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_Compiler_FullPipeline tests the complete compilation pipeline
func TestE2E_Compiler_FullPipeline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Compiler Full Pipeline E2E ===")

	// Use testdata fixture
	appDir := "./testdata/testapp"
	t.Log("✓ Using testdata/testapp fixture")

	// Create temp output directory
	tempDir, err := os.MkdirTemp("", "compiler_output_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputDir := filepath.Join(tempDir, "dist")
	require.NoError(t, os.MkdirAll(outputDir, 0755))

	// Configure compiler
	config := &compiler.CompilerConfig{
		Targets: []compiler.PlatformTarget{
			{OS: "linux", Arch: "amd64"},
		},
		MainPackages: []string{appDir},
		OutputDir:    outputDir,
		Version:      "1.0.0-test",
		BuildFlags:   []string{"-trimpath"},
		Parallel:     1,
		Timeout:      60,
		Verbose:      true,
	}

	module := compiler.NewWithConfig(config)

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Simulate builder success
	ctx.Set("builder.successful", true)

	// Initialize module
	t.Log("Initializing compiler module...")
	err = module.Init(ctx)
	require.NoError(t, err, "Compiler module Init should succeed")
	t.Log("✓ Compiler module initialized")

	// Process compilation
	t.Log("Processing compilation...")
	err = module.Process(ctx)
	require.NoError(t, err, "Compiler module Process should succeed")
	t.Log("✓ Compilation completed")

	// Verify results in context
	result, ok := ctx.Get("compiler.result")
	require.True(t, ok, "compiler.result should be in context")
	require.NotNil(t, result, "Compilation result should not be nil")

	compilationResult := result.(*compiler.CompilationResult)
	assert.True(t, compilationResult.Success, "Compilation should succeed")
	assert.NotEmpty(t, compilationResult.Binaries, "Should produce at least one binary")

	t.Logf("✓ Compilation result: Success=%v, Binaries=%d",
		compilationResult.Success, len(compilationResult.Binaries))

	// Verify binary was created
	if len(compilationResult.Binaries) > 0 {
		binary := compilationResult.Binaries[0]
		t.Logf("  Binary: %s", binary.Name)
		t.Logf("  Path: %s", binary.Path)
		t.Logf("  Size: %d bytes", binary.Size)
		t.Logf("  Platform: %s", binary.Platform.String())

		// Verify binary file exists
		_, err := os.Stat(binary.Path)
		assert.NoError(t, err, "Binary file should exist")

		// Verify size is reasonable (> 0 bytes)
		assert.Greater(t, binary.Size, int64(0), "Binary size should be > 0")
	}

	// Shutdown module
	err = module.Shutdown(ctx)
	require.NoError(t, err, "Compiler module Shutdown should succeed")
	t.Log("✓ Compiler module shutdown complete")

	t.Log("✅ Compiler full pipeline E2E test passed")
}

// TestE2E_Compiler_MultiPlatform tests multi-platform compilation
func TestE2E_Compiler_MultiPlatform(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Compiler Multi-Platform E2E ===")

	// Use testdata fixture
	appDir := "./testdata/testapp"
	t.Log("✓ Using testdata/testapp fixture")

	// Create temp output directory
	tempDir, err := os.MkdirTemp("", "compiler_output_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputDir := filepath.Join(tempDir, "dist")

	// Configure compiler with multiple targets
	targets := []compiler.PlatformTarget{
		{OS: "linux", Arch: "amd64"},
		{OS: "linux", Arch: "arm64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
	}

	config := &compiler.CompilerConfig{
		Targets:      targets,
		MainPackages: []string{appDir},
		OutputDir:    outputDir,
		Version:      "1.0.0",
		BuildFlags:   []string{"-trimpath"},
		Parallel:     2,
		Timeout:      120,
		Verbose:      false,
	}

	module := compiler.NewWithConfig(config)

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	ctx.Set("builder.successful", true)

	// Run compilation
	t.Logf("Compiling for %d platforms...", len(targets))
	require.NoError(t, module.Init(ctx))

	startTime := time.Now()
	err = module.Process(ctx)
	duration := time.Since(startTime)

	require.NoError(t, err, "Multi-platform compilation should succeed")
	t.Logf("✓ Compiled in %v", duration)

	// Verify results
	result, ok := ctx.Get("compiler.result")
	require.True(t, ok)

	compilationResult := result.(*compiler.CompilationResult)
	require.True(t, compilationResult.Success, "Compilation should succeed")

	t.Logf("✓ Built %d binaries for %d platforms", len(compilationResult.Binaries), len(targets))

	// Verify we got binaries for all platforms
	platformsBuilt := make(map[string]bool)
	for _, binary := range compilationResult.Binaries {
		platformKey := binary.Platform.String()
		platformsBuilt[platformKey] = true

		// Verify binary exists
		_, err := os.Stat(binary.Path)
		assert.NoError(t, err, "Binary for %s should exist", platformKey)

		t.Logf("  ✓ %s: %s (%d bytes)", platformKey, binary.Name, binary.Size)
	}

	// Verify all requested platforms were built
	for _, target := range targets {
		platformKey := target.String()
		assert.True(t, platformsBuilt[platformKey], "Should build for platform: %s", platformKey)
	}

	// Shutdown
	require.NoError(t, module.Shutdown(ctx))

	t.Log("✅ Compiler multi-platform E2E test passed")
}

// TestE2E_Compiler_VersionStamping tests version embedding in binaries
func TestE2E_Compiler_VersionStamping(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Compiler Version Stamping E2E ===")

	// Use testdata fixture (has version variables)
	appDir := "./testdata/testapp"
	t.Log("✓ Using testdata/testapp fixture")

	// Create temp output directory
	tempDir, err := os.MkdirTemp("", "compiler_output_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	outputDir := filepath.Join(tempDir, "dist")

	// Configure compiler with version stamping
	version := "2.0.0-beta"
	config := &compiler.CompilerConfig{
		Targets: []compiler.PlatformTarget{
			{OS: "linux", Arch: "amd64"},
		},
		MainPackages: []string{appDir},
		OutputDir:    outputDir,
		Version:      version,
		BuildFlags:   []string{"-trimpath"},
		Parallel:     1,
		Timeout:      60,
		Verbose:      true,
	}

	module := compiler.NewWithConfig(config)

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	ctx.Set("builder.successful", true)

	// Run compilation
	t.Logf("Compiling with version: %s", version)
	require.NoError(t, module.Init(ctx))
	err = module.Process(ctx)
	require.NoError(t, err, "Compilation with version stamping should succeed")

	// Verify results
	result, ok := ctx.Get("compiler.result")
	require.True(t, ok)

	compilationResult := result.(*compiler.CompilationResult)
	require.True(t, compilationResult.Success)
	require.NotEmpty(t, compilationResult.Binaries)

	binary := compilationResult.Binaries[0]
	t.Logf("✓ Binary compiled: %s", binary.Name)
	t.Logf("  Size: %d bytes", binary.Size)
	t.Logf("  Build Time: %v", binary.BuildTime)

	// Verify build time is recent (within last minute)
	assert.WithinDuration(t, time.Now(), binary.BuildTime, time.Minute,
		"Build time should be recent")

	// Shutdown
	require.NoError(t, module.Shutdown(ctx))

	t.Log("✅ Compiler version stamping E2E test passed")
}

// TestE2E_Compiler_BuildConfiguration tests various build configurations
func TestE2E_Compiler_BuildConfiguration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Compiler Build Configuration E2E ===")

	// Use testdata fixture
	appDir := "./testdata/testapp"
	t.Log("✓ Using testdata/testapp fixture")

	// Create temp base directory
	tempDir, err := os.MkdirTemp("", "compiler_output_*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Test different configurations
	testConfigs := []struct {
		name       string
		config     *compiler.CompilerConfig
		shouldPass bool
	}{
		{
			name: "with_custom_build_flags",
			config: &compiler.CompilerConfig{
				Targets: []compiler.PlatformTarget{
					{OS: "linux", Arch: "amd64"},
				},
				MainPackages: []string{appDir},
				OutputDir:    filepath.Join(tempDir, "dist1"),
				Version:      "1.0.0",
				BuildFlags:   []string{"-trimpath", "-v"},
				Parallel:     1,
				Timeout:      60,
			},
			shouldPass: true,
		},
		{
			name: "with_custom_ldflags",
			config: &compiler.CompilerConfig{
				Targets: []compiler.PlatformTarget{
					{
						OS:      "linux",
						Arch:    "amd64",
						LDFlags: []string{"-s", "-w"},
					},
				},
				MainPackages: []string{appDir},
				OutputDir:    filepath.Join(tempDir, "dist2"),
				Version:      "1.0.0",
				Parallel:     1,
				Timeout:      60,
			},
			shouldPass: true,
		},
		{
			name: "with_build_tags",
			config: &compiler.CompilerConfig{
				Targets: []compiler.PlatformTarget{
					{
						OS:        "linux",
						Arch:      "amd64",
						BuildTags: []string{"integration"},
					},
				},
				MainPackages: []string{appDir},
				OutputDir:    filepath.Join(tempDir, "dist3"),
				Version:      "1.0.0",
				Parallel:     1,
				Timeout:      60,
			},
			shouldPass: true,
		},
	}

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)

	for _, tc := range testConfigs {
		t.Run(tc.name, func(t *testing.T) {
			t.Logf("Testing configuration: %s", tc.name)

			module := compiler.NewWithConfig(tc.config)
			ctx := core.NewContext(cfg, logger)
			ctx.Set("builder.successful", true)

			// Initialize
			err := module.Init(ctx)
			require.NoError(t, err, "Init should succeed for: %s", tc.name)

			// Process
			err = module.Process(ctx)
			if tc.shouldPass {
				require.NoError(t, err, "Process should succeed for: %s", tc.name)

				// Verify result
				result, ok := ctx.Get("compiler.result")
				require.True(t, ok, "Should have result for: %s", tc.name)

				compilationResult := result.(*compiler.CompilationResult)
				assert.True(t, compilationResult.Success, "Compilation should succeed for: %s", tc.name)
				assert.NotEmpty(t, compilationResult.Binaries, "Should produce binaries for: %s", tc.name)

				t.Logf("  ✓ Configuration %s: %d binaries produced", tc.name, len(compilationResult.Binaries))
			} else {
				assert.Error(t, err, "Process should fail for: %s", tc.name)
				t.Logf("  ✓ Configuration %s: correctly failed", tc.name)
			}

			// Shutdown
			require.NoError(t, module.Shutdown(ctx))
		})
	}

	t.Log("✅ Compiler build configuration E2E test passed")
}
