package reload

import (
	"testing"
)

func TestNewVersionManager(t *testing.T) {
	vm := NewVersionManager()

	if vm == nil {
		t.Fatal("Expected non-nil version manager")
	}

	if vm.versions == nil {
		t.Error("versions map not initialized")
	}

	if vm.history == nil {
		t.Error("history map not initialized")
	}

	if vm.constraints == nil {
		t.Error("constraints map not initialized")
	}

	if vm.maxHistorySize != 50 {
		t.Errorf("Expected maxHistorySize to be 50, got %d", vm.maxHistorySize)
	}
}

func TestVersionManager_RecordVersion(t *testing.T) {
	vm := NewVersionManager()

	err := vm.RecordVersion("test-plugin", "1.0.0")
	if err != nil {
		t.Fatalf("Failed to record version: %v", err)
	}

	info, err := vm.GetVersionInfo("test-plugin")
	if err != nil {
		t.Fatalf("Failed to get version info: %v", err)
	}

	if info.CurrentVersion != "1.0.0" {
		t.Errorf("Expected current version '1.0.0', got '%s'", info.CurrentVersion)
	}

	if info.PluginName != "test-plugin" {
		t.Errorf("Expected plugin name 'test-plugin', got '%s'", info.PluginName)
	}

	if len(info.AvailableVersions) != 1 {
		t.Errorf("Expected 1 available version, got %d", len(info.AvailableVersions))
	}
}

func TestVersionManager_RecordVersion_InvalidFormat(t *testing.T) {
	vm := NewVersionManager()

	err := vm.RecordVersion("test-plugin", "invalid-version")
	if err == nil {
		t.Error("Expected error for invalid version format")
	}
}

func TestVersionManager_RecordVersion_Updates(t *testing.T) {
	vm := NewVersionManager()

	// Record initial version
	err := vm.RecordVersion("test-plugin", "1.0.0")
	if err != nil {
		t.Fatalf("Failed to record version 1.0.0: %v", err)
	}

	// Record update
	err = vm.RecordVersion("test-plugin", "1.1.0")
	if err != nil {
		t.Fatalf("Failed to record version 1.1.0: %v", err)
	}

	info, err := vm.GetVersionInfo("test-plugin")
	if err != nil {
		t.Fatalf("Failed to get version info: %v", err)
	}

	if info.CurrentVersion != "1.1.0" {
		t.Errorf("Expected current version '1.1.0', got '%s'", info.CurrentVersion)
	}

	if info.PreviousVersion != "1.0.0" {
		t.Errorf("Expected previous version '1.0.0', got '%s'", info.PreviousVersion)
	}

	if len(info.AvailableVersions) != 2 {
		t.Errorf("Expected 2 available versions, got %d", len(info.AvailableVersions))
	}
}

func TestVersionManager_GetLatestVersion(t *testing.T) {
	vm := NewVersionManager()

	// Record multiple versions
	versions := []string{"1.0.0", "1.2.0", "1.1.0", "2.0.0"}
	for _, v := range versions {
		err := vm.RecordVersion("test-plugin", v)
		if err != nil {
			t.Fatalf("Failed to record version %s: %v", v, err)
		}
	}

	latest := vm.GetLatestVersion("test-plugin")
	if latest != "2.0.0" {
		t.Errorf("Expected latest version '2.0.0', got '%s'", latest)
	}
}

func TestVersionManager_GetLatestVersion_NonExistent(t *testing.T) {
	vm := NewVersionManager()

	latest := vm.GetLatestVersion("non-existent")
	if latest != "" {
		t.Errorf("Expected empty string for non-existent plugin, got '%s'", latest)
	}
}

func TestVersionManager_IsVersionCompatible_NoConstraints(t *testing.T) {
	vm := NewVersionManager()

	// No constraints means all versions are compatible
	compatible, err := vm.IsVersionCompatible("test-plugin", "1.0.0")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !compatible {
		t.Error("Expected version to be compatible when no constraints exist")
	}
}

