package compiler

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// VersionStamper handles version information embedding
type VersionStamper struct {
	info *VersionInfo
}

// NewVersionStamper creates a new version stamper
func NewVersionStamper(version string) (*VersionStamper, error) {
	info := &VersionInfo{
		Version:   version,
		BuildDate: time.Now(),
		GoVersion: runtime.Version(),
	}

	// Get git commit hash
	commit, err := getGitCommit()
	if err == nil {
		info.Commit = commit
	}

	// Get build host
	hostname, err := os.Hostname()
	if err == nil {
		info.BuildHost = hostname
	}

	return &VersionStamper{
		info: info,
	}, nil
}

// GenerateLDFlags generates linker flags for version stamping
func (v *VersionStamper) GenerateLDFlags(packagePath string) []string {
	flags := make([]string, 0)

	// Common version package paths to try
	versionPaths := []string{
		packagePath + "/version",
		packagePath + "/internal/version",
		"main",
	}

	for _, path := range versionPaths {
		flags = append(flags,
			fmt.Sprintf("-X '%s.Version=%s'", path, v.info.Version),
			fmt.Sprintf("-X '%s.Commit=%s'", path, v.info.Commit),
			fmt.Sprintf("-X '%s.BuildDate=%s'", path, v.info.BuildDate.Format(time.RFC3339)),
			fmt.Sprintf("-X '%s.BuildHost=%s'", path, v.info.BuildHost),
			fmt.Sprintf("-X '%s.GoVersion=%s'", path, v.info.GoVersion),
		)
	}

	return flags
}

// Info returns the version information
func (v *VersionStamper) Info() *VersionInfo {
	return v.info
}

// getGitCommit retrieves the current git commit hash
func getGitCommit() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--short", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "unknown", err
	}
	return strings.TrimSpace(string(output)), nil
}

// getGitTag retrieves the current git tag
func getGitTag() (string, error) {
	cmd := exec.Command("git", "describe", "--tags", "--abbrev=0")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// GetVersionFromGit attempts to get version from git tags
func GetVersionFromGit() (string, error) {
	tag, err := getGitTag()
	if err != nil {
		// Fall back to commit hash
		commit, err := getGitCommit()
		if err != nil {
			return "dev", nil
		}
		return commit, nil
	}
	return tag, nil
}
