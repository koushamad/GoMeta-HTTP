package observability

import (
	"testing"
	"time"
)

// ================================================================================
// Configuration Tests
// ================================================================================

// TestDefaultConfig verifies default configuration
func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config == nil {
		t.Fatal("config is nil")
	}
	if !config.Enabled {
		t.Error("observability should be enabled by default")
	}
	if !config.Metrics.Enabled {
		t.Error("metrics should be enabled by default")
	}
	if !config.Tracing.Enabled {
		t.Error("tracing should be enabled by default")
	}
	if config.Tracing.SamplingRate != 1.0 {
		t.Errorf("expected 100%% sampling, got %f", config.Tracing.SamplingRate)
	}
	if !config.Dashboard.Enabled {
		t.Error("dashboard should be enabled by default")
	}
	if config.Export.HTTPServer.Enabled {
		t.Error("HTTP server should be disabled by default")
	}
}

// TestProductionConfig verifies production configuration
func TestProductionConfig(t *testing.T) {
	config := ProductionConfig()

	if config == nil {
		t.Fatal("config is nil")
	}
	if config.Tracing.SamplingRate != 0.1 {
		t.Errorf("expected 10%% sampling for production, got %f", config.Tracing.SamplingRate)
	}
	if !config.Export.HTTPServer.Enabled {
		t.Error("HTTP server should be enabled in production")
	}
	if config.Tracing.MaxStoredTraces < 50000 {
		t.Error("production should have higher trace limit")
	}
}

// TestDevelopmentConfig verifies development configuration
func TestDevelopmentConfig(t *testing.T) {
	config := DevelopmentConfig()

	if config == nil {
		t.Fatal("config is nil")
	}
	if config.Tracing.SamplingRate != 1.0 {
		t.Errorf("expected 100%% sampling for development, got %f", config.Tracing.SamplingRate)
	}
	if !config.Export.HTTPServer.Enabled {
		t.Error("HTTP server should be enabled in development")
	}
	if config.Dashboard.RefreshInterval != 2*time.Second {
		t.Errorf("expected 2s refresh for development, got %v", config.Dashboard.RefreshInterval)
	}
}

// TestConfigValidate_ValidConfig verifies valid configuration passes
func TestConfigValidate_ValidConfig(t *testing.T) {
	config := DefaultConfig()

	err := config.Validate()
	if err != nil {
		t.Errorf("valid config should pass validation: %v", err)
	}
}

// TestConfigValidate_InvalidSamplingRate verifies invalid sampling rate
func TestConfigValidate_InvalidSamplingRate(t *testing.T) {
	tests := []struct {
		name         string
		samplingRate float64
	}{
		{"negative rate", -0.1},
		{"rate > 1.0", 1.5},
		{"rate >> 1.0", 100.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DefaultConfig()
			config.Tracing.SamplingRate = tt.samplingRate

			err := config.Validate()
			if err == nil {
				t.Errorf("expected error for sampling rate %f", tt.samplingRate)
			}
		})
	}
}

// TestConfigValidate_InvalidMaxSpans verifies invalid max spans
func TestConfigValidate_InvalidMaxSpans(t *testing.T) {
	config := DefaultConfig()
	config.Tracing.MaxSpansPerTrace = -1

	err := config.Validate()
	if err == nil {
		t.Error("expected error for negative max_spans_per_trace")
	}
}

// TestConfigValidate_InvalidMaxTraces verifies invalid max traces
func TestConfigValidate_InvalidMaxTraces(t *testing.T) {
	config := DefaultConfig()
	config.Tracing.MaxStoredTraces = -1

	err := config.Validate()
	if err == nil {
		t.Error("expected error for negative max_stored_traces")
	}
}

// TestConfigValidate_InvalidRefreshInterval verifies invalid refresh interval
func TestConfigValidate_InvalidRefreshInterval(t *testing.T) {
	config := DefaultConfig()
	config.Dashboard.RefreshInterval = 500 * time.Millisecond

	err := config.Validate()
	if err == nil {
		t.Error("expected error for refresh interval < 1s")
	}
}

// TestConfigValidate_InvalidMaxTopModules verifies invalid max top modules
func TestConfigValidate_InvalidMaxTopModules(t *testing.T) {
	config := DefaultConfig()
	config.Dashboard.MaxTopModules = 0

	err := config.Validate()
	if err == nil {
		t.Error("expected error for max_top_modules = 0")
	}
}

