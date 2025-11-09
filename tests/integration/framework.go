//go:build integration

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

// IntegrationTestEnvironment provides isolated test environment
type IntegrationTestEnvironment struct {
	t          *testing.T
	TempDir    string
	Config     *core.Config
	Context    *core.Context
	Runtime    *core.Runtime
	ModelsDir  string
	OutputDir  string
	ConfigPath string
}

// NewIntegrationEnvironment creates a new test environment
func NewIntegrationEnvironment(t *testing.T) *IntegrationTestEnvironment {
	t.Helper()

	// Create temporary directory
	tempDir := t.TempDir()

	// Setup directory structure
	modelsDir := filepath.Join(tempDir, "models")
	outputDir := filepath.Join(tempDir, "generated")

	if err := os.MkdirAll(modelsDir, 0755); err != nil {
		t.Fatalf("failed to create models directory: %v", err)
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		t.Fatalf("failed to create output directory: %v", err)
	}

	// Create test configuration
	cfg := &core.Config{
		Project: core.ProjectConfig{
			Name:   "test-project",
			Module: "github.com/test/project",
		},
		Paths: core.PathsConfig{
			Models:    modelsDir,
			Generated: outputDir,
			Templates: filepath.Join(tempDir, "templates"),
		},
		Logging: core.LoggingConfig{
			Level:  "debug",
			Format: "json",
			Output: filepath.Join(tempDir, "test.log"),
		},
	}

	// Create runtime (creates context internally)
	runtime := core.NewRuntime(cfg)

	env := &IntegrationTestEnvironment{
		t:         t,
		TempDir:   tempDir,
		Config:    cfg,
		Context:   runtime.Context(),
		Runtime:   runtime,
		ModelsDir: modelsDir,
		OutputDir: outputDir,
	}

	t.Cleanup(func() {
		if err := env.Cleanup(); err != nil {
			t.Logf("cleanup warning: %v", err)
		}
	})

	return env
}

// CreateModelFile creates a test model file
func (env *IntegrationTestEnvironment) CreateModelFile(name, content string) error {
	env.t.Helper()

	path := filepath.Join(env.ModelsDir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return err
	}

	env.Context.Logger.Debug("created model file", "path", path)
	return nil
}

// CreateConfigFile creates a test configuration file
func (env *IntegrationTestEnvironment) CreateConfigFile(content string) error {
	env.t.Helper()

	path := filepath.Join(env.TempDir, "gometa.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return err
	}

	env.ConfigPath = path
	env.Context.Logger.Debug("created config file", "path", path)
	return nil
}

// Cleanup removes test environment resources
func (env *IntegrationTestEnvironment) Cleanup() error {
	// Logger cleanup happens automatically via temp directory
	return nil
}

// GetOutputFiles returns list of generated files
func (env *IntegrationTestEnvironment) GetOutputFiles() ([]string, error) {
	env.t.Helper()

	var files []string
	err := filepath.Walk(env.OutputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			relPath, _ := filepath.Rel(env.OutputDir, path)
			files = append(files, relPath)
		}
		return nil
	})

	return files, err
}

// ReadOutputFile reads content of generated file
func (env *IntegrationTestEnvironment) ReadOutputFile(name string) (string, error) {
	env.t.Helper()

	path := filepath.Join(env.OutputDir, name)
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// FileExists checks if file exists in output directory
func (env *IntegrationTestEnvironment) FileExists(name string) bool {
	env.t.Helper()

	path := filepath.Join(env.OutputDir, name)
	_, err := os.Stat(path)
	return err == nil
}
