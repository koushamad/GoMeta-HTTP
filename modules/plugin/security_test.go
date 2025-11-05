package plugin

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDefaultSecurityPolicy(t *testing.T) {
	policy := DefaultSecurityPolicy()

	// Verify default resource limits
	if policy.MaxMemoryMB != 256 {
		t.Errorf("expected MaxMemoryMB=256, got %d", policy.MaxMemoryMB)
	}
	if policy.MaxCPUPercent != 50 {
		t.Errorf("expected MaxCPUPercent=50, got %d", policy.MaxCPUPercent)
	}
	if policy.MaxGoroutines != 100 {
		t.Errorf("expected MaxGoroutines=100, got %d", policy.MaxGoroutines)
	}
	if policy.Timeout != 30*time.Second {
		t.Errorf("expected Timeout=30s, got %v", policy.Timeout)
	}

	// Verify network is disabled by default
	if policy.NetworkEnabled {
		t.Error("expected NetworkEnabled=false by default")
	}

	// Verify no capabilities by default
	if len(policy.Capabilities) != 0 {
		t.Errorf("expected no capabilities by default, got %v", policy.Capabilities)
	}
}

func TestSecuritySandbox_ValidatePath(t *testing.T) {
	tests := []struct {
		name        string
		policy      *SecurityPolicy
		path        string
		write       bool
		shouldAllow bool
		errContains string
	}{
		{
			name: "allowed read path",
			policy: &SecurityPolicy{
				AllowedPaths: []PathPermission{
					{Path: "./testdata/", ReadOnly: false},
				},
			},
			path:        "./testdata/file.txt",
			write:       false,
			shouldAllow: true,
		},
		{
			name: "allowed write path",
			policy: &SecurityPolicy{
				AllowedPaths: []PathPermission{
					{Path: "./testdata/", ReadOnly: false},
				},
			},
			path:        "./testdata/file.txt",
			write:       true,
			shouldAllow: true,
		},
		{
			name: "denied write to read-only path",
			policy: &SecurityPolicy{
				AllowedPaths: []PathPermission{
					{Path: "./testdata/", ReadOnly: true},
				},
			},
			path:        "./testdata/file.txt",
			write:       true,
			shouldAllow: false,
			errContains: "read-only",
		},
		{
			name: "denied path in blacklist",
			policy: &SecurityPolicy{
				AllowedPaths: []PathPermission{
					{Path: "/", ReadOnly: false},
				},
				DeniedPaths: []string{"/etc/"},
			},
			path:        "/etc/passwd",
			write:       false,
			shouldAllow: false,
			errContains: "restricted",
		},
		{
			name: "path not in whitelist",
			policy: &SecurityPolicy{
				AllowedPaths: []PathPermission{
					{Path: "./allowed/", ReadOnly: false},
				},
			},
			path:        "./notallowed/file.txt",
			write:       false,
			shouldAllow: false,
			errContains: "not in the allowed list",
		},
		{
			name: "path traversal attempt blocked",
			policy: &SecurityPolicy{
				AllowedPaths: []PathPermission{
					{Path: "./testdata/", ReadOnly: false},
				},
			},
			path:        "./testdata/../../../etc/passwd",
			write:       false,
			shouldAllow: false,
			errContains: "not in the allowed list",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sandbox := NewSecuritySandbox(tt.policy)
			err := sandbox.ValidatePath("test-plugin", tt.path, tt.write)

			if tt.shouldAllow {
				if err != nil {
					t.Errorf("expected path to be allowed, got error: %v", err)
				}
			} else {
				if err == nil {
					t.Error("expected path to be denied, got nil error")
				} else if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("expected error to contain %q, got: %v", tt.errContains, err)
				}
			}

			// Verify audit log entry was created
			entries := sandbox.auditLog.GetEntriesForPlugin("test-plugin")
			if len(entries) == 0 {
				t.Error("expected audit log entry to be created")
			} else {
				lastEntry := entries[len(entries)-1]
				if lastEntry.Allowed != tt.shouldAllow {
					t.Errorf("audit log allowed=%v, expected %v", lastEntry.Allowed, tt.shouldAllow)
				}
			}
		})
	}
}

