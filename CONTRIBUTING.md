# Contributing to GoMeta-HTTP

Thank you for your interest in contributing to GoMeta-HTTP! This document provides guidelines and best practices for contributing to the project.

---

## Table of Contents

1. [Getting Started](#getting-started)
2. [Development Workflow](#development-workflow)
3. [Code Standards](#code-standards)
4. [Testing Requirements](#testing-requirements)
5. [Documentation](#documentation)
6. [Pull Request Process](#pull-request-process)
7. [TODO and FIXME Guidelines](#todo-and-fixme-guidelines)
8. [Module Development](#module-development)
9. [Performance Considerations](#performance-considerations)
10. [Security](#security)

---

## Getting Started

### Prerequisites

- **Go**: 1.24.0 or higher
- **Git**: Latest stable version
- **golangci-lint**: For code quality checks
- **make**: For build automation (optional)

### Setting Up Development Environment

```bash
# Clone the repository
git clone https://github.com/kousha/gometa.git
cd gometa/GoMeta-HTTP

# Install dependencies
go mod download

# Verify setup
go test ./...
go build -o bin/gometa .
```

### Repository Structure

```
GoMeta-HTTP/
├── cmd/              # Command-line interface
├── core/             # Core runtime and framework
├── errors/           # Error handling system
├── internal/         # Internal packages
│   ├── context/      # Context management
│   ├── dag/          # Dependency graph
│   ├── events/       # Event bus
│   ├── output/       # Output formatting
│   ├── pipeline/     # Pipeline execution
│   └── version/      # Version management
├── modules/          # Pipeline modules
│   ├── admin/        # Admin dashboard
│   ├── apigen/       # API generation
│   ├── builder/      # Module builder
│   ├── commandreg/   # CLI command generation
│   ├── generator/    # Code generator
│   ├── migration/    # Database migrations
│   ├── parser/       # Source parser
│   ├── plugin/       # Plugin system
│   ├── policy/       # RBAC policy engine
│   ├── scaffold/     # Project scaffolding
│   └── template/     # Template system
├── plugins/          # Plugin examples
├── sdk/              # SDK for module development
├── e2e/              # End-to-end tests
├── tests/            # Integration tests
└── docs/             # Documentation
```

---

## Development Workflow

### 1. Create a Feature Branch

```bash
git checkout -b feature/your-feature-name
```

Branch naming conventions:
- `feature/` - New features
- `fix/` - Bug fixes
- `refactor/` - Code refactoring
- `docs/` - Documentation updates
- `test/` - Test improvements

### 2. Make Your Changes

Follow the [Code Standards](#code-standards) and [Testing Requirements](#testing-requirements).

### 3. Run Quality Checks

```bash
# Format code
go fmt ./...

# Run tests
go test ./...

# Run tests with race detection
go test -race ./...

# Run linter (if golangci-lint is installed)
golangci-lint run

# Check test coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### 4. Commit Your Changes

Follow the [Commit Message Guidelines](#commit-message-guidelines).

```bash
git add .
git commit -m "feat: add new feature"
```

### 5. Push and Create Pull Request

```bash
git push origin feature/your-feature-name
```

Then create a pull request on GitHub.

---

## Code Standards

### Go Code Style

We follow standard Go conventions with some project-specific guidelines:

#### 1. Import Organization

```go
import (
    // Standard library (group 1)
    "fmt"
    "log"

    // External packages (group 2)
    "github.com/spf13/viper"

    // Internal packages (group 3)
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/errors"
)
```

Use `goimports` to automatically organize imports:

```bash
go install golang.org/x/tools/cmd/goimports@latest
goimports -w .
```

#### 2. Error Handling

Always use the `errors` package for structured error handling:

```go
import "github.com/kousha/gometa/errors"

// GOOD: Use structured error types
if err != nil {
    return errors.NewInvalidInput("failed to parse model", err).
        WithContext("filename", filename)
}

// GOOD: Use standard wrapping with context
if err != nil {
    return fmt.Errorf("failed to parse model '%s': %w", filename, err)
}

// BAD: Lose error information
if err != nil {
    return err  // Lost context about what failed
}

// BAD: Don't wrap the error
if err != nil {
    return fmt.Errorf("parse failed")  // Lost original error
}
```

See [errors/README.md](errors/README.md) for complete error handling documentation.

#### 3. Context Usage

All modules receive a `*core.Context` parameter:

```go
func (m *MyModule) Process(ctx *core.Context) error {
    // Store data
    ctx.Set("mymodule.output", data)

    // Retrieve data
    value, ok := ctx.Get("expected_key")
    if !ok {
        return errors.NewNotFound("required data not found", nil).
            WithContext("key", "expected_key")
    }

    // Use logger
    ctx.Logger.Info("processing complete", "records", len(data))

    // Publish events
    ctx.EventBus.Publish("mymodule.complete", data)

    return nil
}
```

#### 4. Logging

Use structured logging with `ctx.Logger`:

```go
// GOOD: Structured logging
ctx.Logger.Info("processing records",
    "count", len(records),
    "module", m.Name(),
)

ctx.Logger.Error("failed to process",
    "error", err,
    "file", filename,
)

// BAD: Don't use fmt.Println
fmt.Println("Processing records:", len(records))

// BAD: Don't use log package directly
log.Printf("Error: %v", err)
```

#### 5. Variable Naming

```go
// Modules
module := New()
parser := parser.New()

// Contexts
ctx := core.NewContext(cfg, logger)

// Errors
if err != nil {
    return err
}

// Results with boolean check
result, ok := ctx.Get("key")
if !ok {
    return errors.NewNotFound("key not found", nil)
}

// Iterations
for _, module := range modules {
    // ...
}
```

#### 6. Function Documentation

All exported functions, types, and methods must have godoc comments:

```go
// NewMyModule creates a new instance of MyModule.
// The module processes data and generates output files.
func NewMyModule() *MyModule {
    return &MyModule{}
}

// Process implements the core.Module interface.
// It processes input data and stores results in context.
func (m *MyModule) Process(ctx *core.Context) error {
    // Implementation
}
```

---

## Testing Requirements

### Test Coverage Goals

- **Minimum**: 80% line coverage
- **Target**: 90% line coverage
- **Current**: 91.4% (maintain or improve)

### Test Types

#### 1. Unit Tests

Test individual functions and methods:

```go
func TestMyFunction(t *testing.T) {
    input := "test"
    expected := "expected"

    result := MyFunction(input)

    if result != expected {
        t.Errorf("got %v, want %v", result, expected)
    }
}
```

#### 2. Table-Driven Tests

For multiple test cases:

```go
func TestMyFunctionVariants(t *testing.T) {
    tests := []struct {
        name      string
        input     string
        want      string
        expectErr bool
    }{
        {"valid input", "test", "expected", false},
        {"empty input", "", "", true},
        {"invalid input", "bad", "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := MyFunction(tt.input)

            if (err != nil) != tt.expectErr {
                t.Errorf("got error %v, want error %v", err, tt.expectErr)
            }

            if !tt.expectErr && got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
```

#### 3. Module Tests

Test complete module lifecycle:

```go
func TestModuleLifecycle(t *testing.T) {
    // Setup
    cfg := core.DefaultConfig()
    logger := core.NewLogger(cfg.Logging)
    ctx := core.NewContext(cfg, logger)

    module := New()

    // Test Init
    if err := module.Init(ctx); err != nil {
        t.Fatalf("Init failed: %v", err)
    }

    // Setup test data
    ctx.Set("input", testData)

    // Test Process
    if err := module.Process(ctx); err != nil {
        t.Fatalf("Process failed: %v", err)
    }

    // Verify output
    result, ok := ctx.Get("output")
    if !ok {
        t.Fatal("expected output not found")
    }

    // Validate result
    if !isValid(result) {
        t.Fatal("output validation failed")
    }

    // Test Shutdown
    if err := module.Shutdown(ctx); err != nil {
        t.Fatalf("Shutdown failed: %v", err)
    }
}
```

#### 4. Integration Tests

Place in `*_integration_test.go` files:

```go
//go:build integration
// +build integration

func TestModuleIntegration(t *testing.T) {
    // Integration test code
}
```

Run with:

```bash
go test -tags=integration ./...
```

### Race Detection

Always run tests with race detection before submitting:

```bash
go test -race ./...
```

### Benchmarks

Add benchmarks for performance-critical code:

```go
func BenchmarkMyFunction(b *testing.B) {
    for i := 0; i < b.N; i++ {
        MyFunction("test")
    }
}
```

Run with:

```bash
go test -bench=. -benchmem ./...
```

---

## Documentation

### Code Documentation

1. **Package-level documentation**: In `doc.go` files

```go
// Package mypackage provides functionality for X.
//
// This package implements Y algorithm and provides Z capabilities.
// Use it like this:
//
//     module := mypackage.New()
//     result := module.Process(data)
package mypackage
```

2. **Function documentation**: Above exported functions

```go
// ProcessData processes the input data and returns formatted output.
// It validates input, applies transformations, and handles errors.
//
// Returns an error if validation fails or processing encounters issues.
func ProcessData(input string) (string, error) {
    // ...
}
```

3. **Type documentation**: Above type definitions

```go
// Config represents the configuration for the module.
// All fields are required unless marked as optional.
type Config struct {
    // Name is the module name (required)
    Name string

    // Enabled indicates if the module is enabled (optional, default: true)
    Enabled bool
}
```

### README Files

Each major package should have a README.md:

- Purpose and overview
- Usage examples
- API reference
- Configuration options
- Common patterns

See [errors/README.md](errors/README.md) as an example.

### Changelog

Update CHANGELOG.md for notable changes:

```markdown
## [Unreleased]

### Added
- New feature description

### Changed
- Changed behavior description

### Fixed
- Bug fix description

### Deprecated
- Deprecated feature description

### Removed
- Removed feature description
```

---

## Pull Request Process

### 1. Pre-Submission Checklist

- [ ] Code follows style guidelines
- [ ] All tests pass (`go test ./...`)
- [ ] Race detection passes (`go test -race ./...`)
- [ ] Test coverage maintained or improved
- [ ] Documentation updated
- [ ] CHANGELOG.md updated (if applicable)
- [ ] Commit messages follow guidelines
- [ ] No linting errors

### 2. Pull Request Template

```markdown
## Description

Brief description of changes

## Type of Change

- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing

Describe testing performed:
- Unit tests added/updated
- Integration tests added/updated
- Manual testing performed

## Checklist

- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Comments added for complex code
- [ ] Documentation updated
- [ ] No new warnings generated
- [ ] Tests added/updated
- [ ] All tests pass
```

### 3. Review Process

Pull requests require:
- All CI checks passing
- Code review from maintainer
- No unresolved comments

### 4. Merging

- Squash commits for clean history
- Ensure descriptive commit message
- Delete branch after merge

---

## TODO and FIXME Guidelines

### When to Use TODO

1. **Test Scaffolding**: Acceptable in generated test files

```go
// TODO: Add initialization tests
// TODO: Add error handling tests
```

2. **Planned Features**: Reference GitHub issue number

```go
// TODO Issue #123: Implement advanced pattern matching
```

3. **Template Placeholders**: In code generation templates

```go
// TODO: Implement your processing logic here
```

4. **Phase Markers**: Link to project roadmap

```go
// TODO Phase 3: Implement CLI framework support
```

**Format**: `// TODO Phase N: Description (Issue #XXX)`

### When to Use FIXME

1. **Known Bugs**: Must have GitHub issue

```go
// FIXME Issue #456: Race condition in parallel processing
```

2. **Technical Debt**: Must have remediation plan

```go
// FIXME Issue #789: Refactor to use new error handling patterns
```

3. **Race Conditions**: Must document safety implications

```go
// FIXME Issue #101: Add mutex protection for shared state
```

**Format**: `// FIXME Issue #XXX: Description`

### When NOT to Use TODO

1. ❌ Incomplete implementations without plan
2. ❌ Speculative features
3. ❌ As substitute for proper documentation
4. ❌ For critical bugs (use FIXME with issue)

### TODO/FIXME Policy

- All FIXME comments **must** have an associated GitHub issue
- TODO comments in production code **should** reference an issue
- TODO comments in test scaffolding are acceptable
- Review and clean up TODOs during each release

See [TODO_FIXME_AUDIT.md](reports/TODO_FIXME_AUDIT.md) for current status.

---

## Module Development

### Module Interface

All modules must implement the `core.Module` interface:

```go
type Module interface {
    Name() string
    DependsOn() []string
    Priority() ModulePriority
    Init(ctx *Context) error
    Process(ctx *Context) error
    Shutdown(ctx *Context) error
}
```

### Module Template

```go
package mymodule

import (
    "github.com/kousha/gometa/core"
    "github.com/kousha/gometa/errors"
)

// MyModule implements the core.Module interface.
// It processes data and generates output.
type MyModule struct {
    // Add fields if needed
}

// New creates a new MyModule instance.
func New() *MyModule {
    return &MyModule{}
}

// Name returns the unique module identifier.
func (m *MyModule) Name() string {
    return "mymodule"
}

// DependsOn declares module dependencies.
// Dependencies are automatically ordered by the runtime.
func (m *MyModule) DependsOn() []string {
    return []string{"parser"} // Runs after parser
}

// Priority returns the module execution priority.
// P0 = Critical, P1 = High, P2 = Normal, P3 = Low
func (m *MyModule) Priority() core.ModulePriority {
    return core.PriorityNormal
}

// Init initializes the module.
// Called once before any processing.
func (m *MyModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("initializing mymodule")
    return nil
}

// Process performs the main module work.
// Called after all dependencies have completed.
func (m *MyModule) Process(ctx *core.Context) error {
    // Get data from dependencies
    data, ok := ctx.Get("parser.output")
    if !ok {
        return errors.NewNotFound("parser output not found", nil).
            WithContext("key", "parser.output")
    }

    // Process data
    result, err := m.process(data)
    if err != nil {
        return errors.Wrap(err, "failed to process data")
    }

    // Store result
    ctx.Set("mymodule.output", result)

    // Publish event
    ctx.EventBus.Publish("mymodule.complete", result)

    ctx.Logger.Info("mymodule processing complete",
        "output_size", len(result),
    )

    return nil
}

// Shutdown cleans up module resources.
// Called once after all processing.
func (m *MyModule) Shutdown(ctx *core.Context) error {
    ctx.Logger.Info("shutting down mymodule")
    return nil
}

// process is a private helper method.
func (m *MyModule) process(data interface{}) (interface{}, error) {
    // Implementation
    return data, nil
}
```

### Module Registration

Register your module in `main.go`:

```go
import "github.com/kousha/gometa/modules/mymodule"

func main() {
    runtime := core.NewRuntime(cfg, logger)

    // Register modules
    runtime.Register(parser.New())
    runtime.Register(mymodule.New())  // Your module

    // Run pipeline
    if err := runtime.Run(); err != nil {
        log.Fatal(err)
    }
}
```

### Module Documentation

Create `modules/mymodule/README.md`:

```markdown
# MyModule

Description of what the module does.

## Purpose

Detailed explanation of module purpose and use cases.

## Dependencies

- `parser` - Requires parsed source code

## Configuration

```yaml
mymodule:
  enabled: true
  option: "value"
```

## Output

- Context key: `mymodule.output`
- Event: `mymodule.complete`

## Examples

Code examples showing usage.
```

---

## Performance Considerations

### General Guidelines

1. **Avoid unnecessary allocations**
   - Reuse buffers with `sync.Pool`
   - Pre-allocate slices with known capacity
   - Use `strings.Builder` for string concatenation

2. **Optimize hot paths**
   - Profile before optimizing
   - Use benchmarks to validate improvements
   - Consider algorithmic improvements first

3. **Concurrent processing**
   - Use goroutines for independent work
   - Protect shared state with mutexes
   - Always run with `-race` flag

### Benchmarking

Add benchmarks for performance-critical code:

```go
func BenchmarkProcessing(b *testing.B) {
    // Setup
    data := generateTestData()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _ = Process(data)
    }
}
```

Run benchmarks:

```bash
# Run all benchmarks
go test -bench=. -benchmem ./...

# Compare with baseline
go test -bench=. -benchmem ./... > new.txt
benchstat old.txt new.txt
```

### Profiling

Profile CPU and memory usage:

```bash
# CPU profile
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof

# Memory profile
go test -memprofile=mem.prof -bench=.
go tool pprof mem.prof
```

---

## Security

### Security Best Practices

1. **Input Validation**
   - Validate all external input
   - Use whitelist validation
   - Sanitize file paths

2. **Error Messages**
   - Don't expose sensitive information
   - Use generic messages for authentication failures
   - Log detailed errors internally

3. **Dependencies**
   - Keep dependencies up to date
   - Review security advisories
   - Use `go mod tidy` regularly

4. **Secrets**
   - Never commit secrets
   - Use environment variables
   - Rotate credentials regularly

### Reporting Security Issues

**Do not** open public issues for security vulnerabilities.

Email security concerns to: security@gometa.dev

---

## Commit Message Guidelines

### Format

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Types

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting)
- `refactor`: Code refactoring
- `test`: Test additions/changes
- `chore`: Build process or tool changes
- `perf`: Performance improvements

### Examples

```
feat(parser): add support for generic type constraints

Implements parsing of Go 1.18+ generic type constraints.
Adds support for type parameter lists and constraint expressions.

Closes #123
```

```
fix(migration): resolve race condition in parallel migrations

Adds mutex protection for shared migration state.
Ensures thread-safe access to migration registry.

Fixes #456
```

```
docs(contributing): update module development guide

Adds detailed examples of module implementation.
Clarifies dependency ordering and priority system.
```

---

## Getting Help

### Resources

- **Documentation**: [docs/](docs/)
- **API Reference**: [API_REFERENCE.md](../docs/API_REFERENCE.md)
- **Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)
- **AI Guidelines**: [CLAUDE.md](../CLAUDE.md)

### Communication

- **GitHub Issues**: Bug reports and feature requests
- **GitHub Discussions**: Questions and general discussion
- **Pull Requests**: Code contributions

### Development Support

For development questions:

1. Check existing documentation
2. Search closed issues
3. Open a discussion
4. Ask in pull request comments

---

## License

By contributing to GoMeta-HTTP, you agree that your contributions will be licensed under the project's license.

---

## Recognition

Contributors are recognized in:
- CHANGELOG.md for significant contributions
- Release notes for feature contributions
- Special thanks in documentation

Thank you for contributing to GoMeta-HTTP!

---

**Document Version**: 1.0.0
**Last Updated**: 2025-11-11
**Maintainer**: GoMeta Development Team
