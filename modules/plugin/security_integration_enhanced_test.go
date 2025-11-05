package plugin

import (
	"os"
	"testing"
	"time"
)

// TestSecuritySandboxEnhancedIntegration tests enhanced security features
func TestSecuritySandboxEnhancedIntegration(t *testing.T) {
	tests := []struct {
		name     string
		testFunc func(*testing.T)
		skipOnCI bool
	}{
		{
			name:     "resource_limiter_basic",
			testFunc: testResourceLimiterBasic,
		},
		{
			name:     "secure_wrapper_validation",
			testFunc: testSecureWrapperValidation,
			skipOnCI: true, // Requires process privileges not available in CI
		},
		{
			name:     "network_filter_advanced",
			testFunc: testNetworkFilterAdvanced,
			skipOnCI: true, // Network filtering requires privileges not available in CI
		},
		{
			name:     "violation_tracking",
			testFunc: testViolationTracking,
		},
		{
			name:     "concurrent_sandbox_operations",
			testFunc: testConcurrentSandboxOperations,
		},
		{
			name:     "capability_validation",
			testFunc: testCapabilityValidation,
		},
		{
			name:     "audit_log_comprehensive",
			testFunc: testAuditLogComprehensive,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipOnCI && os.Getenv("CI") == "true" {
				t.Skip("Skipping test that requires privileges in CI")
			}
			tt.testFunc(t)
		})
	}
}

func testResourceLimiterBasic(t *testing.T) {
	config := &ResourceLimiterConfig{
		CPUPercent:   50,
		MemoryMB:     256,
		MaxOpenFiles: 200,
		MaxProcesses: 20,
		MaxThreads:   100,
	}

	limiter, err := NewResourceLimiter(config)
	if err != nil {
		t.Fatalf("Failed to create resource limiter: %v", err)
	}

	// Test limit configuration
	limits := limiter.GetLimits()

	if cpu, ok := limits["cpu_percent"].(int64); !ok || cpu != 50 {
		t.Errorf("Expected CPU limit 50, got %v", limits["cpu_percent"])
	}

	if mem, ok := limits["memory_mb"].(int64); !ok || mem != 256 {
		t.Errorf("Expected memory limit 256, got %v", limits["memory_mb"])
	}

	// Test limit updates
	newConfig := &ResourceLimiterConfig{
		CPUPercent: 75,
		MemoryMB:   512,
	}

	if err := limiter.UpdateLimits(newConfig); err != nil {
		t.Errorf("Failed to update limits: %v", err)
	}

	updatedLimits := limiter.GetLimits()
	if cpu, ok := updatedLimits["cpu_percent"].(int64); !ok || cpu != 75 {
		t.Errorf("Expected updated CPU limit 75, got %v", updatedLimits["cpu_percent"])
	}
}

