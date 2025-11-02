package plugin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// TestProcessIsolator tests process isolation functionality
func TestProcessIsolator(t *testing.T) {
	tests := []struct {
		name      string
		config    *IsolationConfig
		testFunc  func(*testing.T, *ProcessIsolator)
		skipOnCI  bool
	}{
		{
			name: "basic_isolation",
			config: &IsolationConfig{
				Enabled: true,
				WorkDir: "/tmp/test-gometa-plugins",
			},
			testFunc: testBasicIsolation,
			skipOnCI: true, // Requires process isolation privileges
		},
		{
			name: "process_monitoring",
			config: &IsolationConfig{
				Enabled: true,
				WorkDir: "/tmp/test-gometa-plugins",
			},
			testFunc: testProcessMonitoring,
			skipOnCI: true, // Requires process isolation privileges
		},
		{
			name: "graceful_shutdown",
			config: &IsolationConfig{
				Enabled: true,
				WorkDir: "/tmp/test-gometa-plugins",
			},
			testFunc: testGracefulShutdown,
			skipOnCI: true, // Requires process isolation privileges
		},
		{
			name: "forced_shutdown",
			config: &IsolationConfig{
				Enabled: true,
				WorkDir: "/tmp/test-gometa-plugins",
			},
			testFunc: testForcedShutdown,
			skipOnCI: true, // Requires process isolation privileges
		},
		{
			name: "namespace_isolation",
			config: &IsolationConfig{
				Enabled:       true,
				WorkDir:       "/tmp/test-gometa-plugins",
				UseNamespaces: runtime.GOOS == "linux",
			},
			testFunc: testNamespaceIsolation,
			skipOnCI: true, // Requires privileges
		},
		{
			name: "concurrent_processes",
			config: &IsolationConfig{
				Enabled: true,
				WorkDir: "/tmp/test-gometa-plugins",
			},
			testFunc: testConcurrentProcesses,
			skipOnCI: true, // Requires process isolation privileges
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipOnCI && (os.Getenv("CI") == "true" || runtime.GOOS == "darwin") {
				t.Skip("Skipping test that requires privileges (not available in CI or on macOS)")
			}

			isolator := NewProcessIsolator(tt.config)
			defer func() {
				// Cleanup
				isolator.StopAll(5 * time.Second)
				os.RemoveAll(tt.config.WorkDir)
			}()

			tt.testFunc(t, isolator)
		})
	}
}

func testBasicIsolation(t *testing.T, isolator *ProcessIsolator) {
	ctx := context.Background()
	pluginID := "test-plugin-1"

	// Use a simple command for testing
	err := isolator.StartIsolatedPlugin(ctx, pluginID, "/bin/sleep", []string{"1"}, nil)
	if err != nil {
		t.Fatalf("Failed to start isolated plugin: %v", err)
	}

	// Check if running
	if !isolator.IsRunning(pluginID) {
		t.Fatal("Plugin should be running")
	}

	// Get process info
	info, err := isolator.GetProcessInfo(pluginID)
	if err != nil {
		t.Fatalf("Failed to get process info: %v", err)
	}

	if info["plugin_id"] != pluginID {
		t.Errorf("Expected plugin_id %s, got %v", pluginID, info["plugin_id"])
	}

	// Stop the process
	err = isolator.StopIsolatedPlugin(pluginID, 5*time.Second)
	if err != nil {
		t.Fatalf("Failed to stop plugin: %v", err)
	}

	// Check if stopped
	if isolator.IsRunning(pluginID) {
		t.Fatal("Plugin should not be running after stop")
	}
}

