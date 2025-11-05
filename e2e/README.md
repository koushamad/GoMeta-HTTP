---
title: "End-to-End Testing Framework - Quick Start"
type: "guide"
description: "Quick reference for running and writing E2E tests for GoMeta"
audience:
  - "developers"
  - "qa-engineers"
tags:
  - "e2e-testing"
  - "testing-guide"
  - "quick-start"
status: "published"
---

# End-to-End Testing Framework

This directory contains the end-to-end (E2E) testing framework for GoMeta. E2E tests validate the complete pipeline from model definition through code generation, compilation, and quality validation.

## Quick Start

### Running E2E Tests

```bash
# Run all E2E tests
go test -tags=e2e -v ./e2e/...

# Run specific test suite
go test -tags=e2e -v -run TestPipelineTestSuite ./e2e/

# Run specific test
go test -tags=e2e -v -run TestSimpleModelGeneration ./e2e/

# Run with race detection
go test -tags=e2e -race ./e2e/...

# Run in short mode (skips long-running tests)
go test -tags=e2e -short ./e2e/...
```

### Updating Golden Files

When you intentionally change code generation output:

```bash
# Update all golden files
go test -tags=e2e -v ./e2e/... -update

# Update specific test's golden files
go test -tags=e2e -v -run TestSpecificTest ./e2e/... -update
```

**Important**: Always review golden file changes carefully before committing!

## Directory Structure

```
e2e/
├── README.md                 # This file - quick start guide
├── framework.go              # Core E2E test framework utilities
├── framework_test.go         # Unit tests for framework itself
├── suite.go                  # Base test suite with lifecycle hooks
├── pipeline_test.go          # Complete pipeline workflow tests
├── cli_test.go               # CLI command tests (coming in Phase 2)
├── generation_test.go        # Code quality tests (coming in Phase 2)
├── plugin_lifecycle_test.go  # Plugin tests (coming in Phase 2)
├── error_scenarios_test.go   # Error handling tests (coming in Phase 2)
├── performance_test.go       # Benchmark tests (coming in Phase 2)
└── fixtures/
    ├── models/               # Sample model files for testing
    │   └── simple_user.go    # Basic user model fixture
    └── golden/               # Expected output files
        └── (coming soon)
```

## What Are E2E Tests?

E2E tests validate the **complete user workflow**:

1. **Setup**: Create isolated test project with model files and configuration
2. **Execute**: Run GoMeta pipeline (parse → generate → build)
3. **Validate**: Verify generated code compiles, passes lint, and matches expectations
4. **Cleanup**: Automatic via `t.TempDir()`

Unlike unit tests (test individual functions) or integration tests (test module interactions), E2E tests validate that the entire system works together correctly.

## Writing Your First E2E Test

### Step 1: Create a Test Suite

```go
//go:build e2e

package e2e

import (
    "testing"
    "github.com/stretchr/testify/suite"
)

type MyTestSuite struct {
    E2ETestSuite  // Inherit base suite
}

func TestMyTestSuite(t *testing.T) {
    suite.Run(t, new(MyTestSuite))
}
```

### Step 2: Write a Test

```go
func (s *MyTestSuite) TestMyFeature() {
    // Setup: Create test project with model
    project := SetupTestProject(s.T(), ProjectOptions{
        ModelFile: "my_model.go",
    })

    // Execute: Run GoMeta (when integrated)
    result := ExecuteGoMeta(s.T(), project, ExecuteOptions{
        Timeout: 1 * time.Minute,
    })

    // Assert: Verify success
    s.Require().True(result.Success, "GoMeta execution should succeed")

    // Validate: Check generated code
    ValidateGeneratedCode(s.T(), result, ValidationOptions{
        CompilationRequired: true,
        ExpectedFiles: []string{
            "models/my_model.go",
            "repository/my_model_repository.go",
        },
    })
}
```

### Step 3: Run Your Test

```bash
go test -tags=e2e -v -run TestMyFeature ./e2e/
```

## Framework API Reference

### SetupTestProject

Creates an isolated test project with temporary directories.

```go
project := SetupTestProject(t, ProjectOptions{
    ModelFile:     "user.go",           // From fixtures/models/
    ConfigContent: "...",               // Custom config (optional)
    AdditionalFiles: map[string]string{ // Extra files (optional)
        "README.md": "# Test",
    },
})
```

### ExecuteGoMeta

Runs GoMeta with the specified options.

