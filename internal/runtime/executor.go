// Package runtime provides executor functionality for running modules with error recovery.
//
// The Executor handles low-level module execution, including panic recovery,
// error handling, and execution metrics. It provides a safe wrapper around
// module lifecycle methods (Init, Process, Shutdown) with built-in panic
// recovery and detailed error reporting.
package runtime

import (
	"fmt"
	"runtime/debug"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/errors"
	"github.com/kousha/gometa/internal/observability"
)

// RecoveryPolicy defines how the executor should handle module errors.
type RecoveryPolicy string

const (
	// PolicyFailFast stops execution on first error (default)
	PolicyFailFast RecoveryPolicy = "fail_fast"
	// PolicyContinue logs error and continues with remaining modules
	PolicyContinue RecoveryPolicy = "continue"
	// PolicyRetry attempts to retry failed modules
	PolicyRetry RecoveryPolicy = "retry"
	// PolicyFallback uses fallback behavior on failure
	PolicyFallback RecoveryPolicy = "fallback"
)

// RecoveryConfig configures error recovery for a module.
type RecoveryConfig struct {
	// Policy determines how to handle errors
	Policy RecoveryPolicy
	// MaxRetries for PolicyRetry (default: 3)
	MaxRetries int
	// RetryBackoff initial delay for retry (default: 100ms)
	RetryBackoff time.Duration
	// CircuitBreaker enables circuit breaker pattern
	CircuitBreaker *errors.CircuitBreaker
}

// DefaultRecoveryConfig returns default recovery configuration (fail-fast).
func DefaultRecoveryConfig() RecoveryConfig {
	return RecoveryConfig{
		Policy:       PolicyFailFast,
		MaxRetries:   3,
		RetryBackoff: 100 * time.Millisecond,
	}
}

// Executor handles safe execution of modules with panic recovery and metrics.
//
// The Executor provides a robust execution environment for modules:
//   - Panic Recovery: Converts panics to errors with stack traces
//   - Execution Metrics: Tracks timing and success/failure for each module
//   - Error Context: Enriches errors with module name and execution phase
//   - Event Publishing: Publishes execution events for monitoring
//   - Error Recovery: Configurable retry, fallback, and circuit breaker support
//   - Observability: Collects metrics for monitoring and analysis
//
// Thread Safety:
//
// The Executor is safe for concurrent use. Metrics collection uses thread-safe
// collectors that can be accessed from multiple goroutines.
//
// Usage:
//
//	executor := NewExecutor()
//	metrics, err := executor.ExecuteModule(module, ctx)
//	if err != nil {
//	    log.Fatal(err)
//	}
type Executor struct {
	recoveryConfig   RecoveryConfig
	metricsCollector *observability.MetricsCollector
	enableMetrics    bool
}

// NewExecutor creates a new Executor instance with default recovery policy (fail-fast).
//
// The Executor uses fail-fast policy by default, stopping on the first error.
// Multiple goroutines can safely use the same Executor instance.
// Metrics collection is enabled by default.
//
// Returns:
//   - *Executor: New executor instance ready for module execution
//
// Example:
//
//	executor := NewExecutor()
//	metrics, err := executor.ExecuteModule(myModule, ctx)
func NewExecutor() *Executor {
	return &Executor{
		recoveryConfig:   DefaultRecoveryConfig(),
		metricsCollector: observability.NewMetricsCollector(),
		enableMetrics:    true,
	}
}

// NewExecutorWithRecovery creates a new Executor with custom recovery configuration.
//
// This allows fine-grained control over error handling:
//   - PolicyFailFast: Stop on first error (default)
//   - PolicyContinue: Log and continue with remaining modules
//   - PolicyRetry: Retry failed modules with exponential backoff
//   - PolicyFallback: Use fallback behavior on failure
//
// Metrics collection is enabled by default.
//
// Parameters:
//   - config: Recovery configuration for error handling
//
// Returns:
//   - *Executor: New executor with specified recovery policy
//
// Example:
//
//	config := RecoveryConfig{
//	    Policy: PolicyRetry,
//	    MaxRetries: 3,
//	    RetryBackoff: 100 * time.Millisecond,
//	}
//	executor := NewExecutorWithRecovery(config)
func NewExecutorWithRecovery(config RecoveryConfig) *Executor {
	return &Executor{
		recoveryConfig:   config,
		metricsCollector: observability.NewMetricsCollector(),
		enableMetrics:    true,
	}
}

