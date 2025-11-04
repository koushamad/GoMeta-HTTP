package testing

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/modules/plugin"
)

// PluginTestSuite provides utilities for testing plugins
type PluginTestSuite struct {
	t          *testing.T
	pluginPath string
	workDir    string
	manager    *plugin.PluginManager //nolint:unused // Reserved for future plugin manager integration
	config     *plugin.PluginConfig
}

// NewPluginTestSuite creates a new test suite for a plugin
func NewPluginTestSuite(t *testing.T, pluginPath string) *PluginTestSuite {
	t.Helper()

	workDir := t.TempDir()

	return &PluginTestSuite{
		t:          t,
		pluginPath: pluginPath,
		workDir:    workDir,
		config: &plugin.PluginConfig{
			Name:     filepath.Base(pluginPath),
			Version:  "1.0.0",
			WorkDir:  workDir,
			LogLevel: "info",
		},
	}
}

// AssertPluginExecutes tests that a plugin executes successfully
func (s *PluginTestSuite) AssertPluginExecutes(p plugin.Plugin, input *plugin.PluginInput, expectedSuccess bool) *plugin.PluginOutput {
	s.t.Helper()

	ctx := context.Background()
	output, err := p.Execute(ctx, input)

	if err != nil && expectedSuccess {
		s.t.Fatalf("Execute failed unexpectedly: %v", err)
	}

	if output == nil {
		s.t.Fatal("Output is nil")
	}

	if output.Success != expectedSuccess {
		s.t.Fatalf("Expected success=%v, got %v. Errors: %v", expectedSuccess, output.Success, output.Errors)
	}

	return output
}

// AssertPluginInitializes tests that a plugin initializes successfully
func (s *PluginTestSuite) AssertPluginInitializes(p plugin.Plugin) {
	s.t.Helper()

	if err := p.Init(s.config); err != nil {
		s.t.Fatalf("Init failed: %v", err)
	}
}

// AssertPluginShutdown tests that a plugin shuts down cleanly
func (s *PluginTestSuite) AssertPluginShutdown(p plugin.Plugin) {
	s.t.Helper()

	if err := p.Shutdown(); err != nil {
		s.t.Fatalf("Shutdown failed: %v", err)
	}
}

// AssertCapabilities verifies plugin capabilities
func (s *PluginTestSuite) AssertCapabilities(p plugin.Plugin, expectedCaps map[string]bool) {
	s.t.Helper()

	caps := p.Capabilities()
	if caps == nil {
		s.t.Fatal("Capabilities is nil")
	}

	for key, expected := range expectedCaps {
		switch key {
		case "CanGenerate":
			if caps.CanGenerate != expected {
				s.t.Errorf("Expected CanGenerate=%v, got %v", expected, caps.CanGenerate)
			}
		case "CanValidate":
			if caps.CanValidate != expected {
				s.t.Errorf("Expected CanValidate=%v, got %v", expected, caps.CanValidate)
			}
		case "CanTransform":
			if caps.CanTransform != expected {
				s.t.Errorf("Expected CanTransform=%v, got %v", expected, caps.CanTransform)
			}
		case "CanAnalyze":
			if caps.CanAnalyze != expected {
				s.t.Errorf("Expected CanAnalyze=%v, got %v", expected, caps.CanAnalyze)
			}
		default:
			if caps.CustomCapabilities[key] != expected {
				s.t.Errorf("Expected CustomCapability[%s]=%v, got %v", key, expected, caps.CustomCapabilities[key])
			}
		}
	}
}

// AssertMetadata verifies plugin metadata
func (s *PluginTestSuite) AssertMetadata(p plugin.Plugin, expectedName, expectedVersion string) {
	s.t.Helper()

	meta := p.Metadata()
	if meta == nil {
		s.t.Fatal("Metadata is nil")
	}

	if meta.Name != expectedName {
		s.t.Errorf("Expected name=%s, got %s", expectedName, meta.Name)
	}

	if meta.Version != expectedVersion {
		s.t.Errorf("Expected version=%s, got %s", expectedVersion, meta.Version)
	}
}

// AssertMetrics verifies execution metrics
func (s *PluginTestSuite) AssertMetrics(output *plugin.PluginOutput, expectedFiles, expectedLines int) {
	s.t.Helper()

	if output.Metrics == nil {
		s.t.Fatal("Metrics is nil")
	}

	if output.Metrics.FilesAffected != expectedFiles {
		s.t.Errorf("Expected %d files affected, got %d", expectedFiles, output.Metrics.FilesAffected)
	}

	if output.Metrics.LinesProcessed != expectedLines {
		s.t.Errorf("Expected %d lines processed, got %d", expectedLines, output.Metrics.LinesProcessed)
	}

	if output.Metrics.Duration == 0 {
		s.t.Error("Expected non-zero duration")
	}
}

// CreateMockPlugin creates a mock plugin for testing
func CreateMockPlugin(name string) *MockPlugin {
	return &MockPlugin{
		name:           name,
		version:        "1.0.0",
		initCalled:     false,
		execCalled:     false,
		shutdownCalled: false,
	}
}

// MockPlugin is a simple plugin implementation for testing
type MockPlugin struct {
	name           string
	version        string
	initCalled     bool
	execCalled     bool
	shutdownCalled bool
	execError      error
	execOutput     *plugin.PluginOutput
	mu             sync.Mutex
}

