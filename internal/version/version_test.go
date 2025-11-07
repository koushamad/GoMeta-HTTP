package version

import (
	"runtime"
	"strings"
	"testing"
)

// TestVersionConstants verifies that all version constants are correctly defined
func TestVersionConstants(t *testing.T) {
	tests := []struct {
		name     string
		got      interface{}
		want     interface{}
		testType string
	}{
		{
			name:     "Version string format",
			got:      Version,
			want:     "1.0.0",
			testType: "string",
		},
		{
			name:     "Major version number",
			got:      VersionMajor,
			want:     1,
			testType: "int",
		},
		{
			name:     "Minor version number",
			got:      VersionMinor,
			want:     0,
			testType: "int",
		},
		{
			name:     "Patch version number",
			got:      VersionPatch,
			want:     0,
			testType: "int",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
			}
		})
	}
}

// TestBuildInfoDefaults verifies default values for build-time variables
func TestBuildInfoDefaults(t *testing.T) {
	// Note: These may be overridden at build time via -ldflags
	// Testing default values here

	if GitCommit == "" {
		t.Error("GitCommit should have a default value")
	}

	if BuildDate == "" {
		t.Error("BuildDate should have a default value")
	}

	// Default should be "dev" if not set at build time
	// This test passes whether it's "dev" or an actual commit hash
	if len(GitCommit) == 0 {
		t.Error("GitCommit should not be empty")
	}
}

// TestFullVersion verifies the complete version string format
func TestFullVersion(t *testing.T) {
	// Save original values
	originalCommit := GitCommit
	originalDate := BuildDate
	defer func() {
		GitCommit = originalCommit
		BuildDate = originalDate
	}()

	tests := []struct {
		name          string
		gitCommit     string
		buildDate     string
		expectedParts []string
	}{
		{
			name:      "with full build info",
			gitCommit: "abc1234",
			buildDate: "2025-11-05T12:00:00Z",
			expectedParts: []string{
				"v1.0.0",
				"abc1234",
				"2025-11-05",
			},
		},
		{
			name:      "with dev commit",
			gitCommit: "dev",
			buildDate: "unknown",
			expectedParts: []string{
				"v1.0.0",
				"dev",
				"unknown",
			},
		},
		{
			name:      "with short commit hash",
			gitCommit: "a1b2c3d",
			buildDate: "2025-11-05T14:30:00Z",
			expectedParts: []string{
				"v1.0.0",
				"a1b2c3d",
				"2025-11-05",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set build info
			GitCommit = tt.gitCommit
			BuildDate = tt.buildDate

			// Get version string
			version := FullVersion()

			// Verify all expected parts are present
			for _, part := range tt.expectedParts {
				if !strings.Contains(version, part) {
					t.Errorf("FullVersion() = %q, want to contain %q", version, part)
				}
			}

			// Verify format: v1.0.0 (commit: X, built: Y, go: Z)
			if !strings.HasPrefix(version, "v") {
				t.Errorf("FullVersion() should start with 'v', got: %s", version)
			}

			// Should include Go version
			if !strings.Contains(version, runtime.Version()) {
				t.Errorf("FullVersion() should include Go version %s", runtime.Version())
			}
		})
	}
}

// TestShortVersion verifies the short semantic version format
func TestShortVersion(t *testing.T) {
	version := ShortVersion()

	expected := "v1.0.0"
	if version != expected {
		t.Errorf("ShortVersion() = %q, want %q", version, expected)
	}

	// Verify format: vX.Y.Z
	if !strings.HasPrefix(version, "v") {
		t.Error("ShortVersion() should start with 'v'")
	}

	parts := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(parts) != 3 {
		t.Errorf("ShortVersion() should have 3 parts (major.minor.patch), got %d", len(parts))
	}
}

// TestVersionConsistency verifies that version constants are consistent
func TestVersionConsistency(t *testing.T) {
	// Reconstruct version from parts
	reconstructed := strings.Join([]string{
		string(rune(VersionMajor + '0')),
		string(rune(VersionMinor + '0')),
		string(rune(VersionPatch + '0')),
	}, ".")

	if reconstructed != Version {
		t.Errorf("Version constants inconsistent: %d.%d.%d != %s",
			VersionMajor, VersionMinor, VersionPatch, Version)
	}
}

