# Git Hooks

This directory contains Git hooks for the GoMeta-HTTP project.

## Installation

To install the pre-commit hook, run the following command from the project root:

```bash
cp scripts/hooks/pre-commit .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```

## Pre-commit Hook

The pre-commit hook runs the following checks before allowing a commit:

1. **Code Formatting** - Checks that all staged Go files are properly formatted with `gofmt`
2. **Go Vet** - Runs `go vet` to catch common Go programming errors
3. **Golangci-lint** - Runs linting checks (warnings only, non-blocking)
4. **Build Check** - Ensures all packages build successfully
5. **Unit Tests** - Runs unit tests with race detector
6. **Integration Tests** - Runs integration tests if they exist
7. **E2E Tests** - Runs end-to-end tests if they exist

If any blocking check fails, the commit will be aborted.
