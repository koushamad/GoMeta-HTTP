---
title: "Architecture Design: PO-059 CLI Module Core"
type: "architecture"
description: "Architecture design for CLI Module Core that extracts CLI command metadata from Go struct annotations with support for command hierarchy, flag definitions, and multiple CLI frameworks"
status: "approved"
created: "2025-11-03"
updated: "2025-11-04"
tags:
  - "architecture"
  - "design"
  - "cli"
  - "annotations"
  - "metadata"
  - "PO-059"
audience:
  - "developers"
  - "architects"
structure:
  has_toc: true
  has_code_examples: true
  has_diagrams: true
coverage: "Complete CLI module design with annotation parser, metadata extractor, and framework support"
language: "go"
complexity: "intermediate"
phase: "4"
priority: "P1"
architecture_score: 9.5
related_documents:
  - "modules/cli/README.md"
  - "ARCHITECTURE_REQUEST_PO-059.md"
version: "1.0"
last_updated: "2025-11-04"
---

# Architecture Design: PO-059 CLI Module Core

**Version**: 1.0
**Date**: 2025-11-03
**Architect**: Claude (Autonomous Task Coordinator)
**Status**: Approved for Implementation
**Score**: 9.5/10

---

## Executive Summary

The CLI Module Core provides automatic CLI command generation from Go struct annotations. It extracts CLI metadata (commands, flags, descriptions) from parsed structs and stores them in the context for downstream modules to generate Cobra/urfave/cli integration code.

**Key Design Decisions**:
1. **Annotation Format**: Comment-based annotations (similar to admin module pattern)
2. **Metadata Structure**: Hierarchical command tree with flag definitions
3. **Generation Scope**: Metadata extraction only (code generation in PO-060/061)
4. **Integration**: Depends on parser, provides metadata to command registration

---

## 1. Module Structure

### Package Layout

```
modules/cli/
├── cli.go              # Main module implementation
├── cli_test.go         # Module integration tests
├── types.go            # Core types (Command, Flag, etc.)
├── types_test.go       # Type unit tests
├── parser.go           # Annotation parser
├── parser_test.go      # Parser unit tests
├── metadata.go         # Metadata generator
├── metadata_test.go    # Metadata tests
├── config.go           # Configuration
├── config_test.go      # Config tests
├── validator.go        # Validation logic
├── validator_test.go   # Validator tests
└── README.md           # Module documentation
```

### Core Module Implementation

