---
title: "Pull Request Template"
type: "Template"
description: "Standard PR template for GoMeta-HTTP ensuring consistent PR descriptions, testing verification, and checklist completion"
status: "published"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "github"
  - "pr-template"
  - "workflow"
  - "ci-cd"
audience:
  - "developers"
  - "contributors"
---

## Description

<!-- Provide a clear and concise description of the changes -->

## Type of Change

<!-- Mark the relevant option with an "x" -->

- [ ] ✨ New feature (non-breaking change which adds functionality)
- [ ] 🐛 Bug fix (non-breaking change which fixes an issue)
- [ ] 💥 Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] 🔨 Refactoring (no functional changes, code improvement)
- [ ] ⚡ Performance improvement
- [ ] 🧪 Test update (adding or updating tests)
- [ ] 📝 Documentation update
- [ ] 🔧 Configuration change
- [ ] 🏗️ Architecture change

## Related Issues

<!-- Link to related issues using #issue_number -->

Closes #
Related to #

## Changes Made

<!-- List the main changes in this PR -->

-
-
-

## Copilot Review Checklist

<!-- GitHub Copilot will automatically review these aspects -->

### Code Quality
- [ ] Code follows Go idioms and project style (see `.github/copilot-instructions.md`)
- [ ] No code duplication or unnecessary complexity
- [ ] Error handling with `fmt.Errorf(..., %w, err)` wrapping
- [ ] Thread-safe operations with proper mutex protection
- [ ] No race conditions (verified with `go test -race`)
- [ ] Cyclomatic complexity < 10 per function

### Go-Specific Standards
- [ ] Variable names follow Go conventions (camelCase, clear intent)
- [ ] Interface names end with "er" (e.g., `Reader`, `Writer`)
- [ ] Context always last parameter in functions
- [ ] Defer statements used for cleanup
- [ ] Package names are lowercase, no underscores
- [ ] Imports organized: stdlib, external, internal

### Module Interface (if applicable)
- [ ] Implements all 6 required methods: `Name()`, `DependsOn()`, `Priority()`, `Init()`, `Process()`, `Shutdown()`
- [ ] Dependencies declared correctly in `DependsOn()`
- [ ] Priority level appropriate (P0-P3)
- [ ] Uses `ctx.Set()` to store results
- [ ] Emits events via `ctx.EventBus.Publish()`
- [ ] Thread-safe context access

### Testing
- [ ] Tests added for new functionality
- [ ] All existing tests pass (`go test ./...`)
- [ ] Race detection clean (`go test -race ./...`)
- [ ] Test coverage ≥80% (target: 90%+)
- [ ] Edge cases and error cases covered
- [ ] Table-driven tests used for multiple scenarios
- [ ] Test names follow `TestXxx_Scenario` pattern

### Architecture
- [ ] Changes align with modular architecture
- [ ] No circular dependencies (DAG validation passes)
- [ ] Proper separation of concerns
- [ ] Strategy pattern used for pluggable behavior
- [ ] Functional options pattern for configuration
- [ ] Interfaces defined and used appropriately

### Performance
- [ ] No obvious performance regressions
- [ ] Efficient algorithms (O(n) preferred over O(n²))
- [ ] Resources properly released (defer close)
- [ ] No unbounded goroutines
- [ ] Benchmarks added if performance-critical
- [ ] Profiling considered for critical paths

### Security
- [ ] No security vulnerabilities (`govulncheck` passes)
- [ ] Input validation present
- [ ] No hardcoded secrets or credentials
- [ ] Error messages don't leak sensitive info
- [ ] Plugin sandboxing maintained (if plugin system)

### Documentation
- [ ] Code is self-documenting with clear names
- [ ] Complex logic has explanatory comments
- [ ] Public functions have godoc comments
- [ ] README updated if needed (architecture, usage)
- [ ] API documentation for new endpoints

## Testing Performed

<!-- Describe the testing you performed -->

```bash
# Unit tests
go test ./...

# Race detection
go test -race ./...

# Coverage
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# Linting
golangci-lint run ./...

# Vulnerability scan
govulncheck ./...
```

**Test Results:**
- Tests passing: X/X
- Coverage: X%
- Race conditions: 0
- Lint issues: 0
- Vulnerabilities: 0

## Performance Impact

<!-- If performance-critical changes, include benchmarks -->

```bash
go test -bench=. -benchmem ./...
```

**Before:**
```
BenchmarkXxx    1000    1500 ns/op    256 B/op    4 allocs/op
```

**After:**
```
BenchmarkXxx    2000    800 ns/op     128 B/op    2 allocs/op
```

## Breaking Changes

<!-- If breaking changes, describe migration path -->

**Breaking:**
-

**Migration:**
-

## Additional Context

<!-- Add any other context about the PR here -->

## Pre-Merge Checklist

- [ ] Branch is up to date with `main`
- [ ] All CI checks passing (Build & Test, Lint & Vet, Vulnerability Scan, Dockerfile)
- [ ] Code reviewed and approved
- [ ] Test coverage maintained (≥80%)
- [ ] Documentation updated
- [ ] No merge conflicts

---

**📖 For Reviewers:**

Please reference `.github/copilot-instructions.md` for comprehensive review guidelines including:
- Go idioms and conventions
- Module implementation patterns
- Error handling standards
- Testing requirements
- Architecture patterns (Strategy, Functional Options, Interfaces)
- Anti-patterns to avoid
- Review checklist

🤖 **GitHub Copilot** will automatically review this PR against project standards.

**🔗 Related Documentation:**
- [CLAUDE.md](https://github.com/iRavenIO/GoMeta/blob/master/CLAUDE.md) - Development patterns and guidance
- [ARCHITECTURE.md](https://github.com/iRavenIO/GoMeta/blob/master/ARCHITECTURE.md) - System architecture overview
- Module-specific README files
