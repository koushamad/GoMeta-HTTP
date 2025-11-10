// Package runtime provides the core runtime orchestration for GoMeta.
//
// The Runtime manages the complete module lifecycle, coordinating module registration,
// dependency resolution, pipeline execution, and staged processing. It serves as the
// main entry point for executing GoMeta's modular code generation pipeline.
//
// Architecture Overview:
//
// The Runtime coordinates four key components:
//   - Registry: Manages module registration and dependency resolution using DAG
//   - Pipeline: Orchestrates stage-based execution with hooks and metrics
//   - Stages: Logical groupings of modules (Init, Validate, Process, Finalize)
//   - Config: Configuration data shared across all modules
//
// Execution Flow:
//
//  1. Module Registration Phase:
//     - Modules are registered via RegisterModule()
//     - Registry validates dependencies and builds DAG
//     - Circular dependencies are detected and rejected
//
//  2. Pipeline Configuration Phase:
//     - UseStages() enables staged execution (optional)
//     - Modules are grouped into logical stages
//     - Stage hooks can be configured for lifecycle events
//
//  3. Execution Phase:
//     - Run() executes the complete pipeline
//     - Modules execute in dependency order (topological sort)
//     - Each module goes through: Init → Process → Shutdown
//     - Context carries shared state between modules
//
// Example Usage:
//
//	// Create configuration and logger
//	cfg := config.Load("gometa.yaml")
//	logger := logger.New(cfg.Logging)
//
//	// Create runtime
//	rt := runtime.NewRuntime(cfg, logger)
//
//	// Register modules (order doesn't matter - DAG handles it)
//	rt.RegisterModule(parser.New())
//	rt.RegisterModule(generator.New())
//	rt.RegisterModule(builder.New())
//
//	// Optional: Enable staged execution
//	rt.UseStages()
//
//	// Execute pipeline
//	ctx := core.NewContext(cfg, logger)
//	if err := rt.Run(ctx); err != nil {
//	    log.Fatal(err)
//	}
//
// Staged Execution:
//
// When UseStages() is enabled, modules are executed in logical stages:
//
//   - Init Stage: Setup and initialization modules
//   - Validate Stage: Validation and verification modules
//   - Process Stage: Core processing modules (parser, generator)
//   - Finalize Stage: Cleanup and output modules
//
// Stages execute sequentially, with lifecycle hooks available at each transition:
//   - BeforeStage: Called before stage execution
//   - AfterStage: Called after successful stage completion
//   - OnError: Called when a module in the stage fails
//
// Thread Safety:
//
// The Runtime is not thread-safe for concurrent registration. All modules
// must be registered before calling Run(). The Run() method can be called
// multiple times sequentially with different contexts.
package runtime

import (
	"context"
	"fmt"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/errors"
	internalconfig "github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/observability"
	"github.com/kousha/gometa/internal/pipeline"
)

// Runtime orchestrates the complete module lifecycle and execution pipeline.
//
// The Runtime is the main entry point for executing GoMeta's code generation
// pipeline. It manages module registration, dependency resolution, and
// coordinated execution through either direct module execution or staged
// pipeline execution.
//
// Key Responsibilities:
//   - Module registration and validation
//   - Dependency resolution via DAG-based registry
//   - Pipeline orchestration with stage support
//   - Configuration management and distribution
//
// The Runtime coordinates between:
//   - Registry (core.Registry): Module registration and DAG-based dependency resolution
//   - Pipeline (internal/pipeline.Pipeline): Stage-based execution with hooks and metrics
//   - Config (internal/config.Config): Configuration data shared across modules
//
// Fields are not directly exported. Use the provided methods to interact
// with the runtime components.
type Runtime struct {
	// registry manages module registration and dependency resolution.
	// Uses DAG (Directed Acyclic Graph) to ensure proper execution order.
	registry *core.Registry

	// pipeline orchestrates staged execution with lifecycle hooks.
	// Only used when UseStages() is called to enable staged execution.
	pipeline *pipeline.Pipeline

	// stages contains the pipeline stages when staged execution is enabled.
	// Each stage groups related modules and provides lifecycle hooks.
	stages []*pipeline.Stage

	// config holds the configuration data shared across all modules.
	// Loaded from gometa.yaml and available in Context during execution.
	config *internalconfig.Config

	// defaultRecoveryConfig is the default recovery policy for all modules
	defaultRecoveryConfig RecoveryConfig

	// moduleRecoveryConfigs stores per-module recovery configurations
	moduleRecoveryConfigs map[string]RecoveryConfig

	// collectErrors determines whether to collect all errors (true) or fail-fast (false)
	collectErrors bool

	// errors collects all module execution errors when collectErrors is true
	errors []error

	// metricsCollector collects runtime execution metrics
	metricsCollector *observability.MetricsCollector

	// enableMetrics determines whether metrics collection is enabled
	enableMetrics bool

	// performanceTracker tracks performance metrics and tracing
	performanceTracker *observability.PerformanceTracker

	// errorIntegration tracks error metrics and correlates with traces
	errorIntegration *errors.ObservabilityIntegration
}

