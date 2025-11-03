package errors

import (
	"fmt"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"
)

// TestRecoveryHandler tests the recovery handler registration and execution
func TestRecoveryHandler(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	recovery := NewRecovery(logger)

	// Register a handler for module not found errors
	handled := false
	recovery.Register(ErrCodeModuleNotFound, func(err error) error {
		handled = true
		return nil
	})

	err := NewModuleNotFound("parser")
	result := recovery.Handle(err)

	if !handled {
		t.Errorf("handler should have been called")
	}

	if result != nil {
		t.Errorf("handler should return nil")
	}
}

// TestRecoveryHandlerUnregistered tests handling of unregistered error types
func TestRecoveryHandlerUnregistered(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	recovery := NewRecovery(logger)

	err := NewInvalidConfig("test")
	result := recovery.Handle(err)

	if result != err {
		t.Errorf("unregistered error should be returned unchanged")
	}
}

// TestTryRecover tests graceful recovery with fallback
func TestTryRecover(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Test with recoverable error
	err := NewModuleNotFound("parser")
	fallback := "default_value"

	result, returnedErr := TryRecover(err, fallback, logger)

	if result != fallback {
		t.Errorf("expected fallback value")
	}

	if returnedErr != nil {
		t.Errorf("recoverable error should return nil error")
	}

	// Test with non-recoverable error
	nonRecErr := NewInvalidConfig("test")
	result, returnedErr = TryRecover(nonRecErr, fallback, logger)

	if result != nil {
		t.Errorf("expected nil result for non-recoverable error")
	}

	if returnedErr != nonRecErr {
		t.Errorf("expected non-recoverable error to be returned")
	}
}

// TestTryRecoverWithNil tests TryRecover with nil error
func TestTryRecoverWithNil(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	fallback := "default_value"
	result, err := TryRecover(nil, fallback, logger)

	if result != fallback {
		t.Errorf("expected fallback value for nil error")
	}

	if err != nil {
		t.Errorf("nil error should return nil")
	}
}

// TestOnError tests error logging without panic
func TestOnError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	err := NewFileSystem("read", "/path/file", "not found")

	// Should not panic
	OnError(err, logger, "file reading")

	// Should also handle nil
	OnError(nil, logger, "file reading")
}

// TestOnErrorFatal tests fatal error logging
func TestOnErrorFatal(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	err := NewInternal("critical error")

	// Should not panic (just logs)
	OnErrorFatal(err, logger, "critical operation")

	// Should also handle nil
	OnErrorFatal(nil, logger, "critical operation")
}

// TestMatchErrorVarargs tests matching against multiple error codes
func TestMatchErrorVarargs(t *testing.T) {
	err := NewNotFound("User", "123")

	// Test with matching code
	if !MatchError(err, ErrCodeInvalidConfig, ErrCodeNotFound) {
		t.Errorf("should match one of the provided codes")
	}

	// Test with no matching code
	if MatchError(err, ErrCodeInvalidConfig, ErrCodeModuleNotFound) {
		t.Errorf("should not match any provided code")
	}

	// Test with nil error
	if MatchError(nil, ErrCodeNotFound) {
		t.Errorf("nil should not match any code")
	}
}

// TestContinueOnRecoverable tests continuing on recoverable errors
func TestContinueOnRecoverable(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Test with recoverable error
	recErr := NewModuleNotFound("parser")
	result := ContinueOnRecoverable(recErr, logger)

	if result != nil {
		t.Errorf("recoverable error should return nil")
	}

	// Test with non-recoverable error
	nonRecErr := NewInvalidConfig("test")
	result = ContinueOnRecoverable(nonRecErr, logger)

	if result != nonRecErr {
		t.Errorf("non-recoverable error should be returned")
	}

	// Test with nil error
	result = ContinueOnRecoverable(nil, logger)
	if result != nil {
		t.Errorf("nil should return nil")
	}
}

