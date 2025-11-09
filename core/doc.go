// Package core provides the foundational runtime engine for GoMeta's module system.
//
// # Overview
//
// The core package serves as the public API layer for GoMeta's modular architecture.
// It provides interfaces, base implementations, and compatibility helpers that wrap
// the internal implementation packages. This design ensures a stable public API while
// allowing internal refactoring.
//
// # Key Components
//
// The core package provides several key abstractions:
//
//   - Module: Interface that all GoMeta modules must implement
//   - BaseModule: Default implementation reducing boilerplate code
//   - BaseConfig: Common configuration fields for modules
//   - CoreError/ModuleError: Structured error types with context
//   - Registry: DAG-based dependency resolver with circular dependency detection
//   - Context: Thread-safe shared state (via internal/context)
//   - Runtime: Pipeline orchestrator (via internal/runtime)
//   - EventBus: Pub/sub system (via internal/events)
//
// # Module Interface
//
// All GoMeta modules implement the Module interface:
//
//	type Module interface {
//	    Name() string                    // Unique identifier
//	    DependsOn() []string             // Module dependencies
//	    Priority() int                   // Execution priority (0-3)
//	    Init(ctx *Context) error         // Initialization
//	    Process(ctx *Context) error      // Main processing
//	    Shutdown(ctx *Context) error     // Cleanup
//	}
//
// # BaseModule - Reducing Boilerplate
//
// Most modules don't need custom initialization or shutdown logic. BaseModule provides
// sensible defaults so you only implement what you need:
//
//	type MyModule struct {
//	    *BaseModule
//	    // your fields
//	}
//
//	func NewMyModule() *MyModule {
//	    return &MyModule{
//	        BaseModule: NewBaseModule("mymodule").
//	            WithDependencies("parser").
//	            WithPriority(PriorityHigh),
//	    }
//	}
//
//	// Only implement Process - Init/Shutdown use BaseModule defaults
//	func (m *MyModule) Process(ctx *Context) error {
//	    ctx.Logger.Info("Processing", "module", m.Name())
//	    // Your implementation
//	    return nil
//	}
//
// Benefits:
//   - No-op Init/Shutdown by default (override if needed)
//   - Fluent API for dependencies and priority
//   - Process() must be implemented (panics otherwise)
//   - Thread-safe and immutable after construction
//
// # BaseConfig - Common Configuration
//
// BaseConfig provides standard configuration fields that all modules can use:
//
//	type MyModuleConfig struct {
//	    *BaseConfig
//	    CustomField string
//	}
//
//	cfg := NewBaseConfig().
//	    WithEnabled(true).
//	    WithTimeout(1 * time.Minute).
//	    WithSetting("key", "value")
//
// BaseConfig includes:
//   - Enabled: Whether the module is active (default: true)
//   - Timeout: Operation timeout (default: 30s)
//   - Settings: Arbitrary key-value configuration
//   - Validate() method ensuring timeout > 0
//
// The fluent API returns new instances (immutable pattern) ensuring thread-safety.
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
// The core package provides structured error types for better debugging:
//
// CoreError for framework-level operations:
//
//	err := NewCoreError("LoadConfig", "failed to parse YAML", parseErr).
//	    WithContext("file", "gometa.yaml").
//	    WithContext("line", 42)
//
// ModuleError for module lifecycle failures:
//
//	err := NewModuleError("parser", "Process", "AST parsing failed", parseErr).
//	    WithContext("file", "models/user.go").
//	    WithContext("struct", "User")
//
// Both error types:
//   - Support error wrapping (implement Unwrap() for errors.Is/As)
//   - Provide structured context via WithContext() method chaining
//   - Include operation/phase information in error messages
//   - Return context as maps for logging and debugging
//
// For simple errors, standard wrapping still works:
//
//	if err != nil {
//	    return fmt.Errorf("failed to process module %s: %w", name, err)
//	}
//
// The Runtime captures all errors and can apply recovery strategies.
//
// # Thread Safety
//
// All core types are designed for concurrent use:
//
//   - BaseModule: Immutable after construction (thread-safe)
//   - BaseConfig: Immutable pattern (With* methods return new instances)
//   - CoreError/ModuleError: Thread-safe context storage
//   - Registry: Protected by sync.RWMutex for concurrent access
//   - Context: Thread-safe (via internal/context with RWMutex)
//   - EventBus: Lock-free pub/sub (via internal/events)
//   - Transaction: Isolated snapshots with MVCC (via internal/context)
//
// # Configuration
//
// The core package provides compatibility helpers for configuration:
//
//	// Get default configuration
//	cfg := core.DefaultConfig()
//
//	// Create logger from config
//	logger := core.NewLogger(cfg.Logging)
//
//	// Create context
//	ctx := core.NewContext(cfg, logger)
//
// Configuration loading is handled by internal/config package.
// The core package exposes type aliases and helpers for backward compatibility.
// See internal/config documentation for full configuration details.
//
// # Standard Events
//
// The core package defines standard lifecycle events:
//
//	EventBeforeParse    = "parser.before"
//	EventAfterParse     = "parser.after"
//	EventBeforeGenerate = "generator.before"
//	EventAfterGenerate  = "generator.after"
//	EventBeforeBuild    = "builder.before"
//	EventAfterBuild     = "builder.after"
//
// Modules should publish these events at appropriate lifecycle points.
// Additional custom events can be defined by individual modules.
//
// # Best Practices
//
//   - Use BaseModule to reduce boilerplate (embed and override Process)
//   - Use BaseConfig for common configuration fields
//   - Use CoreError/ModuleError for structured error reporting
//   - Always use ctx.Logger, never fmt.Println
//   - Always wrap errors with context (WithContext() or fmt.Errorf %w)
//   - Always check if context data exists before using it
//   - Always emit events for module completion
//   - Never modify shared state without synchronization
//   - Use transactions for multi-step atomic updates
//   - Leverage immutable patterns (BaseModule, BaseConfig) for thread safety
//
// # Package Structure
//
// The core package has been refactored to use internal packages:
//
//   - core/ (this package): Public API with interfaces and base types
//   - internal/runtime: Runtime execution engine
//   - internal/context: Thread-safe context and transactions
//   - internal/events: Event bus pub/sub system
//   - internal/config: Configuration loading and validation
//   - internal/logger: Structured logging adapters
//   - internal/dag: Dependency graph and topological sorting
//   - internal/pipeline: Pipeline stage coordination
//   - internal/registry: Module registry (future)
//
// The core package provides type aliases and compatibility helpers ensuring
// a stable public API while allowing internal refactoring.
//
// # See Also
//
//   - ARCHITECTURE.md: System architecture and design patterns
//   - CLAUDE.md: Development patterns and conventions
//   - docs/MODULE_PRIORITY_SYSTEM.md: Priority system details
//   - docs/CIRCULAR_DEPENDENCY_DETECTION.md: Dependency resolution
//   - internal/*/doc.go: Internal package documentation
//
// # Examples
//
// See examples/api/basic/ for complete usage examples.
// See core/*_test.go for unit test examples.
// See core/module_example_test.go for godoc examples.
package core
