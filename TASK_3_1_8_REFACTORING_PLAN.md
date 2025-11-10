# Task 3.1.8: Module Error Refactoring Plan

## Executive Summary

**Task**: Update all modules to use typed errors instead of generic `fmt.Errorf()` and `errors.New()`
**Estimated Effort**: 16-32 hours (original estimate confirmed)
**Scope**: 750 error call sites across 147 source files in 12 modules
**Status**: Planning Complete, Ready to Execute

---

## Scope Analysis

### Error Count by Module

| Module | fmt.Errorf Count | Priority | Complexity |
|--------|------------------|----------|------------|
| **plugin** | 222 | P0 | High |
| **parser** | 92 | P0 | Medium |
| **template** | 79 | P1 | Medium |
| **builder** | 75 | P1 | Medium |
| **generator** | 43 | P1 | Low |
| **Other modules** | 239 | P2 | Mixed |
| **TOTAL** | **750** | - | - |

### Files to Modify

- **Source Files**: 147 non-test Go files
- **Test Files**: ~150+ test files (need updates for error assertions)
- **Total Impact**: ~300 files

---

## Refactoring Strategy

### Phase 1: Proof of Concept (2-3 hours)
**Goal**: Establish refactoring pattern with one small module

1. Select generator module (43 errors, 6 files)
2. Refactor one file (generator.go) as proof of concept
3. Document refactoring patterns
4. Update tests for that file
5. Verify all tests pass

**Deliverable**:
- Refactored generator.go
- Pattern documentation
- Working tests

### Phase 2: Core Module Refactoring (8-12 hours)
**Goal**: Refactor high-value core modules

1. **generator** (43 errors) - 2 hours
2. **builder** (75 errors) - 3 hours
3. **template** (79 errors) - 3 hours
4. **parser** (92 errors) - 4 hours

**Deliverable**: 4 core modules using typed errors

### Phase 3: Plugin System Refactoring (6-8 hours)
**Goal**: Refactor largest module

1. **plugin** (222 errors) - 6-8 hours
   - plugin/manager.go
   - plugin/loader.go
   - plugin/validator.go
   - plugin/lifecycle.go
   - plugin/communication.go
   - plugin subdirectories

**Deliverable**: Plugin system using typed errors

### Phase 4: Remaining Modules (4-6 hours)
**Goal**: Complete remaining modules

1. admin, cli, commandreg, compiler, migration, policy, scaffold
2. Update any remaining fmt.Errorf() calls

**Deliverable**: All modules using typed errors

### Phase 5: Testing & Validation (2-3 hours)
**Goal**: Ensure everything works

1. Run full test suite
2. Fix any test failures
3. Check coverage hasn't decreased
4. Run race detector
5. Final validation

**Deliverable**: All tests passing, no regressions

---

## Refactoring Patterns

### Pattern 1: Invalid Input Errors

**Before**:
```go
if field == "" {
    return fmt.Errorf("field %s is required", fieldName)
}
```

**After**:
```go
if field == "" {
    return errors.NewInvalidInput(fieldName, "field is required").
        WithOperation("validateField").
        WithModule("generator")
}
```

### Pattern 2: File System Errors

**Before**:
```go
data, err := os.ReadFile(path)
if err != nil {
    return fmt.Errorf("failed to read file %s: %w", path, err)
}
```

**After**:
```go
data, err := os.ReadFile(path)
if err != nil {
    return errors.NewFileSystem("read", path, err.Error()).
        WithCause(err).
        WithOperation("loadTemplate").
        WithModule("generator")
}
```

### Pattern 3: Invalid Configuration Errors

**Before**:
```go
if cfg.OutputDir == "" {
    return fmt.Errorf("output directory not configured")
}
```

**After**:
```go
if cfg.OutputDir == "" {
    return errors.NewInvalidConfig("output directory not configured").
        WithContext("config_field", "output_dir").
        WithModule("generator")
}
```

### Pattern 4: Module/Dependency Errors

**Before**:
```go
parser, ok := ctx.Get("parser.result")
if !ok {
    return fmt.Errorf("parser output not found in context")
}
```

**After**:
```go
parser, ok := ctx.Get("parser.result")
if !ok {
    return errors.NewNotFound("parser output", "context").
        WithContext("key", "parser.result").
        WithModule("generator").
        WithDependencies([]string{"parser"})
}
```

### Pattern 5: Internal Errors

**Before**:
```go
if result == nil {
    return fmt.Errorf("unexpected nil result")
}
```

**After**:
```go
if result == nil {
    return errors.NewInternal("unexpected nil result").
        WithContext("expected_type", "GeneratorResult").
        WithModule("generator").
        WithOperation("processTemplate")
}
```

### Pattern 6: Error Wrapping with Context

**Before**:
```go
if err := writeFile(path, content); err != nil {
    return fmt.Errorf("failed to write output: %w", err)
}
```

**After**:
```go
if err := writeFile(path, content); err != nil {
    if fsErr, ok := err.(*errors.FileSystemError); ok {
        // Already a typed error, just add context
        return fsErr.WithModule("generator").WithOperation("generateCode")
    }
    // Wrap generic error
    return errors.NewFileSystem("write", path, err.Error()).
        WithCause(err).
        WithModule("generator").
        WithOperation("generateCode")
}
```

