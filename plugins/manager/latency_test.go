package manager

import (
	"testing"
	"time"
)

// TestRecordUnloadTime tests recording unload latency
func TestRecordUnloadTime(t *testing.T) {
	mc := NewMetricsCollector()

	// Record multiple unload times
	testPlugin := "test-plugin"
	durations := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		150 * time.Millisecond,
	}

	for _, d := range durations {
		mc.RecordUnloadTime(testPlugin, d)
	}

	// Verify metrics were recorded
	metrics := mc.GetAllLatencyMetrics(testPlugin)
	unloadMetrics, ok := metrics["unload"].(map[string]interface{})
	if !ok {
		t.Fatal("expected unload metrics to be present")
	}

	count := unloadMetrics["count"].(int)
	if count != len(durations) {
		t.Errorf("expected count %d, got %d", len(durations), count)
	}

	// Check that average is reasonable
	avgMs := unloadMetrics["avg_ms"].(float64)
	if avgMs < 100 || avgMs > 200 {
		t.Errorf("expected average between 100-200ms, got %.2f", avgMs)
	}
}

// TestRecordReloadTime tests recording reload latency
func TestRecordReloadTime(t *testing.T) {
	mc := NewMetricsCollector()

	// Record multiple reload times
	testPlugin := "test-plugin"
	durations := []time.Duration{
		500 * time.Millisecond,
		600 * time.Millisecond,
		550 * time.Millisecond,
	}

	for _, d := range durations {
		mc.RecordReloadTime(testPlugin, d)
	}

	// Verify metrics were recorded
	metrics := mc.GetAllLatencyMetrics(testPlugin)
	reloadMetrics, ok := metrics["reload"].(map[string]interface{})
	if !ok {
		t.Fatal("expected reload metrics to be present")
	}

	count := reloadMetrics["count"].(int)
	if count != len(durations) {
		t.Errorf("expected count %d, got %d", len(durations), count)
	}

	// Check that average is reasonable
	avgMs := reloadMetrics["avg_ms"].(float64)
	if avgMs < 500 || avgMs > 600 {
		t.Errorf("expected average between 500-600ms, got %.2f", avgMs)
	}
}

// TestGetLatencyPercentiles tests percentile calculation for various operation types
func TestGetLatencyPercentiles(t *testing.T) {
	mc := NewMetricsCollector()
	testPlugin := "test-plugin"

	// Test load latency percentiles
	t.Run("LoadLatency", func(t *testing.T) {
		// Record 100 samples with known distribution
		for i := 0; i < 100; i++ {
			duration := time.Duration(i+1) * time.Millisecond
			mc.RecordLoadTime(testPlugin, duration)
		}

		percentiles := mc.GetLatencyPercentiles(testPlugin, "load")

		// Verify percentile values
		if percentiles["count"] != 100 {
			t.Errorf("expected count 100, got %.0f", percentiles["count"])
		}

		// p50 should be around 50ms
		if p50 := percentiles["p50"]; p50 < 45 || p50 > 55 {
			t.Errorf("expected p50 around 50ms, got %.2f", p50)
		}

		// p95 should be around 95ms
		if p95 := percentiles["p95"]; p95 < 90 || p95 > 100 {
			t.Errorf("expected p95 around 95ms, got %.2f", p95)
		}

		// p99 should be around 99ms
		if p99 := percentiles["p99"]; p99 < 95 || p99 > 105 {
			t.Errorf("expected p99 around 99ms, got %.2f", p99)
		}

		// Min should be 1ms
		if min := percentiles["min"]; min < 0.9 || min > 1.1 {
			t.Errorf("expected min around 1ms, got %.2f", min)
		}

		// Max should be 100ms
		if max := percentiles["max"]; max < 99 || max > 101 {
			t.Errorf("expected max around 100ms, got %.2f", max)
		}
	})

	// Test unload latency percentiles
	t.Run("UnloadLatency", func(t *testing.T) {
		mc2 := NewMetricsCollector()
		testPlugin2 := "unload-test-plugin"

		// Record samples
		for i := 0; i < 50; i++ {
			duration := time.Duration(i+10) * time.Millisecond
			mc2.RecordUnloadTime(testPlugin2, duration)
		}

		percentiles := mc2.GetLatencyPercentiles(testPlugin2, "unload")

		if percentiles["count"] != 50 {
			t.Errorf("expected count 50, got %.0f", percentiles["count"])
		}

		// Verify p50 is reasonable
		if p50 := percentiles["p50"]; p50 < 30 || p50 > 40 {
			t.Errorf("expected p50 between 30-40ms, got %.2f", p50)
		}
	})

	// Test reload latency percentiles
	t.Run("ReloadLatency", func(t *testing.T) {
		mc3 := NewMetricsCollector()
		testPlugin3 := "reload-test-plugin"

		// Record samples
		for i := 0; i < 50; i++ {
			duration := time.Duration(i+100) * time.Millisecond
			mc3.RecordReloadTime(testPlugin3, duration)
		}

		percentiles := mc3.GetLatencyPercentiles(testPlugin3, "reload")

		if percentiles["count"] != 50 {
			t.Errorf("expected count 50, got %.0f", percentiles["count"])
		}

		// Verify p95 is reasonable
		if p95 := percentiles["p95"]; p95 < 140 || p95 > 150 {
			t.Errorf("expected p95 between 140-150ms, got %.2f", p95)
		}
	})

	// Test exec operation latency percentiles
	t.Run("ExecLatency", func(t *testing.T) {
		mc4 := NewMetricsCollector()
		testPlugin4 := "exec-test-plugin"

		// Record samples
		for i := 0; i < 30; i++ {
			duration := time.Duration(i+5) * time.Millisecond
			mc4.RecordExecTime(testPlugin4, "start", duration)
		}

		percentiles := mc4.GetLatencyPercentiles(testPlugin4, "start")

		if percentiles["count"] != 30 {
			t.Errorf("expected count 30, got %.0f", percentiles["count"])
		}
	})
}