// NewRuntime creates a new Runtime instance with the provided configuration.
//
// The Runtime is initialized with:
//   - Empty module registry (ready for registration)
//   - No pipeline (created when UseStages() is called)
//   - No stages (added when UseStages() is called)
//   - Provided configuration (available to all modules)
//
// Parameters:
//   - config: Configuration loaded from gometa.yaml (or defaults)
//
// Returns:
//   - *Runtime: Initialized runtime ready for module registration
//
// Example:
//
//	cfg, err := config.Load("gometa.yaml")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	rt := runtime.NewRuntime(cfg)
func NewRuntime(config *internalconfig.Config) *Runtime {
	// Create metrics and tracing infrastructure
	metricsCollector := observability.NewMetricsCollector()
	traceCollector := observability.NewTraceCollector(10000) // Buffer 10k traces
	performanceTracker := observability.NewPerformanceTracker(metricsCollector, traceCollector)
	errorIntegration := errors.NewObservabilityIntegration(performanceTracker)

	// Set global error integration for convenience
	errors.SetGlobalIntegration(errorIntegration)

	return &Runtime{
		registry:              core.NewRegistry(),
		pipeline:              nil, // Created when UseStages() is called
		stages:                make([]*pipeline.Stage, 0),
		config:                config,
		defaultRecoveryConfig: DefaultRecoveryConfig(),
		moduleRecoveryConfigs: make(map[string]RecoveryConfig),
		collectErrors:         false, // Default: fail-fast
		errors:                make([]error, 0),
		metricsCollector:      metricsCollector,
		enableMetrics:         true,              // Enable metrics by default
		performanceTracker:    performanceTracker,
		errorIntegration:      errorIntegration,
	}
}

// RegisterModule registers a module with the runtime.
//
// Modules are registered with the internal registry, which performs:
//   - Duplicate name detection (error if module already registered)
//   - Self-reference validation (error if module depends on itself)
//   - Dependency validation (error if dependency not registered)
//   - DAG node creation for dependency resolution
//
// Module registration order does not matter. The registry's DAG automatically
// determines the correct execution order based on dependencies declared in
// DependsOn().
//
// Parameters:
//   - module: Module implementing core.Module interface
//
// Returns:
//   - error: Registration error (duplicate, self-reference, missing dependency)
//
// Example:
//
//	// Register modules in any order
//	rt.RegisterModule(generator.New()) // Depends on "parser"
//	rt.RegisterModule(parser.New())    // No dependencies
//	rt.RegisterModule(builder.New())   // Depends on "generator"
//
// The registry will automatically order them: parser → generator → builder
func (r *Runtime) RegisterModule(module core.Module) error {
	return r.registry.Register(module)
}

// SetDefaultRecoveryPolicy sets the default recovery policy for all modules.
//
// This policy is used for any module that doesn't have a specific policy configured.
// The default policy is PolicyFailFast (stop on first error).
//
// Parameters:
//   - config: Recovery configuration to use as default
//
// Returns:
//   - *Runtime: Runtime instance for method chaining
//
// Example:
//
//	rt.SetDefaultRecoveryPolicy(RecoveryConfig{
//	    Policy: PolicyRetry,
//	    MaxRetries: 3,
//	    RetryBackoff: 100 * time.Millisecond,
//	})
func (r *Runtime) SetDefaultRecoveryPolicy(config RecoveryConfig) *Runtime {
	r.defaultRecoveryConfig = config
	return r
}