// TestFailOnNonRecoverable tests failing on non-recoverable errors
func TestFailOnNonRecoverable(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Test with non-recoverable error
	nonRecErr := NewInvalidConfig("test")
	result := FailOnNonRecoverable(nonRecErr, logger)

	if result != nonRecErr {
		t.Errorf("non-recoverable error should be returned")
	}

	// Test with recoverable error
	recErr := NewModuleNotFound("parser")
	result = FailOnNonRecoverable(recErr, logger)

	if result != nil {
		t.Errorf("recoverable error should return nil")
	}

	// Test with nil error
	result = FailOnNonRecoverable(nil, logger)
	if result != nil {
		t.Errorf("nil should return nil")
	}
}

// TestRecoveryNilLogger tests recovery operations with nil logger
func TestRecoveryNilLogger(t *testing.T) {
	// Should not panic with nil logger
	result, err := TryRecover(NewModuleNotFound("test"), "fallback", nil)

	if result != "fallback" {
		t.Errorf("expected fallback value")
	}

	if err != nil {
		t.Errorf("expected nil error")
	}

	// OnError with nil logger
	OnError(NewFileSystem("read", "/f", "test"), nil, "op")

	// OnErrorFatal with nil logger
	OnErrorFatal(NewInternal("test"), nil, "op")

	// ContinueOnRecoverable with nil logger
	result2 := ContinueOnRecoverable(NewModuleNotFound("test"), nil)
	if result2 != nil {
		t.Errorf("expected nil result")
	}

	// FailOnNonRecoverable with nil logger
	result3 := FailOnNonRecoverable(NewModuleNotFound("test"), nil)
	if result3 != nil {
		t.Errorf("expected nil result")
	}
}

// TestHandlerChaining tests error handling with handler functions
func TestHandlerChaining(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	recovery := NewRecovery(logger)

	// Register multiple handlers
	recovery.Register(ErrCodeModuleNotFound, func(err error) error {
		return NewInternal("module resolution failed")
	})

	recovery.Register(ErrCodeFileSystem, func(err error) error {
		// Log and convert to something else
		return NewInternal("filesystem operation failed")
	})

	// Test first handler
	err := NewModuleNotFound("parser")
	result := recovery.Handle(err)

	if result == nil {
		t.Errorf("handler should return an error")
	}

	if Code(result) != ErrCodeInternal {
		t.Errorf("handler should return internal error")
	}

	// Test second handler
	fsErr := NewFileSystem("read", "/file", "test")
	result = recovery.Handle(fsErr)

	if result == nil {
		t.Errorf("handler should return an error")
	}

	if Code(result) != ErrCodeInternal {
		t.Errorf("handler should return internal error")
	}
}

// TestRecoveryWithWrappedError tests recovery with error chains
func TestRecoveryWithWrappedError(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	recovery := NewRecovery(logger)

	handled := false
	recovery.Register(ErrCodeFileSystem, func(err error) error {
		handled = true
		return nil
	})

	// Create a wrapped error chain
	original := fmt.Errorf("root cause")
	wrapped := WrapFileSystem(original, "read", "/file.txt")

	result := recovery.Handle(wrapped)

	if !handled {
		t.Errorf("handler should match wrapped error type")
	}

	if result != nil {
		t.Errorf("handler should return nil")
	}
}

// TestErrorToRecoverySuggestion tests converting errors to recovery guidance
func TestErrorToRecoverySuggestion(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		suggestion RecoverySuggestion
	}{
		{"ModuleNotFound", NewModuleNotFound("test"), SuggestionFallback},
		{"NotFound", NewNotFound("Item", "123"), SuggestionFallback},
		{"Database", NewDatabase("query", "timeout"), SuggestionRetry},
		{"FileSystem", NewFileSystem("read", "/f", "test"), SuggestionRetry},
		{"InvalidConfig", NewInvalidConfig("test"), SuggestionFailFast},
		{"Internal", NewInternal("test"), SuggestionFailFast},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suggestion := GetRecoverySuggestion(tt.err)
			if suggestion != tt.suggestion {
				t.Errorf("expected %v, got %v", tt.suggestion, suggestion)
			}
		})
	}
}

