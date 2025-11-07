package events

import (
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewEventBus(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	if eb == nil {
		t.Fatal("NewEventBus returned nil")
	}

	if eb.subscribers == nil {
		t.Error("subscribers map not initialized")
	}

	if eb.logger == nil {
		t.Error("logger not set")
	}

	if eb.timeout != 5*time.Second {
		t.Errorf("Expected default timeout 5s, got %v", eb.timeout)
	}

	if eb.metrics == nil {
		t.Error("metrics not initialized")
	}
}

func TestSubscribe(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	handler := func(e Event) {
		// Handler function for testing subscription
	}

	eb.Subscribe("test.event", handler)

	if len(eb.subscribers["test.event"]) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(eb.subscribers["test.event"]))
	}
}

func TestSubscribeMultipleHandlers(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	handler1 := func(e Event) {}
	handler2 := func(e Event) {}
	handler3 := func(e Event) {}

	eb.Subscribe("test.event", handler1)
	eb.Subscribe("test.event", handler2)
	eb.Subscribe("test.event", handler3)

	if len(eb.subscribers["test.event"]) != 3 {
		t.Errorf("Expected 3 handlers, got %d", len(eb.subscribers["test.event"]))
	}
}

func TestPublish(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	var receivedEvent Event
	handler := func(e Event) {
		receivedEvent = e
	}

	eb.Subscribe("test.event", handler)
	eb.Publish("test.event", "test-source", "test-data")

	if receivedEvent.Name != "test.event" {
		t.Errorf("Expected event name 'test.event', got '%s'", receivedEvent.Name)
	}

	if receivedEvent.Source != "test-source" {
		t.Errorf("Expected source 'test-source', got '%s'", receivedEvent.Source)
	}

	if receivedEvent.Data != "test-data" {
		t.Errorf("Expected data 'test-data', got '%v'", receivedEvent.Data)
	}

	if receivedEvent.Timestamp.IsZero() {
		t.Error("Event timestamp not set")
	}
}

func TestPublishNoHandlers(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	// Should not panic when publishing to event with no handlers
	eb.Publish("nonexistent.event", "source", nil)
}

func TestPublishMultipleHandlers(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	var count atomic.Int32
	handler := func(e Event) {
		count.Add(1)
	}

	eb.Subscribe("test.event", handler)
	eb.Subscribe("test.event", handler)
	eb.Subscribe("test.event", handler)

	eb.Publish("test.event", "source", nil)

	// Give handlers time to complete
	time.Sleep(100 * time.Millisecond)

	if count.Load() != 3 {
		t.Errorf("Expected 3 handler calls, got %d", count.Load())
	}
}

func TestPublishAsync(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	var wg sync.WaitGroup
	wg.Add(1)

	var receivedEvent Event
	handler := func(e Event) {
		receivedEvent = e
		wg.Done()
	}

	eb.Subscribe("test.event", handler)
	eb.PublishAsync("test.event", "test-source", "test-data")

	// Wait for async handler
	wg.Wait()

	if receivedEvent.Name != "test.event" {
		t.Errorf("Expected event name 'test.event', got '%s'", receivedEvent.Name)
	}

	if receivedEvent.Source != "test-source" {
		t.Errorf("Expected source 'test-source', got '%s'", receivedEvent.Source)
	}
}

func TestPublishAsyncMultipleHandlers(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	var count atomic.Int32
	var wg sync.WaitGroup
	wg.Add(3)

	handler := func(e Event) {
		count.Add(1)
		wg.Done()
	}

	eb.Subscribe("test.event", handler)
	eb.Subscribe("test.event", handler)
	eb.Subscribe("test.event", handler)

	eb.PublishAsync("test.event", "source", nil)

	// Wait for all async handlers
	wg.Wait()

	if count.Load() != 3 {
		t.Errorf("Expected 3 handler calls, got %d", count.Load())
	}
}

func TestHandlerPanicRecovery(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	panicHandler := func(e Event) {
		panic("test panic")
	}

	normalHandler := func(e Event) {
		// Should still execute
	}

	eb.Subscribe("test.event", panicHandler)
	eb.Subscribe("test.event", normalHandler)

	// Should not panic - panic is recovered
	eb.Publish("test.event", "source", nil)

	// Check error count
	if eb.metrics.ErrorCount.Load() != 1 {
		t.Errorf("Expected 1 error, got %d", eb.metrics.ErrorCount.Load())
	}
}