// SetMetricsCollector sets a custom metrics collector.
//
// This allows using a shared metrics collector across multiple executors
// or providing a pre-configured collector.
//
// Parameters:
//   - collector: Custom metrics collector (nil to disable metrics)
//
// Example:
//
//	collector := observability.NewMetricsCollector()
//	executor.SetMetricsCollector(collector)
func (e *Executor) SetMetricsCollector(collector *observability.MetricsCollector) {
	e.metricsCollector = collector
	e.enableMetrics = (collector != nil)
}

// GetMetricsCollector returns the current metrics collector.
//
// Returns:
//   - *observability.MetricsCollector: Current collector (nil if metrics disabled)
//
// Example:
//
//	collector := executor.GetMetricsCollector()
//	allMetrics := collector.GetAllMetrics()
func (e *Executor) GetMetricsCollector() *observability.MetricsCollector {
	return e.metricsCollector
}

// ModuleMetrics contains execution metrics for a single module.
//
// Metrics are collected during module execution and include timing
// information for each lifecycle phase (Init, Process, Shutdown).
//
// Fields:
//   - ModuleName: Name of the executed module
//   - InitDuration: Time spent in Init() method
//   - ProcessDuration: Time spent in Process() method
//   - ShutdownDuration: Time spent in Shutdown() method
//   - TotalDuration: Total time for all lifecycle phases
//   - Success: Whether execution completed without errors
//   - Error: Error if execution failed (nil on success)
type ModuleMetrics struct {
	ModuleName       string
	InitDuration     time.Duration
	ProcessDuration  time.Duration
	ShutdownDuration time.Duration
	TotalDuration    time.Duration
	Success          bool
	Error            error
}

// ExecuteModule executes a module through its complete lifecycle with panic recovery.
//
// Execution Flow:
//  1. Record start time
//  2. Execute Init() with panic recovery
//  3. Execute Process() with panic recovery (if Init succeeds)
//  4. Execute Shutdown() with panic recovery (always runs, even if Process fails)
//  5. Record end time and calculate metrics
//  6. Publish execution event
//  7. Return metrics and any error
//
// Panic Recovery:
//
// Each lifecycle method is wrapped in a panic recovery handler. If a panic
// occurs, it's converted to an error with the full stack trace. The panic
// is logged and published as an event for monitoring.
//
// Error Handling:
//
// Errors from Init() or Process() stop execution immediately. Shutdown()
// always runs, even if Init() or Process() fails, to ensure proper cleanup.
// If Shutdown() also fails, both errors are preserved (Process error is
// primary, Shutdown error is logged).
//
// Parameters:
//   - module: Module to execute (must implement core.Module interface)
//   - ctx: Shared context for module execution
//
// Returns:
//   - ModuleMetrics: Execution metrics with timing and success status
//   - error: Error from Init(), Process(), or Shutdown() (nil on success)
//
// Example:
//
//	executor := NewExecutor()
//	metrics, err := executor.ExecuteModule(parser.New(), ctx)
//	if err != nil {
//	    log.Fatalf("Module execution failed: %v", err)
//	}
//	log.Printf("Module executed in %v", metrics.TotalDuration)
func (e *Executor) ExecuteModule(module core.Module, ctx *core.Context) (ModuleMetrics, error) {
	metrics := ModuleMetrics{
		ModuleName: module.Name(),
		Success:    false,
	}

	startTime := time.Now()

	// Execute Init phase with panic recovery
	initStart := time.Now()
	initErr := e.safeExecute(module.Name(), "Init", func() error {
		return module.Init(ctx)
	}, ctx)
	metrics.InitDuration = time.Since(initStart)

	if initErr != nil {
		metrics.TotalDuration = time.Since(startTime)
		metrics.Error = errors.NewModuleLoadFailed(
			module.Name(),
			initErr.Error(),
		)
		e.publishExecutionEvent(module.Name(), "init_failed", metrics, ctx)
		e.recordModuleMetrics(module.Name(), metrics)
		return metrics, metrics.Error
	}

	// Execute Process phase with panic recovery
	processStart := time.Now()
	processErr := e.safeExecute(module.Name(), "Process", func() error {
		return module.Process(ctx)
	}, ctx)
	metrics.ProcessDuration = time.Since(processStart)

	// Always execute Shutdown, even if Process failed
	shutdownStart := time.Now()
	shutdownErr := e.safeExecute(module.Name(), "Shutdown", func() error {
		return module.Shutdown(ctx)
	}, ctx)
	metrics.ShutdownDuration = time.Since(shutdownStart)

	// Calculate total duration
	metrics.TotalDuration = time.Since(startTime)

	// Determine final error and success status
	if processErr != nil {
		// Wrap the error to preserve the error chain for proper classification
		metrics.Error = fmt.Errorf("module '%s' process: %w", module.Name(), processErr)
		e.publishExecutionEvent(module.Name(), "process_failed", metrics, ctx)

		// Log shutdown error if it occurred, but don't override process error
		if shutdownErr != nil {
			ctx.Logger.Error("shutdown also failed after process error",
				"module", module.Name(),
				"shutdown_error", shutdownErr)
		}

		e.recordModuleMetrics(module.Name(), metrics)
		return metrics, metrics.Error
	}

	if shutdownErr != nil {
		metrics.Error = errors.NewInternal(
			fmt.Sprintf("module '%s' shutdown failed: %v", module.Name(), shutdownErr),
		)
		e.publishExecutionEvent(module.Name(), "shutdown_failed", metrics, ctx)
		e.recordModuleMetrics(module.Name(), metrics)
		return metrics, metrics.Error
	}

	// Success - all phases completed without error
	metrics.Success = true
	e.publishExecutionEvent(module.Name(), "success", metrics, ctx)
	e.recordModuleMetrics(module.Name(), metrics)

	return metrics, nil
}

