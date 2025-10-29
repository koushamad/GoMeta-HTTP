package core

import (
	"log/slog"
	"sync"
)

// Context holds shared state between all modules
type Context struct {
	mu       sync.RWMutex
	Data     map[string]interface{}
	Config   *Config
	Logger   *slog.Logger
	EventBus *EventBus // Event bus for pub/sub communication
}

// NewContext creates a new context instance
func NewContext(config *Config, logger *slog.Logger) *Context {
	return &Context{
		Data:     make(map[string]interface{}),
		Config:   config,
		Logger:   logger,
		EventBus: NewEventBus(logger),
	}
}

// Set stores a value in the context
func (c *Context) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Data[key] = value
}

// Get retrieves a value from the context
func (c *Context) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.Data[key]
	return val, ok
}

// MustGet retrieves a value from the context or panics
func (c *Context) MustGet(key string) interface{} {
	val, ok := c.Get(key)
	if !ok {
		panic("key not found in context: " + key)
	}
	return val
}