// TestConfigValidate_InvalidMaxTopOperations verifies invalid max top operations
func TestConfigValidate_InvalidMaxTopOperations(t *testing.T) {
	config := DefaultConfig()
	config.Dashboard.MaxTopOperations = 0

	err := config.Validate()
	if err == nil {
		t.Error("expected error for max_top_operations = 0")
	}
}

// TestConfigValidate_EmptyHTTPAddress verifies error for empty HTTP address
func TestConfigValidate_EmptyHTTPAddress(t *testing.T) {
	config := DefaultConfig()
	config.Export.HTTPServer.Enabled = true
	config.Export.HTTPServer.Address = ""

	err := config.Validate()
	if err == nil {
		t.Error("expected error for empty HTTP address when enabled")
	}
}

// TestConfigValidate_InvalidHTTPTimeouts verifies invalid HTTP timeouts
func TestConfigValidate_InvalidHTTPTimeouts(t *testing.T) {
	tests := []struct {
		name         string
		readTimeout  time.Duration
		writeTimeout time.Duration
	}{
		{"negative read timeout", -1 * time.Second, 30 * time.Second},
		{"negative write timeout", 30 * time.Second, -1 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DefaultConfig()
			config.Export.HTTPServer.Enabled = true
			config.Export.HTTPServer.ReadTimeout = tt.readTimeout
			config.Export.HTTPServer.WriteTimeout = tt.writeTimeout

			err := config.Validate()
			if err == nil {
				t.Error("expected error for negative timeout")
			}
		})
	}
}

// TestConfigValidate_EmptyPrometheusPath verifies error for empty Prometheus path
func TestConfigValidate_EmptyPrometheusPath(t *testing.T) {
	config := DefaultConfig()
	config.Export.Prometheus.Path = ""

	err := config.Validate()
	if err == nil {
		t.Error("expected error for empty Prometheus path when enabled")
	}
}

// TestNewTrackerFromConfig_Default verifies tracker creation from default config
func TestNewTrackerFromConfig_Default(t *testing.T) {
	config := DefaultConfig()

	tracker, err := NewTrackerFromConfig(config)
	if err != nil {
		t.Fatalf("NewTrackerFromConfig failed: %v", err)
	}

	if tracker == nil {
		t.Fatal("tracker is nil")
	}
	if tracker.GetMetricsCollector() == nil {
		t.Error("metrics collector should be initialized")
	}
	if tracker.GetTraceCollector() == nil {
		t.Error("trace collector should be initialized")
	}
}

// TestNewTrackerFromConfig_MetricsDisabled verifies metrics disabled
func TestNewTrackerFromConfig_MetricsDisabled(t *testing.T) {
	config := DefaultConfig()
	config.Metrics.Enabled = false

	tracker, err := NewTrackerFromConfig(config)
	if err != nil {
		t.Fatalf("NewTrackerFromConfig failed: %v", err)
	}

	if tracker == nil {
		t.Fatal("tracker is nil")
	}
	if tracker.GetMetricsCollector() != nil {
		t.Error("metrics collector should be nil when disabled")
	}
}

// TestNewTrackerFromConfig_TracingDisabled verifies tracing disabled
func TestNewTrackerFromConfig_TracingDisabled(t *testing.T) {
	config := DefaultConfig()
	config.Tracing.Enabled = false

	tracker, err := NewTrackerFromConfig(config)
	if err != nil {
		t.Fatalf("NewTrackerFromConfig failed: %v", err)
	}

	if tracker == nil {
		t.Fatal("tracker is nil")
	}
	if tracker.GetTraceCollector() != nil {
		t.Error("trace collector should be nil when disabled")
	}
}

// TestNewTrackerFromConfig_ObservabilityDisabled verifies fully disabled
func TestNewTrackerFromConfig_ObservabilityDisabled(t *testing.T) {
	config := DefaultConfig()
	config.Enabled = false

	tracker, err := NewTrackerFromConfig(config)
	if err != nil {
		t.Fatalf("NewTrackerFromConfig failed: %v", err)
	}

	if tracker == nil {
		t.Fatal("tracker is nil")
	}
	if tracker.GetMetricsCollector() != nil {
		t.Error("metrics collector should be nil when observability disabled")
	}
	if tracker.GetTraceCollector() != nil {
		t.Error("trace collector should be nil when observability disabled")
	}
}