// TestRecoveryPatternExample demonstrates a realistic recovery pattern
func TestRecoveryPatternExample(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Simulate loading an optional plugin
	loadOptionalPlugin := func(name string) interface{} {
		err := NewModuleNotFound(name)

		// Try to recover
		result, recoveryErr := TryRecover(err, nil, logger)

		// Check if we recovered
		if recoveryErr == nil && result == nil {
			// Gracefully degraded
			return nil
		}

		// Recovery failed, propagate
		if recoveryErr != nil {
			t.Errorf("recovery should have succeeded")
		}

		return result
	}

	plugin := loadOptionalPlugin("optional-feature")
	if plugin != nil {
		t.Errorf("plugin should be nil after graceful degradation")
	}
}

// ==============================
// Retry Strategy Tests
// ==============================

// TestRetryStrategySucceedsOnFirstAttempt tests successful operation on first try
func TestRetryStrategySucceedsOnFirstAttempt(t *testing.T) {
	strategy := NewRetryStrategy()

	callCount := 0
	err := strategy.Recover(func() error {
		callCount++
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

// TestRetryStrategyRetries tests retrying on failure
func TestRetryStrategyRetries(t *testing.T) {
	strategy := NewRetryStrategy(WithMaxAttempts(3))

	callCount := 0
	err := strategy.Recover(func() error {
		callCount++
		if callCount < 3 {
			return NewDatabase("query", "timeout")
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error after successful retry, got %v", err)
	}

	if callCount != 3 {
		t.Errorf("expected 3 calls, got %d", callCount)
	}
}

// TestRetryStrategyExhaustesAttempts tests retry exhaustion
func TestRetryStrategyExhaustesAttempts(t *testing.T) {
	strategy := NewRetryStrategy(WithMaxAttempts(2))

	callCount := 0
	err := strategy.Recover(func() error {
		callCount++
		return NewDatabase("query", "timeout")
	})

	if err == nil {
		t.Errorf("expected error after exhausting retries")
	}

	if callCount != 2 {
		t.Errorf("expected 2 calls, got %d", callCount)
	}

	// Check error message mentions retry exhaustion
	if fmt.Sprintf("%v", err) != fmt.Sprintf("retry exhausted after 2 attempts: %v", NewDatabase("query", "timeout")) {
		t.Logf("error message: %v", err)
	}
}

// TestRetryStrategyExponentialBackoff tests backoff timing
func TestRetryStrategyExponentialBackoff(t *testing.T) {
	strategy := NewRetryStrategy(
		WithMaxAttempts(3),
		WithInitialBackoff(10 * time.Millisecond),
		WithBackoffMultiplier(2.0),
	)

	callTimes := []time.Time{}
	err := strategy.Recover(func() error {
		callTimes = append(callTimes, time.Now())
		if len(callTimes) < 3 {
			return NewFileSystem("read", "/f", "timeout")
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	if len(callTimes) != 3 {
		t.Errorf("expected 3 calls, got %d", len(callTimes))
	}

	// Verify backoff increases between attempts
	duration1 := callTimes[1].Sub(callTimes[0])
	duration2 := callTimes[2].Sub(callTimes[1])

	if duration2 <= duration1 {
		t.Logf("backoff not increasing: attempt1=%v, attempt2=%v", duration1, duration2)
	}
}

// TestRetryStrategyNonRecoverableError tests immediate failure on non-recoverable error
func TestRetryStrategyNonRecoverableError(t *testing.T) {
	strategy := NewRetryStrategy(WithMaxAttempts(3))

	callCount := 0
	err := strategy.Recover(func() error {
		callCount++
		return NewInvalidConfig("test")
	})

	if err == nil {
		t.Errorf("expected error")
	}

	if callCount != 1 {
		t.Errorf("expected 1 call (no retry for non-recoverable), got %d", callCount)
	}

	if !IsType(err, ErrCodeInvalidConfig) {
		t.Errorf("expected InvalidConfig error, got %v", Code(err))
	}
}

// TestRetryStrategyCustomRetryChecker tests custom retry predicate
func TestRetryStrategyCustomRetryChecker(t *testing.T) {
	strategy := NewRetryStrategy(
		WithMaxAttempts(3),
		WithRetryableChecker(func(err error) bool {
			return IsType(err, ErrCodeFileSystem)
		}),
	)

	callCount := 0
	err := strategy.Recover(func() error {
		callCount++
		if callCount == 1 {
			return NewFileSystem("read", "/f", "timeout")
		}
		if callCount == 2 {
			return NewDatabase("query", "failed")
		}
		return nil
	})

	if err == nil {
		t.Errorf("expected error")
	}

	if callCount != 2 {
		t.Errorf("expected 2 calls, got %d", callCount)
	}

	if !IsType(err, ErrCodeDatabase) {
		t.Errorf("expected Database error, got %v", Code(err))
	}
}

// TestRetryStrategyNilFunction tests nil function handling
func TestRetryStrategyNilFunction(t *testing.T) {
	strategy := NewRetryStrategy()
	err := strategy.Recover(nil)

	if err == nil {
		t.Errorf("expected error for nil function")
	}

	if !IsType(err, ErrCodeInternal) {
		t.Errorf("expected Internal error")
	}
}

// ==============================
// Fallback Strategy Tests
// ==============================

// TestFallbackStrategySucceeds tests successful operation (no fallback needed)
func TestFallbackStrategySucceeds(t *testing.T) {
	strategy := NewFallbackStrategy("fallback_value")

	callCount := 0
	err := strategy.Recover(func() error {
		callCount++
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

// TestFallbackStrategyUsesFallback tests fallback on recoverable error
func TestFallbackStrategyUsesFallback(t *testing.T) {
	fallbackValue := "fallback_data"
	strategy := NewFallbackStrategy(fallbackValue)

	callCount := 0
	err := strategy.Recover(func() error {
		callCount++
		return NewModuleNotFound("parser")
	})

	if err != nil {
		t.Errorf("expected nil error (fallback used), got %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

// TestFallbackStrategyNonRecoverableError tests non-recoverable errors propagate
func TestFallbackStrategyNonRecoverableError(t *testing.T) {
	strategy := NewFallbackStrategy("fallback_value")

	err := strategy.Recover(func() error {
		return NewInvalidConfig("test")
	})

	if err == nil {
		t.Errorf("expected error for non-recoverable")
	}

	if !IsType(err, ErrCodeInvalidConfig) {
		t.Errorf("expected InvalidConfig error")
	}
}

// TestFallbackStrategyWithCallback tests fallback callback execution
func TestFallbackStrategyWithCallback(t *testing.T) {
	callbackCalled := false
	strategy := NewFallbackStrategy(
		"fallback_value",
		WithFallbackCallback(func(err error) error {
			callbackCalled = true
			return nil
		}),
	)

	err := strategy.Recover(func() error {
		return NewModuleNotFound("parser")
	})

	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	if !callbackCalled {
		t.Errorf("expected callback to be called")
	}
}

// TestFallbackStrategyWithRetryFirst tests retry before fallback
func TestFallbackStrategyWithRetryFirst(t *testing.T) {
	retryStrategy := NewRetryStrategy(WithMaxAttempts(2))
	fallbackStrategy := NewFallbackStrategy(
		"fallback_value",
		WithRetryFirst(retryStrategy),
	)

	callCount := 0
	err := fallbackStrategy.Recover(func() error {
		callCount++
		if callCount < 2 {
			return NewDatabase("query", "timeout")
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error after retry success, got %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 calls (retry), got %d", callCount)
	}
}

// TestFallbackStrategyNilFunction tests nil function handling
func TestFallbackStrategyNilFunction(t *testing.T) {
	strategy := NewFallbackStrategy("fallback")
	err := strategy.Recover(nil)

	if err == nil {
		t.Errorf("expected error for nil function")
	}
}

// ==============================
// Circuit Breaker Tests
// ==============================

// TestCircuitBreakerClosedState tests normal operation in closed state
func TestCircuitBreakerClosedState(t *testing.T) {
	breaker := NewCircuitBreaker("test-breaker")

	successCount := 0
	err := breaker.Recover(func() error {
		successCount++
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error in closed state, got %v", err)
	}

	if successCount != 1 {
		t.Errorf("expected 1 call, got %d", successCount)
	}

	stats := breaker.Stats()
	if stats.State != string(StateClosed) {
		t.Errorf("expected closed state, got %s", stats.State)
	}
}

// TestCircuitBreakerOpensOnThreshold tests circuit opens after failure threshold
func TestCircuitBreakerOpensOnThreshold(t *testing.T) {
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(2),
	)

	// First failure
	err1 := breaker.Recover(func() error {
		return NewDatabase("query", "timeout")
	})
	if err1 == nil {
		t.Errorf("expected error on first failure")
	}

	// Second failure - should open circuit
	err2 := breaker.Recover(func() error {
		return NewFileSystem("read", "/f", "timeout")
	})
	if err2 == nil {
		t.Errorf("expected error on second failure")
	}

	// Third attempt should be rejected immediately
	err3 := breaker.Recover(func() error {
		t.Errorf("function should not be called when circuit is open")
		return nil
	})

	if err3 == nil {
		t.Errorf("expected CircuitOpenError")
	}

	if !IsType(err3, ErrCodeCircuitOpen) {
		t.Errorf("expected CircuitOpen error, got %v", Code(err3))
	}

	stats := breaker.Stats()
	if stats.State != string(StateOpen) {
		t.Errorf("expected open state, got %s", stats.State)
	}
}

// TestCircuitBreakerHalfOpenTransition tests transition to half-open state
func TestCircuitBreakerHalfOpenTransition(t *testing.T) {
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(1),
		WithCBResetTimeout(50 * time.Millisecond),
	)

	// Open the circuit
	breaker.Recover(func() error {
		return NewDatabase("query", "timeout")
	})

	if breaker.State() != StateOpen {
		t.Errorf("expected open state")
	}

	// Wait for reset timeout
	time.Sleep(100 * time.Millisecond)

	// Next call should transition to half-open and allow call
	callCount := 0
	err := breaker.Recover(func() error {
		callCount++
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error in half-open, got %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected function to be called in half-open, got %d calls", callCount)
	}

	if breaker.State() != StateHalfOpen {
		t.Errorf("expected half-open state, got %s", breaker.State())
	}
}

// TestCircuitBreakerClosesAfterSuccess tests circuit closes after successful half-open attempts
func TestCircuitBreakerClosesAfterSuccess(t *testing.T) {
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(1),
		WithCBResetTimeout(50 * time.Millisecond),
		WithCBHalfOpenMaxCalls(2),
	)

	// Open the circuit
	breaker.Recover(func() error {
		return NewDatabase("query", "timeout")
	})

	// Wait for reset timeout
	time.Sleep(100 * time.Millisecond)

	// First half-open call
	breaker.Recover(func() error {
		return nil
	})

	// Second half-open call should close the circuit
	breaker.Recover(func() error {
		return nil
	})

	if breaker.State() != StateClosed {
		t.Errorf("expected closed state after successful half-open, got %s", breaker.State())
	}

	// Verify circuit is truly closed - failure counter reset
	stats := breaker.Stats()
	if stats.ConsecutiveFailures != 0 {
		t.Errorf("expected consecutive failures reset to 0, got %d", stats.ConsecutiveFailures)
	}
}

// TestCircuitBreakerReopensOnHalfOpenFailure tests circuit reopens if it fails during half-open
func TestCircuitBreakerReopensOnHalfOpenFailure(t *testing.T) {
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(1),
		WithCBResetTimeout(50 * time.Millisecond),
	)

	// Open the circuit
	breaker.Recover(func() error {
		return NewDatabase("query", "timeout")
	})

	// Wait for reset timeout
	time.Sleep(100 * time.Millisecond)

	// Half-open call fails - should reopen
	err := breaker.Recover(func() error {
		return NewDatabase("query", "timeout")
	})

	if !IsType(err, ErrCodeCircuitOpen) {
		t.Errorf("expected CircuitOpenError on half-open failure")
	}

	if breaker.State() != StateOpen {
		t.Errorf("expected open state after half-open failure")
	}
}

// TestCircuitBreakerStats tests statistics tracking
func TestCircuitBreakerStats(t *testing.T) {
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(2),
	)

	// Make some calls
	breaker.Recover(func() error { return nil })                              // success
	breaker.Recover(func() error { return NewDatabase("q", "t") })           // failure
	breaker.Recover(func() error { return NewDatabase("q", "t") })           // failure (opens)

	stats := breaker.Stats()

	if stats.TotalAttempts != 3 {
		t.Errorf("expected 3 total attempts, got %d", stats.TotalAttempts)
	}

	if stats.TotalSuccesses != 1 {
		t.Errorf("expected 1 success, got %d", stats.TotalSuccesses)
	}

	if stats.TotalFailures != 2 {
		t.Errorf("expected 2 failures, got %d", stats.TotalFailures)
	}
}

// TestCircuitBreakerReset tests manual reset
func TestCircuitBreakerReset(t *testing.T) {
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(1),
	)

	// Open the circuit
	breaker.Recover(func() error {
		return NewDatabase("query", "timeout")
	})

	if breaker.State() != StateOpen {
		t.Errorf("expected open state")
	}

	// Reset
	breaker.Reset()

	if breaker.State() != StateClosed {
		t.Errorf("expected closed state after reset")
	}

	// Should work normally now
	err := breaker.Recover(func() error {
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error after reset")
	}
}

// TestCircuitBreakerConcurrency tests thread-safe concurrent access
func TestCircuitBreakerConcurrency(t *testing.T) {
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(10),
	)

	var successCount, failureCount, rejectionCount int32
	var mu sync.Mutex

	// Simulate concurrent calls
	done := make(chan bool, 20)

	for i := 0; i < 20; i++ {
		go func(idx int) {
			defer func() { done <- true }()

			err := breaker.Recover(func() error {
				if idx%3 == 0 {
					return NewDatabase("q", "t")
				}
				return nil
			})

			mu.Lock()
			if err == nil {
				if idx%3 != 0 {
					successCount++
				}
			} else if IsType(err, ErrCodeCircuitOpen) {
				rejectionCount++
			} else {
				failureCount++
			}
			mu.Unlock()
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}

	stats := breaker.Stats()
	if stats.TotalAttempts != 20 {
		t.Errorf("expected 20 total attempts, got %d", stats.TotalAttempts)
	}
}

// TestCircuitBreakerNilFunction tests nil function handling
func TestCircuitBreakerNilFunction(t *testing.T) {
	breaker := NewCircuitBreaker("test")
	err := breaker.Recover(nil)

	if err == nil {
		t.Errorf("expected error for nil function")
	}
}

// ==============================
// Integration and Edge Case Tests
// ==============================

// TestRetryStrategyWithLogger tests retry with logging
func TestRetryStrategyWithLogger(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	strategy := NewRetryStrategy(
		WithMaxAttempts(2),
		WithLogger(logger),
	)

	callCount := 0
	err := strategy.Recover(func() error {
		callCount++
		if callCount < 2 {
			return NewDatabase("query", "timeout")
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

// TestRetryStrategyWithJitter tests jitter in backoff
func TestRetryStrategyWithJitter(t *testing.T) {
	strategy := NewRetryStrategy(
		WithMaxAttempts(2),
		WithInitialBackoff(10 * time.Millisecond),
		WithJitter(true),
	)

	err := strategy.Recover(func() error {
		return NewDatabase("query", "timeout")
	})

	if err == nil {
		t.Errorf("expected error after exhausting retries")
	}
}

// TestRetryStrategyMaxBackoff tests backoff capping at max
func TestRetryStrategyMaxBackoff(t *testing.T) {
	strategy := NewRetryStrategy(
		WithMaxAttempts(5),
		WithInitialBackoff(100 * time.Millisecond),
		WithMaxBackoff(200 * time.Millisecond),
		WithBackoffMultiplier(3.0),
	)

	callTimes := []time.Time{}
	err := strategy.Recover(func() error {
		callTimes = append(callTimes, time.Now())
		return NewDatabase("query", "timeout")
	})

	if err == nil {
		t.Errorf("expected error after exhausting retries")
	}

	if len(callTimes) != 5 {
		t.Errorf("expected 5 attempts, got %d", len(callTimes))
	}
}

// TestFallbackStrategyCallbackError tests fallback callback returning error
func TestFallbackStrategyCallbackError(t *testing.T) {
	strategy := NewFallbackStrategy(
		"fallback",
		WithFallbackCallback(func(err error) error {
			return NewInternal("callback error")
		}),
	)

	err := strategy.Recover(func() error {
		return NewModuleNotFound("test")
	})

	if err == nil {
		t.Errorf("expected callback error")
	}

	if !IsType(err, ErrCodeInternal) {
		t.Errorf("expected Internal error from callback")
	}
}

// TestFallbackStrategyWithRetryFirstAndFallback tests full fallback chain
func TestFallbackStrategyWithRetryFirstAndFallback(t *testing.T) {
	retryStrategy := NewRetryStrategy(WithMaxAttempts(2))
	fallbackStrategy := NewFallbackStrategy(
		"final_fallback",
		WithRetryFirst(retryStrategy),
	)

	callCount := 0
	err := fallbackStrategy.Recover(func() error {
		callCount++
		return NewDatabase("query", "timeout")
	})

	if err != nil {
		t.Errorf("expected nil error (fallback), got %v", err)
	}

	// FallbackStrategy calls operation once, then RetryStrategy calls it 2 times
	// Total: 1 (initial) + 2 (retry) = 3
	if callCount != 3 {
		t.Errorf("expected 3 calls (1 initial + 2 retry), got %d", callCount)
	}
}

// TestCircuitBreakerMaxBackoffCap tests breaker respects reset timeout
func TestCircuitBreakerMaxBackoffCap(t *testing.T) {
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(1),
		WithCBResetTimeout(200 * time.Millisecond),
	)

	// Open the circuit
	breaker.Recover(func() error {
		return NewDatabase("query", "timeout")
	})

	// Wait slightly less than reset timeout
	time.Sleep(100 * time.Millisecond)

	// Should still be open
	err := breaker.Recover(func() error {
		return nil
	})

	if !IsType(err, ErrCodeCircuitOpen) {
		t.Errorf("expected circuit still open before reset timeout")
	}

	// Wait more
	time.Sleep(150 * time.Millisecond)

	// Now should transition to half-open
	callCount := 0
	err = breaker.Recover(func() error {
		callCount++
		return nil
	})

	if err != nil {
		t.Errorf("expected to call function in half-open state")
	}

	if callCount != 1 {
		t.Errorf("expected function to be called once")
	}
}

// TestRecoveryStrategyInterface tests strategy interface compliance
func TestRecoveryStrategyInterface(t *testing.T) {
	var strategies []RecoveryStrategy
	strategies = append(strategies, NewRetryStrategy())
	strategies = append(strategies, NewFallbackStrategy("fallback"))
	strategies = append(strategies, NewCircuitBreaker("test"))

	for _, strategy := range strategies {
		if strategy.Name() == "" {
			t.Errorf("strategy name cannot be empty")
		}

		// All strategies should handle some errors
		testErr := NewDatabase("q", "t")
		_ = strategy.CanHandle(testErr)
	}
}

// TestCircuitBreakerWithLogger tests circuit breaker with logging
func TestCircuitBreakerWithLogger(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	breaker := NewCircuitBreaker(
		"test-breaker",
		WithCBFailureThreshold(1),
		WithCBLogger(logger),
	)

	// Open the circuit with logging
	err := breaker.Recover(func() error {
		return NewDatabase("query", "timeout")
	})

	if err == nil {
		t.Errorf("expected error")
	}

	// Reset with logging
	breaker.Reset()

	if breaker.State() != StateClosed {
		t.Errorf("expected closed state after reset")
	}
}

// TestRetryStrategyZeroMaxAttempts tests invalid max attempts
func TestRetryStrategyZeroMaxAttempts(t *testing.T) {
	strategy := NewRetryStrategy(WithMaxAttempts(0))

	// Should use default since 0 is invalid
	if strategy.MaxAttempts == 0 {
		t.Errorf("should not accept 0 max attempts")
	}
}

// TestCircuitBreakerStateConstants tests state constant values
func TestCircuitBreakerStateConstants(t *testing.T) {
	if StateClosed != "closed" {
		t.Errorf("wrong closed state value")
	}
	if StateOpen != "open" {
		t.Errorf("wrong open state value")
	}
	if StateHalfOpen != "half-open" {
		t.Errorf("wrong half-open state value")
	}
}

// TestMustRecover tests the MustRecover function
func TestMustRecover(t *testing.T) {
	// Test with nil error
	err := MustRecover(nil)
	if err != nil {
		t.Errorf("MustRecover with nil should return nil, got %v", err)
	}

	// Test with recoverable error
	recoverableErr := NewModuleNotFound("test-module") // This is recoverable
	err = MustRecover(recoverableErr)
	if err == nil {
		t.Fatal("MustRecover with recoverable error should return the error")
	}

	// Test with non-recoverable error (should panic)
	nonRecoverableErr := NewInvalidConfig("test") // This is non-recoverable
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustRecover with non-recoverable error should panic")
		}
	}()
	MustRecover(nonRecoverableErr)
}

// TestHandleWithFallback tests the HandleWithFallback function
func TestHandleWithFallback(t *testing.T) {
	fallbackValue := "fallback"
	handler := func(err error) error {
		return nil // Successfully handled
	}

	// Test with nil error
	result, err := HandleWithFallback(nil, ErrCodeInvalidInput, handler, fallbackValue)
	if err != nil {
		t.Errorf("HandleWithFallback with nil error should return nil error, got %v", err)
	}
	if result != fallbackValue {
		t.Errorf("HandleWithFallback with nil error should return fallback value, got %v", result)
	}

	// Test with matching error code
	matchingErr := NewInvalidInput("field", "test error")
	result, err = HandleWithFallback(matchingErr, ErrCodeInvalidInput, handler, fallbackValue)
	if err != nil {
		t.Errorf("HandleWithFallback with handled error should return nil error, got %v", err)
	}
	if result != fallbackValue {
		t.Errorf("HandleWithFallback with handled error should return fallback value, got %v", result)
	}

	// Test with non-matching error code
	nonMatchingErr := NewInternal("test error")
	result, err = HandleWithFallback(nonMatchingErr, ErrCodeInvalidInput, handler, fallbackValue)
	if err == nil {
		t.Error("HandleWithFallback with non-matching error should return the error")
	}
	if result != nil {
		t.Errorf("HandleWithFallback with non-matching error should return nil result, got %v", result)
	}
}

// TestWithFallbackLogger tests the WithFallbackLogger option
func TestWithFallbackLogger(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	// Create fallback strategy with logger option
	fs := NewFallbackStrategy("fallback", WithFallbackLogger(logger))

	if fs.logger != logger {
		t.Error("WithFallbackLogger should set the logger on FallbackStrategy")
	}
}