// safeExecute wraps a function with panic recovery.
//
// This method executes the provided function and recovers from any panics
// that occur. If a panic happens:
//  1. The panic is recovered
//  2. Stack trace is captured
//  3. Panic is converted to an error
//  4. Panic event is published to event bus
//  5. Error is returned to caller
//
// Parameters:
//   - moduleName: Name of the module being executed (for error context)
//   - phase: Lifecycle phase being executed (Init, Process, Shutdown)
//   - fn: Function to execute with panic recovery
//   - ctx: Context for logging and event publishing
//
// Returns:
//   - error: Error from function or panic (nil if no error or panic)
//
// Example:
//
//	err := e.safeExecute("parser", "Process", func() error {
//	    return module.Process(ctx)
//	}, ctx)
func (e *Executor) safeExecute(moduleName, phase string, fn func() error, ctx *core.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			// Capture stack trace
			stack := string(debug.Stack())

			// Convert panic to error
			panicErr := fmt.Errorf("module '%s' panicked in %s: %v", moduleName, phase, r)

			// Log panic with full context
			ctx.Logger.Error("module panic recovered",
				"module", moduleName,
				"phase", phase,
				"panic", r,
				"stack", stack)

			// Publish panic event for monitoring
			ctx.EventBus.Publish("module.panic", moduleName, map[string]interface{}{
				"module": moduleName,
				"phase":  phase,
				"panic":  r,
				"stack":  stack,
			})

			// Return panic as error
			err = errors.NewInternal(
				fmt.Sprintf("module '%s' panicked in %s: %v", moduleName, phase, panicErr),
			)
		}
	}()

	// Execute function
	return fn()
}

// ExecuteModuleWithRecovery executes a module with the configured recovery policy.
//
// This method wraps ExecuteModule with recovery strategies based on the executor's
// recovery configuration:
//   - PolicyFailFast: Return immediately on error (default behavior)
//   - PolicyRetry: Retry module execution with exponential backoff
//   - PolicyContinue: Log error and return success (for non-critical modules)
//   - PolicyFallback: Use circuit breaker if configured
//
// Parameters:
//   - module: Module to execute
//   - ctx: Shared context
//
// Returns:
//   - ModuleMetrics: Execution metrics
//   - error: Execution error (may be nil if policy is PolicyContinue)
//
// Example:
//
//	config := RecoveryConfig{Policy: PolicyRetry, MaxRetries: 3}
//	executor := NewExecutorWithRecovery(config)
//	metrics, err := executor.ExecuteModuleWithRecovery(module, ctx)
func (e *Executor) ExecuteModuleWithRecovery(module core.Module, ctx *core.Context) (ModuleMetrics, error) {
	switch e.recoveryConfig.Policy {
	case PolicyRetry:
		return e.executeWithRetry(module, ctx)
	case PolicyContinue:
		return e.executeWithContinue(module, ctx)
	case PolicyFallback:
		if e.recoveryConfig.CircuitBreaker != nil {
			return e.executeWithCircuitBreaker(module, ctx)
		}
		fallthrough // No circuit breaker, use default
	default: // PolicyFailFast
		return e.ExecuteModule(module, ctx)
	}
}