func TestHandlerTimeout(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	// Set short timeout for testing
	eb.SetTimeout(100 * time.Millisecond)

	slowHandler := func(e Event) {
		time.Sleep(500 * time.Millisecond)
	}

	eb.Subscribe("test.event", slowHandler)
	eb.Publish("test.event", "source", nil)

	// Check timeout count
	if eb.metrics.TimeoutCount.Load() != 1 {
		t.Errorf("Expected 1 timeout, got %d", eb.metrics.TimeoutCount.Load())
	}
}

func TestSetTimeout(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	customTimeout := 10 * time.Second
	eb.SetTimeout(customTimeout)

	if eb.timeout != customTimeout {
		t.Errorf("Expected timeout %v, got %v", customTimeout, eb.timeout)
	}
}

func TestMetrics(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	handler := func(e Event) {}

	eb.Subscribe("test.event", handler)

	// Publish 3 events
	eb.Publish("test.event", "source", nil)
	eb.Publish("test.event", "source", nil)
	eb.Publish("test.event", "source", nil)

	// Give handlers time to complete
	time.Sleep(100 * time.Millisecond)

	if eb.metrics.PublishCount.Load() != 3 {
		t.Errorf("Expected 3 publishes, got %d", eb.metrics.PublishCount.Load())
	}

	if eb.metrics.DeliverCount.Load() != 3 {
		t.Errorf("Expected 3 deliveries, got %d", eb.metrics.DeliverCount.Load())
	}
}

func TestReset(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	handler := func(e Event) {}

	eb.Subscribe("test.event", handler)
	eb.Publish("test.event", "source", nil)

	// Verify subscriptions and metrics exist
	if len(eb.subscribers) == 0 {
		t.Error("Expected subscriptions before reset")
	}

	eb.Reset()

	// Verify subscriptions cleared
	if len(eb.subscribers) != 0 {
		t.Errorf("Expected 0 subscriptions after reset, got %d", len(eb.subscribers))
	}

	// Verify metrics reset
	if eb.metrics.PublishCount.Load() != 0 {
		t.Error("Expected publish count to be reset")
	}
}

func TestConcurrentSubscribe(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	var wg sync.WaitGroup
	numGoroutines := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			handler := func(e Event) {}
			eb.Subscribe("test.event", handler)
		}()
	}

	wg.Wait()

	if len(eb.subscribers["test.event"]) != numGoroutines {
		t.Errorf("Expected %d handlers, got %d", numGoroutines, len(eb.subscribers["test.event"]))
	}
}

func TestConcurrentPublish(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	var count atomic.Int32
	handler := func(e Event) {
		count.Add(1)
	}

	eb.Subscribe("test.event", handler)

	var wg sync.WaitGroup
	numGoroutines := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			eb.Publish("test.event", "source", nil)
		}()
	}

	wg.Wait()

	// Give handlers time to complete
	time.Sleep(200 * time.Millisecond)

	if count.Load() != int32(numGoroutines) {
		t.Errorf("Expected %d handler calls, got %d", numGoroutines, count.Load())
	}
}

func TestEventOrder(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	order := []int{}
	var mu sync.Mutex

	handler1 := func(e Event) {
		mu.Lock()
		order = append(order, 1)
		mu.Unlock()
	}

	handler2 := func(e Event) {
		mu.Lock()
		order = append(order, 2)
		mu.Unlock()
	}

	handler3 := func(e Event) {
		mu.Lock()
		order = append(order, 3)
		mu.Unlock()
	}

	eb.Subscribe("test.event", handler1)
	eb.Subscribe("test.event", handler2)
	eb.Subscribe("test.event", handler3)

	eb.Publish("test.event", "source", nil)

	// Handlers should execute in subscription order
	if len(order) != 3 {
		t.Fatalf("Expected 3 handlers to execute, got %d", len(order))
	}

	if order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Errorf("Expected order [1,2,3], got %v", order)
	}
}

func TestDifferentEventTypes(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	eb := NewEventBus(logger)

	event1Called := false
	event2Called := false

	handler1 := func(e Event) {
		event1Called = true
	}

	handler2 := func(e Event) {
		event2Called = true
	}

	eb.Subscribe("event1", handler1)
	eb.Subscribe("event2", handler2)

	// Publish event1 only
	eb.Publish("event1", "source", nil)

	// Give handlers time
	time.Sleep(50 * time.Millisecond)

	if !event1Called {
		t.Error("event1 handler was not called")
	}

	if event2Called {
		t.Error("event2 handler should not have been called")
	}
}
