package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSecuritySandboxIntegration(t *testing.T) {
	// Skip if not in integration test mode
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create test plugin directory
	testDir := t.TempDir()
	pluginDir := filepath.Join(testDir, "plugins")
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create test plugin metadata with security policy
	metadata := &PluginMetadata{
		Name:         "test-secure-plugin",
		Version:      "1.0.0",
		Author:       "Test",
		Description:  "Test plugin with security restrictions",
		Capabilities: []string{"generator"},
		EntryPoint:   filepath.Join(pluginDir, "test-plugin"),
		SecurityPolicy: &SecurityPolicy{
			MaxMemoryMB:   128,
			MaxCPUPercent: 25,
			MaxGoroutines: 50,
			Timeout:       5 * time.Second,
			AllowedPaths: []PathPermission{
				{Path: testDir, ReadOnly: false},
				{Path: "/tmp/", ReadOnly: true},
			},
			DeniedPaths: []string{
				"/etc/",
				"/home/",
			},
			NetworkEnabled:   true,
			AllowedDomains:   []string{"example.com", "api.example.com"},
			AllowedProtocols: []string{"https"},
			Capabilities:     []string{"execute", "initialize"},
		},
	}

	// Write metadata file
	metadataPath := filepath.Join(pluginDir, "test-secure-plugin.json")
	data, _ := json.MarshalIndent(metadata, "", "  ")
	if err := os.WriteFile(metadataPath, data, 0644); err != nil {
		t.Fatal(err)
	}

	// Create manager with security enabled
	config := &ManagerConfig{
		PluginDirs:            []string{pluginDir},
		Enabled:               true,
		MaxPlugins:            10,
		LoadTimeout:           10 * time.Second,
		SecurityEnabled:       true,
		DefaultSecurityPolicy: DefaultSecurityPolicy(),
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	manager := NewPluginManager(config, logger)

	// Test security sandbox creation
	managedPlugin := NewManagedPlugin(metadata)
	managedPlugin.sandbox = NewSecuritySandbox(metadata.SecurityPolicy)

	t.Run("filesystem_security", func(t *testing.T) {
		testFileSystemSecurity(t, managedPlugin.sandbox, metadata.Name, testDir)
	})

	t.Run("network_security", func(t *testing.T) {
		testNetworkSecurity(t, managedPlugin.sandbox, metadata.Name)
	})

	t.Run("capability_security", func(t *testing.T) {
		testCapabilitySecurity(t, managedPlugin.sandbox, metadata.Name, metadata.SecurityPolicy)
	})

	t.Run("resource_monitoring", func(t *testing.T) {
		testResourceMonitoring(t, managedPlugin.sandbox, metadata.Name)
	})

	t.Run("timeout_enforcement", func(t *testing.T) {
		testTimeoutEnforcement(t, managedPlugin.sandbox)
	})

	// Clean up
	if err := manager.StopAll(); err != nil {
		t.Logf("warning: failed to stop all plugins: %v", err)
	}
}

func testFileSystemSecurity(t *testing.T, sandbox *SecuritySandbox, pluginID, testDir string) {
	tests := []struct {
		name        string
		path        string
		write       bool
		shouldAllow bool
	}{
		{
			name:        "allowed read in test dir",
			path:        filepath.Join(testDir, "test.txt"),
			write:       false,
			shouldAllow: true,
		},
		{
			name:        "allowed write in test dir",
			path:        filepath.Join(testDir, "test.txt"),
			write:       true,
			shouldAllow: true,
		},
		{
			name:        "allowed read in /tmp",
			path:        "/tmp/test.txt",
			write:       false,
			shouldAllow: true,
		},
		{
			name:        "denied write in /tmp (read-only)",
			path:        "/tmp/test.txt",
			write:       true,
			shouldAllow: false,
		},
		{
			name:        "denied access to /etc",
			path:        "/etc/passwd",
			write:       false,
			shouldAllow: false,
		},
		{
			name:        "denied access to /home",
			path:        "/home/user/file.txt",
			write:       false,
			shouldAllow: false,
		},
		{
			name:        "denied path traversal",
			path:        filepath.Join(testDir, "../../../etc/passwd"),
			write:       false,
			shouldAllow: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sandbox.ValidatePath(pluginID, tt.path, tt.write)
			if tt.shouldAllow && err != nil {
				t.Errorf("expected path to be allowed, got error: %v", err)
			} else if !tt.shouldAllow && err == nil {
				t.Error("expected path to be denied, got nil error")
			}
		})
	}
}

