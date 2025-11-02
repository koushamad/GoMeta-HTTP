---
title: "GoMeta Structured Logging with slog"
type: "Guide"
description: "Comprehensive guide to GoMeta's structured logging system using Go's standard library log/slog with configuration, best practices, and performance optimization"
status: "published"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "logging"
  - "slog"
  - "structured-logging"
  - "observability"
  - "debugging"
  - "core-system"
audience:
  - "developers"
  - "module-authors"
complexity: "intermediate"
dependencies:
  - "core/logger.go"
  - "core/config.go"
related_documents:
  - "VALIDATION.md"
  - "core/TRANSACTION_EXAMPLES.md"
---

# Structured Logging with slog

This document provides comprehensive guidance on GoMeta's structured logging system using Go's standard library `log/slog`.

## Overview

GoMeta uses Go 1.21+ standard library `log/slog` for all logging. This provides:
- **Structured logging** with key-value fields
- **Multiple log levels** (Debug, Info, Warn, Error)
- **Multiple output formats** (Text, JSON)
- **Zero-allocation performance**
- **Configuration via YAML**

## Quick Start

### Basic Usage

```go
// In your module initialization
func (m *YourModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("module initialized",
		slog.String("module", "your-module"))
	return nil
}

// Logging with contextual fields
ctx.Logger.Info("parsing file",
	slog.String("file", filename),
	slog.Int("line", lineNum),
	slog.String("module", "parser"))

// Error logging
ctx.Logger.Error("operation failed",
	slog.String("operation", "parse"),
	slog.Any("error", err))

// Debug logging
ctx.Logger.Debug("computed value",
	slog.String("variable", "x"),
	slog.Int("value", 42))
```

### Configuration

Add to your `gometa.yaml`:

```yaml
logging:
  level: "info"    # debug, info, warn, error
  format: "json"   # text, json
  output: "stdout" # stdout, stderr
```

Environment variable override:

```bash
export GOMETA_LOGGING_LEVEL=debug
export GOMETA_LOGGING_FORMAT=json
export GOMETA_LOGGING_OUTPUT=stderr
```

## API Reference

### NewLogger(config LoggingConfig) *slog.Logger

Creates a new slog.Logger with the specified configuration.

**Parameters:**
- `config.Level` (string): Log level - "debug", "info", "warn", "error"
- `config.Format` (string): Output format - "text" or "json"
- `config.Output` (string): Output stream - "stdout" or "stderr"

**Returns:** *slog.Logger - configured logger instance

**Example:**
```go
logger := core.NewLogger(core.LoggingConfig{
	Level:  "debug",
	Format: "json",
	Output: "stderr",
})
```

### WithModule(logger *slog.Logger, moduleName string) *slog.Logger

Creates a logger with module context using slog.WithGroup for consistent module-related field grouping.

**Parameters:**
- `logger` (*slog.Logger): Base logger instance
- `moduleName` (string): Name of the module

**Returns:** *slog.Logger - logger with module context

**Example:**
```go
moduleLogger := core.WithModule(ctx.Logger, "parser")
moduleLogger.Info("parsing file", slog.String("file", "user.go"))
// Output: ... module.name=parser msg="parsing file" file=user.go
```

### WithFields(logger *slog.Logger, fields ...any) *slog.Logger

Creates a logger with additional contextual fields attached to all subsequent log messages.

**Parameters:**
- `logger` (*slog.Logger): Base logger instance
- `fields` (...any): Variable number of slog field values

**Returns:** *slog.Logger - logger with additional context

**Example:**
```go
contextLogger := core.WithFields(logger,
	slog.String("request_id", "abc123"),
	slog.String("user_id", "user456"),
)
contextLogger.Info("processing request")
// Output: ... request_id=abc123 user_id=user456 msg="processing request"
```

### parseLogLevel(level string) slog.Level

Converts string log level to slog.Level. Defaults to info if invalid.

**Parameters:**
- `level` (string): Log level string

**Returns:** slog.Level

**Example:**
```go
lvl := core.parseLogLevel("warn")  // returns slog.LevelWarn
```

## Log Levels Explained

### Debug
Detailed diagnostic information. Only output when explicitly enabled.

```go
ctx.Logger.Debug("detailed info",
	slog.String("field", "value"))
```

