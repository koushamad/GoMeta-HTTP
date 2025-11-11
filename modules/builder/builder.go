package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/errors"
	"github.com/kousha/gometa/internal/observability"
)

// Builder module handles compilation validation and artifact management for generated Go code
type Builder struct {
	*core.BaseModule
	// config holds the builder configuration
	config *BuilderConfig
	// compiler compiles Go code
	compiler Compiler
	// validator validates Go code
	validator Validator
	// artifactManager manages build artifacts
	artifactManager ArtifactManager
	// collector collects build results
	collector *ResultCollector
	// metrics collects performance metrics
	metrics *observability.MetricsCollector
}

// New creates a new Builder module with default configuration
func New() *Builder {
	return &Builder{
		BaseModule: core.NewBaseModule("builder").
			WithDependencies("generator").
			WithPriority(core.PriorityCritical),
		config:    DefaultBuilderConfig(),
		collector: NewResultCollector(),
	}
}

// NewWithConfig creates a new Builder module with custom configuration
func NewWithConfig(config *BuilderConfig) *Builder {
	return &Builder{
		BaseModule: core.NewBaseModule("builder").
			WithDependencies("generator").
			WithPriority(core.PriorityCritical),
		config:    config,
		collector: NewResultCollector(),
	}
}

// Init initializes the builder module
func (b *Builder) Init(ctx *core.Context) error {
	startTime := time.Now()
	defer func() {
		if b.metrics != nil {
			b.metrics.RecordHistogram("module.init.duration_ms", float64(time.Since(startTime).Milliseconds()))
			b.metrics.SetLabels("module.init.duration_ms", map[string]string{"module": b.Name()})
		}
	}()

	// Get metrics collector from context
	if metricsRaw, ok := ctx.Get("metrics.collector"); ok {
		if metrics, ok := metricsRaw.(*observability.MetricsCollector); ok {
			b.metrics = metrics
		}
	}

	// Load config from context if available
	if builderCfg, ok := ctx.Config.Modules.Builder.Config["output_binary"].(string); ok {
		b.config.OutputBinary = builderCfg
	}
	if mainPkg, ok := ctx.Config.Modules.Builder.Config["main_package_path"].(string); ok {
		b.config.MainPackagePath = mainPkg
	}

	ctx.Logger.Info("Initializing builder module",
		"module", "builder",
		"validation_level", b.config.ValidationLevel.String(),
		"build_strategy", b.config.BuildStrategy.String(),
		"output_path", b.config.OutputPath,
		"output_binary", b.config.OutputBinary)

	// Validate configuration
	if err := b.config.Validate(); err != nil {
		ctx.Logger.Error("Invalid builder configuration", "error", err)
		return errors.WrapInvalidConfig(err, "failed to validate builder configuration").
			WithModule("builder").
			WithOperation("Init")
	}

	// Ensure directories exist
	if err := b.config.EnsureDirectories(); err != nil {
		ctx.Logger.Error("Failed to create directories", "error", err)
		return errors.WrapInternal(err, "failed to create builder directories").
			WithModule("builder").
			WithOperation("Init")
	}

	// Clean artifacts if requested
	if b.config.CleanBefore {
		ctx.Logger.Info("Cleaning previous build artifacts")
		if err := b.config.CleanArtifacts(); err != nil {
			ctx.Logger.Warn("Failed to clean artifacts", "error", err)
		}
		if err := b.config.CleanBuildOutputs(); err != nil {
			ctx.Logger.Warn("Failed to clean build outputs", "error", err)
		}
	}

	// Initialize compiler
	compiler, err := NewGoCompiler(b.config.GoFlags, b.config.Verbose)
	if err != nil {
		ctx.Logger.Error("Failed to initialize compiler", "error", err)
		return errors.WrapInternal(err, "failed to initialize Go compiler").
			WithModule("builder").
			WithOperation("Init")
	}
	b.compiler = compiler

	// Log Go version
	goVersion, err := compiler.GetVersion()
	if err != nil {
		ctx.Logger.Warn("Failed to get Go version", "error", err)
	} else {
		ctx.Logger.Info("Using Go compiler", "version", goVersion)
	}

	// Initialize validator
	validator, err := NewGoValidator(b.config.VetFlags, b.config.TestFlags, b.config.Verbose)
	if err != nil {
		ctx.Logger.Error("Failed to initialize validator", "error", err)
		return errors.WrapInternal(err, "failed to initialize Go validator").
			WithModule("builder").
			WithOperation("Init")
	}
	b.validator = validator

	// Initialize artifact manager
	artifactManager, err := NewFileArtifactManager(b.config.GetArtifactPath(), b.config.EnableCaching)
	if err != nil {
		ctx.Logger.Error("Failed to initialize artifact manager", "error", err)
		return errors.WrapInternal(err, "failed to initialize artifact manager").
			WithContext("artifact_path", b.config.GetArtifactPath()).
			WithModule("builder").
			WithOperation("Init")
	}
	b.artifactManager = artifactManager

	// Store config in context for other modules
	ctx.Set("builder.config", b.config)

	ctx.Logger.Info("Builder module initialized successfully",
		"targets", len(b.config.GetEnabledTargets()))

	return nil
}

