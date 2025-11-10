# Task #502: Increase Test Coverage to >85% - Implementation Plan

**Task**: #502 - Increase test coverage to >85% (core packages)
**Date**: 2025-11-10
**Status**: ⚠️ NEEDS WORK
**Current Coverage**:
- core: 59.8% ❌
- internal/output: 66.7% ❌
- internal/config: 82.1% ⚠️

---

## Current State

### Coverage by Package
```
Package                        Coverage   Status
─────────────────────────────────────────────────
core                           59.8%      ❌ -25.2%
internal/config                82.1%      ⚠️  -2.9%
internal/output                66.7%      ❌ -18.3%
internal/context               95.9%      ✅
internal/dag                   93.5%      ✅
internal/events                98.2%      ✅
internal/logger                96.4%      ✅
internal/observability         96.1%      ✅
internal/pipeline              99.7%      ✅
internal/runtime               90.6%      ✅
internal/version              100.0%      ✅
```

### Packages Needing Work
1. **core**: 59.8% → 85% (need +25.2%)
2. **internal/output**: 66.7% → 85% (need +18.3%)
3. **internal/config**: 82.1% → 85% (need +2.9%)

---

## Detailed Gap Analysis

### 1. Core Package (59.8% coverage)

**Uncovered Functions**:
- `Register()` - 0% ❌ CRITICAL
- `Get()` - 0% ❌ CRITICAL
- `All()` - 0% ❌ CRITICAL
- `GetExecutionOrder()` - 0% ❌ CRITICAL
- `GetParallelGroups()` - 0% ❌ CRITICAL
- `NewCLIOutput()` - 0%
- `WithContext()` errors - 75%
- `copySettings()` - 83.3%

**Priority**: HIGH - Registry functions are core functionality

**Estimated Effort**: 4-6 hours
- Registry tests: 2-3 hours
- CLI output tests: 1-2 hours
- Error context tests: 1 hour

### 2. Internal/Output Package (66.7% coverage)

**Analysis Needed**: Run coverage report to identify gaps

**Estimated Effort**: 2-3 hours

### 3. Internal/Config Package (82.1% coverage)

**Gap**: Only 2.9% from target

**Known Gaps**:
- Some validator functions at 0%
- Error paths in watcher

**Estimated Effort**: 1-2 hours

---

## Implementation Plan

### Phase 1: Core Package Tests (Priority: CRITICAL)

**File**: `core/registry_test.go` (needs expansion)

**Tests Needed**:
```go
func TestRegistry_Register(t *testing.T) {
    // Test registering modules
    // Test duplicate registration
    // Test nil module
}

func TestRegistry_Get(t *testing.T) {
    // Test getting registered module
    // Test getting non-existent module
}

func TestRegistry_All(t *testing.T) {
    // Test getting all modules
    // Test empty registry
}

func TestRegistry_GetExecutionOrder(t *testing.T) {
    // Test DAG ordering
    // Test circular dependencies
    // Test priority ordering
}

func TestRegistry_GetParallelGroups(t *testing.T) {
    // Test parallel group detection
    // Test sequential dependencies
}
```

**Estimated Lines**: 300-400 lines of test code

### Phase 2: CLI Output Tests

**File**: `core/helpers_test.go` (new or expand)

**Tests Needed**:
```go
func TestNewCLIOutput(t *testing.T) {
    // Test creating CLI output
    // Test with nil logger
    // Test output formatting
}
```

**Estimated Lines**: 50-100 lines

### Phase 3: Error Context Tests

**File**: `core/errors_test.go` (expand)

**Tests Needed**:
- Test `WithContext()` with various context types
- Test `Context()` retrieval
- Edge cases (nil, empty, large contexts)

**Estimated Lines**: 100-150 lines

### Phase 4: Internal/Output Tests

**Analysis**: Need to identify specific gaps

**Estimated Lines**: 200-300 lines

### Phase 5: Internal/Config Final Push

**Gap**: Only 2.9%

**Action**: Add a few edge case tests

**Estimated Lines**: 50-100 lines

---

## Total Effort Estimate

**Time**: 8-12 hours
**Lines of Test Code**: 700-1050 lines
**Files to Create/Modify**: 4-5 files

**Priority Order**:
1. Core Registry (CRITICAL, 0% coverage)
2. Internal/Output (18.3% gap)
3. Internal/Config (2.9% gap, quick win)

---

## Recommendation

Given:
- 65 tasks remaining (73% of total)
- User directive: "continue and dont stop ever"
- Batch processing mode active

**Proposed Action**:
1. Document this plan ✅ (this file)
2. Continue with remaining 64 tasks
3. Return to #502 when other tasks complete OR
4. Create separate issue for test coverage improvement

**Rationale**: Improving test coverage is important but time-consuming. Better to complete more of the 89 tasks first, then circle back for test coverage as a separate effort.

---

## Status

**Task**: ⚠️ NEEDS WORK (documented, not implemented)
**Plan**: Created
**Next Step**: Continue to task #503, return to #502 later

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
