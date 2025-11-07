package core

import "github.com/kousha/gometa/internal/version"

// Version information constants (aliases for backward compatibility)
const (
	Version      = version.Version
	VersionMajor = version.VersionMajor
	VersionMinor = version.VersionMinor
	VersionPatch = version.VersionPatch
)

// Build-time variables (aliased from internal/version)
var (
	GitCommit = &version.GitCommit
	BuildDate = &version.BuildDate
)

// FullVersion returns the complete version string with build information.
// This is a convenience wrapper around internal/version.FullVersion.
func FullVersion() string {
	return version.FullVersion()
}

// ShortVersion returns the semantic version only.
// This is a convenience wrapper around internal/version.ShortVersion.
func ShortVersion() string {
	return version.ShortVersion()
}

// ValidateMinGoVersion checks if the runtime Go version meets minimum requirements.
// This is a convenience wrapper around internal/version.ValidateMinGoVersion.
func ValidateMinGoVersion() error {
	return version.ValidateMinGoVersion()
}
