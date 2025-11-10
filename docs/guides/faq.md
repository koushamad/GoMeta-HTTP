# Frequently Asked Questions (FAQ)

**Last Updated**: November 10, 2025

## General Questions

### What is GoMeta?

GoMeta is a modular, extensible code generation framework for Go that automates the creation of RESTful APIs, database migrations, authentication middleware, and complete web applications. It uses a pipeline architecture with dependency-based module execution.

### Who should use GoMeta?

GoMeta is ideal for:
- Backend developers building REST APIs in Go
- Teams that want to reduce boilerplate code
- Projects that need consistent code patterns
- Developers who value type safety and code generation
- Anyone building CRUD applications quickly

### Is GoMeta production-ready?

Yes! GoMeta has:
- 91.4% test coverage
- Zero known security vulnerabilities
- Zero race conditions (verified with `-race` flag)
- Active development and maintenance
- Production use in several projects

---

## Installation & Setup

### How do I install GoMeta?

**Option 1: Download Binary**
```bash
curl -L https://github.com/iRavenIO/GoMeta-HTTP/releases/latest/download/gometa-$(uname -s)-$(uname -m) -o gometa
chmod +x gometa
sudo mv gometa /usr/local/bin/
```

**Option 2: Build from Source**
```bash
git clone https://github.com/iRavenIO/GoMeta-HTTP.git
cd GoMeta-HTTP
go build -o bin/gometa ./cmd/gometa
```

### What are the system requirements?

- Go 1.21 or higher
- Git (for version control)
- Database (SQLite, PostgreSQL, or MySQL)
- Modern operating system (Linux, macOS, Windows)

### Can I use GoMeta with existing projects?

Yes! GoMeta can integrate with existing Go projects. Simply:
1. Add `gometa.yaml` to your project root
2. Configure paths to point to your existing directories
3. Run `gometa generate` to add generated code

---

## Configuration

### Where do I put the configuration file?

Create `gometa.yaml` in your project root directory. GoMeta searches for:
- `gometa.yaml` (recommended)
- `gometa.yml`
- `gometa.json`
- `gometa.toml`

### What's the minimal configuration required?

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

### Can I use environment variables in configuration?

Yes! Use the `GOMETA_` prefix:

```bash
export GOMETA_LOGGING_LEVEL=debug
export GOMETA_DATABASE_CONNECTION=postgres://localhost/mydb
```

### Does configuration support hot reload?

