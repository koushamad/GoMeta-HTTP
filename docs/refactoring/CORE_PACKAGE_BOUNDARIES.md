# Core Package Boundaries

**Task**: 0.2.2 (Issue #236) | **Status**: ✅ Complete | **Date**: November 7, 2025

## Overview

This document defines the boundaries, responsibilities, and public APIs for all core packages in GoMeta-HTTP. These definitions guide the core package refactoring from a monolithic 3,153 LOC package into 10 cohesive subpackages.

---

## Design Principles

1. **Single Responsibility**: Each package does one thing well
2. **Clear Interfaces**: Public APIs are minimal and well-defined
3. **Dependency Hierarchy**: Lower layers don't depend on higher layers
4. **Information Hiding**: Internal details are private to the package
5. **Testability**: Each package can be tested in isolation

---

## Package Hierarchy

```
Layer 0 (Foundation):
  - internal/logger/        # Logging interface
  - internal/dag/           # Dependency graph

Layer 1 (State & Configuration):
  - internal/context/       # Shared state
  - internal/events/        # Event system
  - internal/config/        # Configuration

Layer 2 (Module Management):
  - internal/registry/      # Module registration
  - internal/pipeline/      # Pipeline execution

Layer 3 (Orchestration):
  - internal/runtime/       # Module orchestration

Layer 4 (Public Interface):
  - core/                   # Public module interface
```

**Dependency Rule**: Packages can only depend on packages in lower layers.

---

## 1. core/ Package

### Responsibility

Public API for module developers. Defines the module interface and base types that all modules must implement.

### Public API

```go
// Module interface - ALL modules must implement this
type Module interface {
    Name() string
    Priority() int
    Dependencies() []string
    Init(ctx Context) error
    Process(ctx Context) error
    Shutdown(ctx Context) error
}

// BaseModule - Common module implementation
type BaseModule struct {
    name     string
    priority int
    deps     []string
}

func (b *BaseModule) Name() string { return b.name }
func (b *BaseModule) Priority() int { return b.priority }
func (b *BaseModule) Dependencies() []string { return b.deps }

// BaseConfig - Common configuration
type BaseConfig struct {
    Enabled  bool
    Timeout  time.Duration
    Settings map[string]interface{}
}

func (c *BaseConfig) Validate() error { /* common validation */ }

// Priority constants
const (
    PriorityHighest = 100
    PriorityHigh    = 75
    PriorityNormal  = 50
    PriorityLow     = 25
    PriorityLowest  = 0
)

// Core error types
type ModuleError struct {
    Module  string
    Stage   string
    Err     error
}

func (e *ModuleError) Error() string
func (e *ModuleError) Unwrap() error
```

### Internal Dependencies

- None (public interface only)

### Package Size

~500 LOC

### Files

```
core/
├── module.go        # Module interface (150 LOC)
├── base_module.go   # Base module implementation (150 LOC)
├── base_config.go   # Base configuration (150 LOC)
└── errors.go        # Core error types (50 LOC)
```

---

## 2. internal/runtime/ Package

### Responsibility

High-level module orchestration. Manages the entire module lifecycle from registration to shutdown.

### Public API

```go
// Runtime orchestrates module execution
type Runtime struct {
    // Internal fields unexported
}

func NewRuntime() *Runtime

// Module registration
func (r *Runtime) RegisterModule(m core.Module) error
func (r *Runtime) RegisterModules(modules ...core.Module) error

// Execution modes
func (r *Runtime) UseStages() *Runtime  // Enable stage-based execution
func (r *Runtime) Run() error           // Execute modules

// Lifecycle
func (r *Runtime) Shutdown() error
```

### Internal Dependencies

- `internal/registry` - Module registration
- `internal/pipeline` - Stage execution
- `internal/dag` - Dependency resolution
- `internal/context` - Shared state
- `internal/logger` - Logging

### Package Size

~400 LOC

### Files

```
internal/runtime/
├── runtime.go       # Runtime orchestrator (200 LOC)
├── executor.go      # Execution logic (200 LOC)
└── runtime_test.go
```

### Implementation Notes

- Runtime creates Registry, Pipeline, Context, DAG
- Resolves dependencies using DAG
- Delegates execution to Pipeline
- Handles top-level error reporting

---

## 3. internal/registry/ Package

### Responsibility

Thread-safe module registration and discovery. Manages the collection of registered modules.

### Public API

```go
// Registry stores and manages modules
type Registry struct {
    // Internal fields unexported
}

func NewRegistry() *Registry

// Module management
func (r *Registry) Register(m core.Module) error
func (r *Registry) Get(name string) (core.Module, error)
func (r *Registry) Has(name string) bool
func (r *Registry) All() []core.Module
func (r *Registry) Count() int

// Generic registry for other uses
type GenericRegistry[T any] struct {
    items map[string]T
    mu    sync.RWMutex
}

func NewGenericRegistry[T any]() *GenericRegistry[T]
func (r *GenericRegistry[T]) Register(name string, item T) error
func (r *GenericRegistry[T]) Get(name string) (T, error)
func (r *GenericRegistry[T]) All() []T
```

### Internal Dependencies

- None (foundation layer)

### Package Size

~300 LOC

### Files

```
internal/registry/
├── registry.go      # Module registry (200 LOC)
├── generic.go       # Generic registry (100 LOC)
└── registry_test.go
```

### Thread Safety

- All methods are thread-safe (RWMutex)
- Safe for concurrent registration/access

---

## 4. internal/pipeline/ Package

### Responsibility

Stage-based pipeline execution. Coordinates module execution across defined stages.

### Public API

```go
// Stage represents execution stage
type Stage string

const (
    StageInit     Stage = "init"
    StageValidate Stage = "validate"
    StageProcess  Stage = "process"
    StageFinalize Stage = "finalize"
)

// Pipeline executes modules in stages
type Pipeline struct {
    // Internal fields unexported
}

func NewPipeline() *Pipeline

// Stage management
func (p *Pipeline) AddStage(name Stage) *Pipeline
func (p *Pipeline) Execute(modules []core.Module, ctx context.Context) error

// Coordinator manages stage transitions
type Coordinator struct {
    // Internal fields unexported
}

func NewCoordinator() *Coordinator
func (c *Coordinator) CoordinateStage(stage Stage, modules []core.Module) error
```

### Internal Dependencies

- `internal/context` - Shared state
- `internal/events` - Event publishing

### Package Size

~500 LOC

### Files

```
internal/pipeline/
├── stage.go         # Stage management (250 LOC)
├── coordinator.go   # Stage coordination (250 LOC)
└── pipeline_test.go
```

### Execution Flow

1. Init stage: All modules initialized
2. Validate stage: Validation checks
3. Process stage: Main module logic
4. Finalize stage: Cleanup, output

---

## 5. internal/context/ Package

### Responsibility

Thread-safe shared state management with MVCC transaction support.

### Public API

```go
// Context provides shared state for modules
type Context struct {
    // Internal fields unexported
}

func NewContext() *Context

// Key-value storage
func (c *Context) Set(key string, value interface{})
func (c *Context) Get(key string) interface{}
func (c *Context) Has(key string) bool
func (c *Context) Delete(key string)
func (c *Context) Keys() []string

// Typed getters
func (c *Context) GetString(key string) (string, error)
func (c *Context) GetInt(key string) (int, error)
func (c *Context) GetBool(key string) (bool, error)

// Access to other systems
func (c *Context) Logger() logger.Logger
func (c *Context) EventBus() *events.EventBus

// Transaction support (MVCC)
func (c *Context) BeginTransaction() *Transaction

// Transaction provides atomic state changes
type Transaction struct {
    // Internal fields unexported
}

func (tx *Transaction) Set(key string, value interface{})
func (tx *Transaction) Get(key string) interface{}
func (tx *Transaction) Commit()
func (tx *Transaction) Rollback()

// Typed context keys (recommended pattern)
type ContextKey string

const (
    KeyParserAST     ContextKey = "parser.ast"
    KeyParserConfig  ContextKey = "parser.config"
    KeyGeneratorPlan ContextKey = "generator.plan"
    // ... more keys
)
```

### Internal Dependencies

- `internal/logger` - Logger access
- `internal/events` - EventBus access

### Package Size

~500 LOC

### Files

```
internal/context/
├── context.go       # Context implementation (200 LOC)
├── keys.go          # Typed context keys (50 LOC)
├── transaction.go   # MVCC transactions (250 LOC)
└── context_test.go
```

### Thread Safety

- All operations are thread-safe
- Transactions provide MVCC isolation

---

## 6. internal/events/ Package

### Responsibility

Pub/sub event system for decoupled module communication.

### Public API

```go
// EventBus manages event subscriptions and publishing
type EventBus struct {
    // Internal fields unexported
}

func NewEventBus() *EventBus

// Subscribe to events (supports wildcards)
func (e *EventBus) Subscribe(topic string, handler func(Event)) error
func (e *EventBus) Unsubscribe(topic string, handler func(Event)) error

// Publish events
func (e *EventBus) Publish(topic string, event Event) error
func (e *EventBus) PublishAsync(topic string, event Event)

// Event lifecycle
func (e *EventBus) Close() error

// Event types
type Event struct {
    Type      string
    Timestamp time.Time
    Data      interface{}
    Source    string
}

// Predefined event types
const (
    EventModuleInit      = "module.init"
    EventModuleProcess   = "module.process"
    EventModuleShutdown  = "module.shutdown"
    EventModuleError     = "module.error"
    EventParserComplete  = "parser.complete"
    EventGeneratorPlan   = "generator.plan_created"
    EventTemplateRender  = "template.rendered"
    EventCompilerComplete = "compiler.complete"
    EventPipelineStart   = "pipeline.started"
    EventPipelineComplete = "pipeline.complete"
)
```

### Internal Dependencies

- None (foundation layer)

### Package Size

~400 LOC

### Files

```
internal/events/
├── eventbus.go      # Event bus implementation (300 LOC)
├── types.go         # Event type definitions (100 LOC)
└── eventbus_test.go
```

### Pattern Matching

- `*` - Matches single level (e.g., `parser.*` matches `parser.complete`)
- `**` - Matches multiple levels (e.g., `**` matches everything)

---

## 7. internal/config/ Package

### Responsibility

YAML configuration loading, validation, and schema management.

### Public API

```go
// Config represents gometa.yaml
type Config struct {
    Name     string
    Version  string
    Database DatabaseConfig
    Models   []ModelConfig
    REST     RESTConfig
    Policies []PolicyConfig
    Modules  map[string]interface{}
    Plugins  map[string]PluginConfig
}

func LoadConfig(path string) (*Config, error)
func (c *Config) Validate() error
func (c *Config) Watch(callback func(*Config)) error  // Hot reload

// Default configurations
func DefaultConfig() *Config

// Schema validation
type SchemaValidator struct {
    // Internal fields unexported
}

func NewSchemaValidator() *SchemaValidator
func (v *SchemaValidator) Validate(config *Config) error
func (v *SchemaValidator) GenerateSchema() ([]byte, error)  // JSON Schema
```

### Internal Dependencies

- None (foundation layer)

### Package Size

~600 LOC

### Files

```
internal/config/
├── config.go        # Config struct (150 LOC)
├── loader.go        # YAML loading (200 LOC)
├── defaults.go      # Default values (150 LOC)
├── schema.go        # JSON schema validation (100 LOC)
└── config_test.go
```

### Configuration Format

```yaml
name: myapp
version: 1.0.0

database:
  dialect: sqlite
  connection: app.db

models:
  - name: User
    fields:
      - name: email
        type: string

modules:
  parser:
    enabled: true
  generator:
    enabled: true

plugins:
  my-plugin:
    enabled: true
    timeout: 30s
```

---

## 8. internal/dag/ Package

### Responsibility

Dependency graph construction and topological sorting using Kahn's algorithm.

### Public API

```go
// DAG represents a directed acyclic graph
type DAG struct {
    // Internal fields unexported
}

func NewDAG() *DAG

// Graph construction
func (d *DAG) AddNode(name string, deps []string) error
func (d *DAG) HasCycle() bool

// Topological sorting (Kahn's algorithm)
func (d *DAG) Sort() ([]string, error)

// Graph queries
func (d *DAG) Dependencies(name string) []string
func (d *DAG) Dependents(name string) []string
func (d *DAG) Depth(name string) int

// Errors
type CycleError struct {
    Cycle []string
}

func (e *CycleError) Error() string
```

### Internal Dependencies

- None (foundation layer)

### Package Size

~400 LOC

### Files

```
internal/dag/
├── graph.go         # DAG implementation (200 LOC)
├── sort.go          # Topological sort (Kahn's) (200 LOC)
└── dag_test.go
```

### Algorithm

Uses Kahn's algorithm for topological sorting:
1. Find all nodes with no incoming edges
2. Remove node and its outgoing edges
3. Repeat until graph is empty
4. If nodes remain, cycle detected

---

## 9. internal/logger/ Package

### Responsibility

Logging interface and adapter for structured logging (slog).

### Public API

```go
// Logger interface for structured logging
type Logger interface {
    Debug(msg string, args ...interface{})
    Info(msg string, args ...interface{})
    Warn(msg string, args ...interface{})
    Error(msg string, args ...interface{})
    With(args ...interface{}) Logger
}

// Adapter for slog
type SlogAdapter struct {
    logger *slog.Logger
}

func NewSlogAdapter(logger *slog.Logger) *SlogAdapter
func (s *SlogAdapter) Debug(msg string, args ...interface{})
func (s *SlogAdapter) Info(msg string, args ...interface{})
func (s *SlogAdapter) Warn(msg string, args ...interface{})
func (s *SlogAdapter) Error(msg string, args ...interface{})
func (s *SlogAdapter) With(args ...interface{}) Logger

// Default logger
func NewDefaultLogger() Logger
```

### Internal Dependencies

- None (foundation layer)

### Package Size

~200 LOC

### Files

```
internal/logger/
├── logger.go        # Logger interface (50 LOC)
├── adapter.go       # Slog adapter (150 LOC)
└── logger_test.go
```

### Usage Pattern

```go
logger := logger.NewDefaultLogger()
logger.Info("processing module",
    "module", "parser",
    "priority", 75,
)
```

---

## Import Rules

### Allowed Imports

| Package | Can Import |
|---------|-----------|
| `core/` | None (public interface only) |
| `internal/runtime/` | registry, pipeline, dag, context, logger |
| `internal/registry/` | None |
| `internal/pipeline/` | context, events |
| `internal/context/` | logger, events |
| `internal/events/` | None |
| `internal/config/` | None |
| `internal/dag/` | None |
| `internal/logger/` | None |

### Forbidden Imports

- No `internal/*` package can import `core/` (prevents cycles)
- No package can import packages from higher layers
- No cross-imports within same layer (unless explicitly allowed)

### External Dependencies

**Allowed**:
- Standard library (all packages)
- `gopkg.in/yaml.v3` (config package only)
- `log/slog` (logger package only)

**Not Allowed**:
- No module imports in core/internal packages
- No framework dependencies (keep core lightweight)

---

## Package Contracts

### Context Key Contracts

All modules must follow naming convention: `module.key`

```go
// Parser module
const (
    KeyParserAST    = "parser.ast"
    KeyParserConfig = "parser.config"
)

// Generator module
const (
    KeyGeneratorPlan   = "generator.plan"
    KeyGeneratorOutput = "generator.output"
)
```

### Event Contracts

Event topics follow naming: `module.action`

```go
// Lifecycle events
"module.init"           // Module initialized
"module.process"        // Module processing
"module.shutdown"       // Module shutdown
"module.error"          // Module error

// Module-specific events
"parser.complete"       // Parsing complete
"generator.plan_created" // Generation plan created
"template.rendered"     // Template rendered
"compiler.complete"     // Compilation complete
```

---

## Migration Strategy

### Phase 1: Create Package Structure (Week 1)

1. Create all `internal/*` directories
2. Create placeholder files with package declarations
3. Define interfaces in each package

### Phase 2: Extract Code (Week 2)

1. Copy code from `core/` to appropriate `internal/` packages
2. Update imports
3. Make internal types private (lowercase)
4. Keep tests passing

### Phase 3: Refine APIs (Week 3)

1. Minimize public APIs
2. Add missing functionality
3. Improve documentation
4. Update module imports

### Phase 4: Remove Old Code (Week 4)

1. Delete extracted code from `core/`
2. Update `core/` to re-export necessary types
3. Final cleanup

---

## Testing Strategy

### Unit Tests

Each package must have >80% test coverage:

```go
// Example: internal/registry/registry_test.go
func TestRegistry_Register(t *testing.T) {
    r := NewRegistry()
    m := &mockModule{name: "test"}

    err := r.Register(m)
    if err != nil {
        t.Fatalf("Register failed: %v", err)
    }

    got, err := r.Get("test")
    if err != nil {
        t.Fatalf("Get failed: %v", err)
    }

    if got != m {
        t.Error("Retrieved different module")
    }
}
```

### Integration Tests

Test package interactions:

```go
// Example: tests/integration/core_integration_test.go
func TestCorePackages_Integration(t *testing.T) {
    // Create runtime
    runtime := runtime.NewRuntime()

    // Register module
    module := &mockModule{}
    runtime.RegisterModule(module)

    // Execute
    err := runtime.Run()
    if err != nil {
        t.Fatalf("Execution failed: %v", err)
    }

    // Verify module called
    if !module.initialized {
        t.Error("Module not initialized")
    }
}
```

---

## Success Metrics

- [x] All 9 core packages defined
- [x] Public APIs documented
- [x] Import rules established
- [x] Package responsibilities clear
- [x] Migration strategy defined
- [x] Testing strategy defined
- [x] No circular dependencies
- [x] Clear layer separation

---

## Related Documents

- [TARGET_DIRECTORY_STRUCTURE.md](./TARGET_DIRECTORY_STRUCTURE.md) - Overall directory design
- [REDESIGN_AUDIT.md](./REDESIGN_AUDIT.md) - Analysis that informed this design
- [Section 11: Core Package Bloat](./REDESIGN_AUDIT.md#11-core-package-analysis--bloat)

---

*End of Core Package Boundaries*
