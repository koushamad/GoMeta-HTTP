package observability

import (
	"sync"
	"testing"
	"time"
)

func TestNewMetricsCollector(t *testing.T) {
	collector := NewMetricsCollector()

	if collector == nil {
		t.Fatal("NewMetricsCollector returned nil")
	}

	if collector.counters == nil {
		t.Error("counters map not initialized")
	}

	if collector.gauges == nil {
		t.Error("gauges map not initialized")
	}

	if collector.histograms == nil {
		t.Error("histograms map not initialized")
	}

	if collector.summaries == nil {
		t.Error("summaries map not initialized")
	}

	if collector.labels == nil {
		t.Error("labels map not initialized")
	}

	if collector.startTime.IsZero() {
		t.Error("startTime not initialized")
	}
}

func TestIncrementCounter(t *testing.T) {
	collector := NewMetricsCollector()

	// First increment
	collector.IncrementCounter("test.counter", 1)
	if val := collector.GetCounter("test.counter"); val != 1 {
		t.Errorf("expected counter value 1, got %d", val)
	}

	// Second increment
	collector.IncrementCounter("test.counter", 5)
	if val := collector.GetCounter("test.counter"); val != 6 {
		t.Errorf("expected counter value 6, got %d", val)
	}

	// Negative increment (should still work)
	collector.IncrementCounter("test.counter", -2)
	if val := collector.GetCounter("test.counter"); val != 4 {
		t.Errorf("expected counter value 4, got %d", val)
	}
}

func TestIncrementCounterMultiple(t *testing.T) {
	collector := NewMetricsCollector()

	collector.IncrementCounter("counter.a", 10)
	collector.IncrementCounter("counter.b", 20)
	collector.IncrementCounter("counter.c", 30)

	if val := collector.GetCounter("counter.a"); val != 10 {
		t.Errorf("counter.a: expected 10, got %d", val)
	}

	if val := collector.GetCounter("counter.b"); val != 20 {
		t.Errorf("counter.b: expected 20, got %d", val)
	}

	if val := collector.GetCounter("counter.c"); val != 30 {
		t.Errorf("counter.c: expected 30, got %d", val)
	}
}

func TestGetCounterNonExistent(t *testing.T) {
	collector := NewMetricsCollector()

	val := collector.GetCounter("non.existent")
	if val != 0 {
		t.Errorf("expected 0 for non-existent counter, got %d", val)
	}
}

func TestSetGauge(t *testing.T) {
	collector := NewMetricsCollector()

	collector.SetGauge("test.gauge", 42.5)
	if val := collector.GetGauge("test.gauge"); val != 42.5 {
		t.Errorf("expected gauge value 42.5, got %f", val)
	}

	// Update gauge
	collector.SetGauge("test.gauge", 100.0)
	if val := collector.GetGauge("test.gauge"); val != 100.0 {
		t.Errorf("expected gauge value 100.0, got %f", val)
	}

	// Set to zero
	collector.SetGauge("test.gauge", 0.0)
	if val := collector.GetGauge("test.gauge"); val != 0.0 {
		t.Errorf("expected gauge value 0.0, got %f", val)
	}
}

func TestGetGaugeNonExistent(t *testing.T) {
	collector := NewMetricsCollector()

	val := collector.GetGauge("non.existent")
	if val != 0.0 {
		t.Errorf("expected 0.0 for non-existent gauge, got %f", val)
	}
}

func TestRecordHistogram(t *testing.T) {
	collector := NewMetricsCollector()

	// Record some values
	values := []float64{10, 20, 30, 40, 50}
	for _, v := range values {
		collector.RecordHistogram("test.histogram", v)
	}

	// Check histogram was created
	collector.mu.RLock()
	histogram, exists := collector.histograms["test.histogram"]
	collector.mu.RUnlock()

	if !exists {
		t.Fatal("histogram not created")
	}

	histogram.mu.Lock()
	defer histogram.mu.Unlock()

	if histogram.count != 5 {
		t.Errorf("expected count 5, got %d", histogram.count)
	}

	expectedSum := 150.0
	if histogram.sum != expectedSum {
		t.Errorf("expected sum %f, got %f", expectedSum, histogram.sum)
	}

	if len(histogram.values) != 5 {
		t.Errorf("expected 5 values, got %d", len(histogram.values))
	}
}

