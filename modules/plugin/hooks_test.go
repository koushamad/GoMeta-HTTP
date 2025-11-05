package plugin

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// testLogger implements Logger interface for testing
type testLogger struct {
	mu      sync.Mutex
	entries []logEntry
}

type logEntry struct {
	level string
	msg   string
	args  []interface{}
}

func newTestLogger() *testLogger {
	return &testLogger{
		entries: make([]logEntry, 0),
	}
}

func (tl *testLogger) Debug(msg string, args ...interface{}) {
	tl.log("debug", msg, args)
}

func (tl *testLogger) Info(msg string, args ...interface{}) {
	tl.log("info", msg, args)
}

func (tl *testLogger) Warn(msg string, args ...interface{}) {
	tl.log("warn", msg, args)
}

func (tl *testLogger) Error(msg string, args ...interface{}) {
	tl.log("error", msg, args)
}

func (tl *testLogger) log(level, msg string, args []interface{}) {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	tl.entries = append(tl.entries, logEntry{level: level, msg: msg, args: args})
}

func (tl *testLogger) entryCount() int {
	tl.mu.Lock()
	defer tl.mu.Unlock()
	return len(tl.entries)
}

// TestEventHooks_SubscribeAndEmit tests basic subscription and emission
func TestEventHooks_SubscribeAndEmit(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger) // sync mode

	handlerCalled := false
	handler := func(ctx context.Context, event *Event) error {
		handlerCalled = true
		if event.Type != EventAfterInit {
			t.Errorf("expected EventAfterInit, got %s", event.Type)
		}
		if event.PluginName != "test-plugin" {
			t.Errorf("expected plugin name 'test-plugin', got %s", event.PluginName)
		}
		return nil
	}

	// Subscribe
	unsub := hooks.Subscribe(EventAfterInit, handler)
	defer unsub()

	// Emit event
	event := NewEvent(EventAfterInit, "test-plugin")
	if err := hooks.Emit(context.Background(), event); err != nil {
		t.Fatalf("Emit failed: %v", err)
	}

	// Verify handler was called
	if !handlerCalled {
		t.Fatal("handler was not called")
	}
}

// TestEventHooks_MultipleHandlers tests multiple handlers for same event
func TestEventHooks_MultipleHandlers(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	callCount := int32(0)
	handler1 := func(ctx context.Context, event *Event) error {
		atomic.AddInt32(&callCount, 1)
		return nil
	}
	handler2 := func(ctx context.Context, event *Event) error {
		atomic.AddInt32(&callCount, 1)
		return nil
	}
	handler3 := func(ctx context.Context, event *Event) error {
		atomic.AddInt32(&callCount, 1)
		return nil
	}

	hooks.Subscribe(EventAfterLoad, handler1)
	hooks.Subscribe(EventAfterLoad, handler2)
	hooks.Subscribe(EventAfterLoad, handler3)

	event := NewEvent(EventAfterLoad, "test-plugin")
	if err := hooks.Emit(context.Background(), event); err != nil {
		t.Fatalf("Emit failed: %v", err)
	}

	if atomic.LoadInt32(&callCount) != 3 {
		t.Fatalf("expected 3 handler calls, got %d", atomic.LoadInt32(&callCount))
	}
}

// TestEventHooks_Unsubscribe tests handler removal
func TestEventHooks_Unsubscribe(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	callCount := 0
	handler := func(ctx context.Context, event *Event) error {
		callCount++
		return nil
	}

	// Subscribe and immediately unsubscribe
	unsub := hooks.Subscribe(EventBeforeExecute, handler)
	unsub()

	// Emit event
	event := NewEvent(EventBeforeExecute, "test-plugin")
	hooks.Emit(context.Background(), event)

	// Handler should not be called
	if callCount != 0 {
		t.Fatalf("handler was called after unsubscribe, call count: %d", callCount)
	}
}

// TestEventHooks_AsyncMode tests asynchronous event handling
func TestEventHooks_AsyncMode(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(true, logger) // async mode

	callCount := int32(0)
	handler := func(ctx context.Context, event *Event) error {
		time.Sleep(10 * time.Millisecond) // Simulate work
		atomic.AddInt32(&callCount, 1)
		return nil
	}

	hooks.Subscribe(EventAfterExecute, handler)
	hooks.Subscribe(EventAfterExecute, handler)
	hooks.Subscribe(EventAfterExecute, handler)

	event := NewEvent(EventAfterExecute, "test-plugin")
	start := time.Now()
	if err := hooks.Emit(context.Background(), event); err != nil {
		t.Fatalf("Emit failed: %v", err)
	}
	duration := time.Since(start)

	// Async emit should return immediately
	if duration > 5*time.Millisecond {
		t.Logf("Warning: async emit took %v (expected <5ms)", duration)
	}

	// Wait for handlers to complete
	time.Sleep(50 * time.Millisecond)

	if atomic.LoadInt32(&callCount) != 3 {
		t.Fatalf("expected 3 handler calls, got %d", atomic.LoadInt32(&callCount))
	}
}

