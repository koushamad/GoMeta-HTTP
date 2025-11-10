// Package observability provides configuration for observability features.
//
// This file defines the configuration structure for metrics, tracing, and monitoring.
package observability

import (
	"fmt"
	"time"
)

// Config represents the complete observability configuration.
type Config struct {
	// Enabled determines if observability is enabled globally
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Metrics configuration
	Metrics MetricsConfig `json:"metrics" yaml:"metrics"`

	// Tracing configuration
	Tracing TracingConfig `json:"tracing" yaml:"tracing"`

	// Dashboard configuration
	Dashboard DashboardConfig `json:"dashboard" yaml:"dashboard"`

	// Export configuration
	Export ExportConfig `json:"export" yaml:"export"`
}

// MetricsConfig configures metrics collection.
type MetricsConfig struct {
	// Enabled determines if metrics collection is enabled
	Enabled bool `json:"enabled" yaml:"enabled"`

	// CollectorType specifies the metrics collector type (prometheus, statsd, etc.)
	CollectorType string `json:"collector_type" yaml:"collector_type"`

	// HistogramBuckets defines custom histogram buckets
	HistogramBuckets []float64 `json:"histogram_buckets,omitempty" yaml:"histogram_buckets,omitempty"`

	// SummaryMaxAge defines the max age for summary observations
	SummaryMaxAge time.Duration `json:"summary_max_age,omitempty" yaml:"summary_max_age,omitempty"`

	// EnableRuntimeMetrics enables Go runtime metrics collection
	EnableRuntimeMetrics bool `json:"enable_runtime_metrics" yaml:"enable_runtime_metrics"`
}

// TracingConfig configures distributed tracing.
type TracingConfig struct {
	// Enabled determines if tracing is enabled
	Enabled bool `json:"enabled" yaml:"enabled"`

	// SamplingRate is the percentage of traces to sample (0.0 to 1.0)
	SamplingRate float64 `json:"sampling_rate" yaml:"sampling_rate"`

	// MaxSpansPerTrace limits spans per trace (0 = unlimited)
	MaxSpansPerTrace int `json:"max_spans_per_trace" yaml:"max_spans_per_trace"`

	// MaxStoredTraces limits total stored traces (0 = unlimited)
	MaxStoredTraces int `json:"max_stored_traces" yaml:"max_stored_traces"`

	// TraceIDGenerator specifies the trace ID generation strategy
	TraceIDGenerator string `json:"trace_id_generator" yaml:"trace_id_generator"`
}

// DashboardConfig configures the observability dashboard.
type DashboardConfig struct {
	// Enabled determines if the dashboard is enabled
	Enabled bool `json:"enabled" yaml:"enabled"`

	// RefreshInterval is the dashboard refresh interval
	RefreshInterval time.Duration `json:"refresh_interval" yaml:"refresh_interval"`

	// MaxTopModules limits modules shown in top modules list
	MaxTopModules int `json:"max_top_modules" yaml:"max_top_modules"`

	// MaxTopOperations limits operations shown in top operations list
	MaxTopOperations int `json:"max_top_operations" yaml:"max_top_operations"`
}

// ExportConfig configures metrics and trace export.
type ExportConfig struct {
	// Prometheus export configuration
	Prometheus PrometheusExportConfig `json:"prometheus" yaml:"prometheus"`

	// HTTP server configuration
	HTTPServer HTTPServerConfig `json:"http_server" yaml:"http_server"`
}

// PrometheusExportConfig configures Prometheus export.
type PrometheusExportConfig struct {
	// Enabled determines if Prometheus export is enabled
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Path is the HTTP path for metrics endpoint
	Path string `json:"path" yaml:"path"`

	// IncludeHelpText includes HELP comments in output
	IncludeHelpText bool `json:"include_help_text" yaml:"include_help_text"`
}

// HTTPServerConfig configures the observability HTTP server.
type HTTPServerConfig struct {
	// Enabled determines if the HTTP server is enabled
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Address is the listen address (e.g., ":9090")
	Address string `json:"address" yaml:"address"`

	// PathPrefix is the URL path prefix for all endpoints
	PathPrefix string `json:"path_prefix" yaml:"path_prefix"`

	// ReadTimeout is the HTTP read timeout
	ReadTimeout time.Duration `json:"read_timeout" yaml:"read_timeout"`

	// WriteTimeout is the HTTP write timeout
	WriteTimeout time.Duration `json:"write_timeout" yaml:"write_timeout"`
}

