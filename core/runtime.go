package core

import (
	"fmt"
	"log/slog"
)

// Runtime controls the full lifecycle of the framework
type Runtime struct {
	registry      *Registry
	context       *Context
	stageManager  *StageManager
	useStages     bool // Flag to enable/disable stage-based execution
}

// RuntimeMode determines how the runtime executes modules
type RuntimeMode int

const (
	// ModuleMode executes modules directly in dependency order (legacy mode)
	ModuleMode RuntimeMode = iota
	// StageMode executes modules organized in pipeline stages
	StageMode
)

// NewRuntime creates a new runtime instance
func NewRuntime(config *Config) *Runtime {
	// Handle nil config with defaults
	if config == nil {
		config = DefaultConfig()
	}

	logger := NewLogger(config.Logging)

	return &Runtime{
		registry:     NewRegistry(),
		context:      NewContext(config, logger),
		stageManager: NewStageManager(),
		useStages:    false, // Default to module-based execution for backward compatibility
	}
}

// Register adds a module to the runtime
func (r *Runtime) Register(module Module) error {
	return r.registry.Register(module)
}

// Init initializes all registered modules in dependency order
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

// Run executes all modules in dependency order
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

// Shutdown performs cleanup for all modules in reverse dependency order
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
	return r.stageManager.AddStage(stage)
}

// GetStage retrieves a stage by name
func (r *Runtime) GetStage(name string) (*Stage, bool) {
	return r.stageManager.GetStage(name)
}

// GetAllStages returns all registered stages
func (r *Runtime) GetAllStages() []*Stage {
	return r.stageManager.AllStages()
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
	return r.stageManager.ExecuteAll(r.context)
}

// StageMetrics returns metrics for all stages
func (r *Runtime) StageMetrics() map[string]StageMetrics {
	return r.stageManager.GetMetrics()
}

// StageSummary returns a summary of all stage metrics
func (r *Runtime) StageSummary() map[string]interface{} {
	return r.stageManager.Summary()
}