func testSecureWrapperValidation(t *testing.T) {
	config := &SecureWrapperConfig{
		Policy: &SecurityPolicy{
			MaxMemoryMB:   128,
			MaxCPUPercent: 25,
			MaxGoroutines: 50,
			Timeout:       10 * time.Second,
			AllowedPaths: []PathPermission{
				{Path: "/tmp/test", ReadOnly: false},
				{Path: "/usr/share", ReadOnly: true},
			},
			DeniedPaths:      []string{"/etc", "/sys", "/proc"},
			NetworkEnabled:   true,
			AllowedDomains:   []string{"localhost", "*.test.com", "*.example.org"},
			AllowedProtocols: []string{"https", "grpc"},
			Capabilities:     []string{"read", "write", "execute"},
		},
		IsolationConfig: DefaultIsolationConfig(),
		ResourceConfig:  DefaultResourceLimiterConfig(),
		NetworkConfig: &NetworkConfig{
			Enabled:          true,
			Mode:             NetworkModeRestricted,
			AllowedDomains:   []string{"api.test.com", "*.example.org"},
			AllowedProtocols: []string{"https"},
			DenyDomains:      []string{"blocked.com"},
			RateLimitPerSec:  10,
		},
		Timeout:          15 * time.Second,
		KillOnViolation:  true,
		MaxViolations:    5,
		ViolationWindow:  30 * time.Second,
		EnableMonitoring: true,
		MonitorInterval:  500 * time.Millisecond,
		EnableAudit:      true,
	}

	wrapper, err := NewSecurePluginWrapper("test-secure-plugin", "/bin/true", config)
	if err != nil {
		t.Fatalf("Failed to create secure wrapper: %v", err)
	}

	// Test file access validation
	testCases := []struct {
		path        string
		write       bool
		shouldAllow bool
	}{
		{"/tmp/test/file.txt", false, true},
		{"/tmp/test/file.txt", true, true},
		{"/usr/share/doc.txt", false, true},
		{"/usr/share/doc.txt", true, false}, // Read-only
		{"/etc/passwd", false, false},       // Denied path
		{"/sys/kernel", false, false},       // Denied path
		{"/home/user/file", false, false},   // Not in allowed list
	}

	for _, tc := range testCases {
		err := wrapper.ValidateFileAccess(tc.path, tc.write)
		if tc.shouldAllow && err != nil {
			t.Errorf("Expected file access to %s (write=%v) to be allowed, got error: %v",
				tc.path, tc.write, err)
		}
		if !tc.shouldAllow && err == nil {
			t.Errorf("Expected file access to %s (write=%v) to be denied",
				tc.path, tc.write)
		}
	}

	// Test network access validation
	networkTests := []struct {
		domain      string
		protocol    string
		shouldAllow bool
	}{
		{"api.test.com", "https", true},
		{"sub.example.org", "https", true},
		{"blocked.com", "https", false},
		{"random.com", "https", false},
		{"api.test.com", "http", false}, // Wrong protocol
	}

	for _, nt := range networkTests {
		err := wrapper.ValidateNetworkAccess(nt.domain, nt.protocol)
		if nt.shouldAllow && err != nil {
			t.Errorf("Expected network access to %s://%s to be allowed, got error: %v",
				nt.protocol, nt.domain, err)
		}
		if !nt.shouldAllow && err == nil {
			t.Errorf("Expected network access to %s://%s to be denied",
				nt.protocol, nt.domain)
		}
	}

	// Test capability validation
	capTests := []struct {
		capability string
		shouldHave bool
	}{
		{"read", true},
		{"write", true},
		{"execute", true},
		{"admin", false},
		{"debug", false},
	}

	for _, ct := range capTests {
		err := wrapper.ValidateCapability(ct.capability)
		if ct.shouldHave && err != nil {
			t.Errorf("Expected capability %s to be granted, got error: %v",
				ct.capability, err)
		}
		if !ct.shouldHave && err == nil {
			t.Errorf("Expected capability %s to be denied", ct.capability)
		}
	}
}

func testNetworkFilterAdvanced(t *testing.T) {
	filter := &NetworkFilter{
		config: &NetworkConfig{
			Enabled:          true,
			Mode:             NetworkModeRestricted,
			AllowedDomains:   []string{"*.api.com", "data.example.org", "localhost"},
			AllowedProtocols: []string{"https", "grpc"},
			DenyDomains:      []string{"malware.com", "*.suspicious.net"},
			RateLimitPerSec:  5,
		},
		requests:  make(map[string]int),
		lastReset: time.Now(),
	}

	// Test domain matching
	domainTests := []struct {
		domain   string
		protocol string
		allowed  bool
		reason   string
	}{
		{"api.api.com", "https", true, "Wildcard match"},
		{"v2.api.api.com", "https", true, "Nested wildcard match"},
		{"data.example.org", "https", true, "Exact match"},
		{"localhost", "grpc", true, "Localhost allowed"},
		{"malware.com", "https", false, "Deny list"},
		{"bad.suspicious.net", "https", false, "Wildcard deny"},
		{"unknown.com", "https", false, "Not in allow list"},
		{"api.api.com", "http", false, "Protocol not allowed"},
	}

	for _, dt := range domainTests {
		err := filter.checkAccess(dt.domain, dt.protocol)
		if dt.allowed && err != nil {
			t.Errorf("%s: Expected %s://%s to be allowed, got error: %v",
				dt.reason, dt.protocol, dt.domain, err)
		}
		if !dt.allowed && err == nil {
			t.Errorf("%s: Expected %s://%s to be denied",
				dt.reason, dt.protocol, dt.domain)
		}
	}

	// Test rate limiting
	filter.lastReset = time.Now()
	filter.requests = make(map[string]int)

	// Make requests up to the limit
	for i := 0; i < 5; i++ {
		err := filter.checkAccess("api.api.com", "https")
		if err != nil {
			t.Errorf("Request %d should be allowed, got error: %v", i+1, err)
		}
	}

	// 6th request should be rate limited
	err := filter.checkAccess("api.api.com", "https")
	if err == nil {
		t.Error("6th request should be rate limited")
	}

	// Reset after 1 second should allow again
	filter.lastReset = time.Now().Add(-2 * time.Second)
	err = filter.checkAccess("api.api.com", "https")
	if err != nil {
		t.Errorf("Request after reset should be allowed, got error: %v", err)
	}
}

