# Error Package Testing Guide

This document describes the testing strategy and patterns for the GoMeta errors package.

## Overview

The errors package has comprehensive test coverage (96.9%) ensuring all error types, helper functions, and recovery mechanisms work correctly.

## Test Coverage Summary

- **errors.go**: Core Error type and constructors - 96%+
- **module_error.go**: ModuleError type - 95%+
- **plugin_error.go**: PluginError type - 95%+
- **config_error.go**: ConfigError type - 95%+
- **context_error.go**: ContextError type - 95%+
- **utils.go**: Helper functions - 92%+
- **recovery.go**: Recovery mechanisms - 92%+
- **Overall**: 96.9% statement coverage

## Test Organization

### Test Files

- `errors_test.go` - Core Error type tests
- `module_error_test.go` - ModuleError specific tests
- `plugin_error_test.go` - PluginError specific tests
- `config_error_test.go` - ConfigError specific tests
- `context_error_test.go` - ContextError specific tests
- `utils_test.go` - Helper function tests
- `recovery_test.go` - Recovery mechanism tests
- `integration_test.go` - Integration tests
- `observability_integration_test.go` - Observability tests

## Testing Patterns

### 1. Error Creation Tests

Test that error constructors create errors with correct properties:

```go
func TestErrorCreation(t *testing.T) {
    err := NewInvalidConfig("bad config")

    if err.Code() != ErrCodeInvalidConfig {
        t.Errorf("expected ErrCodeInvalidConfig")
    }

    if err.Category() != CategoryConfiguration {
        t.Errorf("expected CategoryConfiguration")
    }

    if err.Recoverable() {
        t.Errorf("invalid config should not be recoverable")
    }
}
```

### 2. Interface Implementation Tests

Verify that error types implement required interfaces:

```go
func TestCoreErrorInterface(t *testing.T) {
    err := NewInvalidConfig("test")

    // Verify CoreError interface implementation
    var coreErr CoreError = err

    if coreErr.Code() != ErrCodeInvalidConfig {
        t.Errorf("Code() mismatch")
    }

    if coreErr.Message() != "test" {
        t.Errorf("Message() mismatch")
    }
}
```

### 3. Error Wrapping Tests

Test error chain preservation and unwrapping:

```go
func TestErrorWrapping(t *testing.T) {
    originalErr := fmt.Errorf("original error")
    wrappedErr := WrapInvalidConfig(originalErr, "wrapper message")

    // Test unwrapping
    if errors.Unwrap(wrappedErr) != originalErr {
        t.Errorf("unwrap failed")
    }

    // Test errors.Is compatibility
    if !errors.Is(wrappedErr, wrappedErr) {
        t.Errorf("errors.Is failed")
    }
}
```

### 4. Context Enrichment Tests

Test WithContext() method chaining and context preservation:

```go
func TestWithContext(t *testing.T) {
    err := NewModuleNotFound("test").
        WithContext("attempt", 1).
        WithContext("retry", true)

    ctx := err.Context()

    if ctx["attempt"] != 1 {
        t.Errorf("expected attempt=1")
    }

    if ctx["retry"] != true {
        t.Errorf("expected retry=true")
    }
}
```

### 5. Edge Case Tests

Test nil values, empty strings, and boundary conditions:

```go
func TestErrorWithNilContext(t *testing.T) {
    err := newError(ErrCodeInternal, "test", CategoryInternal, SuggestionFailFast, false)
    err.context = nil

    ctx := err.Context()
    if ctx == nil {
        t.Errorf("Context() should return empty map, not nil")
    }
}
```

### 6. Helper Function Tests

Test utility functions with various error types:

```go
func TestCodeExtraction(t *testing.T) {
    err := NewModuleNotFound("test")

    code := Code(err)
    if code != ErrCodeModuleNotFound {
        t.Errorf("Code extraction failed")
    }

    // Test with nil
    if Code(nil) != "" {
        t.Errorf("Code(nil) should return empty string")
    }

    // Test with standard error
    stdErr := fmt.Errorf("standard error")
    if Code(stdErr) != "" {
        t.Errorf("standard error should have no code")
    }
}
```

## Test Scenarios Covered

### Core Error Type (errors.go)

- ✅ Basic error creation with all constructors
- ✅ CoreError interface implementation
- ✅ Error message formatting with context
- ✅ Error wrapping and unwrapping
- ✅ Context method chaining
- ✅ Typed context helpers (WithModule, WithFile, etc.)
- ✅ Component and Severity defaults
- ✅ Nil context handling
- ✅ errors.Is and errors.As compatibility

