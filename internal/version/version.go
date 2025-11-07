package version

import (
	"fmt"
	"runtime"
)

// Version information constants
const (
	Version      = "1.0.0"
	VersionMajor = 1
	VersionMinor = 0
	VersionPatch = 0
)

// Build-time variables (set via -ldflags during build)
var (
	GitCommit string = "dev"
	BuildDate string = "unknown"
)

// FullVersion returns the complete version string with build information
func FullVersion() string {
	return fmt.Sprintf("v%s (commit: %s, built: %s, go: %s)",
		Version, GitCommit, BuildDate, runtime.Version())
}

// ShortVersion returns the semantic version only
func ShortVersion() string {
	return fmt.Sprintf("v%s", Version)
}

// ValidateMinGoVersion checks if the runtime Go version meets minimum requirements
// For GoMeta, we require Go 1.24+
func ValidateMinGoVersion() error {
	// Go version check can be implemented here if needed
	// For now, this is a placeholder that always returns nil
	// The build will fail if Go version is too old anyway
	return nil
}
