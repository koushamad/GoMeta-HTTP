package errors

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kousha/gometa/internal/observability"
)

// ================================================================================
// Error Observability Integration Tests
// ================================================================================

// TestNewObservabilityIntegration verifies integration creation.
func TestNewObservabilityIntegration(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(100)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	if integration == nil {
		t.Fatal("integration is nil")
	}
	if integration.tracker != tracker {
		t.Error("tracker not set correctly")
	}
	if integration.metrics != metrics {
		t.Error("metrics not set correctly")
	}
	if !integration.IsEnabled() {
		t.Error("integration should be enabled by default")
	}
}

// TestNewObservabilityIntegrationNilTracker verifies nil tracker handling.
func TestNewObservabilityIntegrationNilTracker(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	if integration == nil {
		t.Fatal("integration is nil")
	}
	if integration.tracker != nil {
		t.Error("tracker should be nil")
	}
	if integration.metrics != nil {
		t.Error("metrics should be nil when tracker is nil")
	}
}

// TestEnableDisable verifies enable/disable functionality.
func TestEnableDisable(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	if !integration.IsEnabled() {
		t.Error("should be enabled by default")
	}

	integration.Disable()
	if integration.IsEnabled() {
		t.Error("should be disabled after Disable()")
	}

	integration.Enable()
	if !integration.IsEnabled() {
		t.Error("should be enabled after Enable()")
	}
}

// TestTrackError verifies error tracking.
func TestTrackError(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(100)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()
	err := NewInvalidConfig("test config error")

	integration.TrackError(ctx, err)

	// Verify metrics were recorded
	totalCount := metrics.GetCounter("errors.total.count")
	if totalCount != 1 {
		t.Errorf("expected total count 1, got %d", totalCount)
	}

	typeCount := metrics.GetCounter("errors.invalid_config.count")
	if typeCount != 1 {
		t.Errorf("expected invalid_config count 1, got %d", typeCount)
	}

	// Verify error stats
	stats, ok := integration.GetErrorStats("invalid_config")
	if !ok {
		t.Fatal("error stats not found")
	}
	if stats.Count != 1 {
		t.Errorf("expected count 1, got %d", stats.Count)
	}
	if stats.ErrorType != "invalid_config" {
		t.Errorf("expected invalid_config, got %s", stats.ErrorType)
	}
}

// TestTrackMultipleErrors verifies tracking multiple errors.
func TestTrackMultipleErrors(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(100)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()

	// Track multiple errors of different types
	integration.TrackError(ctx, NewInvalidConfig("error 1"))
	integration.TrackError(ctx, NewInvalidConfig("error 2"))
	integration.TrackError(ctx, NewInvalidInput("field", "error 3"))
	integration.TrackError(ctx, NewInvalidInput("field", "error 4"))
	integration.TrackError(ctx, NewInvalidInput("field", "error 5"))

	// Verify total count
	totalCount := metrics.GetCounter("errors.total.count")
	if totalCount != 5 {
		t.Errorf("expected total count 5, got %d", totalCount)
	}

	// Verify by type
	configCount := metrics.GetCounter("errors.invalid_config.count")
	if configCount != 2 {
		t.Errorf("expected invalid_config count 2, got %d", configCount)
	}

	inputCount := metrics.GetCounter("errors.invalid_input.count")
	if inputCount != 3 {
		t.Errorf("expected invalid_input count 3, got %d", inputCount)
	}

	// Verify stats
	configStats, _ := integration.GetErrorStats("invalid_config")
	if configStats.Count != 2 {
		t.Errorf("expected config count 2, got %d", configStats.Count)
	}

	inputStats, _ := integration.GetErrorStats("invalid_input")
	if inputStats.Count != 3 {
		t.Errorf("expected input count 3, got %d", inputStats.Count)
	}
}

// TestTrackErrorWithTrace verifies trace correlation.
func TestTrackErrorWithTrace(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(100)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()

	// Track operation with error
	err := tracker.TrackOperation(ctx, "test.operation", observability.SpanKindInternal,
		func(ctx context.Context, span *observability.Span) error {
			testErr := NewInvalidInput("field", "test error")
			integration.TrackError(ctx, testErr)
			return testErr
		})

	if err == nil {
		t.Fatal("expected error from operation")
	}

	// Verify error stats have trace ID
	stats, ok := integration.GetErrorStats("invalid_input")
	if !ok {
		t.Fatal("error stats not found")
	}

	if len(stats.SampleTraces) == 0 {
		t.Error("expected sample traces to be recorded")
	}
}