```go
result := ExecuteGoMeta(t, project, ExecuteOptions{
    Timeout: 2 * time.Minute,  // Max execution time
    Args:    []string{"--verbose"},
    Env:     map[string]string{"DEBUG": "1"},
})
```

### ValidateGeneratedCode

Validates generated code quality.

```go
ValidateGeneratedCode(t, result, ValidationOptions{
    CompilationRequired: true,         // Compile generated code
    RunLinter:          true,          // Run golangci-lint
    RunTests:           true,          // Run generated tests
    ExpectedFiles:      []string{...}, // Files that must exist
    ForbiddenFiles:     []string{...}, // Files that must NOT exist
})
```

### CompareWithGolden

Compares generated output with golden file.

```go
CompareWithGolden(t,
    filepath.Join(project.GeneratedDir, "output.go"),
    "fixtures/golden/expected_output.go",
    *updateGolden, // Update flag from -update
)
```

## Test Isolation

Each test gets:
- ✅ Isolated temporary directory (via `t.TempDir()`)
- ✅ Separate model files
- ✅ Independent configuration
- ✅ Automatic cleanup on test completion

Tests can run in parallel using `t.Parallel()` (if they don't share global state).

## Test Fixtures

### Model Fixtures

Place test model files in `fixtures/models/`:

```go
// fixtures/models/simple_user.go
package models

type User struct {
    ID   int64  `json:"id"`
    Name string `json:"name"`
}
```

Reference in tests:

```go
project := SetupTestProject(t, ProjectOptions{
    ModelFile: "simple_user.go",
})
```

### Golden Files

Expected outputs go in `fixtures/golden/`:

```
fixtures/golden/
└── user_repository.go  # Expected generated file
```

Compare with:

```go
CompareWithGolden(t, actualPath, "fixtures/golden/user_repository.go", false)
```

Update with:

```bash
go test -tags=e2e -update ./e2e/...
```

## Best Practices

### ✅ DO

- Use descriptive test names: `TestUserModelGeneratesRepository`
- Leverage table-driven tests for variations
- Use `t.Helper()` in helper functions
- Add timeouts to prevent hanging tests
- Clean up resources properly (framework does this automatically)
- Document test purpose in comments

### ❌ DON'T

- Share global state between tests
- Use hardcoded paths (use `project.Root`, etc.)
- Commit golden files without review
- Write tests that depend on execution order
- Use `time.Now()` (makes tests non-deterministic)

## Debugging Failed Tests

### Test Failure Shows Temp Directory

When a test fails, the temp directory is preserved. You can inspect it:

```
--- FAIL: TestMyFeature (0.10s)
    Test project created at: /tmp/TestMyFeature123456789
```

Navigate to that directory to inspect:
- Model files
- Configuration
- Generated output (if any)
- Error logs

### Viewing Diff for Golden File Mismatch

When golden file comparison fails, the test output shows the diff:

```
Line 42:
  Expected: "func NewRepository() *Repository {"
  Actual:   "func NewRepo() *Repo {"
```

### Enable Debug Logging

Add to your test:

```go
project := SetupTestProject(t, ProjectOptions{
    ConfigContent: `
logging:
  level: "debug"
`,
})
```

## CI Integration

E2E tests run automatically in CI via `.github/workflows/e2e-tests.yml`:

- ✅ Run on every PR
- ✅ Run on push to main
- ✅ 10-minute timeout
- ✅ Race detection enabled
- ✅ Test results uploaded as artifacts

## Performance Targets

Current targets (as of Phase 1):

- **Framework tests**: < 10 seconds
- **Simple pipeline test**: < 30 seconds
- **Complete E2E suite**: < 5 minutes (when fully implemented)

Monitor test execution time:

```bash
go test -tags=e2e -v ./e2e/... 2>&1 | grep "PASS:"
```

## Troubleshooting

### "build constraints exclude all Go files"

You forgot the `-tags=e2e` flag. E2E tests require the build tag:

```bash
go test -tags=e2e ./e2e/  # Correct
go test ./e2e/            # Wrong - no files match
```

### "golden file does not exist"

Run with `-update` to create it:

```bash
go test -tags=e2e -run TestMyTest ./e2e/... -update
```

### "timeout waiting for command"

Test exceeded timeout. Either:
1. Increase timeout in `ExecuteOptions`
2. Optimize what's being tested
3. Skip in `-short` mode for long tests

### "too many open files"

macOS has low file descriptor limit. Increase it:

```bash
ulimit -n 4096
```

## CI/CD Integration

E2E tests run automatically in GitHub Actions via `.github/workflows/e2e-tests.yml`.

**Triggers:**
- Pull requests to `main`/`master`
- Pushes to `main`/`master` (when E2E code changes)
- Nightly at 2 AM UTC
- Manual workflow dispatch

**What Runs:**
```bash
go test -tags=e2e -race -v -coverprofile=coverage.out ./e2e/...
```

**Workflow Features:**
- Race detection enabled
- Coverage report generated
- Artifacts uploaded (coverage.html)
- 10-minute timeout
- Go module caching for speed

**View Results:**
- GitHub Actions → E2E Testing Suite → Latest run
- Download coverage report from artifacts
- Check coverage threshold (60%+ Phase 3, 90%+ Phase 4)

**Local Simulation:**
```bash
# Run exactly what CI runs
go test -tags=e2e -race -v -coverprofile=coverage.out ./e2e/...
go tool cover -html=coverage.out -o coverage.html
open coverage.html  # View coverage
```

## Further Reading

- **User Guide**: [E2E Testing Guide](../../docs/GUIDES/E2E_TESTING_GUIDE.md) - Complete usage documentation
- **Technical Reference**: [E2E Framework Design](../../docs/TECHNICAL/E2E_FRAMEWORK_DESIGN.md) - Architecture and implementation details
- **Architecture Documents**:
  - [PO-066 Original Design](../../architecture/task_PO-066.md) - Phase 1 architecture
  - [PO-066 Phase 3 Design](../../architecture/task_PO-066_phase3.md) - CI/CD integration design
  - [Phase 3 Architecture Review](../../architecture/task_PO-066_phase3_review.md) - Peer review
- **QA Reports**:
  - [Phase 1 QA Report](../../reports/PO-066_Phase1_QA_Report.md) - Phase 1 validation
  - [Phase 2 QA Report](../../reports/PO-066_Phase2_QA_Report.md) - Phase 2 validation

## Current Status

**Phase 1 (✅ Complete)**:
- ✅ Core framework (`framework.go`)
- ✅ Framework unit tests (`framework_test.go`)
- ✅ Base test suite (`suite.go`)
- ✅ Basic pipeline tests (`pipeline_test.go`)
- ✅ Test fixtures (`testdata/models/simple_user.go`)
- ✅ Quick start README

**Phase 2 (✅ Complete)**:
- ✅ 48 E2E test scenarios implemented
- ✅ CLI argument parsing tests (6 tests)
- ✅ Error handling tests (6 tests)
- ✅ API generation stubs (2 tests)
- ✅ CLI generation stubs (2 tests)
- ✅ Plugin integration stubs (2 tests)
- ✅ 17 test fixtures created
- ✅ GoMeta runtime simulation
- ✅ 100% test pass rate
- ✅ 60.6% coverage (simulation mode)
- ✅ Zero race conditions

**Phase 3 (✅ Complete)**:
- ✅ CI/CD integration (`.github/workflows/e2e-tests.yml`)
- ✅ Comprehensive user guide ([E2E_TESTING_GUIDE.md](../../docs/GUIDES/E2E_TESTING_GUIDE.md))
- ✅ Technical design document ([E2E_FRAMEWORK_DESIGN.md](../../docs/TECHNICAL/E2E_FRAMEWORK_DESIGN.md))
- ✅ Architecture and peer review documents
- ✅ Final QA validation across all phases
- ✅ Production-ready framework

**Phase 4 (🔜 Future)**:
- Replace simulation with actual GoMeta runtime integration
- Increase coverage from 60.6% to 90%+
- Complete API/CLI/Plugin test implementations
- Performance benchmarking suite
- Cross-platform testing (Linux, macOS, Windows)

## Performance Metrics

**Current (Phase 3 - Simulation Mode):**
- Total tests: 48/48 passing (100%)
- Execution time: ~0.3s (standard), ~1.3s (with race detection)
- Coverage: 60.6% (acceptable for simulation)
- Race conditions: 0 detected
- Goroutine leaks: 0 detected

**Target (Phase 4 - Actual Runtime):**
- Total tests: 48+ passing (100%)
- Execution time: 3-4 minutes (full suite)
- Coverage: 90%+ (actual runtime paths)
- Race conditions: 0 detected
- Goroutine leaks: 0 detected

---

**Questions or Issues?**

This framework is designed to be simple and intuitive. If something is unclear or you encounter issues, please:

1. Check the troubleshooting section above
2. Review the example tests in `pipeline_test.go`
3. Read the architecture document in `architecture/task_PO-066.md`
4. Consult the test-generator agent for guidance

**Happy testing! 🧪**
