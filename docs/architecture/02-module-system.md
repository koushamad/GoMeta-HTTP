# Module System Architecture

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Overview

GoMeta-HTTP uses a modular architecture where all functionality is encapsulated in independent modules that communicate via a well-defined interface.

## Module Inventory

| Module | LOC | Priority | Dependencies | Purpose |
|--------|-----|----------|--------------|---------|
| parser | 3,453 | P1 | - | YAML parsing, AST generation |
| template | 1,792 | P1 | - | Template engine, builtin templates |
| builder | 1,416 | P2 | - | AST transformation, validation |
| plugin | 9,427 | P1 | - | Plugin lifecycle, hot reload, RPC |
| generator | 5,024 | P0 | parser, template | Code generation orchestration |
| policy | 3,345 | P1 | parser | Auth/authz middleware generation |
| admin | 1,641 | P2 | parser | Admin panel generation |
| cli | 1,057 | P2 | parser | CLI scaffolding |
| scaffold | 5,998 | P1 | generator | Project scaffolding |
| commandreg | 2,447 | P2 | - | Command registration |
| compiler | 1,164 | P2 | generator | Build pipeline |
| migration | 4,810 | P1 | parser | Database migration generation |

**Total**: 12 modules, 38,738 LOC

## Module Lifecycle

### 1. Registration Phase
```go
runtime.RegisterModule(parser.NewParser())
runtime.RegisterModule(generator.NewGenerator())
```

### 2. Dependency Resolution
- DAG algorithm sorts modules by dependencies
- Ensures parser initializes before generator
- Detects circular dependencies

### 3. Initialization Phase
```go
for _, module := range sortedModules {
    module.Init(ctx)
}
```

### 4. Processing Phase
- Stage-based execution (optional)
- Linear execution (default)
- Modules publish events to EventBus

### 5. Shutdown Phase
- Reverse dependency order
- Cleanup resources
- Final event publishing

## Module Communication

### Context Keys
Modules communicate via typed context keys:

```go
// Parser stores AST
ctx.Set("parser.ast", ast)

// Generator retrieves AST
ast := ctx.Get("parser.ast").(*types.AST)
```

### EventBus
Modules publish/subscribe to events:

```go
// Publisher
ctx.EventBus.Publish("code.generated", &CodeGeneratedEvent{...})

// Subscriber
ctx.EventBus.Subscribe("code.generated", func(evt Event) {
    // Handle event
})
```

## Module Dependencies

**Dependency Graph** (import relationships):
```
generator → parser, template
migration → parser
admin     → parser
policy    → parser
cli       → parser
compiler  → generator
scaffold  → generator
```

**Zero Circular Dependencies** ✓

## Module Isolation

**Highly Isolated** (no module dependencies):
- plugin (9,427 LOC)
- commandreg (2,447 LOC)
- template (1,792 LOC)
- builder (1,416 LOC)

**Hub Modules** (used by many):
- parser (used by 5 modules)
- generator (used by 2 modules)

## Related Documents

- [Architecture Overview](./00-overview.md)
- [Core System](./01-core-system.md)
- [Dependency Visualizations](../refactoring/REDESIGN_AUDIT.md#17-dependency-visualizations)

---

*See [Section 3: Module Dependencies](../refactoring/REDESIGN_AUDIT.md#3-module-dependencies--relationships) for detailed analysis.*
