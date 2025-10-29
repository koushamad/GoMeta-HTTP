package errors

import (
	"fmt"
	"log/slog"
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
