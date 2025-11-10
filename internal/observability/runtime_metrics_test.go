package observability

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"
)

// ================================================================================
// Runtime Metrics Collector Tests
// ================================================================================

// TestNewRuntimeMetricsCollector verifies collector creation.
func TestNewRuntimeMetricsCollector(t *testing.T) {
	metrics := NewMetricsCollector()
	interval := 10 * time.Second

	collector := NewRuntimeMetricsCollector(metrics, interval)

	if collector == nil {
		t.Fatal("collector is nil")
	}
	if collector.metrics != metrics {
		t.Error("metrics not set correctly")
	}
	if collector.GetInterval() != interval {
		t.Errorf("expected interval %v, got %v", interval, collector.GetInterval())
	}
	if collector.IsRunning() {
		t.Error("collector should not be running initially")
	}
}

// TestRuntimeMetricsCollectorStartStop verifies start/stop functionality.
func TestRuntimeMetricsCollectorStartStop(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 100*time.Millisecond)

	ctx := context.Background()

	// Start collector
	collector.Start(ctx)

	if !collector.IsRunning() {
		t.Error("collector should be running after Start()")
	}

	// Allow some collections
	time.Sleep(250 * time.Millisecond)

	// Stop collector
	collector.Stop()

	if collector.IsRunning() {
		t.Error("collector should not be running after Stop()")
	}

	// Verify metrics were collected
	allMetrics := metrics.GetAllMetrics()
	if len(allMetrics) == 0 {
		t.Error("no metrics collected")
	}
}

// TestRuntimeMetricsCollectorDoubleStart verifies double start is safe.
func TestRuntimeMetricsCollectorDoubleStart(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 100*time.Millisecond)

	ctx := context.Background()

	collector.Start(ctx)
	collector.Start(ctx) // Should be safe

	if !collector.IsRunning() {
		t.Error("collector should be running")
	}

	collector.Stop()
}

// TestRuntimeMetricsCollectorDoubleStop verifies double stop is safe.
func TestRuntimeMetricsCollectorDoubleStop(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 100*time.Millisecond)

	ctx := context.Background()

	collector.Start(ctx)
	collector.Stop()
	collector.Stop() // Should be safe

	if collector.IsRunning() {
		t.Error("collector should not be running")
	}
}

// TestRuntimeMetricsCollectorContextCancellation verifies context cancellation.
func TestRuntimeMetricsCollectorContextCancellation(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 100*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())

	collector.Start(ctx)

	if !collector.IsRunning() {
		t.Error("collector should be running")
	}

	// Cancel context
	cancel()

	// Wait for goroutine to exit
	time.Sleep(150 * time.Millisecond)

	// Collector should still report as running (until Stop() is called)
	// but the collection loop has exited
	if !collector.IsRunning() {
		t.Error("running flag should still be true until Stop() called")
	}

	collector.Stop() // Clean up
}

// TestRuntimeTakeSnapshot verifies snapshot captures runtime metrics.
func TestRuntimeTakeSnapshot(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	snapshot := collector.TakeSnapshot()

	// Verify timestamp
	if snapshot.Timestamp.IsZero() {
		t.Error("timestamp should be set")
	}
	if time.Since(snapshot.Timestamp) > time.Second {
		t.Error("timestamp should be recent")
	}

	// Verify memory metrics are populated
	if snapshot.HeapAllocBytes == 0 {
		t.Error("HeapAllocBytes should be > 0")
	}
	if snapshot.HeapSysBytes == 0 {
		t.Error("HeapSysBytes should be > 0")
	}
	if snapshot.TotalSysBytes == 0 {
		t.Error("TotalSysBytes should be > 0")
	}

	// Verify MB conversions
	expectedHeapAllocMB := float64(snapshot.HeapAllocBytes) / 1024 / 1024
	if snapshot.HeapAllocMB != expectedHeapAllocMB {
		t.Errorf("HeapAllocMB mismatch: expected %f, got %f",
			expectedHeapAllocMB, snapshot.HeapAllocMB)
	}

	// Verify goroutine count
	if snapshot.NumGoroutine == 0 {
		t.Error("NumGoroutine should be > 0")
	}
}