// SetModuleRecoveryPolicy sets a specific recovery policy for a module.
//
// This overrides the default recovery policy for the specified module.
// Module-specific policies take precedence over the default policy.
//
// Parameters:
//   - moduleName: Name of the module
//   - config: Recovery configuration for this module
//
// Returns:
//   - *Runtime: Runtime instance for method chaining
//
// Example:
//
//	// Set default policy to fail-fast
//	rt.SetDefaultRecoveryPolicy(RecoveryConfig{Policy: PolicyFailFast})
//
//	// But allow retries for flaky external API module
//	rt.SetModuleRecoveryPolicy("api-client", RecoveryConfig{
//	    Policy: PolicyRetry,
//	    MaxRetries: 5,
//	})
func (r *Runtime) SetModuleRecoveryPolicy(moduleName string, config RecoveryConfig) *Runtime {
	r.moduleRecoveryConfigs[moduleName] = config
	return r
}

// EnableErrorCollection enables collection of all module errors instead of fail-fast.
//
// When enabled:
//   - All modules are executed even if some fail
//   - All errors are collected and returned together
//   - Useful for validation/linting where you want to see all errors
//
// When disabled (default):
//   - Execution stops on first module failure (fail-fast)
//   - Only the first error is returned
//
// Returns:
//   - *Runtime: Runtime instance for method chaining
//
// Example:
//
//	rt.EnableErrorCollection().Run(ctx)
func (r *Runtime) EnableErrorCollection() *Runtime {
	r.collectErrors = true
	return r
}

// DisableErrorCollection disables error collection and reverts to fail-fast behavior.
//
// Returns:
//   - *Runtime: Runtime instance for method chaining
func (r *Runtime) DisableErrorCollection() *Runtime {
	r.collectErrors = false
	return r
}

// SetMetricsCollector sets a custom metrics collector for the runtime.
//
// This allows using a shared metrics collector across multiple runtime instances
// or providing a pre-configured collector. Pass nil to disable metrics collection.
//
// When a custom collector is set, it is also propagated to:
//   - Pipeline (if staged execution is enabled)
//   - Executors (during direct module execution)
//
// Parameters:
//   - collector: Custom metrics collector (nil to disable metrics)
//
// Returns:
//   - *Runtime: Runtime instance for method chaining
//
// Example:
//
//	collector := observability.NewMetricsCollector()
//	rt.SetMetricsCollector(collector)
func (r *Runtime) SetMetricsCollector(collector *observability.MetricsCollector) *Runtime {
	r.metricsCollector = collector
	r.enableMetrics = (collector != nil)

	// Propagate to pipeline if it exists
	if r.pipeline != nil && collector != nil {
		r.pipeline.SetMetricsCollector(collector)
	}

	return r
}

// GetMetricsCollector returns the current metrics collector.
//
// Returns:
//   - *observability.MetricsCollector: Current collector (nil if metrics disabled)
//
// Example:
//
//	collector := rt.GetMetricsCollector()
//	allMetrics := collector.GetAllMetrics()
func (r *Runtime) GetMetricsCollector() *observability.MetricsCollector {
	return r.metricsCollector
}

// GetPerformanceTracker returns the performance tracker.
//
// The performance tracker provides unified metrics and tracing across
// the entire runtime execution.
//
// Returns:
//   - *observability.PerformanceTracker: Performance tracker
//
// Example:
//
//	tracker := rt.GetPerformanceTracker()
//	err := tracker.TrackOperation(ctx, "custom.operation", observability.SpanKindInternal, func(ctx context.Context, span *observability.Span) error {
//	    // Your operation here
//	    return nil
//	})
func (r *Runtime) GetPerformanceTracker() *observability.PerformanceTracker {
	return r.performanceTracker
}

// GetErrorIntegration returns the error observability integration.
//
// The error integration tracks error metrics, correlates errors with traces,
// and provides error statistics and rates.
//
// Returns:
//   - *errors.ObservabilityIntegration: Error integration
//
// Example:
//
//	integration := rt.GetErrorIntegration()
//	stats, ok := integration.GetErrorStats("invalid_config")
//	if ok {
//	    fmt.Printf("Error count: %d, Rate: %.2f/sec\n", stats.Count, integration.GetErrorRate("invalid_config", time.Minute))
//	}
func (r *Runtime) GetErrorIntegration() *errors.ObservabilityIntegration {
	return r.errorIntegration
}

