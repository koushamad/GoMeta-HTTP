// Package errors provides structured error handling with context, categorization, and recovery patterns.
//
// This package extends Go's standard error handling with rich contextual information, error
// categorization, recovery strategies, and advanced patterns like retry logic and circuit breakers.
// It is designed specifically for the GoMeta-HTTP pipeline to provide consistent error handling
// across all modules with graceful degradation capabilities.
//
// # Philosophy
//
// The errors package follows these design principles:
//
//   1. Structured Errors: Every error carries a code, category, message, and context
//   2. Error Chaining: Support for wrapping errors to maintain cause chains
//   3. Recovery Guidance: Errors suggest recovery strategies where applicable
//   4. Recoverability: Explicit marking of recoverable vs. non-recoverable errors
//   5. Rich Context: Key-value context data for debugging and logging
//   6. Pattern Support: Built-in retry, circuit breaker, and timeout patterns
//
// # Core Error Type
//
// The Error type is the foundation of structured error handling:
//
//	type Error struct {
//	    code        ErrorCode           // Unique error identifier
//	    message     string              // Human-readable description
//	    cause       error               // Wrapped underlying error
//	    context     map[string]interface{} // Contextual key-value data
//	    category    ErrorCategory       // Error classification
//	    recovery    RecoverySuggestion  // Suggested recovery action
//	    recoverable bool                // Can this error be recovered from?
//	}
//
// Error implements the standard error interface and supports Go 1.13+ error unwrapping with
// Unwrap() and Is() methods.
//
// # Error Categories
//
// Errors are classified into categories for systematic handling:
//
//	CategoryConfig       - Configuration and validation errors
//	CategoryDependency   - Module dependency and ordering errors
//	CategoryExecution    - Runtime execution failures
//	CategoryRecovery     - Panic recovery and error handling errors
//	CategoryInternal     - Internal consistency and invariant violations
//	CategoryValidation   - Input validation failures
//	CategoryIO           - File and network I/O errors
//	CategoryPlugin       - Plugin loading and execution errors
//	CategoryMigration    - Database migration errors
//	CategoryPolicy       - RBAC policy errors
//
// Categories enable pattern matching and systematic error handling strategies.
//
// # Error Codes
//
// Error codes provide fine-grained identification:
//
//	ErrInvalidConfig         - Invalid configuration detected
//	ErrCircularDependency    - Circular module dependency
//	ErrModuleInitFailed      - Module initialization failure
//	ErrModuleProcessFailed   - Module processing failure
//	ErrPanicRecovered        - Recovered from panic
//	ErrPluginLoadFailed      - Plugin loading failed
//	ErrMigrationFailed       - Migration execution failed
//	ErrPolicyExportFailed    - Policy export failed
//
// See types.go for the complete list of error codes.
//
// # Recovery Strategies
//
// Each error carries a recovery suggestion:
//
//	RecoveryRetry            - Retry the operation
//	RecoverySkip             - Skip this operation and continue
//	RecoveryFallback         - Use default or fallback value
//	RecoveryAbort            - Abort pipeline execution
//	RecoveryManual           - Requires manual intervention
//	RecoveryCircuitBreaker   - Use circuit breaker pattern
//
// Recovery suggestions guide automated recovery logic and help developers make informed
// decisions about error handling.
//
// # Creating Errors
//
// Use factory functions to create structured errors:
//
//	// Simple error with code and message
//	err := errors.New(errors.ErrInvalidConfig, "missing required field 'database'")
//
//	// Error with cause wrapping
//	err := errors.Wrap(errors.ErrModuleInitFailed, "parser init failed", parseErr)
//
//	// Error with context
//	err := errors.New(errors.ErrCircularDependency, "cycle detected").
//	    WithContext("cycle", []string{"parser", "generator", "parser"}).
//	    WithContext("module", "parser")
//
//	// Domain-specific errors
//	err := errors.NewConfigError("invalid database URL")
//	err := errors.NewDependencyError("circular dependency detected")
//	err := errors.NewExecutionError("module processing failed")
//
// # Error Recovery
//
// The Recovery component provides systematic error handling with registered handlers:
//
//	recovery := errors.NewRecovery(logger)
//
//	// Register handler for specific error type
//	recovery.Register(errors.ErrPluginLoadFailed, func(err error) error {
//	    logger.Warn("Plugin load failed, continuing without plugin", "error", err)
//	    return nil // Error handled, continue execution
//	})
//
//	// Attempt to handle error
//	if err := recovery.Handle(err); err != nil {
//	    // Error was not handled, propagate it
//	    return err
//	}
//
// # Retry Pattern
//
// Automatic retry with exponential backoff:
//
//	// Retry function up to 3 times with exponential backoff
//	result, err := errors.Retry(3, 100*time.Millisecond, func() (interface{}, error) {
//	    return doSomething()
//	})
//	if err != nil {
//	    return fmt.Errorf("operation failed after retries: %w", err)
//	}
//
// # Circuit Breaker Pattern
//
// Prevent cascading failures with circuit breaker:
//
//	cb := errors.NewCircuitBreaker(
//	    5,                  // Failure threshold
//	    30*time.Second,     // Cooldown period
//	    logger,
//	)
//
//	// Execute with circuit breaker protection
//	result, err := cb.Execute(func() (interface{}, error) {
//	    return callExternalService()
//	})
//	if err != nil {
//	    if err == errors.ErrCircuitBreakerOpen {
//	        // Circuit is open, service unavailable
//	        return useCache()
//	    }
//	    return err
//	}
//
// # Timeout Pattern
//
// Execute operations with timeout protection:
//
//	result, err := errors.WithTimeout(5*time.Second, func() (interface{}, error) {
//	    return longRunningOperation()
//	})
//	if err == errors.ErrTimeout {
//	    // Operation timed out
//	    return handleTimeout()
//	}
//
// # Error Inspection
//
// Utility functions for error analysis:
//
//	// Get error code
//	code := errors.Code(err)
//
//	// Get error category
//	category := errors.Category(err)
//
//	// Check if recoverable
//	if errors.IsRecoverable(err) {
//	    // Attempt recovery
//	}
//
//	// Get recovery suggestion
//	suggestion := errors.GetRecoverySuggestion(err)
//
//	// Get context data
//	context := errors.GetContext(err)
//	if module, ok := context["module"]; ok {
//	    log.Printf("Error in module: %v", module)
//	}
//
// # Error Aggregation
//
// Collect multiple errors and report them together:
//
//	collector := errors.NewCollector()
//
//	// Add errors as they occur
//	collector.Add(parseError)
//	collector.Add(validationError)
//
//	// Check if any errors occurred
//	if collector.HasErrors() {
//	    // Get aggregated error
//	    return collector.Error()
//	}
//
// # Panic Recovery
//
// Safe execution with automatic panic recovery:
//
//	err := errors.Recover(func() error {
//	    // Code that might panic
//	    return riskyOperation()
//	})
//	if err != nil {
//	    if errors.Code(err) == errors.ErrPanicRecovered {
//	        // Panic was recovered
//	        logger.Error("Panic recovered", "error", err)
//	    }
//	}
//
// # Error Context
//
// Add rich contextual information for debugging:
//
//	err := errors.New(errors.ErrModuleProcessFailed, "processing failed").
//	    WithContext("module", "parser").
//	    WithContext("file", "models/user.go").
//	    WithContext("line", 42).
//	    WithContext("struct", "User")
//
//	// Context is included in logs automatically
//	logger.Error("Module error", "error", err, "context", errors.GetContext(err))
//
// # Best Practices
//
// Error Creation:
//   - Use appropriate error codes for classification
//   - Provide clear, actionable error messages
//   - Add context for debugging (file, line, values)
//   - Wrap underlying errors with Wrap() to maintain cause chain
//   - Mark errors as recoverable only if recovery is actually possible
//
// Error Handling:
//   - Check error category to determine handling strategy
//   - Respect recovery suggestions when implementing retry logic
//   - Log context data for debugging and monitoring
//   - Use error collectors for batch operations
//   - Implement circuit breakers for external dependencies
//
// Error Propagation:
//   - Return errors up the call stack with added context
//   - Don't swallow errors silently
//   - Log errors at appropriate levels (Error, Warn, Info)
//   - Use recovery handlers for known error patterns
//
// Testing:
//   - Test both success and error paths
//   - Verify error codes and categories
//   - Check context data is included
//   - Test recovery handlers
//   - Validate retry and circuit breaker behavior
//
// # Integration with Core
//
// The errors package integrates with the core pipeline:
//
//	// Module error handling
//	func (m *MyModule) Process(ctx *core.Context) error {
//	    data, ok := ctx.Get("input")
//	    if !ok {
//	        return errors.New(errors.ErrModuleProcessFailed, "input data not found").
//	            WithContext("module", m.Name()).
//	            WithContext("expected_key", "input")
//	    }
//
//	    // Process with retry
//	    result, err := errors.Retry(3, 100*time.Millisecond, func() (interface{}, error) {
//	        return m.processData(data)
//	    })
//	    if err != nil {
//	        return errors.Wrap(errors.ErrModuleProcessFailed, "data processing failed", err).
//	            WithContext("module", m.Name())
//	    }
//
//	    ctx.Set("output", result)
//	    return nil
//	}
//
// # Error Logging
//
// The package works seamlessly with structured logging:
//
//	if err != nil {
//	    logger.Error("operation failed",
//	        slog.String("error", err.Error()),
//	        slog.String("code", string(errors.Code(err))),
//	        slog.String("category", string(errors.Category(err))),
//	        slog.Any("context", errors.GetContext(err)),
//	        slog.Bool("recoverable", errors.IsRecoverable(err)),
//	        slog.String("recovery", string(errors.GetRecoverySuggestion(err))),
//	    )
//	}
//
// # Performance Considerations
//
//   - Error creation is relatively expensive (map allocation, string formatting)
//   - Use error codes for comparison, not string matching
//   - Context maps are copied on access to prevent mutation
//   - Retry and circuit breaker add latency but improve reliability
//   - Panic recovery has minimal overhead when no panic occurs
//
// # Thread Safety
//
//   - Error instances are immutable after creation (except WithContext)
//   - Recovery handler registration is not thread-safe (register at startup)
//   - Circuit breaker state is protected by mutex
//   - Error collectors use mutex for thread-safe Add()
//
// # Related Documentation
//
// For more information:
//   - Error handling patterns: See CLAUDE.md
//   - Module error handling: See core package documentation
//   - Logging integration: See LOGGING.md
//   - Detailed error reference: See README.md in this package
//
// # Package Dependencies
//
// External dependencies:
//   - log/slog: Structured logging
//   - sync: Thread synchronization
//   - time: Timeout and retry timing
//
// Internal dependencies:
//   - None (errors is a leaf package)
//
// The errors package has no internal dependencies to avoid circular dependency issues
// and ensure it can be used throughout the GoMeta-HTTP codebase.
package errors
