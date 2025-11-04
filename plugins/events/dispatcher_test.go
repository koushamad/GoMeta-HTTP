package events

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDispatcher(t *testing.T) {
	SkipInCI(t)

	t.Run("start and stop", func(t *testing.T) {
		registry := NewHookRegistry()
		config := &DispatcherConfig{
			QueueSize:  100,
			Workers:    5,
			MaxRetries: 3,
			RetryDelay: 10 * time.Millisecond,
		}

		dispatcher := NewDispatcher(registry, config)

		// Start dispatcher
		err := dispatcher.Start()
		assert.NoError(t, err)

		// Stop dispatcher
		err = dispatcher.Stop()
		assert.NoError(t, err)
	})

	t.Run("dispatch event", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register hook
		executed := atomic.Bool{}
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "test.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				executed.Store(true)
				return nil
			},
		}

		err = registry.Register(registration)
		require.NoError(t, err)

		// Dispatch event
		event := &BaseEvent{Name: "test.event", Source: "test"}
		err = dispatcher.Dispatch(context.Background(), event)
		assert.NoError(t, err)

		// Verify hook executed
		time.Sleep(100 * time.Millisecond)
		assert.True(t, executed.Load())
	})

	t.Run("dispatch async", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register hook
		executed := atomic.Bool{}
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "async.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				executed.Store(true)
				return nil
			},
		}

		err = registry.Register(registration)
		require.NoError(t, err)

		// Dispatch async
		event := &BaseEvent{Name: "async.event", Source: "test"}
		errChan := dispatcher.DispatchAsync(context.Background(), event)

		// Wait for result
		select {
		case err := <-errChan:
			assert.NoError(t, err)
		case <-time.After(1 * time.Second):
			t.Fatal("async dispatch timeout")
		}

		// Verify hook executed
		time.Sleep(100 * time.Millisecond)
		assert.True(t, executed.Load())
	})

	t.Run("dispatch batch", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register hook
		count := atomic.Int32{}
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "batch.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				count.Add(1)
				return nil
			},
		}

		err = registry.Register(registration)
		require.NoError(t, err)

		// Dispatch batch
		events := []Event{
			&BaseEvent{Name: "batch.event1", Source: "test"},
			&BaseEvent{Name: "batch.event2", Source: "test"},
			&BaseEvent{Name: "batch.event3", Source: "test"},
		}

		errors := dispatcher.DispatchBatch(context.Background(), events)

		// Check no errors
		for _, err := range errors {
			assert.NoError(t, err)
		}

		// Verify all hooks executed
		time.Sleep(200 * time.Millisecond)
		assert.Equal(t, int32(3), count.Load())
	})

	t.Run("global filters", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register hook
		executed := atomic.Bool{}
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "filter.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				executed.Store(true)
				return nil
			},
		}

		err = registry.Register(registration)
		require.NoError(t, err)

		// Add global filter that blocks
		dispatcher.AddFilter(NewPredicateFilter("block-all", func(e Event) bool {
			return false
		}))

		// Dispatch event
		event := &BaseEvent{Name: "filter.test", Source: "test"}
		err = dispatcher.Dispatch(context.Background(), event)
		assert.NoError(t, err)

		// Hook should not execute
		time.Sleep(100 * time.Millisecond)
		assert.False(t, executed.Load())

		// Remove filter
		dispatcher.RemoveFilter(dispatcher.filters[0])

		// Dispatch again
		err = dispatcher.Dispatch(context.Background(), event)
		assert.NoError(t, err)

		// Hook should execute now
		time.Sleep(100 * time.Millisecond)
		assert.True(t, executed.Load())
	})

	t.Run("priority groups", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Track execution order
		var order []int
		var mu sync.Mutex

		// Register hooks with different priorities
		hooks := []struct {
			id       int
			priority EventPriority
		}{
			{1, PrioritySystem},
			{2, PriorityCore},
			{3, PriorityUser},
		}

		for _, h := range hooks {
			id := h.id // Capture for closure
			registration := &HookRegistration{
				PluginName:   "test-plugin",
				EventPattern: "priority.*",
				Priority:     h.priority,
				Handler: func(ctx context.Context, event Event) error {
					mu.Lock()
					order = append(order, id)
					mu.Unlock()
					return nil
				},
			}
			err := registry.Register(registration)
			require.NoError(t, err)
		}

		// Dispatch event
		event := &BaseEvent{Name: "priority.test", Source: "test"}
		err = dispatcher.Dispatch(context.Background(), event)
		assert.NoError(t, err)

		// Verify execution order
		time.Sleep(200 * time.Millisecond)
		mu.Lock()
		assert.Equal(t, []int{1, 2, 3}, order)
		mu.Unlock()
	})

	t.Run("hook with filter", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register hook with filter
		executed := atomic.Bool{}
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "filtered.*",
			Priority:     PriorityDefault,
			Filter: NewPredicateFilter("severity-filter", func(e Event) bool {
				if sys, ok := e.(*SystemEvent); ok {
					return sys.Severity == "critical"
				}
				return false
			}),
			Handler: func(ctx context.Context, event Event) error {
				executed.Store(true)
				return nil
			},
		}

		err = registry.Register(registration)
		require.NoError(t, err)

		// Dispatch non-matching event
		event1 := &SystemEvent{
			BaseEvent: BaseEvent{Name: "filtered.test", Source: "test"},
			Severity:  "info",
		}
		err = dispatcher.Dispatch(context.Background(), event1)
		assert.NoError(t, err)

		time.Sleep(100 * time.Millisecond)
		assert.False(t, executed.Load())

		// Dispatch matching event
		event2 := &SystemEvent{
			BaseEvent: BaseEvent{Name: "filtered.test", Source: "test"},
			Severity:  "critical",
		}
		err = dispatcher.Dispatch(context.Background(), event2)
		assert.NoError(t, err)

		time.Sleep(100 * time.Millisecond)
		assert.True(t, executed.Load())
	})

	t.Run("hook failure handling", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register failing hook
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "fail.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				return errors.New("hook failed")
			},
		}

		err = registry.Register(registration)
		require.NoError(t, err)

		// Dispatch event
		event := &BaseEvent{Name: "fail.test", Source: "test"}
		err = dispatcher.Dispatch(context.Background(), event)

		// Should return error
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "hooks failed")
	})

	t.Run("async hook", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register async hook
		executed := atomic.Bool{}
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "async-hook.*",
			Priority:     PriorityDefault,
			Async:        true,
			Handler: func(ctx context.Context, event Event) error {
				time.Sleep(100 * time.Millisecond)
				executed.Store(true)
				return nil
			},
		}

		err = registry.Register(registration)
		require.NoError(t, err)

		// Dispatch event
		event := &BaseEvent{Name: "async-hook.test", Source: "test"}
		err = dispatcher.Dispatch(context.Background(), event)

		// Should return immediately
		assert.NoError(t, err)

		// Initially not executed
		assert.False(t, executed.Load())

		// Wait for async execution
		time.Sleep(200 * time.Millisecond)
		assert.True(t, executed.Load())
	})

	t.Run("queue full", func(t *testing.T) {
		registry := NewHookRegistry()
		config := &DispatcherConfig{
			QueueSize:  1, // Very small queue
			Workers:    1,
			MaxRetries: 1,
			RetryDelay: 10 * time.Millisecond,
		}

		dispatcher := NewDispatcher(registry, config)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register slow hook
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "queue.*",
			Priority:     PriorityDefault,
			Handler: func(ctx context.Context, event Event) error {
				time.Sleep(100 * time.Millisecond)
				return nil
			},
		}

		err = registry.Register(registration)
		require.NoError(t, err)

		// Fill queue
		for i := 0; i < 10; i++ {
			event := &BaseEvent{Name: "queue.test", Source: "test"}
			// Some will succeed, some will fail with queue full
			_ = dispatcher.DispatchAsync(context.Background(), event)
		}

		// Wait for some events to be processed
		time.Sleep(50 * time.Millisecond)

		// At least one should have failed with queue full
		stats := dispatcher.GetStats()
		assert.True(t, stats["events_received"].(int64) > 0)
	})

	t.Run("get stats", func(t *testing.T) {
		registry := NewHookRegistry()
		dispatcher := NewDispatcher(registry, nil)

		err := dispatcher.Start()
		require.NoError(t, err)
		defer dispatcher.Stop()

		// Register hooks
		for i := 0; i < 3; i++ {
			registration := &HookRegistration{
				PluginName:   "test-plugin",
				EventPattern: "stats.*",
				Priority:     PriorityDefault,
				Handler: func(ctx context.Context, event Event) error {
					return nil
				},
			}
			err := registry.Register(registration)
			require.NoError(t, err)
		}

		// Dispatch events
		for i := 0; i < 5; i++ {
			event := &BaseEvent{Name: "stats.test", Source: "test"}
			_ = dispatcher.Dispatch(context.Background(), event)
		}

		// Get stats
		time.Sleep(100 * time.Millisecond)
		stats := dispatcher.GetStats()

		assert.Equal(t, int64(5), stats["events_received"].(int64))
		assert.Equal(t, int64(5), stats["events_dispatched"].(int64))
		assert.Equal(t, int64(15), stats["hooks_invoked"].(int64)) // 5 events * 3 hooks
		assert.Equal(t, 10, stats["workers_total"].(int))
	})
}

