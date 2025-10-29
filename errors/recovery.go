package errors

import (
	"fmt"
	"log/slog"
	"math/rand"
	"sync"
	"time"
)

// Handler defines a function that can handle errors of specific types
type Handler func(err error) error

// Recovery provides patterns and utilities for graceful error recovery
type Recovery struct {
	handlers map[ErrorCode]Handler
	logger   *slog.Logger
}

// NewRecovery creates a new Recovery instance
func NewRecovery(logger *slog.Logger) *Recovery {
	return &Recovery{
		handlers: make(map[ErrorCode]Handler),
		logger:   logger,
	}
}

// Register registers a handler for a specific error code
func (r *Recovery) Register(code ErrorCode, handler Handler) {
	if r.handlers == nil {
		r.handlers = make(map[ErrorCode]Handler)
	}
	r.handlers[code] = handler
}

// Handle attempts to handle an error using registered handlers
// Returns nil if the error was handled, otherwise returns the original error
func (r *Recovery) Handle(err error) error {
	if err == nil {
		return nil
	}

	// Extract the error code
	code := Code(err)
	if code == "" {
		return err
	}

	// Look for a handler
	handler, exists := r.handlers[code]
	if !exists {
		return err
	}

	// Call the handler
	return handler(err)
}

// TryRecover attempts to recover from an error, logging if recovery is not possible
func TryRecover(err error, fallback interface{}, logger *slog.Logger) (interface{}, error) {
	if err == nil {
		return fallback, nil
	}

	if IsRecoverable(err) {
		if logger != nil {
			logger.Warn("recoverable error encountered, using fallback",
				slog.String("error", err.Error()),
				slog.String("error_code", string(Code(err))),
				slog.String("recovery_suggestion", string(GetRecoverySuggestion(err))),
				slog.Any("context", GetContext(err)),
			)
		}
		return fallback, nil
	}

	// Non-recoverable error
	if logger != nil {
		logger.Error("non-recoverable error encountered",
			slog.String("error", err.Error()),
			slog.String("error_code", string(Code(err))),
			slog.Any("context", GetContext(err)),
		)
	}
	return nil, err
}

// MustRecover panics if error is not nil and not recoverable
// Returns the error if it's recoverable (can be checked)
func MustRecover(err error) error {
	if err == nil {
		return nil
	}

	if !IsRecoverable(err) {
		panic(fmt.Sprintf("non-recoverable error: %v", err))
	}

	return err
}

// OnError is a simple error handler that logs and continues
// Useful for non-critical operations where we want to log errors but continue execution
func OnError(err error, logger *slog.Logger, context string) {
	if err == nil {
		return
	}

	if logger == nil {
		return
	}

	logger.Warn("error in operation",
		slog.String("operation", context),
		slog.String("error", err.Error()),
		slog.String("error_code", string(Code(err))),
		slog.Any("error_context", GetContext(err)),
	)
}

// OnErrorFatal logs an error and indicates that the system should shut down
func OnErrorFatal(err error, logger *slog.Logger, context string) {
	if err == nil {
		return
	}

	if logger == nil {
		return
	}

	logger.Error("fatal error in operation, system must shutdown",
		slog.String("operation", context),
		slog.String("error", err.Error()),
		slog.String("error_code", string(Code(err))),
		slog.String("error_chain", ChainString(err)),
		slog.Any("error_context", GetContext(err)),
	)
}

// MatchError checks if an error matches one of the provided error types
// Supports multiple error codes for flexible matching
func MatchError(err error, codes ...ErrorCode) bool {
	if err == nil {
		return false
	}

	errCode := Code(err)
	for _, code := range codes {
		if errCode == code {
			return true
		}
	}

	return false
}

// HandleWithFallback handles an error by either using a registered handler or returning a fallback value
func HandleWithFallback(err error, code ErrorCode, handler Handler, fallback interface{}) (interface{}, error) {
	if err == nil {
		return fallback, nil
	}

	if !IsType(err, code) {
		return nil, err
	}

	return fallback, handler(err)
}

