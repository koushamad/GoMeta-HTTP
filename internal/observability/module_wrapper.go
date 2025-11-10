// Package observability provides module instrumentation wrappers.
//
// This file implements automatic metrics and tracing instrumentation
// for modules without requiring manual code changes to each module.
package observability

import (
	"context"

	"github.com/kousha/gometa/core"
)

// InstrumentedModule wraps a module with automatic metrics and tracing.
//
// It intercepts Init, Process, and Shutdown calls to automatically
// record metrics and create trace spans without requiring changes
// to the underlying module implementation.
//
// Example:
//
//	// Wrap any module
//	module := parser.New()
//	tracker := NewPerformanceTracker(metrics, traces)
//	instrumented := WrapModule(module, tracker)
//
//	// Use as normal - metrics/traces recorded automatically
//	instrumented.Init(ctx)
//	instrumented.Process(ctx)
//	instrumented.Shutdown(ctx)
type InstrumentedModule struct {
	module  core.Module
	tracker *PerformanceTracker
}

// WrapModule wraps a module with automatic instrumentation.
//
// Parameters:
//   - module: Module to wrap
//   - tracker: Performance tracker (nil to disable)
//
// Returns:
//   - core.Module: Instrumented module
//
// The wrapped module implements core.Module and can be used as a
// drop-in replacement. All module interface methods are delegated
// to the underlying module, with metrics/tracing added automatically.
func WrapModule(module core.Module, tracker *PerformanceTracker) core.Module {
	if tracker == nil {
		// No tracking - return original module
		return module
	}

	return &InstrumentedModule{
		module:  module,
		tracker: tracker,
	}
}

// Name returns the module name.
func (im *InstrumentedModule) Name() string {
	return im.module.Name()
}

// DependsOn returns module dependencies.
func (im *InstrumentedModule) DependsOn() []string {
	return im.module.DependsOn()
}

// Priority returns module priority.
func (im *InstrumentedModule) Priority() int {
	return im.module.Priority()
}

// Init initializes the module with automatic metrics/tracing.
func (im *InstrumentedModule) Init(ctx *core.Context) error {
	// Create Go context for tracing
	goCtx := context.Background()

	// Track execution
	return im.tracker.TrackModuleExecution(goCtx, im.module.Name(), "init",
		func(goCtx context.Context, span *Span) error {
			return im.module.Init(ctx)
		})
}

// Process processes the module with automatic metrics/tracing.
func (im *InstrumentedModule) Process(ctx *core.Context) error {
	// Create Go context for tracing
	goCtx := context.Background()

	// Track execution
	return im.tracker.TrackModuleExecution(goCtx, im.module.Name(), "process",
		func(goCtx context.Context, span *Span) error {
			return im.module.Process(ctx)
		})
}

// Shutdown shuts down the module with automatic metrics/tracing.
func (im *InstrumentedModule) Shutdown(ctx *core.Context) error {
	// Create Go context for tracing
	goCtx := context.Background()

	// Track execution
	return im.tracker.TrackModuleExecution(goCtx, im.module.Name(), "shutdown",
		func(goCtx context.Context, span *Span) error {
			return im.module.Shutdown(ctx)
		})
}

// InstrumentModules wraps multiple modules with instrumentation.
//
// This is a convenience function for instrumenting a slice of modules
// at once, commonly used during runtime initialization.
//
// Parameters:
//   - modules: Modules to instrument
//   - tracker: Performance tracker
//
// Returns:
//   - []core.Module: Instrumented modules
//
// Example:
//
//	modules := []core.Module{
//	    parser.New(),
//	    generator.New(),
//	    compiler.New(),
//	}
//	instrumented := InstrumentModules(modules, tracker)
func InstrumentModules(modules []core.Module, tracker *PerformanceTracker) []core.Module {
	if tracker == nil {
		return modules
	}

	instrumented := make([]core.Module, len(modules))
	for i, module := range modules {
		instrumented[i] = WrapModule(module, tracker)
	}
	return instrumented
}

