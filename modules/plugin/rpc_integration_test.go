package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// TestRPCIntegration_PluginLifecycle tests the complete plugin lifecycle via RPC
func TestRPCIntegration_PluginLifecycle(t *testing.T) {
	// Build the test plugin first
	pluginPath := buildTestPlugin(t)
	defer os.Remove(pluginPath)

	// Create plugin config
	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
		Timeout:  10 * time.Second,
	}

	// Start the plugin process
	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 5 * time.Second

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	// Verify plugin is running
	if process.GetState() != PluginStateRunning {
		t.Errorf("Expected state %s, got %s", PluginStateRunning, process.GetState())
	}

	// Get the plugin client
	plugin := process.GetPlugin()
	if plugin == nil {
		t.Fatal("Plugin client is nil")
	}

	// Test protocol version
	version := plugin.ProtocolVersion()
	if !IsVersionSupported(version) {
		t.Errorf("Unsupported protocol version: %d", version)
	}

	// Test metadata
	metadata := plugin.Metadata()
	if metadata == nil {
		t.Fatal("Metadata is nil")
	}
	if metadata.Name != "test-generator" {
		t.Errorf("Expected name 'test-generator', got '%s'", metadata.Name)
	}

	// Test capabilities
	caps := plugin.Capabilities()
	if caps == nil {
		t.Fatal("Capabilities are nil")
	}
	if !caps.CanGenerate {
		t.Error("Expected CanGenerate to be true")
	}

	// Test shutdown
	if err := plugin.Shutdown(); err != nil {
		t.Errorf("Shutdown failed: %v", err)
	}
}

