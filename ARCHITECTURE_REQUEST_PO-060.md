---
title: "Architecture Request: PO-060 Command Registration System"
type: "architecture-request"
description: "Architecture design request for Command Registration System to generate command registration code from CLI metadata with framework support for Cobra, urfave/cli, and Kingpin"
status: "completed"
created: "2025-11-03"
updated: "2025-11-04"
tags:
  - "architecture-request"
  - "cli"
  - "code-generation"
  - "PO-060"
audience:
  - "architects"
  - "developers"
structure:
  has_toc: true
  has_code_examples: true
coverage: "Requirements and context for CLI command registration design"
language: "go"
complexity: "intermediate"
phase: "4"
priority: "P1"
related_documents:
  - "ARCHITECTURE_DESIGN_PO-060.md"
  - "PO-059"
version: "1.0"
last_updated: "2025-11-04"
---

# Architecture Request: PO-060 - Command Registration System

**Task ID**: PO-060
**Task Title**: Command Registration System
**Requesting Agent**: Autonomous Task Coordinator
**Request Date**: 2025-11-03
**Target Architect**: @agent-software-architect

---

## Request Summary

Design the architecture for a Command Registration System module that generates CLI command registration code from the metadata produced by the CLI Module Core (PO-059).

---

## Context

### Completed Work (PO-059)

The CLI Module Core has been successfully implemented with:
- **Annotation Parser**: Extracts `@cli:command`, `@cli:flag` annotations from Go structs
- **Metadata Generator**: Creates Command and Flag metadata structures
- **CLIRegistry**: Thread-safe storage for command metadata
- **Test Coverage**: 90.5% with zero race conditions

**What PO-059 Produces**:
```go
// Context keys available:
- "cli.commands" (map[string]*Command) - All CLI commands with metadata
- "cli.registry" (*CLIRegistry) - Command registry
- "cli.config" (*CLIConfig) - CLI configuration
- "cli.summary" (*CLISummary) - Generation summary

// Command struct:
type Command struct {
    Name        string              // e.g., "user"
    Description string
    Usage       string
    Examples    []string
    Aliases     []string
    Category    string
    Hidden      bool
    Flags       []*Flag             // Command flags
    Subcommands map[string]*Command // Nested subcommands
    Parent      string              // Parent command name
    Action      *Action             // Command action (CRUD/Custom)
    Source      string              // Source struct name
    CreatedAt   time.Time
}
```

### What PO-060 Must Build

A module that **consumes** the CLI metadata and **generates** CLI command registration code for various frameworks (Cobra, urfave/cli, Kingpin, or generic).

**Example Transformation**:

Input (from PO-059):
```go
// @cli:command name="user" description="User management"
// @cli:alias "u"
type User struct {
    // @cli:flag name="id" short="i" description="User ID"
    ID int64 `json:"id"`
}
```

Output (from PO-060):
```go
// Generated Cobra command registration
var userCmd = &cobra.Command{
    Use:     "user",
    Aliases: []string{"u"},
    Short:   "User management",
    Long:    "User management",
    Run: func(cmd *cobra.Command, args []string) {
        // Command handler
    },
}

func init() {
    rootCmd.AddCommand(userCmd)
    userCmd.Flags().Int64P("id", "i", 0, "User ID")
}
```

---

## Requirements

### Functional Requirements

1. **Framework Support**
   - Support Cobra (spf13/cobra) - primary
   - Support urfave/cli - secondary
   - Support Kingpin - secondary
   - Support generic/custom frameworks

2. **Code Generation**
   - Generate command registration code
   - Generate command hierarchy (parent/child relationships)
   - Generate flag definitions
   - Generate help text and usage strings
   - Generate shell completion scripts (optional)

3. **Action Mapping**
   - Map CRUD actions to handler functions (list, create, read, update, delete)
   - Support custom action handlers
   - Generate action dispatcher code

4. **Output Formats**
   - Generate standalone Go files
   - Generate embedded code snippets
   - Support custom templates (optional)

5. **Integration**
   - Read metadata from `cli.commands` context key
   - Use `cli.config` for framework selection
   - Store generated code in context for file writer
   - Publish events for progress tracking

### Non-Functional Requirements

1. **Test Coverage**: ≥ 90% line coverage
2. **Performance**: Generate code for 100+ commands in < 1 second
3. **Thread Safety**: All operations must be concurrent-safe
4. **Module Pattern**: Follow GoMeta module interface exactly
5. **Code Quality**: Pass linting, formatting, race detection

