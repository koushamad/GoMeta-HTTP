---
title: "Module Priority System - User Guide"
type: "Guide"
description: "User-friendly guide to controlling module execution order with priority levels, practical examples, and best practices for optimizing initialization"
status: "published"
phase: "1"
priority: "P2"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "priorities"
  - "modules"
  - "user-guide"
  - "best-practices"
  - "phase-1"
audience:
  - "developers"
  - "module-authors"
complexity: "beginner"
dependencies:
  - "core/module.go"
related_documents:
  - "docs/MODULE_PRIORITY_SYSTEM.md"
  - "docs/CIRCULAR_DEPENDENCY_DETECTION.md"
---

# Module Priority System - User Guide

## What Is the Priority System?

The Priority System is a feature that allows you to control the order in which independent modules are initialized in your GoMeta applications. When modules don't depend on each other, the system uses priority values to determine which ones run first.

## When Should You Care About Priority?

You typically don't need to think about priority if:
- Your modules have explicit dependencies defined
- You're just following a normal development flow

You should care about priority when:
- You have optional modules that should run after core modules
- You want to optimize initialization order for performance
- You're building a flexible plugin system

## Priority Levels Explained

Think of priority like a line at a concert - higher priority modules get to go in first:

### Priority 0: Critical (VIP Access)

These are essential infrastructure modules that the system depends on:

- **Logger**: Must initialize first to capture other module's startup messages
- **Config**: Required by many other modules
- **Database Connection Pool**: Multiple modules need this

**When to use**: Infrastructure modules that other modules cannot function without

### Priority 1: High (Front of Line)

Core business logic that depends on critical infrastructure:

- **Parser**: Reads and processes model definitions
- **Generator**: Creates code from parsed models
- **Validator**: Validates data structures

**When to use**: Core modules that depend on infrastructure but are needed by other features

### Priority 2: Normal (Standard Queue)

Extension features that enhance the system:

- **Admin UI Generator**: Creates admin interface metadata
- **Policy Generator**: Creates authorization rules
- **CLI Generator**: Creates command-line tools

**When to use**: Features that enhance the core but aren't essential

### Priority 3: Low (Back of Line)

Optional features that don't block other modules:

- **Metrics Collection**: Performance monitoring
- **Cache Warmup**: Performance optimization
- **Profiling Tools**: Debugging aids

**When to use**: Optional features, performance optimizations, development tools

## Quick Start

### 1. Implement Priority in Your Module

Find your module's implementation:

```go
// Before: No priority
func (m *MyModule) DependsOn() []string {
    return []string{}
}

// After: Add Priority
func (m *MyModule) Priority() int {
    return core.PriorityHigh  // Choose appropriate level
}
```

### 2. Choose the Right Priority

Ask yourself:

1. Is this module essential infrastructure?
   - YES → Use `PriorityCritical` (0)
   - NO → Continue

2. Does this module support core features?
   - YES → Use `PriorityHigh` (1)
   - NO → Continue

3. Is this an optional enhancement?
   - YES → Use `PriorityNormal` (2)
   - NO → It's probably optional

4. Is this a non-critical feature?
   - YES → Use `PriorityLow` (3)

### 3. Test Your Priority Assignment

```go
// In your test file
func TestModuleInitializationOrder(t *testing.T) {
    registry := core.NewRegistry()

    // Register your modules
    registry.Register(&MyModule{})
    registry.Register(&AnotherModule{})

    // Get execution order
    modules, _ := registry.GetExecutionOrder()

    // Verify order makes sense
    for _, m := range modules {
        t.Logf("Module: %s (Priority: %d)", m.Name(), m.Priority())
    }
}
```

## Real-World Examples

### Example 1: Application Stack

Imagine building a web application framework:

```
Priority 0 (Critical):
  ├── Logger - Records everything
  └── Config - Provides configuration

Priority 1 (High):
  ├── Database - Provides data access
  └── Auth - Provides authentication

Priority 2 (Normal):
  ├── AdminUI - Uses database and auth
  ├── APIRouter - Uses auth and database
  └── Validator - Uses other modules

Priority 3 (Low):
  ├── Metrics - Monitors everything
  └── Cache - Optimizes database
```

Code:

```go
func (m *Logger) Priority() int {
    return core.PriorityCritical  // Initialize first
}

func (m *Database) Priority() int {
    return core.PriorityHigh  // After critical infrastructure
}

func (m *AdminUI) Priority() int {
    return core.PriorityNormal  // After core services
}

func (m *Metrics) Priority() int {
    return core.PriorityLow  // After everything else
}
```

### Example 2: Code Generation Pipeline

For code generation:

```
Priority 0 (Critical):
  └── ConfigLoader - Loads project configuration

Priority 1 (High):
  ├── ModelParser - Reads model definitions
  └── TemplateEngine - Loads code templates

Priority 2 (Normal):
  ├── PolicyGenerator - Generates authorization
  ├── AdminGenerator - Generates admin interface
  └── APIGenerator - Generates REST APIs

Priority 3 (Low):
  ├── Formatter - Formats generated code
  └── Packager - Creates deployment packages
```

