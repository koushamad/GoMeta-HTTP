# GoMeta Errors Package

Comprehensive error handling system for GoMeta with structured errors, context enrichment, and recovery patterns.

## Overview

The GoMeta errors package provides:

- **Structured Errors**: Machine-readable error codes with human-readable messages
- **Context Enrichment**: Add contextual information as errors propagate
- **Error Chains**: Go 1.13+ compatible error wrapping with `Unwrap()`
- **Recovery Strategies**: Automatic error recovery with retry, fallback, and circuit breaker patterns
- **Severity Levels**: Error, Warning, Info classifications
- **Component Tracking**: Identify which component generated each error

## Context Enrichment

### Why Context Enrichment Matters

As errors propagate up the call stack, each layer can add relevant contextual information without losing the original error. This creates a rich diagnostic trail.

### Basic Context Enrichment

Use `WithContext()` to add arbitrary key-value pairs:

```go
err := errors.NewInternal("database query failed")
err = err.WithContext("query", "SELECT * FROM users")
err = err.WithContext("duration_ms", 5000)
err = err.WithContext("retry_count", 3)
```

### Typed Context Helpers

Use typed helpers for common context fields:

```go
err := errors.NewFileSystem("read", "/data/config.yaml", "permission denied").
    WithFile("/data/config.yaml").
    WithLine(42).
    WithOperation("loadConfig").
    WithModule("config-loader")
```

### Context Propagation Pattern

Each layer adds relevant context as the error bubbles up:

```go
// Layer 1: Database access
func queryUser(id int) (*User, error) {
    result, err := db.Query("SELECT * FROM users WHERE id = ?", id)
    if err != nil {
        return nil, errors.WrapDatabase(err, "query").
            WithContext("user_id", id).
            WithContext("table", "users")
    }
    return parseUser(result)
}

// Layer 2: Business logic  
func getUserProfile(id int) (*Profile, error) {
    user, err := queryUser(id)
    if err != nil {
        // Add business layer context
        return nil, fmt.Errorf("failed to get user profile: %w", err).
            WithContext("profile_id", id).
            WithOperation("getUserProfile")
    }
    return buildProfile(user)
}

// Layer 3: HTTP handler
func HandleGetProfile(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.Atoi(r.URL.Query().Get("id"))
    profile, err := getUserProfile(id)
    if err != nil {
        // Add HTTP layer context
        enrichedErr := err.WithRequest(r.Header.Get("X-Request-ID"))

        log.Error("profile request failed", "error", enrichedErr)
        http.Error(w, "Internal Server Error", 500)
        return
    }
    json.NewEncoder(w).Encode(profile)
}
```

### Fluent API (Method Chaining)

All context methods support chaining:

```go
err := errors.NewModuleError("parser", errors.PhaseInit, errors.ErrCodeModuleLoadFailed, "failed to initialize").
    WithCause(originalErr).
    WithDependencies([]string{"config", "logger"}).
    WithModuleContext("config_path", "/etc/gometa/parser.yaml").
    WithRecoverable(false)
```

### Context in Error Output

**Context values are automatically included in the `Error()` output** for better diagnostics:

```go
err := errors.NewModuleNotFound("parser").
    WithContext("attempt", 1).
    WithContext("search_path", "/usr/local/modules").
    WithContext("retry", true)

fmt.Println(err.Error())
// Output: ERR_MODULE_NOT_FOUND: module 'parser' not found [attempt=1, search_path=/usr/local/modules, retry=true]
```

This makes error logs immediately actionable with all relevant context visible:

```go
err := errors.NewInvalidConfig("database config").
    WithContext("file", "/etc/config.yaml").
    WithContext("line", 42).
    WithCause(parseError)

log.Error(err.Error())
// Output: ERR_INVALID_CONFIG: database config [file=/etc/config.yaml, line=42] (cause: syntax error at line 42)
```

## Examples

### Module Initialization with Context

```go
func (m *ParserModule) Init(ctx *core.Context) error {
    configPath := "/etc/gometa/parser.yaml"

    config, err := loadConfig(configPath)
    if err != nil {
        return errors.NewModuleInitError("parser", "failed to load configuration").
            WithCause(err).
            WithModuleContext("config_path", configPath).
            WithFile(configPath)
    }

    if err := validateConfig(config); err != nil {
        return errors.NewModuleError("parser", errors.PhaseValidation, 
            errors.ErrCodeValidationFailed, "invalid configuration").
            WithCause(err).
            WithModuleContext("config", config)
    }

    m.config = config
    return nil
}
```

## Error Recovery

### Retry Strategy

```go
result, err := errors.Retry(func() (interface{}, error) {
    return performDatabaseQuery()
}, errors.RetryOptions{
    MaxAttempts: 3,
    InitialDelay: 100 * time.Millisecond,
    Exponential: true,
})
```

### Fallback Strategy

```go
result := errors.HandleWithFallback(
    func() (Result, error) {
        return fetchFromPrimaryCache()
    },
    defaultValue,  // Fallback value
)
```

### Circuit Breaker

```go
cb := errors.NewCircuitBreaker(errors.CircuitBreakerOptions{
    FailureThreshold: 5,
    ResetTimeout: 30 * time.Second,
})

result, err := cb.Execute(func() (interface{}, error) {
    return callExternalService()
})
```

## Testing

```bash
go test ./errors/ -v
go test ./errors/ -race
```
