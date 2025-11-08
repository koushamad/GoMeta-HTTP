package events

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"log/slog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManager(t *testing.T) {
	SkipInCI(t)

	t.Run("start and stop", func(t *testing.T) {
		config := &ManagerConfig{
			QueueSize:      100,
			Workers:        5,
			DeadLetterSize: 10,
			Logger:         slog.Default(),
		}

		manager := NewManager(config)

		// Start manager
		err := manager.Start(context.Background())
		assert.NoError(t, err)
		assert.True(t, manager.started.Load())

		// Try starting again (should fail)
		err = manager.Start(context.Background())
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already started")

		// Stop manager
		err = manager.Stop()
		assert.NoError(t, err)
		assert.False(t, manager.started.Load())

		// Try stopping again (should fail)
		err = manager.Stop()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not started")
	})

	t.Run("publish event", func(t *testing.T) {
		manager := NewManager(nil)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		// Create subscription
		received := atomic.Bool{}
		sub, err := manager.Subscribe("test.*", func(ctx context.Context, event Event) error {
			received.Store(true)
			assert.Equal(t, "test.event", event.GetName())
			return nil
		})
		require.NoError(t, err)
		defer manager.Unsubscribe(sub)

		// Publish event
		event := &BaseEvent{
			Type:   EventTypeSystem,
			Name:   "test.event",
			Source: "test",
		}

		err = manager.Publish(context.Background(), event)
		assert.NoError(t, err)

		// Wait for handler to execute
		time.Sleep(100 * time.Millisecond)
		assert.True(t, received.Load())
	})

	t.Run("publish async", func(t *testing.T) {
		manager := NewManager(nil)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		// Create subscription
		received := atomic.Bool{}
		sub, err := manager.Subscribe("async.*", func(ctx context.Context, event Event) error {
			received.Store(true)
			return nil
		})
		require.NoError(t, err)
		defer manager.Unsubscribe(sub)

		// Publish event asynchronously
		event := &BaseEvent{
			Type:   EventTypeSystem,
			Name:   "async.event",
			Source: "test",
		}

		errChan := manager.PublishAsync(context.Background(), event)

		// Wait for result
		select {
		case err := <-errChan:
			assert.NoError(t, err)
		case <-time.After(1 * time.Second):
			t.Fatal("async publish timeout")
		}

		// Verify handler executed
		time.Sleep(100 * time.Millisecond)
		assert.True(t, received.Load())
	})

	t.Run("publish batch", func(t *testing.T) {
		manager := NewManager(nil)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		// Create subscription
		count := atomic.Int32{}
		sub, err := manager.Subscribe("batch.*", func(ctx context.Context, event Event) error {
			count.Add(1)
			return nil
		})
		require.NoError(t, err)
		defer manager.Unsubscribe(sub)

		// Create batch of events
		events := []Event{
			&BaseEvent{Name: "batch.event1", Source: "test"},
			&BaseEvent{Name: "batch.event2", Source: "test"},
			&BaseEvent{Name: "batch.event3", Source: "test"},
		}

		err = manager.PublishBatch(context.Background(), events)
		assert.NoError(t, err)

		// Wait for handlers to execute
		time.Sleep(200 * time.Millisecond)
		assert.Equal(t, int32(3), count.Load())
	})

	t.Run("subscription with priority", func(t *testing.T) {
		manager := NewManager(nil)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		// Track execution order
		var order []int
		var mu sync.Mutex

		// Create subscriptions with different priorities
		sub1, err := manager.SubscribeWithPriority("priority.*", PrioritySystem, func(ctx context.Context, event Event) error {
			mu.Lock()
			order = append(order, 1)
			mu.Unlock()
			return nil
		})
		require.NoError(t, err)
		defer manager.Unsubscribe(sub1)

		sub2, err := manager.SubscribeWithPriority("priority.*", PriorityCore, func(ctx context.Context, event Event) error {
			mu.Lock()
			order = append(order, 2)
			mu.Unlock()
			return nil
		})
		require.NoError(t, err)
		defer manager.Unsubscribe(sub2)

		sub3, err := manager.SubscribeWithPriority("priority.*", PriorityUser, func(ctx context.Context, event Event) error {
			mu.Lock()
			order = append(order, 3)
			mu.Unlock()
			return nil
		})
		require.NoError(t, err)
		defer manager.Unsubscribe(sub3)

		// Publish event
		event := &BaseEvent{Name: "priority.test", Source: "test"}
		err = manager.Publish(context.Background(), event)
		assert.NoError(t, err)

		// Wait and verify order
		time.Sleep(200 * time.Millisecond)
		mu.Lock()
		assert.Equal(t, []int{1, 2, 3}, order) // System (0) < Core (20) < User (60)
		mu.Unlock()
	})

	t.Run("filtered subscription", func(t *testing.T) {
		manager := NewManager(nil)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		// Create filtered subscription
		received := atomic.Bool{}
		filter := NewPredicateFilter("high-severity", func(e Event) bool {
			if sys, ok := e.(*SystemEvent); ok {
				return sys.Severity == "critical"
			}
			return false
		})

		sub, err := manager.SubscribeFiltered("system.*", filter, func(ctx context.Context, event Event) error {
			received.Store(true)
			return nil
		})
		require.NoError(t, err)
		defer manager.Unsubscribe(sub)

		// Publish non-matching event
		event1 := &SystemEvent{
			BaseEvent: BaseEvent{Name: "system.info", Source: "test"},
			Severity:  "info",
		}
		err = manager.Publish(context.Background(), event1)
		assert.NoError(t, err)

		// Publish matching event
		event2 := &SystemEvent{
			BaseEvent: BaseEvent{Name: "system.error", Source: "test"},
			Severity:  "critical",
		}
		err = manager.Publish(context.Background(), event2)
		assert.NoError(t, err)

		// Wait and verify
		time.Sleep(200 * time.Millisecond)
		assert.True(t, received.Load())
	})

	t.Run("dead letter queue", func(t *testing.T) {
		config := &ManagerConfig{
			QueueSize:      100,
			Workers:        5,
			DeadLetterSize: 10,
			Logger:         slog.Default(),
		}

		manager := NewManager(config)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		// Register failing hook
		err = manager.RegisterHook("fail.*", func(ctx context.Context, event Event) error {
			return errors.New("intentional failure")
		})
		require.NoError(t, err)

		// Publish event that will fail
		event := &BaseEvent{Name: "fail.test", Source: "test"}
		err = manager.Publish(context.Background(), event)
		assert.Error(t, err)

		// Check dead letter queue
		time.Sleep(100 * time.Millisecond)
		dlq := manager.GetDeadLetterQueue()
		assert.Equal(t, 1, dlq.Size())

		failed := dlq.GetAll()
		assert.Len(t, failed, 1)
		assert.Equal(t, "fail.test", failed[0].Event.GetName())
	})

	t.Run("unsubscribe", func(t *testing.T) {
		manager := NewManager(nil)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		// Create subscription
		count := atomic.Int32{}
		sub, err := manager.Subscribe("unsub.*", func(ctx context.Context, event Event) error {
			count.Add(1)
			return nil
		})
		require.NoError(t, err)

		// Publish event
		event := &BaseEvent{Name: "unsub.test", Source: "test"}
		err = manager.Publish(context.Background(), event)
		assert.NoError(t, err)

		// Wait and verify handler executed
		time.Sleep(100 * time.Millisecond)
		assert.Equal(t, int32(1), count.Load())

		// Unsubscribe
		err = manager.Unsubscribe(sub)
		assert.NoError(t, err)

		// Publish again
		err = manager.Publish(context.Background(), event)
		assert.NoError(t, err)

		// Verify handler not executed
		time.Sleep(100 * time.Millisecond)
		assert.Equal(t, int32(1), count.Load()) // Still 1
	})

	t.Run("register hook advanced", func(t *testing.T) {
		manager := NewManager(nil)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		executed := atomic.Bool{}
		registration := &HookRegistration{
			PluginName:   "test-plugin",
			EventPattern: "advanced.*",
			Priority:     PriorityCore,
			Async:        true,
			Timeout:      2 * time.Second,
			MaxRetries:   2,
			Handler: func(ctx context.Context, event Event) error {
				executed.Store(true)
				return nil
			},
		}

		err = manager.RegisterHookAdvanced(registration)
		assert.NoError(t, err)

		// Publish matching event
		event := &BaseEvent{Name: "advanced.test", Source: "test"}
		err = manager.Publish(context.Background(), event)
		assert.NoError(t, err)

		// Wait for async execution
		time.Sleep(200 * time.Millisecond)
		assert.True(t, executed.Load())
	})

	t.Run("not started errors", func(t *testing.T) {
		manager := NewManager(nil)

		// Try operations without starting
		event := &BaseEvent{Name: "test.event", Source: "test"}

		err := manager.Publish(context.Background(), event)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not started")

		errChan := manager.PublishAsync(context.Background(), event)
		select {
		case err := <-errChan:
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "not started")
		case <-time.After(100 * time.Millisecond):
			t.Fatal("expected error")
		}

		err = manager.PublishBatch(context.Background(), []Event{event})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not started")

		_, err = manager.Subscribe("test.*", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not started")

		err = manager.RegisterHookAdvanced(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not started")
	})

	t.Run("get stats", func(t *testing.T) {
		manager := NewManager(nil)
		err := manager.Start(context.Background())
		require.NoError(t, err)
		defer manager.Stop()

		// Register some hooks
		for i := 0; i < 5; i++ {
			_, err := manager.Subscribe("test.*", func(ctx context.Context, event Event) error {
				return nil
			})
			require.NoError(t, err)
		}

		// Publish some events
		for i := 0; i < 10; i++ {
			event := &BaseEvent{Name: "test.event", Source: "test"}
			_ = manager.Publish(context.Background(), event)
		}

		// Get stats
		time.Sleep(100 * time.Millisecond)
		stats := manager.GetStats()

		assert.Equal(t, int64(10), stats.TotalEvents)
		assert.Equal(t, 5, stats.ActiveHooks)
		assert.True(t, stats.EventsPerSecond > 0)
	})
}