// DefaultConfig returns the default observability configuration.
//
// Returns:
//   - *Config: Default configuration
//
// Default settings:
//   - Observability enabled
//   - Metrics enabled with Prometheus collector
//   - Tracing enabled with 1.0 sampling (100%)
//   - Dashboard enabled with 5s refresh
//   - HTTP server on :9090
//
// Example:
//
//	config := DefaultConfig()
//	tracker := NewTrackerFromConfig(config)
func DefaultConfig() *Config {
	return &Config{
		Enabled: true,
		Metrics: MetricsConfig{
			Enabled:              true,
			CollectorType:        "prometheus",
			HistogramBuckets:     nil, // Use Prometheus defaults
			SummaryMaxAge:        10 * time.Minute,
			EnableRuntimeMetrics: true,
		},
		Tracing: TracingConfig{
			Enabled:          true,
			SamplingRate:     1.0, // 100% sampling
			MaxSpansPerTrace: 1000,
			MaxStoredTraces:  10000,
			TraceIDGenerator: "random",
		},
		Dashboard: DashboardConfig{
			Enabled:          true,
			RefreshInterval:  5 * time.Second,
			MaxTopModules:    10,
			MaxTopOperations: 10,
		},
		Export: ExportConfig{
			Prometheus: PrometheusExportConfig{
				Enabled:         true,
				Path:            "/metrics",
				IncludeHelpText: true,
			},
			HTTPServer: HTTPServerConfig{
				Enabled:      false, // Disabled by default
				Address:      ":9090",
				PathPrefix:   "",
				ReadTimeout:  30 * time.Second,
				WriteTimeout: 30 * time.Second,
			},
		},
	}
}

// ProductionConfig returns a production-optimized configuration.
//
// Returns:
//   - *Config: Production configuration
//
// Production settings:
//   - Lower sampling rate (10% for performance)
//   - Higher trace limits
//   - Runtime metrics enabled
//   - HTTP server enabled
//
// Example:
//
//	config := ProductionConfig()
//	config.Tracing.SamplingRate = 0.05 // Override to 5%
func ProductionConfig() *Config {
	config := DefaultConfig()
	config.Tracing.SamplingRate = 0.1 // 10% sampling for production
	config.Tracing.MaxStoredTraces = 50000
	config.Export.HTTPServer.Enabled = true
	return config
}

// DevelopmentConfig returns a development-optimized configuration.
//
// Returns:
//   - *Config: Development configuration
//
// Development settings:
//   - 100% sampling for debugging
//   - Lower trace limits
//   - HTTP server enabled
//   - Frequent dashboard refresh
//
// Example:
//
//	config := DevelopmentConfig()
//	tracker := NewTrackerFromConfig(config)
func DevelopmentConfig() *Config {
	config := DefaultConfig()
	config.Tracing.SamplingRate = 1.0 // 100% sampling for development
	config.Tracing.MaxStoredTraces = 5000
	config.Dashboard.RefreshInterval = 2 * time.Second
	config.Export.HTTPServer.Enabled = true
	return config
}

// Validate validates the configuration.
//
// Returns:
//   - error: Validation error if configuration is invalid
//
// Validates:
//   - Sampling rate between 0.0 and 1.0
//   - Max values are positive or zero
//   - HTTP address format
//   - Required fields are set
//
// Example:
//
//	config := DefaultConfig()
//	if err := config.Validate(); err != nil {
//	    log.Fatalf("Invalid config: %v", err)
//	}
func (c *Config) Validate() error {
	// Validate tracing config
	if c.Tracing.Enabled {
		if c.Tracing.SamplingRate < 0.0 || c.Tracing.SamplingRate > 1.0 {
			return fmt.Errorf("tracing sampling_rate must be between 0.0 and 1.0, got %f", c.Tracing.SamplingRate)
		}
		if c.Tracing.MaxSpansPerTrace < 0 {
			return fmt.Errorf("tracing max_spans_per_trace must be >= 0, got %d", c.Tracing.MaxSpansPerTrace)
		}
		if c.Tracing.MaxStoredTraces < 0 {
			return fmt.Errorf("tracing max_stored_traces must be >= 0, got %d", c.Tracing.MaxStoredTraces)
		}
	}

	// Validate dashboard config
	if c.Dashboard.Enabled {
		if c.Dashboard.RefreshInterval < time.Second {
			return fmt.Errorf("dashboard refresh_interval must be >= 1s, got %v", c.Dashboard.RefreshInterval)
		}
		if c.Dashboard.MaxTopModules < 1 {
			return fmt.Errorf("dashboard max_top_modules must be >= 1, got %d", c.Dashboard.MaxTopModules)
		}
		if c.Dashboard.MaxTopOperations < 1 {
			return fmt.Errorf("dashboard max_top_operations must be >= 1, got %d", c.Dashboard.MaxTopOperations)
		}
	}

	// Validate HTTP server config
	if c.Export.HTTPServer.Enabled {
		if c.Export.HTTPServer.Address == "" {
			return fmt.Errorf("http_server address cannot be empty when enabled")
		}
		if c.Export.HTTPServer.ReadTimeout < 0 {
			return fmt.Errorf("http_server read_timeout must be >= 0, got %v", c.Export.HTTPServer.ReadTimeout)
		}
		if c.Export.HTTPServer.WriteTimeout < 0 {
			return fmt.Errorf("http_server write_timeout must be >= 0, got %v", c.Export.HTTPServer.WriteTimeout)
		}
	}

	// Validate Prometheus config
	if c.Export.Prometheus.Enabled {
		if c.Export.Prometheus.Path == "" {
			return fmt.Errorf("prometheus path cannot be empty when enabled")
		}
	}

	return nil
}