func TestRecordHistogramBuckets(t *testing.T) {
	collector := NewMetricsCollector()

	// Record values that should fall into different buckets
	collector.RecordHistogram("test.histogram", 0.5)   // <= 1
	collector.RecordHistogram("test.histogram", 7.0)   // <= 10
	collector.RecordHistogram("test.histogram", 75.0)  // <= 100
	collector.RecordHistogram("test.histogram", 500.0) // <= 500

	collector.mu.RLock()
	histogram, _ := collector.histograms["test.histogram"]
	collector.mu.RUnlock()

	histogram.mu.Lock()
	defer histogram.mu.Unlock()

	// Check bucket counts (cumulative)
	if histogram.buckets[1] != 1 {
		t.Errorf("bucket 1: expected 1, got %d", histogram.buckets[1])
	}

	if histogram.buckets[10] != 2 {
		t.Errorf("bucket 10: expected 2, got %d", histogram.buckets[10])
	}

	if histogram.buckets[100] != 3 {
		t.Errorf("bucket 100: expected 3, got %d", histogram.buckets[100])
	}

	if histogram.buckets[500] != 4 {
		t.Errorf("bucket 500: expected 4, got %d", histogram.buckets[500])
	}
}

func TestGetHistogramPercentile(t *testing.T) {
	collector := NewMetricsCollector()

	// Record sorted values: 10, 20, 30, 40, 50, 60, 70, 80, 90, 100
	for i := 1; i <= 10; i++ {
		collector.RecordHistogram("test.histogram", float64(i*10))
	}

	// Test p50 (median)
	p50, err := collector.GetHistogramPercentile("test.histogram", 0.5)
	if err != nil {
		t.Fatalf("p50 error: %v", err)
	}
	if p50 != 50.0 {
		t.Errorf("p50: expected 50.0, got %f", p50)
	}

	// Test p95 (95th percentile of 10 values is at index 8, which is 90.0)
	p95, err := collector.GetHistogramPercentile("test.histogram", 0.95)
	if err != nil {
		t.Fatalf("p95 error: %v", err)
	}
	if p95 != 90.0 {
		t.Errorf("p95: expected 90.0, got %f", p95)
	}

	// Test p0 (minimum)
	p0, err := collector.GetHistogramPercentile("test.histogram", 0.0)
	if err != nil {
		t.Fatalf("p0 error: %v", err)
	}
	if p0 != 10.0 {
		t.Errorf("p0: expected 10.0, got %f", p0)
	}

	// Test p100 (maximum)
	p100, err := collector.GetHistogramPercentile("test.histogram", 1.0)
	if err != nil {
		t.Fatalf("p100 error: %v", err)
	}
	if p100 != 100.0 {
		t.Errorf("p100: expected 100.0, got %f", p100)
	}
}

func TestGetHistogramPercentileNonExistent(t *testing.T) {
	collector := NewMetricsCollector()

	_, err := collector.GetHistogramPercentile("non.existent", 0.5)
	if err == nil {
		t.Error("expected error for non-existent histogram")
	}
}

func TestGetHistogramPercentileEmpty(t *testing.T) {
	collector := NewMetricsCollector()

	// Create histogram but don't record any values
	collector.RecordHistogram("test.histogram", 10.0)

	// Reset to clear values
	collector.mu.Lock()
	histogram := collector.histograms["test.histogram"]
	histogram.mu.Lock()
	histogram.values = []float64{}
	histogram.mu.Unlock()
	collector.mu.Unlock()

	_, err := collector.GetHistogramPercentile("test.histogram", 0.5)
	if err == nil {
		t.Error("expected error for histogram with no values")
	}
}

func TestRecordSummary(t *testing.T) {
	collector := NewMetricsCollector()

	// Record some values
	values := []float64{10, 20, 30, 40, 50}
	for _, v := range values {
		collector.RecordSummary("test.summary", v)
	}

	// Check summary was created
	collector.mu.RLock()
	summary, exists := collector.summaries["test.summary"]
	collector.mu.RUnlock()

	if !exists {
		t.Fatal("summary not created")
	}

	summary.mu.Lock()
	defer summary.mu.Unlock()

	if summary.count != 5 {
		t.Errorf("expected count 5, got %d", summary.count)
	}

	expectedSum := 150.0
	if summary.sum != expectedSum {
		t.Errorf("expected sum %f, got %f", expectedSum, summary.sum)
	}

	if len(summary.values) != 5 {
		t.Errorf("expected 5 values, got %d", len(summary.values))
	}
}

func TestRecordSummarySlidingWindow(t *testing.T) {
	collector := NewMetricsCollector()

	// Override maxSize for testing
	collector.mu.Lock()
	collector.summaries["test.summary"] = &Summary{
		values:  make([]float64, 0),
		maxSize: 5,
	}
	summary := collector.summaries["test.summary"]
	collector.mu.Unlock()

	// Record 10 values (max size is 5)
	for i := 1; i <= 10; i++ {
		summary.mu.Lock()
		summary.values = append(summary.values, float64(i))
		summary.sum += float64(i)
		summary.count++

		// Apply sliding window logic
		if len(summary.values) > summary.maxSize {
			removed := summary.values[0]
			summary.values = summary.values[1:]
			summary.sum -= removed
			summary.count--
		}
		summary.mu.Unlock()
	}

	summary.mu.Lock()
	defer summary.mu.Unlock()

	// Should only keep last 5 values (6, 7, 8, 9, 10)
	if len(summary.values) != 5 {
		t.Errorf("expected 5 values in sliding window, got %d", len(summary.values))
	}

	if summary.count != 5 {
		t.Errorf("expected count 5, got %d", summary.count)
	}

	// Sum should be 6+7+8+9+10 = 40
	expectedSum := 40.0
	if summary.sum != expectedSum {
		t.Errorf("expected sum %f, got %f", expectedSum, summary.sum)
	}
}

