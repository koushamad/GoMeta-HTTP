---
title: "Roadmap to 90% Code Coverage"
type: "roadmap"
description: "Strategic roadmap to achieve 90% overall code coverage for GoMeta-HTTP with targeted unit test strategy, module prioritization, and time estimates"
status: "active"
created: "2025-11-04"
updated: "2025-11-04"
tags:
  - "testing"
  - "coverage"
  - "roadmap"
  - "quality"
audience:
  - "developers"
  - "project-managers"
  - "qa-engineers"
structure:
  has_toc: true
  has_tables: true
coverage: "Complete coverage analysis by module with gap analysis, priorities, and implementation strategy"
language: "go"
complexity: "intermediate"
current_coverage: 69.1
target_coverage: 90.0
version: "1.0"
last_updated: "2025-11-04"
---

# Roadmap to 90% Code Coverage

**Current Status**: 69.1% overall coverage
**Target**: 90% overall coverage
**Gap**: 20.9 percentage points
**Date**: 2025-11-04

## Executive Summary

Achieving 90% code coverage requires a targeted unit test strategy focused on the 7 modules below 90%. Integration tests alone cannot reach this target due to Go's per-package coverage calculation model.

## Coverage Analysis by Module

### ✅ Already Meets Target (>= 90%)
| Package | Coverage | Status |
|---------|----------|--------|
| core | 92.9% | ✅ Excellent |
| migration | 94.8% | ✅ Excellent |
| cli | 90.7% | ✅ Meets target |

### 🎯 Close to Target (85-89%)
| Package | Coverage | Gap | Priority |
|---------|----------|-----|----------|
| generator | 89.6% | +0.4% | P1 (Quick win) |
| template | 87.0% | +3.0% | P1 (Quick win) |

### 📈 Moderate Gap (80-84%)
| Package | Coverage | Gap | Priority |
|---------|----------|-----|----------|
| parser | 82.6% | +7.4% | P2 |
| compiler | 81.7% | +8.3% | P2 |

### 🔨 Significant Gap (70-79%)
| Package | Coverage | Gap | Priority |
|---------|----------|-----|----------|
| policy | 78.9% | +11.1% | P2 |
| admin | 74.9% | +15.1% | P3 |
| builder | 73.9% | +16.1% | P3 |
| commandreg | 73.0% | +17.0% | P3 |

### ❌ Low Priority (< 70%)
| Package | Coverage | Notes |
|---------|----------|-------|
| plugin/testing | 68.9% | Test utilities, low priority |
| plugins/reload | 68.0% | Plugin system, separate effort |
| plugins/testing | 38.2% | Test scaffolding, low priority |

## Detailed Uncovered Code Paths

### Generator Module (89.6% → 90%)
**Estimated effort**: 1-2 hours

Uncovered functions:
- Error path in `generateRepository()` when template execution fails
- Edge case in `formatCode()` with invalid Go syntax
- `generateDTO()` error handling

**Test scenarios needed**:
```go
// modules/generator/generator_edge_test.go
- TestGenerateRepository_TemplateError
- TestFormatCode_InvalidSyntax
- TestGenerateDTO_MissingFields
```

### Template Module (87.0% → 90%)
**Estimated effort**: 2-3 hours

Uncovered functions:
- `template_loader.go:LoadTemplates()` - error paths for missing files
- `template_engine.go:ExecuteTemplate()` - invalid template data
- Template inheritance edge cases

**Test scenarios needed**:
```go
// modules/template/template_edge_test.go
- TestLoadTemplates_MissingFile
- TestExecuteTemplate_InvalidData
- TestTemplateInheritance_CircularReference
- TestTemplateInheritance_MissingParent
```

### Parser Module (82.6% → 90%)
**Estimated effort**: 3-4 hours

Uncovered functions per coverage analysis:
- `ast_parser.go:parseComplexType()` - map[string][]interface{} types
- `type_resolver.go:resolveGenericType()` - generic type constraints
- `relationships.go:detectManyToMany()` - complex relationship detection