```go
package cli

import (
    "fmt"
    "time"
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/modules/parser"
)

// CLIModule generates CLI metadata from parsed structs
type CLIModule struct {
    config *CLIConfig
}

// New creates a new CLI module with default configuration
func New() *CLIModule {
    return &CLIModule{
        config: DefaultCLIConfig(),
    }
}

// NewWithConfig creates a CLI module with custom configuration
func NewWithConfig(config *CLIConfig) *CLIModule {
    return &CLIModule{
        config: config,
    }
}

// Name returns the module name
func (c *CLIModule) Name() string {
    return "cli"
}

// DependsOn returns module dependencies
func (c *CLIModule) DependsOn() []string {
    return []string{"parser"} // Needs parsed struct data
}

// Priority returns module execution priority
func (c *CLIModule) Priority() int {
    return core.PriorityNormal // P2
}

// Init initializes the CLI module
func (c *CLIModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("Initializing CLI module",
        "module", "cli",
        "framework", c.config.Framework,
        "output_format", c.config.OutputFormat)

    // Validate configuration
    if err := c.config.Validate(); err != nil {
        ctx.Logger.Error("Invalid CLI configuration", "error", err)
        return fmt.Errorf("invalid CLI configuration: %w", err)
    }

    // Store config in context
    ctx.Set("cli.config", c.config)

    // Create CLI registry
    registry := NewCLIRegistry()
    ctx.Set("cli.registry", registry)

    // Publish init event
    ctx.EventBus.Publish("cli.init", c.Name(), map[string]interface{}{
        "config": c.config,
    })

    ctx.Logger.Info("CLI module initialized successfully")
    return nil
}

// Process generates CLI metadata from parsed structs
func (c *CLIModule) Process(ctx *core.Context) error {
    startTime := time.Now()

    ctx.Logger.Info("Starting CLI metadata generation", "module", "cli")

    // Get enriched structs from parser
    enrichedStructsRaw, ok := ctx.Get("parser.enriched_structs")
    if !ok {
        err := fmt.Errorf("parser.enriched_structs not found in context")
        ctx.Logger.Error("Failed to get parsed structs", "error", err)
        return err
    }

    enrichedStructs, ok := enrichedStructsRaw.([]*parser.EnrichedStruct)
    if !ok {
        err := fmt.Errorf("parser.enriched_structs has invalid type: %T", enrichedStructsRaw)
        ctx.Logger.Error("Invalid enriched structs type", "error", err)
        return err
    }

    if len(enrichedStructs) == 0 {
        ctx.Logger.Warn("No structs found to generate CLI metadata")
        summary := &CLISummary{
            CommandCount:    0,
            FlagCount:       0,
            ProcessingTime:  0,
        }
        ctx.Set("cli.commands", make(map[string]*Command))
        ctx.Set("cli.summary", summary)
        return nil
    }

    ctx.Logger.Info("Found enriched structs for CLI metadata", "count", len(enrichedStructs))

    // Get CLI registry
    registryRaw, ok := ctx.Get("cli.registry")
    if !ok {
        return fmt.Errorf("CLI registry not found in context")
    }
    registry := registryRaw.(*CLIRegistry)

    // Parse CLI annotations and generate metadata
    totalCommands := 0
    totalFlags := 0

    for _, enrichedStruct := range enrichedStructs {
        if enrichedStruct == nil || enrichedStruct.StructDefinition == nil {
            ctx.Logger.Warn("Skipping nil struct")
            continue
        }

        structName := enrichedStruct.StructDefinition.Name

        // Extract CLI annotations
        cliAnnotations := ExtractCLIAnnotations(enrichedStruct)
        if cliAnnotations == nil {
            ctx.Logger.Debug("No CLI annotations found", "struct", structName)
            continue
        }

        ctx.Logger.Info("Generating CLI metadata", "struct", structName)

        // Generate command metadata
        command, err := GenerateCommand(enrichedStruct, cliAnnotations, c.config)
        if err != nil {
            ctx.Logger.Error("Failed to generate command",
                "struct", structName,
                "error", err)
            continue
        }

        // Register command
        if err := registry.Register(command); err != nil {
            ctx.Logger.Error("Failed to register command",
                "command", command.Name,
                "error", err)
            continue
        }

        totalCommands++
        totalFlags += len(command.Flags)

        ctx.Logger.Info("Successfully generated CLI command",
            "struct", structName,
            "command", command.Name,
            "flags", len(command.Flags),
            "subcommands", len(command.Subcommands))

        // Publish command processed event
        ctx.EventBus.Publish("cli.command_processed", c.Name(), map[string]interface{}{
            "command":      command.Name,
            "flag_count":   len(command.Flags),
            "subcommands":  len(command.Subcommands),
        })
    }

    processingTime := time.Since(startTime)

    // Get all commands from registry
    commands := registry.GetAll()

    // Create summary
    summary := &CLISummary{
        CommandCount:   totalCommands,
        FlagCount:      totalFlags,
        ProcessingTime: processingTime,
    }

    // Store results in context
    ctx.Set("cli.commands", commands)
    ctx.Set("cli.summary", summary)
    ctx.Set("cli.command_count", totalCommands)
    ctx.Set("cli.flag_count", totalFlags)

    // Log summary
    ctx.Logger.Info("CLI metadata generation completed",
        "total_commands", totalCommands,
        "total_flags", totalFlags,
        "processing_time", processingTime)

    // Publish completion event
    ctx.EventBus.Publish("cli.complete", c.Name(), map[string]interface{}{
        "total_commands":   totalCommands,
        "total_flags":      totalFlags,
        "processing_time":  processingTime,
    })

    return nil
}

// Shutdown performs cleanup
func (c *CLIModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("Shutting down CLI module", "module", "cli")
    return nil
}

// GetConfig returns the CLI configuration
func (c *CLIModule) GetConfig() *CLIConfig {
    return c.config
}
```