// getRecoveryConfig returns the recovery config for a module (module-specific or default).
func (r *Runtime) getRecoveryConfig(moduleName string) RecoveryConfig {
	if config, ok := r.moduleRecoveryConfigs[moduleName]; ok {
		return config
	}
	return r.defaultRecoveryConfig
}

// Run executes the complete runtime pipeline with the provided context.
//
// Execution behavior depends on whether staged execution is enabled:
//
// Without stages (default):
//  1. Resolve module execution order via DAG topological sort
//  2. Execute each module in dependency order: Init → Process → Shutdown
//  3. Stop on first module failure
//  4. Return error if any module fails
//
// With stages (UseStages() called):
//  1. Execute pipeline with all configured stages
//  2. Each stage executes its modules with lifecycle hooks
//  3. Stages execute sequentially: Init → Validate → Process → Finalize
//  4. Stop on first stage failure (unless OnError hook handles it)
//  5. Return error if any stage fails
//
// The provided Context is shared across all modules and contains:
//   - Config: Configuration from gometa.yaml
//   - Logger: Structured logger for all modules
//   - Data: Thread-safe key-value store for module communication
//   - EventBus: Pub/sub event system for decoupled communication
//
// Parameters:
//   - ctx: Shared context for all module execution
//
// Returns:
//   - error: Execution error from modules, stages, or dependency resolution
//
// Example:
//
//	ctx := core.NewContext(cfg, logger)
//	if err := rt.Run(ctx); err != nil {
//	    log.Fatalf("Runtime execution failed: %v", err)
//	}
func (r *Runtime) Run(ctx *core.Context) error {
	// Record runtime start time
	startTime := time.Now()

	// Check if staged execution is enabled
	if r.pipeline != nil {
		// Execute via pipeline with stages
		ctx.Logger.Info("executing runtime with staged pipeline")
		err := r.pipeline.Execute()

		// Record runtime metrics for pipeline execution
		duration := time.Since(startTime)
		modulesRegistered := len(r.registry.All())
		r.recordRuntimeMetrics(duration, err == nil, modulesRegistered, "pipeline")

		return err
	}

	// Direct execution without stages
	ctx.Logger.Info("executing runtime with direct module execution")

	// Get execution order from registry via DAG topological sort
	modules, err := r.registry.GetExecutionOrder()
	if err != nil {
		return fmt.Errorf("failed to resolve module execution order: %w", err)
	}

	// Handle empty registry (no modules registered)
	if len(modules) == 0 {
		ctx.Logger.Info("no modules registered, execution complete")
		duration := time.Since(startTime)
		r.recordRuntimeMetrics(duration, true, 0, "direct")
		return nil
	}

	// Clear previous errors if collecting
	if r.collectErrors {
		r.errors = make([]error, 0)
	}

	// Execute each module in dependency order with recovery policies
	for _, module := range modules {
		ctx.Logger.Info("executing module", "module", module.Name())

		// Get recovery config for this module (module-specific or default)
		recoveryConfig := r.getRecoveryConfig(module.Name())

		// Create executor with recovery policy
		executor := NewExecutorWithRecovery(recoveryConfig)

		// Propagate metrics collector to executor
		if r.metricsCollector != nil {
			executor.SetMetricsCollector(r.metricsCollector)
		}

		// Execute module with recovery strategy: Init → Process → Shutdown
		metrics, err := executor.ExecuteModuleWithRecovery(module, ctx)

		if err != nil {
			// Track error with observability integration
			// Note: Using context.Background() since core.Context doesn't implement context.Context
			// TODO: Enhance core.Context to embed context.Context for trace correlation
			if r.errorIntegration != nil {
				r.errorIntegration.TrackError(context.Background(), err)
			}

			// Log execution failure with metrics
			ctx.Logger.Error("module execution failed",
				"module", module.Name(),
				"error", err,
				"recovery_policy", recoveryConfig.Policy,
				"duration", metrics.TotalDuration,
				"init_duration", metrics.InitDuration,
				"process_duration", metrics.ProcessDuration,
				"shutdown_duration", metrics.ShutdownDuration)

			if r.collectErrors {
				// Collect error and continue with remaining modules
				r.errors = append(r.errors, fmt.Errorf("module '%s': %w", module.Name(), err))
				ctx.Logger.Info("error collected, continuing with remaining modules",
					"module", module.Name(),
					"total_errors", len(r.errors))
				continue
			}

			// Fail-fast: stop execution on first error
			duration := time.Since(startTime)
			r.recordRuntimeMetrics(duration, false, len(modules), "direct")
			return fmt.Errorf("module '%s' execution failed: %w", module.Name(), err)
		}

		// Log successful execution with metrics
		ctx.Logger.Info("module execution completed",
			"module", module.Name(),
			"duration", metrics.TotalDuration,
			"init_duration", metrics.InitDuration,
			"process_duration", metrics.ProcessDuration,
			"shutdown_duration", metrics.ShutdownDuration)
	}

	// If collecting errors, return all collected errors
	duration := time.Since(startTime)
	if r.collectErrors && len(r.errors) > 0 {
		ctx.Logger.Error("runtime execution completed with errors",
			"modules_executed", len(modules),
			"error_count", len(r.errors))
		r.recordRuntimeMetrics(duration, false, len(modules), "direct")
		return fmt.Errorf("runtime execution failed with %d errors: %v", len(r.errors), r.errors)
	}

	ctx.Logger.Info("runtime execution completed successfully", "modules_executed", len(modules))
	r.recordRuntimeMetrics(duration, true, len(modules), "direct")
	return nil
}

