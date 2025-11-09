package core

// Event name constants for module lifecycle events.
// These events are published by modules to the EventBus for coordination.

const (
	// EventBeforeParse is published before parsing begins
	EventBeforeParse = "parser.before"

	// EventAfterParse is published after parsing completes
	EventAfterParse = "parser.after"

	// EventBeforeGenerate is published before code generation begins
	EventBeforeGenerate = "generator.before"

	// EventAfterGenerate is published after code generation completes
	EventAfterGenerate = "generator.after"

	// EventBeforeBuild is published before building begins
	EventBeforeBuild = "builder.before"

	// EventAfterBuild is published after building completes
	EventAfterBuild = "builder.after"
)