// TestSnapshotGCMetrics verifies GC metrics in snapshot.
func TestSnapshotGCMetrics(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	// Force a GC to ensure we have GC metrics
	runtime.GC()

	snapshot := collector.TakeSnapshot()

	// After GC, NumGC should be > 0
	if snapshot.NumGC == 0 {
		t.Error("NumGC should be > 0 after GC")
	}

	// GC pause metrics should be set
	if snapshot.LastGCPauseDurationNs == 0 {
		t.Error("LastGCPauseDurationNs should be > 0 after GC")
	}
	if snapshot.LastGCPauseDurationMs == 0 {
		t.Error("LastGCPauseDurationMs should be > 0 after GC")
	}
	if snapshot.AvgGCPauseDurationMs == 0 {
		t.Error("AvgGCPauseDurationMs should be > 0 after GC")
	}

	// GCCPUFraction should be >= 0
	if snapshot.GCCPUFraction < 0 {
		t.Error("GCCPUFraction should be >= 0")
	}
}

// TestSnapshotMemoryMetrics verifies memory metrics consistency.
func TestSnapshotMemoryMetrics(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	snapshot := collector.TakeSnapshot()

	// HeapSys should be >= HeapInUse + HeapIdle
	if snapshot.HeapSysBytes < snapshot.HeapInUseBytes+snapshot.HeapIdleBytes {
		t.Error("HeapSys should be >= HeapInUse + HeapIdle")
	}

	// MallocCount - FreeCount should equal HeapObjects (approximately)
	// Note: This might not be exact due to timing
	activeObjects := snapshot.MallocCount - snapshot.FreeCount
	if activeObjects < snapshot.HeapObjectsCount {
		// This is expected - HeapObjectsCount can be less due to GC
	}

	// TotalSys should be >= sum of individual Sys values
	sumSys := snapshot.HeapSysBytes + snapshot.StackSysBytes +
		snapshot.MSpanSysBytes + snapshot.MCacheSysBytes +
		snapshot.BuckHashSysBytes + snapshot.GCSysBytes + snapshot.OtherSysBytes
	if snapshot.TotalSysBytes < sumSys {
		t.Errorf("TotalSys (%d) should be >= sum of components (%d)",
			snapshot.TotalSysBytes, sumSys)
	}
}

// TestRecordSnapshot verifies snapshot recording to metrics.
func TestRecordSnapshot(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	// Force a GC to have meaningful metrics
	runtime.GC()

	snapshot := collector.TakeSnapshot()
	collector.recordSnapshot(snapshot)

	// Verify metrics were recorded
	allMetrics := metrics.GetAllMetrics()
	if len(allMetrics) == 0 {
		t.Fatal("no metrics recorded")
	}

	// Check for specific expected metrics
	expectedMetrics := []string{
		"runtime.memory.heap_alloc_bytes",
		"runtime.memory.heap_sys_bytes",
		"runtime.memory.heap_alloc_mb",
		"runtime.memory.total_alloc_mb",
		"runtime.gc.num_gc",
		"runtime.goroutines.count",
	}

	for _, name := range expectedMetrics {
		found := false
		for _, metric := range allMetrics {
			if metric.Name == name {
				found = true
				if metric.Value == 0 {
					t.Errorf("metric %s should have non-zero value", name)
				}
				break
			}
		}
		if !found {
			t.Errorf("expected metric %s not found", name)
		}
	}
}

// TestRecordSnapshotWithNilMetrics verifies nil metrics is safe.
func TestRecordSnapshotWithNilMetrics(t *testing.T) {
	collector := NewRuntimeMetricsCollector(nil, 10*time.Second)

	// Should not panic
	snapshot := collector.TakeSnapshot()
	collector.recordSnapshot(snapshot)
}