// Process executes the builder module's main functionality
func (b *Builder) Process(ctx *core.Context) error {
	startTime := time.Now()
	var processingErr error

	defer func() {
		duration := time.Since(startTime)
		if b.metrics != nil {
			b.metrics.RecordHistogram("module.process.duration_ms", float64(duration.Milliseconds()))
			b.metrics.SetLabels("module.process.duration_ms", map[string]string{"module": b.Name()})
			b.metrics.IncrementCounter("module.executions.total", 1)
			b.metrics.SetLabels("module.executions.total", map[string]string{"module": b.Name()})

			if processingErr != nil {
				b.metrics.IncrementCounter("module.failure.total", 1)
				b.metrics.SetLabels("module.failure.total", map[string]string{"module": b.Name()})
			} else {
				b.metrics.IncrementCounter("module.success.total", 1)
				b.metrics.SetLabels("module.success.total", map[string]string{"module": b.Name()})
			}
		}
	}()

	ctx.Logger.Info("Starting build process",
		"module", "builder",
		"strategy", b.config.BuildStrategy.String(),
		"validation_level", b.config.ValidationLevel.String())

	// Publish before.build event
	ctx.EventBus.Publish("before.build", b.Name(), map[string]interface{}{
		"strategy":         b.config.BuildStrategy.String(),
		"validation_level": b.config.ValidationLevel.String(),
		"targets":          b.config.GetEnabledTargets(),
	})

	// Get generated code paths from generator
	successfulResults, ok := ctx.Get("generator.successful")
	if !ok {
		ctx.Logger.Warn("No successful generation results found in context")
		// Not an error - might be running builder independently
	}

	var buildResults []*BuildResult

	// Execute build based on strategy
	switch b.config.BuildStrategy {
	case StrategyUnified:
		buildResults = b.buildUnified(ctx)
	case StrategyPerTarget:
		buildResults = b.buildPerTarget(ctx)
	default:
		err := errors.NewInvalidInput("build strategy", "unknown build strategy").
			WithContext("strategy", b.config.BuildStrategy.String()).
			WithModule("builder").
			WithOperation("Process")
		ctx.Logger.Error("Invalid build strategy", "error", err)
		processingErr = err
		return err
	}

	// Collect results
	b.collector.AddAll(buildResults)

	// Run go mod tidy once before building any executables
	ctx.Logger.Info("Resolving dependencies with go mod tidy")
	if err := b.compiler.RunModTidy(); err != nil {
		ctx.Logger.Warn("go mod tidy failed, some dependencies may not be resolved", "error", err)
		ctx.Logger.Info("Tip: You may need to run 'go mod tidy' manually to fix dependency issues")
	} else {
		ctx.Logger.Info("Dependencies resolved successfully")

		// Download dependencies to ensure they're cached
		ctx.Logger.Info("Downloading dependencies with go mod download")
		if err := b.compiler.RunModDownload(); err != nil {
			ctx.Logger.Warn("go mod download failed, but continuing with build", "error", err)
		} else {
			ctx.Logger.Info("Dependencies downloaded successfully")
		}
	}

	// Build all applications defined in config
	if ctx.Config != nil && len(ctx.Config.Apps) > 0 {
		ctx.Logger.Info("Building applications", "count", len(ctx.Config.Apps))
		for _, app := range ctx.Config.Apps {
			appResult := b.buildApplication(ctx, app.Name)
			buildResults = append(buildResults, appResult)
			b.collector.Add(appResult)
		}
	} else if b.config.OutputBinary != "" {
		// Fallback: Build single binary if no apps defined but OutputBinary is configured
		ctx.Logger.Info("No applications defined, building single binary")
		appResult := b.buildSingleBinary(ctx, b.config.OutputBinary, b.config.MainPackagePath)
		buildResults = append(buildResults, appResult)
		b.collector.Add(appResult)
	}

	endTime := time.Now()
	duration := endTime.Sub(startTime)

	// Create build report
	report := NewBuildReport(buildResults, startTime, endTime)

	// Store results in context
	ctx.Set("builder.results", buildResults)
	ctx.Set("builder.successful", b.collector.GetSuccessful())
	ctx.Set("builder.failed", b.collector.GetFailed())
	ctx.Set("builder.stats", b.collector.GetStats())
	ctx.Set("builder.report", report)
	ctx.Set("builder.duration", duration)

	// Log summary
	stats := b.collector.GetStats()
	ctx.Logger.Info("Build process completed",
		"total_builds", b.collector.Count(),
		"successful", stats.SuccessfulBuilds,
		"failed", stats.FailedBuilds,
		"compile_errors", stats.TotalCompileErrors,
		"vet_issues", stats.TotalVetIssues,
		"test_failures", stats.TotalTestFailures,
		"duration", duration,
		"success_rate", fmt.Sprintf("%.1f%%", stats.SuccessRate()))

	// Record builder-specific metrics
	if b.metrics != nil {
		b.metrics.IncrementCounter("builder.builds.executed", int64(b.collector.Count()))
		b.metrics.IncrementCounter("builder.builds.successful", int64(stats.SuccessfulBuilds))
		b.metrics.IncrementCounter("builder.builds.failed", int64(stats.FailedBuilds))
		b.metrics.IncrementCounter("builder.compile_errors.total", int64(stats.TotalCompileErrors))
		b.metrics.IncrementCounter("builder.vet_issues.total", int64(stats.TotalVetIssues))
		b.metrics.SetGauge("builder.success_rate", stats.SuccessRate())
		b.metrics.RecordHistogram("builder.compilation.duration_ms", float64(duration.Milliseconds()))
	}

	// Publish after.build event
	ctx.EventBus.Publish("after.build", b.Name(), map[string]interface{}{
		"total_builds":   b.collector.Count(),
		"successful":     stats.SuccessfulBuilds,
		"failed":         stats.FailedBuilds,
		"compile_errors": stats.TotalCompileErrors,
		"vet_issues":     stats.TotalVetIssues,
		"test_failures":  stats.TotalTestFailures,
		"duration":       duration,
		"success_rate":   stats.SuccessRate(),
	})

	// Publish completion event
	if b.collector.HasErrors() {
		ctx.EventBus.Publish("build.failed", b.Name(), map[string]interface{}{
			"failed_count": stats.FailedBuilds,
			"errors":       report.ErrorSummary(),
		})

		ctx.Logger.Error("Build failed with errors",
			"failed_count", stats.FailedBuilds,
			"error_summary", report.ErrorSummary())

		// Don't return error if ContinueOnError is true
		if !b.config.ContinueOnError {
			return errors.NewInternal("build failed with errors").
				WithContext("failed_builds", stats.FailedBuilds).
				WithContext("total_builds", b.collector.Count()).
				WithModule("builder").
				WithOperation("Process")
		}
	} else {
		ctx.EventBus.Publish("build.complete", b.Name(), map[string]interface{}{
			"results": buildResults,
			"report":  report,
		})
	}

	// Log detailed summary if there were failures
	if report.HasFailures() {
		ctx.Logger.Warn("Build completed with failures",
			"summary", report.DetailedSummary())
	}

	// Use successfulResults variable to avoid unused warning
	_ = successfulResults

	return nil
}

