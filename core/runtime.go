// Package core provides backward-compatible access to runtime functionality.
//
// DEPRECATED: The Runtime implementation in this package is deprecated.
// New code should use "github.com/kousha/gometa/internal/runtime" directly.
//
// This implementation will be removed in Phase 2 (Task 1.10.5).
// It is maintained only for backward compatibility during Phase 1.
//
// Migration guide:
//   Old: import "github.com/kousha/gometa/core"
//   New: import "github.com/kousha/gometa/internal/runtime"
//
// See docs/refactoring/MASTER_TASK_BREAKDOWN.md for details.
package core

import (
	"fmt"
	"log/slog"
)

// Runtime controls the full lifecycle of the framework.
//
// DEPRECATED: Use internal/runtime.Runtime instead.
// This implementation will be removed in Phase 2.
//
// The runtime in internal/runtime provides:
//   - Better error recovery with panic handling via Executor
//   - Improved pipeline support with internal/pipeline
//   - Enhanced metrics and observability
//   - Cleaner separation of concerns
type Runtime struct {
	registry    *Registry
	context     *Context
	coordinator *Coordinator
	useStages   bool // Flag to enable/disable stage-based execution
}

// RuntimeMode determines how the runtime executes modules
type RuntimeMode int

const (
	// ModuleMode executes modules directly in dependency order (legacy mode)
	ModuleMode RuntimeMode = iota
	// StageMode executes modules organized in pipeline stages
	StageMode
)

// NewRuntime creates a new runtime instance.
//
// DEPRECATED: Use runtime.NewRuntime() from internal/runtime instead.
// This function will be removed in Phase 2 (Task 1.10.5).
//
// The new runtime in internal/runtime provides better error handling
// and panic recovery via the Executor pattern.
func NewRuntime(config *Config) *Runtime {
	// Handle nil config with defaults
	if config == nil {
		config = DefaultConfig()
	}

	logger := NewLogger(config.Logging)

	return &Runtime{
		registry:    NewRegistry(),
		context:     NewContext(config, logger),
		coordinator: NewCoordinator(),
		useStages:   false, // Default to module-based execution for backward compatibility
	}
}

// Register adds a module to the runtime.
//
// DEPRECATED: Use RegisterModule() from internal/runtime.Runtime instead.
func (r *Runtime) Register(module Module) error {
	return r.registry.Register(module)
}

// Init initializes all registered modules in dependency order.
//
// DEPRECATED: The new API in internal/runtime.Run() handles Init automatically.
// This separate Init() method will be removed in Phase 2.
func (r *Runtime) Init() error {
	r.context.Logger.Info("Initializing modules")

	// Get modules in dependency order
	modules, err := r.registry.GetExecutionOrder()
	if err != nil {
		return fmt.Errorf("failed to resolve module dependencies: %w", err)
	}

	for _, module := range modules {
		r.context.Logger.Info("Initializing module", slog.String("module", module.Name()))
		if err := module.Init(r.context); err != nil {
			return fmt.Errorf("failed to initialize module %s: %w", module.Name(), err)
		}
	}

	return nil
}

// Run executes all modules in dependency order.
//
// DEPRECATED: Use internal/runtime.Runtime.Run(ctx) which handles the complete
// lifecycle (Init + Process + Shutdown) automatically via the Executor.
func (r *Runtime) Run() error {
	r.context.Logger.Info("Running modules")

	// Get modules in dependency order
	modules, err := r.registry.GetExecutionOrder()
	if err != nil {
		return fmt.Errorf("failed to resolve module dependencies: %w", err)
	}

	for _, module := range modules {
		r.context.Logger.Info("Processing module", slog.String("module", module.Name()))
		if err := module.Process(r.context); err != nil {
			return fmt.Errorf("failed to process module %s: %w", module.Name(), err)
		}
	}

	return nil
}

// Shutdown performs cleanup for all modules in reverse dependency order.
//
// DEPRECATED: The new API in internal/runtime.Run() handles Shutdown automatically.
// This separate Shutdown() method will be removed in Phase 2.
func (r *Runtime) Shutdown() error {
	r.context.Logger.Info("Shutting down modules")

	// Get modules in dependency order
	modules, err := r.registry.GetExecutionOrder()
	if err != nil {
		return fmt.Errorf("failed to resolve module dependencies: %w", err)
	}

	// Shutdown in reverse order
	for i := len(modules) - 1; i >= 0; i-- {
		module := modules[i]
		r.context.Logger.Info("Shutting down module", slog.String("module", module.Name()))
		if err := module.Shutdown(r.context); err != nil {
			return fmt.Errorf("failed to shutdown module %s: %w", module.Name(), err)
		}
	}

	return nil
}

// Context returns the runtime context
func (r *Runtime) Context() *Context {
	return r.context
}

// AddStage adds a stage to the runtime for stage-based execution
func (r *Runtime) AddStage(stage *Stage) error {
	if stage == nil {
		return fmt.Errorf("cannot add nil stage")
	}
	return r.coordinator.AddStage(stage)
}

// GetStage retrieves a stage by name
func (r *Runtime) GetStage(name string) (*Stage, bool) {
	return r.coordinator.GetStage(name)
}

// GetAllStages returns all registered stages
func (r *Runtime) GetAllStages() []*Stage {
	return r.coordinator.AllStages()
}

// EnableStageMode enables pipeline stage-based execution
func (r *Runtime) EnableStageMode() {
	r.useStages = true
}

// DisableStageMode disables pipeline stage-based execution (uses module mode)
func (r *Runtime) DisableStageMode() {
	r.useStages = false
}

// IsStageMode returns whether stage-based execution is enabled
func (r *Runtime) IsStageMode() bool {
	return r.useStages
}

// RunStages executes all registered stages sequentially
// This is used when stage-based execution is enabled
func (r *Runtime) RunStages() error {
	r.context.Logger.Info("Running pipeline stages")
	return r.coordinator.ExecuteAll(r.context)
}

// CoordinatorMetrics returns metrics from the pipeline coordinator
func (r *Runtime) CoordinatorMetrics() CoordinatorMetrics {
	return r.coordinator.Metrics()
}

// StageSummary returns a summary of all stage metrics
func (r *Runtime) StageSummary() map[string]interface{} {
	return r.coordinator.Summary()
}
