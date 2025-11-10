package manager

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kousha/gometa/internal/observability"
)

// ================================================================================
// Observability Integration Tests
// ================================================================================

// TestNewObservabilityIntegration verifies integration creation
func TestNewObservabilityIntegration(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	integration := NewObservabilityIntegration(tracker)

	if integration == nil {
		t.Fatal("integration is nil")
	}
	if !integration.IsEnabled() {
		t.Error("integration should be enabled with valid tracker")
	}
	if integration.GetTracker() != tracker {
		t.Error("tracker not set correctly")
	}
}

// TestNewObservabilityIntegration_NilTracker verifies nil tracker handling
func TestNewObservabilityIntegration_NilTracker(t *testing.T) {
	integration := NewObservabilityIntegration(nil)

	if integration == nil {
		t.Fatal("integration is nil")
	}
	if integration.IsEnabled() {
		t.Error("integration should be disabled with nil tracker")
	}
}

// TestTrackPluginLoad verifies plugin load tracking
func TestTrackPluginLoad(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)
	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()
	called := false

	err := integration.TrackPluginLoad(ctx, "test-plugin", func(ctx context.Context) error {
		called = true
		return nil
	})

	if err != nil {
		t.Fatalf("TrackPluginLoad failed: %v", err)
	}
	if !called {
		t.Error("load function not called")
	}

	// Verify metrics recorded
	totalMetric := metrics.GetCounter("plugin.load.test-plugin.total")
	if totalMetric != 1 {
		t.Errorf("expected 1 load, got %d", totalMetric)
	}

	// Verify span created
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 span, got %d", traces.GetCompletedSpanCount())
	}
}

// TestTrackPluginLoad_WithError verifies error propagation
func TestTrackPluginLoad_WithError(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)
	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()
	testError := errors.New("load failed")

	err := integration.TrackPluginLoad(ctx, "test-plugin", func(ctx context.Context) error {
		return testError
	})

	if err != testError {
		t.Fatalf("expected test error, got %v", err)
	}

	// Verify failure metrics
	failureMetric := metrics.GetCounter("plugin.load.test-plugin.failure")
	if failureMetric != 1 {
		t.Errorf("expected 1 failure, got %d", failureMetric)
	}

	// Verify span has error
	spans := traces.GetAllSpans()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	if spans[0].Status != observability.SpanStatusError {
		t.Error("span should have error status")
	}
}

// TestTrackPluginLoad_DisabledIntegration verifies disabled integration
func TestTrackPluginLoad_DisabledIntegration(t *testing.T) {
	integration := NewObservabilityIntegration(nil)
	ctx := context.Background()
	called := false

	err := integration.TrackPluginLoad(ctx, "test-plugin", func(ctx context.Context) error {
		called = true
		return nil
	})

	if err != nil {
		t.Fatalf("TrackPluginLoad failed: %v", err)
	}
	if !called {
		t.Error("load function not called even when disabled")
	}
}

// TestTrackPluginStart verifies plugin start tracking
func TestTrackPluginStart(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)
	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()
	err := integration.TrackPluginStart(ctx, "test-plugin", func(ctx context.Context) error {
		return nil
	})

	if err != nil {
		t.Fatalf("TrackPluginStart failed: %v", err)
	}

	// Verify metrics
	totalMetric := metrics.GetCounter("plugin.start.test-plugin.total")
	if totalMetric != 1 {
		t.Errorf("expected 1 start, got %d", totalMetric)
	}

	// Verify span created
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 span, got %d", traces.GetCompletedSpanCount())
	}
}

// TestTrackPluginStop verifies plugin stop tracking
func TestTrackPluginStop(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)
	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()
	err := integration.TrackPluginStop(ctx, "test-plugin", func(ctx context.Context) error {
		return nil
	})

	if err != nil {
		t.Fatalf("TrackPluginStop failed: %v", err)
	}

	// Verify metrics
	totalMetric := metrics.GetCounter("plugin.stop.test-plugin.total")
	if totalMetric != 1 {
		t.Errorf("expected 1 stop, got %d", totalMetric)
	}
}