**When to use:**
- Complex variable states
- Processing details
- Function entry/exit
- Only output during development/troubleshooting

### Info
General informational messages about normal operation.

```go
ctx.Logger.Info("operation started",
	slog.String("operation", "parse"))
```

**When to use:**
- Module initialization
- Major processing steps
- Configuration loaded
- Normal operational events

### Warn
Warning messages about potentially problematic situations.

```go
ctx.Logger.Error("operation recovered",
	slog.String("operation", "parse"),
	slog.String("recovery_action", "using_defaults"))
```

**When to use:**
- Deprecated feature usage
- Performance concerns
- Recoverable errors
- Unusual but handled situations

### Error
Error messages about failure conditions.

```go
ctx.Logger.Error("operation failed",
	slog.String("operation", "parse"),
	slog.Any("error", err))
```

**When to use:**
- Operation failures
- Unexpected conditions
- Exceptions caught
- Recoverable failures

## Output Formats

### Text Format (Development)

Human-readable console output:

```
time=2025-10-29T14:24:43.633+01:00 level=INFO msg="Initializing modules"
time=2025-10-29T14:24:43.633+01:00 level=INFO msg="Initializing module" module=parser
time=2025-10-29T14:24:43.633+01:00 level=INFO msg="Parsing file" file=model.go module=parser
```

**Use when:**
- Developing locally
- Debugging issues
- Manual observation
- Human consumption

### JSON Format (Production)

Machine-parsable structured logs:

```json
{"time":"2025-10-29T14:24:43.628836+01:00","level":"INFO","msg":"Initializing modules"}
{"time":"2025-10-29T14:24:43.629+01:00","level":"INFO","msg":"Initializing module","module":"parser"}
{"time":"2025-10-29T14:24:43.630+01:00","level":"INFO","msg":"Parsing file","file":"model.go","module":"parser"}
```

**Use when:**
- Production deployment
- Log aggregation (ELK, Datadog, etc.)
- Automated log processing
- Machine consumption

## Contextual Fields

Use slog field functions to add structured context:

### String Fields

```go
ctx.Logger.Info("message",
	slog.String("key", "value"))
```

### Integer Fields

```go
ctx.Logger.Info("message",
	slog.Int("count", 42),
	slog.Int64("size", 1024))
```

### Other Types

```go
// Booleans
slog.Bool("enabled", true)

// Floats
slog.Float64("ratio", 0.95)

// Duration
slog.Duration("elapsed", 500*time.Millisecond)

// Generic values
slog.Any("error", err)
slog.Any("data", struct{...})
```

## Best Practices

### 1. Include Relevant Context

Good:
```go
ctx.Logger.Info("parsing file",
	slog.String("file", filename),
	slog.Int("size", fileSize))
```

Bad:
```go
ctx.Logger.Info("parsing file")
```

### 2. Use Consistent Field Names

Establish conventions across your team:
```go
// Consistent across all modules
ctx.Logger.Info("msg",
	slog.String("module", m.Name()),
	slog.String("operation", "parse"),
	slog.String("file", filename))
```

### 3. Log Errors with Context

```go
ctx.Logger.Error("parse failed",
	slog.String("file", filename),
	slog.Any("error", err),
	slog.String("recovery", "using_defaults"))
```

### 4. Performance: Check Before Expensive Operations

For expensive debug operations, check if debug is enabled:

```go
if ctx.Logger.Enabled(context.Background(), slog.LevelDebug) {
	ctx.Logger.Debug("computed state",
		slog.Any("state", expensiveComputation()))
}
```

### 5. Use Appropriate Log Levels

```go
// Not too verbose
ctx.Logger.Debug("evaluating condition x > 5")  // Too detailed

// Better debug
ctx.Logger.Debug("unexpected input",
	slog.String("expected", "int"),
	slog.String("got", fmt.Sprintf("%T", value)))
```

## Migration from Old Logging

### Before (log.Logger)

```go
ctx.Logger.Println("Parsing models...")
ctx.Logger.Printf("Processing model: %s", name)
```

### After (slog)

```go
ctx.Logger.Info("Parsing models")
ctx.Logger.Info("Processing model", slog.String("model", name))
```

### Common Patterns