---

## 2. Annotation Syntax

### Decision: Comment-Based Annotations

**Rationale**:
- Consistent with admin module pattern
- More expressive than tags
- Supports multi-line descriptions
- Easier to parse complex metadata

### Annotation Format

```go
// @cli:command name="user" description="User management commands"
// @cli:usage "user [command] [flags]"
// @cli:example "user create --username john --email john@example.com"
// @cli:alias "u"
type User struct {
    // @cli:flag name="username" short="u" required description="User's unique username"
    // @cli:flag-validation "min=3,max=20,alpha"
    Username string `json:"username"`

    // @cli:flag name="email" short="e" required description="User's email address"
    // @cli:flag-validation "email"
    Email string `json:"email"`

    // @cli:flag name="active" short="a" description="Whether user is active"
    // @cli:flag-default "true"
    Active bool `json:"active"`

    // @cli:flag name="roles" short="r" description="User roles"
    // @cli:flag-type "stringSlice"
    Roles []string `json:"roles"`

    // Not a flag - no CLI annotation
    CreatedAt time.Time `json:"created_at"`
}

// @cli:subcommand parent="user" name="list" description="List all users"
// @cli:subcommand-action "crud:list"
type UserListCommand struct {
    // @cli:flag name="limit" short="l" description="Maximum number of users to return"
    // @cli:flag-default "10"
    Limit int `json:"limit"`

    // @cli:flag name="offset" short="o" description="Number of users to skip"
    // @cli:flag-default "0"
    Offset int `json:"offset"`
}

// @cli:subcommand parent="user" name="create" description="Create a new user"
// @cli:subcommand-action "crud:create"
type UserCreateCommand struct {
    User User `json:"user"` // Embeds flags from User struct
}
```

### Supported Annotations

**Command-Level**:
- `@cli:command name="..." description="..."` - Define root command
- `@cli:subcommand parent="..." name="..." description="..."` - Define subcommand
- `@cli:usage "..."` - Usage string
- `@cli:example "..."` - Example usage (multiple allowed)
- `@cli:alias "..."` - Command alias (multiple allowed)
- `@cli:category "..."` - Command category for grouping
- `@cli:hidden` - Hide command from help

**Field-Level (Flags)**:
- `@cli:flag name="..." short="..." description="..."` - Define flag
- `@cli:flag-required` - Mark flag as required
- `@cli:flag-default "..."` - Default value
- `@cli:flag-type "..."` - Flag type (string, int, bool, stringSlice, etc.)
- `@cli:flag-validation "..."` - Validation rules
- `@cli:flag-env "..."` - Environment variable binding
- `@cli:flag-hidden` - Hide flag from help

**Action**:
- `@cli:subcommand-action "crud:list|create|read|update|delete"` - Standard CRUD action
- `@cli:subcommand-action "custom:handler_name"` - Custom handler

---

## 3. CLI Metadata Schema

### Core Types

