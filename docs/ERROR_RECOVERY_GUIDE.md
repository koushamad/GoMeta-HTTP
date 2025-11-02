---
title: "GoMeta Error Recovery Strategies"
type: "Guide"
description: "Comprehensive error recovery guide covering RetryStrategy, FallbackStrategy, and CircuitBreaker patterns for handling transient failures and preventing cascades"
status: "published"
phase: "1"
priority: "P1"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "error-handling"
  - "recovery"
  - "retry"
  - "fallback"
  - "circuit-breaker"
  - "resilience"
  - "phase-1"
audience:
  - "developers"
  - "module-authors"
complexity: "intermediate"
dependencies:
  - "errors/README.md"
  - "core/module.go"
related_documents:
  - "VALIDATION.md"
  - "LOGGING.md"
  - "docs/PIPELINE_STAGES.md"
---

# Error Recovery Strategies Guide

## Overview

GoMeta provides three powerful error recovery strategies for handling different failure scenarios:

1. **RetryStrategy** - Automatic retry with exponential backoff for transient failures
2. **FallbackStrategy** - Graceful degradation with fallback values
3. **CircuitBreaker** - Prevents cascading failures across services

All strategies implement the `RecoveryStrategy` interface for easy composition and testing.

---

## RetryStrategy: Handling Transient Failures

Use RetryStrategy when operations may fail temporarily but are likely to succeed on retry.

### Basic Usage

```go
package main

import (
    "github.com/kousha/gometa/errors"
    "log/slog"
)

func main() {
    logger := slog.Default()

    // Create a retry strategy with default settings
    strategy := errors.NewRetryStrategy()

    // Attempt an operation with automatic retry
    err := strategy.Recover(func() error {
        return fetchDataFromDatabase()
    })

    if err != nil {
        logger.Error("Operation failed after all retries", "error", err)
    }
}
```

### Configuration Options

```go
// Customize retry behavior
strategy := errors.NewRetryStrategy(
    errors.WithMaxAttempts(5),              // Try up to 5 times (default: 3)
    errors.WithInitialBackoff(500*time.Millisecond), // Start with 500ms wait
    errors.WithMaxBackoff(1*time.Minute),   // Cap backoff at 1 minute
    errors.WithBackoffMultiplier(2.0),      // Double backoff each time
    errors.WithJitter(true),                // Add randomness to prevent thundering herd
    errors.WithLogger(logger),              // Log retry attempts
)

// Or customize which errors are retryable
strategy := errors.NewRetryStrategy(
    errors.WithRetryableChecker(func(err error) bool {
        // Only retry database and file system errors
        return errors.IsType(err, errors.ErrCodeDatabase, errors.ErrCodeFileSystem)
    }),
)
```

### Default Configuration

| Parameter | Default Value |
|-----------|---------------|
| MaxAttempts | 3 |
| InitialBackoff | 100ms |
| MaxBackoff | 30s |
| BackoffMultiplier | 2.0 |
| RetryableErrors | All recoverable errors |

### Backoff Algorithm

RetryStrategy implements exponential backoff to prevent overwhelming a failing service:

```
Attempt 1: Immediate (0ms wait)
Attempt 2: 100ms * 1 = 100ms wait
Attempt 3: 100ms * 2 = 200ms wait
Attempt 4: 100ms * 3 = 300ms wait (but capped at MaxBackoff)
...
```

### Use Cases

- Database query timeouts
- Network request failures
- File I/O errors
- Service temporarily unavailable (5xx errors)

### Example: Database Query with Retry

```go
// Retry a database query that may timeout
strategy := errors.NewRetryStrategy(
    errors.WithMaxAttempts(3),
    errors.WithInitialBackoff(100 * time.Millisecond),
)

var result string
err := strategy.Recover(func() error {
    queryErr := db.QueryRow(
        "SELECT name FROM users WHERE id = ?",
        userID,
    ).Scan(&result)

    return queryErr
})

if err != nil {
    logger.Error("Failed to fetch user after retries", "user_id", userID)
    return err
}

logger.Info("User fetched successfully", "name", result)
```

---

## FallbackStrategy: Graceful Degradation

Use FallbackStrategy when operations can degrade gracefully by using fallback values.

### Basic Usage

```go
// Create a fallback strategy with a default value
strategy := errors.NewFallbackStrategy("default_value")

result, err := getValueOrDefault(strategy)
if err != nil {
    logger.Error("Could not recover from failure", "error", err)
}
```

### Configuration Options