// TestTrackPluginCall verifies plugin RPC call tracking
func TestTrackPluginCall(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)
	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()
	err := integration.TrackPluginCall(ctx, "test-plugin", "Validate", func(ctx context.Context) error {
		return nil
	})

	if err != nil {
		t.Fatalf("TrackPluginCall failed: %v", err)
	}

	// Verify metrics
	totalMetric := metrics.GetCounter("plugin.call.test-plugin.Validate.total")
	if totalMetric != 1 {
		t.Errorf("expected 1 call, got %d", totalMetric)
	}

	// Verify span has correct attributes
	spans := traces.GetAllSpans()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}

	span := spans[0]
	if span.Kind != observability.SpanKindClient {
		t.Errorf("expected client span, got %v", span.Kind)
	}

	// Check attributes
	if pluginName, ok := span.Attributes["plugin.name"].(string); !ok || pluginName != "test-plugin" {
		t.Error("plugin.name attribute not set correctly")
	}
	if method, ok := span.Attributes["plugin.method"].(string); !ok || method != "Validate" {
		t.Error("plugin.method attribute not set correctly")
	}
}

// TestTrackPluginHealthCheck verifies health check tracking
func TestTrackPluginHealthCheck(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)
	integration := NewObservabilityIntegration(tracker)

	ctx := context.Background()
	err := integration.TrackPluginHealthCheck(ctx, "test-plugin", func(ctx context.Context) error {
		return nil
	})

	if err != nil {
		t.Fatalf("TrackPluginHealthCheck failed: %v", err)
	}

	// Verify metrics
	totalMetric := metrics.GetCounter("plugin.health.test-plugin.total")
	if totalMetric != 1 {
		t.Errorf("expected 1 health check, got %d", totalMetric)
	}
}

// TestRecordPluginMetrics verifies metric recording
func TestRecordPluginMetrics(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	tracker := observability.NewPerformanceTracker(metrics, nil)
	integration := NewObservabilityIntegration(tracker)

	// Mock plugin metrics
	pluginMetrics := map[string]interface{}{
		"load_count":       5,
		"avg_load_time_ms": int64(100),
		"operations": map[string]interface{}{
			"validate": map[string]interface{}{
				"count":       10,
				"avg_time_ms": int64(50),
			},
		},
		"total_errors": int64(2),
	}

	integration.RecordPluginMetrics("test-plugin", pluginMetrics)

	// Verify metrics were recorded
	loadsMetric := metrics.GetCounter("plugin.test-plugin.loads")
	if loadsMetric != 5 {
		t.Errorf("expected 5 loads, got %d", loadsMetric)
	}

	errorsMetric := metrics.GetCounter("plugin.test-plugin.errors")
	if errorsMetric != 2 {
		t.Errorf("expected 2 errors, got %d", errorsMetric)
	}
}

// TestMeasurePluginLatency verifies latency measurement
func TestMeasurePluginLatency(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	tracker := observability.NewPerformanceTracker(metrics, nil)
	integration := NewObservabilityIntegration(tracker)

	duration, err := integration.MeasurePluginLatency("test-plugin", "process", func() error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})

	if err != nil {
		t.Fatalf("MeasurePluginLatency failed: %v", err)
	}

	if duration < 10*time.Millisecond {
		t.Errorf("expected duration >= 10ms, got %v", duration)
	}

	// Verify histogram recorded (histogram creates multiple metrics with suffixes)
	allMetrics := metrics.GetAllMetrics()
	found := false
	for _, metric := range allMetrics {
		if strings.Contains(metric.Name, "plugin.test-plugin.process.latency") {
			found = true
			break
		}
	}
	if !found {
		t.Error("latency metric not recorded")
	}
}

