package plugins

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins/manager"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockPlugin implements ExtendedPlugin for testing
type MockPlugin struct {
	mu           sync.Mutex
	name         string
	version      string
	capabilities []string
	dependencies []string
	healthy      bool
	initialized  bool
	executed     bool
	cleanedUp    bool
	execError    error
	initError    error
}

func NewMockPlugin(name string) *MockPlugin {
	return &MockPlugin{
		name:         name,
		version:      "1.0.0",
		capabilities: []string{"generate", "validate"},
		dependencies: []string{},
		healthy:      true,
	}
}

func (m *MockPlugin) Name() string                { return m.name }
func (m *MockPlugin) Version() string             { return m.version }
func (m *MockPlugin) Capabilities() []string      { return m.capabilities }
func (m *MockPlugin) Dependencies() []string      { return m.dependencies }

func (m *MockPlugin) Initialize(ctx context.Context, config PluginConfig) error {
	if m.initError != nil {
		return m.initError
	}
	m.initialized = true
	return nil
}

func (m *MockPlugin) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.execError != nil {
		return nil, m.execError
	}
	m.executed = true
	return "output", nil
}

func (m *MockPlugin) Cleanup(ctx context.Context) error {
	m.cleanedUp = true
	return nil
}

func (m *MockPlugin) HealthCheck(ctx context.Context) error {
	if !m.healthy {
		return &PluginError{
			PluginName: m.name,
			ErrorType:  manager.ErrorTypeHealth,
			Message:    "plugin is unhealthy",
		}
	}
	return nil
}

func (m *MockPlugin) Status() PluginStatus {
	state := "running"
	if !m.healthy {
		state = "unhealthy"
	}
	return PluginStatus{
		State:     state,
		Healthy:   m.healthy,
		Message:   "mock plugin status",
		LastCheck: time.Now().Format(time.RFC3339),
		Metrics: map[string]interface{}{
			"calls": 42,
		},
		UptimeSeconds:         100,
		LastActivityTimestamp: time.Now(),
	}
}

func (m *MockPlugin) ValidateConfig(config PluginConfig) error {
	if config.Name != m.name {
		return &ValidationError{
			Field:      "name",
			Value:      config.Name,
			Constraint: "must match plugin name",
			Message:    "plugin name mismatch",
		}
	}
	return nil
}

func (m *MockPlugin) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Description: "Mock plugin configuration",
		Required:    []string{"api_key"},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "API key for authentication",
				Required:    true,
			},
			"timeout": {
				Type:        "number",
				Description: "Operation timeout in seconds",
				Default:     30,
				Min:         floatPtr(1),
				Max:         floatPtr(300),
			},
		},
		Fields: []FieldSchema{
			{
				Name:        "api_key",
				Type:        "string",
				Description: "API key for authentication",
				Required:    true,
			},
			{
				Name:         "timeout",
				Type:         "number",
				Description:  "Operation timeout in seconds",
				DefaultValue: "30",
			},
		},
	}
}

func floatPtr(f float64) *float64 {
	return &f
}

// Tests for ExtendedPlugin interface

func TestMockPluginImplementsInterface(t *testing.T) {
	var _ ExtendedPlugin = (*MockPlugin)(nil)
}

func TestPluginBasicMethods(t *testing.T) {
	plugin := NewMockPlugin("test-plugin")

	assert.Equal(t, "test-plugin", plugin.Name())
	assert.Equal(t, "1.0.0", plugin.Version())
	assert.Equal(t, []string{"generate", "validate"}, plugin.Capabilities())
	assert.Empty(t, plugin.Dependencies())
}

func TestPluginInitialization(t *testing.T) {
	plugin := NewMockPlugin("test-plugin")
	config := PluginConfig{
		Name:    "test-plugin",
		Version: "1.0.0",
		Enabled: true,
		Timeout: 30,
	}

	err := plugin.Initialize(context.Background(), config)
	require.NoError(t, err)
	assert.True(t, plugin.initialized)
}

func TestPluginExecution(t *testing.T) {
	plugin := NewMockPlugin("test-plugin")

	output, err := plugin.Execute(context.Background(), "input")
	require.NoError(t, err)
	assert.Equal(t, "output", output)
	assert.True(t, plugin.executed)
}

func TestPluginHealthCheck(t *testing.T) {
	t.Run("healthy plugin", func(t *testing.T) {
		plugin := NewMockPlugin("test-plugin")
		err := plugin.HealthCheck(context.Background())
		assert.NoError(t, err)
	})

	t.Run("unhealthy plugin", func(t *testing.T) {
		plugin := NewMockPlugin("test-plugin")
		plugin.healthy = false

		err := plugin.HealthCheck(context.Background())
		require.Error(t, err)

		pluginErr, ok := err.(*PluginError)
		require.True(t, ok)
		assert.Equal(t, manager.ErrorTypeHealth, pluginErr.ErrorType)
	})
}

func TestPluginStatus(t *testing.T) {
	plugin := NewMockPlugin("test-plugin")
	status := plugin.Status()

	assert.True(t, status.Healthy)
	assert.Equal(t, "mock plugin status", status.Message)
	assert.NotEmpty(t, status.LastCheck)
	assert.Equal(t, 42, status.Metrics["calls"])
}

