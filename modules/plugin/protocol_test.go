package plugin

import (
	"testing"
	"time"
)

func TestDefaultProtocolNegotiator_NegotiateVersion(t *testing.T) {
	negotiator := NewDefaultProtocolNegotiator()

	tests := []struct {
		name          string
		hostVersion   int
		pluginVersion int
		expectError   bool
		expectedVer   int
	}{
		{
			name:          "same version",
			hostVersion:   1,
			pluginVersion: 1,
			expectError:   false,
			expectedVer:   1,
		},
		{
			name:          "host newer",
			hostVersion:   2,
			pluginVersion: 1,
			expectError:   true, // v2 not supported yet
		},
		{
			name:          "plugin newer",
			hostVersion:   1,
			pluginVersion: 2,
			expectError:   true, // v2 not supported yet
		},
		{
			name:          "host too old",
			hostVersion:   0,
			pluginVersion: 1,
			expectError:   true,
		},
		{
			name:          "plugin too old",
			hostVersion:   1,
			pluginVersion: 0,
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version, err := negotiator.NegotiateVersion(tt.hostVersion, tt.pluginVersion)

			if tt.expectError && err == nil {
				t.Fatalf("expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.expectError && version != tt.expectedVer {
				t.Errorf("expected version %d, got %d", tt.expectedVer, version)
			}
		})
	}
}

func TestGetProtocolInfo(t *testing.T) {
	info := GetProtocolInfo()

	if info.CurrentVersion != CurrentProtocolVersion {
		t.Errorf("expected current version %d, got %d", CurrentProtocolVersion, info.CurrentVersion)
	}
	if info.MinVersion != MinSupportedProtocolVersion {
		t.Errorf("expected min version %d, got %d", MinSupportedProtocolVersion, info.MinVersion)
	}
	if info.MaxVersion != MaxSupportedProtocolVersion {
		t.Errorf("expected max version %d, got %d", MaxSupportedProtocolVersion, info.MaxVersion)
	}
	if len(info.SupportedVersions) == 0 {
		t.Error("expected at least one supported version")
	}
	if len(info.Changelog) == 0 {
		t.Error("expected changelog entries")
	}
}

func TestIsVersionSupported(t *testing.T) {
	tests := []struct {
		version   int
		supported bool
	}{
		{0, false},
		{1, true},
		{2, false},
		{-1, false},
		{100, false},
	}

	for _, tt := range tests {
		t.Run(VersionString(tt.version), func(t *testing.T) {
			result := IsVersionSupported(tt.version)
			if result != tt.supported {
				t.Errorf("version %d: expected %v, got %v", tt.version, tt.supported, result)
			}
		})
	}
}

func TestVersionString(t *testing.T) {
	tests := []struct {
		version  int
		expected string
	}{
		{1, "v1"},
		{2, "v2"},
		{0, "v0"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := VersionString(tt.version)
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestValidateProtocolVersion(t *testing.T) {
	tests := []struct {
		version     int
		expectError bool
	}{
		{1, false},
		{0, true},
		{2, true},
		{-1, true},
	}

	for _, tt := range tests {
		t.Run(VersionString(tt.version), func(t *testing.T) {
			err := ValidateProtocolVersion(tt.version)
			if tt.expectError && err == nil {
				t.Error("expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestGetProtocolFeatures(t *testing.T) {
	t.Run("version 1", func(t *testing.T) {
		features, err := GetProtocolFeatures(1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if features.Version != 1 {
			t.Errorf("expected version 1, got %d", features.Version)
		}
		if !features.SupportsContext {
			t.Error("v1 should support context")
		}
		if !features.SupportsHostInterface {
			t.Error("v1 should support host interface")
		}
	})

	t.Run("unsupported version", func(t *testing.T) {
		_, err := GetProtocolFeatures(999)
		if err == nil {
			t.Error("expected error for unsupported version")
		}
	})
}

func TestProtocolCompatibility_String(t *testing.T) {
	tests := []struct {
		compat   ProtocolCompatibility
		expected string
	}{
		{CompatibilityFull, "full"},
		{CompatibilityPartial, "partial"},
		{CompatibilityNone, "none"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := tt.compat.String()
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestCheckCompatibility(t *testing.T) {
	tests := []struct {
		name          string
		hostVersion   int
		pluginVersion int
		expected      ProtocolCompatibility
	}{
		{
			name:          "same version - full",
			hostVersion:   1,
			pluginVersion: 1,
			expected:      CompatibilityFull,
		},
		{
			name:          "unsupported host",
			hostVersion:   999,
			pluginVersion: 1,
			expected:      CompatibilityNone,
		},
		{
			name:          "unsupported plugin",
			hostVersion:   1,
			pluginVersion: 999,
			expected:      CompatibilityNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckCompatibility(tt.hostVersion, tt.pluginVersion)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestGetProtocolMigration(t *testing.T) {
	t.Run("same version", func(t *testing.T) {
		migration, err := GetProtocolMigration(1, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(migration.BreakingChanges) != 0 {
			t.Error("same version should have no breaking changes")
		}
	})

	t.Run("unsupported version", func(t *testing.T) {
		_, err := GetProtocolMigration(999, 1)
		if err == nil {
			t.Error("expected error for unsupported version")
		}
	})
}

func TestPerformHandshake(t *testing.T) {
	// Mock the timestamp function for consistent testing
	originalTimestamp := nowUnixTimestamp
	mockTimestamp := int64(1234567890)
	nowUnixTimestamp = func() int64 { return mockTimestamp }
	defer func() { nowUnixTimestamp = originalTimestamp }()

	t.Run("successful handshake", func(t *testing.T) {
		handshake, err := PerformHandshake(1, "test-host", 1, "test-plugin")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if handshake.HostVersion != 1 {
			t.Errorf("expected host version 1, got %d", handshake.HostVersion)
		}
		if handshake.PluginVersion != 1 {
			t.Errorf("expected plugin version 1, got %d", handshake.PluginVersion)
		}
		if handshake.NegotiatedVersion != 1 {
			t.Errorf("expected negotiated version 1, got %d", handshake.NegotiatedVersion)
		}
		if handshake.HostName != "test-host" {
			t.Errorf("expected host name 'test-host', got '%s'", handshake.HostName)
		}
		if handshake.PluginName != "test-plugin" {
			t.Errorf("expected plugin name 'test-plugin', got '%s'", handshake.PluginName)
		}
		if handshake.Timestamp != mockTimestamp {
			t.Errorf("expected timestamp %d, got %d", mockTimestamp, handshake.Timestamp)
		}
	})

	t.Run("incompatible versions", func(t *testing.T) {
		_, err := PerformHandshake(999, "test-host", 1, "test-plugin")
		if err == nil {
			t.Error("expected error for incompatible versions")
		}
	})
}

func TestTimeNowFunction(t *testing.T) {
	// Test that timeNow returns a valid time
	now := timeNow()
	if now.IsZero() {
		t.Error("timeNow should not return zero time")
	}

	// Test that it's reasonably current (within last hour)
	if time.Since(now) > time.Hour {
		t.Error("timeNow appears to return incorrect time")
	}
}
