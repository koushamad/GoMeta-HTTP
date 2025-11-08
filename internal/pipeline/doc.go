/*
Package pipeline provides stage-based execution orchestration for GoMeta.

A Stage represents a logical group of modules that execute sequentially with
lifecycle hooks and metrics tracking. Stages are thread-safe and can be
executed concurrently.

# Basic Usage

	modules := []core.Module{parser, generator, writer}
	stage := pipeline.NewStage("generation", modules)

	if err := stage.Execute(ctx); err != nil {
		return fmt.Errorf("stage failed: %w", err)
	}

# Lifecycle Hooks

Stages support three lifecycle hooks for custom behavior:

BeforeStage - Called before executing any modules:

	stage.BeforeStage(func(ctx *core.Context) error {
		ctx.Logger.Info("Starting generation stage")
		return nil
	})

AfterStage - Called after all modules complete successfully:

	stage.AfterStage(func(ctx *core.Context) error {
		ctx.Logger.Info("Generation stage complete")
		return nil
	})

OnError - Called when a module fails, enables custom error handling:

	stage.OnError(func(ctx *core.Context, err error) error {
		ctx.Logger.Error("Module failed", err)
		return nil  // Return nil to continue with next module
	})

# Error Handling

When a module fails during stage execution:

1. If OnError hook is configured and returns nil, execution continues
2. If OnError hook returns an error, the stage fails immediately
3. If no OnError hook is configured, the stage fails immediately

# Metrics Tracking

Stages automatically track execution metrics:

	metrics := stage.Metrics()
	fmt.Printf("Status: %s\n", metrics.Status)
	fmt.Printf("Duration: %s\n", metrics.Duration)
	fmt.Printf("Modules Executed: %d/%d\n", metrics.ModulesExecuted, metrics.ModuleCount)

# Conditional Execution

Stages can be enabled or disabled:

	stage.Disable()  // Stage will be skipped during execution
	stage.Enable()   // Re-enable the stage

	if stage.IsEnabled() {
		// Stage will execute
	}

# Thread Safety

All Stage methods are thread-safe and can be called from multiple goroutines.
Metrics are tracked with RWMutex for concurrent read access with exclusive write access.

# Stage Coordinator

Use Coordinator to manage multiple stages:

	coordinator := pipeline.NewCoordinator()
	coordinator.AddStage(parseStage)
	coordinator.AddStage(generateStage)
	coordinator.AddStage(writeStage)

	if err := coordinator.ExecuteAll(ctx); err != nil {
		return fmt.Errorf("pipeline failed: %w", err)
	}

# Architecture

Stages use dependency inversion to avoid tight coupling with the core package:

  - Stage depends on core.Module interface (satisfied externally)
  - Stage uses core.Context as parameter (no import coupling)
  - Zero circular dependencies

This design enables clean separation of concerns and maintainability.
*/
package pipeline