Yes! GoMeta can watch for configuration changes and reload automatically without restarting. See the [YAML Configuration Guide](./yaml-configuration.md#hot-reload).

---

## Code Generation

### What code does GoMeta generate?

For each model, GoMeta generates:
- HTTP handlers (REST endpoints)
- Service layer (business logic)
- Repository layer (data access)
- Request/Response DTOs
- Input validation
- Database migrations
- Route registration
- Authentication middleware

### Will generated code overwrite my changes?

By default, no. GoMeta won't overwrite files unless you use the `--force` flag. You can safely customize generated code.

### Can I customize the generated code?

Yes! Three ways:
1. **Edit generated files directly** - Changes are preserved
2. **Use custom templates** - Override default templates
3. **Extend generated code** - Add custom methods to generated handlers

### How do I use custom templates?

1. Create templates in your templates directory
2. Name them to match what you want to override (e.g., `handler.go.tmpl`)
3. GoMeta will use your templates instead of defaults

---

## Database & Migrations

### Which databases are supported?

- SQLite (sqlite, sqlite3)
- PostgreSQL (postgres, postgresql)
- MySQL (mysql)

### How do I create a migration?

```bash
gometa migrate create create_users_table
```

This creates a new migration file with `Up` and `Down` functions.

### Can I rollback migrations?

Yes! GoMeta supports comprehensive rollback:

```bash
# Rollback last migration
gometa migrate down

# Rollback to specific version
gometa migrate down --to 003

# Rollback all migrations
gometa migrate down --all
```

### What happens if a migration fails?

GoMeta tracks the failure and won't proceed with subsequent migrations. You must fix the failed migration and retry.

---

## Modules & Architecture

### What is a module?

A module is a self-contained unit of functionality with its own lifecycle (Init, Process, Shutdown). Modules declare dependencies and execute in dependency order.

### How does dependency resolution work?

GoMeta uses a DAG (Directed Acyclic Graph) to automatically order modules based on their dependencies. You declare dependencies, GoMeta figures out execution order.

### Can I create custom modules?

Yes! Implement the Module interface:

```go
type MyModule struct{}

func (m *MyModule) Name() string { return "mymodule" }
func (m *MyModule) DependsOn() []string { return []string{"parser"} }
func (m *MyModule) Priority() core.ModulePriority { return core.PriorityNormal }
func (m *MyModule) Init(ctx *core.Context) error { /* ... */ }
func (m *MyModule) Process(ctx *core.Context) error { /* ... */ }
func (m *MyModule) Shutdown(ctx *core.Context) error { /* ... */ }
```

See [CLAUDE.md](../../CLAUDE.md) for detailed patterns.

### What happens if modules have circular dependencies?

GoMeta's DAG system detects circular dependencies automatically and returns an error with the cycle path. You must remove the circular reference to proceed.

---

## Authentication & Authorization

### Does GoMeta handle authentication?

GoMeta provides the Policy Module for RBAC (Role-Based Access Control) but doesn't include a built-in authentication provider. You implement authentication (JWT, sessions, OAuth) and use GoMeta's policies for authorization.

### How do I implement JWT authentication?

See the [Authentication Guide](./authentication.md#jwt-authentication) for a complete example. Summary:

1. Create JWT middleware
2. Extract claims from token
3. Use Policy Module to check permissions
4. Apply middleware to protected routes

### Can I use custom authorization logic?

Yes! You can:
- Define custom policy conditions
- Implement custom middleware
- Extend generated handlers with authorization checks

---

## Plugins

### What are plugins?

Plugins are separate processes that extend GoMeta functionality via RPC. They can transform data, validate configuration, generate code, or add custom logging.

### How do I create a plugin?

See the [Plugin Development Guide](./plugins.md#creating-a-plugin). Basic steps:

1. Implement the Plugin interface
2. Build as executable: `gometa-plugin-<name>`
3. Place in plugins directory
4. GoMeta automatically discovers and loads it

### Do plugins support hot reload?

Yes! GoMeta can detect plugin file changes and reload them without restarting (with known limitations for parallel reload).

### Can I write plugins in other languages?

Technically yes, using HashiCorp's go-plugin system which supports any language. However, the SDK is Go-based, so Go is recommended.

---

## Testing

### How do I test generated code?

Generated handlers include standard patterns that make testing easy:

```go
func TestUserHandler_Create(t *testing.T) {
    handler := setupTestHandler(t)
    w := httptest.NewRecorder()
    r := httptest.NewRequest("POST", "/users", body)

    handler.Create(w, r)

    assert.Equal(t, http.StatusCreated, w.Code)
}
```

### What test coverage does GoMeta itself have?

GoMeta maintains 91.4% test coverage across core packages, with specific modules achieving:
- Core Runtime: 93%+
- Migration Module: 94.8%
- Policy Module: 92.4%

### Are there integration tests?

Yes! GoMeta includes E2E tests in the `tests/e2e/` directory that verify complete workflows.

---

## Performance

### How fast is code generation?

GoMeta generates code in under a second for typical projects (10-20 models). Large projects (100+ models) take a few seconds.

### Can I speed up generation?

Yes! Use incremental mode:

```bash
gometa generate --incremental
```

This only regenerates changed models.

### What's the performance of generated APIs?

Generated APIs are standard Go HTTP handlers with no performance overhead. They're as fast as hand-written code.

---

## Troubleshooting

### How do I enable debug logging?

```bash
export GOMETA_LOGGING_LEVEL=debug
gometa generate
```

Or in `gometa.yaml`:
```yaml
logging:
  level: "debug"
```

### What if generation fails?

1. Check error message for specific issue
2. Run with `--verbose` for detailed output
3. Verify configuration with `gometa validate`
4. Check [Troubleshooting Guide](./troubleshooting.md)

### Where can I get help?

- **Documentation**: Read the guides in this directory
- **Issues**: [GitHub Issues](https://github.com/iRavenIO/GoMeta-HTTP/issues)
- **Discussions**: [GitHub Discussions](https://github.com/iRavenIO/GoMeta-HTTP/discussions)
- **Examples**: See `examples/` directory

---

## Comparison with Other Tools

### How is GoMeta different from gRPC?

gRPC is an RPC framework. GoMeta is a code generator that creates REST APIs. You could use GoMeta to generate gRPC services (with custom templates), but it's primarily REST-focused.

### How does GoMeta compare to GORM?

GORM is an ORM. GoMeta generates complete applications including HTTP handlers, services, and repositories (which might use GORM internally). GoMeta is higher-level.

### Is this like Rails scaffolding?

Yes, similar concept! GoMeta provides Rails-like scaffolding for Go, but with:
- Type safety
- Compile-time validation
- Modular architecture
- Plugin system
- Production-ready code

### What about OpenAPI/Swagger?

GoMeta generates implementation code. You can use tools like `swag` to generate OpenAPI specs from your generated handlers.

---

## Contributing

### Can I contribute to GoMeta?

Yes! Contributions are welcome:
- Bug reports
- Feature requests
- Pull requests
- Documentation improvements
- Example projects

See [Development Documentation](../development/README.md) for contribution guidelines.

### How do I report bugs?

File an issue on GitHub with:
- GoMeta version (`gometa version`)
- Command that failed
- Error message
- Configuration (relevant parts)
- Environment (OS, Go version)

---

## Advanced Topics

### Can I use GoMeta in CI/CD?

Yes! GoMeta works great in CI/CD:

```yaml
# .github/workflows/deploy.yml
- name: Generate code
  run: gometa generate

- name: Run tests
  run: go test ./...

- name: Build
  run: go build
```

### Does GoMeta support microservices?

Yes! Use the `apps` configuration to define multiple applications in one project:

```yaml
apps:
  - name: "api"
    path: "./apps/api"
  - name: "worker"
    path: "./apps/worker"
```

### Can I deploy generated apps to containers?

Yes! Generated applications are standard Go binaries that work in any container:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o bin/app .

FROM alpine:latest
COPY --from=builder /app/bin/app /usr/local/bin/
CMD ["app", "serve"]
```

### How do I handle API versioning?

Use versioned paths in configuration:

```yaml
rest:
  prefix: /api/v1  # Version 1

rest:
  prefix: /api/v2  # Version 2
```

Or generate separate handlers for each version.

---

## Next Steps

- [Quickstart Guide](./quickstart.md) - Get started in 5 minutes
- [YAML Configuration](./yaml-configuration.md) - Configure your project
- [REST API Generation](./rest-api-generation.md) - Generate APIs
- [Database Migrations](./database-migrations.md) - Manage your schema
- [Authentication](./authentication.md) - Implement access control
- [Plugin Development](./plugins.md) - Extend GoMeta

---

**Have a question not answered here?**

- Check the [Troubleshooting Guide](./troubleshooting.md)
- Search [GitHub Discussions](https://github.com/iRavenIO/GoMeta-HTTP/discussions)
- Ask on [GitHub Issues](https://github.com/iRavenIO/GoMeta-HTTP/issues)

---

**Last Updated**: November 10, 2025
**GoMeta Version**: 0.1.0+