// buildUnified builds all code as a unified package
func (b *Builder) buildUnified(ctx *core.Context) []*BuildResult {
	ctx.Logger.Info("Building unified package", "output_path", b.config.OutputPath)

	startTime := time.Now()

	// Compile the entire output directory
	validationResult, err := b.compiler.Compile(b.config.OutputPath)
	if err != nil {
		ctx.Logger.Error("Compilation failed", "error", err)
		return []*BuildResult{NewBuildError("unified", err, time.Since(startTime))}
	}

	// Check for compile errors
	if !validationResult.Success || len(validationResult.CompileErrors) > 0 {
		ctx.Logger.Error("Compilation errors found",
			"error_count", len(validationResult.CompileErrors))
		return []*BuildResult{NewBuildResult("unified", "", validationResult, time.Since(startTime))}
	}

	ctx.Logger.Info("Compilation successful")

	// Run validation if configured
	if b.config.ValidationLevel > ValidationSyntax {
		ctx.Logger.Info("Running validation", "level", b.config.ValidationLevel.String())

		additionalValidation, err := b.validator.Validate(b.config.OutputPath, b.config.ValidationLevel)
		if err != nil {
			ctx.Logger.Error("Validation failed", "error", err)
			return []*BuildResult{NewBuildError("unified", err, time.Since(startTime))}
		}

		// Merge validation results
		validationResult.VetIssues = append(validationResult.VetIssues, additionalValidation.VetIssues...)
		validationResult.TestFailures = append(validationResult.TestFailures, additionalValidation.TestFailures...)
		validationResult.Success = validationResult.Success && additionalValidation.Success

		if !additionalValidation.Success {
			ctx.Logger.Warn("Validation issues found",
				"vet_issues", len(additionalValidation.VetIssues),
				"test_failures", len(additionalValidation.TestFailures))
		}
	}

	// Store artifact if caching is enabled and build was successful
	if b.config.EnableCaching && validationResult.Success {
		ctx.Logger.Info("Storing build artifact")

		metadata := &ArtifactMetadata{
			Target:          "unified",
			Version:         time.Now().Format("20060102_150405"),
			Timestamp:       time.Now(),
			BuildDuration:   time.Since(startTime),
			ValidationLevel: b.config.ValidationLevel,
			Extra:           make(map[string]interface{}),
		}

		// Note: In unified mode, we don't have a single binary artifact
		// This is more for metadata tracking
		metadataPath := filepath.Join(b.config.GetArtifactPath(), "unified_metadata.json")
		if err := b.artifactManager.Store(metadataPath, metadata); err != nil {
			ctx.Logger.Warn("Failed to store artifact metadata", "error", err)
		}
	}

	result := NewBuildResult("unified", b.config.OutputPath, validationResult, time.Since(startTime))
	return []*BuildResult{result}
}

