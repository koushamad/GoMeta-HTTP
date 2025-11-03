package reload

import (
	"testing"
	"time"
)

func TestNewReloadMetrics(t *testing.T) {
	metrics := NewReloadMetrics()

	if metrics == nil {
		t.Fatal("Expected non-nil reload metrics")
	}

	if metrics.reloadCounts == nil {
		t.Error("reloadCounts map not initialized")
	}

	if metrics.reloadSuccesses == nil {
		t.Error("reloadSuccesses map not initialized")
	}

	if metrics.reloadFailures == nil {
		t.Error("reloadFailures map not initialized")
	}

	if metrics.maxDurationSamples != 100 {
		t.Errorf("Expected maxDurationSamples=100, got %d", metrics.maxDurationSamples)
	}
}

func TestReloadMetrics_RecordReloadStart(t *testing.T) {
	metrics := NewReloadMetrics()

	metrics.RecordReloadStart("test-plugin")

	if metrics.reloadCounts["test-plugin"] != 1 {
		t.Errorf("Expected reload count=1, got %d", metrics.reloadCounts["test-plugin"])
	}

	if _, exists := metrics.lastReloadTime["test-plugin"]; !exists {
		t.Error("Expected last reload time to be recorded")
	}
}

func TestReloadMetrics_RecordReloadSuccess(t *testing.T) {
	metrics := NewReloadMetrics()

	duration := 100 * time.Millisecond
	metrics.RecordReloadSuccess("test-plugin", duration)

	if metrics.reloadSuccesses["test-plugin"] != 1 {
		t.Errorf("Expected success count=1, got %d", metrics.reloadSuccesses["test-plugin"])
	}

	if len(metrics.reloadDurations["test-plugin"]) != 1 {
		t.Errorf("Expected 1 duration recorded, got %d", len(metrics.reloadDurations["test-plugin"]))
	}

	if metrics.reloadDurations["test-plugin"][0] != duration {
		t.Errorf("Expected duration %v, got %v", duration, metrics.reloadDurations["test-plugin"][0])
	}
}

func TestReloadMetrics_RecordReloadFailure(t *testing.T) {
	metrics := NewReloadMetrics()

	metrics.RecordReloadFailure("test-plugin", "test_reason")

	if metrics.reloadFailures["test-plugin"] != 1 {
		t.Errorf("Expected failure count=1, got %d", metrics.reloadFailures["test-plugin"])
	}

	if metrics.failureReasons["test-plugin"]["test_reason"] != 1 {
		t.Errorf("Expected failure reason count=1, got %d",
			metrics.failureReasons["test-plugin"]["test_reason"])
	}
}

func TestReloadMetrics_RecordRollbackSuccess(t *testing.T) {
	metrics := NewReloadMetrics()

	metrics.RecordRollbackSuccess("test-plugin")

	if metrics.rollbackCounts["test-plugin"] != 1 {
		t.Errorf("Expected rollback count=1, got %d", metrics.rollbackCounts["test-plugin"])
	}

	if metrics.rollbackSuccesses["test-plugin"] != 1 {
		t.Errorf("Expected rollback success count=1, got %d", metrics.rollbackSuccesses["test-plugin"])
	}
}

func TestReloadMetrics_RecordRollbackFailure(t *testing.T) {
	metrics := NewReloadMetrics()

	metrics.RecordRollbackFailure("test-plugin")

	if metrics.rollbackCounts["test-plugin"] != 1 {
		t.Errorf("Expected rollback count=1, got %d", metrics.rollbackCounts["test-plugin"])
	}

	if metrics.rollbackFailures["test-plugin"] != 1 {
		t.Errorf("Expected rollback failure count=1, got %d", metrics.rollbackFailures["test-plugin"])
	}
}

func TestReloadMetrics_GetMetrics(t *testing.T) {
	metrics := NewReloadMetrics()

	// Record some test data
	metrics.RecordReloadStart("test-plugin")
	metrics.RecordReloadSuccess("test-plugin", 100*time.Millisecond)

	result := metrics.GetMetrics()

	if result == nil {
		t.Fatal("Expected non-nil metrics result")
	}

	expectedKeys := []string{
		"total_reloads",
		"total_successes",
		"total_failures",
		"total_rollbacks",
		"watch_errors",
		"success_rate",
		"average_duration_ms",
		"by_plugin",
		"failure_reasons",
	}

	for _, key := range expectedKeys {
		if _, exists := result[key]; !exists {
			t.Errorf("Expected metric key '%s' not found", key)
		}
	}
}

