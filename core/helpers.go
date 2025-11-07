package core

import "fmt"

// ContextHelpers provides reusable context operations
type ContextHelpers struct{}

// GetStringOrDefault retrieves a string value from context with a default fallback
func (h *ContextHelpers) GetStringOrDefault(ctx *Context, key string, defaultValue string) string {
	value, ok := ctx.Get(key)
	if !ok {
		return defaultValue
	}

	str, ok := value.(string)
	if !ok {
		return defaultValue
	}

	return str
}

// MustGetString retrieves a string value from context or returns an error
func (h *ContextHelpers) MustGetString(ctx *Context, key string) (string, error) {
	value, ok := ctx.Get(key)
	if !ok {
		return "", fmt.Errorf("required key '%s' not found in context", key)
	}

	str, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("value for key '%s' is not a string", key)
	}

	return str, nil
}

// GetBoolOrDefault retrieves a bool value from context with a default fallback
func (h *ContextHelpers) GetBoolOrDefault(ctx *Context, key string, defaultValue bool) bool {
	value, ok := ctx.Get(key)
	if !ok {
		return defaultValue
	}

	b, ok := value.(bool)
	if !ok {
		return defaultValue
	}

	return b
}

// GetIntOrDefault retrieves an int value from context with a default fallback
func (h *ContextHelpers) GetIntOrDefault(ctx *Context, key string, defaultValue int) int {
	value, ok := ctx.Get(key)
	if !ok {
		return defaultValue
	}

	i, ok := value.(int)
	if !ok {
		return defaultValue
	}

	return i
}

// SetIfNotExists sets a value in context only if the key doesn't already exist
func (h *ContextHelpers) SetIfNotExists(ctx *Context, key string, value interface{}) bool {
	_, exists := ctx.Get(key)
	if exists {
		return false
	}

	ctx.Set(key, value)
	return true
}

// NewContextHelpers creates a new context helpers instance
func NewContextHelpers() *ContextHelpers {
	return &ContextHelpers{}
}

// Global helpers instance for convenience
var Helpers = NewContextHelpers()
