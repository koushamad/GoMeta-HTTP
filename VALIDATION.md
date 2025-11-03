---
title: "GoMeta Configuration Validation"
type: "Guide"
description: "Comprehensive two-phase validation system for GoMeta configuration using struct validation and business rules to prevent runtime errors with clear, actionable messages"
status: "published"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "configuration"
  - "validation"
  - "error-handling"
  - "core-system"
  - "best-practices"
audience:
  - "developers"
  - "module-authors"
  - "devops"
complexity: "intermediate"
dependencies:
  - "core/config.go"
  - "core/validators.go"
related_documents:
  - "LOGGING.md"
  - "docs/ERROR_RECOVERY_GUIDE.md"
---

# Configuration Validation

GoMeta uses a comprehensive two-phase validation system to ensure configuration correctness before the application starts. This prevents runtime errors and provides clear, actionable error messages.

## Validation Phases

### Phase 1: Struct Validation

Uses [go-playground/validator](https://github.com/go-playground/validator) to validate struct fields against tags. This phase checks:

- **Required fields**: Ensures mandatory fields are not empty
- **Directory existence**: Validates that specified directories exist
- **Enum values**: Ensures values match allowed options (log levels, formats, outputs)
- **Format validation**: Validates string patterns (e.g., project names must be alphanumeric with dashes)

### Phase 2: Business Rule Validation

Validates business logic rules that cannot be expressed as struct tags:

- **Directory conflict checks**: Ensures `paths.generated` is different from `paths.models`
- **Conditional requirements**: Validates that plugin directories exist when plugins are enabled
- **Cross-field dependencies**: Checks relationships between configuration fields

## Custom Validators

GoMeta implements these custom validation tags:

| Validator | Usage | Description | Example |
|-----------|-------|-------------|---------|
| `direxists` | `validate:"direxists"` | Directory must exist | `Models string` validate:"direxists"`` |
| `dirreadable` | `validate:"dirreadable"` | Directory must be readable | `Path string` validate:"dirreadable"`` |
| `dirwritable` | `validate:"dirwritable"` | Directory must be writable | `Output string` validate:"dirwritable"`` |
| `loglevel` | `validate:"loglevel"` | Must be debug/info/warn/error | `Level string` validate:"loglevel"`` |
| `logformat` | `validate:"logformat"` | Must be text/json | `Format string` validate:"logformat"`` |
| `logoutput` | `validate:"logoutput"` | Must be stdout/stderr | `Output string` validate:"logoutput"`` |
| `alphanum_dash` | `validate:"alphanum_dash"` | Alphanumeric with dashes only | `Name string` validate:"alphanum_dash"`` |

## Configuration Fields

### Project Configuration

```yaml
project:
  name: "my-project"      # Required, alphanumeric with dashes
  module: "github.com/user/project"  # Required
  root: "."               # Required, must exist
```

**Validation Rules**:
- `name`: Required, must match pattern `[a-zA-Z0-9-]+`
- `module`: Required (Go module path)
- `root`: Required, directory must exist

### Paths Configuration

```yaml
paths:
  models: "./app"         # Required, must exist
  generated: "./generated"  # Required (created if missing)
  templates: "./templates"  # Optional, must exist if specified
  plugins: "./plugins"    # Optional, must exist if specified
```

**Validation Rules**:
- `models`: Required, directory must exist
- `generated`: Required, cannot be same as `models`
- `templates`: Optional, but must exist if provided
- `plugins`: Must exist if `plugins.enabled` is true

### Logging Configuration

```yaml
logging:
  level: "info"    # Required: debug, info, warn, error
  format: "text"   # Required: text, json
  output: "stdout" # Required: stdout, stderr
```

**Validation Rules**:
- `level`: Must be one of: `debug`, `info`, `warn`, `error` (case-insensitive)
- `format`: Must be one of: `text`, `json` (case-insensitive)
- `output`: Must be one of: `stdout`, `stderr` (case-insensitive)

### Plugins Configuration

```yaml
plugins:
  enabled: true   # Boolean
  autoload: false # Boolean
```

**Validation Rules**:
- If `enabled` is `true`, `paths.plugins` must be specified and exist

## Error Messages

Validation errors are formatted to be user-friendly with actionable suggestions:

```
Configuration validation failed:
  - paths.models: directory './app' does not exist
    Suggested fix: Create it with: mkdir -p ./app
  - logging.level: must be one of [debug, info, warn, error], got 'trace'
    Suggested fix: Change to a valid log level
  - paths.generated: cannot be the same as paths.models ('./app')
    Suggested fix: Set paths.generated to './generated' or another directory to prevent data loss
```

### Error Message Format

Each error includes:
1. **YAML path**: The configuration field in dot notation (e.g., `paths.models`)
2. **Problem description**: Clear explanation of what's wrong
3. **Suggested fix**: Actionable command or instruction to resolve the issue

## Validation in Code

### Loading Configuration

```go
// Loads config with automatic validation
config, err := core.LoadConfigWithDefaults()
if err != nil {
    // Validation errors are included in err
    fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
    os.Exit(1)
}
```

### Manual Validation

```go
config := core.DefaultConfig()
config.Paths.Models = "./custom-models"

// Validate explicitly
if err := config.Validate(); err != nil {
    log.Fatalf("Invalid configuration: %v", err)
}
```

## Environment Variable Overrides

Environment variables with `GOMETA_` prefix override configuration values:

```bash
export GOMETA_LOGGING_LEVEL=debug
export GOMETA_LOGGING_FORMAT=json
export GOMETA_PATHS_MODELS=./my-models
```

**Note**: Environment variable overrides are validated the same way as file-based configuration.

## Business Rules

### Rule 1: Generated Directory Separation

**Rule**: `paths.generated` cannot equal `paths.models`

**Rationale**: Prevents accidental data loss from overwriting source model files with generated code

**Example Error**:
```
paths.generated cannot be the same as paths.models ('./app')
  Suggested fix: Set paths.generated to './generated' or another directory to prevent data loss
```

### Rule 2: Templates Directory Existence

**Rule**: If `paths.templates` is specified (non-empty), it must exist

**Rationale**: Fails fast if template directory is missing rather than failing during generation

**Example Error**:
```
paths.templates is specified ('./tmpl') but does not exist
  Suggested fix: Create the directory with: mkdir -p ./tmpl
```

### Rule 3: Plugins Directory with Plugins Enabled

**Rule**: If `plugins.enabled` is true, `paths.plugins` must be specified and exist

**Rationale**: Plugin system cannot function without a valid plugin directory

**Example Error**:
```
plugins.enabled is true but paths.plugins does not exist
  Suggested fix: Create the directory with: mkdir -p ./plugins
```

### Rule 4: Project Root Existence

**Rule**: `project.root` must exist and be a directory

**Rationale**: All relative paths are resolved from project root

**Example Error**:
```
project.root ('./nonexistent') does not exist
  Suggested fix: Create the directory with: mkdir -p ./nonexistent
```

## Performance

The validation system is designed for speed:

- **Target**: <100ms validation time
- **Actual**: ~0.01ms (10 microseconds) for typical configurations
- **Implementation**: Thread-safe lazy initialization with sync.Once
- **Optimization**: Enums validated first (fast), then filesystem checks

## Testing

### Validator Unit Tests

Located in `core/validators_test.go`:

```bash
go test -v -run TestValidate ./core/
```

### Integration Tests

Located in `core/config_test.go`:

```bash
go test -v -run TestLoadConfig ./core/
```

### Benchmark

```bash
go test -bench=BenchmarkConfigValidation ./core/
```

Expected output:
```
BenchmarkConfigValidation-8   1000   ~10000 ns/op
```

## Migration Guide

### From Old Validation (Pre-PO-010)

**Old Code**:
```go
// Old validation used manual checks
if config.Logging.Level == "" {
    return errors.New("logging.level is required")
}
if !isValidLogLevel(config.Logging.Level) {
    return errors.New("invalid logging level")
}
```

**New Code**:
```go
// New validation is automatic
config, err := core.LoadConfigWithDefaults()
if err != nil {
    // All validation errors included with suggestions
    return err
}
```

### Breaking Changes

**None**. The new validation system is backward compatible:

- `DefaultConfig()` still works (returns valid config)
- Existing YAML/JSON/TOML configs are validated automatically
- Error messages are more detailed but same error types

## FAQ

### Q: Why does validation fail for missing directories that used to work?

**A**: The new validation system checks directory existence early to fail fast. Create the required directories:

```bash
mkdir -p ./app ./generated ./templates ./plugins
```

### Q: Can I disable validation?

**A**: No. Validation ensures configuration correctness and prevents runtime errors. However, you can:
- Create required directories before validation
- Use `DefaultConfig()` which returns a pre-validated configuration
- Fix configuration issues based on error messages

### Q: How do I add custom validators?

**A**: Extend `core/validators.go`:

```go
// 1. Implement validator function
func validateMyRule(fl validator.FieldLevel) bool {
    value := fl.Field().String()
    // Your validation logic
    return isValid
}

// 2. Register in getValidator()
validate.RegisterValidation("myrule", validateMyRule)

// 3. Use in struct tags
type Config struct {
    Field string `validate:"myrule"`
}
```

### Q: Why are error messages so detailed?

**A**: Detailed error messages with suggestions reduce support burden and improve developer experience. Users can fix issues without reading documentation or asking for help.

### Q: What's the performance impact?

**A**: Negligible. Validation runs once at startup and takes ~0.01ms for typical configurations. The validator instance is cached using sync.Once.

## See Also

- [README.md](README.md) - Project overview and quick start
- [ARCHITECTURE.md](ARCHITECTURE.md) - Architecture specification
- [core/validators.go](core/validators.go) - Validator implementations
- [core/config.go](core/config.go) - Configuration system
- [go-playground/validator](https://github.com/go-playground/validator) - Validation library documentation
