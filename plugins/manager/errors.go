package manager

import (
	"fmt"
	"sync"
	"time"
)

// ErrorHandler manages error handling and recovery strategies for plugins
type ErrorHandler struct {
	mu                 sync.RWMutex
	circuitBreakers    map[string]*CircuitBreaker
	retryPolicy        RetryPolicy
	recoveryStrategies map[ErrorType]RecoveryStrategy
	errorCallbacks     []ErrorCallback
}

// ErrorCallback is a function called when an error occurs
type ErrorCallback func(pluginName string, err error, errorType ErrorType)

// CircuitBreaker implements the circuit breaker pattern for plugins
type CircuitBreaker struct {
	mu              sync.RWMutex
	name            string
	maxFailures     int
	failureCount    int
	lastFailureTime time.Time
	state           CircuitState
	resetTimeout    time.Duration
	halfOpenCalls   int
	maxHalfOpenCalls int
}

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	// CircuitClosed allows normal operation
	CircuitClosed CircuitState = iota
	// CircuitOpen blocks all calls
	CircuitOpen
	// CircuitHalfOpen allows limited calls for testing
	CircuitHalfOpen
)

// NewErrorHandler creates a new error handler
func NewErrorHandler() *ErrorHandler {
	eh := &ErrorHandler{
		circuitBreakers:    make(map[string]*CircuitBreaker),
		retryPolicy:        DefaultRetryPolicy(),
		recoveryStrategies: make(map[ErrorType]RecoveryStrategy),
		errorCallbacks:     make([]ErrorCallback, 0),
	}

	// Set default recovery strategies
	eh.setDefaultRecoveryStrategies()

	return eh
}

// setDefaultRecoveryStrategies sets up default recovery strategies
func (eh *ErrorHandler) setDefaultRecoveryStrategies() {
	eh.recoveryStrategies[ErrorTypeLoad] = RecoveryStrategyRestart
	eh.recoveryStrategies[ErrorTypeStart] = RecoveryStrategyRestart
	eh.recoveryStrategies[ErrorTypeStop] = RecoveryStrategyAlert
	eh.recoveryStrategies[ErrorTypeHealth] = RecoveryStrategyRestart
	eh.recoveryStrategies[ErrorTypeCommunication] = RecoveryStrategyRestart
	eh.recoveryStrategies[ErrorTypeValidation] = RecoveryStrategyDisable
}

// HandleError handles an error for a plugin
func (eh *ErrorHandler) HandleError(pluginName string, err error, errorType ErrorType) RecoveryStrategy {
	if err == nil {
		return RecoveryStrategyIgnore
	}

	eh.mu.Lock()
	defer eh.mu.Unlock()

	// Update circuit breaker
	cb := eh.getOrCreateCircuitBreaker(pluginName)
	cb.RecordFailure()

	// Notify callbacks
	for _, callback := range eh.errorCallbacks {
		go callback(pluginName, err, errorType)
	}

	// Get recovery strategy
	strategy, exists := eh.recoveryStrategies[errorType]
	if !exists {
		strategy = RecoveryStrategyAlert
	}

	// Check if circuit is open
	if cb.IsOpen() {
		// Override strategy if circuit is open
		return RecoveryStrategyDisable
	}

	return strategy
}

// getOrCreateCircuitBreaker gets or creates a circuit breaker for a plugin
func (eh *ErrorHandler) getOrCreateCircuitBreaker(pluginName string) *CircuitBreaker {
	cb, exists := eh.circuitBreakers[pluginName]
	if !exists {
		cb = &CircuitBreaker{
			name:             pluginName,
			maxFailures:      5,
			state:            CircuitClosed,
			resetTimeout:     30 * time.Second,
			maxHalfOpenCalls: 3,
		}
		eh.circuitBreakers[pluginName] = cb
	}
	return cb
}

// RetryOperation retries an operation according to the retry policy
func (eh *ErrorHandler) RetryOperation(operation func() error) error {
	eh.mu.RLock()
	policy := eh.retryPolicy
	eh.mu.RUnlock()

	var lastErr error
	delay := policy.InitialDelay

	for attempt := 0; attempt < policy.MaxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(delay)
			// Calculate next delay with exponential backoff
			delay = time.Duration(float64(delay) * policy.BackoffMultiplier)
			if delay > policy.MaxDelay {
				delay = policy.MaxDelay
			}
		}

		if err := operation(); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %w", policy.MaxAttempts, lastErr)
}

// SetRetryPolicy sets the retry policy
func (eh *ErrorHandler) SetRetryPolicy(policy RetryPolicy) {
	eh.mu.Lock()
	defer eh.mu.Unlock()
	eh.retryPolicy = policy
}

// SetRecoveryStrategy sets the recovery strategy for an error type
func (eh *ErrorHandler) SetRecoveryStrategy(errorType ErrorType, strategy RecoveryStrategy) {
	eh.mu.Lock()
	defer eh.mu.Unlock()
	eh.recoveryStrategies[errorType] = strategy
}

