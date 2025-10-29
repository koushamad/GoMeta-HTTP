package core

// Predefined lifecycle event names
// These constants ensure type safety and prevent typos in event publishing
// and subscription throughout the GoMeta pipeline

const (
	// Module lifecycle events - fired during module processing

	// EventBeforeParse is published before the parser module starts processing
	// Data payload: map with "model_dir" key
	EventBeforeParse = "before.parse"

	// EventAfterParse is published after parser completes successfully
	// Data payload: parsed models array
	EventAfterParse = "after.parse"

	// EventBeforeGenerate is published before the generator module starts
	// Data payload: map with generation configuration
	EventBeforeGenerate = "before.generate"

	// EventAfterGenerate is published after generator completes successfully
	// Data payload: map with generated files information
	EventAfterGenerate = "after.generate"

	// EventBeforeBuild is published before the builder module starts
	// Data payload: map with build configuration
	EventBeforeBuild = "before.build"

	// EventAfterBuild is published after builder completes successfully
	// Data payload: map with build artifacts information
	EventAfterBuild = "after.build"

	// Module status events - fired during module lifecycle

	// EventModuleError is published when any module encounters an error
	// Data payload: error object or error message
	EventModuleError = "module.error"

	// EventModuleComplete is published when any module completes successfully
	// Data payload: module name and execution duration
	EventModuleComplete = "module.complete"
)

// Usage Example:
//
// Publishing an event:
//   ctx.EventBus.Publish(core.EventAfterParse, "parser", models)
//
// Subscribing to an event:
//   ctx.EventBus.Subscribe(core.EventAfterParse, func(event core.Event) {
//       models := event.Data.([]Model)
//       log.Printf("Received %d models", len(models))
//   })