---

## Architecture Constraints

### Must Follow GoMeta Patterns

1. **Module Interface**:
   ```go
   type Module interface {
       Name() string
       DependsOn() []string
       Priority() int
       Init(ctx *Context) error
       Process(ctx *Context) error
       Shutdown(ctx *Context) error
   }
   ```

2. **Dependencies**:
   - Must depend on `cli` module (PO-059)
   - May depend on `template` module if using templates
   - Must run after `cli` module completes

3. **Priority**: Recommend PriorityNormal (P2)

4. **Context Usage**:
   - Input: `cli.commands`, `cli.config`, `cli.registry`
   - Output: `commandreg.code`, `commandreg.files`, `commandreg.summary`

5. **Event Bus**:
   - Publish `commandreg.init` after initialization
   - Publish `commandreg.command_generated` after each command
   - Publish `commandreg.complete` after processing

### Code Generation Pattern

Reference the existing `generator` module pattern:
- Location: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/generator/generator.go`
- Uses template engine for code generation
- Supports multiple targets
- Formats generated code with goimports
- Stores results in context

### Existing Code Generation Components

Available for use:
- **Template Engine**: `template.engine` from context (PO-059 uses this)
- **File Writer**: From generator module (handles atomic writes, backups)
- **Code Formatter**: From generator module (gofmt, goimports)

---

## Design Questions

Please address these in your architecture design:

1. **Code Generation Strategy**:
   - Should we use Go templates (text/template) or string builders?
   - Should we create reusable templates for each framework?
   - How do we handle complex command hierarchies (3+ levels deep)?

2. **Framework Abstraction**:
   - Should we create a framework interface with implementations?
   - Or generate framework-specific code directly?
   - How do we make it easy to add new frameworks?

3. **Action Handlers**:
   - How do we generate action dispatcher code?
   - Should handlers be generated inline or in separate files?
   - How do we support custom action handlers?

4. **File Organization**:
   - Generate single file or multiple files per command?
   - Where do we output generated files (default path)?
   - How do we handle name conflicts?

5. **Testing Strategy**:
   - How do we test generated code (syntax? compilation?)?
   - Should we validate generated code before writing?
   - How do we test all framework variants?

---

## Success Criteria

Your architecture design must:

1. **Completeness**:
   - Define all module components (structs, interfaces, functions)
   - Specify all context keys (input/output)
   - Define all events published
   - List all configuration options

2. **Clarity**:
   - Clear component diagram
   - Detailed data flow
   - Example code snippets
   - Integration points with PO-059

3. **Extensibility**:
   - Easy to add new frameworks
   - Support for custom templates
   - Pluggable action handlers

4. **Quality** (Target: ≥ 9/10):
   - Follows GoMeta patterns
   - Addresses all design questions
   - Includes error handling strategy
   - Performance considerations

---

## Deliverables

Please provide:

1. **Architecture Design Document** (`ARCHITECTURE_DESIGN_PO-060.md`):
   - High-level architecture
   - Component diagram
   - Data flow diagram
   - Code structure
   - File organization

2. **Design Decisions**:
   - Framework abstraction approach
   - Code generation strategy
   - Action handler design
   - Template vs string builder rationale

3. **API Specification**:
   - Module configuration struct
   - Generator interface (if applicable)
   - Output format specification

4. **Implementation Guidance**:
   - Step-by-step implementation plan
   - File creation order
   - Testing strategy
   - Integration points

5. **Examples**:
   - Example command metadata (input)
   - Example generated Cobra code (output)
   - Example generated urfave/cli code (output)

---

## Reference Materials

**Related Files**:
- PO-059 CLI Module: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/cli/`
- Generator Module: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/generator/`
- Template Module: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/template/`
- Module Pattern: `/Users/kousha/Sites/Local/GoMeta/CLAUDE.md` (Part 2)

**Documentation**:
- PO-059 README: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/cli/README.md`
- PO-059 Implementation: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/PO-059-IMPLEMENTATION-SUMMARY.md`
- Generator Pattern: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/generator/generator.go`

---

## Timeline

- **Architecture Design**: 2 hours
- **Implementation**: 6 hours
- **Testing**: 2 hours
- **Total**: 10 hours (1.25 days)

---

## Questions?

If you need clarification on any aspect of this request, please ask before beginning the architecture design.

---

**Request Status**: PENDING ARCHITECT RESPONSE
**Priority**: P1 (High)
**Blocking**: PO-061 (CLI Flag Parsing)

---

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
