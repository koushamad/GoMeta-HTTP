package events

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Dispatcher manages event routing and hook execution
type Dispatcher struct {
	registry  *HookRegistry
	executor  *HookExecutor
	queue     chan dispatchTask
	workers   int
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	stats     *DispatcherStats
	filters   []EventFilter
	mu        sync.RWMutex
	closeOnce sync.Once // Ensures queue is closed only once
}

// dispatchTask represents a task to dispatch
type dispatchTask struct {
	event  Event
	async  bool
	result chan error
}

// DispatcherStats tracks dispatcher statistics
type DispatcherStats struct {
	EventsReceived   atomic.Int64
	EventsDispatched atomic.Int64
	EventsFiltered   atomic.Int64
	HooksInvoked     atomic.Int64
	HooksFailed      atomic.Int64
	QueueDepth       atomic.Int32
	WorkersActive    atomic.Int32
}

// DispatcherConfig configures the dispatcher
type DispatcherConfig struct {
	QueueSize  int
	Workers    int
	MaxRetries int
	RetryDelay time.Duration
}

// DefaultDispatcherConfig returns default configuration
func DefaultDispatcherConfig() *DispatcherConfig {
	return &DispatcherConfig{
		QueueSize:  1000,
		Workers:    10,
		MaxRetries: 3,
		RetryDelay: 100 * time.Millisecond,
	}
}

// NewDispatcher creates a new event dispatcher
func NewDispatcher(registry *HookRegistry, config *DispatcherConfig) *Dispatcher {
	if config == nil {
		config = DefaultDispatcherConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Dispatcher{
		registry: registry,
		executor: NewHookExecutor(registry),
		queue:    make(chan dispatchTask, config.QueueSize),
		workers:  config.Workers,
		ctx:      ctx,
		cancel:   cancel,
		stats:    &DispatcherStats{},
		filters:  make([]EventFilter, 0),
	}
}

// Start starts the dispatcher workers
func (d *Dispatcher) Start() error {
	for i := 0; i < d.workers; i++ {
		d.wg.Add(1)
		go d.worker(i)
	}
	return nil
}

// Stop stops the dispatcher
func (d *Dispatcher) Stop() error {
	// Cancel context to signal workers to stop
	d.cancel()

	// Wait for workers to finish processing
	d.wg.Wait()

	// Don't close the queue channel - it can cause races with concurrent sends.
	// Workers exit via context cancellation, so closing is unnecessary.
	// The channel will be garbage collected when the Dispatcher is.

	return nil
}

// Dispatch dispatches an event to all matching hooks
func (d *Dispatcher) Dispatch(ctx context.Context, event Event) error {
	return d.dispatchEvent(ctx, event, false)
}

// DispatchAsync dispatches an event asynchronously
func (d *Dispatcher) DispatchAsync(ctx context.Context, event Event) <-chan error {
	result := make(chan error, 1)
	go func() {
		result <- d.dispatchEvent(ctx, event, true)
		close(result)
	}()
	return result
}

// DispatchBatch dispatches multiple events
func (d *Dispatcher) DispatchBatch(ctx context.Context, events []Event) []error {
	results := make([]error, len(events))
	var wg sync.WaitGroup

	for i, event := range events {
		wg.Add(1)
		go func(idx int, evt Event) {
			defer wg.Done()
			results[idx] = d.dispatchEvent(ctx, evt, false)
		}(i, event)
	}

	wg.Wait()
	return results
}

// AddFilter adds a global event filter
func (d *Dispatcher) AddFilter(filter EventFilter) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.filters = append(d.filters, filter)
}

// RemoveFilter removes a global event filter
func (d *Dispatcher) RemoveFilter(filter EventFilter) {
	d.mu.Lock()
	defer d.mu.Unlock()

	newFilters := make([]EventFilter, 0, len(d.filters))
	for _, f := range d.filters {
		if f != filter {
			newFilters = append(newFilters, f)
		}
	}
	d.filters = newFilters
}

// dispatchEvent handles event dispatching
func (d *Dispatcher) dispatchEvent(ctx context.Context, event Event, async bool) error {
	d.stats.EventsReceived.Add(1)

	// Apply global filters
	if !d.applyFilters(event) {
		d.stats.EventsFiltered.Add(1)
		return nil
	}

	// Get matching hooks
	hooks := d.registry.GetHooksForEvent(event.GetName())
	if len(hooks) == 0 {
		return nil
	}

	// Update queue depth
	d.stats.QueueDepth.Store(int32(len(d.queue)))

	if async {
		// Queue for async processing
		task := dispatchTask{
			event:  event,
			async:  true,
			result: nil,
		}

		select {
		case <-d.ctx.Done():
			// Dispatcher is shutting down
			return fmt.Errorf("dispatcher shutting down")
		case <-ctx.Done():
			return ctx.Err()
		case d.queue <- task:
			d.stats.EventsDispatched.Add(1)
			return nil
		default:
			return fmt.Errorf("dispatcher queue full")
		}
	}

	// Synchronous processing
	return d.executeHooks(ctx, event, hooks)
}

// applyFilters applies global filters to an event
func (d *Dispatcher) applyFilters(event Event) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()

	for _, filter := range d.filters {
		if !filter.Match(event) {
			return false
		}
		event = filter.Transform(event)
	}
	return true
}