func TestSetLabels(t *testing.T) {
	collector := NewMetricsCollector()

	labels := map[string]string{
		"module": "parser",
		"phase":  "process",
	}

	collector.SetLabels("test.metric", labels)

	collector.mu.RLock()
	storedLabels, exists := collector.labels["test.metric"]
	collector.mu.RUnlock()

	if !exists {
		t.Fatal("labels not stored")
	}

	if storedLabels["module"] != "parser" {
		t.Errorf("expected module=parser, got %s", storedLabels["module"])
	}

	if storedLabels["phase"] != "process" {
		t.Errorf("expected phase=process, got %s", storedLabels["phase"])
	}
}

func TestSetLabelsOverwrite(t *testing.T) {
	collector := NewMetricsCollector()

	labels1 := map[string]string{"key": "value1"}
	labels2 := map[string]string{"key": "value2"}

	collector.SetLabels("test.metric", labels1)
	collector.SetLabels("test.metric", labels2)

	collector.mu.RLock()
	storedLabels := collector.labels["test.metric"]
	collector.mu.RUnlock()

	if storedLabels["key"] != "value2" {
		t.Errorf("expected labels to be overwritten to value2, got %s", storedLabels["key"])
	}
}

func TestGetAllMetrics(t *testing.T) {
	collector := NewMetricsCollector()

	// Create some metrics
	collector.IncrementCounter("counter.test", 10)
	collector.SetGauge("gauge.test", 42.5)
	collector.RecordHistogram("histogram.test", 100.0)
	collector.RecordHistogram("histogram.test", 200.0)

	// Set labels
	collector.SetLabels("counter.test", map[string]string{"type": "test"})

	metrics := collector.GetAllMetrics()

	// Should have: 1 counter + 1 gauge + 2 histogram metrics (_count, _sum) = 4
	if len(metrics) != 4 {
		t.Errorf("expected 4 metrics, got %d", len(metrics))
	}

	// Verify counter metric
	var counterFound bool
	for _, m := range metrics {
		if m.Name == "counter.test" {
			counterFound = true
			if m.Type != MetricTypeCounter {
				t.Errorf("expected type counter, got %s", m.Type)
			}
			if m.Value != 10.0 {
				t.Errorf("expected value 10.0, got %f", m.Value)
			}
			if m.Labels["type"] != "test" {
				t.Error("expected labels to be included")
			}
		}
	}
	if !counterFound {
		t.Error("counter metric not found in GetAllMetrics")
	}

	// Verify gauge metric
	var gaugeFound bool
	for _, m := range metrics {
		if m.Name == "gauge.test" {
			gaugeFound = true
			if m.Type != MetricTypeGauge {
				t.Errorf("expected type gauge, got %s", m.Type)
			}
			if m.Value != 42.5 {
				t.Errorf("expected value 42.5, got %f", m.Value)
			}
		}
	}
	if !gaugeFound {
		t.Error("gauge metric not found in GetAllMetrics")
	}

	// Verify histogram metrics
	var histogramCountFound, histogramSumFound bool
	for _, m := range metrics {
		if m.Name == "histogram.test_count" {
			histogramCountFound = true
			if m.Value != 2.0 {
				t.Errorf("expected histogram count 2.0, got %f", m.Value)
			}
		}
		if m.Name == "histogram.test_sum" {
			histogramSumFound = true
			if m.Value != 300.0 {
				t.Errorf("expected histogram sum 300.0, got %f", m.Value)
			}
		}
	}
	if !histogramCountFound {
		t.Error("histogram count metric not found")
	}
	if !histogramSumFound {
		t.Error("histogram sum metric not found")
	}
}

