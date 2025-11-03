---
title: "GoMeta Error Handling Package"
type: "Guide"
description: "Comprehensive structured error handling system with type-safe error types, context preservation, wrapping, categorization, and recovery patterns"
status: "published"
phase: "1"
priority: "P1"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "error-handling"
  - "errors"
  - "recovery"
  - "core-system"
  - "best-practices"
  - "phase-1"
audience:
  - "developers"
  - "module-authors"
complexity: "intermediate"
dependencies:
  - "core/module.go"
related_documents:
  - "docs/ERROR_RECOVERY_GUIDE.md"
  - "VALIDATION.md"
  - "LOGGING.md"
---

# GoMeta Error Handling Package

A comprehensive and structured error handling system for the GoMeta framework providing type-safe error types, error wrapping with context preservation, and graceful error recovery patterns.

## Table of Contents

- [Overview](#overview)
- [Error Types](#error-types)
- [Creating Errors](#creating-errors)
- [Error Wrapping](#error-wrapping)
- [Error Context](#error-context)
- [Error Categorization](#error-categorization)
- [Utilities](#utilities)
- [Recovery Patterns](#recovery-patterns)
- [Examples](#examples)
- [Best Practices](#best-practices)

## Overview

The `errors` package provides:

- **Structured error types** for GoMeta-specific failures
- **Error wrapping** to preserve error chains using Go 1.13+ error wrapping
- **Contextual information** attached to errors for better debugging
- **Error categorization** to guide recovery decisions
- **Recovery patterns** for graceful error handling

All errors implement the standard Go `error` interface and support the Go 1.13+ error wrapping protocol (`errors.Is`, `errors.Unwrap`, etc.).

## Error Types

### Available Error Types

The package defines the following error codes:

| Error Code | Meaning | Category | Recoverable |
|-----------|---------|----------|------------|
| `ErrCodeInvalidConfig` | Configuration file or format error | Configuration | No |
| `ErrCodeModuleNotFound` | Required module not found | Operational | Yes |
| `ErrCodeModuleLoadFailed` | Module failed to initialize | Operational | No |
| `ErrCodeNotFound` | Resource not found | Operational | Yes |
| `ErrCodeInvalidInput` | Invalid input data | Logical | No |
| `ErrCodeInternal` | Internal framework error | Internal | No |
| `ErrCodeDatabase` | Database operation error | External | Yes |
| `ErrCodeFileSystem` | File I/O error | Operational | Yes |
| `ErrCodeUnauthorized` | Authorization failure | Logical | No |
| `ErrCodeDependencyFailed` | Dependency resolution error | Operational | Yes |
| `ErrCodeCircularDep` | Circular dependency detected | Logical | No |
| `ErrCodeValidationFailed` | Validation error | Logical | No |

### Error Categories

Errors are categorized to guide handling decisions:

- **Operational**: Transient errors that might succeed on retry
- **Configuration**: Errors in configuration that must be fixed manually
- **Logical**: Application logic errors that indicate a bug
- **External**: Errors from external systems or dependencies
- **Internal**: Framework internal errors

### Recovery Suggestions

Each error has a recovery suggestion:

- **FailFast**: Error is not recoverable; fail immediately
- **Retry**: Error might be temporary; safe to retry
- **Fallback**: Error allows graceful degradation or fallback
- **Log**: Error should be logged but doesn't stop execution

## Creating Errors

### Basic Error Creation

```go
// Invalid configuration error
err := errors.NewInvalidConfig("database config file missing")

// Module not found error
err := errors.NewModuleNotFound("parser")

// Not found error
err := errors.NewNotFound("User", "user-123")

// Database error
err := errors.NewDatabase("query", "connection timeout")

// File system error
err := errors.NewFileSystem("read", "/config/app.yaml", "permission denied")
```

### Error Creation with Messages

All error constructors support formatted messages:

```go
err := errors.NewInvalidInput("email", "email format invalid")
err := errors.NewValidationFailed("user", "age must be >= 18")
err := errors.NewCircularDependency([]string{"moduleA", "moduleB", "moduleA"})
```

## Error Wrapping

### Wrapping Errors

Wrap errors to preserve the error chain:

```go
originalErr := ioutil.ReadFile("/config.yaml")
if err != nil {
    wrappedErr := errors.WrapInvalidConfig(err, "failed to parse configuration")
    return wrappedErr
}
```

Wrapped errors can be unwrapped using standard Go functions:

```go
err := errors.WrapInvalidConfig(originalErr, "message")

// Using errors.Unwrap
cause := errors.Unwrap(err)

// Using errors.Is
if errors.Is(err, &errors.Error{}) {
    // Handle GoMeta error
}
```

### Error Chain Example

```go
// Layer 1: Low-level file I/O error
layer1Err := fmt.Errorf("permission denied")

// Layer 2: File system wrapper
layer2Err := errors.WrapFileSystem(layer1Err, "read", "/path/file.txt")

// Layer 3: Module loading wrapper
layer3Err := errors.WrapModuleLoadFailed(layer2Err, "database")

// The error chain can be navigated using Unwrap
chain := errors.ChainString(layer3Err)
// Output:
// ERR_MODULE_LOAD_FAILED: failed to load module 'database'
//   <- caused by: ERR_FILE_SYSTEM: file system error during read on /path/file.txt
//   <- caused by: permission denied
```

## Error Context

### Adding Context

Attach contextual information to errors:

```go
err := errors.NewModuleNotFound("parser")
err = errors.EnrichContext(err, "module_dir", "/usr/lib/gometa/modules")
err = errors.EnrichContext(err, "attempt", 1)
```

Or add context during creation:

```go
err := errors.NewInvalidConfigWithContext(
    originalErr,
    "failed to parse configuration",
    map[string]interface{}{
        "file": "/etc/gometa/config.yaml",
        "line": 42,
        "column": 5,
    },
)
```

### Extracting Context

```go
err := errors.NewFileSystem("write", "/var/log/app.log", "disk full")

// Get all context
ctx := errors.GetContext(err)
fmt.Println(ctx["file_path"])  // "/var/log/app.log"
fmt.Println(ctx["operation"])  // "write"

// Get specific value
filePath := errors.GetContextValue(err, "file_path")
```

## Error Categorization

### Checking Error Type

```go
err := errors.NewModuleNotFound("parser")

// Check by error code
if errors.IsType(err, errors.ErrCodeModuleNotFound) {
    // Handle module not found
}

// Check by category
if errors.IsCategory(err, errors.CategoryOperational) {
    // Handle operational error
}

// Check if recoverable
if errors.IsRecoverable(err) {
    // Can attempt recovery
}

// Get recovery suggestion
suggestion := errors.GetRecoverySuggestion(err)
// Returns: SuggestionFallback
```

### Matching Multiple Error Types

```go
if errors.MatchError(err,
    errors.ErrCodeModuleNotFound,
    errors.ErrCodeNotFound,
) {
    // Error is one of the expected types
}
```

## Utilities

### Error Code Extraction

```go
err := errors.NewInvalidConfig("test")
code := errors.Code(err)  // ErrCodeInvalidConfig

// From wrapped error
wrapped := errors.WrapInvalidConfig(err, "additional message")
code := errors.Code(wrapped)  // Still ErrCodeInvalidConfig
```

### Error Chain String

Generate a readable string representation of the full error chain:

```go
err := errors.WrapModuleLoadFailed(
    errors.WrapFileSystem(originalErr, "read", "/file"),
    "parser",
)

chain := errors.ChainString(err)
// Output:
// ERR_MODULE_LOAD_FAILED: failed to load module 'parser'
//   <- caused by: ERR_FILE_SYSTEM: file system error during read on /file
//   <- caused by: <original error>
```

## Recovery Patterns

### Try Recover with Fallback

Gracefully handle recoverable errors with a fallback value:

```go
logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

err := errors.NewModuleNotFound("optional-plugin")
fallback := defaultPlugin()

result, recErr := errors.TryRecover(err, fallback, logger)
if recErr != nil {
    // Non-recoverable error, must handle it
    return recErr
}

// Use fallback or result
plugin := result.(Plugin)
```

### Continue on Recoverable

Continue execution if error is recoverable; propagate if not:

```go
err := errors.ContinueOnRecoverable(err, logger)
if err != nil {
    // Non-recoverable error encountered
    return err
}
// Recoverable error was logged; continue execution
```

### Fail on Non-Recoverable

Inverse logic: return error only if non-recoverable:

```go
err := errors.FailOnNonRecoverable(err, logger)
if err != nil {
    // Non-recoverable error; propagate it
    return err
}
// Recoverable error was ignored; continue
```

### Error Handlers

Register custom handlers for specific error types:

```go
recovery := errors.NewRecovery(logger)

// Register handler for module not found
recovery.Register(errors.ErrCodeModuleNotFound, func(err error) error {
    logger.Info("Using default module as fallback")
    return nil  // Handled successfully
})

// Handle error
handled := recovery.Handle(errors.NewModuleNotFound("parser"))
if handled != nil {
    // Error was not handled by any registered handler
    return handled
}
```

## Examples

### Example 1: Configuration Loading

```go
func loadConfig(filePath string) error {
    data, err := ioutil.ReadFile(filePath)
    if err != nil {
        return errors.WrapFileSystem(err, "read", filePath)
    }

    cfg := &Config{}
    if err := yaml.Unmarshal(data, cfg); err != nil {
        return errors.NewInvalidConfigWithContext(err,
            "failed to parse configuration",
            map[string]interface{}{
                "file": filePath,
            },
        )
    }

    return nil
}

// Usage
if err := loadConfig("/etc/gometa/config.yaml"); err != nil {
    if errors.IsType(err, errors.ErrCodeInvalidConfig) {
        log.Fatal("Configuration error:", err.Error())
    }
    if errors.IsCategory(err, errors.CategoryOperational) {
        // Might be recoverable
        log.Warn("Retrying with backup config")
    }
}
```

### Example 2: Module Loading with Fallback

```go
func loadModule(name string) (Module, error) {
    mod, err := registry.Load(name)
    if err != nil {
        // Try recovery
        result, recErr := errors.TryRecover(err, nil, logger)
        if recErr != nil {
            return nil, fmt.Errorf("failed to load module %s: %w", name, err)
        }
        // Use fallback
        return result.(Module), nil
    }
    return mod, nil
}
```

### Example 3: Database Operation with Retry Logic

```go
func queryDatabase(ctx context.Context, query string) ([]Row, error) {
    result, err := db.Query(ctx, query)
    if err != nil {
        if errors.IsRecoverable(err) {
            // Can retry
            for attempt := 1; attempt <= maxRetries; attempt++ {
                time.Sleep(time.Duration(attempt) * 100 * time.Millisecond)
                result, err = db.Query(ctx, query)
                if err == nil {
                    break
                }
            }
        }
        if err != nil {
            return nil, errors.WrapDatabase(err, "query")
        }
    }
    return result, nil
}
```

### Example 4: Structured Error Logging

```go
func handleError(err error, logger *slog.Logger, operation string) {
    logger.Error("operation failed",
        slog.String("operation", operation),
        slog.String("error", err.Error()),
        slog.String("error_code", string(errors.Code(err))),
        slog.String("category", string(errors.Category(err))),
        slog.Bool("recoverable", errors.IsRecoverable(err)),
        slog.Any("context", errors.GetContext(err)),
    )
}
```

## Best Practices

1. **Use Specific Error Types**: Don't use generic `fmt.Errorf()` for GoMeta errors; use structured error types.

   ```go
   // Good
   return errors.NewModuleNotFound("parser")

   // Avoid
   return fmt.Errorf("module parser not found")
   ```

2. **Preserve Error Chains**: Always wrap errors using `fmt.Errorf("%w", err)` or the wrap functions.

   ```go
   // Good
   return errors.WrapInvalidConfig(err, "failed to parse")

   // Avoid
   return fmt.Errorf("parsing failed: %v", err)  // Loses error chain
   ```

3. **Add Context at Boundaries**: Enrich errors with context as they pass through module boundaries.

   ```go
   err := errors.NewModuleNotFound("parser")
   err = errors.EnrichContext(err, "requester", "app")
   err = errors.EnrichContext(err, "module_dir", "/usr/lib/gometa")
   return err
   ```

4. **Log with Full Context**: Include error code, category, and context when logging.

   ```go
   logger.Error("operation failed",
       slog.String("error_code", string(errors.Code(err))),
       slog.Any("context", errors.GetContext(err)),
   )
   ```

5. **Check Recoverability Before Attempting Recovery**: Use `errors.IsRecoverable()` to guide recovery decisions.

   ```go
   if !errors.IsRecoverable(err) {
       return fmt.Errorf("non-recoverable error: %w", err)
   }
   // Attempt recovery
   ```

6. **Document Error Paths**: Document which errors your functions can return.

   ```go
   // LoadModule loads a module by name.
   // Returns ErrCodeModuleNotFound if the module is not found (recoverable).
   // Returns ErrCodeModuleLoadFailed if the module fails to initialize (non-recoverable).
   func LoadModule(name string) (Module, error)
   ```

7. **Test Error Cases**: Write tests for error paths, not just the happy path.

   ```go
   func TestLoadModuleNotFound(t *testing.T) {
       _, err := LoadModule("nonexistent")
       if !errors.IsType(err, errors.ErrCodeModuleNotFound) {
           t.Errorf("expected module not found error")
       }
   }
   ```

## Integration with Structured Logging

The errors package integrates seamlessly with Go's `log/slog` structured logging:

```go
logger.Error("critical error",
    slog.String("error", err.Error()),
    slog.String("error_code", string(errors.Code(err))),
    slog.String("category", string(errors.Category(err))),
    slog.String("error_chain", errors.ChainString(err)),
    slog.Any("context", errors.GetContext(err)),
)
```

## Performance Considerations

- Errors are allocated infrequently (non-hot path)
- Error wrapping uses native Go 1.13+ error protocol (minimal overhead)
- Context maps are copied on creation (safe against external modifications)
- Error chain navigation is O(n) where n is the chain depth

## References

- [Go Error Handling Blog Post](https://go.dev/blog/go1.13-errors)
- [Standard Library errors Package](https://pkg.go.dev/errors)
- [Dave Cheney's Error Handling](https://dave.cheney.net/2016/04/27/dont-just-check-errors-handle-them-gracefully)