func TestSecuritySandbox_ValidateNetwork(t *testing.T) {
	tests := []struct {
		name        string
		policy      *SecurityPolicy
		domain      string
		protocol    string
		shouldAllow bool
		errContains string
	}{
		{
			name: "network disabled",
			policy: &SecurityPolicy{
				NetworkEnabled: false,
			},
			domain:      "example.com",
			protocol:    "https",
			shouldAllow: false,
			errContains: "network access is disabled",
		},
		{
			name: "allowed domain and protocol",
			policy: &SecurityPolicy{
				NetworkEnabled:   true,
				AllowedDomains:   []string{"example.com", "api.example.com"},
				AllowedProtocols: []string{"https"},
			},
			domain:      "api.example.com",
			protocol:    "https",
			shouldAllow: true,
		},
		{
			name: "denied protocol",
			policy: &SecurityPolicy{
				NetworkEnabled:   true,
				AllowedProtocols: []string{"https"},
			},
			domain:      "example.com",
			protocol:    "http",
			shouldAllow: false,
			errContains: "protocol http is not allowed",
		},
		{
			name: "denied domain",
			policy: &SecurityPolicy{
				NetworkEnabled:   true,
				AllowedDomains:   []string{"safe.com"},
				AllowedProtocols: []string{"https"},
			},
			domain:      "unsafe.com",
			protocol:    "https",
			shouldAllow: false,
			errContains: "not in the allowed list",
		},
		{
			name: "wildcard domain matching",
			policy: &SecurityPolicy{
				NetworkEnabled:   true,
				AllowedDomains:   []string{"*.example.com"},
				AllowedProtocols: []string{"https"},
			},
			domain:      "api.example.com",
			protocol:    "https",
			shouldAllow: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sandbox := NewSecuritySandbox(tt.policy)
			err := sandbox.ValidateNetwork("test-plugin", tt.domain, tt.protocol)

			if tt.shouldAllow {
				if err != nil {
					t.Errorf("expected network access to be allowed, got error: %v", err)
				}
			} else {
				if err == nil {
					t.Error("expected network access to be denied, got nil error")
				} else if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("expected error to contain %q, got: %v", tt.errContains, err)
				}
			}

			// Check for violations if access was denied
			if !tt.shouldAllow {
				violations := sandbox.GetViolations()
				if len(violations) == 0 {
					t.Error("expected violation to be recorded")
				}
			}
		})
	}
}

func TestSecuritySandbox_ValidateCapability(t *testing.T) {
	policy := &SecurityPolicy{
		Capabilities: []string{"read_config", "write_logs", "execute_commands"},
	}
	sandbox := NewSecuritySandbox(policy)

	tests := []struct {
		name       string
		capability string
		shouldHave bool
	}{
		{"has read_config", "read_config", true},
		{"has write_logs", "write_logs", true},
		{"has execute_commands", "execute_commands", true},
		{"lacks admin", "admin", false},
		{"lacks network", "network", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sandbox.ValidateCapability("test-plugin", tt.capability)

			if tt.shouldHave {
				if err != nil {
					t.Errorf("expected capability %s to be granted, got error: %v", tt.capability, err)
				}
			} else {
				if err == nil {
					t.Errorf("expected capability %s to be denied, got nil error", tt.capability)
				}
			}
		})
	}
}

