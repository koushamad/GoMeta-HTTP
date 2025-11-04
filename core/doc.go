// Package core provides the foundational components for the GoMeta-HTTP code generation framework.
//
// GoMeta-HTTP is a modular, extensible code generation system that transforms annotated Go structs
// into complete web applications with APIs, CLIs, dashboards, and database migrations. The core
// package implements the execution engine that orchestrates this transformation through a pipeline
// of independent, composable modules.
//
// # Architecture Overview
//
// The core package consists of several key components that work together to provide a robust,
// extensible module execution framework:
//
//	┌─────────────┐
//	│   Runtime   │  ← Orchestrates entire pipeline execution
//	└──────┬──────┘
//	       │
//	       ├─→ ┌──────────┐
//	       │   │ Registry │  ← DAG-based dependency resolution
//	       │   └──────────┘
//	       │
//	       ├─→ ┌─────────┐
//	       │   │ Context │  ← Thread-safe shared state
//	       │   └─────────┘
//	       │        │
//	       │        └─→ ┌──────────┐
//	       │            │ EventBus │  ← Pub/sub communication
//	       │            └──────────┘
//	       │
//	       └─→ ┌─────────┐
//	           │ Modules │  ← Implement pipeline stages
//	           └─────────┘
//
// # Core Components
//
// Module Interface
//
// The Module interface defines the contract for all pipeline stages. Every module implements
// six methods that provide complete lifecycle control:
//
//	type Module interface {
//	    Name() string                      // Unique identifier
//	    DependsOn() []string               // Dependency declarations
//	    Priority() int                     // Execution priority (0-3)
//	    Init(ctx *Context) error           // Initialization phase
//	    Process(ctx *Context) error        // Main work phase
//	    Shutdown(ctx *Context) error       // Cleanup phase
//	}
//
// Modules declare dependencies via DependsOn() which enables automatic ordering. The Runtime
// ensures all dependencies execute before dependent modules.
//
// Registry
//
// The Registry manages module registration and dependency resolution using a Directed Acyclic
// Graph (DAG). It validates dependency declarations, detects circular dependencies, and computes
// optimal execution order via topological sorting (Kahn's algorithm).
//
// Key capabilities:
//   - Automatic module ordering based on dependencies
//   - Circular dependency detection with cycle path reporting
//   - Priority-based ordering for independent modules
//   - Validation of module name uniqueness
//   - Support for parallel execution groups
//
// Runtime
//
// The Runtime orchestrates the complete pipeline execution lifecycle. It coordinates module
// initialization, execution, and shutdown while providing error recovery and stage management.
//
// Execution flow:
//   1. Module registration via Register()
//   2. Dependency validation via Registry.Validate()
//   3. Topological ordering via Registry.Order()
//   4. Parallel module initialization
//   5. Sequential module execution (dependency order)
//   6. Reverse-order shutdown (cleanup)
//
// The Runtime supports stage-based execution with hooks for lifecycle events (BeforeStage,
// AfterStage, OnError).
//
// Context
//
// The Context provides thread-safe shared state management for inter-module communication.
// It wraps a synchronized map with methods for safe concurrent access.
//
// Key features:
//   - Thread-safe Set/Get operations using RWMutex
//   - Type-safe retrieval with ok patterns
//   - Panic-on-missing alternative with MustGet
//   - Integrated EventBus for pub/sub patterns
//   - Configuration and Logger access
//
// Convention: Store data with module-prefixed keys to avoid collisions:
//
//	ctx.Set("parser.models", parsedModels)
//	ctx.Set("generator.output", generatedFiles)
//
// EventBus
//
// The EventBus implements a thread-safe publish/subscribe event system for loose coupling
// between modules. Modules can emit events without knowing which other modules consume them.
//
// Key features:
//   - Asynchronous event delivery (non-blocking publish)
//   - Multiple subscribers per event type
//   - Panic recovery for handlers
//   - Configurable execution timeout
//   - Metrics tracking (publishes, deliveries, errors, timeouts)
//
// Example event flow:
//
//	// Parser publishes completion event
//	ctx.EventBus.Publish("parser.complete", "parser", models)
//
//	// Generator subscribes to parser events
//	ctx.EventBus.Subscribe("parser.complete", func(event Event) {
//	    models := event.Data.([]Model)
//	    // Generate code from models
//	})
//
// DAG (Dependency Graph)
//
// The DAG component validates module dependencies and computes execution order. It detects
// cycles, validates node existence, and performs topological sorting with priority support.
//
// The algorithm:
//   - Constructs dependency graph from module declarations
//   - Validates no circular dependencies exist
//   - Computes topological order (dependencies first)
//   - Breaks ties using priority levels (0=highest, 3=lowest)
//   - Returns ordered module list or validation errors
//
// Configuration
//
// The Config component manages application configuration with validation. It supports multiple
// configuration sources (files, environment variables) and provides structured access to settings.
//
// Configuration structure:
//   - Project metadata (name, version, description)
//   - File paths (models, generated, templates)
//   - Logging configuration (level, format, outputs)
//   - Module-specific settings
//
// Logger
//
// The Logger provides structured logging built on Go's standard slog package. It supports
// multiple output formats (JSON, text), configurable log levels, and structured fields.
//
// Transaction
//
// The Transaction component enables atomic updates to context data. Multiple Set operations
// can be grouped into a transaction that either commits all changes or rolls back completely.
//
// Use transactions when multiple context updates must succeed or fail together.
//
// # Module Priority Levels
//
// Modules specify priority to influence execution order when no dependency relationship exists:
//
//	PriorityCritical (0) - Infrastructure (logging, config)
//	PriorityHigh     (1) - Core business logic (parser, generator)
//	PriorityNormal   (2) - Extensions (policy, admin, CLI)
//	PriorityLow      (3) - Optional features (metrics, profiling)
//
// Dependencies always override priority. Priority only matters when modules are independent.
//
// # Module Lifecycle
//
// Every module follows a consistent lifecycle managed by the Runtime:
//
// 1. Registration
//
// Modules register with the Runtime via Register(). The Registry validates uniqueness and
// records dependency relationships.
//
//	runtime.Register(parser.New())
//	runtime.Register(generator.New())
//
// 2. Validation
//
// Registry.Validate() checks for circular dependencies, missing dependencies, and invalid
// configurations. Errors prevent pipeline execution.
//
// 3. Ordering
//
// Registry.Order() computes topological execution order using Kahn's algorithm with priority
// tie-breaking. Returns ordered slice or error.
//
// 4. Initialization
//
// Runtime calls Init() on each module in order. Modules set up resources, validate configuration,
// and prepare for processing. Initialization errors abort pipeline execution.
//
// 5. Processing
//
// Runtime calls Process() on each module in dependency order. Modules perform their core work,
// read from context, write results to context, and emit events. Processing errors abort pipeline.
//
// 6. Shutdown
//
// Runtime calls Shutdown() on each module in reverse order. Modules clean up resources, close
// connections, and finalize output. Shutdown errors are logged but don't abort cleanup.
//
// # Usage Example
//
// Basic pipeline setup and execution:
//
//	package main
//
//	import (
//	    "log"
//	    "github.com/kousha/gometa/core"
//	    "github.com/kousha/gometa/modules/parser"
//	    "github.com/kousha/gometa/modules/generator"
//	)
//
//	func main() {
//	    // Load configuration
//	    cfg, err := core.LoadConfig("gometa.yaml")
//	    if err != nil {
//	        log.Fatal("Failed to load config:", err)
//	    }
//
//	    // Create logger
//	    logger := core.NewLogger(cfg.Logging)
//
//	    // Create runtime
//	    runtime := core.NewRuntime(cfg, logger)
//
//	    // Register modules (order doesn't matter - dependencies determine execution order)
//	    runtime.Register(parser.New())      // Parses Go structs
//	    runtime.Register(generator.New())   // Generates code from parsed models
//
//	    // Execute pipeline
//	    if err := runtime.Run(); err != nil {
//	        logger.Error("Pipeline execution failed", "error", err)
//	        return
//	    }
//
//	    logger.Info("Pipeline execution completed successfully")
//	}
//
// # Custom Module Implementation
//
// Implementing a custom module:
//
//	package mymodule
//
//	import "github.com/kousha/gometa/core"
//
//	type MyModule struct{}
//
//	func New() *MyModule {
//	    return &MyModule{}
//	}
//
//	// Name returns unique identifier
//	func (m *MyModule) Name() string {
//	    return "mymodule"
//	}
//
//	// DependsOn declares dependencies (runs after parser)
//	func (m *MyModule) DependsOn() []string {
//	    return []string{"parser"}
//	}
//
//	// Priority for tie-breaking (normal priority)
//	func (m *MyModule) Priority() int {
//	    return core.PriorityNormal
//	}
//
//	// Init prepares module for execution
//	func (m *MyModule) Init(ctx *core.Context) error {
//	    ctx.Logger.Info("Initializing mymodule")
//	    return nil
//	}
//
//	// Process performs main work
//	func (m *MyModule) Process(ctx *core.Context) error {
//	    // Get data from parser
//	    models, ok := ctx.Get("parser.models")
//	    if !ok {
//	        return fmt.Errorf("parser.models not found in context")
//	    }
//
//	    // Process the data
//	    result := m.processModels(models)
//
//	    // Store result
//	    ctx.Set("mymodule.output", result)
//
//	    // Emit completion event
//	    ctx.EventBus.Publish("mymodule.complete", "mymodule", result)
//
//	    ctx.Logger.Info("mymodule processing complete")
//	    return nil
//	}
//
//	// Shutdown cleans up resources
//	func (m *MyModule) Shutdown(ctx *core.Context) error {
//	    ctx.Logger.Info("Shutting down mymodule")
//	    return nil
//	}
//
// # Error Handling
//
// The core package follows Go error handling conventions with wrapped errors for context:
//
//	if err != nil {
//	    return fmt.Errorf("failed to validate dependencies: %w", err)
//	}
//
// Errors are categorized:
//   - Configuration errors: Invalid settings, missing files
//   - Dependency errors: Circular dependencies, missing modules
//   - Execution errors: Module initialization or processing failures
//   - Recovery errors: Panic recovery during module execution
//
// The Runtime recovers from panics in module methods and converts them to errors with
// stack traces for debugging.
//
// # Thread Safety
//
// All core components are designed for concurrent use:
//
//   - Context: RWMutex protects shared data map
//   - EventBus: RWMutex protects subscriber map, async event delivery
//   - Registry: Thread-safe after validation (read-only during execution)
//   - Runtime: Sequential module execution (no concurrent module processing)
//
// Modules should not assume parallel execution. The Runtime executes modules sequentially
// in dependency order.
//
// # Best Practices
//
// Module Development:
//   - Always implement all six Module interface methods
//   - Use descriptive, unique module names (lowercase, no spaces)
//   - Declare all dependencies explicitly in DependsOn()
//   - Check for required data in context with ok pattern
//   - Emit events for significant state changes
//   - Use ctx.Logger instead of fmt.Println or log.Print
//   - Return wrapped errors with context
//   - Clean up resources in Shutdown()
//
// Context Usage:
//   - Use module-prefixed keys: "modulename.key"
//   - Check ok before using retrieved values
//   - Don't store pointers to mutable data (race risk)
//   - Use transactions for atomic multi-key updates
//
// EventBus Usage:
//   - Use namespaced event names: "module.action"
//   - Keep handlers short and non-blocking
//   - Don't panic in handlers (will be recovered but logged)
//   - Use events for loose coupling, not critical data flow
//
// Configuration:
//   - Validate configuration in module Init()
//   - Don't modify Config after initialization
//   - Use Config.Get() for module-specific settings
//
// # Testing
//
// Test modules in isolation:
//
//	func TestMyModule(t *testing.T) {
//	    // Create test context
//	    cfg := core.DefaultConfig()
//	    logger := core.NewTestLogger() // Test logger (silent or buffered)
//	    ctx := core.NewContext(cfg, logger)
//
//	    // Create module
//	    module := New()
//
//	    // Test initialization
//	    if err := module.Init(ctx); err != nil {
//	        t.Fatalf("Init failed: %v", err)
//	    }
//
//	    // Setup test data
//	    ctx.Set("parser.models", testModels)
//
//	    // Test processing
//	    if err := module.Process(ctx); err != nil {
//	        t.Fatalf("Process failed: %v", err)
//	    }
//
//	    // Verify output
//	    output, ok := ctx.Get("mymodule.output")
//	    if !ok {
//	        t.Fatal("Expected output not found")
//	    }
//
//	    // Validate result
//	    // ... assertions ...
//
//	    // Test shutdown
//	    if err := module.Shutdown(ctx); err != nil {
//	        t.Fatalf("Shutdown failed: %v", err)
//	    }
//	}
//
// # Performance Considerations
//
//   - Context operations use RWMutex: prefer Get (read lock) over Set (write lock)
//   - EventBus is async: don't rely on events for synchronous data flow
//   - Module ordering is O(V+E) where V=modules, E=dependencies (efficient)
//   - Large data in context: consider storing references not copies
//
// # Related Documentation
//
// For detailed information on specific topics:
//   - Development patterns: See CLAUDE.md
//   - System architecture: See ARCHITECTURE.md
//   - Module specifications: See docs/TECHNICAL/MODULES.md
//   - Configuration: See VALIDATION.md
//   - Logging system: See LOGGING.md
//
// # Package Dependencies
//
// External dependencies:
//   - log/slog: Structured logging
//   - sync: Thread synchronization primitives
//   - time: Time operations for events and timeouts
//
// Internal dependencies:
//   - errors: Enhanced error types and recovery
//
// No external third-party dependencies are used in the core package to maintain
// simplicity and reduce version conflicts.
package core