// TestMeasurePluginLatency_WithError verifies error propagation
func TestMeasurePluginLatency_WithError(t *testing.T) {
	metrics := observability.NewMetricsCollector()
	tracker := observability.NewPerformanceTracker(metrics, nil)
	integration := NewObservabilityIntegration(tracker)

	testError := errors.New("operation failed")
	duration, err := integration.MeasurePluginLatency("test-plugin", "process", func() error {
		return testError
	})

	if err != testError {
		t.Fatalf("expected test error, got %v", err)
	}

	if duration == 0 {
		t.Error("duration should be measured even on error")
	}
}

// ================================================================================
// PluginManagerObservability Tests
// ================================================================================

// TestWrapManagerWithObservability verifies manager wrapping
func TestWrapManagerWithObservability(t *testing.T) {
	config := DefaultManagerConfig()
	manager := New(config)

	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	wrapped := WrapManagerWithObservability(manager, tracker)

	if wrapped == nil {
		t.Fatal("wrapped manager is nil")
	}
	if wrapped.GetManager() != manager {
		t.Error("manager not set correctly")
	}
	if wrapped.GetIntegration() == nil {
		t.Error("integration not set")
	}
}

// mockPlugin is a test plugin implementation
type mockPlugin struct {
	name      string
	loadFunc  func() error
	startFunc func() error
	stopFunc  func() error
}

func (m *mockPlugin) Name() string {
	return m.name
}

func (m *mockPlugin) Version() string {
	return "1.0.0"
}

func (m *mockPlugin) Capabilities() []string {
	return []string{"test"}
}

func (m *mockPlugin) Dependencies() []string {
	return []string{}
}

func (m *mockPlugin) Load() error {
	if m.loadFunc != nil {
		return m.loadFunc()
	}
	return nil
}

func (m *mockPlugin) Start() error {
	if m.startFunc != nil {
		return m.startFunc()
	}
	return nil
}

func (m *mockPlugin) Stop() error {
	if m.stopFunc != nil {
		return m.stopFunc()
	}
	return nil
}

func (m *mockPlugin) Health() error {
	return nil
}

// TestLoadPlugin_WithObservability verifies load operation tracking
func TestLoadPlugin_WithObservability(t *testing.T) {
	config := DefaultManagerConfig()
	manager := New(config)

	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	wrapped := WrapManagerWithObservability(manager, tracker)

	// Register a mock plugin
	plugin := &mockPlugin{
		name: "test-plugin",
		loadFunc: func() error {
			time.Sleep(5 * time.Millisecond)
			return nil
		},
	}
	manager.Register(plugin)

	// Load the plugin with tracking
	ctx := context.Background()
	err := wrapped.LoadPlugin(ctx, "test-plugin")

	if err != nil {
		t.Fatalf("LoadPlugin failed: %v", err)
	}

	// Verify metrics recorded
	totalMetric := metrics.GetCounter("plugin.load.test-plugin.total")
	if totalMetric != 1 {
		t.Errorf("expected 1 load, got %d", totalMetric)
	}

	// Verify span created
	if traces.GetCompletedSpanCount() != 1 {
		t.Errorf("expected 1 span, got %d", traces.GetCompletedSpanCount())
	}
}

// TestStartPlugin_WithObservability verifies start operation tracking
func TestStartPlugin_WithObservability(t *testing.T) {
	config := DefaultManagerConfig()
	manager := New(config)

	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	wrapped := WrapManagerWithObservability(manager, tracker)

	// Register a mock plugin
	plugin := &mockPlugin{
		name: "test-plugin",
	}
	manager.Register(plugin)

	// Start the plugin with tracking
	ctx := context.Background()
	err := wrapped.StartPlugin(ctx, "test-plugin")

	if err != nil {
		t.Fatalf("StartPlugin failed: %v", err)
	}

	// Verify metrics recorded
	totalMetric := metrics.GetCounter("plugin.start.test-plugin.total")
	if totalMetric != 1 {
		t.Errorf("expected 1 start, got %d", totalMetric)
	}
}

