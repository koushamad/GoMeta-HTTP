package context

import (
	"log/slog"
	"sync"

	"github.com/kousha/gometa/internal/events"
)

// Context provides thread-safe shared state for GoMeta modules.
//
// Context stores key-value data that modules can use to share information
// throughout the code generation pipeline. It integrates with Config for
// application settings, Logger for structured logging, and EventBus for
// pub/sub event communication.
//
// All operations are thread-safe and use RWMutex for optimized concurrent access.
// Config is a forward reference to avoid import cycle.
// This will be resolved when internal/config is created.
// For now, we use interface{} and rely on the caller to pass the correct type.
type Config interface{}

type Context struct {
	mu       sync.RWMutex
	Data     map[string]interface{} // Exported for backward compatibility with core.Context
	Config   Config
	Logger   *slog.Logger
	EventBus *events.EventBus
}

// NewContext creates a new Context instance with the provided configuration and logger.
//
// The constructor initializes:
//   - An empty Data map for key-value storage
//   - The provided Config for application settings
//   - The provided Logger for structured logging
//   - A new EventBus for pub/sub event communication
//
// Panics if cfg or logger is nil.
//
// Example:
//
//	cfg := core.DefaultConfig()
//	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
//	ctx := context.NewContext(cfg, logger)
func NewContext(cfg Config, logger *slog.Logger) *Context {
	if cfg == nil {
		panic("context: config cannot be nil")
	}
	if logger == nil {
		panic("context: logger cannot be nil")
	}

	return &Context{
		Data:     make(map[string]interface{}),
		Config:   cfg,
		Logger:   logger,
		EventBus: events.NewEventBus(logger),
	}
}

// Set stores a value in the context with the given key.
//
// This operation is thread-safe and can be called concurrently from
// multiple goroutines.
//
// Example:
//
//	ctx.Set("parser.output", parsedStructs)
//	ctx.Set("module.count", 42)
func (c *Context) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Data[key] = value
}

// Get retrieves a value from the context by key.
//
// Returns the value and true if the key exists, or nil and false if not found.
// This operation is thread-safe.
//
// Example:
//
//	data, ok := ctx.Get("parser.output")
//	if !ok {
//	    log.Fatal("parser output not found")
//	}
//	structs := data.([]StructDef)
func (c *Context) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.Data[key]
	return val, ok
}

// Has checks if a key exists in the context.
//
// Returns true if the key exists, false otherwise.
// This operation is thread-safe.
//
// Example:
//
//	if ctx.Has("parser.output") {
//	    // Process the output
//	}
func (c *Context) Has(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.Data[key]
	return ok
}

// Delete removes a key from the context.
//
// This operation is thread-safe. Deleting a non-existent key is a no-op.
//
// Example:
//
//	ctx.Delete("temp.data")
func (c *Context) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.Data, key)
}

// MustGet retrieves a value from the context or panics if not found.
//
// This is useful when a key is required to exist. Use Get() for optional keys.
//
// Example:
//
//	config := ctx.MustGet("app.config").(*Config)
func (c *Context) MustGet(key string) interface{} {
	val, ok := c.Get(key)
	if !ok {
		panic("context: key not found: " + key)
	}
	return val
}

// GetString retrieves a string value from the context.
//
// Returns the string value and true if found and is a string,
// or empty string and false otherwise.
//
// Example:
//
//	name, ok := ctx.GetString("project.name")
//	if !ok {
//	    name = "default"
//	}
func (c *Context) GetString(key string) (string, bool) {
	val, ok := c.Get(key)
	if !ok {
		return "", false
	}
	str, ok := val.(string)
	return str, ok
}

// GetInt retrieves an int value from the context.
//
// Returns the int value and true if found and is an int,
// or 0 and false otherwise.
//
// Example:
//
//	count, ok := ctx.GetInt("item.count")
//	if !ok {
//	    count = 0
//	}
func (c *Context) GetInt(key string) (int, bool) {
	val, ok := c.Get(key)
	if !ok {
		return 0, false
	}
	i, ok := val.(int)
	return i, ok
}

// GetBool retrieves a bool value from the context.
//
// Returns the bool value and true if found and is a bool,
// or false and false otherwise.
//
// Example:
//
//	enabled, ok := ctx.GetBool("feature.enabled")
//	if !ok {
//	    enabled = false
//	}
func (c *Context) GetBool(key string) (bool, bool) {
	val, ok := c.Get(key)
	if !ok {
		return false, false
	}
	b, ok := val.(bool)
	return b, ok
}

// GetFloat64 retrieves a float64 value from the context.
//
// Returns the float64 value and true if found and is a float64,
// or 0.0 and false otherwise.
//
// Example:
//
//	price, ok := ctx.GetFloat64("item.price")
//	if !ok {
//	    price = 0.0
//	}
func (c *Context) GetFloat64(key string) (float64, bool) {
	val, ok := c.Get(key)
	if !ok {
		return 0.0, false
	}
	f, ok := val.(float64)
	return f, ok
}

// GetStringSlice retrieves a []string value from the context.
//
// Returns the string slice and true if found and is a []string,
// or nil and false otherwise.
//
// Example:
//
//	tags, ok := ctx.GetStringSlice("item.tags")
//	if !ok {
//	    tags = []string{}
//	}
func (c *Context) GetStringSlice(key string) ([]string, bool) {
	val, ok := c.Get(key)
	if !ok {
		return nil, false
	}
	slice, ok := val.([]string)
	return slice, ok
}

// GetStringMap retrieves a map[string]interface{} value from the context.
//
// Returns the map and true if found and is a map[string]interface{},
// or nil and false otherwise.
//
// Example:
//
//	metadata, ok := ctx.GetStringMap("item.metadata")
//	if !ok {
//	    metadata = make(map[string]interface{})
//	}
func (c *Context) GetStringMap(key string) (map[string]interface{}, bool) {
	val, ok := c.Get(key)
	if !ok {
		return nil, false
	}
	m, ok := val.(map[string]interface{})
	return m, ok
}
