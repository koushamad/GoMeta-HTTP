package context

import (
	stdcontext "context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"sync"
	"time"

	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/events"
)

// Context provides thread-safe shared state for GoMeta modules.
//
// Context stores key-value data that modules can use to share information
// throughout the code generation pipeline. It integrates with Config for
// application settings, Logger for structured logging, and EventBus for
// pub/sub event communication.
//
// Context embeds the standard library context.Context interface, enabling
// integration with Go's context propagation patterns including trace correlation,
// cancellation, and deadlines.
//
// All operations are thread-safe and use RWMutex for optimized concurrent access.
type Context struct {
	stdcontext.Context // Embedded stdlib context for trace correlation
	mu                 sync.RWMutex
	Data               map[string]interface{} // Exported for backward compatibility with core.Context
	Config             *config.Config
	Logger             *slog.Logger
	EventBus           *events.EventBus
	correlationID      string // Unique ID for request/pipeline correlation
}

// NewContext creates a new Context instance with the provided configuration and logger.
//
// The constructor initializes:
//   - An embedded stdlib context (context.Background()) for trace correlation
//   - An empty Data map for key-value storage
//   - The provided Config for application settings
//   - The provided Logger for structured logging
//   - A new EventBus for pub/sub event communication
//   - A unique correlation ID for request tracking
//
// Panics if cfg or logger is nil.
//
// Example:
//
//	cfg, _ := config.Load("gometa.yaml")
//	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
//	ctx := context.NewContext(cfg, logger)
func NewContext(cfg *config.Config, logger *slog.Logger) *Context {
	if cfg == nil {
		panic("context: config cannot be nil")
	}
	if logger == nil {
		panic("context: logger cannot be nil")
	}

	ctx := &Context{
		Context:       stdcontext.Background(), // Initialize with background context
		Data:          make(map[string]interface{}),
		Config:        cfg,
		Logger:        logger,
		EventBus:      events.NewEventBus(logger),
		correlationID: generateCorrelationID(),
	}

	// Add correlation ID to logger context
	ctx.Logger = logger.With("correlation_id", ctx.correlationID)

	return ctx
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

// GetCorrelationID retrieves the correlation ID for this context.
//
// The correlation ID is a unique identifier that allows tracing a request
// through the entire pipeline. It's automatically included in all log entries.
//
// This operation is thread-safe.
//
// Example:
//
//	correlationID := ctx.GetCorrelationID()
//	ctx.Logger.Info("processing request", "correlation_id", correlationID)
func (c *Context) GetCorrelationID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.correlationID
}

// SetCorrelationID sets a custom correlation ID for this context.
//
// This is useful when you want to propagate a correlation ID from an
// external system (e.g., HTTP request header, message queue).
//
// This operation is thread-safe and updates the logger to include
// the new correlation ID.
//
// Example:
//
//	ctx.SetCorrelationID(r.Header.Get("X-Request-ID"))
func (c *Context) SetCorrelationID(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if id == "" {
		return // Don't set empty correlation ID
	}

	c.correlationID = id

	// Update logger with new correlation ID
	c.Logger = c.Logger.With("correlation_id", id)
}

// generateCorrelationID generates a unique correlation ID.
//
// The ID is a 16-byte random hex string (32 characters).
// Format: 8-4-4-4-12 hex (similar to UUID but simpler).
//
// Example output: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
func generateCorrelationID() string {
	// Generate 16 random bytes
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID if random generation fails
		timestamp := time.Now().UnixNano()
		b := make([]byte, 8)
		for i := 0; i < 8; i++ {
			b[i] = byte(timestamp >> (56 - i*8))
		}
		return "fallback-" + hex.EncodeToString(b)
	}

	// Format as UUID-like string
	return hex.EncodeToString(b[:4]) + "-" +
		hex.EncodeToString(b[4:6]) + "-" +
		hex.EncodeToString(b[6:8]) + "-" +
		hex.EncodeToString(b[8:10]) + "-" +
		hex.EncodeToString(b[10:])
}

// ================================================================================
// Standard Library Context Integration
// ================================================================================

// UpdateContext updates the embedded stdlib context.
//
// This is useful for injecting trace context from observability systems.
// The operation is thread-safe.
//
// Example:
//
//	traceCtx := observability.StartSpan(ctx, "operation")
//	ctx.UpdateContext(traceCtx)
//	// Now ctx implements context.Context with trace information
func (c *Context) UpdateContext(ctx stdcontext.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Context = ctx
}

// GetStdContext returns the embedded stdlib context.
//
// This is useful when you need to pass the context to functions
// that expect a stdlib context.Context interface.
//
// Example:
//
//	stdCtx := ctx.GetStdContext()
//	observability.TrackError(stdCtx, err)
func (c *Context) GetStdContext() stdcontext.Context {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Context
}

// WithCancel creates a copy of the context with cancellation capability.
//
// Returns a new Context and a cancel function. The cancel function should
// be called when operations using the context are complete.
//
// Example:
//
//	ctx, cancel := originalCtx.WithCancel()
//	defer cancel()
//	// Use ctx for cancellable operations
func (c *Context) WithCancel() (*Context, stdcontext.CancelFunc) {
	c.mu.RLock()
	newStdCtx, cancel := stdcontext.WithCancel(c.Context)
	c.mu.RUnlock()

	newCtx := c.clone()
	newCtx.Context = newStdCtx
	return newCtx, cancel
}

// WithTimeout creates a copy of the context with a timeout.
//
// Returns a new Context and a cancel function. The context will be
// automatically cancelled after the timeout duration.
//
// Example:
//
//	ctx, cancel := originalCtx.WithTimeout(5 * time.Second)
//	defer cancel()
//	// Use ctx for operations that should timeout after 5 seconds
func (c *Context) WithTimeout(timeout time.Duration) (*Context, stdcontext.CancelFunc) {
	c.mu.RLock()
	newStdCtx, cancel := stdcontext.WithTimeout(c.Context, timeout)
	c.mu.RUnlock()

	newCtx := c.clone()
	newCtx.Context = newStdCtx
	return newCtx, cancel
}

// WithDeadline creates a copy of the context with a deadline.
//
// Returns a new Context and a cancel function. The context will be
// automatically cancelled at the specified deadline time.
//
// Example:
//
//	deadline := time.Now().Add(10 * time.Second)
//	ctx, cancel := originalCtx.WithDeadline(deadline)
//	defer cancel()
//	// Use ctx for operations that must complete before deadline
func (c *Context) WithDeadline(deadline time.Time) (*Context, stdcontext.CancelFunc) {
	c.mu.RLock()
	newStdCtx, cancel := stdcontext.WithDeadline(c.Context, deadline)
	c.mu.RUnlock()

	newCtx := c.clone()
	newCtx.Context = newStdCtx
	return newCtx, cancel
}

// clone creates a shallow copy of the Context with a new Data map.
//
// This is used internally by WithCancel, WithTimeout, and WithDeadline
// to create new context instances that share configuration but have
// independent stdlib contexts.
func (c *Context) clone() *Context {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Create new Data map with same contents
	newData := make(map[string]interface{}, len(c.Data))
	for k, v := range c.Data {
		newData[k] = v
	}

	return &Context{
		Context:       c.Context, // Will be replaced by caller
		Data:          newData,
		Config:        c.Config,        // Shared (read-only)
		Logger:        c.Logger,        // Shared (thread-safe)
		EventBus:      c.EventBus,      // Shared (thread-safe)
		correlationID: c.correlationID, // Copied
	}
}