func testProcessMonitoring(t *testing.T, isolator *ProcessIsolator) {
	ctx := context.Background()
	pluginID := "test-plugin-monitor"

	// Start a longer-running process
	err := isolator.StartIsolatedPlugin(ctx, pluginID, "/bin/sleep", []string{"3"}, nil)
	if err != nil {
		t.Fatalf("Failed to start isolated plugin: %v", err)
	}

	// Let it run for a bit
	time.Sleep(1 * time.Second)

	// Get process info multiple times
	for i := 0; i < 3; i++ {
		info, err := isolator.GetProcessInfo(pluginID)
		if err != nil {
			t.Fatalf("Failed to get process info: %v", err)
		}

		uptime, ok := info["uptime_seconds"].(float64)
		if !ok || uptime <= 0 {
			t.Errorf("Invalid uptime: %v", info["uptime_seconds"])
		}

		time.Sleep(500 * time.Millisecond)
	}

	// Stop the process
	isolator.StopIsolatedPlugin(pluginID, 5*time.Second)
}

func testGracefulShutdown(t *testing.T, isolator *ProcessIsolator) {
	ctx := context.Background()
	pluginID := "test-plugin-graceful"

	// Start process
	err := isolator.StartIsolatedPlugin(ctx, pluginID, "/bin/sleep", []string{"10"}, nil)
	if err != nil {
		t.Fatalf("Failed to start isolated plugin: %v", err)
	}

	// Stop with reasonable timeout
	start := time.Now()
	err = isolator.StopIsolatedPlugin(pluginID, 2*time.Second)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Failed to stop plugin: %v", err)
	}

	// Should stop quickly (not wait full 10 seconds)
	if elapsed > 3*time.Second {
		t.Errorf("Graceful shutdown took too long: %v", elapsed)
	}
}

func testForcedShutdown(t *testing.T, isolator *ProcessIsolator) {
	ctx := context.Background()
	pluginID := "test-plugin-forced"

	// Start process that ignores SIGTERM
	err := isolator.StartIsolatedPlugin(ctx, pluginID, "/bin/sh", []string{"-c", "trap '' TERM; sleep 10"}, nil)
	if err != nil {
		t.Fatalf("Failed to start isolated plugin: %v", err)
	}

	// Stop with short timeout (should force kill)
	start := time.Now()
	err = isolator.StopIsolatedPlugin(pluginID, 1*time.Second)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Failed to stop plugin: %v", err)
	}

	// Should stop after timeout (forced kill)
	if elapsed > 2*time.Second {
		t.Errorf("Forced shutdown took too long: %v", elapsed)
	}
}

func testNamespaceIsolation(t *testing.T, isolator *ProcessIsolator) {
	if runtime.GOOS != "linux" {
		t.Skip("Namespace isolation only available on Linux")
	}

	ctx := context.Background()
	pluginID := "test-plugin-namespace"

	// This test requires CAP_SYS_ADMIN capability
	err := isolator.StartIsolatedPlugin(ctx, pluginID, "/bin/sleep", []string{"2"}, nil)
	if err != nil {
		// May fail if not running with privileges
		t.Logf("Failed to start with namespaces (may need privileges): %v", err)
		return
	}

	// If successful, verify isolation
	info, _ := isolator.GetProcessInfo(pluginID)
	t.Logf("Process started with namespaces: %v", info)

	isolator.StopIsolatedPlugin(pluginID, 5*time.Second)
}

func testConcurrentProcesses(t *testing.T, isolator *ProcessIsolator) {
	ctx := context.Background()
	numPlugins := 5

	var wg sync.WaitGroup
	errors := make(chan error, numPlugins)

	// Start multiple plugins concurrently
	for i := 0; i < numPlugins; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			pluginID := fmt.Sprintf("test-plugin-concurrent-%d", id)

			err := isolator.StartIsolatedPlugin(ctx, pluginID, "/bin/sleep", []string{"2"}, nil)
			if err != nil {
				errors <- fmt.Errorf("plugin %s: %v", pluginID, err)
				return
			}

			// Verify running
			if !isolator.IsRunning(pluginID) {
				errors <- fmt.Errorf("plugin %s not running", pluginID)
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent process error: %v", err)
	}

	// Stop all
	err := isolator.StopAll(5 * time.Second)
	if err != nil {
		t.Errorf("Failed to stop all processes: %v", err)
	}
}