// TestRPCIntegration_ExecuteGenerate tests code generation via RPC
func TestRPCIntegration_ExecuteGenerate(t *testing.T) {
	pluginPath := buildTestPlugin(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0 // Disable for this test

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	plugin := process.GetPlugin()

	// Prepare generate input
	inputData := map[string]interface{}{
		"template": "basic",
		"data": map[string]string{
			"name": "TestStruct",
			"type": "struct",
		},
	}

	inputJSON, err := json.Marshal(inputData)
	if err != nil {
		t.Fatalf("Failed to marshal input: %v", err)
	}

	input := &PluginInput{
		Type: "generate",
		Data: inputJSON,
	}

	// Execute generation
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	output, err := plugin.Execute(ctx, input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	// Verify output
	if !output.Success {
		t.Errorf("Expected success, got errors: %v", output.Errors)
	}

	if output.Data == nil {
		t.Fatal("Output data is nil")
	}

	// Parse output data
	var outputData map[string]interface{}
	if err := json.Unmarshal(output.Data, &outputData); err != nil {
		t.Fatalf("Failed to unmarshal output: %v", err)
	}

	code, ok := outputData["code"].(string)
	if !ok {
		t.Fatal("Output code is not a string")
	}

	if code == "" {
		t.Error("Generated code is empty")
	}

	// Verify metrics
	if output.Metrics == nil {
		t.Fatal("Metrics are nil")
	}

	if output.Metrics.Duration == 0 {
		t.Error("Duration should not be zero")
	}

	if output.Metrics.LinesProcessed != 10 {
		t.Errorf("Expected 10 lines processed, got %d", output.Metrics.LinesProcessed)
	}
}

// TestRPCIntegration_MultipleExecutions tests multiple RPC calls in sequence
func TestRPCIntegration_MultipleExecutions(t *testing.T) {
	pluginPath := buildTestPlugin(t)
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

	plugin := process.GetPlugin()

	// Execute multiple operations
	operations := []string{"generate", "validate", "transform", "echo"}

	for i, opType := range operations {
		t.Run(opType, func(t *testing.T) {
			inputData := map[string]interface{}{
				"message": fmt.Sprintf("test %d", i),
			}

			if opType == "generate" {
				inputData = map[string]interface{}{
					"template": "test",
					"data":     map[string]string{"key": "value"},
				}
			} else if opType == "validate" {
				inputData = map[string]interface{}{
					"code":  "package main",
					"rules": []string{"syntax"},
				}
			} else if opType == "transform" {
				inputData = map[string]interface{}{
					"input":     "test",
					"transform": "uppercase",
				}
			}

			inputJSON, _ := json.Marshal(inputData)

			input := &PluginInput{
				Type: opType,
				Data: inputJSON,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			output, err := plugin.Execute(ctx, input)
			if err != nil {
				t.Fatalf("Execute failed: %v", err)
			}

			if !output.Success {
				t.Errorf("Expected success for %s, got errors: %v", opType, output.Errors)
			}
		})
	}
}

// TestRPCIntegration_ConcurrentExecutions tests concurrent RPC calls
func TestRPCIntegration_ConcurrentExecutions(t *testing.T) {
	pluginPath := buildTestPlugin(t)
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

	plugin := process.GetPlugin()

	// Prepare input
	inputData := map[string]interface{}{
		"message": "concurrent test",
	}
	inputJSON, _ := json.Marshal(inputData)

	input := &PluginInput{
		Type: "echo",
		Data: inputJSON,
	}

	// Execute concurrently
	const numGoroutines = 10
	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			output, err := plugin.Execute(ctx, input)
			if err != nil {
				errors <- fmt.Errorf("goroutine %d: %w", id, err)
				return
			}

			if !output.Success {
				errors <- fmt.Errorf("goroutine %d: execution failed", id)
				return
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Error(err)
	}
}

// TestRPCIntegration_HealthCheck tests health checking via RPC
func TestRPCIntegration_HealthCheck(t *testing.T) {
	pluginPath := buildTestPlugin(t)
	defer os.Remove(pluginPath)

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 2 * time.Second
	processConfig.HealthCheckTimeout = 1 * time.Second

	process, err := StartPlugin(processConfig)
	if err != nil {
		t.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	// Initial health check
	if err := process.HealthCheck(); err != nil {
		t.Errorf("Initial health check failed: %v", err)
	}

	if !process.IsHealthy() {
		t.Error("Plugin should be healthy")
	}

	// Wait for automatic health check
	time.Sleep(3 * time.Second)

	// Verify health status was updated
	lastCheck := process.GetLastHealthCheck()
	if lastCheck.IsZero() {
		t.Error("Last health check time should not be zero")
	}

	// Should still be healthy
	if !process.IsHealthy() {
		t.Error("Plugin should still be healthy")
	}
}

// TestRPCIntegration_ProcessRestart tests plugin process restart
func TestRPCIntegration_ProcessRestart(t *testing.T) {
	pluginPath := buildTestPlugin(t)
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

	// Get initial start time
	startTime1 := process.GetStartTime()

	// Execute an operation
	plugin := process.GetPlugin()
	inputData := map[string]interface{}{"message": "before restart"}
	inputJSON, _ := json.Marshal(inputData)

	output1, err := plugin.Execute(context.Background(), &PluginInput{
		Type: "echo",
		Data: inputJSON,
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if !output1.Success {
		t.Error("First execution should succeed")
	}

	// Restart the process
	if err := process.Restart(); err != nil {
		t.Fatalf("Restart failed: %v", err)
	}

	// Verify new start time
	startTime2 := process.GetStartTime()
	if !startTime2.After(startTime1) {
		t.Error("Start time should be newer after restart")
	}

	// Verify plugin is still functional
	plugin = process.GetPlugin()
	output2, err := plugin.Execute(context.Background(), &PluginInput{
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

// TestRPCIntegration_EnhancedClient tests the enhanced client with health monitoring
func TestRPCIntegration_EnhancedClient(t *testing.T) {
	pluginPath := buildTestPlugin(t)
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

	// Create enhanced client
	clientConfig := DefaultEnhancedClientConfig(process.GetPlugin())
	clientConfig.Process = process
	clientConfig.HealthCheckInterval = 2 * time.Second
	clientConfig.AutoRestart = true
	clientConfig.MaxRestarts = 2

	client := NewEnhancedClient(clientConfig)

	// Perform health check
	status, err := client.PerformHealthCheck()
	if err != nil {
		t.Errorf("Health check failed: %v", err)
	}
	if !status.Healthy {
		t.Error("Plugin should be healthy")
	}

	// Execute via enhanced client
	inputData := map[string]interface{}{"message": "test"}
	inputJSON, _ := json.Marshal(inputData)

	output, err := client.Execute(context.Background(), &PluginInput{
		Type: "echo",
		Data: inputJSON,
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if !output.Success {
		t.Error("Execution should succeed")
	}

	// Get health report
	report := client.GetHealthReport()
	if report == nil {
		t.Error("Health report should not be nil")
	}
	if report.TotalChecks == 0 {
		t.Error("Should have at least one health check")
	}
}

// TestRPCIntegration_ErrorHandling tests error handling in RPC communication
func TestRPCIntegration_ErrorHandling(t *testing.T) {
	pluginPath := buildTestPlugin(t)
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

	plugin := process.GetPlugin()

	// Test with invalid input type
	inputData := map[string]interface{}{"message": "test"}
	inputJSON, _ := json.Marshal(inputData)

	output, err := plugin.Execute(context.Background(), &PluginInput{
		Type: "invalid_type",
		Data: inputJSON,
	})

	// Should not return error from Execute, but output should indicate failure
	if err != nil {
		t.Errorf("Execute should not return error: %v", err)
	}

	if output.Success {
		t.Error("Output should indicate failure for invalid type")
	}

	if len(output.Errors) == 0 {
		t.Error("Output should contain error messages")
	}
}

// buildTestPlugin builds the test plugin binary and returns its path
func buildTestPlugin(t *testing.T) string {
	t.Helper()

	// Create temporary directory for the binary
	tmpDir := t.TempDir()
	pluginPath := filepath.Join(tmpDir, "testplugin")

	// Build the plugin
	cmd := exec.Command("go", "build", "-o", pluginPath, "./testplugin")
	cmd.Dir = filepath.Join(".") // modules/plugin directory

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to build test plugin: %v\nOutput: %s", err, output)
	}

	return pluginPath
}

// BenchmarkRPCCall benchmarks RPC call latency
func BenchmarkRPCCall(b *testing.B) {
	// Build the test plugin
	tmpDir := b.TempDir()
	pluginPath := filepath.Join(tmpDir, "testplugin")

	cmd := exec.Command("go", "build", "-o", pluginPath, "./testplugin")
	cmd.Dir = filepath.Join(".")

	if output, err := cmd.CombinedOutput(); err != nil {
		b.Fatalf("Failed to build test plugin: %v\nOutput: %s", err, output)
	}

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "error", // Reduce logging overhead
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0

	process, err := StartPlugin(processConfig)
	if err != nil {
		b.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	plugin := process.GetPlugin()

	// Prepare input
	inputData := map[string]interface{}{"message": "benchmark"}
	inputJSON, _ := json.Marshal(inputData)

	input := &PluginInput{
		Type: "echo",
		Data: inputJSON,
	}

	ctx := context.Background()

	// Reset timer before benchmarking
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := plugin.Execute(ctx, input)
		if err != nil {
			b.Fatalf("Execute failed: %v", err)
		}
	}
}

// BenchmarkHealthCheck benchmarks health check latency
func BenchmarkHealthCheck(b *testing.B) {
	tmpDir := b.TempDir()
	pluginPath := filepath.Join(tmpDir, "testplugin")

	cmd := exec.Command("go", "build", "-o", pluginPath, "./testplugin")
	cmd.Dir = filepath.Join(".")

	if output, err := cmd.CombinedOutput(); err != nil {
		b.Fatalf("Failed to build test plugin: %v\nOutput: %s", err, output)
	}

	config := &PluginConfig{
		Name:     "test-generator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "error",
	}

	processConfig := DefaultPluginProcessConfig(pluginPath, config)
	processConfig.HealthCheckInterval = 0

	process, err := StartPlugin(processConfig)
	if err != nil {
		b.Fatalf("Failed to start plugin: %v", err)
	}
	defer process.Stop()

	checker := NewHealthChecker(30*time.Second, 5*time.Second)
	plugin := process.GetPlugin()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := checker.CheckPlugin(plugin)
		if err != nil {
			b.Fatalf("Health check failed: %v", err)
		}
	}
}
