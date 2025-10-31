package plugin

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// TestEnhancedClient_Creation tests creating an enhanced client
func TestEnhancedClient_Creation(t *testing.T) {
	mockPlugin := NewMockPlugin()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	client := NewEnhancedClient(cfg)

	if client == nil {
		t.Fatal("Enhanced client should not be nil")
	}

	if client.ProtocolVersion() != CurrentProtocolVersion {
		t.Errorf("Expected protocol version %d, got %d", CurrentProtocolVersion, client.ProtocolVersion())
	}
}

// TestEnhancedClient_Init tests plugin initialization
func TestEnhancedClient_Init(t *testing.T) {
	mockPlugin := NewMockPlugin()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	client := NewEnhancedClient(cfg)

	pluginConfig := &PluginConfig{
		Name:     "test",
		Version:  "1.0.0",
		WorkDir:  "/tmp",
		LogLevel: "info",
	}

	if err := client.Init(pluginConfig); err != nil {
		t.Errorf("Init failed: %v", err)
	}

	if !mockPlugin.initCalled {
		t.Error("Plugin Init should have been called")
	}
}

// TestEnhancedClient_Execute tests execution through enhanced client
func TestEnhancedClient_Execute(t *testing.T) {
	mockPlugin := NewMockPlugin()
	mockPlugin.initCalled = true // Simulate initialized state

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	cfg.HealthCheckInterval = 0 // Disable health checks for this test
	client := NewEnhancedClient(cfg)

	inputData := map[string]interface{}{"message": "test"}
	inputJSON, _ := json.Marshal(inputData)

	output, err := client.Execute(context.Background(), &PluginInput{
		Type: "echo",
		Data: inputJSON,
	})

	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	if !output.Success {
		t.Error("Output should be successful")
	}

	if !mockPlugin.executeCalled {
		t.Error("Expected execute to be called")
	}
}

// TestEnhancedClient_HealthCheck tests health checking through enhanced client
func TestEnhancedClient_HealthCheck(t *testing.T) {
	mockPlugin := NewMockPlugin()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	cfg.HealthCheckInterval = 1 * time.Second
	client := NewEnhancedClient(cfg)

	status, err := client.PerformHealthCheck()
	if err != nil {
		t.Errorf("Health check failed: %v", err)
	}

	if !status.Healthy {
		t.Error("Plugin should be healthy")
	}

	if !client.IsHealthy() {
		t.Error("Client should report as healthy")
	}

	// Verify last health check is recorded
	lastCheck := client.GetLastHealthCheck()
	if lastCheck == nil {
		t.Error("Last health check should not be nil")
	}
}

// TestEnhancedClient_HealthReport tests health report generation
func TestEnhancedClient_HealthReport(t *testing.T) {
	mockPlugin := NewMockPlugin()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	cfg.HealthCheckInterval = 100 * time.Millisecond
	client := NewEnhancedClient(cfg)

	// Perform several health checks
	for i := 0; i < 3; i++ {
		client.PerformHealthCheck()
		time.Sleep(50 * time.Millisecond)
	}

	report := client.GetHealthReport()
	if report == nil {
		t.Fatal("Health report should not be nil")
	}

	if report.TotalChecks < 3 {
		t.Errorf("Expected at least 3 health checks, got %d", report.TotalChecks)
	}

	if report.PluginName != "mock-plugin" {
		t.Errorf("Expected plugin name 'mock-plugin', got '%s'", report.PluginName)
	}
}

// TestEnhancedClient_ErrorTracking tests error counting
func TestEnhancedClient_ErrorTracking(t *testing.T) {
	mockPlugin := NewMockPlugin()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	cfg.HealthCheckInterval = 0
	cfg.MaxErrors = 3
	client := NewEnhancedClient(cfg)

	// Initial error count should be 0
	if client.GetErrorCount() != 0 {
		t.Errorf("Initial error count should be 0, got %d", client.GetErrorCount())
	}
}

// TestEnhancedClient_Capabilities tests getting capabilities
func TestEnhancedClient_Capabilities(t *testing.T) {
	mockPlugin := NewMockPlugin()
	mockPlugin.capabilities = NewPluginCapabilities().WithGenerate().WithValidate()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	client := NewEnhancedClient(cfg)

	clientCaps := client.Capabilities()
	if !clientCaps.CanGenerate {
		t.Error("Expected CanGenerate to be true")
	}

	if !clientCaps.CanValidate {
		t.Error("Expected CanValidate to be true")
	}
}

// TestEnhancedClient_Metadata tests getting metadata
func TestEnhancedClient_Metadata(t *testing.T) {
	mockPlugin := NewMockPlugin()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	client := NewEnhancedClient(cfg)

	metadata := client.Metadata()
	if metadata.Name != "mock-plugin" {
		t.Errorf("Expected name 'mock-plugin', got '%s'", metadata.Name)
	}

	if metadata.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", metadata.Version)
	}

	if metadata.Author != "Test" {
		t.Errorf("Expected author 'Test', got '%s'", metadata.Author)
	}
}

// TestEnhancedClient_Shutdown tests shutdown
func TestEnhancedClient_Shutdown(t *testing.T) {
	mockPlugin := NewMockPlugin()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	client := NewEnhancedClient(cfg)

	if err := client.Shutdown(); err != nil {
		t.Errorf("Shutdown failed: %v", err)
	}

	if !mockPlugin.shutdownCalled {
		t.Error("Plugin Shutdown should have been called")
	}
}

// TestEnhancedClient_AutoRestart tests auto-restart functionality
func TestEnhancedClient_AutoRestart(t *testing.T) {
	mockPlugin := NewMockPlugin()

	cfg := DefaultEnhancedClientConfig(mockPlugin)
	cfg.AutoRestart = true
	cfg.MaxRestarts = 3
	client := NewEnhancedClient(cfg)

	// Verify auto-restart setting
	if !client.GetAutoRestart() {
		t.Error("Auto-restart should be enabled")
	}

	// Disable and verify
	client.SetAutoRestart(false)
	if client.GetAutoRestart() {
		t.Error("Auto-restart should be disabled")
	}

	// Initial restart count should be 0
	if client.GetRestartCount() != 0 {
		t.Errorf("Initial restart count should be 0, got %d", client.GetRestartCount())
	}
}

// TestEnhancedClient_NilPlugin tests enhanced client with nil plugin
func TestEnhancedClient_NilPlugin(t *testing.T) {
	cfg := DefaultEnhancedClientConfig(nil)
	cfg.HealthCheckInterval = 0
	client := NewEnhancedClient(cfg)

	// Init should fail
	if err := client.Init(&PluginConfig{
		Name:     "test",
		Version:  "1.0.0",
		WorkDir:  "/tmp",
		LogLevel: "info",
	}); err == nil {
		t.Error("Init should fail with nil plugin")
	}

	// Execute should fail
	inputData := map[string]interface{}{"message": "test"}
	inputJSON, _ := json.Marshal(inputData)

	_, err := client.Execute(context.Background(), &PluginInput{
		Type: "echo",
		Data: inputJSON,
	})
	if err == nil {
		t.Error("Execute should fail with nil plugin")
	}

	// Capabilities should return defaults
	caps := client.Capabilities()
	if caps == nil {
		t.Error("Capabilities should return default values, not nil")
	}

	// Metadata should return empty
	metadata := client.Metadata()
	if metadata == nil {
		t.Error("Metadata should return empty struct, not nil")
	}
}
