---
title: "Architecture Request: PO-059 CLI Module Core"
type: "architecture-request"
description: "Architecture design request for CLI Module Core to enable automatic generation of CLI commands from parsed struct metadata with annotation support"
status: "completed"
created: "2025-11-03"
updated: "2025-11-04"
tags:
  - "architecture-request"
  - "cli"
  - "module"
  - "PO-059"
audience:
  - "architects"
  - "developers"
structure:
  has_toc: true
  has_code_examples: true
coverage: "Requirements and context for CLI module architecture design"
language: "go"
complexity: "intermediate"
phase: "4"
priority: "P1"
related_documents:
  - "ARCHITECTURE_DESIGN_PO-059.md"
  - "modules/cli/README.md"
version: "1.0"
last_updated: "2025-11-04"
---

# Architecture Design Request: PO-059 CLI Module Core

## Task Overview

**Task ID**: PO-059
**Title**: CLI Module Core
**Phase**: 4 - Extension Modules
**Priority**: P1 (High)
**Estimated Effort**: 3 days
**Dependencies**: PO-048 (Plugin Registry Service) - COMPLETED

## Context

### Project Background
GoMeta is a modular code generation framework that parses Go structs with annotations and generates complete applications. The CLI Module Core will enable automatic generation of CLI commands from parsed struct metadata.

### Existing Architecture
- **Core System**: Module-based pipeline with DAG dependency resolution
- **Parser Module**: Extracts struct metadata, annotations, and tags
- **Template Module**: Renders code templates
- **Generator Module**: Produces formatted Go code
- **Existing Extension Modules**:
  - Migration Module: Database migration generation
  - Policy Module: Authorization code generation
  - Admin Module: Admin panel metadata generation

### Module Pattern (from CLAUDE.md)
All modules follow this interface:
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

## Requirements

### Functional Requirements

1. **CLI Metadata Extraction**
   - Parse struct annotations for CLI commands
   - Extract command descriptions, usage, examples
   - Identify command hierarchy (root, subcommands)
   - Extract flag definitions from struct fields

2. **Command Definition**
   - Define command structure (name, description, aliases)
   - Support command hierarchy (parent/child relationships)
   - Support multiple command types (CRUD, custom actions)
   - Enable command categorization

3. **Flag Mapping**
   - Map struct fields to CLI flags
   - Support flag types (string, int, bool, slice, etc.)
   - Handle flag metadata (short/long names, defaults, required)
   - Support flag validation rules

4. **Handler Registration**
   - Register command handlers
   - Link commands to Go functions
   - Support middleware for commands
   - Enable command execution logic

5. **Output Format Support**
   - Support JSON, YAML, table formats
   - Enable custom output formatters
   - Handle streaming vs batch output

### Non-Functional Requirements

1. **Module Integration**
   - Follow GoMeta module pattern exactly
   - Depend on parser module for struct data
   - Store CLI metadata in context for downstream modules
   - Emit events for command registration
   - Priority: PriorityNormal (P2)

2. **Test Coverage**
   - Target: 90%+ test coverage
   - Unit tests for all components
   - Integration tests with parser module
   - Table-driven tests for variants

3. **Performance**
   - Process 100+ structs/second
   - Minimal memory footprint
   - Efficient command lookup

4. **Error Handling**
   - Validate CLI annotations
   - Clear error messages for invalid configs
   - Handle missing dependencies gracefully

## Downstream Dependencies

This module will be consumed by:
- **PO-060**: Command Registration System (depends on CLI Module Core)
- **PO-061**: CLI Flag Parsing (depends on PO-060)

## Design Questions

1. **Annotation Format**: What annotation syntax should we use for CLI commands?
   ```go
   // Option A: Struct-level annotations
   // @cli:command name="user" description="User management"
   // @cli:subcommand create description="Create a new user"
   type User struct {
       // @cli:flag name="username" short="u" required
       Username string
   }

   // Option B: Tag-based
   type User struct {
       Username string `cli:"username,u,required" desc:"User's username"`
   }
   ```

2. **Command Hierarchy**: How should we represent command hierarchies?
   - Parent/child relationships
   - Nested structs
   - Explicit parent annotation

3. **Code Generation Scope**: What should the CLI module generate?
   - Just metadata (JSON/YAML)?
   - Full Cobra/urfave/cli integration code?
   - Interface definitions for handlers?

4. **Configuration**: What CLI-specific configuration is needed?
   - Default output format
   - Global flags
   - Command execution mode

## Architecture Deliverables Needed

1. **Module Structure Design**
   - Package layout
   - Core types and interfaces
   - Module implementation

2. **CLI Metadata Schema**
   - Command definition structure
   - Flag definition structure
   - Metadata format (storage in context)

3. **Annotation Parser Design**
   - Annotation syntax
   - Parser implementation approach
   - Validation rules

4. **Integration Points**
   - Parser module integration
   - Template module integration (if applicable)
   - Event definitions

5. **Configuration Schema**
   - CLI module configuration
   - Validation rules

6. **Implementation Subtasks**
   - Breakdown of implementation work
   - Estimated effort per subtask
   - Dependency order

## Success Criteria

- Architecture score: ≥ 9/10
- Clear module interface definition
- Well-defined annotation syntax
- Comprehensive metadata schema
- Integration points documented
- Subtasks identified with estimates

## References

- `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/CLAUDE.md` - Module patterns
- `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/admin/` - Reference implementation
- `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/policy/` - Reference implementation
- `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP/modules/migration/` - Reference implementation
