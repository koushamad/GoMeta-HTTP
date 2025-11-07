# Contributing to GoMeta-HTTP

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Welcome!

Thank you for your interest in contributing to GoMeta-HTTP! This document provides guidelines for contributing.

## Code of Conduct

- Be respectful and inclusive
- Welcome newcomers
- Focus on constructive feedback
- Collaborate openly

## Getting Started

1. Fork the repository
2. Clone your fork
3. Create a feature branch
4. Make your changes
5. Submit a pull request

See [Getting Started Guide](./getting-started.md) for development setup.

## Development Workflow

### 1. Find or Create an Issue

- Check [existing issues](https://github.com/iRavenIO/GoMeta-HTTP/issues)
- Create new issue if needed
- Comment that you're working on it

### 2. Create Feature Branch

```bash
git checkout -b feature/issue-123-description
```

Branch naming:
- `feature/` - New features
- `fix/` - Bug fixes
- `refactor/` - Code refactoring
- `docs/` - Documentation
- `test/` - Test improvements

### 3. Make Changes

Follow project standards:

#### Code Style
- Run `gofmt -w .` before committing
- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Keep functions small and focused
- Document exported functions

#### Testing
- Write tests for new functionality
- Maintain >80% coverage on new code
- Run `go test ./...` before committing
- Test with race detector: `go test -race ./...`

#### Documentation
- Update relevant documentation
- Add comments for complex logic
- Update API docs if interfaces change

### 4. Commit Changes

**Commit Message Format**:
```
<type>: <subject>

<body>

<footer>
```

**Types**:
- `feat`: New feature
- `fix`: Bug fix
- `refactor`: Code refactoring
- `docs`: Documentation
- `test`: Test improvements
- `chore`: Maintenance tasks

**Example**:
```
feat: add hot reload support for plugins

Implemented file watching and graceful plugin restart.
Includes timeout protection and rollback on failure.

Closes #123
```

### 5. Push and Create PR

```bash
git push origin feature/issue-123-description
```

Create pull request on GitHub with:

**PR Title**: `[Type] Brief description`

**PR Description**:
```markdown
## Summary
Brief description of changes

## Changes
- Change 1
- Change 2

## Testing
- [ ] Unit tests added
- [ ] Integration tests pass
- [ ] E2E tests pass

## Related Issues
Closes #123
```

### 6. Code Review

- Address reviewer feedback
- Push updates to same branch
- Mark conversations as resolved
- Request re-review when ready

## What to Contribute

### Good First Issues

Look for issues labeled:
- `good first issue`
- `documentation`
- `help wanted`

### Areas Needing Help

1. **Documentation**: Improving guides and examples
2. **Testing**: Increasing test coverage
3. **Bug Fixes**: Fixing reported issues
4. **Features**: Implementing planned features

### High Priority Areas

See [Technical Debt Analysis](../refactoring/REDESIGN_AUDIT.md#15-technical-debt-analysis):

1. **Critical**: Race conditions in plugin system
2. **High**: Policy engine completion
3. **Medium**: Code generation improvements

## Coding Standards

### File Organization

```go
package mypackage

// Imports (grouped: stdlib, external, internal)
import (
    "fmt"
    "time"

    "github.com/external/pkg"

    "github.com/iRavenIO/GoMeta-HTTP/core"
)

// Constants
const (
    DefaultTimeout = 30 * time.Second
)

// Types
type MyStruct struct {
    // Fields
}

// Constructor
func NewMyStruct() *MyStruct {
    return &MyStruct{}
}

// Methods
func (m *MyStruct) Method() error {
    return nil
}

// Package-level functions
func HelperFunction() {
}
```

### Error Handling

```go
// Return errors, don't panic
if err != nil {
    return fmt.Errorf("operation failed: %w", err)
}

// Provide context in errors
if err := validate(input); err != nil {
    return fmt.Errorf("validation failed for %s: %w", name, err)
}
```

### Logging

```go
// Use structured logging
ctx.Logger.Info("processing module",
    "module", m.Name(),
    "priority", m.Priority(),
)

// Don't log and return error (pick one)
// Bad:
if err != nil {
    ctx.Logger.Error("failed", "error", err)
    return err  // Duplicate error handling
}

// Good:
if err != nil {
    return fmt.Errorf("operation failed: %w", err)
}
```

### Testing

```go
// Use table-driven tests
func TestFunction(t *testing.T) {
    tests := []struct {
        name string
        input string
        want int
    }{
        {"case1", "input1", 1},
        {"case2", "input2", 2},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Function(tt.input)
            if got != tt.want {
                t.Errorf("got %v, want %v", got, tt.want)
            }
        })
    }
}
```

## Documentation Standards

### Code Comments

```go
// Package comment (package-level doc)
// Package mypackage provides functionality for...
package mypackage

// Exported function comment
// ProcessData takes input data and returns processed output.
// Returns error if input is invalid.
func ProcessData(input string) (string, error) {
    // Implementation comment (for complex logic)
    // Use Kahn's algorithm for topological sorting
    result := complexOperation(input)
    return result, nil
}
```

### Markdown Documentation

- Use clear headings (H1 for title, H2 for sections)
- Include code examples
- Add links to related documents
- Keep lines under 120 characters

## Pull Request Checklist

Before submitting PR:

- [ ] Code formatted with `gofmt`
- [ ] Tests added for new functionality
- [ ] All tests pass (`go test ./...`)
- [ ] Race detector passes (`go test -race ./...`)
- [ ] Documentation updated
- [ ] Commit messages follow format
- [ ] PR description complete
- [ ] No merge conflicts

## Review Process

1. **Automated Checks**: CI/CD runs tests, lints
2. **Code Review**: Maintainer reviews code
3. **Feedback**: Address comments
4. **Approval**: Maintainer approves
5. **Merge**: Maintainer merges PR

## Getting Help

- **Questions**: Open [Discussion](https://github.com/iRavenIO/GoMeta-HTTP/discussions)
- **Bugs**: Open [Issue](https://github.com/iRavenIO/GoMeta-HTTP/issues)
- **Chat**: Join community chat (if available)

## License

By contributing, you agree that your contributions will be licensed under the same license as the project.

## Recognition

Contributors are recognized in:
- GitHub contributors list
- Release notes
- CONTRIBUTORS.md file

Thank you for contributing to GoMeta-HTTP!

---

## Related Documents

- [Getting Started](./getting-started.md)
- [Module Development](./module-development.md)
- [Testing Guide](./testing-guide.md)
