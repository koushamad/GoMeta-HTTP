package plugin

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/kousha/gometa/errors"
)

// EventType represents the type of plugin lifecycle event
type EventType string

const (
	// Lifecycle events
	EventBeforeLoad     EventType = "before_load"     // Before plugin process starts
	EventAfterLoad      EventType = "after_load"      // After plugin process loaded
	EventBeforeInit     EventType = "before_init"     // Before plugin.Init() called
	EventAfterInit      EventType = "after_init"      // After plugin.Init() completed
	EventBeforeExecute  EventType = "before_execute"  // Before plugin.Execute() called
	EventAfterExecute   EventType = "after_execute"   // After plugin.Execute() completed
	EventBeforeShutdown EventType = "before_shutdown" // Before plugin.Shutdown() called
	EventAfterShutdown  EventType = "after_shutdown"  // After plugin.Shutdown() completed
	EventBeforeUnload   EventType = "before_unload"   // Before plugin process terminates
	EventAfterUnload    EventType = "after_unload"    // After plugin process terminated

	// State change events
	EventStateChanged EventType = "state_changed" // Plugin state transition

	// Error events
	EventError EventType = "error" // Plugin encountered an error

	// Hot reload events
	EventBeforeReload EventType = "before_reload" // Before hot reload starts
	EventAfterReload  EventType = "after_reload"  // After hot reload completes

	// Security events
	EventSecurityViolation EventType = "security_violation" // Security policy violation
)

// Event represents a plugin lifecycle event
type Event struct {
	// Type identifies the event type
	Type EventType `json:"type"`

	// PluginName is the name of the plugin this event relates to
	PluginName string `json:"plugin_name"`

	// Timestamp is when the event occurred
	Timestamp time.Time `json:"timestamp"`

	// Data contains event-specific data (can be nil)
	Data interface{} `json:"data,omitempty"`

	// Error contains error information for error events
	Error error `json:"error,omitempty"`

	// Metadata contains additional event metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// EventHandler is a function that handles plugin events
// The handler receives the event and a cancellable context
// Returning an error logs the error but doesn't stop event propagation
type EventHandler func(ctx context.Context, event *Event) error

// EventHooks manages plugin event subscriptions and dispatching
type EventHooks struct {
	mu       sync.RWMutex
	handlers map[EventType][]EventHandler
	async    bool // If true, handlers run asynchronously
	logger   Logger
}

// NewEventHooks creates a new event hooks manager
func NewEventHooks(async bool, logger Logger) *EventHooks {
	return &EventHooks{
		handlers: make(map[EventType][]EventHandler),
		async:    async,
		logger:   logger,
	}
}

// Subscribe registers a handler for a specific event type
// Returns an unsubscribe function that removes the handler
func (eh *EventHooks) Subscribe(eventType EventType, handler EventHandler) func() {
	eh.mu.Lock()
	defer eh.mu.Unlock()

	eh.handlers[eventType] = append(eh.handlers[eventType], handler)
	index := len(eh.handlers[eventType]) - 1

	eh.logger.Debug("event handler subscribed",
		"event_type", eventType,
		"handler_count", len(eh.handlers[eventType]))

	// Return unsubscribe function
	return func() {
		eh.mu.Lock()
		defer eh.mu.Unlock()

		handlers := eh.handlers[eventType]
		if index < len(handlers) {
			// Remove handler by replacing with last element and truncating
			handlers[index] = handlers[len(handlers)-1]
			eh.handlers[eventType] = handlers[:len(handlers)-1]

			eh.logger.Debug("event handler unsubscribed",
				"event_type", eventType,
				"handler_count", len(eh.handlers[eventType]))
		}
	}
}

// SubscribeAll registers a handler for all event types
// Returns an unsubscribe function
func (eh *EventHooks) SubscribeAll(handler EventHandler) func() {
	unsubscribers := make([]func(), 0)

	allTypes := []EventType{
		EventBeforeLoad, EventAfterLoad,
		EventBeforeInit, EventAfterInit,
		EventBeforeExecute, EventAfterExecute,
		EventBeforeShutdown, EventAfterShutdown,
		EventBeforeUnload, EventAfterUnload,
		EventStateChanged, EventError,
		EventBeforeReload, EventAfterReload,
		EventSecurityViolation,
	}

	for _, eventType := range allTypes {
		unsub := eh.Subscribe(eventType, handler)
		unsubscribers = append(unsubscribers, unsub)
	}

	// Return function that unsubscribes from all
	return func() {
		for _, unsub := range unsubscribers {
			unsub()
		}
	}
}

// Emit dispatches an event to all registered handlers
// If async is true, handlers run in goroutines
// Returns immediately if async, or after all handlers complete if sync
func (eh *EventHooks) Emit(ctx context.Context, event *Event) error {
	eh.mu.RLock()
	handlers := eh.handlers[event.Type]
	handlerCount := len(handlers)
	eh.mu.RUnlock()

	if handlerCount == 0 {
		eh.logger.Debug("no handlers for event", "event_type", event.Type, "plugin", event.PluginName)
		return nil
	}

	eh.logger.Debug("emitting event",
		"event_type", event.Type,
		"plugin", event.PluginName,
		"handler_count", handlerCount,
		"async", eh.async)

	if eh.async {
		return eh.emitAsync(ctx, event, handlers)
	}
	return eh.emitSync(ctx, event, handlers)
}

// emitSync runs handlers synchronously
func (eh *EventHooks) emitSync(ctx context.Context, event *Event, handlers []EventHandler) error {
	var errs []error

	for i, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			eh.logger.Error("event handler failed",
				"event_type", event.Type,
				"handler_index", i,
				"error", err)
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errors.NewInternal("event handlers failed").
			WithContext("event_type", event.Type).
			WithContext("failed_count", len(errs)).
			WithModule("plugin").
			WithOperation("EventHooks.emitSync")
	}
	return nil
}

