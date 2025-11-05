package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// CompilerConfig holds the compilation pipeline configuration
type CompilerConfig struct {
	// Targets are the platform targets to build for
	Targets []PlatformTarget

	// MainPackages are the main packages to compile (e.g., "./cmd/gometa")
	MainPackages []string

	// OutputDir is where to place compiled binaries
	OutputDir string

	// Version is the version string to embed
	Version string

	// BuildFlags are additional flags passed to go build
	BuildFlags []string

	// LDFlags are linker flags passed to -ldflags
	LDFlags []string

	// BuildTags are build tags to apply
	BuildTags []string

	// CGOEnabled indicates if CGO is enabled by default
	CGOEnabled bool

	// Parallel is the number of parallel builds (0 = number of CPUs)
	Parallel int

	// Incremental enables incremental builds using the build cache
	Incremental bool

	// CacheDir is the build cache directory
	CacheDir string

	// PackageFormat is the artifact packaging format
	PackageFormat PackageFormat

	// GenerateChecksum indicates if SHA256 checksums should be generated
	GenerateChecksum bool

	// CreateManifest indicates if a manifest file should be created
	CreateManifest bool

	// StripDebug strips debug symbols from binaries
	StripDebug bool

	// Compress compresses binaries (UPX - future feature)
	Compress bool

	// Timeout is the build timeout in seconds (0 = no timeout)
	Timeout int

	// Verbose enables verbose output
	Verbose bool

	// ContinueOnError continues building other targets even if one fails
	ContinueOnError bool
}

// DefaultConfig returns the default compiler configuration
func DefaultConfig() *CompilerConfig {
	return &CompilerConfig{
		Targets: []PlatformTarget{
			{
				OS:   runtime.GOOS,
				Arch: runtime.GOARCH,
			},
		},
		MainPackages:     []string{"."},
		OutputDir:        "dist",
		Version:          "dev",
		BuildFlags:       []string{"-trimpath"},
		LDFlags:          []string{},
		BuildTags:        []string{},
		CGOEnabled:       false,
		Parallel:         runtime.NumCPU(),
		Incremental:      true,
		CacheDir:         filepath.Join(os.TempDir(), "gometa-build-cache"),
		PackageFormat:    FormatTarGz,
		GenerateChecksum: true,
		CreateManifest:   true,
		StripDebug:       false,
		Compress:         false,
		Timeout:          600, // 10 minutes
		Verbose:          false,
		ContinueOnError:  true,
	}
}

// Validate validates the configuration
func (c *CompilerConfig) Validate() error {
	if len(c.Targets) == 0 {
		return fmt.Errorf("at least one target platform must be specified")
	}

	if len(c.MainPackages) == 0 {
		return fmt.Errorf("at least one main package must be specified")
	}

	if c.OutputDir == "" {
		return fmt.Errorf("output directory must be specified")
	}

	// Validate each target
	for i, target := range c.Targets {
		if err := c.validateTarget(target); err != nil {
			return fmt.Errorf("invalid target %d (%s): %w", i, target.String(), err)
		}
	}

	// Validate parallel count
	if c.Parallel < 0 {
		return fmt.Errorf("parallel count cannot be negative")
	}
	if c.Parallel == 0 {
		c.Parallel = runtime.NumCPU()
	}

	// Validate timeout
	if c.Timeout < 0 {
		return fmt.Errorf("timeout cannot be negative")
	}

	return nil
}

// validateTarget validates a platform target
func (c *CompilerConfig) validateTarget(target PlatformTarget) error {
	validOS := map[string]bool{
		"linux":   true,
		"darwin":  true,
		"windows": true,
		"freebsd": true,
		"openbsd": true,
		"netbsd":  true,
		"android": true,
		"ios":     true,
	}

	validArch := map[string]bool{
		"amd64":    true,
		"386":      true,
		"arm":      true,
		"arm64":    true,
		"ppc64":    true,
		"ppc64le":  true,
		"mips":     true,
		"mipsle":   true,
		"mips64":   true,
		"mips64le": true,
		"s390x":    true,
		"riscv64":  true,
	}

	if !validOS[target.OS] {
		return fmt.Errorf("unsupported OS: %s", target.OS)
	}

	if !validArch[target.Arch] {
		return fmt.Errorf("unsupported architecture: %s", target.Arch)
	}

	return nil
}

// AddTarget adds a platform target to the configuration
func (c *CompilerConfig) AddTarget(os, arch string) {
	c.Targets = append(c.Targets, PlatformTarget{
		OS:   os,
		Arch: arch,
	})
}

// AddTargetWithName adds a platform target with a custom output name
func (c *CompilerConfig) AddTargetWithName(os, arch, outputName string) {
	c.Targets = append(c.Targets, PlatformTarget{
		OS:         os,
		Arch:       arch,
		OutputName: outputName,
	})
}

// SetVersion sets the version string
func (c *CompilerConfig) SetVersion(version string) {
	c.Version = version
}

// AddBuildFlag adds a build flag
func (c *CompilerConfig) AddBuildFlag(flag string) {
	c.BuildFlags = append(c.BuildFlags, flag)
}

// AddLDFlag adds a linker flag
func (c *CompilerConfig) AddLDFlag(flag string) {
	c.LDFlags = append(c.LDFlags, flag)
}

// AddBuildTag adds a build tag
func (c *CompilerConfig) AddBuildTag(tag string) {
	c.BuildTags = append(c.BuildTags, tag)
}
