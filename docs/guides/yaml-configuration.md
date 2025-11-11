# YAML Configuration Guide

**Last Updated**: November 10, 2025

## Overview

GoMeta uses YAML configuration files to define your project structure, database settings, modules, and generation behavior. This comprehensive guide covers all configuration options with practical examples.

## Table of Contents

1. [Configuration File Basics](#configuration-file-basics)
2. [Project Settings](#project-settings)
3. [Path Configuration](#path-configuration)
4. [Database Configuration](#database-configuration)
5. [Logging Configuration](#logging-configuration)
6. [Module Configuration](#module-configuration)
7. [Plugin Configuration](#plugin-configuration)
8. [Application Definitions](#application-definitions)
9. [Environment Variables](#environment-variables)
10. [Hot Reload](#hot-reload)
11. [Best Practices](#best-practices)
12. [Complete Examples](#complete-examples)

---

## Configuration File Basics

### File Discovery

GoMeta searches for configuration files in the following order:

1. `gometa.yaml` (recommended)
2. `gometa.yml`
3. `gometa.json`
4. `gometa.toml`

**Recommended**: Use `gometa.yaml` for consistency.

### Minimal Configuration

The absolute minimum configuration required:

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

---

## Project Settings

### Basic Project Configuration

```yaml
project:
  name: "blog-api"                    # Project name (alphanumeric, dashes, underscores)
  module: "github.com/user/blog-api"  # Go module path
  root: "."                           # Project root directory
```

**Validation Rules**:
- `name`: Required, alphanumeric with dashes/underscores
- `module`: Required, valid Go module path
- `root`: Required, must be an existing directory

### Advanced Project Settings

```yaml
project:
  name: "blog-api"
  module: "github.com/user/blog-api"
  root: "."
  version: "1.2.3"                    # Optional: project version
  description: "Blog API backend"     # Optional: project description
  authors:                            # Optional: author list
    - "John Doe <john@example.com>"
    - "Jane Smith <jane@example.com>"
```

---

## Path Configuration

### Required Paths

```yaml
paths:
  models: "./models"              # Where your model files are located
  generated: "./generated"        # Where generated code will be written
  templates: "./templates"        # Where custom templates are stored
```

**Important**:
- All paths can be relative (to project root) or absolute
- `models` and `generated` must be different directories
- Directories must exist before running GoMeta

### Optional Paths

```yaml
paths:
  models: "./models"
  generated: "./generated"
  templates: "./templates"
  plugins: "./plugins"            # Optional: plugin directory
  migrations: "./migrations"      # Optional: migration directory
  docs: "./docs"                  # Optional: documentation output
```

### Creating Required Directories

```bash
# Create all required directories
mkdir -p models generated templates plugins migrations

# Or use gometa init to create structure automatically
gometa init myproject
```

---

## Database Configuration

### SQLite Configuration

```yaml
database:
  dialect: "sqlite"               # or "sqlite3"
  connection: "./app.db"          # Database file path
```

### PostgreSQL Configuration

```yaml
database:
  dialect: "postgres"
  host: "localhost"
  port: 5432
  database: "myapp"
  username: "dbuser"
  password: "dbpass"
  sslmode: "disable"              # disable, require, verify-ca, verify-full

  # Connection pool settings (optional)
  pool:
    max_open: 25
    max_idle: 5
    max_lifetime: 300             # seconds
```

### MySQL Configuration

```yaml
database:
  dialect: "mysql"
  host: "localhost"
  port: 3306
  database: "myapp"
  username: "dbuser"
  password: "dbpass"
  charset: "utf8mb4"

  # Connection options
  options:
    parseTime: true
    multiStatements: true
```

### Connection String Format

Alternatively, use a connection string:

```yaml
database:
  dialect: "postgres"
  connection: "postgresql://user:pass@localhost:5432/mydb?sslmode=disable"
```

**Supported Dialects**:
- `sqlite`, `sqlite3` - SQLite database
- `postgres`, `postgresql` - PostgreSQL database
- `mysql` - MySQL/MariaDB database

---

## Logging Configuration

### Basic Logging

```yaml
logging:
  level: "info"                   # debug, info, warn, error
  format: "text"                  # text, json
```

### Advanced Logging

```yaml
logging:
  level: "debug"
  format: "json"
  output: "stdout"                # stdout, stderr, or file path

  # Optional: structured logging fields
  fields:
    environment: "production"
    service: "blog-api"
    version: "1.0.0"
```

### File Output

```yaml
logging:
  level: "info"
  format: "json"
  output: "/var/log/gometa/app.log"

  # Optional: log rotation (requires external tool)
  rotation:
    max_size: 100                 # MB
    max_age: 30                   # days
    max_backups: 10
```

### Log Levels Explained

| Level | Description | Use Case |
|-------|-------------|----------|
| `debug` | Detailed diagnostic information | Development, troubleshooting |
| `info` | General informational messages | Default, production |
| `warn` | Warning messages | Important notices |
| `error` | Error messages | Production issues |

---

## Module Configuration

### Parser Module

```yaml
modules:
  parser:
    enabled: true
    config:
      exclude:                    # Files to exclude from parsing
        - "*_test.go"
        - "*.pb.go"
        - "*.gen.go"

      include_comments: true      # Parse documentation comments
      follow_imports: false       # Don't parse imported packages
```

### Generator Module

```yaml
modules:
  generator:
    enabled: true
    config:
      format_output: true         # Run gofmt on generated files
      verify_syntax: true         # Verify Go syntax before writing
      overwrite: true             # Overwrite existing files

      # Template overrides
      templates:
        handler: "custom_handler.go.tmpl"
        service: "custom_service.go.tmpl"
```

### Migration Module

```yaml
modules:
  migration:
    enabled: true
    config:
      directory: "./migrations"
      table: "schema_migrations"  # Migration tracking table
      auto_migrate: true          # Auto-run migrations on start

      # Migration naming
      naming:
        prefix: "migration_"
        timestamp_format: "20060102150405"
```

### Builder Module

```yaml
modules:
  builder:
    enabled: false
    config:
      output_dir: "./bin"
      binary_name: "app"

      # Build flags
      flags:
        - "-ldflags=-s -w"        # Strip debug info
        - "-trimpath"             # Remove file paths

      # Cross-compilation
      targets:
        - os: "linux"
          arch: "amd64"
        - os: "darwin"
          arch: "arm64"
```

### Policy Module

```yaml
modules:
  policy:
    enabled: true
    config:
      output: "./generated/policy"
      format: "yaml"              # yaml, json

      # RBAC settings
      rbac:
        enabled: true
        default_role: "user"
```

### Admin Module

```yaml
modules:
  admin:
    enabled: false
    config:
      output: "./generated/admin"
      framework: "react"          # react, vue, angular
      theme: "default"
```

### CLI Module

```yaml
modules:
  cli:
    enabled: false
    config:
      output: "./cmd"
      binary_name: "myapp-cli"
```

---

## Plugin Configuration

### Basic Plugin Setup

```yaml
plugins:
  enabled: true
  autoload: true                  # Auto-discover plugins in directory
  directory: "./plugins"
```

### Individual Plugin Configuration

```yaml
plugins:
  enabled: true

  # Configure specific plugins
  plugins_config:
    validator:
      enabled: true
      timeout: "30s"
      config:
        strict: true
        rules:
          - "no_empty_strings"
          - "valid_email"

    logger:
      enabled: true
      config:
        level: "debug"
        output: "./plugin.log"
```

### Plugin Discovery

GoMeta discovers plugins by scanning the plugins directory for executables matching the pattern `gometa-plugin-*`.

---

## Application Definitions

Define multiple applications within your project:

```yaml
apps:
  - name: "admin"
    path: "./apps/admin"
    description: "Admin dashboard application"
    domains:
      - "users"
      - "roles"
      - "permissions"

    # App-specific settings
    config:
      port: 3000
      base_path: "/admin"

  - name: "api"
    path: "./apps/api"
    description: "REST API application"
    domains:
      - "customers"
      - "orders"
      - "products"

    config:
      port: 8080
      base_path: "/api/v1"
```

---

## Environment Variables

### Override Configuration with Environment Variables

All configuration values can be overridden using environment variables with the `GOMETA_` prefix:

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

# Override database settings
export GOMETA_DATABASE_CONNECTION=postgres://localhost/mydb
```

### Environment Variable Format

1. Start with `GOMETA_`
2. Use uppercase
3. Replace `.` with `_`
4. Nested keys separated by `_`

**Examples**:
- `logging.level` → `GOMETA_LOGGING_LEVEL`
- `modules.parser.enabled` → `GOMETA_MODULES_PARSER_ENABLED`
- `database.host` → `GOMETA_DATABASE_HOST`

### Precedence Order

1. Environment variables (highest priority)
2. Configuration file
3. Default values (lowest priority)

---

## Hot Reload

GoMeta supports hot-reloading of configuration files without restarting the application.

### Enabling Hot Reload

```go
package main

import (
    "context"
    "log"
    "github.com/kousha/gometa/internal/config"
)

func main() {
    // Load initial config
    cfg, err := config.Load("gometa.yaml")
    if err != nil {
        log.Fatal(err)
    }

    // Watch for changes
    ctx := context.Background()
    go func() {
        err := cfg.Watch(ctx, func(newCfg *config.Config) {
            log.Printf("Config reloaded! Version: %s", newCfg.Version)
            // Update application state with new config
        })
        if err != nil {
            log.Printf("Watch error: %v", err)
        }
    }()

    // Application continues running...
}
```

### Hot Reload Behavior

- File changes are debounced (300ms default)
- Configuration is validated before applying
- Invalid configurations are rejected (old config remains active)
- Callback is only invoked for valid configurations
- Thread-safe (concurrent reads allowed during reload)

### What Can Be Hot-Reloaded

✅ Can be hot-reloaded:
- Logging level and format
- Module enable/disable state
- Plugin configuration
- Custom application settings

❌ Cannot be hot-reloaded (requires restart):
- Database connection settings
- Project name and module path
- Directory paths

---

## Best Practices

### 1. Use Version Control

```gitignore
# .gitignore
*.db
.env
gometa.local.yaml
```

**Commit**:
- `gometa.yaml` (base configuration)
- `gometa.example.yaml` (template with placeholders)

**Don't commit**:
- Database files
- Environment-specific overrides
- Secrets and credentials

### 2. Separate Environment Configurations

```bash
# Development
gometa.dev.yaml

# Staging
gometa.staging.yaml

# Production
gometa.prod.yaml
```

Load based on environment:

```bash
export GOMETA_ENV=production
gometa compile --config gometa.${GOMETA_ENV}.yaml
```

### 3. Use Environment Variables for Secrets

```yaml
database:
  dialect: "postgres"
  host: "${DB_HOST}"              # Loaded from environment
  username: "${DB_USER}"
  password: "${DB_PASS}"
```

```bash
export DB_HOST=localhost
export DB_USER=myuser
export DB_PASS=secretpassword
```

### 4. Validate Configuration

```bash
# Test configuration validity
gometa validate

# Or with specific file
gometa validate --config gometa.yaml
```

### 5. Document Custom Settings

```yaml
# My Project Configuration
#
# This file configures the GoMeta code generation system.
# See: https://gometa.dev/docs/configuration

version: "1.0"

project:
  name: "myapp"
  # ... rest of config with comments explaining choices
```

### 6. Keep Configuration Minimal

Start with minimal configuration and add settings as needed:

```yaml
# Start minimal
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

Add complexity incrementally as requirements grow.

---

## Complete Examples

### Example 1: Simple API Project

```yaml
version: "1.0"

project:
  name: "simple-api"
  module: "github.com/user/simple-api"
  root: "."

database:
  dialect: "sqlite"
  connection: "./app.db"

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
  migration:
    enabled: true
```

### Example 2: Production API with PostgreSQL

```yaml
version: "1.0"

project:
  name: "production-api"
  module: "github.com/company/api"
  root: "."
  version: "2.1.0"

database:
  dialect: "postgres"
  host: "${DB_HOST}"
  port: 5432
  database: "${DB_NAME}"
  username: "${DB_USER}"
  password: "${DB_PASS}"
  sslmode: "require"
  pool:
    max_open: 50
    max_idle: 10
    max_lifetime: 600

paths:
  models: "./internal/models"
  generated: "./internal/generated"
  templates: "./templates"
  migrations: "./migrations"

logging:
  level: "info"
  format: "json"
  output: "/var/log/api/app.log"
  fields:
    environment: "production"
    service: "api"

modules:
  parser:
    enabled: true
    config:
      exclude:
        - "*_test.go"
        - "*.pb.go"

  generator:
    enabled: true
    config:
      format_output: true
      verify_syntax: true

  migration:
    enabled: true
    config:
      directory: "./migrations"
      auto_migrate: false

  policy:
    enabled: true
    config:
      output: "./generated/policy"
      format: "yaml"

plugins:
  enabled: true
  autoload: true
  directory: "./plugins"
```

### Example 3: Multi-App Monorepo

```yaml
version: "1.0"

project:
  name: "monorepo"
  module: "github.com/company/monorepo"
  root: "."

database:
  dialect: "postgres"
  connection: "${DATABASE_URL}"

paths:
  models: "./pkg/models"
  generated: "./pkg/generated"
  templates: "./templates"

logging:
  level: "debug"
  format: "json"

apps:
  - name: "admin"
    path: "./apps/admin"
    description: "Admin dashboard"
    domains:
      - "users"
      - "roles"
    config:
      port: 3000
      base_path: "/admin"

  - name: "api"
    path: "./apps/api"
    description: "Public API"
    domains:
      - "customers"
      - "products"
    config:
      port: 8080
      base_path: "/api/v1"

  - name: "worker"
    path: "./apps/worker"
    description: "Background worker"
    domains:
      - "jobs"
      - "notifications"

modules:
  parser:
    enabled: true
  generator:
    enabled: true
  migration:
    enabled: true
  cli:
    enabled: true
    config:
      output: "./cmd"
```

---

## Validation and Testing

### Validate Configuration

```bash
# Validate configuration file
gometa validate

# Validate with verbose output
gometa validate --verbose

# Validate specific file
gometa validate --config gometa.staging.yaml
```

### Common Validation Errors

#### Missing Required Fields

```
Error: configuration validation failed:
  project.name is required
```

**Fix**: Add required field to configuration.

#### Invalid Directory Path

```
Error: configuration validation failed:
  paths.models is specified ('./models') but does not exist
  suggestion: create the directory with: mkdir -p ./models
```

**Fix**: Create the missing directory.

#### Invalid Log Level

```
Error: configuration validation failed:
  logging.level must be one of: debug, info, warn, error
```

**Fix**: Use a valid log level value.

---

## Related Documentation

- [Quickstart Guide](./quickstart.md) - Get started quickly
- [REST API Generation](./rest-api-generation.md) - Generate REST APIs
- [Database Migrations](./database-migrations.md) - Manage database schemas
- [Troubleshooting](./troubleshooting.md) - Common issues and solutions

---

## Support

- **Issues**: [GitHub Issues](https://github.com/iRavenIO/GoMeta-HTTP/issues)
- **Discussions**: [GitHub Discussions](https://github.com/iRavenIO/GoMeta-HTTP/discussions)
- **Documentation**: [Full Documentation](../README.md)

---

**Configuration Version**: 1.0
**Compatible with GoMeta**: 0.1.0+
**Last Updated**: November 10, 2025
