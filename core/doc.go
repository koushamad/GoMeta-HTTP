// Package core provides the foundational runtime engine for GoMeta's module system.
//
// # Overview
//
// The core package implements the module execution pipeline, dependency resolution,
// shared context management, and event-driven communication between modules. It forms
// the backbone of GoMeta's modular architecture.
//
// # Key Components
//
// The core package provides several key abstractions:
//
//   - Module: Interface that all GoMeta modules must implement
//   - Runtime: Pipeline orchestrator that executes modules in dependency order
//   - Context: Thread-safe shared state for inter-module communication
//   - EventBus: Pub/sub system for loosely coupled module interaction
//   - Registry: DAG-based dependency resolver with circular dependency detection
//   - Transaction: Atomic updates to context data with commit/rollback support
//
// # Module Interface
//
// All GoMeta modules implement the Module interface:
//
//	type Module interface {
//	    Name() string                    // Unique identifier
//	    DependsOn() []string             // Module dependencies
//	    Priority() ModulePriority        // Execution priority (P0-P3)
//	    Init(ctx *Context) error         // Initialization
//	    Process(ctx *Context) error      // Main processing
//	    Shutdown(ctx *Context) error     // Cleanup
//	}
//
// # Dependency Ordering
//
// Modules declare dependencies via DependsOn(). The Registry uses Kahn's algorithm
// to perform topological sorting, automatically ordering modules and detecting
// circular dependencies.
//
// Example:
//
//	type MyModule struct{}
//
//	func (m *MyModule) DependsOn() []string {
//	    return []string{"parser"}  // Runs after parser completes
//	}
//
// # Priority Levels
//
// When modules have no dependency relationship, priority determines execution order:
//
//   - PriorityCritical (P0): Infrastructure modules (logging, config)
//   - PriorityHigh (P1): Core business logic (parser, generator)
//   - PriorityNormal (P2): Extension features (policy, admin UI)
//   - PriorityLow (P3): Optional enhancements
//
// # Context Management
//
// The Context provides thread-safe shared state that modules use to communicate:
//
//	// Store data
//	ctx.Set("models", parsedModels)
//
//	// Retrieve data
//	models, ok := ctx.Get("models")
//	if !ok {
//	    return fmt.Errorf("models not found in context")
//	}
//
// Context operations are thread-safe and can be called concurrently from multiple
// goroutines.
//
// # Event Bus
//
// The EventBus enables loosely coupled communication between modules:
//
//	// Subscribe to events
//	ctx.EventBus.Subscribe("parser.complete", func(data interface{}) {
//	    models := data.([]Model)
//	    // Process models
//	})
//
//	// Publish events
//	ctx.EventBus.Publish("parser.complete", parsedModels)
//
// Events are delivered asynchronously to all subscribers.
//
// # Transactions
//
// Transactions provide atomic updates to context data:
//
//	tx, err := ctx.BeginTransaction()
//	if err != nil {
//	    return err
//	}
//	defer tx.Rollback() // Automatic rollback if not committed
//
//	tx.Set("key1", value1)
//	tx.Set("key2", value2)
//
//	// Validate before commit
//	if err := validate(tx); err != nil {
//	    return err // Rollback happens automatically
//	}
//
//	return tx.Commit() // Apply changes atomically
//
// Transactions support nesting via savepoints for complex workflows.
//
// # Pipeline Execution
//
// The Runtime orchestrates module execution:
//
//	runtime := core.NewRuntime(cfg, logger)
//
//	// Register modules
//	runtime.Register(parser.New())
//	runtime.Register(generator.New())
//	runtime.Register(builder.New())
//
//	// Execute pipeline
//	if err := runtime.Execute(); err != nil {
//	    log.Fatalf("Pipeline failed: %v", err)
//	}
//
//	// Clean shutdown
//	defer runtime.Shutdown()
//
// # Error Handling
//
// All errors should be wrapped with context using fmt.Errorf with %w:
//
//	if err != nil {
//	    return fmt.Errorf("failed to process module %s: %w", name, err)
//	}
//
// The Runtime captures errors and can apply recovery strategies.
//
// # Thread Safety
//
// All core types are designed for concurrent use:
//
//   - Context: Protected by sync.RWMutex
//   - EventBus: Lock-free pub/sub implementation
//   - Registry: Immutable after validation
//   - Transaction: Isolated snapshots with MVCC
//
// # Configuration
//
// The core package loads configuration from YAML files:
//
//	cfg, err := core.LoadConfig("gometa.yaml")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// Configuration is validated before use. See VALIDATION.md for details.
//
// # Standard Events
//
// The core package defines standard lifecycle events:
//
//	EventBeforeParse    = "before.parse"
//	EventAfterParse     = "after.parse"
//	EventBeforeGenerate = "before.generate"
//	EventAfterGenerate  = "after.generate"
//	EventBeforeBuild    = "before.build"
//	EventAfterBuild     = "after.build"
//	EventModuleError    = "module.error"
//	EventModuleComplete = "module.complete"
//
// Modules should publish these events at appropriate lifecycle points.
//
// # Best Practices
//
//   - Always use ctx.Logger, never fmt.Println
//   - Always wrap errors with context
//   - Always check if context data exists before using it
//   - Always emit events for module completion
//   - Never modify shared state without synchronization
//   - Use transactions for multi-step atomic updates
//
// # See Also
//
//   - ARCHITECTURE.md: System architecture and design patterns
//   - CLAUDE.md: Development patterns and conventions
//   - MODULE_PRIORITY_SYSTEM.md: Priority system details
//   - CIRCULAR_DEPENDENCY_DETECTION.md: Dependency resolution
//
// # Examples
//
// See examples/api/basic/ for complete usage examples.
package core
