# Architecture Components Design

**Tasks**: 0.2.3-0.2.8 (Issue #243) | **Status**: ✅ Complete | **Date**: November 7, 2025

## Overview

This document defines the design for 6 critical architecture components in GoMeta-HTTP:

1. Module Abstraction Layer
2. Plugin System Boundaries
3. Component Communication Protocol
4. Error Handling Strategy
5. Configuration System Architecture
6. Logging & Observability Layer

---

## 1. Module Abstraction Layer (Task 0.2.3)

### Purpose

Provide a clean, consistent interface for all modules while reducing boilerplate through base implementations.

### Component Architecture

```
┌──────────────────────────────────────────┐
│         Module Interface (core/)          │
│  - Name(), Priority(), Dependencies()    │
│  - Init(), Process(), Shutdown()         │
└───────────────┬──────────────────────────┘
                │ implements
                ▼
┌──────────────────────────────────────────┐
│      BaseModule (core/base_module.go)    │
│  - Common fields (name, priority, deps)  │
│  - Default implementations               │
│  - Lifecycle hooks                       │
└───────────────┬──────────────────────────┘
                │ extends
                ▼
┌──────────────────────────────────────────┐
│      Concrete Module (modules/*/*)       │
│  - Module-specific logic                 │
│  - Overrides Process() + custom methods  │
└──────────────────────────────────────────┘
```

### Module Interface Definition

```go
// core/module.go
package core

type Module interface {
    // Identity
    Name() string
    Priority() int
    Dependencies() []string

    // Lifecycle
    Init(ctx Context) error
    Process(ctx Context) error
    Shutdown(ctx Context) error

    // Hooks (optional)
    OnEvent(event Event)
    Validate(ctx Context) error
}
```

### Base Module Implementation

```go
// core/base_module.go
package core

type BaseModule struct {
    name     string
    priority int
    deps     []string
    logger   Logger
}

func NewBaseModule(name string, priority int, deps []string) *BaseModule {
    return &BaseModule{
        name:     name,
        priority: priority,
        deps:     deps,
    }
}

// Interface implementations with sensible defaults
func (b *BaseModule) Name() string           { return b.name }
func (b *BaseModule) Priority() int          { return b.priority }
func (b *BaseModule) Dependencies() []string { return b.deps }

// Default Init stores logger
func (b *BaseModule) Init(ctx Context) error {
    b.logger = ctx.Logger()
    b.logger.Info("initializing module", "module", b.name)
    return nil
}

// Default Process is no-op (modules override)
func (b *BaseModule) Process(ctx Context) error {
    return nil
}

// Default Shutdown is no-op
func (b *BaseModule) Shutdown(ctx Context) error {
    b.logger.Info("shutting down module", "module", b.name)
    return nil
}

// Default OnEvent is no-op
func (b *BaseModule) OnEvent(event Event) {}

// Default Validate is no-op
func (b *BaseModule) Validate(ctx Context) error {
    return nil
}

// Helper methods for concrete modules
func (b *BaseModule) Log(level string, msg string, args ...interface{}) {
    switch level {
    case "debug":
        b.logger.Debug(msg, args...)
    case "info":
        b.logger.Info(msg, args...)
    case "warn":
        b.logger.Warn(msg, args...)
    case "error":
        b.logger.Error(msg, args...)
    }
}
```

### Concrete Module Example

```go
// modules/parser/parser.go
package parser

import "github.com/iRavenIO/GoMeta-HTTP/core"

type Parser struct {
    *core.BaseModule  // Embed base module
    config *Config
}

func NewParser(cfg *Config) *Parser {
    return &Parser{
        BaseModule: core.NewBaseModule("parser", core.PriorityHigh, []string{}),
        config:     cfg,
    }
}

// Override Init to add custom initialization
func (p *Parser) Init(ctx core.Context) error {
    // Call base implementation
    if err := p.BaseModule.Init(ctx); err != nil {
        return err
    }

    // Custom initialization
    ctx.Set("parser.config", p.config)
    return nil
}

// Override Process with actual logic
func (p *Parser) Process(ctx core.Context) error {
    p.Log("info", "parsing YAML", "file", p.config.Path)

    // Parse YAML
    ast, err := p.parseYAML()
    if err != nil {
        return err
    }

    // Store in context
    ctx.Set("parser.ast", ast)

    // Publish event
    ctx.EventBus().Publish("parser.complete", Event{
        Type: "parser.complete",
        Data: ast,
    })

    return nil
}

func (p *Parser) parseYAML() (*AST, error) {
    // Implementation
    return nil, nil
}
```

### Benefits

- **Boilerplate Reduction**: Removes ~60 lines per module (×12 = 720 LOC saved)
- **Consistency**: All modules follow same patterns
- **Easier Testing**: Can test base module once, modules only test custom logic
- **Simpler Modules**: Concrete modules only implement what's unique

---

## 2. Plugin System Boundaries (Task 0.2.4)

### Purpose

Define clear boundaries between plugin system and core runtime, ensuring isolation and security.

### Architecture

```
┌────────────────────────────────────────────────────┐
│              GoMeta Runtime Process                 │
│  ┌──────────────────────────────────────────────┐  │
│  │         internal/runtime/                     │  │
│  │  - Module orchestration                       │  │
│  │  - Lifecycle management                       │  │
│  └──────────────┬───────────────────────────────┘  │
│                 │                                    │
│  ┌──────────────▼───────────────────────────────┐  │
│  │       modules/plugin/ (PluginManager)        │  │
│  │  - Plugin discovery                           │  │
│  │  - Process management                         │  │
│  │  - RPC client management                      │  │
│  │  - Health monitoring                          │  │
│  │  - Hot reload                                 │  │
│  └──────────────┬───────────────────────────────┘  │
│                 │                                    │
│                 │ RPC (hashicorp/go-plugin)         │
│                 ▼                                    │
└─────────────────┼────────────────────────────────────┘
                  │
                  │ Process boundary (isolation)
                  │
┌─────────────────▼────────────────────────────────────┐
│            Plugin Process (separate OS process)      │
│  ┌──────────────────────────────────────────────┐   │
│  │           sdk/plugin/                         │   │
│  │  - Plugin interface                           │   │
│  │  - RPC server                                 │   │
│  │  - Serialization helpers                      │   │
│  └──────────────┬───────────────────────────────┘   │
│                 │                                     │
│  ┌──────────────▼───────────────────────────────┐   │
│  │      User Plugin Implementation              │   │
│  │  - implements Plugin interface               │   │
│  │  - Process() method with custom logic        │   │
│  └──────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────┘
```

### Boundary Definition

#### Boundary 1: Runtime ↔ PluginManager

**Interface**: Module interface (same as all modules)

```go
// Runtime sees plugin manager as just another module
type PluginModule interface {
    Name() string
    Priority() int
    Dependencies() []string
    Init(ctx Context) error
    Process(ctx Context) error
    Shutdown(ctx Context) error
}
```

**Contract**:
- Runtime knows nothing about plugins
- PluginManager handles all plugin complexity
- PluginManager stores plugin results in context

#### Boundary 2: PluginManager ↔ Plugin Process

**Interface**: RPC protocol (hash icorp/go-plugin)

```go
// modules/plugin/protocol.go

type PluginProtocol interface {
    // Plugin metadata
    Name() string
    Version() string

    // Lifecycle
    Init(config map[string]interface{}) error
    Shutdown() error

    // Processing
    Process(data []byte) ([]byte, error)

    // Health
    Health() (bool, error)
}
```

**Contract**:
- All communication via RPC (no shared memory)
- Data serialized as JSON
- Plugins cannot directly access runtime state
- Timeouts enforced on all RPC calls

#### Boundary 3: SDK ↔ User Plugin

**Interface**: Plugin interface (Go interface)

```go
// sdk/plugin/plugin.go

type Plugin interface {
    Name() string
    Version() string
    Init(config map[string]interface{}) error
    Process(data []byte) ([]byte, error)
    Shutdown() error
}
```

**Contract**:
- User implements Plugin interface
- SDK handles RPC server setup
- SDK provides serialization helpers
- User plugin is completely isolated

### Security Boundaries

1. **Process Isolation**
   - Plugin crashes don't affect runtime
   - Resource limits enforced by OS
   - Plugins cannot access runtime memory

2. **RPC Isolation**
   - Validated handshake (prevents rogue plugins)
   - Timeouts prevent hanging
   - Protocol version checking

3. **Filesystem Isolation**
   - Plugins run in own working directory
   - No access to runtime internals
   - Config passed via RPC only

### Plugin Discovery Rules

```go
// modules/plugin/discovery.go

// Discovery scans plugin directory for valid plugins
func (pm *PluginManager) Discover(dir string) ([]PluginMetadata, error) {
    // 1. Find all executables matching pattern: gometa-plugin-*
    // 2. Execute with --handshake flag
    // 3. Verify protocol version
    // 4. Extract metadata (name, version)
    // 5. Return valid plugins
}
```

**Naming Convention**: `gometa-plugin-{name}`

**Example**:
- `gometa-plugin-swagger`
- `gometa-plugin-graphql`
- `gometa-plugin-validation`

### Hot Reload Protocol

```go
// modules/plugin/hotreload.go

func (pm *PluginManager) ReloadPlugin(name string) error {
    // 1. Detect file change (fsnotify)
    // 2. Start new plugin process
    // 3. Perform handshake
    // 4. Initialize new plugin
    // 5. Swap RPC client (atomic)
    // 6. Kill old plugin process
    // 7. Update registry
}
```

**Constraints**:
- Only one reload at a time per plugin (mutex)
- Old plugin must finish current requests
- Graceful shutdown with timeout

---

## 3. Component Communication Protocol (Task 0.2.5)

### Purpose

Define how components (modules, plugins, core packages) communicate in a decoupled, observable way.

### Communication Patterns

#### Pattern 1: Context-Based (Tight Coupling)

**Use Case**: Direct data sharing between dependent modules

```
Parser → Context.Set("parser.ast", ast)
           ↓
Generator → Context.Get("parser.ast") → AST
```

**When to Use**:
- Module has explicit dependency
- Data is required (not optional)
- Synchronous access needed

**Contract**: Context keys follow `module.key` naming

```go
// Recommended: Define typed keys
const (
    KeyParserAST     = "parser.ast"
    KeyParserConfig  = "parser.config"
    KeyGeneratorPlan = "generator.plan"
)
```

#### Pattern 2: Event-Based (Loose Coupling)

**Use Case**: Broadcasting state changes, optional observers

```
Parser → EventBus.Publish("parser.complete", event)
           ↓
Logger → EventBus.Subscribe("**", logEvent)
Metrics → EventBus.Subscribe("**.complete", recordMetric)
```

**When to Use**:
- No explicit dependency
- Multiple subscribers possible
- Asynchronous notification
- Optional observers

**Contract**: Event topics follow `module.action` naming

```go
// Standard event topics
const (
    EventModuleInit      = "module.init"
    EventModuleProcess   = "module.process"
    EventModuleShutdown  = "module.shutdown"
    EventParserComplete  = "parser.complete"
    EventGeneratorPlan   = "generator.plan_created"
)
```

#### Pattern 3: Plugin RPC (Process Boundary)

**Use Case**: Communication across process boundaries

```
PluginManager → RPC.Call("Process", data)
                  ↓
Plugin Process → Process(data) → result
                  ↓
PluginManager ← RPC.Result(result)
```

**When to Use**:
- Plugin interaction
- Process isolation required
- Untrusted code execution

**Contract**: All data serialized as JSON

```go
type PluginRequest struct {
    Data   []byte
    Config map[string]interface{}
}

type PluginResponse struct {
    Data  []byte
    Error string
}
```

### Communication Flow Diagram

```
┌─────────┐
│ Parser  │
└────┬────┘
     │ 1. Process YAML
     ├──► Context.Set("parser.ast", ast)
     └──► EventBus.Publish("parser.complete", evt)
              │
              ├──► Logger (subscribes to all events)
              ├──► Metrics (subscribes to **.complete)
              └──► [other observers]

┌──────────┐
│Generator │
└────┬─────┘
     │ 2. Generate code
     ├──► ast := Context.Get("parser.ast")
     ├──► plan := createPlan(ast)
     ├──► Context.Set("generator.plan", plan)
     └──► EventBus.Publish("generator.plan_created", evt)

┌──────────────┐
│ PluginManager│
└────┬─────────┘
     │ 3. Execute plugins
     ├──► plan := Context.Get("generator.plan")
     └──► for each plugin:
             RPC.Call("Process", serialize(plan))
             wait for response
             store result in Context
```

### Event Payload Standard

```go
type Event struct {
    // Required fields
    Type      string      // Event type (e.g., "parser.complete")
    Timestamp time.Time   // When event occurred
    Source    string      // Module name that published

    // Optional fields
    Data      interface{} // Event-specific data
    Error     error       // If event represents error
    Metadata  map[string]interface{} // Additional context
}
```

### Error Propagation

**Via Events**:
```go
// Module publishes error event
ctx.EventBus().Publish("module.error", Event{
    Type:   "module.error",
    Source: "parser",
    Error:  err,
    Data:   map[string]interface{}{
        "file": "gometa.yaml",
        "line": 42,
    },
})
```

**Via Return Values**:
```go
// Module returns error from Process()
func (p *Parser) Process(ctx Context) error {
    if err := p.validate(); err != nil {
        return fmt.Errorf("parser validation failed: %w", err)
    }
    return nil
}
```

---

## 4. Error Handling Strategy (Task 0.2.6)

### Purpose

Consistent, observable, debuggable error handling across all components.

### Error Types Hierarchy

```
CoreError (interface)
  │
  ├── ModuleError
  │     ├── InitError
  │     ├── ProcessError
  │     └── ShutdownError
  │
  ├── ConfigError
  │     ├── ParseError
  │     ├── ValidationError
  │     └── MissingFieldError
  │
  ├── PluginError
  │     ├── LoadError
  │     ├── RPCError
  │     └── TimeoutError
  │
  └── ContextError
        ├── KeyNotFoundError
        └── TypeMismatchError
```

### Error Type Definitions

```go
// core/errors.go

// CoreError is base error interface
type CoreError interface {
    error
    Code() string         // Error code (e.g., "MODULE_INIT_FAILED")
    Component() string    // Component that failed (e.g., "parser")
    Unwrap() error        // Wrapped error
    Context() map[string]interface{} // Additional context
}

// ModuleError represents module-specific errors
type ModuleError struct {
    module  string
    stage   string // "init", "process", "shutdown"
    err     error
    context map[string]interface{}
}

func NewModuleError(module, stage string, err error) *ModuleError {
    return &ModuleError{
        module:  module,
        stage:   stage,
        err:     err,
        context: make(map[string]interface{}),
    }
}

func (e *ModuleError) Error() string {
    return fmt.Sprintf("module %s failed during %s: %v", e.module, e.stage, e.err)
}

func (e *ModuleError) Code() string {
    return fmt.Sprintf("MODULE_%s_FAILED", strings.ToUpper(e.stage))
}

func (e *ModuleError) Component() string {
    return e.module
}

func (e *ModuleError) Unwrap() error {
    return e.err
}

func (e *ModuleError) Context() map[string]interface{} {
    return e.context
}

func (e *ModuleError) WithContext(key string, value interface{}) *ModuleError {
    e.context[key] = value
    return e
}
```

### Error Handling Patterns

#### Pattern 1: Return Errors (Recommended)

```go
func (p *Parser) Process(ctx Context) error {
    if err := p.validate(); err != nil {
        // Wrap with context
        return NewModuleError("parser", "process", err).
            WithContext("file", p.config.Path)
    }
    return nil
}
```

#### Pattern 2: Panic for Fatal Errors

```go
// Only for truly unrecoverable errors
func (r *Runtime) init() {
    if r.registry == nil {
        panic("runtime: registry is nil (programming error)")
    }
}
```

#### Pattern 3: Event-Based Error Reporting

```go
func (p *Parser) Process(ctx Context) error {
    if err := p.parse(); err != nil {
        // Publish error event for observers
        ctx.EventBus().Publish("parser.error", Event{
            Type:   "parser.error",
            Source: "parser",
            Error:  err,
        })
        return err
    }
    return nil
}
```

### Error Recovery

```go
// internal/runtime/executor.go

func (e *Executor) executeModule(m Module, ctx Context) error {
    defer func() {
        if r := recover(); r != nil {
            // Convert panic to error
            err := fmt.Errorf("module panicked: %v\n%s", r, debug.Stack())
            ctx.EventBus().Publish("module.panic", Event{
                Type:   "module.panic",
                Source: m.Name(),
                Error:  err,
            })
        }
    }()

    return m.Process(ctx)
}
```

### Error Logging

```go
// All errors logged automatically
func (r *Runtime) Run() error {
    for _, module := range r.modules {
        if err := module.Process(r.ctx); err != nil {
            // Log error with full context
            r.logger.Error("module process failed",
                "module", module.Name(),
                "error", err,
                "code", err.(CoreError).Code(),
                "context", err.(CoreError).Context(),
            )
            return err
        }
    }
    return nil
}
```

---

## 5. Configuration System Architecture (Task 0.2.7)

### Purpose

Flexible, validated, hot-reloadable configuration for all components.

### Configuration Hierarchy

```
┌─────────────────────────────────────┐
│      gometa.yaml (user config)      │
└────────────┬────────────────────────┘
             │ loaded by
             ▼
┌─────────────────────────────────────┐
│    internal/config/loader.go        │
│  - YAML parsing                     │
│  - Environment variable expansion   │
│  - Include file resolution          │
└────────────┬────────────────────────┘
             │ produces
             ▼
┌─────────────────────────────────────┐
│      Config struct                  │
│  - Validated                        │
│  - Type-safe                        │
│  - Defaults applied                 │
└────────────┬────────────────────────┘
             │ distributed to
             ├──► core.BaseConfig → All modules
             ├──► PluginConfig → PluginManager
             └──► ModuleConfig → Specific modules
```

### Configuration Schema

```yaml
# gometa.yaml
name: myapp
version: 1.0.0

# Core configuration
core:
  log_level: info
  enable_stages: false
  stage_timeout: 30s

# Database configuration
database:
  dialect: sqlite
  connection: app.db
  migrations_path: ./migrations

# Models
models:
  - name: User
    fields:
      - name: email
        type: string

# REST API
rest:
  enabled: true
  prefix: /api/v1
  endpoints:
    - model: User
      methods: [GET, POST, PUT, DELETE]

# Module-specific configuration
modules:
  parser:
    enabled: true
    strict: true

  generator:
    enabled: true
    output_dir: ./generated

  plugin:
    enabled: true
    directory: ./plugins
    timeout: 30s
    hot_reload: true

# Plugin configuration
plugins:
  swagger:
    enabled: true
    output: ./docs/swagger.json

  graphql:
    enabled: false
```

### Configuration Structs

```go
// internal/config/config.go

type Config struct {
    Name     string       `yaml:"name" validate:"required"`
    Version  string       `yaml:"version" validate:"required,semver"`
    Core     CoreConfig   `yaml:"core"`
    Database DatabaseConfig `yaml:"database"`
    Models   []ModelConfig  `yaml:"models"`
    REST     RESTConfig     `yaml:"rest"`
    Modules  map[string]ModuleConfig `yaml:"modules"`
    Plugins  map[string]PluginConfig `yaml:"plugins"`
}

type CoreConfig struct {
    LogLevel      string        `yaml:"log_level" default:"info"`
    EnableStages  bool          `yaml:"enable_stages" default:"false"`
    StageTimeout  time.Duration `yaml:"stage_timeout" default:"30s"`
}

type ModuleConfig struct {
    Enabled bool                   `yaml:"enabled" default:"true"`
    Config  map[string]interface{} `yaml:"config"`
}

type PluginConfig struct {
    Enabled bool                   `yaml:"enabled" default:"true"`
    Timeout time.Duration          `yaml:"timeout" default:"30s"`
    Config  map[string]interface{} `yaml:"config"`
}
```

### Configuration Loading

```go
// internal/config/loader.go

func LoadConfig(path string) (*Config, error) {
    // 1. Read file
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    // 2. Expand environment variables
    data = expandEnv(data)

    // 3. Parse YAML
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("failed to parse config: %w", err)
    }

    // 4. Apply defaults
    applyDefaults(&cfg)

    // 5. Validate
    if err := cfg.Validate(); err != nil {
        return nil, fmt.Errorf("config validation failed: %w", err)
    }

    return &cfg, nil
}
```

### Configuration Validation

```go
// internal/config/config.go

func (c *Config) Validate() error {
    var errs []error

    // Validate name
    if c.Name == "" {
        errs = append(errs, fmt.Errorf("name is required"))
    }

    // Validate version (semver)
    if _, err := semver.Parse(c.Version); err != nil {
        errs = append(errs, fmt.Errorf("invalid version: %w", err))
    }

    // Validate database
    if err := c.Database.Validate(); err != nil {
        errs = append(errs, fmt.Errorf("database config invalid: %w", err))
    }

    // Validate models
    for i, model := range c.Models {
        if err := model.Validate(); err != nil {
            errs = append(errs, fmt.Errorf("model %d invalid: %w", i, err))
        }
    }

    if len(errs) > 0 {
        return errors.Join(errs...)
    }

    return nil
}
```

### Hot Reload

```go
// internal/config/watcher.go

func (c *Config) Watch(callback func(*Config)) error {
    watcher, err := fsnotify.NewWatcher()
    if err != nil {
        return err
    }

    go func() {
        for {
            select {
            case event := <-watcher.Events:
                if event.Op&fsnotify.Write == fsnotify.Write {
                    // Reload config
                    newCfg, err := LoadConfig(event.Name)
                    if err != nil {
                        log.Printf("config reload failed: %v", err)
                        continue
                    }

                    // Notify callback
                    callback(newCfg)
                }
            }
        }
    }()

    return watcher.Add(c.Path)
}
```

---

## 6. Logging & Observability Layer (Task 0.2.8)

### Purpose

Consistent, structured logging and observability across all components with minimal overhead.

### Logging Architecture

```
┌──────────────────────────────────────┐
│      Application Code                │
│  - Modules, Runtime, Plugins         │
└────────────┬─────────────────────────┘
             │ uses
             ▼
┌──────────────────────────────────────┐
│    internal/logger/Logger interface  │
│  - Debug(), Info(), Warn(), Error()  │
│  - Structured logging                │
└────────────┬─────────────────────────┘
             │ implemented by
             ▼
┌──────────────────────────────────────┐
│   internal/logger/SlogAdapter        │
│  - Wraps log/slog                    │
│  - Adds GoMeta-specific fields       │
└────────────┬─────────────────────────┘
             │ writes to
             ▼
┌──────────────────────────────────────┐
│         Output Destinations          │
│  - stdout (development)              │
│  - file (production)                 │
│  - external (e.g., Loki, CloudWatch) │
└──────────────────────────────────────┘
```

### Logger Interface

```go
// internal/logger/logger.go

type Logger interface {
    Debug(msg string, args ...interface{})
    Info(msg string, args ...interface{})
    Warn(msg string, args ...interface{})
    Error(msg string, args ...interface{})
    With(args ...interface{}) Logger
}
```

### Slog Adapter Implementation

```go
// internal/logger/adapter.go

type SlogAdapter struct {
    logger *slog.Logger
}

func NewSlogAdapter(logger *slog.Logger) *SlogAdapter {
    return &SlogAdapter{logger: logger}
}

func (s *SlogAdapter) Debug(msg string, args ...interface{}) {
    s.logger.Debug(msg, args...)
}

func (s *SlogAdapter) Info(msg string, args ...interface{}) {
    s.logger.Info(msg, args...)
}

func (s *SlogAdapter) Warn(msg string, args ...interface{}) {
    s.logger.Warn(msg, args...)
}

func (s *SlogAdapter) Error(msg string, args ...interface{}) {
    s.logger.Error(msg, args...)
}

func (s *SlogAdapter) With(args ...interface{}) Logger {
    return &SlogAdapter{
        logger: s.logger.With(args...),
    }
}
```

### Structured Logging Pattern

```go
// Example: Parser module logging

func (p *Parser) Process(ctx Context) error {
    logger := ctx.Logger().With(
        "module", "parser",
        "file", p.config.Path,
    )

    logger.Info("starting YAML parsing")

    ast, err := p.parseYAML()
    if err != nil {
        logger.Error("parsing failed",
            "error", err,
            "line", err.Line,
        )
        return err
    }

    logger.Info("parsing complete",
        "models", len(ast.Models),
        "duration_ms", time.Since(start).Milliseconds(),
    )

    return nil
}
```

### Log Levels

```go
const (
    LevelDebug = "debug"  // Detailed debugging info
    LevelInfo  = "info"   // General informational messages
    LevelWarn  = "warn"   // Warning messages
    LevelError = "error"  // Error messages
)
```

**Usage Guidelines**:
- **Debug**: Variable values, function entry/exit, detailed flow
- **Info**: Module lifecycle, major operations, success messages
- **Warn**: Deprecated usage, configuration issues, retry attempts
- **Error**: Failures, exceptions, critical issues

### Observability Metrics

```go
// internal/observability/metrics.go

type Metrics struct {
    mu sync.Mutex

    // Module execution metrics
    moduleExecutionCount   map[string]int64
    moduleExecutionTime    map[string]time.Duration
    moduleErrorCount       map[string]int64

    // Pipeline metrics
    pipelineExecutionCount int64
    pipelineSuccessCount   int64
    pipelineFailureCount   int64

    // Plugin metrics
    pluginCallCount        map[string]int64
    pluginCallDuration     map[string]time.Duration
    pluginErrorCount       map[string]int64
}

func NewMetrics() *Metrics {
    return &Metrics{
        moduleExecutionCount: make(map[string]int64),
        moduleExecutionTime:  make(map[string]time.Duration),
        moduleErrorCount:     make(map[string]int64),
        pluginCallCount:      make(map[string]int64),
        pluginCallDuration:   make(map[string]time.Duration),
        pluginErrorCount:     make(map[string]int64),
    }
}

func (m *Metrics) RecordModuleExecution(module string, duration time.Duration, err error) {
    m.mu.Lock()
    defer m.mu.Unlock()

    m.moduleExecutionCount[module]++
    m.moduleExecutionTime[module] += duration

    if err != nil {
        m.moduleErrorCount[module]++
    }
}

func (m *Metrics) GetModuleMetrics(module string) ModuleMetrics {
    m.mu.Lock()
    defer m.mu.Unlock()

    return ModuleMetrics{
        ExecutionCount: m.moduleExecutionCount[module],
        TotalTime:      m.moduleExecutionTime[module],
        ErrorCount:     m.moduleErrorCount[module],
        AverageTime:    m.moduleExecutionTime[module] / time.Duration(m.moduleExecutionCount[module]),
    }
}
```

### Event-Based Observability

```go
// Subscribe to all events for observability
func setupObservability(ctx Context) {
    metrics := NewMetrics()

    // Record all module events
    ctx.EventBus().Subscribe("module.**", func(evt Event) {
        switch evt.Type {
        case "module.init":
            // Track initialization
        case "module.process":
            // Track processing
        case "module.error":
            // Track errors
            metrics.RecordModuleExecution(
                evt.Source,
                evt.Data.(time.Duration),
                evt.Error,
            )
        }
    })

    // Export metrics periodically
    go func() {
        ticker := time.NewTicker(30 * time.Second)
        for range ticker.C {
            exportMetrics(metrics)
        }
    }()
}
```

### Performance Tracing

```go
// internal/observability/trace.go

type Trace struct {
    ID        string
    Operation string
    Start     time.Time
    End       time.Time
    Duration  time.Duration
    Module    string
    Success   bool
    Error     error
}

func StartTrace(module, operation string) *Trace {
    return &Trace{
        ID:        uuid.New().String(),
        Module:    module,
        Operation: operation,
        Start:     time.Now(),
    }
}

func (t *Trace) End(err error) {
    t.End = time.Now()
    t.Duration = t.End.Sub(t.Start)
    t.Success = (err == nil)
    t.Error = err

    // Log trace
    log.Printf("[TRACE] %s.%s duration=%dms success=%t",
        t.Module, t.Operation,
        t.Duration.Milliseconds(),
        t.Success,
    )
}
```

**Usage**:
```go
func (p *Parser) Process(ctx Context) error {
    trace := StartTrace("parser", "process")
    defer trace.End(nil)

    // ... processing logic

    return nil
}
```

---

## Integration Summary

### How Components Work Together

```
┌──────────────────────────────────────────────────────────┐
│                  Application Start                        │
└───────────────────┬──────────────────────────────────────┘
                    │
         ┌──────────▼───────────┐
         │ Load Configuration   │ (Component 5)
         │  - Parse gometa.yaml │
         │  - Validate          │
         │  - Apply defaults    │
         └──────────┬───────────┘
                    │
         ┌──────────▼───────────┐
         │ Initialize Logging   │ (Component 6)
         │  - Create logger     │
         │  - Set log level     │
         └──────────┬───────────┘
                    │
         ┌──────────▼───────────┐
         │ Create Runtime       │ (Component 1)
         │  - Initialize core   │
         │  - Create context    │
         │  - Create event bus  │
         └──────────┬───────────┘
                    │
         ┌──────────▼───────────┐
         │ Register Modules     │ (Component 1)
         │  - Parser, Generator │
         │  - PluginManager     │ (Component 2)
         │  - All other modules │
         └──────────┬───────────┘
                    │
         ┌──────────▼───────────┐
         │ Execute Pipeline     │ (Component 3)
         │  - Context sharing   │
         │  - Event publishing  │
         │  - Error handling    │ (Component 4)
         └──────────┬───────────┘
                    │
                    ▼
              Application End
```

### Component Dependencies

| Component | Depends On | Used By |
|-----------|-----------|---------|
| 1. Module Abstraction | - | All modules |
| 2. Plugin Boundaries | 1, 3, 6 | PluginManager, Plugins |
| 3. Communication | 6 | All components |
| 4. Error Handling | 3, 6 | All components |
| 5. Configuration | - | All components |
| 6. Logging | - | All components |

---

## Success Metrics

- [x] All 6 components designed
- [x] Clear interfaces defined
- [x] Integration points specified
- [x] Code examples provided
- [x] Communication patterns documented
- [x] Error handling strategy defined
- [x] Configuration schema defined
- [x] Logging patterns established
- [x] Observability metrics defined
- [x] Component interaction diagram created

---

## Related Documents

- [TARGET_DIRECTORY_STRUCTURE.md](./TARGET_DIRECTORY_STRUCTURE.md)
- [CORE_PACKAGE_BOUNDARIES.md](./CORE_PACKAGE_BOUNDARIES.md)
- [REDESIGN_AUDIT.md](./REDESIGN_AUDIT.md)

---

*End of Architecture Components Design*