// ModuleInstrumentationConfig configures module instrumentation.
type ModuleInstrumentationConfig struct {
	// EnableMetrics enables metrics collection
	EnableMetrics bool

	// EnableTracing enables distributed tracing
	EnableTracing bool

	// IncludeModules lists modules to instrument (empty = all)
	IncludeModules []string

	// ExcludeModules lists modules to exclude from instrumentation
	ExcludeModules []string
}

// DefaultModuleInstrumentationConfig returns default configuration.
func DefaultModuleInstrumentationConfig() *ModuleInstrumentationConfig {
	return &ModuleInstrumentationConfig{
		EnableMetrics:  true,
		EnableTracing:  true,
		IncludeModules: []string{}, // All modules
		ExcludeModules: []string{},
	}
}

// shouldInstrument checks if a module should be instrumented.
func (cfg *ModuleInstrumentationConfig) shouldInstrument(moduleName string) bool {
	// Check exclusions
	for _, excluded := range cfg.ExcludeModules {
		if moduleName == excluded {
			return false
		}
	}

	// If include list is empty, instrument all (except excluded)
	if len(cfg.IncludeModules) == 0 {
		return true
	}

	// Check if in include list
	for _, included := range cfg.IncludeModules {
		if moduleName == included {
			return true
		}
	}

	return false
}

// InstrumentModulesSelective instruments modules based on configuration.
//
// This provides fine-grained control over which modules are instrumented,
// useful for gradual rollout or troubleshooting.
//
// Parameters:
//   - modules: Modules to potentially instrument
//   - tracker: Performance tracker
//   - config: Instrumentation configuration
//
// Returns:
//   - []core.Module: Selectively instrumented modules
//
// Example:
//
//	config := &ModuleInstrumentationConfig{
//	    EnableMetrics: true,
//	    EnableTracing: false,
//	    IncludeModules: []string{"parser", "generator"},
//	}
//	instrumented := InstrumentModulesSelective(modules, tracker, config)
func InstrumentModulesSelective(
	modules []core.Module,
	tracker *PerformanceTracker,
	config *ModuleInstrumentationConfig,
) []core.Module {
	if config == nil {
		config = DefaultModuleInstrumentationConfig()
	}

	instrumented := make([]core.Module, len(modules))
	for i, module := range modules {
		if config.shouldInstrument(module.Name()) {
			instrumented[i] = WrapModule(module, tracker)
		} else {
			instrumented[i] = module
		}
	}
	return instrumented
}

// GetUnderlyingModule unwraps an instrumented module.
//
// This is useful for testing or accessing module-specific methods
// that aren't part of the core.Module interface.
//
// Parameters:
//   - module: Potentially wrapped module
//
// Returns:
//   - core.Module: Underlying module (or original if not wrapped)
//
// Example:
//
//	underlying := GetUnderlyingModule(instrumented)
//	if parser, ok := underlying.(*parser.Parser); ok {
//	    // Access parser-specific methods
//	}
func GetUnderlyingModule(module core.Module) core.Module {
	if instrumented, ok := module.(*InstrumentedModule); ok {
		return instrumented.module
	}
	return module
}

// GetOrCreateMetricsCollector retrieves the metrics collector from context,
// or creates a new one if it doesn't exist.
//
// This is a convenience function for modules that want to record their own
// domain-specific metrics. The generic module lifecycle metrics are handled
// automatically by InstrumentedModule.
//
// Parameters:
//   - ctx: Context to get/store collector in
//
// Returns:
//   - *MetricsCollector: Metrics collector instance
//
// Example:
//
//	func (m *MyModule) Init(ctx *core.Context) error {
//	    m.metrics = observability.GetOrCreateMetricsCollector(ctx)
//	    return nil
//	}
func GetOrCreateMetricsCollector(ctx *core.Context) *MetricsCollector {
	if metricsRaw, ok := ctx.Get("metrics.collector"); ok {
		if metrics, ok := metricsRaw.(*MetricsCollector); ok {
			return metrics
		}
	}

	// Create new collector and store in context
	metrics := NewMetricsCollector()
	ctx.Set("metrics.collector", metrics)
	return metrics
}