// NewTrackerFromConfig creates a performance tracker from configuration.
//
// Parameters:
//   - config: Observability configuration
//
// Returns:
//   - *PerformanceTracker: Configured tracker
//   - error: Configuration error if invalid
//
// Creates a tracker with settings from the configuration:
//   - Metrics collector (or nil if disabled)
//   - Trace collector (or nil if disabled)
//   - Applied configuration settings
//
// Example:
//
//	config := DefaultConfig()
//	tracker, err := NewTrackerFromConfig(config)
//	if err != nil {
//	    log.Fatalf("Failed to create tracker: %v", err)
//	}
func NewTrackerFromConfig(config *Config) (*PerformanceTracker, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// Check if observability is enabled
	if !config.Enabled {
		// Return a disabled tracker (with nil collectors)
		return NewPerformanceTracker(nil, nil), nil
	}

	// Create metrics collector if enabled
	var metricsCollector *MetricsCollector
	if config.Metrics.Enabled {
		metricsCollector = NewMetricsCollector()
	}

	// Create trace collector if enabled
	var traceCollector *TraceCollector
	if config.Tracing.Enabled {
		maxTraces := config.Tracing.MaxStoredTraces
		if maxTraces == 0 {
			maxTraces = 10000 // Default
		}
		traceCollector = NewTraceCollector(maxTraces)
	}

	// Create tracker
	tracker := NewPerformanceTracker(metricsCollector, traceCollector)

	// Apply metrics/tracing enable/disable based on config
	if !config.Metrics.Enabled {
		tracker.DisableMetrics()
	}
	if !config.Tracing.Enabled {
		tracker.DisableTracing()
	}

	return tracker, nil
}

// ApplyDefaults applies default values to unset configuration fields.
//
// This is useful when loading configuration from files where some
// fields may be missing.
//
// Example:
//
//	config := &Config{Enabled: true}
//	config.ApplyDefaults()
//	// Now config has all default values except Enabled
func (c *Config) ApplyDefaults() {
	defaults := DefaultConfig()

	// Apply defaults for zero values
	if c.Metrics.CollectorType == "" {
		c.Metrics.CollectorType = defaults.Metrics.CollectorType
	}
	if c.Metrics.SummaryMaxAge == 0 {
		c.Metrics.SummaryMaxAge = defaults.Metrics.SummaryMaxAge
	}
	if c.Tracing.TraceIDGenerator == "" {
		c.Tracing.TraceIDGenerator = defaults.Tracing.TraceIDGenerator
	}
	if c.Dashboard.RefreshInterval == 0 {
		c.Dashboard.RefreshInterval = defaults.Dashboard.RefreshInterval
	}
	if c.Dashboard.MaxTopModules == 0 {
		c.Dashboard.MaxTopModules = defaults.Dashboard.MaxTopModules
	}
	if c.Dashboard.MaxTopOperations == 0 {
		c.Dashboard.MaxTopOperations = defaults.Dashboard.MaxTopOperations
	}
	if c.Export.Prometheus.Path == "" {
		c.Export.Prometheus.Path = defaults.Export.Prometheus.Path
	}
	if c.Export.HTTPServer.Address == "" {
		c.Export.HTTPServer.Address = defaults.Export.HTTPServer.Address
	}
	if c.Export.HTTPServer.ReadTimeout == 0 {
		c.Export.HTTPServer.ReadTimeout = defaults.Export.HTTPServer.ReadTimeout
	}
	if c.Export.HTTPServer.WriteTimeout == 0 {
		c.Export.HTTPServer.WriteTimeout = defaults.Export.HTTPServer.WriteTimeout
	}
}
