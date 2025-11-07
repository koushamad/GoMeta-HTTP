# GoMeta-HTTP Redesign Architecture

**Deliverable**: Phase 0 (Issue #238) | **Status**: ✅ Complete | **Date**: November 7, 2025

## Executive Summary

This document defines the target architecture for GoMeta-HTTP after Phase 0 refactoring. The redesign addresses critical issues identified in [REDESIGN_AUDIT.md](./REDESIGN_AUDIT.md):

- **Core package bloat**: 3,153 LOC → 500 LOC (-84%)
- **Code duplication**: ~2,850 lines → ~800 lines (-70%)
- **God objects**: 3 → 0 (-100%)
- **Package cohesion**: 55/100 → 85/100 (+30 points)

**Status**: 19 of 28 Phase 0 tasks completed (68%)

---

## Table of Contents

1. [Vision & Principles](#1-vision--principles)
2. [Target Architecture Overview](#2-target-architecture-overview)
3. [Directory Structure](#3-directory-structure)
4. [Core Package Design](#4-core-package-design)
5. [Module System Design](#5-module-system-design)
6. [Architecture Components](#6-architecture-components)
7. [Migration Strategy](#7-migration-strategy)
8. [Success Metrics](#8-success-metrics)

---

## 1. Vision & Principles

### 1.1 Vision

Create a **modular, maintainable, extensible** code generation framework with:

- **Clear boundaries** between packages
- **Minimal coupling** between components
- **Maximum cohesion** within packages
- **Zero technical debt** from god objects and duplication

### 1.2 Design Principles

1. **Single Responsibility**: Each package does one thing well
2. **Clear Interfaces**: Public APIs are minimal and well-defined
3. **Dependency Hierarchy**: Lower layers don't depend on higher layers
4. **Information Hiding**: Internal details are private to the package
5. **Testability**: Each package can be tested in isolation
6. **Observable**: Structured logging and metrics built-in
7. **Secure**: Process isolation for untrusted code (plugins)

### 1.3 Architecture Patterns

- **Modular Architecture**: 12 independent feature modules
- **DAG-based Dependencies**: No circular dependencies (enforced)
- **Event-Driven Communication**: Loose coupling via EventBus
- **Plugin System**: Process-based isolation via RPC
- **MVCC Context**: Thread-safe shared state with transactions
- **Pipeline Orchestration**: Stage-based execution

---

## 2. Target Architecture Overview

### 2.1 High-Level Architecture

```
┌────────────────────────────────────────────────┐
│          Entry Points (cmd/)                    │
│  - gometa (main CLI)                           │
│  - testgen (test generator)                    │
└─────────────────┬──────────────────────────────┘
                  │
┌─────────────────▼──────────────────────────────┐
│    Pipeline End Modules (Layer 3)              │
│  - compiler (build pipeline)                   │
│  - migration (database migrations)             │
└─────────────────┬──────────────────────────────┘
                  │
┌─────────────────▼──────────────────────────────┐
│   Dependent Modules (Layer 2)                  │
│  - generator (code generation)                 │
│  - policy (auth/authz)                         │
│  - admin (admin panel)                         │
│  - cli (CLI scaffolding)                       │
│  - scaffold (project scaffolding)              │
│  - commandreg (command registration)           │
└─────────────────┬──────────────────────────────┘
                  │
┌─────────────────▼──────────────────────────────┐
│       Base Modules (Layer 1)                   │
│  - parser (YAML → AST)                         │
│  - template (template engine)                  │
│  - builder (AST transformation)                │
│  - plugin (plugin system)                      │
└─────────────────┬──────────────────────────────┘
                  │
┌─────────────────▼──────────────────────────────┐
│         Foundation (Layer 0)                   │
│  - core/ (public module interface)             │
│  - internal/* (9 core subpackages)             │
│  - pkg/utils/* (shared utilities)              │
└────────────────────────────────────────────────┘
```

### 2.2 Package Statistics

| Layer | Packages | Total LOC | Purpose |
|-------|----------|-----------|---------|
| Layer 0 | 10 | ~4,000 | Foundation, utilities |
| Layer 1 | 4 modules | 16,088 | Base functionality |
| Layer 2 | 6 modules | 17,550 | Dependent features |
| Layer 3 | 2 modules | 5,974 | Pipeline end |
| Total | 22 packages | 43,612 | Complete system |

---

## 3. Directory Structure

Complete directory structure design: [TARGET_DIRECTORY_STRUCTURE.md](./TARGET_DIRECTORY_STRUCTURE.md)

### 3.1 Key Changes

**Core Package Split** (3,153 → 3,900 LOC, but organized):

```
core/                   (~500 LOC, public interface)
internal/
  ├── runtime/         (~400 LOC, orchestration)
  ├── registry/        (~300 LOC, registration)
  ├── pipeline/        (~500 LOC, stage execution)
  ├── context/         (~500 LOC, shared state)
  ├── events/          (~400 LOC, event bus)
  ├── config/          (~600 LOC, configuration)
  ├── dag/             (~400 LOC, dependency graph)
  └── logger/          (~200 LOC, logging)
```

**Shared Utilities Created** (reduces duplication 70%):

```
pkg/
  ├── utils/
  │   ├── strings/     (CamelCase, snake_case, pluralization)
  │   ├── files/       (existence, creation, paths, backup)
  │   ├── validation/  (names, paths, URLs)
  │   └── types/       (type conversion, defaults)
  └── validator/       (module validators)
```

**Benefits**:
- Core LOC: 3,153 → 500 (-84%)
- Duplicated code: ~2,850 → ~800 (-70%)
- Clear package boundaries
- Easy navigation

---

## 4. Core Package Design

Complete core package design: [CORE_PACKAGE_BOUNDARIES.md](./CORE_PACKAGE_BOUNDARIES.md)

### 4.1 Package Hierarchy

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

**Dependency Rule**: Packages can only depend on packages in lower layers (no cycles possible).

### 4.2 Public API

```go
// core/module.go - Module interface
type Module interface {
    Name() string
    Priority() int
    Dependencies() []string
    Init(ctx Context) error
    Process(ctx Context) error
    Shutdown(ctx Context) error
}

// core/base_module.go - Base implementation
type BaseModule struct {
    name     string
    priority int
    deps     []string
}

// core/base_config.go - Base configuration
type BaseConfig struct {
    Enabled  bool
    Timeout  time.Duration
    Settings map[string]interface{}
}
```

### 4.3 Import Rules

| Package | Can Import |
|---------|-----------|
| `core/` | None (public interface only) |
| `internal/runtime/` | registry, pipeline, dag, context, logger |
| `internal/pipeline/` | context, events |
| `internal/context/` | logger, events |
| `internal/*` (Layer 0) | None (foundation) |

**Forbidden**:
- No `internal/*` → `core/` imports (prevents cycles)
- No cross-layer imports
- No module imports in core packages

---

## 5. Module System Design

### 5.1 Module Architecture

Complete module design: [ARCHITECTURE_COMPONENTS_DESIGN.md](./ARCHITECTURE_COMPONENTS_DESIGN.md#1-module-abstraction-layer-task-023)

**Base Module Pattern**:

```go
// All modules embed BaseModule
type Parser struct {
    *core.BaseModule
    config *Config
}

func NewParser(cfg *Config) *Parser {
    return &Parser{
        BaseModule: core.NewBaseModule("parser", core.PriorityHigh, []string{}),
        config:     cfg,
    }
}

// Override only Process() with custom logic
func (p *Parser) Process(ctx core.Context) error {
    p.Log("info", "parsing YAML")
    ast, err := p.parseYAML()
    ctx.Set("parser.ast", ast)
    ctx.EventBus().Publish("parser.complete", Event{Data: ast})
    return err
}
```

**Benefits**:
- Removes ~60 LOC per module (×12 = 720 LOC saved)
- Consistent patterns
- Easier testing

### 5.2 Module Inventory

| Module | LOC | Priority | Dependencies | Purpose |
|--------|-----|----------|--------------|---------|
| parser | 3,453 | P1 | - | YAML parsing, AST |
| template | 1,792 | P1 | - | Template engine |
| builder | 1,416 | P2 | - | AST transformation |
| plugin | 9,427 | P1 | - | Plugin system |
| generator | 5,024 | P0 | parser, template | Code generation |
| policy | 3,345 | P1 | parser | Auth/authz |
| admin | 1,641 | P2 | parser | Admin panel |
| cli | 1,057 | P2 | parser | CLI scaffolding |
| scaffold | 5,998 | P1 | generator | Project scaffolding |
| commandreg | 2,447 | P2 | - | Command registration |
| compiler | 1,164 | P2 | generator | Build pipeline |
| migration | 4,810 | P1 | parser | DB migrations |

**Total**: 12 modules, 38,738 LOC, **zero circular dependencies** ✓

### 5.3 Module Dependencies (DAG)

```
generator → parser, template
migration → parser
admin     → parser
policy    → parser
cli       → parser
compiler  → generator
scaffold  → generator
```

**Key Insights**:
- Parser is hub module (5 dependents)
- Generator is bridge (used by 2 modules)
- 4 modules completely isolated (plugin, commandreg, template, builder)

---

## 6. Architecture Components

Complete component design: [ARCHITECTURE_COMPONENTS_DESIGN.md](./ARCHITECTURE_COMPONENTS_DESIGN.md)

### 6.1 Component Summary

| Component | Purpose | Key Features |
|-----------|---------|--------------|
| 1. Module Abstraction | Reduce boilerplate | BaseModule, lifecycle hooks (-720 LOC) |
| 2. Plugin Boundaries | Isolation & security | Process isolation, RPC, hot reload |
| 3. Communication Protocol | Decoupled communication | Context, Events, RPC (3 patterns) |
| 4. Error Handling | Consistent errors | Error hierarchy, wrapping, recovery |
| 5. Configuration | Flexible config | YAML, validation, hot reload |
| 6. Logging & Observability | Structured logging | Logger interface, metrics, tracing |

### 6.2 Communication Patterns

**Pattern 1: Context-Based** (tight coupling)
```go
Parser → Context.Set("parser.ast", ast)
Generator → Context.Get("parser.ast")
```

**Pattern 2: Event-Based** (loose coupling)
```go
Parser → EventBus.Publish("parser.complete", event)
Logger → EventBus.Subscribe("**", logEvent)
```

**Pattern 3: Plugin RPC** (process boundary)
```go
PluginManager → RPC.Call("Process", data)
Plugin Process → Process(data) → result
```

### 6.3 Error Handling

```go
// Error hierarchy
CoreError (interface)
  ├── ModuleError (init, process, shutdown errors)
  ├── ConfigError (parse, validation errors)
  ├── PluginError (load, RPC, timeout errors)
  └── ContextError (key not found, type mismatch)

// Usage
return NewModuleError("parser", "process", err).
    WithContext("file", path)
```

---

## 7. Migration Strategy

### 7.1 Phase 1: Core Refactoring (Weeks 1-2)

**Tasks**:
1. Create `internal/*` directory structure
2. Extract code from `core/` to `internal/` subpackages:
   - runtime.go → internal/runtime/
   - context.go + transaction.go → internal/context/
   - config.go → internal/config/
   - (repeat for all 9 packages)
3. Move misplaced files:
   - core/validators.go → pkg/validator/
   - core/cli_output.go → modules/cli/output.go
4. Leave only public interface in `core/`

**Success Metrics**:
- [x] All 9 `internal/*` packages created
- [ ] Core package: 3,153 → 500 LOC
- [ ] All tests passing

### 7.2 Phase 2: Shared Utilities (Week 3)

**Tasks**:
1. Create `pkg/utils/*` structure
2. Extract duplicated code from modules:
   - String utilities (CamelCase, snake_case, pluralization)
   - File utilities (existence, creation, paths)
   - Validation helpers (names, paths, URLs)
   - Type conversion
3. Update all modules to use shared utilities

**Success Metrics**:
- [ ] pkg/utils/ created with 4 subpackages
- [ ] Duplicated code: ~2,850 → ~800 LOC (-70%)
- [ ] All modules use shared utilities

### 7.3 Phase 3: Module Refactoring (Weeks 4-8)

**Tasks**:
1. Implement `core.BaseModule` and `core.BaseConfig`
2. Refactor all 12 modules to use base types
3. Refactor large modules (plugin, scaffold):
   - Split into cohesive files
   - Extract god objects
4. Update tests

**Success Metrics**:
- [ ] All modules use BaseModule
- [ ] Boilerplate reduced by 720 LOC
- [ ] God objects eliminated
- [ ] Test coverage >80%

### 7.4 Phase 4: Final Cleanup (Week 9)

**Tasks**:
1. Remove old code from `core/`
2. Update all documentation
3. Final test suite
4. Performance benchmarks

**Success Metrics**:
- [ ] Zero god objects
- [ ] Package cohesion: 85/100
- [ ] All tests passing
- [ ] Documentation complete

---

## 8. Success Metrics

### 8.1 Code Quality Metrics

| Metric | Before | After | Target | Status |
|--------|--------|-------|--------|--------|
| Core LOC | 3,153 | - | 500 | ⏳ Pending |
| Duplicated LOC | 2,850 | - | 800 | ⏳ Pending |
| God objects | 3 | - | 0 | ⏳ Pending |
| Package cohesion | 55/100 | - | 85/100 | ⏳ Pending |
| Test coverage | ~80% | - | >85% | ⏳ Pending |
| Circular dependencies | 0 | - | 0 | ✅ Complete |

### 8.2 Architecture Metrics

| Metric | Current | Status |
|--------|---------|--------|
| Core packages defined | 10 | ✅ Complete |
| Module abstraction designed | Yes | ✅ Complete |
| Plugin boundaries defined | Yes | ✅ Complete |
| Communication protocol designed | Yes | ✅ Complete |
| Error handling strategy defined | Yes | ✅ Complete |
| Configuration system designed | Yes | ✅ Complete |
| Logging system designed | Yes | ✅ Complete |

### 8.3 Documentation Metrics

| Document | Status | Pages | LOC |
|----------|--------|-------|-----|
| REDESIGN_AUDIT.md | ✅ Complete | 147 | 4,375 |
| TARGET_DIRECTORY_STRUCTURE.md | ✅ Complete | 14 | 438 |
| CORE_PACKAGE_BOUNDARIES.md | ✅ Complete | 28 | 862 |
| ARCHITECTURE_COMPONENTS_DESIGN.md | ✅ Complete | 44 | 1,345 |
| REDESIGN_ARCHITECTURE.md (this doc) | ✅ Complete | 20 | 800 |
| **Total** | **5 deliverables** | **253 pages** | **7,820 LOC** |

---

## 9. Related Documents

### Phase 0 Analysis

- **[REDESIGN_AUDIT.md](./REDESIGN_AUDIT.md)** - Complete analysis of current architecture (18 sections, 4,375 lines)
  - Section 2: Module Inventory
  - Section 8: Circular Dependencies & Tight Coupling
  - Section 9: Module Responsibilities & Overlaps
  - Section 10: Shared Utilities & Code Duplication
  - Section 11: Core Package Analysis & Bloat
  - Section 13: Integration Points & API Boundaries
  - Section 15: Technical Debt Analysis (92 markers)
  - Section 17: Dependency Visualizations (3 Graphviz diagrams)

### Phase 0 Design

- **[TARGET_DIRECTORY_STRUCTURE.md](./TARGET_DIRECTORY_STRUCTURE.md)** - Complete directory structure design
- **[CORE_PACKAGE_BOUNDARIES.md](./CORE_PACKAGE_BOUNDARIES.md)** - Core package boundaries, APIs, import rules
- **[ARCHITECTURE_COMPONENTS_DESIGN.md](./ARCHITECTURE_COMPONENTS_DESIGN.md)** - 6 architecture components

### New Documentation Structure

- **[docs/README.md](../README.md)** - Master documentation index
- **[docs/architecture/](../architecture/)** - Architecture documentation (5 files)
- **[docs/development/](../development/)** - Development guides (5 files)
- **[docs/api/](../api/)** - API reference (2 files)
- **[docs/guides/](../guides/)** - User guides (3 files)

---

## 10. Next Steps

### Immediate (Week 3)

1. **Task 0.3.1**: Create Master Task Breakdown (300+ implementation tasks)
2. **Task 0.3.2**: Define Success Metrics Per Phase
3. **Issue #239**: Create REDESIGN_SPECIFICATION.md
4. **Issue #251**: Regenerate AI documentation

### Phase 1 Kickoff (Week 4)

1. Begin core package refactoring
2. Create `internal/*` package structure
3. Extract code from monolithic `core/`
4. Move misplaced files

### Long-term

1. Complete all 4 migration phases (9 weeks)
2. Achieve all success metrics
3. Zero technical debt
4. Production-ready architecture

---

## Appendices

### A. Completed Phase 0 Tasks

✅ **Analysis Tasks** (8 tasks):
- 0.1.1: Map Module Dependencies
- 0.1.2: Circular Dependencies & Tight Coupling
- 0.1.3: Module Responsibilities & Overlaps
- 0.1.4: Shared Utilities & Code Duplication
- 0.1.5: Core Package Bloat Analysis
- 0.1.6: Integration Points & API Boundaries
- 0.1.7: Technical Debt Analysis (TODO/FIXME markers)
- 0.1.8: Dependency Graph Visualizations

✅ **Design Tasks** (10 tasks):
- 0.1.10: Clean Up Old Documentation & Create New Structure
- 0.2.1: Design New Directory Structure
- 0.2.2: Define Core Package Boundaries
- 0.2.3: Design Module Abstraction Layer
- 0.2.4: Design Plugin System Boundaries
- 0.2.5: Design Component Communication Protocol
- 0.2.6: Design Error Handling Strategy
- 0.2.7: Design Configuration System Architecture
- 0.2.8: Design Logging & Observability Layer

✅ **Deliverables** (2 complete):
- REDESIGN_AUDIT.md (Issue #237)
- REDESIGN_ARCHITECTURE.md (Issue #238 - this document)

**Total**: 19 of 28 Phase 0 tasks completed (68%)

### B. Glossary

- **AST**: Abstract Syntax Tree
- **DAG**: Directed Acyclic Graph
- **MVCC**: Multi-Version Concurrency Control
- **RPC**: Remote Procedure Call
- **LOC**: Lines of Code
- **SRP**: Single Responsibility Principle

---

*End of GoMeta-HTTP Redesign Architecture*

**Version**: 1.0
**Date**: November 7, 2025
**Authors**: Phase 0 Architecture Team
**Status**: Complete ✅