// TestGetLatencyPercentilesEmpty tests percentile calculation with no data
func TestGetLatencyPercentilesEmpty(t *testing.T) {
	mc := NewMetricsCollector()

	percentiles := mc.GetLatencyPercentiles("nonexistent-plugin", "load")

	// Should return zeros for all percentiles
	if percentiles["count"] != 0 {
		t.Errorf("expected count 0, got %.0f", percentiles["count"])
	}
	if percentiles["p50"] != 0 {
		t.Errorf("expected p50 0, got %.0f", percentiles["p50"])
	}
	if percentiles["p95"] != 0 {
		t.Errorf("expected p95 0, got %.0f", percentiles["p95"])
	}
	if percentiles["p99"] != 0 {
		t.Errorf("expected p99 0, got %.0f", percentiles["p99"])
	}
}

// TestGetAllLatencyMetrics tests comprehensive latency metrics retrieval
func TestGetAllLatencyMetrics(t *testing.T) {
	mc := NewMetricsCollector()
	testPlugin := "comprehensive-test-plugin"

	// Record various operation types
	mc.RecordLoadTime(testPlugin, 100*time.Millisecond)
	mc.RecordLoadTime(testPlugin, 150*time.Millisecond)

	mc.RecordUnloadTime(testPlugin, 50*time.Millisecond)
	mc.RecordUnloadTime(testPlugin, 75*time.Millisecond)

	mc.RecordReloadTime(testPlugin, 500*time.Millisecond)
	mc.RecordReloadTime(testPlugin, 600*time.Millisecond)

	mc.RecordExecTime(testPlugin, "start", 200*time.Millisecond)
	mc.RecordExecTime(testPlugin, "start", 250*time.Millisecond)

	mc.RecordExecTime(testPlugin, "stop", 100*time.Millisecond)
	mc.RecordExecTime(testPlugin, "stop", 120*time.Millisecond)

	// Get all metrics
	metrics := mc.GetAllLatencyMetrics(testPlugin)

	// Verify plugin name
	if pluginName := metrics["plugin"].(string); pluginName != testPlugin {
		t.Errorf("expected plugin name %s, got %s", testPlugin, pluginName)
	}

	// Verify load metrics
	loadMetrics, ok := metrics["load"].(map[string]interface{})
	if !ok {
		t.Fatal("expected load metrics")
	}
	if loadMetrics["count"].(int) != 2 {
		t.Errorf("expected load count 2, got %v", loadMetrics["count"])
	}

	// Verify unload metrics
	unloadMetrics, ok := metrics["unload"].(map[string]interface{})
	if !ok {
		t.Fatal("expected unload metrics")
	}
	if unloadMetrics["count"].(int) != 2 {
		t.Errorf("expected unload count 2, got %v", unloadMetrics["count"])
	}

	// Verify reload metrics
	reloadMetrics, ok := metrics["reload"].(map[string]interface{})
	if !ok {
		t.Fatal("expected reload metrics")
	}
	if reloadMetrics["count"].(int) != 2 {
		t.Errorf("expected reload count 2, got %v", reloadMetrics["count"])
	}

	// Verify exec operations
	operations, ok := metrics["operations"].(map[string]interface{})
	if !ok {
		t.Fatal("expected operations metrics")
	}

	startMetrics, ok := operations["start"].(map[string]interface{})
	if !ok {
		t.Fatal("expected start operation metrics")
	}
	if startMetrics["count"].(int) != 2 {
		t.Errorf("expected start count 2, got %v", startMetrics["count"])
	}

	stopMetrics, ok := operations["stop"].(map[string]interface{})
	if !ok {
		t.Fatal("expected stop operation metrics")
	}
	if stopMetrics["count"].(int) != 2 {
		t.Errorf("expected stop count 2, got %v", stopMetrics["count"])
	}
}