// ContinueOnRecoverable continues execution if the error is recoverable, otherwise propagates it
// Logs the error if a logger is provided
func ContinueOnRecoverable(err error, logger *slog.Logger) error {
	if err == nil {
		return nil
	}

	if IsRecoverable(err) {
		if logger != nil {
			logger.Warn("recoverable error, continuing",
				slog.String("error", err.Error()),
				slog.String("error_code", string(Code(err))),
			)
		}
		return nil
	}

	return err
}

// FailOnNonRecoverable fails (returns error) if the error is non-recoverable
// Returns nil if the error is recoverable (logs it)
func FailOnNonRecoverable(err error, logger *slog.Logger) error {
	if err == nil {
		return nil
	}

	if !IsRecoverable(err) {
		return err
	}

	if logger != nil {
		logger.Warn("recoverable error ignored",
			slog.String("error", err.Error()),
			slog.String("error_code", string(Code(err))),
		)
	}

	return nil
}

// ==============================
// Recovery Strategies
// ==============================

// RecoveryStrategy defines a pattern for recovering from errors
type RecoveryStrategy interface {
	// Name returns the strategy identifier
	Name() string

	// CanHandle returns true if this strategy applies to the error
	CanHandle(err error) bool

	// Recover attempts to recover from the error by retrying the operation
	// Returns nil if recovery succeeds, error if recovery fails
	Recover(fn func() error) error
}

// RetryStrategy implements automatic retry with exponential backoff
type RetryStrategy struct {
	MaxAttempts        int
	InitialBackoff     time.Duration
	MaxBackoff         time.Duration
	BackoffMultiplier  float64
	RetryableChecker   func(err error) bool
	EnableJitter       bool
	logger             *slog.Logger
}

// RetryStrategyOption configures RetryStrategy
type RetryStrategyOption func(*RetryStrategy)

// WithMaxAttempts sets the maximum number of retry attempts
func WithMaxAttempts(max int) RetryStrategyOption {
	return func(rs *RetryStrategy) {
		if max > 0 {
			rs.MaxAttempts = max
		}
	}
}

// WithInitialBackoff sets the initial backoff duration
func WithInitialBackoff(duration time.Duration) RetryStrategyOption {
	return func(rs *RetryStrategy) {
		if duration > 0 {
			rs.InitialBackoff = duration
		}
	}
}

// WithMaxBackoff sets the maximum backoff duration
func WithMaxBackoff(duration time.Duration) RetryStrategyOption {
	return func(rs *RetryStrategy) {
		if duration > 0 {
			rs.MaxBackoff = duration
		}
	}
}

// WithBackoffMultiplier sets the exponential backoff multiplier
func WithBackoffMultiplier(multiplier float64) RetryStrategyOption {
	return func(rs *RetryStrategy) {
		if multiplier > 0 {
			rs.BackoffMultiplier = multiplier
		}
	}
}

// WithRetryableChecker sets a custom function to check if error is retryable
func WithRetryableChecker(checker func(err error) bool) RetryStrategyOption {
	return func(rs *RetryStrategy) {
		if checker != nil {
			rs.RetryableChecker = checker
		}
	}
}

// WithJitter enables random jitter in backoff calculations
func WithJitter(enable bool) RetryStrategyOption {
	return func(rs *RetryStrategy) {
		rs.EnableJitter = enable
	}
}

// WithLogger sets the logger for retry attempts
func WithLogger(logger *slog.Logger) RetryStrategyOption {
	return func(rs *RetryStrategy) {
		rs.logger = logger
	}
}

// NewRetryStrategy creates a new RetryStrategy with optional configuration
func NewRetryStrategy(opts ...RetryStrategyOption) *RetryStrategy {
	rs := &RetryStrategy{
		MaxAttempts:       3,
		InitialBackoff:    100 * time.Millisecond,
		MaxBackoff:        30 * time.Second,
		BackoffMultiplier: 2.0,
		EnableJitter:      false,
		RetryableChecker: func(err error) bool {
			return IsRecoverable(err)
		},
	}

	for _, opt := range opts {
		opt(rs)
	}

	return rs
}

// Name returns the strategy identifier
func (rs *RetryStrategy) Name() string {
	return "retry"
}

