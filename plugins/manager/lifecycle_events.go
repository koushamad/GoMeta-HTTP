package manager

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// LifecycleEvent represents an event in the plugin lifecycle
type LifecycleEvent struct {
	Type      LifecycleEventType
	Plugin    string
	State     PluginState
	PrevState PluginState
	Timestamp time.Time
	Metadata  map[string]interface{}
	Error     error
}

// LifecycleEventType defines types of lifecycle events
type LifecycleEventType string

const (
	// EventBeforeInit fired before plugin initialization
	EventBeforeInit LifecycleEventType = "before_init"
	// EventAfterInit fired after successful initialization
	EventAfterInit LifecycleEventType = "after_init"
	// EventInitFailed fired when initialization fails
	EventInitFailed LifecycleEventType = "init_failed"

	// EventBeforeStart fired before plugin start
	EventBeforeStart LifecycleEventType = "before_start"
	// EventAfterStart fired after successful start
	EventAfterStart LifecycleEventType = "after_start"
	// EventStartFailed fired when start fails
	EventStartFailed LifecycleEventType = "start_failed"

	// EventBeforeStop fired before plugin stop
	EventBeforeStop LifecycleEventType = "before_stop"
	// EventAfterStop fired after successful stop
	EventAfterStop LifecycleEventType = "after_stop"
	// EventStopFailed fired when stop fails
	EventStopFailed LifecycleEventType = "stop_failed"

	// EventBeforeDestroy fired before plugin destruction
	EventBeforeDestroy LifecycleEventType = "before_destroy"
	// EventAfterDestroy fired after successful destruction
	EventAfterDestroy LifecycleEventType = "after_destroy"
	// EventDestroyFailed fired when destruction fails
	EventDestroyFailed LifecycleEventType = "destroy_failed"

	// EventHealthCheckPassed fired when health check passes
	EventHealthCheckPassed LifecycleEventType = "health_check_passed"
	// EventHealthCheckFailed fired when health check fails
	EventHealthCheckFailed LifecycleEventType = "health_check_failed"

	// EventStateTransition fired on any state transition
	EventStateTransition LifecycleEventType = "state_transition"

	// EventResourceAllocated fired when resources are allocated
	EventResourceAllocated LifecycleEventType = "resource_allocated"
	// EventResourceReleased fired when resources are released
	EventResourceReleased LifecycleEventType = "resource_released"

	// EventRecoveryStarted fired when recovery begins
	EventRecoveryStarted LifecycleEventType = "recovery_started"
	// EventRecoveryCompleted fired when recovery completes
	EventRecoveryCompleted LifecycleEventType = "recovery_completed"
	// EventRecoveryFailed fired when recovery fails
	EventRecoveryFailed LifecycleEventType = "recovery_failed"
)

// LifecycleEventHandler handles lifecycle events
type LifecycleEventHandler func(event LifecycleEvent)

// LifecycleEventBus manages lifecycle event distribution
type LifecycleEventBus struct {
	mu          sync.RWMutex
	handlers    map[LifecycleEventType][]LifecycleEventHandler
	allHandlers []LifecycleEventHandler
	asyncMode   bool
	buffer      chan LifecycleEvent
	workers     int
	wg          sync.WaitGroup
	ctx         chan struct{}
}

// NewLifecycleEventBus creates a new event bus
func NewLifecycleEventBus(asyncMode bool, bufferSize int, workers int) *LifecycleEventBus {
	bus := &LifecycleEventBus{
		handlers:    make(map[LifecycleEventType][]LifecycleEventHandler),
		allHandlers: make([]LifecycleEventHandler, 0),
		asyncMode:   asyncMode,
		workers:     workers,
		ctx:         make(chan struct{}),
	}

	if asyncMode {
		bus.buffer = make(chan LifecycleEvent, bufferSize)
		bus.startWorkers()
	}

	return bus
}

// Subscribe registers a handler for specific event types
func (bus *LifecycleEventBus) Subscribe(eventType LifecycleEventType, handler LifecycleEventHandler) {
	bus.mu.Lock()
	defer bus.mu.Unlock()

	if bus.handlers[eventType] == nil {
		bus.handlers[eventType] = make([]LifecycleEventHandler, 0)
	}
	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
}

// SubscribeAll registers a handler for all events
func (bus *LifecycleEventBus) SubscribeAll(handler LifecycleEventHandler) {
	bus.mu.Lock()
	defer bus.mu.Unlock()

	bus.allHandlers = append(bus.allHandlers, handler)
}

// Publish sends an event to all registered handlers
func (bus *LifecycleEventBus) Publish(event LifecycleEvent) {
	if bus.asyncMode {
		select {
		case <-bus.ctx:
			// Event bus is shut down, ignore event
			return
		default:
			select {
			case bus.buffer <- event:
				// Event queued successfully
			default:
				// Buffer full, log overflow event
				log.Printf("Warning: event buffer full, dropping event type=%s plugin=%s", event.Type, event.Plugin)
			}
		}
	} else {
		bus.processEvent(event)
	}
}

