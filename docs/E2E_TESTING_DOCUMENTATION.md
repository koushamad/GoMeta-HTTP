# End-to-End Testing Documentation

**Version:** 1.0.0
**Last Updated:** 2025-11-05
**Status:** Active Development

## Table of Contents

1. [Overview](#overview)
2. [Testing Strategy](#testing-strategy)
3. [Test Coverage Summary](#test-coverage-summary)
4. [Module Test Documentation](#module-test-documentation)
5. [Running E2E Tests](#running-e2e-tests)
6. [Test Patterns and Best Practices](#test-patterns-and-best-practices)
7. [Future Test Development](#future-test-development)

---

## Overview

This document provides comprehensive documentation for all End-to-End (E2E) tests in the GoMeta-HTTP project. E2E tests verify complete module functionality from initialization through shutdown, including integration with dependencies, event handling, and race-condition safety.

### Purpose

E2E tests serve to:
- **Verify complete module workflows** (Init → Process → Shutdown)
- **Test integration** with dependent modules
- **Validate event publishing** and subscription
- **Ensure thread safety** (race-condition free)
- **Confirm context data storage** and retrieval
- **Test real-world scenarios** with actual data

### Key Metrics

| Metric | Value |
|--------|-------|
| **Total Modules Tested** | 7 |
| **Total Test Lines** | ~2,912 |
| **Total Test Functions** | 28 |
| **Pass Rate** | 100% |
| **Race Detector Status** | Clean (0 races) |
| **Code Coverage Impact** | Significantly improved module coverage |

---

## Testing Strategy

### Build Tag

All E2E tests use the build tag `// +build e2e` to separate them from unit tests:

```go
// +build e2e

package module_test
```

Run with: `go test -tags=e2e ./...`

### Test Structure

Each module follows a consistent test structure:

1. **FullPipeline Test** - Complete Init → Process → Shutdown
2. **Feature-Specific Tests** - Test major module features
3. **Integration Tests** - Test with dependent modules
4. **Event Tests** - Verify event publishing/subscription

### Thread Safety

All event-based tests use `sync.Mutex` for race-free access:

```go
var mu sync.Mutex
var eventReceived bool

ctx.EventBus.Subscribe("event.name", func(event core.Event) {
    mu.Lock()
    defer mu.Unlock()
    eventReceived = true
})

// Later: read with mutex protection
mu.Lock()
received := eventReceived
mu.Unlock()
```

---

## Test Coverage Summary

### Completed Modules (Phase 1)

| Phase | Module | PR | Lines | Tests | Status |
|-------|--------|-----|-------|-------|--------|
| 1B | Plugin | [#221](https://github.com/iRavenIO/GoMeta-HTTP/pull/221) | ~500 | 4 | ✅ Merged |
| 1C | Compiler | [#223](https://github.com/iRavenIO/GoMeta-HTTP/pull/223) | ~388 | 4 | ✅ Merged |
| 1D | Parser | [#224](https://github.com/iRavenIO/GoMeta-HTTP/pull/224) | ~349 | 4 | ✅ Merged |
| 1E | Template | [#225](https://github.com/iRavenIO/GoMeta-HTTP/pull/225) | ~357 | 4 | ✅ Merged |
| 1F | Generator | [#226](https://github.com/iRavenIO/GoMeta-HTTP/pull/226) | ~500 | 4 | ✅ Merged |
| 1G | Migration | [#227](https://github.com/iRavenIO/GoMeta-HTTP/pull/227) | ~415 | 4 | ✅ Merged |
| 1H | Builder | [#228](https://github.com/iRavenIO/GoMeta-HTTP/pull/228) | ~403 | 4 | ✅ Open |
| **TOTAL** | **7 modules** | - | **~2,912** | **28** | - |

### Pending Modules (Phase 2)

| Module | Priority | Estimated Lines | Notes |
|--------|----------|----------------|-------|
| CLI | High | ~400 | Command registration, parsing |
| Admin | Medium | ~350 | Admin metadata, management |
| Policy | Medium | ~350 | RBAC, policy enforcement |
| CommandReg | Low | ~250 | urfave CLI generation |

---

## Module Test Documentation

### 1. Plugin Module (Phase 1B)

**File:** `modules/plugin/e2e_test.go`
**Lines:** ~500
**PR:** [#221](https://github.com/iRavenIO/GoMeta-HTTP/pull/221)

#### Tests

1. **TestE2E_Plugin_FullPipeline**
   - Complete lifecycle (Init → Process → Shutdown)
   - Plugin registration and discovery
   - Metadata storage in context
   - Event publishing (before/after load)

2. **TestE2E_Plugin_LoadingPipeline**
   - Multiple plugin loading
   - Dependency resolution
   - Load order validation
   - Hook execution

3. **TestE2E_Plugin_HotReload**
   - Runtime plugin reloading
   - State preservation
   - Reload event publishing
   - No downtime verification

4. **TestE2E_Plugin_Events**
   - Event subscription/publishing
   - plugin.loaded event
   - plugin.unloaded event
   - Thread-safe handlers (mutex)

#### Key Features Tested

- ✅ Plugin registration and metadata
- ✅ Dependency resolution (DAG)
- ✅ Plugin loading/unloading
- ✅ Hot reload functionality
- ✅ Hook system
- ✅ Event publishing
- ✅ Race-condition safety

---

### 2. Compiler Module (Phase 1C)

**File:** `modules/compiler/e2e_test.go`
**Lines:** ~388
**PR:** [#223](https://github.com/iRavenIO/GoMeta-HTTP/pull/223)

#### Tests

1. **TestE2E_Compiler_FullPipeline**
   - Complete lifecycle testing
   - Single platform compilation (linux/amd64)
   - Binary output verification
   - Compilation result storage

2. **TestE2E_Compiler_MultiPlatform**
   - 4 platforms: linux/amd64, linux/arm64, darwin/amd64, darwin/arm64
   - Parallel compilation (2 workers)
   - Binary verification for all platforms
   - Platform-specific output paths

3. **TestE2E_Compiler_VersionStamping**
   - Version embedding (2.0.0-beta)
   - Build time stamping
   - Git commit reference
   - ldflags usage

4. **TestE2E_Compiler_BuildConfiguration**
   - Custom build flags (-trimpath, -v)
   - Custom ldflags (-s, -w)
   - Build tags (integration)
   - Configuration validation

#### Key Features Tested

- ✅ Single/multi-platform compilation
- ✅ Version stamping
- ✅ Build time recording
- ✅ Custom build flags
- ✅ Custom ldflags
- ✅ Build tags
- ✅ Parallel compilation
- ✅ Binary verification

---

### 3. Parser Module (Phase 1D)

**File:** `modules/parser/e2e_test.go`
**Lines:** ~349
**PR:** [#224](https://github.com/iRavenIO/GoMeta-HTTP/pull/224)

#### Tests

1. **TestE2E_Parser_FullPipeline**
   - Complete parsing workflow
   - Struct discovery in testdata
   - Event publishing (before/after parse)
   - Enriched structs in context
   - JSON schema generation

2. **TestE2E_Parser_AnnotationProcessing**
   - @model annotation parsing
   - @table annotation parsing
   - @http annotation parsing (multiple)
   - @policy annotation parsing
   - Annotation set verification

3. **TestE2E_Parser_RelationshipDetection**
   - Direct relationships (struct → struct)
   - Reverse relationships (referenced by)
   - Relationship map creation
   - Metadata enrichment

4. **TestE2E_Parser_MetadataEnrichment**
   - Field type classification
   - Type info generation
   - JSON schema creation
   - Enriched field metadata

#### Key Features Tested

- ✅ Struct parsing from Go files
- ✅ Annotation extraction (@model, @table, @http, @policy)
- ✅ Relationship detection (direct/reverse)
- ✅ Type classification (primitive, struct, slice, map)
- ✅ JSON schema generation
- ✅ Metadata enrichment
- ✅ Event publishing
- ✅ Context storage

---

### 4. Template Module (Phase 1E)

**File:** `modules/template/e2e_test.go`
**Lines:** ~357
**PR:** [#225](https://github.com/iRavenIO/GoMeta-HTTP/pull/225)

#### Tests

1. **TestE2E_Template_FullPipeline**
   - Template module initialization
   - Registry/composer/engine setup
   - 8 builtin templates registered
   - Template stats generation

2. **TestE2E_Template_BuiltinTemplates**
   - crud.handler, crud.service
   - rest.handler, rest.routes
   - model.struct, model.repo
   - migration.up, test.handler
   - Template execution with data

3. **TestE2E_Template_CustomTemplates**
   - Custom template registration
   - Category assignment
   - Template retrieval
   - Category listing
   - Custom template execution

4. **TestE2E_Template_TemplateEngine**
   - Simple templates (Hello {{.Name}})
   - Conditionals (if/else)
   - Loops (range)
   - Custom functions (pascalCase, camelCase, snakeCase, pluralize)
   - Nested data access
   - Error handling
   - Chained functions

#### Key Features Tested

- ✅ Template registry management
- ✅ 8 builtin templates
- ✅ Custom template registration
- ✅ Category management
- ✅ Template execution
- ✅ Custom functions (pascalCase, camelCase, snakeCase, pluralize)
- ✅ Conditionals and loops
- ✅ Nested data access
- ✅ Error handling

---

### 5. Generator Module (Phase 1F)

**File:** `modules/generator/e2e_test.go`
**Lines:** ~500
**PR:** [#226](https://github.com/iRavenIO/GoMeta-HTTP/pull/226)

#### Tests

1. **TestE2E_Generator_FullPipeline**
   - Complete generation workflow
   - Single target (model) generation
   - File writing verification
   - Generation stats tracking
   - Write results/stats storage

2. **TestE2E_Generator_MultipleTargets**
   - 3 targets: model, handler, service
   - 2 structs: User, Product
   - 2 × 3 = 6 results expected
   - 100% success rate verification
   - Stats validation

3. **TestE2E_Generator_DryRunMode**
   - Generation without file writes
   - DryRun: true configuration
   - Results created (in-memory)
   - No files written to disk
   - Stats available

4. **TestE2E_Generator_Events**
   - before.generate event
   - after.generate event
   - before.write event
   - after.write event
   - file.created event
   - generator.complete event

#### Key Features Tested

- ✅ Code generation for structs
- ✅ Multi-target generation (model, handler, service)
- ✅ File writing (atomic operations)
- ✅ Dry run mode
- ✅ Generation statistics (SuccessCount, ErrorCount, TotalFiles, TotalSize)
- ✅ Event publishing (6 event types)
- ✅ Template integration
- ✅ Parser integration

---

### 6. Migration Module (Phase 1G)

**File:** `modules/migration/e2e_test.go`
**Lines:** ~415
**PR:** [#227](https://github.com/iRavenIO/GoMeta-HTTP/pull/227)

#### Tests

1. **TestE2E_Migration_FullPipeline**
   - 2 migrations (001, 002)
   - Version sorting verification
   - Migration plan creation (DirectionUp)
   - Event publishing (before/after migrate)
   - Context storage (all, count, plan)

2. **TestE2E_Migration_MultipleMigrations**
   - 3 migrations (registered: 003, 001, 002)
   - Sorted order: 001 → 002 → 003
   - Registry methods (Count, GetAll, Get, Has, GetVersions)
   - Version listing verification

3. **TestE2E_Migration_PlanExecution**
   - DirectionUp execution (Up functions called)
   - DirectionDown execution (Down functions called)
   - Empty plan validation (fails)
   - Valid plan validation (passes)

4. **TestE2E_Migration_Events**
   - before.migrate event
   - after.migrate event
   - Event data (migration_count: 3)
   - Thread-safe handlers (mutex)

#### Key Features Tested

- ✅ Migration registration
- ✅ Version sorting (non-sequential → sorted)
- ✅ Registry methods (Count, GetAll, Get, Has, GetVersions)
- ✅ Migration plan creation
- ✅ UP/DOWN execution
- ✅ Plan validation
- ✅ Event publishing
- ✅ Thread safety (mutex-protected)

---

### 7. Builder Module (Phase 1H)

**File:** `modules/builder/e2e_test.go`
**Lines:** ~403
**PR:** [#228](https://github.com/iRavenIO/GoMeta-HTTP/pull/228)

#### Tests

1. **TestE2E_Builder_FullPipeline**
   - Complete build lifecycle
   - Valid Go file compilation
   - ValidationSyntax level
   - StrategyUnified build
   - Config/results/stats storage
   - 100% success rate

2. **TestE2E_Builder_UnifiedStrategy**
   - Multiple Go files (main.go, util.go)
   - Unified compilation
   - Single build result
   - BuildStats verification
   - Success/failure counts

3. **TestE2E_Builder_ValidationLevels**
   - ValidationNone (no validation)
   - ValidationSyntax (compile only)
   - ValidationVet (+ static analysis)
   - All levels pass with valid code

4. **TestE2E_Builder_Events**
   - before.build event
   - after.build event
   - build.complete event
   - Thread-safe handlers (mutex)

#### Key Features Tested

- ✅ Compiler initialization (Go version detection)
- ✅ Validator initialization
- ✅ Artifact manager initialization
- ✅ Unified build strategy
- ✅ Multiple validation levels (None, Syntax, Vet)
- ✅ BuildStats (SuccessfulBuilds, FailedBuilds)
- ✅ BuildReport generation
- ✅ Event publishing
- ✅ Real Go code compilation

---

## Running E2E Tests

### Run All E2E Tests

```bash
# Run all E2E tests
go test -v -tags=e2e ./...

# Run with race detector
go test -race -tags=e2e ./...

# Run specific module
go test -v -tags=e2e ./modules/parser/

# Run specific test
go test -v -tags=e2e -run TestE2E_Parser_FullPipeline ./modules/parser/
```

### Run E2E Tests in CI/CD

E2E tests are integrated into the CI/CD pipeline:

```yaml
# .github/workflows/test.yml
- name: Run E2E Tests
  run: go test -race -tags=e2e -v ./...
```

### Performance Considerations

| Module | Avg Test Time | Race Detector Time |
|--------|---------------|-------------------|
| Plugin | ~0.5s | ~1.2s |
| Compiler | ~0.4s | ~1.5s |
| Parser | ~0.5s | ~1.4s |
| Template | ~0.4s | ~1.4s |
| Generator | ~0.6s | ~1.5s |
| Migration | ~0.5s | ~1.4s |
| Builder | ~0.6s | ~1.5s |
| **Total** | **~3.5s** | **~10s** |

---

## Test Patterns and Best Practices

### 1. Module Interface Testing

Always verify module interface implementation:

```go
func TestE2E_Module_FullPipeline(t *testing.T) {
    module := New()

    // Verify interface
    assert.Equal(t, "module", module.Name())
    assert.Equal(t, []string{"dependency"}, module.DependsOn())
    assert.Equal(t, core.PriorityNormal, module.Priority())
}
```

### 2. Context Data Verification

Always verify data stored in context:

```go
// Store in module
ctx.Set("module.data", data)

// Verify in test
data, ok := ctx.Get("module.data")
require.True(t, ok, "module.data should be in context")
require.NotNil(t, data, "Data should not be nil")
```

### 3. Event Testing Pattern

Use mutex for race-free event handling:

```go
var mu sync.Mutex
var eventReceived bool
var eventData interface{}

ctx.EventBus.Subscribe("event.name", func(event core.Event) {
    mu.Lock()
    defer mu.Unlock()
    eventReceived = true
    eventData = event.Data
})

// Process module
module.Process(ctx)

// Wait for events
time.Sleep(10 * time.Millisecond)

// Verify with mutex
mu.Lock()
received := eventReceived
data := eventData
mu.Unlock()

assert.True(t, received, "Event should be published")
```

### 4. Temporary Directory Pattern

Always use temp directories with cleanup:

```go
tempDir, err := os.MkdirTemp("", "module_e2e_*")
require.NoError(t, err)
defer os.RemoveAll(tempDir)
```

### 5. Mock Data Creation

Create realistic mock data for testing:

```go
mockStruct := &parser.EnrichedStruct{
    StructDefinition: &parser.StructDefinition{
        Name:    "User",
        Package: "models",
        Fields: []*parser.FieldDefinition{
            {Name: "ID", Type: "int"},
            {Name: "Name", Type: "string"},
        },
    },
}
```

### 6. Error Handling

Always test both success and failure paths:

```go
// Test success
err := module.Process(ctx)
require.NoError(t, err, "Process should succeed")

// Test failure
invalidModule := NewWithConfig(invalidConfig)
err = invalidModule.Init(ctx)
assert.Error(t, err, "Init should fail with invalid config")
```

---

## Future Test Development

### Phase 2: Remaining Modules

#### CLI Module (High Priority)

**Estimated Lines:** ~400
**Tests to implement:**
1. Command registration and discovery
2. Command parsing and validation
3. Command execution
4. Flag/argument handling
5. Help generation
6. Event publishing

#### Admin Module (Medium Priority)

**Estimated Lines:** ~350
**Tests to implement:**
1. Admin metadata management
2. Resource discovery
3. Admin operations
4. Permission checking
5. Event publishing

#### Policy Module (Medium Priority)

**Estimated Lines:** ~350
**Tests to implement:**
1. RBAC type definitions
2. Policy creation and validation
3. Permission enforcement
4. Role management
5. Event publishing

#### CommandReg Module (Low Priority)

**Estimated Lines:** ~250
**Tests to implement:**
1. urfave CLI generation
2. Command registration
3. Flag generation
4. Subcommand handling

### Coverage Goals

| Goal | Target | Current | Status |
|------|--------|---------|--------|
| Module Coverage | 100% | 64% (7/11) | 🔄 In Progress |
| Test Lines | ~4,000 | ~2,912 | 🔄 73% |
| Race Detector Clean | 100% | 100% | ✅ Complete |
| CI Integration | 100% | 100% | ✅ Complete |

### Test Quality Metrics

- ✅ All tests use `// +build e2e` tag
- ✅ All tests are race-condition free
- ✅ All tests use mutex for event handlers
- ✅ All tests verify context data
- ✅ All tests clean up resources
- ✅ All tests have descriptive logging
- ✅ All tests follow naming conventions

---

## Contributing to E2E Tests

### Adding New E2E Tests

1. **Create test file:** `modules/<module>/e2e_test.go`
2. **Add build tag:** `// +build e2e`
3. **Follow naming:** `TestE2E_<Module>_<Feature>`
4. **Implement patterns:**
   - FullPipeline test (required)
   - Feature-specific tests
   - Event tests (with mutex)
5. **Run tests:**
   ```bash
   go test -v -tags=e2e ./modules/<module>/
   go test -race -tags=e2e ./modules/<module>/
   ```
6. **Create PR** with comprehensive description

### Test Review Checklist

- [ ] Build tag `// +build e2e` present
- [ ] All tests pass locally
- [ ] Race detector clean
- [ ] Mutex used for event handlers
- [ ] Temp directories cleaned up
- [ ] Context data verified
- [ ] Descriptive test logging
- [ ] Documentation updated

---

## References

- [GoMeta Architecture](../ARCHITECTURE.md)
- [Testing Standards](../STANDARDS.md)
- [Module Documentation](../MODULES.md)
- [CI/CD Documentation](TECHNICAL/CICD.md)

---

**Last Updated:** 2025-11-05
**Maintainer:** Claude Code AI
**Status:** Active Development

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
