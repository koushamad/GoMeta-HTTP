# Getting Started with GoMeta-HTTP Development

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Prerequisites

- **Go**: 1.21 or later
- **Git**: For version control
- **Make**: For build automation (optional)
- **SQLite**: For database testing

## Clone Repository

```bash
git clone https://github.com/iRavenIO/GoMeta-HTTP.git
cd GoMeta-HTTP
```

## Install Dependencies

```bash
go mod download
```

## Build GoMeta

```bash
go build -o bin/gometa ./cmd/gometa
```

## Run Tests

```bash
# Unit tests
go test ./...

# With coverage
go test -cover ./...

# With race detector
go test -race ./...

# Integration tests
go test -tags=integration ./tests/integration/...

# E2E tests
go test ./e2e/...
```

## Project Structure

```
GoMeta-HTTP/
├── cmd/              # Entry points
│   └── gometa/      # Main CLI
├── core/            # Core framework
├── modules/         # Feature modules
│   ├── parser/
│   ├── generator/
│   └── ...
├── plugins/         # Plugin examples
├── sdk/             # SDK and utilities
├── tests/           # Integration tests
├── e2e/             # End-to-end tests
└── docs/            # Documentation
```

## Development Workflow

### 1. Create Feature Branch

```bash
git checkout -b feature/my-feature
```

### 2. Make Changes

Follow project conventions:
- Run `gofmt` before committing
- Add tests for new functionality
- Update documentation

### 3. Run Quality Checks

```bash
# Format code
gofmt -w .

# Run linter
golangci-lint run

# Run tests
go test ./...
```

### 4. Commit Changes

```bash
git add .
git commit -m "Add feature: description"
```

### 5. Push and Create PR

```bash
git push origin feature/my-feature
# Create PR on GitHub
```

## Common Development Tasks

### Adding a New Module

See [Module Development Guide](./module-development.md)

### Creating a Plugin

See [Plugin Development Guide](./plugin-development.md)

### Running GoMeta Locally

```bash
# Generate a test project
./bin/gometa init myapp
cd myapp
../bin/gometa compile
```

### Debugging

```bash
# Run with verbose logging
./bin/gometa --log-level=debug compile

# Use delve debugger
dlv debug ./cmd/gometa -- compile
```

## Code Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting
- Write tests for all public APIs
- Document exported functions and types

## Testing Guidelines

- **Unit Tests**: Test individual functions/methods
- **Integration Tests**: Test module interactions
- **E2E Tests**: Test complete workflows

## Related Documents

- [Contributing Guide](./contributing.md)
- [Module Development](./module-development.md)
- [Testing Guide](./testing-guide.md)

---

*Questions? Open an issue or discussion on GitHub.*
