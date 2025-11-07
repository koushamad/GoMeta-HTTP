# Data Flow Architecture

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Overview

This document describes how data flows through GoMeta-HTTP from YAML configuration to generated code.

## High-Level Flow

```
┌─────────────┐
│ gometa.yaml │
└──────┬──────┘
       │
       ▼
┌─────────────┐     AST      ┌─────────────┐
│   Parser    │ ──────────► │   Builder   │
└─────────────┘              └──────┬──────┘
                                    │
                                    ▼
                             ┌─────────────┐
                             │  Generator  │
                             └──────┬──────┘
                                    │
                   ┌────────────────┼────────────────┐
                   ▼                ▼                ▼
            ┌───────────┐    ┌───────────┐   ┌───────────┐
            │ Template  │    │  Policy   │   │ Migration │
            └─────┬─────┘    └─────┬─────┘   └─────┬─────┘
                  │                │               │
                  └────────────────┼───────────────┘
                                   ▼
                            ┌─────────────┐
                            │  Compiler   │
                            └──────┬──────┘
                                   ▼
                          Generated Code Files
```

## Detailed Flow

### Phase 1: Parsing (Parser Module)

**Input**: `gometa.yaml`

**Output**: AST (Abstract Syntax Tree)

**Process**:
1. Read YAML file
2. Parse into intermediate structure
3. Validate schema
4. Build typed AST
5. Store in context: `ctx.Set("parser.ast", ast)`

**Key Files**:
- `modules/parser/parser.go`
- `modules/parser/yaml.go`
- `modules/parser/ast.go`

### Phase 2: Building (Builder Module)

**Input**: AST from context

**Output**: Enhanced AST

**Process**:
1. Retrieve AST: `ctx.Get("parser.ast")`
2. Apply transformations
3. Resolve references
4. Validate relationships
5. Store enhanced AST

**Key Files**:
- `modules/builder/builder.go`
- `modules/builder/transformer.go`

### Phase 3: Generation (Generator Module)

**Input**: Enhanced AST

**Output**: Generation plan

**Process**:
1. Analyze AST structure
2. Determine files to generate
3. Select appropriate templates
4. Create generation tasks
5. Publish `generator.plan_created` event

**Key Files**:
- `modules/generator/generator.go`
- `modules/generator/planner.go`

### Phase 4: Template Rendering (Template Module)

**Input**: Generation plan + AST

**Output**: Rendered code

**Process**:
1. Load templates (builtin + custom)
2. Execute templates with AST data
3. Apply formatting (gofmt)
4. Store rendered code
5. Publish `template.rendered` event

**Key Files**:
- `modules/template/engine.go`
- `modules/template/builtin.go`

### Phase 5: Specialized Generation

#### Policy Generation (Policy Module)
- Generate auth/authz middleware
- Create policy enforcement code
- Generate JWT handlers

#### Migration Generation (Migration Module)
- Generate SQL migration files
- Create up/down migrations
- Generate migration runner

#### CLI Generation (CLI Module)
- Generate cobra commands
- Create CLI scaffolding

### Phase 6: Compilation (Compiler Module)

**Input**: Generated code files

**Output**: Compiled binary (optional)

**Process**:
1. Write files to disk
2. Run `go build` (if enabled)
3. Run tests (if enabled)
4. Publish `compiler.complete` event

## Context Contracts

Modules communicate via standardized context keys:

| Key | Type | Producer | Consumer |
|-----|------|----------|----------|
| `parser.ast` | `*types.AST` | Parser | All |
| `parser.config` | `*Config` | Parser | All |
| `generator.plan` | `*GenerationPlan` | Generator | Template |
| `template.output` | `map[string]string` | Template | Compiler |
| `policy.middleware` | `[]string` | Policy | Generator |
| `migration.files` | `[]MigrationFile` | Migration | Compiler |

## Event Flow

Events published during pipeline execution:

```
pipeline.started
  ↓
module.init (×12)
  ↓
parser.complete
  ↓
builder.complete
  ↓
generator.plan_created
  ↓
template.rendered (×N files)
  ↓
policy.generated
migration.generated
cli.generated
  ↓
compiler.complete
  ↓
pipeline.complete
```

## Error Handling

Errors propagate up the pipeline:

1. Module returns error from Process()
2. Runtime catches error
3. EventBus publishes `module.error` event
4. Pipeline halts
5. Shutdown sequence initiated

## Data Persistence

**Transient Data** (in-memory only):
- AST
- Generation plan
- Rendered templates (before write)

**Persistent Data** (written to disk):
- Generated code files
- Migration files
- Config files

## Related Documents

- [Architecture Overview](./00-overview.md)
- [Core System](./01-core-system.md)
- [Module System](./02-module-system.md)

---

*See [Section 7: Data Flow Analysis](../refactoring/REDESIGN_AUDIT.md#7-data-flow-analysis) for detailed analysis.*
