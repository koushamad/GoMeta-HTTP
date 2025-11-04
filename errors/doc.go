// Package errors provides a comprehensive error handling system for GoMeta-HTTP.
//
// # Overview
//
// The errors package implements a sophisticated error handling framework with:
//   - Error categorization (Syntax, Validation, Pipeline, Plugin, etc.)
//   - Error wrapping with contextual information
//   - Recovery strategies (Retry, Skip, Abort, Fallback)
//   - Circuit breaker pattern for fault tolerance
//   - Detailed error context and stack traces
//
// # Error Categories
//
// ## ErrorCategory
//
// Errors are categorized by type for appropriate handling:
//
//	type ErrorCategory int
//
//	const (
//	    ErrorCategorySyntax        // Parse/syntax errors
//	    ErrorCategoryValidation    // Validation failures
//	    ErrorCategoryPipeline      // Pipeline execution errors
//	    ErrorCategoryPlugin        // Plugin system errors
//	    ErrorCategoryModule        // Module-specific errors
//	    ErrorCategoryConfiguration // Config errors
//	    ErrorCategorySystem        // System-level errors
//	)
//
// # Error Types
//
// ## GoMetaError
//
// Core error type with categorization and context:
//
//	type GoMetaError struct {
//	    Category ErrorCategory // Error classification
//	    Code     string        // Unique error code
//	    Message  string        // Human-readable message
//	    Cause    error         // Underlying error
//	    Context  ErrorContext  // Additional context
//	}
//
// Usage:
//
//	err := &GoMetaError{
//	    Category: ErrorCategoryValidation,
//	    Code:     "INVALID_MODEL",
//	    Message:  "model validation failed",
//	    Cause:    originalErr,
//	    Context: ErrorContext{
//	        Module:    "parser",
//	        Operation: "ParseModel",
//	        Metadata:  map[string]interface{}{"file": "user.go"},
//	    },
//	}
//
// ## Pipeline Errors
//
// Errors specific to pipeline execution:
//
//	// PipelineError represents module execution failure
//	type PipelineError struct {
//	    Module   string  // Module name
//	    Stage    string  // Pipeline stage
//	    Cause    error   // Underlying error
//	}
//
//	// CircularDependencyError for dependency cycles
//	type CircularDependencyError struct {
//	    Cycle []string  // Module names in cycle
//	}
//
// # Error Construction
//
// ## New Error Functions
//
//	// NewValidationError creates validation error
//	func NewValidationError(field, message string) error
//
//	// NewPipelineError creates pipeline error
//	func NewPipelineError(module, stage string, cause error) error
//
//	// NewPluginError creates plugin error
//	func NewPluginError(pluginName, operation string, cause error) error
//
// ## Error Wrapping
//
//	// Wrap adds context to existing error
//	func Wrap(err error, message string) error
//
//	// WrapWithContext adds rich context
//	func WrapWithContext(err error, ctx ErrorContext) error
//
// # Recovery Strategies
//
// ## Strategy Interface
//
//	type RecoveryStrategy interface {
//	    // Recover attempts error recovery
//	    Recover(ctx *core.Context, err error) error
//
//	    // CanRecover checks if recovery possible
//	    CanRecover(err error) bool
//
//	    // Name returns strategy identifier
//	    Name() string
//	}
//
// ## Built-in Strategies
//
// ### Retry Strategy
//
// Retry failed operations with exponential backoff:
//
//	strategy := &RetryStrategy{
//	    MaxAttempts:    3,
//	    InitialDelay:   100 * time.Millisecond,
//	    MaxDelay:       5 * time.Second,
//	    BackoffFactor:  2.0,
//	    RetriableErrors: []ErrorCategory{
//	        ErrorCategorySystem,
//	        ErrorCategoryPlugin,
//	    },
//	}
//
//	err := strategy.Recover(ctx, originalError)
//
// ### Skip Strategy
//
// Skip failed module and continue:
//
//	strategy := &SkipStrategy{
//	    SkippableCategories: []ErrorCategory{
//	        ErrorCategoryModule,
//	    },
//	}
//
// ### Abort Strategy
//
// Stop pipeline on critical errors:
//
//	strategy := &AbortStrategy{
//	    CriticalCategories: []ErrorCategory{
//	        ErrorCategorySyntax,
//	        ErrorCategoryConfiguration,
//	    },
//	}
//
// ### Fallback Strategy
//
// Use alternative implementation:
//
//	strategy := &FallbackStrategy{
//	    FallbackFunc: func(ctx *core.Context, err error) error {
//	        // Use cached data or default values
//	        return useDefaultData(ctx)
//	    },
//	}
//
// # Circuit Breaker
//
// ## Pattern
//
// Prevent cascading failures with circuit breaker:
//
//	breaker := &CircuitBreaker{
//	    Threshold:       5,              // Failures before opening
//	    Timeout:         30 * time.Second, // Wait before retry
//	    ResetTimeout:    60 * time.Second, // Reset after success
//	}
//
//	err := breaker.Execute(ctx, func() error {
//	    return riskyOperation()
//	})
//
// ## States
//
//   - Closed: Normal operation
//   - Open: Rejecting calls (failure threshold exceeded)
//   - Half-Open: Testing if service recovered
//
// # Error Handling Patterns
//
// ## Validation Pattern
//
//	func validateModel(model *Model) error {
//	    if model.Name == "" {
//	        return NewValidationError("name", "name is required")
//	    }
//
//	    if err := validateFields(model.Fields); err != nil {
//	        return Wrap(err, "field validation failed")
//	    }
//
//	    return nil
//	}
//
// ## Pipeline Pattern
//
//	func (m *Module) Process(ctx *core.Context) error {
//	    data, ok := ctx.Get("input")
//	    if !ok {
//	        return NewPipelineError(m.Name(), "process",
//	            fmt.Errorf("input not found"))
//	    }
//
//	    result, err := m.process(data)
//	    if err != nil {
//	        return WrapWithContext(err, ErrorContext{
//	            Module:    m.Name(),
//	            Operation: "process",
//	            Metadata:  map[string]interface{}{"input": data},
//	        })
//	    }
//
//	    ctx.Set("output", result)
//	    return nil
//	}
//
// ## Recovery Pattern
//
//	func executeWithRecovery(ctx *core.Context, fn func() error) error {
//	    strategies := []RecoveryStrategy{
//	        &RetryStrategy{MaxAttempts: 3},
//	        &SkipStrategy{},
//	        &FallbackStrategy{FallbackFunc: useDefaults},
//	    }
//
//	    err := fn()
//	    if err == nil {
//	        return nil
//	    }
//
//	    for _, strategy := range strategies {
//	        if strategy.CanRecover(err) {
//	            if recoveryErr := strategy.Recover(ctx, err); recoveryErr == nil {
//	                ctx.Logger.Info("recovered from error",
//	                    "strategy", strategy.Name())
//	                return nil
//	            }
//	        }
//	    }
//
//	    return err
//	}
//
// # Error Formatting
//
// ## Error() String
//
//	err := &GoMetaError{
//	    Category: ErrorCategoryValidation,
//	    Code:     "INVALID_FIELD",
//	    Message:  "field 'email' is invalid",
//	}
//
//	fmt.Println(err)
//	// Output: [VALIDATION] INVALID_FIELD: field 'email' is invalid
//
// ## Detailed Output
//
//	fmt.Printf("%+v", err)
//	// Output:
//	// [VALIDATION] INVALID_FIELD: field 'email' is invalid
//	// Module: parser
//	// Operation: ParseField
//	// File: models/user.go:15
//	// Caused by: invalid email format
//
// # Error Inspection
//
// ## Type Checking
//
//	// Check error category
//	if IsValidationError(err) {
//	    // Handle validation error
//	}
//
//	// Check specific error
//	var pipelineErr *PipelineError
//	if errors.As(err, &pipelineErr) {
//	    fmt.Println("Module:", pipelineErr.Module)
//	}
//
// ## Context Extraction
//
//	ctx := GetErrorContext(err)
//	if ctx != nil {
//	    fmt.Println("Module:", ctx.Module)
//	    fmt.Println("File:", ctx.Metadata["file"])
//	}
//
// # Integration with Core
//
// The errors package integrates with core components:
//
//	// In Runtime
//	func (r *Runtime) executeModule(ctx *core.Context, module core.Module) error {
//	    if err := module.Process(ctx); err != nil {
//	        // Try recovery strategies
//	        if recovered := r.recover(ctx, err); recovered == nil {
//	            return nil
//	        }
//
//	        // Wrap with pipeline context
//	        return NewPipelineError(module.Name(), r.currentStage, err)
//	    }
//	    return nil
//	}
//
// # Best Practices
//
// ## Do's
//
//   - Always categorize errors appropriately
//   - Provide detailed context with ErrorContext
//   - Use recovery strategies for transient failures
//   - Wrap errors to preserve stack trace
//   - Log errors before returning
//
// ## Don'ts
//
//   - Don't ignore errors silently
//   - Don't create new error types without categorization
//   - Don't retry permanently failed operations
//   - Don't swallow error context when wrapping
//
// # Testing
//
// ## Error Testing
//
//	func TestValidation(t *testing.T) {
//	    err := validateModel(&Model{})
//
//	    if err == nil {
//	        t.Fatal("expected validation error")
//	    }
//
//	    if !IsValidationError(err) {
//	        t.Errorf("expected validation error, got %T", err)
//	    }
//	}
//
// ## Recovery Testing
//
//	func TestRetryStrategy(t *testing.T) {
//	    attempts := 0
//	    strategy := &RetryStrategy{MaxAttempts: 3}
//
//	    err := strategy.Recover(ctx, func() error {
//	        attempts++
//	        if attempts < 3 {
//	            return fmt.Errorf("transient error")
//	        }
//	        return nil
//	    })
//
//	    if err != nil {
//	        t.Errorf("expected recovery, got: %v", err)
//	    }
//	    if attempts != 3 {
//	        t.Errorf("expected 3 attempts, got %d", attempts)
//	    }
//	}
//
// # See Also
//
//   - core.Context - For error context propagation
//   - core.Runtime - For pipeline error handling
//   - core.Logger - For error logging
//
// # Related Documentation
//
//   - ARCHITECTURE.md - Error handling strategy
//   - CLAUDE.md - Error handling patterns
//   - docs/CORE_API.md - Core API error handling
package errors