// CanHandle returns true if this strategy applies to the error
func (rs *RetryStrategy) CanHandle(err error) bool {
	if err == nil {
		return false
	}
	if rs.RetryableChecker != nil {
		return rs.RetryableChecker(err)
	}
	return IsRecoverable(err)
}

// Recover attempts to recover by retrying the operation with exponential backoff
func (rs *RetryStrategy) Recover(fn func() error) error {
	if fn == nil {
		return NewInternal("retry function cannot be nil")
	}

	var lastErr error
	backoff := rs.InitialBackoff

	for attempt := 1; attempt <= rs.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			if rs.logger != nil && attempt > 1 {
				rs.logger.Debug("operation succeeded after retry",
					slog.Int("attempt", attempt),
					slog.Duration("total_backoff", backoff*(time.Duration(attempt-1))),
				)
			}
			return nil
		}

		// Check if error is retryable
		if !rs.CanHandle(err) {
			return err
		}

		lastErr = err

		// If this was the last attempt, don't sleep
		if attempt >= rs.MaxAttempts {
			break
		}

		// Calculate backoff duration for this attempt
		waitDuration := backoff * time.Duration(attempt)
		if waitDuration > rs.MaxBackoff {
			waitDuration = rs.MaxBackoff
		}

		// Apply jitter if enabled
		if rs.EnableJitter {
			jitterFactor := 0.5 + rand.Float64()/2 // 0.5 to 1.0
			waitDuration = time.Duration(float64(waitDuration) * jitterFactor)
		}

		if rs.logger != nil {
			rs.logger.Debug("retrying operation after backoff",
				slog.Int("attempt", attempt),
				slog.Duration("backoff", waitDuration),
				slog.String("error", err.Error()),
			)
		}

		// Wait before retrying
		time.Sleep(waitDuration)
	}

	// All attempts exhausted
	return fmt.Errorf("retry exhausted after %d attempts: %w", rs.MaxAttempts, lastErr)
}

// FallbackStrategy uses a fallback value when operation fails with recoverable error
type FallbackStrategy struct {
	Fallback   interface{}
	OnFallback func(err error) error
	RetryFirst *RetryStrategy
	logger     *slog.Logger
}

// FallbackStrategyOption configures FallbackStrategy
type FallbackStrategyOption func(*FallbackStrategy)

// WithFallbackCallback sets a callback to execute before returning fallback
func WithFallbackCallback(callback func(err error) error) FallbackStrategyOption {
	return func(fs *FallbackStrategy) {
		fs.OnFallback = callback
	}
}

// WithRetryFirst enables retrying before falling back
func WithRetryFirst(retryStrategy *RetryStrategy) FallbackStrategyOption {
	return func(fs *FallbackStrategy) {
		if retryStrategy != nil {
			fs.RetryFirst = retryStrategy
		}
	}
}

// WithFallbackLogger sets the logger for fallback operations
func WithFallbackLogger(logger *slog.Logger) FallbackStrategyOption {
	return func(fs *FallbackStrategy) {
		fs.logger = logger
	}
}

// NewFallbackStrategy creates a new FallbackStrategy
func NewFallbackStrategy(fallback interface{}, opts ...FallbackStrategyOption) *FallbackStrategy {
	fs := &FallbackStrategy{
		Fallback: fallback,
	}

	for _, opt := range opts {
		opt(fs)
	}

	return fs
}

// Name returns the strategy identifier
func (fs *FallbackStrategy) Name() string {
	return "fallback"
}

// CanHandle returns true if this strategy applies to the error
func (fs *FallbackStrategy) CanHandle(err error) bool {
	if err == nil {
		return false
	}
	return IsRecoverable(err)
}

// Recover attempts to recover by using the fallback value
func (fs *FallbackStrategy) Recover(fn func() error) error {
	if fn == nil {
		return NewInternal("fallback function cannot be nil")
	}

	// Try the operation first
	err := fn()
	if err == nil {
		return nil
	}

	// Check if error is recoverable
	if !fs.CanHandle(err) {
		return err
	}

	// If retry is configured, try it first
	if fs.RetryFirst != nil {
		if retryErr := fs.RetryFirst.Recover(fn); retryErr == nil {
			return nil
		}
		// If retry fails, we'll fall back
	}

	// Call callback if provided
	if fs.OnFallback != nil {
		if callbackErr := fs.OnFallback(err); callbackErr != nil {
			return callbackErr
		}
	}

	if fs.logger != nil {
		fs.logger.Warn("using fallback value after operation failed",
			slog.String("error", err.Error()),
			slog.String("error_code", string(Code(err))),
		)
	}

	// Return nil to indicate successful fallback
	return nil
}

