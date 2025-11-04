package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kousha/gometa/core"
)

// CompilerModule implements the Module interface for compilation pipeline
type CompilerModule struct {
	config   *CompilerConfig
	stamper  *VersionStamper
	executor *BuildExecutor
}

// New creates a new compiler module with default configuration
func New() *CompilerModule {
	return &CompilerModule{
		config: DefaultConfig(),
	}
}

// NewWithConfig creates a new compiler module with custom configuration
func NewWithConfig(config *CompilerConfig) *CompilerModule {
	return &CompilerModule{
		config: config,
	}
}

// Name returns the module name
func (m *CompilerModule) Name() string {
	return "compiler"
}

// DependsOn returns the module dependencies
func (m *CompilerModule) DependsOn() []string {
	return []string{"builder"} // Runs after builder validates packages
}

// Priority returns the module priority
func (m *CompilerModule) Priority() int {
	return core.PriorityCritical // Critical module
}

// Init initializes the compiler module
func (m *CompilerModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("Initializing compiler module",
		"targets", len(m.config.Targets),
		"main_packages", len(m.config.MainPackages),
		"output_dir", m.config.OutputDir)

	// Validate configuration
	if err := m.config.Validate(); err != nil {
		ctx.Logger.Error("Invalid compiler configuration", "error", err)
		return fmt.Errorf("compiler: invalid configuration: %w", err)
	}

	// Create output directory
	if err := os.MkdirAll(m.config.OutputDir, 0755); err != nil {
		return fmt.Errorf("compiler: failed to create output directory: %w", err)
	}

	// Initialize version stamper
	stamper, err := NewVersionStamper(m.config.Version)
	if err != nil {
		ctx.Logger.Warn("Failed to initialize version stamper", "error", err)
		// Continue anyway - version stamping is not critical
	}
	m.stamper = stamper

	// Initialize build executor
	timeout := time.Duration(m.config.Timeout) * time.Second
	m.executor = NewBuildExecutor(m.config.Verbose, timeout)

	ctx.Logger.Info("Compiler module initialized successfully",
		"version", m.config.Version,
		"parallel", m.config.Parallel)

	return nil
}

// Process executes the compilation pipeline
func (m *CompilerModule) Process(ctx *core.Context) error {
	start := time.Now()

	ctx.Logger.Info("Starting compilation pipeline", "module", m.Name())

	// Create result
	result := &CompilationResult{
		Success:   true,
		Binaries:  make([]*BinaryInfo, 0),
		Artifacts: make([]*Artifact, 0),
		Errors:    make([]*BuildError, 0),
		Warnings:  make([]*BuildWarning, 0),
	}

	// Check if builder module ran successfully
	builderSuccess, ok := ctx.Get("builder.successful")
	if !ok {
		ctx.Logger.Warn("Builder module did not run - proceeding anyway")
	} else if success, ok := builderSuccess.(bool); ok && !success {
		ctx.Logger.Warn("Builder module reported failures - proceeding with caution")
	}

	// Compile for each platform
	for _, target := range m.config.Targets {
		ctx.Logger.Info("Compiling for platform", "platform", target.String())

		binaries, err := m.compilePlatform(ctx, target)
		if err != nil {
			buildErr := &BuildError{
				Phase:    "compile",
				Platform: &target,
				Message:  err.Error(),
			}
			result.Errors = append(result.Errors, buildErr)

			if !m.config.ContinueOnError {
				result.Success = false
				result.Duration = time.Since(start)
				ctx.Set("compiler.result", result)
				return fmt.Errorf("compiler: compilation failed for %s: %w", target.String(), err)
			}

			ctx.Logger.Error("Compilation failed for platform",
				"platform", target.String(),
				"error", err,
				"continuing", m.config.ContinueOnError)
			continue
		}

		result.Binaries = append(result.Binaries, binaries...)
		result.Stats.SuccessfulBuilds++
	}

	// Calculate statistics
	result.Stats.TotalPackages = len(m.config.MainPackages) * len(m.config.Targets)
	result.Stats.FailedBuilds = result.Stats.TotalPackages - result.Stats.SuccessfulBuilds

	for _, binary := range result.Binaries {
		result.Stats.TotalSize += binary.Size
	}

	result.Duration = time.Since(start)
	result.Stats.BuildDuration = result.Duration

	// Store result in context
	ctx.Set("compiler.binaries", result.Binaries)
	ctx.Set("compiler.result", result)

	// Publish event
	ctx.EventBus.Publish("compiler.complete", "compiler", result)

	ctx.Logger.Info("Compilation pipeline completed",
		"duration", result.Duration,
		"successful_builds", result.Stats.SuccessfulBuilds,
		"failed_builds", result.Stats.FailedBuilds,
		"total_size", result.Stats.TotalSize)

	if len(result.Errors) > 0 && !m.config.ContinueOnError {
		result.Success = false
		return fmt.Errorf("compiler: compilation failed with %d errors", len(result.Errors))
	}

	return nil
}

