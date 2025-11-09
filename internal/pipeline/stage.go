package pipeline

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/kousha/gometa/core"
)

// StageHooks defines callback functions for stage lifecycle events.
// All hooks are optional and will only be called if non-nil.
type StageHooks struct {
	// BeforeStage is called before executing the stage's modules
	BeforeStage func(ctx *core.Context) error
	// AfterStage is called after successfully executing all the stage's modules
	AfterStage func(ctx *core.Context) error
	// OnError is called when a module in the stage fails
	// If OnError returns nil, the stage continues with the next module
	// If OnError returns an error, the stage stops and fails
	OnError func(ctx *core.Context, err error) error
}

// StageMetrics tracks execution statistics for a stage.
// All fields are thread-safe and can be accessed concurrently.
type StageMetrics struct {
	Name            string
	Status          StageStatus
	StartTime       time.Time
	EndTime         time.Time
	Duration        time.Duration
	ModuleCount     int
	ModulesExecuted int
	ModulesFailed   int
	Error           error
	mu              sync.RWMutex
}

// StageStatus represents the execution state of a stage
type StageStatus string

const (
	// StagePending indicates the stage has not started execution
	StagePending StageStatus = "pending"
	// StageRunning indicates the stage is currently executing
	StageRunning StageStatus = "running"
	// StageSuccess indicates the stage completed successfully
	StageSuccess StageStatus = "success"
	// StageFailed indicates the stage encountered an error
	StageFailed StageStatus = "failed"
	// StageSkipped indicates the stage was skipped
	StageSkipped StageStatus = "skipped"
)

// Stage represents a logical pipeline stage containing multiple modules.
// Stages execute modules sequentially and track execution metrics.
// All Stage methods are thread-safe and can be called from multiple goroutines.
type Stage struct {
	name    string
	modules []core.Module
	hooks   *StageHooks
	metrics *StageMetrics
	enabled bool
	mu      sync.RWMutex
}

// NewStage creates a new pipeline stage with the given name and modules.
// The stage is enabled by default and has no hooks configured.
func NewStage(name string, modules []core.Module) *Stage {
	return &Stage{
		name:    name,
		modules: modules,
		hooks:   &StageHooks{},
		metrics: &StageMetrics{
			Name:        name,
			Status:      StagePending,
			ModuleCount: len(modules),
		},
		enabled: true,
	}
}

// Name returns the stage name
func (s *Stage) Name() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.name
}

// Modules returns a copy of the modules in this stage
func (s *Stage) Modules() []core.Module {
	s.mu.RLock()
	defer s.mu.RUnlock()
	modules := make([]core.Module, len(s.modules))
	copy(modules, s.modules)
	return modules
}

// SetHooks sets the lifecycle hooks for this stage
func (s *Stage) SetHooks(hooks *StageHooks) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if hooks != nil {
		s.hooks = hooks
	}
}

// BeforeStage sets the BeforeStage hook
func (s *Stage) BeforeStage(fn func(ctx *core.Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks.BeforeStage = fn
}

// AfterStage sets the AfterStage hook
func (s *Stage) AfterStage(fn func(ctx *core.Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks.AfterStage = fn
}

// OnError sets the OnError hook
func (s *Stage) OnError(fn func(ctx *core.Context, err error) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks.OnError = fn
}

// Enable enables the stage
func (s *Stage) Enable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = true
}

// Disable disables the stage
func (s *Stage) Disable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = false
}

// IsEnabled returns whether the stage is enabled
func (s *Stage) IsEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.enabled
}

// Metrics returns a copy of the stage metrics
func (s *Stage) Metrics() StageMetrics {
	s.metrics.mu.RLock()
	defer s.metrics.mu.RUnlock()

	// Return a copy without the mutex
	return StageMetrics{
		Name:            s.metrics.Name,
		Status:          s.metrics.Status,
		StartTime:       s.metrics.StartTime,
		EndTime:         s.metrics.EndTime,
		Duration:        s.metrics.Duration,
		ModuleCount:     s.metrics.ModuleCount,
		ModulesExecuted: s.metrics.ModulesExecuted,
		ModulesFailed:   s.metrics.ModulesFailed,
		Error:           s.metrics.Error,
	}
}