// CircuitBreakerState represents the state of a circuit breaker
type CircuitBreakerState string

const (
	// StateClosed: Normal operation, calls are allowed
	StateClosed CircuitBreakerState = "closed"
	// StateOpen: Too many failures, calls are blocked
	StateOpen CircuitBreakerState = "open"
	// StateHalfOpen: Testing if service recovered
	StateHalfOpen CircuitBreakerState = "half-open"
)

// CircuitBreakerStats provides metrics about circuit breaker state
type CircuitBreakerStats struct {
	State                string
	ConsecutiveFailures  int
	TotalAttempts        int
	TotalFailures        int
	TotalSuccesses       int
	LastFailureTime      *time.Time
	StateChangedTime     time.Time
	HalfOpenAttempts     int
}

// CircuitBreaker implements the circuit breaker pattern to prevent cascading failures
type CircuitBreaker struct {
	name               string
	FailureThreshold   int
	ResetTimeout       time.Duration
	HalfOpenMaxCalls   int
	logger             *slog.Logger

	// State tracking
	mu                  sync.RWMutex
	state               CircuitBreakerState
	consecutiveFailures int
	lastFailureTime     *time.Time
	stateChangedTime    time.Time
	halfOpenAttempts    int
	totalAttempts       int
	totalFailures       int
	totalSuccesses      int
}

// CircuitBreakerOption configures CircuitBreaker
type CircuitBreakerOption func(*CircuitBreaker)

// WithCBFailureThreshold sets the failure threshold
func WithCBFailureThreshold(threshold int) CircuitBreakerOption {
	return func(cb *CircuitBreaker) {
		if threshold > 0 {
			cb.FailureThreshold = threshold
		}
	}
}

// WithCBResetTimeout sets the reset timeout
func WithCBResetTimeout(timeout time.Duration) CircuitBreakerOption {
	return func(cb *CircuitBreaker) {
		if timeout > 0 {
			cb.ResetTimeout = timeout
		}
	}
}

// WithCBHalfOpenMaxCalls sets the max calls in half-open state
func WithCBHalfOpenMaxCalls(max int) CircuitBreakerOption {
	return func(cb *CircuitBreaker) {
		if max > 0 {
			cb.HalfOpenMaxCalls = max
		}
	}
}

// WithCBLogger sets the logger for circuit breaker
func WithCBLogger(logger *slog.Logger) CircuitBreakerOption {
	return func(cb *CircuitBreaker) {
		cb.logger = logger
	}
}

// NewCircuitBreaker creates a new CircuitBreaker with optional configuration
func NewCircuitBreaker(name string, opts ...CircuitBreakerOption) *CircuitBreaker {
	now := time.Now()
	cb := &CircuitBreaker{
		name:              name,
		FailureThreshold:  5,
		ResetTimeout:      1 * time.Minute,
		HalfOpenMaxCalls:  3,
		state:             StateClosed,
		stateChangedTime:  now,
	}

	for _, opt := range opts {
		opt(cb)
	}

	return cb
}

// Name returns the strategy identifier
func (cb *CircuitBreaker) Name() string {
	return fmt.Sprintf("circuit-breaker[%s]", cb.name)
}

// CanHandle returns true if this strategy applies to the error
func (cb *CircuitBreaker) CanHandle(err error) bool {
	// Circuit breaker can always handle errors by blocking or allowing based on state
	return true
}

