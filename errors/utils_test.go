package errors

import (
	"errors"
	"fmt"
	"testing"
)

// TestCodeExtraction tests extracting error code from errors
func TestCodeExtraction(t *testing.T) {
	err := NewModuleNotFound("test")

	code := Code(err)
	if code != ErrCodeModuleNotFound {
		t.Errorf("expected code %v, got %v", ErrCodeModuleNotFound, code)
	}

	// Test with nil
	if Code(nil) != "" {
		t.Errorf("Code(nil) should return empty string")
	}

	// Test with non-GoMeta error
	stdErr := fmt.Errorf("standard error")
	if Code(stdErr) != "" {
		t.Errorf("Code of standard error should return empty string")
	}
}

// TestCategoryExtraction tests extracting error category
func TestCategoryExtraction(t *testing.T) {
	err := NewFileSystem("read", "/path", "permission denied")

	cat := Category(err)
	if cat != CategoryOperational {
		t.Errorf("expected category %v, got %v", CategoryOperational, cat)
	}
}

// TestGetContextExtraction tests extracting context from errors
func TestGetContextExtraction(t *testing.T) {
	ctx := map[string]interface{}{
		"file":   "/etc/config",
		"line":   42,
		"column": 5,
	}

	err := NewInvalidConfigWithContext(nil, "test", ctx)

	extractedCtx := GetContext(err)
	if extractedCtx["file"] != "/etc/config" {
		t.Errorf("expected file in context")
	}
	if extractedCtx["line"] != 42 {
		t.Errorf("expected line in context")
	}
	if extractedCtx["column"] != 5 {
		t.Errorf("expected column in context")
	}
}

// TestGetContextValueExtraction tests extracting specific context values
func TestGetContextValueExtraction(t *testing.T) {
	err := NewFileSystem("write", "/var/log/app.log", "disk full")

	filePath := GetContextValue(err, "file_path")
	if filePath != "/var/log/app.log" {
		t.Errorf("expected file_path context value")
	}

	operation := GetContextValue(err, "operation")
	if operation != "write" {
		t.Errorf("expected operation context value")
	}

	// Test non-existent key
	if GetContextValue(err, "nonexistent") != nil {
		t.Errorf("non-existent key should return nil")
	}
}

// TestIsTypeMatching tests error type matching
func TestIsTypeMatching(t *testing.T) {
	err := NewInvalidConfig("test config")

	if !IsType(err, ErrCodeInvalidConfig) {
		t.Errorf("should match invalid config type")
	}

	if IsType(err, ErrCodeModuleNotFound) {
		t.Errorf("should not match module not found type")
	}

	if IsType(nil, ErrCodeInvalidConfig) {
		t.Errorf("nil should not match any type")
	}
}

// TestIsTypeWithWrappedError tests type matching with wrapped errors
func TestIsTypeWithWrappedError(t *testing.T) {
	original := fmt.Errorf("file not found")
	wrapped := WrapFileSystem(original, "read", "/path/file.txt")

	if !IsType(wrapped, ErrCodeFileSystem) {
		t.Errorf("should match wrapped error type")
	}
}

// TestIsCategoryMatching tests category matching
func TestIsCategoryMatching(t *testing.T) {
	err := NewDatabase("select", "connection timeout")

	if !IsCategory(err, CategoryExternal) {
		t.Errorf("should match external category")
	}

	if IsCategory(err, CategoryConfiguration) {
		t.Errorf("should not match configuration category")
	}

	if IsCategory(nil, CategoryExternal) {
		t.Errorf("nil should not match any category")
	}
}

// TestIsRecoverableCheck tests recoverable status checking
func TestIsRecoverableCheck(t *testing.T) {
	recErr := NewModuleNotFound("parser")
	if !IsRecoverable(recErr) {
		t.Errorf("module not found should be recoverable")
	}

	nonRecErr := NewInvalidConfig("bad config")
	if IsRecoverable(nonRecErr) {
		t.Errorf("invalid config should not be recoverable")
	}

	if IsRecoverable(nil) {
		t.Errorf("nil should not be recoverable")
	}
}

