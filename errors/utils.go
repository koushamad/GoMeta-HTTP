package errors

import (
	"errors"
	"fmt"
)

// Code extracts the error code from an error
// Returns empty ErrorCode if the error is not a GoMeta error
func Code(err error) ErrorCode {
	if err == nil {
		return ""
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Code()
	}

	// Try to unwrap and recursively check
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		return Code(unwrapped)
	}

	return ""
}

// Category extracts the error category from an error
// Returns empty ErrorCategory if the error is not a GoMeta error
func Category(err error) ErrorCategory {
	if err == nil {
		return ""
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Category()
	}

	// Try to unwrap and recursively check
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		return Category(unwrapped)
	}

	return ""
}

// GetContext extracts context from an error
// Returns nil if the error is not a GoMeta error or has no context
func GetContext(err error) map[string]interface{} {
	if err == nil {
		return nil
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Context()
	}

	// Try to unwrap and recursively check
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		return GetContext(unwrapped)
	}

	return nil
}

// GetContextValue retrieves a specific value from error context
// Returns nil if not found or the error is not a GoMeta error
func GetContextValue(err error, key string) interface{} {
	ctx := GetContext(err)
	if ctx == nil {
		return nil
	}
	return ctx[key]
}

// IsType checks if an error matches a specific error type/code
// Properly handles error wrapping and chaining
func IsType(err error, code ErrorCode) bool {
	if err == nil {
		return false
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Code() == code
	}

	// Try to unwrap and recursively check
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		return IsType(unwrapped, code)
	}

	return false
}

// IsCategory checks if an error matches a specific category
func IsCategory(err error, cat ErrorCategory) bool {
	if err == nil {
		return false
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Category() == cat
	}

	// Try to unwrap and recursively check
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		return IsCategory(unwrapped, cat)
	}

	return false
}

// IsRecoverable checks if an error is marked as recoverable
func IsRecoverable(err error) bool {
	if err == nil {
		return false
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Recoverable()
	}

	// Try to unwrap and recursively check
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		return IsRecoverable(unwrapped)
	}

	return false
}

// GetRecoverySuggestion extracts the recovery suggestion from an error
func GetRecoverySuggestion(err error) RecoverySuggestion {
	if err == nil {
		return ""
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Recovery()
	}

	// Try to unwrap and recursively check
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		return GetRecoverySuggestion(unwrapped)
	}

	return ""
}

// ChainString returns a formatted string showing the full error chain
// Useful for debugging and logging
func ChainString(err error) string {
	if err == nil {
		return ""
	}

	var chain []string
	current := err
	for current != nil {
		chain = append(chain, current.Error())
		current = errors.Unwrap(current)
	}

	if len(chain) == 0 {
		return ""
	}

	result := chain[0]
	for i := 1; i < len(chain); i++ {
		result += fmt.Sprintf("\n  <- caused by: %s", chain[i])
	}

	return result
}

// EnrichContext adds additional context to an existing GoMeta error
// If the error is not a GoMeta error, returns the original error unchanged
func EnrichContext(err error, key string, value interface{}) error {
	if err == nil {
		return err
	}

	var e *Error
	if errors.As(err, &e) {
		return e.WithContext(key, value)
	}

	return err
}

// EnrichContextMap adds multiple context fields to an error
func EnrichContextMap(err error, ctx map[string]interface{}) error {
	if err == nil {
		return err
	}

	var e *Error
	if errors.As(err, &e) {
		for k, v := range ctx {
			e = e.WithContext(k, v).(*Error) // WithContext modifies in-place but also returns the error for chaining
		}
		return e
	}

	return err
}