// recordRuntimeMetrics records runtime execution metrics to the metrics collector.
//
// This method records comprehensive metrics for runtime execution:
//   - Counters: Total executions, successes, failures
//   - Histograms: Runtime duration
//   - Gauges: Module counts
//   - Labels: Execution mode (pipeline/direct) for dimensional filtering
//
// Metrics are only recorded if metrics collection is enabled and a collector is configured.
//
// Metrics Format:
//   - runtime.executions.total{mode="pipeline|direct"} - Total execution count
//   - runtime.executions.success{mode="pipeline|direct"} - Successful execution count
//   - runtime.executions.failure{mode="pipeline|direct"} - Failed execution count
//   - runtime.duration{mode="pipeline|direct"} - Runtime execution duration (histogram)
//   - runtime.modules.registered{mode="pipeline|direct"} - Number of modules registered (gauge)
//
// Parameters:
//   - duration: Runtime execution duration
//   - success: Whether execution completed successfully
//   - modulesRegistered: Number of modules registered in runtime
//   - executionMode: Execution mode ("pipeline" or "direct")
//
// Example:
//
//	r.recordRuntimeMetrics(duration, true, 5, "pipeline")
func (r *Runtime) recordRuntimeMetrics(duration time.Duration, success bool, modulesRegistered int, executionMode string) {
	// Skip if metrics disabled
	if !r.enableMetrics || r.metricsCollector == nil {
		return
	}

	// Set labels for this runtime execution
	labels := map[string]string{
		"mode": executionMode,
	}

	// Record total executions counter
	r.metricsCollector.IncrementCounter("runtime.executions.total", 1)
	r.metricsCollector.SetLabels("runtime.executions.total", labels)

	// Record success or failure counter
	if success {
		r.metricsCollector.IncrementCounter("runtime.executions.success", 1)
		r.metricsCollector.SetLabels("runtime.executions.success", labels)
	} else {
		r.metricsCollector.IncrementCounter("runtime.executions.failure", 1)
		r.metricsCollector.SetLabels("runtime.executions.failure", labels)
	}

	// Record duration histogram (in milliseconds)
	r.metricsCollector.RecordHistogram("runtime.duration", float64(duration.Milliseconds()))
	r.metricsCollector.SetLabels("runtime.duration", labels)

	// Record modules registered gauge
	r.metricsCollector.SetGauge("runtime.modules.registered", float64(modulesRegistered))
	r.metricsCollector.SetLabels("runtime.modules.registered", labels)
}

