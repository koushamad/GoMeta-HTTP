// Package testing provides test fixtures for plugin testing
package testing

import (
	"context"
	"fmt"
	"time"

	"github.com/kousha/gometa/plugins"
)

// SimpleFixturePlugin provides a simple test plugin implementation
type SimpleFixturePlugin struct {
	name         string
	version      string
	initialized  bool
	executeCount int
	lastInput    interface{}
	lastOutput   interface{}
}

// NewSimpleFixturePlugin creates a new simple fixture plugin
func NewSimpleFixturePlugin() *SimpleFixturePlugin {
	return &SimpleFixturePlugin{
		name:    "simple-fixture",
		version: "1.0.0",
	}
}

// Name returns the plugin name
func (p *SimpleFixturePlugin) Name() string {
	return p.name
}

// Version returns the plugin version
func (p *SimpleFixturePlugin) Version() string {
	return p.version
}

// Capabilities returns the plugin capabilities
func (p *SimpleFixturePlugin) Capabilities() []string {
	return []string{"test", "fixture"}
}

// Dependencies returns the plugin dependencies
func (p *SimpleFixturePlugin) Dependencies() []string {
	return []string{}
}

// Initialize initializes the plugin
func (p *SimpleFixturePlugin) Initialize(ctx context.Context, config plugins.PluginConfig) error {
	if p.initialized {
		return fmt.Errorf("already initialized")
	}
	p.initialized = true
	return nil
}

// Execute executes the plugin logic
func (p *SimpleFixturePlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	if !p.initialized {
		return nil, fmt.Errorf("not initialized")
	}

	p.executeCount++
	p.lastInput = input
	p.lastOutput = fmt.Sprintf("processed: %v", input)
	return p.lastOutput, nil
}

// Cleanup performs cleanup
func (p *SimpleFixturePlugin) Cleanup(ctx context.Context) error {
	p.initialized = false
	return nil
}

// HealthCheck performs a health check
func (p *SimpleFixturePlugin) HealthCheck(ctx context.Context) error {
	if !p.initialized {
		return fmt.Errorf("not initialized")
	}
	return nil
}

// Status returns the plugin status
func (p *SimpleFixturePlugin) Status() plugins.PluginStatus {
	return plugins.PluginStatus{
		State:     "running",
		Healthy:   p.initialized,
		Message:   fmt.Sprintf("executed %d times", p.executeCount),
		LastCheck: time.Now().Format(time.RFC3339),
		Metrics: map[string]interface{}{
			"execute_count": p.executeCount,
			"initialized":   p.initialized,
		},
	}
}

// ValidateConfig validates the plugin configuration
func (p *SimpleFixturePlugin) ValidateConfig(config plugins.PluginConfig) error {
	if config.Name == "" {
		return fmt.Errorf("name is required")
	}
	if config.Version == "" {
		return fmt.Errorf("version is required")
	}
	return nil
}

// GetConfigSchema returns the configuration schema
func (p *SimpleFixturePlugin) GetConfigSchema() plugins.ConfigSchema {
	return plugins.ConfigSchema{
		Description: "Simple fixture plugin configuration",
		Required:    []string{"name", "version"},
		Fields: []plugins.FieldSchema{
			{
				Name:        "name",
				Type:        "string",
				Description: "Plugin name",
				Required:    true,
			},
			{
				Name:        "version",
				Type:        "string",
				Description: "Plugin version",
				Required:    true,
			},
		},
	}
}

// ComplexFixturePlugin provides a complex test plugin with more features
type ComplexFixturePlugin struct {
	SimpleFixturePlugin
	state       map[string]interface{}
	events      []string
	errorOnNext bool
	delay       time.Duration
}

// NewComplexFixturePlugin creates a new complex fixture plugin
func NewComplexFixturePlugin() *ComplexFixturePlugin {
	return &ComplexFixturePlugin{
		SimpleFixturePlugin: SimpleFixturePlugin{
			name:    "complex-fixture",
			version: "2.0.0",
		},
		state:  make(map[string]interface{}),
		events: []string{},
	}
}