func (m *MockPlugin) Init(config *plugin.PluginConfig) error {
	m.initCalled = true
	return nil
}

func (m *MockPlugin) Execute(ctx context.Context, input *plugin.PluginInput) (*plugin.PluginOutput, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.execCalled = true
	if m.execError != nil {
		return nil, m.execError
	}
	if m.execOutput != nil {
		return m.execOutput, nil
	}
	return &plugin.PluginOutput{
		Success: true,
		Data:    json.RawMessage(`{"result": "ok"}`),
		Metrics: plugin.NewExecutionMetrics(),
	}, nil
}

func (m *MockPlugin) Capabilities() *plugin.PluginCapabilities {
	return plugin.NewPluginCapabilities().WithGenerate()
}

func (m *MockPlugin) ProtocolVersion() int {
	return 1
}

func (m *MockPlugin) Metadata() *plugin.PluginMetadata {
	return &plugin.PluginMetadata{
		Name:    m.name,
		Version: m.version,
	}
}

func (m *MockPlugin) Shutdown() error {
	m.shutdownCalled = true
	return nil
}

// AssertInitCalled verifies Init was called
func (m *MockPlugin) AssertInitCalled(t *testing.T) {
	t.Helper()
	if !m.initCalled {
		t.Error("Expected Init to be called")
	}
}

// AssertExecCalled verifies Execute was called
func (m *MockPlugin) AssertExecCalled(t *testing.T) {
	t.Helper()
	if !m.execCalled {
		t.Error("Expected Execute to be called")
	}
}

// AssertShutdownCalled verifies Shutdown was called
func (m *MockPlugin) AssertShutdownCalled(t *testing.T) {
	t.Helper()
	if !m.shutdownCalled {
		t.Error("Expected Shutdown to be called")
	}
}

// SetExecuteError sets an error to return from Execute
func (m *MockPlugin) SetExecuteError(err error) {
	m.execError = err
}

// SetExecuteOutput sets custom output for Execute
func (m *MockPlugin) SetExecuteOutput(output *plugin.PluginOutput) {
	m.execOutput = output
}

// BenchmarkPlugin benchmarks plugin execution
func BenchmarkPlugin(b *testing.B, p plugin.Plugin, input *plugin.PluginInput) {
	config := &plugin.PluginConfig{
		Name:     "benchmark",
		Version:  "1.0.0",
		WorkDir:  b.TempDir(),
		LogLevel: "error",
	}

	if err := p.Init(config); err != nil {
		b.Fatalf("Init failed: %v", err)
	}
	defer func() { _ = p.Shutdown() }()

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := p.Execute(ctx, input)
		if err != nil {
			b.Fatalf("Execute failed: %v", err)
		}
	}
}

// TestPluginConcurrency tests concurrent plugin execution
func TestPluginConcurrency(t *testing.T, p plugin.Plugin, input *plugin.PluginInput, concurrent int) {
	t.Helper()

	config := &plugin.PluginConfig{
		Name:     "concurrent",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "error",
	}

	if err := p.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer func() { _ = p.Shutdown() }()

	ctx := context.Background()
	done := make(chan bool, concurrent)
	errors := make(chan error, concurrent)

	for i := 0; i < concurrent; i++ {
		go func() {
			_, err := p.Execute(ctx, input)
			if err != nil {
				errors <- err
			}
			done <- true
		}()
	}

	timeout := time.After(10 * time.Second)
	completed := 0

	for completed < concurrent {
		select {
		case <-done:
			completed++
		case err := <-errors:
			t.Errorf("Concurrent execution error: %v", err)
			completed++
		case <-timeout:
			t.Fatalf("Timeout waiting for concurrent executions (completed: %d/%d)", completed, concurrent)
		}
	}
}

// CreateTestPlugin creates a test plugin binary
func CreateTestPlugin(t *testing.T, pluginCode string) string {
	t.Helper()

	tmpDir := t.TempDir()
	pluginFile := filepath.Join(tmpDir, "plugin.go")

	if err := os.WriteFile(pluginFile, []byte(pluginCode), 0644); err != nil {
		t.Fatalf("Failed to write plugin code: %v", err)
	}

	outputBinary := filepath.Join(tmpDir, "plugin")

	// This would normally compile the plugin, but we skip it in tests
	// Real implementation would use: go build -o outputBinary pluginFile

	return outputBinary
}

// AssertFileCreated verifies a file was created by the plugin
func (s *PluginTestSuite) AssertFileCreated(path string) {
	s.t.Helper()

	fullPath := filepath.Join(s.workDir, path)
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		s.t.Errorf("Expected file to exist: %s", fullPath)
	}
}

// AssertFileContains verifies file content
func (s *PluginTestSuite) AssertFileContains(path, expected string) {
	s.t.Helper()

	fullPath := filepath.Join(s.workDir, path)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		s.t.Fatalf("Failed to read file %s: %v", fullPath, err)
	}

	if !contains(string(content), expected) {
		s.t.Errorf("File %s does not contain '%s'. Content: %s", path, expected, string(content))
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && (s[0:len(substr)] == substr || contains(s[1:], substr))))
}
