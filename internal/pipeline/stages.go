package pipeline

import (
	"fmt"

	"github.com/kousha/gometa/core"
)

// StageDefinition represents a standard pipeline stage configuration.
// Stage definitions provide pre-configured stages with standard hooks
// for common pipeline phases.
type StageDefinition struct {
	Name        string
	Description string
	Modules     []core.Module
	Hooks       *StageHooks
}

// NewInitStage creates a standard initialization stage.
// The Init stage is responsible for module initialization and setup.
//
// Standard hooks:
//   - BeforeStage: Log pipeline initialization start
//   - AfterStage: Log initialization completion
//   - OnError: Log initialization errors and stop pipeline
//
// This stage should be first in the pipeline.
func NewInitStage(modules []core.Module) *Stage {
	stage := NewStage("init", modules)

	hooks := &StageHooks{
		BeforeStage: func(ctx *core.Context) error {
			ctx.Logger.Info("Starting initialization stage")
			ctx.Set("pipeline.phase", "init")
			return nil
		},
		AfterStage: func(ctx *core.Context) error {
			ctx.Logger.Info("Initialization stage completed successfully")
			return nil
		},
		OnError: func(ctx *core.Context, err error) error {
			ctx.Logger.Error("Initialization stage failed - pipeline cannot continue", "error", err)
			// Return error to stop pipeline - initialization is critical
			return fmt.Errorf("initialization failed: %w", err)
		},
	}

	stage.SetHooks(hooks)
	return stage
}

// NewValidateStage creates a standard validation stage.
// The Validate stage is responsible for validating configuration,
// dependencies, and prerequisites before processing.
//
// Standard hooks:
//   - BeforeStage: Log validation start
//   - AfterStage: Log validation completion
//   - OnError: Log validation errors and stop pipeline
//
// This stage should run after initialization, before processing.
func NewValidateStage(modules []core.Module) *Stage {
	stage := NewStage("validate", modules)

	hooks := &StageHooks{
		BeforeStage: func(ctx *core.Context) error {
			ctx.Logger.Info("Starting validation stage")
			ctx.Set("pipeline.phase", "validate")
			return nil
		},
		AfterStage: func(ctx *core.Context) error {
			ctx.Logger.Info("Validation stage completed successfully")
			ctx.Set("pipeline.validated", true)
			return nil
		},
		OnError: func(ctx *core.Context, err error) error {
			ctx.Logger.Error("Validation stage failed - pipeline cannot continue", "error", err)
			// Return error to stop pipeline - validation failures are critical
			return fmt.Errorf("validation failed: %w", err)
		},
	}

	stage.SetHooks(hooks)
	return stage
}

// NewProcessStage creates a standard processing stage.
// The Process stage is responsible for the main work of the pipeline,
// such as parsing, generating, transforming data.
//
// Standard hooks:
//   - BeforeStage: Log processing start
//   - AfterStage: Log processing completion
//   - OnError: Log processing errors and stop pipeline
//
// This stage should run after validation, before finalization.
func NewProcessStage(modules []core.Module) *Stage {
	stage := NewStage("process", modules)

	hooks := &StageHooks{
		BeforeStage: func(ctx *core.Context) error {
			ctx.Logger.Info("Starting processing stage")
			ctx.Set("pipeline.phase", "process")

			// Verify validation completed
			validated, ok := ctx.Get("pipeline.validated")
			if !ok || validated != true {
				return fmt.Errorf("processing stage requires validation to complete first")
			}

			return nil
		},
		AfterStage: func(ctx *core.Context) error {
			ctx.Logger.Info("Processing stage completed successfully")
			ctx.Set("pipeline.processed", true)
			return nil
		},
		OnError: func(ctx *core.Context, err error) error {
			ctx.Logger.Error("Processing stage failed", "error", err)
			// Return error to stop pipeline - processing failures are critical
			return fmt.Errorf("processing failed: %w", err)
		},
	}

	stage.SetHooks(hooks)
	return stage
}

// NewFinalizeStage creates a standard finalization stage.
// The Finalize stage is responsible for cleanup, output generation,
// and finalizing the pipeline results.
//
// Standard hooks:
//   - BeforeStage: Log finalization start
//   - AfterStage: Log finalization completion
//   - OnError: Log finalization errors but continue (best effort)
//
// This stage should be last in the pipeline.
// Unlike other stages, finalization errors don't stop the pipeline
// by default (best effort cleanup).
func NewFinalizeStage(modules []core.Module) *Stage {
	stage := NewStage("finalize", modules)

	hooks := &StageHooks{
		BeforeStage: func(ctx *core.Context) error {
			ctx.Logger.Info("Starting finalization stage")
			ctx.Set("pipeline.phase", "finalize")

			// Verify processing completed
			processed, ok := ctx.Get("pipeline.processed")
			if !ok || processed != true {
				ctx.Logger.Warn("Finalization stage running without successful processing")
			}

			return nil
		},
		AfterStage: func(ctx *core.Context) error {
			ctx.Logger.Info("Finalization stage completed successfully")
			ctx.Set("pipeline.complete", true)
			return nil
		},
		OnError: func(ctx *core.Context, err error) error {
			ctx.Logger.Error("Finalization stage encountered error - continuing with best effort", "error", err)
			// Return nil to continue - finalization is best effort
			// We log the error but don't stop the pipeline
			return nil
		},
	}

	stage.SetHooks(hooks)
	return stage
}

// NewCustomStage creates a custom stage with user-provided hooks.
// This allows users to define their own stages with custom behavior
// while still benefiting from the stage abstraction.
//
// Example:
//
//	stage := NewCustomStage("custom", modules, &StageHooks{
//	    BeforeStage: func(ctx *core.Context) error {
//	        // Custom setup
//	        return nil
//	    },
//	    AfterStage: func(ctx *core.Context) error {
//	        // Custom cleanup
//	        return nil
//	    },
//	    OnError: func(ctx *core.Context, err error) error {
//	        // Custom error handling
//	        return err
//	    },
//	})
func NewCustomStage(name string, modules []core.Module, hooks *StageHooks) *Stage {
	stage := NewStage(name, modules)
	if hooks != nil {
		stage.SetHooks(hooks)
	}
	return stage
}

// StandardPipeline creates a pipeline with standard stages in the correct order.
// This is a convenience function for creating a typical pipeline with all
// standard stages: Init → Validate → Process → Finalize
//
// Parameters:
//   - initModules: Modules to run during initialization
//   - validateModules: Modules to run during validation
//   - processModules: Modules to run during processing
//   - finalizeModules: Modules to run during finalization
//
// Returns a coordinator with all stages configured and ready to execute.
//
// Example:
//
//	coordinator := StandardPipeline(
//	    []core.Module{configModule, loggerModule},
//	    []core.Module{validatorModule},
//	    []core.Module{parserModule, generatorModule},
//	    []core.Module{writerModule, cleanupModule},
//	)
//	err := coordinator.ExecuteAll(ctx)
func StandardPipeline(initModules, validateModules, processModules, finalizeModules []core.Module) *Coordinator {
	coordinator := NewCoordinator()

	// Add stages in execution order
	if len(initModules) > 0 {
		coordinator.AddStage(NewInitStage(initModules))
	}

	if len(validateModules) > 0 {
		coordinator.AddStage(NewValidateStage(validateModules))
	}

	if len(processModules) > 0 {
		coordinator.AddStage(NewProcessStage(processModules))
	}

	if len(finalizeModules) > 0 {
		coordinator.AddStage(NewFinalizeStage(finalizeModules))
	}

	return coordinator
}
