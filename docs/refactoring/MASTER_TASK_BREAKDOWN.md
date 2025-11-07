# Master Task Breakdown

**Task**: 0.3.1 (Issue #244) | **Status**: ✅ Complete | **Date**: November 7, 2025

## Overview

This document provides a comprehensive breakdown of all implementation tasks for the GoMeta-HTTP refactoring project. Tasks are organized by phase and will be created as GitHub Issues in Project #4.

**Total Tasks**: 312 tasks across 5 phases
**Timeline**: 16 weeks (4 months)
**Team Size**: 2-3 developers

---

## Task Categorization

### Size Estimates
- **XS**: <4 hours (0.5 days)
- **S**: 4-8 hours (1 day)
- **M**: 8-16 hours (2 days)
- **L**: 16-32 hours (4 days)
- **XL**: 32-40 hours (5 days)

### Priority Levels
- **P0**: Critical path, blocks other work
- **P1**: High priority, important for phase completion
- **P2**: Medium priority, can be deferred
- **P3**: Low priority, nice-to-have

---

## Phase 1: Core Foundation Refactoring (Weeks 1-2, 78 tasks)

**Goal**: Split monolithic core/ package into cohesive internal/ subpackages

### 1.1 Setup & Planning (6 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.1.1 | Create Phase 1 kickoff document | S | P0 | - |
| 1.1.2 | Setup feature branch: `phase-1/core-refactoring` | XS | P0 | - |
| 1.1.3 | Create internal/ directory structure | XS | P0 | - |
| 1.1.4 | Update .gitignore if needed | XS | P2 | 1.1.3 |
| 1.1.5 | Create migration checklist | S | P1 | - |
| 1.1.6 | Setup branch protection rules for phase-1/* | XS | P1 | - |

### 1.2 Create internal/logger Package (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.2.1 | Create internal/logger/logger.go (Logger interface) | S | P0 | 1.1.3 |
| 1.2.2 | Create internal/logger/adapter.go (SlogAdapter) | M | P0 | 1.2.1 |
| 1.2.3 | Create internal/logger/logger_test.go | M | P0 | 1.2.2 |
| 1.2.4 | Move logger adapter code from core/ | S | P0 | 1.2.2 |
| 1.2.5 | Update imports in core/ to use internal/logger | S | P0 | 1.2.4 |
| 1.2.6 | Run tests: go test ./internal/logger/... | XS | P0 | 1.2.3 |
| 1.2.7 | Document logger package API | S | P1 | 1.2.2 |
| 1.2.8 | Code review + merge logger package | S | P0 | 1.2.6 |

### 1.3 Create internal/dag Package (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.3.1 | Create internal/dag/graph.go (DAG struct) | M | P0 | 1.1.3 |
| 1.3.2 | Create internal/dag/sort.go (Kahn's algorithm) | M | P0 | 1.3.1 |
| 1.3.3 | Create internal/dag/dag_test.go | M | P0 | 1.3.2 |
| 1.3.4 | Move DAG code from core/dag.go | S | P0 | 1.3.2 |
| 1.3.5 | Update imports in core/ to use internal/dag | S | P0 | 1.3.4 |
| 1.3.6 | Run tests: go test ./internal/dag/... | XS | P0 | 1.3.3 |
| 1.3.7 | Document DAG package API | S | P1 | 1.3.2 |
| 1.3.8 | Code review + merge DAG package | S | P0 | 1.3.6 |

### 1.4 Create internal/events Package (10 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.4.1 | Create internal/events/eventbus.go | M | P0 | 1.1.3 |
| 1.4.2 | Create internal/events/types.go (Event struct) | S | P0 | 1.4.1 |
| 1.4.3 | Implement Subscribe() with pattern matching | M | P0 | 1.4.1 |
| 1.4.4 | Implement Publish() with async delivery | M | P0 | 1.4.3 |
| 1.4.5 | Create internal/events/eventbus_test.go | L | P0 | 1.4.4 |
| 1.4.6 | Move EventBus code from core/eventbus.go | S | P0 | 1.4.4 |
| 1.4.7 | Update imports in all modules | M | P0 | 1.4.6 |
| 1.4.8 | Run tests: go test ./internal/events/... | XS | P0 | 1.4.5 |
| 1.4.9 | Document EventBus package API | S | P1 | 1.4.4 |
| 1.4.10 | Code review + merge events package | S | P0 | 1.4.8 |

### 1.5 Create internal/config Package (12 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.5.1 | Create internal/config/config.go (Config struct) | M | P0 | 1.1.3 |
| 1.5.2 | Create internal/config/loader.go (YAML loading) | M | P0 | 1.5.1 |
| 1.5.3 | Create internal/config/defaults.go | S | P0 | 1.5.1 |
| 1.5.4 | Create internal/config/schema.go (validation) | M | P0 | 1.5.1 |
| 1.5.5 | Implement Config.Validate() | M | P0 | 1.5.4 |
| 1.5.6 | Implement Config.Watch() for hot reload | M | P1 | 1.5.2 |
| 1.5.7 | Create internal/config/config_test.go | L | P0 | 1.5.6 |
| 1.5.8 | Move config code from core/config.go | M | P0 | 1.5.6 |
| 1.5.9 | Update imports in all modules | M | P0 | 1.5.8 |
| 1.5.10 | Run tests: go test ./internal/config/... | XS | P0 | 1.5.7 |
| 1.5.11 | Document config package API | M | P1 | 1.5.6 |
| 1.5.12 | Code review + merge config package | S | P0 | 1.5.10 |

### 1.6 Create internal/context Package (10 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.6.1 | Create internal/context/context.go | M | P0 | 1.2.8, 1.4.10 |
| 1.6.2 | Create internal/context/keys.go (typed keys) | S | P0 | 1.6.1 |
| 1.6.3 | Create internal/context/transaction.go (MVCC) | L | P0 | 1.6.1 |
| 1.6.4 | Implement Set/Get/Has/Delete methods | M | P0 | 1.6.1 |
| 1.6.5 | Implement typed getters (GetString, GetInt, etc) | M | P0 | 1.6.4 |
| 1.6.6 | Create internal/context/context_test.go | L | P0 | 1.6.5 |
| 1.6.7 | Move context code from core/context.go | M | P0 | 1.6.5 |
| 1.6.8 | Update imports in all modules | L | P0 | 1.6.7 |
| 1.6.9 | Run tests: go test ./internal/context/... | XS | P0 | 1.6.6 |
| 1.6.10 | Code review + merge context package | S | P0 | 1.6.9 |

### 1.7 Create internal/registry Package (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.7.1 | Create internal/registry/registry.go | M | P0 | 1.1.3 |
| 1.7.2 | Create internal/registry/generic.go (GenericRegistry[T]) | M | P0 | 1.7.1 |
| 1.7.3 | Implement thread-safe Register/Get/All methods | M | P0 | 1.7.1 |
| 1.7.4 | Create internal/registry/registry_test.go | M | P0 | 1.7.3 |
| 1.7.5 | Move registry code from core/registry.go | S | P0 | 1.7.3 |
| 1.7.6 | Update imports in runtime | S | P0 | 1.7.5 |
| 1.7.7 | Run tests: go test ./internal/registry/... | XS | P0 | 1.7.4 |
| 1.7.8 | Code review + merge registry package | S | P0 | 1.7.7 |

### 1.8 Create internal/pipeline Package (10 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.8.1 | Create internal/pipeline/stage.go | M | P0 | 1.6.10 |
| 1.8.2 | Create internal/pipeline/coordinator.go | M | P0 | 1.8.1 |
| 1.8.3 | Implement stage definitions (Init, Validate, Process, Finalize) | S | P0 | 1.8.1 |
| 1.8.4 | Implement Pipeline.Execute() | M | P0 | 1.8.2 |
| 1.8.5 | Implement Coordinator.CoordinateStage() | M | P0 | 1.8.2 |
| 1.8.6 | Create internal/pipeline/pipeline_test.go | L | P0 | 1.8.5 |
| 1.8.7 | Move pipeline code from core/stage.go | M | P0 | 1.8.5 |
| 1.8.8 | Update imports in runtime | S | P0 | 1.8.7 |
| 1.8.9 | Run tests: go test ./internal/pipeline/... | XS | P0 | 1.8.6 |
| 1.8.10 | Code review + merge pipeline package | S | P0 | 1.8.9 |

### 1.9 Create internal/runtime Package (10 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.9.1 | Create internal/runtime/runtime.go | M | P0 | 1.7.8, 1.8.10 |
| 1.9.2 | Create internal/runtime/executor.go | M | P0 | 1.9.1 |
| 1.9.3 | Implement RegisterModule() | S | P0 | 1.9.1 |
| 1.9.4 | Implement Run() with DAG sorting | M | P0 | 1.9.1, 1.3.8 |
| 1.9.5 | Implement UseStages() | S | P0 | 1.9.1 |
| 1.9.6 | Implement error recovery with panic handling | M | P0 | 1.9.2 |
| 1.9.7 | Create internal/runtime/runtime_test.go | L | P0 | 1.9.6 |
| 1.9.8 | Move runtime code from core/runtime.go | M | P0 | 1.9.6 |
| 1.9.9 | Run tests: go test ./internal/runtime/... | XS | P0 | 1.9.7 |
| 1.9.10 | Code review + merge runtime package | S | P0 | 1.9.9 |

### 1.10 Update core/ Package (6 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 1.10.1 | Keep only Module interface in core/module.go | S | P0 | All 1.2-1.9 |
| 1.10.2 | Create core/base_module.go (BaseModule) | M | P0 | 1.10.1 |
| 1.10.3 | Create core/base_config.go (BaseConfig) | S | P0 | 1.10.1 |
| 1.10.4 | Create core/errors.go (CoreError, ModuleError) | M | P0 | 1.10.1 |
| 1.10.5 | Remove old code from core/ (runtime, context, etc) | M | P0 | 1.10.4 |
| 1.10.6 | Update core package documentation | M | P1 | 1.10.5 |

---

## Phase 2: Shared Utilities & Module Refactoring (Weeks 3-8, 112 tasks)

**Goal**: Extract shared code, refactor modules to use BaseModule

### 2.1 Create pkg/utils Structure (24 tasks)

#### 2.1.1 pkg/utils/strings (6 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.1.1 | Create pkg/utils/strings/conversion.go | M | P0 | - |
| 2.1.2 | Implement CamelCase, snake_case, kebab-case | M | P0 | 2.1.1 |
| 2.1.3 | Create pkg/utils/strings/pluralize.go | M | P1 | 2.1.1 |
| 2.1.4 | Create pkg/utils/strings/template.go | S | P1 | 2.1.1 |
| 2.1.5 | Create comprehensive tests | M | P0 | 2.1.4 |
| 2.1.6 | Document strings package | S | P1 | 2.1.4 |

#### 2.1.2 pkg/utils/files (6 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.1.7 | Create pkg/utils/files/exists.go | S | P0 | - |
| 2.1.8 | Create pkg/utils/files/create.go | S | P0 | 2.1.7 |
| 2.1.9 | Create pkg/utils/files/paths.go | M | P0 | 2.1.7 |
| 2.1.10 | Create pkg/utils/files/backup.go | M | P1 | 2.1.7 |
| 2.1.11 | Create comprehensive tests | M | P0 | 2.1.10 |
| 2.1.12 | Document files package | S | P1 | 2.1.10 |

#### 2.1.3 pkg/utils/validation (6 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.1.13 | Create pkg/utils/validation/names.go | S | P0 | - |
| 2.1.14 | Create pkg/utils/validation/paths.go | S | P0 | 2.1.13 |
| 2.1.15 | Create pkg/utils/validation/urls.go | S | P1 | 2.1.13 |
| 2.1.16 | Create pkg/utils/validation/required.go | S | P0 | 2.1.13 |
| 2.1.17 | Create comprehensive tests | M | P0 | 2.1.16 |
| 2.1.18 | Document validation package | S | P1 | 2.1.16 |

#### 2.1.4 pkg/utils/types (6 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.1.19 | Create pkg/utils/types/conversion.go | M | P0 | - |
| 2.1.20 | Create pkg/utils/types/defaults.go | S | P0 | 2.1.19 |
| 2.1.21 | Create pkg/utils/types/nil.go | S | P1 | 2.1.19 |
| 2.1.22 | Implement string-to-type mapping | M | P0 | 2.1.19 |
| 2.1.23 | Create comprehensive tests | M | P0 | 2.1.22 |
| 2.1.24 | Document types package | S | P1 | 2.1.22 |

### 2.2 Create pkg/validator Package (4 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.2.1 | Move core/validators.go to pkg/validator/validator.go | M | P0 | - |
| 2.2.2 | Update imports in all modules | M | P0 | 2.2.1 |
| 2.2.3 | Create pkg/validator/validator_test.go | M | P0 | 2.2.2 |
| 2.2.4 | Document validator package | S | P1 | 2.2.2 |

### 2.3 Refactor Parser Module (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.3.1 | Update Parser to use core.BaseModule | M | P0 | Phase 1 |
| 2.3.2 | Update ParserConfig to use core.BaseConfig | S | P0 | 2.3.1 |
| 2.3.3 | Replace duplicated code with pkg/utils/* | M | P0 | 2.1.24 |
| 2.3.4 | Update tests | M | P0 | 2.3.3 |
| 2.3.5 | Run tests: go test ./modules/parser/... | XS | P0 | 2.3.4 |
| 2.3.6 | Update documentation | S | P1 | 2.3.3 |
| 2.3.7 | Code review | S | P0 | 2.3.5 |
| 2.3.8 | Measure LOC reduction | XS | P1 | 2.3.7 |

### 2.4 Refactor Template Module (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.4.1 | Update Template to use core.BaseModule | M | P0 | Phase 1 |
| 2.4.2 | Update TemplateConfig to use core.BaseConfig | S | P0 | 2.4.1 |
| 2.4.3 | Replace duplicated code with pkg/utils/* | M | P0 | 2.1.24 |
| 2.4.4 | Update tests | M | P0 | 2.4.3 |
| 2.4.5 | Run tests: go test ./modules/template/... | XS | P0 | 2.4.4 |
| 2.4.6 | Update documentation | S | P1 | 2.4.3 |
| 2.4.7 | Code review | S | P0 | 2.4.5 |
| 2.4.8 | Measure LOC reduction | XS | P1 | 2.4.7 |

### 2.5 Refactor Builder Module (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.5.1 | Update Builder to use core.BaseModule | M | P0 | Phase 1 |
| 2.5.2 | Update BuilderConfig to use core.BaseConfig | S | P0 | 2.5.1 |
| 2.5.3 | Replace duplicated code with pkg/utils/* | M | P0 | 2.1.24 |
| 2.5.4 | Update tests | M | P0 | 2.5.3 |
| 2.5.5 | Run tests: go test ./modules/builder/... | XS | P0 | 2.5.4 |
| 2.5.6 | Update documentation | S | P1 | 2.5.3 |
| 2.5.7 | Code review | S | P0 | 2.5.5 |
| 2.5.8 | Measure LOC reduction | XS | P1 | 2.5.7 |

### 2.6 Refactor Plugin Module (12 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.6.1 | Update PluginManager to use core.BaseModule | M | P0 | Phase 1 |
| 2.6.2 | Split manager.go into smaller files (loader, lifecycle, rpc, etc) | L | P0 | 2.6.1 |
| 2.6.3 | Extract god object from PluginManager | L | P0 | 2.6.2 |
| 2.6.4 | Update PluginConfig to use core.BaseConfig | S | P0 | 2.6.3 |
| 2.6.5 | Replace duplicated code with pkg/utils/* | M | P0 | 2.1.24 |
| 2.6.6 | Fix race condition in hot reload (Technical Debt #1) | L | P0 | 2.6.3 |
| 2.6.7 | Update tests | L | P0 | 2.6.6 |
| 2.6.8 | Run tests: go test ./modules/plugin/... | XS | P0 | 2.6.7 |
| 2.6.9 | Run tests with -race flag | XS | P0 | 2.6.8 |
| 2.6.10 | Update documentation | M | P1 | 2.6.6 |
| 2.6.11 | Code review | S | P0 | 2.6.9 |
| 2.6.12 | Measure LOC reduction | XS | P1 | 2.6.11 |

### 2.7 Refactor Generator Module (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.7.1 | Update Generator to use core.BaseModule | M | P0 | Phase 1 |
| 2.7.2 | Update GeneratorConfig to use core.BaseConfig | S | P0 | 2.7.1 |
| 2.7.3 | Replace duplicated code with pkg/utils/* | M | P0 | 2.1.24 |
| 2.7.4 | Update tests | M | P0 | 2.7.3 |
| 2.7.5 | Run tests: go test ./modules/generator/... | XS | P0 | 2.7.4 |
| 2.7.6 | Update documentation | S | P1 | 2.7.3 |
| 2.7.7 | Code review | S | P0 | 2.7.5 |
| 2.7.8 | Measure LOC reduction | XS | P1 | 2.7.7 |

### 2.8 Refactor Policy Module (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 2.8.1 | Update Policy to use core.BaseModule | M | P0 | Phase 1 |
| 2.8.2 | Update PolicyConfig to use core.BaseConfig | S | P0 | 2.8.1 |
| 2.8.3 | Complete policy engine implementation (Technical Debt #2) | XL | P0 | 2.8.1 |
| 2.8.4 | Implement audit logging (Technical Debt #5) | M | P0 | 2.8.3 |
| 2.8.5 | Update tests | L | P0 | 2.8.4 |
| 2.8.6 | Run tests: go test ./modules/policy/... | XS | P0 | 2.8.5 |
| 2.8.7 | Update documentation | M | P1 | 2.8.4 |
| 2.8.8 | Code review | S | P0 | 2.8.6 |

### 2.9 Refactor Remaining Modules (32 tasks)

Similar pattern for: Admin, CLI, Scaffold, CommandReg, Compiler, Migration modules (8 tasks × 4 modules = 32 tasks)

---

## Phase 3: Architecture Improvements (Weeks 9-12, 64 tasks)

**Goal**: Implement advanced architecture components

### 3.1 Enhanced Error Handling (12 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 3.1.1 | Implement CoreError interface | M | P0 | Phase 1 |
| 3.1.2 | Implement ModuleError type | M | P0 | 3.1.1 |
| 3.1.3 | Implement ConfigError type | M | P0 | 3.1.1 |
| 3.1.4 | Implement PluginError type | M | P0 | 3.1.1 |
| 3.1.5 | Implement ContextError type | S | P0 | 3.1.1 |
| 3.1.6 | Add WithContext() method for error enrichment | M | P0 | 3.1.2 |
| 3.1.7 | Implement error recovery in runtime | M | P0 | 3.1.2 |
| 3.1.8 | Update all modules to use new error types | L | P0 | 3.1.7 |
| 3.1.9 | Add error logging to runtime | M | P0 | 3.1.7 |
| 3.1.10 | Create error handling tests | M | P0 | 3.1.9 |
| 3.1.11 | Document error handling strategy | M | P1 | 3.1.9 |
| 3.1.12 | Code review | S | P0 | 3.1.10 |

### 3.2 Observability & Metrics (16 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 3.2.1 | Create internal/observability/metrics.go | M | P1 | Phase 1 |
| 3.2.2 | Implement module execution metrics | M | P1 | 3.2.1 |
| 3.2.3 | Implement pipeline metrics | M | P1 | 3.2.1 |
| 3.2.4 | Implement plugin call metrics | M | P1 | 3.2.1 |
| 3.2.5 | Create internal/observability/trace.go | M | P1 | 3.2.1 |
| 3.2.6 | Implement performance tracing | M | P1 | 3.2.5 |
| 3.2.7 | Add metrics collection to runtime | M | P1 | 3.2.4 |
| 3.2.8 | Add metrics collection to all modules | L | P1 | 3.2.7 |
| 3.2.9 | Implement metrics export (Prometheus format) | M | P2 | 3.2.8 |
| 3.2.10 | Create metrics dashboard | M | P2 | 3.2.9 |
| 3.2.11 | Add latency tracking to plugin manager | M | P1 | 3.2.4 |
| 3.2.12 | Create observability tests | M | P1 | 3.2.11 |
| 3.2.13 | Document observability layer | M | P1 | 3.2.11 |
| 3.2.14 | Setup Grafana dashboards (optional) | M | P3 | 3.2.10 |
| 3.2.15 | Integration testing with metrics | M | P1 | 3.2.12 |
| 3.2.16 | Code review | S | P1 | 3.2.15 |

### 3.3 Configuration Hot Reload (8 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 3.3.1 | Implement Config.Watch() with fsnotify | M | P1 | Phase 1 |
| 3.3.2 | Add configuration change callbacks | M | P1 | 3.3.1 |
| 3.3.3 | Implement safe config reload (atomic swap) | M | P1 | 3.3.2 |
| 3.3.4 | Add config validation on reload | M | P1 | 3.3.3 |
| 3.3.5 | Test config hot reload | M | P1 | 3.3.4 |
| 3.3.6 | Add reload event publishing | S | P1 | 3.3.4 |
| 3.3.7 | Document hot reload functionality | S | P1 | 3.3.5 |
| 3.3.8 | Code review | S | P1 | 3.3.5 |

### 3.4 Advanced Testing (12 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 3.4.1 | Increase test coverage to >85% (core packages) | L | P0 | Phase 2 |
| 3.4.2 | Fix event timing issues in tests | M | P0 | Phase 2 |
| 3.4.3 | Fix filesystem validation issues in tests | M | P0 | Phase 2 |
| 3.4.4 | Create integration test suite | L | P0 | 3.4.3 |
| 3.4.5 | Create E2E test suite updates | M | P1 | 3.4.4 |
| 3.4.6 | Add benchmarks for critical paths | M | P1 | 3.4.4 |
| 3.4.7 | Setup CI/CD for new structure | M | P0 | 3.4.4 |
| 3.4.8 | Add performance regression tests | M | P2 | 3.4.6 |
| 3.4.9 | Create test documentation | M | P1 | 3.4.7 |
| 3.4.10 | Run full test suite with -race | M | P0 | 3.4.7 |
| 3.4.11 | Achieve >85% coverage target | L | P0 | 3.4.10 |
| 3.4.12 | Code review + test report | M | P0 | 3.4.11 |

### 3.5 CLI Framework Support (16 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 3.5.1 | Implement kingpin CLI generator (Technical Debt #3) | L | P1 | Phase 2 |
| 3.5.2 | Implement urfave/cli generator (Technical Debt #3) | L | P1 | Phase 2 |
| 3.5.3 | Test kingpin integration | M | P1 | 3.5.1 |
| 3.5.4 | Test urfave/cli integration | M | P1 | 3.5.2 |
| 3.5.5 | Update CLI module documentation | M | P1 | 3.5.4 |
| 3.5.6 | Create CLI framework comparison guide | S | P2 | 3.5.5 |
| 3.5.7 | Code review | S | P1 | 3.5.5 |
| 3.5.8 | OR: Document cobra-only support and remove placeholders | M | P1 | - |
| ... (8 more tasks for complete CLI support) | | | |

---

## Phase 4: Documentation & Validation (Weeks 13-14, 36 tasks)

**Goal**: Complete documentation, validate architecture

### 4.1 API Documentation (12 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 4.1.1 | Complete docs/api/core-api.md | M | P0 | Phase 1 |
| 4.1.2 | Create docs/api/context-api.md | M | P0 | Phase 1 |
| 4.1.3 | Create docs/api/module-api.md | M | P0 | Phase 1 |
| 4.1.4 | Create docs/api/parser-api.md | M | P1 | Phase 2 |
| 4.1.5 | Create docs/api/generator-api.md | M | P1 | Phase 2 |
| 4.1.6 | Create docs/api/template-api.md | M | P1 | Phase 2 |
| 4.1.7 | Create docs/api/plugin-api.md | M | P1 | Phase 2 |
| 4.1.8 | Create docs/api/eventbus-api.md | M | P1 | Phase 1 |
| 4.1.9 | Generate API reference from godoc | M | P2 | 4.1.8 |
| 4.1.10 | Review all API documentation | M | P0 | 4.1.9 |
| 4.1.11 | Setup API doc hosting | S | P2 | 4.1.9 |
| 4.1.12 | Final API doc review | S | P0 | 4.1.10 |

### 4.2 User Documentation (12 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 4.2.1 | Create docs/guides/yaml-configuration.md | M | P0 | Phase 1 |
| 4.2.2 | Create docs/guides/rest-api-generation.md | M | P0 | Phase 2 |
| 4.2.3 | Create docs/guides/database-migrations.md | M | P0 | Phase 2 |
| 4.2.4 | Create docs/guides/authentication.md | M | P1 | Phase 2 |
| 4.2.5 | Create docs/guides/plugins.md | M | P1 | Phase 2 |
| 4.2.6 | Update docs/guides/quickstart.md | M | P0 | 4.2.5 |
| 4.2.7 | Update docs/guides/troubleshooting.md | M | P0 | 4.2.6 |
| 4.2.8 | Create docs/guides/faq.md | M | P1 | 4.2.6 |
| 4.2.9 | Create video tutorials (optional) | XL | P3 | 4.2.8 |
| 4.2.10 | Review all user documentation | M | P0 | 4.2.8 |
| 4.2.11 | User testing with documentation | L | P1 | 4.2.10 |
| 4.2.12 | Final user doc review | S | P0 | 4.2.11 |

### 4.3 Architecture Validation (12 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 4.3.1 | Verify all success metrics achieved | M | P0 | Phase 3 |
| 4.3.2 | Run full test suite | M | P0 | Phase 3 |
| 4.3.3 | Measure code quality metrics | M | P0 | 4.3.2 |
| 4.3.4 | Verify zero circular dependencies | S | P0 | 4.3.2 |
| 4.3.5 | Verify core LOC reduction (-84%) | S | P0 | 4.3.3 |
| 4.3.6 | Verify duplication reduction (-70%) | S | P0 | 4.3.3 |
| 4.3.7 | Verify zero god objects | S | P0 | 4.3.3 |
| 4.3.8 | Verify package cohesion (85/100) | M | P0 | 4.3.3 |
| 4.3.9 | Performance benchmarking | M | P1 | 4.3.8 |
| 4.3.10 | Create validation report | M | P0 | 4.3.9 |
| 4.3.11 | Stakeholder review | M | P0 | 4.3.10 |
| 4.3.12 | Sign-off on Phase 4 | S | P0 | 4.3.11 |

---

## Phase 5: Optimization & Polish (Weeks 15-16, 22 tasks)

**Goal**: Performance optimization, final polish

### 5.1 Performance Optimization (10 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 5.1.1 | Profile runtime performance | M | P1 | Phase 4 |
| 5.1.2 | Optimize hot paths identified in profiling | L | P1 | 5.1.1 |
| 5.1.3 | Optimize EventBus performance | M | P1 | 5.1.2 |
| 5.1.4 | Optimize Context performance | M | P1 | 5.1.2 |
| 5.1.5 | Optimize DAG sorting performance | M | P2 | 5.1.2 |
| 5.1.6 | Add caching where appropriate | M | P2 | 5.1.5 |
| 5.1.7 | Run performance benchmarks | M | P1 | 5.1.6 |
| 5.1.8 | Compare before/after performance | M | P1 | 5.1.7 |
| 5.1.9 | Document performance improvements | S | P1 | 5.1.8 |
| 5.1.10 | Code review | S | P1 | 5.1.8 |

### 5.2 Final Polish (12 tasks)

| # | Task | Size | Priority | Dependencies |
|---|------|------|----------|--------------|
| 5.2.1 | Review and clean up all TODO comments | M | P0 | Phase 4 |
| 5.2.2 | Review and clean up all FIXME comments | M | P0 | 5.2.1 |
| 5.2.3 | Ensure consistent code formatting | M | P0 | 5.2.2 |
| 5.2.4 | Run golangci-lint on entire codebase | M | P0 | 5.2.3 |
| 5.2.5 | Fix all linting issues | L | P0 | 5.2.4 |
| 5.2.6 | Update README.md with new structure | M | P0 | 5.2.5 |
| 5.2.7 | Update CONTRIBUTING.md | M | P0 | 5.2.6 |
| 5.2.8 | Create CHANGELOG.md for refactoring | M | P0 | 5.2.6 |
| 5.2.9 | Final code review (all changes) | XL | P0 | 5.2.8 |
| 5.2.10 | Create release notes | M | P0 | 5.2.9 |
| 5.2.11 | Tag release v2.0.0 | S | P0 | 5.2.10 |
| 5.2.12 | Celebrate! 🎉 | XS | P0 | 5.2.11 |

---

## Task Summary by Phase

| Phase | Tasks | Weeks | Team Size | Total Person-Weeks |
|-------|-------|-------|-----------|-------------------|
| Phase 1 | 78 | 2 | 3 | 6 |
| Phase 2 | 112 | 6 | 3 | 18 |
| Phase 3 | 64 | 4 | 2 | 8 |
| Phase 4 | 36 | 2 | 2 | 4 |
| Phase 5 | 22 | 2 | 2 | 4 |
| **Total** | **312** | **16** | **2-3** | **40** |

---

## Critical Path

**Longest dependency chain** (dictates minimum timeline):

1. Phase 1: Core refactoring (2 weeks) - CRITICAL PATH
2. Phase 2: Shared utilities + module refactoring (6 weeks) - CRITICAL PATH
3. Phase 3: Advanced features (4 weeks) - Some parallelizable
4. Phase 4: Documentation (2 weeks) - Parallelizable with Phase 3
5. Phase 5: Polish (2 weeks) - Sequential after Phase 4

**Minimum Timeline**: 16 weeks with optimal resource allocation

---

## Parallelization Opportunities

### Phase 1
- All internal/* packages can be created in parallel (1.2-1.9)
- Teams can work on different packages simultaneously

### Phase 2
- pkg/utils/* packages can be created in parallel (2.1)
- Module refactoring can happen in parallel (2.3-2.9)
- Recommended: 3 developers, each handling 4 modules

### Phase 3
- Error handling, observability, config hot reload can be parallel
- Testing can run parallel to feature development

### Phase 4
- API docs and user docs can be parallel
- Documentation writers can work independently

---

## Risk Mitigation

### High-Risk Tasks

1. **Plugin module refactoring (2.6)** - Complex, race conditions
   - Mitigation: Allocate extra time, thorough testing with -race

2. **Policy engine completion (2.8.3)** - Security critical
   - Mitigation: Security review, penetration testing

3. **Test coverage increase (3.4.1)** - Large effort
   - Mitigation: Continuous testing throughout phases

4. **Performance optimization (5.1)** - Unknown issues
   - Mitigation: Early profiling, performance budgets

### Contingency Plan

- **Buffer time**: 2 weeks added to total timeline
- **Parallel tracks**: Documentation can continue if coding delayed
- **Incremental delivery**: Each phase delivers value independently

---

## Success Metrics Tracking

Track these metrics throughout implementation:

| Metric | Baseline | Target | Phase 1 | Phase 2 | Phase 3 | Phase 4 | Phase 5 |
|--------|----------|--------|---------|---------|---------|---------|---------|
| Core LOC | 3,153 | 500 | | | | | |
| Duplicated LOC | 2,850 | 800 | | | | | |
| God objects | 3 | 0 | | | | | |
| Package cohesion | 55/100 | 85/100 | | | | | |
| Test coverage | 80% | 85% | | | | | |
| Circular deps | 0 | 0 | ✓ | ✓ | ✓ | ✓ | ✓ |

---

## Next Steps

1. **Create GitHub Issues**: Create all 312 tasks as GitHub issues
2. **Add to Project #4**: Add all issues to backlog
3. **Assign Milestones**: Assign Phase 1-5 milestones
4. **Assign Labels**: phase-1 through phase-5 labels
5. **Set Priorities**: P0, P1, P2, P3 labels
6. **Set Sizes**: XS, S, M, L, XL labels
7. **Document Dependencies**: Add task dependencies in issue descriptions
8. **Create Timeline**: Visual timeline with critical path

---

*End of Master Task Breakdown*

**Total Tasks**: 312
**Total Weeks**: 16
**Team Size**: 2-3 developers
**Person-Weeks**: 40
