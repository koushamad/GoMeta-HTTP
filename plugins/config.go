// Package plugins provides configuration management for the plugin system
package plugins

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// ConfigManager manages plugin configurations
type ConfigManager struct {
	// configs stores loaded plugin configurations
	configs map[string]*PluginConfig
	// configDir is the directory containing plugin configs
	configDir string
}

// NewConfigManager creates a new configuration manager
func NewConfigManager(configDir string) *ConfigManager {
	return &ConfigManager{
		configs:   make(map[string]*PluginConfig),
		configDir: configDir,
	}
}

// LoadConfig loads a plugin configuration from file
func (cm *ConfigManager) LoadConfig(pluginName string) (*PluginConfig, error) {
	// Check if config is already loaded
	if config, ok := cm.configs[pluginName]; ok {
		return config, nil
	}

	// Create new viper instance for this plugin
	v := viper.New()

	// Setup viper for this plugin
	v.SetConfigName(pluginName)
	v.SetConfigType("yaml")
	v.AddConfigPath(cm.configDir)
	v.AddConfigPath(filepath.Join(".", "configs", "plugins"))
	v.AddConfigPath(".")

	// Set environment variable prefix
	v.SetEnvPrefix(fmt.Sprintf("GOMETA_PLUGIN_%s", strings.ToUpper(pluginName)))
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))

	// Set default values
	cm.setDefaults(v, pluginName)

	// Read configuration
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Use defaults if config file not found
			config := cm.getDefaultConfig(pluginName)
			cm.configs[pluginName] = config // Cache it
			return config, nil
		}
		return nil, fmt.Errorf("failed to read config for plugin %s: %w", pluginName, err)
	}

	// Unmarshal configuration
	config := cm.getDefaultConfig(pluginName) // Start with defaults
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config for plugin %s: %w", pluginName, err)
	}

	// Validate configuration
	if err := cm.validateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid configuration for plugin %s: %w", pluginName, err)
	}

	// Cache the configuration
	cm.configs[pluginName] = config
	return config, nil
}

// SaveConfig saves a plugin configuration to file
func (cm *ConfigManager) SaveConfig(config *PluginConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	// Validate before saving
	if err := cm.validateConfig(config); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Prepare file path
	configFile := filepath.Join(cm.configDir, fmt.Sprintf("%s.yaml", config.Name))

	// Marshal configuration to YAML
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Ensure directory exists
	if err := os.MkdirAll(cm.configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Write to file
	if err := os.WriteFile(configFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	// Update cache
	cm.configs[config.Name] = config
	return nil
}

// GetConfig retrieves a cached configuration
func (cm *ConfigManager) GetConfig(pluginName string) (*PluginConfig, error) {
	if config, ok := cm.configs[pluginName]; ok {
		return config, nil
	}
	return nil, fmt.Errorf("configuration for plugin %s not found", pluginName)
}

// ListConfigs returns all loaded configurations
func (cm *ConfigManager) ListConfigs() []*PluginConfig {
	configs := make([]*PluginConfig, 0, len(cm.configs))
	for _, config := range cm.configs {
		configs = append(configs, config)
	}
	return configs
}

// ReloadConfig reloads a plugin configuration from file
func (cm *ConfigManager) ReloadConfig(pluginName string) (*PluginConfig, error) {
	// Remove from cache
	delete(cm.configs, pluginName)
	// Reload from file
	return cm.LoadConfig(pluginName)
}

// DeleteConfig deletes a plugin configuration
func (cm *ConfigManager) DeleteConfig(pluginName string) error {
	// Remove from cache
	delete(cm.configs, pluginName)

	// Delete file
	configFile := filepath.Join(cm.configDir, fmt.Sprintf("%s.yaml", pluginName))
	if err := os.Remove(configFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete config file: %w", err)
	}

	return nil
}

// setDefaults sets default values for a plugin configuration
func (cm *ConfigManager) setDefaults(v *viper.Viper, pluginName string) {
	v.SetDefault("name", pluginName)
	v.SetDefault("version", "1.0.0")
	v.SetDefault("enabled", true)
	v.SetDefault("timeout", 30)
	v.SetDefault("retry_policy.max_attempts", 3)
	v.SetDefault("retry_policy.initial_delay_seconds", 1)
	v.SetDefault("retry_policy.backoff_multiplier", 2.0)
}

// getDefaultConfig returns a default configuration for a plugin
func (cm *ConfigManager) getDefaultConfig(pluginName string) *PluginConfig {
	return &PluginConfig{
		Name:    pluginName,
		Version: "1.0.0",
		Enabled: true,
		Timeout: 30,
		Settings: make(map[string]interface{}),
		RetryPolicy: &RetryConfig{
			MaxAttempts:         3,
			InitialDelaySeconds: 1,
			BackoffMultiplier:   2.0,
		},
	}
}

// validateConfig validates a plugin configuration
func (cm *ConfigManager) validateConfig(config *PluginConfig) error {
	if config.Name == "" {
		return fmt.Errorf("plugin name is required")
	}

	if config.Version == "" {
		return fmt.Errorf("plugin version is required")
	}

	if config.Timeout < 1 || config.Timeout > 300 {
		return fmt.Errorf("timeout must be between 1 and 300 seconds")
	}

	if config.RetryPolicy != nil {
		if config.RetryPolicy.MaxAttempts < 0 || config.RetryPolicy.MaxAttempts > 10 {
			return fmt.Errorf("max_attempts must be between 0 and 10")
		}
		if config.RetryPolicy.InitialDelaySeconds < 1 || config.RetryPolicy.InitialDelaySeconds > 60 {
			return fmt.Errorf("initial_delay_seconds must be between 1 and 60")
		}
		if config.RetryPolicy.BackoffMultiplier < 1 || config.RetryPolicy.BackoffMultiplier > 10 {
			return fmt.Errorf("backoff_multiplier must be between 1 and 10")
		}
	}

	return nil
}

// MergeConfigs merges multiple plugin configurations
func MergeConfigs(base, override *PluginConfig) *PluginConfig {
	if base == nil {
		return override
	}
	if override == nil {
		return base
	}

	merged := &PluginConfig{
		Name:    override.Name,
		Version: override.Version,
		Enabled: override.Enabled,
		Timeout: override.Timeout,
		Settings: make(map[string]interface{}),
	}

	// Merge settings
	for k, v := range base.Settings {
		merged.Settings[k] = v
	}
	for k, v := range override.Settings {
		merged.Settings[k] = v
	}

	// Merge retry policy
	if override.RetryPolicy != nil {
		merged.RetryPolicy = override.RetryPolicy
	} else if base.RetryPolicy != nil {
		merged.RetryPolicy = base.RetryPolicy
	}

	return merged
}

// LoadAllConfigs loads all plugin configurations from the config directory
func (cm *ConfigManager) LoadAllConfigs() error {
	// Ensure directory exists
	if _, err := os.Stat(cm.configDir); os.IsNotExist(err) {
		return nil // No configs to load
	}

	// Read directory
	files, err := os.ReadDir(cm.configDir)
	if err != nil {
		return fmt.Errorf("failed to read config directory: %w", err)
	}

	// Load each config file
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".yaml") {
			continue
		}

		pluginName := strings.TrimSuffix(file.Name(), ".yaml")
		if _, err := cm.LoadConfig(pluginName); err != nil {
			// Log error but continue loading other configs
			fmt.Printf("Warning: failed to load config for %s: %v\n", pluginName, err)
		}
	}

	return nil
}