// TestTrackErrorDisabled verifies disabled tracking.
func TestTrackErrorDisabled(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(100)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)
	integration.Disable()

	ctx := context.Background()
	err := NewInvalidConfig("test error")

	integration.TrackError(ctx, err)

	// Metrics should not be recorded when disabled
	totalCount := metrics.GetCounter("errors.total.count")
	if totalCount != 0 {
		t.Errorf("expected total count 0 when disabled, got %d", totalCount)
	}
}

// TestTrackNilError verifies nil error handling.
func TestTrackNilError(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(100)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()

	// Should not panic
	integration.TrackError(ctx, nil)

	// Metrics should not be recorded for nil
	totalCount := metrics.GetCounter("errors.total.count")
	if totalCount != 0 {
		t.Errorf("expected total count 0 for nil error, got %d", totalCount)
	}
}

// TestGetAllErrorStats verifies retrieving all stats.
func TestGetAllErrorStats(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	ctx := context.Background()

	// Track different error types
	integration.TrackError(ctx, NewInvalidConfig("error 1"))
	integration.TrackError(ctx, NewInvalidInput("field", "error 2"))
	integration.TrackError(ctx, NewInternal("error 3"))

	allStats := integration.GetAllErrorStats()

	if len(allStats) != 3 {
		t.Fatalf("expected 3 error types, got %d", len(allStats))
	}

	// Verify each type exists
	if _, ok := allStats["invalid_config"]; !ok {
		t.Error("invalid_config not found in all stats")
	}
	if _, ok := allStats["invalid_input"]; !ok {
		t.Error("invalid_input not found in all stats")
	}
	if _, ok := allStats["internal_error"]; !ok {
		t.Error("internal_error not found in all stats")
	}
}

// TestResetStats verifies stats reset.
func TestResetStats(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	ctx := context.Background()

	// Track errors
	integration.TrackError(ctx, NewInvalidConfig("error 1"))
	integration.TrackError(ctx, NewInvalidInput("field", "error 2"))

	allStats := integration.GetAllErrorStats()
	if len(allStats) != 2 {
		t.Fatalf("expected 2 error types, got %d", len(allStats))
	}

	// Reset
	integration.ResetStats()

	allStats = integration.GetAllErrorStats()
	if len(allStats) != 0 {
		t.Errorf("expected 0 error types after reset, got %d", len(allStats))
	}
}

// TestGetTopErrors verifies top errors retrieval.
func TestGetTopErrors(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	ctx := context.Background()

	// Track errors with different frequencies
	for i := 0; i < 10; i++ {
		integration.TrackError(ctx, NewInvalidInput("field", "error"))
	}
	for i := 0; i < 5; i++ {
		integration.TrackError(ctx, NewInvalidConfig("error"))
	}
	for i := 0; i < 2; i++ {
		integration.TrackError(ctx, NewInternal("error"))
	}

	topErrors := integration.GetTopErrors(3)

	if len(topErrors) != 3 {
		t.Fatalf("expected 3 top errors, got %d", len(topErrors))
	}

	// Verify ordering by count
	if topErrors[0].ErrorType != "invalid_input" || topErrors[0].Count != 10 {
		t.Error("first top error should be invalid_input with count 10")
	}
	if topErrors[1].ErrorType != "invalid_config" || topErrors[1].Count != 5 {
		t.Error("second top error should be invalid_config with count 5")
	}
	if topErrors[2].ErrorType != "internal_error" || topErrors[2].Count != 2 {
		t.Error("third top error should be internal_error with count 2")
	}
}

// TestGetTopErrorsLessThanTotal verifies top errors with limit > actual.
func TestGetTopErrorsLessThanTotal(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	ctx := context.Background()

	// Track only 2 error types
	integration.TrackError(ctx, NewInvalidInput("field", "error"))
	integration.TrackError(ctx, NewInvalidConfig("error"))

	// Request top 5
	topErrors := integration.GetTopErrors(5)

	// Should return only 2
	if len(topErrors) != 2 {
		t.Errorf("expected 2 top errors, got %d", len(topErrors))
	}
}

// TestGetErrorRate verifies error rate calculation.
func TestGetErrorRate(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	ctx := context.Background()

	// Track errors
	for i := 0; i < 10; i++ {
		integration.TrackError(ctx, NewInvalidInput("field", "error"))
	}

	// Calculate rate over 1 second
	rate := integration.GetErrorRate("invalid_input", 1*time.Second)

	// Should be 10 errors per second
	if rate != 10.0 {
		t.Errorf("expected rate 10.0, got %f", rate)
	}
}

