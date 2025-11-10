# Errors API Reference

**Status**: ✅ Complete | **Last Updated**: November 10, 2025

## Overview

The Errors API provides a comprehensive structured error handling system for GoMeta. It includes error types, error codes, recovery strategies, and circuit breaker patterns for fault tolerance.

For complete documentation, see:
- [errors/README.md](../../errors/README.md) - Complete error handling guide
- [errors/doc.go](../../errors/doc.go) - Package documentation

---

## Quick Reference

### Error Types

```go
// NewInvalidConfig creates configuration error
func NewInvalidConfig(message string) *Error

// NewModuleNotFound creates module not found error
func NewModuleNotFound(moduleName string) *Error

// NewInvalidInput creates invalid input error
func NewInvalidInput(fieldName, reason string) *Error

// NewInternal creates internal error
func NewInternal(message string) *Error

// NewDatabase creates database error
func NewDatabase(operation, message string) *Error

// NewFileSystem creates file system error
func NewFileSystem(operation, filePath, message string) *Error

// NewValidationFailed creates validation error
func NewValidationFailed(subject, reason string) *Error

// NewCircularDependency creates circular dependency error
func NewCircularDependency(chain []string) *Error
```

### Error Wrapping

```go
// WithContext adds context to error
func (e *Error) WithContext(key string, value interface{}) *Error

// WithCause sets wrapped error
func (e *Error) WithCause(cause error) *Error

// WithModule adds module name
func (e *Error) WithModule(module string) *Error

// WithFile adds file path
func (e *Error) WithFile(file string) *Error
```

### Recovery Strategies

```go
// NewRetryStrategy creates retry strategy with exponential backoff
func NewRetryStrategy(opts ...RetryStrategyOption) *RetryStrategy

// NewFallbackStrategy creates fallback strategy
func NewFallbackStrategy(fallback interface{}, opts ...FallbackStrategyOption) *FallbackStrategy

// NewCircuitBreaker creates circuit breaker
func NewCircuitBreaker(name string, opts ...CircuitBreakerOption) *CircuitBreaker
```

### Error Inspection

```go
// Code returns error code
func Code(err error) ErrorCode

// IsRecoverable checks if error is recoverable
func IsRecoverable(err error) bool

// GetContext returns error context
func GetContext(err error) map[string]interface{}

// GetRecoverySuggestion returns recovery suggestion
func GetRecoverySuggestion(err error) RecoverySuggestion
```

---

## Example Usage

### Creating Errors

```go
// Simple error
err := errors.NewInvalidConfig("port must be > 0")

// Error with context
err := errors.NewModuleNotFound("parser").
    WithContext("search_path", "/usr/local/modules").
    WithContext("attempt", 1)

// Wrapped error
err := errors.WrapFileSystem(readErr, "read", "/path/to/file")
```

### Recovery Patterns

```go
// Retry with exponential backoff
strategy := errors.NewRetryStrategy(
    errors.WithMaxAttempts(3),
    errors.WithInitialBackoff(100 * time.Millisecond),
    errors.WithJitter(true),
)

err := strategy.Recover(func() error {
    return riskyOperation()
})

// Fallback pattern
strategy := errors.NewFallbackStrategy(defaultValue,
    errors.WithFallbackCallback(func(err error) error {
        log.Warn("using fallback", "error", err)
        return nil
    }),
)

err := strategy.Recover(func() error {
    return operation()
})

// Circuit breaker
breaker := errors.NewCircuitBreaker("external-api",
    errors.WithCBFailureThreshold(5),
    errors.WithCBResetTimeout(1 * time.Minute),
)

err := breaker.Recover(func() error {
    return callExternalAPI()
})
```

---

## Error Codes

| Code | Description | Recoverable |
|------|-------------|-------------|
| `ErrCodeInvalidConfig` | Invalid configuration | No |
| `ErrCodeModuleNotFound` | Module not found | Yes |
| `ErrCodeModuleLoadFailed` | Module load failed | No |
| `ErrCodeNotFound` | Resource not found | Yes |
| `ErrCodeInvalidInput` | Invalid input | No |
| `ErrCodeInternal` | Internal error | No |
| `ErrCodeDatabase` | Database error | Yes |
| `ErrCodeFileSystem` | File system error | Yes |
| `ErrCodeUnauthorized` | Unauthorized access | No |
| `ErrCodeDependencyFailed` | Dependency failed | Yes |
| `ErrCodeCircularDep` | Circular dependency | No |
| `ErrCodeValidationFailed` | Validation failed | No |
| `ErrCodeCircuitOpen` | Circuit breaker open | Yes |

---

## Recovery Suggestions

| Suggestion | Meaning |
|------------|---------|
| `SuggestionFailFast` | Don't retry, fail immediately |
| `SuggestionRetry` | Retry operation with backoff |
| `SuggestionFallback` | Use fallback value/behavior |
| `SuggestionSkip` | Skip this operation, continue |

---

## Related Documents

- [errors/README.md](../../errors/README.md) - Complete error handling guide
- [Error Recovery Guide](../ERROR_RECOVERY_GUIDE.md) - Recovery patterns
- [Core API Reference](core-api.md) - Core error types

---

**Last Updated**: November 10, 2025
**Version**: 1.0
**Status**: Complete