// processEvent handles event distribution to handlers
func (bus *LifecycleEventBus) processEvent(event LifecycleEvent) {
	bus.mu.RLock()
	defer bus.mu.RUnlock()

	// Call specific handlers
	if handlers, exists := bus.handlers[event.Type]; exists {
		for _, handler := range handlers {
			bus.callHandler(handler, event)
		}
	}

	// Call universal handlers
	for _, handler := range bus.allHandlers {
		bus.callHandler(handler, event)
	}
}

// callHandler safely calls an event handler
func (bus *LifecycleEventBus) callHandler(handler LifecycleEventHandler, event LifecycleEvent) {
	defer func() {
		if r := recover(); r != nil {
			// Log panic but don't crash
			fmt.Printf("Event handler panic: %v\n", r)
		}
	}()

	handler(event)
}

// startWorkers starts async event processing workers
func (bus *LifecycleEventBus) startWorkers() {
	for i := 0; i < bus.workers; i++ {
		bus.wg.Add(1)
		go bus.worker()
	}
}

// worker processes events from the buffer
func (bus *LifecycleEventBus) worker() {
	defer bus.wg.Done()

	for {
		select {
		case event := <-bus.buffer:
			bus.processEvent(event)
		case <-bus.ctx:
			// Drain remaining events
			for {
				select {
				case event := <-bus.buffer:
					bus.processEvent(event)
				default:
					return
				}
			}
		}
	}
}

// Shutdown stops the event bus
func (bus *LifecycleEventBus) Shutdown() {
	if bus.asyncMode {
		close(bus.ctx)
		bus.wg.Wait()
		close(bus.buffer)
	}
}

// GetStats returns event bus statistics
func (bus *LifecycleEventBus) GetStats() map[string]interface{} {
	bus.mu.RLock()
	defer bus.mu.RUnlock()

	stats := map[string]interface{}{
		"async_mode":     bus.asyncMode,
		"total_handlers": len(bus.allHandlers),
		"event_types":    len(bus.handlers),
		"workers":        bus.workers,
	}

	if bus.asyncMode {
		stats["buffer_size"] = cap(bus.buffer)
		stats["buffer_used"] = len(bus.buffer)
	}

	// Count handlers per event type
	handlerCounts := make(map[string]int)
	for eventType, handlers := range bus.handlers {
		handlerCounts[string(eventType)] = len(handlers)
	}
	stats["handlers_per_type"] = handlerCounts

	return stats
}

// LifecycleHookManager manages lifecycle hooks with validation
type LifecycleHookManager struct {
	mu                 sync.RWMutex
	beforeInitHooks    []LifecycleHook
	afterInitHooks     []LifecycleHook
	beforeStartHooks   []LifecycleHook
	afterStartHooks    []LifecycleHook
	beforeStopHooks    []LifecycleHook
	afterStopHooks     []LifecycleHook
	beforeDestroyHooks []LifecycleHook
	afterDestroyHooks  []LifecycleHook
	validationHooks    map[string]ValidationHook
}

// LifecycleHook is a function executed at lifecycle points
type LifecycleHook func(plugin string, metadata map[string]interface{}) error

// ValidationHook validates an operation before execution
type ValidationHook func(plugin string, operation string) error

// NewLifecycleHookManager creates a new hook manager
func NewLifecycleHookManager() *LifecycleHookManager {
	return &LifecycleHookManager{
		beforeInitHooks:    make([]LifecycleHook, 0),
		afterInitHooks:     make([]LifecycleHook, 0),
		beforeStartHooks:   make([]LifecycleHook, 0),
		afterStartHooks:    make([]LifecycleHook, 0),
		beforeStopHooks:    make([]LifecycleHook, 0),
		afterStopHooks:     make([]LifecycleHook, 0),
		beforeDestroyHooks: make([]LifecycleHook, 0),
		afterDestroyHooks:  make([]LifecycleHook, 0),
		validationHooks:    make(map[string]ValidationHook),
	}
}

// RegisterBeforeInit registers a before-init hook
func (hm *LifecycleHookManager) RegisterBeforeInit(hook LifecycleHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.beforeInitHooks = append(hm.beforeInitHooks, hook)
}

// RegisterAfterInit registers an after-init hook
func (hm *LifecycleHookManager) RegisterAfterInit(hook LifecycleHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.afterInitHooks = append(hm.afterInitHooks, hook)
}

// RegisterBeforeStart registers a before-start hook
func (hm *LifecycleHookManager) RegisterBeforeStart(hook LifecycleHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.beforeStartHooks = append(hm.beforeStartHooks, hook)
}