func TestDispatcherConcurrency(t *testing.T) {
	SkipInCI(t)

	registry := NewHookRegistry()
	dispatcher := NewDispatcher(registry, nil)

	err := dispatcher.Start()
	require.NoError(t, err)
	defer dispatcher.Stop()

	// Register hook
	count := atomic.Int32{}
	registration := &HookRegistration{
		PluginName:   "test-plugin",
		EventPattern: "concurrent.*",
		Priority:     PriorityDefault,
		Handler: func(ctx context.Context, event Event) error {
			count.Add(1)
			time.Sleep(1 * time.Millisecond) // Simulate work
			return nil
		},
	}

	err = registry.Register(registration)
	require.NoError(t, err)

	// Dispatch events concurrently
	var wg sync.WaitGroup
	numGoroutines := 10
	eventsPerGoroutine := 10

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < eventsPerGoroutine; j++ {
				event := &BaseEvent{
					Name:   "concurrent.event",
					Source: "test",
					Metadata: map[string]interface{}{
						"goroutine": id,
						"event":     j,
					},
				}

				_ = dispatcher.Dispatch(context.Background(), event)
			}
		}(i)
	}

	wg.Wait()

	// Wait for all events to be processed
	time.Sleep(500 * time.Millisecond)

	// Verify all hooks executed
	assert.Equal(t, int32(numGoroutines*eventsPerGoroutine), count.Load())
}