func testViolationTracking(t *testing.T) {
	sandbox := NewSecuritySandbox(DefaultSecurityPolicy())

	// Record various violations
	violations := []struct {
		pluginID string
		vType    string
		message  string
	}{
		{"plugin1", "filesystem", "Unauthorized file access"},
		{"plugin1", "network", "Blocked network request"},
		{"plugin2", "resource", "Memory limit exceeded"},
		{"plugin1", "capability", "Capability denied"},
		{"plugin3", "syscall", "Forbidden syscall attempted"},
	}

	for _, v := range violations {
		sandbox.recordViolation(v.pluginID, v.vType, v.message, nil)
	}

	// Check violations were recorded
	allViolations := sandbox.GetViolations()
	if len(allViolations) != len(violations) {
		t.Errorf("Expected %d violations, got %d", len(violations), len(allViolations))
	}

	// Verify violation details
	for i, v := range allViolations {
		if i >= len(violations) {
			break
		}
		expected := violations[i]
		if v.PluginID != expected.pluginID {
			t.Errorf("Violation %d: expected plugin ID %s, got %s",
				i, expected.pluginID, v.PluginID)
		}
		if v.Type != expected.vType {
			t.Errorf("Violation %d: expected type %s, got %s",
				i, expected.vType, v.Type)
		}
		if v.Message != expected.message {
			t.Errorf("Violation %d: expected message %s, got %s",
				i, expected.message, v.Message)
		}
		if v.Timestamp.IsZero() {
			t.Errorf("Violation %d: timestamp not set", i)
		}
	}

	// Test violation limit (keeps last 100)
	for i := 0; i < 110; i++ {
		sandbox.recordViolation("test", "test", "test violation", nil)
	}

	finalViolations := sandbox.GetViolations()
	if len(finalViolations) > 100 {
		t.Errorf("Violations should be limited to 100, got %d", len(finalViolations))
	}
}

func testConcurrentSandboxOperations(t *testing.T) {
	sandbox := NewSecuritySandbox(DefaultSecurityPolicy())

	// Start monitoring for multiple plugins concurrently
	pluginIDs := []string{"concurrent-1", "concurrent-2", "concurrent-3"}

	for _, id := range pluginIDs {
		err := sandbox.StartMonitoring(id)
		if err != nil {
			t.Errorf("Failed to start monitoring for %s: %v", id, err)
		}
	}

	// Perform concurrent operations
	done := make(chan bool, len(pluginIDs))

	for _, id := range pluginIDs {
		go func(pluginID string) {
			defer func() { done <- true }()

			// Validate paths
			for i := 0; i < 10; i++ {
				sandbox.ValidatePath(pluginID, "/tmp/test", false)
				sandbox.ValidateNetwork(pluginID, "example.com", "https")
				sandbox.ValidateCapability(pluginID, "read")
			}

			// Record violations
			for i := 0; i < 5; i++ {
				sandbox.recordViolation(pluginID, "test", "concurrent test", nil)
			}

			// Get resource usage
			sandbox.GetResourceUsage(pluginID)
		}(id)
	}

	// Wait for all goroutines with timeout
	timeout := time.After(5 * time.Second)
	for i := 0; i < len(pluginIDs); i++ {
		select {
		case <-done:
			// Success
		case <-timeout:
			t.Fatal("Timeout waiting for concurrent operations")
		}
	}

	// Stop monitoring
	for _, id := range pluginIDs {
		err := sandbox.StopMonitoring(id)
		if err != nil {
			t.Errorf("Failed to stop monitoring for %s: %v", id, err)
		}
	}

	// Verify audit log has entries
	auditEntries := sandbox.auditLog.GetEntries()
	if len(auditEntries) == 0 {
		t.Error("Expected audit log entries from concurrent operations")
	}

	// Verify no data races or panics occurred
	t.Log("Concurrent sandbox operations completed successfully")
}

