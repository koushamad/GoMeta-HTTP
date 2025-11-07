# Troubleshooting Guide

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Common Issues and Solutions

### Installation Issues

#### Binary Not Found

**Problem**: `gometa: command not found`

**Solution**:
```bash
# Verify binary location
which gometa

# Add to PATH
export PATH=$PATH:/path/to/gometa/bin

# Or move to system path
sudo mv gometa /usr/local/bin/
```

#### Permission Denied

**Problem**: `permission denied: ./gometa`

**Solution**:
```bash
chmod +x gometa
```

---

### Compilation Issues

#### Circular Dependency Detected

**Problem**: `Error: circular dependency detected: module1 → module2 → module1`

**Solution**: Check module dependencies in `gometa.yaml`. Modules cannot have circular dependencies.

```yaml
# Bad
modules:
  module1:
    depends: [module2]
  module2:
    depends: [module1]

# Good
modules:
  module1:
    depends: []
  module2:
    depends: [module1]
```

#### Template Not Found

**Problem**: `Error: template not found: custom_template`

**Solution**: Verify template exists in templates directory:

```bash
ls -la templates/
# Ensure custom_template.tmpl exists
```

Or specify template path in `gometa.yaml`:

```yaml
templates:
  path: ./custom_templates/
```

#### Parser Error

**Problem**: `Error: failed to parse gometa.yaml: yaml: line 5: ...`

**Solution**: Check YAML syntax:

```bash
# Validate YAML
cat gometa.yaml | python -c 'import yaml, sys; yaml.safe_load(sys.stdin)'

# Common issues:
# - Missing quotes around strings with special chars
# - Incorrect indentation (use spaces, not tabs)
# - Missing colons
```

---

### Database Issues

#### Migration Failed

**Problem**: `Error: migration failed: table already exists`

**Solution**:

```bash
# Check migration status
go run main.go migrate status

# Rollback and retry
go run main.go migrate down
go run main.go migrate up

# Force re-create (WARNING: deletes data)
go run main.go migrate reset
```

#### Connection Refused

**Problem**: `Error: database connection refused`

**Solution**:

```yaml
# Check database config in gometa.yaml
database:
  dialect: sqlite
  connection: ./app.db  # Ensure path is writable

# For PostgreSQL/MySQL
database:
  dialect: postgres
  host: localhost  # Verify host
  port: 5432       # Verify port
  database: mydb
  username: user
  password: pass
```

Test connection:

```bash
# SQLite
sqlite3 app.db "SELECT 1;"

# PostgreSQL
psql -h localhost -U user -d mydb -c "SELECT 1;"
```

---

### Runtime Issues

#### Port Already in Use

**Problem**: `Error: bind: address already in use`

**Solution**:

```bash
# Find process using port
lsof -i :8080

# Kill process
kill -9 <PID>

# Or use different port
go run main.go serve --port 8081
```

#### Module Not Found

**Problem**: `Error: module not found: parser`

**Solution**: Ensure module is registered in runtime:

```go
// main.go
runtime.RegisterModule(parser.NewParser())
```

#### Context Key Not Found

**Problem**: `panic: interface conversion: interface {} is nil`

**Solution**: Check that required modules run before dependent modules:

```go
// Verify dependencies
func (m *MyModule) Dependencies() []string {
    return []string{"parser"}  // Parser must run first
}
```

---

### Generated Code Issues

#### Compilation Errors in Generated Code

**Problem**: Generated code has syntax errors

**Solution**:

```bash
# Regenerate with verbose logging
gometa compile --log-level=debug

# Check template syntax
# Edit templates to fix issues

# Report bug if template is builtin
# Include gometa.yaml and error output
```

#### Missing Fields in Structs

**Problem**: Generated structs missing fields defined in YAML

**Solution**: Verify field definitions:

```yaml
models:
  - name: User
    fields:
      - name: email  # Ensure 'name' is specified
        type: string # Ensure 'type' is specified
```

#### Import Errors

**Problem**: `undefined: PackageName`

**Solution**:

```bash
# Run go mod tidy
go mod tidy

# Download dependencies
go mod download

# Verify imports in generated files
```

---

### Plugin Issues

#### Plugin Not Loaded

**Problem**: `Warning: failed to load plugin: my-plugin`

**Solution**:

```bash
# Verify plugin exists
ls -la plugins/

# Check plugin naming (must match pattern)
# Should be: gometa-plugin-<name>

# Verify plugin is executable
chmod +x plugins/gometa-plugin-my-plugin

# Test plugin directly
./plugins/gometa-plugin-my-plugin
```

#### Plugin Timeout

**Problem**: `Error: plugin timeout after 30s`

**Solution**: Increase timeout in config:

```yaml
plugins:
  my-plugin:
    enabled: true
    timeout: 60s  # Increase timeout
```

Or optimize plugin initialization.

#### Plugin Crash

**Problem**: `Error: plugin process crashed`

**Solution**:

```bash
# Run plugin directly to see error
./plugins/gometa-plugin-my-plugin

# Check plugin logs
# Fix initialization issues
```

---

### Performance Issues

#### Slow Compilation

**Problem**: Compilation takes too long

**Solution**:

```bash
# Use incremental compilation
gometa compile --incremental

# Disable unnecessary modules
# Edit gometa.yaml to disable modules

# Profile compilation
gometa compile --profile
```

#### High Memory Usage

**Problem**: GoMeta consumes too much memory

**Solution**:

```bash
# Reduce parallelism
gometa compile --parallel=2

# Process files in batches
# Edit large models into smaller ones
```

---

### Testing Issues

#### Race Detector Failures

**Problem**: Tests fail with `-race` flag

**Known Issues** (see [Technical Debt #241](../refactoring/REDESIGN_AUDIT.md)):
- Plugin manager parallel operations have race condition
- Fix in progress

**Workaround**: Run tests without `-race` flag

#### Event Timing Issues

**Problem**: Event-based tests are flaky

**Known Issues**: Event system has async timing issues

**Workaround**:

```go
// Add delay to allow events to propagate
time.Sleep(100 * time.Millisecond)
```

---

## Getting Help

### Debug Mode

Enable verbose logging:

```bash
gometa --log-level=debug compile
```

### Check Logs

```bash
# View logs
tail -f gometa.log

# Search for errors
grep ERROR gometa.log
```

### Report Issues

When reporting bugs, include:

1. **Version**: `gometa version`
2. **Command**: Full command that failed
3. **Configuration**: Relevant parts of `gometa.yaml`
4. **Error Output**: Complete error message
5. **Environment**: OS, Go version, database

**Template**:

```markdown
**Version**: 0.1.0
**OS**: macOS 14.0
**Go**: 1.21

**Command**:
```
gometa compile
```

**Error**:
```
Error: parser failed: ...
```

**Config**:
```yaml
# Paste relevant config
```
```

### Community Support

- **Issues**: [GitHub Issues](https://github.com/iRavenIO/GoMeta-HTTP/issues)
- **Discussions**: [GitHub Discussions](https://github.com/iRavenIO/GoMeta-HTTP/discussions)
- **FAQ**: [Frequently Asked Questions](./faq.md)

---

## Related Documents

- [Quickstart Guide](./quickstart.md)
- [FAQ](./faq.md)
- [Technical Debt Analysis](../refactoring/REDESIGN_AUDIT.md#15-technical-debt-analysis)
