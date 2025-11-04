package compiler

import (
	"testing"
	"time"
)

// TestVersionStamper_Info tests retrieving version information
func TestVersionStamper_Info(t *testing.T) {
	info := &VersionInfo{
		Version:   "1.0.0",
		Commit:    "abc123",
		BuildDate: time.Now(),
		GoVersion: "go1.21.0",
	}

	stamper := &VersionStamper{
		info: info,
	}

	result := stamper.Info()
	if result == nil {
		t.Fatal("expected non-nil info")
	}

	if result.Version != info.Version {
		t.Errorf("expected version %s, got %s", info.Version, result.Version)
	}

	if result.Commit != info.Commit {
		t.Errorf("expected commit %s, got %s", info.Commit, result.Commit)
	}
}

// TestGetVersionFromGit tests getting version from git
func TestGetVersionFromGit(t *testing.T) {
	// This test will run if we're in a git repository
	version, err := GetVersionFromGit()

	// Either we get a version/commit or default to "dev"
	if err != nil {
		// If git is not available, that's okay
		t.Logf("GetVersionFromGit returned error (expected if not in git repo): %v", err)
	}

	if version == "" {
		t.Error("expected non-empty version string")
	}

	// Version should be either:
	// - A git tag
	// - A commit hash
	// - "dev" as fallback
	t.Logf("GetVersionFromGit returned: %s", version)
}

// TestGetGitTag tests getting git tag
func TestGetGitTag(t *testing.T) {
	// This test will pass or fail depending on git availability
	tag, err := getGitTag()

	if err != nil {
		// If git is not available or no tags exist, that's expected
		t.Logf("getGitTag returned error (expected if no tags): %v", err)
		return
	}

	t.Logf("getGitTag returned: %s", tag)
}

// TestBuildError_Error tests BuildError.Error() method
func TestBuildError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *BuildError
		contains []string
	}{
		{
			name: "error with platform",
			err: &BuildError{
				Phase:   "compile",
				Message: "syntax error",
				Platform: &PlatformTarget{
					OS:   "linux",
					Arch: "amd64",
				},
			},
			contains: []string{"compile", "failed", "linux", "amd64", "syntax error"},
		},
		{
			name: "error without platform",
			err: &BuildError{
				Phase:   "validation",
				Message: "invalid configuration",
			},
			contains: []string{"validation", "failed", "invalid configuration"},
		},
		{
			name: "build phase error",
			err: &BuildError{
				Phase:   "build",
				Message: "linker error",
				Platform: &PlatformTarget{
					OS:   "darwin",
					Arch: "arm64",
				},
			},
			contains: []string{"build", "failed", "darwin", "arm64", "linker error"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errMsg := tt.err.Error()

			if errMsg == "" {
				t.Error("expected non-empty error message")
			}

			for _, substr := range tt.contains {
				if !containsString(errMsg, substr) {
					t.Errorf("expected error message to contain %q, got: %s", substr, errMsg)
				}
			}
		})
	}
}

// TestBuildError_ErrorInterface tests that BuildError implements error interface
func TestBuildError_ErrorInterface(t *testing.T) {
	var err error = &BuildError{
		Phase:   "test",
		Message: "test error",
	}

	if err.Error() == "" {
		t.Error("expected non-empty error string")
	}
}

// Helper function to check if string contains substring
func containsString(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 &&
		(s == substr || findSubstring(s, substr) >= 0)
}

// Helper function to find substring index
func findSubstring(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	if len(s) < len(substr) {
		return -1
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
