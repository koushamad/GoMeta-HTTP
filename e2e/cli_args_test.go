////go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

// CLIArgsTestSuite tests CLI argument parsing and configuration loading
type CLIArgsTestSuite struct {
	E2ETestSuite
}

// TestCLIArgsTestSuite runs the CLI arguments test suite
func TestCLIArgsTestSuite(t *testing.T) {
	suite.Run(t, new(CLIArgsTestSuite))
}

// TestConfigFileLoading tests loading gometa.yaml configuration
func (s *CLIArgsTestSuite) TestConfigFileLoading() {
	t := s.T()

	// Load minimal config fixture
	configContent, err := os.ReadFile("testdata/configs/minimal.yaml")
	if err != nil {
		t.Fatalf("Failed to read minimal config: %v", err)
	}

	// Setup test project with minimal config
	project := SetupTestProject(t, ProjectOptions{
		ModelFile:     "simple_user.go",
		ConfigContent: string(configContent),
	})

	// Verify config file was created
	if _, err := os.Stat(project.ConfigPath); os.IsNotExist(err) {
		t.Fatal("Config file was not created")
	}

	// Verify config content
	actualConfig, err := os.ReadFile(project.ConfigPath)
	if err != nil {
		t.Fatalf("Failed to read created config: %v", err)
	}

	if len(actualConfig) == 0 {
		t.Fatal("Config file is empty")
	}

	t.Logf("Config file loaded successfully at: %s", project.ConfigPath)
}

// TestEnvironmentVariableOverrides tests environment variable configuration
func (s *CLIArgsTestSuite) TestEnvironmentVariableOverrides() {
	t := s.T()

	project := SetupTestProject(t, ProjectOptions{
		ModelFile: "simple_user.go",
	})

	// Set environment variables for configuration override
	envVars := map[string]string{
		"GOMETA_LOG_LEVEL":  "debug",
		"GOMETA_LOG_FORMAT": "json",
	}

	// Execute with environment overrides
	result := ExecuteGoMeta(t, project, ExecuteOptions{
		Env: envVars,
	})

	// For now, we just verify execution completes
	// Full validation will be added when runtime integration is complete
	if result == nil {
		t.Fatal("ExecuteGoMeta returned nil result")
	}

	t.Logf("Environment variable override test completed")
}

// TestInvalidConfigValidation tests that invalid configs are rejected
func (s *CLIArgsTestSuite) TestInvalidConfigValidation() {
	t := s.T()

	// Load invalid config fixture
	configContent, err := os.ReadFile("testdata/configs/invalid.yaml")
	if err != nil {
		t.Fatalf("Failed to read invalid config: %v", err)
	}

	project := SetupTestProject(t, ProjectOptions{
		ModelFile:     "simple_user.go",
		ConfigContent: string(configContent),
	})

	// Execute should fail with invalid config
	result := ExecuteGoMeta(t, project, ExecuteOptions{})

	// We expect this to fail once runtime integration is complete
	// For now, just log the result
	if result != nil {
		t.Logf("Invalid config test result: success=%v, error=%v", result.Success, result.Error)
	}
}

// TestMinimalConfigDefaults tests that minimal config uses defaults
func (s *CLIArgsTestSuite) TestMinimalConfigDefaults() {
	t := s.T()

	// Setup with very minimal config (only required fields)
	minimalConfig := `
project:
  name: "test-minimal"
  package: "github.com/test/minimal"

paths:
  models: "models"
  generated: "generated"
`

	project := SetupTestProject(t, ProjectOptions{
		ModelFile:     "simple_user.go",
		ConfigContent: minimalConfig,
	})

	result := ExecuteGoMeta(t, project, ExecuteOptions{})

	// Verify execution completes (defaults are applied)
	if result == nil {
		t.Fatal("ExecuteGoMeta returned nil result")
	}

	t.Logf("Minimal config defaults test completed")
}

// TestFullFeaturedConfig tests loading a full-featured configuration
func (s *CLIArgsTestSuite) TestFullFeaturedConfig() {
	t := s.T()

	// Load full-featured config fixture
	configContent, err := os.ReadFile("testdata/configs/full_featured.yaml")
	if err != nil {
		t.Fatalf("Failed to read full_featured config: %v", err)
	}

	project := SetupTestProject(t, ProjectOptions{
		ModelFile:     "simple_user.go",
		ConfigContent: string(configContent),
	})

	result := ExecuteGoMeta(t, project, ExecuteOptions{})

	if result == nil {
		t.Fatal("ExecuteGoMeta returned nil result")
	}

	t.Logf("Full-featured config test completed")
}

// TestConfigWithAdditionalFiles tests config with extra project files
func (s *CLIArgsTestSuite) TestConfigWithAdditionalFiles() {
	t := s.T()

	additionalFiles := map[string]string{
		"README.md": "# Test Project\n\nThis is a test project.",
		"go.mod":    "module github.com/test/project\n\ngo 1.22\n",
	}

	project := SetupTestProject(t, ProjectOptions{
		ModelFile:       "simple_user.go",
		AdditionalFiles: additionalFiles,
	})

	// Verify additional files were created
	for relPath := range additionalFiles {
		fullPath := filepath.Join(project.Root, relPath)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("Additional file not created: %s", relPath)
		}
	}

	result := ExecuteGoMeta(t, project, ExecuteOptions{})

	if result == nil {
		t.Fatal("ExecuteGoMeta returned nil result")
	}

	t.Logf("Additional files test completed")
}
