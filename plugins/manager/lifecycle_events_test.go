package manager

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLifecycleEventBus tests the event bus functionality
func TestLifecycleEventBus(t *testing.T) {
	SkipInCI(t)

	t.Run("sync_mode", func(t *testing.T) {
		bus := NewLifecycleEventBus(false, 0, 0)
		defer bus.Shutdown()

		var receivedEvents []LifecycleEvent
		var mu sync.Mutex

		// Subscribe to specific event type
		bus.Subscribe(EventBeforeStart, func(event LifecycleEvent) {
			mu.Lock()
			receivedEvents = append(receivedEvents, event)
			mu.Unlock()
		})

		// Publish event
		event := LifecycleEvent{
			Type:      EventBeforeStart,
			Plugin:    "test",
			Timestamp: time.Now(),
		}
		bus.Publish(event)

		// Verify event received
		mu.Lock()
		assert.Len(t, receivedEvents, 1)
		assert.Equal(t, EventBeforeStart, receivedEvents[0].Type)
		assert.Equal(t, "test", receivedEvents[0].Plugin)
		mu.Unlock()
	})

	t.Run("async_mode", func(t *testing.T) {
		bus := NewLifecycleEventBus(true, 100, 2)
		defer bus.Shutdown()

		var counter int32
		done := make(chan struct{})

		// Subscribe to all events
		bus.SubscribeAll(func(event LifecycleEvent) {
			atomic.AddInt32(&counter, 1)
			if atomic.LoadInt32(&counter) == 3 {
				close(done)
			}
		})

		// Publish multiple events
		for i := 0; i < 3; i++ {
			bus.Publish(LifecycleEvent{
				Type:      EventAfterStart,
				Plugin:    "test",
				Timestamp: time.Now(),
			})
		}

		// Wait for events to be processed
		select {
		case <-done:
			assert.Equal(t, int32(3), atomic.LoadInt32(&counter))
		case <-time.After(2 * time.Second):
			t.Fatal("timeout waiting for events")
		}
	})

	t.Run("multiple_subscribers", func(t *testing.T) {
		bus := NewLifecycleEventBus(false, 0, 0)
		defer bus.Shutdown()

		var counter1, counter2, counter3 int32

		// Subscribe multiple handlers to same event
		bus.Subscribe(EventHealthCheckFailed, func(event LifecycleEvent) {
			atomic.AddInt32(&counter1, 1)
		})

		bus.Subscribe(EventHealthCheckFailed, func(event LifecycleEvent) {
			atomic.AddInt32(&counter2, 1)
		})

		// Subscribe to all events
		bus.SubscribeAll(func(event LifecycleEvent) {
			atomic.AddInt32(&counter3, 1)
		})

		// Publish event
		bus.Publish(LifecycleEvent{
			Type:      EventHealthCheckFailed,
			Plugin:    "test",
			Timestamp: time.Now(),
		})

		// All handlers should be called
		assert.Equal(t, int32(1), atomic.LoadInt32(&counter1))
		assert.Equal(t, int32(1), atomic.LoadInt32(&counter2))
		assert.Equal(t, int32(1), atomic.LoadInt32(&counter3))
	})

	t.Run("event_with_error", func(t *testing.T) {
		bus := NewLifecycleEventBus(false, 0, 0)
		defer bus.Shutdown()

		var receivedError error

		bus.Subscribe(EventStartFailed, func(event LifecycleEvent) {
			receivedError = event.Error
		})

		// Publish event with error
		testErr := errors.New("start failed")
		bus.Publish(LifecycleEvent{
			Type:      EventStartFailed,
			Plugin:    "test",
			Timestamp: time.Now(),
			Error:     testErr,
		})

		assert.Equal(t, testErr, receivedError)
	})

	t.Run("handler_panic_recovery", func(t *testing.T) {
		bus := NewLifecycleEventBus(false, 0, 0)
		defer bus.Shutdown()

		var safeHandlerCalled bool

		// Handler that panics
		bus.Subscribe(EventBeforeStop, func(event LifecycleEvent) {
			panic("handler panic")
		})

		// Handler that should still be called
		bus.Subscribe(EventBeforeStop, func(event LifecycleEvent) {
			safeHandlerCalled = true
		})

		// Publish event - should not crash
		bus.Publish(LifecycleEvent{
			Type:      EventBeforeStop,
			Plugin:    "test",
			Timestamp: time.Now(),
		})

		assert.True(t, safeHandlerCalled, "safe handler should be called despite panic")
	})

	t.Run("stats", func(t *testing.T) {
		bus := NewLifecycleEventBus(true, 100, 4)
		defer bus.Shutdown()

		// Add handlers
		bus.Subscribe(EventBeforeStart, func(event LifecycleEvent) {})
		bus.Subscribe(EventBeforeStart, func(event LifecycleEvent) {})
		bus.Subscribe(EventAfterStart, func(event LifecycleEvent) {})
		bus.SubscribeAll(func(event LifecycleEvent) {})
		bus.SubscribeAll(func(event LifecycleEvent) {})

		stats := bus.GetStats()
		assert.Equal(t, true, stats["async_mode"])
		assert.Equal(t, 2, stats["total_handlers"])
		assert.Equal(t, 2, stats["event_types"])
		assert.Equal(t, 4, stats["workers"])
		assert.Equal(t, 100, stats["buffer_size"])

		handlerCounts := stats["handlers_per_type"].(map[string]int)
		assert.Equal(t, 2, handlerCounts[string(EventBeforeStart)])
		assert.Equal(t, 1, handlerCounts[string(EventAfterStart)])
	})
}