func TestVersionManager_IsVersionCompatible_WithConstraints(t *testing.T) {
	vm := NewVersionManager()

	constraints := &VersionConstraints{
		MinVersion:        "1.0.0",
		MaxVersion:        "2.0.0",
		AllowPrerelease:   false,
		AllowMajorUpgrade: false,
	}

	err := vm.SetVersionConstraints("test-plugin", constraints)
	if err != nil {
		t.Fatalf("Failed to set constraints: %v", err)
	}

	tests := []struct {
		version    string
		compatible bool
	}{
		{"0.9.0", false},       // Below min
		{"1.0.0", true},        // Exact min
		{"1.5.0", true},        // Within range
		{"2.0.0", false},       // Exact max - but no major upgrade allowed
		{"2.1.0", false},       // Above max
		{"1.0.0-alpha", false}, // Prerelease not allowed
	}

	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			compatible, err := vm.IsVersionCompatible("test-plugin", tt.version)
			if err != nil {
				t.Fatalf("Unexpected error for version %s: %v", tt.version, err)
			}

			if compatible != tt.compatible {
				t.Errorf("For version %s, expected compatible=%v, got %v",
					tt.version, tt.compatible, compatible)
			}
		})
	}
}

func TestVersionManager_IsVersionCompatible_ExactMatch(t *testing.T) {
	vm := NewVersionManager()

	constraints := &VersionConstraints{
		MinVersion:   "1.0.0",
		RequireExact: true,
	}

	err := vm.SetVersionConstraints("test-plugin", constraints)
	if err != nil {
		t.Fatalf("Failed to set constraints: %v", err)
	}

	// Only exact match should be compatible
	compatible, _ := vm.IsVersionCompatible("test-plugin", "1.0.0")
	if !compatible {
		t.Error("Expected exact version to be compatible")
	}

	compatible, _ = vm.IsVersionCompatible("test-plugin", "1.0.1")
	if compatible {
		t.Error("Expected different version to be incompatible with RequireExact")
	}
}

func TestVersionManager_SetVersionConstraints_Invalid(t *testing.T) {
	vm := NewVersionManager()

	constraints := &VersionConstraints{
		MinVersion: "invalid-version",
	}

	err := vm.SetVersionConstraints("test-plugin", constraints)
	if err == nil {
		t.Error("Expected error for invalid min version")
	}

	constraints = &VersionConstraints{
		MaxVersion: "invalid-version",
	}

	err = vm.SetVersionConstraints("test-plugin", constraints)
	if err == nil {
		t.Error("Expected error for invalid max version")
	}
}

func TestVersionManager_GetVersionHistory(t *testing.T) {
	vm := NewVersionManager()

	// Initially empty
	history := vm.GetVersionHistory("test-plugin")
	if len(history) != 0 {
		t.Errorf("Expected empty history, got %d entries", len(history))
	}

	// Record a version (which adds to history)
	vm.RecordVersion("test-plugin", "1.0.0")
	vm.RecordVersion("test-plugin", "1.1.0")

	history = vm.GetVersionHistory("test-plugin")
	if len(history) < 1 {
		t.Errorf("Expected at least 1 history entry, got %d", len(history))
	}
}