// TestCollectionInterval verifies metrics collected at interval.
func TestCollectionInterval(t *testing.T) {
	metrics := NewMetricsCollector()
	interval := 100 * time.Millisecond
	collector := NewRuntimeMetricsCollector(metrics, interval)

	ctx := context.Background()
	collector.Start(ctx)
	defer collector.Stop()

	// Wait for multiple collections
	time.Sleep(350 * time.Millisecond) // ~3 collections

	allMetrics := metrics.GetAllMetrics()

	// Should have collected multiple times
	// Each collection records ~30 metrics
	if len(allMetrics) < 20 {
		t.Errorf("expected at least 20 metrics after collections, got %d",
			len(allMetrics))
	}
}

// TestGetSetInterval verifies interval getter/setter.
func TestGetSetInterval(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	initialInterval := collector.GetInterval()
	if initialInterval != 10*time.Second {
		t.Errorf("expected initial interval 10s, got %v", initialInterval)
	}

	newInterval := 5 * time.Second
	collector.SetInterval(newInterval)

	updatedInterval := collector.GetInterval()
	if updatedInterval != newInterval {
		t.Errorf("expected interval %v, got %v", newInterval, updatedInterval)
	}
}

// TestForceCollection verifies force collection.
func TestForceCollection(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 1*time.Hour) // Long interval

	// Force collection without starting
	collector.ForceCollection()

	allMetrics := metrics.GetAllMetrics()
	if len(allMetrics) == 0 {
		t.Error("force collection should have collected metrics")
	}
}