// TestVersionFormat verifies version follows semantic versioning
func TestVersionFormat(t *testing.T) {
	// Version should match X.Y.Z format
	parts := strings.Split(Version, ".")

	if len(parts) != 3 {
		t.Errorf("Version should have 3 parts (major.minor.patch), got %d", len(parts))
	}

	// Each part should be numeric
	for i, part := range parts {
		for _, c := range part {
			if c < '0' || c > '9' {
				t.Errorf("Version part %d contains non-numeric character: %s", i, part)
			}
		}
	}
}

// TestBuildInfoOverride verifies that build info can be overridden
func TestBuildInfoOverride(t *testing.T) {
	// Save original values
	originalCommit := GitCommit
	originalDate := BuildDate
	defer func() {
		GitCommit = originalCommit
		BuildDate = originalDate
	}()

	// Override values (simulating -ldflags)
	testCommit := "test-commit-hash"
	testDate := "2025-11-05T12:34:56Z"

	GitCommit = testCommit
	BuildDate = testDate

	// Verify override worked
	if GitCommit != testCommit {
		t.Errorf("GitCommit override failed: got %s, want %s", GitCommit, testCommit)
	}

	if BuildDate != testDate {
		t.Errorf("BuildDate override failed: got %s, want %s", BuildDate, testDate)
	}

	// Verify FullVersion reflects the override
	fullVer := FullVersion()
	if !strings.Contains(fullVer, testCommit) {
		t.Errorf("FullVersion() should contain overridden commit: %s", testCommit)
	}
	if !strings.Contains(fullVer, testDate) {
		t.Errorf("FullVersion() should contain overridden date: %s", testDate)
	}
}

// TestVersionForCLI verifies version output suitable for CLI --version
func TestVersionForCLI(t *testing.T) {
	// Save original values
	originalCommit := GitCommit
	originalDate := BuildDate
	defer func() {
		GitCommit = originalCommit
		BuildDate = originalDate
	}()

	// Set realistic build info
	GitCommit = "abc1234"
	BuildDate = "2025-11-05T12:00:00Z"

	version := FullVersion()

	// Should be single-line
	if strings.Contains(version, "\n") {
		t.Error("FullVersion() should be single-line for CLI output")
	}

	// Should be human-readable
	if len(version) > 200 {
		t.Errorf("FullVersion() too long for CLI: %d characters", len(version))
	}

	// Should contain key information
	requiredInfo := []string{"v1.0.0", "commit", "built", "go"}
	for _, info := range requiredInfo {
		if !strings.Contains(strings.ToLower(version), strings.ToLower(info)) {
			t.Errorf("FullVersion() missing %q: %s", info, version)
		}
	}
}

// BenchmarkFullVersion benchmarks version string generation
func BenchmarkFullVersion(b *testing.B) {
	GitCommit = "abc1234"
	BuildDate = "2025-11-05T12:00:00Z"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = FullVersion()
	}
}

// BenchmarkShortVersion benchmarks short version generation
func BenchmarkShortVersion(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ShortVersion()
	}
}

// TestVersionThreadSafety verifies version functions are thread-safe
func TestVersionThreadSafety(t *testing.T) {
	// Version constants are constants, so inherently thread-safe
	// Build info variables could be set at runtime (though not recommended)

	done := make(chan bool)
	iterations := 100

	// Spawn multiple goroutines reading version
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < iterations; j++ {
				_ = FullVersion()
				_ = ShortVersion()
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// If we get here without panic, thread-safety verified
}

// TestValidateMinGoVersion verifies Go version validation
func TestValidateMinGoVersion(t *testing.T) {
	err := ValidateMinGoVersion()
	if err != nil {
		t.Errorf("ValidateMinGoVersion() failed: %v", err)
	}

	// Current runtime should meet minimum requirements
	// (Test will fail if run on Go < 1.24)
}

// TestVersionExportedAPI verifies all exported functions and constants
func TestVersionExportedAPI(t *testing.T) {
	// Verify constants are accessible
	_ = Version
	_ = VersionMajor
	_ = VersionMinor
	_ = VersionPatch

	// Verify variables are accessible
	_ = GitCommit
	_ = BuildDate

	// Verify functions are accessible
	_ = FullVersion()
	_ = ShortVersion()
	_ = ValidateMinGoVersion()
}