func TestSecuritySandbox_ResourceMonitoring(t *testing.T) {
	sandbox := NewSecuritySandbox(DefaultSecurityPolicy())
	pluginID := "test-plugin"

	// Start monitoring
	err := sandbox.StartMonitoring(pluginID)
	if err != nil {
		t.Fatalf("failed to start monitoring: %v", err)
	}

	// Try to start monitoring again (should fail)
	err = sandbox.StartMonitoring(pluginID)
	if err == nil {
		t.Error("expected error when starting monitoring twice")
	}

	// Let monitoring run for a bit
	time.Sleep(2 * time.Second)

	// Get resource usage
	usage, err := sandbox.GetResourceUsage(pluginID)
	if err != nil {
		t.Fatalf("failed to get resource usage: %v", err)
	}

	// Verify usage data
	if usage["memory_bytes"] == nil {
		t.Error("expected memory_bytes in usage data")
	}
	if usage["goroutines"] == nil {
		t.Error("expected goroutines in usage data")
	}
	if usage["uptime_seconds"] == nil {
		t.Error("expected uptime_seconds in usage data")
	}

	uptimeSeconds := usage["uptime_seconds"].(float64)
	if uptimeSeconds < 2 {
		t.Errorf("expected uptime >= 2 seconds, got %f", uptimeSeconds)
	}

	// Stop monitoring
	err = sandbox.StopMonitoring(pluginID)
	if err != nil {
		t.Fatalf("failed to stop monitoring: %v", err)
	}

	// Try to get usage after stopping (should fail)
	_, err = sandbox.GetResourceUsage(pluginID)
	if err == nil {
		t.Error("expected error when getting usage after stop")
	}
}

func TestSecuritySandbox_EnforceTimeout(t *testing.T) {
	policy := &SecurityPolicy{
		Timeout: 100 * time.Millisecond,
	}
	sandbox := NewSecuritySandbox(policy)

	ctx := context.Background()
	timeoutCtx, cancel := sandbox.EnforceTimeout(ctx)
	defer cancel()

	// Context should timeout
	select {
	case <-time.After(200 * time.Millisecond):
		t.Error("context did not timeout as expected")
	case <-timeoutCtx.Done():
		// Expected
		if timeoutCtx.Err() != context.DeadlineExceeded {
			t.Errorf("expected DeadlineExceeded error, got %v", timeoutCtx.Err())
		}
	}
}

func TestSecuritySandbox_ViolationRecording(t *testing.T) {
	sandbox := NewSecuritySandbox(DefaultSecurityPolicy())
	pluginID := "test-plugin"

	// Generate some violations
	sandbox.recordViolation(pluginID, "filesystem", "unauthorized access", nil)
	sandbox.recordViolation(pluginID, "network", "blocked connection", map[string]interface{}{
		"domain": "evil.com",
	})
	sandbox.recordViolation(pluginID, "resource", "memory limit exceeded", map[string]interface{}{
		"limit_mb": 256,
		"usage_mb": 512,
	})

	violations := sandbox.GetViolations()
	if len(violations) != 3 {
		t.Fatalf("expected 3 violations, got %d", len(violations))
	}

	// Verify violation details
	fsViolation := violations[0]
	if fsViolation.Type != "filesystem" {
		t.Errorf("expected violation type=filesystem, got %s", fsViolation.Type)
	}
	if fsViolation.PluginID != pluginID {
		t.Errorf("expected pluginID=%s, got %s", pluginID, fsViolation.PluginID)
	}

	netViolation := violations[1]
	if netViolation.Details["domain"] != "evil.com" {
		t.Errorf("expected domain=evil.com in details, got %v", netViolation.Details)
	}
}

func TestSecurityAuditLog(t *testing.T) {
	log := NewSecurityAuditLog(5) // Small size for testing rotation

	// Add entries
	for i := 0; i < 10; i++ {
		log.Record("plugin1", "test_action", "resource", i%2 == 0, "test reason")
	}

	// Should only have last 5 entries
	entries := log.GetEntries()
	if len(entries) != 5 {
		t.Fatalf("expected 5 entries after rotation, got %d", len(entries))
	}

	// Test filtering by plugin
	log.Record("plugin2", "action", "resource", true, "")
	plugin1Entries := log.GetEntriesForPlugin("plugin1")
	plugin2Entries := log.GetEntriesForPlugin("plugin2")

	if len(plugin2Entries) != 1 {
		t.Errorf("expected 1 entry for plugin2, got %d", len(plugin2Entries))
	}

	if len(plugin1Entries) >= len(log.GetEntries()) {
		t.Error("plugin1 entries should be less than total entries")
	}
}