## Common Mistakes to Avoid

### Mistake 1: Using Priority Instead of Dependencies

❌ **Wrong** - Relying only on priority:

```go
func (m *Generator) DependsOn() []string {
    return []string{}  // No dependency!
}

func (m *Generator) Priority() int {
    return core.PriorityHigh  // Hoping to run before parser
}
```

✅ **Right** - Using explicit dependencies:

```go
func (m *Generator) DependsOn() []string {
    return []string{"parser"}  // Explicit requirement
}

func (m *Generator) Priority() int {
    return core.PriorityHigh
}
```

**Why**: Dependencies are always respected. Priority is only used for independent modules.

### Mistake 2: Assigning Wrong Priority Levels

❌ **Wrong** - Optional module with high priority:

```go
func (m *Metrics) Priority() int {
    return core.PriorityHigh  // Should be Low!
}
```

✅ **Right** - Optional module with low priority:

```go
func (m *Metrics) Priority() int {
    return core.PriorityLow  // Optional feature
}
```

### Mistake 3: Creating Priority Conflicts

❌ **Wrong** - Priority conflicts with actual needs:

```go
// Metrics tries to use data from Parser
type Metrics struct{}

func (m *Metrics) Priority() int {
    return core.PriorityCritical  // Wrong! Should depend on parser
}

func (m *Metrics) Process(ctx *core.Context) error {
    data := ctx.Get("parsed_models")  // Parser might not have run yet!
}
```

✅ **Right** - Express the relationship properly:

```go
type Metrics struct{}

func (m *Metrics) DependsOn() []string {
    return []string{"parser"}  // Make it explicit
}

func (m *Metrics) Priority() int {
    return core.PriorityLow  // Optional, but depends on parser
}
```

## FAQ

### Q: What's the default priority if I don't implement it?

A: You must implement Priority(). The system will return a compile error if you don't. This ensures you make a conscious choice about priority.

### Q: Can priority create circular dependencies?

A: No. Only actual dependencies create cycles. Priority just determines the order of independent modules.

### Q: Will my module break if I change its priority?

A: No, as long as dependencies are correct. Changing priority just changes initialization order for independent modules.

### Q: How many priority levels should I use?

A: The system provides four (0-3). You don't need to use all of them. For simple applications, you might only use PrityCritical and PriorityHigh.

### Q: Can two modules have the same priority?

A: Yes. When modules have the same priority, they're ordered alphabetically by name for deterministic results.

### Q: How do I know if my priority assignment is correct?

A: Use the GetExecutionOrder() method to see the actual order. If it makes sense, you're good. If a module seems to run too early or too late, add explicit dependencies instead of relying on priority.

## Troubleshooting

### Problem: My module runs in the wrong order

**Solution 1**: Check that your module implements Priority()

```go
// Make sure this method exists
func (m *MyModule) Priority() int {
    return core.PriorityHigh
}
```

**Solution 2**: Add explicit dependencies if needed

```go
func (m *MyModule) DependsOn() []string {
    return []string{"other-module"}  // Be explicit
}
```

### Problem: I'm getting a "Module not found" error

**Solution**: Check your dependency names are correct

```go
// Make sure module names match exactly (case-sensitive)
func (m *MyModule) DependsOn() []string {
    return []string{"parser"}  // Must match registered name
}
```

### Problem: I'm getting a "circular dependency" error

**Solution**: Review your dependencies and break the cycle

```
Parser depends on: generator
Generator depends on: validator
Validator depends on: parser  ← This creates a cycle!
```

Fix: Remove one of the dependency arrows

## Best Practices

### 1. Document Your Priority Choices

```go
func (m *MyModule) Priority() int {
    // Critical: Required for data model setup
    // All other modules depend on this
    return core.PriorityCritical
}
```

### 2. Use Dependencies, Then Priority

Create explicit dependencies first, use priority for tiebreaking:

```go
// Step 1: Define dependencies clearly
func (m *AdminUI) DependsOn() []string {
    return []string{"database", "auth"}  // Explicit requirements
}

// Step 2: Choose priority for independent cases
func (m *AdminUI) Priority() int {
    return core.PriorityNormal  // Enhance core services
}
```

### 3. Test Priority Behavior

```go
func TestPriorityOrdering(t *testing.T) {
    registry := core.NewRegistry()

    // Register modules
    registerMyModules(registry)

    // Verify order
    modules, _ := registry.GetExecutionOrder()

    // Check critical modules come first
    if modules[0].Priority() != core.PriorityCritical {
        t.Error("Critical modules should initialize first")
    }
}
```

### 4. Keep It Simple

Don't over-complicate priority assignments. The default approach:
- Critical infrastructure → PriorityCritical
- Core features → PriorityHigh
- Extensions → PriorityNormal
- Optional → PriorityLow

## See Also

- [Module System Architecture](./MODULE_ARCHITECTURE.md)
- [Technical Reference](./MODULE_PRIORITY_SYSTEM.md)
- [Dependency System](./DEPENDENCY_RESOLUTION.md)
