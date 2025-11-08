// Package context provides thread-safe shared state management for GoMeta modules.
//
// The context package implements a concurrent-safe key-value store that allows
// GoMeta modules to share data, configuration, and events throughout the
// code generation pipeline.
//
// Key Features:
//   - Thread-safe operations using sync.RWMutex
//   - MVCC (Multi-Version Concurrency Control) transaction support
//   - Typed key system for type-safe value access
//   - Integration with Config, Logger, and EventBus
//   - Backward compatible with core.Context
//
// Basic Usage:
//
//	cfg := config.Default()
//	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
//	ctx := context.NewContext(cfg, logger)
//
//	// Store data
//	ctx.Set("parser.output", parsedStructs)
//
//	// Retrieve data
//	data, ok := ctx.Get("parser.output")
//	if !ok {
//	    log.Fatal("data not found")
//	}
//
// Thread Safety:
//
// All Context methods are thread-safe and can be called concurrently
// from multiple goroutines. The implementation uses RWMutex to optimize
// for read-heavy workloads.
//
// Transactions:
//
// For atomic multi-key updates, use the transaction system:
//
//	tx := ctx.BeginTransaction()
//	tx.Set("key1", value1)
//	tx.Set("key2", value2)
//	tx.Commit()  // Atomically applies all changes
//
// Integration:
//
// Context integrates with:
//   - internal/config: Provides configuration access
//   - log/slog: Structured logging
//   - core/eventbus: Event pub/sub mechanism
//
package context
