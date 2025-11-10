package builder

import (
	"os"
	"path/filepath"

	"github.com/kousha/gometa/errors"
)

// BuilderConfig contains configuration for the builder module
type BuilderConfig struct {
	// ValidationLevel specifies the level of validation to perform
	ValidationLevel ValidationLevel

	// BuildStrategy specifies how to build the code
	BuildStrategy BuildStrategy

	// OutputPath is the base path for build outputs
	OutputPath string

	// ArtifactDir is the directory where artifacts are stored
	ArtifactDir string

	// BuildTargets is the list of targets to build
	BuildTargets []BuildTarget

	// EnableCaching enables artifact caching
	EnableCaching bool

	// ContinueOnError continues building other targets if one fails
	ContinueOnError bool

	// CleanBefore removes existing build artifacts before building
	CleanBefore bool

	// Verbose enables verbose build output
	Verbose bool

	// GoFlags are additional flags to pass to go build
	GoFlags []string

	// VetFlags are additional flags to pass to go vet
	VetFlags []string

	// TestFlags are additional flags to pass to go test
	TestFlags []string

	// Timeout is the maximum time allowed for a single build operation
	Timeout int // seconds

	// Parallel is the maximum number of parallel build operations
	Parallel int

	// OutputBinary is the path to the output binary (NEW)
	OutputBinary string

	// MainPackagePath is the path to the main package (NEW)
	MainPackagePath string
}

// DefaultBuilderConfig returns a BuilderConfig with sensible defaults
func DefaultBuilderConfig() *BuilderConfig {
	return &BuilderConfig{
		ValidationLevel: ValidationVet,
		BuildStrategy:   StrategyPerTarget,
		OutputPath:      "build",
		ArtifactDir:     "artifacts",
		BuildTargets:    []BuildTarget{},
		EnableCaching:   true,
		ContinueOnError: true,
		CleanBefore:     false,
		Verbose:         false,
		GoFlags:         []string{},
		VetFlags:        []string{},
		TestFlags:       []string{"-v"},
		Timeout:         300, // 5 minutes
		Parallel:        4,
		OutputBinary:    "",
		MainPackagePath: ".",
	}
}

// Validate validates the builder configuration
func (c *BuilderConfig) Validate() error {
	// Validate output path
	if c.OutputPath == "" {
		return errors.NewInvalidInput("output path", "cannot be empty").
			WithModule("builder").
			WithOperation("Validate")
	}

	// Validate artifact directory
	if c.ArtifactDir == "" {
		return errors.NewInvalidInput("artifact directory", "cannot be empty").
			WithModule("builder").
			WithOperation("Validate")
	}

	// Validate validation level
	if c.ValidationLevel < ValidationNone || c.ValidationLevel > ValidationTest {
		return errors.NewInvalidInput("validation level", "out of valid range").
			WithContext("level", c.ValidationLevel).
			WithContext("min", ValidationNone).
			WithContext("max", ValidationTest).
			WithModule("builder").
			WithOperation("Validate")
	}

	// Validate build strategy
	if c.BuildStrategy < StrategyUnified || c.BuildStrategy > StrategyPerTarget {
		return errors.NewInvalidInput("build strategy", "out of valid range").
			WithContext("strategy", c.BuildStrategy).
			WithContext("min", StrategyUnified).
			WithContext("max", StrategyPerTarget).
			WithModule("builder").
			WithOperation("Validate")
	}

	// Validate timeout
	if c.Timeout <= 0 {
		return errors.NewInvalidInput("timeout", "must be greater than 0").
			WithContext("timeout", c.Timeout).
			WithModule("builder").
			WithOperation("Validate")
	}

	// Validate parallel count
	if c.Parallel <= 0 {
		return errors.NewInvalidInput("parallel count", "must be greater than 0").
			WithContext("parallel", c.Parallel).
			WithModule("builder").
			WithOperation("Validate")
	}

	// Validate build targets
	for i, target := range c.BuildTargets {
		if err := c.validateTarget(&target); err != nil {
			return errors.WrapInternal(err, "invalid build target").
				WithContext("target_index", i).
				WithContext("target_name", target.Name).
				WithModule("builder").
				WithOperation("Validate")
		}
	}

	return nil
}

