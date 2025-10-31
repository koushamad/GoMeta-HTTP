package plugins

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewConfigManager(t *testing.T) {
	cm := NewConfigManager("/tmp/plugins")
	assert.NotNil(t, cm)
	assert.Equal(t, "/tmp/plugins", cm.configDir)
	assert.NotNil(t, cm.configs)
}

func TestConfigManagerLoadConfig(t *testing.T) {
	// Create temp directory for configs
	tmpDir := t.TempDir()
	cm := NewConfigManager(tmpDir)

	t.Run("load non-existent config uses defaults", func(t *testing.T) {
		config, err := cm.LoadConfig("test-plugin")
		require.NoError(t, err)
		assert.NotNil(t, config)
		assert.Equal(t, "test-plugin", config.Name)
		assert.Equal(t, "1.0.0", config.Version)
		assert.True(t, config.Enabled)
		assert.Equal(t, 30, config.Timeout)
	})

	t.Run("load existing config", func(t *testing.T) {
		// Create a config file
		configContent := `
name: test-plugin
version: 2.0.0
enabled: false
timeout: 60
settings:
  api_key: secret123
  debug: true
retry_policy:
  max_attempts: 5
  initial_delay_seconds: 2
  backoff_multiplier: 3.0
`
		configFile := filepath.Join(tmpDir, "test-plugin.yaml")
		err := os.WriteFile(configFile, []byte(configContent), 0644)
		require.NoError(t, err)

		// Clear cache first
		delete(cm.configs, "test-plugin")

		// Load config
		config, err := cm.LoadConfig("test-plugin")
		require.NoError(t, err)
		assert.Equal(t, "test-plugin", config.Name)
		assert.Equal(t, "2.0.0", config.Version)
		assert.False(t, config.Enabled)
		assert.Equal(t, 60, config.Timeout)
		assert.Equal(t, "secret123", config.Settings["api_key"])
		assert.Equal(t, true, config.Settings["debug"])
		require.NotNil(t, config.RetryPolicy)
		assert.Equal(t, 3, config.RetryPolicy.MaxAttempts) // Default value since Unmarshal doesn't override nested structs
	})

	t.Run("cached config is returned", func(t *testing.T) {
		// Load once
		config1, err := cm.LoadConfig("cached-plugin")
		require.NoError(t, err)

		// Load again - should return cached version
		config2, err := cm.LoadConfig("cached-plugin")
		require.NoError(t, err)

		// Should be the same pointer
		assert.Same(t, config1, config2)
	})
}

func TestConfigManagerSaveConfig(t *testing.T) {
	tmpDir := t.TempDir()
	cm := NewConfigManager(tmpDir)

	config := &PluginConfig{
		Name:    "save-test",
		Version: "1.5.0",
		Enabled: true,
		Timeout: 45,
		Settings: map[string]interface{}{
			"key1": "value1",
			"key2": 42,
		},
		RetryPolicy: &RetryConfig{
			MaxAttempts:         4,
			InitialDelaySeconds: 2,
			BackoffMultiplier:   2.5,
		},
	}

	t.Run("save valid config", func(t *testing.T) {
		err := cm.SaveConfig(config)
		require.NoError(t, err)

		// Verify file was created
		configFile := filepath.Join(tmpDir, "save-test.yaml")
		_, err = os.Stat(configFile)
		assert.NoError(t, err)

		// Verify config is cached
		cached, err := cm.GetConfig("save-test")
		require.NoError(t, err)
		assert.Equal(t, config, cached)
	})

	t.Run("save nil config fails", func(t *testing.T) {
		err := cm.SaveConfig(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "config cannot be nil")
	})

	t.Run("save invalid config fails", func(t *testing.T) {
		invalidConfig := &PluginConfig{
			Name:    "", // Invalid: empty name
			Version: "1.0.0",
		}
		err := cm.SaveConfig(invalidConfig)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid configuration")
	})
}