// TestResourceLimiter tests resource limiting functionality
func TestResourceLimiter(t *testing.T) {
	tests := []struct {
		name     string
		config   *ResourceLimiterConfig
		testFunc func(*testing.T, *ResourceLimiter)
		skipOnCI bool
	}{
		{
			name: "basic_limits",
			config: &ResourceLimiterConfig{
				CPUPercent:   25,
				MemoryMB:     128,
				MaxOpenFiles: 100,
				MaxProcesses: 10,
			},
			testFunc: testBasicLimits,
			skipOnCI: true, // Requires resource limit privileges
		},
		{
			name: "memory_limits",
			config: &ResourceLimiterConfig{
				MemoryMB: 64,
			},
			testFunc: testMemoryLimits,
			skipOnCI: true, // Requires resource limit privileges
		},
		{
			name: "file_descriptor_limits",
			config: &ResourceLimiterConfig{
				MaxOpenFiles: 50,
			},
			testFunc: testFileDescriptorLimits,
			skipOnCI: true, // Requires resource limit privileges
		},
		{
			name: "violation_detection",
			config: &ResourceLimiterConfig{
				CPUPercent:   10,
				MemoryMB:     32,
				MaxOpenFiles: 20,
			},
			testFunc: testViolationDetection,
			skipOnCI: true, // Requires resource limit privileges
		},
		{
			name: "dynamic_limit_updates",
			config: &ResourceLimiterConfig{
				CPUPercent: 50,
				MemoryMB:   256,
			},
			testFunc: testDynamicLimitUpdates,
			skipOnCI: true, // Requires resource limit privileges
		},
		{
			name: "resource_monitoring",
			config: &ResourceLimiterConfig{
				CPUPercent: 25,
				MemoryMB:   128,
			},
			testFunc: testResourceMonitoringEnhanced,
			skipOnCI: true, // Requires resource limit privileges
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipOnCI && os.Getenv("CI") == "true" {
				t.Skip("Skipping test that requires privileges in CI")
			}

			limiter, err := NewResourceLimiter(tt.config)
			if err != nil {
				t.Fatalf("Failed to create resource limiter: %v", err)
			}

			tt.testFunc(t, limiter)
		})
	}
}

func testBasicLimits(t *testing.T, limiter *ResourceLimiter) {
	// Get current process PID for testing
	pid := os.Getpid()

	// Apply limits
	err := limiter.ApplyLimits(pid)
	if err != nil {
		// Some limits may not be supported on all platforms
		t.Logf("Warning: Failed to apply limits: %v", err)
	}

	// Get limits
	limits := limiter.GetLimits()

	if limits["cpu_percent"] != int64(25) {
		t.Errorf("Expected CPU limit 25, got %v", limits["cpu_percent"])
	}

	if limits["memory_mb"] != int64(128) {
		t.Errorf("Expected memory limit 128MB, got %v", limits["memory_mb"])
	}

	// Cleanup
	limiter.Cleanup(pid)
}

func testMemoryLimits(t *testing.T, limiter *ResourceLimiter) {
	pid := os.Getpid()

	// Apply memory limit
	err := limiter.ApplyLimits(pid)
	if err != nil {
		t.Logf("Warning: Failed to apply memory limits: %v", err)
		return
	}

	// Get usage
	usage, err := limiter.GetUsage(pid)
	if err != nil {
		t.Logf("Warning: Failed to get usage: %v", err)
		return
	}

	t.Logf("Current memory usage: %d MB", usage.MemoryBytes/1024/1024)

	// Cleanup
	limiter.Cleanup(pid)
}

