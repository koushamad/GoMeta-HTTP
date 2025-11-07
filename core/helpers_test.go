package core

import (
	"testing"
)

func TestContextHelpers_GetStringOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		setupContext func(*Context)
		key          string
		defaultValue string
		expected     string
	}{
		{
			name: "returns value when key exists",
			setupContext: func(ctx *Context) {
				ctx.Set("name", "John")
			},
			key:          "name",
			defaultValue: "Unknown",
			expected:     "John",
		},
		{
			name:         "returns default when key missing",
			setupContext: func(ctx *Context) {},
			key:          "name",
			defaultValue: "Unknown",
			expected:     "Unknown",
		},
		{
			name: "returns default when value is wrong type",
			setupContext: func(ctx *Context) {
				ctx.Set("name", 123)
			},
			key:          "name",
			defaultValue: "Unknown",
			expected:     "Unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			logger := NewLogger(cfg.Logging)
			ctx := NewContext(cfg, logger)
			helpers := NewContextHelpers()

			tt.setupContext(ctx)

			result := helpers.GetStringOrDefault(ctx, tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestContextHelpers_MustGetString(t *testing.T) {
	tests := []struct {
		name         string
		setupContext func(*Context)
		key          string
		expectError  bool
		expected     string
	}{
		{
			name: "returns value when key exists",
			setupContext: func(ctx *Context) {
				ctx.Set("name", "John")
			},
			key:         "name",
			expectError: false,
			expected:    "John",
		},
		{
			name:         "returns error when key missing",
			setupContext: func(ctx *Context) {},
			key:          "name",
			expectError:  true,
		},
		{
			name: "returns error when value is wrong type",
			setupContext: func(ctx *Context) {
				ctx.Set("name", 123)
			},
			key:         "name",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			logger := NewLogger(cfg.Logging)
			ctx := NewContext(cfg, logger)
			helpers := NewContextHelpers()

			tt.setupContext(ctx)

			result, err := helpers.MustGetString(ctx, tt.key)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
				if result != tt.expected {
					t.Errorf("expected %s, got %s", tt.expected, result)
				}
			}
		})
	}
}

func TestContextHelpers_GetBoolOrDefault(t *testing.T) {
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)
	helpers := NewContextHelpers()

	// Test with existing bool value
	ctx.Set("enabled", true)
	result := helpers.GetBoolOrDefault(ctx, "enabled", false)
	if result != true {
		t.Errorf("expected true, got false")
	}

	// Test with missing key
	result = helpers.GetBoolOrDefault(ctx, "missing", true)
	if result != true {
		t.Errorf("expected true (default), got false")
	}

	// Test with wrong type
	ctx.Set("wrong", "not a bool")
	result = helpers.GetBoolOrDefault(ctx, "wrong", false)
	if result != false {
		t.Errorf("expected false (default), got true")
	}
}

func TestContextHelpers_GetIntOrDefault(t *testing.T) {
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)
	helpers := NewContextHelpers()

	// Test with existing int value
	ctx.Set("count", 42)
	result := helpers.GetIntOrDefault(ctx, "count", 0)
	if result != 42 {
		t.Errorf("expected 42, got %d", result)
	}

	// Test with missing key
	result = helpers.GetIntOrDefault(ctx, "missing", 100)
	if result != 100 {
		t.Errorf("expected 100 (default), got %d", result)
	}

	// Test with wrong type
	ctx.Set("wrong", "not an int")
	result = helpers.GetIntOrDefault(ctx, "wrong", 0)
	if result != 0 {
		t.Errorf("expected 0 (default), got %d", result)
	}
}

func TestContextHelpers_SetIfNotExists(t *testing.T) {
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)
	helpers := NewContextHelpers()

	// Test setting new key
	wasSet := helpers.SetIfNotExists(ctx, "name", "John")
	if !wasSet {
		t.Errorf("expected SetIfNotExists to return true for new key")
	}

	value, ok := ctx.Get("name")
	if !ok || value.(string) != "John" {
		t.Errorf("expected value to be set")
	}

	// Test not overwriting existing key
	wasSet = helpers.SetIfNotExists(ctx, "name", "Jane")
	if wasSet {
		t.Errorf("expected SetIfNotExists to return false for existing key")
	}

	value, ok = ctx.Get("name")
	if !ok || value.(string) != "John" {
		t.Errorf("expected original value to remain unchanged")
	}
}

func TestHelpers_GlobalInstance(t *testing.T) {
	if Helpers == nil {
		t.Errorf("global Helpers instance should not be nil")
	}

	// Test that global instance works
	cfg := DefaultConfig()
	logger := NewLogger(cfg.Logging)
	ctx := NewContext(cfg, logger)
	ctx.Set("test", "value")

	result := Helpers.GetStringOrDefault(ctx, "test", "default")
	if result != "value" {
		t.Errorf("global Helpers instance should work correctly")
	}
}
