package reload

import (
	"context"
	"testing"
	"time"
)

func TestNewHealthChecker(t *testing.T) {
	hc := NewHealthChecker()

	if hc == nil {
		t.Fatal("Expected non-nil health checker")
	}

	dhc, ok := hc.(*DefaultHealthChecker)
	if !ok {
		t.Fatal("Expected DefaultHealthChecker type")
	}

	if dhc.healthHistory == nil {
		t.Error("healthHistory map not initialized")
	}

	if dhc.scheduledChecks == nil {
		t.Error("scheduledChecks map not initialized")
	}

	if dhc.maxHistorySize != 50 {
		t.Errorf("Expected maxHistorySize=50, got %d", dhc.maxHistorySize)
	}
}

func TestHealthChecker_CheckHealth(t *testing.T) {
	hc := NewHealthChecker()
	ctx := context.Background()

	healthy, err := hc.CheckHealth(ctx, "test-plugin")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !healthy {
		t.Error("Expected health check to pass")
	}

	// Verify history was recorded
	history := hc.GetHealthHistory("test-plugin")
	if len(history) != 1 {
		t.Errorf("Expected 1 history entry, got %d", len(history))
	}

	if !history[0].Healthy {
		t.Error("Expected healthy status in history")
	}

	if history[0].ResponseTime == 0 {
		t.Error("Expected non-zero response time")
	}
}

func TestHealthChecker_GetHealthHistory_Empty(t *testing.T) {
	hc := NewHealthChecker()

	history := hc.GetHealthHistory("non-existent")
	if len(history) != 0 {
		t.Errorf("Expected empty history, got %d entries", len(history))
	}
}

func TestHealthChecker_ScheduleHealthCheck(t *testing.T) {
	hc := NewHealthChecker()

	// Schedule health checks every 100ms
	hc.ScheduleHealthCheck("test-plugin", 100*time.Millisecond)

	// Wait for a couple of checks to run
	time.Sleep(250 * time.Millisecond)

	// Stop the scheduled checks
	hc.StopHealthCheck("test-plugin")

	// Verify multiple checks were performed
	history := hc.GetHealthHistory("test-plugin")
	if len(history) < 2 {
		t.Errorf("Expected at least 2 health checks, got %d", len(history))
	}
}

func TestHealthChecker_StopHealthCheck(t *testing.T) {
	hc := NewHealthChecker()

	// Schedule health checks
	hc.ScheduleHealthCheck("test-plugin", 50*time.Millisecond)

	// Wait for a check to run
	time.Sleep(100 * time.Millisecond)

	// Stop checks
	hc.StopHealthCheck("test-plugin")

	// Record current count
	history1 := hc.GetHealthHistory("test-plugin")
	count1 := len(history1)

	// Wait a bit
	time.Sleep(200 * time.Millisecond)

	// Count should not have increased (allowing for one possible race condition)
	history2 := hc.GetHealthHistory("test-plugin")
	count2 := len(history2)

	if count2 > count1+1 {
		t.Errorf("Expected count to remain close to %d after stopping, got %d", count1, count2)
	}
}

func TestHealthChecker_ScheduleHealthCheck_ReplaceExisting(t *testing.T) {
	hc := NewHealthChecker()
	dhc := hc.(*DefaultHealthChecker)

	// Schedule first check
	hc.ScheduleHealthCheck("test-plugin", 100*time.Millisecond)

	dhc.mu.RLock()
	count1 := len(dhc.scheduledChecks)
	dhc.mu.RUnlock()

	// Schedule again (should replace)
	hc.ScheduleHealthCheck("test-plugin", 200*time.Millisecond)

	dhc.mu.RLock()
	count2 := len(dhc.scheduledChecks)
	dhc.mu.RUnlock()

	if count2 != count1 {
		t.Errorf("Expected same number of scheduled checks, got %d vs %d", count1, count2)
	}

	// Cleanup
	hc.StopHealthCheck("test-plugin")
}

func TestHealthChecker_HistoryLimit(t *testing.T) {
	hc := NewHealthChecker()
	dhc := hc.(*DefaultHealthChecker)

	// Set small history limit
	dhc.maxHistorySize = 5

	ctx := context.Background()

	// Perform more checks than the limit
	for i := 0; i < 10; i++ {
		hc.CheckHealth(ctx, "test-plugin")
	}

	history := hc.GetHealthHistory("test-plugin")
	if len(history) > dhc.maxHistorySize {
		t.Errorf("Expected history size <= %d, got %d", dhc.maxHistorySize, len(history))
	}
}

func TestHealthCheckResult_Fields(t *testing.T) {
	result := HealthCheckResult{
		Timestamp:    time.Now(),
		Healthy:      true,
		ResponseTime: 100 * time.Millisecond,
		Error:        "",
		Details:      map[string]interface{}{"key": "value"},
	}

	if !result.Healthy {
		t.Error("Expected Healthy=true")
	}

	if result.ResponseTime != 100*time.Millisecond {
		t.Errorf("Expected ResponseTime=100ms, got %v", result.ResponseTime)
	}

	if result.Error != "" {
		t.Errorf("Expected empty error, got '%s'", result.Error)
	}

	if result.Details["key"] != "value" {
		t.Errorf("Expected details[key]='value', got '%v'", result.Details["key"])
	}
}
