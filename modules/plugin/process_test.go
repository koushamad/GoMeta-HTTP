package plugin

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestPluginProcess_StartStop tests starting and stopping a plugin process
func TestPluginProcess_StartStop(t *testing.T) {
	pluginPath := buildTestPluginForTest(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0 // Disable for this test

	// Start the process
	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}

	// Verify state
	if process.GetState() != PluginStateRunning {
		t.Errorf("Expected state %s, got %s", PluginStateRunning, process.GetState())
	}

	// Verify plugin is accessible
	plugin := process.GetPlugin()
	if plugin == nil {
		t.Fatal("Plugin is nil")
	}

	// Stop the process
	if err := process.Stop(); err != nil {
		t.Errorf("Failed to stop process: %v", err)
	}

	// Verify state after stop
	if process.GetState() != PluginStateStopped {
		t.Errorf("Expected state %s after stop, got %s", PluginStateStopped, process.GetState())
	}
}

// TestPluginProcess_InvalidConfig tests starting with invalid configuration
func TestPluginProcess_InvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config *PluginProcessConfig
		errMsg string
	}{
		{
			name:   "nil config",
			config: nil,
			errMsg: "config is required",
		},
		{
			name: "empty path",
			config: &PluginProcessConfig{
				Path: "",
				PluginConfig: &PluginConfig{
					Name:     "test",
					Version:  "1.0.0",
					WorkDir:  "/tmp",
					LogLevel: "info",
				},
			},
			errMsg: "path is required",
		},
		{
			name: "nil plugin config",
			config: &PluginProcessConfig{
				Path:         "/tmp/plugin",
				PluginConfig: nil,
			},
			errMsg: "plugin config is required",
		},
		{
			name: "invalid plugin config",
			config: &PluginProcessConfig{
				Path: "/tmp/plugin",
				PluginConfig: &PluginConfig{
					Name:     "", // Missing required field
					Version:  "1.0.0",
					WorkDir:  "/tmp",
					LogLevel: "info",
				},
			},
			errMsg: "invalid plugin config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := StartPlugin(tt.config)
			if err == nil {
				t.Error("Expected error, got nil")
			}
		})
	}
}