// TestLatencyMetricsReset tests that reset clears latency data
func TestLatencyMetricsReset(t *testing.T) {
	mc := NewMetricsCollector()
	testPlugin := "reset-test-plugin"

	// Record some data
	mc.RecordLoadTime(testPlugin, 100*time.Millisecond)
	mc.RecordUnloadTime(testPlugin, 50*time.Millisecond)
	mc.RecordReloadTime(testPlugin, 500*time.Millisecond)

	// Verify data exists
	metrics := mc.GetAllLatencyMetrics(testPlugin)
	if _, ok := metrics["load"]; !ok {
		t.Fatal("expected load metrics before reset")
	}

	// Reset
	mc.Reset()

	// Verify data is cleared
	metricsAfter := mc.GetAllLatencyMetrics(testPlugin)
	if _, ok := metricsAfter["load"]; ok {
		t.Error("expected load metrics to be cleared after reset")
	}
	if _, ok := metricsAfter["unload"]; ok {
		t.Error("expected unload metrics to be cleared after reset")
	}
	if _, ok := metricsAfter["reload"]; ok {
		t.Error("expected reload metrics to be cleared after reset")
	}
}

// TestLatencyMetricsMaxSize tests that only last 100 measurements are kept
func TestLatencyMetricsMaxSize(t *testing.T) {
	mc := NewMetricsCollector()
	testPlugin := "maxsize-test-plugin"

	// Record more than 100 samples
	for i := 0; i < 150; i++ {
		mc.RecordLoadTime(testPlugin, time.Duration(i+1)*time.Millisecond)
	}

	// Should only have last 100
	percentiles := mc.GetLatencyPercentiles(testPlugin, "load")
	if percentiles["count"] != 100 {
		t.Errorf("expected count 100 (max size), got %.0f", percentiles["count"])
	}

	// Min should be 51ms (first 50 were dropped)
	if min := percentiles["min"]; min < 50 || min > 52 {
		t.Errorf("expected min around 51ms (oldest dropped), got %.2f", min)
	}

	// Max should be 150ms
	if max := percentiles["max"]; max < 149 || max > 151 {
		t.Errorf("expected max around 150ms, got %.2f", max)
	}
}

// TestSortDurations tests the duration sorting helper
func TestSortDurations(t *testing.T) {
	durations := []time.Duration{
		500 * time.Millisecond,
		100 * time.Millisecond,
		300 * time.Millisecond,
		200 * time.Millisecond,
		400 * time.Millisecond,
	}

	sortDurations(durations)

	// Verify sorted order
	expected := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		300 * time.Millisecond,
		400 * time.Millisecond,
		500 * time.Millisecond,
	}

	for i, d := range durations {
		if d != expected[i] {
			t.Errorf("at index %d: expected %v, got %v", i, expected[i], d)
		}
	}
}

// TestCalculatePercentile tests percentile calculation
func TestCalculatePercentile(t *testing.T) {
	// Create a sorted slice of durations
	durations := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond,
		60 * time.Millisecond,
		70 * time.Millisecond,
		80 * time.Millisecond,
		90 * time.Millisecond,
		100 * time.Millisecond,
	}

	tests := []struct {
		name       string
		percentile float64
		expected   time.Duration
		tolerance  time.Duration
	}{
		{"p0", 0.0, 10 * time.Millisecond, 1 * time.Millisecond},
		{"p50", 0.5, 55 * time.Millisecond, 5 * time.Millisecond},
		{"p90", 0.9, 91 * time.Millisecond, 5 * time.Millisecond},
		{"p100", 1.0, 100 * time.Millisecond, 1 * time.Millisecond},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculatePercentile(durations, tt.percentile)
			diff := result - tt.expected
			if diff < 0 {
				diff = -diff
			}
			if diff > tt.tolerance {
				t.Errorf("expected %v (±%v), got %v", tt.expected, tt.tolerance, result)
			}
		})
	}
}