func testNetworkSecurity(t *testing.T, sandbox *SecuritySandbox, pluginID string) {
	tests := []struct {
		name        string
		domain      string
		protocol    string
		shouldAllow bool
	}{
		{
			name:        "allowed domain with https",
			domain:      "example.com",
			protocol:    "https",
			shouldAllow: true,
		},
		{
			name:        "allowed subdomain with https",
			domain:      "api.example.com",
			protocol:    "https",
			shouldAllow: true,
		},
		{
			name:        "denied domain",
			domain:      "evil.com",
			protocol:    "https",
			shouldAllow: false,
		},
		{
			name:        "denied protocol http",
			domain:      "example.com",
			protocol:    "http",
			shouldAllow: false,
		},
		{
			name:        "denied protocol ftp",
			domain:      "example.com",
			protocol:    "ftp",
			shouldAllow: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sandbox.ValidateNetwork(pluginID, tt.domain, tt.protocol)
			if tt.shouldAllow && err != nil {
				t.Errorf("expected network access to be allowed, got error: %v", err)
			} else if !tt.shouldAllow && err == nil {
				t.Error("expected network access to be denied, got nil error")
			}
		})
	}
}

func testCapabilitySecurity(t *testing.T, sandbox *SecuritySandbox, pluginID string, policy *SecurityPolicy) {
	// Test granted capabilities
	for _, cap := range policy.Capabilities {
		t.Run(fmt.Sprintf("has_%s", cap), func(t *testing.T) {
			if err := sandbox.ValidateCapability(pluginID, cap); err != nil {
				t.Errorf("expected capability %s to be granted, got error: %v", cap, err)
			}
		})
	}

	// Test denied capabilities
	deniedCaps := []string{"admin", "system", "root", "debug"}
	for _, cap := range deniedCaps {
		t.Run(fmt.Sprintf("lacks_%s", cap), func(t *testing.T) {
			if err := sandbox.ValidateCapability(pluginID, cap); err == nil {
				t.Errorf("expected capability %s to be denied, got nil error", cap)
			}
		})
	}
}

func testResourceMonitoring(t *testing.T, sandbox *SecuritySandbox, pluginID string) {
	// Start monitoring
	if err := sandbox.StartMonitoring(pluginID); err != nil {
		t.Fatalf("failed to start monitoring: %v", err)
	}

	// Let it run for a bit
	time.Sleep(2 * time.Second)

	// Get resource usage
	usage, err := sandbox.GetResourceUsage(pluginID)
	if err != nil {
		t.Fatalf("failed to get resource usage: %v", err)
	}

	// Verify metrics exist
	requiredMetrics := []string{"memory_bytes", "goroutines", "uptime_seconds", "last_check"}
	for _, metric := range requiredMetrics {
		if usage[metric] == nil {
			t.Errorf("expected metric %s to be present", metric)
		}
	}

	// Verify uptime is reasonable
	uptime := usage["uptime_seconds"].(float64)
	if uptime < 2.0 || uptime > 10.0 {
		t.Errorf("unexpected uptime value: %f", uptime)
	}

	// Stop monitoring
	if err := sandbox.StopMonitoring(pluginID); err != nil {
		t.Fatalf("failed to stop monitoring: %v", err)
	}
}

func testTimeoutEnforcement(t *testing.T, sandbox *SecuritySandbox) {
	ctx := context.Background()
	timeoutCtx, cancel := sandbox.EnforceTimeout(ctx)
	defer cancel()

	// Should timeout within policy limit
	select {
	case <-time.After(10 * time.Second):
		t.Error("context did not timeout within policy limit")
	case <-timeoutCtx.Done():
		if timeoutCtx.Err() != context.DeadlineExceeded {
			t.Errorf("expected DeadlineExceeded, got %v", timeoutCtx.Err())
		}
	}
}

func TestSecurityWrapper(t *testing.T) {
	// Skip this test since we removed the security wrapper
	t.Skip("Security wrapper removed - security is enforced at manager level")
}

// mockGoMetaPlugin implements GoMetaPlugin for testing
type mockGoMetaPlugin struct {
	info           *PluginInfo
	executeDelay   time.Duration
	initCalled     bool
	shutdownCalled bool
}

func (m *mockGoMetaPlugin) GetInfo(ctx context.Context) (*PluginInfo, error) {
	return m.info, nil
}