```go
// Combine retry and fallback for maximum resilience
retryStrategy := errors.NewRetryStrategy(errors.WithMaxAttempts(2))

strategy := errors.NewFallbackStrategy(
    "default_cached_data",
    errors.WithRetryFirst(retryStrategy),    // Try retry first
    errors.WithFallbackCallback(func(err error) error {
        // Log the fallback usage
        logger.Warn("Using fallback value", "error", err)
        return nil  // Returning nil means fallback succeeded
    }),
    errors.WithFallbackLogger(logger),       // Log fallback decisions
)
```

### Use Cases

- Cache with fallback to default values
- Feature flags with safe defaults
- Service calls with cached responses
- Missing optional configuration

### Example: Cache with Fallback

```go
// Try to fetch from cache, fall back to empty list
cacheStrategy := errors.NewFallbackStrategy(
    []string{},  // Empty list as fallback
    errors.WithFallbackCallback(func(err error) error {
        logger.Warn("Cache miss, using empty results", "error", err)
        return nil
    }),
)

var cachedItems []string
cacheStrategy.Recover(func() error {
    items, err := cache.Get("items:all")
    if err != nil {
        return errors.NewNotFound("cache", "items:all")
    }
    cachedItems = items
    return nil
})

// cachedItems is now either the cached value or empty list
```

### Example: Feature Flag with Fallback

```go
// Try to load feature flag, fall back to disabled
strategy := errors.NewFallbackStrategy(false)

featureEnabled := false
strategy.Recover(func() error {
    enabled, err := featureFlags.IsEnabled("new_ui")
    if err != nil {
        return err
    }
    featureEnabled = enabled
    return nil
})

if featureEnabled {
    // Use new UI
} else {
    // Use legacy UI (fallback)
}
```

---

## CircuitBreaker: Preventing Cascading Failures

Use CircuitBreaker when calling external services that may be down, to prevent overwhelming them with requests.

### Basic Usage

```go
// Create a circuit breaker for a downstream service
breaker := errors.NewCircuitBreaker("payment-service")

err := breaker.Recover(func() error {
    return callPaymentService()
})

if errors.IsType(err, errors.ErrCodeCircuitOpen) {
    logger.Warn("Payment service is currently unavailable")
    return handleUnavailableService()
}

if err != nil {
    return err
}

logger.Info("Payment processed successfully")
```

### Configuration Options

```go
breaker := errors.NewCircuitBreaker(
    "api-gateway",
    errors.WithCBFailureThreshold(5),        // Open after 5 failures
    errors.WithCBResetTimeout(1 * time.Minute), // Try to recover after 1 minute
    errors.WithCBHalfOpenMaxCalls(3),        // Allow 3 test calls in half-open
    errors.WithCBLogger(logger),             // Log state transitions
)
```

### Default Configuration

| Parameter | Default Value |
|-----------|---------------|
| FailureThreshold | 5 consecutive failures |
| ResetTimeout | 1 minute |
| HalfOpenMaxCalls | 3 test calls |

### State Machine

The circuit breaker follows this state machine:

```
   ┌─────────────────────────────────────────┐
   │                                         │
   │         CLOSED (Normal)                 │
   │    Requests pass through normally       │
   │    Track consecutive failures           │
   │                                         │
   └──────────────────┬──────────────────────┘
                      │
                      │ Failures ≥ Threshold
                      ▼
   ┌─────────────────────────────────────────┐
   │                                         │
   │          OPEN (Failing)                 │
   │    Reject all requests immediately      │
   │    Wait for ResetTimeout                │
   │                                         │
   └──────────────────┬──────────────────────┘
                      │
                      │ ResetTimeout elapsed
                      ▼
   ┌─────────────────────────────────────────┐
   │                                         │
   │       HALF-OPEN (Testing)               │
   │    Allow limited test requests          │
   │    Up to HalfOpenMaxCalls                │
   │                                         │
   └──────────────────┬──────────────────────┘
         ┌────────────┴──────────────┐
         │                           │
    Success ×               Failure
    HalfOpenMaxCalls        (reopen)
         │                           │
         ▼                           ▼
     CLOSED                       OPEN
```

### Use Cases

- REST API calls to external services
- Database connection pools
- Third-party service integrations
- Message queue producers

### Example: HTTP Service Call

```go
// Circuit breaker for calling external API
breaker := errors.NewCircuitBreaker(
    "weather-api",
    errors.WithCBFailureThreshold(3),
    errors.WithCBResetTimeout(30 * time.Second),
)

func GetWeather(city string) (string, error) {
    var weather string

    err := breaker.Recover(func() error {
        resp, err := http.Get(fmt.Sprintf("https://api.weather.com/current?city=%s", city))
        if err != nil {
            return errors.WrapDatabase(err, "fetch")  // Would trigger retries
        }
        defer resp.Body.Close()

        if resp.StatusCode != 200 {
            return errors.NewDatabase("fetch", "non-200 response")
        }

        body, _ := io.ReadAll(resp.Body)
        weather = string(body)
        return nil
    })

    if errors.IsType(err, errors.ErrCodeCircuitOpen) {
        // Circuit is open, use cached data
        return getCachedWeather(city)
    }

    if err != nil {
        return "", err
    }

    return weather, nil
}
```