// TestLifecycleHookManager tests the hook manager functionality
func TestLifecycleHookManager(t *testing.T) {
	SkipInCI(t)

	t.Run("hook_execution_order", func(t *testing.T) {
		hm := NewLifecycleHookManager()

		var executionOrder []int
		var mu sync.Mutex

		// Register multiple hooks
		for i := 1; i <= 3; i++ {
			capturedI := i
			hm.RegisterBeforeStart(func(plugin string, metadata map[string]interface{}) error {
				mu.Lock()
				executionOrder = append(executionOrder, capturedI)
				mu.Unlock()
				return nil
			})
		}

		// Execute hooks
		err := hm.ExecuteBeforeStart("test", nil)
		require.NoError(t, err)

		// Verify execution order
		mu.Lock()
		assert.Equal(t, []int{1, 2, 3}, executionOrder)
		mu.Unlock()
	})

	t.Run("hook_error_handling", func(t *testing.T) {
		hm := NewLifecycleHookManager()

		var hook1Called, hook2Called bool

		// Register hooks where the first one fails
		hm.RegisterAfterStop(func(plugin string, metadata map[string]interface{}) error {
			hook1Called = true
			return errors.New("hook 1 failed")
		})

		hm.RegisterAfterStop(func(plugin string, metadata map[string]interface{}) error {
			hook2Called = true
			return nil
		})

		// Execute hooks
		err := hm.ExecuteAfterStop("test", nil)

		// First hook should fail and stop execution
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "hook 0 failed")
		assert.True(t, hook1Called)
		assert.False(t, hook2Called, "second hook should not be called")
	})

	t.Run("all_hook_types", func(t *testing.T) {
		hm := NewLifecycleHookManager()

		// Register hooks for all lifecycle points
		var results []string
		var mu sync.Mutex

		addResult := func(stage string) func(string, map[string]interface{}) error {
			return func(plugin string, metadata map[string]interface{}) error {
				mu.Lock()
				results = append(results, stage)
				mu.Unlock()
				return nil
			}
		}

		hm.RegisterBeforeInit(addResult("before_init"))
		hm.RegisterAfterInit(addResult("after_init"))
		hm.RegisterBeforeStart(addResult("before_start"))
		hm.RegisterAfterStart(addResult("after_start"))
		hm.RegisterBeforeStop(addResult("before_stop"))
		hm.RegisterAfterStop(addResult("after_stop"))
		hm.RegisterBeforeDestroy(addResult("before_destroy"))
		hm.RegisterAfterDestroy(addResult("after_destroy"))

		// Execute all hooks
		assert.NoError(t, hm.ExecuteBeforeInit("test", nil))
		assert.NoError(t, hm.ExecuteAfterInit("test", nil))
		assert.NoError(t, hm.ExecuteBeforeStart("test", nil))
		assert.NoError(t, hm.ExecuteAfterStart("test", nil))
		assert.NoError(t, hm.ExecuteBeforeStop("test", nil))
		assert.NoError(t, hm.ExecuteAfterStop("test", nil))
		assert.NoError(t, hm.ExecuteBeforeDestroy("test", nil))
		assert.NoError(t, hm.ExecuteAfterDestroy("test", nil))

		// Verify all hooks were called
		mu.Lock()
		assert.Equal(t, []string{
			"before_init", "after_init",
			"before_start", "after_start",
			"before_stop", "after_stop",
			"before_destroy", "after_destroy",
		}, results)
		mu.Unlock()
	})

	t.Run("validation_hooks", func(t *testing.T) {
		hm := NewLifecycleHookManager()

		// Register validation hook
		hm.RegisterValidation("start", func(plugin string, operation string) error {
			if plugin == "invalid" {
				return errors.New("plugin not allowed")
			}
			return nil
		})

		// Test validation success
		err := hm.Validate("test", "start")
		assert.NoError(t, err)

		// Test validation failure
		err = hm.Validate("invalid", "start")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "validation failed")
		assert.Contains(t, err.Error(), "plugin not allowed")

		// Test validation for non-registered operation
		err = hm.Validate("test", "unknown")
		assert.NoError(t, err)
	})

	t.Run("hook_metadata", func(t *testing.T) {
		hm := NewLifecycleHookManager()

		var receivedMetadata map[string]interface{}

		hm.RegisterBeforeStart(func(plugin string, metadata map[string]interface{}) error {
			receivedMetadata = metadata
			return nil
		})

		// Execute with metadata
		metadata := map[string]interface{}{
			"timeout": 30 * time.Second,
			"retry":   3,
		}
		err := hm.ExecuteBeforeStart("test", metadata)
		require.NoError(t, err)

		assert.Equal(t, metadata, receivedMetadata)
	})

	t.Run("stats", func(t *testing.T) {
		hm := NewLifecycleHookManager()

		// Register various hooks
		hm.RegisterBeforeInit(func(string, map[string]interface{}) error { return nil })
		hm.RegisterBeforeStart(func(string, map[string]interface{}) error { return nil })
		hm.RegisterBeforeStart(func(string, map[string]interface{}) error { return nil })
		hm.RegisterAfterStop(func(string, map[string]interface{}) error { return nil })
		hm.RegisterValidation("start", func(string, string) error { return nil })
		hm.RegisterValidation("stop", func(string, string) error { return nil })

		stats := hm.GetStats()
		assert.Equal(t, 1, stats["before_init_hooks"])
		assert.Equal(t, 2, stats["before_start_hooks"])
		assert.Equal(t, 1, stats["after_stop_hooks"])
		assert.Equal(t, 2, stats["validation_hooks"])
		assert.Equal(t, 0, stats["after_destroy_hooks"])
	})
}

