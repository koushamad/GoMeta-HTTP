# internal/logger

Structured logging package for GoMeta providing a clean Logger interface backed by Go's standard `log/slog`.

## Package Overview

The logger package provides:
- **Logger Interface**: Clean abstraction for dependency injection and testing
- **SlogAdapter**: Production implementation using `log/slog`
- **Flexible Configuration**: Text/JSON formats, multiple log levels, configurable outputs
- **Contextual Logging**: With() and WithGroup() for structured, contextual logging
- **100% Test Coverage**: Comprehensive unit and integration tests

## Installation

```go
import "github.com/kousha/gometa/internal/logger"
```

## Quick Start

### Basic Usage

```go
// Create a logger with JSON format
config := logger.Config{
    Level:  "info",
    Format: "json",
    Output: "stdout",
}
log := logger.New(config)

// Log at different levels
log.Debug("debug message", "key", "value")
log.Info("info message", "request_id", "123")
log.Warn("warning message", "count", 42)
log.Error("error message", "error", err)
```

### Contextual Logging

```go
// Add persistent context fields
requestLogger := log.With("request_id", "abc123", "user_id", "user456")
requestLogger.Info("processing request")
requestLogger.Info("request complete")
// Both log messages include request_id and user_id

// Group related fields
moduleLogger := log.WithGroup("module").With("name", "parser")
moduleLogger.Info("parsing file", "file", "user.go")
// Output: {"module": {"name": "parser"}, "file": "user.go", ...}
```

### Helper Functions

```go
// Create module-specific logger
parserLogger := logger.WithModule(log, "parser")
parserLogger.Info("parsing complete", "files", 10)
// Output: {"module": {"name": "parser"}, "files": 10, ...}

// Add contextual fields (alias for With)
contextLogger := logger.WithFields(log,
    "request_id", "123",
    "session_id", "456",
)
contextLogger.Info("processing")
```

## API Reference

### Types

#### Config

Configuration for creating a Logger instance.

```go
type Config struct {
    Level  string // "debug", "info", "warn", "error" (default: "info")
    Format string // "text", "json" (default: "text")
    Output string // "stdout", "stderr" (default: "stdout")
}
```

#### Logger Interface

Main logging interface used throughout GoMeta.

```go
type Logger interface {
    // Log at different levels
    Debug(msg string, keysAndValues ...any)
    Info(msg string, keysAndValues ...any)
    Warn(msg string, keysAndValues ...any)
    Error(msg string, keysAndValues ...any)

    // Create contextual loggers
    With(keysAndValues ...any) Logger
    WithGroup(name string) Logger
}
```

### Functions

#### New

```go
func New(config Config) Logger
```

Creates a new Logger with the specified configuration.

**Example:**
```go
log := logger.New(logger.Config{
    Level:  "debug",
    Format: "json",
    Output: "stdout",
})
```

#### WithModule

```go
func WithModule(log Logger, moduleName string) Logger
```

Creates a logger with module context. Groups module-related fields under "module" group.

**Example:**
```go
moduleLogger := logger.WithModule(log, "parser")
moduleLogger.Info("parsing file", "file", "user.go")
// Output: {"module": {"name": "parser"}, "file": "user.go", ...}
```

#### WithFields

```go
func WithFields(log Logger, fields ...any) Logger
```

Adds contextual fields to a logger. Alias for `With()` method.

**Example:**
```go
contextLogger := logger.WithFields(log,
    "request_id", "abc123",
    "user_id", "user456",
)
```

## Configuration

### Log Levels

| Level   | Description | Use Case |
|---------|-------------|----------|
| `debug` | Detailed debugging information | Development, troubleshooting |
| `info`  | General informational messages | Normal operations |
| `warn`  | Warning messages | Potential issues |
| `error` | Error messages | Failures, exceptions |

**Level Filtering:**
- `debug`: Shows all messages
- `info`: Shows info, warn, error (hides debug)
- `warn`: Shows warn, error only
- `error`: Shows error only

### Output Formats

#### Text Format

Human-readable format for development:

```
time=2025-11-07T12:00:00.000Z level=INFO msg="test message" request_id=123
```

#### JSON Format

Machine-readable format for production:

```json
{
  "time": "2025-11-07T12:00:00.000Z",
  "level": "INFO",
  "msg": "test message",
  "request_id": "123"
}
```

### Output Destinations

| Output   | Description |
|----------|-------------|
| `stdout` | Standard output (default) |
| `stderr` | Standard error |

## Advanced Usage

### Chaining Contextual Loggers

