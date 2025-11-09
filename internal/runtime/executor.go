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
)

// Executor handles safe execution of modules with panic recovery and metrics.
//
// The Executor provides a robust execution environment for modules:
//   - Panic Recovery: Converts panics to errors with stack traces
//   - Execution Metrics: Tracks timing and success/failure for each module
//   - Error Context: Enriches errors with module name and execution phase
//   - Event Publishing: Publishes execution events for monitoring
//
// Thread Safety:
//
// The Executor is stateless and safe for concurrent use. Each execution
// creates isolated metrics that don't share mutable state.
//
// Usage:
//
//	executor := NewExecutor()
//	metrics, err := executor.ExecuteModule(module, ctx)
//	if err != nil {
//	    log.Fatal(err)
//	}
type Executor struct{}

// NewExecutor creates a new Executor instance.
//
// The Executor is stateless, so this simply returns an empty struct.
// Multiple goroutines can safely use the same Executor instance.
//
// Returns:
//   - *Executor: New executor instance ready for module execution
//
// Example:
//
//	executor := NewExecutor()
//	metrics, err := executor.ExecuteModule(myModule, ctx)
func NewExecutor() *Executor {
	return &Executor{}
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
	ModuleName        string
	InitDuration      time.Duration
	ProcessDuration   time.Duration
	ShutdownDuration  time.Duration
	TotalDuration     time.Duration
	Success           bool
	Error             error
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
		metrics.Error = errors.NewInvalidInput(
			fmt.Sprintf("module '%s' process", module.Name()),
			processErr.Error(),
		)
		e.publishExecutionEvent(module.Name(), "process_failed", metrics, ctx)

		// Log shutdown error if it occurred, but don't override process error
		if shutdownErr != nil {
			ctx.Logger.Error("shutdown also failed after process error",
				"module", module.Name(),
				"shutdown_error", shutdownErr)
		}

		return metrics, metrics.Error
	}

	if shutdownErr != nil {
		metrics.Error = errors.NewInternal(
			fmt.Sprintf("module '%s' shutdown failed: %v", module.Name(), shutdownErr),
		)
		e.publishExecutionEvent(module.Name(), "shutdown_failed", metrics, ctx)
		return metrics, metrics.Error
	}

	// Success - all phases completed without error
	metrics.Success = true
	e.publishExecutionEvent(module.Name(), "success", metrics, ctx)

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