// TestResourceTracker tests resource tracking functionality
func TestResourceTracker(t *testing.T) {
	SkipInCI(t)

	config := DefaultLifecycleConfig()
	config.MaxMemoryMB = 100
	config.MaxCPUPercent = 50.0
	config.MaxFileHandles = 100
	config.MaxConnections = 50

	t.Run("allocate_and_release", func(t *testing.T) {
		rt := NewResourceTracker(config)

		// Allocate resources
		err := rt.AllocateResources("plugin1")
		assert.NoError(t, err)

		// Try to allocate again - should fail
		err = rt.AllocateResources("plugin1")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already allocated")

		// Get usage
		usage, err := rt.GetUsage("plugin1")
		assert.NoError(t, err)
		assert.NotNil(t, usage)

		// Release resources
		err = rt.ReleaseResources("plugin1")
		assert.NoError(t, err)

		// Try to get usage after release - should fail
		_, err = rt.GetUsage("plugin1")
		assert.Error(t, err)

		// Try to release again - should fail
		err = rt.ReleaseResources("plugin1")
		assert.Error(t, err)
	})

	t.Run("update_usage", func(t *testing.T) {
		rt := NewResourceTracker(config)

		// Allocate resources
		err := rt.AllocateResources("plugin1")
		require.NoError(t, err)

		// Update usage
		usage := &ResourceUsage{
			MemoryBytes: 50 * 1024 * 1024, // 50MB
			CPUPercent:  25.0,
			FileHandles: 50,
			Connections: 25,
		}
		err = rt.UpdateUsage("plugin1", usage)
		assert.NoError(t, err)

		// Get usage
		retrieved, err := rt.GetUsage("plugin1")
		assert.NoError(t, err)
		assert.Equal(t, usage.MemoryBytes, retrieved.MemoryBytes)
		assert.Equal(t, usage.CPUPercent, retrieved.CPUPercent)
	})

	t.Run("check_limits", func(t *testing.T) {
		rt := NewResourceTracker(config)

		// Allocate resources
		err := rt.AllocateResources("plugin1")
		require.NoError(t, err)

		// Update with usage within limits
		usage := &ResourceUsage{
			MemoryBytes: 50 * 1024 * 1024, // 50MB
			CPUPercent:  25.0,
			FileHandles: 50,
			Connections: 25,
		}
		err = rt.UpdateUsage("plugin1", usage)
		assert.NoError(t, err)

		// Check limits
		err = rt.CheckLimits("plugin1")
		assert.NoError(t, err)

		// Update with excessive memory
		usage.MemoryBytes = 200 * 1024 * 1024 // 200MB
		err = rt.UpdateUsage("plugin1", usage)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "memory usage")

		// Update with excessive CPU
		usage.MemoryBytes = 50 * 1024 * 1024 // Back to 50MB
		usage.CPUPercent = 75.0
		err = rt.UpdateUsage("plugin1", usage)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "CPU usage")

		// Update with excessive file handles
		usage.CPUPercent = 25.0
		usage.FileHandles = 200
		err = rt.UpdateUsage("plugin1", usage)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "file handles")

		// Update with excessive connections
		usage.FileHandles = 50
		usage.Connections = 100
		err = rt.UpdateUsage("plugin1", usage)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "connections")
	})

	t.Run("multiple_plugins", func(t *testing.T) {
		rt := NewResourceTracker(config)

		// Allocate for multiple plugins
		err := rt.AllocateResources("plugin1")
		assert.NoError(t, err)
		err = rt.AllocateResources("plugin2")
		assert.NoError(t, err)
		err = rt.AllocateResources("plugin3")
		assert.NoError(t, err)

		// Update usage for each
		usage1 := &ResourceUsage{
			MemoryBytes: 30 * 1024 * 1024,
			CPUPercent:  15.0,
		}
		usage2 := &ResourceUsage{
			MemoryBytes: 25 * 1024 * 1024,
			CPUPercent:  10.0,
		}
		usage3 := &ResourceUsage{
			MemoryBytes: 20 * 1024 * 1024,
			CPUPercent:  12.0,
		}

		rt.UpdateUsage("plugin1", usage1)
		rt.UpdateUsage("plugin2", usage2)
		rt.UpdateUsage("plugin3", usage3)

		// Get stats
		stats := rt.GetStats()
		assert.Equal(t, 3, stats["tracked_plugins"])

		totalUsage := stats["total_usage"].(map[string]interface{})
		assert.Equal(t, int64(75), totalUsage["memory_mb"]) // 30+25+20
		assert.Equal(t, 37.0, totalUsage["cpu_percent"])    // 15+10+12
	})

	t.Run("resource_isolation", func(t *testing.T) {
		rt := NewResourceTracker(config)

		// Allocate resources
		err := rt.AllocateResources("plugin1")
		require.NoError(t, err)

		// Update usage
		usage := &ResourceUsage{
			MemoryBytes: 50 * 1024 * 1024,
			Resources: map[string]interface{}{
				"custom_key": "custom_value",
			},
		}
		rt.UpdateUsage("plugin1", usage)

		// Get usage and modify the returned copy
		retrieved, _ := rt.GetUsage("plugin1")
		retrieved.MemoryBytes = 100 * 1024 * 1024
		retrieved.Resources["modified"] = true

		// Original should be unchanged
		original, _ := rt.GetUsage("plugin1")
		assert.Equal(t, int64(50*1024*1024), original.MemoryBytes)
		assert.NotContains(t, original.Resources, "modified")
	})
}