// executeHooks executes hooks for an event
func (d *Dispatcher) executeHooks(ctx context.Context, event Event, hooks []*HookRegistration) error {
	var firstError error
	successCount := 0
	failureCount := 0

	// Group hooks by priority for parallel execution
	priorityGroups := d.groupByPriority(hooks)

	for _, group := range priorityGroups {
		// Execute hooks with same priority in parallel
		var wg sync.WaitGroup
		var mu sync.Mutex

		for _, hook := range group {
			// Apply hook-specific filter
			if hook.Filter != nil && !hook.Filter.Match(event) {
				continue
			}

			d.stats.HooksInvoked.Add(1)

			if hook.Async {
				// Fire and forget for async hooks
				go func(h *HookRegistration) {
					if err := d.executor.ExecuteHook(ctx, h, event); err != nil {
						d.stats.HooksFailed.Add(1)
					}
				}(hook)
				successCount++
			} else {
				// Synchronous execution
				wg.Add(1)
				go func(h *HookRegistration) {
					defer wg.Done()

					err := d.executor.ExecuteHook(ctx, h, event)

					mu.Lock()
					defer mu.Unlock()

					if err != nil {
						failureCount++
						d.stats.HooksFailed.Add(1)
						if firstError == nil {
							firstError = err
						}
					} else {
						successCount++
					}
				}(hook)
			}
		}

		// Wait for synchronous hooks in this priority group
		wg.Wait()

		// Stop if critical failure (optional: could be configurable)
		if failureCount > 0 && firstError != nil {
			// Continue to next priority group even with errors
			// This allows lower priority hooks to still run
		}
	}

	d.stats.EventsDispatched.Add(1)

	if failureCount > 0 {
		return fmt.Errorf("%d hooks failed, first error: %w", failureCount, firstError)
	}

	return nil
}

// groupByPriority groups hooks by priority level
func (d *Dispatcher) groupByPriority(hooks []*HookRegistration) [][]*HookRegistration {
	if len(hooks) == 0 {
		return nil
	}

	var groups [][]*HookRegistration
	var currentGroup []*HookRegistration
	var currentPriority EventPriority = -1

	for _, hook := range hooks {
		if currentPriority == -1 || hook.Priority == currentPriority {
			currentGroup = append(currentGroup, hook)
			currentPriority = hook.Priority
		} else {
			groups = append(groups, currentGroup)
			currentGroup = []*HookRegistration{hook}
			currentPriority = hook.Priority
		}
	}

	if len(currentGroup) > 0 {
		groups = append(groups, currentGroup)
	}

	return groups
}

// worker processes dispatch tasks
func (d *Dispatcher) worker(id int) {
	defer d.wg.Done()

	for {
		select {
		case <-d.ctx.Done():
			// Context cancelled, exit immediately
			return

		case task, ok := <-d.queue:
			if !ok {
				// Queue closed, worker should exit
				return
			}

			d.stats.WorkersActive.Add(1)
			d.processTask(task)
			d.stats.WorkersActive.Add(-1)
		}
	}
}

// processTask processes a single dispatch task
func (d *Dispatcher) processTask(task dispatchTask) {
	// Get matching hooks
	hooks := d.registry.GetHooksForEvent(task.event.GetName())
	if len(hooks) == 0 {
		if task.result != nil {
			task.result <- nil
		}
		return
	}

	// Execute hooks
	err := d.executeHooks(context.Background(), task.event, hooks)

	if task.result != nil {
		task.result <- err
	}
}

// GetStats returns dispatcher statistics
func (d *Dispatcher) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"events_received":   d.stats.EventsReceived.Load(),
		"events_dispatched": d.stats.EventsDispatched.Load(),
		"events_filtered":   d.stats.EventsFiltered.Load(),
		"hooks_invoked":     d.stats.HooksInvoked.Load(),
		"hooks_failed":      d.stats.HooksFailed.Load(),
		"queue_depth":       d.stats.QueueDepth.Load(),
		"workers_active":    d.stats.WorkersActive.Load(),
		"workers_total":     d.workers,
		"filters_count":     len(d.filters),
	}
}

// DeadLetterQueue stores failed events for later processing
type DeadLetterQueue struct {
	mu      sync.RWMutex
	events  []DeadLetterEvent
	maxSize int
}

// DeadLetterEvent represents a failed event
type DeadLetterEvent struct {
	Event      Event
	Error      error
	Timestamp  time.Time
	RetryCount int
	LastRetry  time.Time
}

// NewDeadLetterQueue creates a new dead letter queue
func NewDeadLetterQueue(maxSize int) *DeadLetterQueue {
	return &DeadLetterQueue{
		events:  make([]DeadLetterEvent, 0),
		maxSize: maxSize,
	}
}

// Add adds a failed event to the queue
func (dlq *DeadLetterQueue) Add(event Event, err error, retryCount int) {
	dlq.mu.Lock()
	defer dlq.mu.Unlock()

	// Remove oldest if at max size
	if len(dlq.events) >= dlq.maxSize {
		dlq.events = dlq.events[1:]
	}

	dlq.events = append(dlq.events, DeadLetterEvent{
		Event:      event,
		Error:      err,
		Timestamp:  time.Now(),
		RetryCount: retryCount,
		LastRetry:  time.Now(),
	})
}

// GetAll returns all events in the dead letter queue
func (dlq *DeadLetterQueue) GetAll() []DeadLetterEvent {
	dlq.mu.RLock()
	defer dlq.mu.RUnlock()

	result := make([]DeadLetterEvent, len(dlq.events))
	copy(result, dlq.events)
	return result
}

// Clear clears the dead letter queue
func (dlq *DeadLetterQueue) Clear() {
	dlq.mu.Lock()
	defer dlq.mu.Unlock()
	dlq.events = make([]DeadLetterEvent, 0)
}

// Size returns the number of events in the queue
func (dlq *DeadLetterQueue) Size() int {
	dlq.mu.RLock()
	defer dlq.mu.RUnlock()
	return len(dlq.events)
}
