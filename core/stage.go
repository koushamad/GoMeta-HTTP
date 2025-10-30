package core

import (
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// StageHooks defines callback functions for stage lifecycle events
type StageHooks struct {
	// BeforeStage is called before executing the stage's modules
	BeforeStage func(ctx *Context) error
	// AfterStage is called after successfully executing all the stage's modules
	AfterStage func(ctx *Context) error
	// OnError is called when a module in the stage fails
	OnError func(ctx *Context, err error) error
}

// StageMetrics tracks execution statistics for a stage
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

// Stage represents a logical pipeline stage containing multiple modules
type Stage struct {
	name    string
	modules []Module
	hooks   *StageHooks
	metrics *StageMetrics
	enabled bool
	mu      sync.RWMutex
}

// NewStage creates a new pipeline stage with the given name and modules
func NewStage(name string, modules []Module) *Stage {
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
func (s *Stage) Modules() []Module {
	s.mu.RLock()
	defer s.mu.RUnlock()
	modules := make([]Module, len(s.modules))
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
func (s *Stage) BeforeStage(fn func(ctx *Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks.BeforeStage = fn
}

// AfterStage sets the AfterStage hook
func (s *Stage) AfterStage(fn func(ctx *Context) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks.AfterStage = fn
}

// OnError sets the OnError hook
func (s *Stage) OnError(fn func(ctx *Context, err error) error) {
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

// Execute runs the stage's lifecycle: BeforeStage hook -> modules -> AfterStage hook
// If any module fails, the OnError hook is called and the stage stops
func (s *Stage) Execute(ctx *Context) error {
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

// StageManager manages a collection of pipeline stages
type StageManager struct {
	stages  []*Stage
	metrics map[string]*StageMetrics
	mu      sync.RWMutex
}

// NewStageManager creates a new stage manager
func NewStageManager() *StageManager {
	return &StageManager{
		stages:  make([]*Stage, 0),
		metrics: make(map[string]*StageMetrics),
	}
}

// AddStage adds a stage to the manager
func (sm *StageManager) AddStage(stage *Stage) error {
	if stage == nil {
		return fmt.Errorf("cannot add nil stage")
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Check for duplicate stage names
	for _, existing := range sm.stages {
		if existing.Name() == stage.Name() {
			return fmt.Errorf("stage with name '%s' already registered", stage.Name())
		}
	}

	sm.stages = append(sm.stages, stage)
	return nil
}

// GetStage retrieves a stage by name
func (sm *StageManager) GetStage(name string) (*Stage, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	for _, stage := range sm.stages {
		if stage.Name() == name {
			return stage, true
		}
	}
	return nil, false
}

// AllStages returns all registered stages
func (sm *StageManager) AllStages() []*Stage {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	stages := make([]*Stage, len(sm.stages))
	copy(stages, sm.stages)
	return stages
}

// ExecuteAll executes all enabled stages sequentially
// Returns error if any stage fails (unless error is handled by that stage's OnError hook)
func (sm *StageManager) ExecuteAll(ctx *Context) error {
	stages := sm.AllStages()

	for _, stage := range stages {
		ctx.Logger.Info("Starting stage", slog.String("stage", stage.Name()))

		if err := stage.Execute(ctx); err != nil {
			ctx.Logger.Error("Stage execution failed", slog.String("stage", stage.Name()), slog.Any("error", err))
			return err
		}

		ctx.Logger.Info("Stage completed", slog.String("stage", stage.Name()))
	}

	return nil
}

// GetMetrics returns metrics for all stages
func (sm *StageManager) GetMetrics() map[string]StageMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	metrics := make(map[string]StageMetrics)
	for _, stage := range sm.stages {
		metrics[stage.Name()] = stage.Metrics()
	}
	return metrics
}

// Summary returns a summary of all stage metrics
func (sm *StageManager) Summary() map[string]interface{} {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	totalDuration := time.Duration(0)
	successCount := 0
	failedCount := 0
	skippedCount := 0
	totalModules := 0
	totalExecutedModules := 0

	stageMetrics := make([]map[string]interface{}, 0)

	for _, stage := range sm.stages {
		metrics := stage.Metrics()
		totalDuration += metrics.Duration
		totalModules += metrics.ModuleCount
		totalExecutedModules += metrics.ModulesExecuted

		switch metrics.Status {
		case StageSuccess:
			successCount++
		case StageFailed:
			failedCount++
		case StageSkipped:
			skippedCount++
		}

		stageMetrics = append(stageMetrics, map[string]interface{}{
			"name":              metrics.Name,
			"status":            string(metrics.Status),
			"duration_ms":       metrics.Duration.Milliseconds(),
			"modules_executed":  metrics.ModulesExecuted,
			"modules_failed":    metrics.ModulesFailed,
			"modules_total":     metrics.ModuleCount,
		})
	}

	return map[string]interface{}{
		"total_stages":           len(sm.stages),
		"successful_stages":      successCount,
		"failed_stages":          failedCount,
		"skipped_stages":         skippedCount,
		"total_duration_ms":      totalDuration.Milliseconds(),
		"total_modules":          totalModules,
		"total_executed_modules": totalExecutedModules,
		"stages":                 stageMetrics,
	}
}