// emitAsync runs handlers concurrently
func (eh *EventHooks) emitAsync(ctx context.Context, event *Event, handlers []EventHandler) error {
	var wg sync.WaitGroup
	errorChan := make(chan error, len(handlers))

	for i, handler := range handlers {
		wg.Add(1)
		go func(idx int, h EventHandler) {
			defer wg.Done()

			if err := h(ctx, event); err != nil {
				eh.logger.Error("async event handler failed",
					"event_type", event.Type,
					"handler_index", idx,
					"error", err)
				errorChan <- err
			}
		}(i, handler)
	}

	// Wait for all handlers in a goroutine
	go func() {
		wg.Wait()
		close(errorChan)
	}()

	// Collect errors
	errorCount := 0
	for range errorChan {
		errorCount++
	}

	if errorCount > 0 {
		return errors.NewInternal("async event handlers failed").
			WithContext("event_type", event.Type).
			WithContext("failed_count", errorCount).
			WithModule("plugin").
			WithOperation("EventHooks.emitAsync")
	}
	return nil
}

// EmitAndWait is like Emit but always waits for all handlers to complete
// Useful when you need to ensure handlers finish before proceeding
func (eh *EventHooks) EmitAndWait(ctx context.Context, event *Event) error {
	eh.mu.RLock()
	handlers := eh.handlers[event.Type]
	eh.mu.RUnlock()

	if len(handlers) == 0 {
		return nil
	}

	// Always use sync mode for EmitAndWait
	return eh.emitSync(ctx, event, handlers)
}

// Clear removes all handlers for a specific event type
func (eh *EventHooks) Clear(eventType EventType) {
	eh.mu.Lock()
	defer eh.mu.Unlock()

	count := len(eh.handlers[eventType])
	delete(eh.handlers, eventType)

	eh.logger.Debug("cleared event handlers",
		"event_type", eventType,
		"removed_count", count)
}

// ClearAll removes all handlers for all event types
func (eh *EventHooks) ClearAll() {
	eh.mu.Lock()
	defer eh.mu.Unlock()

	totalCount := 0
	for _, handlers := range eh.handlers {
		totalCount += len(handlers)
	}

	eh.handlers = make(map[EventType][]EventHandler)

	eh.logger.Debug("cleared all event handlers", "removed_count", totalCount)
}

// HandlerCount returns the number of handlers for a specific event type
func (eh *EventHooks) HandlerCount(eventType EventType) int {
	eh.mu.RLock()
	defer eh.mu.RUnlock()
	return len(eh.handlers[eventType])
}

// TotalHandlerCount returns the total number of registered handlers across all types
func (eh *EventHooks) TotalHandlerCount() int {
	eh.mu.RLock()
	defer eh.mu.RUnlock()

	total := 0
	for _, handlers := range eh.handlers {
		total += len(handlers)
	}
	return total
}

// NewEvent creates a new event with the given type and plugin name
func NewEvent(eventType EventType, pluginName string) *Event {
	return &Event{
		Type:       eventType,
		PluginName: pluginName,
		Timestamp:  time.Now(),
		Metadata:   make(map[string]interface{}),
	}
}

// WithData sets the event data and returns the event (builder pattern)
func (e *Event) WithData(data interface{}) *Event {
	e.Data = data
	return e
}

// WithError sets the event error and returns the event (builder pattern)
func (e *Event) WithError(err error) *Event {
	e.Error = err
	return e
}

// WithMetadata adds metadata and returns the event (builder pattern)
func (e *Event) WithMetadata(key string, value interface{}) *Event {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
	return e
}

// String returns a human-readable event description
func (e *Event) String() string {
	if e.Error != nil {
		return fmt.Sprintf("%s:%s (error: %v)", e.Type, e.PluginName, e.Error)
	}
	return fmt.Sprintf("%s:%s", e.Type, e.PluginName)
}

// IsLifecycleEvent returns true if this is a lifecycle event
func (e *Event) IsLifecycleEvent() bool {
	return e.Type == EventBeforeLoad ||
		e.Type == EventAfterLoad ||
		e.Type == EventBeforeInit ||
		e.Type == EventAfterInit ||
		e.Type == EventBeforeExecute ||
		e.Type == EventAfterExecute ||
		e.Type == EventBeforeShutdown ||
		e.Type == EventAfterShutdown ||
		e.Type == EventBeforeUnload ||
		e.Type == EventAfterUnload
}

// IsErrorEvent returns true if this is an error event
func (e *Event) IsErrorEvent() bool {
	return e.Type == EventError || e.Error != nil
}