// Dependencies returns complex plugin dependencies
func (p *ComplexFixturePlugin) Dependencies() []string {
	return []string{"simple-fixture", "logger"}
}

// Initialize initializes with state tracking
func (p *ComplexFixturePlugin) Initialize(ctx context.Context, config plugins.PluginConfig) error {
	if err := p.SimpleFixturePlugin.Initialize(ctx, config); err != nil {
		return err
	}

	p.state["initialized_at"] = time.Now()
	p.events = append(p.events, "initialized")

	// Apply settings from config
	if config.Settings != nil {
		if delayStr, ok := config.Settings["delay"]; ok {
			if d, err := time.ParseDuration(delayStr); err == nil {
				p.delay = d
			}
		}
		if _, ok := config.Settings["error_on_next"]; ok {
			p.errorOnNext = true
		}
	}

	return nil
}

// Execute executes with enhanced features
func (p *ComplexFixturePlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	if p.errorOnNext {
		p.errorOnNext = false
		return nil, fmt.Errorf("simulated error")
	}

	if p.delay > 0 {
		select {
		case <-time.After(p.delay):
			// Continue after delay
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	output, err := p.SimpleFixturePlugin.Execute(ctx, input)
	if err != nil {
		return nil, err
	}

	p.events = append(p.events, fmt.Sprintf("executed_%d", p.executeCount))
	p.state["last_execution"] = time.Now()
	p.state["input"] = input
	p.state["output"] = output

	return output, nil
}

// Cleanup performs enhanced cleanup
func (p *ComplexFixturePlugin) Cleanup(ctx context.Context) error {
	p.events = append(p.events, "cleanup")
	p.state = make(map[string]interface{})
	return p.SimpleFixturePlugin.Cleanup(ctx)
}

// GetState returns the plugin state
func (p *ComplexFixturePlugin) GetState() map[string]interface{} {
	return p.state
}

// GetEvents returns recorded events
func (p *ComplexFixturePlugin) GetEvents() []string {
	return p.events
}

// SetErrorOnNext configures the plugin to error on next execution
func (p *ComplexFixturePlugin) SetErrorOnNext(shouldError bool) {
	p.errorOnNext = shouldError
}

// SetDelay sets execution delay
func (p *ComplexFixturePlugin) SetDelay(delay time.Duration) {
	p.delay = delay
}

// FailingFixturePlugin provides a plugin that always fails for testing error handling
type FailingFixturePlugin struct {
	name    string
	version string
	failAt  string // "init", "execute", "cleanup", "health"
}

// NewFailingFixturePlugin creates a new failing fixture plugin
func NewFailingFixturePlugin() *FailingFixturePlugin {
	return &FailingFixturePlugin{
		name:    "failing-fixture",
		version: "1.0.0",
		failAt:  "execute", // Default to failing at execution
	}
}

// SetFailurePoint sets where the plugin should fail
func (p *FailingFixturePlugin) SetFailurePoint(point string) {
	p.failAt = point
}

// Name returns the plugin name
func (p *FailingFixturePlugin) Name() string {
	return p.name
}

// Version returns the plugin version
func (p *FailingFixturePlugin) Version() string {
	return p.version
}

// Capabilities returns the plugin capabilities
func (p *FailingFixturePlugin) Capabilities() []string {
	return []string{"test", "failure"}
}

// Dependencies returns the plugin dependencies
func (p *FailingFixturePlugin) Dependencies() []string {
	return []string{}
}

// Initialize may fail based on configuration
func (p *FailingFixturePlugin) Initialize(ctx context.Context, config plugins.PluginConfig) error {
	if p.failAt == "init" {
		return fmt.Errorf("intentional initialization failure")
	}
	return nil
}

// Execute may fail based on configuration
func (p *FailingFixturePlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	if p.failAt == "execute" {
		return nil, fmt.Errorf("intentional execution failure")
	}
	return "success", nil
}

// Cleanup may fail based on configuration
func (p *FailingFixturePlugin) Cleanup(ctx context.Context) error {
	if p.failAt == "cleanup" {
		return fmt.Errorf("intentional cleanup failure")
	}
	return nil
}

// HealthCheck may fail based on configuration
func (p *FailingFixturePlugin) HealthCheck(ctx context.Context) error {
	if p.failAt == "health" {
		return fmt.Errorf("intentional health check failure")
	}
	return nil
}

// Status returns unhealthy status
func (p *FailingFixturePlugin) Status() plugins.PluginStatus {
	return plugins.PluginStatus{
		State:     "failing",
		Healthy:   false,
		Message:   fmt.Sprintf("configured to fail at: %s", p.failAt),
		LastCheck: time.Now().Format(time.RFC3339),
	}
}

// ValidateConfig always passes
func (p *FailingFixturePlugin) ValidateConfig(config plugins.PluginConfig) error {
	return nil
}

// GetConfigSchema returns the configuration schema
func (p *FailingFixturePlugin) GetConfigSchema() plugins.ConfigSchema {
	return plugins.ConfigSchema{
		Description: "Failing fixture plugin configuration",
		Required:    []string{},
		Fields:      []plugins.FieldSchema{},
	}
}

// FixtureConfigBuilder helps build test configurations
type FixtureConfigBuilder struct {
	config plugins.PluginConfig
}

// NewConfigBuilder creates a new config builder
func NewConfigBuilder(name string) *FixtureConfigBuilder {
	return &FixtureConfigBuilder{
		config: plugins.PluginConfig{
			Name:     name,
			Version:  "1.0.0",
			Enabled:  true,
			Timeout:  30,
			Settings: make(map[string]string),
			Metadata: make(map[string]string),
		},
	}
}

// WithVersion sets the version
func (b *FixtureConfigBuilder) WithVersion(version string) *FixtureConfigBuilder {
	b.config.Version = version
	return b
}

// WithEnabled sets the enabled state
func (b *FixtureConfigBuilder) WithEnabled(enabled bool) *FixtureConfigBuilder {
	b.config.Enabled = enabled
	return b
}

// WithTimeout sets the timeout
func (b *FixtureConfigBuilder) WithTimeout(seconds int) *FixtureConfigBuilder {
	b.config.Timeout = seconds
	return b
}

// WithSetting adds a setting
func (b *FixtureConfigBuilder) WithSetting(key, value string) *FixtureConfigBuilder {
	b.config.Settings[key] = value
	return b
}

// WithPriority sets the priority
func (b *FixtureConfigBuilder) WithPriority(priority int) *FixtureConfigBuilder {
	b.config.Priority = priority
	return b
}

// WithRetryPolicy sets the retry policy
func (b *FixtureConfigBuilder) WithRetryPolicy(maxAttempts int, initialDelay int, backoff float64) *FixtureConfigBuilder {
	b.config.RetryPolicy = &plugins.RetryConfig{
		MaxAttempts:         maxAttempts,
		InitialDelaySeconds: initialDelay,
		BackoffMultiplier:   backoff,
	}
	return b
}

// Build returns the built configuration
func (b *FixtureConfigBuilder) Build() plugins.PluginConfig {
	return b.config
}

// FixtureDataProvider provides test data for plugins
type FixtureDataProvider struct {
	data map[string]interface{}
}

// NewFixtureDataProvider creates a new data provider
func NewFixtureDataProvider() *FixtureDataProvider {
	return &FixtureDataProvider{
		data: map[string]interface{}{
			"simple_string": "test data",
			"simple_int":    42,
			"simple_bool":   true,
			"simple_map": map[string]string{
				"key1": "value1",
				"key2": "value2",
			},
			"complex_nested": map[string]interface{}{
				"level1": map[string]interface{}{
					"level2": map[string]string{
						"deep": "value",
					},
				},
				"array": []int{1, 2, 3, 4, 5},
			},
			"large_array": generateLargeArray(1000),
			"empty":       nil,
		},
	}
}

// Get returns test data by name
func (p *FixtureDataProvider) Get(name string) interface{} {
	return p.data[name]
}

// GetAll returns all test data
func (p *FixtureDataProvider) GetAll() map[string]interface{} {
	return p.data
}

// generateLargeArray generates a large array for performance testing
func generateLargeArray(size int) []int {
	arr := make([]int, size)
	for i := range arr {
		arr[i] = i
	}
	return arr
}