### Example: Database Connection Pool

```go
// Circuit breaker to prevent overwhelming database
breaker := errors.NewCircuitBreaker(
    "main-db",
    errors.WithCBFailureThreshold(10),
    errors.WithCBResetTimeout(2 * time.Minute),
)

func QueryDatabase(query string, args ...interface{}) (*sql.Rows, error) {
    var rows *sql.Rows

    err := breaker.Recover(func() error {
        var err error
        rows, err = db.Query(query, args...)
        return err
    })

    if errors.IsType(err, errors.ErrCodeCircuitOpen) {
        // Database might be overloaded, use read-only replica
        return readReplicaDB.Query(query, args...)
    }

    return rows, err
}
```

### Monitoring

```go
// Monitor circuit breaker state
breaker := errors.NewCircuitBreaker("service")

stats := breaker.Stats()
if stats.State == string(errors.StateOpen) {
    logger.Warn("Circuit breaker is OPEN",
        "breaker", "service",
        "consecutive_failures", stats.ConsecutiveFailures,
        "last_failure", stats.LastFailureTime,
    )
}

// Manually reset if needed (rare)
if shouldManuallyReset {
    breaker.Reset()
    logger.Info("Circuit breaker manually reset")
}
```

---

## Composing Strategies

Strategies can be composed for powerful recovery patterns:

### Retry Then Fallback

```go
// Try retry first, then fall back if all retries fail
retryStrategy := errors.NewRetryStrategy(
    errors.WithMaxAttempts(3),
)

fallbackStrategy := errors.NewFallbackStrategy(
    "default_user",
    errors.WithRetryFirst(retryStrategy),
)

var user string
err := fallbackStrategy.Recover(func() error {
    // Try to fetch user
    return fetchUser()
})

// Either got user from DB, or got "default_user" fallback
```

### Multiple Circuit Breakers

```go
// Different breakers for different services
paymentBreaker := errors.NewCircuitBreaker("payments")
analyticsBreaker := errors.NewCircuitBreaker("analytics")

// Process payment with protection
err1 := paymentBreaker.Recover(func() error {
    return processPayment()
})

// Track analytics with fallback
err2 := analyticsBreaker.Recover(func() error {
    return trackEvent()
})

// Payment failure is critical, analytics failure is not
if err1 != nil {
    return err1  // Fail the request
}

if err2 != nil {
    logger.Warn("Analytics failed", "error", err2)
    // Continue anyway
}
```

### Nested Recovery

```go
// Combine strategies for maximum resilience
outerBreaker := errors.NewCircuitBreaker("api-gateway")
innerRetry := errors.NewRetryStrategy(
    errors.WithMaxAttempts(2),
)

err := outerBreaker.Recover(func() error {
    return innerRetry.Recover(func() error {
        return callDownstreamAPI()
    })
})

// Tries retry first (up to 2 times)
// If retry fails, circuit breaker protects against cascading failures
```

---

## Error Types and Recovery Suggestions

All GoMeta errors include recovery suggestions:

| Error Type | Recoverable | Suggestion | Strategy |
|------------|------------|-----------|----------|
| Database | Yes | Retry | Retry with backoff |
| FileSystem | Yes | Retry | Retry with backoff |
| ModuleNotFound | Yes | Fallback | Use fallback value |
| NotFound | Yes | Fallback | Use fallback value |
| InvalidConfig | No | Fail Fast | Don't retry |
| Internal | No | Fail Fast | Don't retry |
| InvalidInput | No | Fail Fast | Don't retry |

### Checking Recovery Eligibility

```go
if errors.IsRecoverable(err) {
    logger.Info("Error is recoverable", "recovery", errors.GetRecoverySuggestion(err))
    // Apply appropriate strategy
} else {
    logger.Error("Error is not recoverable, must fail", "error", err)
    // Propagate error
}
```

---

## Best Practices

### 1. Choose the Right Strategy

- **RetryStrategy**: Transient failures (network, timeouts)
- **FallbackStrategy**: Optional operations, graceful degradation
- **CircuitBreaker**: External service calls, preventing cascades

### 2. Configure Appropriate Timeouts