// Recover executes the operation and updates circuit breaker state
func (cb *CircuitBreaker) Recover(fn func() error) error {
	if fn == nil {
		return NewInternal("circuit breaker function cannot be nil")
	}

	cb.mu.Lock()
	state := cb.state
	cb.mu.Unlock()

	// Check if we need to transition from Open to HalfOpen
	if state == StateOpen {
		cb.mu.RLock()
		timeSinceOpen := time.Since(*cb.lastFailureTime)
		cb.mu.RUnlock()

		if timeSinceOpen >= cb.ResetTimeout {
			cb.mu.Lock()
			cb.state = StateHalfOpen
			cb.halfOpenAttempts = 0
			cb.mu.Unlock()
			if cb.logger != nil {
				cb.logger.Info("circuit breaker transitioning to half-open",
					slog.String("breaker", cb.name),
					slog.Duration("time_since_open", timeSinceOpen),
				)
			}
			state = StateHalfOpen
		} else {
			// Circuit still open, reject call
			if cb.logger != nil {
				cb.logger.Warn("circuit breaker is open, rejecting call",
					slog.String("breaker", cb.name),
					slog.Duration("retry_after", cb.ResetTimeout-timeSinceOpen),
				)
			}
			return NewCircuitOpenError(cb.name)
		}
	}

	// Execute the operation
	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.totalAttempts++

	if err == nil {
		cb.totalSuccesses++

		// Handle success
		if cb.state == StateClosed {
			// Already closed, nothing to do
			return nil
		}

		if cb.state == StateHalfOpen {
			cb.halfOpenAttempts++
			if cb.halfOpenAttempts >= cb.HalfOpenMaxCalls {
				// Sufficient successes in half-open, close the circuit
				cb.state = StateClosed
				cb.consecutiveFailures = 0
				cb.stateChangedTime = time.Now()
				if cb.logger != nil {
					cb.logger.Info("circuit breaker closed after successful half-open attempts",
						slog.String("breaker", cb.name),
						slog.Int("successful_attempts", cb.halfOpenAttempts),
					)
				}
			}
		}

		return nil
	}

	cb.totalFailures++

	// Handle failure
	now := time.Now()
	cb.lastFailureTime = &now
	cb.consecutiveFailures++

	if cb.state == StateHalfOpen {
		// Failure in half-open, reopen the circuit
		cb.state = StateOpen
		cb.stateChangedTime = now
		if cb.logger != nil {
			cb.logger.Warn("circuit breaker opened due to failure in half-open state",
				slog.String("breaker", cb.name),
				slog.String("error", err.Error()),
			)
		}
		return NewCircuitOpenError(cb.name)
	}

	// In closed state
	if cb.consecutiveFailures >= cb.FailureThreshold {
		// Open the circuit
		cb.state = StateOpen
		cb.stateChangedTime = now
		if cb.logger != nil {
			cb.logger.Warn("circuit breaker opened due to threshold exceeded",
				slog.String("breaker", cb.name),
				slog.Int("consecutive_failures", cb.consecutiveFailures),
				slog.Int("threshold", cb.FailureThreshold),
			)
		}
		return NewCircuitOpenError(cb.name)
	}

	return err
}

// State returns the current state of the circuit breaker
func (cb *CircuitBreaker) State() CircuitBreakerState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// Stats returns current statistics about the circuit breaker
func (cb *CircuitBreaker) Stats() CircuitBreakerStats {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	var lastFailure *time.Time
	if cb.lastFailureTime != nil {
		t := *cb.lastFailureTime
		lastFailure = &t
	}

	return CircuitBreakerStats{
		State:              string(cb.state),
		ConsecutiveFailures: cb.consecutiveFailures,
		TotalAttempts:      cb.totalAttempts,
		TotalFailures:      cb.totalFailures,
		TotalSuccesses:     cb.totalSuccesses,
		LastFailureTime:    lastFailure,
		StateChangedTime:   cb.stateChangedTime,
		HalfOpenAttempts:   cb.halfOpenAttempts,
	}
}

// Reset manually resets the circuit breaker to closed state
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = StateClosed
	cb.consecutiveFailures = 0
	cb.lastFailureTime = nil
	cb.halfOpenAttempts = 0
	cb.stateChangedTime = time.Now()

	if cb.logger != nil {
		cb.logger.Info("circuit breaker manually reset",
			slog.String("breaker", cb.name),
		)
	}
}