// TestCalculatePercentileEmpty tests percentile calculation with empty slice
func TestCalculatePercentileEmpty(t *testing.T) {
	durations := []time.Duration{}
	result := calculatePercentile(durations, 0.5)
	if result != 0 {
		t.Errorf("expected 0 for empty slice, got %v", result)
	}
}

// TestManagerUnregisterLatency tests that manager records unload latency
func TestManagerUnregisterLatency(t *testing.T) {
	config := DefaultManagerConfig()
	config.EnableMetrics = true
	manager := New(config)

	// Create and register a mock plugin
	plugin := &MockPlugin{
		name:         "latency-test-plugin",
		version:      "1.0.0",
		dependencies: []string{},
		capabilities: []string{"test"},
	}

	if err := manager.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Unregister and verify latency was recorded
	if err := manager.Unregister(plugin.Name()); err != nil {
		t.Fatalf("failed to unregister plugin: %v", err)
	}

	// Check that unload latency was recorded
	metrics := manager.metrics.GetAllLatencyMetrics(plugin.Name())
	if _, ok := metrics["unload"]; !ok {
		t.Error("expected unload latency to be recorded")
	}
}

// TestManagerRestartLatency tests that manager records reload latency
func TestManagerRestartLatency(t *testing.T) {
	config := DefaultManagerConfig()
	config.EnableMetrics = true
	manager := New(config)

	// Create and register a mock plugin
	plugin := &MockPlugin{
		name:         "restart-test-plugin",
		version:      "1.0.0",
		dependencies: []string{},
		capabilities: []string{"test"},
	}

	if err := manager.Register(plugin); err != nil {
		t.Fatalf("failed to register plugin: %v", err)
	}

	// Start the plugin first
	if err := manager.Start(plugin.Name()); err != nil {
		t.Fatalf("failed to start plugin: %v", err)
	}

	// Restart and verify reload latency was recorded
	if err := manager.Restart(plugin.Name()); err != nil {
		t.Fatalf("failed to restart plugin: %v", err)
	}

	// Check that reload latency was recorded
	metrics := manager.metrics.GetAllLatencyMetrics(plugin.Name())
	if _, ok := metrics["reload"]; !ok {
		t.Error("expected reload latency to be recorded")
	}
}

// TestConcurrentLatencyRecording tests thread-safety of latency recording
func TestConcurrentLatencyRecording(t *testing.T) {
	mc := NewMetricsCollector()
	testPlugin := "concurrent-test-plugin"

	// Record metrics concurrently
	done := make(chan bool, 4)

	// Concurrent load recordings
	go func() {
		for i := 0; i < 100; i++ {
			mc.RecordLoadTime(testPlugin, time.Duration(i+1)*time.Millisecond)
		}
		done <- true
	}()

	// Concurrent unload recordings
	go func() {
		for i := 0; i < 100; i++ {
			mc.RecordUnloadTime(testPlugin, time.Duration(i+1)*time.Millisecond)
		}
		done <- true
	}()

	// Concurrent reload recordings
	go func() {
		for i := 0; i < 100; i++ {
			mc.RecordReloadTime(testPlugin, time.Duration(i+1)*time.Millisecond)
		}
		done <- true
	}()

	// Concurrent exec recordings
	go func() {
		for i := 0; i < 100; i++ {
			mc.RecordExecTime(testPlugin, "test", time.Duration(i+1)*time.Millisecond)
		}
		done <- true
	}()

	// Wait for all goroutines
	for i := 0; i < 4; i++ {
		<-done
	}

	// Verify data integrity - should have 100 of each (but max kept is 100)
	metrics := mc.GetAllLatencyMetrics(testPlugin)

	if loadMetrics, ok := metrics["load"].(map[string]interface{}); ok {
		if count := loadMetrics["count"].(int); count != 100 {
			t.Errorf("expected 100 load samples, got %d", count)
		}
	} else {
		t.Error("expected load metrics")
	}

	if unloadMetrics, ok := metrics["unload"].(map[string]interface{}); ok {
		if count := unloadMetrics["count"].(int); count != 100 {
			t.Errorf("expected 100 unload samples, got %d", count)
		}
	} else {
		t.Error("expected unload metrics")
	}

	if reloadMetrics, ok := metrics["reload"].(map[string]interface{}); ok {
		if count := reloadMetrics["count"].(int); count != 100 {
			t.Errorf("expected 100 reload samples, got %d", count)
		}
	} else {
		t.Error("expected reload metrics")
	}
}