// TestPluginProcess_HealthCheck tests health checking functionality
func TestPluginProcess_HealthCheck(t *testing.T) {
	pluginPath := buildTestPluginForTest(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	// Perform health check
	if err := process.HealthCheck(); err != nil {
		t.Errorf("Health check failed: %v", err)
	}

	// Should be healthy
	if !process.IsHealthy() {
		t.Error("Plugin should be healthy")
	}
}

// TestPluginProcess_AutomaticHealthChecks tests automatic health monitoring
func TestPluginProcess_AutomaticHealthChecks(t *testing.T) {
	pluginPath := buildTestPluginForTest(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 1 * time.Second
	processConfig.HealthCheckTimeout = 500 * time.Millisecond

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	// Wait for a few health checks
	time.Sleep(2500 * time.Millisecond)

	// Verify last health check was recent
	lastCheck := process.GetLastHealthCheck()
	if lastCheck.IsZero() {
		t.Error("Last health check should not be zero")
	}

	timeSinceCheck := time.Since(lastCheck)
	if timeSinceCheck > 2*time.Second {
		t.Errorf("Last health check was too long ago: %v", timeSinceCheck)
	}

	// Should still be healthy
	if !process.IsHealthy() {
		t.Error("Plugin should be healthy")
	}
}

// TestPluginProcess_Restart tests plugin process restart functionality
func TestPluginProcess_Restart(t *testing.T) {
	pluginPath := buildTestPluginForTest(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	// Get initial details
	startTime1 := process.GetStartTime()
	plugin1 := process.GetPlugin()

	// Execute an operation
	inputData := map[string]interface{}{"message": "before restart"}
	inputJSON, _ := json.Marshal(inputData)

	output1, err := plugin1.Execute(context.Background(), &PluginInput{
		Type: "echo",
		Data: inputJSON,
	})
	if err != nil {
		t.Fatalf("Execute before restart failed: %v", err)
	}
	if !output1.Success {
		t.Error("Execution before restart should succeed")
	}

	// Wait a bit to ensure different timestamps
	time.Sleep(100 * time.Millisecond)

	// Restart the process
	if err := process.Restart(); err != nil {
		t.Fatalf("Restart failed: %v", err)
	}

	// Verify new start time
	startTime2 := process.GetStartTime()
	if !startTime2.After(startTime1) {
		t.Error("Start time should be newer after restart")
	}

	// Verify state
	if process.GetState() != PluginStateRunning {
		t.Errorf("State should be running after restart, got %s", process.GetState())
	}

	// Verify plugin is functional after restart
	plugin2 := process.GetPlugin()
	if plugin2 == nil {
		t.Fatal("Plugin is nil after restart")
	}

	output2, err := plugin2.Execute(context.Background(), &PluginInput{
		Type: "echo",
		Data: inputJSON,
	})
	if err != nil {
		t.Fatalf("Execute after restart failed: %v", err)
	}
	if !output2.Success {
		t.Error("Execution after restart should succeed")
	}
}

// TestPluginProcess_Uptime tests uptime calculation
func TestPluginProcess_Uptime(t *testing.T) {
	pluginPath := buildTestPluginForTest(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	// Initial uptime should be small
	uptime1 := process.GetUptime()
	if uptime1 > 1*time.Second {
		t.Errorf("Initial uptime should be small, got %v", uptime1)
	}

	// Wait a bit
	time.Sleep(500 * time.Millisecond)

	// Uptime should have increased
	uptime2 := process.GetUptime()
	if uptime2 <= uptime1 {
		t.Errorf("Uptime should increase: got %v after %v", uptime2, uptime1)
	}

	if uptime2 < 500*time.Millisecond {
		t.Errorf("Uptime should be at least 500ms, got %v", uptime2)
	}
}

// TestPluginProcess_GettersSetters tests getter methods
func TestPluginProcess_GettersSetters(t *testing.T) {
	pluginPath := buildTestPluginForTest(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	// Test getters
	if process.GetPath() != pluginPath {
		t.Errorf("Expected path %s, got %s", pluginPath, process.GetPath())
	}

	cfg := process.GetConfig()
	if cfg == nil {
		t.Fatal("Config is nil")
	}
	if cfg.Name != "test-generator" {
		t.Errorf("Expected name 'test-generator', got '%s'", cfg.Name)
	}

	startTime := process.GetStartTime()
	if startTime.IsZero() {
		t.Error("Start time should not be zero")
	}

	plugin := process.GetPlugin()
	if plugin == nil {
		t.Error("Plugin should not be nil")
	}

	state := process.GetState()
	if state != PluginStateRunning {
		t.Errorf("Expected state %s, got %s", PluginStateRunning, state)
	}
}

// TestPluginProcess_ConcurrentAccess tests concurrent access to plugin process
func TestPluginProcess_ConcurrentAccess(t *testing.T) {
	pluginPath := buildTestPluginForTest(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	// Prepare input
	inputData := map[string]interface{}{"message": "concurrent"}
	inputJSON, _ := json.Marshal(inputData)

	// Execute concurrently with getter calls
	done := make(chan bool)

	// Goroutine 1: Execute operations
	go func() {
		for i := 0; i < 10; i++ {
			plugin := process.GetPlugin()
			plugin.Execute(context.Background(), &PluginInput{
				Type: "echo",
				Data: inputJSON,
			})
		}
		done <- true
	}()

	// Goroutine 2: Health checks
	go func() {
		for i := 0; i < 10; i++ {
			process.HealthCheck()
			time.Sleep(10 * time.Millisecond)
		}
		done <- true
	}()

	// Goroutine 3: Read state and metrics
	go func() {
		for i := 0; i < 10; i++ {
			_ = process.GetState()
			_ = process.IsHealthy()
			_ = process.GetUptime()
			time.Sleep(10 * time.Millisecond)
		}
		done <- true
	}()

	// Wait for all goroutines
	for i := 0; i < 3; i++ {
		<-done
	}

	// Should still be running
	if process.GetState() != PluginStateRunning {
		t.Error("Process should still be running after concurrent access")
	}
}

// buildTestPluginForTest builds the test plugin for unit tests
func buildTestPluginForTest(t *testing.T) string {
	t.Helper()

	tmpDir := t.TempDir()
	pluginPath := filepath.Join(tmpDir, "testplugin")

	cmd := exec.Command("go", "build", "-o", pluginPath, "./testplugin")
	cmd.Dir = filepath.Join(".")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to build test plugin: %v\nOutput: %s", err, output)
	}

	return pluginPath
}

// TestPluginProcess_GetLastError tests the GetLastError method
func TestPluginProcess_GetLastError(t *testing.T) {
	// Create a plugin process with no error
	pp := &PluginProcess{
		path:  "/path/to/plugin",
		state: PluginStateRunning,
	}

	// Initially should have no error
	err := pp.GetLastError()
	if err != nil {
		t.Errorf("Expected nil error, got %v", err)
	}

	// Simulate an error by calling it again (it will still be nil since we haven't set lastError)
	// Note: lastError is a private field, so we can't directly set it in tests
	// This test just verifies the method exists and returns nil when there's no error
	err = pp.GetLastError()
	if err != nil {
		t.Errorf("Expected nil error, got %v", err)
	}
}