func TestReloadMetrics_GetPluginMetrics(t *testing.T) {
	metrics := NewReloadMetrics()

	// Record some test data
	metrics.RecordReloadStart("test-plugin")
	metrics.RecordReloadSuccess("test-plugin", 100*time.Millisecond)
	metrics.RecordReloadFailure("test-plugin", "test_reason")

	result := metrics.GetPluginMetrics("test-plugin")

	if result == nil {
		t.Fatal("Expected non-nil plugin metrics")
	}

	expectedKeys := []string{
		"reload_count",
		"success_count",
		"failure_count",
		"rollback_count",
		"success_rate",
		"average_duration_ms",
		"last_reload",
		"time_since_last_reload_seconds",
		"failure_reasons",
	}

	for _, key := range expectedKeys {
		if _, exists := result[key]; !exists {
			t.Errorf("Expected metric key '%s' not found", key)
		}
	}
}

func TestReloadMetrics_CalculateSuccessRate(t *testing.T) {
	metrics := NewReloadMetrics()

	// No data - should be 0
	rate := metrics.calculateSuccessRate()
	if rate != 0.0 {
		t.Errorf("Expected success rate 0.0, got %f", rate)
	}

	// 2 successes, 1 failure = 66.67%
	metrics.reloadCounts["test-plugin"] = 3
	metrics.reloadSuccesses["test-plugin"] = 2
	metrics.reloadFailures["test-plugin"] = 1

	rate = metrics.calculateSuccessRate()
	expected := 66.66666666666666 // 2/3 * 100
	if rate < expected-0.1 || rate > expected+0.1 {
		t.Errorf("Expected success rate ~%.2f, got %f", expected, rate)
	}
}

func TestReloadMetrics_CalculateAverageDuration(t *testing.T) {
	metrics := NewReloadMetrics()

	// No data - should be 0
	avg := metrics.calculateAverageDuration()
	if avg != 0.0 {
		t.Errorf("Expected average duration 0.0, got %f", avg)
	}

	// Add some durations
	metrics.reloadDurations["test-plugin"] = []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		300 * time.Millisecond,
	}

	avg = metrics.calculateAverageDuration()
	expected := 200.0 // (100 + 200 + 300) / 3
	if avg != expected {
		t.Errorf("Expected average duration %f, got %f", expected, avg)
	}
}

func TestReloadMetrics_DurationSamplesLimit(t *testing.T) {
	metrics := NewReloadMetrics()
	metrics.maxDurationSamples = 5 // Set small limit for testing

	// Add more durations than the limit
	for i := 0; i < 10; i++ {
		metrics.RecordReloadSuccess("test-plugin", time.Duration(i)*time.Millisecond)
	}

	// Should only keep the last 5
	if len(metrics.reloadDurations["test-plugin"]) > metrics.maxDurationSamples {
		t.Errorf("Expected at most %d duration samples, got %d",
			metrics.maxDurationSamples, len(metrics.reloadDurations["test-plugin"]))
	}
}

func TestReloadMetrics_Reset(t *testing.T) {
	metrics := NewReloadMetrics()

	// Add some data
	metrics.RecordReloadStart("test-plugin")
	metrics.RecordReloadSuccess("test-plugin", 100*time.Millisecond)
	metrics.RecordReloadFailure("test-plugin", "test_reason")
	metrics.RecordWatchError("test_error")

	// Reset
	metrics.Reset()

	// Verify all data cleared
	if len(metrics.reloadCounts) != 0 {
		t.Errorf("Expected empty reloadCounts, got %d entries", len(metrics.reloadCounts))
	}

	if metrics.watchErrors != 0 {
		t.Errorf("Expected watchErrors=0, got %d", metrics.watchErrors)
	}
}

func TestReloadMetrics_ResetPlugin(t *testing.T) {
	metrics := NewReloadMetrics()

	// Add data for multiple plugins
	metrics.RecordReloadStart("plugin1")
	metrics.RecordReloadStart("plugin2")

	// Reset one plugin
	metrics.ResetPlugin("plugin1")

	// Verify plugin1 data cleared
	if _, exists := metrics.reloadCounts["plugin1"]; exists {
		t.Error("Expected plugin1 data to be cleared")
	}

	// Verify plugin2 data still exists
	if _, exists := metrics.reloadCounts["plugin2"]; !exists {
		t.Error("Expected plugin2 data to still exist")
	}
}
