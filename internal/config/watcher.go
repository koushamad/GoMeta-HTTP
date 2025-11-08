// Package config provides configuration loading and validation for GoMeta.
package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// WatchOptions configures the behavior of Config.Watch().
// These options allow customization of file watching behavior.
type WatchOptions struct {
	// DebounceDuration is the quiet period required before reloading.
	// Rapid file modifications within this window are collapsed into a single reload.
	// Default: 300ms
	DebounceDuration time.Duration
}

// watchContext holds the internal state for a watching operation.
// This is kept separate from Config to avoid polluting the Config struct.
type watchContext struct {
	config       *Config
	filePath     string
	logger       Logger
	eventBus     EventBus
	mu           *sync.RWMutex
	reloadCount  *int64
	reloadErrors *int64
	lastReloadAt *time.Time
}

// Logger interface for structured logging.
// This allows the config package to use the core logger without importing it.
type Logger interface {
	Info(msg string, keysAndValues ...interface{})
	Debug(msg string, keysAndValues ...interface{})
	Error(msg string, err error, keysAndValues ...interface{})
}

// EventBus interface for event publishing.
// This allows the config package to publish events without importing the core package.
type EventBus interface {
	Publish(eventName string, data interface{})
}

// ConfigMetadata holds internal metadata for config watching.
// These fields are not part of the public Config struct to avoid confusion.
type ConfigMetadata struct {
	FilePath     string
	Logger       Logger
	EventBus     EventBus
	Mu           sync.RWMutex
	ReloadCount  int64
	ReloadErrors int64
	LastReloadAt time.Time
}

// Global metadata storage (keyed by config instance)
var (
	metadataMu sync.RWMutex
	metadata   = make(map[*Config]*ConfigMetadata)
)

// SetMetadata stores metadata for a config instance.
// This is typically called by the loader after creating a Config.
func SetMetadata(cfg *Config, filePath string, logger Logger, eventBus EventBus) {
	metadataMu.Lock()
	defer metadataMu.Unlock()

	metadata[cfg] = &ConfigMetadata{
		FilePath: filePath,
		Logger:   logger,
		EventBus: eventBus,
	}
}

// getMetadata retrieves metadata for a config instance.
func getMetadata(cfg *Config) (*ConfigMetadata, bool) {
	metadataMu.RLock()
	defer metadataMu.RUnlock()

	md, ok := metadata[cfg]
	return md, ok
}

// Watch monitors the configuration file for changes and reloads automatically.
// It blocks until ctx is cancelled or an unrecoverable error occurs.
//
// The onChange callback is called whenever a valid configuration change is detected.
// If the new configuration fails validation, it is rejected and the old config retained.
//
// File changes are debounced (default 300ms) to prevent reload storms from rapid edits.
//
// Example:
//
//	ctx := context.Background()
//	err := config.Watch(ctx, func(newCfg *Config) {
//	    log.Printf("Config reloaded: %+v", newCfg)
//	})
func (c *Config) Watch(ctx context.Context, onChange func(*Config)) error {
	return c.WatchWithOptions(ctx, onChange, WatchOptions{
		DebounceDuration: 300 * time.Millisecond,
	})
}