// TestStopPlugin_WithObservability verifies stop operation tracking
func TestStopPlugin_WithObservability(t *testing.T) {
	config := DefaultManagerConfig()
	manager := New(config)

	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	wrapped := WrapManagerWithObservability(manager, tracker)

	// Register and start a mock plugin
	plugin := &mockPlugin{
		name: "test-plugin",
	}
	manager.Register(plugin)
	manager.lifecycle.Start("test-plugin")

	// Stop the plugin with tracking
	ctx := context.Background()
	err := wrapped.StopPlugin(ctx, "test-plugin")

	if err != nil {
		t.Fatalf("StopPlugin failed: %v", err)
	}

	// Verify metrics recorded
	totalMetric := metrics.GetCounter("plugin.stop.test-plugin.total")
	if totalMetric != 1 {
		t.Errorf("expected 1 stop, got %d", totalMetric)
	}
}

// TestLoadPlugin_NotFound verifies error when plugin not found
func TestLoadPlugin_NotFound(t *testing.T) {
	config := DefaultManagerConfig()
	manager := New(config)

	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	wrapped := WrapManagerWithObservability(manager, tracker)

	// Try to load non-existent plugin
	ctx := context.Background()
	err := wrapped.LoadPlugin(ctx, "non-existent")

	if err == nil {
		t.Fatal("expected error for non-existent plugin")
	}

	// Verify failure was tracked
	failureMetric := metrics.GetCounter("plugin.load.non-existent.failure")
	if failureMetric != 1 {
		t.Errorf("expected 1 failure, got %d", failureMetric)
	}
}

// TestSyncMetrics verifies metric synchronization
func TestSyncMetrics(t *testing.T) {
	config := DefaultManagerConfig()
	manager := New(config)

	metrics := observability.NewMetricsCollector()
	tracker := observability.NewPerformanceTracker(metrics, nil)

	wrapped := WrapManagerWithObservability(manager, tracker)

	// Register a plugin and record some metrics
	plugin := &mockPlugin{
		name: "test-plugin",
	}
	manager.Register(plugin)
	manager.metrics.RecordLoadTime("test-plugin", 100*time.Millisecond)
	manager.metrics.RecordExecTime("test-plugin", "process", 50*time.Millisecond)

	// Sync metrics
	wrapped.SyncMetrics()

	// Verify metrics were synced
	loadsMetric := metrics.GetCounter("plugin.test-plugin.loads")
	if loadsMetric == 0 {
		t.Error("loads metric not synced")
	}
}

// TestFullPluginLifecycle_WithObservability verifies complete lifecycle
func TestFullPluginLifecycle_WithObservability(t *testing.T) {
	config := DefaultManagerConfig()
	manager := New(config)

	metrics := observability.NewMetricsCollector()
	traces := observability.NewTraceCollector(0)
	tracker := observability.NewPerformanceTracker(metrics, traces)

	wrapped := WrapManagerWithObservability(manager, tracker)

	// Register plugin
	plugin := &mockPlugin{
		name: "test-plugin",
	}
	manager.Register(plugin)

	ctx := context.Background()

	// Load
	if err := wrapped.LoadPlugin(ctx, "test-plugin"); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// Start
	if err := wrapped.StartPlugin(ctx, "test-plugin"); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Stop
	if err := wrapped.StopPlugin(ctx, "test-plugin"); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	// Verify all operations were tracked
	if traces.GetCompletedSpanCount() != 3 {
		t.Errorf("expected 3 spans, got %d", traces.GetCompletedSpanCount())
	}

	// Verify metrics
	loadTotal := metrics.GetCounter("plugin.load.test-plugin.total")
	startTotal := metrics.GetCounter("plugin.start.test-plugin.total")
	stopTotal := metrics.GetCounter("plugin.stop.test-plugin.total")

	if loadTotal != 1 || startTotal != 1 || stopTotal != 1 {
		t.Errorf("expected 1 of each operation, got load=%d start=%d stop=%d", loadTotal, startTotal, stopTotal)
	}
}