// TestGetRecoverySuggestionExtraction tests recovery suggestion extraction
func TestGetRecoverySuggestionExtraction(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		suggestion RecoverySuggestion
	}{
		{"NotFound", NewNotFound("Item", "123"), SuggestionFallback},
		{"Database", NewDatabase("query", "timeout"), SuggestionRetry},
		{"InvalidConfig", NewInvalidConfig("test"), SuggestionFailFast},
		{"Internal", NewInternal("crash"), SuggestionFailFast},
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

// TestChainStringGeneration tests error chain string generation
func TestChainStringGeneration(t *testing.T) {
	err1 := fmt.Errorf("root cause")
	err2 := WrapFileSystem(err1, "read", "/file.txt")
	err3 := WrapModuleLoadFailed(err2, "parser")

	chainStr := ChainString(err3)

	if chainStr == "" {
		t.Errorf("chain string should not be empty")
	}

	// Should contain the top-level error
	if !contains(chainStr, "ERR_MODULE_LOAD_FAILED") {
		t.Errorf("chain string should contain module load failed")
	}

	// Should contain the wrapped error
	if !contains(chainStr, "ERR_FILE_SYSTEM") {
		t.Errorf("chain string should contain file system error")
	}

	// Should contain the root cause
	if !contains(chainStr, "root cause") {
		t.Errorf("chain string should contain root cause")
	}
}

// TestEnrichContextAddition tests adding context to errors
func TestEnrichContextAddition(t *testing.T) {
	err := NewModuleNotFound("test")

	enriched := EnrichContext(err, "attempt", 1)

	if GetContextValue(enriched, "attempt") != 1 {
		t.Errorf("should have enriched context")
	}

	// Original context should still exist
	if GetContextValue(enriched, "module") != "test" {
		t.Errorf("should preserve original context")
	}
}

// TestEnrichContextMapAddition tests adding multiple context fields
func TestEnrichContextMapAddition(t *testing.T) {
	err := NewFileSystem("read", "/path/file", "permission denied")

	enrichedCtx := map[string]interface{}{
		"retry_count": 3,
		"retry_at":    "2024-01-01T00:00:00Z",
		"backoff_ms":  1000,
	}

	enriched := EnrichContextMap(err, enrichedCtx)

	if GetContextValue(enriched, "retry_count") != 3 {
		t.Errorf("should have retry_count context")
	}
	if GetContextValue(enriched, "retry_at") != "2024-01-01T00:00:00Z" {
		t.Errorf("should have retry_at context")
	}
	if GetContextValue(enriched, "backoff_ms") != 1000 {
		t.Errorf("should have backoff_ms context")
	}

	// Original context should still exist
	if GetContextValue(enriched, "file_path") != "/path/file" {
		t.Errorf("should preserve original context")
	}
}

// TestEnrichNonGoMetaError tests enriching non-GoMeta errors
func TestEnrichNonGoMetaError(t *testing.T) {
	stdErr := fmt.Errorf("standard error")

	enriched := EnrichContext(stdErr, "key", "value")

	// Non-GoMeta error should be returned unchanged
	if enriched != stdErr {
		t.Errorf("non-GoMeta error should be returned unchanged")
	}
}

// TestEnrichContextMapWithNonGoMetaError tests enriching non-GoMeta errors with map
func TestEnrichContextMapWithNonGoMetaError(t *testing.T) {
	stdErr := fmt.Errorf("standard error")

	enriched := EnrichContextMap(stdErr, map[string]interface{}{
		"key": "value",
	})

	// Non-GoMeta error should be returned unchanged
	if enriched != stdErr {
		t.Errorf("non-GoMeta error should be returned unchanged")
	}
}

// TestMatchErrorWithMultipleCodes tests matching against multiple codes
func TestMatchErrorWithMultipleCodes(t *testing.T) {
	err := NewNotFound("User", "123")

	// Should match if code is in the list
	if !MatchError(err, ErrCodeInvalidConfig, ErrCodeNotFound, ErrCodeInternal) {
		t.Errorf("should match not found in code list")
	}

	// Should not match if code is not in the list
	if MatchError(err, ErrCodeInvalidConfig, ErrCodeModuleNotFound) {
		t.Errorf("should not match if code not in list")
	}

	// Should handle nil error
	if MatchError(nil, ErrCodeNotFound) {
		t.Errorf("nil error should not match")
	}
}

// TestCodeExtractionFromChain tests extracting code from error chain
func TestCodeExtractionFromChain(t *testing.T) {
	err1 := fmt.Errorf("root")
	err2 := WrapFileSystem(err1, "read", "/file")
	err3 := WrapModuleLoadFailed(err2, "loader")

	// Top level should return module load failed
	if Code(err3) != ErrCodeModuleLoadFailed {
		t.Errorf("top level should return module load failed")
	}

	// Unwrap and check file system error
	unwrapped := errors.Unwrap(err3)
	if Code(unwrapped) != ErrCodeFileSystem {
		t.Errorf("unwrapped level should return file system")
	}
}

// TestCodeWithNestedStandardErrors tests Code() with nested standard errors
func TestCodeWithNestedStandardErrors(t *testing.T) {
	err1 := fmt.Errorf("level 1")
	err2 := fmt.Errorf("level 2: %w", err1)
	err3 := fmt.Errorf("level 3: %w", err2)

	// Should return empty string for standard errors
	if Code(err3) != "" {
		t.Errorf("Code() should return empty for standard error chain")
	}
}

// TestCategoryWithNestedStandardErrors tests Category() with nested standard errors
func TestCategoryWithNestedStandardErrors(t *testing.T) {
	err1 := fmt.Errorf("level 1")
	err2 := fmt.Errorf("level 2: %w", err1)

	// Should return empty string for standard errors
	if Category(err2) != "" {
		t.Errorf("Category() should return empty for standard error chain")
	}
}

// TestGetContextWithNestedStandardErrors tests GetContext() with nested standard errors
func TestGetContextWithNestedStandardErrors(t *testing.T) {
	err1 := fmt.Errorf("level 1")
	err2 := fmt.Errorf("level 2: %w", err1)

	// Should return nil for standard errors
	if GetContext(err2) != nil {
		t.Errorf("GetContext() should return nil for standard error chain")
	}
}

// TestGetContextValueWithNilError tests GetContextValue() with nil error
func TestGetContextValueWithNilError(t *testing.T) {
	value := GetContextValue(nil, "key")
	if value != nil {
		t.Errorf("GetContextValue(nil) should return nil")
	}
}

// TestIsTypeWithNestedStandardErrors tests IsType() with nested standard errors
func TestIsTypeWithNestedStandardErrors(t *testing.T) {
	err1 := fmt.Errorf("level 1")
	err2 := fmt.Errorf("level 2: %w", err1)

	// Should return false for standard errors
	if IsType(err2, ErrCodeInternal) {
		t.Errorf("IsType() should return false for standard error chain")
	}
}

// TestIsCategoryWithNestedStandardErrors tests IsCategory() with nested standard errors
func TestIsCategoryWithNestedStandardErrors(t *testing.T) {
	err1 := fmt.Errorf("level 1")
	err2 := fmt.Errorf("level 2: %w", err1)

	// Should return false for standard errors
	if IsCategory(err2, CategoryInternal) {
		t.Errorf("IsCategory() should return false for standard error chain")
	}
}

// TestIsRecoverableWithNestedStandardErrors tests IsRecoverable() with nested standard errors
func TestIsRecoverableWithNestedStandardErrors(t *testing.T) {
	err1 := fmt.Errorf("level 1")
	err2 := fmt.Errorf("level 2: %w", err1)

	// Should return false for standard errors
	if IsRecoverable(err2) {
		t.Errorf("IsRecoverable() should return false for standard error chain")
	}
}

// TestGetRecoverySuggestionWithNilError tests GetRecoverySuggestion() with nil error
func TestGetRecoverySuggestionWithNilError(t *testing.T) {
	suggestion := GetRecoverySuggestion(nil)
	if suggestion != "" {
		t.Errorf("GetRecoverySuggestion(nil) should return empty string")
	}
}

// TestGetRecoverySuggestionWithNestedStandardErrors tests GetRecoverySuggestion() with nested standard errors
func TestGetRecoverySuggestionWithNestedStandardErrors(t *testing.T) {
	err1 := fmt.Errorf("level 1")
	err2 := fmt.Errorf("level 2: %w", err1)

	// Should return empty string for standard errors
	if GetRecoverySuggestion(err2) != "" {
		t.Errorf("GetRecoverySuggestion() should return empty for standard error chain")
	}
}

// TestChainStringWithSingleError tests ChainString() with single error
func TestChainStringWithSingleError(t *testing.T) {
	err := NewInvalidConfig("test error")

	chainStr := ChainString(err)
	if chainStr == "" {
		t.Errorf("ChainString() should return non-empty for single error")
	}

	// Should not contain "caused by" for single error
	if contains(chainStr, "caused by") {
		t.Errorf("ChainString() should not contain 'caused by' for single error")
	}
}

// TestChainStringWithNilError tests ChainString() with nil error
func TestChainStringWithNilError(t *testing.T) {
	chainStr := ChainString(nil)
	if chainStr != "" {
		t.Errorf("ChainString(nil) should return empty string")
	}
}

// TestEnrichContextWithNilError tests EnrichContext() with nil error
func TestEnrichContextWithNilError(t *testing.T) {
	enriched := EnrichContext(nil, "key", "value")
	if enriched != nil {
		t.Errorf("EnrichContext(nil) should return nil")
	}
}

// TestEnrichContextMapWithNilError tests EnrichContextMap() with nil error
func TestEnrichContextMapWithNilError(t *testing.T) {
	enriched := EnrichContextMap(nil, map[string]interface{}{"key": "value"})
	if enriched != nil {
		t.Errorf("EnrichContextMap(nil) should return nil")
	}
}

// Note: contains() helper function is defined in errors_test.go