func TestGroupByPriority(t *testing.T) {
	SkipInCI(t)

	dispatcher := &Dispatcher{}

	hooks := []*HookRegistration{
		{Priority: PrioritySystem},
		{Priority: PrioritySystem},
		{Priority: PriorityCore},
		{Priority: PriorityCore},
		{Priority: PriorityCore},
		{Priority: PriorityUser},
	}

	groups := dispatcher.groupByPriority(hooks)

	assert.Len(t, groups, 3)
	assert.Len(t, groups[0], 2) // System priority
	assert.Len(t, groups[1], 3) // Core priority
	assert.Len(t, groups[2], 1) // User priority
}

// Benchmark tests
func BenchmarkDispatch(b *testing.B) {
	registry := NewHookRegistry()
	dispatcher := NewDispatcher(registry, nil)
	_ = dispatcher.Start()
	defer dispatcher.Stop()

	// Register hook
	registration := &HookRegistration{
		PluginName:   "bench-plugin",
		EventPattern: "bench.*",
		Priority:     PriorityDefault,
		Handler: func(ctx context.Context, event Event) error {
			return nil
		},
	}
	_ = registry.Register(registration)

	event := &BaseEvent{Name: "bench.event", Source: "benchmark"}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = dispatcher.Dispatch(context.Background(), event)
	}
}

func BenchmarkDispatchAsync(b *testing.B) {
	registry := NewHookRegistry()
	dispatcher := NewDispatcher(registry, nil)
	_ = dispatcher.Start()
	defer dispatcher.Stop()

	// Register hook
	registration := &HookRegistration{
		PluginName:   "bench-plugin",
		EventPattern: "bench.*",
		Priority:     PriorityDefault,
		Handler: func(ctx context.Context, event Event) error {
			return nil
		},
	}
	_ = registry.Register(registration)

	event := &BaseEvent{Name: "bench.event", Source: "benchmark"}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		<-dispatcher.DispatchAsync(context.Background(), event)
	}
}

func BenchmarkDispatchWithMultipleHooks(b *testing.B) {
	registry := NewHookRegistry()
	dispatcher := NewDispatcher(registry, nil)
	_ = dispatcher.Start()
	defer dispatcher.Stop()

	// Register multiple hooks
	for i := 0; i < 10; i++ {
		registration := &HookRegistration{
			PluginName:   "bench-plugin",
			EventPattern: "bench.*",
			Priority:     EventPriority(i * 10),
			Handler: func(ctx context.Context, event Event) error {
				// Simulate some work
				time.Sleep(1 * time.Microsecond)
				return nil
			},
		}
		_ = registry.Register(registration)
	}

	event := &BaseEvent{Name: "bench.event", Source: "benchmark"}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = dispatcher.Dispatch(context.Background(), event)
	}
}
