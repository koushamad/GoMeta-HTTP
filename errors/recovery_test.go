package errors

import (
	"fmt"
	"log/slog"
	"os"
	"testing"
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