// RegisterAfterStart registers an after-start hook
func (hm *LifecycleHookManager) RegisterAfterStart(hook LifecycleHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.afterStartHooks = append(hm.afterStartHooks, hook)
}

// RegisterBeforeStop registers a before-stop hook
func (hm *LifecycleHookManager) RegisterBeforeStop(hook LifecycleHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.beforeStopHooks = append(hm.beforeStopHooks, hook)
}

// RegisterAfterStop registers an after-stop hook
func (hm *LifecycleHookManager) RegisterAfterStop(hook LifecycleHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.afterStopHooks = append(hm.afterStopHooks, hook)
}

// RegisterBeforeDestroy registers a before-destroy hook
func (hm *LifecycleHookManager) RegisterBeforeDestroy(hook LifecycleHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.beforeDestroyHooks = append(hm.beforeDestroyHooks, hook)
}

// RegisterAfterDestroy registers an after-destroy hook
func (hm *LifecycleHookManager) RegisterAfterDestroy(hook LifecycleHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.afterDestroyHooks = append(hm.afterDestroyHooks, hook)
}

// RegisterValidation registers a validation hook
func (hm *LifecycleHookManager) RegisterValidation(operation string, hook ValidationHook) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.validationHooks[operation] = hook
}

// ExecuteBeforeInit executes before-init hooks
func (hm *LifecycleHookManager) ExecuteBeforeInit(plugin string, metadata map[string]interface{}) error {
	return hm.executeHooks(hm.beforeInitHooks, plugin, metadata)
}

// ExecuteAfterInit executes after-init hooks
func (hm *LifecycleHookManager) ExecuteAfterInit(plugin string, metadata map[string]interface{}) error {
	return hm.executeHooks(hm.afterInitHooks, plugin, metadata)
}

// ExecuteBeforeStart executes before-start hooks
func (hm *LifecycleHookManager) ExecuteBeforeStart(plugin string, metadata map[string]interface{}) error {
	return hm.executeHooks(hm.beforeStartHooks, plugin, metadata)
}

// ExecuteAfterStart executes after-start hooks
func (hm *LifecycleHookManager) ExecuteAfterStart(plugin string, metadata map[string]interface{}) error {
	return hm.executeHooks(hm.afterStartHooks, plugin, metadata)
}

// ExecuteBeforeStop executes before-stop hooks
func (hm *LifecycleHookManager) ExecuteBeforeStop(plugin string, metadata map[string]interface{}) error {
	return hm.executeHooks(hm.beforeStopHooks, plugin, metadata)
}

// ExecuteAfterStop executes after-stop hooks
func (hm *LifecycleHookManager) ExecuteAfterStop(plugin string, metadata map[string]interface{}) error {
	return hm.executeHooks(hm.afterStopHooks, plugin, metadata)
}

// ExecuteBeforeDestroy executes before-destroy hooks
func (hm *LifecycleHookManager) ExecuteBeforeDestroy(plugin string, metadata map[string]interface{}) error {
	return hm.executeHooks(hm.beforeDestroyHooks, plugin, metadata)
}

// ExecuteAfterDestroy executes after-destroy hooks
func (hm *LifecycleHookManager) ExecuteAfterDestroy(plugin string, metadata map[string]interface{}) error {
	return hm.executeHooks(hm.afterDestroyHooks, plugin, metadata)
}

// Validate executes validation hooks for an operation
func (hm *LifecycleHookManager) Validate(plugin string, operation string) error {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	if hook, exists := hm.validationHooks[operation]; exists {
		if err := hook(plugin, operation); err != nil {
			return fmt.Errorf("validation failed for %s: %w", operation, err)
		}
	}

	return nil
}

// executeHooks runs a set of hooks in order
func (hm *LifecycleHookManager) executeHooks(hooks []LifecycleHook, plugin string, metadata map[string]interface{}) error {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	for i, hook := range hooks {
		if err := hook(plugin, metadata); err != nil {
			return fmt.Errorf("hook %d failed: %w", i, err)
		}
	}

	return nil
}

// GetStats returns hook manager statistics
func (hm *LifecycleHookManager) GetStats() map[string]interface{} {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	return map[string]interface{}{
		"before_init_hooks":    len(hm.beforeInitHooks),
		"after_init_hooks":     len(hm.afterInitHooks),
		"before_start_hooks":   len(hm.beforeStartHooks),
		"after_start_hooks":    len(hm.afterStartHooks),
		"before_stop_hooks":    len(hm.beforeStopHooks),
		"after_stop_hooks":     len(hm.afterStopHooks),
		"before_destroy_hooks": len(hm.beforeDestroyHooks),
		"after_destroy_hooks":  len(hm.afterDestroyHooks),
		"validation_hooks":     len(hm.validationHooks),
	}
}