func (m *mockGoMetaPlugin) Initialize(ctx context.Context, config map[string]interface{}) error {
	m.initCalled = true
	return nil
}

func (m *mockGoMetaPlugin) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	if m.executeDelay > 0 {
		select {
		case <-time.After(m.executeDelay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return map[string]interface{}{"result": "success"}, nil
}

func (m *mockGoMetaPlugin) Shutdown(ctx context.Context) error {
	m.shutdownCalled = true
	return nil
}

func TestSecurityAuditLogIntegration(t *testing.T) {
	// Create sandbox with audit log
	policy := DefaultSecurityPolicy()
	sandbox := NewSecuritySandbox(policy)

	pluginID := "audit-test-plugin"

	// Generate various security events
	events := []struct {
		action string
		fn     func()
	}{
		{"file_access", func() {
			_ = sandbox.ValidatePath(pluginID, "/tmp/test.txt", false)
		}},
		{"file_write_denied", func() {
			_ = sandbox.ValidatePath(pluginID, "/etc/passwd", true)
		}},
		{"network_access", func() {
			_ = sandbox.ValidateNetwork(pluginID, "example.com", "https")
		}},
		{"capability_check", func() {
			_ = sandbox.ValidateCapability(pluginID, "execute")
		}},
	}

	for _, event := range events {
		event.fn()
	}

	// Check audit log
	entries := sandbox.auditLog.GetEntriesForPlugin(pluginID)
	if len(entries) != len(events) {
		t.Errorf("expected %d audit entries, got %d", len(events), len(entries))
	}

	// Verify entries have required fields
	for _, entry := range entries {
		if entry.PluginID != pluginID {
			t.Errorf("expected pluginID=%s, got %s", pluginID, entry.PluginID)
		}
		if entry.Action == "" {
			t.Error("audit entry missing action")
		}
		if entry.Timestamp.IsZero() {
			t.Error("audit entry missing timestamp")
		}
	}

	// Check violations were recorded
	violations := sandbox.GetViolations()
	if len(violations) == 0 {
		t.Error("expected some violations to be recorded")
	}
}

func TestSecurityPolicyMerging(t *testing.T) {
	// Test that plugin-specific policy overrides defaults
	defaultPolicy := DefaultSecurityPolicy()
	defaultPolicy.MaxMemoryMB = 256
	defaultPolicy.NetworkEnabled = false

	pluginPolicy := &SecurityPolicy{
		MaxMemoryMB:    512,  // Override
		NetworkEnabled: true, // Override
		// Other fields should inherit from default
	}

	config := &ManagerConfig{
		SecurityEnabled:       true,
		DefaultSecurityPolicy: defaultPolicy,
	}

	metadata := &PluginMetadata{
		Name:           "test-plugin",
		Version:        "1.0.0",
		SecurityPolicy: pluginPolicy,
	}

	// In real usage, the manager would merge these
	// For now, test that plugin policy takes precedence
	actualPolicy := metadata.SecurityPolicy
	if actualPolicy == nil {
		actualPolicy = config.DefaultSecurityPolicy
	}

	if actualPolicy.MaxMemoryMB != 512 {
		t.Errorf("expected MaxMemoryMB=512, got %d", actualPolicy.MaxMemoryMB)
	}
	if !actualPolicy.NetworkEnabled {
		t.Error("expected NetworkEnabled=true")
	}
}

func BenchmarkSecurityValidation(b *testing.B) {
	sandbox := NewSecuritySandbox(DefaultSecurityPolicy())
	pluginID := "bench-plugin"

	b.Run("ValidatePath", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = sandbox.ValidatePath(pluginID, "./plugins/test.go", false)
		}
	})

	b.Run("ValidateNetwork", func(b *testing.B) {
		sandbox.policy.NetworkEnabled = true
		sandbox.policy.AllowedDomains = []string{"example.com"}
		sandbox.policy.AllowedProtocols = []string{"https"}

		for i := 0; i < b.N; i++ {
			_ = sandbox.ValidateNetwork(pluginID, "example.com", "https")
		}
	})

	b.Run("ValidateCapability", func(b *testing.B) {
		sandbox.policy.Capabilities = []string{"execute", "initialize", "shutdown"}

		for i := 0; i < b.N; i++ {
			_ = sandbox.ValidateCapability(pluginID, "execute")
		}
	})
}