// buildPerTarget builds each target separately
func (b *Builder) buildPerTarget(ctx *core.Context) []*BuildResult {
	ctx.Logger.Info("Building targets separately", "target_count", len(b.config.GetEnabledTargets()))

	enabledTargets := b.config.GetEnabledTargets()
	results := make([]*BuildResult, 0, len(enabledTargets))

	for _, target := range enabledTargets {
		ctx.Logger.Info("Building target", "target", target.Name, "path", target.Path)

		result := b.buildTarget(ctx, target)
		results = append(results, result)

		// Stop if error and ContinueOnError is false
		if !result.Success && !b.config.ContinueOnError {
			ctx.Logger.Error("Build failed, stopping due to ContinueOnError=false", "target", target.Name)
			break
		}
	}

	return results
}

// buildTarget builds a single target
func (b *Builder) buildTarget(ctx *core.Context, target BuildTarget) *BuildResult {
	startTime := time.Now()

	targetPath := b.config.GetTargetPath(target.Name)
	if targetPath == "" {
		err := errors.NewNotFound("target path", target.Name).
			WithModule("builder").
			WithOperation("buildTarget")
		ctx.Logger.Error("Invalid target path", "target", target.Name, "error", err)
		return NewBuildError(target.Name, err, time.Since(startTime))
	}

	// Compile the target
	ctx.Logger.Debug("Compiling target", "target", target.Name, "path", targetPath)

	validationResult, err := b.compiler.Compile(targetPath)
	if err != nil {
		ctx.Logger.Error("Compilation failed", "target", target.Name, "error", err)
		return NewBuildError(target.Name, err, time.Since(startTime))
	}

	// Check for compile errors
	if !validationResult.Success || len(validationResult.CompileErrors) > 0 {
		ctx.Logger.Error("Compilation errors found",
			"target", target.Name,
			"error_count", len(validationResult.CompileErrors))
		return NewBuildResult(target.Name, "", validationResult, time.Since(startTime))
	}

	ctx.Logger.Info("Compilation successful", "target", target.Name)

	// Run validation if configured
	if b.config.ValidationLevel > ValidationSyntax {
		ctx.Logger.Debug("Running validation",
			"target", target.Name,
			"level", b.config.ValidationLevel.String())

		additionalValidation, err := b.validator.Validate(targetPath, b.config.ValidationLevel)
		if err != nil {
			ctx.Logger.Error("Validation failed", "target", target.Name, "error", err)
			return NewBuildError(target.Name, err, time.Since(startTime))
		}

		// Merge validation results
		validationResult.VetIssues = append(validationResult.VetIssues, additionalValidation.VetIssues...)
		validationResult.TestFailures = append(validationResult.TestFailures, additionalValidation.TestFailures...)
		validationResult.Success = validationResult.Success && additionalValidation.Success

		if !additionalValidation.Success {
			ctx.Logger.Warn("Validation issues found",
				"target", target.Name,
				"vet_issues", len(additionalValidation.VetIssues),
				"test_failures", len(additionalValidation.TestFailures))
		}
	}

	// Store artifact if caching is enabled and build was successful
	if b.config.EnableCaching && validationResult.Success {
		ctx.Logger.Debug("Storing build artifact", "target", target.Name)

		metadata := &ArtifactMetadata{
			Target:          target.Name,
			Version:         time.Now().Format("20060102_150405"),
			Timestamp:       time.Now(),
			BuildDuration:   time.Since(startTime),
			ValidationLevel: b.config.ValidationLevel,
			Extra:           make(map[string]interface{}),
		}

		// For per-target builds, store metadata
		metadataPath := filepath.Join(b.config.GetArtifactPath(), target.Name+"_metadata.json")
		if err := b.artifactManager.Store(metadataPath, metadata); err != nil {
			ctx.Logger.Warn("Failed to store artifact metadata",
				"target", target.Name,
				"error", err)
		}
	}

	result := NewBuildResult(target.Name, targetPath, validationResult, time.Since(startTime))
	return result
}