// validateTarget validates a single build target
func (c *BuilderConfig) validateTarget(target *BuildTarget) error {
	if target.Name == "" {
		return errors.NewInvalidInput("target name", "cannot be empty").
			WithModule("builder").
			WithOperation("validateTarget")
	}

	if target.Path == "" {
		return errors.NewInvalidInput("target path", "cannot be empty").
			WithContext("target_name", target.Name).
			WithModule("builder").
			WithOperation("validateTarget")
	}

	if target.Package == "" {
		return errors.NewInvalidInput("target package", "cannot be empty").
			WithContext("target_name", target.Name).
			WithModule("builder").
			WithOperation("validateTarget")
	}

	return nil
}

// GetArtifactPath returns the full path for artifacts
func (c *BuilderConfig) GetArtifactPath() string {
	if filepath.IsAbs(c.ArtifactDir) {
		return c.ArtifactDir
	}
	return filepath.Join(c.OutputPath, c.ArtifactDir)
}

// GetBuildPath returns the full path for build outputs
func (c *BuilderConfig) GetBuildPath() string {
	return c.OutputPath
}

// GetTargetPath returns the full path for a specific target
func (c *BuilderConfig) GetTargetPath(targetName string) string {
	for _, target := range c.BuildTargets {
		if target.Name == targetName {
			if filepath.IsAbs(target.Path) {
				return target.Path
			}
			return filepath.Join(c.OutputPath, target.Path)
		}
	}
	return ""
}

// IsTargetEnabled checks if a target is enabled
func (c *BuilderConfig) IsTargetEnabled(targetName string) bool {
	for _, target := range c.BuildTargets {
		if target.Name == targetName {
			return target.Enabled
		}
	}
	return false
}

// GetEnabledTargets returns all enabled build targets
func (c *BuilderConfig) GetEnabledTargets() []BuildTarget {
	enabled := []BuildTarget{}
	for _, target := range c.BuildTargets {
		if target.Enabled {
			enabled = append(enabled, target)
		}
	}
	return enabled
}

// AddTarget adds a new build target
func (c *BuilderConfig) AddTarget(name, path, pkg string, enabled bool) {
	c.BuildTargets = append(c.BuildTargets, BuildTarget{
		Name:    name,
		Path:    path,
		Package: pkg,
		Enabled: enabled,
	})
}

// RemoveTarget removes a build target by name
func (c *BuilderConfig) RemoveTarget(name string) {
	filtered := []BuildTarget{}
	for _, target := range c.BuildTargets {
		if target.Name != name {
			filtered = append(filtered, target)
		}
	}
	c.BuildTargets = filtered
}

// EnableTarget enables a build target by name
func (c *BuilderConfig) EnableTarget(name string) error {
	for i := range c.BuildTargets {
		if c.BuildTargets[i].Name == name {
			c.BuildTargets[i].Enabled = true
			return nil
		}
	}
	return errors.NewNotFound("build target", name).
		WithModule("builder").
		WithOperation("EnableTarget")
}

// DisableTarget disables a build target by name
func (c *BuilderConfig) DisableTarget(name string) error {
	for i := range c.BuildTargets {
		if c.BuildTargets[i].Name == name {
			c.BuildTargets[i].Enabled = false
			return nil
		}
	}
	return errors.NewNotFound("build target", name).
		WithModule("builder").
		WithOperation("DisableTarget")
}

