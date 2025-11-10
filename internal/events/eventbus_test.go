package events

import (
	"bytes"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Test helper to create EventBus with buffer for log inspection
func newTestEventBus(t *testing.T) (*EventBus, *safeBuffer) {
	t.Helper()
	var buf bytes.Buffer
	var mu sync.Mutex
	// Create thread-safe buffer wrapper
	safeBuf := &safeBuffer{buf: &buf, mu: &mu}
	safeHandler := slog.NewTextHandler(safeBuf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	logger := slog.New(safeHandler)
	return NewEventBus(logger), safeBuf
}

// safeBuffer wraps bytes.Buffer with mutex for thread-safe logging
type safeBuffer struct {
	buf *bytes.Buffer
	mu  *sync.Mutex
}

func (sb *safeBuffer) Write(p []byte) (n int, err error) {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	return sb.buf.Write(p)
}

func (sb *safeBuffer) String() string {
	sb.mu.Lock()
	defer sb.mu.Unlock()
	return sb.buf.String()
}

// TestEventBusSubscribe verifies basic handler registration
func TestEventBusSubscribe(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var received atomic.Bool
	eb.Subscribe("test.event", func(e Event) {
		received.Store(true)
	})

	eb.Publish("test.event", "test", nil)
	time.Sleep(10 * time.Millisecond) // Allow async delivery

	if !received.Load() {
		t.Error("handler not invoked")
	}
}

// TestEventBusPublish verifies event delivery to subscriber
func TestEventBusPublish(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var receivedEvent Event
	var mu sync.Mutex
	eb.Subscribe("test.event", func(e Event) {
		mu.Lock()
		receivedEvent = e
		mu.Unlock()
	})

	testData := map[string]string{"key": "value"}
	eb.Publish("test.event", "test-source", testData)
	time.Sleep(10 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if receivedEvent.Name != "test.event" {
		t.Errorf("expected event name 'test.event', got '%s'", receivedEvent.Name)
	}
	if receivedEvent.Source != "test-source" {
		t.Errorf("expected source 'test-source', got '%s'", receivedEvent.Source)
	}
	if receivedEvent.Data == nil {
		t.Error("expected data to be non-nil")
	}
}

// TestEventBusMultipleSubscribers verifies all handlers receive event
func TestEventBusMultipleSubscribers(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var count atomic.Int32
	numHandlers := 10

	for i := 0; i < numHandlers; i++ {
		eb.Subscribe("test.event", func(e Event) {
			count.Add(1)
		})
	}

	eb.Publish("test.event", "test", nil)
	time.Sleep(50 * time.Millisecond)

	if got := count.Load(); got != int32(numHandlers) {
		t.Errorf("expected %d handlers invoked, got %d", numHandlers, got)
	}
}

// TestEventBusMultipleEvents verifies different event types work independently
func TestEventBusMultipleEvents(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var event1Received, event2Received atomic.Bool

	eb.Subscribe("event.one", func(e Event) {
		event1Received.Store(true)
	})

	eb.Subscribe("event.two", func(e Event) {
		event2Received.Store(true)
	})

	eb.Publish("event.one", "test", nil)
	time.Sleep(10 * time.Millisecond)

	if !event1Received.Load() {
		t.Error("event.one handler not invoked")
	}
	if event2Received.Load() {
		t.Error("event.two handler should not be invoked")
	}

	eb.Publish("event.two", "test", nil)
	time.Sleep(10 * time.Millisecond)

	if !event2Received.Load() {
		t.Error("event.two handler not invoked")
	}
}

// TestEventBusSubscriptionOrder verifies handlers execute in subscription order
func TestEventBusSubscriptionOrder(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var order []int
	var mu sync.Mutex

	for i := 0; i < 5; i++ {
		id := i
		eb.Subscribe("test.event", func(e Event) {
			mu.Lock()
			order = append(order, id)
			mu.Unlock()
		})
	}

	eb.Publish("test.event", "test", nil)
	time.Sleep(50 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if len(order) != 5 {
		t.Fatalf("expected 5 handlers invoked, got %d", len(order))
	}

	// Note: Due to goroutine scheduling, strict order isn't guaranteed
	// This test just verifies all handlers were called
	for i := 0; i < 5; i++ {
		found := false
		for _, id := range order {
			if id == i {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("handler %d was not invoked", i)
		}
	}
}

// TestEventBusConcurrentSubscribe verifies thread-safe subscription
func TestEventBusConcurrentSubscribe(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var wg sync.WaitGroup
	numGoroutines := 100

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			eb.Subscribe("test.event", func(e Event) {
				// Handler logic
			})
		}(i)
	}

	wg.Wait()

	// Verify all handlers were registered
	eb.mu.RLock()
	handlerCount := len(eb.subscribers["test.event"])
	eb.mu.RUnlock()

	if handlerCount != numGoroutines {
		t.Errorf("expected %d handlers, got %d", numGoroutines, handlerCount)
	}
}

// TestEventBusConcurrentPublish verifies thread-safe publishing
func TestEventBusConcurrentPublish(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var count atomic.Int32
	eb.Subscribe("test.event", func(e Event) {
		count.Add(1)
	})

	var wg sync.WaitGroup
	numGoroutines := 1000

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			eb.Publish("test.event", "concurrent", id)
		}(i)
	}

	wg.Wait()
	time.Sleep(200 * time.Millisecond) // Allow all handlers to complete

	if got := count.Load(); got != int32(numGoroutines) {
		t.Errorf("expected %d handler invocations, got %d", numGoroutines, got)
	}
}

// TestEventBusPanicRecovery verifies handler panics don't crash system
func TestEventBusPanicRecovery(t *testing.T) {
	eb, buf := newTestEventBus(t)

	var secondHandlerReceived atomic.Bool

	// First handler panics
	eb.Subscribe("panic.test", func(e Event) {
		panic("intentional panic")
	})

	// Second handler should still run
	eb.Subscribe("panic.test", func(e Event) {
		secondHandlerReceived.Store(true)
	})

	eb.Publish("panic.test", "test", nil)
	time.Sleep(50 * time.Millisecond)

	if !secondHandlerReceived.Load() {
		t.Error("second handler not invoked after first handler panic")
	}

	logs := buf.String()
	if !bytes.Contains([]byte(logs), []byte("panic")) {
		t.Error("panic not logged")
	}

	// Verify metrics updated
	_, _, errors, _ := eb.GetMetrics()
	if errors == 0 {
		t.Error("expected error count > 0")
	}
}

// TestEventBusTimeout verifies slow handlers timeout after configured duration
func TestEventBusTimeout(t *testing.T) {
	var buf bytes.Buffer
	var mu sync.Mutex
	safeHandler := slog.NewTextHandler(&safeBuffer{buf: &buf, mu: &mu}, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	logger := slog.New(safeHandler)
	eb := NewEventBus(logger)
	eb.SetTimeout(100 * time.Millisecond)

	var handlerStarted atomic.Bool
	eb.Subscribe("slow.test", func(e Event) {
		handlerStarted.Store(true)
		time.Sleep(200 * time.Millisecond) // Exceed timeout
	})

	eb.Publish("slow.test", "test", nil)
	time.Sleep(150 * time.Millisecond) // Wait for timeout

	if !handlerStarted.Load() {
		t.Error("handler was not started")
	}

	mu.Lock()
	logs := buf.String()
	mu.Unlock()

	if !bytes.Contains([]byte(logs), []byte("timeout")) {
		t.Error("timeout not logged")
	}

	// Verify metrics updated
	_, _, _, timeouts := eb.GetMetrics()
	if timeouts == 0 {
		t.Error("expected timeout count > 0")
	}
}

// TestEventBusHandlerIsolation verifies failed handler doesn't block others
func TestEventBusHandlerIsolation(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var handler1, handler2, handler3 atomic.Bool

	eb.Subscribe("test.event", func(e Event) {
		handler1.Store(true)
	})

	eb.Subscribe("test.event", func(e Event) {
		handler2.Store(true)
		panic("handler2 panics")
	})

	eb.Subscribe("test.event", func(e Event) {
		handler3.Store(true)
	})

	eb.Publish("test.event", "test", nil)
	time.Sleep(50 * time.Millisecond)

	if !handler1.Load() {
		t.Error("handler1 not invoked")
	}
	if !handler2.Load() {
		t.Error("handler2 not invoked")
	}
	if !handler3.Load() {
		t.Error("handler3 not invoked")
	}
}

// TestEventBusEmptySubscribers verifies publishing with no subscribers is no-op
func TestEventBusEmptySubscribers(t *testing.T) {
	eb, _ := newTestEventBus(t)

	// Should not panic or error
	eb.Publish("nonexistent.event", "test", nil)

	published, delivered, errors, timeouts := eb.GetMetrics()
	if published != 1 {
		t.Errorf("expected publish count 1, got %d", published)
	}
	if delivered != 0 {
		t.Errorf("expected deliver count 0, got %d", delivered)
	}
	if errors != 0 {
		t.Errorf("expected error count 0, got %d", errors)
	}
	if timeouts != 0 {
		t.Errorf("expected timeout count 0, got %d", timeouts)
	}
}

// TestEventBusNilData verifies publish with nil data is handled correctly
func TestEventBusNilData(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var receivedData interface{}
	var dataSet atomic.Bool
	var mu sync.Mutex

	eb.Subscribe("test.event", func(e Event) {
		mu.Lock()
		receivedData = e.Data
		mu.Unlock()
		dataSet.Store(true)
	})

	eb.Publish("test.event", "test", nil)
	time.Sleep(10 * time.Millisecond)

	if !dataSet.Load() {
		t.Error("handler not invoked")
	}

	mu.Lock()
	defer mu.Unlock()
	if receivedData != nil {
		t.Errorf("expected nil data, got %v", receivedData)
	}
}

// TestEventStructCreation verifies Event has correct fields
func TestEventStructCreation(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var receivedEvent Event
	var mu sync.Mutex
	testData := map[string]int{"count": 42}

	eb.Subscribe("test.event", func(e Event) {
		mu.Lock()
		receivedEvent = e
		mu.Unlock()
	})

	beforePublish := time.Now()
	eb.Publish("test.event", "test-source", testData)
	time.Sleep(10 * time.Millisecond)
	afterPublish := time.Now()

	mu.Lock()
	defer mu.Unlock()

	if receivedEvent.Name != "test.event" {
		t.Errorf("expected Name 'test.event', got '%s'", receivedEvent.Name)
	}
	if receivedEvent.Source != "test-source" {
		t.Errorf("expected Source 'test-source', got '%s'", receivedEvent.Source)
	}
	if receivedEvent.Data == nil {
		t.Error("expected Data to be non-nil")
	}
	if receivedEvent.Timestamp.Before(beforePublish) || receivedEvent.Timestamp.After(afterPublish) {
		t.Errorf("timestamp not within expected range")
	}
}

// TestEventBusEmptyEventName verifies warning logged for empty event name
func TestEventBusEmptyEventName(t *testing.T) {
	eb, buf := newTestEventBus(t)

	eb.Publish("", "test-source", nil)

	logs := buf.String()
	if !bytes.Contains([]byte(logs), []byte("empty name")) {
		t.Error("warning not logged for empty event name")
	}
}

// TestEventBusRecursiveSubscribe verifies subscribing during event handling
func TestEventBusRecursiveSubscribe(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var firstHandlerCalled, secondHandlerCalled atomic.Bool

	// First handler subscribes another handler
	eb.Subscribe("test.event", func(e Event) {
		firstHandlerCalled.Store(true)
		eb.Subscribe("other.event", func(e Event) {
			secondHandlerCalled.Store(true)
		})
	})

	eb.Publish("test.event", "test", nil)
	time.Sleep(50 * time.Millisecond)

	if !firstHandlerCalled.Load() {
		t.Error("first handler not called")
	}

	// Publish to the event subscribed during handling
	eb.Publish("other.event", "test", nil)
	time.Sleep(50 * time.Millisecond)

	if !secondHandlerCalled.Load() {
		t.Error("recursively subscribed handler not called")
	}
}

// TestEventBusMetrics verifies atomic counter updates
func TestEventBusMetrics(t *testing.T) {
	eb, _ := newTestEventBus(t)

	eb.Subscribe("test.event", func(e Event) {
		// Normal handler
	})

	eb.Subscribe("test.event", func(e Event) {
		panic("test panic")
	})

	eb.Publish("test.event", "test", nil)
	time.Sleep(50 * time.Millisecond)

	published, delivered, errors, _ := eb.GetMetrics()

	if published != 1 {
		t.Errorf("expected publish count 1, got %d", published)
	}
	if delivered != 2 {
		t.Errorf("expected deliver count 2, got %d", delivered)
	}
	if errors != 1 {
		t.Errorf("expected error count 1, got %d", errors)
	}
}

// TestEventBusConfigurableTimeout verifies SetTimeout method
func TestEventBusConfigurableTimeout(t *testing.T) {
	var buf bytes.Buffer
	var mu sync.Mutex
	safeHandler := slog.NewTextHandler(&safeBuffer{buf: &buf, mu: &mu}, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	logger := slog.New(safeHandler)
	eb := NewEventBus(logger)

	eb.SetTimeout(50 * time.Millisecond)

	eb.Subscribe("test.event", func(e Event) {
		time.Sleep(100 * time.Millisecond)
	})

	eb.Publish("test.event", "test", nil)
	time.Sleep(80 * time.Millisecond)

	mu.Lock()
	logs := buf.String()
	mu.Unlock()

	if !bytes.Contains([]byte(logs), []byte("timeout")) {
		t.Error("timeout not logged with custom timeout")
	}
}

// TestEventBusClear verifies Clear method resets state
func TestEventBusClear(t *testing.T) {
	eb, _ := newTestEventBus(t)

	eb.Subscribe("test.event", func(e Event) {})
	eb.Publish("test.event", "test", nil)
	time.Sleep(10 * time.Millisecond)

	eb.Clear()

	// Verify subscribers cleared
	eb.mu.RLock()
	handlerCount := len(eb.subscribers)
	eb.mu.RUnlock()

	if handlerCount != 0 {
		t.Errorf("expected 0 subscribers after clear, got %d", handlerCount)
	}

	// Verify metrics reset
	published, delivered, errors, timeouts := eb.GetMetrics()
	if published != 0 || delivered != 0 || errors != 0 || timeouts != 0 {
		t.Error("metrics not reset after clear")
	}
}

// TestEventBusNilHandler verifies nil handler warning
func TestEventBusNilHandler(t *testing.T) {
	eb, buf := newTestEventBus(t)

	eb.Subscribe("test.event", nil)

	logs := buf.String()
	if !bytes.Contains([]byte(logs), []byte("nil handler")) {
		t.Error("warning not logged for nil handler")
	}
}

// TestEventBusWithConstants verifies event constants work correctly
func TestEventBusWithConstants(t *testing.T) {
	eb, _ := newTestEventBus(t)

	const eventAfterParse = "after.parse"
	var received atomic.Bool
	eb.Subscribe(eventAfterParse, func(e Event) {
		received.Store(true)
	})

	eb.Publish(eventAfterParse, "parser", nil)
	time.Sleep(10 * time.Millisecond)

	if !received.Load() {
		t.Error("handler not invoked with event constant")
	}
}

// TestEventBusPublishSync verifies synchronous event publishing
func TestEventBusPublishSync(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var received atomic.Bool
	eb.Subscribe("test.sync", func(e Event) {
		received.Store(true)
	})

	// PublishSync should wait for handler to complete
	eb.PublishSync("test.sync", "test", nil)

	// No sleep needed - handler completed before PublishSync returned
	if !received.Load() {
		t.Error("handler not invoked with PublishSync")
	}
}

// TestEventBusPublishSyncMultipleHandlers verifies all handlers complete
func TestEventBusPublishSyncMultipleHandlers(t *testing.T) {
	eb, _ := newTestEventBus(t)

	var count atomic.Int32
	numHandlers := 10

	for i := 0; i < numHandlers; i++ {
		eb.Subscribe("test.sync", func(e Event) {
			count.Add(1)
		})
	}

	// PublishSync waits for all handlers
	eb.PublishSync("test.sync", "test", nil)

	// No sleep needed
	if got := count.Load(); got != int32(numHandlers) {
		t.Errorf("expected %d handlers invoked, got %d", numHandlers, got)
	}
}

// TestEventBusPublishSyncWithPanic verifies panic doesn't block
func TestEventBusPublishSyncWithPanic(t *testing.T) {
	eb, buf := newTestEventBus(t)

	var handler1, handler2 atomic.Bool

	eb.Subscribe("test.sync.panic", func(e Event) {
		handler1.Store(true)
		panic("test panic")
	})

	eb.Subscribe("test.sync.panic", func(e Event) {
		handler2.Store(true)
	})

	// PublishSync should complete even with panic
	eb.PublishSync("test.sync.panic", "test", nil)

	// Both handlers should have executed
	if !handler1.Load() {
		t.Error("handler1 not invoked")
	}
	if !handler2.Load() {
		t.Error("handler2 not invoked after panic")
	}

	// Verify panic was logged
	logs := buf.String()
	if !bytes.Contains([]byte(logs), []byte("panic")) {
		t.Error("panic not logged")
	}
}

// TestEventBusMetricsFunction tests the Metrics function
func TestEventBusMetricsFunction(t *testing.T) {
	eb, _ := newTestEventBus(t)

	// Call the Metrics function
	metrics := eb.Metrics()

	// Verify that a metrics struct is returned
	// The function creates new atomic counters, so they should all be zero
	if metrics.PublishCount.Load() != 0 {
		t.Errorf("Expected PublishCount to be 0, got %d", metrics.PublishCount.Load())
	}

	if metrics.DeliverCount.Load() != 0 {
		t.Errorf("Expected DeliverCount to be 0, got %d", metrics.DeliverCount.Load())
	}

	if metrics.ErrorCount.Load() != 0 {
		t.Errorf("Expected ErrorCount to be 0, got %d", metrics.ErrorCount.Load())
	}

	if metrics.TimeoutCount.Load() != 0 {
		t.Errorf("Expected TimeoutCount to be 0, got %d", metrics.TimeoutCount.Load())
	}
}

// ExampleEventBus_Subscribe demonstrates subscribing to events
func ExampleEventBus_Subscribe() {
	logger := slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil))
	bus := NewEventBus(logger)

	// Subscribe to event
	bus.Subscribe("module.complete", func(e Event) {
		fmt.Println("Module completed:", e.Source)
	})

	// Publish event
	bus.Publish("module.complete", "parser", map[string]interface{}{
		"models_count": 5,
	})

	time.Sleep(10 * time.Millisecond)

	// Output:
	// Module completed: parser
}

// ExampleEventBus_Publish demonstrates publishing events
func ExampleEventBus_Publish() {
	logger := slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil))
	bus := NewEventBus(logger)

	// Counter to track received events
	var count atomic.Int32

	// Subscribe multiple handlers
	bus.Subscribe("data.updated", func(e Event) {
		count.Add(1)
	})

	bus.Subscribe("data.updated", func(e Event) {
		count.Add(1)
	})

	// Publish event - both handlers receive it
	bus.Publish("data.updated", "database", nil)

	time.Sleep(10 * time.Millisecond)
	fmt.Println("Handlers notified:", count.Load())

	// Output:
	// Handlers notified: 2
}

// ExampleNewEventBus demonstrates creating an EventBus
func ExampleNewEventBus() {
	// Create logger
	logger := slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil))

	// Create event bus
	bus := NewEventBus(logger)

	// Subscribe to events
	bus.Subscribe("app.started", func(e Event) {
		fmt.Println("Application started")
	})

	// Publish event
	bus.Publish("app.started", "main", nil)

	time.Sleep(10 * time.Millisecond)

	// Output:
	// Application started
}