---

## Error Type Selection Guide

### Use InvalidInput when:
- User-provided input is invalid
- Function parameters are invalid
- Request data doesn't meet requirements
- Validation fails

### Use InvalidConfig when:
- Configuration is missing or invalid
- Config file parsing fails
- Environment variables are missing
- Settings are incompatible

### Use FileSystem when:
- File read/write fails
- Directory creation fails
- Path resolution fails
- Permission errors

### Use NotFound when:
- Resource doesn't exist
- Context key missing
- Module dependency not available
- Lookup fails

### Use Internal when:
- Unexpected nil values
- Logic errors
- State inconsistencies
- Programming errors

### Use Database when:
- DB connection fails
- Query execution fails
- Transaction errors
- Migration errors

### Use ModuleError when:
- Module lifecycle errors (Init, Process, Shutdown)
- Module dependencies missing
- Module-specific failures

---

## Test Update Patterns

### Pattern 1: Error Type Assertions

**Before**:
```go
if err == nil {
    t.Fatal("expected error, got nil")
}
if !strings.Contains(err.Error(), "required") {
    t.Errorf("expected 'required' in error, got: %v", err)
}
```

**After**:
```go
if err == nil {
    t.Fatal("expected error, got nil")
}
if !errors.Is(err, errors.ErrCodeInvalidInput) {
    t.Errorf("expected InvalidInput error, got: %T", err)
}
if coreErr, ok := err.(errors.CoreError); ok {
    if coreErr.Code() != errors.ErrCodeInvalidInput {
        t.Errorf("expected ErrCodeInvalidInput, got: %s", coreErr.Code())
    }
}
```

### Pattern 2: Error Context Verification

**Before**:
```go
if err == nil {
    t.Fatal("expected error")
}
```

**After**:
```go
if err == nil {
    t.Fatal("expected error")
}
// Verify error has proper context
ctx := errors.GetContext(err)
if ctx["module"] != "generator" {
    t.Errorf("expected module 'generator', got: %v", ctx["module"])
}
```

---

## Risk Assessment

### Low Risk Areas
- ✅ Generator module (43 errors, well-tested)
- ✅ Builder module (75 errors, straightforward)
- ✅ Template module (79 errors, clear patterns)

### Medium Risk Areas
- ⚠️ Parser module (92 errors, complex logic)
- ⚠️ Remaining modules (239 errors, varied complexity)

### High Risk Areas
- 🚨 Plugin module (222 errors, complex interactions)
- 🚨 Test suite updates (~150+ test files)

### Mitigation Strategies

1. **Incremental Approach**: Refactor one module at a time
2. **Test-Driven**: Run tests after each module
3. **Git Commits**: Commit after each module for easy rollback
4. **Pattern Documentation**: Document patterns as we go
5. **Code Review**: Review each module before moving to next

---

## Success Criteria

### Must Have
- ✅ All 750 fmt.Errorf() calls replaced with typed errors
- ✅ All tests passing (no regressions)
- ✅ Test coverage maintained or improved
- ✅ No race conditions introduced
- ✅ Go vet passes

### Should Have
- ✅ Consistent error context across all modules
- ✅ Error recovery hints added where applicable
- ✅ Module names added to all errors
- ✅ Operation names added to complex errors

### Nice to Have
- Improved error messages
- Better error categorization
- Enhanced error recovery suggestions

---

## Execution Plan

### Option A: Full Refactoring (16-32 hours)
Execute all 5 phases sequentially

**Pros**:
- Complete task in one session
- Consistent patterns throughout
- No partial state

**Cons**:
- Long execution time
- High risk if issues found late
- Difficult to pause mid-refactoring

### Option B: Incremental Refactoring (Recommended)
Execute Phase 1 now, get approval, then continue

**Pros**:
- Proof of concept first
- Pattern validation before scaling
- Easy to pause/resume
- Lower risk

**Cons**:
- Longer total calendar time
- Multiple sessions needed

### Option C: Defer to Future Sprint
Document plan, defer execution

**Pros**:
- No immediate time investment
- Can plan for dedicated refactoring sprint
- Other priorities can be addressed

**Cons**:
- Technical debt remains
- Error handling inconsistent
- Benefits of typed errors not realized

---

## Recommendation

**Execute Option B: Incremental Refactoring**

1. **Now (2-3 hours)**: Execute Phase 1 (generator module proof of concept)
2. **User Review**: Review patterns and approach
3. **Continue**: If approved, execute Phases 2-5 in subsequent sessions

This approach:
- Validates the refactoring pattern
- Demonstrates value with minimal risk
- Allows for adjustments before full-scale refactoring
- Provides natural pause points

---

## Next Steps

1. ✅ Analysis complete
2. ⏸️ **WAITING FOR APPROVAL**: Proceed with Phase 1 (generator module)?
3. ⏸️ Execute Phase 1 (2-3 hours)
4. ⏸️ Review and iterate patterns
5. ⏸️ Execute Phases 2-5 (14-29 hours)

---

**Created**: 2025-11-10
**Estimated Total Effort**: 16-32 hours
**Recommended Approach**: Incremental (Option B)
**Status**: Ready to Execute Phase 1

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