// buildApplication builds a single application binary
func (b *Builder) buildApplication(ctx *core.Context, appName string) *BuildResult {
	startTime := time.Now()

	// Application entry point is in ./cmd/{appName}
	// Use ./ prefix to indicate it's a filesystem path, not a package path
	mainPackagePath := "./cmd/" + appName
	outputBinary := filepath.Join("./build/artifacts", appName)

	// Ensure build/artifacts directory exists
	if err := os.MkdirAll("./build/artifacts", 0755); err != nil {
		ctx.Logger.Error("Failed to create build/artifacts directory", "error", err)
		return NewBuildError(appName, err, time.Since(startTime))
	}

	ctx.Logger.Info("Building application",
		"app", appName,
		"output", outputBinary,
		"main_package", mainPackagePath)

	validationResult, err := b.compiler.CompileWithOutput(mainPackagePath, outputBinary)
	if err != nil {
		ctx.Logger.Error("Failed to build application",
			"app", appName,
			"output", outputBinary,
			"error", err)
		return NewBuildError(appName, err, time.Since(startTime))
	}

	if !validationResult.Success {
		ctx.Logger.Warn("Application built with validation issues",
			"app", appName,
			"output", outputBinary,
			"duration", time.Since(startTime))
	} else {
		ctx.Logger.Info("Application built successfully",
			"app", appName,
			"output", outputBinary,
			"duration", time.Since(startTime))
	}

	return NewBuildResult(appName, outputBinary, validationResult, time.Since(startTime))
}

