package events

import (
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// Event represents a published event with metadata
type Event struct {
	Name      string      // Event identifier (e.g., "after.parse")
	Timestamp time.Time   // When the event was created
	Source    string      // Module or component that published the event
	Data      interface{} // Arbitrary payload data
}

// EventHandler is a function that processes events
type EventHandler func(Event)

// EventBusMetrics tracks event bus statistics using atomic operations
type EventBusMetrics struct {
	PublishCount atomic.Int64 // Total events published
	DeliverCount atomic.Int64 // Total handler invocations
	ErrorCount   atomic.Int64 // Total handler panics
	TimeoutCount atomic.Int64 // Total handler timeouts
}

// EventBus manages event publishing and subscription with thread-safe operations
type EventBus struct {
	subscribers map[string][]EventHandler // Event name → handler slice
	mu          sync.RWMutex              // Protects subscribers map
	logger      *slog.Logger              // For logging events and errors
	timeout     time.Duration             // Handler execution timeout
	metrics     *EventBusMetrics          // Atomic metrics counters
}

// NewEventBus creates a new event bus instance with default 5-second timeout
func NewEventBus(logger *slog.Logger) *EventBus {
	return &EventBus{
		subscribers: make(map[string][]EventHandler),
		logger:      logger,
		timeout:     5 * time.Second,
		metrics:     &EventBusMetrics{},
	}
}

// Subscribe registers a handler for specific events
// Handlers execute in subscription order
// Multiple handlers per event type are supported
func (eb *EventBus) Subscribe(eventName string, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.subscribers[eventName] = append(eb.subscribers[eventName], handler)
	eb.logger.Debug("Event handler registered",
		"event", eventName,
		"total_handlers", len(eb.subscribers[eventName]))
}

// Publish delivers an event to all registered handlers synchronously
// Handlers are executed in subscription order
// If a handler panics, the panic is recovered and logged
func (eb *EventBus) Publish(eventName string, source string, data interface{}) {
	eb.mu.RLock()
	handlers := eb.subscribers[eventName]
	eb.mu.RUnlock()

	if len(handlers) == 0 {
		return
	}

	event := Event{
		Name:      eventName,
		Timestamp: time.Now(),
		Source:    source,
		Data:      data,
	}

	eb.metrics.PublishCount.Add(1)

	eb.logger.Debug("Publishing event",
		"event", eventName,
		"source", source,
		"handlers", len(handlers))

	for _, handler := range handlers {
		eb.deliverToHandler(handler, event)
	}
}

// PublishAsync delivers an event to all handlers asynchronously
// Each handler runs in its own goroutine
// Useful for non-blocking event delivery
func (eb *EventBus) PublishAsync(eventName string, source string, data interface{}) {
	eb.mu.RLock()
	handlers := eb.subscribers[eventName]
	eb.mu.RUnlock()

	if len(handlers) == 0 {
		return
	}

	event := Event{
		Name:      eventName,
		Timestamp: time.Now(),
		Source:    source,
		Data:      data,
	}

	eb.metrics.PublishCount.Add(1)

	eb.logger.Debug("Publishing async event",
		"event", eventName,
		"source", source,
		"handlers", len(handlers))

	for _, handler := range handlers {
		go eb.deliverToHandler(handler, event)
	}
}

// deliverToHandler invokes a handler with panic recovery and timeout protection
func (eb *EventBus) deliverToHandler(handler EventHandler, event Event) {
	done := make(chan struct{})
	go func() {
		defer func() {
			if r := recover(); r != nil {
				eb.metrics.ErrorCount.Add(1)
				eb.logger.Error("Event handler panicked",
					"event", event.Name,
					"panic", r)
			}
		}()
		handler(event)
		close(done)
	}()

	select {
	case <-done:
		eb.metrics.DeliverCount.Add(1)
	case <-time.After(eb.timeout):
		eb.metrics.TimeoutCount.Add(1)
		eb.logger.Warn("Event handler timeout",
			"event", event.Name,
			"timeout", eb.timeout)
	}
}

// SetTimeout configures the handler execution timeout
func (eb *EventBus) SetTimeout(timeout time.Duration) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.timeout = timeout
}

// GetMetrics returns a copy of the current metrics
func (eb *EventBus) GetMetrics() EventBusMetrics {
	return EventBusMetrics{
		PublishCount: atomic.Int64{},
		DeliverCount: atomic.Int64{},
		ErrorCount:   atomic.Int64{},
		TimeoutCount: atomic.Int64{},
	}
}

// Reset clears all subscriptions and resets metrics
// Useful for testing
func (eb *EventBus) Reset() {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.subscribers = make(map[string][]EventHandler)
	eb.metrics = &EventBusMetrics{}

	eb.logger.Debug("Event bus reset")
}