// RegisterErrorCallback registers a callback for error notifications
func (eh *ErrorHandler) RegisterErrorCallback(callback ErrorCallback) {
	eh.mu.Lock()
	defer eh.mu.Unlock()
	eh.errorCallbacks = append(eh.errorCallbacks, callback)
}

// ResetCircuitBreaker resets the circuit breaker for a plugin
func (eh *ErrorHandler) ResetCircuitBreaker(pluginName string) {
	eh.mu.Lock()
	defer eh.mu.Unlock()

	if cb, exists := eh.circuitBreakers[pluginName]; exists {
		cb.Reset()
	}
}

// GetCircuitBreakerState gets the state of a circuit breaker
func (eh *ErrorHandler) GetCircuitBreakerState(pluginName string) CircuitState {
	eh.mu.RLock()
	defer eh.mu.RUnlock()

	if cb, exists := eh.circuitBreakers[pluginName]; exists {
		return cb.GetState()
	}

	return CircuitClosed
}

// RecordSuccess records a successful operation for a plugin
func (eh *ErrorHandler) RecordSuccess(pluginName string) {
	eh.mu.Lock()
	defer eh.mu.Unlock()

	if cb, exists := eh.circuitBreakers[pluginName]; exists {
		cb.RecordSuccess()
	}
}

// CircuitBreaker methods

// RecordFailure records a failure
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailureTime = time.Now()

	if cb.failureCount >= cb.maxFailures {
		cb.state = CircuitOpen
	}
}

// RecordSuccess records a success
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == CircuitHalfOpen {
		cb.halfOpenCalls++
		if cb.halfOpenCalls >= cb.maxHalfOpenCalls {
			// Enough successful calls in half-open state, close the circuit
			cb.Reset()
		}
	}

	// Reset failure count on success in closed state
	if cb.state == CircuitClosed {
		cb.failureCount = 0
	}
}

// IsOpen checks if the circuit is open
func (cb *CircuitBreaker) IsOpen() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	if cb.state == CircuitClosed {
		return false
	}

	if cb.state == CircuitOpen {
		// Check if we should transition to half-open
		if time.Since(cb.lastFailureTime) > cb.resetTimeout {
			cb.mu.RUnlock()
			cb.mu.Lock()
			cb.state = CircuitHalfOpen
			cb.halfOpenCalls = 0
			cb.mu.Unlock()
			cb.mu.RLock()
			return false
		}
		return true
	}

	// Half-open state
	return false
}

// Reset resets the circuit breaker
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = CircuitClosed
	cb.failureCount = 0
	cb.halfOpenCalls = 0
}

// GetState returns the current state of the circuit breaker
func (cb *CircuitBreaker) GetState() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	// Check for automatic transition to half-open
	if cb.state == CircuitOpen && time.Since(cb.lastFailureTime) > cb.resetTimeout {
		cb.mu.RUnlock()
		cb.mu.Lock()
		cb.state = CircuitHalfOpen
		cb.halfOpenCalls = 0
		cb.mu.Unlock()
		cb.mu.RLock()
	}

	return cb.state
}

// CanExecute checks if an operation can be executed
func (cb *CircuitBreaker) CanExecute() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitOpen:
		// Check if we should transition to half-open
		if time.Since(cb.lastFailureTime) > cb.resetTimeout {
			cb.state = CircuitHalfOpen
			cb.halfOpenCalls = 0
			return true
		}
		return false
	case CircuitHalfOpen:
		// Allow limited calls
		return cb.halfOpenCalls < cb.maxHalfOpenCalls
	default:
		return false
	}
}

// GetStats returns statistics about the circuit breaker
func (cb *CircuitBreaker) GetStats() map[string]interface{} {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	stats := map[string]interface{}{
		"name":              cb.name,
		"state":             cb.state,
		"failure_count":     cb.failureCount,
		"max_failures":      cb.maxFailures,
		"half_open_calls":   cb.halfOpenCalls,
		"max_half_open":     cb.maxHalfOpenCalls,
	}

	if !cb.lastFailureTime.IsZero() {
		stats["last_failure"] = cb.lastFailureTime
		stats["time_since_failure"] = time.Since(cb.lastFailureTime).Seconds()
	}

	return stats
}

// GetErrorHandlerStats returns statistics about the error handler
func (eh *ErrorHandler) GetStats() map[string]interface{} {
	eh.mu.RLock()
	defer eh.mu.RUnlock()

	stats := map[string]interface{}{
		"circuit_breakers": len(eh.circuitBreakers),
		"retry_policy": map[string]interface{}{
			"max_attempts":       eh.retryPolicy.MaxAttempts,
			"initial_delay_ms":   eh.retryPolicy.InitialDelay.Milliseconds(),
			"max_delay_ms":       eh.retryPolicy.MaxDelay.Milliseconds(),
			"backoff_multiplier": eh.retryPolicy.BackoffMultiplier,
		},
	}

	// Circuit breaker states
	cbStates := make(map[string]string)
	for name, cb := range eh.circuitBreakers {
		state := "closed"
		switch cb.GetState() {
		case CircuitOpen:
			state = "open"
		case CircuitHalfOpen:
			state = "half-open"
		}
		cbStates[name] = state
	}
	stats["circuit_states"] = cbStates

	return stats
}