// buildSingleBinary builds a single binary (fallback for legacy configs)
func (b *Builder) buildSingleBinary(ctx *core.Context, outputBinary, mainPackagePath string) *BuildResult {
	startTime := time.Now()

	// Ensure output directory exists
	outputDir := filepath.Dir(outputBinary)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		ctx.Logger.Error("Failed to create output directory", "error", err, "dir", outputDir)
		return NewBuildError("executable", err, time.Since(startTime))
	}

	ctx.Logger.Info("Building executable",
		"output", outputBinary,
		"main_package", mainPackagePath)

	validationResult, err := b.compiler.CompileWithOutput(mainPackagePath, outputBinary)
	if err != nil {
		ctx.Logger.Error("Failed to build executable",
			"output", outputBinary,
			"error", err)
		return NewBuildError("executable", err, time.Since(startTime))
	}

	if !validationResult.Success {
		ctx.Logger.Warn("Executable built with validation issues",
			"output", outputBinary,
			"duration", time.Since(startTime))
	} else {
		ctx.Logger.Info("Executable built successfully",
			"output", outputBinary,
			"duration", time.Since(startTime))
	}

	return NewBuildResult("executable", outputBinary, validationResult, time.Since(startTime))
}

// Shutdown performs cleanup
func (b *Builder) Shutdown(ctx *core.Context) error {
	startTime := time.Now()
	defer func() {
		if b.metrics != nil {
			b.metrics.RecordHistogram("module.shutdown.duration_ms", float64(time.Since(startTime).Milliseconds()))
			b.metrics.SetLabels("module.shutdown.duration_ms", map[string]string{"module": b.Name()})
		}
	}()

	ctx.Logger.Info("Shutting down builder module",
		"module", "builder",
		"total_results", b.collector.Count())

	// Clear collector
	b.collector.Clear()

	ctx.Logger.Info("Builder module shutdown complete")

	return nil
}

// GetConfig returns the builder configuration
func (b *Builder) GetConfig() *BuilderConfig {
	return b.config
}

// GetCollector returns the result collector
func (b *Builder) GetCollector() *ResultCollector {
	return b.collector
}

// GetCompiler returns the compiler
func (b *Builder) GetCompiler() Compiler {
	return b.compiler
}

// GetValidator returns the validator
func (b *Builder) GetValidator() Validator {
	return b.validator
}

// GetArtifactManager returns the artifact manager
func (b *Builder) GetArtifactManager() ArtifactManager {
	return b.artifactManager
}