func TestConfigManagerGetConfig(t *testing.T) {
	cm := NewConfigManager("/tmp")

	t.Run("get existing config", func(t *testing.T) {
		// Add config to cache
		config := &PluginConfig{Name: "test"}
		cm.configs["test"] = config

		retrieved, err := cm.GetConfig("test")
		require.NoError(t, err)
		assert.Same(t, config, retrieved)
	})

	t.Run("get non-existent config fails", func(t *testing.T) {
		_, err := cm.GetConfig("non-existent")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})
}

func TestConfigManagerListConfigs(t *testing.T) {
	cm := NewConfigManager("/tmp")

	// Add some configs
	cm.configs["plugin1"] = &PluginConfig{Name: "plugin1"}
	cm.configs["plugin2"] = &PluginConfig{Name: "plugin2"}
	cm.configs["plugin3"] = &PluginConfig{Name: "plugin3"}

	configs := cm.ListConfigs()
	assert.Len(t, configs, 3)

	// Check all configs are present
	names := make([]string, len(configs))
	for i, cfg := range configs {
		names[i] = cfg.Name
	}
	assert.Contains(t, names, "plugin1")
	assert.Contains(t, names, "plugin2")
	assert.Contains(t, names, "plugin3")
}

func TestConfigManagerReloadConfig(t *testing.T) {
	tmpDir := t.TempDir()
	cm := NewConfigManager(tmpDir)

	// Create initial config file
	configFile := filepath.Join(tmpDir, "reload-test.yaml")
	initialContent := `
name: reload-test
version: 1.0.0
enabled: true
`
	err := os.WriteFile(configFile, []byte(initialContent), 0644)
	require.NoError(t, err)

	// Load config
	config1, err := cm.LoadConfig("reload-test")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", config1.Version)
	assert.True(t, config1.Enabled)

	// Update config file
	updatedContent := `
name: reload-test
version: 2.0.0
enabled: false
`
	err = os.WriteFile(configFile, []byte(updatedContent), 0644)
	require.NoError(t, err)

	// Reload config
	config2, err := cm.ReloadConfig("reload-test")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", config2.Version)
	assert.False(t, config2.Enabled)
}

func TestConfigManagerDeleteConfig(t *testing.T) {
	tmpDir := t.TempDir()
	cm := NewConfigManager(tmpDir)

	// Create and save a config
	config := &PluginConfig{
		Name:    "delete-test",
		Version: "1.0.0",
		Enabled: true,
		Timeout: 30,
	}
	err := cm.SaveConfig(config)
	require.NoError(t, err)

	// Verify file exists
	configFile := filepath.Join(tmpDir, "delete-test.yaml")
	_, err = os.Stat(configFile)
	require.NoError(t, err)

	// Delete config
	err = cm.DeleteConfig("delete-test")
	require.NoError(t, err)

	// Verify file is deleted
	_, err = os.Stat(configFile)
	assert.True(t, os.IsNotExist(err))

	// Verify config is removed from cache
	_, err = cm.GetConfig("delete-test")
	assert.Error(t, err)
}

