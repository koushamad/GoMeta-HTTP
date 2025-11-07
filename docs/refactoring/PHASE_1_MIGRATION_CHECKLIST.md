---
title: "Phase 1 Migration Checklist - Core to Internal Package Migration"
phase: 1
type: "migration-guide"
version: "1.0"
last_updated: "2025-11-07"
audience:
  - "developers"
  - "maintainers"
tags:
  - "phase-1"
  - "migration"
  - "refactoring"
  - "checklist"
status: "active"
---

# Phase 1 Migration Checklist

This document provides a detailed step-by-step checklist for migrating code from `core/*` to `internal/*` packages during Phase 1 Core Foundation Refactoring.

**Purpose**: Ensure consistent, safe, and complete migrations across all Phase 1 tasks (1.2-1.9).

**Target**: Reduce `core/` from 3,153 LOC to ~500 LOC by extracting 8 internal packages.

---

## Table of Contents

1. [Migration Process Overview](#1-migration-process-overview)
2. [Pre-Migration Steps](#2-pre-migration-steps)
3. [Migration Steps](#3-migration-steps)
4. [Post-Migration Steps](#4-post-migration-steps)
5. [Verification Checklist](#5-verification-checklist)
6. [Common Issues & Solutions](#6-common-issues--solutions)
7. [Code Examples](#7-code-examples)

---

## 1. Migration Process Overview

### High-Level Flow

```
Pre-Migration → Migration → Post-Migration → Verification → Merge
     ↓              ↓             ↓              ↓            ↓
  Planning      Code Move     Testing       Review       Integrate
```

### Timeline Per Migration Task

- **Small (S)**: 4-8 hours (logger, dag, events)
- **Medium (M)**: 8-16 hours (config, context, registry)
- **Large (L)**: 16-24 hours (pipeline, runtime)

### Tools Required

```bash
# Essential tools
go test          # Unit testing
go test -race    # Race condition detection
go test -cover   # Coverage analysis
golangci-lint    # Linting
git              # Version control
gh               # GitHub CLI
```

### Project Structure

```
GoMeta-HTTP/
├── core/                    # Source (3,153 LOC → 500 LOC)
│   ├── module.go           # Keep (Module interface)
│   ├── runtime.go          # Migrate → internal/runtime
│   ├── registry.go         # Migrate → internal/registry
│   ├── context.go          # Migrate → internal/context
│   ├── logger.go           # Migrate → internal/logger
│   ├── config.go           # Migrate → internal/config
│   ├── eventbus.go         # Migrate → internal/events
│   ├── dag.go              # Migrate → internal/dag
│   └── pipeline.go         # Migrate → internal/pipeline
└── internal/               # Target (0 LOC → 2,653 LOC)
    ├── config/
    ├── context/
    ├── dag/
    ├── events/
    ├── logger/
    ├── pipeline/
    ├── registry/
    └── runtime/
```

---

## 2. Pre-Migration Steps

### 2.1 Identify Code to Migrate

- [ ] **Locate source file** in `core/`
- [ ] **Count LOC** using `wc -l core/filename.go`
- [ ] **Review functionality** - understand what the code does
- [ ] **Check if interface or implementation**
  - Interfaces stay in `core/` (public API)
  - Implementations move to `internal/` (private)

**Example**:
```bash
# Task 1.2: Logger migration
wc -l core/logger.go
# Output: 245 core/logger.go

# Conclusion: ~245 LOC to migrate
```

### 2.2 Review Dependencies

- [ ] **Find all imports** in source file
- [ ] **Identify internal dependencies** (other core/* files)
- [ ] **Identify external dependencies** (stdlib, third-party)
- [ ] **Check for circular imports** (note for resolution)

**Command**:
```bash
# Find all imports in logger.go
grep -E "^import|^\t\"" core/logger.go

# Find all files importing logger.go
grep -r "core.*Logger" --include="*.go" .
```

**Document findings**:
```
File: core/logger.go
Internal Dependencies:
  - core.Config (for initialization)

External Dependencies:
  - log/slog (stdlib)

Callers:
  - core/runtime.go (24 references)
  - modules/*/module.go (15+ modules)
```

### 2.3 Create Target Package Structure

- [ ] **Create directory**: `mkdir -p internal/packagename`
- [ ] **Verify directory exists**: `ls -la internal/`
- [ ] **Remove placeholder README** if present: `rm internal/packagename/README.md`

**Example**:
```bash
mkdir -p internal/logger
ls -la internal/logger  # Verify empty or has README.md only
rm internal/logger/README.md  # Clean placeholder
```

### 2.4 Write Interface Definitions

- [ ] **Identify public interfaces** to keep in `core/`
- [ ] **Create interface file** if not exists: `core/interfaces.go`
- [ ] **Define minimal interface** for the migrated package
- [ ] **Add godoc comments** for public APIs

**Example Interface** (stays in `core/interfaces.go`):
```go
package core

// Logger defines the logging interface used throughout GoMeta.
type Logger interface {
    Debug(msg string, keysAndValues ...interface{})
    Info(msg string, keysAndValues ...interface{})
    Warn(msg string, keysAndValues ...interface{})
    Error(msg string, keysAndValues ...interface{})
}
```

**Checklist**:
- [ ] Interface defined in `core/`
- [ ] Implementation will be in `internal/`
- [ ] Constructor function signature decided
- [ ] Public API frozen (no breaking changes)

---

## 3. Migration Steps

### 3.1 Copy Code to New Location

- [ ] **Copy source file** to target directory
- [ ] **Rename if needed** (e.g., `logger.go` → `slog_logger.go` for clarity)
- [ ] **Keep original file** (don't delete yet)

**Command**:
```bash
# Copy core/logger.go to internal/logger/
cp core/logger.go internal/logger/slog_logger.go

# Verify copy
ls -la internal/logger/
```

### 3.2 Update Package Declarations

- [ ] **Change package name** from `package core` to `package packagename`
- [ ] **Keep file header comments** (license, copyright)
- [ ] **Update package-level godoc** if needed

**Before**:
```go
// core/logger.go
package core

// Logger implementation using slog
type Logger struct { ... }
```

**After**:
```go
// internal/logger/slog_logger.go
package logger

// Logger implementation using slog
type Logger struct { ... }
```

### 3.3 Fix Import Paths

- [ ] **Update imports** in migrated file
- [ ] **Change `core` imports** to `internal/packagename`
- [ ] **Add stdlib imports** if needed
- [ ] **Remove unused imports**

**Before**:
```go
import (
    "github.com/kousha/gometa/core"
)

func New(cfg core.Config) *Logger { ... }
```

**After**:
```go
import (
    "github.com/kousha/gometa/internal/config"
)

func New(cfg config.Config) *Logger { ... }
```

### 3.4 Update Internal Imports (Within Migrated Package)

- [ ] **Replace `core.TypeName`** with `packagename.TypeName` or just `TypeName`
- [ ] **Update constructor calls**
- [ ] **Fix method receivers** if renamed

**Example**:
```go
// Before (in core/)
func (l *Logger) SetLevel(level core.LogLevel) { ... }

// After (in internal/logger/)
func (l *Logger) SetLevel(level LogLevel) { ... }
// or
import "github.com/kousha/gometa/core"
func (l *Logger) SetLevel(level core.LogLevel) { ... }
```

### 3.5 Update External Imports (Callers)

This is the most critical step - update all files that import the migrated code.

- [ ] **Find all callers**: `grep -r "core.PackageName" --include="*.go" .`
- [ ] **Update import statements** in each file
- [ ] **Update type references** from `core.TypeName` to `packagename.TypeName`
- [ ] **Update constructor calls** from `core.NewLogger()` to `logger.New()`

**Find callers**:
```bash
# Find all files importing core.Logger
grep -rn "core\.Logger\|core\.NewLogger" --include="*.go" . > /tmp/logger_refs.txt
cat /tmp/logger_refs.txt
```

**Update each file**:

**Before** (core/runtime.go):
```go
package core

import "log/slog"

type Runtime struct {
    logger Logger
}

func NewRuntime(cfg Config) *Runtime {
    return &Runtime{
        logger: NewLogger(cfg.Logging),
    }
}
```

**After** (core/runtime.go):
```go
package core

import (
    "github.com/kousha/gometa/internal/logger"
)

type Runtime struct {
    logger logger.Logger  // Updated type reference
}

func NewRuntime(cfg Config) *Runtime {
    return &Runtime{
        logger: logger.New(cfg.Logging),  // Updated constructor
    }
}
```

**Batch update strategy**:
```bash
# Use sed for simple replacements (review changes carefully!)
find . -name "*.go" -type f -exec sed -i '' 's/core\.NewLogger/logger.New/g' {} +

# Or use Go rename tool
go fix ./...
```

### 3.6 Handle Special Cases

- [ ] **Circular imports**: Extract interface to `core/`, implement in `internal/`
- [ ] **Exported types**: Keep interface in `core/`, move implementation
- [ ] **Shared constants**: Keep in `core/constants.go`
- [ ] **Test files**: Update `_test.go` files similarly

**Circular Import Resolution**:
```
Problem: config needs logger, logger needs config

Solution:
  core/interfaces.go:
    - Logger interface
    - Config interface

  internal/logger/:
    - implements core.Logger
    - imports internal/config (for concrete type)

  internal/config/:
    - implements core.Config
    - imports core (for Logger interface only)
```

---

## 4. Post-Migration Steps

### 4.1 Run Tests

- [ ] **Run all tests**: `go test ./...`
- [ ] **Check for failures**: Fix any broken tests
- [ ] **Verify coverage**: `go test -cover ./...`

**Commands**:
```bash
# Run all tests
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
go test ./... -v

# Expected output:
# ok      github.com/kousha/gometa/core           0.123s  coverage: 95.2%
# ok      github.com/kousha/gometa/internal/logger 0.089s coverage: 92.1%
```

**If tests fail**:
1. Read error message carefully
2. Check import paths
3. Verify type references
4. Check constructor calls
5. Update test fixtures

### 4.2 Run Race Detector

- [ ] **Run with -race flag**: `go test -race ./...`
- [ ] **Check for data races**: Should be 0
- [ ] **Fix any detected races**: Use mutexes, channels, or atomic operations

**Command**:
```bash
go test -race ./... -timeout 5m

# Expected output:
# ok      github.com/kousha/gometa/internal/logger 1.234s
# (no "WARNING: DATA RACE" messages)
```

### 4.3 Check Coverage

- [ ] **Generate coverage report**: `go test -coverprofile=coverage.out ./...`
- [ ] **View coverage**: `go tool cover -html=coverage.out`
- [ ] **Ensure ≥90% coverage**: Target is 90%+
- [ ] **Add tests if needed**: Cover uncovered branches

**Commands**:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | grep total
# total: (statements) 91.2%

# Open in browser
go tool cover -html=coverage.out
```

### 4.4 Run Linter

- [ ] **Run golangci-lint**: `golangci-lint run ./...`
- [ ] **Fix reported issues**: Address all errors and warnings
- [ ] **Verify clean run**: 0 issues

**Command**:
```bash
golangci-lint run ./... --timeout 5m

# Expected output:
# (no issues found)
```

**Common issues**:
- Unused imports → Remove them
- Exported type without comment → Add godoc
- Cognitive complexity too high → Refactor function
- Cyclomatic complexity → Break into smaller functions

### 4.5 Update Documentation

- [ ] **Update ARCHITECTURE.md**: Reflect new package structure
- [ ] **Update README.md**: Update import examples if public API changed
- [ ] **Add package README**: Create `internal/packagename/README.md`
- [ ] **Update godoc comments**: Ensure all exported symbols documented

**Package README Template**:
```markdown
# internal/packagename

## Purpose
Brief description of what this package does.

## Usage
\`\`\`go
import "github.com/kousha/gometa/internal/packagename"

// Example usage
pkg := packagename.New()
\`\`\`

## Architecture
- Dependencies: List dependencies
- Provides: What it provides to other packages

## Testing
\`\`\`bash
go test ./internal/packagename -v
\`\`\`
```

### 4.6 Remove Old Code

- [ ] **Verify all tests pass**: Must be green before deletion
- [ ] **Delete old file from core/**: `git rm core/filename.go`
- [ ] **Verify no orphaned references**: `grep -r "core\.OldType" .`
- [ ] **Commit deletion separately**: Clear git history

**Commands**:
```bash
# Ensure tests pass
go test ./...

# Delete old file
git rm core/logger.go

# Verify no references to old location
grep -rn "core\.NewLogger\|core\.Logger[^a-zA-Z]" --include="*.go" .
# (should return no results)

# Commit
git add .
git commit -m "refactor: migrate logger from core/ to internal/logger/

Removed core/logger.go after successful migration to internal/logger/.
All references updated, tests passing, coverage maintained."
```

---

## 5. Verification Checklist

Use this checklist to verify each migration is complete and correct.

### 5.1 Code Quality Checks

- [ ] **All tests pass**: `go test ./...` returns 0 failures
- [ ] **No race conditions**: `go test -race ./...` returns 0 warnings
- [ ] **Coverage maintained**: ≥90% line coverage
- [ ] **No lint errors**: `golangci-lint run ./...` returns 0 issues
- [ ] **Build succeeds**: `go build ./...` completes without errors

### 5.2 Functionality Checks

- [ ] **All imports updated**: No references to old `core.TypeName`
- [ ] **Public API unchanged**: External users not affected (if applicable)
- [ ] **Constructor works**: `packagename.New()` creates valid instances
- [ ] **Dependencies resolved**: All required packages imported
- [ ] **No circular imports**: `go build ./...` succeeds

### 5.3 Documentation Checks

- [ ] **Package godoc exists**: `go doc internal/packagename` shows docs
- [ ] **All exports documented**: Every exported symbol has comment
- [ ] **README.md created**: Package-level documentation complete
- [ ] **ARCHITECTURE.md updated**: Reflects new structure
- [ ] **Migration notes added**: Document any breaking changes

### 5.4 Git Checks

- [ ] **Branch is phase-1/core-refactoring**: `git branch --show-current`
- [ ] **Commit message follows format**: "Fixes #issue: Title"
- [ ] **All changes committed**: `git status` shows clean tree
- [ ] **No merge conflicts**: `git pull origin phase-1/core-refactoring` succeeds

### 5.5 Final Verification Commands

```bash
# Run complete verification suite
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP

# 1. Tests
go test ./... -v
echo "✓ Tests passed"

# 2. Race detector
go test -race ./... -timeout 5m
echo "✓ No race conditions"

# 3. Coverage
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//' | awk '{if ($1 >= 90) print "✓ Coverage: "$1"% (≥90%)"; else print "✗ Coverage: "$1"% (<90%)"}'

# 4. Linting
golangci-lint run ./... --timeout 5m
echo "✓ Lint checks passed"

# 5. Build
go build ./...
echo "✓ Build succeeded"

# 6. Git status
git status
echo "✓ Git status checked"
```

---

## 6. Common Issues & Solutions

### Issue 1: Import Cycle Detected

**Symptom**:
```
package github.com/kousha/gometa/internal/config
    imports github.com/kousha/gometa/internal/logger
    imports github.com/kousha/gometa/internal/config: import cycle not allowed
```

**Solution**:
1. Extract interface to `core/interfaces.go`
2. Have both packages depend on `core` (for interface)
3. Implement concrete types in `internal/`

**Example**:
```go
// core/interfaces.go
package core

type Logger interface {
    Info(msg string, args ...interface{})
}

// internal/config/config.go
package config

import "github.com/kousha/gometa/core"

type Config struct {
    logger core.Logger  // Use interface from core
}

// internal/logger/logger.go
package logger

import "github.com/kousha/gometa/core"

type Logger struct { ... }

func (l *Logger) Info(msg string, args ...interface{}) { ... }

// Ensure Logger implements core.Logger
var _ core.Logger = (*Logger)(nil)
```

### Issue 2: Undefined Type After Migration

**Symptom**:
```
core/runtime.go:15:2: undefined: Logger
core/runtime.go:25:3: undefined: NewLogger
```

**Solution**:
1. Add import for new package location
2. Update type references with package prefix
3. Update constructor calls

**Fix**:
```go
// Add import
import "github.com/kousha/gometa/internal/logger"

// Update type reference
type Runtime struct {
    logger logger.Logger  // Add package prefix
}

// Update constructor
func NewRuntime() *Runtime {
    return &Runtime{
        logger: logger.New(),  // Use new package name
    }
}
```

### Issue 3: Tests Fail After Migration

**Symptom**:
```
core/runtime_test.go:10:15: cannot use NewLogger(...) as type Logger in field value
```

**Solution**:
1. Update test imports
2. Update mock/stub types
3. Update test fixtures

**Fix**:
```go
// Update import in test file
import (
    "github.com/kousha/gometa/internal/logger"
)

// Update test
func TestRuntime(t *testing.T) {
    log := logger.New(logger.Config{Level: "debug"})
    rt := NewRuntime(log)
    // ...
}
```

### Issue 4: Coverage Drops Below 90%

**Symptom**:
```
coverage: 87.5% of statements
Target: 90%+
```

**Solution**:
1. Identify uncovered lines: `go tool cover -html=coverage.out`
2. Add test cases for uncovered branches
3. Remove dead code if unreachable

**Example**:
```go
// Uncovered branch
func (l *Logger) SetLevel(level string) error {
    switch level {
    case "debug", "info", "warn", "error":
        l.level = level
        return nil
    default:
        return fmt.Errorf("invalid level: %s", level)  // Not covered!
    }
}

// Add test for default case
func TestLoggerSetLevelInvalid(t *testing.T) {
    logger := New()
    err := logger.SetLevel("invalid")
    if err == nil {
        t.Fatal("expected error for invalid level")
    }
}
```

### Issue 5: Race Condition Detected

**Symptom**:
```
WARNING: DATA RACE
Write at 0x00c0001a4080 by goroutine 23:
  github.com/kousha/gometa/internal/context.(*Context).Set()
      /path/to/context.go:45 +0x123
```

**Solution**:
1. Protect shared state with `sync.RWMutex`
2. Use atomic operations for simple values
3. Use channels for communication between goroutines

**Fix**:
```go
// Before (race condition)
type Context struct {
    data map[string]interface{}
}

func (c *Context) Set(key string, value interface{}) {
    c.data[key] = value  // RACE!
}

// After (thread-safe)
type Context struct {
    mu   sync.RWMutex
    data map[string]interface{}
}

func (c *Context) Set(key string, value interface{}) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = value  // Safe
}
```

### Issue 6: Linter Errors After Migration

**Symptom**:
```
internal/logger/logger.go:15:1: exported type Logger should have comment
internal/logger/logger.go:23:1: cognitive complexity 25 of func New is high (>15)
```

**Solution**:
1. Add godoc comments to all exported symbols
2. Refactor complex functions into smaller helpers
3. Follow Go best practices

**Fix**:
```go
// Before (no comment)
type Logger struct { ... }

// After (with godoc)
// Logger provides structured logging using slog.
// It supports multiple log levels (debug, info, warn, error)
// and is safe for concurrent use.
type Logger struct { ... }
```

### Issue 7: Public API Breaking Change

**Symptom**: External code or modules break because public API changed

**Solution**:
1. Keep interface in `core/` even if implementation moves
2. Provide backward-compatible wrapper if needed
3. Document migration path for users

**Example**:
```go
// core/logger.go (keep for backward compatibility)
package core

import "github.com/kousha/gometa/internal/logger"

// NewLogger creates a new logger instance.
// Deprecated: Use logger.New() instead.
func NewLogger(cfg LoggingConfig) Logger {
    return logger.New(cfg)  // Delegate to new location
}
```

---

## 7. Code Examples

### Example 1: Logger Migration (Task 1.2)

**Before** - `core/logger.go` (245 LOC):
```go
package core

import (
    "log/slog"
    "os"
)

// Logger provides structured logging
type Logger struct {
    handler slog.Handler
    logger  *slog.Logger
}

// NewLogger creates a new logger
func NewLogger(cfg LoggingConfig) *Logger {
    opts := &slog.HandlerOptions{
        Level: slog.LevelInfo,
    }

    handler := slog.NewJSONHandler(os.Stdout, opts)

    return &Logger{
        handler: handler,
        logger:  slog.New(handler),
    }
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...interface{}) {
    l.logger.Info(msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...interface{}) {
    l.logger.Error(msg, args...)
}
```

**After** - `internal/logger/slog_logger.go`:
```go
package logger

import (
    "log/slog"
    "os"

    "github.com/kousha/gometa/core"  // For LoggingConfig type
)

// Logger provides structured logging using slog.
// It is safe for concurrent use.
type Logger struct {
    handler slog.Handler
    logger  *slog.Logger
}

// New creates a new logger instance.
func New(cfg core.LoggingConfig) *Logger {
    opts := &slog.HandlerOptions{
        Level: slog.LevelInfo,
    }

    handler := slog.NewJSONHandler(os.Stdout, opts)

    return &Logger{
        handler: handler,
        logger:  slog.New(handler),
    }
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...interface{}) {
    l.logger.Info(msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...interface{}) {
    l.logger.Error(msg, args...)
}
```

**After** - `core/interfaces.go` (keep interface public):
```go
package core

// Logger defines the logging interface.
type Logger interface {
    Debug(msg string, args ...interface{})
    Info(msg string, args ...interface{})
    Warn(msg string, args ...interface{})
    Error(msg string, args ...interface{})
}
```

**Update callers** - `core/runtime.go`:
```go
package core

import (
    "github.com/kousha/gometa/internal/logger"  // New import
)

type Runtime struct {
    logger Logger  // Keep interface type
}

func NewRuntime(cfg Config) *Runtime {
    return &Runtime{
        logger: logger.New(cfg.Logging),  // Updated constructor
    }
}
```

### Example 2: Config Migration (Task 1.3)

**Before** - `core/config.go` (389 LOC):
```go
package core

import (
    "fmt"
    "github.com/spf13/viper"
)

// Config represents application configuration
type Config struct {
    Project ProjectConfig
    Paths   PathsConfig
    Logging LoggingConfig
}

// LoadConfig loads configuration from file
func LoadConfig(path string) (*Config, error) {
    viper.SetConfigFile(path)
    if err := viper.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }

    return &cfg, nil
}
```

**After** - `internal/config/config.go`:
```go
package config

import (
    "fmt"
    "github.com/spf13/viper"
)

// Config represents application configuration.
type Config struct {
    Project ProjectConfig
    Paths   PathsConfig
    Logging LoggingConfig
}

// Load loads configuration from file.
func Load(path string) (*Config, error) {
    viper.SetConfigFile(path)
    if err := viper.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }

    return &cfg, nil
}
```

**Update callers** - `main.go`:
```go
package main

import (
    "github.com/kousha/gometa/internal/config"  // New import
    "github.com/kousha/gometa/internal/logger"
    "github.com/kousha/gometa/core"
)

func main() {
    cfg, err := config.Load("gometa.yaml")  // Updated call
    if err != nil {
        panic(err)
    }

    log := logger.New(cfg.Logging)
    runtime := core.NewRuntime(cfg, log)

    if err := runtime.Run(); err != nil {
        log.Error("runtime error", "error", err)
    }
}
```

### Example 3: DAG Migration (Task 1.4)

**Before** - `core/dag.go` (234 LOC):
```go
package core

import "fmt"

// DAG represents a directed acyclic graph
type DAG struct {
    nodes map[string]*Node
    edges map[string][]string
}

// NewDAG creates a new DAG
func NewDAG() *DAG {
    return &DAG{
        nodes: make(map[string]*Node),
        edges: make(map[string][]string),
    }
}

// AddNode adds a node to the graph
func (d *DAG) AddNode(name string) error {
    if _, exists := d.nodes[name]; exists {
        return fmt.Errorf("node %s already exists", name)
    }
    d.nodes[name] = &Node{Name: name}
    return nil
}

// TopologicalSort returns topologically sorted nodes
func (d *DAG) TopologicalSort() ([]string, error) {
    // Kahn's algorithm implementation
    // ...
}
```

**After** - `internal/dag/dag.go`:
```go
package dag

import "fmt"

// DAG represents a directed acyclic graph.
// It is used for dependency resolution and cycle detection.
type DAG struct {
    nodes map[string]*Node
    edges map[string][]string
}

// New creates a new DAG instance.
func New() *DAG {
    return &DAG{
        nodes: make(map[string]*Node),
        edges: make(map[string][]string),
    }
}

// AddNode adds a node to the graph.
func (d *DAG) AddNode(name string) error {
    if _, exists := d.nodes[name]; exists {
        return fmt.Errorf("node %s already exists", name)
    }
    d.nodes[name] = &Node{Name: name}
    return nil
}

// TopologicalSort returns nodes in topologically sorted order.
// Returns error if cycle detected.
func (d *DAG) TopologicalSort() ([]string, error) {
    // Kahn's algorithm implementation
    // ...
}
```

**Update callers** - `core/registry.go`:
```go
package core

import (
    "github.com/kousha/gometa/internal/dag"  // New import
)

// Registry manages module registration and ordering
type Registry struct {
    modules map[string]Module
    dag     *dag.DAG  // Updated type reference
}

// NewRegistry creates a new registry
func NewRegistry() *Registry {
    return &Registry{
        modules: make(map[string]Module),
        dag:     dag.New(),  // Updated constructor
    }
}

// Validate performs dependency validation
func (r *Registry) Validate() error {
    // Build dependency graph
    for name, module := range r.modules {
        if err := r.dag.AddNode(name); err != nil {
            return err
        }
        for _, dep := range module.DependsOn() {
            if err := r.dag.AddEdge(dep, name); err != nil {
                return err
            }
        }
    }

    // Check for cycles
    _, err := r.dag.TopologicalSort()
    return err
}
```

### Example 4: Complete Migration Workflow

**Step-by-step for Task 1.2 (Logger Migration)**:

```bash
# 1. Pre-Migration: Identify code
cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
wc -l core/logger.go
# Output: 245 core/logger.go

# 2. Pre-Migration: Review dependencies
grep -E "^import|^\t\"" core/logger.go
# Output: log/slog, os

grep -rn "core\.Logger\|core\.NewLogger" --include="*.go" . | wc -l
# Output: 42 references

# 3. Pre-Migration: Create target structure
mkdir -p internal/logger
rm -f internal/logger/README.md

# 4. Migration: Copy code
cp core/logger.go internal/logger/slog_logger.go

# 5. Migration: Update package declaration
# Edit internal/logger/slog_logger.go:
#   Change "package core" to "package logger"

# 6. Migration: Fix imports
# No changes needed (only stdlib imports)

# 7. Migration: Update callers (42 files)
# For each file, update:
#   import "github.com/kousha/gometa/internal/logger"
#   core.Logger → Logger (if in same package) or logger.Logger
#   core.NewLogger() → logger.New()

# 8. Post-Migration: Run tests
go test ./... -v
# All tests pass ✓

# 9. Post-Migration: Race detector
go test -race ./... -timeout 5m
# No races detected ✓

# 10. Post-Migration: Coverage
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | grep total
# total: (statements) 91.8% ✓

# 11. Post-Migration: Linting
golangci-lint run ./... --timeout 5m
# No issues ✓

# 12. Post-Migration: Remove old file
git rm core/logger.go

# 13. Post-Migration: Commit
git add internal/logger/ core/ modules/
git commit -m "Fixes #272: Migrate logger from core/ to internal/logger/

Migrated 245 LOC from core/logger.go to internal/logger/slog_logger.go.
Updated 42 references across codebase.

Changes:
- Created internal/logger package
- Moved Logger implementation to internal/
- Kept Logger interface in core/ for public API
- Updated all import paths
- All tests passing, coverage maintained at 91.8%

Part of Phase 1 Core Foundation Refactoring (Task 1.2)."

git push origin phase-1/core-refactoring
```

---

## Summary

This checklist ensures consistent, safe migrations across all Phase 1 tasks. Key principles:

1. **Plan before migrating**: Understand dependencies and callers
2. **Keep interfaces public**: Implementation details go internal
3. **Update incrementally**: One package at a time
4. **Test thoroughly**: All tests, race detector, coverage, linting
5. **Document changes**: Update README, ARCHITECTURE, godoc
6. **Verify before merge**: All checks green

**Target Metrics**:
- Test coverage: ≥90%
- Race conditions: 0
- Lint errors: 0
- Build errors: 0

**For Questions**: Refer to CLAUDE.md Section "Migration Patterns" or ask in #phase-1-refactoring channel.

---

**Document Version**: 1.0
**Last Updated**: 2025-11-07
**Phase**: Phase 1 - Core Foundation Refactoring
**Related**: PHASE_1_KICKOFF.md, MASTER_TASK_BREAKDOWN.md

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