```go
// For critical operations, longer timeouts
strategy := errors.NewRetryStrategy(
    errors.WithMaxAttempts(5),
    errors.WithInitialBackoff(100 * time.Millisecond),
    errors.WithMaxBackoff(5 * time.Second),
)

// For non-critical operations, shorter timeouts
strategy := errors.NewRetryStrategy(
    errors.WithMaxAttempts(2),
    errors.WithInitialBackoff(50 * time.Millisecond),
    errors.WithMaxBackoff(500 * time.Millisecond),
)
```

### 3. Monitor Circuit Breaker State

```go
// Periodically check and log breaker health
ticker := time.NewTicker(5 * time.Minute)
defer ticker.Stop()

for range ticker.C {
    stats := breaker.Stats()
    logger.Info("Breaker health",
        "state", stats.State,
        "failures", stats.TotalFailures,
        "successes", stats.TotalSuccesses,
    )
}
```

### 4. Use Structured Logging

```go
// Always log recovery decisions
strategy := errors.NewRetryStrategy(
    errors.WithLogger(logger),
)

fallback := errors.NewFallbackStrategy(
    defaultValue,
    errors.WithFallbackLogger(logger),
)
```

### 5. Test Recovery Paths

```go
// Test successful recovery
err := strategy.Recover(func() error {
    return nil  // Success
})
if err != nil {
    t.Fatalf("unexpected error: %v", err)
}

// Test failure exhaustion
callCount := 0
err = strategy.Recover(func() error {
    callCount++
    return errors.NewDatabase("q", "failed")
})
if err == nil {
    t.Fatalf("expected error after exhausting retries")
}
```

### 6. Understand Backoff Impact

```go
// Calculate total wait time for worst-case scenario
// MaxAttempts=3, InitialBackoff=100ms, Multiplier=2.0
// Total wait: 0ms + 100ms + 200ms = 300ms

strategy := errors.NewRetryStrategy(
    errors.WithMaxAttempts(3),
    errors.WithInitialBackoff(100 * time.Millisecond),
    errors.WithBackoffMultiplier(2.0),
)
```

---

## Troubleshooting

### Circuit Breaker Stays Open

**Problem**: Circuit breaker opens and never closes

**Solution**:
- Check if the underlying service is actually recovering
- Increase ResetTimeout if service needs more time to recover
- Check logs for failure reasons

```go
breaker.Reset()  // Manual reset if needed
```

### Too Many Retries

**Problem**: Operation takes too long before failing

**Solution**:
- Reduce MaxAttempts for non-critical operations
- Reduce InitialBackoff if 100ms is too long
- Add jitter to prevent thundering herd

```go
strategy := errors.NewRetryStrategy(
    errors.WithMaxAttempts(2),           // Fewer retries
    errors.WithInitialBackoff(50 * time.Millisecond),  // Shorter delay
    errors.WithJitter(true),             // Add randomness
)
```

### Circuit Breaker Rejects All Requests

**Problem**: Circuit breaker is in Open state

**Check**:
```go
stats := breaker.Stats()
if stats.State == string(errors.StateOpen) {
    logger.Info("Circuit breaker is open",
        "failures", stats.ConsecutiveFailures,
        "threshold", 5,  // or your configured threshold
        "will_retry_in", breaker.Stats().LastFailureTime,
    )
}
```

---

## API Reference

### RecoveryStrategy Interface

```go
type RecoveryStrategy interface {
    Name() string
    CanHandle(err error) bool
    Recover(fn func() error) error
}
```

### RetryStrategy

```go
func NewRetryStrategy(opts ...RetryStrategyOption) *RetryStrategy
func (rs *RetryStrategy) Name() string
func (rs *RetryStrategy) CanHandle(err error) bool
func (rs *RetryStrategy) Recover(fn func() error) error
```

### FallbackStrategy

```go
func NewFallbackStrategy(fallback interface{}, opts ...FallbackStrategyOption) *FallbackStrategy
func (fs *FallbackStrategy) Name() string
func (fs *FallbackStrategy) CanHandle(err error) bool
func (fs *FallbackStrategy) Recover(fn func() error) error
```

### CircuitBreaker

```go
func NewCircuitBreaker(name string, opts ...CircuitBreakerOption) *CircuitBreaker
func (cb *CircuitBreaker) Name() string
func (cb *CircuitBreaker) CanHandle(err error) bool
func (cb *CircuitBreaker) Recover(fn func() error) error
func (cb *CircuitBreaker) State() CircuitBreakerState
func (cb *CircuitBreaker) Stats() CircuitBreakerStats
func (cb *CircuitBreaker) Reset()
```

---

## See Also

- [Error Handling System](../docs/ERROR_HANDLING_SYSTEM.md)
- [Structured Logging Guide](../docs/LOGGING.md)
- [Error Types Reference](../docs/ERROR_TYPES.md)

---

Generated with [Claude Code](https://claude.com/claude-code)