// TestEventHooks_EmitAndWait tests synchronous waiting for handlers
func TestEventHooks_EmitAndWait(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(true, logger) // async mode, but EmitAndWait forces sync

	callCount := int32(0)
	handler := func(ctx context.Context, event *Event) error {
		atomic.AddInt32(&callCount, 1)
		return nil
	}

	hooks.Subscribe(EventAfterLoad, handler)
	hooks.Subscribe(EventAfterLoad, handler)

	event := NewEvent(EventAfterLoad, "test-plugin")
	if err := hooks.EmitAndWait(context.Background(), event); err != nil {
		t.Fatalf("EmitAndWait failed: %v", err)
	}

	// All handlers should have completed
	if atomic.LoadInt32(&callCount) != 2 {
		t.Fatalf("expected 2 handler calls, got %d", atomic.LoadInt32(&callCount))
	}
}

// TestEventHooks_HandlerError tests error handling
func TestEventHooks_HandlerError(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	testErr := errors.New("handler error")
	handler := func(ctx context.Context, event *Event) error {
		return testErr
	}

	hooks.Subscribe(EventError, handler)

	event := NewEvent(EventError, "test-plugin")
	err := hooks.Emit(context.Background(), event)

	// Should return error indicating handler failure
	if err == nil {
		t.Fatal("expected error from failed handler")
	}
}

// TestEventHooks_Clear tests clearing handlers for a specific event
func TestEventHooks_Clear(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	handler := func(ctx context.Context, event *Event) error { return nil }

	hooks.Subscribe(EventBeforeInit, handler)
	hooks.Subscribe(EventBeforeInit, handler)

	if count := hooks.HandlerCount(EventBeforeInit); count != 2 {
		t.Fatalf("expected 2 handlers, got %d", count)
	}

	hooks.Clear(EventBeforeInit)

	if count := hooks.HandlerCount(EventBeforeInit); count != 0 {
		t.Fatalf("expected 0 handlers after clear, got %d", count)
	}
}

// TestEventHooks_ClearAll tests clearing all handlers
func TestEventHooks_ClearAll(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	handler := func(ctx context.Context, event *Event) error { return nil }

	hooks.Subscribe(EventBeforeLoad, handler)
	hooks.Subscribe(EventAfterLoad, handler)
	hooks.Subscribe(EventBeforeInit, handler)

	if total := hooks.TotalHandlerCount(); total != 3 {
		t.Fatalf("expected 3 total handlers, got %d", total)
	}

	hooks.ClearAll()

	if total := hooks.TotalHandlerCount(); total != 0 {
		t.Fatalf("expected 0 total handlers after ClearAll, got %d", total)
	}
}

// TestEventHooks_SubscribeAll tests subscribing to all events
func TestEventHooks_SubscribeAll(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	eventTypes := make(map[EventType]bool)
	var mu sync.Mutex

	handler := func(ctx context.Context, event *Event) error {
		mu.Lock()
		eventTypes[event.Type] = true
		mu.Unlock()
		return nil
	}

	unsub := hooks.SubscribeAll(handler)
	defer unsub()

	// Emit various events
	testEvents := []EventType{
		EventBeforeLoad,
		EventAfterLoad,
		EventBeforeInit,
		EventAfterInit,
		EventError,
		EventStateChanged,
	}

	for _, eventType := range testEvents {
		event := NewEvent(eventType, "test-plugin")
		hooks.Emit(context.Background(), event)
	}

	// Verify handler was called for each event type
	for _, eventType := range testEvents {
		if !eventTypes[eventType] {
			t.Errorf("handler not called for event type %s", eventType)
		}
	}
}

// TestEventHooks_ContextCancellation tests context cancellation
func TestEventHooks_ContextCancellation(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	handlerCalled := false
	handler := func(ctx context.Context, event *Event) error {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			handlerCalled = true
			return nil
		}
	}

	hooks.Subscribe(EventBeforeShutdown, handler)

	// Create cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	event := NewEvent(EventBeforeShutdown, "test-plugin")
	err := hooks.Emit(ctx, event)

	// Handler should detect cancellation
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}

	if handlerCalled {
		t.Fatal("handler should not have executed with cancelled context")
	}
}

// TestEventHooks_ConcurrentSubscribe tests concurrent subscription
func TestEventHooks_ConcurrentSubscribe(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	handler := func(ctx context.Context, event *Event) error { return nil }

	var wg sync.WaitGroup
	subscriberCount := 10

	// Subscribe concurrently
	for i := 0; i < subscriberCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hooks.Subscribe(EventStateChanged, handler)
		}()
	}

	wg.Wait()

	if count := hooks.HandlerCount(EventStateChanged); count != subscriberCount {
		t.Fatalf("expected %d handlers, got %d", subscriberCount, count)
	}
}