**Test scenarios needed**:
```go
// modules/parser/parser_coverage_test.go
- TestParseComplexType_NestedMaps
- TestParseComplexType_MapWithSlices
- TestResolveGenericType_WithConstraints
- TestDetectManyToMany_JoinTable
- TestDetectManyToMany_Ambiguous
```

### Compiler Module (81.7% → 90%)
**Estimated effort**: 3-4 hours

Uncovered functions:
- `compiler.go:stampVersion()` - version stamping logic
- `multi_platform.go:compileCross()` - cross-compilation edge cases
- Error recovery paths in build process

**Test scenarios needed**:
```go
// modules/compiler/compiler_coverage_test.go
- TestStampVersion_InvalidVersion
- TestStampVersion_MissingBuildInfo
- TestCompileCross_UnsupportedPlatform
- TestCompileCross_CGOEnabled
- TestBuildProcess_RecoveryFromError
```

### Policy Module (78.9% → 90%)
**Estimated effort**: 4-5 hours

Uncovered functions (from earlier analysis):
- `engine.go:evaluateCondition()` - 0% coverage
- `engine.go:evaluateEqual()` - 0% coverage
- `engine.go:evaluateGreaterThan()` - 0% coverage
- `engine.go:evaluateLessThan()` - 0% coverage
- `engine.go:evaluateIn()` - 0% coverage
- `engine.go:evaluateContains()` - 0% coverage
- `engine.go:evaluateStartsWith()` - 0% coverage
- `engine.go:evaluateEndsWith()` - 0% coverage
- `generator.go:GeneratePolicyFile()` - 0% coverage
- `generator.go:GenerateMiddleware()` - 0% coverage
- `generator.go:GenerateRBACHelpers()` - 0% coverage

**Test scenarios needed**:
```go
// modules/policy/engine_coverage_test.go
- TestEvaluateCondition_AllOperators
- TestEvaluateEqual_StringAndNumeric
- TestEvaluateGreaterThan_Various Types
- TestEvaluateLessThan_VariousTypes
- TestEvaluateIn_ArrayMatch
- TestEvaluateContains_SubstringMatch
- TestEvaluateStartsWith_PrefixMatch
- TestEvaluateEndsWith_SuffixMatch

// modules/policy/generator_coverage_test.go
- TestGeneratePolicyFile_ValidPolicy
- TestGenerateMiddleware_AllFields
- TestGenerateRBACHelpers_MultipleRoles
```

### Admin Module (74.9% → 90%)
**Estimated effort**: 5-6 hours

Uncovered functions (from earlier analysis):
- `field_mapper.go:mapGoTypeToWidget()` - 12.5% coverage
- `field_mapper.go:isSliceType()` - 0% coverage
- `field_mapper.go:parseEnumTag()` - 0% coverage
- `metadata.go:setDisplayConfiguration()` - 50.0% coverage
- `metadata.go:generateRelationships()` - 27.8% coverage

**Test scenarios needed**:
```go
// modules/admin/field_mapper_coverage_test.go
- TestMapGoTypeToWidget_AllTypes
- TestMapGoTypeToWidget_PointerTypes
- TestMapGoTypeToWidget_SliceTypes
- TestIsSliceType_VariousFormats
- TestParseEnumTag_WithLabels
- TestParseEnumTag_WithoutLabels
- TestParseEnumTag_EmptyTag

// modules/admin/metadata_coverage_test.go
- TestSetDisplayConfiguration_AllScenarios
- TestGenerateRelationships_BelongsTo
- TestGenerateRelationships_HasMany
- TestGenerateRelationships_ManyToMany
- TestGenerateRelationships_SelfReference
```

### CommandReg Module (73.0% → 90%)
**Estimated effort**: 5-6 hours

Uncovered functions (from earlier analysis):
- `action.go:GenerateAction()` - 52.4% coverage
- `generic_generator.go:GenerateCommand()` - 0% coverage
- `generic_generator.go:GenerateFlags()` - 0% coverage
- `generic_generator.go:GenerateSubcommands()` - 0% coverage
- `generic_generator.go:GenerateInit()` - 0% coverage
- `cobra_generator.go:GenerateInit()` - 0% coverage

