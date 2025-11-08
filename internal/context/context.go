package context

import (
	"log/slog"
	"sync"

	"github.com/kousha/gometa/core"
)

// Context provides thread-safe shared state for GoMeta modules.
//
// Context stores key-value data that modules can use to share information
// throughout the code generation pipeline. It integrates with Config for
// application settings, Logger for structured logging, and EventBus for
// pub/sub event communication.
//
// All operations are thread-safe and use RWMutex for optimized concurrent access.
type Context struct {
	mu       sync.RWMutex
	Data     map[string]interface{} // Exported for backward compatibility with core.Context
	Config   *core.Config
	Logger   *slog.Logger
	EventBus *core.EventBus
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
func NewContext(cfg *core.Config, logger *slog.Logger) *Context {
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
		EventBus: core.NewEventBus(logger),
	}
}
