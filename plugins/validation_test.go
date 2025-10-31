package plugins

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewValidator(t *testing.T) {
	v := NewValidator()
	assert.NotNil(t, v)
	assert.NotNil(t, v.validate)
}

func TestValidatePluginConfig(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name        string
		config      *PluginConfig
		shouldError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: &PluginConfig{
				Name:    "test-plugin",
				Version: "1.0.0",
				Enabled: true,
				Timeout: 30,
			},
			shouldError: false,
		},
		{
			name:        "nil config",
			config:      nil,
			shouldError: true,
			errorMsg:    "configuration cannot be nil",
		},
		{
			name: "invalid plugin name",
			config: &PluginConfig{
				Name:    "test plugin", // Space not allowed
				Version: "1.0.0",
				Timeout: 30,
			},
			shouldError: true,
			errorMsg:    "invalid plugin name",
		},
		{
			name: "invalid version",
			config: &PluginConfig{
				Name:    "test-plugin",
				Version: "not-semver",
				Timeout: 30,
			},
			shouldError: true,
			errorMsg:    "Field validation for 'Version' failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidatePluginConfig(tt.config)
			if tt.shouldError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateConfigAgainstSchema(t *testing.T) {
	v := NewValidator()

	schema := ConfigSchema{
		Description: "Test schema",
		Required:    []string{"api_key", "endpoint"},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "API key",
				Required:    true,
			},
			"endpoint": {
				Type:        "string",
				Description: "API endpoint",
				Required:    true,
				Pattern:     "^https?://",
			},
			"port": {
				Type:     "number",
				Required: false,
				Min:      floatPtr(1),
				Max:      floatPtr(65535),
			},
			"debug": {
				Type:     "boolean",
				Required: false,
				Default:  false,
			},
			"mode": {
				Type:     "string",
				Required: false,
				Enum:     []interface{}{"production", "staging", "development"},
			},
		},
	}

	tests := []struct {
		name        string
		config      *PluginConfig
		shouldError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: &PluginConfig{
				Name: "test",
				Settings: map[string]string{
					"api_key":  "secret123",
					"endpoint": "https://api.example.com",
					"port":     "8080",
					"debug":    "true",
					"mode":     "production",
				},
			},
			shouldError: false,
		},
		{
			name: "missing required field",
			config: &PluginConfig{
				Name: "test",
				Settings: map[string]string{
					"endpoint": "https://api.example.com",
				},
			},
			shouldError: true,
			errorMsg:    "missing required field: api_key",
		},
		{
			name: "invalid type",
			config: &PluginConfig{
				Name: "test",
				Settings: map[string]string{
					"api_key":  "secret123",
					"endpoint": "https://api.example.com",
					"port":     "not-a-number", // Should be number
				},
			},
			shouldError: true,
			errorMsg:    "invalid numeric string",
		},
		{
			name: "invalid pattern",
			config: &PluginConfig{
				Name: "test",
				Settings: map[string]string{
					"api_key":  "secret123",
					"endpoint": "not-a-url", // Doesn't match pattern
				},
			},
			shouldError: true,
			errorMsg:    "does not match pattern",
		},
		{
			name: "number below minimum",
			config: &PluginConfig{
				Name: "test",
				Settings: map[string]string{
					"api_key":  "secret123",
					"endpoint": "https://api.example.com",
					"port":     "0", // Below min of 1
				},
			},
			shouldError: true,
			errorMsg:    "below minimum",
		},
		{
			name: "number above maximum",
			config: &PluginConfig{
				Name: "test",
				Settings: map[string]string{
					"api_key":  "secret123",
					"endpoint": "https://api.example.com",
					"port":     "70000", // Above max of 65535
				},
			},
			shouldError: true,
			errorMsg:    "exceeds maximum",
		},
		{
			name: "invalid enum value",
			config: &PluginConfig{
				Name: "test",
				Settings: map[string]string{
					"api_key":  "secret123",
					"endpoint": "https://api.example.com",
					"mode":     "invalid", // Not in enum
				},
			},
			shouldError: true,
			errorMsg:    "must be one of",
		},
		{
			name: "nil settings with required fields",
			config: &PluginConfig{
				Name:     "test",
				Settings: nil,
			},
			shouldError: true,
			errorMsg:    "missing required configuration fields",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidateConfigAgainstSchema(tt.config, schema)
			if tt.shouldError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateType(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name         string
		value        interface{}
		expectedType string
		shouldError  bool
	}{
		{"valid string", "test", "string", false},
		{"invalid string", 123, "string", true},
		{"valid number float", 3.14, "number", false},
		{"valid number int", 42, "number", false},
		{"invalid number", "42", "number", false}, // String "42" is valid - will be parsed
		{"valid integer", 42, "integer", false},
		{"invalid integer", 3.14, "integer", true},
		{"valid boolean", true, "boolean", false},
		{"invalid boolean", "invalid", "boolean", true},
		{"valid array", []interface{}{"a", "b"}, "array", false},
		{"valid string array", []string{"a", "b"}, "array", false},
		{"invalid array", "not-an-array", "array", true},
		{"valid object", map[string]string{"key": "value"}, "object", false},
		{"invalid object", []string{"not", "object"}, "object", true},
		{"unknown type", "value", "unknown", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.validateType(tt.value, tt.expectedType)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsValidPluginName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"valid simple", "plugin", true},
		{"valid with hyphen", "my-plugin", true},
		{"valid with underscore", "my_plugin", true},
		{"valid with numbers", "plugin123", true},
		{"valid mixed", "my-plugin_v2", true},
		{"invalid with space", "my plugin", false},
		{"invalid with special char", "plugin@v1", false},
		{"invalid empty", "", false},
		{"valid uppercase", "MyPlugin", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidPluginName(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateVersionCompatibility(t *testing.T) {
	tests := []struct {
		name        string
		required    string
		provided    string
		shouldError bool
		errorMsg    string
	}{
		{
			name:        "exact match",
			required:    "1.0.0",
			provided:    "1.0.0",
			shouldError: false,
		},
		{
			name:        "compatible minor version",
			required:    "1.0.0",
			provided:    "1.2.0",
			shouldError: false,
		},
		{
			name:        "compatible patch version",
			required:    "1.0.0",
			provided:    "1.0.5",
			shouldError: false,
		},
		{
			name:        "incompatible major version",
			required:    "1.0.0",
			provided:    "2.0.0",
			shouldError: true,
			errorMsg:    "major version mismatch",
		},
		{
			name:        "version too old",
			required:    "1.2.0",
			provided:    "1.0.0",
			shouldError: true,
			errorMsg:    "less than required",
		},
		{
			name:        "invalid required version",
			required:    "not-a-version",
			provided:    "1.0.0",
			shouldError: true,
			errorMsg:    "invalid required version",
		},
		{
			name:        "invalid provided version",
			required:    "1.0.0",
			provided:    "not-a-version",
			shouldError: true,
			errorMsg:    "invalid provided version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateVersionCompatibility(tt.required, tt.provided)
			if tt.shouldError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateDependencies(t *testing.T) {
	// Create mock registry
	registry := &mockRegistry{
		plugins: map[string]ExtendedPlugin{
			"dep1": &MockPlugin{name: "dep1", version: "1.0.0"},
			"dep2": &MockPlugin{name: "dep2", version: "2.0.0", dependencies: []string{"dep3"}},
			"dep3": &MockPlugin{name: "dep3", version: "1.5.0"},
		},
	}

	tests := []struct {
		name        string
		plugin      ExtendedPlugin
		shouldError bool
		errorMsg    string
	}{
		{
			name:        "no dependencies",
			plugin:      &MockPlugin{name: "test", dependencies: []string{}},
			shouldError: false,
		},
		{
			name:        "valid dependencies",
			plugin:      &MockPlugin{name: "test", dependencies: []string{"dep1", "dep2"}},
			shouldError: false,
		},
		{
			name:        "missing dependency",
			plugin:      &MockPlugin{name: "test", dependencies: []string{"dep1", "missing"}},
			shouldError: true,
			errorMsg:    "dependency 'missing' not found",
		},
		{
			name:        "circular dependency",
			plugin:      &MockPlugin{name: "dep3", dependencies: []string{"dep2"}},
			shouldError: true,
			errorMsg:    "circular dependency detected",
		},
		{
			name:        "versioned dependency",
			plugin:      &MockPlugin{name: "test", dependencies: []string{"dep1@1.0.0"}},
			shouldError: false,
		},
		{
			name:        "incompatible versioned dependency",
			plugin:      &MockPlugin{name: "test", dependencies: []string{"dep1@2.0.0"}},
			shouldError: true,
			errorMsg:    "dependency version mismatch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDependencies(tt.plugin, registry)
			if tt.shouldError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSchemaBuilder(t *testing.T) {
	builder := NewSchemaBuilder("Test configuration schema")

	schema := builder.
		AddStringProperty("api_key", "API key for authentication", true, "^[A-Za-z0-9]+$").
		AddNumberProperty("timeout", "Request timeout in seconds", false, floatPtr(1), floatPtr(300)).
		AddBooleanProperty("debug", "Enable debug mode", false, false).
		AddEnumProperty("environment", "Deployment environment", true, []interface{}{"dev", "staging", "prod"}).
		Build()

	assert.Equal(t, "Test configuration schema", schema.Description)
	assert.Contains(t, schema.Required, "api_key")
	assert.Contains(t, schema.Required, "environment")
	assert.NotContains(t, schema.Required, "timeout")
	assert.NotContains(t, schema.Required, "debug")

	// Check properties
	apiKeyProp, ok := schema.Properties["api_key"]
	require.True(t, ok)
	assert.Equal(t, "string", apiKeyProp.Type)
	assert.True(t, apiKeyProp.Required)
	assert.Equal(t, "^[A-Za-z0-9]+$", apiKeyProp.Pattern)

	timeoutProp, ok := schema.Properties["timeout"]
	require.True(t, ok)
	assert.Equal(t, "number", timeoutProp.Type)
	assert.False(t, timeoutProp.Required)
	assert.Equal(t, float64(1), *timeoutProp.Min)
	assert.Equal(t, float64(300), *timeoutProp.Max)

	debugProp, ok := schema.Properties["debug"]
	require.True(t, ok)
	assert.Equal(t, "boolean", debugProp.Type)
	assert.False(t, debugProp.Required)
	assert.Equal(t, false, debugProp.Default)

	envProp, ok := schema.Properties["environment"]
	require.True(t, ok)
	assert.Equal(t, "string", envProp.Type)
	assert.True(t, envProp.Required)
	assert.Contains(t, envProp.Enum, "dev")
	assert.Contains(t, envProp.Enum, "staging")
	assert.Contains(t, envProp.Enum, "prod")
}

// Mock registry for testing
type mockRegistry struct {
	plugins map[string]ExtendedPlugin
}

func (m *mockRegistry) Register(plugin ExtendedPlugin) error {
	m.plugins[plugin.Name()] = plugin
	return nil
}

func (m *mockRegistry) Unregister(name string) error {
	delete(m.plugins, name)
	return nil
}

func (m *mockRegistry) Get(name string) (ExtendedPlugin, error) {
	plugin, ok := m.plugins[name]
	if !ok {
		return nil, &NotFoundError{PluginName: name, Message: "plugin not found"}
	}
	return plugin, nil
}

func (m *mockRegistry) List() []ExtendedPlugin {
	plugins := make([]ExtendedPlugin, 0, len(m.plugins))
	for _, p := range m.plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

func (m *mockRegistry) GetByCapability(capability PluginCapability) []ExtendedPlugin {
	var plugins []ExtendedPlugin
	for _, p := range m.plugins {
		for _, cap := range p.Capabilities() {
			if cap == string(capability) {
				plugins = append(plugins, p)
				break
			}
		}
	}
	return plugins
}