// TestEventHooks_ConcurrentEmit tests concurrent event emission
func TestEventHooks_ConcurrentEmit(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	callCount := int32(0)
	handler := func(ctx context.Context, event *Event) error {
		atomic.AddInt32(&callCount, 1)
		return nil
	}

	hooks.Subscribe(EventAfterExecute, handler)

	var wg sync.WaitGroup
	emitCount := 100

	// Emit concurrently
	for i := 0; i < emitCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			event := NewEvent(EventAfterExecute, fmt.Sprintf("plugin-%d", id))
			hooks.Emit(context.Background(), event)
		}(i)
	}

	wg.Wait()

	if atomic.LoadInt32(&callCount) != int32(emitCount) {
		t.Fatalf("expected %d handler calls, got %d", emitCount, atomic.LoadInt32(&callCount))
	}
}

// TestEvent_BuilderPattern tests event builder methods
func TestEvent_BuilderPattern(t *testing.T) {
	testErr := errors.New("test error")
	event := NewEvent(EventError, "test-plugin").
		WithData("test data").
		WithError(testErr).
		WithMetadata("key1", "value1").
		WithMetadata("key2", 42)

	if event.Type != EventError {
		t.Errorf("expected EventError, got %s", event.Type)
	}

	if event.PluginName != "test-plugin" {
		t.Errorf("expected plugin name 'test-plugin', got %s", event.PluginName)
	}

	if event.Data != "test data" {
		t.Errorf("expected data 'test data', got %v", event.Data)
	}

	if event.Error != testErr {
		t.Errorf("expected error %v, got %v", testErr, event.Error)
	}

	if event.Metadata["key1"] != "value1" {
		t.Errorf("expected metadata key1='value1', got %v", event.Metadata["key1"])
	}

	if event.Metadata["key2"] != 42 {
		t.Errorf("expected metadata key2=42, got %v", event.Metadata["key2"])
	}
}

// TestEvent_String tests event string representation
func TestEvent_String(t *testing.T) {
	tests := []struct {
		name     string
		event    *Event
		contains string
	}{
		{
			name:     "normal event",
			event:    NewEvent(EventAfterLoad, "my-plugin"),
			contains: "after_load:my-plugin",
		},
		{
			name:     "error event",
			event:    NewEvent(EventError, "bad-plugin").WithError(errors.New("oops")),
			contains: "error:bad-plugin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			str := tt.event.String()
			if str != tt.contains && !containsStr(str, tt.contains) {
				t.Errorf("expected string to contain '%s', got '%s'", tt.contains, str)
			}
		})
	}
}

// TestEvent_IsLifecycleEvent tests lifecycle event detection
func TestEvent_IsLifecycleEvent(t *testing.T) {
	tests := []struct {
		eventType   EventType
		isLifecycle bool
	}{
		{EventBeforeLoad, true},
		{EventAfterLoad, true},
		{EventBeforeInit, true},
		{EventAfterInit, true},
		{EventBeforeExecute, true},
		{EventAfterExecute, true},
		{EventBeforeShutdown, true},
		{EventAfterShutdown, true},
		{EventBeforeUnload, true},
		{EventAfterUnload, true},
		{EventStateChanged, false},
		{EventError, false},
		{EventBeforeReload, false},
		{EventAfterReload, false},
		{EventSecurityViolation, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.eventType), func(t *testing.T) {
			event := NewEvent(tt.eventType, "test-plugin")
			if event.IsLifecycleEvent() != tt.isLifecycle {
				t.Errorf("IsLifecycleEvent() = %v, want %v", event.IsLifecycleEvent(), tt.isLifecycle)
			}
		})
	}
}

// TestEvent_IsErrorEvent tests error event detection
func TestEvent_IsErrorEvent(t *testing.T) {
	tests := []struct {
		name    string
		event   *Event
		isError bool
	}{
		{
			name:    "error event type",
			event:   NewEvent(EventError, "test-plugin"),
			isError: true,
		},
		{
			name:    "event with error field",
			event:   NewEvent(EventAfterLoad, "test-plugin").WithError(errors.New("fail")),
			isError: true,
		},
		{
			name:    "normal event",
			event:   NewEvent(EventAfterInit, "test-plugin"),
			isError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.event.IsErrorEvent() != tt.isError {
				t.Errorf("IsErrorEvent() = %v, want %v", tt.event.IsErrorEvent(), tt.isError)
			}
		})
	}
}

// TestEventHooks_NoHandlers tests emitting when no handlers registered
func TestEventHooks_NoHandlers(t *testing.T) {
	logger := newTestLogger()
	hooks := NewEventHooks(false, logger)

	event := NewEvent(EventAfterLoad, "test-plugin")
	err := hooks.Emit(context.Background(), event)

	// Should not error when no handlers
	if err != nil {
		t.Fatalf("unexpected error with no handlers: %v", err)
	}
}