// EnsureDirectories creates necessary directories if they don't exist
func (c *BuilderConfig) EnsureDirectories() error {
	// Create output directory
	if err := os.MkdirAll(c.OutputPath, 0755); err != nil {
		return errors.WrapFileSystem(err, "create directory", c.OutputPath).
			WithModule("builder").
			WithOperation("EnsureDirectories")
	}

	// Create artifact directory
	artifactPath := c.GetArtifactPath()
	if err := os.MkdirAll(artifactPath, 0755); err != nil {
		return errors.WrapFileSystem(err, "create directory", artifactPath).
			WithContext("directory_type", "artifact").
			WithModule("builder").
			WithOperation("EnsureDirectories")
	}

	// Create target directories
	for _, target := range c.BuildTargets {
		if !target.Enabled {
			continue
		}

		targetPath := c.GetTargetPath(target.Name)
		if targetPath == "" {
			continue
		}

		if err := os.MkdirAll(targetPath, 0755); err != nil {
			return errors.WrapFileSystem(err, "create directory", targetPath).
				WithContext("directory_type", "target").
				WithContext("target_name", target.Name).
				WithModule("builder").
				WithOperation("EnsureDirectories")
		}
	}

	return nil
}

// CleanArtifacts removes all artifacts from the artifact directory
func (c *BuilderConfig) CleanArtifacts() error {
	artifactPath := c.GetArtifactPath()

	// Check if directory exists
	if _, err := os.Stat(artifactPath); os.IsNotExist(err) {
		return nil // Nothing to clean
	}

	// Remove all contents
	entries, err := os.ReadDir(artifactPath)
	if err != nil {
		return errors.WrapFileSystem(err, "read directory", artifactPath).
			WithContext("directory_type", "artifact").
			WithModule("builder").
			WithOperation("CleanArtifacts")
	}

	for _, entry := range entries {
		path := filepath.Join(artifactPath, entry.Name())
		if err := os.RemoveAll(path); err != nil {
			return errors.WrapFileSystem(err, "remove", path).
				WithContext("directory_type", "artifact").
				WithModule("builder").
				WithOperation("CleanArtifacts")
		}
	}

	return nil
}

// CleanBuildOutputs removes all build outputs from the output directory
func (c *BuilderConfig) CleanBuildOutputs() error {
	// Check if directory exists
	if _, err := os.Stat(c.OutputPath); os.IsNotExist(err) {
		return nil // Nothing to clean
	}

	// Remove all contents except artifact directory
	entries, err := os.ReadDir(c.OutputPath)
	if err != nil {
		return errors.WrapFileSystem(err, "read directory", c.OutputPath).
			WithContext("directory_type", "output").
			WithModule("builder").
			WithOperation("CleanBuildOutputs")
	}

	artifactDirName := filepath.Base(c.ArtifactDir)

	for _, entry := range entries {
		// Skip artifact directory
		if entry.Name() == artifactDirName {
			continue
		}

		path := filepath.Join(c.OutputPath, entry.Name())
		if err := os.RemoveAll(path); err != nil {
			return errors.WrapFileSystem(err, "remove", path).
				WithContext("directory_type", "output").
				WithModule("builder").
				WithOperation("CleanBuildOutputs")
		}
	}

	return nil
}

// Clone creates a deep copy of the configuration
func (c *BuilderConfig) Clone() *BuilderConfig {
	clone := &BuilderConfig{
		ValidationLevel: c.ValidationLevel,
		BuildStrategy:   c.BuildStrategy,
		OutputPath:      c.OutputPath,
		ArtifactDir:     c.ArtifactDir,
		EnableCaching:   c.EnableCaching,
		ContinueOnError: c.ContinueOnError,
		CleanBefore:     c.CleanBefore,
		Verbose:         c.Verbose,
		Timeout:         c.Timeout,
		Parallel:        c.Parallel,
		OutputBinary:    c.OutputBinary,
		MainPackagePath: c.MainPackagePath,
		BuildTargets:    make([]BuildTarget, len(c.BuildTargets)),
		GoFlags:         make([]string, len(c.GoFlags)),
		VetFlags:        make([]string, len(c.VetFlags)),
		TestFlags:       make([]string, len(c.TestFlags)),
	}

	copy(clone.BuildTargets, c.BuildTargets)
	copy(clone.GoFlags, c.GoFlags)
	copy(clone.VetFlags, c.VetFlags)
	copy(clone.TestFlags, c.TestFlags)

	return clone
}
