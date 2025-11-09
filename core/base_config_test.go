package core

import (
	"testing"
	"time"
)

// TestNewBaseConfig verifies that NewBaseConfig returns valid defaults
func TestNewBaseConfig(t *testing.T) {
	cfg := NewBaseConfig()

	if cfg == nil {
		t.Fatal("NewBaseConfig() returned nil")
	}

	// Verify defaults
	if !cfg.IsEnabled() {
		t.Error("expected enabled=true by default")
	}

	expectedTimeout := 30 * time.Second
	if cfg.GetTimeout() != expectedTimeout {
		t.Errorf("expected timeout=%v, got %v", expectedTimeout, cfg.GetTimeout())
	}

	settings := cfg.GetSettings()
	if settings == nil {
		t.Error("expected non-nil settings map")
	}
	if len(settings) != 0 {
		t.Errorf("expected empty settings map, got %d entries", len(settings))
	}
}

// TestBaseConfigWithEnabled verifies the WithEnabled fluent API method
func TestBaseConfigWithEnabled(t *testing.T) {
	tests := []struct {
		name     string
		enabled  bool
		expected bool
	}{
		{"enable module", true, true},
		{"disable module", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewBaseConfig().WithEnabled(tt.enabled)

			if cfg.IsEnabled() != tt.expected {
				t.Errorf("expected enabled=%v, got %v", tt.expected, cfg.IsEnabled())
			}
		})
	}
}

// TestBaseConfigWithTimeout verifies the WithTimeout fluent API method
func TestBaseConfigWithTimeout(t *testing.T) {
	tests := []struct {
		name     string
		timeout  time.Duration
		expected time.Duration
	}{
		{"1 second", 1 * time.Second, 1 * time.Second},
		{"5 minutes", 5 * time.Minute, 5 * time.Minute},
		{"1 hour", 1 * time.Hour, 1 * time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewBaseConfig().WithTimeout(tt.timeout)

			if cfg.GetTimeout() != tt.expected {
				t.Errorf("expected timeout=%v, got %v", tt.expected, cfg.GetTimeout())
			}
		})
	}
}