```go
baseLogger := logger.New(config)

// Chain With() calls
logger1 := baseLogger.With("request_id", "123")
logger2 := logger1.With("user_id", "456")
logger3 := logger2.With("session_id", "789")

logger3.Info("processing request")
// Output includes all three context fields
```

### Module-Specific Loggers

```go
type Parser struct {
    logger logger.Logger
}

func NewParser(log logger.Logger) *Parser {
    return &Parser{
        logger: logger.WithModule(log, "parser"),
    }
}

func (p *Parser) Parse(file string) error {
    p.logger.Info("starting parse", "file", file)
    // ...
    p.logger.Info("parse complete", "lines", 100)
    return nil
}
```

### Error Logging with Context

```go
if err := operation(); err != nil {
    log.Error("operation failed",
        "error", err,
        "operation", "parse",
        "file", filename,
        "line", lineNum,
    )
    return err
}
```

### Nil Value Handling

The logger safely handles nil values:

```go
var user *User // nil
log.Info("user info", "user", user)
// Output: {"msg": "user info", "user": null}
```

## Testing

### Unit Tests

```bash
# Run tests
go test ./internal/logger/...

# With coverage
go test -cover ./internal/logger/...

# With race detection
go test -race ./internal/logger/...

# Verbose output
go test -v ./internal/logger/...
```

### Integration Tests

```bash
# Run integration tests only
go test -tags=integration ./internal/logger/...
```

### Mock Logger for Testing

```go
type MockLogger struct {
    DebugCalls []string
    InfoCalls  []string
    WarnCalls  []string
    ErrorCalls []string
}

func (m *MockLogger) Debug(msg string, keysAndValues ...any) {
    m.DebugCalls = append(m.DebugCalls, msg)
}

func (m *MockLogger) Info(msg string, keysAndValues ...any) {
    m.InfoCalls = append(m.InfoCalls, msg)
}

// ... implement other methods
```

## Performance

- **Zero Allocation Logging**: Uses slog's efficient structured logging
- **Lazy Evaluation**: Log messages only formatted if level enabled
- **Concurrent Safe**: Thread-safe for use in goroutines
- **Minimal Overhead**: Direct slog delegation

## Best Practices

### 1. Use Structured Logging

```go
// Good: Structured key-value pairs
log.Info("user login", "user_id", userID, "ip", clientIP)

// Avoid: String concatenation
log.Info(fmt.Sprintf("user %s logged in from %s", userID, clientIP))
```

### 2. Create Contextual Loggers

```go
// Good: Context at logger creation
requestLogger := log.With("request_id", reqID)
requestLogger.Info("starting")
requestLogger.Info("processing")
requestLogger.Info("complete")

// Avoid: Repeating context in each call
log.Info("starting", "request_id", reqID)
log.Info("processing", "request_id", reqID)
log.Info("complete", "request_id", reqID)
```

### 3. Use Appropriate Log Levels

```go
// Debug: Detailed diagnostic information
log.Debug("cache lookup", "key", cacheKey, "hit", true)

// Info: Normal operational messages
log.Info("server started", "port", 8080)

// Warn: Potentially harmful situations
log.Warn("high memory usage", "percent", 85)

// Error: Error events that might still allow the application to continue
log.Error("failed to send email", "error", err, "recipient", email)
```

### 4. Log Errors with Context

```go
if err := db.Query(sql); err != nil {
    log.Error("database query failed",
        "error", err,
        "query", sql,
        "database", dbName,
    )
    return err
}
```

### 5. Avoid Logging Sensitive Data

```go
// Good: Log user ID, not password
log.Info("authentication attempt", "user_id", userID)

// Bad: Don't log sensitive data
log.Info("login", "password", password) // Never do this!
```

## Migration from core/logger

If migrating from `core.NewLogger()`:

```go
// Old (core package)
import "github.com/kousha/gometa/core"

logger := core.NewLogger(core.LoggingConfig{
    Level: "info",
    Format: "json",
})

// New (internal/logger package)
import "github.com/kousha/gometa/internal/logger"

log := logger.New(logger.Config{
    Level: "info",
    Format: "json",
    Output: "stdout",
})
```

## Dependencies

- Standard library only
- `log/slog` (Go 1.21+)
- No external dependencies

## License

Part of GoMeta-HTTP project.

## Contributing

See main project CONTRIBUTING.md for guidelines.

---

**Package**: internal/logger
**Version**: 1.0.0
**Coverage**: 100%
**Test Count**: 25 unit tests + 6 integration tests
**Last Updated**: 2025-11-07

Part of Phase 1 Core Foundation Refactoring.