| Old | New |
|-----|-----|
| `Println("msg")` | `Info("msg")` |
| `Printf("msg %s", val)` | `Info("msg", slog.String("key", val))` |
| `Fatal("msg")` | `Error("msg")` + exit (if needed) |
| `Fatalf("msg %s", val)` | `Error("msg", slog.String("key", val))` + exit |

## Configuration Examples

### Development Config

```yaml
logging:
  level: "debug"
  format: "text"
```

Output:
```
time=2025-10-29T14:24:43.633+01:00 level=DEBUG msg="field value" name=test
```

### Production Config

```yaml
logging:
  level: "info"
  format: "json"
```

Output:
```json
{"time":"2025-10-29T14:24:43.633+01:00","level":"INFO","msg":"field value","name":"test"}
```

### Verbose Production Config

```yaml
logging:
  level: "debug"
  format: "json"
```

Output:
```json
{"time":"2025-10-29T14:24:43.633+01:00","level":"DEBUG","msg":"detailed information","var1":"val1","var2":"val2"}
```

## Testing with Logs

### NewTestLogger(buf *bytes.Buffer, level, format string) *slog.Logger

Creates a logger for testing that writes to a buffer, allowing tests to capture and verify log output.

**Example:**
```go
func TestLogging(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := core.NewTestLogger(buf, "info", "text")

	logger.Info("test message", slog.String("key", "value"))

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Error("Expected log message not found")
	}
}
```

### Capturing JSON Log Output

```go
func TestJSONLogging(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := core.NewTestLogger(buf, "info", "json")

	logger.Info("test message", slog.String("key", "value"))

	var entry map[string]interface{}
	json.Unmarshal(buf.Bytes(), &entry)

	if entry["msg"] != "test message" {
		t.Errorf("Expected msg='test message', got %v", entry["msg"])
	}
}
```

### Disabling Logs in Tests

Set log level to error to suppress info/debug logs:

```go
ctx := createTestContext(LoggingConfig{
	Level:  "error",
	Format: "text",
	Output: "stdout",
})
```

## Performance Considerations

### Zero-Allocation Logging

slog is designed for zero-allocation in the common case:

```go
// This is zero-allocation if level is below Error
ctx.Logger.Debug("debug info", slog.String("key", "value"))

// Allocates only if field evaluation is needed
ctx.Logger.Debug("debug info", slog.Any("data", computeData()))
```

### Benchmarks

From test suite:

```
BenchmarkParseLogLevel       ~100ns per operation
BenchmarkNewLoggerText       ~5μs per operation
BenchmarkNewLoggerJSON       ~5μs per operation
BenchmarkLogInfoWithFields   ~2-3μs per operation
```

## Advanced: Custom Log Handlers

To create a custom handler (e.g., for file output):

```go
import (
	"log/slog"
	"os"
)

// Custom file handler
f, err := os.Create("app.log")
handler := slog.NewJSONHandler(f, &slog.HandlerOptions{
	Level: slog.LevelInfo,
})
logger := slog.New(handler)
```

## Troubleshooting

### Logs Not Appearing

1. Check log level matches configured threshold
2. Verify format is set correctly in config
3. Ensure logger is properly created with NewLogger()

### Performance Issues with High-Volume Logging

1. Increase log level threshold
2. Avoid expensive operations in debug logs
3. Use `Enabled()` check before computing expensive values

### Incorrect Field Values

1. Ensure slog field types match actual data
2. Use slog.Any() for complex types
3. Pre-convert to string if needed

## References

- [Go slog Package](https://pkg.go.dev/log/slog)
- [GoMeta Configuration System](CONFIG.md)
- [GoMeta Module System](MODULES.md)

## Changelog

### v1.1 (2025-10-29)

- Added `output` configuration field for stdout/stderr selection
- Implemented `WithModule` helper for module-scoped logging
- Implemented `WithFields` helper for contextual field addition
- Added `NewTestLogger` utility for test output capture
- Expanded test suite to 92.5% coverage
- Added comprehensive benchmarks for performance verification
- Updated main.go to use structured logging throughout
- Created detailed logging style guide

### v1.0 (2025-10-29)

- Initial implementation of structured logging with slog
- Support for text and JSON output formats
- Configuration via logging.level and logging.format
- Full integration with GoMeta core runtime
- Comprehensive test suite
- 74.7% code coverage for core package