**Test scenarios needed**:
```go
// modules/commandreg/action_coverage_test.go
- TestGenerateAction_WithHandler
- TestGenerateAction_WithoutHandler
- TestGenerateAction_ComplexSignature

// modules/commandreg/generic_generator_coverage_test.go
- TestGenericGenerateCommand_AllFields
- TestGenericGenerateFlags_AllTypes
- TestGenericGenerateSubcommands_Nested
- TestGenericGenerateInit_MultipleCommands

// modules/commandreg/cobra_generator_coverage_test.go
- TestCobraGenerateInit_AllScenarios
- TestCobraGenerateRoot_CustomConfig
```

### Builder Module (73.9% → 90%)
**Estimated effort**: 5-6 hours

Uncovered functions:
- Build strategy selection logic
- Artifact management edge cases
- Concurrent build handling

**Test scenarios needed**:
```go
// modules/builder/builder_coverage_test.go
- TestBuildStrategy_Selection
- TestArtifactManagement_Cleanup
- TestConcurrentBuild_RaceConditions
- TestBuildValidation_AllLevels
```

## Implementation Plan

### Phase 1: Quick Wins (2-3 hours)
**Target**: Bring generator and template to 90%+

1. Add generator edge case tests
2. Add template error handling tests
3. **Expected result**: +2.5 percentage points overall

### Phase 2: Moderate Improvements (6-8 hours)
**Target**: Bring parser and compiler to 90%+

1. Add parser complex type tests
2. Add compiler cross-platform tests
3. **Expected result**: +5.0 percentage points overall

### Phase 3: Significant Gaps (10-12 hours)
**Target**: Bring policy, admin, commandreg, builder to 85%+

1. Add policy engine condition tests
2. Add policy generator tests
3. Add admin field mapping tests
4. Add admin relationship tests
5. Add commandreg generator tests
6. Add builder strategy tests
7. **Expected result**: +12.0 percentage points overall

### Phase 4: Final Push (2-3 hours)
**Target**: Reach 90%+ overall

1. Run coverage analysis
2. Identify remaining gaps
3. Add targeted tests for final gaps
4. Validate 90% achievement

## Total Estimated Effort

- **Conservative estimate**: 20-26 hours
- **Optimistic estimate**: 15-20 hours
- **Realistic estimate**: 18-23 hours

## Success Criteria

- [ ] Overall coverage >= 90%
- [ ] All core modules (core, migration, cli, generator, template, parser, compiler) >= 90%
- [ ] All module packages >= 85%
- [ ] All tests passing
- [ ] No race conditions (go test -race passes)
- [ ] CI/CD pipeline passing

## Alternative Approach: Focused Coverage

If time is constrained, consider **"Core Module Coverage"** target:
- Focus on: core, migration, cli, generator, template, parser, compiler
- Current subset coverage: ~87%
- Effort to reach 90% on subset: 8-10 hours
- More achievable and covers critical business logic

## Measurement Commands

```bash
# Run all tests with coverage
go test ./... -coverprofile=coverage.out

# Get total coverage
go tool cover -func=coverage.out | tail -1

# Get coverage by package
go test ./... -cover | grep "coverage:"

# Get detailed coverage report (HTML)
go tool cover -html=coverage.out -o coverage.html

# Run with race detection
go test -race ./...

# Focus on specific modules
go test ./modules/generator ./modules/template -coverprofile=focus.out
```

## Integration Tests Note

The existing integration tests in `tests/integration/` are valuable for:
- End-to-end workflow validation
- Module interaction verification
- Regression testing
- System integration confidence

However, they **do not directly contribute to per-package coverage metrics** due to Go's coverage model. They should be maintained for their value in system-level testing, but unit tests are required for coverage targets.

## Conclusion

Achieving 90% coverage is feasible with a focused unit test strategy targeting the identified uncovered code paths in each module. The work should be prioritized by proximity to target (P1: generator, template → P2: parser, compiler, policy → P3: admin, commandreg, builder).

---

**Document Version**: 1.0
**Created**: 2025-11-04
**Author**: Claude Code AI System
**Status**: Ready for Implementation