// UseStages enables staged pipeline execution and returns the Runtime for chaining.
//
// When staged execution is enabled:
//   - A Pipeline is created with the runtime configuration
//   - Standard stages are added: Init, Validate, Process, Finalize
//   - Modules are grouped into stages based on their purpose
//   - Each stage can have lifecycle hooks (BeforeStage, AfterStage, OnError)
//
// Staged execution provides:
//   - Better error isolation (failure in one stage doesn't affect others)
//   - Per-stage metrics and monitoring
//   - Stage-specific recovery strategies
//   - Clear separation of concerns (init vs process vs finalize)
//
// This method is optional. If not called, modules execute directly in
// dependency order without stage groupings.
//
// Returns:
//   - *Runtime: The same runtime instance (for method chaining)
//
// Example:
//
//	rt := runtime.NewRuntime(cfg)
//	rt.RegisterModule(parser.New())
//	rt.RegisterModule(generator.New())
//	rt.UseStages() // Enable staged execution
//	rt.Run(ctx)    // Executes via pipeline with stages
//
// Method Chaining Example:
//
//	err := runtime.NewRuntime(cfg).
//	    RegisterModule(parser.New()).
//	    RegisterModule(generator.New()).
//	    UseStages().
//	    Run(ctx)
func (r *Runtime) UseStages() *Runtime {
	// Create logger for pipeline context
	logger := core.NewLogger(r.config.Logging)

	// Create context for pipeline execution
	// Note: core.Config is an alias for internalconfig.Config, so we can use r.config directly
	ctx := core.NewContext(r.config, logger)

	// Create pipeline with name and context
	r.pipeline = pipeline.NewPipeline("gometa-pipeline", ctx)

	// Propagate metrics collector to pipeline
	if r.metricsCollector != nil {
		r.pipeline.SetMetricsCollector(r.metricsCollector)
	}

	// Get all registered modules
	allModules := r.registry.All()

	// Categorize modules by priority into stage groups
	// PriorityCritical (0) → Init
	// PriorityHigh (1) → Validate
	// PriorityNormal (2) → Process
	// PriorityLow (3) → Finalize
	initModules := make([]core.Module, 0)
	validateModules := make([]core.Module, 0)
	processModules := make([]core.Module, 0)
	finalizeModules := make([]core.Module, 0)

	for _, module := range allModules {
		switch module.Priority() {
		case core.PriorityCritical:
			initModules = append(initModules, module)
		case core.PriorityHigh:
			validateModules = append(validateModules, module)
		case core.PriorityNormal:
			processModules = append(processModules, module)
		case core.PriorityLow:
			finalizeModules = append(finalizeModules, module)
		default:
			// Default to Process stage for unknown priorities
			processModules = append(processModules, module)
		}
	}

	// Create standard stages (empty stages are allowed)
	initStage := pipeline.NewInitStage(initModules)
	validateStage := pipeline.NewValidateStage(validateModules)
	processStage := pipeline.NewProcessStage(processModules)
	finalizeStage := pipeline.NewFinalizeStage(finalizeModules)

	// Add stages to pipeline in execution order
	r.pipeline.AddStage(initStage)
	r.pipeline.AddStage(validateStage)
	r.pipeline.AddStage(processStage)
	r.pipeline.AddStage(finalizeStage)

	// Store stages for external access
	r.stages = []*pipeline.Stage{initStage, validateStage, processStage, finalizeStage}

	// Return runtime for method chaining
	return r
}

// GetRegistry returns the internal module registry.
//
// The registry provides access to:
//   - Registered modules (via Get, All)
//   - Execution order (via GetExecutionOrder)
//   - Parallel groups (via GetParallelGroups)
//   - Dependency validation (via Validate)
//
// This method is useful for:
//   - Inspecting registered modules
//   - Debugging dependency resolution
//   - Building custom execution strategies
//   - Testing and validation
//
// Returns:
//   - *core.Registry: The internal module registry
//
// Example:
//
//	registry := rt.GetRegistry()
//	modules := registry.All()
//	for _, module := range modules {
//	    fmt.Printf("Module: %s\n", module.Name())
//	}
func (r *Runtime) GetRegistry() *core.Registry {
	return r.registry
}

// GetPipeline returns the internal pipeline (if staged execution is enabled).
//
// The pipeline provides access to:
//   - Stage management (GetStage, AllStages)
//   - Execution metrics (Metrics)
//   - Pipeline summary (Summary)
//   - Pipeline reset (Reset)
//
// This method returns nil if UseStages() has not been called.
//
// Returns:
//   - *pipeline.Pipeline: The internal pipeline, or nil if not using stages
//
// Example:
//
//	if pipeline := rt.GetPipeline(); pipeline != nil {
//	    metrics := pipeline.Metrics()
//	    fmt.Printf("Stages executed: %d\n", metrics.SuccessfulStages)
//	}
func (r *Runtime) GetPipeline() *pipeline.Pipeline {
	return r.pipeline
}
