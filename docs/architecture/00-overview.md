# Architecture Overview

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Introduction

GoMeta-HTTP is a modular code generation framework built on a DAG-based plugin architecture. This document provides a high-level overview of the system architecture.

## Key Architectural Principles

1. **Modular Design**: All functionality organized into independent modules
2. **DAG-Based Dependencies**: Dependency Acyclic Graph ensures clean module relationships
3. **Event-Driven Communication**: Loose coupling via EventBus pub/sub
4. **Pipeline Orchestration**: Stage-based execution with lifecycle hooks
5. **Context Pattern**: Thread-safe shared state management

## System Layers

```
┌─────────────────────────────────────────┐
│         Entry Points (cmd/)             │
├─────────────────────────────────────────┤
│      Pipeline End (compiler, migration) │
├─────────────────────────────────────────┤
│  Dependent Modules (generator, policy)  │
├─────────────────────────────────────────┤
│   Base Modules (parser, template)       │
├─────────────────────────────────────────┤
│         Foundation (core/)              │
└─────────────────────────────────────────┘
```

## Core Components

### Runtime System
- **Runtime**: Pipeline orchestrator
- **Registry**: Module registration and discovery
- **Context**: Shared state management

### Module System
- **Module Interface**: Standard lifecycle (Init/Process/Shutdown)
- **DAG Resolver**: Topological sorting of dependencies
- **Stage Manager**: Pipeline execution coordinator

### Event System
- **EventBus**: Pub/sub event distribution
- **Event Types**: Lifecycle, generation, error events

## Data Flow

```
YAML Config → Parser → AST → Generator → Template → Code Output
                ↓           ↓            ↓
            EventBus ← Context ← Plugins
```

## Related Documents

- [Core System Architecture](./01-core-system.md)
- [Module System](./02-module-system.md)
- [Plugin System](./03-plugin-system.md)
- [Data Flow](./04-data-flow.md)

---

*For implementation details, see [Development Documentation](../development/).*