func testCapabilityValidation(t *testing.T) {
	policy := &SecurityPolicy{
		Capabilities: []string{
			"file.read",
			"file.write",
			"network.connect",
			"process.spawn",
			"system.info",
		},
	}

	sandbox := NewSecuritySandbox(policy)
	pluginID := "capability-test"

	// Test granted capabilities
	grantedCaps := []string{
		"file.read",
		"file.write",
		"network.connect",
		"process.spawn",
		"system.info",
	}

	for _, cap := range grantedCaps {
		err := sandbox.ValidateCapability(pluginID, cap)
		if err != nil {
			t.Errorf("Expected capability %s to be granted, got error: %v", cap, err)
		}
	}

	// Test denied capabilities
	deniedCaps := []string{
		"admin.root",
		"system.shutdown",
		"kernel.module",
		"debug.trace",
	}

	for _, cap := range deniedCaps {
		err := sandbox.ValidateCapability(pluginID, cap)
		if err == nil {
			t.Errorf("Expected capability %s to be denied", cap)
		}
	}

	// Verify audit log
	auditEntries := sandbox.auditLog.GetEntriesForPlugin(pluginID)
	if len(auditEntries) == 0 {
		t.Error("Expected audit log entries for capability checks")
	}

	// Check audit log accuracy
	for _, entry := range auditEntries {
		if entry.Action != "capability_check" {
			continue
		}

		isGranted := false
		for _, cap := range grantedCaps {
			if entry.Resource == cap {
				isGranted = true
				break
			}
		}

		if isGranted && !entry.Allowed {
			t.Errorf("Audit log shows capability %s as denied when it should be allowed",
				entry.Resource)
		}
		if !isGranted && entry.Allowed {
			t.Errorf("Audit log shows capability %s as allowed when it should be denied",
				entry.Resource)
		}
	}
}

func testAuditLogComprehensive(t *testing.T) {
	auditLog := NewSecurityAuditLog(50) // Small size for testing rotation

	// Record various audit events
	events := []struct {
		pluginID string
		action   string
		resource string
		allowed  bool
		reason   string
	}{
		{"plugin1", "file_read", "/tmp/data.txt", true, ""},
		{"plugin1", "file_write", "/etc/passwd", false, "denied path"},
		{"plugin2", "network_connect", "api.example.com", true, ""},
		{"plugin2", "network_connect", "malware.com", false, "blacklisted"},
		{"plugin3", "capability_check", "admin", false, "not granted"},
		{"plugin1", "resource_limit", "memory", false, "exceeded 128MB"},
	}

	// Record events
	for _, e := range events {
		auditLog.Record(e.pluginID, e.action, e.resource, e.allowed, e.reason)
	}

	// Verify all entries
	allEntries := auditLog.GetEntries()
	if len(allEntries) != len(events) {
		t.Errorf("Expected %d audit entries, got %d", len(events), len(allEntries))
	}

	// Verify plugin-specific filtering
	plugin1Entries := auditLog.GetEntriesForPlugin("plugin1")
	expectedPlugin1 := 0
	for _, e := range events {
		if e.pluginID == "plugin1" {
			expectedPlugin1++
		}
	}
	if len(plugin1Entries) != expectedPlugin1 {
		t.Errorf("Expected %d entries for plugin1, got %d",
			expectedPlugin1, len(plugin1Entries))
	}

	// Test log rotation
	for i := 0; i < 60; i++ {
		auditLog.Record("test", "action", "resource", true, "")
	}

	rotatedEntries := auditLog.GetEntries()
	if len(rotatedEntries) > 50 {
		t.Errorf("Audit log should rotate at 50 entries, got %d", len(rotatedEntries))
	}

	// Verify timestamps are set
	for _, entry := range rotatedEntries {
		if entry.Timestamp.IsZero() {
			t.Error("Audit entry timestamp not set")
		}
	}
}
