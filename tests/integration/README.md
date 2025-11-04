---
title: "Integration Tests"
type: "test-readme"
description: "Integration test suite for GoMeta-HTTP framework with end-to-end testing, module interaction validation, and coverage strategy documentation"
status: "published"
created: "2025-10-01"
updated: "2025-11-04"
tags:
  - "testing"
  - "integration-tests"
  - "coverage"
  - "quality"
audience:
  - "developers"
  - "qa-engineers"
structure:
  has_toc: true
  has_code_examples: true
coverage: "Complete integration test documentation with running instructions, coverage strategy, and test organization"
language: "go"
complexity: "intermediate"
version: "1.0"
last_updated: "2025-11-04"
---

# Integration Tests

This directory contains integration tests for the GoMeta-HTTP framework.

## Running Integration Tests

```bash
# Run integration tests only
go test -tags=integration ./tests/integration/... -v

# Run with coverage
go test -tags=integration ./tests/integration/... -v -coverprofile=coverage-integration.out

# Run all tests (unit + integration)
go test -tags=integration ./... -v
```

## Test Coverage Strategy

The GoMeta project aims for 90%+ test coverage through a combination of:
- Unit tests for individual packages (modules/*/\*_test.go)
- Integration tests for end-to-end workflows (tests/integration/\*)

### Current Coverage Status

- Core: 92.9% ✅
- Migration: 94.8% ✅
- CLI: 90.7% ✅
- Template: 87.0%
- Generator: 89.6%
- Parser: 82.6%
- Compiler: 81.7%
- Policy: 78.9%
- Plugin: 76.2%
- Admin: 74.9%
- CommandReg: 73.0%
- Plugin/testing: 68.9%

### Integration Test Structure

#### full_pipeline_test.go
End-to-end integration tests that verify module interactions:
- TestFullPipeline: Complete pipeline from parsing to generation
- TestParserToGenerator: Parser → Template → Generator workflow
- TestModuleDependencyResolution: DAG dependency ordering
- TestErrorPropagation: Error handling across modules
- TestConcurrentModuleExecution: Thread safety of Context operations
- TestEventBusIntegration: Event publishing and subscription

#### Note on Test Environment

Some integration tests may have expected failures in CI/test environments due to:
- Missing template files (templates loaded from filesystem)
- Module directory structure differences
- Test isolation constraints

These are documented within individual test functions with appropriate skip logic or expected failure handling.

## Test Best Practices

1. Use `t.TempDir()` for temporary test directories
2. Set `cfg.Logging.Level = "error"` to reduce test noise
3. Always check return values with `if err != nil`
4. Use `runtime.Context()` to access shared state
5. Call `runtime.Shutdown()` at the end of tests
6. Use build tag `// +build integration` for integration tests

## Coverage Goals

Target: **90%+ overall coverage**

Strategy:
1. Maintain high coverage in core packages (90%+)
2. Ensure critical modules (parser, generator, migration) stay above 85%
3. Integration tests cover cross-module workflows
4. Focus on error paths and edge cases in lower-coverage packages