func TestRateCalculator(t *testing.T) {
	SkipInCI(t)

	calc := NewRateCalculator(1) // 1 second window

	// Record events
	calc.Record(10)
	time.Sleep(100 * time.Millisecond)
	calc.Record(5)
	time.Sleep(100 * time.Millisecond)
	calc.Record(8)

	// Check rate
	rate := calc.Rate()
	assert.Equal(t, 23.0, rate) // 23 events per second

	// Wait for window to expire
	time.Sleep(1 * time.Second)

	// Rate should be 0
	rate = calc.Rate()
	assert.Equal(t, 0.0, rate)
}

func TestDeadLetterQueue(t *testing.T) {
	SkipInCI(t)

	dlq := NewDeadLetterQueue(3)

	// Add events
	event1 := &BaseEvent{Name: "event1", Source: "test"}
	event2 := &BaseEvent{Name: "event2", Source: "test"}
	event3 := &BaseEvent{Name: "event3", Source: "test"}
	event4 := &BaseEvent{Name: "event4", Source: "test"}

	dlq.Add(event1, errors.New("error1"), 1)
	dlq.Add(event2, errors.New("error2"), 2)
	dlq.Add(event3, errors.New("error3"), 3)

	assert.Equal(t, 3, dlq.Size())

	// Add one more (should remove oldest)
	dlq.Add(event4, errors.New("error4"), 4)
	assert.Equal(t, 3, dlq.Size())

	// Check contents
	all := dlq.GetAll()
	assert.Len(t, all, 3)
	assert.Equal(t, "event2", all[0].Event.GetName())
	assert.Equal(t, "event3", all[1].Event.GetName())
	assert.Equal(t, "event4", all[2].Event.GetName())

	// Clear
	dlq.Clear()
	assert.Equal(t, 0, dlq.Size())
}