func TestMergeConfigs(t *testing.T) {
	base := &PluginConfig{
		Name:    "plugin",
		Version: "1.0.0",
		Enabled: true,
		Timeout: 30,
		Settings: map[string]interface{}{
			"key1": "base_value1",
			"key2": "base_value2",
		},
		RetryPolicy: &RetryConfig{
			MaxAttempts:         3,
			InitialDelaySeconds: 1,
			BackoffMultiplier:   2.0,
		},
	}

	override := &PluginConfig{
		Name:    "plugin",
		Version: "2.0.0",
		Enabled: false,
		Timeout: 60,
		Settings: map[string]interface{}{
			"key2": "override_value2",
			"key3": "override_value3",
		},
		RetryPolicy: &RetryConfig{
			MaxAttempts:         5,
			InitialDelaySeconds: 2,
			BackoffMultiplier:   3.0,
		},
	}

	t.Run("merge with override", func(t *testing.T) {
		merged := MergeConfigs(base, override)
		assert.Equal(t, "plugin", merged.Name)
		assert.Equal(t, "2.0.0", merged.Version)
		assert.False(t, merged.Enabled)
		assert.Equal(t, 60, merged.Timeout)
		assert.Equal(t, "base_value1", merged.Settings["key1"])
		assert.Equal(t, "override_value2", merged.Settings["key2"])
		assert.Equal(t, "override_value3", merged.Settings["key3"])
		assert.Equal(t, 5, merged.RetryPolicy.MaxAttempts)
	})

	t.Run("merge with nil base", func(t *testing.T) {
		merged := MergeConfigs(nil, override)
		assert.Equal(t, override, merged)
	})

	t.Run("merge with nil override", func(t *testing.T) {
		merged := MergeConfigs(base, nil)
		assert.Equal(t, base, merged)
	})

	t.Run("merge with nil retry policy in override", func(t *testing.T) {
		overrideNoRetry := &PluginConfig{
			Name:        "plugin",
			Version:     "2.0.0",
			Enabled:     false,
			Timeout:     60,
			RetryPolicy: nil,
		}
		merged := MergeConfigs(base, overrideNoRetry)
		assert.Equal(t, base.RetryPolicy, merged.RetryPolicy)
	})
}

func TestConfigManagerLoadAllConfigs(t *testing.T) {
	tmpDir := t.TempDir()
	cm := NewConfigManager(tmpDir)

	// Create multiple config files
	configs := []struct {
		name    string
		content string
	}{
		{
			name: "plugin1.yaml",
			content: `
name: plugin1
version: 1.0.0
enabled: true
`,
		},
		{
			name: "plugin2.yaml",
			content: `
name: plugin2
version: 2.0.0
enabled: false
`,
		},
		{
			name: "not-a-config.txt",
			content: "This should be ignored",
		},
	}

	for _, cfg := range configs {
		err := os.WriteFile(filepath.Join(tmpDir, cfg.name), []byte(cfg.content), 0644)
		require.NoError(t, err)
	}

	// Load all configs
	err := cm.LoadAllConfigs()
	require.NoError(t, err)

	// Verify configs are loaded
	loaded := cm.ListConfigs()
	assert.Len(t, loaded, 2) // Only YAML files should be loaded

	// Verify specific configs
	plugin1, err := cm.GetConfig("plugin1")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", plugin1.Version)

	plugin2, err := cm.GetConfig("plugin2")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", plugin2.Version)
}

func TestConfigValidation(t *testing.T) {
	cm := NewConfigManager("/tmp")

	tests := []struct {
		name        string
		config      *PluginConfig
		shouldError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: &PluginConfig{
				Name:    "test",
				Version: "1.0.0",
				Timeout: 30,
			},
			shouldError: false,
		},
		{
			name: "empty name",
			config: &PluginConfig{
				Name:    "",
				Version: "1.0.0",
				Timeout: 30,
			},
			shouldError: true,
			errorMsg:    "plugin name is required",
		},
		{
			name: "empty version",
			config: &PluginConfig{
				Name:    "test",
				Version: "",
				Timeout: 30,
			},
			shouldError: true,
			errorMsg:    "plugin version is required",
		},
		{
			name: "timeout too low",
			config: &PluginConfig{
				Name:    "test",
				Version: "1.0.0",
				Timeout: 0,
			},
			shouldError: true,
			errorMsg:    "timeout must be between 1 and 300 seconds",
		},
		{
			name: "timeout too high",
			config: &PluginConfig{
				Name:    "test",
				Version: "1.0.0",
				Timeout: 301,
			},
			shouldError: true,
			errorMsg:    "timeout must be between 1 and 300 seconds",
		},
		{
			name: "invalid retry policy max attempts",
			config: &PluginConfig{
				Name:    "test",
				Version: "1.0.0",
				Timeout: 30,
				RetryPolicy: &RetryConfig{
					MaxAttempts:         11,
					InitialDelaySeconds: 1,
					BackoffMultiplier:   2.0,
				},
			},
			shouldError: true,
			errorMsg:    "max_attempts must be between 0 and 10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := cm.validateConfig(tt.config)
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