func testFileDescriptorLimits(t *testing.T, limiter *ResourceLimiter) {
	pid := os.Getpid()

	// Apply FD limit
	err := limiter.ApplyLimits(pid)
	if err != nil {
		t.Logf("Warning: Failed to apply FD limits: %v", err)
		return
	}

	// Try to open many files
	files := []*os.File{}
	defer func() {
		for _, f := range files {
			f.Close()
		}
	}()

	maxFiles := 45 // Less than limit of 50
	for i := 0; i < maxFiles; i++ {
		f, err := os.CreateTemp("", "test-fd-")
		if err != nil {
			t.Logf("Failed to create file %d: %v", i, err)
			break
		}
		files = append(files, f)
	}

	t.Logf("Successfully opened %d files", len(files))

	// Cleanup
	limiter.Cleanup(pid)
}

func testViolationDetection(t *testing.T, limiter *ResourceLimiter) {
	pid := os.Getpid()

	// Apply strict limits
	err := limiter.ApplyLimits(pid)
	if err != nil {
		t.Logf("Warning: Failed to apply limits: %v", err)
		return
	}

	// Check for violations
	violations, err := limiter.CheckLimits(pid)
	if err != nil {
		t.Logf("Warning: Failed to check limits: %v", err)
		return
	}

	// With normal operation, there might be violations of strict limits
	t.Logf("Detected %d violations: %v", len(violations), violations)

	// Cleanup
	limiter.Cleanup(pid)
}

func testDynamicLimitUpdates(t *testing.T, limiter *ResourceLimiter) {
	// Initial limits
	limits := limiter.GetLimits()
	initialCPU := limits["cpu_percent"]

	// Update limits
	newConfig := &ResourceLimiterConfig{
		CPUPercent: 75,
		MemoryMB:   512,
	}

	err := limiter.UpdateLimits(newConfig)
	if err != nil {
		t.Fatalf("Failed to update limits: %v", err)
	}

	// Verify update
	limits = limiter.GetLimits()
	if limits["cpu_percent"] != int64(75) {
		t.Errorf("Expected updated CPU limit 75, got %v", limits["cpu_percent"])
	}

	if limits["memory_mb"] != int64(512) {
		t.Errorf("Expected updated memory limit 512MB, got %v", limits["memory_mb"])
	}

	t.Logf("Successfully updated limits from %v%% CPU to 75%% CPU", initialCPU)
}

func testResourceMonitoringEnhanced(t *testing.T, limiter *ResourceLimiter) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	pid := os.Getpid()
	violations := []string{}
	var mu sync.Mutex

	// Start monitoring
	go limiter.MonitorResourceUsage(ctx, pid, func(v []string) {
		mu.Lock()
		violations = append(violations, v...)
		mu.Unlock()
	})

	// Do some work to generate resource usage
	data := make([]byte, 10*1024*1024) // 10MB allocation
	for i := 0; i < len(data); i++ {
		data[i] = byte(i % 256)
	}

	// Wait for monitoring
	<-ctx.Done()

	mu.Lock()
	t.Logf("Detected %d violations during monitoring", len(violations))
	mu.Unlock()
}

