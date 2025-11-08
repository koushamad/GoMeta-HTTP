# Configuration Package

The `config` package provides configuration loading, validation, and hot-reload capabilities for GoMeta.

## Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
- [Configuration File Format](#configuration-file-format)
- [API Reference](#api-reference)
- [Configuration Watching (Hot Reload)](#configuration-watching-hot-reload)
- [Environment Variables](#environment-variables)
- [Validation](#validation)
- [Examples](#examples)

## Overview

The config package handles all configuration management for GoMeta, including:

- **Loading**: YAML, JSON, and TOML file formats
- **Validation**: Comprehensive validation with helpful error messages
- **Environment Overrides**: GOMETA_ prefixed environment variables
- **Hot Reload**: Automatic configuration reloading on file changes
- **Defaults**: Sensible default values for all configuration options

## Quick Start

### Basic Usage

```go
package main

import (
    "log"
    "github.com/kousha/gometa/internal/config"
)

func main() {
    // Load configuration from file
    cfg, err := config.Load("gometa.yaml")
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Project: %s", cfg.Project.Name)
    log.Printf("Log Level: %s", cfg.Logging.Level)
}
```

### With Auto-Discovery

```go
// Searches for gometa.{yaml,yml,json,toml} in current directory
cfg, err := config.LoadWithDefaults()
if err != nil {
    log.Fatal(err)
}
```

### With Hot Reload

```go
ctx := context.Background()

// Load initial config
cfg, err := config.Load("gometa.yaml")
if err != nil {
    log.Fatal(err)
}

// Watch for changes
err = cfg.Watch(ctx, func(newCfg *config.Config) {
    log.Printf("Config reloaded! New version: %s", newCfg.Version)
})
```

## Configuration File Format

GoMeta uses YAML as the primary configuration format (JSON and TOML are also supported).

### Minimal Configuration

```yaml
version: "1.0"

project:
  name: "myapp"
  module: "github.com/user/myapp"
  root: "."

paths:
  models: "./models"
  generated: "./generated"
  templates: "./templates"

logging:
  level: "info"
  format: "text"

modules:
  parser:
    enabled: true
  generator:
    enabled: true
```

### Complete Configuration

```yaml
# GoMeta Configuration File
# See: https://github.com/kousha/gometa/docs/configuration.md

version: "1.0"

# Project Settings
project:
  name: "myapp"
  module: "github.com/user/myapp"
  root: "."

# Application Definitions (optional)
apps:
  - name: "admin"
    path: "./apps/admin"
    description: "Admin dashboard application"
    domains:
      - "users"
      - "roles"
      - "permissions"

  - name: "api"
    path: "./apps/api"
    description: "REST API application"
    domains:
      - "customers"
      - "orders"
      - "products"

# File Paths
paths:
  models: "./models"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"  # Optional

# Logging Configuration
logging:
  level: "info"        # debug, info, warn, error
  format: "text"       # text, json
  output: "stdout"     # stdout, stderr (optional)

# Module Configuration
modules:
  # Parser Module (extracts metadata from Go structs)
  parser:
    enabled: true
    config:
      exclude:
        - "*_test.go"
        - "*.bak"

  # Generator Module (produces code from templates)
  generator:
    enabled: true
    config:
      format_output: true
      verify_syntax: true

  # Builder Module (optional - compiles generated code)
  builder:
    enabled: false
    config:
      output_dir: "./bin"
      target_os: "linux"
      target_arch: "amd64"

# Plugin System (optional)
plugins:
  enabled: false
  autoload: false

# Database Settings (for migrations and metadata)
database:
  dialect: "sqlite"  # sqlite, sqlite3, postgres, mysql
```

## API Reference

### Loading Functions

#### `Load(path string) (*Config, error)`

Loads configuration from the specified file path. Supports YAML, JSON, and TOML formats (auto-detected from file extension).

```go
cfg, err := config.Load("gometa.yaml")
if err != nil {
    return fmt.Errorf("failed to load config: %w", err)
}
```

**Parameters**:
- `path` - Path to configuration file

**Returns**:
- `*Config` - Loaded and validated configuration
- `error` - Non-nil if file cannot be read or validation fails

**Errors**:
- Empty path
- File not found
- Invalid YAML/JSON/TOML syntax
- Validation failure

---

#### `LoadWithDefaults() (*Config, error)`

Loads configuration with automatic file discovery. Searches for `gometa.{yaml,yml,json,toml}` in the current directory. Falls back to default configuration if no file is found.

```go
cfg, err := config.LoadWithDefaults()
if err != nil {
    log.Fatal(err)
}
```

**Returns**:
- `*Config` - Loaded configuration or defaults
- `error` - Non-nil only if found file is invalid

---

#### `DefaultConfig() *Config`

Returns a configuration with sensible defaults. Useful for programmatic configuration or testing.

```go
cfg := config.DefaultConfig()
cfg.Project.Name = "myapp"
cfg.Project.Module = "github.com/user/myapp"

if err := config.Validate(cfg); err != nil {
    log.Fatal(err)
}
```

---

### Validation Function

#### `Validate(cfg *Config) error`

Validates a configuration object. Checks required fields, path existence, and value constraints.

```go
cfg := &config.Config{
    Version: "1.0",
    // ... other fields
}

if err := config.Validate(cfg); err != nil {
    log.Fatalf("Invalid config: %v", err)
}
```

**Validation Rules**:
- All required fields must be set
- Paths must exist on filesystem
- Log level must be one of: debug, info, warn, error
- Log format must be one of: text, json
- Database dialect must be supported
- Module names must be valid

---

### Watching Methods

#### `(c *Config) Watch(ctx context.Context, onChange func(*Config)) error`

Monitors the configuration file for changes and reloads automatically. Blocks until context is cancelled or an unrecoverable error occurs.

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

err := cfg.Watch(ctx, func(newCfg *config.Config) {
    log.Printf("Config reloaded! Version: %s", newCfg.Version)
    // Update runtime state with new config
    updateLogLevel(newCfg.Logging.Level)
})

if err != nil {
    log.Fatalf("Watch failed: %v", err)
}
```

**Parameters**:
- `ctx` - Context for cancellation (close watcher via `ctx.Done()`)
- `onChange` - Callback invoked with new config after successful validation

**Behavior**:
- File changes are debounced (300ms default)
- Validates config before applying
- Calls onChange only for valid configs
- Continues watching after errors (resilient)
- Thread-safe (concurrent reads allowed during reload)

**Returns**:
- `error` - `context.Canceled` on normal shutdown, other errors indicate failure

---

#### `(c *Config) WatchWithOptions(ctx context.Context, onChange func(*Config), opts WatchOptions) error`

Like Watch() but allows customization via WatchOptions.

```go
opts := config.WatchOptions{
    DebounceDuration: 500 * time.Millisecond, // Wait 500ms after last change
}

err := cfg.WatchWithOptions(ctx, onChange, opts)
```

**WatchOptions Fields**:
- `DebounceDuration` - Quiet period before reloading (default: 300ms)

---

#### `(c *Config) ReloadMetrics() (count int64, errors int64, lastReload time.Time)`

Returns statistics about configuration reloads.

```go
count, errors, lastReload := cfg.ReloadMetrics()
log.Printf("Reloaded %d times, %d errors, last: %v", count, errors, lastReload)
```

**Returns**:
- `count` - Number of successful reloads
- `errors` - Number of failed reload attempts
- `lastReload` - Timestamp of last successful reload

---

## Configuration Watching (Hot Reload)

The config package supports hot-reloading of configuration files without restarting the application.

### How It Works

1. **File Monitoring**: Uses `fsnotify` to watch the parent directory of the config file
2. **Debouncing**: Waits for a quiet period (default 300ms) to avoid reload storms
3. **Validation**: Loads and validates the new configuration
4. **Atomic Swap**: Replaces the configuration atomically (thread-safe)
5. **Callback**: Calls the onChange callback with the new configuration
6. **Event Publishing**: Publishes `config.reloaded` event for module coordination

### Best Practices

#### 1. Use Context for Lifecycle Management

```go
ctx, cancel := context.WithCancel(context.Background())

// In signal handler
go func() {
    <-sigterm
    cancel() // Gracefully stop watcher
}()

cfg.Watch(ctx, onChange)
```

#### 2. Keep onChange Callbacks Fast

```go
// Good: Fast, non-blocking callback
onChange := func(newCfg *config.Config) {
    atomic.StorePointer(&currentConfig, unsafe.Pointer(newCfg))
}

// Bad: Slow, blocking callback
onChange := func(newCfg *config.Config) {
    rebuildEntireApplication(newCfg) // Blocks reload!
}
```

#### 3. Handle Partial Reloads

```go
onChange := func(newCfg *config.Config) {
    // Only update what changed
    if newCfg.Logging.Level != oldConfig.Logging.Level {
        logger.SetLevel(newCfg.Logging.Level)
    }

    // Don't restart expensive resources if unchanged
    if newCfg.Database.Dialect != oldConfig.Database.Dialect {
        reconnectDatabase(newCfg.Database)
    }
}
```

#### 4. Use Reload Metrics for Monitoring

```go
// Expose metrics for Prometheus/monitoring
func metricsHandler(w http.ResponseWriter, r *http.Request) {
    count, errors, lastReload := cfg.ReloadMetrics()

    fmt.Fprintf(w, "config_reloads_total %d\n", count)
    fmt.Fprintf(w, "config_reload_errors_total %d\n", errors)
    fmt.Fprintf(w, "config_last_reload_timestamp %d\n", lastReload.Unix())
}
```

### Error Handling

Invalid configuration changes are **rejected automatically**:

```go
// Start with valid config
cfg, _ := config.Load("gometa.yaml")

// Start watching
cfg.Watch(ctx, func(newCfg *config.Config) {
    log.Println("Config updated successfully!")
})

// If someone writes invalid YAML to gometa.yaml:
// - Error is logged
// - onChange callback is NOT called
// - Old config remains active
// - Watcher continues running
```

## Environment Variables

Configuration values can be overridden using environment variables with the `GOMETA_` prefix.

### Override Format

Environment variable names are formed by:
1. Adding `GOMETA_` prefix
2. Converting nested keys to uppercase with `_` separators

### Examples

```bash
# Override logging level
export GOMETA_LOGGING_LEVEL=debug

# Override project name
export GOMETA_PROJECT_NAME=myapp

# Override module enable state
export GOMETA_MODULES_PARSER_ENABLED=false

# Override paths
export GOMETA_PATHS_MODELS=/path/to/models
export GOMETA_PATHS_GENERATED=/path/to/generated
```

### Precedence

1. Environment variables (highest priority)
2. Configuration file
3. Default values (lowest priority)

## Validation

The config package performs comprehensive validation with helpful error messages.

### Validation Rules

#### Required Fields
- `version` - Configuration format version
- `project.name` - Project name
- `project.module` - Go module path
- `project.root` - Project root directory
- `paths.models` - Models directory path
- `paths.generated` - Generated code directory path
- `paths.templates` - Templates directory path
- `logging.level` - Log level (debug, info, warn, error)
- `logging.format` - Log format (text, json)

#### Path Validation
- All specified paths must exist on the filesystem
- `paths.models` and `paths.generated` must be different directories
- Paths can be relative (to project root) or absolute

#### Value Constraints
- `logging.level`: Must be one of `debug`, `info`, `warn`, `error`
- `logging.format`: Must be one of `text`, `json`
- `logging.output`: (optional) Must be one of `stdout`, `stderr`
- `database.dialect`: (optional) Must be one of `sqlite`, `sqlite3`, `postgres`, `mysql`
- `project.name`: Must be alphanumeric with dashes/underscores

### Error Messages

Validation errors include suggestions for fixing:

```
configuration validation failed:
  paths.templates is specified ('./templates') but does not exist
    suggestion: create the directory with: mkdir -p ./templates
```

## Examples

### Example 1: Basic Load and Use

```go
package main

import (
    "log"
    "github.com/kousha/gometa/internal/config"
)

func main() {
    cfg, err := config.Load("gometa.yaml")
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    log.Printf("Project: %s", cfg.Project.Name)
    log.Printf("Module: %s", cfg.Project.Module)
    log.Printf("Models Path: %s", cfg.Paths.Models)
}
```

### Example 2: Environment Variable Overrides

```go
// Set environment variable
os.Setenv("GOMETA_LOGGING_LEVEL", "debug")

// Load config (env var overrides file)
cfg, err := config.Load("gometa.yaml")

// cfg.Logging.Level is now "debug"
log.Printf("Log Level: %s", cfg.Logging.Level) // Output: debug
```

### Example 3: Programmatic Configuration

```go
// Create config programmatically
cfg := config.DefaultConfig()

// Customize values
cfg.Project.Name = "my-service"
cfg.Project.Module = "github.com/user/my-service"
cfg.Logging.Level = "debug"

// Validate before use
if err := config.Validate(cfg); err != nil {
    log.Fatalf("Invalid config: %v", err)
}
```

### Example 4: Hot Reload with State Updates

```go
package main

import (
    "context"
    "log"
    "sync/atomic"
    "unsafe"

    "github.com/kousha/gometa/internal/config"
    "github.com/kousha/gometa/internal/logger"
)

var (
    currentConfig atomic.Pointer[config.Config]
    appLogger     *logger.Logger
)

func main() {
    // Load initial config
    cfg, err := config.Load("gometa.yaml")
    if err != nil {
        log.Fatal(err)
    }

    // Initialize logger
    appLogger = logger.New(cfg.Logging)
    currentConfig.Store(cfg)

    // Start hot reload
    ctx := context.Background()
    go func() {
        err := cfg.Watch(ctx, func(newCfg *config.Config) {
            // Update logger if level changed
            if newCfg.Logging.Level != getCurrentConfig().Logging.Level {
                appLogger.SetLevel(newCfg.Logging.Level)
                appLogger.Info("Log level updated", "new_level", newCfg.Logging.Level)
            }

            // Atomically update config
            currentConfig.Store(newCfg)
            appLogger.Info("Configuration reloaded successfully")
        })

        if err != nil && err != context.Canceled {
            log.Fatalf("Config watch failed: %v", err)
        }
    }()

    // Application logic here
    appLogger.Info("Application started", "version", cfg.Version)
    select {} // Keep running
}

func getCurrentConfig() *config.Config {
    return currentConfig.Load()
}
```

### Example 5: Custom Validation

```go
func validateCustomRules(cfg *config.Config) error {
    // Built-in validation
    if err := config.Validate(cfg); err != nil {
        return err
    }

    // Custom business rules
    if cfg.Project.Name == "production" && cfg.Logging.Level == "debug" {
        return fmt.Errorf("debug logging not allowed in production")
    }

    if cfg.Modules.Parser != nil && cfg.Modules.Parser.Enabled {
        if cfg.Paths.Models == "" {
            return fmt.Errorf("parser enabled but models path not set")
        }
    }

    return nil
}
```

## Testing

### Testing with Configuration

```go
func TestMyFunction(t *testing.T) {
    // Create test config
    cfg := config.DefaultConfig()
    cfg.Project.Name = "test-project"
    cfg.Logging.Level = "debug"

    // Use in test
    result := myFunction(cfg)

    if result != expected {
        t.Errorf("got %v, want %v", result, expected)
    }
}
```

### Testing Config Loading

```go
func TestConfigLoad(t *testing.T) {
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "test.yaml")

    // Write test config
    content := `
version: "1.0"
project:
  name: "test"
  module: "github.com/test/test"
  root: "."
# ... rest of config
`
    os.WriteFile(configFile, []byte(content), 0644)

    // Load and verify
    cfg, err := config.Load(configFile)
    if err != nil {
        t.Fatalf("Load failed: %v", err)
    }

    if cfg.Project.Name != "test" {
        t.Errorf("wrong project name: %s", cfg.Project.Name)
    }
}
```

## Troubleshooting

### Common Errors

#### "configuration validation failed: paths.X does not exist"

**Cause**: Directory specified in config doesn't exist.

**Solution**:
```bash
mkdir -p ./models ./generated ./templates
```

#### "failed to read config: file not found"

**Cause**: Config file doesn't exist at specified path.

**Solution**:
- Verify file path is correct
- Use `LoadWithDefaults()` for automatic discovery
- Create config file from example

#### "configuration validation failed: required field missing"

**Cause**: Required field not set in config file.

**Solution**: Check error message for which field is missing and add it to your config file.

### Debug Tips

#### 1. Enable Debug Logging

```bash
export GOMETA_LOGGING_LEVEL=debug
```

#### 2. Validate Config File

```go
cfg, err := config.Load("gometa.yaml")
if err != nil {
    log.Printf("Validation error: %v", err)
    os.Exit(1)
}
log.Println("Config is valid!")
```

#### 3. Check Reload Metrics

```go
count, errors, last := cfg.ReloadMetrics()
log.Printf("Reloads: %d, Errors: %d, Last: %v", count, errors, last)
```

## Package Structure

```
internal/config/
├── config.go           # Config struct and types
├── loader.go           # Loading functions
├── schema.go           # Validation logic
├── defaults.go         # Default values
├── watcher.go          # Hot reload implementation
├── debouncer.go        # Debouncing utility
├── config_test.go      # Config tests
├── loader_test.go      # Loader tests
├── schema_test.go      # Validation tests
├── watcher_test.go     # Watch tests
├── debouncer_test.go   # Debouncer tests
├── example_test.go     # Example functions
└── README.md           # This file
```

## API Stability

This package is part of GoMeta's internal API. While we strive for stability, breaking changes may occur between minor versions. Pin your GoMeta version in production deployments.

## License

Copyright (c) 2025 GoMeta Contributors. See LICENSE file for details.
