# Core API Reference

**Status**: ✅ Complete | **Last Updated**: November 10, 2025

## Overview

The core package provides the foundational framework APIs for GoMeta. This document covers:

- **Module Interface**: Define custom modules for code generation pipeline
- **BaseModule**: Reduce boilerplate with embedded base implementation
- **BaseConfig**: Standard configuration pattern for all modules
- **Priority System**: Control module execution order (P0-P3)
- **Error Handling**: CoreError and ModuleError for structured errors
- **Runtime**: Orchestrate module lifecycle and execution
- **Context**: Thread-safe shared state and communication

All core APIs are designed for modularity, thread-safety, and production use.

---

## Table of Contents

- [Module Interface](#module-interface)
- [BaseModule](#basemodule)
- [BaseConfig](#baseconfig)
- [Priority System](#priority-system)
- [Error Types](#error-types)
- [Context API](#context-api)
- [Runtime API](#runtime-api)
- [Quick Start Guide](#quick-start-guide)
- [Migration Guide](#migration-guide)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

---

## Module Interface

The `Module` interface defines the contract that all GoMeta modules must implement. It provides a consistent lifecycle (Init → Process → Shutdown) and dependency management through DAG-based ordering.

### Interface Definition

```go
type Module interface {
    // Name returns the unique module identifier
    Name() string

    // DependsOn returns the names of modules this module depends on.
    // Dependencies must be registered before this module.
    // Return an empty slice if this module has no dependencies.
    DependsOn() []string

    // Priority returns the priority level for module execution ordering.
    // When multiple modules are independent (no dependency relationships),
    // modules with higher priority (lower numeric value) execute first.
    // Dependencies always take precedence over priority.
    Priority() int

    // Init initializes the module
    Init(ctx *Context) error

    // Process executes the module's main functionality
    Process(ctx *Context) error

    // Shutdown performs cleanup
    Shutdown(ctx *Context) error
}
```

### Method Reference

#### Name()

Returns the unique module identifier used for dependency resolution and logging.

**Returns**: `string` - Unique module name

**Example**:
```go
func (m *MyModule) Name() string {
    return "mymodule"
}
```

**Best Practices**:
- Use lowercase, hyphen-separated names: `"api-generator"`, `"policy-engine"`
- Keep names short but descriptive
- Ensure uniqueness across all registered modules

---

#### DependsOn()

Returns the names of modules this module depends on. The runtime uses this for dependency resolution via DAG (Directed Acyclic Graph) topological sorting.

**Returns**: `[]string` - Slice of module names (empty if no dependencies)

**Example**:
```go
func (m *APIGenerator) DependsOn() []string {
    return []string{"parser", "template-engine"}
}

// No dependencies
func (m *Parser) DependsOn() []string {
    return []string{}
}
```

**Dependency Resolution**:
- Dependencies are automatically ordered using topological sort
- Circular dependencies are detected and rejected during registration
- Self-references are not allowed
- Missing dependencies cause registration errors

**See Also**: [DAG-based Dependency Resolution](../CIRCULAR_DEPENDENCY_DETECTION.md)

---

#### Priority()

Returns the priority level for execution ordering. When multiple modules have no dependency relationships, higher priority (lower numeric value) modules execute first.

**Returns**: `int` - Priority level (0-3)

**Priority Levels**:
```go
const (
    PriorityCritical = 0  // Infrastructure modules (logging, config)
    PriorityHigh     = 1  // Core business logic (parser, generator)
    PriorityNormal   = 2  // Extension features (policy, admin, cli)
    PriorityLow      = 3  // Optional features (metrics, profiling)
)
```

**Example**:
```go
func (m *Parser) Priority() int {
    return core.PriorityHigh  // Core module - runs early
}

func (m *MetricsCollector) Priority() int {
    return core.PriorityLow  // Optional - runs last
}
```

**Important**: Dependencies always take precedence over priority. Priority only affects ordering among independent modules.

**See Also**: [Module Priority System](../MODULE_PRIORITY_SYSTEM.md)

---

#### Init()

Initializes the module. Called once before processing begins. Use this for:
- Loading configuration
- Establishing connections
- Allocating resources
- Validating dependencies

**Parameters**:
- `ctx *Context` - Shared context with config, logger, and event bus

**Returns**: `error` - Initialization error (stops pipeline if non-nil)

**Example**:
```go
func (m *MyModule) Init(ctx *Context) error {
    ctx.Logger.Info("Initializing mymodule")

    // Load module-specific config
    cfg, ok := ctx.Config.Modules["mymodule"]
    if !ok {
        return fmt.Errorf("mymodule config not found")
    }

    // Validate configuration
    if err := m.validateConfig(cfg); err != nil {
        return fmt.Errorf("invalid config: %w", err)
    }

    return nil
}
```

**Best Practices**:
- Keep initialization fast (< 100ms)
- Don't assume dependency data exists in context yet (they may not have run)
- Use structured logging with context
- Return descriptive errors with context

---

#### Process()

Executes the module's main functionality. Called after all dependencies have completed. Use this for:
- Reading data from context (dependency outputs)
- Performing core module logic
- Writing results to context
- Publishing events

**Parameters**:
- `ctx *Context` - Shared context with dependency outputs

**Returns**: `error` - Processing error (stops pipeline if non-nil)

**Example**:
```go
func (m *APIGenerator) Process(ctx *Context) error {
    ctx.Logger.Info("Processing API generation")

    // Get dependency output
    parserData, ok := ctx.Get("parser.output")
    if !ok {
        return core.NewModuleError("api-generator", "Process",
            "parser output not found in context", nil)
    }

    // Type assertion with safety
    structs, ok := parserData.([]StructDef)
    if !ok {
        return core.NewModuleError("api-generator", "Process",
            "invalid parser output type", nil).
            WithContext("expected_type", "[]StructDef").
            WithContext("actual_type", fmt.Sprintf("%T", parserData))
    }

    // Generate API code
    apiCode, err := m.generateAPI(structs)
    if err != nil {
        return core.NewModuleError("api-generator", "Process",
            "failed to generate API", err)
    }

    // Store result
    ctx.Set("api-generator.output", apiCode)

    // Publish event for other modules
    ctx.EventBus.Publish("api.generated", apiCode)

    ctx.Logger.Info("API generation complete",
        "endpoints_generated", len(apiCode.Endpoints))

    return nil
}
```

**Best Practices**:
- Always check if dependency data exists before using
- Use type assertions safely with ok-check
- Store results in context with clear naming: `"module.output"`
- Emit events for module completion: `"module.complete"`
- Log progress with structured fields

---

#### Shutdown()

Performs cleanup after module execution. Called in reverse dependency order. Use this for:
- Closing connections
- Flushing buffers
- Releasing resources
- Final logging

**Parameters**:
- `ctx *Context` - Shared context for cleanup

**Returns**: `error` - Cleanup error (logged but doesn't stop shutdown)

**Example**:
```go
func (m *DatabaseModule) Shutdown(ctx *Context) error {
    ctx.Logger.Info("Shutting down database module")

    if m.conn != nil {
        if err := m.conn.Close(); err != nil {
            ctx.Logger.Error("failed to close connection", "error", err)
            return err
        }
    }

    ctx.Logger.Info("Database module shutdown complete")
    return nil
}
```

**Best Practices**:
- Don't assume context data still exists (may have been deleted)
- Log errors but attempt to clean up everything
- Don't panic in Shutdown (return errors instead)
- Keep shutdown fast (< 1s)

---

## BaseModule

`BaseModule` provides default implementations for the Module interface, reducing boilerplate code. Module developers can embed BaseModule and override only Process().

### Why Use BaseModule?

**Benefits**:
- Reduces boilerplate for simple modules (no need to implement 6 methods)
- Enforces Process() implementation (panics if not overridden)
- Provides fluent API for configuration
- Thread-safe and immutable after construction

**When to Use**:
- Simple modules with no init/shutdown logic
- Modules with standard naming/dependency patterns
- Rapid prototyping and testing

**When NOT to Use**:
- Complex initialization (database connections, config validation)
- Custom shutdown logic (resource cleanup)
- Dynamic dependency resolution

### Constructor

```go
func NewBaseModule(name string) *BaseModule
```

Creates a new BaseModule with the given name. Initialized with:
- No dependencies (empty slice)
- PriorityNormal priority level
- Default Init/Shutdown (no-op, returns nil)
- Process() panics (must be overridden)

**Parameters**:
- `name` - Unique module identifier

**Returns**: `*BaseModule` - Configured base module

### Fluent Configuration API

#### WithDependencies

```go
func (m *BaseModule) WithDependencies(deps ...string) *BaseModule
```

Sets module dependencies. Replaces any previously set dependencies.

**Parameters**:
- `deps ...string` - Module names this module depends on

**Returns**: `*BaseModule` - Self for method chaining

**Example**:
```go
base := NewBaseModule("api-generator").
    WithDependencies("parser", "template-engine")
```

**Note**: If called multiple times, the last call wins.

---

#### WithPriority

```go
func (m *BaseModule) WithPriority(priority int) *BaseModule
```

Sets module priority. Replaces any previously set priority.

**Parameters**:
- `priority int` - Priority level (0-3)

**Returns**: `*BaseModule` - Self for method chaining

**Example**:
```go
base := NewBaseModule("mymodule").
    WithPriority(core.PriorityHigh)
```

### Interface Methods

BaseModule implements all Module interface methods:

- `Name()` - Returns configured name
- `DependsOn()` - Returns copy of dependencies
- `Priority()` - Returns configured priority
- `Init(ctx)` - No-op, returns nil
- `Process(ctx)` - **Panics** (must be overridden)
- `Shutdown(ctx)` - No-op, returns nil

### Complete Example: "My First Module"

This example shows how to create a simple module using BaseModule:

```go
package mymodule

import (
    "fmt"
    "github.com/kousha/gometa/core"
)

// MyModule is a simple module that processes data
type MyModule struct {
    *core.BaseModule
    // Add your custom fields here
    config MyConfig
}

// MyConfig holds module configuration
type MyConfig struct {
    Enabled bool
    Timeout int
}

// New creates a new MyModule instance
func New() *MyModule {
    return &MyModule{
        BaseModule: core.NewBaseModule("mymodule").
            WithDependencies("parser").
            WithPriority(core.PriorityNormal),
        config: MyConfig{
            Enabled: true,
            Timeout: 30,
        },
    }
}

// Process is the only method you MUST override
func (m *MyModule) Process(ctx *core.Context) error {
    ctx.Logger.Info("Processing mymodule")

    // Get data from dependency
    data, ok := ctx.Get("parser.output")
    if !ok {
        return core.NewModuleError("mymodule", "Process",
            "parser output not found", nil)
    }

    // Process the data
    result := m.processData(data)

    // Store result
    ctx.Set("mymodule.output", result)

    // Emit event
    ctx.EventBus.Publish("mymodule.complete", result)

    ctx.Logger.Info("mymodule processing complete",
        "result_size", len(result))

    return nil
}

// processData is your custom logic
func (m *MyModule) processData(data interface{}) []string {
    // Your implementation here
    return []string{"processed"}
}

// Optional: Override Init if you need custom initialization
func (m *MyModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("Initializing mymodule with custom logic")

    // Custom initialization here
    if !m.config.Enabled {
        return fmt.Errorf("mymodule is disabled")
    }

    return nil
}

// Optional: Override Shutdown if you need cleanup
func (m *MyModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("Shutting down mymodule with custom cleanup")

    // Custom cleanup here

    return nil
}
```

### Usage in main.go

```go
package main

import (
    "log"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/config"
    "github.com/kousha/gometa/internal/runtime"
    "yourproject/mymodule"
)

func main() {
    // Load configuration
    cfg, err := config.Load("gometa.yaml")
    if err != nil {
        log.Fatal(err)
    }

    // Create runtime
    rt := runtime.NewRuntime(cfg)

    // Register modules (order doesn't matter - DAG handles it)
    rt.RegisterModule(parser.New())      // Dependency
    rt.RegisterModule(mymodule.New())    // Your module

    // Create context
    logger := core.NewLogger(cfg.Logging)
    ctx := core.NewContext(cfg, logger)

    // Execute pipeline
    if err := rt.Run(ctx); err != nil {
        log.Fatalf("Runtime execution failed: %v", err)
    }
}
```

### Testing Your Module

```go
package mymodule

import (
    "testing"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/config"
)

func TestMyModuleProcess(t *testing.T) {
    // Setup
    cfg := config.DefaultConfig()
    logger := core.NewLogger(cfg.Logging)
    ctx := core.NewContext(cfg, logger)

    // Create module
    module := New()

    // Test initialization
    if err := module.Init(ctx); err != nil {
        t.Fatalf("Init failed: %v", err)
    }

    // Setup test data (mock parser output)
    testData := []string{"test1", "test2"}
    ctx.Set("parser.output", testData)

    // Test processing
    if err := module.Process(ctx); err != nil {
        t.Fatalf("Process failed: %v", err)
    }

    // Verify output
    result, ok := ctx.Get("mymodule.output")
    if !ok {
        t.Fatal("expected output not stored in context")
    }

    // Validate result
    resultSlice, ok := result.([]string)
    if !ok {
        t.Fatal("output is not []string")
    }

    if len(resultSlice) == 0 {
        t.Fatal("output is empty")
    }

    // Test shutdown
    if err := module.Shutdown(ctx); err != nil {
        t.Fatalf("Shutdown failed: %v", err)
    }
}
```

---

## BaseConfig

`BaseConfig` provides common configuration fields shared by all modules. Module developers can embed BaseConfig to reduce boilerplate and provide consistent configuration patterns.

### Why Use BaseConfig?

**Benefits**:
- Reduces config boilerplate across modules
- Provides consistent configuration API
- Enforces validation standards
- Fluent API for easy configuration
- Immutable after construction (thread-safe)

### Constructor

```go
func NewBaseConfig() *BaseConfig
```

Creates a new BaseConfig with sensible defaults:
- `Enabled: true` (module enabled by default)
- `Timeout: 30 seconds` (reasonable default for most operations)
- `Settings: empty map` (no custom settings)

**Returns**: `*BaseConfig` - Configured base config

### Fluent Configuration API

#### WithEnabled

```go
func (c *BaseConfig) WithEnabled(enabled bool) *BaseConfig
```

Sets whether the module is enabled. Returns a new instance to maintain immutability.

**Parameters**:
- `enabled bool` - Enable/disable flag

**Returns**: `*BaseConfig` - New instance with updated value

**Example**:
```go
cfg := core.NewBaseConfig().WithEnabled(false)
```

---

#### WithTimeout

```go
func (c *BaseConfig) WithTimeout(timeout time.Duration) *BaseConfig
```

Sets the operation timeout. Returns a new instance to maintain immutability.

**Parameters**:
- `timeout time.Duration` - Operation timeout

**Returns**: `*BaseConfig` - New instance with updated value

**Example**:
```go
cfg := core.NewBaseConfig().WithTimeout(5 * time.Minute)
```

**Note**: Timeout must be > 0 to pass validation.

---

#### WithSettings

```go
func (c *BaseConfig) WithSettings(settings map[string]interface{}) *BaseConfig
```

Replaces all settings. Returns a new instance to maintain immutability.

**Parameters**:
- `settings map[string]interface{}` - Settings map (nil becomes empty map)

**Returns**: `*BaseConfig` - New instance with updated settings

**Example**:
```go
cfg := core.NewBaseConfig().WithSettings(map[string]interface{}{
    "key1": "value1",
    "key2": 123,
})
```

---

#### WithSetting

```go
func (c *BaseConfig) WithSetting(key string, value interface{}) *BaseConfig
```

Adds or updates a single setting. Returns a new instance to maintain immutability.

**Parameters**:
- `key string` - Setting key
- `value interface{}` - Setting value

**Returns**: `*BaseConfig` - New instance with updated setting

**Example**:
```go
cfg := core.NewBaseConfig().
    WithSetting("key1", "value1").
    WithSetting("key2", 123)
```

### Getters

#### IsEnabled

```go
func (c *BaseConfig) IsEnabled() bool
```

Returns whether the module is enabled.

**Example**:
```go
if cfg.IsEnabled() {
    // Module is active
}
```

---

#### GetTimeout

```go
func (c *BaseConfig) GetTimeout() time.Duration
```

Returns the configured operation timeout.

**Example**:
```go
timeout := cfg.GetTimeout()
ctx, cancel := context.WithTimeout(context.Background(), timeout)
defer cancel()
```

---

#### GetSettings

```go
func (c *BaseConfig) GetSettings() map[string]interface{}
```

Returns a copy of all settings to prevent external modification.

**Example**:
```go
settings := cfg.GetSettings()
for key, value := range settings {
    fmt.Printf("%s: %v\n", key, value)
}
```

---

#### GetSetting

```go
func (c *BaseConfig) GetSetting(key string) (interface{}, bool)
```

Returns the value for a specific setting key.

**Returns**: `(value, true)` if exists, `(nil, false)` otherwise

**Example**:
```go
if val, ok := cfg.GetSetting("key"); ok {
    fmt.Printf("Found: %v\n", val)
} else {
    fmt.Println("Key not found")
}
```

### Validation

#### Validate

```go
func (c *BaseConfig) Validate() error
```

Validates the configuration.

**Validation Rules**:
- Timeout must be greater than 0

**Returns**: `error` - Validation error

**Example**:
```go
if err := cfg.Validate(); err != nil {
    return fmt.Errorf("invalid config: %w", err)
}
```

### Complete Example: Module Config

```go
package mymodule

import (
    "fmt"
    "time"
    "github.com/kousha/gometa/core"
)

// MyModuleConfig embeds BaseConfig and adds custom fields
type MyModuleConfig struct {
    *core.BaseConfig
    APIKey      string
    MaxRetries  int
    DatabaseURL string
}

// NewMyModuleConfig creates a new config with defaults
func NewMyModuleConfig() *MyModuleConfig {
    return &MyModuleConfig{
        BaseConfig: core.NewBaseConfig().
            WithTimeout(1 * time.Minute).
            WithSetting("cache_size", 1000),
        APIKey:      "",  // Must be set
        MaxRetries:  3,
        DatabaseURL: "postgres://localhost:5432/gometa",
    }
}

// Validate validates the config (delegates to BaseConfig + custom)
func (c *MyModuleConfig) Validate() error {
    // Validate base config
    if err := c.BaseConfig.Validate(); err != nil {
        return err
    }

    // Custom validation
    if c.APIKey == "" {
        return fmt.Errorf("APIKey is required")
    }

    if c.MaxRetries < 0 {
        return fmt.Errorf("MaxRetries must be >= 0")
    }

    return nil
}

// Usage in module
type MyModule struct {
    *core.BaseModule
    config *MyModuleConfig
}

func New(cfg *MyModuleConfig) (*MyModule, error) {
    // Validate config before creating module
    if err := cfg.Validate(); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }

    return &MyModule{
        BaseModule: core.NewBaseModule("mymodule"),
        config:     cfg,
    }, nil
}
```

---

## Priority System

GoMeta uses a 4-level priority system (P0-P3) to control module execution order when modules have no dependency relationships.

### Priority Levels

```go
const (
    // PriorityCritical is used for infrastructure modules that others depend on:
    // logging setup, configuration loading, core context initialization
    PriorityCritical = 0

    // PriorityHigh is used for core business logic modules:
    // parser, generator, template engine
    PriorityHigh = 1

    // PriorityNormal is used for extension features:
    // policy generator, admin UI generator, CLI generator
    PriorityNormal = 2

    // PriorityLow is used for optional features:
    // metrics collection, performance profiling, debugging tools
    PriorityLow = 3
)
```

### How Priority Works

**Key Principle**: Dependencies always take precedence over priority.

**Execution Order**:
1. Resolve dependencies via DAG topological sort
2. Among independent modules (no dependency relationship), sort by priority
3. Lower number = higher priority = executes first

**Example Scenario**:

```
Modules:
- Parser (P1, no deps)
- Generator (P1, depends on Parser)
- Metrics (P3, no deps)
- Logger (P0, no deps)

Execution Order:
1. Logger (P0, no deps) - Highest priority
2. Parser (P1, no deps) - High priority
3. Generator (P1, depends on Parser) - Must wait for Parser
4. Metrics (P3, no deps) - Lowest priority
```

### When to Use Each Priority

#### PriorityCritical (P0)

**Use For**:
- Logging infrastructure
- Configuration loading
- Core context initialization
- Security initialization

**Example**:
```go
func (m *LoggerModule) Priority() int {
    return core.PriorityCritical
}
```

**Why**: These modules must run first because other modules depend on them (even if not declared as dependencies).

---

#### PriorityHigh (P1)

**Use For**:
- Parser (AST generation)
- Code generator
- Template engine
- Validation engine

**Example**:
```go
func (m *Parser) Priority() int {
    return core.PriorityHigh
}
```

**Why**: Core business logic that produces primary outputs.

---

#### PriorityNormal (P2)

**Use For**:
- Policy generator
- Admin UI generator
- CLI generator
- API documentation generator

**Example**:
```go
func (m *PolicyGenerator) Priority() int {
    return core.PriorityNormal
}
```

**Why**: Extension features that add value but aren't critical to core functionality.

---

#### PriorityLow (P3)

**Use For**:
- Metrics collection
- Performance profiling
- Debugging tools
- Optional reporting

**Example**:
```go
func (m *MetricsCollector) Priority() int {
    return core.PriorityLow
}
```

**Why**: Nice-to-have features that can run last.

### Best Practices

1. **Default to PriorityNormal** unless you have a specific reason
2. **Don't use priority to fix dependencies** - declare dependencies explicitly
3. **PriorityCritical is rare** - only for true infrastructure
4. **Document why** you chose a specific priority

**See Also**: [Module Priority System Guide](../MODULE_PRIORITY_SYSTEM.md)

---

## Error Types

GoMeta provides two structured error types: `CoreError` for core operations and `ModuleError` for module lifecycle errors.

### CoreError

Represents errors in core GoMeta operations (configuration loading, runtime execution, registry management).

#### Constructor

```go
func NewCoreError(operation, message string, cause error) *CoreError
```

**Parameters**:
- `operation string` - Core operation that failed (e.g., "LoadConfig", "ExecutePipeline")
- `message string` - Human-readable error message
- `cause error` - Underlying error (can be nil)

**Returns**: `*CoreError` - Structured error with context

**Example**:
```go
err := core.NewCoreError("LoadConfig", "failed to parse configuration file", parseErr).
    WithContext("file", "gometa.yaml")
```

#### Methods

##### Error()

```go
func (e *CoreError) Error() string
```

Implements the error interface. Returns formatted error message.

**Format**: `"core error [operation]: message: cause"`

**Example Output**: `"core error [LoadConfig]: failed to parse configuration file: yaml: line 10: invalid syntax"`

---

##### Operation()

```go
func (e *CoreError) Operation() string
```

Returns the operation name.

**Example**:
```go
if coreErr, ok := err.(*core.CoreError); ok {
    fmt.Printf("Failed operation: %s\n", coreErr.Operation())
}
```

---

##### Unwrap()

```go
func (e *CoreError) Unwrap() error
```

Returns the underlying cause error. Enables `errors.Is` and `errors.As` to work with error chains.

**Example**:
```go
if errors.Is(err, os.ErrNotExist) {
    // File not found
}
```

---

##### WithContext()

```go
func (e *CoreError) WithContext(key string, value interface{}) *CoreError
```

Adds contextual information. Returns self for method chaining.

**Example**:
```go
err := core.NewCoreError("LoadConfig", "parse failed", parseErr).
    WithContext("file", "gometa.yaml").
    WithContext("line", 42)
```

---

##### Context()

```go
func (e *CoreError) Context() map[string]interface{}
```

Returns a copy of the contextual information map.

**Example**:
```go
if coreErr, ok := err.(*core.CoreError); ok {
    ctx := coreErr.Context()
    fmt.Printf("File: %v, Line: %v\n", ctx["file"], ctx["line"])
}
```

### ModuleError

Represents errors during module lifecycle operations (Init, Process, Shutdown).

#### Constructor

```go
func NewModuleError(moduleName, phase, message string, cause error) *ModuleError
```

**Parameters**:
- `moduleName string` - Name of the module that encountered the error
- `phase string` - Lifecycle phase ("Init", "Process", "Shutdown")
- `message string` - Human-readable error message
- `cause error` - Underlying error (can be nil)

**Returns**: `*ModuleError` - Structured error with module context

**Example**:
```go
err := core.NewModuleError("parser", "Init", "failed to initialize AST parser", initErr).
    WithContext("config_key", "parser.enabled")
```

#### Methods

##### Error()

```go
func (e *ModuleError) Error() string
```

Implements the error interface. Returns formatted error message.

**Format**: `"module error [moduleName.phase]: message: cause"`

**Example Output**: `"module error [parser.Init]: failed to initialize AST parser: config not found"`

---

##### ModuleName()

```go
func (e *ModuleError) ModuleName() string
```

Returns the module name.

---

##### Phase()

```go
func (e *ModuleError) Phase() string
```

Returns the lifecycle phase.

**Example**:
```go
if modErr, ok := err.(*core.ModuleError); ok {
    fmt.Printf("Module: %s, Phase: %s\n", modErr.ModuleName(), modErr.Phase())
}
```

---

##### Unwrap()

```go
func (e *ModuleError) Unwrap() error
```

Returns the underlying cause error. Enables `errors.Is` and `errors.As`.

---

##### WithContext()

```go
func (e *ModuleError) WithContext(key string, value interface{}) *ModuleError
```

Adds contextual information. Returns self for method chaining.

**Example**:
```go
err := core.NewModuleError("parser", "Process", "parsing failed", parseErr).
    WithContext("file", "models/user.go").
    WithContext("struct", "User")
```

---

##### Context()

```go
func (e *ModuleError) Context() map[string]interface{}
```

Returns a copy of the contextual information map.

### Usage Patterns

#### Pattern 1: Core Operation Errors

```go
func LoadConfiguration(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, core.NewCoreError("LoadConfig", "failed to read file", err).
            WithContext("path", path)
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, core.NewCoreError("LoadConfig", "failed to parse YAML", err).
            WithContext("path", path)
    }

    return &cfg, nil
}
```

#### Pattern 2: Module Lifecycle Errors

```go
func (m *Parser) Process(ctx *core.Context) error {
    data, ok := ctx.Get("input.files")
    if !ok {
        return core.NewModuleError("parser", "Process",
            "input files not found in context", nil)
    }

    files, ok := data.([]string)
    if !ok {
        return core.NewModuleError("parser", "Process",
            "invalid input type", nil).
            WithContext("expected_type", "[]string").
            WithContext("actual_type", fmt.Sprintf("%T", data))
    }

    for _, file := range files {
        if err := m.parseFile(file); err != nil {
            return core.NewModuleError("parser", "Process",
                "failed to parse file", err).
                WithContext("file", file)
        }
    }

    return nil
}
```

#### Pattern 3: Error Inspection

```go
if err := runtime.Run(ctx); err != nil {
    // Check if it's a module error
    if modErr, ok := err.(*core.ModuleError); ok {
        fmt.Printf("Module %s failed in %s phase\n",
            modErr.ModuleName(), modErr.Phase())

        // Get additional context
        for k, v := range modErr.Context() {
            fmt.Printf("  %s: %v\n", k, v)
        }
    }

    // Check if it's a core error
    if coreErr, ok := err.(*core.CoreError); ok {
        fmt.Printf("Core operation %s failed\n", coreErr.Operation())
    }
}
```

---

## Context API

The Context provides thread-safe shared state for GoMeta modules. It integrates Config, Logger, and EventBus, and embeds the standard library `context.Context` interface for trace correlation.

### Constructor

```go
func NewContext(cfg *config.Config, logger *slog.Logger) *Context
```

Creates a new Context instance with:
- Embedded stdlib context (context.Background())
- Empty Data map for key-value storage
- Provided Config for application settings
- Provided Logger for structured logging
- New EventBus for pub/sub communication
- Unique correlation ID for request tracking

**Parameters**:
- `cfg *config.Config` - Configuration (panics if nil)
- `logger *slog.Logger` - Structured logger (panics if nil)

**Returns**: `*Context` - Initialized context

**Example**:
```go
cfg, _ := config.Load("gometa.yaml")
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
ctx := core.NewContext(cfg, logger)
```

### Data Storage Methods

#### Set

```go
func (c *Context) Set(key string, value interface{})
```

Stores a value in the context. Thread-safe.

**Parameters**:
- `key string` - Context key (recommended format: "module.name")
- `value interface{}` - Value to store (any type)

**Example**:
```go
ctx.Set("parser.output", parsedStructs)
ctx.Set("module.count", 42)
```

---

#### Get

```go
func (c *Context) Get(key string) (interface{}, bool)
```

Retrieves a value from the context. Thread-safe.

**Returns**: `(value, true)` if exists, `(nil, false)` otherwise

**Example**:
```go
data, ok := ctx.Get("parser.output")
if !ok {
    log.Fatal("parser output not found")
}
structs := data.([]StructDef)
```

---

#### Has

```go
func (c *Context) Has(key string) bool
```

Checks if a key exists in the context. Thread-safe.

**Example**:
```go
if ctx.Has("parser.output") {
    // Process the output
}
```

---

#### Delete

```go
func (c *Context) Delete(key string)
```

Removes a key from the context. Thread-safe. Deleting a non-existent key is a no-op.

**Example**:
```go
ctx.Delete("temp.data")
```

---

#### MustGet

```go
func (c *Context) MustGet(key string) interface{}
```

Retrieves a value or panics if not found. Use for required keys.

**Example**:
```go
config := ctx.MustGet("app.config").(*Config)
```

### Typed Getters

#### GetString

```go
func (c *Context) GetString(key string) (string, bool)
```

Retrieves a string value.

**Example**:
```go
name, ok := ctx.GetString("project.name")
if !ok {
    name = "default"
}
```

---

#### GetInt

```go
func (c *Context) GetInt(key string) (int, bool)
```

Retrieves an int value.

---

#### GetBool

```go
func (c *Context) GetBool(key string) (bool, bool)
```

Retrieves a bool value.

---

#### GetFloat64

```go
func (c *Context) GetFloat64(key string) (float64, bool)
```

Retrieves a float64 value.

---

#### GetStringSlice

```go
func (c *Context) GetStringSlice(key string) ([]string, bool)
```

Retrieves a []string value.

---

#### GetStringMap

```go
func (c *Context) GetStringMap(key string) (map[string]interface{}, bool)
```

Retrieves a map[string]interface{} value.

### Correlation ID

#### GetCorrelationID

```go
func (c *Context) GetCorrelationID() string
```

Returns the correlation ID for this context. The ID is automatically included in all log entries.

**Example**:
```go
correlationID := ctx.GetCorrelationID()
ctx.Logger.Info("processing request", "correlation_id", correlationID)
```

---

#### SetCorrelationID

```go
func (c *Context) SetCorrelationID(id string)
```

Sets a custom correlation ID. Useful for propagating IDs from external systems.

**Example**:
```go
ctx.SetCorrelationID(r.Header.Get("X-Request-ID"))
```

### Standard Context Integration

Context embeds `context.Context` for trace correlation, cancellation, and deadlines.

#### UpdateContext

```go
func (c *Context) UpdateContext(ctx stdcontext.Context)
```

Updates the embedded stdlib context. Thread-safe.

**Example**:
```go
traceCtx := observability.StartSpan(ctx, "operation")
ctx.UpdateContext(traceCtx)
```

---

#### GetStdContext

```go
func (c *Context) GetStdContext() stdcontext.Context
```

Returns the embedded stdlib context.

**Example**:
```go
stdCtx := ctx.GetStdContext()
observability.TrackError(stdCtx, err)
```

---

#### WithCancel

```go
func (c *Context) WithCancel() (*Context, stdcontext.CancelFunc)
```

Creates a copy with cancellation capability.

**Example**:
```go
ctx, cancel := originalCtx.WithCancel()
defer cancel()
// Use ctx for cancellable operations
```

---

#### WithTimeout

```go
func (c *Context) WithTimeout(timeout time.Duration) (*Context, stdcontext.CancelFunc)
```

Creates a copy with a timeout.

**Example**:
```go
ctx, cancel := originalCtx.WithTimeout(5 * time.Second)
defer cancel()
// Use ctx for operations that should timeout after 5 seconds
```

---

#### WithDeadline

```go
func (c *Context) WithDeadline(deadline time.Time) (*Context, stdcontext.CancelFunc)
```

Creates a copy with a deadline.

**Example**:
```go
deadline := time.Now().Add(10 * time.Second)
ctx, cancel := originalCtx.WithDeadline(deadline)
defer cancel()
// Use ctx for operations that must complete before deadline
```

### Fields

Context provides direct access to:

- `Data map[string]interface{}` - Key-value storage (use methods for thread-safety)
- `Config *config.Config` - Application configuration
- `Logger *slog.Logger` - Structured logger
- `EventBus *events.EventBus` - Pub/sub event system

**Example**:
```go
ctx.Logger.Info("processing module",
    "module", m.Name(),
    "priority", m.Priority())

ctx.EventBus.Publish("module.complete", resultData)
```

---

## Runtime API

The Runtime orchestrates the complete module lifecycle and execution pipeline.

### Constructor

```go
func NewRuntime(config *internalconfig.Config) *Runtime
```

Creates a new Runtime with:
- Empty module registry
- No pipeline (created when UseStages() is called)
- Provided configuration
- Default recovery policy (fail-fast)
- Metrics collection enabled

**Parameters**:
- `config *internalconfig.Config` - Configuration loaded from gometa.yaml

**Returns**: `*Runtime` - Initialized runtime ready for module registration

**Example**:
```go
cfg, err := config.Load("gometa.yaml")
if err != nil {
    log.Fatal(err)
}
rt := runtime.NewRuntime(cfg)
```

### Module Registration

#### RegisterModule

```go
func (r *Runtime) RegisterModule(module core.Module) error
```

Registers a module with the runtime. Performs:
- Duplicate name detection
- Self-reference validation
- Dependency validation
- DAG node creation

**Parameters**:
- `module core.Module` - Module implementing core.Module interface

**Returns**: `error` - Registration error

**Example**:
```go
// Register modules in any order - DAG handles ordering
rt.RegisterModule(generator.New()) // Depends on "parser"
rt.RegisterModule(parser.New())    // No dependencies
rt.RegisterModule(builder.New())   // Depends on "generator"

// Auto-ordered: parser → generator → builder
```

### Execution

#### Run

```go
func (r *Runtime) Run(ctx *core.Context) error
```

Executes the complete runtime pipeline.

**Without stages** (default):
1. Resolve module order via DAG topological sort
2. Execute each module: Init → Process → Shutdown
3. Stop on first module failure

**With stages** (UseStages() called):
1. Execute pipeline with all configured stages
2. Each stage executes its modules with lifecycle hooks
3. Stages execute sequentially: Init → Validate → Process → Finalize

**Parameters**:
- `ctx *core.Context` - Shared context for all modules

**Returns**: `error` - Execution error

**Example**:
```go
ctx := core.NewContext(cfg, logger)
if err := rt.Run(ctx); err != nil {
    log.Fatalf("Runtime execution failed: %v", err)
}
```

---

#### UseStages

```go
func (r *Runtime) UseStages() *Runtime
```

Enables staged pipeline execution.

**Benefits**:
- Better error isolation
- Per-stage metrics and monitoring
- Stage-specific recovery strategies
- Clear separation of concerns

**Returns**: `*Runtime` - Self for method chaining

**Example**:
```go
rt := runtime.NewRuntime(cfg)
rt.RegisterModule(parser.New())
rt.RegisterModule(generator.New())
rt.UseStages() // Enable staged execution
rt.Run(ctx)    // Executes via pipeline with stages
```

**Method Chaining**:
```go
err := runtime.NewRuntime(cfg).
    RegisterModule(parser.New()).
    RegisterModule(generator.New()).
    UseStages().
    Run(ctx)
```

### Recovery Policies

#### SetDefaultRecoveryPolicy

```go
func (r *Runtime) SetDefaultRecoveryPolicy(config RecoveryConfig) *Runtime
```

Sets the default recovery policy for all modules.

**Parameters**:
- `config RecoveryConfig` - Recovery configuration

**Returns**: `*Runtime` - Self for method chaining

**Example**:
```go
rt.SetDefaultRecoveryPolicy(RecoveryConfig{
    Policy: PolicyRetry,
    MaxRetries: 3,
    RetryBackoff: 100 * time.Millisecond,
})
```

---

#### SetModuleRecoveryPolicy

```go
func (r *Runtime) SetModuleRecoveryPolicy(moduleName string, config RecoveryConfig) *Runtime
```

Sets a specific recovery policy for a module. Overrides default policy.

**Parameters**:
- `moduleName string` - Name of the module
- `config RecoveryConfig` - Recovery configuration

**Returns**: `*Runtime` - Self for method chaining

**Example**:
```go
// Default: fail-fast
rt.SetDefaultRecoveryPolicy(RecoveryConfig{Policy: PolicyFailFast})

// But allow retries for flaky external API module
rt.SetModuleRecoveryPolicy("api-client", RecoveryConfig{
    Policy: PolicyRetry,
    MaxRetries: 5,
})
```

### Error Collection

#### EnableErrorCollection

```go
func (r *Runtime) EnableErrorCollection() *Runtime
```

Enables collection of all module errors instead of fail-fast.

**When enabled**:
- All modules execute even if some fail
- All errors are collected and returned together
- Useful for validation/linting

**Returns**: `*Runtime` - Self for method chaining

**Example**:
```go
rt.EnableErrorCollection().Run(ctx)
```

---

#### DisableErrorCollection

```go
func (r *Runtime) DisableErrorCollection() *Runtime
```

Disables error collection and reverts to fail-fast behavior.

### Metrics and Observability

#### SetMetricsCollector

```go
func (r *Runtime) SetMetricsCollector(collector *observability.MetricsCollector) *Runtime
```

Sets a custom metrics collector. Pass nil to disable metrics.

**Parameters**:
- `collector *observability.MetricsCollector` - Custom collector (nil to disable)

**Returns**: `*Runtime` - Self for method chaining

**Example**:
```go
collector := observability.NewMetricsCollector()
rt.SetMetricsCollector(collector)
```

---

#### GetMetricsCollector

```go
func (r *Runtime) GetMetricsCollector() *observability.MetricsCollector
```

Returns the current metrics collector.

**Returns**: `*observability.MetricsCollector` - Current collector (nil if disabled)

**Example**:
```go
collector := rt.GetMetricsCollector()
allMetrics := collector.GetAllMetrics()
```

---

#### GetPerformanceTracker

```go
func (r *Runtime) GetPerformanceTracker() *observability.PerformanceTracker
```

Returns the performance tracker for unified metrics and tracing.

**Example**:
```go
tracker := rt.GetPerformanceTracker()
err := tracker.TrackOperation(ctx, "custom.operation",
    observability.SpanKindInternal, func(ctx context.Context, span *observability.Span) error {
    // Your operation here
    return nil
})
```

---

#### GetErrorIntegration

```go
func (r *Runtime) GetErrorIntegration() *errors.ObservabilityIntegration
```

Returns the error observability integration for error tracking and statistics.

**Example**:
```go
integration := rt.GetErrorIntegration()
stats, ok := integration.GetErrorStats("invalid_config")
if ok {
    fmt.Printf("Error count: %d, Rate: %.2f/sec\n",
        stats.Count, integration.GetErrorRate("invalid_config", time.Minute))
}
```

### Inspection

#### GetRegistry

```go
func (r *Runtime) GetRegistry() *core.Registry
```

Returns the internal module registry.

**Returns**: `*core.Registry` - Module registry

**Example**:
```go
registry := rt.GetRegistry()
modules := registry.All()
for _, module := range modules {
    fmt.Printf("Module: %s\n", module.Name())
}
```

---

#### GetPipeline

```go
func (r *Runtime) GetPipeline() *pipeline.Pipeline
```

Returns the internal pipeline (if staged execution enabled).

**Returns**: `*pipeline.Pipeline` - Pipeline or nil if not using stages

**Example**:
```go
if pipeline := rt.GetPipeline(); pipeline != nil {
    metrics := pipeline.Metrics()
    fmt.Printf("Stages executed: %d\n", metrics.SuccessfulStages)
}
```

---

## Quick Start Guide

This section provides a rapid introduction to building your first GoMeta module.

### Step 1: Create Module Structure

```bash
mkdir -p mymodule
cd mymodule
```

### Step 2: Define Module

Create `mymodule.go`:

```go
package mymodule

import (
    "github.com/kousha/gometa/core"
)

type MyModule struct {
    *core.BaseModule
}

func New() *MyModule {
    return &MyModule{
        BaseModule: core.NewBaseModule("mymodule").
            WithDependencies("parser").
            WithPriority(core.PriorityNormal),
    }
}

func (m *MyModule) Process(ctx *core.Context) error {
    ctx.Logger.Info("Processing mymodule")

    // Get parser output
    data, ok := ctx.Get("parser.output")
    if !ok {
        return core.NewModuleError("mymodule", "Process",
            "parser output not found", nil)
    }

    // Process data
    result := []string{"processed"}

    // Store result
    ctx.Set("mymodule.output", result)

    ctx.Logger.Info("mymodule complete")
    return nil
}
```

### Step 3: Write Tests

Create `mymodule_test.go`:

```go
package mymodule

import (
    "testing"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/config"
)

func TestMyModule(t *testing.T) {
    cfg := config.DefaultConfig()
    logger := core.NewLogger(cfg.Logging)
    ctx := core.NewContext(cfg, logger)

    module := New()

    // Setup test data
    ctx.Set("parser.output", []string{"test"})

    // Test
    if err := module.Process(ctx); err != nil {
        t.Fatalf("Process failed: %v", err)
    }

    // Verify
    result, ok := ctx.Get("mymodule.output")
    if !ok {
        t.Fatal("output not found")
    }

    if len(result.([]string)) == 0 {
        t.Fatal("output is empty")
    }
}
```

### Step 4: Register and Run

In `main.go`:

```go
package main

import (
    "log"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/internal/config"
    "github.com/kousha/gometa/internal/runtime"
    "yourproject/mymodule"
)

func main() {
    // Load config
    cfg, err := config.Load("gometa.yaml")
    if err != nil {
        log.Fatal(err)
    }

    // Create runtime
    rt := runtime.NewRuntime(cfg)

    // Register modules
    rt.RegisterModule(parser.New())
    rt.RegisterModule(mymodule.New())

    // Create context
    logger := core.NewLogger(cfg.Logging)
    ctx := core.NewContext(cfg, logger)

    // Run
    if err := rt.Run(ctx); err != nil {
        log.Fatalf("Execution failed: %v", err)
    }
}
```

### Step 5: Run Tests

```bash
go test ./mymodule/
```

**Congratulations!** You've created your first GoMeta module.

---

## Migration Guide

This section helps you migrate from old core patterns to the new structure.

### From Old Module Interface to New

**Before** (Old):
```go
type OldModule struct {
    name string
    deps []string
}

func (m *OldModule) Name() string { return m.name }
func (m *OldModule) Dependencies() []string { return m.deps }
func (m *OldModule) Priority() int { return 50 }
func (m *OldModule) Init(ctx *Context) error { return nil }
func (m *OldModule) Process(ctx *Context) error { /* logic */ }
func (m *OldModule) Shutdown(ctx *Context) error { return nil }
```

**After** (New with BaseModule):
```go
type NewModule struct {
    *core.BaseModule
}

func New() *NewModule {
    return &NewModule{
        BaseModule: core.NewBaseModule("mymodule").
            WithDependencies("parser").
            WithPriority(core.PriorityNormal),
    }
}

// Only override Process
func (m *NewModule) Process(ctx *core.Context) error {
    // Your logic here
}
```

**Benefits**:
- 80% less boilerplate
- Fluent configuration API
- Enforced Process() implementation
- Thread-safe by default

### Priority Changes

**Before** (Old):
```go
const (
    PriorityHighest = 100
    PriorityHigh    = 75
    PriorityNormal  = 50
    PriorityLow     = 25
    PriorityLowest  = 0
)
```

**After** (New):
```go
const (
    PriorityCritical = 0  // Infrastructure
    PriorityHigh     = 1  // Core logic
    PriorityNormal   = 2  // Extensions (default)
    PriorityLow      = 3  // Optional
)
```

**Migration**:
- `PriorityHighest` → `PriorityCritical`
- `PriorityHigh` → `PriorityHigh`
- `PriorityNormal` → `PriorityNormal`
- `PriorityLow/Lowest` → `PriorityLow`

### Error Handling Changes

**Before** (Old):
```go
if err != nil {
    return fmt.Errorf("failed to parse: %w", err)
}
```

**After** (New with structured errors):
```go
if err != nil {
    return core.NewModuleError("parser", "Process",
        "failed to parse file", err).
        WithContext("file", filename)
}
```

**Benefits**:
- Structured error information
- Automatic module/phase tracking
- Contextual debugging data
- Error chain support

### Context API Changes

**Before** (Old):
```go
data := ctx.Get("key")  // Returns interface{}, panic if not found
```

**After** (New):
```go
data, ok := ctx.Get("key")  // Returns (interface{}, bool)
if !ok {
    return errors.New("key not found")
}

// Or use typed getters
str, ok := ctx.GetString("key")
```

**Benefits**:
- Safe retrieval with ok-check
- Typed getters for common types
- No panics on missing keys (unless using MustGet)

### Runtime Changes

**Before** (Old):
```go
runtime := core.NewRuntime()
runtime.RegisterModule(parser)
runtime.Run()
```

**After** (New):
```go
cfg, _ := config.Load("gometa.yaml")
rt := runtime.NewRuntime(cfg)
rt.RegisterModule(parser.New())

logger := core.NewLogger(cfg.Logging)
ctx := core.NewContext(cfg, logger)
rt.Run(ctx)
```

**Benefits**:
- Explicit configuration management
- Structured logging with context
- Context-based communication
- Metrics and tracing support

---

## Best Practices

### Module Design

1. **Single Responsibility**: Each module should do one thing well
2. **Explicit Dependencies**: Declare all dependencies in DependsOn()
3. **Fail Fast**: Return errors immediately, don't continue with bad data
4. **Structured Logging**: Use ctx.Logger with structured fields
5. **Event Publishing**: Emit events for module completion

### Error Handling

1. **Use Structured Errors**: CoreError for core, ModuleError for modules
2. **Add Context**: Use WithContext() to add debugging information
3. **Wrap Errors**: Preserve error chains with %w or error constructors
4. **Don't Panic**: Return errors, don't panic (except in constructors with invalid state)
5. **Check Dependencies**: Always verify dependency data exists before using

### Performance

1. **Minimize Init Time**: Keep Init() < 100ms
2. **Use Typed Getters**: GetString() is faster than Get() + type assertion
3. **Avoid Blocking**: Don't block in Process() unless necessary
4. **Resource Cleanup**: Always clean up in Shutdown()
5. **Metrics**: Use metrics collector to track performance

### Testing

1. **Test All Phases**: Init, Process, Shutdown
2. **Mock Dependencies**: Use ctx.Set() to provide test data
3. **Table-Driven Tests**: Test multiple scenarios with one test function
4. **Coverage Target**: Aim for 90%+ line coverage
5. **Test Errors**: Test error paths, not just happy path

### Configuration

1. **Embed BaseConfig**: Use it for common fields
2. **Validate Early**: Validate in constructor or Init()
3. **Provide Defaults**: Always have sensible defaults
4. **Document Settings**: Comment all config fields
5. **Immutability**: Make configs immutable after construction

---

## Troubleshooting

### Module Not Executing

**Problem**: Module registered but doesn't execute

**Causes**:
1. Circular dependency detected
2. Missing dependency not registered
3. Self-reference in dependencies

**Solution**:
```go
// Check registry for errors
registry := rt.GetRegistry()
if err := registry.Validate(); err != nil {
    log.Printf("Registry validation failed: %v", err)
}

// Check execution order
modules, err := registry.GetExecutionOrder()
if err != nil {
    log.Printf("Failed to get execution order: %v", err)
}
```

### Context Data Not Found

**Problem**: `ctx.Get()` returns ok=false

**Causes**:
1. Dependency module didn't run yet
2. Dependency didn't store data
3. Wrong key name

**Solution**:
```go
// Verify dependencies in DependsOn()
func (m *MyModule) DependsOn() []string {
    return []string{"parser"}  // Ensure dependency declared
}

// Check before using
data, ok := ctx.Get("parser.output")
if !ok {
    return core.NewModuleError("mymodule", "Process",
        "parser output not found", nil).
        WithContext("expected_key", "parser.output")
}
```

### Priority Not Working

**Problem**: Modules not executing in expected order

**Cause**: Dependencies override priority

**Solution**:
```
Priority only affects independent modules.
If A depends on B, B always runs first regardless of priority.

Example:
- Module A (P0, depends on B)
- Module B (P3, no deps)

Execution: B → A (dependency overrides priority)
```

**Debugging**:
```go
registry := rt.GetRegistry()
groups, err := registry.GetParallelGroups()
if err != nil {
    log.Fatal(err)
}

for i, group := range groups {
    fmt.Printf("Group %d:\n", i)
    for _, module := range group {
        fmt.Printf("  - %s (P%d)\n", module.Name(), module.Priority())
    }
}
```

### Error Context Lost

**Problem**: Error message doesn't include context

**Solution**: Use structured errors with context

```go
// DON'T
return fmt.Errorf("parse failed")

// DO
return core.NewModuleError("parser", "Process",
    "failed to parse file", err).
    WithContext("file", filename).
    WithContext("line", lineNum)
```

### Memory Leak

**Problem**: Memory usage grows over time

**Causes**:
1. Not cleaning up in Shutdown()
2. Goroutines not terminated
3. Large data stored in context

**Solution**:
```go
// Clean up in Shutdown
func (m *MyModule) Shutdown(ctx *core.Context) error {
    // Close connections
    if m.conn != nil {
        m.conn.Close()
    }

    // Delete large data from context
    ctx.Delete("mymodule.large_data")

    return nil
}
```

### Metrics Not Collected

**Problem**: No metrics data available

**Causes**:
1. Metrics collector not set
2. Metrics disabled

**Solution**:
```go
// Ensure metrics enabled
rt := runtime.NewRuntime(cfg)
collector := observability.NewMetricsCollector()
rt.SetMetricsCollector(collector)

// After execution
allMetrics := rt.GetMetricsCollector().GetAllMetrics()
fmt.Printf("Metrics: %+v\n", allMetrics)
```

---

## Module Lifecycle Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                     Runtime.Run(ctx)                        │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
              ┌──────────────────────┐
              │  Resolve Module      │
              │  Execution Order     │
              │  (DAG Topological    │
              │   Sort)              │
              └──────────┬───────────┘
                         │
                         ▼
         ┌───────────────────────────────────┐
         │  For Each Module in Order:        │
         └───────────────┬───────────────────┘
                         │
           ┌─────────────┼─────────────┐
           │             │             │
           ▼             ▼             ▼
      ┌────────┐   ┌─────────┐   ┌──────────┐
      │ Init() │──▶│Process()│──▶│Shutdown()│
      └────────┘   └─────────┘   └──────────┘
           │             │             │
           │             │             │
       On Error     On Error       On Error
           │             │             │
           └─────────────┴─────────────┘
                         │
                         ▼
                 ┌───────────────┐
                 │  Stop Pipeline│
                 │  Return Error │
                 └───────────────┘
```

---

## Related Documents

- [Core System Architecture](../architecture/01-core-system.md)
- [Module Development Guide](../development/module-development.md)
- [Module Priority System](../MODULE_PRIORITY_SYSTEM.md)
- [Circular Dependency Detection](../CIRCULAR_DEPENDENCY_DETECTION.md)
- [Error Recovery Guide](../ERROR_RECOVERY_GUIDE.md)
- [Pipeline Stages](../PIPELINE_STAGES.md)
- [Observability Guide](../OBSERVABILITY.md)

---

## API Summary Table

| Category | API | Purpose |
|----------|-----|---------|
| **Module** | `Module` interface | Define custom modules |
| | `BaseModule` | Reduce boilerplate |
| | `Name()` | Module identifier |
| | `DependsOn()` | Declare dependencies |
| | `Priority()` | Execution order |
| | `Init()` | Initialize |
| | `Process()` | Main logic |
| | `Shutdown()` | Cleanup |
| **Config** | `BaseConfig` | Standard config pattern |
| | `NewBaseConfig()` | Create config |
| | `WithEnabled()` | Enable/disable |
| | `WithTimeout()` | Set timeout |
| | `WithSettings()` | Configure settings |
| | `Validate()` | Validate config |
| **Priority** | `PriorityCritical` | Infrastructure (P0) |
| | `PriorityHigh` | Core logic (P1) |
| | `PriorityNormal` | Extensions (P2) |
| | `PriorityLow` | Optional (P3) |
| **Errors** | `CoreError` | Core operation errors |
| | `ModuleError` | Module lifecycle errors |
| | `NewCoreError()` | Create core error |
| | `NewModuleError()` | Create module error |
| | `WithContext()` | Add error context |
| **Context** | `NewContext()` | Create context |
| | `Set()` | Store data |
| | `Get()` | Retrieve data |
| | `GetString()` | Get typed value |
| | `Has()` | Check existence |
| | `Delete()` | Remove data |
| | `GetCorrelationID()` | Get trace ID |
| **Runtime** | `NewRuntime()` | Create runtime |
| | `RegisterModule()` | Register module |
| | `Run()` | Execute pipeline |
| | `UseStages()` | Enable stages |
| | `SetDefaultRecoveryPolicy()` | Set recovery |
| | `GetMetricsCollector()` | Get metrics |

---

**For implementation details, see `core/*.go` and `internal/runtime/runtime.go`**

**Last Updated**: November 10, 2025
**Version**: 2.0
**Status**: Complete