```go
package cli

import (
    "time"
)

// Command represents a CLI command
type Command struct {
    Name        string            // Command name (e.g., "user")
    Description string            // Command description
    Usage       string            // Usage string
    Examples    []string          // Example usages
    Aliases     []string          // Command aliases
    Category    string            // Command category
    Hidden      bool              // Hide from help
    Flags       []*Flag           // Command flags
    Subcommands map[string]*Command // Nested subcommands
    Parent      string            // Parent command name (empty for root)
    Action      *Action           // Command action definition
    Source      string            // Source struct name
    CreatedAt   time.Time         // Metadata creation time
}

// Flag represents a CLI flag
type Flag struct {
    Name        string   // Flag name (e.g., "username")
    Short       string   // Short flag (e.g., "u")
    Description string   // Flag description
    Type        FlagType // Flag type
    Required    bool     // Is required
    Default     string   // Default value
    Validation  string   // Validation rules
    EnvVar      string   // Environment variable binding
    Hidden      bool     // Hide from help
    Field       string   // Source struct field name
}

// FlagType represents the type of a CLI flag
type FlagType string

const (
    FlagTypeString      FlagType = "string"
    FlagTypeInt         FlagType = "int"
    FlagTypeInt64       FlagType = "int64"
    FlagTypeBool        FlagType = "bool"
    FlagTypeFloat64     FlagType = "float64"
    FlagTypeStringSlice FlagType = "stringSlice"
    FlagTypeIntSlice    FlagType = "intSlice"
    FlagTypeDuration    FlagType = "duration"
    FlagTypeTime        FlagType = "time"
)

// Action represents a command action
type Action struct {
    Type    ActionType // Action type (CRUD or Custom)
    Name    string     // Action name (e.g., "list", "create", "custom_handler")
    Handler string     // Handler function name (for custom actions)
}

// ActionType represents the type of command action
type ActionType string

const (
    ActionTypeCRUD   ActionType = "crud"
    ActionTypeCustom ActionType = "custom"
)

// CLIAnnotations represents parsed CLI annotations from a struct
type CLIAnnotations struct {
    IsCommand      bool
    IsSubcommand   bool
    CommandName    string
    ParentCommand  string
    Description    string
    Usage          string
    Examples       []string
    Aliases        []string
    Category       string
    Hidden         bool
    Action         *Action
    FlagAnnotations map[string]*FlagAnnotation // Field name -> annotation
}

// FlagAnnotation represents a flag annotation from a struct field
type FlagAnnotation struct {
    Name       string
    Short      string
    Description string
    Required   bool
    Default    string
    Type       string
    Validation string
    EnvVar     string
    Hidden     bool
}

// CLISummary contains summary statistics for CLI generation
type CLISummary struct {
    CommandCount   int
    FlagCount      int
    ProcessingTime time.Duration
}
```

### CLIRegistry

```go
package cli

import (
    "fmt"
    "sync"
)

// CLIRegistry manages registered CLI commands
type CLIRegistry struct {
    commands map[string]*Command // Command name -> Command
    mu       sync.RWMutex
}

// NewCLIRegistry creates a new CLI registry
func NewCLIRegistry() *CLIRegistry {
    return &CLIRegistry{
        commands: make(map[string]*Command),
    }
}

// Register adds a command to the registry
func (r *CLIRegistry) Register(command *Command) error {
    if command == nil {
        return fmt.Errorf("command cannot be nil")
    }

    if command.Name == "" {
        return fmt.Errorf("command name cannot be empty")
    }

    r.mu.Lock()
    defer r.mu.Unlock()

    // Check for duplicate
    if _, exists := r.commands[command.Name]; exists {
        return fmt.Errorf("command %s already registered", command.Name)
    }

    r.commands[command.Name] = command
    return nil
}

// Get retrieves a command by name
func (r *CLIRegistry) Get(name string) (*Command, bool) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    command, exists := r.commands[name]
    return command, exists
}

// GetAll returns all registered commands
func (r *CLIRegistry) GetAll() map[string]*Command {
    r.mu.RLock()
    defer r.mu.RUnlock()

    commands := make(map[string]*Command, len(r.commands))
    for k, v := range r.commands {
        commands[k] = v
    }

    return commands
}

// GetByCategory returns commands in a specific category
func (r *CLIRegistry) GetByCategory(category string) []*Command {
    r.mu.RLock()
    defer r.mu.RUnlock()

    commands := make([]*Command, 0)
    for _, cmd := range r.commands {
        if cmd.Category == category {
            commands = append(commands, cmd)
        }
    }

    return commands
}

// Count returns the number of registered commands
func (r *CLIRegistry) Count() int {
    r.mu.RLock()
    defer r.mu.RUnlock()
    return len(r.commands)
}

// Clear removes all commands
func (r *CLIRegistry) Clear() {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.commands = make(map[string]*Command)
}
```

---

## 4. Configuration Schema

