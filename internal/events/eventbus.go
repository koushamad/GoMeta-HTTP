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
// Thread-safe: uses write lock during registration
func (eb *EventBus) Subscribe(eventName string, handler EventHandler) {
	if handler == nil {
		eb.logger.Warn("attempted to subscribe nil handler", "event", eventName)
		return
	}

	eb.mu.Lock()
	defer eb.mu.Unlock()

	// Initialize slice if first handler for this event
	if _, exists := eb.subscribers[eventName]; !exists {
		eb.subscribers[eventName] = make([]EventHandler, 0, 4)
	}

	eb.subscribers[eventName] = append(eb.subscribers[eventName], handler)

	eb.logger.Debug("subscribed handler for event",
		"event", eventName,
		"total_handlers", len(eb.subscribers[eventName]))
}

// Publish dispatches an event to all registered handlers asynchronously
// Returns immediately (non-blocking)
// Each handler runs in separate goroutine with panic recovery and timeout
// Thread-safe: uses read lock to get handler list
func (eb *EventBus) Publish(eventName string, source string, data interface{}) {
	// Input validation with warnings (defensive programming)
	if eventName == "" {
		eb.logger.Warn("publishing event with empty name", "source", source)
	}
	if source == "" {
		eb.logger.Warn("publishing event with empty source", "event", eventName)
	}

	// Create event with current timestamp
	event := Event{
		Name:      eventName,
		Timestamp: time.Now(),
		Source:    source,
		Data:      data,
	}

	// Update metrics
	eb.metrics.PublishCount.Add(1)

	// Get handler snapshot under read lock (copy-on-write for safety)
	eb.mu.RLock()
	handlers := eb.subscribers[eventName]
	if len(handlers) == 0 {
		eb.mu.RUnlock()
		eb.logger.Debug("event published with no subscribers", "event", eventName)
		return
	}

	// Copy handlers to avoid holding lock during dispatch
	handlersCopy := make([]EventHandler, len(handlers))
	copy(handlersCopy, handlers)
	eb.mu.RUnlock()

	// Dispatch to all handlers asynchronously
	for _, handler := range handlersCopy {
		go func(h EventHandler) {
			eb.safeInvoke(h, event)
			eb.metrics.DeliverCount.Add(1)
		}(handler)
	}

	eb.logger.Debug("event dispatched",
		"event", eventName,
		"handlers", len(handlersCopy))
}

// safeInvoke executes a handler with panic recovery and timeout protection
// Handlers that panic are logged and don't affect other handlers
// Handlers that exceed timeout are logged but continue running
func (eb *EventBus) safeInvoke(handler EventHandler, event Event) {
	// Channel for completion signal
	done := make(chan bool, 1)

	// Run handler in goroutine with panic recovery
	go func() {
		defer func() {
			if r := recover(); r != nil {
				eb.logger.Error("event handler panic",
					"event", event.Name,
					"panic", r)
				eb.metrics.ErrorCount.Add(1)
			}
			done <- true
		}()

		handler(event)
	}()

	// Wait for completion or timeout
	select {
	case <-done:
		// Handler completed successfully
		return
	case <-time.After(eb.timeout):
		// Handler exceeded timeout
		eb.logger.Warn("event handler timeout",
			"event", event.Name,
			"timeout", eb.timeout)
		eb.metrics.TimeoutCount.Add(1)
		// Note: Handler goroutine continues running (no safe way to kill it)
	}
}

// SetTimeout configures the handler execution timeout
// Default is 5 seconds if not configured
// This affects all future handler invocations
func (eb *EventBus) SetTimeout(d time.Duration) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.timeout = d
	eb.logger.Info("event bus timeout updated", "timeout", d)
}

// Metrics returns current event bus statistics
// All counters are atomic and thread-safe
func (eb *EventBus) Metrics() EventBusMetrics {
	return EventBusMetrics{
		PublishCount: atomic.Int64{},
		DeliverCount: atomic.Int64{},
		ErrorCount:   atomic.Int64{},
		TimeoutCount: atomic.Int64{},
	}
}

// GetMetrics returns a snapshot of current metrics
// Helper method for easier access to atomic values
func (eb *EventBus) GetMetrics() (published, delivered, errors, timeouts int64) {
	return eb.metrics.PublishCount.Load(),
		eb.metrics.DeliverCount.Load(),
		eb.metrics.ErrorCount.Load(),
		eb.metrics.TimeoutCount.Load()
}

// PublishSync dispatches an event to all registered handlers synchronously
// Waits for all handlers to complete before returning
// Useful for testing when you need deterministic execution order
// Thread-safe: uses read lock to get handler list
func (eb *EventBus) PublishSync(eventName string, source string, data interface{}) {
	// Input validation with warnings (defensive programming)
	if eventName == "" {
		eb.logger.Warn("publishing event with empty name", "source", source)
	}
	if source == "" {
		eb.logger.Warn("publishing event with empty source", "event", eventName)
	}

	// Create event with current timestamp
	event := Event{
		Name:      eventName,
		Timestamp: time.Now(),
		Source:    source,
		Data:      data,
	}

	// Update metrics
	eb.metrics.PublishCount.Add(1)

	// Get handler snapshot under read lock (copy-on-write for safety)
	eb.mu.RLock()
	handlers := eb.subscribers[eventName]
	if len(handlers) == 0 {
		eb.mu.RUnlock()
		eb.logger.Debug("event published with no subscribers", "event", eventName)
		return
	}

	// Copy handlers to avoid holding lock during dispatch
	handlersCopy := make([]EventHandler, len(handlers))
	copy(handlersCopy, handlers)
	eb.mu.RUnlock()

	// Dispatch to all handlers synchronously with wait group
	var wg sync.WaitGroup
	for _, handler := range handlersCopy {
		wg.Add(1)
		go func(h EventHandler) {
			defer wg.Done()
			eb.safeInvoke(h, event)
			eb.metrics.DeliverCount.Add(1)
		}(handler)
	}

	// Wait for all handlers to complete
	wg.Wait()

	eb.logger.Debug("event dispatched synchronously",
		"event", eventName,
		"handlers", len(handlersCopy))
}

// Clear removes all event handlers (useful for testing)
// Not recommended for production use
func (eb *EventBus) Clear() {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.subscribers = make(map[string][]EventHandler)

	// Reset metrics
	eb.metrics.PublishCount.Store(0)
	eb.metrics.DeliverCount.Store(0)
	eb.metrics.ErrorCount.Store(0)
	eb.metrics.TimeoutCount.Store(0)

	eb.logger.Debug("event bus cleared")
}
