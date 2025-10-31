package testing

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kousha/gometa/modules/plugin"
)

func TestNewPluginTestSuite(t *testing.T) {
	suite := NewPluginTestSuite(t, "/path/to/plugin")

	if suite == nil {
		t.Fatal("Expected non-nil suite")
	}

	if suite.pluginPath != "/path/to/plugin" {
		t.Errorf("Expected plugin path '/path/to/plugin', got %s", suite.pluginPath)
	}
}

func TestMockPlugin_Lifecycle(t *testing.T) {
	mock := CreateMockPlugin("test")

	// Test Init
	config := &plugin.PluginConfig{
		Name:     "test",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	if err := mock.Init(config); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	mock.AssertInitCalled(t)

	// Test Execute
	input := &plugin.PluginInput{
		Type: "test",
		Data: json.RawMessage(`{}`),
	}

	output, err := mock.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	mock.AssertExecCalled(t)

	if !output.Success {
		t.Error("Expected successful execution")
	}

	// Test Shutdown
	if err := mock.Shutdown(); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
	mock.AssertShutdownCalled(t)
}

func TestMockPlugin_CustomError(t *testing.T) {
	mock := CreateMockPlugin("test")
	expectedErr := errors.New("custom error")
	mock.SetExecuteError(expectedErr)

	input := &plugin.PluginInput{
		Type: "test",
		Data: json.RawMessage(`{}`),
	}

	_, err := mock.Execute(context.Background(), input)
	if err != expectedErr {
		t.Errorf("Expected error %v, got %v", expectedErr, err)
	}
}

func TestMockPlugin_CustomOutput(t *testing.T) {
	mock := CreateMockPlugin("test")
	customOutput := &plugin.PluginOutput{
		Success: false,
		Errors:  []string{"custom error"},
		Data:    json.RawMessage(`{"custom": "data"}`),
		Metrics: plugin.NewExecutionMetrics(),
	}
	mock.SetExecuteOutput(customOutput)

	input := &plugin.PluginInput{
		Type: "test",
		Data: json.RawMessage(`{}`),
	}

	output, err := mock.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if output.Success {
		t.Error("Expected failure")
	}

	if len(output.Errors) != 1 || output.Errors[0] != "custom error" {
		t.Errorf("Expected custom error, got %v", output.Errors)
	}
}

func TestAssertPluginExecutes_Success(t *testing.T) {
	mock := CreateMockPlugin("test")
	suite := NewPluginTestSuite(t, "/path/to/plugin")

	suite.AssertPluginInitializes(mock)

	input := &plugin.PluginInput{
		Type: "test",
		Data: json.RawMessage(`{}`),
	}

	output := suite.AssertPluginExecutes(mock, input, true)
	if output == nil {
		t.Fatal("Expected non-nil output")
	}
}

func TestAssertCapabilities(t *testing.T) {
	mock := CreateMockPlugin("test")
	suite := NewPluginTestSuite(t, "/path/to/plugin")

	expectedCaps := map[string]bool{
		"CanGenerate": true,
		"CanValidate": false,
	}

	suite.AssertCapabilities(mock, expectedCaps)
}

func TestAssertMetadata(t *testing.T) {
	mock := CreateMockPlugin("test")
	suite := NewPluginTestSuite(t, "/path/to/plugin")

	suite.AssertMetadata(mock, "test", "1.0.0")
}

func TestAssertMetrics(t *testing.T) {
	suite := NewPluginTestSuite(t, "/path/to/plugin")

	metrics := plugin.NewExecutionMetrics()
	metrics.FilesAffected = 2
	metrics.LinesProcessed = 10
	metrics.Complete()

	output := &plugin.PluginOutput{
		Success: true,
		Metrics: metrics,
	}

	suite.AssertMetrics(output, 2, 10)
}

func TestAssertFileCreated(t *testing.T) {
	suite := NewPluginTestSuite(t, "/path/to/plugin")

	// Create a test file
	testFile := filepath.Join(suite.workDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	suite.AssertFileCreated("test.txt")
}

func TestAssertFileContains(t *testing.T) {
	suite := NewPluginTestSuite(t, "/path/to/plugin")

	// Create a test file with content
	testFile := filepath.Join(suite.workDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("Hello World"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	suite.AssertFileContains("test.txt", "Hello")
}

func TestTestPluginConcurrency(t *testing.T) {
	mock := CreateMockPlugin("test")

	input := &plugin.PluginInput{
		Type: "test",
		Data: json.RawMessage(`{}`),
	}

	TestPluginConcurrency(t, mock, input, 10)
}

func BenchmarkMockPlugin(b *testing.B) {
	mock := CreateMockPlugin("benchmark")

	input := &plugin.PluginInput{
		Type: "test",
		Data: json.RawMessage(`{}`),
	}

	BenchmarkPlugin(b, mock, input)
}