func TestConcurrentPublishing(t *testing.T) {
	SkipInCI(t)

	manager := NewManager(nil)
	err := manager.Start(context.Background())
	require.NoError(t, err)
	defer manager.Stop()

	// Counter for received events
	received := atomic.Int32{}

	// Subscribe to events
	sub, err := manager.Subscribe("concurrent.*", func(ctx context.Context, event Event) error {
		received.Add(1)
		return nil
	})
	require.NoError(t, err)
	defer manager.Unsubscribe(sub)

	// Publish events concurrently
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
					Source: "goroutine",
					Metadata: map[string]interface{}{
						"goroutine": id,
						"event":     j,
					},
				}

				_ = manager.Publish(context.Background(), event)
			}
		}(i)
	}

	wg.Wait()

	// Wait for all events to be processed
	time.Sleep(500 * time.Millisecond)

	// Verify all events were received
	assert.Equal(t, int32(numGoroutines*eventsPerGoroutine), received.Load())
}

// Benchmark tests
func BenchmarkManagerPublish(b *testing.B) {
	manager := NewManager(nil)
	_ = manager.Start(context.Background())
	defer manager.Stop()

	// Subscribe to events
	_, _ = manager.Subscribe("bench.*", func(ctx context.Context, event Event) error {
		return nil
	})

	event := &BaseEvent{
		Name:   "bench.event",
		Source: "benchmark",
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = manager.Publish(context.Background(), event)
	}
}

func BenchmarkManagerPublishAsync(b *testing.B) {
	manager := NewManager(nil)
	_ = manager.Start(context.Background())
	defer manager.Stop()

	// Subscribe to events
	_, _ = manager.Subscribe("bench.*", func(ctx context.Context, event Event) error {
		return nil
	})

	event := &BaseEvent{
		Name:   "bench.event",
		Source: "benchmark",
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		<-manager.PublishAsync(context.Background(), event)
	}
}

func BenchmarkManagerWithMultipleSubscribers(b *testing.B) {
	manager := NewManager(nil)
	_ = manager.Start(context.Background())
	defer manager.Stop()

	// Create multiple subscribers
	for i := 0; i < 10; i++ {
		_, _ = manager.Subscribe("bench.*", func(ctx context.Context, event Event) error {
			// Simulate some work
			time.Sleep(1 * time.Microsecond)
			return nil
		})
	}

	event := &BaseEvent{
		Name:   "bench.event",
		Source: "benchmark",
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = manager.Publish(context.Background(), event)
	}
}