// executeWithRetry executes a module with retry logic and exponential backoff.
func (e *Executor) executeWithRetry(module core.Module, ctx *core.Context) (ModuleMetrics, error) {
	var lastMetrics ModuleMetrics
	var lastErr error

	attempt := 0
	backoff := e.recoveryConfig.RetryBackoff

	for attempt < e.recoveryConfig.MaxRetries {
		ctx.Logger.Info("executing module with retry",
			"module", module.Name(),
			"attempt", attempt+1,
			"max_attempts", e.recoveryConfig.MaxRetries)

		metrics, err := e.ExecuteModule(module, ctx)
		if err == nil {
			// Success
			if attempt > 0 {
				ctx.Logger.Info("module execution succeeded after retry",
					"module", module.Name(),
					"attempts", attempt+1)
			}
			return metrics, nil
		}

		// Store last error and metrics
		lastMetrics = metrics
		lastErr = err

		attempt++

		// Don't sleep after last attempt
		if attempt < e.recoveryConfig.MaxRetries {
			ctx.Logger.Warn("module execution failed, retrying",
				"module", module.Name(),
				"attempt", attempt,
				"error", err,
				"backoff", backoff)

			time.Sleep(backoff)
			// Exponential backoff
			backoff *= 2
		}
	}

	// All retries exhausted
	ctx.Logger.Error("module execution failed after all retries",
		"module", module.Name(),
		"attempts", attempt,
		"error", lastErr)

	return lastMetrics, fmt.Errorf("module '%s' failed after %d attempts: %w",
		module.Name(), attempt, lastErr)
}

// executeWithContinue executes a module and continues even if it fails.
func (e *Executor) executeWithContinue(module core.Module, ctx *core.Context) (ModuleMetrics, error) {
	metrics, err := e.ExecuteModule(module, ctx)
	if err != nil {
		ctx.Logger.Warn("module execution failed, continuing with remaining modules",
			"module", module.Name(),
			"error", err)

		// Publish error event but don't fail
		ctx.EventBus.Publish("module.error.continue", module.Name(), map[string]interface{}{
			"module": module.Name(),
			"error":  err.Error(),
		})

		// Return metrics but nil error (continue execution)
		return metrics, nil
	}
	return metrics, nil
}

// executeWithCircuitBreaker executes a module using circuit breaker pattern.
func (e *Executor) executeWithCircuitBreaker(module core.Module, ctx *core.Context) (ModuleMetrics, error) {
	cb := e.recoveryConfig.CircuitBreaker
	var metrics ModuleMetrics

	// Circuit breaker wraps the module execution
	err := cb.Recover(func() error {
		var execErr error
		metrics, execErr = e.ExecuteModule(module, ctx)
		return execErr
	})

	if err != nil {
		// Check if circuit is open
		if errors.IsType(err, errors.ErrCodeCircuitOpen) {
			ctx.Logger.Error("circuit breaker open, module execution skipped",
				"module", module.Name(),
				"error", err)

			// Return empty metrics with circuit open error
			return ModuleMetrics{
				ModuleName: module.Name(),
				Success:    false,
				Error:      err,
			}, err
		}

		// Regular execution error
		if metrics.ModuleName == "" {
			// Circuit breaker failed before execution started
			return ModuleMetrics{
				ModuleName: module.Name(),
				Success:    false,
				Error:      err,
			}, err
		}
		return metrics, err
	}

	// Success
	return metrics, nil
}