// TestSecureWrapper tests the secure plugin wrapper
func TestSecureWrapper(t *testing.T) {
	// Skip when race detector is enabled - ThreadSanitizer runs out of memory in CI
	// with these heavy integration tests (errno: 12 - ENOMEM)
	if raceEnabled {
		t.Skip("Skipping TestSecureWrapper with race detector due to ThreadSanitizer OOM in CI")
	}

	tests := []struct {
		name     string
		config   *SecureWrapperConfig
		testFunc func(*testing.T, *SecurePluginWrapper)
		skipOnCI bool
	}{
		{
			name:     "basic_execution",
			config:   DefaultSecureWrapperConfig(),
			testFunc: testBasicExecution,
			skipOnCI: true, // Requires process privileges not available in CI
		},
		{
			name: "timeout_enforcement",
			config: &SecureWrapperConfig{
				Policy:          DefaultSecurityPolicy(),
				IsolationConfig: DefaultIsolationConfig(),
				ResourceConfig:  DefaultResourceLimiterConfig(),
				Timeout:         1 * time.Second,
			},
			testFunc: testTimeoutEnforcementEnhanced,
		},
		{
			name: "violation_handling",
			config: &SecureWrapperConfig{
				Policy:           DefaultSecurityPolicy(),
				IsolationConfig:  DefaultIsolationConfig(),
				ResourceConfig:   DefaultResourceLimiterConfig(),
				KillOnViolation:  true,
				MaxViolations:    3,
				ViolationWindow:  1 * time.Minute,
				EnableMonitoring: true,
				MonitorInterval:  100 * time.Millisecond,
			},
			testFunc: testViolationHandling,
		},
		{
			name: "network_filtering",
			config: &SecureWrapperConfig{
				Policy: &SecurityPolicy{
					NetworkEnabled:   true,
					AllowedDomains:   []string{"example.com", "*.google.com"},
					AllowedProtocols: []string{"https"},
					MaxMemoryMB:      256,
					MaxCPUPercent:    50,
					MaxGoroutines:    100,
					Timeout:          30 * time.Second,
				},
				IsolationConfig: DefaultIsolationConfig(),
				ResourceConfig:  DefaultResourceLimiterConfig(),
				NetworkConfig: &NetworkConfig{
					Enabled:          true,
					Mode:             NetworkModeRestricted,
					AllowedDomains:   []string{"example.com", "*.google.com"},
					AllowedProtocols: []string{"https"},
					DenyDomains:      []string{"malware.com"},
					RateLimitPerSec:  5,
				},
			},
			testFunc: testNetworkFiltering,
			skipOnCI: true, // Network filtering requires privileges not available in CI
		},
		{
			name: "file_access_control",
			config: &SecureWrapperConfig{
				Policy: &SecurityPolicy{
					AllowedPaths: []PathPermission{
						{Path: "/tmp/test-plugin", ReadOnly: false},
						{Path: "/usr/lib", ReadOnly: true},
					},
					DeniedPaths: []string{"/etc", "/home"},
				},
				IsolationConfig: DefaultIsolationConfig(),
				ResourceConfig:  DefaultResourceLimiterConfig(),
			},
			testFunc: testFileAccessControl,
		},
		{
			name: "metrics_collection",
			config: &SecureWrapperConfig{
				Policy:           DefaultSecurityPolicy(),
				IsolationConfig:  DefaultIsolationConfig(),
				ResourceConfig:   DefaultResourceLimiterConfig(),
				EnableMonitoring: true,
				MonitorInterval:  100 * time.Millisecond,
			},
			testFunc: testMetricsCollection,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipOnCI && (os.Getenv("CI") == "true" || runtime.GOOS == "darwin") {
				t.Skip("Skipping test that requires privileges (not available in CI or on macOS)")
			}

			// Create test plugin directory
			testDir := filepath.Join("/tmp", "test-gometa-wrapper", tt.name)
			os.MkdirAll(testDir, 0755)
			defer os.RemoveAll(testDir)

			wrapper, err := NewSecurePluginWrapper("test-plugin", "/bin/echo", tt.config)
			if err != nil {
				t.Fatalf("Failed to create wrapper: %v", err)
			}

			tt.testFunc(t, wrapper)
		})
	}
}

func testBasicExecution(t *testing.T, wrapper *SecurePluginWrapper) {
	ctx := context.Background()

	// Execute simple command
	err := wrapper.Execute(ctx, []string{"hello", "world"})
	if err != nil {
		t.Fatalf("Failed to execute: %v", err)
	}

	// Check metrics
	metrics := wrapper.GetMetrics()
	if metrics.ExecutionTime <= 0 {
		t.Error("Execution time should be positive")
	}

	// Check violations (should be none)
	violations := wrapper.GetViolations()
	if len(violations) > 0 {
		t.Errorf("Unexpected violations: %v", violations)
	}
}