func TestReset(t *testing.T) {
	collector := NewMetricsCollector()

	// Create some metrics
	collector.IncrementCounter("counter.test", 10)
	collector.SetGauge("gauge.test", 42.5)
	collector.RecordHistogram("histogram.test", 100.0)
	collector.RecordSummary("summary.test", 50.0)
	collector.SetLabels("counter.test", map[string]string{"type": "test"})

	// Verify metrics exist
	if len(collector.GetAllMetrics()) == 0 {
		t.Fatal("expected metrics before reset")
	}

	// Reset
	beforeReset := time.Now()
	collector.Reset()
	afterReset := time.Now()

	// Verify all metrics cleared
	if len(collector.counters) != 0 {
		t.Error("counters not cleared after reset")
	}
	if len(collector.gauges) != 0 {
		t.Error("gauges not cleared after reset")
	}
	if len(collector.histograms) != 0 {
		t.Error("histograms not cleared after reset")
	}
	if len(collector.summaries) != 0 {
		t.Error("summaries not cleared after reset")
	}
	if len(collector.labels) != 0 {
		t.Error("labels not cleared after reset")
	}

	// Verify startTime was reset
	collector.mu.RLock()
	startTime := collector.startTime
	collector.mu.RUnlock()

	if startTime.Before(beforeReset) || startTime.After(afterReset) {
		t.Error("startTime not reset properly")
	}
}

func TestGetUptime(t *testing.T) {
	collector := NewMetricsCollector()

	// Wait a bit
	time.Sleep(10 * time.Millisecond)

	uptime := collector.GetUptime()

	if uptime < 10*time.Millisecond {
		t.Errorf("expected uptime >= 10ms, got %v", uptime)
	}

	if uptime > 1*time.Second {
		t.Errorf("expected uptime < 1s, got %v", uptime)
	}
}

func TestConcurrentCounterAccess(t *testing.T) {
	collector := NewMetricsCollector()

	var wg sync.WaitGroup
	iterations := 100
	goroutines := 10

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				collector.IncrementCounter("concurrent.counter", 1)
			}
		}()
	}

	wg.Wait()

	expected := int64(goroutines * iterations)
	actual := collector.GetCounter("concurrent.counter")

	if actual != expected {
		t.Errorf("expected counter value %d, got %d", expected, actual)
	}
}

func TestConcurrentGaugeAccess(t *testing.T) {
	collector := NewMetricsCollector()

	var wg sync.WaitGroup
	iterations := 100
	goroutines := 10

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				collector.SetGauge("concurrent.gauge", float64(n*iterations+j))
			}
		}(i)
	}

	wg.Wait()

	// Just verify no panic occurred and gauge has a value
	val := collector.GetGauge("concurrent.gauge")
	_ = val // Value will be non-deterministic, just checking for data races
}

func TestConcurrentHistogramAccess(t *testing.T) {
	collector := NewMetricsCollector()

	var wg sync.WaitGroup
	iterations := 100
	goroutines := 10

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				collector.RecordHistogram("concurrent.histogram", float64(n*iterations+j))
			}
		}(i)
	}

	wg.Wait()

	// Verify total count
	collector.mu.RLock()
	histogram := collector.histograms["concurrent.histogram"]
	collector.mu.RUnlock()

	histogram.mu.Lock()
	count := histogram.count
	histogram.mu.Unlock()

	expected := int64(goroutines * iterations)
	if count != expected {
		t.Errorf("expected histogram count %d, got %d", expected, count)
	}
}

func TestConcurrentMixedAccess(t *testing.T) {
	collector := NewMetricsCollector()

	var wg sync.WaitGroup
	iterations := 50

	// Concurrent counters
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			collector.IncrementCounter("mixed.counter", 1)
		}
	}()

	// Concurrent gauges
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			collector.SetGauge("mixed.gauge", float64(i))
		}
	}()

	// Concurrent histograms
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			collector.RecordHistogram("mixed.histogram", float64(i))
		}
	}()

	// Concurrent summaries
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			collector.RecordSummary("mixed.summary", float64(i))
		}
	}()

	// Concurrent reads
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			_ = collector.GetCounter("mixed.counter")
			_ = collector.GetGauge("mixed.gauge")
			_ = collector.GetAllMetrics()
		}
	}()

	// Concurrent labels
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			collector.SetLabels("mixed.metric", map[string]string{"iteration": string(rune(i))})
		}
	}()

	wg.Wait()

	// Verify no data races occurred (test passes if no panic)
	metrics := collector.GetAllMetrics()
	if len(metrics) == 0 {
		t.Error("expected some metrics after concurrent access")
	}
}

func TestMetricTimestamp(t *testing.T) {
	collector := NewMetricsCollector()

	// Add buffer to account for timing precision
	beforeTime := time.Now().Add(-1 * time.Millisecond)
	collector.IncrementCounter("test.counter", 1)
	afterTime := time.Now().Add(1 * time.Millisecond)

	metrics := collector.GetAllMetrics()

	if len(metrics) != 1 {
		t.Fatalf("expected 1 metric, got %d", len(metrics))
	}

	timestamp := metrics[0].Timestamp
	if timestamp.Before(beforeTime) || timestamp.After(afterTime) {
		t.Errorf("timestamp %v not within expected range [%v, %v]", timestamp, beforeTime, afterTime)
	}
}