// TestNewTrackerFromConfig_NilConfig verifies error for nil config
func TestNewTrackerFromConfig_NilConfig(t *testing.T) {
	_, err := NewTrackerFromConfig(nil)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

// TestNewTrackerFromConfig_InvalidConfig verifies error for invalid config
func TestNewTrackerFromConfig_InvalidConfig(t *testing.T) {
	config := DefaultConfig()
	config.Tracing.SamplingRate = -0.5 // Invalid

	_, err := NewTrackerFromConfig(config)
	if err == nil {
		t.Error("expected error for invalid config")
	}
}

// TestNewTrackerFromConfig_CustomTraceLimit verifies custom trace limit
func TestNewTrackerFromConfig_CustomTraceLimit(t *testing.T) {
	config := DefaultConfig()
	config.Tracing.MaxStoredTraces = 1000

	tracker, err := NewTrackerFromConfig(config)
	if err != nil {
		t.Fatalf("NewTrackerFromConfig failed: %v", err)
	}

	// Verify trace collector was created
	// (exact limit verification would require access to internal state)
	if tracker.GetTraceCollector() == nil {
		t.Error("trace collector should be initialized")
	}
}

// TestApplyDefaults verifies default value application
func TestApplyDefaults(t *testing.T) {
	config := &Config{
		Enabled: true,
		Metrics: MetricsConfig{
			Enabled: true,
			// CollectorType left empty - should be filled by defaults
		},
		Tracing: TracingConfig{
			Enabled: true,
			// TraceIDGenerator left empty - should be filled by defaults
		},
	}

	config.ApplyDefaults()

	// Verify defaults were applied
	if config.Metrics.CollectorType == "" {
		t.Error("CollectorType should have default value")
	}
	if config.Tracing.TraceIDGenerator == "" {
		t.Error("TraceIDGenerator should have default value")
	}
	if config.Dashboard.RefreshInterval == 0 {
		t.Error("RefreshInterval should have default value")
	}
	if config.Export.Prometheus.Path == "" {
		t.Error("Prometheus Path should have default value")
	}
}

// TestApplyDefaults_DoesNotOverrideSetValues verifies defaults don't override
func TestApplyDefaults_DoesNotOverrideSetValues(t *testing.T) {
	config := &Config{
		Enabled: true,
		Metrics: MetricsConfig{
			Enabled:       true,
			CollectorType: "custom",
		},
		Tracing: TracingConfig{
			Enabled:          true,
			TraceIDGenerator: "uuid",
		},
		Dashboard: DashboardConfig{
			Enabled:         true,
			RefreshInterval: 10 * time.Second,
		},
	}

	config.ApplyDefaults()

	// Verify custom values were not overridden
	if config.Metrics.CollectorType != "custom" {
		t.Error("CollectorType should not be overridden")
	}
	if config.Tracing.TraceIDGenerator != "uuid" {
		t.Error("TraceIDGenerator should not be overridden")
	}
	if config.Dashboard.RefreshInterval != 10*time.Second {
		t.Error("RefreshInterval should not be overridden")
	}
}

// TestConfigPresets verifies all preset configurations are valid
func TestConfigPresets(t *testing.T) {
	presets := map[string]*Config{
		"default":     DefaultConfig(),
		"production":  ProductionConfig(),
		"development": DevelopmentConfig(),
	}

	for name, config := range presets {
		t.Run(name, func(t *testing.T) {
			if err := config.Validate(); err != nil {
				t.Errorf("%s config should be valid: %v", name, err)
			}

			tracker, err := NewTrackerFromConfig(config)
			if err != nil {
				t.Errorf("failed to create tracker from %s config: %v", name, err)
			}
			if tracker == nil {
				t.Errorf("%s config produced nil tracker", name)
			}
		})
	}
}

// TestConfigurationUsageExample verifies example usage pattern
func TestConfigurationUsageExample(t *testing.T) {
	// Example: Create production tracker
	config := ProductionConfig()

	// Customize for specific needs
	config.Tracing.SamplingRate = 0.05      // 5% sampling
	config.Export.HTTPServer.Address = ":8080"

	// Validate
	if err := config.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	// Create tracker
	tracker, err := NewTrackerFromConfig(config)
	if err != nil {
		t.Fatalf("tracker creation failed: %v", err)
	}

	// Use tracker
	if tracker == nil {
		t.Fatal("tracker is nil")
	}

	// Verify configuration was applied
	if tracker.GetMetricsCollector() == nil {
		t.Error("metrics should be enabled")
	}
	if tracker.GetTraceCollector() == nil {
		t.Error("tracing should be enabled")
	}
}
