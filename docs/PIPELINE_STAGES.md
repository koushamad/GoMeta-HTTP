---
title: "GoMeta Pipeline Stage Management"
type: "Guide"
description: "Comprehensive guide to pipeline stage management with lifecycle hooks, stage-level error handling, execution metrics, and sequential execution control"
status: "published"
phase: "1"
priority: "P1"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "pipeline"
  - "stages"
  - "lifecycle"
  - "runtime"
  - "execution"
  - "phase-1"
audience:
  - "developers"
  - "architects"
complexity: "intermediate"
dependencies:
  - "core/runtime.go"
  - "core/module.go"
related_documents:
  - "docs/MODULE_PRIORITY_SYSTEM.md"
  - "docs/ERROR_RECOVERY_GUIDE.md"
---

# Pipeline Stage Management

This document provides comprehensive guidance on using GoMeta's pipeline stage management system.

## Overview

The Pipeline Stage Management system provides explicit control over module execution organization through logical stages. This feature enhances the Runtime to support:

- Explicit pipeline stages with lifecycle hooks
- Stage-level error handling and recovery
- Stage execution metrics and monitoring
- Stage skipping via configuration
- Sequential execution with clear separation of concerns

## Table of Contents

1. [Architecture](#architecture)
2. [Core Concepts](#core-concepts)
3. [Basic Usage](#basic-usage)
4. [Lifecycle Hooks](#lifecycle-hooks)
5. [Error Handling](#error-handling)
6. [Stage Management](#stage-management)
7. [Metrics and Monitoring](#metrics-and-monitoring)
8. [Advanced Examples](#advanced-examples)
9. [Best Practices](#best-practices)
10. [Troubleshooting](#troubleshooting)

## Architecture

### Stage System Components

```
Runtime
├── StageManager
│   └── Stage[]
│       ├── Module[]
│       ├── StageHooks
│       └── StageMetrics
└── Registry (existing module system)
```

The Stage system integrates seamlessly with the existing module registry and execution engine. Stages provide a higher-level abstraction for organizing modules into logical pipeline phases.

### Execution Modes

GoMeta supports two execution modes:

**Module Mode (Legacy - Default)**
- Modules execute in dependency-resolved order
- No explicit staging
- Best for simple applications

**Stage Mode (Recommended)**
- Modules organized into explicit pipeline stages
- Each stage executes sequentially
- Stage-level hooks and error handling
- Better for complex pipelines

## Core Concepts

### Stage

A `Stage` is a logical grouping of modules that execute together as a unit:

```go
type Stage struct {
    name    string           // Stage identifier
    modules []Module         // Modules in this stage
    hooks   *StageHooks      // Lifecycle callbacks
    metrics *StageMetrics    // Execution metrics
    enabled bool             // Stage execution control
}
```

### Stage Hooks

Stages support three lifecycle hooks:

```go
type StageHooks struct {
    // BeforeStage: Called before executing modules
    // Use for setup, validation, resource allocation
    BeforeStage func(ctx *Context) error

    // AfterStage: Called after all modules succeed
    // Use for cleanup, aggregation, reporting
    AfterStage func(ctx *Context) error

    // OnError: Called when a module fails
    // Use for error recovery, logging, cleanup
    // If returns nil, stage continues; if returns error, stage fails
    OnError func(ctx *Context, err error) error
}
```

### Stage Status

Stages track their execution status:

```go
const (
    StagePending  // Not yet executed
    StageRunning  // Currently executing
    StageSuccess  // Completed successfully
    StageFailed   // Encountered an error
    StageSkipped  // Was disabled
)
```

### Stage Metrics

Each stage tracks detailed execution metrics:

```go
type StageMetrics struct {
    Name            string        // Stage name
    Status          StageStatus   // Execution status
    StartTime       time.Time     // When execution began
    EndTime         time.Time     // When execution completed
    Duration        time.Duration // Total execution time
    ModuleCount     int           // Total modules in stage
    ModulesExecuted int           // Modules that ran
    ModulesFailed   int           // Modules that failed
    Error           error         // First error encountered
}
```

## Basic Usage

### Creating a Stage

Create a stage by providing a name and list of modules:

```go
package main

import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/modules/parser"
    "github.com/kousha/gometa/modules/generator"
)

func main() {
    // Create modules
    parserMod := parser.New()
    generatorMod := generator.New()

    // Create stage with modules
    parseStage := core.NewStage("parsing", []core.Module{parserMod})
    generateStage := core.NewStage("generation", []core.Module{generatorMod})

    // Modules execute in order they're provided
}
```

### Adding Stages to Runtime

Add stages to the runtime in the order they should execute:

```go
config := core.DefaultConfig()
runtime := core.NewRuntime(config)

// Enable stage-based execution
runtime.EnableStageMode()

// Add stages (execute sequentially in this order)
runtime.AddStage(initStage)      // Stage 1: Initialization
runtime.AddStage(parseStage)     // Stage 2: Parsing
runtime.AddStage(generateStage)  // Stage 3: Generation
runtime.AddStage(buildStage)     // Stage 4: Build

// Execute stages
if err := runtime.RunStages(); err != nil {
    log.Fatal(err)
}
```

### Stage Execution Order

Stages execute sequentially in the order they're added:

```
┌─────────────────────────────────────┐
│ Stage 1: Initialization             │
│ ├─ Module A (Init)                  │
│ └─ Module B (Config Loader)         │
└─────────────────────────────────────┘
            ↓
┌─────────────────────────────────────┐
│ Stage 2: Parsing                    │
│ ├─ Module C (File Scanner)          │
│ ├─ Module D (AST Parser)            │
│ └─ Module E (Validator)             │
└─────────────────────────────────────┘
            ↓
┌─────────────────────────────────────┐
│ Stage 3: Generation                 │
│ ├─ Module F (Template Engine)       │
│ └─ Module G (Code Generator)        │
└─────────────────────────────────────┘
            ↓
┌─────────────────────────────────────┐
│ Stage 4: Build                      │
│ └─ Module H (Compiler)              │
└─────────────────────────────────────┘
```

If any stage fails, execution stops and an error is returned.

## Lifecycle Hooks

### BeforeStage Hook

Called before executing a stage's modules. Use for:

- Input validation
- Resource allocation
- Stage-specific configuration
- Pre-execution setup

```go
stage.BeforeStage(func(ctx *core.Context) error {
    // Validate input
    models := ctx.Get("models")
    if models == nil {
        return fmt.Errorf("models not found in context")
    }

    // Setup resources
    ctx.Set("stage_initialized", true)

    // Log
    ctx.Logger.Info("Parse stage initialized")

    return nil
})
```

### AfterStage Hook

Called after all modules execute successfully. Use for:

- Results aggregation
- Cleanup
- Reporting
- Transition preparation

```go
stage.AfterStage(func(ctx *core.Context) error {
    // Aggregate results
    metadata := ctx.Get("metadata")
    count := len(metadata.([]interface{}))

    // Report
    ctx.Logger.Info("Parsed models", slog.Int("count", count))

    // Cleanup
    ctx.Set("temporary_data", nil)

    return nil
})
```

### OnError Hook

Called when a module fails. Use for:

- Error recovery
- Cleanup
- Fallback strategies
- Custom error logging

```go
stage.OnError(func(ctx *core.Context, err error) error {
    // Log error details
    ctx.Logger.Error("Module failed", slog.Any("error", err))

    // Attempt recovery
    if canRecover(err) {
        ctx.Logger.Info("Attempting recovery...")
        // Recovery logic
        return nil  // Continue stage
    }

    // Cannot recover
    ctx.Logger.Error("Cannot recover from error")
    return fmt.Errorf("recovery failed: %w", err)  // Fail stage
})
```

**Important:** The OnError hook controls whether the stage continues:
- Return `nil`: Stage continues with next module (or after-hook)
- Return error: Stage fails immediately

## Error Handling

### Error Flow

```
Module Execution
        ↓
    Error?
    ↙    ↘
  No     Yes
  ↓      ↓
Continue OnError Hook?
        ↓        ↙        ↘
      Return     nil      error
        ↓        ↓         ↓
     Success  Continue  Stage
              Stage     Fails
```

### Error Handling Strategies

**Strategy 1: Fail Fast (Default)**

```go
stage := core.NewStage("validate", []core.Module{validator})
// No OnError hook - any error fails the stage
```

**Strategy 2: Continue on Error**

```go
stage.OnError(func(ctx *core.Context, err error) error {
    ctx.Logger.Warn("Module failed but continuing", slog.Any("error", err))
    return nil  // Continue to next module
})
```

**Strategy 3: Conditional Recovery**

```go
stage.OnError(func(ctx *core.Context, err error) error {
    switch err {
    case SomeRecoverableError:
        // Attempt recovery
        return nil  // Continue
    default:
        // Non-recoverable
        return fmt.Errorf("unrecoverable error: %w", err)  // Fail
    }
})
```

**Strategy 4: Recovery with Cleanup**

```go
stage.OnError(func(ctx *core.Context, err error) error {
    // Cleanup on error
    cleanupResources(ctx)

    // Check if we should continue
    if shouldContinue(err) {
        // Recovery steps
        recoverState(ctx)
        return nil
    }

    return err  // Fail stage
})
```

## Stage Management

### Enabling/Disabling Stages

Control which stages execute:

```go
// Create stages
parseStage := core.NewStage("parsing", []core.Module{...})
generateStage := core.NewStage("generation", []core.Module{...})

// Disable a stage
parseStage.Disable()

// Later, enable it again
parseStage.Enable()

// Check status
if parseStage.IsEnabled() {
    // Will execute
}
```

Use cases for disabling:

- Skip optional optimization stages
- Development vs. production configurations
- Feature flags
- Conditional pipeline execution

### Stage Configuration

```go
// Create with modules
stage := core.NewStage("myStage", []core.Module{
    mod1, mod2, mod3,
})

// Configure hooks
stage.BeforeStage(beforeFunc)
stage.AfterStage(afterFunc)
stage.OnError(errorFunc)

// Or pass all hooks at once
stage.SetHooks(&core.StageHooks{
    BeforeStage: beforeFunc,
    AfterStage: afterFunc,
    OnError: errorFunc,
})
```

### StageManager

For complex pipelines with many stages, use StageManager:

```go
manager := core.NewStageManager()

// Add stages in order
manager.AddStage(initStage)
manager.AddStage(parseStage)
manager.AddStage(generateStage)

// Execute all
if err := manager.ExecuteAll(ctx); err != nil {
    return err
}

// Get metrics
metrics := manager.GetMetrics()
for name, m := range metrics {
    fmt.Printf("%s: %v (%v)\n", name, m.Status, m.Duration)
}
```

## Metrics and Monitoring

### Per-Stage Metrics

Access metrics for individual stages:

```go
stage := core.NewStage("myStage", []core.Module{...})
_ = stage.Execute(ctx)

metrics := stage.Metrics()
fmt.Printf("Status: %v\n", metrics.Status)
fmt.Printf("Duration: %v\n", metrics.Duration)
fmt.Printf("Executed: %d/%d modules\n", metrics.ModulesExecuted, metrics.ModuleCount)
fmt.Printf("Failed: %d modules\n", metrics.ModulesFailed)
```

### Runtime Metrics

Get metrics for all stages at runtime:

```go
// After executing stages
metrics := runtime.StageMetrics()
for name, m := range metrics {
    fmt.Printf("%s: %v (%.2f ms)\n",
        name,
        m.Status,
        float64(m.Duration.Microseconds())/1000)
}
```

### Summary Statistics

Get aggregated statistics:

```go
summary := runtime.StageSummary()

fmt.Printf("Total Stages: %d\n", summary["total_stages"])
fmt.Printf("Successful: %d\n", summary["successful_stages"])
fmt.Printf("Failed: %d\n", summary["failed_stages"])
fmt.Printf("Skipped: %d\n", summary["skipped_stages"])
fmt.Printf("Total Duration: %d ms\n", summary["total_duration_ms"])
```

### Monitoring Example

```go
func monitorPipeline(runtime *core.Runtime) {
    start := time.Now()

    if err := runtime.RunStages(); err != nil {
        log.Printf("Pipeline failed: %v\n", err)
        return
    }

    duration := time.Since(start)

    // Print metrics
    summary := runtime.StageSummary()
    fmt.Printf("Pipeline completed in %.2f seconds\n", duration.Seconds())
    fmt.Printf("Stages: %d successful, %d failed, %d skipped\n",
        summary["successful_stages"],
        summary["failed_stages"],
        summary["skipped_stages"],
    )

    // Print per-stage details
    metrics := runtime.StageMetrics()
    for _, stage := range runtime.GetAllStages() {
        m := metrics[stage.Name()]
        fmt.Printf("  %s: %v (%.2f ms)\n",
            stage.Name(),
            m.Status,
            float64(m.Duration.Microseconds())/1000,
        )
    }
}
```

## Advanced Examples

### Example 1: Complete Pipeline with All Hooks

```go
func setupCompletePipeline() error {
    config := core.DefaultConfig()
    runtime := core.NewRuntime(config)
    runtime.EnableStageMode()

    // Stage 1: Initialization
    initStage := core.NewStage("init", []core.Module{
        configLoader.New(),
        logger.New(),
    })
    initStage.BeforeStage(func(ctx *core.Context) error {
        ctx.Logger.Info("Initializing application...")
        return nil
    })
    initStage.AfterStage(func(ctx *core.Context) error {
        ctx.Logger.Info("Initialization complete")
        return nil
    })
    runtime.AddStage(initStage)

    // Stage 2: Parsing
    parseStage := core.NewStage("parse", []core.Module{
        parser.New(),
        validator.New(),
    })
    parseStage.BeforeStage(func(ctx *core.Context) error {
        ctx.Logger.Info("Starting parse stage...")
        return nil
    })
    parseStage.OnError(func(ctx *core.Context, err error) error {
        ctx.Logger.Error("Parse error", slog.Any("error", err))
        // Log but continue with empty models
        ctx.Set("models", []interface{}{})
        return nil
    })
    parseStage.AfterStage(func(ctx *core.Context) error {
        models := ctx.Get("models")
        ctx.Logger.Info("Parse complete", slog.Int("count", len(models.([]interface{}))))
        return nil
    })
    runtime.AddStage(parseStage)

    // Stage 3: Generation
    genStage := core.NewStage("generate", []core.Module{
        generator.New(),
        formatter.New(),
    })
    genStage.BeforeStage(func(ctx *core.Context) error {
        ctx.Logger.Info("Starting code generation...")
        return nil
    })
    genStage.AfterStage(func(ctx *core.Context) error {
        ctx.Logger.Info("Generation complete")
        return nil
    })
    runtime.AddStage(genStage)

    // Execute
    if err := runtime.RunStages(); err != nil {
        return fmt.Errorf("pipeline failed: %w", err)
    }

    // Report results
    summary := runtime.StageSummary()
    fmt.Printf("Pipeline completed: %d successful, %d failed stages\n",
        summary["successful_stages"],
        summary["failed_stages"],
    )

    return nil
}
```

### Example 2: Conditional Stage Execution

```go
func setupConditionalPipeline(runTests bool, optimize bool) error {
    runtime := core.NewRuntime(core.DefaultConfig())
    runtime.EnableStageMode()

    // Always run these stages
    runtime.AddStage(core.NewStage("init", []core.Module{...}))
    runtime.AddStage(core.NewStage("parse", []core.Module{...}))
    runtime.AddStage(core.NewStage("generate", []core.Module{...}))

    // Conditionally add test stage
    testStage := core.NewStage("test", []core.Module{...})
    if !runTests {
        testStage.Disable()
    }
    runtime.AddStage(testStage)

    // Conditionally add optimization stage
    optStage := core.NewStage("optimize", []core.Module{...})
    if !optimize {
        optStage.Disable()
    }
    runtime.AddStage(optStage)

    return runtime.RunStages()
}
```

### Example 3: Error Recovery Pipeline

```go
func setupRecoveryPipeline() error {
    runtime := core.NewRuntime(core.DefaultConfig())
    runtime.EnableStageMode()

    // Parsing with fallback
    parseStage := core.NewStage("parse", []core.Module{
        primaryParser.New(),
        fallbackParser.New(),  // Fallback parser
    })

    parseStage.OnError(func(ctx *core.Context, err error) error {
        ctx.Logger.Warn("Primary parser failed, falling back...", slog.Any("error", err))
        // First module failed, but fallback parser in next module will handle it
        // Return nil to continue execution with next module
        return nil
    })

    runtime.AddStage(parseStage)

    return runtime.RunStages()
}
```

## Best Practices

### 1. Organize by Concern

Group related modules into logical stages:

```go
// Good: Clear separation of concerns
runtime.AddStage(core.NewStage("initialization", []core.Module{...}))
runtime.AddStage(core.NewStage("parsing", []core.Module{...}))
runtime.AddStage(core.NewStage("generation", []core.Module{...}))
runtime.AddStage(core.NewStage("building", []core.Module{...}))

// Avoid: Random grouping
runtime.AddStage(core.NewStage("stage1", []core.Module{
    configLoader, parser, generator, compiler,  // Too many concerns
}))
```

### 2. Use Hooks for Cross-Cutting Concerns

```go
// Good: Hooks for setup/teardown
stage.BeforeStage(setupResources)
stage.AfterStage(cleanupResources)

// Avoid: Putting everything in one module
```

### 3. Handle Errors Appropriately

```go
// Good: Specific error handling
stage.OnError(func(ctx *core.Context, err error) error {
    if isRecoverable(err) {
        return recoverAndContinue(ctx)
    }
    return err  // Fail the stage
})

// Avoid: Silently ignoring all errors
stage.OnError(func(ctx *core.Context, err error) error {
    return nil  // Always continues - dangerous!
})
```

### 4. Monitor Pipeline Health

```go
// Good: Log and track metrics
stage.AfterStage(func(ctx *core.Context) error {
    metrics := stage.Metrics()
    ctx.Logger.Info("Stage complete",
        slog.String("stage", stage.Name()),
        slog.String("status", string(metrics.Status)),
        slog.Duration("duration", metrics.Duration),
    )
    return nil
})
```

### 5. Keep Stages Focused

```go
// Good: Single-purpose stages
stage1 := core.NewStage("parsing", []core.Module{parser})
stage2 := core.NewStage("validation", []core.Module{validator})
stage3 := core.NewStage("generation", []core.Module{generator})

// Avoid: Overly broad stages
stage := core.NewStage("everything", []core.Module{
    parser, validator, generator, builder, deployer,
})
```

## Troubleshooting

### Stage Not Executing

**Problem:** Stage is not running

**Solutions:**
1. Check if stage is disabled: `stage.IsEnabled()`
2. Verify stage was added to runtime: `runtime.GetStage("name")`
3. Enable stage mode: `runtime.EnableStageMode()`
4. Check error from previous stage

### Unexpected Error Handling

**Problem:** Error not propagating as expected

**Solutions:**
1. Check OnError hook - returning nil continues execution
2. Verify BeforeStage/AfterStage hook error handling
3. Ensure error is not being caught silently

### Slow Execution

**Problem:** Pipeline takes too long

**Solutions:**
1. Check stage metrics: `runtime.StageSummary()`
2. Identify slow stages
3. Review module dependencies in slow stage
4. Consider parallelizing independent modules within a stage (future feature)

### Metrics Not Available

**Problem:** Metrics show zero or unexpected values

**Solutions:**
1. Ensure stage has been executed
2. Check metrics immediately after execution
3. Verify modules are actually running (add logging)
4. Use `stage.Metrics()` for individual stage metrics

## Reference

### Stage API

```go
// Creation
NewStage(name string, modules []Module) *Stage

// Basic Operations
Name() string
Modules() []Module
IsEnabled() bool
Enable()
Disable()

// Hooks
BeforeStage(fn func(*Context) error)
AfterStage(fn func(*Context) error)
OnError(fn func(*Context, error) error)
SetHooks(hooks *StageHooks)

// Execution
Execute(ctx *Context) error

// Metrics
Metrics() StageMetrics
```

### Runtime Stage API

```go
// Stage Management
AddStage(stage *Stage) error
GetStage(name string) (*Stage, bool)
GetAllStages() []*Stage

// Execution Mode
EnableStageMode()
DisableStageMode()
IsStageMode() bool

// Execution
RunStages() error

// Metrics
StageMetrics() map[string]StageMetrics
StageSummary() map[string]interface{}
```

### StageManager API

```go
// Creation
NewStageManager() *StageManager

// Stage Management
AddStage(stage *Stage) error
GetStage(name string) (*Stage, bool)
AllStages() []*Stage

// Execution
ExecuteAll(ctx *Context) error

// Metrics
GetMetrics() map[string]StageMetrics
Summary() map[string]interface{}
```

---

For questions or issues, refer to the main GoMeta documentation or open an issue on the project repository.
