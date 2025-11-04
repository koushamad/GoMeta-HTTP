//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

// PipelineTestSuite contains tests for the complete GoMeta pipeline
type PipelineTestSuite struct {
	E2ETestSuite
}

// TestPipelineTestSuite runs the pipeline test suite
func TestPipelineTestSuite(t *testing.T) {
	suite.Run(t, new(PipelineTestSuite))
}

// TestSimpleModelGeneration tests generation from a simple user model.
// This is a basic end-to-end test that verifies the framework can:
// 1. Set up a test project
// 2. Copy a model file
// 3. Execute GoMeta (when implementation is ready)
// 4. Validate generated output
func (s *PipelineTestSuite) TestSimpleModelGeneration() {
	s.T().Log("Testing simple model generation pipeline")

	// Setup test project with simple user model
	project := SetupTestProject(s.T(), ProjectOptions{
		ModelFile: "simple_user.go",
	})

	s.T().Logf("Test project created at: %s", project.Root)

	// Verify project structure was created correctly
	s.DirExists(project.ModelsDir, "Models directory should exist")
	s.DirExists(project.GeneratedDir, "Generated directory should exist")
	s.FileExists(project.ConfigPath, "Config file should exist")

	// TODO: Execute GoMeta when runtime is integrated
	// For now, this test validates the framework setup works correctly

	s.T().Log("Framework setup verified successfully")
}

// TestFrameworkIsolation verifies that each test gets isolated environment
func (s *PipelineTestSuite) TestFrameworkIsolation() {
	s.T().Log("Testing framework isolation")

	// Create first test project
	project1 := SetupTestProject(s.T(), ProjectOptions{
		ConfigContent: "project1: config",
	})

	// Create second test project
	project2 := SetupTestProject(s.T(), ProjectOptions{
		ConfigContent: "project2: config",
	})

	// Verify projects have different root directories
	s.NotEqual(project1.Root, project2.Root,
		"Each test should get isolated project directory")

	// Verify projects have their own subdirectories
	s.NotEqual(project1.ModelsDir, project2.ModelsDir,
		"Each test should have isolated models directory")

	s.NotEqual(project1.GeneratedDir, project2.GeneratedDir,
		"Each test should have isolated generated directory")

	s.T().Log("Framework isolation verified successfully")
}

// TestConfigurationVariations tests different configuration setups
func (s *PipelineTestSuite) TestConfigurationVariations() {
	s.T().Log("Testing configuration variations")

	tests := []struct {
		name          string
		config        string
		expectedFound []string
	}{
		{
			name: "minimal config",
			config: `
project:
  name: "minimal"
`,
			expectedFound: []string{"project:", "name:", "minimal"},
		},
		{
			name: "full config",
			config: `
project:
  name: "full-featured"
  package: "github.com/test/full"
  version: "1.0.0"

paths:
  models: "./models"
  generated: "./generated"

modules:
  enabled:
    - parser
    - generator
    - builder

logging:
  level: "debug"
  format: "json"
`,
			expectedFound: []string{
				"project:", "full-featured",
				"paths:", "models:",
				"modules:", "enabled:",
				"logging:", "debug",
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			project := SetupTestProject(s.T(), ProjectOptions{
				ConfigContent: tt.config,
			})

			// Read config file
			content, err := os.ReadFile(project.ConfigPath)
			s.Require().NoError(err, "Should read config file")

			// Verify expected content is present
			configStr := string(content)
			for _, expected := range tt.expectedFound {
				s.Contains(configStr, expected,
					"Config should contain: %s", expected)
			}

			s.T().Logf("Config variation '%s' verified", tt.name)
		})
	}
}

// TestAdditionalFilesCreation verifies that additional files are created correctly
func (s *PipelineTestSuite) TestAdditionalFilesCreation() {
	s.T().Log("Testing additional files creation")

	additionalFiles := map[string]string{
		"README.md":               "# Test Project\n\nGenerated for E2E testing",
		"scripts/build.sh":        "#!/bin/bash\ngo build ./...",
		"docs/ARCHITECTURE.md":    "# Architecture\n\nTest architecture",
		"configs/database.yaml":   "db:\n  host: localhost",
	}

	project := SetupTestProject(s.T(), ProjectOptions{
		AdditionalFiles: additionalFiles,
	})

	// Verify each additional file was created with correct content
	for relPath, expectedContent := range additionalFiles {
		fullPath := filepath.Join(project.Root, relPath)
		s.FileExists(fullPath, "Additional file should exist: %s", relPath)

		content, err := os.ReadFile(fullPath)
		s.Require().NoError(err, "Should read additional file: %s", relPath)

		s.Equal(expectedContent, string(content),
			"Additional file content should match for: %s", relPath)
	}

	s.T().Log("Additional files creation verified successfully")
}