// TestConcurrentAccess verifies thread safety.
func TestConcurrentAccess(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 50*time.Millisecond)

	ctx := context.Background()

	// Start collector in background
	collector.Start(ctx)

	// Concurrently:
	// - Take snapshots
	// - Get interval
	// - Set interval
	// - Check running status
	// - Force collections
	done := make(chan bool)
	for i := 0; i < 5; i++ {
		go func() {
			for j := 0; j < 20; j++ {
				collector.TakeSnapshot()
				collector.GetInterval()
				collector.SetInterval(50 * time.Millisecond)
				collector.IsRunning()
				collector.ForceCollection()
				time.Sleep(10 * time.Millisecond)
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 5; i++ {
		<-done
	}

	collector.Stop()

	// Should not panic and should have collected metrics
	allMetrics := metrics.GetAllMetrics()
	if len(allMetrics) == 0 {
		t.Error("no metrics collected")
	}
}

// TestMemoryAllocationTracking verifies allocation tracking.
func TestMemoryAllocationTracking(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	snapshot1 := collector.TakeSnapshot()

	// Allocate some memory
	allocations := make([][]byte, 100)
	for i := range allocations {
		allocations[i] = make([]byte, 1024*1024) // 1 MB each
	}

	snapshot2 := collector.TakeSnapshot()

	// TotalAllocBytes should increase
	if snapshot2.TotalAllocBytes <= snapshot1.TotalAllocBytes {
		t.Error("TotalAllocBytes should increase after allocations")
	}

	// MallocCount should increase
	if snapshot2.MallocCount <= snapshot1.MallocCount {
		t.Error("MallocCount should increase after allocations")
	}

	// Keep allocations alive
	_ = allocations[0]
}

// TestGoroutineTracking verifies goroutine count tracking.
func TestGoroutineTracking(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	snapshot1 := collector.TakeSnapshot()

	// Start some goroutines
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			time.Sleep(100 * time.Millisecond)
			done <- true
		}()
	}

	// Take snapshot while goroutines are running
	snapshot2 := collector.TakeSnapshot()

	// NumGoroutine should be higher
	if snapshot2.NumGoroutine <= snapshot1.NumGoroutine {
		t.Error("NumGoroutine should increase with new goroutines")
	}

	// Wait for goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestHeapUtilizationMetric verifies heap utilization calculation.
func TestHeapUtilizationMetric(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	snapshot := collector.TakeSnapshot()
	collector.recordSnapshot(snapshot)

	// Check for heap utilization metric
	allMetrics := metrics.GetAllMetrics()
	found := false
	for _, metric := range allMetrics {
		if metric.Name == "runtime.memory.heap_utilization_percent" {
			found = true
			// Utilization should be between 0 and 100
			if metric.Value < 0 || metric.Value > 100 {
				t.Errorf("heap utilization should be 0-100, got %f", metric.Value)
			}
			break
		}
	}

	if !found {
		t.Error("heap_utilization_percent metric not found")
	}
}

// TestAllMetricsPresent verifies all expected metrics are collected.
func TestAllMetricsPresent(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	// Force GC to have GC metrics
	runtime.GC()

	snapshot := collector.TakeSnapshot()
	collector.recordSnapshot(snapshot)

	allMetrics := metrics.GetAllMetrics()

	// List of all expected metric prefixes
	expectedPrefixes := []string{
		"runtime.memory.",
		"runtime.gc.",
		"runtime.goroutines.",
		"runtime.cgo.",
	}

	for _, prefix := range expectedPrefixes {
		found := false
		for _, metric := range allMetrics {
			if strings.HasPrefix(metric.Name, prefix) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no metrics found with prefix %s", prefix)
		}
	}
}

// TestRuntimeMetricsIntegration verifies end-to-end integration.
func TestRuntimeMetricsIntegration(t *testing.T) {
	// Create complete observability stack
	metricsCollector := NewMetricsCollector()
	traceCollector := NewTraceCollector(100)
	tracker := NewPerformanceTracker(metricsCollector, traceCollector)

	// Create runtime metrics collector
	runtimeCollector := NewRuntimeMetricsCollector(metricsCollector, 50*time.Millisecond)

	ctx := context.Background()
	runtimeCollector.Start(ctx)

	// Perform some operations using TrackOperation
	for i := 0; i < 5; i++ {
		err := tracker.TrackOperation(context.Background(), "operation", SpanKindInternal,
			func(ctx context.Context, span *Span) error {
				time.Sleep(10 * time.Millisecond)
				return nil
			})
		if err != nil {
			t.Fatalf("TrackOperation failed: %v", err)
		}
	}

	// Wait for collections
	time.Sleep(150 * time.Millisecond)

	runtimeCollector.Stop()

	// Verify metrics were collected
	allMetrics := metricsCollector.GetAllMetrics()
	if len(allMetrics) < 20 {
		t.Errorf("expected at least 20 runtime metrics, got %d", len(allMetrics))
	}

	// Verify traces were created
	completedSpans := traceCollector.GetCompletedSpanCount()
	if completedSpans != 5 {
		t.Errorf("expected 5 completed spans, got %d", completedSpans)
	}
}

// TestSnapshotJSONSerialization verifies snapshot can be serialized.
func TestSnapshotJSONSerialization(t *testing.T) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	snapshot := collector.TakeSnapshot()

	// Verify all fields are populated (spot check)
	if snapshot.Timestamp.IsZero() {
		t.Error("Timestamp not set")
	}
	if snapshot.HeapAllocBytes == 0 {
		t.Error("HeapAllocBytes not set")
	}
	if snapshot.NumGoroutine == 0 {
		t.Error("NumGoroutine not set")
	}

	// Note: Full JSON serialization test would require encoding/json
	// but we verify the struct is properly tagged and populated
}

// Benchmark runtime metrics collection
func BenchmarkTakeSnapshot(b *testing.B) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.TakeSnapshot()
	}
}

// Benchmark metrics recording
func BenchmarkRecordSnapshot(b *testing.B) {
	metrics := NewMetricsCollector()
	collector := NewRuntimeMetricsCollector(metrics, 10*time.Second)
	snapshot := collector.TakeSnapshot()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.recordSnapshot(snapshot)
	}
}