### ModuleError (module_error.go)

- ✅ ModuleError creation with all phases
- ✅ CoreError and ErrorWithContext interfaces
- ✅ Module-specific context (phase, dependencies)
- ✅ Helper constructors (NewModuleInitError, etc.)
- ✅ Error formatting with module info
- ✅ Dependency tracking
- ✅ Nil context handling
- ✅ Is() method for error matching

### PluginError (plugin_error.go)

- ✅ PluginError creation with all phases
- ✅ CoreError and ErrorWithContext interfaces
- ✅ Plugin-specific context (version, path, dependencies)
- ✅ Helper constructors (NewPluginLoadError, etc.)
- ✅ Error formatting with plugin info
- ✅ Nil context handling
- ✅ Is() method for error matching

### ConfigError (config_error.go)

- ✅ ConfigError creation with all error types
- ✅ CoreError and ErrorWithContext interfaces
- ✅ Config-specific context (source, expected/actual values)
- ✅ Helper constructors (NewMissingConfigError, etc.)
- ✅ Error formatting with config info
- ✅ Nil context handling
- ✅ Is() method for error matching

### ContextError (context_error.go)

- ✅ ContextError creation with all operations
- ✅ CoreError and ErrorWithContext interfaces
- ✅ Context-specific state tracking
- ✅ Helper constructors (NewKeyNotFoundError, etc.)
- ✅ Error formatting with context info
- ✅ Nil state handling
- ✅ Is() method for error matching

### Helper Functions (utils.go)

- ✅ Code() extraction from errors and chains
- ✅ Category() extraction with nested errors
- ✅ GetContext() with nil and standard errors
- ✅ GetContextValue() with missing keys
- ✅ IsType() with error chains
- ✅ IsCategory() with nested errors
- ✅ IsRecoverable() status checking
- ✅ GetRecoverySuggestion() extraction
- ✅ ChainString() error chain formatting
- ✅ EnrichContext() adding context
- ✅ EnrichContextMap() batch context addition
- ✅ MatchError() multiple code matching

### Recovery Mechanisms (recovery.go)

- ✅ Recovery handler registration
- ✅ Error handling with registered handlers
- ✅ Unregistered error pass-through
- ✅ TryRecover with fallback values
- ✅ HandleWithFallback pattern
- ✅ Retry with backoff strategies
- ✅ Circuit breaker integration
- ✅ Panic recovery

## Running Tests

### Run all tests
```bash
go test ./errors/
```

### Run with coverage
```bash
go test -coverprofile=coverage.out ./errors/
go tool cover -html=coverage.out
```

### Run with race detection
```bash
go test -race ./errors/
```

### Run specific test
```bash
go test -run TestErrorCreation ./errors/
```

### Run with verbose output
```bash
go test -v ./errors/
```

## Best Practices

### 1. Test Error Properties

Always verify:
- Error code is correct
- Error category matches
- Recoverable flag is appropriate
- Recovery suggestion is correct
- Error message contains expected information

### 2. Test Interface Compliance

Ensure error types implement:
- Standard `error` interface
- `CoreError` interface
- `ErrorWithContext` interface (where applicable)

### 3. Test Error Chains

Verify:
- Wrapping preserves cause
- `errors.Unwrap()` works correctly
- `errors.Is()` matches error codes
- `errors.As()` extracts error types

### 4. Test Edge Cases

Cover:
- Nil errors
- Empty strings
- Nil context maps
- Standard (non-GoMeta) errors
- Deeply nested error chains

### 5. Test Context Behavior

Verify:
- Context is copied (not referenced)
- WithContext() initializes nil maps
- Context appears in Error() output
- Typed helpers work correctly

## Coverage Requirements

- **Minimum**: 90% statement coverage
- **Target**: 95% statement coverage
- **Current**: 96.9% statement coverage ✅

## Integration Testing

The `integration_test.go` file contains end-to-end tests that:
- Test error flow through runtime
- Verify error recovery mechanisms
- Test error observability integration
- Validate error sampling behavior

## Continuous Improvement

When adding new error types or features:

1. Add constructor tests
2. Test interface implementation
3. Test context enrichment
4. Add edge case tests
5. Update helper function tests
6. Verify integration tests still pass
7. Ensure coverage stays above 90%

## References

- [Go Error Handling Best Practices](https://go.dev/blog/error-handling-and-go)
- [errors package documentation](https://pkg.go.dev/errors)
- [GoMeta Error Package README](./README.md)

---

**Last Updated**: 2025-11-10
**Test Coverage**: 96.9%
**Total Tests**: 200+