// WatchWithOptions is like Watch but allows customization via WatchOptions.
//
// Example:
//
//	opts := WatchOptions{DebounceDuration: 500 * time.Millisecond}
//	err := config.WatchWithOptions(ctx, onChange, opts)
func (c *Config) WatchWithOptions(ctx context.Context, onChange func(*Config), opts WatchOptions) error {
	// Get metadata
	md, ok := getMetadata(c)
	if !ok {
		return fmt.Errorf("cannot watch config: metadata not set (was config loaded via Load()?)")
	}

	// Validate file path
	if md.FilePath == "" {
		return fmt.Errorf("cannot watch config: no file path set")
	}

	// Verify file exists and is readable
	if _, err := os.Stat(md.FilePath); err != nil {
		return fmt.Errorf("cannot watch config file %s: %w", md.FilePath, err)
	}

	// Set default options
	if opts.DebounceDuration == 0 {
		opts.DebounceDuration = 300 * time.Millisecond
	}

	// Create file watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create watcher: %w", err)
	}
	defer watcher.Close()

	// Watch parent directory (handles atomic saves better)
	// Many editors delete and recreate files, which requires watching the directory
	dir := filepath.Dir(md.FilePath)
	if err := watcher.Add(dir); err != nil {
		return fmt.Errorf("failed to watch directory %s: %w", dir, err)
	}

	// Create debouncer
	debouncer := newDebouncer(opts.DebounceDuration)
	defer debouncer.Stop()

	if md.Logger != nil {
		md.Logger.Info("Config file watcher started",
			"file", md.FilePath,
			"debounce", opts.DebounceDuration)
	}

	// Watch loop
	for {
		select {
		case <-ctx.Done():
			if md.Logger != nil {
				md.Logger.Info("Config watcher stopped", "reason", "context cancelled")
			}
			return ctx.Err()

		case event, ok := <-watcher.Events:
			if !ok {
				return fmt.Errorf("watcher events channel closed")
			}

			// Filter: only our config file
			if event.Name != md.FilePath {
				continue
			}

			// Filter: only relevant events (Write, Create, Rename)
			if !isRelevantEvent(event) {
				continue
			}

			if md.Logger != nil {
				md.Logger.Debug("Config file event detected",
					"event", event.Op.String(),
					"file", event.Name)
			}

			// Debounce reload
			debouncer.Trigger(func() {
				handleConfigReload(c, md, onChange)
			})

		case err, ok := <-watcher.Errors:
			if !ok {
				return fmt.Errorf("watcher errors channel closed")
			}
			if md.Logger != nil {
				md.Logger.Error("File watcher error", err)
			}
			// Continue watching despite errors
		}
	}
}

// isRelevantEvent filters file system events to only relevant ones.
// We care about: Write (direct edit), Create (recreate), Rename (atomic save).
// We ignore: Chmod (metadata changes).
func isRelevantEvent(event fsnotify.Event) bool {
	// Ignore chmod and other metadata changes
	if event.Op&fsnotify.Chmod != 0 {
		return false
	}

	// Accept Write, Create, Rename
	return event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) != 0
}

// handleConfigReload loads, validates, and applies new configuration.
// This is called by the debouncer after the quiet period.
func handleConfigReload(c *Config, md *ConfigMetadata, onChange func(*Config)) {
	if md.Logger != nil {
		md.Logger.Info("Reloading configuration", "file", md.FilePath)
	}

	// Load new config from file
	newConfig, err := Load(md.FilePath)
	if err != nil {
		if md.Logger != nil {
			md.Logger.Error("Failed to load new config", err,
				"file", md.FilePath,
				"action", "keeping current config")
		}
		md.Mu.Lock()
		md.ReloadErrors++
		md.Mu.Unlock()
		return
	}

	// Validate new config
	if err := Validate(newConfig); err != nil {
		if md.Logger != nil {
			md.Logger.Error("New config validation failed", err,
				"file", md.FilePath,
				"action", "rejecting new config")
		}
		md.Mu.Lock()
		md.ReloadErrors++
		md.Mu.Unlock()
		return
	}

	// Atomic swap with metrics
	md.Mu.Lock()
	oldVersion := c.Version

	// Copy all fields from newConfig to c
	// This performs atomic replacement of the config
	*c = *newConfig

	// Update metadata
	md.ReloadCount++
	md.LastReloadAt = time.Now()
	md.Mu.Unlock()

	if md.Logger != nil {
		md.Logger.Info("Configuration reloaded successfully",
			"old_version", oldVersion,
			"new_version", c.Version,
			"file", md.FilePath,
			"reload_count", md.ReloadCount)
	}

	// Call callback with panic recovery
	if onChange != nil {
		func() {
			defer func() {
				if r := recover(); r != nil {
					if md.Logger != nil {
						md.Logger.Error("Config reload callback panicked",
							fmt.Errorf("panic: %v", r),
							"stack", string(debug.Stack()))
					}
				}
			}()
			onChange(newConfig)
		}()
	}

	// Emit event for other modules
	if md.EventBus != nil {
		md.EventBus.Publish("config.reloaded", newConfig)
	}
}

// ReloadMetrics returns statistics about configuration reloads.
// Returns: (successful reload count, error count, last reload timestamp)
//
// Example:
//
//	count, errors, lastReload := config.ReloadMetrics()
//	fmt.Printf("Reloaded %d times, %d errors, last: %v\n", count, errors, lastReload)
func (c *Config) ReloadMetrics() (count int64, errors int64, lastReload time.Time) {
	md, ok := getMetadata(c)
	if !ok {
		return 0, 0, time.Time{}
	}

	md.Mu.RLock()
	defer md.Mu.RUnlock()

	return md.ReloadCount, md.ReloadErrors, md.LastReloadAt
}
