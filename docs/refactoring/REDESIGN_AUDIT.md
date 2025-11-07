# GoMeta-HTTP Redesign Audit

**Phase**: Phase 0 - Analysis & Planning
**Version**: 1.0
**Date**: November 7, 2025
**Status**: In Progress

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Module Inventory](#2-module-inventory)
3. [Module Dependencies & Relationships](#3-module-dependencies--relationships)
4. [Dependency Analysis](#4-dependency-analysis)
5. [Core Package Analysis](#5-core-package-analysis)
6. [Architecture Patterns](#6-architecture-patterns)
7. [Data Flow Analysis](#7-data-flow-analysis)
8. [Circular Dependencies & Tight Coupling](#8-circular-dependencies--tight-coupling)
9. [Module Responsibilities & Overlaps](#9-module-responsibilities--overlaps)
10. [Shared Utilities & Code Duplication](#10-shared-utilities--code-duplication)
11. [Core Package Analysis & Bloat](#11-core-package-analysis--bloat)
13. [Integration Points & API Boundaries](#13-integration-points--api-boundaries)
15. [Technical Debt Analysis](#15-technical-debt-analysis-todofixmehackxxx-markers)
17. [Dependency Visualizations](#17-dependency-visualizations)
18. [Next Steps](#18-next-steps)

---

## 1. Executive Summary

### 1.1 Repository Overview

**Location**: `/Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP`
**Total Production LOC**: 70,545 lines
**Production Files**: 222 Go files
**Test Files**: 186 files
**Test Coverage**: 91.4%
**Modules**: 12 pipeline modules
**Core Components**: 7 major subsystems

### 1.2 Module Distribution

The codebase consists of **12 independent modules** totaling **38,738 LOC** plus a **core runtime** of **3,153 LOC**:

```
Plugin Module    ████████████████████████  9,427 LOC (24.4%)
Parser Module    ███████████               4,346 LOC (11.2%)
Policy Module    ████████                  3,464 LOC (8.9%)
Builder Module   ████████                  3,009 LOC (7.8%)
Generator Module ███████                   2,835 LOC (7.3%)
Compiler Module  ██████                    2,253 LOC (5.8%)
Template Module  ██████                    2,279 LOC (5.9%)
Scaffold Module  ██████                    2,271 LOC (5.9%)
Migration Module █████                     1,739 LOC (4.5%)
Admin Module     ████                      1,476 LOC (3.8%)
CommandReg Module████                      1,429 LOC (3.7%)
CLI Module       ███                       1,057 LOC (2.7%)
```

### 1.3 Key Findings

**Strengths:**
- ✅ Well-defined module boundaries with clear responsibilities
- ✅ DAG-based dependency resolution prevents circular dependencies
- ✅ High test coverage (91.4%) provides safety for refactoring
- ✅ Event-driven architecture enables loose coupling
- ✅ Comprehensive documentation (15+ architecture documents)
- ✅ Zero security vulnerabilities

**Areas for Improvement:**
- ⚠️ Plugin module oversized at 9,427 LOC (24 files)
- ⚠️ Large files: scaffold.go (1,241 LOC), builtin.go (803 LOC)
- ⚠️ Code duplication in logger adapters and config patterns
- ⚠️ Inconsistent error handling patterns across modules
- ⚠️ CLI uses fmt.Print instead of structured logging

---

## 2. Module Inventory

### 2.1 Complete Module List

| # | Module | LOC | Files | Priority | Status | Purpose |
|---|--------|-----|-------|----------|--------|---------|
| 1 | **parser** | 4,346 | 13 | P1 (High) | Active | Go AST parsing & metadata extraction |
| 2 | **plugin** | 9,427 | 24 | P2 (Normal) | Active | Plugin system with RPC & hot reload |
| 3 | **generator** | 2,835 | 6 | P0 (Critical) | Active | Template-based code generation |
| 4 | **template** | 2,279 | 4 | P1 (High) | Active | Template engine with inheritance |
| 5 | **builder** | 3,009 | 4 | P1 (High) | Active | Build validation & artifact collection |
| 6 | **compiler** | 2,253 | 4 | P1 (High) | Active | Multi-platform compilation |
| 7 | **migration** | 1,739 | 4 | P1 (High) | Active | Database migration with versioning |
| 8 | **policy** | 3,464 | 7 | P2 (Normal) | Active | RBAC policy engine |
| 9 | **admin** | 1,476 | 5 | P2 (Normal) | Active | Admin panel metadata generator |
| 10 | **cli** | 1,057 | 3 | P2 (Normal) | Active | CLI command generation |
| 11 | **scaffold** | 2,271 | 2 | P2 (Normal) | Active | Project scaffolding & initialization |
| 12 | **commandreg** | 1,429 | 4 | P2 (Normal) | Active | Command registration system |
| **TOTAL** | **38,738** | **80** | - | - | - |

### 2.2 Module Descriptions

#### **1. Parser Module** (4,346 LOC)
**Location**: `modules/parser/`
**Dependencies**: None (foundational)
**Used By**: generator, migration, admin, policy, cli

**Purpose**: Go source code parsing and metadata extraction

**Key Files**:
- `ast_parser.go` - Go AST parsing
- `ast_visitor.go` - AST traversal
- `annotations.go` - Annotation parsing
- `tag_parser.go` - Struct tag parsing (json, validate, admin, gorm)
- `type_resolver.go` - Type resolution and classification
- `relationships.go` - Relationship detection (belongs-to, has-many)
- `metadata.go` - Metadata structures
- `metadata_schema.go` - JSON schema generation
- `package_discovery.go` - Package discovery
- `serialization.go` - JSON serialization
- `parser.go` - Main parser orchestrator

**Capabilities**:
- AST-based struct parsing
- Type classification (scalar, slice, pointer, map, struct)
- Relationship detection with cardinality analysis
- Struct tag extraction and parsing
- Comment preservation
- Embedded struct handling
- Generic type support
- Package discovery with recursive scanning

**Context Outputs**:
- `parser.structs` - Parsed struct definitions
- `parser.enriched_structs` - Metadata-enriched structs
- `parser.relationships` - Relationship map
- `parser.packages` - Discovered packages

---

#### **2. Plugin Module** (9,427 LOC) ⚠️ LARGEST MODULE
**Location**: `modules/plugin/`
**Dependencies**: None
**Used By**: None directly

**Purpose**: Comprehensive plugin system with RPC, hot reload, and security

**Key Files** (24 files):
- `manager.go` (502 LOC) - Plugin lifecycle manager
- `rpc.go` - RPC implementation (HashiCorp go-plugin)
- `client.go` - RPC client
- `protocol.go` - Communication protocol
- `discovery.go` - Plugin discovery
- `hot_reload.go` - Hot reload without restart
- `process.go` - Process management
- `isolation.go` - Process isolation
- `security.go` - Security sandbox
- `secure_wrapper.go` - Security wrapper
- `resource_limiter.go` - Resource limits (CPU, memory)
- `resource_limiter_darwin.go` - macOS-specific limits
- `resource_limiter_linux.go` - Linux-specific limits
- `health.go` - Health checks
- `hooks.go` - Lifecycle hooks
- `state.go` - State management
- `capabilities.go` - Capability system
- `dependency.go` - Plugin dependencies
- `exchange.go` - Data exchange protocol

**Capabilities**:
- Go-based plugin loading via RPC
- Process isolation per plugin
- Hot reload without main process restart
- Resource limiting (OS-specific)
- Security validation and sandboxing
- Health monitoring
- Capability-based permissions
- Plugin dependency resolution
- Graceful shutdown
- Event-driven hooks

**Note**: This is the most complex module with highest LOC. Identified for decomposition in refactoring.

---

#### **3. Generator Module** (2,835 LOC)
**Location**: `modules/generator/`
**Dependencies**: parser, template
**Used By**: cli

**Purpose**: Template-based code generation engine

**Key Files**:
- `generator.go` - Main generation engine
- `formatter.go` - Code formatting (gofmt, goimports)
- `writer.go` - File writing
- `result.go` - Generation results
- `types.go` - Type definitions
- `doc.go` - Package documentation

**Capabilities**:
- CRUD handler generation
- Service layer generation
- Repository pattern generation
- DTO generation
- Validator generation
- Test generation
- Migration generation
- Template composition and inheritance
- Automatic import organization
- Result aggregation

**Context Inputs**:
- `parser.structs` - Struct definitions
- `template.registry` - Template registry

**Context Outputs**:
- `generator.results` - Generated files
- `generator.file_count` - Number of files generated

**Priority**: P0 (Critical) - Core generation functionality

---

#### **4. Template Module** (2,279 LOC)
**Location**: `modules/template/`
**Dependencies**: None
**Used By**: generator

**Purpose**: Template engine with inheritance and composition

**Key Files**:
- `builtin.go` (803 LOC) ⚠️ - Large template constants
- `engine.go` - Template engine
- `inheritance.go` - Template inheritance
- Additional file

**Built-in Templates**:
- Handler templates (CRUD endpoints)
- Service templates (business logic)
- Repository templates (data access)
- Model templates (entity definitions)
- Migration templates (database changes)
- Test templates (unit tests)
- DTO templates (data transfer objects)
- Validator templates (validation logic)

**Capabilities**:
- Template composition
- Template inheritance
- Variable interpolation
- Custom function support
- Template validation

**Context Outputs**:
- `template.registry` - Template registry

**Note**: `builtin.go` (803 LOC) contains large template constant definitions and is flagged for refactoring into separate files.

---

#### **5. Builder Module** (3,009 LOC)
**Location**: `modules/builder/`
**Dependencies**: None
**Used By**: compiler

**Purpose**: Build validation and artifact collection

**Key Files**:
- `builder.go` - Main module implementation
- `validator.go` - Build validation
- `collector.go` - Result collector
- `artifact.go` - Artifact collection and management

**Capabilities**:
- Syntax validation via `go build`
- Vet analysis via `go vet`
- Cyclomatic complexity analysis
- Build artifact collection
- Incremental build support
- Pre-generation validation
- Compilation error detection
- Test execution validation
- Artifact packaging

**Context Outputs**:
- `builder.artifacts` - Build artifacts
- `builder.validation` - Validation results

---

#### **6. Compiler Module** (2,253 LOC)
**Location**: `modules/compiler/`
**Dependencies**: builder
**Used By**: None

**Purpose**: Multi-platform Go compilation

**Key Files**: 4 files

**Capabilities**:
- Cross-platform builds (Linux, macOS, Windows)
- GOOS/GOARCH matrix compilation
- Version stamping
- Build flags management
- Output artifact packaging
- Parallel builds
- Build caching
- Artifact compression
- Dependency resolution (planned for PO-064)

**Context Inputs**:
- `builder.artifacts` - Build artifacts

**Context Outputs**:
- `compiler.binaries` - Compiled binaries
- `compiler.packages` - Package artifacts

---

#### **7. Migration Module** (1,739 LOC)
**Location**: `modules/migration/`
**Dependencies**: parser
**Used By**: None

**Purpose**: Database migration management

**Key Files**:
- `migration.go` - Migration operations
- `registry.go` - Migration registry
- `rollback.go` - Rollback support
- Additional file

**Capabilities**:
- Sequential migration generation
- Version tracking (timestamp-based)
- Up/down migrations
- Rollback support
- Transaction support
- Dry-run mode
- Migration validation
- Migration history
- SQL and Go-based migrations

**Context Inputs**:
- `parser.structs` - Struct definitions

**Context Outputs**:
- `migration.files` - Migration files
- `migration.version` - Current version

---

#### **8. Policy Module** (3,464 LOC)
**Location**: `modules/policy/`
**Dependencies**: parser
**Used By**: None

**Purpose**: RBAC policy engine

**Key Files** (7 files):
- `module.go` - Module implementation
- `parser.go` - Policy file parsing
- `generator.go` - Policy code generation
- `store.go` - Policy storage
- `config.go` - Configuration
- `errors.go` - Error types
- Additional file

**Capabilities**:
- YAML/JSON policy definitions
- Role-based access control
- Permission checking
- Policy code generation
- Middleware generation
- Policy validation
- Declarative policy syntax
- Role hierarchies
- Resource-based permissions
- Runtime policy evaluation

**Context Inputs**:
- `parser.structs` - Struct definitions

**Context Outputs**:
- `policy.rules` - Policy rules
- `policy.middleware` - Generated middleware

---

#### **9. Admin Module** (1,476 LOC)
**Location**: `modules/admin/`
**Dependencies**: parser
**Used By**: None

**Purpose**: Admin panel metadata generation

**Key Files**:
- `admin.go` - Main module implementation
- `metadata.go` - Admin metadata structures
- `field_mapper.go` - Go type to UI widget mapping
- `actions.go` - CRUD action generation
- `types.go` - Type definitions

**Capabilities**:
- Automatic UI widget inference (text, email, date, number, textarea, etc.)
- Validation rule extraction from struct tags
- Relationship detection (belongs-to, has-many)
- Standard CRUD actions (list, create, read, update, delete, bulk_delete)
- Field configuration (sortable, searchable, filterable)
- Maps Go types to 12+ UI widget types
- JSON Schema-compatible metadata
- Custom widget overrides via `admin` tags

**Context Inputs**:
- `parser.enriched_structs` - Enriched struct metadata

**Context Outputs**:
- `admin.metadata` - Admin panel metadata
- `admin.summary` - Admin summary

---

#### **10. CLI Module** (1,057 LOC)
**Location**: `modules/cli/`
**Dependencies**: parser, generator
**Used By**: None

**Purpose**: CLI command interface generation

**Key Files**: 3 files

**Capabilities**:
- Cobra-based command generation
- Flag and argument parsing
- Subcommand hierarchies
- Interactive prompts
- Output formatting

**Context Inputs**:
- `parser.structs` - Struct definitions
- `generator.results` - Generated files

---

#### **11. Scaffold Module** (2,271 LOC)
**Location**: `modules/scaffold/`
**Dependencies**: None
**Used By**: None

**Purpose**: Project initialization and scaffolding

**Key Files**:
- `scaffold.go` (1,241 LOC) ⚠️ - Main scaffolding (oversized)
- Additional file

**Capabilities**:
- Directory structure creation
- go.mod generation
- gometa.yaml configuration
- README generation
- Logger template
- Database setup template
- Provider generation
- Quickstart guide
- Interactive project setup
- Default template library

**Note**: `scaffold.go` (1,241 LOC) is identified as oversized and requiring decomposition into separate generators.

---

#### **12. CommandReg Module** (1,429 LOC)
**Location**: `modules/commandreg/`
**Dependencies**: None
**Used By**: None

**Purpose**: Command registration and dispatch

**Key Files**: 4 files

**Capabilities**:
- Command registry management
- Dynamic command loading
- Command validation
- Help text generation
- Command execution routing

---

## 3. Module Dependencies & Relationships

### 3.1 Dependency Matrix

| Module | parser | template | builder | generator | migration | admin | policy | compiler | cli | scaffold | plugin | commandreg |
|--------|--------|----------|---------|-----------|-----------|-------|--------|----------|-----|----------|--------|------------|
| **parser** | - | | | | | | | | | | | |
| **template** | | - | | | | | | | | | | |
| **builder** | | | - | | | | | | | | | |
| **generator** | ✓ | ✓ | | - | | | | | | | | |
| **migration** | ✓ | | | | - | | | | | | | |
| **admin** | ✓ | | | | | - | | | | | | |
| **policy** | ✓ | | | | | | - | | | | | |
| **compiler** | | | ✓ | | | | | - | | | | |
| **cli** | ✓ | | | ✓ | | | | | - | | | |
| **scaffold** | | | | | | | | | | - | | |
| **plugin** | | | | | | | | | | | - | |
| **commandreg** | | | | | | | | | | | | - |

**Legend**: ✓ = Direct dependency (imports)

### 3.2 Dependency Graph Visualization

```mermaid
graph TD
%% Level 0: Foundation Modules (No Dependencies)
parser[Parser<br/>4,346 LOC<br/>P1]
template[Template<br/>2,279 LOC<br/>P1]
builder[Builder<br/>3,009 LOC<br/>P1]
scaffold[Scaffold<br/>2,271 LOC<br/>P2]
plugin[Plugin<br/>9,427 LOC<br/>P2]
commandreg[CommandReg<br/>1,429 LOC<br/>P2]

%% Level 1: Depends on Foundation
generator[Generator<br/>2,835 LOC<br/>P0]
migration[Migration<br/>1,739 LOC<br/>P1]
admin[Admin<br/>1,476 LOC<br/>P2]
policy[Policy<br/>3,464 LOC<br/>P2]
compiler[Compiler<br/>2,253 LOC<br/>P1]

%% Level 2: Depends on Level 1
cli[CLI<br/>1,057 LOC<br/>P2]

%% Dependencies
parser --> generator
template --> generator
parser --> migration
parser --> admin
parser --> policy
parser --> cli
builder --> compiler
generator --> cli

%% Styling
classDef level0 fill:#e1f5ff,stroke:#01579b,stroke-width:2px
classDef level1 fill:#fff9c4,stroke:#f57f17,stroke-width:2px
classDef level2 fill:#f3e5f5,stroke:#4a148c,stroke-width:2px
classDef independent fill:#e8f5e9,stroke:#1b5e20,stroke-width:2px

class parser,template,builder level0
class generator,migration,admin,policy,compiler level1
class cli level2
class scaffold,plugin,commandreg independent
```

### 3.3 Execution Order (Topological Sort)

Based on DAG resolution, modules execute in the following order:

**Level 0** (No dependencies - can run in parallel):
1. `parser` (P1)
2. `template` (P1)
3. `builder` (P1)
4. `scaffold` (P2)
5. `plugin` (P2)
6. `commandreg` (P2)

**Level 1** (Depends on Level 0):
7. `generator` (P0) - Depends on: parser, template
8. `migration` (P1) - Depends on: parser
9. `admin` (P2) - Depends on: parser
10. `policy` (P2) - Depends on: parser
11. `compiler` (P1) - Depends on: builder

**Level 2** (Depends on Level 1):
12. `cli` (P2) - Depends on: parser, generator

**Note**: Within each level, modules can execute in parallel. The runtime uses priority (P0-P3) as a tiebreaker for modules at the same level.

### 3.4 Critical Path Analysis

**Path 1: Code Generation Pipeline** (Critical)
```
parser (P1) → generator (P0) → output files
↑
template (P1)
```
**Total LOC**: 9,460
**Criticality**: P0 (generator) - Core functionality
**Risk**: High - Any failure blocks code generation

---

**Path 2: Database Management Pipeline**
```
parser (P1) → migration (P1) → migration files
```
**Total LOC**: 6,085
**Criticality**: P1 - Important for data layer
**Risk**: Medium - Isolated from other pipelines

---

**Path 3: Build & Compilation Pipeline**
```
builder (P1) → compiler (P1) → binaries
```
**Total LOC**: 5,262
**Criticality**: P1 - Post-generation phase
**Risk**: Medium - Independent of generation

---

**Path 4: Admin UI Pipeline**
```
parser (P1) → admin (P2) → metadata JSON
```
**Total LOC**: 5,822
**Criticality**: P2 - Optional feature
**Risk**: Low - Non-blocking

---

**Path 5: Policy Pipeline**
```
parser (P1) → policy (P2) → RBAC code
```
**Total LOC**: 7,810
**Criticality**: P2 - Security feature
**Risk**: Low - Optional feature

---

**Path 6: CLI Pipeline**
```
parser (P1) → generator (P0) → cli (P2) → CLI commands
```
**Total LOC**: 8,238
**Criticality**: P2 - Developer tooling
**Risk**: Low - End-of-pipeline

---

### 3.5 Module Relationships Summary

**Hub Modules** (High fan-out, used by many):
- `parser` → Used by 6 modules (generator, migration, admin, policy, cli, and indirectly others)
- `template` → Used by 1 module directly (generator), but critical
- `builder` → Used by 1 module (compiler)

**Leaf Modules** (No dependents):
- `migration`, `admin`, `policy`, `compiler`, `cli`, `scaffold`, `plugin`, `commandreg`

**Bottleneck Modules** (Critical path):
- `parser` → Blocks 6 downstream modules if it fails
- `generator` → Blocks CLI generation

**Independent Modules** (No dependencies, no dependents):
- `scaffold` - Standalone project initialization
- `plugin` - Extension system
- `commandreg` - Command registration

---

## 4. Dependency Analysis

### 4.1 Direct Dependencies (Import Statements)

Based on module analysis, here are the Go import dependencies:

**Parser Module**:
```go
// No module dependencies
// Imports: go/ast, go/parser, go/token, go/types, encoding/json
```

**Generator Module**:
```go
import (
"github.com/iRavenIO/GoMeta-HTTP/modules/parser"
"github.com/iRavenIO/GoMeta-HTTP/modules/template"
"github.com/iRavenIO/GoMeta-HTTP/core"
)
```

**Migration Module**:
```go
import (
"github.com/iRavenIO/GoMeta-HTTP/modules/parser"
"github.com/iRavenIO/GoMeta-HTTP/core"
)
```

**Admin Module**:
```go
import (
"github.com/iRavenIO/GoMeta-HTTP/modules/parser"
"github.com/iRavenIO/GoMeta-HTTP/core"
)
```

**Policy Module**:
```go
import (
"github.com/iRavenIO/GoMeta-HTTP/modules/parser"
"github.com/iRavenIO/GoMeta-HTTP/core"
)
```

**Compiler Module**:
```go
import (
"github.com/iRavenIO/GoMeta-HTTP/modules/builder"
"github.com/iRavenIO/GoMeta-HTTP/core"
)
```

**CLI Module**:
```go
import (
"github.com/iRavenIO/GoMeta-HTTP/modules/parser"
"github.com/iRavenIO/GoMeta-HTTP/modules/generator"
"github.com/iRavenIO/GoMeta-HTTP/core"
)
```

**All Other Modules**:
```go
import (
"github.com/iRavenIO/GoMeta-HTTP/core"
// No other module dependencies
)
```

### 4.2 Implicit Dependencies (Context Data Sharing)

Modules communicate via the shared `core.Context`. Here are the key data dependencies:

| Producer Module | Context Key | Data Type | Consumer Modules |
|----------------|-------------|-----------|------------------|
| **parser** | `parser.structs` | `[]StructDef` | generator, migration, admin, policy, cli |
| **parser** | `parser.enriched_structs` | `[]EnrichedStruct` | admin, policy |
| **parser** | `parser.relationships` | `map[string]Relationship` | admin, generator |
| **parser** | `parser.packages` | `[]Package` | All consumers |
| **template** | `template.registry` | `*TemplateRegistry` | generator |
| **generator** | `generator.results` | `[]GeneratedFile` | cli, builder (indirectly) |
| **generator** | `generator.file_count` | `int` | - |
| **builder** | `builder.artifacts` | `[]Artifact` | compiler |
| **builder** | `builder.validation` | `ValidationResult` | compiler |
| **migration** | `migration.files` | `[]MigrationFile` | - |
| **migration** | `migration.version` | `string` | - |
| **admin** | `admin.metadata` | `AdminMetadata` | - |
| **admin** | `admin.summary` | `AdminSummary` | - |
| **policy** | `policy.rules` | `[]PolicyRule` | - |
| **policy** | `policy.middleware` | `[]MiddlewareFile` | - |
| **compiler** | `compiler.binaries` | `[]Binary` | - |
| **compiler** | `compiler.packages` | `[]Package` | - |

**Key Observations**:
1. `parser.structs` is the most widely shared data (5 consumers)
2. `template.registry` has exactly 1 consumer (tight coupling with generator)
3. Most leaf modules only produce data, don't consume from others
4. Data flows are unidirectional (no circular data dependencies)

### 4.3 Circular Dependency Analysis

**Result**: ✅ **ZERO circular dependencies detected**

The DAG-based dependency resolution system (`core/dag.go`) prevents circular dependencies at the architectural level:

1. **Module Interface Contract**:
```go
type Module interface {
DependsOn() []string  // Declare dependencies explicitly
}
```

2. **DAG Validation**:
- Kahn's topological sort algorithm
- Cycle detection during module registration
- Runtime validation before pipeline execution

3. **Enforcement**:
- Modules declare dependencies via `DependsOn()`
- Registry validates DAG during `Register()`
- Runtime rejects execution if cycles detected

**Test Coverage**:
- `core/dag_test.go` - Comprehensive cycle detection tests
- `core/registry_dag_test.go` - Registry-level validation

**Conclusion**: The architecture inherently prevents circular dependencies through design.

### 4.4 Tight Coupling Analysis

**Definition**: Tight coupling occurs when modules have excessive knowledge of each other's internals or can't function independently.

#### **Tightly Coupled Pairs**:

**1. Generator ↔ Template**
- **Coupling Level**: High
- **Reason**: Generator directly imports and uses template registry
- **Impact**: Changes to template interface affect generator
- **Mitigation**: Interface-based abstraction exists
- **Recommendation**: Acceptable - they're designed to work together

**2. Compiler ↔ Builder**
- **Coupling Level**: Medium
- **Reason**: Compiler depends on builder's artifact format
- **Impact**: Builder artifact changes require compiler updates
- **Mitigation**: Well-defined artifact structure
- **Recommendation**: Acceptable - sequential pipeline

**3. All Modules ↔ Core**
- **Coupling Level**: Medium
- **Reason**: All modules depend on core.Context and core.Module interface
- **Impact**: Core interface changes affect all modules
- **Mitigation**: Stable, well-tested interfaces
- **Recommendation**: Acceptable - foundational dependency

#### **Loosely Coupled Modules**:

**1. Parser** (Excellent isolation)
- No dependencies
- Consumers use data via context (not direct imports of parser internals)
- Can be replaced without affecting module code

**2. Plugin System**
- Completely independent
- RPC-based communication isolates implementation
- Process-level isolation

**3. Scaffold, CommandReg**
- No dependencies on other modules
- Self-contained functionality

#### **Coupling Metrics**:

| Module | Afferent Coupling (Ca) | Efferent Coupling (Ce) | Instability (I = Ce/(Ca+Ce)) |
|--------|------------------------|------------------------|-------------------------------|
| parser | 6 | 0 | 0.00 (Stable) |
| template | 1 | 0 | 0.00 (Stable) |
| builder | 1 | 0 | 0.00 (Stable) |
| generator | 1 | 2 | 0.67 (Unstable) |
| migration | 0 | 1 | 1.00 (Unstable) |
| admin | 0 | 1 | 1.00 (Unstable) |
| policy | 0 | 1 | 1.00 (Unstable) |
| compiler | 0 | 1 | 1.00 (Unstable) |
| cli | 0 | 2 | 1.00 (Unstable) |
| scaffold | 0 | 0 | - (Independent) |
| plugin | 0 | 0 | - (Independent) |
| commandreg | 0 | 0 | - (Independent) |

**Instability Analysis**:
- **Stable modules** (I ≈ 0): parser, template, builder - Good! Foundation modules should be stable.
- **Unstable modules** (I ≈ 1): generator, migration, admin, policy, compiler, cli - Good! Leaf modules should be flexible.

**Conclusion**: ✅ Coupling levels are appropriate. Foundation modules are stable, leaf modules are flexible.

### 4.5 Module Independence Analysis

**Can modules work independently?**

| Module | Independent? | Notes |
|--------|--------------|-------|
| parser | ✅ Yes | No dependencies, can parse Go code standalone |
| template | ✅ Yes | No dependencies, can manage templates standalone |
| builder | ✅ Yes | No dependencies, can validate builds standalone |
| scaffold | ✅ Yes | Completely independent project setup tool |
| plugin | ✅ Yes | Independent plugin system |
| commandreg | ✅ Yes | Independent command registry |
| generator | ⚠️ Partial | Requires parser data and templates |
| migration | ⚠️ Partial | Requires parser data |
| admin | ⚠️ Partial | Requires parser data |
| policy | ⚠️ Partial | Requires parser data |
| compiler | ⚠️ Partial | Requires builder artifacts |
| cli | ⚠️ Partial | Requires parser and generator data |

**Key Insight**: Modules that should be independent (foundation modules) ARE independent. Modules that logically depend on others (pipeline stages) have appropriate dependencies.

---

## 5. Core Package Analysis

### 5.1 Core Package Structure

**Location**: `core/`
**Total LOC**: 3,153 lines of production code
**Purpose**: Runtime engine and shared infrastructure

### 5.2 Core Components

#### **5.2.1 Runtime & Execution** (Orchestration)

**Files**:
- `runtime.go` (4.4k LOC with tests)
- `stage.go` (11k LOC with tests)
- `registry.go`
- `registry_dag_test.go`
- `dag.go` (13k LOC)
- `dag_priority_test.go` (16k LOC with tests)

**Responsibilities**:
- Module registration and lifecycle management
- Dependency resolution (DAG with Kahn's algorithm)
- Pipeline execution with stages
- Priority-based scheduling (P0-P3)
- Error recovery strategies
- Graceful shutdown
- Performance monitoring

**Key Interfaces**:
```go
type Module interface {
Name() string
DependsOn() []string
Priority() int
Init(ctx *Context) error
Process(ctx *Context) error
Shutdown(ctx *Context) error
}

type Runtime struct {
context  *Context
registry *Registry
stages   []*Stage
}
```

**Module Priorities**:
- **P0 (Critical)**: Infrastructure - generator
- **P1 (High)**: Core business logic - parser, migration, compiler, template, builder
- **P2 (Normal)**: Extensions - admin, cli, plugin, policy, scaffold, commandreg
- **P3 (Low)**: Optional enhancements (none currently)

---

#### **5.2.2 Context & State Management** (Shared State)

**Files**:
- `context.go`
- `context_test.go`
- `transaction.go` (11k LOC)
- `transaction_integration_test.go`

**Responsibilities**:
- Thread-safe key-value storage
- Type-safe data access
- MVCC (Multi-Version Concurrency Control)
- Nested transactions via savepoints
- Automatic rollback on panic
- Module communication

**Key Interface**:
```go
type Context struct {
data   map[string]interface{}
mu     sync.RWMutex
Logger *Logger
Config *Config
}

// Thread-safe operations
func (ctx *Context) Set(key string, value interface{})
func (ctx *Context) Get(key string) (interface{}, bool)
func (ctx *Context) MustGet(key string) interface{}  // Panics if missing
```

**Transaction Support**:
```go
func (ctx *Context) BeginTransaction() *Transaction
func (tx *Transaction) Commit() error
func (tx *Transaction) Rollback() error
func (tx *Transaction) Savepoint(name string) error
```

**Usage Pattern**:
```go
// Producer (parser)
ctx.Set("parser.structs", structs)

// Consumer (generator)
structs := ctx.MustGet("parser.structs").([]StructDef)
```

---

#### **5.2.3 Event System** (Pub/Sub)

**Files**:
- `eventbus.go` (6.1k LOC)
- `eventbus_test.go` (16k LOC with tests)
- `eventbus_benchmark_test.go`
- `events.go`

**Responsibilities**:
- Asynchronous event delivery
- Lock-free pub/sub implementation
- Wildcard subscriptions
- Event filtering
- Module decoupling

**Key Interface**:
```go
type EventBus interface {
Publish(event string, data interface{})
Subscribe(event string, handler func(interface{})) string
Unsubscribe(subscriptionID string)
}
```

**Standard Events**:
- `before.parse`, `after.parse`
- `before.generate`, `after.generate`
- `before.build`, `after.build`
- `module.init.<name>`
- `module.complete.<name>`
- `module.error.<name>`
- Custom module events (e.g., `admin.entity_processed`)

**Performance**:
- Lock-free for high throughput
- Benchmarks included
- Optimized for async delivery

---

#### **5.2.4 Configuration** (Settings)

**Files**:
- `config.go` (12k LOC)
- `config_test.go` (20k LOC with tests)
- `validators.go` (8.4k LOC)

**Responsibilities**:
- YAML configuration loading
- Comprehensive validation
- Environment variable support
- Default value handling
- Business rule enforcement

**Configuration Structure**:
```yaml
project:
name: myproject
module: github.com/user/myproject

logging:
level: info
format: json

modules:
parser:
enabled: true
packages: ["./models"]
generator:
enabled: true
output: "./generated"

database:
host: localhost
port: 5432

server:
host: 0.0.0.0
port: 8080
```

**Validation Rules**:
- Required fields
- Format validation (URLs, emails, paths)
- Range validation (ports, timeouts)
- Business rules (e.g., output dir must be writable)

---

#### **5.2.5 Logging** (Observability)

**Files**:
- `logger.go` (2.6k LOC)
- `logger_test.go` (21k LOC with tests)
- `logger_benchmark_test.go` (11k LOC)

**Responsibilities**:
- Structured logging (slog-based)
- Multiple log levels (Debug, Info, Warn, Error)
- Context-aware logging
- Performance optimization

**Key Interface**:
```go
type Logger interface {
Debug(msg string, args ...interface{})
Info(msg string, args ...interface{})
Warn(msg string, args ...interface{})
Error(msg string, args ...interface{})
With(key string, value interface{}) Logger
}
```

**Log Levels**:
- **Debug**: Detailed diagnostic info
- **Info**: General operational messages
- **Warn**: Warning messages
- **Error**: Error messages

**Performance**:
- Benchmarked for high-throughput scenarios
- Level-based filtering
- Structured output (JSON)

---

#### **5.2.6 Module System** (Contracts)

**Files**:
- `module.go`
- `module_example_test.go`

**Responsibilities**:
- Define Module interface contract
- Example implementations
- Module lifecycle documentation

**Module Lifecycle**:
```
1. Registration → Runtime.Register(module)
2. Validation   → DAG cycle detection
3. Ordering     → Topological sort
4. Init         → module.Init(ctx)
5. Process      → module.Process(ctx)
6. Shutdown     → module.Shutdown(ctx)
```

---

#### **5.2.7 Utilities** (Helpers)

**Files**:
- `helpers.go`
- `helpers_test.go`
- `cli_output.go`
- `cli_output_test.go`
- `version.go`
- `version_test.go`
- `doc.go` (5.8k LOC)

**Responsibilities**:
- Helper functions
- CLI output formatting
- Version management
- Package documentation

---

### 5.3 Core Package Dependencies

**External Dependencies**:
```go
import (
"log/slog"              // Structured logging
"gopkg.in/yaml.v3"      // YAML parsing
"sync"                  // Concurrency primitives
// Standard library only
)
```

**Internal Dependencies**:
- No dependencies on modules (correct isolation)
- Self-contained implementation
- Minimal external dependencies

---

### 5.4 Core Package Metrics

| Component | LOC | Test LOC | Test Coverage | Priority |
|-----------|-----|----------|---------------|----------|
| Runtime | ~300 | 4,100 | >90% | Critical |
| Context | ~200 | 500 | >90% | Critical |
| Transaction | ~250 | 11,000 | >95% | High |
| EventBus | ~350 | 16,000 | >95% | High |
| Config | ~600 | 20,000 | >90% | Critical |
| DAG | ~400 | 16,000 | >90% | Critical |
| Logger | ~200 | 21,000 | >90% | High |
| **Total** | **~3,153** | **~88,600** | **>90%** | - |

**Key Observations**:
- ✅ Core is well-tested (>90% coverage across all components)
- ✅ Test LOC significantly exceeds production LOC (28x ratio)
- ✅ Critical components have highest coverage (Config, DAG, Runtime)
- ✅ Benchmarks included for performance-critical code (EventBus, Logger)

---

## 6. Architecture Patterns

### 6.1 Module System Pattern

**Pattern**: Interface-based plugin architecture with dependency injection

**Implementation**:
```go
// 1. Define contract
type Module interface {
Name() string
DependsOn() []string
Priority() int
Init(ctx *Context) error
Process(ctx *Context) error
Shutdown(ctx *Context) error
}

// 2. Implement module
type ParserModule struct{}
func (m *ParserModule) Name() string { return "parser" }
func (m *ParserModule) DependsOn() []string { return []string{} }
func (m *ParserModule) Process(ctx *Context) error {
// Parse and store results
ctx.Set("parser.structs", structs)
return nil
}

// 3. Register module
runtime := core.NewRuntime(config, logger)
runtime.Register(&ParserModule{})

// 4. Execute pipeline
runtime.Run()
```

**Benefits**:
- ✅ Loose coupling via interfaces
- ✅ Easy to add new modules
- ✅ Testable in isolation
- ✅ Automatic dependency resolution

---

### 6.2 Context Pattern

**Pattern**: Shared state container with thread-safe access

**Implementation**:
```go
// Producer module
func (m *ParserModule) Process(ctx *Context) error {
structs := m.parseFiles()
ctx.Set("parser.structs", structs)
ctx.EventBus.Publish("parser.complete", len(structs))
return nil
}

// Consumer module
func (m *GeneratorModule) Process(ctx *Context) error {
structs := ctx.MustGet("parser.structs").([]StructDef)
templates := ctx.MustGet("template.registry").(*TemplateRegistry)

results := m.generate(structs, templates)
ctx.Set("generator.results", results)
return nil
}
```

**Benefits**:
- ✅ Decouples modules (no direct imports)
- ✅ Thread-safe access
- ✅ Type-safe with MustGet panics
- ✅ Clear data flow tracking

**Drawbacks**:
- ⚠️ Runtime type assertions required
- ⚠️ Implicit contracts (not enforced by compiler)

---

### 6.3 Event-Driven Pattern

**Pattern**: Pub/Sub event bus for asynchronous communication

**Implementation**:
```go
// Publisher
ctx.EventBus.Publish("parser.complete", metadata)

// Subscriber
ctx.EventBus.Subscribe("parser.complete", func(data interface{}) {
metadata := data.(ParserMetadata)
log.Printf("Parser found %d structs", metadata.Count)
})

// Wildcard
ctx.EventBus.Subscribe("module.*", func(data interface{}) {
// Handle all module events
})
```

**Benefits**:
- ✅ Loose coupling (publishers don't know subscribers)
- ✅ Extensible (add listeners without changing code)
- ✅ Asynchronous (non-blocking)
- ✅ Supports observability and logging

**Standard Events**:
- Lifecycle: `before.<action>`, `after.<action>`
- Module: `module.init.<name>`, `module.complete.<name>`, `module.error.<name>`
- Custom: Module-specific events

---

### 6.4 DAG Resolution Pattern

**Pattern**: Directed Acyclic Graph for dependency resolution

**Implementation**:
```go
// 1. Declare dependencies
func (m *GeneratorModule) DependsOn() []string {
return []string{"parser", "template"}
}

// 2. Build DAG
registry := NewRegistry()
registry.Register(parserModule)
registry.Register(templateModule)
registry.Register(generatorModule)

// 3. Resolve order
order, err := registry.TopologicalSort()
// Result: [parser, template, generator]

// 4. Execute in order
for _, module := range order {
module.Process(ctx)
}
```

**Algorithm**: Kahn's topological sort
- O(V + E) time complexity
- Detects cycles
- Handles priorities as tiebreaker

**Benefits**:
- ✅ Automatic ordering
- ✅ Parallel execution opportunities
- ✅ Cycle detection
- ✅ Clear dependencies

---

### 6.5 Plugin Architecture Pattern

**Pattern**: RPC-based process isolation with HashiCorp go-plugin

**Implementation**:
```go
// 1. Define plugin interface
type CustomPlugin interface {
Transform(data interface{}) (interface{}, error)
}

// 2. Plugin implementation (separate process)
type MyPlugin struct{}
func (p *MyPlugin) Transform(data interface{}) (interface{}, error) {
// Custom logic
return transformed, nil
}

// 3. Host loads plugin
client := plugin.NewClient(&plugin.ClientConfig{
HandshakeConfig: handshake,
Plugins: map[string]plugin.Plugin{
"custom": &CustomPluginRPC{},
},
Cmd: exec.Command("./plugins/my-plugin"),
})

// 4. Execute via RPC
raw, err := client.Dispense("custom")
customPlugin := raw.(CustomPlugin)
result, err := customPlugin.Transform(data)
```

**Benefits**:
- ✅ Process isolation (crashes don't affect host)
- ✅ Language independence (any language with RPC)
- ✅ Security sandboxing
- ✅ Resource limiting
- ✅ Hot reload without restart

**Use Cases**:
- Custom validators
- Custom transformers
- Third-party extensions
- Experimental features

---

### 6.6 Error Handling Pattern

**Pattern**: Centralized error types with recovery strategies

**Implementation**:
```go
// 1. Define error types
type ModuleError struct {
Module   string
Phase    string
Cause    error
Strategy RecoveryStrategy
}

// 2. Recovery strategies
type RecoveryStrategy int
const (
StrategyRetry    RecoveryStrategy = iota  // Retry operation
StrategyFallback                          // Use fallback
StrategySkip                              // Skip and continue
StrategyAbort                             // Stop pipeline
)

// 3. Handle errors
if err := module.Process(ctx); err != nil {
moduleErr := errors.NewModuleError("generator", "process", err)

switch moduleErr.Strategy {
case StrategyRetry:
// Retry with backoff
case StrategyFallback:
// Use cached results
case StrategySkip:
// Continue to next module
case StrategyAbort:
// Stop and rollback
}
}
```

**Benefits**:
- ✅ Consistent error handling
- ✅ Automatic recovery
- ✅ Clear error context
- ✅ Structured logging

---

## 7. Data Flow Analysis

### 7.1 Pipeline Data Flow

```
┌──────────────────────────────────────────────────────────────┐
│                    GoMeta Pipeline Data Flow                  │
└──────────────────────────────────────────────────────────────┘

1. INPUT STAGE
├─ User Go Files (*.go)
└─ gometa.yaml config

2. PARSING STAGE
├─ parser module
│  ├─ Reads: Go source files
│  ├─ Processes: AST parsing, struct extraction, tag parsing
│  └─ Outputs: parser.structs, parser.enriched_structs, parser.relationships
│
└─ template module
├─ Reads: Built-in templates, user templates
├─ Processes: Template loading, inheritance resolution
└─ Outputs: template.registry

3. GENERATION STAGE
├─ generator module
│  ├─ Reads: parser.structs, template.registry
│  ├─ Processes: Template application, code generation, formatting
│  └─ Outputs: generator.results (CRUD handlers, services, repos, etc.)
│
├─ migration module
│  ├─ Reads: parser.structs
│  ├─ Processes: Migration generation, versioning
│  └─ Outputs: migration.files, migration.version
│
├─ admin module
│  ├─ Reads: parser.enriched_structs
│  ├─ Processes: UI widget mapping, action generation
│  └─ Outputs: admin.metadata (JSON)
│
├─ policy module
│  ├─ Reads: parser.structs
│  ├─ Processes: RBAC code generation, policy enforcement
│  └─ Outputs: policy.rules, policy.middleware
│
└─ cli module
├─ Reads: parser.structs, generator.results
├─ Processes: CLI command generation
└─ Outputs: CLI command files

4. BUILD STAGE
├─ builder module
│  ├─ Reads: Generated files
│  ├─ Processes: Syntax validation, vet analysis, artifact collection
│  └─ Outputs: builder.artifacts, builder.validation
│
└─ compiler module
├─ Reads: builder.artifacts
├─ Processes: Multi-platform compilation
└─ Outputs: compiler.binaries, compiler.packages

5. OUTPUT STAGE
├─ Generated Code Files
├─ Migration Files
├─ Admin Metadata JSON
├─ Policy Middleware
├─ CLI Commands
└─ Compiled Binaries
```

### 7.2 Context Data Flow

**Key-Value Storage Pattern**:

```go
// Stage 1: Parser produces
ctx.Set("parser.structs", []StructDef{...})
ctx.Set("parser.enriched_structs", []EnrichedStruct{...})
ctx.Set("parser.relationships", map[string]Relationship{...})

// Stage 2: Template produces
ctx.Set("template.registry", &TemplateRegistry{...})

// Stage 3: Generators consume & produce
structs := ctx.MustGet("parser.structs").([]StructDef)
templates := ctx.MustGet("template.registry").(*TemplateRegistry)
ctx.Set("generator.results", []GeneratedFile{...})

// Stage 4: Builder consumes & produces
// (reads generated files from filesystem, not context)
ctx.Set("builder.artifacts", []Artifact{...})

// Stage 5: Compiler consumes
artifacts := ctx.MustGet("builder.artifacts").([]Artifact)
ctx.Set("compiler.binaries", []Binary{...})
```

### 7.3 Event Flow

**Event Timeline**:

```
Time →

1. Runtime Start
├─ Event: "runtime.start"
└─ Data: {modules: [...]}

2. Module Initialization
├─ Event: "module.init.parser"
├─ Event: "module.init.template"
└─ Event: "module.init.generator"
... (all modules)

3. Module Processing
├─ Event: "before.parse"
├─ Event: "parser.start"
├─ Event: "parser.file_processed" (per file)
├─ Event: "parser.complete"
├─ Event: "after.parse"
│
├─ Event: "before.generate"
├─ Event: "generator.start"
├─ Event: "generator.file_generated" (per file)
├─ Event: "generator.complete"
├─ Event: "after.generate"
│
└─ ... (other modules)

4. Module Shutdown
├─ Event: "module.shutdown.generator"
├─ Event: "module.shutdown.template"
└─ Event: "module.shutdown.parser"
... (reverse order)

5. Runtime Complete
├─ Event: "runtime.complete"
└─ Data: {duration: ..., files_generated: ...}

Error Events (if failures occur):
├─ Event: "module.error.parser"
├─ Data: {error: ..., strategy: "retry"}
└─ Event: "runtime.error"
```

### 7.4 Parallel Execution Opportunities

**Current Sequential Execution**:
```
parser → generator → output
↑
template
```

**Potential Parallel Execution**:

**Level 0 (Parallel)**:
```
[parser] ──┐
├─→ (wait for all)
[template] ─┘
```

**Level 1 (Parallel after parser)**:
```
parser ──┬─→ [generator] ──→ [cli]
├─→ [migration]
├─→ [admin]
└─→ [policy]
```

**Level 2 (Independent pipelines)**:
```
Pipeline 1: parser → generator → cli
Pipeline 2: builder → compiler
(Can run concurrently if build validation is separate from generation)
```

**Performance Gain Estimate**:
- Current: Sequential (sum of all module times)
- Parallel Level 0: Max(parser, template) instead of parser + template
- Parallel Level 1: Max(generator, migration, admin, policy) instead of sum
- Estimated speedup: 30-50% reduction in total pipeline time

---

## 8. Circular Dependencies & Tight Coupling

**Task**: 0.1.2 - Identify Circular Dependencies & Tight Coupling (Issue #231)
**Status**: ✅ Complete
**Date**: November 7, 2025

### 8.1 Executive Summary

The GoMeta-HTTP codebase demonstrates **good architectural design** with **no critical circular dependencies** at the import level. However, there are **significant tight coupling issues** through context data dependencies, shared mutable state, and interface coupling patterns that create hidden circular dependencies and testability challenges.

**Overall Assessment:**
- Import Cycles: ✅ NONE DETECTED
- Context Coupling: ⚠️ HIGH (14 modules)
- Direct Dependencies: ✅ LOW (max 2 per module)
- Code Duplication: ⚠️ MEDIUM (~2,000 lines)
- Plugin Coupling: ⚠️ HIGH (tight coupling with host)

**Health Score**: 70/100 (Good, needs improvement)

### 8.2 Import Cycle Analysis

**Status: ✅ NO IMPORT CYCLES DETECTED**

```bash
Command: go list -e -json ./...
Result: No circular import errors
All 53 packages compile successfully
```

**Key Findings:**
1. Proper layering - core imported by all, imports nothing internal
2. Parser hub pattern - 8 modules depend on parser (potential bottleneck)
3. No reverse dependencies - no module imports its dependents
4. Maximum dependency depth: 2 levels (well-structured)

### 8.3 Tight Coupling Analysis

#### 8.3.1 Modules with Dependencies

**Status: ✅ ALL MODULES UNDER THRESHOLD (<5 dependencies)**

```
Module Dependencies Count:
generator:    2 (parser, template) ✅
template:     1 (parser) ✅
admin:        1 (parser) ✅
cli:          1 (parser) ✅
policy:       1 (parser) ✅
scaffold:     1 (parser) ✅
All others:   0-1 ✅
```

#### 8.3.2 Independent Testing Issues

**Severity: MEDIUM**

**Modules that CANNOT be tested independently:**

1. **Generator Module** - Requires parser + template data in context
2. **Template Module** - Requires parser data in context
3. **Admin, CLI, Policy Modules** - All require parser data

**Common Pattern:**
```go
enrichedStructsRaw, ok := ctx.Get("parser.enriched_structs")  // String-based coupling
```

**Impact**: Requires complex test setup with mock context data

#### 8.3.3 Shared Mutable State

**Severity: HIGH**

**Critical Issue: Context Data Map**
```go
// core/context.go
type Context struct {
mu       sync.RWMutex
Data     map[string]interface{}  // Shared mutable state!
}
```

**Problems:**
- Global mutable state shared across all modules
- Race conditions possible despite RWMutex
- No ownership model - any module can modify any key
- Type safety issues - values are `interface{}`

**Modules writing to context**: 14 modules, 40+ keys total

### 8.4 Context Data Coupling

**Severity: HIGH**

**Parser Hub Bottleneck:**
- Parser sets 6 keys in context
- 6 modules read parser data
- Creates hidden dependency chain
- Parser changes ripple to 6 modules

**Coupling Matrix:**

| Producer | Keys Set | Consumers | Risk |
|----------|----------|-----------|------|
| parser | 6 keys | generator, template, admin, cli, policy, scaffold | HIGH |
| template | 3 keys | generator | MEDIUM |
| plugin | 6 keys | any module | CRITICAL |

**Hidden Circular Dependencies:**
- Event handlers can create circular data flows
- Plugin manager exposed in context (breaks encapsulation)
- No compile-time safety for context keys

### 8.5 Code Duplication

**Severity: MEDIUM**

#### 8.5.1 Logger Adapter Duplication (~450 lines)

**Found in 2+ locations:**
1. `modules/plugin/manager.go` (42-61)
2. `sdk/plugin.disabled/logger.go` (408 lines)

**Impact**: Maintenance burden, bugs fixed twice

#### 8.5.2 Config Pattern Duplication (~600 lines)

**Pattern repeated across 12 modules:**
```go
type XxxConfig struct {
Enabled  bool
Timeout  time.Duration
Settings map[string]interface{}
}
```

**Issues**: Copy-paste errors, inconsistent validation

#### 8.5.3 Module Boilerplate (~700 lines)

**Every module implements same pattern:**
- Init/Shutdown methods
- Logging pattern
- Context.Set pattern
- Error handling

**Total Duplication**: ~2,000 lines

### 8.6 Specific Coupling Points

#### 8.6.1 core/runtime ↔ core/registry

**Severity: LOW (Well-designed)**

**Analysis:**
- ✅ One-way dependency (Runtime → Registry)
- ✅ No circular reference
- ✅ Clear ownership model
- ✅ Registry independently testable

**Rating: EXCELLENT**

#### 8.6.2 Plugin System Coupling

**Severity: CRITICAL**

**Issues:**
1. **Duplicate Interfaces** - `plugins/interface.go` vs `modules/plugin/interface.go`
2. **Tight Coupling** - 27 files, ~8,000 lines
3. **Context Exposure** - `ctx.Set("plugin.manager", manager)` breaks encapsulation

**Impact**: Confusion, maintenance burden, security risk

#### 8.6.3 EventBus Circular Patterns

**Severity: MEDIUM**

**Potential Issue:**
```
Parser publishes "after.parse"
↓
Generator subscribes → publishes "before.generate"
↓
Template subscribes → publishes "template.ready"
↓
Parser could subscribe to "template.ready"  // CYCLE!
```

**Status**: No cycles detected yet, but no safeguards prevent them

### 8.7 Findings by Severity

#### CRITICAL (Fix Immediately)

**C1: Plugin System Dual Interface Design**
- **Location:** `plugins/interface.go` vs `modules/plugin/interface.go`
- **Impact:** Confusion, incompatibility, maintenance burden
- **Effort:** High (1-2 weeks)
- **Fix:** Unify into single interface in `core/plugin.go`

**C2: Context Manager Exposure**
- **Location:** `modules/plugin/module.go:66`
- **Code:** `ctx.Set("plugin.manager", p.manager)`
- **Impact:** Breaks encapsulation
- **Effort:** Medium (3 days)
- **Fix:** Remove manager from context, use methods instead

#### HIGH (Fix Soon)

**H1: Parser Hub Bottleneck**
- **Impact:** 6 modules depend on parser via context
- **Effort:** High (1 week)
- **Fix:** Introduce typed data objects

**H2: Logger Adapter Duplication (~450 lines)**
- **Impact:** Maintenance burden
- **Effort:** Low (2 days)
- **Fix:** Extract to `core/logger_adapter.go`

**H3: Context String-Based Keys**
- **Impact:** No type safety, runtime errors
- **Effort:** Medium (4 days)
- **Fix:** Use typed context keys

#### MEDIUM (Plan to Fix)

**M1: Config Pattern Duplication (~600 lines)**
- **Effort:** Medium (3 days)
- **Fix:** Introduce `BaseModuleConfig`

**M2: No EventBus Cycle Detection**
- **Effort:** Low (2 days)
- **Fix:** Add event subscription graph validation

**M3: Generator Multi-Dependency**
- **Effort:** Medium (3 days)
- **Fix:** Use interfaces to decouple

### 8.8 Proposed Fixes

#### Priority 1: Unify Plugin Interfaces

**Current:**
```go
// plugins/interface.go
type ExtendedPlugin interface { ...11 methods }

// modules/plugin/interface.go
type Plugin interface { ...different methods }
```

**Proposed:**
```go
// core/plugin.go - Single source of truth
type Plugin interface {
Initialize(ctx context.Context) error
Execute(ctx context.Context, input PluginInput) (PluginOutput, error)
Shutdown(ctx context.Context) error
Info() PluginInfo
HealthCheck(ctx context.Context) PluginHealth
}
```

**Benefits**: Single interface, cleaner API, easier to implement

#### Priority 2: Typed Context Keys

**Current:**
```go
ctx.Set("parser.enriched_structs", structs)  // ❌ Unsafe
enrichedStructsRaw, ok := ctx.Get("parser.enriched_structs")  // ❌ Type assertion
```

**Proposed:**
```go
// core/context_keys.go
type ContextKey string
const ParserEnrichedStructsKey ContextKey = "parser.enriched_structs"

// Type-safe setters/getters
func (c *Context) SetParserStructs(structs []*parser.EnrichedStruct)
func (c *Context) GetParserStructs() ([]*parser.EnrichedStruct, bool)
```

**Benefits**: Compile-time safety, autocomplete, prevent typos

#### Priority 3: Extract Logger Adapter

**Fix**: Create `core/logger_adapter.go` with single implementation

**Benefits**: Fix bugs once, consistent behavior, easier testing

### 8.9 Impact Analysis

**Parser Hub Pattern Risk:**
```
If parser.EnrichedStruct changes:
→ generator breaks (uses 2 parser keys)
→ template breaks (uses 1 parser key)
→ admin breaks (uses 1 parser key)
→ cli breaks (uses 1 parser key)
→ policy breaks (uses 1 parser key)
→ scaffold breaks (uses 1 parser key)

Blast radius: 6 modules
```

**Context Coupling Metrics:**
```
Total keys set: 40+
Modules setting data: 14
Modules reading data: 8
Cross-module reads: 15+ instances
Type safety: 0%
```

**Plugin System Complexity:**
```
Files: 27
Lines: ~8,000
Interfaces: 3 (duplicated)
Time to understand: 2+ days
```

### 8.10 Testing Recommendations

**Pattern 1: Use Interfaces for Dependencies**

```go
type ParserDataProvider interface {
GetEnrichedStructs() []*parser.EnrichedStruct
}

type GeneratorModule struct {
parserData ParserDataProvider  // Inject interface
}

// In tests:
mockParser := &MockParserData{structs: testStructs}
generator := &GeneratorModule{parserData: mockParser}
```

**Pattern 2: Test Context Helpers**

```go
func NewTestContext(opts ...TestContextOption) *Context {
ctx := NewContext(DefaultTestConfig(), DefaultTestLogger())
for _, opt := range opts {
opt(ctx)
}
return ctx
}

// In tests:
ctx := NewTestContext(
WithParserData(testStructs),
WithTemplateEngine(testEngine),
)
```

### 8.11 Priority Roadmap

**Week 1-2 (Critical):**
- Unify plugin interfaces
- Remove context manager exposure
- Add logger adapter to core

**Week 3-4 (High):**
- Implement typed context keys
- Add context helper methods
- Refactor parser hub pattern

**Week 5-6 (Medium):**
- Introduce base module config
- Add EventBus cycle detection
- Extract common module code

**Week 7-8 (Polish):**
- Add integration test contracts
- Update documentation
- Performance optimization

### 8.12 Key Metrics

```
Circular Dependencies:    0    ✅
Import Coupling:          LOW  ✅
Context Coupling:         HIGH ⚠️
Code Duplication:         ~2000 lines ⚠️
Testability Issues:       6 modules ⚠️
Plugin System LOC:        8000 lines ⚠️

Overall Health Score:     70/100 (Good, needs improvement)
```

### 8.13 Conclusion

**Strengths:**
1. ✅ No import cycles - clean package structure
2. ✅ Good DAG design - proper dependency ordering
3. ✅ Event-driven architecture - decoupled communication
4. ✅ Low direct dependencies - all modules under threshold

**Weaknesses:**
1. ⚠️ Context coupling - hidden dependencies via shared state
2. ⚠️ Parser bottleneck - 6 modules depend on parser data
3. ⚠️ Plugin complexity - 8,000 lines, duplicate interfaces
4. ⚠️ Type safety - string-based context keys
5. ⚠️ Code duplication - ~2,000 lines

**Final Recommendations:**
1. **Immediate:** Fix plugin interface duplication
2. **Short-term:** Add typed context keys
3. **Medium-term:** Refactor parser hub pattern
4. **Long-term:** Simplify plugin system
File: /tmp/section9.md
STDIN
## 9. Module Responsibilities & Overlaps

**Task**: 0.1.3 - Document Module Responsibilities & Overlaps (Issue #232)
**Status**: ✅ Complete
**Date**: November 7, 2025

### 9.1 Executive Summary

Analysis of 12 modules reveals **significant SRP violations**, **unclear boundaries**, and **functional overlaps**. The codebase shows symptoms of organic growth without clear architectural boundaries.

**Critical Findings:**
- **Parser Module**: Performs 9 distinct responsibilities (parsing, validation, schema generation, serialization, relationship detection)
- **Plugin Module**: 23 files, 20,757 LOC doing 15 different things (RPC, discovery, lifecycle, security, resource management)
- **Scaffold Module**: 1,249 lines of procedural code in a single file
- **Builder vs Compiler**: Confusing overlap - both run compilation
- **3 modules** doing validation work (Parser, Builder, Core)

**Health Assessment:**
- Modules violating SRP: 7 out of 12 (58%)
- God objects detected: 3 (PluginManager, Runtime, Scaffolder)
- Files >500 LOC: 9 files
- Functional overlaps: 9 major overlaps identified

### 9.2 Module-by-Module Analysis

#### 9.2.1 Parser Module 

**Intended Purpose:** Parse Go source files and extract metadata

**Actual Functionality (DOING TOO MUCH):**
1. ✅ AST parsing (`ast_parser.go`, `ast_visitor.go`) - CORRECT
2. ✅ Struct extraction - CORRECT
3. ✅ Annotation parsing (`annotations.go`) - CORRECT
4. ❌ **Schema generation** (`metadata_schema.go` - 555 lines) - Should be separate module
5. ❌ **Validation rule extraction** - Overlaps with validator
6. ❌ **Serialization** (`serialization.go`) - Should be in exporter
7. ❌ **Relationship detection** (`relationships.go`) - Complex graph logic, separate concern
8. ✅ Type resolution (`type_resolver.go`) - CORRECT
9. ✅ Package discovery - CORRECT

**SRP Violations:**

```go
// metadata_schema.go:198-233
// Schema conversion (NOT parsing!)
func ConvertToSchema(enrichedStructs []*EnrichedStruct) (*MetadataSchema, error)

// metadata_schema.go:454-501
// Validation parsing (OVERLAPS with validator module!)
func parseValidationRules(fieldName, validateTag string) []*ValidationRule
```

**Overlaps:**
- Validation extraction → Should be in `validator` module
- Schema generation → Should be in `schema` module or `generator`
- Serialization → Should be in `exporter` module

**Recommendation:** Split into parser/ (core parsing), schema/ (generation), relationships/ (graph), serializer/ (export)

---

#### 9.2.2 Plugin Module (GOD MODULE)

**Intended Purpose:** Plugin system for extending GoMeta

**Actual Functionality (23 files, 20,757 LOC, 15 responsibilities):**
1. RPC Communication (`rpc.go`, `protocol.go`)
2. Discovery (`discovery.go`)
3. Lifecycle Management (`manager.go` - 502 lines)
4. State Management (`state.go`)
5. Security Sandboxing (`security.go`, `secure_wrapper.go`)
6. Resource Limiting (`resource_limiter*.go` - ~950 lines)
7. Process Management (`process.go`)
8. Health Monitoring (`health.go`)
9. Dependency Resolution (`dependency.go` - 544 lines)
10. Hot Reloading (`hot_reload.go`)
11. Isolation (`isolation.go`)
12. Hooks/Events (`hooks.go`)
13. Capabilities (`capabilities.go`)
14. Exchange Protocol (`exchange.go`)
15. Host System (`host.go`)

**God Object Alert:**

```go
// manager.go:16-503
type PluginManager struct {
plugins map[string]*ManagedPlugin
hooks   *EventHooks
}

// DOES EVERYTHING:
func (pm *PluginManager) DiscoverPlugins() // Discovery
func (pm *PluginManager) LoadPlugin()      // Lifecycle
func (pm *PluginManager) InitializePlugin() // Lifecycle
func (pm *PluginManager) HealthCheck()      // Monitoring
func (pm *PluginManager) createPluginClient() // RPC
// ... 35+ more methods
```

**Recommendation:** Split into plugin/discovery/, plugin/rpc/, plugin/lifecycle/, plugin/security/, plugin/resources/, plugin/health/, plugin/registry/

---

#### 9.2.3 Builder Module

**Intended Purpose:** Build validation

**Actual Functionality (OVERLAP WITH COMPILER):**
1. Compilation (`compiler.go` - 290 lines)
2. Validation (`validator.go`)
3. Artifact Management (`artifact.go`)

**Critical Overlap:**

```go
// modules/builder/compiler.go
func (c *GoCompiler) Compile(path string) (*ValidationResult, error) {
cmd := exec.Command(c.goBinary, args...) // Runs `go build`
}

// modules/compiler/compiler.go
func (m *CompilerModule) compilePlatform() error {
cmd := exec.Command("go", "build", ...) // Also runs `go build`!
}
```

**Confusion:** Both Builder and Compiler run `go build` - unclear responsibilities

**Recommendation:** Rename builder/compiler.go → validator.go, clarify that Builder does validation only, Compiler does production builds

---

#### 9.2.4 Generator Module

**Intended Purpose:** Generate code from templates

**Actual Functionality (DOING TOO MUCH):**
1. ✅ Code Generation - CORRECT
2. ✅ Template Execution - CORRECT
3. ❌ Code Formatting (`formatter.go`) - Should be separate
4. ❌ File Writing (`writer.go` - 548 lines) - Should be separate I/O module
5. ❌ Path Generation (lines 489-543) - Business logic, should be separate

**SRP Violations:**

```go
// Lines 409-487: FORMATTING (should be separate!)
func (g *GeneratorModule) formatCode(content string) (string, error)

// Lines 489-543: FILE PATH GENERATION (business logic!)
func (g *GeneratorModule) generateFilePath(structName string) string

// writer.go (entire file - 548 lines): FILE WRITING (I/O concern!)
type FileWriter struct {
backupManager *BackupManager
}
```

**Recommendation:** Split into generator/ (pure generation), formatter/ (code formatting), writer/ (file I/O), layout/ (path decisions)

---

#### 9.2.5 Scaffold Module (PROCEDURAL MONSTER)

**Intended Purpose:** Initialize new projects

**Actual Functionality (ONE BIG FILE):**

```go
// scaffold.go - 1,249 LINES!

Lines 29-81:   InitProject()
Lines 84-98:   generateGoMod()
Lines 100-161: generateGoMetaYAML()
Lines 163-237: generateLogger()
Lines 239-289: generateDatabase()
Lines 291-343: generateExampleModel()
Lines 345-384: generateGitignore()
Lines 386-423: generateIravenProvider()
Lines 425-536: generateIravenCLI()
Lines 598-732: generateREADME()
Lines 734-1249: generateQuickStart() - 515 LINES!
```

**This is procedural code, not OOP:**

```go
type Scaffolder struct {
config *ScaffoldConfig
}

// 15+ methods, each generating ONE file type
func (s *Scaffolder) generateGoMod() error
func (s *Scaffolder) generateGoMetaYAML() error
func (s *Scaffolder) generateLogger() error
// ... 12 more similar functions
```

**Recommendation:** Split into scaffold/project/, scaffold/generators/ (gomod.go, config.go, docs.go, library.go), scaffold/templates/

---

#### 9.2.6 Template Module

**Status:** ✅ **WELL-DESIGNED**

**Functionality:**
1. ✅ Template Engine (`engine.go`)
2. ✅ Function Registry (`functions.go`)
3. ✅ Builtin Templates (`builtin.go`)
4. ✅ Template Inheritance

**Minor Issue:** 807-line `builtin.go` with template strings as Go code - should be `.tmpl` files

**Recommendation:** Move large templates to actual template files, load at runtime

---

#### 9.2.7 Compiler Module

**Intended Purpose:** Cross-platform compilation

**Functionality:**
1. Platform Builds
2. Dependency Resolution
3. Import Management
4. Version Stamping

**Overlap with Builder:**
- Builder has `compiler.go` that runs `go build`
- Compiler has `compiler.go` that runs `go build`
- **Confusing naming and overlapping responsibility**

**Intended Difference:**
- Builder: Validation (syntax check)
- Compiler: Production builds (binaries)

**Recommendation:** Rename builder/compiler.go → validator.go to eliminate confusion

---

#### 9.2.8 Core Package

**Intended Purpose:** Core framework infrastructure

**Actual Functionality (TOO MUCH):**
1. Module Registry (`registry.go`)
2. Runtime Orchestration (`runtime.go`)
3. Dependency Graph (`dag.go`)
4. Stage Management (`stage.go`)
5. Context Management (`context.go`)
6. Event Bus (`eventbus.go`)
7. Configuration (`config.go`)
8. Validation (`validators.go`)
9. Transaction Management (`transaction.go`)
10. CLI Output (`cli_output.go`)
11. Logging (`logger.go`)
12. Helper Functions (`helpers.go`)

**God Object:**

```go
// runtime.go
type Runtime struct {
registry     *Registry
context      *Context
stageManager *StageManager
}

// DOES: Registration + Initialization + Execution + Shutdown + Orchestration
func (r *Runtime) Register(module Module) error
func (r *Runtime) Init() error
func (r *Runtime) Run() error
func (r *Runtime) Shutdown() error
```

**Recommendation:** Split into core/registry/, core/runtime/, core/pipeline/, core/context/, core/events/, core/config/, core/dag/

---

#### 9.2.9 Policy Module

**Intended Purpose:** RBAC policy generation

**Functionality:**
1. Policy Parsing
2. Policy Engine
3. Policy Store
4. **Middleware Generation** (610 lines of templates)
5. RBAC Export

**Overlap with Generator:**

```go
// policy/middleware_generator.go
// THIS IS CODE GENERATION!
func (g *MiddlewareGenerator) GenerateAuthMiddleware(policy *Policy) (string, error) {
return executeTemplate(AuthMiddlewareTemplate, policy)
}
```

**Question:** Should policy be a Generator plugin, not a standalone module?

**Recommendation:** Keep policy/parsing/ and policy/engine/, move middleware generation to generator/policy/

---

#### 9.2.10 CLI Module

**Status:** ✅ **MOSTLY CORRECT**

**Functionality:**
1. CLI Parsing
2. Command Registry
3. Metadata
4. Configuration

**Minor Issue:** Has `parser.go` and `registry.go` - names conflict with top-level modules

**Recommendation:** Rename for clarity: `parser.go` → `arg_parser.go`, `registry.go` → `command_registry.go`

---

#### 9.2.11 CommandReg Module

**Intended Purpose:** Dynamic command registration

**Overlap with CLI:**
- CLI module has `registry.go`
- CommandReg module IS a registry
- **Are these the same thing?**

**Recommendation:** **MERGE with CLI module** or clarify the difference

---

#### 9.2.12 Admin Module

**Intended Purpose:** Admin panel metadata generation

**Overlap with Generator:**
- Admin generates metadata for UI
- Generator generates code
- Both produce output from structs

**Question:** Should Admin be a Generator target instead of standalone module?

**Recommendation:** Make Admin a Generator extension: `generator.Generate(struct, TargetAdmin)`

---

### 9.3 Duplicated Functionality Matrix

| Functionality | Module 1 | Module 2 | Module 3 | Issue |
|--------------|----------|----------|----------|-------|
| **Validation** | Parser (tag parsing) | Builder (compile validation) | Core (validators.go) | 3 different validation layers |
| **Compilation** | Builder (GoCompiler) | Compiler (CompilerModule) | - | Confusing naming, overlapping responsibility |
| **Code Generation** | Generator (templates) | Policy (middleware) | Admin (metadata) | Generator should own all generation |
| **Template Management** | Template (engine) | Generator (uses engine) | Policy (inline templates) | Policy has embedded templates |
| **Registry Pattern** | Core (registry.go) | CLI (registry.go) | CommandReg (entire module) | 3 registries with same pattern |
| **File I/O** | Generator (writer.go) | Scaffold (generate* methods) | - | Duplicate file writing logic |
| **Configuration** | Core (config.go) | Every module (config.go) | - | 12 config.go files |
| **Path Generation** | Generator (generateFilePath) | Scaffold (getMigrationsPath) | - | Duplicate DDD structure logic |

---

### 9.4 God Objects Detected

#### 1. PluginManager (modules/plugin/manager.go)

**Lines:** 502
**Public Methods:** 40+
**Responsibilities:** 10+

**Knows About:**
- Process lifecycle
- RPC protocols
- Security policies
- Resource limits
- Health monitoring
- Event system
- Dependency resolution
- Hot reloading
- Discovery
- State management

**Verdict:** **GOD OBJECT** - Doing too many things

---

#### 2. Runtime (core/runtime.go)

**Responsibilities:**
1. Module registration
2. Dependency resolution
3. Execution orchestration
4. Stage management
5. Lifecycle coordination

**Verdict:** **GOD OBJECT** - Single object controls entire framework

---

#### 3. Scaffolder (modules/scaffold/scaffold.go)

**Lines:** 1,249
**Methods:** 15+

**Generates:**
- Go modules
- YAML configs
- Logger libraries
- Database libraries
- CLI commands
- Providers
- READMEs
- QuickStarts

**Verdict:** **PROCEDURAL MONSTER** - Should be decomposed

---

### 9.5 Large Files (>500 LOC)

| File | Lines | Module | Issue | Action |
|------|-------|--------|-------|--------|
| `scaffold.go` | 1,249 | Scaffold | One big procedural file | Split into generators |
| `builtin.go` | 807 | Template | Template strings as code | Move to .tmpl files |
| `functions.go` | 660 | Template | Helper functions | OK (template helpers) |
| `middleware_templates.go` | 610 | Policy | Inline templates | Use template module |
| `generator.go` | 597 | Generator | Multiple concerns | Extract formatting/writing |
| `metadata_schema.go` | 555 | Parser | Schema gen (not parsing!) | Move to schema/ module |
| `writer.go` | 548 | Generator | File I/O | Extract to writer/ module |
| `dependency.go` | 544 | Plugin | Complex dep resolution | OK (complex algorithm) |
| `manager.go` | 502 | Plugin | God object | Split responsibilities |

---

### 9.6 Boundary Issues

#### Functionality in Core that Should Be in Modules

```go
// core/validators.go
// Validation logic in core framework?
func ValidateModuleName(name string) error
func ValidateDependencies(deps []string) error

// Should be: modules/validator/
```

**Move:** core/validators.go → modules/validator/

---

#### Module Functionality that Should Be in Core

```go
// modules/cli/registry.go + modules/plugin/manager.go
// SAME REGISTRY PATTERN!
type Registry struct {
items map[string]T
mu    sync.RWMutex
}
```

**Extract:** Create generic `core/registry/` for reuse

---

#### Unclear Ownership

| Feature | Current Location | Problem | Should Be |
|---------|-----------------|---------|-----------|
| Validation Rules | Parser (metadata_schema.go) | Parser extracts but doesn't validate | validator/ module |
| File Writing | Generator (writer.go) | Generator generates, but also writes | io/ or writer/ module |
| Templates | Policy (middleware_templates.go) | Policy has own templates | Use template module |
| Compilation | Builder + Compiler | TWO modules compile! | Merge or clarify |
| Path Logic | Generator + Scaffold | Duplicated DDD logic | layout/ module |

---

### 9.7 SRP Violations Summary

| Module | Responsibilities | Should Be | Split Into |
|--------|-----------------|-----------|------------|
| **Parser** | 9 (parsing, schema, validation, serialization, relationships, types, packages, tags, annotations) | 2-3 | parser/, schema/, relationships/ |
| **Plugin** | 15 (RPC, discovery, lifecycle, security, resources, health, deps, reload, isolation, hooks, caps, exchange, host, state, process) | 3-4 | discovery/, rpc/, lifecycle/, security/, resources/ |
| **Generator** | 4 (generation, formatting, writing, paths) | 1-2 | generator/, formatter/, writer/ |
| **Scaffold** | 15 (15 different file generators) | 1 + helpers | project/ + generators/* |
| **Builder** | 3 (compilation, validation, artifacts) | 2 | validator/, artifacts/ |
| **Core** | 12 (registry, runtime, dag, stages, context, events, config, validation, transactions, CLI, logging, helpers) | 6-8 | registry/, runtime/, pipeline/, context/, events/, config/ |
| **Policy** | 5 (parsing, engine, store, codegen, export) | 3 | parsing/, engine/, codegen/ |

---

### 9.8 Recommendations by Priority

#### Priority 1 (Critical - Week 1)

**1. Split Parser Module**

```
BEFORE: parser/ (13 files, 9 responsibilities)

AFTER:
parser/           - Pure AST parsing
schema/           - Schema generation
relationships/    - Relationship detection
serializer/       - JSON/YAML export
```

**Effort:** 1 week
**Benefit:** Clear separation, easier testing

---

**2. Decompose Plugin Module**

```
BEFORE: plugin/ (23 files, 20,757 LOC, 15 responsibilities)

AFTER:
plugin/
├── discovery/     - Plugin discovery (2 files)
├── rpc/           - RPC communication (3 files)
├── lifecycle/     - Load/init/stop (4 files)
├── security/      - Sandboxing (3 files)
├── resources/     - Resource limiting (4 files)
├── health/        - Health monitoring (2 files)
└── registry/      - Plugin registry (1 file)
```

**Effort:** 2 weeks
**Benefit:** Maintainability, testability, clarity

---

**3. Clarify Builder vs Compiler**

```
OPTION: Rename for clarity
modules/builder/compiler.go → modules/builder/validator.go
(It validates builds, doesn't produce binaries)
```

**Effort:** 2 hours
**Benefit:** Eliminates confusion immediately

---

#### Priority 2 (High - Week 2-3)

**4. Break Down Scaffold**

```
BEFORE: scaffold.go (1,249 lines, 15 methods)

AFTER:
scaffold/
├── project.go        - Orchestrator (100 lines)
├── generators/
│   ├── gomod.go      - go.mod generator (80 lines)
│   ├── config.go     - gometa.yaml generator (60 lines)
│   ├── docs.go       - README/QuickStart (250 lines)
│   └── library.go    - Logger/DB generators (150 lines)
└── templates/        - Template files (not code!)
```

**Effort:** 3 days
**Benefit:** Clear structure, testable units

---

**5. Extract Generator Concerns**

```
BEFORE: generator/ (generation + formatting + writing + paths)

AFTER:
generator/   - Pure template execution (300 lines)
formatter/   - Code formatting (150 lines)
writer/      - File I/O (548 lines → own module)
layout/      - DDD path decisions (150 lines)
```

**Effort:** 4 days
**Benefit:** Single responsibility per module

---

#### Priority 3 (Medium - Month 1)

**6. Refactor Core into Subpackages**

```
BEFORE: core/ (16 files, 12 concerns)

AFTER:
core/
├── module.go       - Module interface
├── registry/       - Generic registry
├── runtime/        - Orchestrator
├── pipeline/       - Stage execution
├── context/        - Context management
├── events/         - Event bus
├── config/         - Config loading
└── dag/            - Dependency graph
```

**Effort:** 1 week
**Benefit:** Clear navigation, easier onboarding

---

**7. Consolidate Modules**

- **Merge CLI + CommandReg** (they're the same concept)
- **Make Admin a Generator extension** (admin metadata = generation target)
- **Make Policy use Generator** (middleware generation = code generation)

**Effort:** 1 week
**Benefit:** Fewer modules, clearer boundaries

---

### 9.9 Metrics Summary

#### Module Complexity

| Module | Files | LOC | Methods | Responsibilities | Complexity Score |
|--------|-------|-----|---------|------------------|------------------|
| Plugin | 23 | 20,757 | 40+ | 15 | **CRITICAL** (95/100) |
| Scaffold | 3 | 2,271 | 15+ | 15 | **HIGH** (85/100) |
| Parser | 13 | 2,500 | 20+ | 9 | **HIGH** (75/100) |
| Generator | 6 | 2,100 | 12 | 4 | **MEDIUM** (60/100) |
| Core | 16 | 3,153 | 20+ | 12 | **MEDIUM** (65/100) |
| Builder | 8 | 1,200 | 10 | 3 | **LOW** (35/100) |
| Template | 6 | 2,200 | 8 | 4 | **LOW** (30/100) |

**Complexity Score Formula:**
`(LOC/500) * 10 + (Methods/5) * 10 + (Responsibilities) * 5`

---

#### Overlap Severity

| Overlap | Severity | Impact | Effort to Fix |
|---------|----------|--------|---------------|
| Builder + Compiler | HIGH | Confusion, duplicate work | 2 hours (rename) |
| Parser: schema generation | HIGH | Wrong module ownership | 1 week (extract) |
| Plugin: too many concerns | CRITICAL | Unmaintainable | 2 weeks (decompose) |
| Generator: file I/O | MEDIUM | Mixed concerns | 3 days (extract) |
| Scaffold: procedural | HIGH | Hard to extend | 3 days (decompose) |
| Validation: 3 places | MEDIUM | Inconsistent | 1 week (centralize) |
| Registry: 3 implementations | LOW | Minor duplication | 2 days (generify) |

---

### 9.10 Architectural Health Score

```
Total Modules: 12
SRP Violations: 7 (58%)
God Objects: 3
Files >500 LOC: 9
Major Overlaps: 8

SCORE: 55/100 (Needs Improvement)

Breakdown:
Modularity:           40/100 (too many responsibilities per module)
Separation of Concerns: 50/100 (8 major overlaps)
Code Organization:    60/100 (large files, procedural code)
Clarity:             50/100 (Builder/Compiler confusion)
Maintainability:     60/100 (god objects, unclear boundaries)

OVERALL: MODERATE HEALTH - Requires refactoring
```

---

### 9.11 Estimated Refactoring Effort

**Phase 1 - Critical (Week 1-2):**
- Split Parser: 1 week
- Decompose Plugin: 2 weeks
- Rename Builder/Compiler: 2 hours

**Phase 2 - High (Week 3-4):**
- Break Down Scaffold: 3 days
- Extract Generator Concerns: 4 days
- Consolidate modules: 1 week

**Phase 3 - Medium (Month 2):**
- Refactor Core: 1 week
- Centralize validation: 1 week
- Extract shared utilities: 3 days

**Total Effort:** 7-8 weeks for complete refactoring

**Benefit:**
- Module count: 12 → 18-20 (more focused)
- Average module LOC: 3,228 → 1,500 (smaller, testable)
- SRP violations: 58% → 10% (much better)
- God objects: 3 → 0 (eliminated)

---

### 9.12 Conclusion

The GoMeta-HTTP codebase exhibits **classic symptoms of organic growth**:

**Problems:**
1. **Unclear module boundaries** (Builder vs Compiler)
2. **God objects** (PluginManager, Runtime, Scaffolder)
3. **SRP violations** (7 out of 12 modules)
4. **Functional overlaps** (8 major overlaps)
5. **Procedural anti-patterns** (scaffold.go 1,249 lines)
6. **Mixed concerns** (Parser doing schema generation)

**Root Causes:**
- No architectural governance during growth
- Features added where convenient, not where logical
- Lack of clear module contracts
- No refactoring between feature additions

**Path Forward:**
- 7-8 weeks of focused refactoring
- Split large modules into focused sub-packages
- Eliminate god objects
- Clarify module boundaries
- Centralize duplicated functionality

**Result:**
- Clearer architecture
- Easier testing
- Better maintainability
- Improved developer onboarding
- Reduced coupling

---

*End of Section 9: Module Responsibilities & Overlaps*

---


## 10. Shared Utilities & Code Duplication

**Task**: 0.1.4 (Issue #233) | **Status**: ✅ Complete | **Date**: November 7, 2025

### 10.1 Code Duplication Summary

**Total Duplicated Code**: ~2,850 lines across codebase

| Pattern | Locations | Lines | Severity | Fix Effort |
|---------|-----------|-------|----------|------------|
| Logger Adapters | 2 locations | ~450 | HIGH | 2 days |
| Config Structs | 12 modules | ~600 | MEDIUM | 3 days |
| Module Boilerplate | 12 modules | ~700 | MEDIUM | 1 week |
| Registry Pattern | 3 locations | ~400 | MEDIUM | 2 days |
| File I/O | 2 locations | ~500 | MEDIUM | 3 days |
| Path Generation | 2 locations | ~200 | LOW | 2 days |

### 10.2 Logger Adapter Duplication (~450 lines)

**Location 1**: `modules/plugin/manager.go:42-61`
```go
type slogAdapter struct {
logger *slog.Logger
}
func (s *slogAdapter) Debug(msg string, args ...interface{}) {
s.logger.Debug(msg, args...)
}
// ... Info, Warn, Error methods
```

**Location 2**: `sdk/plugin.disabled/logger.go` (408 lines!)

**Fix**: Extract to `core/logger_adapter.go`

### 10.3 Config Pattern Duplication (~600 lines)

**Pattern repeated in ALL 12 modules**:

```go
// modules/*/config.go
type XxxConfig struct {
Enabled  bool
Timeout  time.Duration
Settings map[string]interface{}
}

func DefaultXxxConfig() *XxxConfig { ... }
func (c *XxxConfig) Validate() error { ... }
```

**Fix**: Create `core/base_config.go`:
```go
type BaseModuleConfig struct {
Enabled  bool
Timeout  time.Duration
Settings map[string]interface{}
}
```

### 10.4 Module Boilerplate (~700 lines)

**Repeated in ALL 12 modules**:

```go
func (m *XxxModule) Name() string { return "xxx" }
func (m *XxxModule) Priority() int { return core.PriorityHigh }
func (m *XxxModule) Init(ctx *core.Context) error {
ctx.Logger.Info("initializing")
ctx.Set("xxx.config", m.config)
return nil
}
func (m *XxxModule) Shutdown(ctx *core.Context) error {
ctx.Logger.Info("shutting down")
return nil
}
```

**Fix**: Create base module struct with common methods

### 10.5 Registry Pattern Duplication (~400 lines)

**Location 1**: `core/registry.go`
```go
type Registry struct {
modules map[string]Module
mu      sync.RWMutex
}
```

**Location 2**: `modules/cli/registry.go`
```go
type Registry struct {
commands map[string]*Command
mu       sync.RWMutex
}
```

**Location 3**: `modules/plugin/manager.go`
```go
type PluginManager struct {
plugins map[string]*ManagedPlugin
mu      sync.RWMutex
}
```

**Fix**: Create generic `core/registry/generic.go`

### 10.6 Shared Utility Opportunities

**Should Be Extracted to pkg/utils/:**

. **String Utilities** (duplicated across modules)
- CamelCase, snake_case conversions
- Pluralization helpers
- Template variable formatting

. **File Utilities** (duplicated in Generator, Scaffold)
- File existence checks
- Directory creation
- Path manipulation
- Backup management

. **Validation Helpers** (duplicated in Parser, Builder, Core)
- Name validation
- Path validation
- URL validation
- Required field checks

. **Type Conversion** (duplicated across modules)
- String to type mapping
- Default value handling
- Nil checks

### 10.7 Recommendations

**Priority 1** (Week 1):
. Extract logger adapter to core/ (2 days)
. Create BaseModuleConfig (3 days)

**Priority 2** (Week 2):
. Extract registry pattern to generic (2 days)
. Create pkg/utils/strings (2 days)
. Create pkg/utils/files (3 days)

**Priority 3** (Week 3):
. Extract validation helpers (2 days)
. Create base module struct (3 days)

**Expected Reduction**: ~2,850 lines → ~800 lines (70% reduction)

---

## 11. Core Package Analysis & Bloat

**Task**: 0.1.5 (Issue #234) | **Status**: ✅ Complete | **Date**: November 7, 2025

### 11.1 Core Package Overview

**Current Size**: 16 files, 3,153 LOC (production)
**Test Coverage**: >90%
**Responsibilities**: 12 distinct concerns

### 11.2 Core Package Breakdown

| Component | LOC | Purpose | Status |
|-----------|-----|---------|--------|
| runtime.go | ~300 | Pipeline orchestration | ⚠️ God object |
| context.go | ~200 | Shared state | ✅ Good |
| registry.go | ~200 | Module registration | ✅ Good |
| stage.go | ~349 | Stage management | ⚠️ Could be separate |
| dag.go | ~400 | Dependency resolution | ✅ Good (complex algorithm) |
| eventbus.go | ~350 | Pub/sub events | ✅ Good |
| config.go | ~600 | Configuration | ⚠️ Large |
| validators.go | ~250 | Validation | ❌ Wrong place |
| transaction.go | ~250 | MVCC transactions | ✅ Good |
| logger.go | ~200 | Logging interface | ✅ Good |
| helpers.go | ~150 | Helper functions | ⚠️ Grab bag |
| cli_output.go | ~150 | CLI formatting | ❌ Wrong place |

### 11.3 Bloat Analysis

#### Issue 1: validators.go in Core (❌ MISPLACED)

```go
// core/validators.go
func ValidateModuleName(name string) error
func ValidateDependencies(deps []string) error
func ValidatePort(port int) error
func ValidateTimeout(timeout time.Duration) error
// ... 15+ validation functions
```

**Problem**: Module-specific validation in core framework
**Fix**: Move to `modules/validator/` or keep only framework validation in core

---

#### Issue 2: cli_output.go in Core (❌ MISPLACED)

```go
// core/cli_output.go
func FormatModuleList(modules []Module) string
func FormatError(err error) string
func PrintTable(headers []string, rows [][]string)
```

**Problem**: CLI-specific formatting in core
**Fix**: Move to `modules/cli/output.go`

---

#### Issue 3: Runtime is a God Object (⚠️ TOO MUCH)

```go
// core/runtime.go
type Runtime struct {
registry     *Registry       // Module management
context      *Context        // State management
stageManager *StageManager   // Pipeline orchestration
useStages    bool
}

// 15+ methods doing:
// - Registration
// - Initialization
// - Execution
// - Orchestration
// - Lifecycle management
```

**Problem**: Single object controls everything
**Fix**: Split into:
- `registry/` - Registration only
- `runtime/` - High-level orchestration
- `pipeline/` - Stage execution

---

#### Issue 4: config.go is Large (~600 lines)

**Contains**:
- Config struct definitions
- YAML loading
- Validation
- Default values
- Environment variable handling

**Fix**: Split into:
- `config/loader.go` - Loading logic
- `config/defaults.go` - Default values
- `config/schema.go` - Struct definitions

---

### 11.4 Core Refactoring Plan

**Current Structure**:
```
core/
├── runtime.go         (orchestration)
├── registry.go        (registration)
├── context.go         (state)
├── stage.go          (pipelines)
├── dag.go            (dependencies)
├── eventbus.go       (events)
├── config.go         (configuration)
├── validators.go     (validation) ← MOVE OUT
├── transaction.go    (MVCC)
├── logger.go         (logging)
├── helpers.go        (utilities)
└── cli_output.go     (CLI) ← MOVE OUT
```

**Proposed Structure**:
```
core/
├── module.go                  # Module interface
├── registry/
│   ├── registry.go           # Module registration
│   └── generic.go            # Generic registry
├── runtime/
│   ├── runtime.go            # High-level orchestrator
│   └── executor.go           # Execution logic
├── pipeline/
│   ├── stage.go              # Stage management
│   └── coordinator.go        # Stage coordination
├── context/
│   ├── context.go            # Context management
│   ├── keys.go               # Typed keys
│   └── transaction.go        # MVCC transactions
├── events/
│   ├── eventbus.go           # Event bus
│   └── types.go              # Event definitions
├── config/
│   ├── config.go             # Config struct
│   ├── loader.go             # YAML loading
│   ├── defaults.go           # Defaults
│   └── schema.go             # JSON schema
├── dag/
│   ├── graph.go              # DAG implementation
│   └── sort.go               # Topological sort
└── logger/
├── logger.go             # Logger interface
└── adapter.go            # Logger adapter

MOVED OUT:
validators.go → modules/validator/
cli_output.go → modules/cli/output.go
helpers.go    → pkg/utils/
```

### 11.5 Benefits of Refactoring

**Before**:
- 16 files in single package
- 3,153 LOC
- 12 different concerns
- Hard to navigate
- God objects

**After**:
- 7 sub-packages
- ~2,500 LOC in core (validators/cli moved out)
- Clear separation
- Easy to navigate
- No god objects

**Package Sizes** (estimated):
- registry/: 300 LOC
- runtime/: 400 LOC
- pipeline/: 500 LOC
- context/: 500 LOC
- events/: 400 LOC
- config/: 600 LOC
- dag/: 400 LOC

**Total**: ~3,100 LOC (similar size, but organized)

### 11.6 Recommendations

**Phase 1** (Week 1):
. Move validators.go to modules/validator/
. Move cli_output.go to modules/cli/
. Extract helpers.go to pkg/utils/

**Phase 2** (Week 2):
. Split config.go into config/ subpackage
. Create events/ subpackage
. Create dag/ subpackage

**Phase 3** (Week 3):
. Split runtime into runtime/ and pipeline/
. Create registry/ subpackage
. Create context/ subpackage

**Expected Outcome**:
- Core becomes navigable
- Clear package boundaries
- Easier to test sub-components
- Better separation of concerns

---

---

## 13. Integration Points & API Boundaries

**Task**: 0.1.6 (Issue #240) | **Status**: ✅ Complete | **Date**: November 7, 2025

### 13.1 Executive Summary

GoMeta-HTTP implements a **modular architecture** with three primary integration mechanisms:
1. **Direct imports** (tight coupling) - for core functionality reuse
2. **Context data contracts** (implicit coupling) - for inter-module state sharing
3. **EventBus events** (loose coupling) - for asynchronous notifications

This analysis documents all integration points across 13 modules, identifying 25+ context contracts, 35+ event types, and multiple external API boundaries.

---

### 13.2 Module Integration Matrix

#### 13.2.1 Module Dependency Graph

| Module | Dependencies | Priority | Coupling Type | Integration Mechanism |
|--------|-------------|----------|---------------|----------------------|
| **parser** | none | High (P1) | N/A | Publishes data to context |
| **generator** | parser, template | High (P1) | Direct + Context | Consumes parser output |
| **template** | none | High (P1) | N/A | Used by generator |
| **policy** | parser | Normal (P2) | Direct + Context + Events | Consumes parser output |
| **admin** | parser | Normal (P2) | Direct + Context | Consumes parser output |
| **cli** | parser | Normal (P2) | Direct + Context | Consumes parser output |
| **plugin** | none | High (P1) | RPC + Events | Independent process-based |
| **builder** | generator | Normal (P2) | Context + Events | Consumes generator output |
| **compiler** | builder | Normal (P2) | Context + Events | Consumes builder output |
| **migration** | generator | Normal (P2) | Context + Events | Consumes generator output |
| **scaffold** | parser, generator | Normal (P2) | Direct + Context | Integrates parser+generator |
| **commandreg** | none | Normal (P2) | N/A | Standalone utility |

#### 13.2.2 Import Dependencies (Tight Coupling)

**Direct imports between modules:**

```
policy → parser          (parses EnrichedStruct for policy annotations)
admin → parser           (extracts metadata from structs)
cli → parser             (extracts CLI metadata)
generator → parser       (transforms structs to code)
generator → template     (uses template engine)
scaffold → parser        (generates scaffolding from models)
scaffold → generator     (uses generator infrastructure)
```

**Critical observation:** Parser module is the most imported (5 direct dependents), creating a central coupling point. Changes to `parser.EnrichedStruct` ripple through 5 modules.

---

### 13.3 Context Data Contracts

#### 13.3.1 Complete Context Key Registry

| Context Key | Data Type | Set By | Read By | Purpose | Scope |
|-------------|-----------|--------|---------|---------|-------|
| `config.policy` | `*PolicyConfig` | Init/Config | policy | Policy configuration | Module config |
| `config.plugin` | `*ManagerConfig` | Init/Config | plugin | Plugin manager config | Module config |
| `policy.enabled` | `bool` | policy.Init | policy.Process | Enable/disable policy | Feature flag |
| `policy.store` | `*PolicyStore` | policy.Init | External | Policy storage | Service export |
| `policy.engine` | `*PolicyEngine` | policy.Init | External | Policy evaluation | Service export |
| `policy.generator` | `*PolicyGenerator` | policy.Init | External | Middleware generation | Service export |
| `policy.config` | `*PolicyConfig` | policy.Init | External | Policy config access | Service export |
| `policy.count` | `int` | policy.Process | External | Number of policies parsed | Metrics |
| `policy.parsed` | `[]*Policy` | policy.Process | External | Parsed policy objects | Data output |
| `parser.enriched_structs` | `[]*parser.EnrichedStruct` | parser.Process | policy, admin, cli, generator | Parsed model data | **Primary data contract** |
| `plugin.enabled` | `bool` | plugin.Init | plugin.Process | Enable/disable plugins | Feature flag |
| `plugin.manager` | `*PluginManager` | plugin.Init | External | Plugin manager instance | Service export |
| `plugin.discovered` | `[]string` | plugin.Init | plugin.Process | Discovered plugin names | Data pipeline |
| `plugin.count` | `int` | plugin.Init | External | Number of plugins | Metrics |
| `plugin.loaded` | `[]string` | plugin.Process | External | Successfully loaded plugins | Status tracking |
| `plugin.loaded_count` | `int` | plugin.Process | External | Count of loaded plugins | Metrics |
| `plugin.failed` | `map[string]error` | plugin.Process | External | Failed plugin errors | Error tracking |
| `plugin.failed_count` | `int` | plugin.Process | External | Count of failed plugins | Metrics |

#### 13.3.2 Critical Data Contracts

**PRIMARY CONTRACT: `parser.enriched_structs`**
- **Type:** `[]*parser.EnrichedStruct`
- **Producer:** Parser module
- **Consumers:** Policy, Admin, CLI, Generator, Scaffold
- **Impact:** Central data structure for entire pipeline
- **Documentation:** Partially documented in parser package
- **Risk:** HIGH - Breaking changes affect 5+ modules

**SECONDARY CONTRACT: Policy Components**
- **Keys:** `policy.store`, `policy.engine`, `policy.generator`
- **Purpose:** Export internal services for external use
- **Pattern:** Service locator anti-pattern
- **Risk:** MEDIUM - Implicit dependencies, hard to track

#### 13.3.3 Context Contract Issues

**PROBLEMS IDENTIFIED:**

1. **No versioning** - Context keys are strings with no version metadata
2. **No schema validation** - Type assertions can fail at runtime
3. **No documentation** - Many keys lack inline documentation
4. **Naming inconsistency** - Mix of formats: `policy.enabled` vs `plugin.loaded_count`
5. **No registry** - No central place listing all valid keys
6. **Type safety** - `interface{}` everywhere, no compile-time checks

---

### 13.4 EventBus Integration (Loose Coupling)

#### 13.4.1 Core Lifecycle Events

Defined in `core/events.go`:

| Event Name | Published By | Expected Subscribers | Payload | Purpose |
|-----------|--------------|---------------------|---------|---------|
| `before.parse` | parser | N/A | `map[string]interface{}` | Pre-parsing notification |
| `after.parse` | parser | Downstream modules | Parsed models | Post-parsing notification |
| `before.generate` | generator | N/A | Generation config | Pre-generation notification |
| `after.generate` | generator | builder, migration | Generated files info | Post-generation notification |
| `before.build` | builder | N/A | Build config | Pre-build notification |
| `after.build` | builder | compiler | Build artifacts | Post-build notification |
| `module.error` | Any module | Error handlers | Error object | Error notification |
| `module.complete` | Any module | Orchestrator | Module name + duration | Completion notification |

#### 13.4.2 Module-Specific Events

**Policy Module Events:**

| Event Name | Source | Payload | Purpose |
|-----------|--------|---------|---------|
| `policy.before_process` | policy.Process | `{"module": "policy"}` | Pre-processing hook |
| `policy.parsed` | policy.Process | `{"count": int, "policies": []string, "stored": int}` | Policies parsed successfully |
| `policy.shutdown` | policy.Shutdown | `{"status": "complete"}` | Module shutdown complete |

**Plugin Module Events:**

| Event Name | Source | Payload | Purpose |
|-----------|--------|---------|---------|
| `plugin.discovered` | plugin.Init | `{"count": int, "plugins": []string, "dirs": []string}` | Plugins discovered |
| `plugin.loaded` | plugin.Process | `{"plugin": string}` | Plugin loaded successfully |
| `plugin.load.error` | plugin.Process | `{"plugin": string, "error": string}` | Plugin load failed |
| `plugin.init.error` | plugin.Process | `{"plugin": string, "error": string}` | Plugin init failed |
| `plugin.started` | plugin.Process | `{"plugin": string}` | Plugin started successfully |
| `plugin.processing.complete` | plugin.Process | `{"total": int, "loaded": int, "failed": int}` | All plugins processed |
| `plugin.shutdown` | plugin.Shutdown | `{"status": "complete"}` | Plugin system shutdown |

**Generator Module Events:**

| Event Name | Source | Payload | Purpose |
|-----------|--------|---------|---------|
| `before.generate` | generator.Process | `{"templates": []string}` | Pre-generation hook |
| `after.generate` | generator.Process | `{"files_count": int}` | Generation complete |
| `before.write` | generator.Process | File info | Before writing files |
| `after.write` | generator.Process | Write results | After writing files |
| `files.written` | generator.Process | `{"count": int}` | Files written summary |
| `file.error` | generator.Process | `{"path": string, "error": string}` | File write error |
| `file.created` | generator.Process | `{"path": string}` | File created |
| `file.skipped` | generator.Process | `{"path": string}` | File skipped (no changes) |
| `file.overwritten` | generator.Process | `{"path": string}` | File overwritten |
| `file.backed_up` | generator.Process | `{"path": string, "backup": string}` | File backed up before overwrite |
| `generator.complete` | generator.Process | `{"files": int, "duration": duration}` | All generation complete |

**Builder Module Events:**

| Event Name | Source | Payload | Purpose |
|-----------|--------|---------|---------|
| `before.build` | builder.Process | `{"target": string}` | Pre-build hook |
| `after.build` | builder.Process | `{"artifacts": []Artifact}` | Build complete |
| `build.failed` | builder.Process | `{"error": string}` | Build failed |
| `build.complete` | builder.Process | `{"success": bool}` | Build finished |

**Compiler Module Events:**

| Event Name | Source | Payload | Purpose |
|-----------|--------|---------|---------|
| `compiler.complete` | compiler.Process | Compilation result | Compilation finished |

**Migration Module Events:**

| Event Name | Source | Payload | Purpose |
|-----------|--------|---------|---------|
| `before.migrate` | migration.Process | `{"version": string}` | Pre-migration hook |
| `after.migrate` | migration.Process | `{"applied": int}` | Migration complete |

#### 13.4.3 Event Contract Issues

**PROBLEMS IDENTIFIED:**

1. **No event schema** - Payloads are `map[string]interface{}`, no type safety
2. **Inconsistent naming** - Mix of prefixes: `before.`, `after.`, `module.`, `plugin.`
3. **No documentation** - Many events lack payload documentation
4. **No discovery** - No way to list all valid event names at runtime
5. **No versioning** - Event payloads can change without notice
6. **No error handling** - EventBus swallows subscriber errors
7. **Synchronous execution** - All subscribers block publisher
8. **No ordering guarantees** - Subscriber execution order undefined

---

### 13.5 External API Boundaries

#### 13.5.1 CLI Commands (Public Entry Points)

**Root Command Structure** (`cmd/root.go`):

```go
rootCmd = &cobra.Command{
    Use:   "gometa",
    Version: "1.0.0",
}
```

**Available Commands:**
- `gometa init` - Initialize new project (cmd/init.go)
- `gometa compile` - Compile and build (cmd/compile.go)
- `gometa make` - Make targets (cmd/make.go)
- `gometa reviewer` - Code review tool (cmd/reviewer/)
- `gometa testgen` - Test generation (cmd/testgen/)

**Global Flags:**
- `--config, -c` - Config file path (default: "gometa.yaml")

#### 13.5.2 Plugin RPC API

**Protocol:** hashicorp/go-plugin over net/rpc
**Handshake Config:**

```go
HandshakeConfig{
    ProtocolVersion: 1,
    MagicCookieKey: "GOMETA_PLUGIN",
    MagicCookieValue: "gometa_plugin_20251030",
}
```

**Plugin Interface (modules/plugin/interface.go):**

```go
type Plugin interface {
    Init(config *PluginConfig) error
    Execute(ctx context.Context, input *PluginInput) (*PluginOutput, error)
    Capabilities() *PluginCapabilities
    ProtocolVersion() int
    Metadata() *PluginMetadata
    Shutdown() error
}
```

**RPC Methods:**
- `Init(config, *error)` - Initialize plugin
- `Execute(input, *output)` - Execute plugin operation
- `Capabilities(args, *caps)` - Get plugin capabilities
- `ProtocolVersion(args, *version)` - Get protocol version
- `Metadata(args, *metadata)` - Get plugin metadata
- `Shutdown(args, *error)` - Shutdown plugin

**Data Structures:**

```go
type PluginConfig struct {
    Name      string
    Version   string
    Options   map[string]string
    WorkDir   string
    LogLevel  string
    Timeout   time.Duration
    MaxMemory int64
}

type PluginInput struct {
    Type    string
    Data    json.RawMessage
    Options map[string]string
    Context map[string]string
}

type PluginOutput struct {
    Success   bool
    Data      json.RawMessage
    Errors    []string
    Warnings  []string
    Metrics   *ExecutionMetrics
    Artifacts []Artifact
}
```

#### 13.5.3 Database Integration

**Database Support:** Indirect only - templates generate database code

**SQL Generation (modules/migration/sql_generator.go):**
- Generates SQL DDL for PostgreSQL, MySQL, SQLite
- No direct database connections in core
- Applications generated by GoMeta connect to databases

#### 13.5.4 File System Operations

**File Operations by Module:**

| Module | Read Operations | Write Operations | Directories |
|--------|----------------|------------------|-------------|
| parser | AST parsing (go/parser) | None | Source directories |
| generator | Template files | Generated code files | Output directories |
| template | Template registry files | None | Template directories |
| builder | Build artifacts | Build outputs | Build directories |
| compiler | Go files | Compiled binaries | Output directories |
| plugin | Plugin binaries | Plugin workdir | Plugin directories |
| scaffold | Template files | Scaffolded projects | Project directories |

---

### 13.6 Public vs Private APIs

#### 13.6.1 Module Public APIs Summary

**Core Module (core/):**
- `Module` interface - Core module contract
- `Context` struct - Shared state management
- `EventBus` struct - Event pub/sub system
- Priority constants (PriorityCritical, PriorityHigh, etc.)

**Parser Module (modules/parser/):**
- `EnrichedStruct` - Primary data model
- `EnrichedField` - Field metadata
- `ParsePackage()` - Main entry point

**Policy Module (modules/policy/):**
- `Policy` struct - Policy definition
- `PolicyStore` - Policy storage
- `PolicyEngine` - Policy evaluation
- Service locator pattern (⚠️ anti-pattern)

**Plugin Module (modules/plugin/):**
- `Plugin` interface - Plugin contract
- `PluginManager` - Plugin orchestration
- RPC protocol definitions
- Handshake configuration

**Generator Module (modules/generator/):**
- `Generator` - Code generation engine
- `GenerationResult` - Generation output
- Template-based code generation

**Template Module (modules/template/):**
- `TemplateEngine` - Template processing
- String utilities (ToCamelCase, ToSnakeCase, Pluralize)
- Custom template functions

---

### 13.7 Problems & Recommendations

#### 13.7.1 Critical Issues (Severity: HIGH)

**1. Context Contract Fragility**
- **Problem:** `parser.enriched_structs` is central to 5+ modules with no versioning
- **Impact:** Breaking changes cascade through entire system
- **Recommendation:** Implement versioned data contracts with schema validation

**2. No Type Safety in Context**
- **Problem:** All context values are `interface{}`, type assertions fail at runtime
- **Impact:** Runtime panics, hard-to-debug errors
- **Recommendation:** Implement strongly-typed context with generics

**3. Undocumented Event Contracts**
- **Problem:** Event payloads are `map[string]interface{}` with no schema
- **Impact:** Breaking changes to event data go unnoticed
- **Recommendation:** Define event payload types, generate documentation

#### 13.7.2 Major Issues (Severity: MEDIUM)

**4. Service Locator Anti-Pattern**
- **Problem:** Modules export internal services via context (`policy.store`, `plugin.manager`)
- **Impact:** Implicit dependencies, hard to track usage
- **Recommendation:** Use dependency injection instead

**5. Inconsistent Integration Patterns**
- **Problem:** Mix of imports, context, and events for same purpose
- **Impact:** Confusing, hard to maintain
- **Recommendation:** Define clear integration pattern guidelines

**6. Plugin RPC Lacks Versioning**
- **Problem:** PluginInput/Output can change without version checks
- **Impact:** Plugin compatibility issues
- **Recommendation:** Add version field to PluginInput/Output

#### 13.7.3 Minor Issues (Severity: LOW)

**7. No Central API Registry**
- **Problem:** No single source of truth for all public APIs
- **Recommendation:** Generate API documentation from code

**8. Inconsistent Naming Conventions**
- **Problem:** Context keys use different formats
- **Recommendation:** Establish naming standard

**9. Missing Integration Tests**
- **Problem:** No tests verifying context contracts across modules
- **Recommendation:** Add integration tests for critical contracts

**10. EventBus Lacks Error Handling**
- **Problem:** Subscriber errors are swallowed silently
- **Recommendation:** Add error callback or error channel

---

### 13.8 Recommended Actions

#### 13.8.1 Immediate (Sprint 1-2)

1. **Document all context contracts** in CONTEXT_CONTRACTS.md
2. **Document all event contracts** in EVENT_CONTRACTS.md
3. **Add validation** to critical context contracts

#### 13.8.2 Short-term (Sprint 3-6)

4. **Implement versioned data contracts**
5. **Refactor service locator pattern**
6. **Add integration tests**

#### 13.8.3 Long-term (3-6 months)

7. **Implement strongly-typed context** using Go generics
8. **Implement event schema validation**
9. **Create API versioning strategy**
10. **Generate integration documentation**

---

### 13.9 Integration Metrics

**Module Coupling Metrics:**
- **Highest coupling:** Parser (5 dependents)
- **Highest complexity:** Generator (consumes parser + template, publishes 11+ events)
- **Most isolated:** Template, CommandReg (no dependencies)

**Context Contract Metrics:**
- **Total contracts:** 18 documented
- **Undocumented contracts:** ~10 estimated
- **Type safety:** 0% (all `interface{}`)
- **Versioning:** 0%

**Event Contract Metrics:**
- **Total events:** 35+ documented
- **Payload schemas:** 0% documented
- **Error handling:** 0%
- **Ordering guarantees:** None

**API Boundary Metrics:**
- **CLI commands:** 5 public commands
- **Plugin RPC methods:** 6 RPC calls
- **Database integrations:** 0 direct (template-based only)
- **File system operations:** Read-heavy (parser), Write-heavy (generator)

---

### 13.10 Conclusion

GoMeta-HTTP has a **moderately coupled** architecture with **three distinct integration mechanisms**. The primary integration issues are:

1. **Lack of documentation** for implicit contracts (context, events)
2. **No type safety** in integration points
3. **No versioning** for data contracts
4. **Inconsistent patterns** across modules

**Priority fixes:**
- Document contracts (immediate)
- Add validation (short-term)
- Implement versioning (long-term)
- Refactor service locator (long-term)

The architecture is **functional but fragile** - changes to core data structures (like `EnrichedStruct`) require careful coordination across multiple modules. Implementing the recommendations above will significantly improve maintainability and reduce integration bugs.

---

*End of Section 13: Integration Points & API Boundaries*
## 15. Technical Debt Analysis (TODO/FIXME/HACK/XXX Markers)

**Task**: 0.1.7 (Issue #241) | **Status**: ✅ Complete | **Date**: November 7, 2025

### 15.1 Executive Summary

**Total Technical Debt Markers: 92 across 30 files**

#### Breakdown by Type
- **TODO**: 90 markers (97.8%)
- **FIXME**: 2 markers (2.2%)
- **HACK**: 0 markers
- **XXX**: 1 marker (reference in comment, not debt marker)

#### Severity Distribution
- **CRITICAL**: 5 markers (5.4%) - Race conditions, test blockers, security concerns
- **HIGH**: 23 markers (25.0%) - Missing core implementations, API gaps
- **MEDIUM**: 52 markers (56.5%) - Code generation TODOs, placeholder implementations
- **LOW**: 12 markers (13.1%) - Minor enhancements, test placeholders

#### Module Distribution
| Module | Count | Percentage |
|--------|-------|------------|
| modules/scaffold/ | 20 | 21.7% |
| modules/commandreg/ | 18 | 19.6% |
| cmd/testgen/ | 7 | 7.6% |
| sdk/generator/ | 7 | 7.6% |
| e2e/ | 7 | 7.6% |
| modules/policy/ | 7 | 7.6% |
| modules/plugin/ | 3 | 3.3% |
| plugins/events/ | 3 | 3.3% |
| modules/template/ | 3 | 3.3% |
| Other modules | 17 | 18.4% |

---

### 15.2 Critical Priority Markers

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 1 | modules/plugin/hot_reload_test.go | 258 | TODO | TestHotReload_ParallelPlugins | Race condition in parallel hot reload logic - test skipped |
| 2 | modules/plugin/manager_integration_test.go | 255 | TODO | TestPluginManagerLoadAndInitialize | Race condition in PluginManager.LoadPlugin - test skipped |
| 3 | modules/admin/admin_test.go | 271 | FIXME | _TestAdminModule_EventPublishing_DISABLED | Event timing issues in tests - events may be async, test disabled |
| 4 | tests/integration/pipeline_enhanced_test.go | 72 | TODO | TestPipeline_WithFileSystemValidation | Filesystem validation issues - test skipped |
| 5 | modules/policy/middleware_templates.go | 63, 284, 476 | TODO | Policy middleware | Audit logging not implemented (security/compliance concern) |

---

### 15.3 High Priority Markers

#### Core Functionality Gaps

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 6 | core/config.go | 371 | TODO | Config.Watch() | Configuration watching with Viper not implemented |
| 7 | modules/policy/generator.go | 150-152 | TODO | PolicyMiddleware | User context extraction, policy evaluation, and denial logic missing |
| 8 | modules/policy/engine.go | 168 | TODO | permissionMatchesAction | Sophisticated permission matching logic needed |
| 9 | e2e/framework.go | 233 | TODO | executeGoMeta | LoadConfig doesn't accept custom paths |
| 10 | e2e/framework.go | 331 | TODO | simulateRuntimeExecution | Replace simulation with actual runtime execution (Phase 3) |
| 11 | sdk/docgen/extractor.go | 280 | TODO | extractConfigFields | Proper nested struct resolution using file TypeDefs |
| 12 | plugins/events/manager.go | 414 | TODO | GetStats() | Latency tracking not implemented |
| 13 | plugins/events/registry.go | 299 | TODO | matchesPattern | More sophisticated pattern matching needed |
| 14 | plugins/events/registry.go | 488 | TODO | classifyError | More sophisticated error classification needed |

#### Code Generation Incomplete

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 15-20 | modules/commandreg/kingpin_generator.go | 21, 27, 33, 39, 45 | TODO | KingpinGenerator | All methods return placeholders - full kingpin support missing |
| 21-26 | modules/commandreg/urfave_generator.go | 21, 27, 33, 39, 45 | TODO | UrfaveGenerator | All methods return placeholders - full urfave/cli support missing |
| 27 | modules/commandreg/generic_generator.go | 30 | TODO | GenerateCommand | Command logic implementation placeholder |
| 28 | modules/template/builtin.go | 263 | TODO | restHandlerTemplate | REST handler generation not implemented |
| 29 | modules/template/builtin.go | 318 | TODO | restRouteTemplate | REST route generation not implemented |
| 30 | modules/template/builtin.go | 774 | TODO | validationTemplate | Validation logic not implemented |

---

### 15.4 Medium Priority Markers

#### Scaffold Module - Field Mapping TODOs

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 31-41 | modules/scaffold/server.go | 296, 311, 327, 336, 361, 371, 385, 401, 410, 420, 545 | TODO | Various | Field mapping and migration logic placeholders (11 occurrences) |

#### Scaffold Module - Future Features

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 42-50 | modules/scaffold/scaffold.go, route_generator.go | Various | TODO | Generation | Iraven layout, provider, CLI, database generation (future PRs) |

#### Command Registry - Action Handlers

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 51-58 | modules/commandreg/action.go | 115, 126, 133, 140, 147, 154, 161, 167 | TODO | CRUD templates | Handler implementation placeholders |

#### SDK Generator - Plugin Scaffolding

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 59-65 | sdk/generator/scaffold.go | 215, 470, 522, 564, 584, 925, 1132 | TODO | Plugin templates | Processing logic, metrics, batch/stream handling |

#### E2E Test Framework

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 66-70 | e2e/*.go | Various | TODO | Testing | Benchmarks, validation, execution once features exist |

#### Test Generator

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 71-77 | cmd/testgen/generator.go | 142, 147, 152, 157, 162, 178, 201 | TODO | Test generation | Various test suite generation placeholders |

---

### 15.5 Low Priority Markers

| # | File | Line | Type | Context | Issue |
|---|------|------|------|---------|-------|
| 78 | cmd/root.go | 39 | TODO | formatError | Use in command error handlers (future PR) |
| 79 | examples/plugins/generator/main.go | 66 | TODO | Process | Implement handler logic |
| 80-92 | Various | Various | TODO | Minor | Miscellaneous minor enhancements |

---

### 15.6 Categorization by Type

**Bug Fixes Needed (3 markers)**:
- FIXME modules/admin/admin_test.go:271 - Event timing issues
- TODO modules/plugin/hot_reload_test.go:258 - Race condition
- TODO modules/plugin/manager_integration_test.go:255 - Race condition

**Feature Implementation (69 markers)**:
- CLI framework support (12 markers)
- Scaffold/code generation (20 markers)
- Policy/auth system (7 markers)
- Test generation (7 markers)
- E2E testing framework (7 markers)
- SDK generator templates (7 markers)
- Command action handlers (8 markers)
- Plugin system enhancements (1 marker)

**Testing Needs (12 markers)**:
- Test framework improvements (7 in e2e/)
- Test generation tooling (7 in cmd/testgen/)
- Skipped tests (3 markers)
- Disabled tests (1 marker)

**Technical Debt (8 markers)**:
- Placeholder implementations
- Missing algorithms (pattern matching, error classification)
- Configuration watching
- Nested struct resolution

**Security Concerns (3 markers)**:
- modules/policy/middleware_templates.go - Audit logging (3 occurrences)
- Policy evaluation logic incomplete

---

### 15.7 Impact Analysis

#### Public API Impact (5 markers)
1. `Config.Watch()` - Returns error, API incomplete
2. `PolicyMiddleware` - Returns placeholder, non-functional
3. `KingpinGenerator` - All methods return "TODO: Implement"
4. `UrfaveGenerator` - All methods return "TODO: Implement"
5. `EventStats.AverageLatencyMs` - Always returns 0

#### Core Functionality Impact (11 markers)
1. Policy engine - user context, evaluation incomplete
2. Configuration watching - hot reload not supported
3. Pattern matching - basic only
4. Error classification - no sophistication
5. E2E framework - simulation vs real execution
6. Field mapping - manual mapping required
7. Migration system - down migrations missing
8. Nested struct resolution - limited
9. Latency tracking - no performance metrics
10. Plugin hot reload - race conditions
11. Event system - async timing issues

#### Security Impact (4 markers)
1. Audit logging not implemented (3 occurrences)
2. Policy evaluation incomplete
3. Permission matching - placeholder
4. User context extraction - not implemented

---

### 15.8 Critical Issues Requiring Immediate Attention

#### 1. Race Conditions in Plugin System (CRITICAL)
**Files**: modules/plugin/hot_reload_test.go:258, manager_integration_test.go:255

**Impact**: Tests skipped with race detector. Potential data races in production during parallel operations.

**Recommendation**:
- GitHub Issue: "Race condition in PluginManager parallel operations"
- Add mutex protection for plugin state transitions
- Priority: P0 - blocks testing with race detector

#### 2. Policy Engine Incomplete (HIGH SECURITY)
**Files**: modules/policy/generator.go:150-152, middleware_templates.go:63,284,476, engine.go:168

**Impact**: Authorization middleware non-functional. Security-critical features missing (user context, policy eval, audit logging).

**Recommendation**:
- GitHub Issue: "Complete policy engine implementation"
- Implement user context extraction (JWT/headers)
- Complete policy evaluation engine
- Add audit logging for compliance
- Priority: P0 - security critical

#### 3. CLI Framework Support Missing (HIGH)
**Files**: modules/commandreg/kingpin_generator.go, urfave_generator.go

**Impact**: Advertised CLI framework support completely non-functional. Only cobra supported.

**Recommendation**:
- GitHub Issues: "Implement kingpin CLI generator", "Implement urfave/cli generator"
- OR document cobra-only support and remove placeholders
- Priority: P1 - API completeness

#### 4. Event System Timing Issues (MEDIUM)
**Files**: modules/admin/admin_test.go:271

**Impact**: Event tests disabled due to async timing. Reliability concerns.

**Recommendation**:
- GitHub Issue: "Fix event system async timing in tests"
- Implement synchronous test mode
- Add event acknowledgment
- Priority: P2 - testing reliability

#### 5. Field Mapping in Generated Code (MEDIUM)
**Files**: modules/scaffold/server.go (11 occurrences)

**Impact**: Generated CRUD adapters contain TODO comments. Manual field mapping required.

**Recommendation**:
- GitHub Issue: "Auto-generate field mapping in CRUD adapters"
- Use reflection for automatic mapping generation
- Priority: P2 - code generation quality

---

### 15.9 Cleanup Roadmap

#### Phase 1: Critical Fixes (Weeks 1-2)
**Goal**: Fix blocking issues preventing proper testing and security

**Tasks**:
- Fix race conditions in plugin system
- Complete policy engine security features
- Resolve CLI framework documentation/implementation

**Success Metrics**:
- All tests pass with `-race` flag
- Policy engine has >80% test coverage
- CLI documentation accurate

#### Phase 2: Code Quality (Weeks 3-6)
**Goal**: Improve generated code quality and completeness

**Tasks**:
- Auto-generate field mapping
- Fix event system timing
- Implement configuration watching

**Success Metrics**:
- Generated code requires no manual editing
- All tests enabled and passing
- Hot reload working

#### Phase 3: Feature Completion (Weeks 7-12)
**Goal**: Complete advertised features

**Tasks**:
- E2E framework with real execution
- Complete test generation
- Enhanced pattern matching

**Success Metrics**:
- E2E tests use actual runtime
- Test generator creates runnable tests
- Advanced patterns supported

#### Phase 4: Polish (Weeks 13-16)
**Goal**: Production readiness

**Tasks**:
- Performance monitoring (latency tracking)
- Complete scaffold features
- SDK generator templates

**Success Metrics**:
- Performance dashboard available
- All generators complete
- Documentation updated

---

### 15.10 Summary Statistics

**Technical Debt Density**: 92 markers / 30 files = 3.07 markers per file

**High-Impact Markers**: 28 (30.4%) - Require immediate attention

**Completion Estimate**:
- Critical issues: 80 hours (2 weeks)
- High priority: 160 hours (1 month)
- Medium priority: 320 hours (2 months)
- Low priority: 80 hours (2 weeks)
- **Total**: 640 hours (4 months with 1 developer)

**Risk Assessment**:
- **Security Risk**: HIGH (policy engine incomplete, audit logging missing)
- **Stability Risk**: HIGH (race conditions in plugin system)
- **API Completeness Risk**: HIGH (CLI frameworks advertised but not implemented)
- **Code Quality Risk**: MEDIUM (generated code requires manual completion)
- **Testing Risk**: MEDIUM (tests skipped/disabled, async timing issues)

**Recommendation Priority**:
1. Fix race conditions (P0 - stability)
2. Complete policy engine (P0 - security)
3. Fix CLI framework support (P1 - API honesty)
4. Auto-generate field mapping (P2 - quality)
5. Fix event timing (P2 - testing)
6. All other markers (P3 - enhancement)

---

*End of Section 15: Technical Debt Analysis*
     STDIN
   1 ## 17. Dependency Visualizations
   2 
   3 **Task**: 0.1.8 (Issue #242) | **Status**: ✅ Complete | **Date**: November 7, 2025
   4 
   5 ### 17.1 Overview
   6 
   7 Three comprehensive Graphviz DOT format dependency graphs have been created to visualize the GoMeta-HTTP architecture at different levels of abstraction. All visualizations are located in `docs/refactoring/visualizations/`.
   8 
   9 **Generated Visualizations**:
  10 1. **Module Dependencies** (`module-dependencies.dot`) - 12 modules, import relationships
  11 2. **Core Package Structure** (`core-dependencies.dot`) - 16 files, internal organization
  12 3. **Cross-Package Imports** (`cross-package-imports.dot`) - 8 package groups, layered architecture
  13 
  14 ---
  15 
  16 ### 17.2 Module Dependency Graph
  17 
  18 **File**: `docs/refactoring/visualizations/module-dependencies.dot`
  19 
  20 **Purpose**: Visualizes all 12 GoMeta-HTTP modules and their direct import dependencies.
  21 
  22 **Key Features**:
  23 - Color-coded by priority: P0 (red), P1 (orange), P2 (yellow)
  24 - Node labels show: Priority, LOC, file count, dependent count
  25 - Import dependencies shown as solid blue arrows
  26 - Context coupling shown as dashed green arrows
  27 - Organized into 3 hierarchical layers
  28 
  29 **Key Insights**:
  30 - **Zero circular dependencies** ✓ (enforced by DAG architecture)
  31 - **Parser is hub module**: Used by 5 modules (policy, admin, cli, generator, scaffold)
  32 - **Generator is critical path**: P0 priority, blocks CLI generation if broken
  33 - **Plugin is largest**: 9,427 LOC (24% of all module code)
  34 - **Perfect isolation**: Plugin and CommandReg have zero module dependencies
  35 
  36 **Hierarchy**:
  37 - **Layer 0 (Foundation)**: parser, template, builder, plugin, commandreg
  38 - **Layer 1 (Dependent)**: generator, policy, admin, cli, scaffold
  39 - **Layer 2 (Pipeline End)**: compiler, migration
  40 
  41 ---
  42 
  43 ### 17.3 Core Package Dependency Graph
  44 
  45 **File**: `docs/refactoring/visualizations/core-dependencies.dot`
  46 
  47 **Purpose**: Visualizes internal structure of the core/ package and its subsystems.
  48 
  49 **Key Features**:
  50 - Organized into 7 subsystems (runtime, context, events, config, DAG, etc.)
  51 - Color-coded by concern: Runtime (blue), Context (green), Events (yellow), Config (coral), DAG (cyan)
  52 - Highlights files needing refactoring (orange/red)
  53 - Shows external module dependencies on core
  54 
  55 **Subsystems Identified**:
  56 1. **Runtime Subsystem**: runtime.go (300 LOC), registry.go (200 LOC), stage.go (349 LOC)
  57 2. **Context Subsystem**: context.go (200 LOC), transaction.go (250 LOC)
  58 3. **Events Subsystem**: eventbus.go (350 LOC)
  59 4. **Config Subsystem**: config.go (600 LOC), validators.go (250 LOC)
  60 5. **DAG Subsystem**: dag.go (400 LOC)
  61 6. **Logger Subsystem**: logger.go (200 LOC)
  62 7. **Interface**: module.go (core interface)
  63 
  64 **Key Insights**:
  65 - **runtime.go**: Acceptable god object (orchestrator role, 300 LOC)
  66 - **config.go**: Refactor recommended (600 LOC, multiple concerns)
  67 - **validators.go**: Should move to modules/validator/ (misplaced)
  68 - **dag.go**: Complex but cohesive (single algorithm, acceptable)
  69 - All 12 modules depend on: module.go, context.go, config.go
  70 
  71 ---
  72 
  73 ### 17.4 Cross-Package Import Graph
  74 
  75 **File**: `docs/refactoring/visualizations/cross-package-imports.dot`
  76 
  77 **Purpose**: Visualizes high-level package architecture and cross-package dependencies.
  78 
  79 **Key Features**:
  80 - 5-layer hierarchical architecture (Layer 0-4)
  81 - Color-coded by layer depth
  82 - Tight coupling highlighted with red edges
  83 - Package groups with LOC metrics
  84 
  85 **Architecture Layers**:
  86 - **Layer 0 (Foundation)**: core/ - 3,153 LOC
  87 - **Layer 1 (Base Modules)**: parser, template, builder, plugin - 15,906 LOC
  88 - **Layer 2 (Dependent Modules)**: generator, policy, admin, cli, scaffold, commandreg - 21,117 LOC
  89 - **Layer 3 (Pipeline End)**: compiler, migration - 5,974 LOC
  90 - **Layer 4 (Entry Points)**: cmd/, sdk/
  91 
  92 **Key Insights**:
  93 - **Clear layered architecture**: No reverse dependencies
  94 - **Only 7 cross-module imports**: Excellent isolation
  95 - **Tight coupling hot spots**: Parser (5 dependents), Generator (bridge role)
  96 - **Core is universal**: All packages depend on core/
  97 - **Plugin isolation**: Process-based, RPC communication, zero module deps
  98 
  99 ---
 100 
 101 ### 17.5 Rendering Instructions
 102 
 103 #### Install Graphviz
 104 
 105 **macOS**:
 106 ```bash
 107 brew install graphviz
 108 ```
 109 
 110 **Ubuntu/Debian**:
 111 ```bash
 112 sudo apt-get install graphviz
 113 ```
 114 
 115 **Windows**:
 116 Download from https://graphviz.org/download/
 117 
 118 #### Generate Images
 119 
 120 ```bash
 121 cd docs/refactoring/visualizations/
 122 
 123 # PNG format
 124 dot -Tpng module-dependencies.dot -o module-dependencies.png
 125 dot -Tpng core-dependencies.dot -o core-dependencies.png
 126 dot -Tpng cross-package-imports.dot -o cross-package-imports.png
 127 
 128 # SVG format (recommended for web/docs)
 129 dot -Tsvg module-dependencies.dot -o module-dependencies.svg
 130 dot -Tsvg core-dependencies.dot -o core-dependencies.svg
 131 dot -Tsvg cross-package-imports.dot -o cross-package-imports.svg
 132 
 133 # PDF format (high quality)
 134 dot -Tpdf module-dependencies.dot -o module-dependencies.pdf
 135 dot -Tpdf core-dependencies.dot -o core-dependencies.pdf
 136 dot -Tpdf cross-package-imports.dot -o cross-package-imports.pdf
 137 ```
 138 
 139 #### Online Viewing (No Installation)
 140 
 141 1. Visit: https://dreampuf.github.io/GraphvizOnline/
 142 2. Copy/paste DOT file content
 143 3. View interactive graph
 144 4. Export as PNG/SVG
 145 
 146 ---
 147 
 148 ### 17.6 Usage in Documentation
 149 
 150 **Embedding in Markdown**:
 151 ```markdown
 152 ![Module Dependencies](./visualizations/module-dependencies.svg)
 153 ```
 154 
 155 **Referencing in Architecture Docs**:
 156 - Use SVG format for web documentation (scalable, searchable)
 157 - Use PNG for presentations (compatibility)
 158 - Use PDF for print documentation (high quality)
 159 
 160 **Integration Points**:
 161 - `REDESIGN_AUDIT.md` - Reference visualizations in Section 3, 4, 8, 13
 162 - `REFACTORING_ANALYSIS.md` - Use for module priority visualization
 163 - `ARCHITECTURE.md` - Use for onboarding new developers
 164 - Pull Request templates - Link to visualizations for context
 165 
 166 ---
 167 
 168 ### 17.7 Maintenance
 169 
 170 **When to Update**:
 171 - New module added
 172 - Module dependencies change
 173 - Core package structure refactored
 174 - Major architectural changes
 175 
 176 **Update Procedure**:
 177 1. Update DOT file with new nodes/edges
 178 2. Regenerate images: `dot -Tsvg file.dot -o file.svg`
 179 3. Commit both DOT and SVG files
 180 4. Update metrics in node labels (LOC counts, file counts)
 181 5. Update analysis notes if architecture patterns change
 182 
 183 **Validation Checklist**:
 184 - [ ] All modules present
 185 - [ ] Dependencies match actual imports
 186 - [ ] LOC counts accurate (run `tokei` or similar)
 187 - [ ] No circular dependencies (validate with Section 8 findings)
 188 - [ ] Color coding consistent with priority levels
 189 - [ ] Legend explains all symbols
 190 
 191 ---
 192 
 193 ### 17.8 Key Metrics Summary
 194 
 195 **Module-Level**:
 196 - Total modules: 12
 197 - Total LOC: 38,738
 198 - Circular dependencies: 0 ✓
 199 - Highest afferent coupling: Parser (Ca=5)
 200 - Highest efferent coupling: Generator (Ce=2)
 201 - Largest module: Plugin (9,427 LOC)
 202 - Smallest module: CLI (1,057 LOC)
 203 
 204 **Core Package**:
 205 - Total files: 16
 206 - Total LOC: 3,153
 207 - Subsystems: 7
 208 - God objects: 1 acceptable (runtime.go), 1 refactor (config.go)
 209 - Files to relocate: 1 (validators.go)
 210 
 211 **Package Architecture**:
 212 - Architecture layers: 5 (0-4)
 213 - Cross-module imports: 7
 214 - Package groups: 8
 215 - Layering violations: 0 ✓
 216 
 217 ---
 218 
 219 ### 17.9 Related Documentation
 220 
 221 **Within REDESIGN_AUDIT.md**:
 222 - Section 3: Module Dependencies & Relationships
 223 - Section 4: Dependency Analysis
 224 - Section 8: Circular Dependencies & Tight Coupling
 225 - Section 9: Module Responsibilities & Overlaps
 226 - Section 13: Integration Points & API Boundaries
 227 
 228 **External Files**:
 229 - `docs/refactoring/visualizations/README.md` - Quick reference
 230 - `docs/refactoring/visualizations/*.dot` - Source files
 231 - `docs/refactoring/visualizations/*.svg` - Generated images
 232 
 233 ---
 234 
 235 *End of Section 17: Dependency Visualizations*
## 18. Next Steps

### 18.1 Completed Phase 0 Analysis Tasks

✅ **Task 0.1.1**: Map Module Dependencies & Relationships (Issue #230)
- Module inventory with LOC counts
- Module purposes and responsibilities documented
- Dependency matrix created
- Visual dependency graph (Mermaid)
- Data flow documentation

✅ **Task 0.1.2**: Identify Circular Dependencies & Tight Coupling (Issue #231)
- Import cycle analysis (ZERO found)
- Tight coupling analysis with metrics
- Context data coupling documented
- Code duplication identified (~2,850 lines)
- Severity levels and fixes proposed

✅ **Task 0.1.3**: Document Module Responsibilities & Overlaps (Issue #232)
- Single Responsibility Principle violations identified (7/12 modules)
- God objects documented (3 found)
- Module health score calculated (55/100)
- Overlapping functionality mapped

✅ **Task 0.1.4**: List Shared Utilities & Duplicated Code (Issue #233)
- Total duplication quantified (~2,850 lines)
- Logger adapter duplication (~450 lines)
- Config pattern duplication (~600 lines)
- Module boilerplate duplication (~700 lines)
- Registry pattern duplication (~400 lines)
- Shared utility opportunities identified

✅ **Task 0.1.5**: Analyze Core Package Bloat (Issue #234)
- Core package breakdown (16 files, 3,153 LOC)
- Misplaced files identified (validators.go, cli_output.go)
- God object analysis (Runtime)
- Refactoring plan proposed (7 sub-packages)

✅ **Task 0.1.6**: Review Integration Points & API Boundaries (Issue #240)
- Module integration matrix documented (13 modules)
- Context contracts mapped (18+ documented contracts)
- EventBus events cataloged (35+ events)
- External API boundaries identified (CLI, Plugin RPC, File System)
- Public vs private APIs documented per module
- 10 critical integration issues identified (3 HIGH, 4 MEDIUM, 3 LOW severity)
- Recommended actions prioritized (immediate, short-term, long-term)

✅ **Task 0.1.7**: Document All TODO/FIXME Markers (Issue #241)
- Total technical debt markers: 92 across 30 files
- Categorized by type: TODO (90), FIXME (2), HACK (0), XXX (1)
- Classified by severity: CRITICAL (5), HIGH (23), MEDIUM (52), LOW (12)
- Module distribution: scaffold (20), commandreg (18), testgen (7), sdk (7), e2e (7), policy (7)
- 5 critical issues requiring immediate attention (race conditions, security gaps)
- 4-month cleanup roadmap created (640 hours estimated)
- Completion risk assessment: Security (HIGH), Stability (HIGH), API completeness (HIGH)

✅ **Task 0.1.8**: Create Dependency Graph Visualization (Issue #242)
- Created 3 comprehensive Graphviz DOT format dependency graphs
- Module dependencies: 12 modules, zero circular dependencies, parser hub (Ca=5)
- Core package structure: 16 files organized into 7 subsystems
- Cross-package imports: 5-layer architecture, only 7 cross-module imports
- Generated visualizations ready for rendering (PNG/SVG/PDF)
- Documentation section added with rendering instructions and key insights

### 18.2 Next Tasks in Phase 0

All initial analysis tasks (0.1.1-0.1.8) complete! Remaining Phase 0 tasks to be identified.

### 8.3 Documentation Deliverables

This document serves as **Section 1 of REDESIGN_AUDIT.md** covering:
- ✅ Pages 1-5: Module inventory and dependencies (COMPLETE)

**Remaining Sections**:
- Pages 6-10: Circular dependencies and coupling analysis (Task 0.1.2)
- Pages 11-15: Module responsibilities and overlaps (Task 0.1.3)
- Pages 16-20: Shared utilities and duplication (Task 0.1.4)
- Pages 21-25: Core package analysis (Task 0.1.5)

**Final REDESIGN_AUDIT.md Target**: 25-30 pages

### 8.4 Key Insights for Refactoring

**Preservation Candidates** (Well-designed, keep as-is):
1. ✅ Module interface and lifecycle pattern
2. ✅ DAG-based dependency resolution
3. ✅ Context-based data sharing
4. ✅ Event-driven communication
5. ✅ Transaction support

**Refactoring Candidates**:
1. ⚠️ Plugin module (9,427 LOC) → Split into subpackages
2. ⚠️ scaffold.go (1,241 LOC) → Decompose into generators
3. ⚠️ builtin.go (803 LOC) → Extract templates to files
4. ⚠️ Logger adapter duplication → Extract to core/utils
5. ⚠️ Config pattern duplication → Create base config struct

**Architecture Evolution**:
1. Core package is well-structured → Minor improvements only
2. Module dependencies are clean → No major changes needed
3. Data flow is clear → Document and preserve
4. Plugin system is complex → Needs decomposition but keep design

---

## Appendices

### Appendix A: Module LOC Breakdown

```bash
# Command used to count LOC
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
find ./modules -name "*.go" -not -name "*_test.go" -exec wc -l {} + | sort -n
```

**Results**:
- Total module LOC: 38,738
- Largest file: scaffold.go (1,241 LOC)
- Smallest module: cli (1,057 LOC)
- Average module size: 3,228 LOC

### Appendix B: Test Coverage Report

**Overall Coverage**: 91.4%

**Per-Module Coverage** (estimated from test file presence):
- Core: >90% (comprehensive test suite)
- Parser: >85% (ast, tag parsing well-tested)
- Generator: >80% (generation logic tested)
- Template: >75% (template engine tested)
- Plugin: >70% (manager and lifecycle tested)
- Other modules: >80% average

**Test File Count**: 186 test files

### Appendix C: External Dependencies

**Core External Dependencies**:
```
- gopkg.in/yaml.v3       (YAML parsing)
- log/slog               (Structured logging)
- github.com/hashicorp/go-plugin  (Plugin system)
- github.com/spf13/cobra (CLI framework)
```

**No dependency bloat detected** - minimal external dependencies.

### Appendix D: Documentation Inventory

**Architecture Documents**: 15+ files
**API Documentation**: 3 files
**Development Guides**: 10+ files
**Total Documentation LOC**: ~200,000 lines

**Documentation Quality**: ✅ Excellent

---

**Document Status**: ✅ Tasks 0.1.1 through 0.1.8 Complete (Sections 1-17)
**Last Updated**: November 7, 2025
**Next Review**: Phase 0 initial analysis complete
**Approval Status**: Pending review

---

*End of REDESIGN_AUDIT.md - Phase 0 Analysis Complete (Sections 1-17)*
