# Target Directory Structure Design

**Task**: 0.2.1 (Issue #235) | **Status**: ✅ Complete | **Date**: November 7, 2025

## Overview

This document defines the target directory structure for GoMeta-HTTP after Phase 0 refactoring. The new structure addresses issues identified in REDESIGN_AUDIT.md including code duplication, god objects, and unclear package boundaries.

---

## Design Principles

1. **Clear Separation of Concerns**: Each package has a single, well-defined responsibility
2. **Modular Organization**: Core functionality split into cohesive subpackages
3. **Shared Utilities**: Common code extracted to pkg/utils/
4. **Layered Architecture**: Clear dependency flow from foundation to application
5. **Domain-Driven Design**: Internal packages organized by domain concept

---

## Current Structure (Before Refactoring)

```
GoMeta-HTTP/
├── cmd/
│   ├── gometa/         # Main CLI (1,200 LOC)
│   └── testgen/        # Test generator (600 LOC)
├── core/               # Core framework (16 files, 3,153 LOC) ⚠️ TOO LARGE
│   ├── runtime.go      # God object (300 LOC)
│   ├── context.go
│   ├── config.go       # Too large (600 LOC)
│   ├── validators.go   # Misplaced ❌
│   ├── cli_output.go   # Misplaced ❌
│   └── ...
├── modules/            # 12 modules (38,738 LOC)
│   ├── parser/
│   ├── generator/
│   └── ...
├── plugins/            # Plugin examples
├── sdk/                # SDK utilities
├── tests/              # Integration tests
└── e2e/                # End-to-end tests
```

**Problems**:
- Core package has 12 different concerns (too bloated)
- Misplaced files (validators.go, cli_output.go in core)
- Code duplication (~2,850 lines)
- God objects (Runtime, PluginManager, Scaffolder)
- No shared utilities package

---

## Target Structure (After Refactoring)

```
GoMeta-HTTP/
├── cmd/                          # Entry points
│   ├── gometa/                  # Main CLI
│   │   ├── main.go
│   │   ├── root.go
│   │   ├── compile.go
│   │   ├── init.go
│   │   └── version.go
│   └── testgen/                 # Test generator
│       └── main.go
│
├── core/                         # Core framework (simplified, ~500 LOC)
│   ├── module.go                # Module interface (100 LOC)
│   ├── lifecycle.go             # Lifecycle hooks (100 LOC)
│   ├── base_module.go           # Base module implementation (150 LOC)
│   ├── base_config.go           # Base configuration (150 LOC)
│   └── errors.go                # Core error types
│
├── internal/                     # Core implementation (private packages)
│   ├── runtime/                 # Runtime orchestration (~400 LOC)
│   │   ├── runtime.go           # High-level orchestrator (200 LOC)
│   │   ├── executor.go          # Execution logic (200 LOC)
│   │   └── runtime_test.go
│   │
│   ├── registry/                # Module registration (~300 LOC)
│   │   ├── registry.go          # Module registry (200 LOC)
│   │   ├── generic.go           # Generic registry (100 LOC)
│   │   └── registry_test.go
│   │
│   ├── pipeline/                # Pipeline execution (~500 LOC)
│   │   ├── stage.go             # Stage management (250 LOC)
│   │   ├── coordinator.go       # Stage coordination (250 LOC)
│   │   └── pipeline_test.go
│   │
│   ├── context/                 # Context management (~500 LOC)
│   │   ├── context.go           # Context implementation (200 LOC)
│   │   ├── keys.go              # Typed context keys (50 LOC)
│   │   ├── transaction.go       # MVCC transactions (250 LOC)
│   │   └── context_test.go
│   │
│   ├── events/                  # Event system (~400 LOC)
│   │   ├── eventbus.go          # Event bus implementation (300 LOC)
│   │   ├── types.go             # Event type definitions (100 LOC)
│   │   └── eventbus_test.go
│   │
│   ├── config/                  # Configuration (~600 LOC)
│   │   ├── config.go            # Config struct (150 LOC)
│   │   ├── loader.go            # YAML loading (200 LOC)
│   │   ├── defaults.go          # Default values (150 LOC)
│   │   ├── schema.go            # JSON schema validation (100 LOC)
│   │   └── config_test.go
│   │
│   ├── dag/                     # Dependency resolution (~400 LOC)
│   │   ├── graph.go             # DAG implementation (200 LOC)
│   │   ├── sort.go              # Topological sort (Kahn's) (200 LOC)
│   │   └── dag_test.go
│   │
│   └── logger/                  # Logging (~200 LOC)
│       ├── logger.go            # Logger interface (50 LOC)
│       ├── adapter.go           # Slog adapter (150 LOC)
│       └── logger_test.go
│
├── pkg/                          # Public utilities
│   ├── utils/                   # Shared utilities
│   │   ├── strings/             # String utilities
│   │   │   ├── conversion.go   # CamelCase, snake_case, etc.
│   │   │   ├── pluralize.go    # Pluralization
│   │   │   └── template.go     # Template variable formatting
│   │   │
│   │   ├── files/               # File utilities
│   │   │   ├── exists.go       # Existence checks
│   │   │   ├── create.go       # Directory creation
│   │   │   ├── paths.go        # Path manipulation
│   │   │   └── backup.go       # Backup management
│   │   │
│   │   ├── validation/          # Validation helpers
│   │   │   ├── names.go        # Name validation
│   │   │   ├── paths.go        # Path validation
│   │   │   ├── urls.go         # URL validation
│   │   │   └── required.go     # Required field checks
│   │   │
│   │   └── types/               # Type conversion utilities
│   │       ├── conversion.go   # String to type mapping
│   │       ├── defaults.go     # Default value handling
│   │       └── nil.go          # Nil checks
│   │
│   └── validator/               # Validation module (moved from core)
│       ├── validator.go         # Module-specific validators
│       └── validator_test.go
│
├── modules/                      # Feature modules (refactored)
│   ├── parser/                  # YAML parsing (3,453 LOC)
│   │   ├── parser.go
│   │   ├── yaml.go
│   │   ├── ast.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── parser_test.go
│   │
│   ├── template/                # Template engine (1,792 LOC)
│   │   ├── template.go
│   │   ├── engine.go
│   │   ├── builtin.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── template_test.go
│   │
│   ├── builder/                 # AST transformation (1,416 LOC)
│   │   ├── builder.go
│   │   ├── transformer.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── builder_test.go
│   │
│   ├── plugin/                  # Plugin system (9,427 LOC) ⚠️ NEEDS SPLIT
│   │   ├── plugin.go            # Module interface
│   │   ├── manager.go           # Plugin manager (refactored, <500 LOC)
│   │   ├── loader.go            # Plugin loading logic
│   │   ├── lifecycle.go         # Lifecycle management
│   │   ├── rpc.go               # RPC communication
│   │   ├── hotreload.go         # Hot reload logic
│   │   ├── health.go            # Health monitoring
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── plugin_test.go
│   │
│   ├── generator/               # Code generation (5,024 LOC)
│   │   ├── generator.go
│   │   ├── planner.go
│   │   ├── executor.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── generator_test.go
│   │
│   ├── policy/                  # Auth/authz (3,345 LOC)
│   │   ├── policy.go
│   │   ├── engine.go
│   │   ├── middleware.go
│   │   ├── jwt.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── policy_test.go
│   │
│   ├── admin/                   # Admin panel (1,641 LOC)
│   │   ├── admin.go
│   │   ├── generator.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── admin_test.go
│   │
│   ├── cli/                     # CLI scaffolding (1,057 LOC)
│   │   ├── cli.go
│   │   ├── registry.go
│   │   ├── output.go            # Moved from core/cli_output.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── cli_test.go
│   │
│   ├── scaffold/                # Project scaffolding (5,998 LOC) ⚠️ NEEDS REFACTOR
│   │   ├── scaffold.go          # Main scaffolding module
│   │   ├── templates.go         # Template management
│   │   ├── generator.go         # File generation
│   │   ├── server.go            # Server generation (refactored, <1000 LOC)
│   │   ├── routes.go            # Route generation
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── scaffold_test.go
│   │
│   ├── commandreg/              # Command registration (2,447 LOC)
│   │   ├── commandreg.go
│   │   ├── cobra_generator.go
│   │   ├── kingpin_generator.go
│   │   ├── urfave_generator.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── commandreg_test.go
│   │
│   ├── compiler/                # Build pipeline (1,164 LOC)
│   │   ├── compiler.go
│   │   ├── builder.go
│   │   ├── config.go            # Uses core.BaseConfig
│   │   └── compiler_test.go
│   │
│   └── migration/               # Database migrations (4,810 LOC)
│       ├── migration.go
│       ├── generator.go
│       ├── runner.go
│       ├── config.go            # Uses core.BaseConfig
│       └── migration_test.go
│
├── plugins/                      # Plugin examples
│   └── events/                  # Event plugin example
│       └── main.go
│
├── sdk/                          # SDK utilities
│   ├── generator/               # Generator SDK
│   │   ├── scaffold.go
│   │   └── templates.go
│   ├── plugin/                  # Plugin SDK
│   │   ├── plugin.go
│   │   └── rpc.go
│   └── docgen/                  # Documentation generator
│       └── extractor.go
│
├── tests/                        # Integration tests
│   ├── integration/
│   │   ├── pipeline_test.go
│   │   └── module_test.go
│   └── helpers/                 # Test helpers
│       ├── context.go
│       └── ast.go
│
├── e2e/                          # End-to-end tests
│   ├── framework.go
│   └── compile_test.go
│
├── docs/                         # Documentation (new structure from 0.1.10)
│   ├── README.md                # Master index
│   ├── architecture/            # Architecture docs
│   ├── development/             # Development guides
│   ├── api/                     # API reference
│   ├── guides/                  # User guides
│   └── refactoring/             # Phase 0 analysis
│
├── .github/                      # GitHub configuration
│   └── workflows/               # CI/CD workflows
│
├── .archive/                     # Archived files (not in git)
├── .tmp/                         # Temporary files (not in git)
├── bin/                          # Compiled binaries (not in git)
│
├── go.mod
├── go.sum
├── README.md
├── LICENSE
└── CONTRIBUTING.md
```

---

## Package Purposes

### Core Packages

| Package | Purpose | Size | Dependencies |
|---------|---------|------|--------------|
| `core/` | Public module interface, base types | ~500 LOC | None |
| `internal/runtime/` | Module orchestration | ~400 LOC | registry, pipeline, dag |
| `internal/registry/` | Module registration | ~300 LOC | None |
| `internal/pipeline/` | Stage-based execution | ~500 LOC | context, events |
| `internal/context/` | Shared state management | ~500 LOC | None |
| `internal/events/` | Event bus (pub/sub) | ~400 LOC | None |
| `internal/config/` | Configuration loading | ~600 LOC | None |
| `internal/dag/` | Dependency resolution | ~400 LOC | None |
| `internal/logger/` | Logging interface | ~200 LOC | None |

### Public Utilities

| Package | Purpose | Size | Dependencies |
|---------|---------|------|--------------|
| `pkg/utils/strings/` | String utilities | ~200 LOC | None |
| `pkg/utils/files/` | File utilities | ~300 LOC | None |
| `pkg/utils/validation/` | Validation helpers | ~200 LOC | None |
| `pkg/utils/types/` | Type conversion | ~150 LOC | None |
| `pkg/validator/` | Module validators | ~250 LOC | None |

### Feature Modules

| Module | Purpose | Size | Dependencies |
|--------|---------|------|--------------|
| `modules/parser/` | YAML parsing, AST | 3,453 LOC | None |
| `modules/template/` | Template engine | 1,792 LOC | None |
| `modules/builder/` | AST transformation | 1,416 LOC | None |
| `modules/plugin/` | Plugin system | 9,427 LOC | None |
| `modules/generator/` | Code generation | 5,024 LOC | parser, template |
| `modules/policy/` | Auth/authz | 3,345 LOC | parser |
| `modules/admin/` | Admin panel | 1,641 LOC | parser |
| `modules/cli/` | CLI scaffolding | 1,057 LOC | parser |
| `modules/scaffold/` | Project scaffolding | 5,998 LOC | generator |
| `modules/commandreg/` | Command registration | 2,447 LOC | None |
| `modules/compiler/` | Build pipeline | 1,164 LOC | generator |
| `modules/migration/` | DB migrations | 4,810 LOC | parser |

---

## Migration Plan

### Phase 1: Core Refactoring (Weeks 1-2)

**Split core/ package**:

1. Create `internal/` directory structure
2. Extract `internal/runtime/` from `core/runtime.go`
3. Extract `internal/registry/` from `core/registry.go`
4. Extract `internal/pipeline/` from `core/stage.go`
5. Extract `internal/context/` from `core/context.go` + `core/transaction.go`
6. Extract `internal/events/` from `core/eventbus.go`
7. Extract `internal/config/` from `core/config.go`
8. Extract `internal/dag/` from `core/dag.go`
9. Extract `internal/logger/` from `core/logger.go`
10. Leave only public interfaces in `core/`

**Move misplaced files**:
- `core/validators.go` → `pkg/validator/validator.go`
- `core/cli_output.go` → `modules/cli/output.go`
- `core/helpers.go` → `pkg/utils/*`

### Phase 2: Shared Utilities (Week 3)

**Create pkg/utils/**:

1. Extract string utilities from modules
2. Extract file utilities from generator + scaffold
3. Extract validation helpers from parser + builder
4. Extract type conversion from multiple modules
5. Update all modules to use shared utilities

### Phase 3: Module Refactoring (Weeks 4-8)

**Refactor large modules**:

1. **plugin/** - Split into smaller files:
   - manager.go → manager.go (orchestration only)
   - loader.go (loading logic)
   - lifecycle.go (lifecycle management)
   - rpc.go (RPC communication)
   - hotreload.go (hot reload)
   - health.go (monitoring)

2. **scaffold/** - Refactor god object:
   - scaffold.go → orchestration
   - templates.go → template management
   - generator.go → file generation
   - server.go → refactor (reduce from 1000+ LOC)
   - routes.go → route generation

3. **All modules** - Use base types:
   - Extend `core.BaseModule` for common methods
   - Use `core.BaseConfig` for configuration
   - Remove duplicated boilerplate

---

## Benefits of New Structure

### Before (Current)
- **Core package**: 16 files, 3,153 LOC, 12 concerns
- **Code duplication**: ~2,850 lines
- **God objects**: Runtime (300 LOC), PluginManager, Scaffolder
- **Misplaced code**: validators.go, cli_output.go in core
- **No shared utilities**: Duplication across modules

### After (Target)
- **Core package**: 5 files, ~500 LOC, 1 concern (public interface)
- **Internal packages**: 9 packages, clear boundaries
- **Shared utilities**: pkg/utils/ reduces duplication by 70%
- **Proper placement**: All code in appropriate packages
- **Base types**: BaseModule, BaseConfig reduce boilerplate

### Metrics Improvement
- **Core LOC**: 3,153 → ~500 (-84%)
- **Duplicated code**: ~2,850 → ~800 (-70%)
- **God objects**: 3 → 0 (-100%)
- **Package cohesion**: 55/100 → 85/100 (+30 points)
- **Navigability**: Hard → Easy

---

## Verification Checklist

- [x] All 12 modules have defined location
- [x] Core split into cohesive subpackages
- [x] Shared utilities extracted to pkg/
- [x] Misplaced files relocated
- [x] Clear dependency flow (no cycles)
- [x] Each package has single responsibility
- [x] LOC counts estimated per package
- [x] Migration plan defined
- [x] Benefits quantified

---

## Related Documents

- [REDESIGN_AUDIT.md](./REDESIGN_AUDIT.md) - Analysis that informed this design
- [Section 10: Code Duplication](./REDESIGN_AUDIT.md#10-shared-utilities--code-duplication)
- [Section 11: Core Package Bloat](./REDESIGN_AUDIT.md#11-core-package-analysis--bloat)
- [New Documentation Structure](../README.md)

---

*End of Target Directory Structure Design*
