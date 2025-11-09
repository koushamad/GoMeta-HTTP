# GoMeta Git Hooks

This directory contains custom git hooks for the GoMeta project that run comprehensive checks locally before pushing code. This approach saves CI costs and catches issues earlier in the development process.

## Installation

Run the installation script to configure your local git repository:

```bash
./.githooks/install.sh
```

This configures git to use hooks from the `.githooks/` directory.

## Available Hooks

### pre-push

Runs comprehensive checks before allowing a push:

1. **Code Formatting**
   - Runs `go fmt ./...`
   - Installs/uses `goimports`

2. **Build Verification**
   - Builds all packages: `go build ./...`
   - Builds main binary

3. **Linting**
   - Runs `go vet ./...`
   - Runs `golangci-lint` if installed

4. **Test Execution**
   - Unit tests: `go test -short ./...`
   - Race detection: `go test -race -short ./...`

5. **Security Scanning**
   - Vulnerability check: `govulncheck ./...`

## Bypassing Hooks

If you need to bypass the hooks (not recommended), use:

```bash
git push --no-verify
```

## Benefits

- ✅ **Cost Savings**: Reduces expensive CI runtime by catching issues locally
- ✅ **Faster Feedback**: Know immediately if your code has issues
- ✅ **Consistent Quality**: All developers run the same checks
- ✅ **Reduced CI Load**: Only push code that passes all checks

## Requirements

The hook will automatically install these tools if missing:
- `goimports`
- `govulncheck`

Optional but recommended:
- `golangci-lint` (install: `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest`)

## Troubleshooting

### Hook not running

Make sure hooks are installed:
```bash
git config core.hooksPath
# Should output: .githooks
```

### Permission denied

Make hooks executable:
```bash
chmod +x .githooks/*
```

### Checks taking too long

The pre-push hook runs `-short` tests only. For full test suite, run manually:
```bash
go test ./...
```

## Customization

Edit `.githooks/pre-push` to add or remove checks as needed. The script uses a modular `run_check` function for easy modification.

---

Generated with [Claude Code](https://claude.com/claude-code)