// compilePlatform compiles all packages for a specific platform
func (m *CompilerModule) compilePlatform(ctx *core.Context, target PlatformTarget) ([]*BinaryInfo, error) {
	binaries := make([]*BinaryInfo, 0, len(m.config.MainPackages))

	for _, pkg := range m.config.MainPackages {
		binary, err := m.compilePackage(ctx, pkg, target)
		if err != nil {
			return nil, fmt.Errorf("failed to compile %s: %w", pkg, err)
		}
		binaries = append(binaries, binary)
	}

	return binaries, nil
}

// compilePackage compiles a single package for a platform
func (m *CompilerModule) compilePackage(ctx *core.Context, pkg string, target PlatformTarget) (*BinaryInfo, error) {
	// Determine output path
	baseName := filepath.Base(pkg)
	if baseName == "." || baseName == "" {
		baseName = "gometa"
	}

	outputName := target.FileName(baseName)
	outputPath := filepath.Join(m.config.OutputDir, outputName)

	// Prepare build command
	cmd := &BuildCommand{
		Package:    pkg,
		Output:     outputPath,
		BuildFlags: m.config.BuildFlags,
		LDFlags:    m.prepareLDFlags(target),
		Env:        m.prepareEnv(target),
		WorkDir:    "",  // Will use current directory
	}

	// Execute build
	output := m.executor.Execute(cmd)

	if !output.Success {
		ctx.Logger.Error("Build failed",
			"package", pkg,
			"platform", target.String(),
			"error", output.Error,
			"stderr", output.Stderr)
		return nil, output.Error
	}

	// Update binary info with platform
	if output.Binary != nil {
		output.Binary.Platform = target
	}

	ctx.Logger.Info("Successfully compiled package",
		"package", pkg,
		"platform", target.String(),
		"output", outputPath,
		"size", output.Binary.Size,
		"duration", output.Duration)

	return output.Binary, nil
}

// prepareLDFlags prepares linker flags for compilation
func (m *CompilerModule) prepareLDFlags(target PlatformTarget) []string {
	ldflags := make([]string, 0)

	// Add user-defined ldflags
	ldflags = append(ldflags, m.config.LDFlags...)

	// Add target-specific ldflags
	ldflags = append(ldflags, target.LDFlags...)

	// Add strip flags if requested
	if m.config.StripDebug {
		ldflags = append(ldflags, "-s", "-w")
	}

	// Add version stamping flags
	if m.stamper != nil {
		// Try to determine package path
		packagePath := "main" // Default
		if len(m.config.MainPackages) > 0 {
			packagePath = m.config.MainPackages[0]
		}
		versionFlags := m.stamper.GenerateLDFlags(packagePath)
		ldflags = append(ldflags, versionFlags...)
	}

	return ldflags
}

// prepareEnv prepares environment variables for compilation
func (m *CompilerModule) prepareEnv(target PlatformTarget) map[string]string {
	env := make(map[string]string)

	// Set GOOS and GOARCH
	env["GOOS"] = target.OS
	env["GOARCH"] = target.Arch

	// Set CGO_ENABLED
	if target.CGOEnabled {
		env["CGO_ENABLED"] = "1"
	} else {
		env["CGO_ENABLED"] = "0"
	}

	return env
}

// Shutdown cleans up the compiler module
func (m *CompilerModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Shutting down compiler module", "module", m.Name())
	return nil
}
