package compiler

import (
	"time"
)

// PackageFormat represents the artifact packaging format
type PackageFormat int

const (
	// FormatTarGz creates tar.gz archives
	FormatTarGz PackageFormat = iota
	// FormatZip creates zip archives
	FormatZip
	// FormatRaw keeps binaries without archiving
	FormatRaw
	// FormatDeb creates Debian packages (future)
	FormatDeb
	// FormatRPM creates RPM packages (future)
	FormatRPM
)

// String returns the string representation of PackageFormat
func (f PackageFormat) String() string {
	switch f {
	case FormatTarGz:
		return "tar.gz"
	case FormatZip:
		return "zip"
	case FormatRaw:
		return "raw"
	case FormatDeb:
		return "deb"
	case FormatRPM:
		return "rpm"
	default:
		return "unknown"
	}
}

// PlatformTarget represents a compilation target platform
type PlatformTarget struct {
	// OS is the target operating system (linux, darwin, windows)
	OS string
	// Arch is the target architecture (amd64, arm64, 386, arm)
	Arch string
	// CGOEnabled indicates whether CGO is enabled for this target
	CGOEnabled bool
	// BuildTags are the build tags to use
	BuildTags []string
	// LDFlags are linker flags to apply
	LDFlags []string
	// OutputName is the output binary name (optional, auto-generated if empty)
	OutputName string
}

// String returns a human-readable representation of the platform target
func (p PlatformTarget) String() string {
	return p.OS + "/" + p.Arch
}

// FileName returns the output filename for this platform
func (p PlatformTarget) FileName(baseName string) string {
	if p.OutputName != "" {
		return p.OutputName
	}

	name := baseName + "-" + p.OS + "-" + p.Arch
	if p.OS == "windows" {
		name += ".exe"
	}
	return name
}

// BinaryInfo contains information about a compiled binary
type BinaryInfo struct {
	// Name is the binary name
	Name string
	// Path is the absolute path to the binary
	Path string
	// Size is the file size in bytes
	Size int64
	// Platform is the target platform
	Platform PlatformTarget
	// Stripped indicates if debug symbols were stripped
	Stripped bool
	// Compressed indicates if the binary was compressed
	Compressed bool
	// Checksum is the SHA256 checksum
	Checksum string
	// BuildTime is when the binary was built
	BuildTime time.Time
}

// Artifact represents a packaged build artifact
type Artifact struct {
	// Name is the artifact name
	Name string
	// Path is the absolute path to the artifact
	Path string
	// Size is the file size in bytes
	Size int64
	// Checksum is the SHA256 checksum
	Checksum string
	// Platform is the target platform
	Platform PlatformTarget
	// Version is the version string
	Version string
	// Format is the package format
	Format PackageFormat
	// CreatedAt is when the artifact was created
	CreatedAt time.Time
	// Binary is the binary info included in this artifact
	Binary *BinaryInfo
}

// VersionInfo contains version information embedded in binaries
type VersionInfo struct {
	// Version is the semantic version (e.g., "1.0.0")
	Version string
	// Commit is the git commit hash
	Commit string
	// BuildDate is when the binary was built
	BuildDate time.Time
	// BuildHost is the hostname where the build occurred
	BuildHost string
	// GoVersion is the Go version used to build
	GoVersion string
}

// PackageNode represents a Go package in the dependency graph
type PackageNode struct {
	// ImportPath is the package import path (primary identifier)
	ImportPath string
	// Name is the package name
	Name string
	// Path is the import path (alias for ImportPath)
	Path string
	// Package contains the full package information
	Package *PackageInfo
	// Dependencies are the package dependencies (packages this depends on)
	Dependencies []string
	// Dependents are packages that depend on this package
	Dependents []string
	// Level is the dependency level (0 = no deps, higher = more nested)
	Level int
	// BuildOrder is the topological order for building
	BuildOrder int
	// IsMain indicates if this is a main package
	IsMain bool
}

// DependencyGraph represents the package dependency graph
type DependencyGraph struct {
	// Nodes maps package paths to nodes
	Nodes map[string]*PackageNode
	// Edges maps packages to their dependencies
	Edges map[string][]string
}

// BuildCommand represents a build command to execute
type BuildCommand struct {
	// Package is the package to build
	Package string
	// Output is the output binary path
	Output string
	// LDFlags are linker flags
	LDFlags []string
	// BuildFlags are additional build flags
	BuildFlags []string
	// Env contains environment variables (GOOS, GOARCH, CGO_ENABLED, etc.)
	Env map[string]string
	// WorkDir is the working directory
	WorkDir string
}

// BuildOutput represents the output of a build command
type BuildOutput struct {
	// Success indicates if the build succeeded
	Success bool
	// Binary contains info about the compiled binary
	Binary *BinaryInfo
	// Stdout is the standard output
	Stdout string
	// Stderr is the standard error output
	Stderr string
	// Duration is how long the build took
	Duration time.Duration
	// Error is the error if the build failed
	Error error
}

// BuildError represents a compilation error
type BuildError struct {
	// Phase is the build phase where the error occurred
	Phase string
	// Platform is the target platform (may be nil for non-platform errors)
	Platform *PlatformTarget
	// Package is the package being built
	Package string
	// Message is the error message
	Message string
	// Output is the full compiler output
	Output string
}

// Error implements the error interface
func (e *BuildError) Error() string {
	if e.Platform != nil {
		return e.Phase + " failed for " + e.Platform.String() + ": " + e.Message
	}
	return e.Phase + " failed: " + e.Message
}

// BuildWarning represents a compilation warning
type BuildWarning struct {
	// Package is the package that generated the warning
	Package string
	// Message is the warning message
	Message string
}

// CompilationStats contains compilation statistics
type CompilationStats struct {
	// TotalPackages is the total number of packages
	TotalPackages int
	// SuccessfulBuilds is the number of successful builds
	SuccessfulBuilds int
	// FailedBuilds is the number of failed builds
	FailedBuilds int
	// TotalSize is the total size of all binaries in bytes
	TotalSize int64
	// BuildDuration is the total build time
	BuildDuration time.Duration
	// PackagingDuration is the time spent packaging
	PackagingDuration time.Duration
}

// CompilationResult represents the result of a compilation
type CompilationResult struct {
	// Success indicates if compilation succeeded overall
	Success bool
	// Binaries are the compiled binaries
	Binaries []*BinaryInfo
	// Artifacts are the packaged artifacts
	Artifacts []*Artifact
	// Errors are compilation errors
	Errors []*BuildError
	// Warnings are compilation warnings
	Warnings []*BuildWarning
	// Stats contains compilation statistics
	Stats CompilationStats
	// Duration is the total compilation duration
	Duration time.Duration
}

// CacheEntry represents a build cache entry
type CacheEntry struct {
	// Package is the package path
	Package string
	// Hash is the content hash
	Hash string
	// BinaryPath is the path to the cached binary
	BinaryPath string
	// Timestamp is when this entry was created
	Timestamp time.Time
}