// TestGetErrorRateAllTypes verifies rate for all error types.
func TestGetErrorRateAllTypes(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	ctx := context.Background()

	// Track different error types
	for i := 0; i < 5; i++ {
		integration.TrackError(ctx, NewInvalidInput("field", "error"))
	}
	for i := 0; i < 5; i++ {
		integration.TrackError(ctx, NewInvalidConfig("error"))
	}

	// Calculate rate for all types (empty string)
	rate := integration.GetErrorRate("", 1*time.Second)

	// Should be 10 errors per second total
	if rate != 10.0 {
		t.Errorf("expected rate 10.0, got %f", rate)
	}
}

// TestGlobalIntegration verifies global integration.
func TestGlobalIntegration(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(100)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	SetGlobalIntegration(integration)

	retrieved := GetGlobalIntegration()
	if retrieved != integration {
		t.Error("global integration not set correctly")
	}

	// Test Track convenience function
	ctx := context.Background()
	err := NewInvalidConfig("test error")

	Track(ctx, err)

	// Verify error was tracked
	stats, ok := integration.GetErrorStats("invalid_config")
	if !ok {
		t.Error("error not tracked via global Track()")
	}
	if stats.Count != 1 {
		t.Errorf("expected count 1, got %d", stats.Count)
	}
}

// TestClassifyError verifies error classification.
func TestClassifyError(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		expectedType string
	}{
		{"InvalidConfigError", NewInvalidConfig("test"), "invalid_config"},
		{"ModuleNotFoundError", NewModuleNotFound("test"), "module_not_found"},
		{"NotFoundError", NewNotFound("resource", "test"), "not_found"},
		{"InvalidInputError", NewInvalidInput("field", "test"), "invalid_input"},
		{"InternalError", NewInternal("test"), "internal_error"},
		{"DatabaseError", NewDatabase("operation", "test"), "database_error"},
		{"FileSystemError", NewFileSystem("operation", "path", "test"), "filesystem_error"},
		{"UnauthorizedError", NewUnauthorized("test"), "unauthorized"},
		{"ValidationError", NewValidationFailed("subject", "test"), "validation_error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errorType := classifyError(tt.err)
			if errorType != tt.expectedType {
				t.Errorf("expected %s, got %s", tt.expectedType, errorType)
			}
		})
	}
}

// TestConcurrentErrorTracking verifies thread safety.
func TestConcurrentErrorTracking(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(10000)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()

	// Track errors concurrently
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				integration.TrackError(ctx, NewInvalidInput("field", "concurrent error"))
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify count
	stats, ok := integration.GetErrorStats("invalid_input")
	if !ok {
		t.Fatal("error stats not found")
	}
	if stats.Count != 1000 {
		t.Errorf("expected count 1000, got %d", stats.Count)
	}

	totalCount := metrics.GetCounter("errors.total.count")
	if totalCount != 1000 {
		t.Errorf("expected total count 1000, got %d", totalCount)
	}
}

// Benchmark error tracking
func BenchmarkTrackError(b *testing.B) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(10000)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()
	err := NewInvalidInput("field", "benchmark error")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		integration.TrackError(ctx, err)
	}
}

// Benchmark error tracking with trace
func BenchmarkTrackErrorWithTrace(b *testing.B) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(10000)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	ctx := observability.WithTraceContext(context.Background(), "trace123", "span456")
	err := NewInvalidInput("field", "benchmark error")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		integration.TrackError(ctx, err)
	}
}

// TestClassifyError_WrappedErrors verifies error classification with wrapped errors.
func TestClassifyError_WrappedErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "wrapped invalid_config",
			err:      fmt.Errorf("module 'test' process: %w", NewInvalidConfig("test config error")),
			expected: "invalid_config",
		},
		{
			name:     "wrapped internal_error",
			err:      fmt.Errorf("module 'test' process: %w", NewInternal("test internal error")),
			expected: "internal_error",
		},
		{
			name:     "double wrapped invalid_config",
			err:      fmt.Errorf("outer: %w", fmt.Errorf("module 'test' process: %w", NewInvalidConfig("test"))),
			expected: "invalid_config",
		},
		{
			name:     "wrapped invalid_input with nested invalid_config",
			err:      NewInvalidInput("field", fmt.Sprintf("%v", NewInvalidConfig("nested"))),
			expected: "invalid_input", // String conversion breaks chain
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := classifyError(tt.err)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}