func testTimeoutEnforcementEnhanced(t *testing.T, wrapper *SecurePluginWrapper) {
	ctx := context.Background()

	// Change to sleep command for timeout test
	wrapper.pluginPath = "/bin/sleep"

	// Execute command that will timeout
	start := time.Now()
	err := wrapper.Execute(ctx, []string{"5"})
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Expected timeout error")
	}

	if elapsed > 2*time.Second {
		t.Errorf("Timeout took too long: %v", elapsed)
	}

	t.Logf("Command timed out after %v as expected", elapsed)
}

func testViolationHandling(t *testing.T, wrapper *SecurePluginWrapper) {
	// Record some violations
	for i := 0; i < 5; i++ {
		wrapper.recordViolation("test", fmt.Sprintf("Test violation %d", i), nil)
	}

	// Check violations
	violations := wrapper.GetViolations()
	if len(violations) != 5 {
		t.Errorf("Expected 5 violations, got %d", len(violations))
	}

	// Check metrics
	metrics := wrapper.GetMetrics()
	if metrics.TotalViolations != 5 {
		t.Errorf("Expected 5 total violations in metrics, got %d", metrics.TotalViolations)
	}

	if metrics.ViolationsByType["test"] != 5 {
		t.Errorf("Expected 5 test violations in metrics, got %d", metrics.ViolationsByType["test"])
	}
}

func testNetworkFiltering(t *testing.T, wrapper *SecurePluginWrapper) {
	tests := []struct {
		domain   string
		protocol string
		allowed  bool
	}{
		{"example.com", "https", true},
		{"api.google.com", "https", true},
		{"malware.com", "https", false},
		{"unknown.com", "https", false},
		{"example.com", "http", false},
	}

	for _, tt := range tests {
		err := wrapper.ValidateNetworkAccess(tt.domain, tt.protocol)
		if tt.allowed && err != nil {
			t.Errorf("Expected %s://%s to be allowed, got error: %v", tt.protocol, tt.domain, err)
		}
		if !tt.allowed && err == nil {
			t.Errorf("Expected %s://%s to be denied", tt.protocol, tt.domain)
		}
	}
}

func testFileAccessControl(t *testing.T, wrapper *SecurePluginWrapper) {
	tests := []struct {
		path    string
		write   bool
		allowed bool
	}{
		{"/tmp/test-plugin/file.txt", false, true},
		{"/tmp/test-plugin/file.txt", true, true},
		{"/usr/lib/test.so", false, true},
		{"/usr/lib/test.so", true, false}, // Read-only
		{"/etc/passwd", false, false},      // Denied path
		{"/home/user/file", false, false},  // Denied path
	}

	for _, tt := range tests {
		err := wrapper.ValidateFileAccess(tt.path, tt.write)
		if tt.allowed && err != nil {
			t.Errorf("Expected access to %s (write=%v) to be allowed, got error: %v", tt.path, tt.write, err)
		}
		if !tt.allowed && err == nil {
			t.Errorf("Expected access to %s (write=%v) to be denied", tt.path, tt.write)
		}
	}
}

func testMetricsCollection(t *testing.T, wrapper *SecurePluginWrapper) {
	// Initial metrics
	metrics := wrapper.GetMetrics()
	if metrics.Timestamp.IsZero() {
		t.Error("Metrics timestamp should be set")
	}

	// Record some events
	wrapper.recordViolation("test", "Test violation", nil)

	// Get updated metrics
	metrics = wrapper.GetMetrics()
	if metrics.TotalViolations != 1 {
		t.Errorf("Expected 1 violation in metrics, got %d", metrics.TotalViolations)
	}

	// Verify metrics structure
	if metrics.ViolationsByType == nil {
		t.Error("ViolationsByType should be initialized")
	}
}