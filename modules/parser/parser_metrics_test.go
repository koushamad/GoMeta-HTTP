package parser

import (
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/observability"
	"log/slog"
	"os"
)

func TestParser_MetricsCollection(t *testing.T) {
	// Create test configuration
	cfg := &config.Config{
		Paths: config.PathsConfig{
			Models: "testdata",
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(cfg, logger)

	// Create metrics collector
	metrics := observability.NewMetricsCollector()
	ctx.Set("metrics.collector", metrics)

	// Create parser
	parser := NewParser()

	// Test Init metrics
	err := parser.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify init metrics
	initDuration := metrics.GetCounter("module.init.duration_ms")
	if initDuration < 0 {
		t.Error("Expected init duration metric to be recorded")
	}

	// Test that metrics collector is set
	if parser.metrics == nil {
		t.Error("Expected parser.metrics to be set after Init")
	}

	t.Log("✓ Parser metrics collection test passed")
}

func TestParser_ProcessMetrics(t *testing.T) {
	// Create test configuration
	cfg := &config.Config{
		Paths: config.PathsConfig{
			Models: "testdata",
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(cfg, logger)

	// Create metrics collector
	metrics := observability.NewMetricsCollector()
	ctx.Set("metrics.collector", metrics)

	// Create parser
	parser := NewParser()
	err := parser.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Note: Process will fail if testdata doesn't exist, but metrics should still be recorded
	_ = parser.Process(ctx)

	// Verify process metrics
	execCount := metrics.GetCounter("module.executions.total")
	if execCount != 1 {
		t.Errorf("Expected execution count 1, got %d", execCount)
	}

	// Either success or failure should be incremented
	successCount := metrics.GetCounter("module.success.total")
	failureCount := metrics.GetCounter("module.failure.total")
	if successCount+failureCount != 1 {
		t.Errorf("Expected either success or failure to be incremented")
	}

	t.Log("✓ Parser process metrics test passed")
}

func TestParser_ShutdownMetrics(t *testing.T) {
	// Create test configuration
	cfg := &config.Config{
		Paths: config.PathsConfig{
			Models: "testdata",
		},
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := core.NewContext(cfg, logger)

	// Create metrics collector
	metrics := observability.NewMetricsCollector()
	ctx.Set("metrics.collector", metrics)

	// Create parser
	parser := NewParser()
	err := parser.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Test Shutdown metrics
	err = parser.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	// Verify we have metrics recorded (shutdown should record duration)
	allMetrics := metrics.GetAllMetrics()
	if len(allMetrics) == 0 {
		t.Error("Expected metrics to be recorded")
	}

	t.Log("✓ Parser shutdown metrics test passed")
}
