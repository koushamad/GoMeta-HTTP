# Core System Architecture

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Overview

The core package provides the foundational framework for GoMeta-HTTP's modular architecture.

## Core Package Structure

```
core/
├── module.go          # Module interface
├── runtime.go         # Pipeline orchestrator
├── context.go         # Shared state
├── registry.go        # Module registration
├── stage.go           # Stage management
├── dag.go             # Dependency resolution
├── eventbus.go        # Event system
├── config.go          # Configuration
├── transaction.go     # MVCC transactions
└── logger.go          # Logging interface
```

## Key Components

### Runtime
**File**: `core/runtime.go` | **LOC**: ~300

The Runtime is the main orchestrator responsible for:
- Module registration and initialization
- Dependency resolution via DAG
- Pipeline execution (stage-based or linear)
- Lifecycle management (Init → Process → Shutdown)

### Context
**File**: `core/context.go` | **LOC**: ~200

Thread-safe shared state container providing:
- Key-value storage with typed getters
- Transaction support (MVCC)
- Logger access
- Event bus access

### Registry
**File**: `core/registry.go` | **LOC**: ~200

Module registration system:
- Thread-safe module storage
- Module lookup by name
- Priority-based sorting
- Duplicate detection

### DAG Resolver
**File**: `core/dag.go` | **LOC**: ~400

Dependency graph resolution using Kahn's algorithm:
- Topological sorting
- Circular dependency detection
- Module ordering by dependencies

### EventBus
**File**: `core/eventbus.go` | **LOC**: ~350

Pub/sub event system:
- Topic-based subscriptions
- Async event delivery
- Event filtering
- Lifecycle events

## Module Interface

```go
type Module interface {
    Name() string
    Priority() int
    Dependencies() []string
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

## Execution Flow

1. **Registration**: Modules register with Registry
2. **Dependency Resolution**: DAG sorts modules by dependencies
3. **Initialization**: Modules initialized in dependency order
4. **Processing**: Modules execute in pipeline stages
5. **Shutdown**: Cleanup in reverse dependency order

## Related Documents

- [Architecture Overview](./00-overview.md)
- [Module System](./02-module-system.md)
- [Core API Reference](../api/core-api.md)

---

*See [REDESIGN_AUDIT.md](../refactoring/REDESIGN_AUDIT.md) for detailed analysis.*