func TestPluginConfigValidation(t *testing.T) {
	plugin := NewMockPlugin("test-plugin")

	t.Run("valid config", func(t *testing.T) {
		config := PluginConfig{
			Name:    "test-plugin",
			Version: "1.0.0",
		}
		err := plugin.ValidateConfig(config)
		assert.NoError(t, err)
	})

	t.Run("invalid config", func(t *testing.T) {
		config := PluginConfig{
			Name:    "wrong-plugin",
			Version: "1.0.0",
		}
		err := plugin.ValidateConfig(config)
		require.Error(t, err)

		valErr, ok := err.(*ValidationError)
		require.True(t, ok)
		assert.Equal(t, "name", valErr.Field)
	})
}

func TestPluginConfigSchema(t *testing.T) {
	plugin := NewMockPlugin("test-plugin")
	schema := plugin.GetConfigSchema()

	assert.Equal(t, "Mock plugin configuration", schema.Description)
	assert.Contains(t, schema.Required, "api_key")

	apiKeyProp, ok := schema.Properties["api_key"]
	require.True(t, ok)
	assert.Equal(t, "string", apiKeyProp.Type)
	assert.True(t, apiKeyProp.Required)

	timeoutProp, ok := schema.Properties["timeout"]
	require.True(t, ok)
	assert.Equal(t, "number", timeoutProp.Type)
	assert.Equal(t, 30, timeoutProp.Default)
	assert.Equal(t, float64(1), *timeoutProp.Min)
	assert.Equal(t, float64(300), *timeoutProp.Max)
}

func TestPluginCleanup(t *testing.T) {
	plugin := NewMockPlugin("test-plugin")

	err := plugin.Cleanup(context.Background())
	require.NoError(t, err)
	assert.True(t, plugin.cleanedUp)
}

func TestVersionConstraint(t *testing.T) {
	tests := []struct {
		name        string
		constraint  VersionConstraint
		version     string
		shouldError bool
	}{
		{
			name: "exact match required",
			constraint: VersionConstraint{
				MinVersion:   "1.0.0",
				RequireExact: true,
			},
			version:     "1.0.0",
			shouldError: false,
		},
		{
			name: "exact match failed",
			constraint: VersionConstraint{
				MinVersion:   "1.0.0",
				RequireExact: true,
			},
			version:     "1.0.1",
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.constraint.ValidateVersion(tt.version)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPluginCapabilities(t *testing.T) {
	// Test capability constants are defined
	assert.Equal(t, PluginCapability("generate"), CapabilityGenerate)
	assert.Equal(t, PluginCapability("validate"), CapabilityValidate)
	assert.Equal(t, PluginCapability("transform"), CapabilityTransform)
	assert.Equal(t, PluginCapability("analyze"), CapabilityAnalyze)
	assert.Equal(t, PluginCapability("migrate"), CapabilityMigrate)
	assert.Equal(t, PluginCapability("test"), CapabilityTest)
	assert.Equal(t, PluginCapability("document"), CapabilityDocument)
}

func TestPluginHandshake(t *testing.T) {
	assert.Equal(t, uint(2), PluginHandshake.ProtocolVersion)
	assert.Equal(t, "GOMETA_PLUGIN", PluginHandshake.MagicCookieKey)
	assert.Equal(t, "gometa-plugin-v2", PluginHandshake.MagicCookieValue)
}

func TestPluginConfig(t *testing.T) {
	config := PluginConfig{
		Name:    "test-plugin",
		Version: "1.0.0",
		Enabled: true,
		Timeout: 30,
		Settings: map[string]string{
			"api_key": "secret",
			"debug":   "true",
		},
		RetryPolicy: &RetryConfig{
			MaxAttempts:         3,
			InitialDelaySeconds: 1,
			BackoffMultiplier:   2.0,
		},
	}

	assert.Equal(t, "test-plugin", config.Name)
	assert.Equal(t, "1.0.0", config.Version)
	assert.True(t, config.Enabled)
	assert.Equal(t, 30, config.Timeout)
	assert.Equal(t, "secret", config.Settings["api_key"])
	assert.Equal(t, "true", config.Settings["debug"])
	assert.Equal(t, 3, config.RetryPolicy.MaxAttempts)
	assert.Equal(t, 1, config.RetryPolicy.InitialDelaySeconds)
	assert.Equal(t, 2.0, config.RetryPolicy.BackoffMultiplier)
}

func TestPropertySchema(t *testing.T) {
	schema := PropertySchema{
		Type:        "string",
		Description: "Test property",
		Required:    true,
		Pattern:     "^[a-z]+$",
		Enum:        []interface{}{"option1", "option2"},
	}

	assert.Equal(t, "string", schema.Type)
	assert.Equal(t, "Test property", schema.Description)
	assert.True(t, schema.Required)
	assert.Equal(t, "^[a-z]+$", schema.Pattern)
	assert.Contains(t, schema.Enum, "option1")
	assert.Contains(t, schema.Enum, "option2")
}

// Benchmark tests

func BenchmarkPluginExecution(b *testing.B) {
	plugin := NewMockPlugin("test-plugin")
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = plugin.Execute(ctx, "input")
	}
}

func BenchmarkPluginHealthCheck(b *testing.B) {
	plugin := NewMockPlugin("test-plugin")
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = plugin.HealthCheck(ctx)
	}
}

func BenchmarkPluginStatus(b *testing.B) {
	plugin := NewMockPlugin("test-plugin")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = plugin.Status()
	}
}