func TestSecuritySandbox_ConcurrentAccess(t *testing.T) {
	sandbox := NewSecuritySandbox(DefaultSecurityPolicy())

	var wg sync.WaitGroup
	numGoroutines := 10
	numOperations := 100

	// Concurrent path validations
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			pluginID := fmt.Sprintf("plugin-%d", id)

			for j := 0; j < numOperations; j++ {
				path := fmt.Sprintf("./testdata/file-%d-%d.txt", id, j)
				_ = sandbox.ValidatePath(pluginID, path, false)
			}
		}(i)
	}

	// Concurrent network validations
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			pluginID := fmt.Sprintf("plugin-%d", id)

			for j := 0; j < numOperations; j++ {
				domain := fmt.Sprintf("example-%d-%d.com", id, j)
				_ = sandbox.ValidateNetwork(pluginID, domain, "https")
			}
		}(i)
	}

	// Concurrent capability checks
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			pluginID := fmt.Sprintf("plugin-%d", id)

			for j := 0; j < numOperations; j++ {
				capability := fmt.Sprintf("cap-%d", j%5)
				_ = sandbox.ValidateCapability(pluginID, capability)
			}
		}(i)
	}

	// Wait for all goroutines
	wg.Wait()

	// Verify no panic and data integrity
	violations := sandbox.GetViolations()
	if len(violations) == 0 {
		t.Error("expected some violations to be recorded")
	}

	entries := sandbox.auditLog.GetEntries()
	if len(entries) == 0 {
		t.Error("expected audit log entries")
	}
}

func TestPathPermission_Scenarios(t *testing.T) {
	tests := []struct {
		name     string
		perm     PathPermission
		testPath string
		write    bool
		expected bool
	}{
		{
			name:     "read from read-write path",
			perm:     PathPermission{Path: "./data/", ReadOnly: false},
			testPath: "./data/file.txt",
			write:    false,
			expected: true,
		},
		{
			name:     "write to read-write path",
			perm:     PathPermission{Path: "./data/", ReadOnly: false},
			testPath: "./data/file.txt",
			write:    true,
			expected: true,
		},
		{
			name:     "read from read-only path",
			perm:     PathPermission{Path: "./config/", ReadOnly: true},
			testPath: "./config/settings.yml",
			write:    false,
			expected: true,
		},
		{
			name:     "write to read-only path",
			perm:     PathPermission{Path: "./config/", ReadOnly: true},
			testPath: "./config/settings.yml",
			write:    true,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := &SecurityPolicy{
				AllowedPaths: []PathPermission{tt.perm},
			}
			sandbox := NewSecuritySandbox(policy)

			err := sandbox.ValidatePath("test", tt.testPath, tt.write)
			allowed := err == nil

			if allowed != tt.expected {
				t.Errorf("expected allowed=%v, got %v (err: %v)", tt.expected, allowed, err)
			}
		})
	}
}

func BenchmarkValidatePath(b *testing.B) {
	sandbox := NewSecuritySandbox(DefaultSecurityPolicy())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sandbox.ValidatePath("bench-plugin", "./plugins/test.go", false)
	}
}

func BenchmarkValidateNetwork(b *testing.B) {
	policy := &SecurityPolicy{
		NetworkEnabled:   true,
		AllowedDomains:   []string{"example.com", "api.example.com", "test.com"},
		AllowedProtocols: []string{"https", "wss"},
	}
	sandbox := NewSecuritySandbox(policy)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sandbox.ValidateNetwork("bench-plugin", "api.example.com", "https")
	}
}

func BenchmarkConcurrentValidation(b *testing.B) {
	sandbox := NewSecuritySandbox(DefaultSecurityPolicy())

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = sandbox.ValidatePath("bench", "./test.txt", false)
			_ = sandbox.ValidateCapability("bench", "test_cap")
		}
	})
}