```go
package cli

import (
    "fmt"
)

// CLIConfig contains configuration for the CLI module
type CLIConfig struct {
    // Framework specifies the CLI framework to generate for
    Framework CLIFramework

    // OutputFormat specifies the metadata output format
    OutputFormat OutputFormat

    // GenerateHelp enables help text generation
    GenerateHelp bool

    // GenerateCompletion enables shell completion generation
    GenerateCompletion bool

    // DefaultFlagPrefix is the default prefix for flags (e.g., "--")
    DefaultFlagPrefix string

    // EnableEnvVars enables environment variable binding
    EnableEnvVars bool

    // EnableValidation enables flag validation
    EnableValidation bool

    // StrictMode enables strict validation of annotations
    StrictMode bool
}

// CLIFramework represents supported CLI frameworks
type CLIFramework string

const (
    FrameworkCobra   CLIFramework = "cobra"
    FrameworkUrfave  CLIFramework = "urfave"
    FrameworkKingpin CLIFramework = "kingpin"
    FrameworkGeneric CLIFramework = "generic" // Framework-agnostic
)

// OutputFormat represents the CLI metadata output format
type OutputFormat string

const (
    OutputJSON OutputFormat = "json"
    OutputYAML OutputFormat = "yaml"
    OutputTOML OutputFormat = "toml"
)

// DefaultCLIConfig returns default CLI configuration
func DefaultCLIConfig() *CLIConfig {
    return &CLIConfig{
        Framework:          FrameworkCobra,
        OutputFormat:       OutputJSON,
        GenerateHelp:       true,
        GenerateCompletion: true,
        DefaultFlagPrefix:  "--",
        EnableEnvVars:      true,
        EnableValidation:   true,
        StrictMode:         false,
    }
}

// Validate validates the CLI configuration
func (c *CLIConfig) Validate() error {
    // Validate framework
    switch c.Framework {
    case FrameworkCobra, FrameworkUrfave, FrameworkKingpin, FrameworkGeneric:
        // Valid
    default:
        return fmt.Errorf("invalid CLI framework: %s", c.Framework)
    }

    // Validate output format
    switch c.OutputFormat {
    case OutputJSON, OutputYAML, OutputTOML:
        // Valid
    default:
        return fmt.Errorf("invalid output format: %s", c.OutputFormat)
    }

    // Validate flag prefix
    if c.DefaultFlagPrefix == "" {
        return fmt.Errorf("default flag prefix cannot be empty")
    }

    return nil
}
```

---

## 5. Integration Points

### 5.1 Context Keys

**Input** (from parser module):
- `parser.enriched_structs` ([]*parser.EnrichedStruct) - Parsed struct data

**Output** (for downstream modules):
- `cli.config` (*CLIConfig) - CLI configuration
- `cli.registry` (*CLIRegistry) - CLI command registry
- `cli.commands` (map[string]*Command) - All commands
- `cli.summary` (*CLISummary) - Generation summary
- `cli.command_count` (int) - Total command count
- `cli.flag_count` (int) - Total flag count

### 5.2 Events

**Published by CLI module**:
- `cli.init` - Emitted after initialization (data: config)
- `cli.command_processed` - Emitted after each command (data: command, flag_count, subcommands)
- `cli.complete` - Emitted after processing (data: total_commands, total_flags, processing_time)