func TestVersionManager_CalculateVersionDiff(t *testing.T) {
	vm := NewVersionManager()

	tests := []struct {
		name      string
		v1        string
		v2        string
		diffType  VersionDiffType
		upgrade   bool
		downgrade bool
	}{
		{
			name:      "same version",
			v1:        "1.0.0",
			v2:        "1.0.0",
			diffType:  VersionDiffNone,
			upgrade:   false,
			downgrade: false,
		},
		{
			name:      "major upgrade",
			v1:        "1.0.0",
			v2:        "2.0.0",
			diffType:  VersionDiffMajor,
			upgrade:   true,
			downgrade: false,
		},
		{
			name:      "minor upgrade",
			v1:        "1.0.0",
			v2:        "1.1.0",
			diffType:  VersionDiffMinor,
			upgrade:   true,
			downgrade: false,
		},
		{
			name:      "patch upgrade",
			v1:        "1.0.0",
			v2:        "1.0.1",
			diffType:  VersionDiffPatch,
			upgrade:   true,
			downgrade: false,
		},
		{
			name:      "downgrade",
			v1:        "2.0.0",
			v2:        "1.0.0",
			diffType:  VersionDiffDowngrade,
			upgrade:   false,
			downgrade: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diff, err := vm.CalculateVersionDiff(tt.v1, tt.v2)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if diff.Type != tt.diffType {
				t.Errorf("Expected diff type %s, got %s", tt.diffType, diff.Type)
			}

			if diff.IsUpgrade != tt.upgrade {
				t.Errorf("Expected IsUpgrade=%v, got %v", tt.upgrade, diff.IsUpgrade)
			}

			if diff.IsDowngrade != tt.downgrade {
				t.Errorf("Expected IsDowngrade=%v, got %v", tt.downgrade, diff.IsDowngrade)
			}

			if diff.From != tt.v1 {
				t.Errorf("Expected From=%s, got %s", tt.v1, diff.From)
			}

			if diff.To != tt.v2 {
				t.Errorf("Expected To=%s, got %s", tt.v2, diff.To)
			}
		})
	}
}

func TestVersionManager_CalculateVersionDiff_Invalid(t *testing.T) {
	vm := NewVersionManager()

	_, err := vm.CalculateVersionDiff("invalid", "1.0.0")
	if err == nil {
		t.Error("Expected error for invalid v1")
	}

	_, err = vm.CalculateVersionDiff("1.0.0", "invalid")
	if err == nil {
		t.Error("Expected error for invalid v2")
	}
}

func TestVersionManager_GetMigrationPath(t *testing.T) {
	vm := NewVersionManager()

	migrations, err := vm.GetMigrationPath("test-plugin", "1.0.0", "2.0.0")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(migrations) == 0 {
		t.Error("Expected at least one migration")
	}

	if migrations[0].FromVersion != "1.0.0" {
		t.Errorf("Expected FromVersion='1.0.0', got '%s'", migrations[0].FromVersion)
	}

	if migrations[0].ToVersion != "2.0.0" {
		t.Errorf("Expected ToVersion='2.0.0', got '%s'", migrations[0].ToVersion)
	}

	if !migrations[0].Reversible {
		t.Error("Expected migration to be reversible")
	}
}

func TestVersionManager_CleanupOldVersions(t *testing.T) {
	vm := NewVersionManager()

	// Record multiple versions
	versions := []string{"1.0.0", "1.1.0", "1.2.0", "2.0.0", "2.1.0"}
	for _, v := range versions {
		vm.RecordVersion("test-plugin", v)
	}

	// Keep only 3 versions
	vm.CleanupOldVersions("test-plugin", 3)

	info, err := vm.GetVersionInfo("test-plugin")
	if err != nil {
		t.Fatalf("Failed to get version info: %v", err)
	}

	if len(info.AvailableVersions) > 3 {
		t.Errorf("Expected at most 3 versions after cleanup, got %d", len(info.AvailableVersions))
	}

	// Verify latest versions were kept
	latest := vm.GetLatestVersion("test-plugin")
	if latest != "2.1.0" {
		t.Errorf("Expected latest version '2.1.0' to be kept, got '%s'", latest)
	}
}

func TestVersionDiffType_String(t *testing.T) {
	tests := []struct {
		diffType VersionDiffType
		expected string
	}{
		{VersionDiffNone, "none"},
		{VersionDiffMajor, "major"},
		{VersionDiffMinor, "minor"},
		{VersionDiffPatch, "patch"},
		{VersionDiffPrerelease, "prerelease"},
		{VersionDiffDowngrade, "downgrade"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if string(tt.diffType) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(tt.diffType))
			}
		})
	}
}