// Execute runs the stage's lifecycle:
//  1. Check if stage is enabled (skip if disabled)
//  2. Execute BeforeStage hook (fail if error)
//  3. Execute each module sequentially:
//     - Call module.Process(ctx)
//     - On error: call OnError hook (continue if returns nil, fail if returns error)
//  4. Execute AfterStage hook (fail if error)
//  5. Update metrics and return
//
// Returns error if any hook or module fails (unless OnError hook handles it)
func (s *Stage) Execute(ctx *core.Context) error {
	s.mu.Lock()
	if !s.enabled {
		s.mu.Unlock()
		// Log that stage was skipped
		ctx.Logger.Info("Skipping stage", slog.String("stage", s.name), slog.String("reason", "disabled"))
		s.metrics.mu.Lock()
		s.metrics.Status = StageSkipped
		s.metrics.mu.Unlock()
		return nil
	}
	s.mu.Unlock()

	// Initialize metrics
	s.metrics.mu.Lock()
	s.metrics.Status = StageRunning
	s.metrics.StartTime = time.Now()
	s.metrics.mu.Unlock()

	// Execute BeforeStage hook
	if s.hooks.BeforeStage != nil {
		ctx.Logger.Info("Executing BeforeStage hook", slog.String("stage", s.name))
		if err := s.hooks.BeforeStage(ctx); err != nil {
			s.metrics.mu.Lock()
			s.metrics.Status = StageFailed
			s.metrics.Error = fmt.Errorf("BeforeStage hook failed: %w", err)
			s.metrics.EndTime = time.Now()
			s.metrics.Duration = s.metrics.EndTime.Sub(s.metrics.StartTime)
			s.metrics.mu.Unlock()

			ctx.Logger.Error("BeforeStage hook failed", slog.String("stage", s.name), slog.Any("error", err))
			return s.metrics.Error
		}
	}

	// Execute modules
	modules := s.Modules()
	for _, module := range modules {
		ctx.Logger.Info("Processing module in stage", slog.String("stage", s.name), slog.String("module", module.Name()))

		if err := module.Process(ctx); err != nil {
			s.metrics.mu.Lock()
			s.metrics.ModulesFailed++
			s.metrics.mu.Unlock()

			ctx.Logger.Error("Module failed in stage",
				slog.String("stage", s.name),
				slog.String("module", module.Name()),
				slog.Any("error", err))

			// Call OnError hook
			if s.hooks.OnError != nil {
				ctx.Logger.Info("Executing OnError hook", slog.String("stage", s.name), slog.String("module", module.Name()))
				if hookErr := s.hooks.OnError(ctx, err); hookErr != nil {
					s.metrics.mu.Lock()
					s.metrics.Status = StageFailed
					s.metrics.Error = fmt.Errorf("module %s failed and OnError hook returned error: %w", module.Name(), hookErr)
					s.metrics.EndTime = time.Now()
					s.metrics.Duration = s.metrics.EndTime.Sub(s.metrics.StartTime)
					s.metrics.mu.Unlock()

					return s.metrics.Error
				}
				// OnError hook handled the error, continue to next module
				ctx.Logger.Info("OnError hook handled module failure, continuing stage", slog.String("stage", s.name))
				continue
			}

			// No error hook - stage fails
			s.metrics.mu.Lock()
			s.metrics.Status = StageFailed
			s.metrics.Error = err
			s.metrics.EndTime = time.Now()
			s.metrics.Duration = s.metrics.EndTime.Sub(s.metrics.StartTime)
			s.metrics.mu.Unlock()

			return fmt.Errorf("stage %s failed: module %s failed: %w", s.name, module.Name(), err)
		}

		s.metrics.mu.Lock()
		s.metrics.ModulesExecuted++
		s.metrics.mu.Unlock()
	}

	// Execute AfterStage hook
	if s.hooks.AfterStage != nil {
		ctx.Logger.Info("Executing AfterStage hook", slog.String("stage", s.name))
		if err := s.hooks.AfterStage(ctx); err != nil {
			s.metrics.mu.Lock()
			s.metrics.Status = StageFailed
			s.metrics.Error = fmt.Errorf("AfterStage hook failed: %w", err)
			s.metrics.EndTime = time.Now()
			s.metrics.Duration = s.metrics.EndTime.Sub(s.metrics.StartTime)
			s.metrics.mu.Unlock()

			ctx.Logger.Error("AfterStage hook failed", slog.String("stage", s.name), slog.Any("error", err))
			return s.metrics.Error
		}
	}

	// Mark as successful
	s.metrics.mu.Lock()
	s.metrics.Status = StageSuccess
	s.metrics.EndTime = time.Now()
	s.metrics.Duration = s.metrics.EndTime.Sub(s.metrics.StartTime)
	s.metrics.mu.Unlock()

	ctx.Logger.Info("Stage completed successfully", slog.String("stage", s.name), slog.Duration("duration", s.metrics.Duration))
	return nil
}