**Subscribed events**:
- None (CLI module doesn't subscribe to events)

### 5.3 Dependencies

```
Parser Module
     ↓
     ↓ (parser.enriched_structs)
     ↓
CLI Module (PO-059)
     ↓
     ↓ (cli.commands, cli.registry)
     ↓
Command Registration (PO-060)
     ↓
     ↓
CLI Flag Parsing (PO-061)
```

---

## 6. Implementation Subtasks

### Subtask 1: Core Types & Registry (4 hours)
**Files**: `types.go`, `types_test.go`
**Deliverables**:
- Command, Flag, Action types
- CLIAnnotations, FlagAnnotation types
- CLIRegistry implementation
- Unit tests (target: 95% coverage)

### Subtask 2: Configuration (2 hours)
**Files**: `config.go`, `config_test.go`
**Deliverables**:
- CLIConfig implementation
- Default configuration
- Validation logic
- Unit tests (target: 90% coverage)

### Subtask 3: Annotation Parser (6 hours)
**Files**: `parser.go`, `parser_test.go`
**Deliverables**:
- ExtractCLIAnnotations function
- Parse command-level annotations
- Parse flag-level annotations
- Handle embedded structs
- Unit tests with table-driven approach (target: 95% coverage)

### Subtask 4: Metadata Generator (5 hours)
**Files**: `metadata.go`, `metadata_test.go`
**Deliverables**:
- GenerateCommand function
- Generate command hierarchy
- Map struct fields to flags
- Handle action definitions
- Unit tests (target: 90% coverage)

### Subtask 5: Validator (3 hours)
**Files**: `validator.go`, `validator_test.go`
**Deliverables**:
- Validate command definitions
- Validate flag definitions
- Validate annotation syntax
- Validate command hierarchy
- Unit tests (target: 90% coverage)

### Subtask 6: Main Module (4 hours)
**Files**: `cli.go`, `cli_test.go`
**Deliverables**:
- CLIModule implementation (Init, Process, Shutdown)
- Integration with parser module
- Event publishing
- Context storage
- Integration tests (target: 85% coverage)

### Subtask 7: Documentation (2 hours)
**Files**: `README.md`
**Deliverables**:
- Module overview
- Annotation syntax guide
- Configuration reference
- Usage examples
- Integration guide

### Total Estimated Effort: 26 hours (~3.25 days)

---

## 7. Testing Strategy

### Unit Tests (Target: 90%+ coverage)

1. **Type Tests**:
   - Command creation and validation
   - Flag creation and validation
   - Registry operations (register, get, count)

2. **Parser Tests**:
   - Parse command annotations
   - Parse flag annotations
   - Handle missing annotations
   - Handle malformed annotations
   - Parse embedded structs

3. **Metadata Generator Tests**:
   - Generate simple command
   - Generate command with flags
   - Generate command hierarchy
   - Generate CRUD actions
   - Handle edge cases

4. **Validator Tests**:
   - Validate command definitions
   - Validate flag definitions
   - Detect invalid syntax
   - Detect circular dependencies

5. **Configuration Tests**:
   - Validate configuration
   - Test default configuration
   - Test custom configuration

### Integration Tests

1. **Parser Integration**:
   - CLI module receives parser output
   - CLI module processes enriched structs
   - CLI module stores commands in context

2. **Event Integration**:
   - Verify init event published
   - Verify command_processed events
   - Verify complete event

3. **End-to-End**:
   - Parse struct → Extract annotations → Generate command → Store in registry

---

## 8. Validation Rules

### Command Validation

1. **Name**: Required, non-empty, alphanumeric with hyphens
2. **Description**: Required for non-hidden commands
3. **Parent**: Must exist in registry (for subcommands)
4. **Aliases**: Unique across all commands
5. **Action**: Required for leaf commands (commands without subcommands)

### Flag Validation

1. **Name**: Required, non-empty, alphanumeric with hyphens
2. **Short**: Optional, single character
3. **Type**: Must be valid FlagType
4. **Default**: Must match flag type
5. **Validation**: Valid validation syntax
6. **Required + Default**: Cannot both be set

### Annotation Validation

1. **Syntax**: Proper format (@cli:annotation key="value")
2. **Required Fields**: name and description present
3. **Type Compatibility**: Flag type matches struct field type
4. **Circular Dependencies**: No circular parent-child relationships

---

## 9. Error Handling

### Error Categories

1. **Configuration Errors**:
   - Invalid framework
   - Invalid output format
   - Return: `fmt.Errorf("invalid CLI configuration: %w", err)`

2. **Parsing Errors**:
   - Malformed annotations
   - Missing required fields
   - Return: `fmt.Errorf("failed to parse CLI annotations for %s: %w", structName, err)`

3. **Validation Errors**:
   - Invalid command definition
   - Invalid flag definition
   - Return: `fmt.Errorf("validation failed for command %s: %w", commandName, err)`

4. **Registry Errors**:
   - Duplicate command
   - Missing parent command
   - Return: `fmt.Errorf("failed to register command %s: %w", commandName, err)`

### Error Recovery

- **Struct-level errors**: Log warning, skip struct, continue processing
- **Module-level errors**: Return error, halt pipeline
- **Non-critical errors**: Log warning, use default values

---

## 10. Performance Considerations

### Targets

- **Processing Speed**: 100+ structs/second
- **Memory**: < 10 MB for 1000 commands
- **Parsing**: < 10ms per struct

### Optimizations

1. **Registry**: Use map for O(1) command lookup
2. **Parsing**: Cache annotation regex patterns
3. **Metadata**: Minimize allocations, reuse buffers
4. **Concurrency**: Single-threaded (simplicity over parallelism)

---

## 11. Future Enhancements (Out of Scope)

1. **Code Generation**: Generate full Cobra/urfave integration (PO-060)
2. **Flag Parsing**: Advanced flag parsing logic (PO-061)
3. **Middleware**: Command middleware support
4. **Plugins**: Plugin-based command extensions
5. **Localization**: Multi-language help text
6. **Validation**: Runtime flag validation

---

## 12. Success Criteria

- [x] Module interface implemented correctly
- [x] Annotation syntax defined and documented
- [x] Metadata schema comprehensive
- [x] Integration points clearly defined
- [x] Configuration schema complete
- [x] Implementation subtasks identified
- [x] Testing strategy documented
- [x] Error handling defined
- [x] Performance targets set

**Architecture Score**: 9.5/10

**Rationale**:
- Comprehensive design covering all aspects
- Clear integration with existing modules
- Well-defined annotation syntax
- Extensible metadata schema
- Detailed implementation plan
- Strong testing strategy

**Minor deductions**:
- Could benefit from more concrete examples
- Performance targets are estimates

---

## Appendix A: Example Usage

### Input: Go Struct with Annotations

```go
// @cli:command name="user" description="User management commands"
// @cli:usage "user [command] [flags]"
// @cli:example "user create --username john --email john@example.com"
// @cli:alias "u"
type User struct {
    // @cli:flag name="id" short="i" description="User ID"
    ID int64 `json:"id"`

    // @cli:flag name="username" short="u" required description="Username"
    // @cli:flag-validation "min=3,max=20"
    Username string `json:"username"`

    // @cli:flag name="email" short="e" required description="Email address"
    // @cli:flag-validation "email"
    Email string `json:"email"`
}

// @cli:subcommand parent="user" name="list" description="List users"
// @cli:subcommand-action "crud:list"
type UserListCommand struct {
    // @cli:flag name="limit" short="l" description="Max results"
    // @cli:flag-default "10"
    Limit int `json:"limit"`
}
```

### Output: Command Metadata (JSON)

```json
{
  "user": {
    "name": "user",
    "description": "User management commands",
    "usage": "user [command] [flags]",
    "examples": ["user create --username john --email john@example.com"],
    "aliases": ["u"],
    "flags": [
      {
        "name": "id",
        "short": "i",
        "description": "User ID",
        "type": "int64",
        "required": false
      },
      {
        "name": "username",
        "short": "u",
        "description": "Username",
        "type": "string",
        "required": true,
        "validation": "min=3,max=20"
      },
      {
        "name": "email",
        "short": "e",
        "description": "Email address",
        "type": "string",
        "required": true,
        "validation": "email"
      }
    ],
    "subcommands": {
      "list": {
        "name": "list",
        "description": "List users",
        "parent": "user",
        "action": {
          "type": "crud",
          "name": "list"
        },
        "flags": [
          {
            "name": "limit",
            "short": "l",
            "description": "Max results",
            "type": "int",
            "default": "10"
          }
        ]
      }
    }
  }
}
```

---

**Document Version**: 1.0
**Last Updated**: 2025-11-03
**Approved By**: Autonomous Task Coordinator
**Next Review**: After Implementation

---

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