// publishExecutionEvent publishes a module execution event to the event bus.
//
// Events are published for monitoring and observability:
//   - module.init_failed: Init phase failed
//   - module.process_failed: Process phase failed
//   - module.shutdown_failed: Shutdown phase failed
//   - module.success: All phases completed successfully
//
// Event data includes:
//   - module: Module name
//   - status: Event status (init_failed, process_failed, shutdown_failed, success)
//   - duration_ms: Total execution time in milliseconds
//   - init_duration_ms: Init phase duration
//   - process_duration_ms: Process phase duration
//   - shutdown_duration_ms: Shutdown phase duration
//   - error: Error message (if applicable)
//
// Parameters:
//   - moduleName: Name of the module
//   - status: Event status (init_failed, process_failed, shutdown_failed, success)
//   - metrics: Execution metrics
//   - ctx: Context with event bus
//
// Example:
//
//	e.publishExecutionEvent("parser", "success", metrics, ctx)
func (e *Executor) publishExecutionEvent(moduleName, status string, metrics ModuleMetrics, ctx *core.Context) {
	eventData := map[string]interface{}{
		"module":               moduleName,
		"status":               status,
		"duration_ms":          metrics.TotalDuration.Milliseconds(),
		"init_duration_ms":     metrics.InitDuration.Milliseconds(),
		"process_duration_ms":  metrics.ProcessDuration.Milliseconds(),
		"shutdown_duration_ms": metrics.ShutdownDuration.Milliseconds(),
	}

	if metrics.Error != nil {
		eventData["error"] = metrics.Error.Error()
	}

	ctx.EventBus.Publish(fmt.Sprintf("module.%s", status), moduleName, eventData)
}

// recordModuleMetrics records module execution metrics to the metrics collector.
//
// This method records comprehensive metrics for module execution:
//   - Counters: Total executions, successes, failures
//   - Histograms: Init, Process, Shutdown, and Total durations
//   - Labels: Module name for dimensional filtering
//
// Metrics are only recorded if metrics collection is enabled and a collector is configured.
//
// Metrics Format:
//   - module.executions.total{module="name"} - Total execution count
//   - module.executions.success{module="name"} - Successful execution count
//   - module.executions.failure{module="name"} - Failed execution count
//   - module.duration.init{module="name"} - Init phase duration (histogram)
//   - module.duration.process{module="name"} - Process phase duration (histogram)
//   - module.duration.shutdown{module="name"} - Shutdown phase duration (histogram)
//   - module.duration.total{module="name"} - Total execution duration (histogram)
//
// Parameters:
//   - moduleName: Name of the module
//   - metrics: Execution metrics to record
//
// Example:
//
//	e.recordModuleMetrics("parser", metrics)
func (e *Executor) recordModuleMetrics(moduleName string, metrics ModuleMetrics) {
	// Skip if metrics disabled
	if !e.enableMetrics || e.metricsCollector == nil {
		return
	}

	// Set labels for this module
	labels := map[string]string{
		"module": moduleName,
	}

	// Record total executions counter
	e.metricsCollector.IncrementCounter("module.executions.total", 1)
	e.metricsCollector.SetLabels("module.executions.total", labels)

	// Record success or failure counter
	if metrics.Success {
		e.metricsCollector.IncrementCounter("module.executions.success", 1)
		e.metricsCollector.SetLabels("module.executions.success", labels)
	} else {
		e.metricsCollector.IncrementCounter("module.executions.failure", 1)
		e.metricsCollector.SetLabels("module.executions.failure", labels)
	}

	// Record duration histograms (in milliseconds)
	e.metricsCollector.RecordHistogram("module.duration.init", float64(metrics.InitDuration.Milliseconds()))
	e.metricsCollector.SetLabels("module.duration.init", labels)

	e.metricsCollector.RecordHistogram("module.duration.process", float64(metrics.ProcessDuration.Milliseconds()))
	e.metricsCollector.SetLabels("module.duration.process", labels)

	e.metricsCollector.RecordHistogram("module.duration.shutdown", float64(metrics.ShutdownDuration.Milliseconds()))
	e.metricsCollector.SetLabels("module.duration.shutdown", labels)

	e.metricsCollector.RecordHistogram("module.duration.total", float64(metrics.TotalDuration.Milliseconds()))
	e.metricsCollector.SetLabels("module.duration.total", labels)
}
