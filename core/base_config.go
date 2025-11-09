package core

import (
	"fmt"
	"time"
)

// BaseConfig provides common configuration fields shared by all modules.
// Module developers can embed BaseConfig to reduce boilerplate code and
// provide consistent configuration patterns across the framework.
//
// BaseConfig provides common fields:
//   - Enabled: Whether the module is enabled (default: true)
//   - Timeout: Operation timeout duration (default: 30s)
//   - Settings: Arbitrary key-value settings for module-specific config
//
// Example usage:
//
//	type MyModuleConfig struct {
//	    *BaseConfig
//	    CustomField string
//	}
//
//	func NewMyModuleConfig() *MyModuleConfig {
//	    return &MyModuleConfig{
//	        BaseConfig: NewBaseConfig().
//	            WithTimeout(1 * time.Minute).
//	            WithSetting("key", "value"),
//	        CustomField: "default",
//	    }
//	}
//
//	// Validate can delegate to BaseConfig
//	func (c *MyModuleConfig) Validate() error {
//	    if err := c.BaseConfig.Validate(); err != nil {
//	        return err
//	    }
//	    // Custom validation here
//	    return nil
//	}
//
// Benefits:
//   - Reduces config boilerplate across modules
//   - Provides consistent configuration API
//   - Enforces validation standards
//   - Fluent API for easy configuration
//   - Immutable after construction (thread-safe)
type BaseConfig struct {
	enabled  bool
	timeout  time.Duration
	settings map[string]interface{}
}

// NewBaseConfig creates a new BaseConfig with sensible defaults.
// The config is initialized with:
//   - Enabled: true (module enabled by default)
//   - Timeout: 30 seconds (reasonable default for most operations)
//   - Settings: empty map (no custom settings)
//
// Use the fluent API methods (WithEnabled, WithTimeout, WithSettings, WithSetting)
// to customize:
//
//	cfg := NewBaseConfig().
//	    WithEnabled(true).
//	    WithTimeout(1 * time.Minute).
//	    WithSetting("key", "value")
func NewBaseConfig() *BaseConfig {
	return &BaseConfig{
		enabled:  true,
		timeout:  30 * time.Second,
		settings: make(map[string]interface{}),
	}
}

// WithEnabled sets whether the module is enabled and returns a new BaseConfig.
// This method returns a new instance to maintain immutability.
//
// Example:
//
//	cfg := NewBaseConfig().WithEnabled(false)
func (c *BaseConfig) WithEnabled(enabled bool) *BaseConfig {
	return &BaseConfig{
		enabled:  enabled,
		timeout:  c.timeout,
		settings: c.copySettings(),
	}
}

// WithTimeout sets the operation timeout and returns a new BaseConfig.
// This method returns a new instance to maintain immutability.
//
// Example:
//
//	cfg := NewBaseConfig().WithTimeout(5 * time.Minute)
//
// Note: Timeout must be > 0 to pass validation.
func (c *BaseConfig) WithTimeout(timeout time.Duration) *BaseConfig {
	return &BaseConfig{
		enabled:  c.enabled,
		timeout:  timeout,
		settings: c.copySettings(),
	}
}

// WithSettings replaces all settings and returns a new BaseConfig.
// This method returns a new instance to maintain immutability.
//
// If nil is provided, an empty map will be used.
//
// Example:
//
//	cfg := NewBaseConfig().WithSettings(map[string]interface{}{
//	    "key1": "value1",
//	    "key2": 123,
//	})
func (c *BaseConfig) WithSettings(settings map[string]interface{}) *BaseConfig {
	newSettings := make(map[string]interface{})
	if settings != nil {
		for k, v := range settings {
			newSettings[k] = v
		}
	}

	return &BaseConfig{
		enabled:  c.enabled,
		timeout:  c.timeout,
		settings: newSettings,
	}
}

// WithSetting adds or updates a single setting and returns a new BaseConfig.
// This method returns a new instance to maintain immutability.
//
// Example:
//
//	cfg := NewBaseConfig().
//	    WithSetting("key1", "value1").
//	    WithSetting("key2", 123)
func (c *BaseConfig) WithSetting(key string, value interface{}) *BaseConfig {
	newSettings := c.copySettings()
	newSettings[key] = value

	return &BaseConfig{
		enabled:  c.enabled,
		timeout:  c.timeout,
		settings: newSettings,
	}
}

// IsEnabled returns whether the module is enabled.
//
// Example:
//
//	if cfg.IsEnabled() {
//	    // Module is active
//	}
func (c *BaseConfig) IsEnabled() bool {
	return c.enabled
}

// GetTimeout returns the configured operation timeout.
//
// Example:
//
//	timeout := cfg.GetTimeout()
//	ctx, cancel := context.WithTimeout(context.Background(), timeout)
//	defer cancel()
func (c *BaseConfig) GetTimeout() time.Duration {
	return c.timeout
}

// GetSettings returns a copy of all settings to prevent external modification.
// Modifying the returned map will not affect the config.
//
// Example:
//
//	settings := cfg.GetSettings()
//	for key, value := range settings {
//	    fmt.Printf("%s: %v\n", key, value)
//	}
func (c *BaseConfig) GetSettings() map[string]interface{} {
	return c.copySettings()
}

// GetSetting returns the value for a specific setting key.
// Returns (value, true) if the key exists, (nil, false) otherwise.
//
// Example:
//
//	if val, ok := cfg.GetSetting("key"); ok {
//	    fmt.Printf("Found: %v\n", val)
//	} else {
//	    fmt.Println("Key not found")
//	}
func (c *BaseConfig) GetSetting(key string) (interface{}, bool) {
	val, ok := c.settings[key]
	return val, ok
}

// Validate checks that the configuration is valid.
// Returns an error if validation fails.
//
// Validation rules:
//   - Timeout must be greater than 0
//
// Note: Enabled field is not validated - modules can be disabled.
// Settings are optional and not validated at this level.
//
// Example:
//
//	if err := cfg.Validate(); err != nil {
//	    return fmt.Errorf("invalid config: %w", err)
//	}
func (c *BaseConfig) Validate() error {
	if c.timeout <= 0 {
		return fmt.Errorf("timeout must be greater than 0")
	}
	return nil
}

// copySettings creates a deep copy of the settings map.
// This prevents external modification of internal state.
func (c *BaseConfig) copySettings() map[string]interface{} {
	if c.settings == nil {
		return make(map[string]interface{})
	}

	copy := make(map[string]interface{}, len(c.settings))
	for k, v := range c.settings {
		copy[k] = v
	}
	return copy
}