// TestBaseConfigWithSettings verifies the WithSettings fluent API method
func TestBaseConfigWithSettings(t *testing.T) {
	tests := []struct {
		name     string
		settings map[string]interface{}
		validate func(*testing.T, *BaseConfig)
	}{
		{
			name:     "nil settings",
			settings: nil,
			validate: func(t *testing.T, cfg *BaseConfig) {
				if cfg.GetSettings() == nil {
					t.Error("expected non-nil settings map even when nil provided")
				}
			},
		},
		{
			name:     "empty settings",
			settings: map[string]interface{}{},
			validate: func(t *testing.T, cfg *BaseConfig) {
				if len(cfg.GetSettings()) != 0 {
					t.Errorf("expected empty settings, got %d entries", len(cfg.GetSettings()))
				}
			},
		},
		{
			name: "single setting",
			settings: map[string]interface{}{
				"key1": "value1",
			},
			validate: func(t *testing.T, cfg *BaseConfig) {
				settings := cfg.GetSettings()
				if len(settings) != 1 {
					t.Errorf("expected 1 setting, got %d", len(settings))
				}
				if settings["key1"] != "value1" {
					t.Errorf("expected key1=value1, got %v", settings["key1"])
				}
			},
		},
		{
			name: "multiple settings",
			settings: map[string]interface{}{
				"key1": "value1",
				"key2": 123,
				"key3": true,
			},
			validate: func(t *testing.T, cfg *BaseConfig) {
				settings := cfg.GetSettings()
				if len(settings) != 3 {
					t.Errorf("expected 3 settings, got %d", len(settings))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewBaseConfig().WithSettings(tt.settings)
			tt.validate(t, cfg)
		})
	}
}

// TestBaseConfigWithSetting verifies the WithSetting fluent API method
func TestBaseConfigWithSetting(t *testing.T) {
	cfg := NewBaseConfig().
		WithSetting("key1", "value1").
		WithSetting("key2", 123).
		WithSetting("key3", true)

	// Verify all settings were added
	val1, ok1 := cfg.GetSetting("key1")
	if !ok1 || val1 != "value1" {
		t.Errorf("expected key1=value1, got %v (exists=%v)", val1, ok1)
	}

	val2, ok2 := cfg.GetSetting("key2")
	if !ok2 || val2 != 123 {
		t.Errorf("expected key2=123, got %v (exists=%v)", val2, ok2)
	}

	val3, ok3 := cfg.GetSetting("key3")
	if !ok3 || val3 != true {
		t.Errorf("expected key3=true, got %v (exists=%v)", val3, ok3)
	}

	// Verify non-existent key
	_, ok := cfg.GetSetting("nonexistent")
	if ok {
		t.Error("expected nonexistent key to return false")
	}
}

// TestBaseConfigMethodChaining verifies fluent API method chaining
func TestBaseConfigMethodChaining(t *testing.T) {
	cfg := NewBaseConfig().
		WithEnabled(false).
		WithTimeout(1 * time.Minute).
		WithSettings(map[string]interface{}{"key": "value"}).
		WithSetting("extra", "data")

	// Verify all settings applied
	if cfg.IsEnabled() {
		t.Error("expected enabled=false")
	}

	if cfg.GetTimeout() != 1*time.Minute {
		t.Errorf("expected timeout=1m, got %v", cfg.GetTimeout())
	}

	val, ok := cfg.GetSetting("key")
	if !ok || val != "value" {
		t.Errorf("expected key=value, got %v (exists=%v)", val, ok)
	}

	extra, ok := cfg.GetSetting("extra")
	if !ok || extra != "data" {
		t.Errorf("expected extra=data, got %v (exists=%v)", extra, ok)
	}
}

// TestBaseConfigImmutability verifies that With* methods return new instances
func TestBaseConfigImmutability(t *testing.T) {
	original := NewBaseConfig()
	originalEnabled := original.IsEnabled()
	originalTimeout := original.GetTimeout()

	// Modify via With* methods
	modified := original.WithEnabled(false).WithTimeout(1 * time.Second)

	// Verify original is unchanged
	if original.IsEnabled() != originalEnabled {
		t.Error("original config was mutated (enabled changed)")
	}
	if original.GetTimeout() != originalTimeout {
		t.Error("original config was mutated (timeout changed)")
	}

	// Verify modified has new values
	if modified.IsEnabled() {
		t.Error("modified config should have enabled=false")
	}
	if modified.GetTimeout() != 1*time.Second {
		t.Error("modified config should have timeout=1s")
	}
}

// TestBaseConfigGetSettingsImmutability verifies GetSettings returns a copy
func TestBaseConfigGetSettingsImmutability(t *testing.T) {
	cfg := NewBaseConfig().WithSetting("key", "value")

	// Get settings and modify the returned map
	settings := cfg.GetSettings()
	settings["key"] = "modified"
	settings["newkey"] = "newvalue"

	// Verify original config is unchanged
	val, _ := cfg.GetSetting("key")
	if val != "value" {
		t.Error("original config was mutated via GetSettings()")
	}

	_, exists := cfg.GetSetting("newkey")
	if exists {
		t.Error("new key was added to original config")
	}
}

// TestBaseConfigValidate verifies the Validate method
func TestBaseConfigValidate(t *testing.T) {
	tests := []struct {
		name      string
		config    *BaseConfig
		expectErr bool
		errMsg    string
	}{
		{
			name:      "valid default config",
			config:    NewBaseConfig(),
			expectErr: false,
		},
		{
			name:      "valid custom config",
			config:    NewBaseConfig().WithTimeout(1 * time.Minute),
			expectErr: false,
		},
		{
			name:      "zero timeout",
			config:    NewBaseConfig().WithTimeout(0),
			expectErr: true,
			errMsg:    "timeout must be greater than 0",
		},
		{
			name:      "negative timeout",
			config:    NewBaseConfig().WithTimeout(-1 * time.Second),
			expectErr: true,
			errMsg:    "timeout must be greater than 0",
		},
		{
			name: "disabled with zero timeout",
			config: NewBaseConfig().
				WithEnabled(false).
				WithTimeout(0),
			expectErr: true,
			errMsg:    "timeout must be greater than 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.expectErr && err == nil {
				t.Errorf("expected error containing %q, got nil", tt.errMsg)
			}

			if !tt.expectErr && err != nil {
				t.Errorf("expected no error, got: %v", err)
			}

			if tt.expectErr && err != nil {
				// Check error message contains expected text
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("expected error %q, got %q", tt.errMsg, err.Error())
				}
			}
		})
	}
}

// TestBaseConfigEmbedding verifies BaseConfig can be embedded in module configs
func TestBaseConfigEmbedding(t *testing.T) {
	// Example module config
	type ModuleConfig struct {
		*BaseConfig
		CustomField string
	}

	// Create module config with embedded BaseConfig
	cfg := &ModuleConfig{
		BaseConfig:  NewBaseConfig().WithTimeout(1 * time.Minute),
		CustomField: "custom value",
	}

	// Verify embedded methods work
	if !cfg.IsEnabled() {
		t.Error("expected embedded IsEnabled() to return true")
	}

	if cfg.GetTimeout() != 1*time.Minute {
		t.Error("expected embedded GetTimeout() to return 1m")
	}

	// Verify custom field
	if cfg.CustomField != "custom value" {
		t.Error("custom field not accessible")
	}

	// Verify Validate() works
	if err := cfg.Validate(); err != nil {
		t.Errorf("validation failed: %v", err)
	}
}

// TestBaseConfigConcurrentRead verifies thread-safety for concurrent reads
func TestBaseConfigConcurrentRead(t *testing.T) {
	cfg := NewBaseConfig().
		WithTimeout(1 * time.Minute).
		WithSetting("key1", "value1").
		WithSetting("key2", "value2")

	// Spawn multiple goroutines reading concurrently
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				_ = cfg.IsEnabled()
				_ = cfg.GetTimeout()
				_ = cfg.GetSettings()
				_, _ = cfg.GetSetting("key1")
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
}
