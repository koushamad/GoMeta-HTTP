package events

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"log/slog"
)

// Manager is the central event management system
type Manager struct {
	registry       *HookRegistry
	dispatcher     *Dispatcher
	subscriptions  map[string]*subscription
	deadLetter     *DeadLetterQueue
	logger         *slog.Logger
	stats          *ManagerStats
	mu             sync.RWMutex
	started        atomic.Bool
	ctx            context.Context
	cancel         context.CancelFunc
}

// subscription represents an event subscription
type subscription struct {
	id       string
	pattern  string
	priority EventPriority
	filter   EventFilter
	handler  EventHandler
	active   atomic.Bool
}

// ManagerStats tracks manager statistics
type ManagerStats struct {
	StartTime        time.Time
	TotalPublished   atomic.Int64
	TotalSubscribed  atomic.Int64
	ActiveSubscriptions atomic.Int32
	TotalErrors      atomic.Int64
	EventRate        *RateCalculator
}

// ManagerConfig configures the event manager
type ManagerConfig struct {
	QueueSize        int
	Workers          int
	DeadLetterSize   int
	Logger           *slog.Logger
}

// DefaultManagerConfig returns default configuration
func DefaultManagerConfig() *ManagerConfig {
	return &ManagerConfig{
		QueueSize:      1000,
		Workers:        10,
		DeadLetterSize: 100,
		Logger:         slog.Default(),
	}
}

// NewManager creates a new event manager
func NewManager(config *ManagerConfig) *Manager {
	if config == nil {
		config = DefaultManagerConfig()
	}

	registry := NewHookRegistry()
	dispatcher := NewDispatcher(registry, &DispatcherConfig{
		QueueSize: config.QueueSize,
		Workers:   config.Workers,
	})

	ctx, cancel := context.WithCancel(context.Background())

	return &Manager{
		registry:      registry,
		dispatcher:    dispatcher,
		subscriptions: make(map[string]*subscription),
		deadLetter:    NewDeadLetterQueue(config.DeadLetterSize),
		logger:        config.Logger,
		stats: &ManagerStats{
			StartTime: time.Now(),
			EventRate: NewRateCalculator(60), // 1-minute window
		},
		ctx:    ctx,
		cancel: cancel,
	}
}

// Start starts the event manager
func (m *Manager) Start(ctx context.Context) error {
	if m.started.Load() {
		return fmt.Errorf("manager already started")
	}

	// Start dispatcher
	if err := m.dispatcher.Start(); err != nil {
		return fmt.Errorf("failed to start dispatcher: %w", err)
	}

	m.started.Store(true)
	m.logger.Info("Event manager started",
		"queue_size", m.dispatcher.queue,
		"workers", m.dispatcher.workers)

	// Start metrics collection
	go m.collectMetrics()

	return nil
}

// Stop stops the event manager
func (m *Manager) Stop() error {
	if !m.started.Load() {
		return fmt.Errorf("manager not started")
	}

	m.logger.Info("Stopping event manager")

	// Cancel context
	m.cancel()

	// Stop dispatcher
	if err := m.dispatcher.Stop(); err != nil {
		m.logger.Error("Failed to stop dispatcher", "error", err)
	}

	// Deactivate all subscriptions
	m.mu.Lock()
	for _, sub := range m.subscriptions {
		sub.active.Store(false)
	}
	m.mu.Unlock()

	m.started.Store(false)
	m.logger.Info("Event manager stopped")

	return nil
}

// Publish publishes an event synchronously
func (m *Manager) Publish(ctx context.Context, event Event) error {
	if !m.started.Load() {
		return fmt.Errorf("manager not started")
	}

	// Generate ID if not present
	if event.GetID() == "" {
		if base, ok := event.(*BaseEvent); ok {
			base.ID = uuid.New().String()
		}
	}

	// Update stats
	m.stats.TotalPublished.Add(1)
	m.stats.EventRate.Record(1)

	// Dispatch event
	err := m.dispatcher.Dispatch(ctx, event)
	if err != nil {
		m.stats.TotalErrors.Add(1)
		m.deadLetter.Add(event, err, 0)
		return fmt.Errorf("failed to dispatch event: %w", err)
	}

	return nil
}

// PublishAsync publishes an event asynchronously
func (m *Manager) PublishAsync(ctx context.Context, event Event) <-chan error {
	result := make(chan error, 1)

	if !m.started.Load() {
		result <- fmt.Errorf("manager not started")
		close(result)
		return result
	}

	// Generate ID if not present
	if event.GetID() == "" {
		if base, ok := event.(*BaseEvent); ok {
			base.ID = uuid.New().String()
		}
	}

	// Update stats
	m.stats.TotalPublished.Add(1)
	m.stats.EventRate.Record(1)

	// Dispatch event asynchronously
	go func() {
		errChan := m.dispatcher.DispatchAsync(ctx, event)
		err := <-errChan
		if err != nil {
			m.stats.TotalErrors.Add(1)
			m.deadLetter.Add(event, err, 0)
		}
		result <- err
		close(result)
	}()

	return result
}

// PublishBatch publishes multiple events
func (m *Manager) PublishBatch(ctx context.Context, events []Event) error {
	if !m.started.Load() {
		return fmt.Errorf("manager not started")
	}

	// Generate IDs for events without them
	for _, event := range events {
		if event.GetID() == "" {
			if base, ok := event.(*BaseEvent); ok {
				base.ID = uuid.New().String()
			}
		}
	}

	// Update stats
	m.stats.TotalPublished.Add(int64(len(events)))
	m.stats.EventRate.Record(len(events))

	// Dispatch batch
	errors := m.dispatcher.DispatchBatch(ctx, events)

	// Check for errors
	var firstError error
	errorCount := 0
	for i, err := range errors {
		if err != nil {
			errorCount++
			if firstError == nil {
				firstError = err
			}
			m.deadLetter.Add(events[i], err, 0)
		}
	}

	if errorCount > 0 {
		m.stats.TotalErrors.Add(int64(errorCount))
		return fmt.Errorf("%d/%d events failed, first error: %w",
			errorCount, len(events), firstError)
	}

	return nil
}

// Subscribe creates a subscription with default priority
func (m *Manager) Subscribe(pattern string, handler EventHandler) (Subscription, error) {
	return m.SubscribeWithPriority(pattern, PriorityDefault, handler)
}

// SubscribeWithPriority creates a prioritized subscription
func (m *Manager) SubscribeWithPriority(pattern string, priority EventPriority, handler EventHandler) (Subscription, error) {
	if !m.started.Load() {
		return nil, fmt.Errorf("manager not started")
	}

	// Create subscription
	sub := &subscription{
		id:       uuid.New().String(),
		pattern:  pattern,
		priority: priority,
		handler:  handler,
	}
	sub.active.Store(true)

	// Register hook
	registration := &HookRegistration{
		ID:           sub.id,
		PluginName:   "subscription-" + sub.id[:8],
		EventPattern: pattern,
		Priority:     priority,
		Handler:      handler,
		Created:      time.Now(),
	}

	if err := m.registry.Register(registration); err != nil {
		return nil, fmt.Errorf("failed to register hook: %w", err)
	}

	// Store subscription
	m.mu.Lock()
	m.subscriptions[sub.id] = sub
	m.mu.Unlock()

	// Update stats
	m.stats.TotalSubscribed.Add(1)
	m.stats.ActiveSubscriptions.Add(1)

	m.logger.Debug("Created subscription",
		"id", sub.id,
		"pattern", pattern,
		"priority", priority)

	return sub, nil
}

// SubscribeFiltered creates a filtered subscription
func (m *Manager) SubscribeFiltered(pattern string, filter EventFilter, handler EventHandler) (Subscription, error) {
	if !m.started.Load() {
		return nil, fmt.Errorf("manager not started")
	}

	// Create filtered handler
	filteredHandler := func(ctx context.Context, event Event) error {
		if filter.Match(event) {
			event = filter.Transform(event)
			return handler(ctx, event)
		}
		return nil
	}

	// Create subscription with filtered handler
	sub := &subscription{
		id:       uuid.New().String(),
		pattern:  pattern,
		priority: PriorityDefault,
		filter:   filter,
		handler:  filteredHandler,
	}
	sub.active.Store(true)

	// Register hook
	registration := &HookRegistration{
		ID:           sub.id,
		PluginName:   "subscription-" + sub.id[:8],
		EventPattern: pattern,
		Priority:     PriorityDefault,
		Handler:      filteredHandler,
		Filter:       filter,
		Created:      time.Now(),
	}

	if err := m.registry.Register(registration); err != nil {
		return nil, fmt.Errorf("failed to register hook: %w", err)
	}

	// Store subscription
	m.mu.Lock()
	m.subscriptions[sub.id] = sub
	m.mu.Unlock()

	// Update stats
	m.stats.TotalSubscribed.Add(1)
	m.stats.ActiveSubscriptions.Add(1)

	m.logger.Debug("Created filtered subscription",
		"id", sub.id,
		"pattern", pattern,
		"filter", filter.String())

	return sub, nil
}

// Unsubscribe cancels a subscription
func (m *Manager) Unsubscribe(sub Subscription) error {
	if !m.started.Load() {
		return fmt.Errorf("manager not started")
	}

	// Unregister hook
	if err := m.registry.Unregister(sub.ID()); err != nil {
		return fmt.Errorf("failed to unregister hook: %w", err)
	}

	// Remove subscription
	m.mu.Lock()
	if s, exists := m.subscriptions[sub.ID()]; exists {
		s.active.Store(false)
		delete(m.subscriptions, sub.ID())
		m.stats.ActiveSubscriptions.Add(-1)
	}
	m.mu.Unlock()

	m.logger.Debug("Cancelled subscription", "id", sub.ID())

	return nil
}

// GetStats returns event manager statistics
func (m *Manager) GetStats() EventStats {
	registryStats := m.registry.GetStats()
	dispatcherStats := m.dispatcher.GetStats()

	// Convert statistics to proper types
	activeHooks := 0
	if v, ok := registryStats["active_hooks"].(int64); ok {
		activeHooks = int(v)
	}

	totalHooks := 0
	if v, ok := registryStats["total_hooks"].(int64); ok {
		totalHooks = int(v)
	}

	queueSize := 0
	if v, ok := dispatcherStats["queue_depth"].(int32); ok {
		queueSize = int(v)
	}

	return EventStats{
		TotalEvents:      m.stats.TotalPublished.Load(),
		EventsPerSecond:  m.stats.EventRate.Rate(),
		ActiveHooks:      activeHooks,
		TotalHooks:       totalHooks,
		FailedEvents:     m.stats.TotalErrors.Load(),
		AverageLatencyMs: 0, // TODO: Implement latency tracking
		EventCounts:      make(map[EventType]int64),
		HookCounts:       make(map[string]int64),
		ErrorCounts:      make(map[string]int64),
		QueueSize:        queueSize,
		WorkerCount:      dispatcherStats["workers_total"].(int),
	}
}

// GetDeadLetterQueue returns the dead letter queue
func (m *Manager) GetDeadLetterQueue() *DeadLetterQueue {
	return m.deadLetter
}

// RegisterHook registers a hook directly
func (m *Manager) RegisterHook(pattern string, handler EventHandler) error {
	return m.RegisterHookAdvanced(&HookRegistration{
		PluginName:   "direct-hook",
		EventPattern: pattern,
		Priority:     PriorityDefault,
		Handler:      handler,
	})
}

// RegisterHookAdvanced registers an advanced hook
func (m *Manager) RegisterHookAdvanced(registration *HookRegistration) error {
	if !m.started.Load() {
		return fmt.Errorf("manager not started")
	}

	if err := m.registry.Register(registration); err != nil {
		return fmt.Errorf("failed to register hook: %w", err)
	}

	m.logger.Debug("Registered hook",
		"id", registration.ID,
		"pattern", registration.EventPattern,
		"priority", registration.Priority)

	return nil
}

// collectMetrics collects metrics periodically
func (m *Manager) collectMetrics() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			stats := m.GetStats()
			m.logger.Info("Event manager metrics",
				"total_events", stats.TotalEvents,
				"events_per_second", stats.EventsPerSecond,
				"active_hooks", stats.ActiveHooks,
				"failed_events", stats.FailedEvents,
				"queue_size", stats.QueueSize,
				"dead_letter_size", m.deadLetter.Size())

		case <-m.ctx.Done():
			return
		}
	}
}

// Subscription implementation

// ID returns the subscription ID
func (s *subscription) ID() string {
	return s.id
}

// Pattern returns the event pattern
func (s *subscription) Pattern() string {
	return s.pattern
}

// Priority returns the subscription priority
func (s *subscription) Priority() EventPriority {
	return s.priority
}

// IsActive returns true if the subscription is active
func (s *subscription) IsActive() bool {
	return s.active.Load()
}

// Cancel cancels the subscription
func (s *subscription) Cancel() error {
	s.active.Store(false)
	return nil
}

// RateCalculator calculates event rates
type RateCalculator struct {
	window   time.Duration
	samples  []rateSample
	mu       sync.Mutex
}

type rateSample struct {
	timestamp time.Time
	count     int
}

// NewRateCalculator creates a new rate calculator
func NewRateCalculator(windowSeconds int) *RateCalculator {
	return &RateCalculator{
		window:  time.Duration(windowSeconds) * time.Second,
		samples: make([]rateSample, 0),
	}
}

// Record records events
func (rc *RateCalculator) Record(count int) {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	now := time.Now()

	// Add new sample
	rc.samples = append(rc.samples, rateSample{
		timestamp: now,
		count:     count,
	})

	// Remove old samples
	cutoff := now.Add(-rc.window)
	newSamples := make([]rateSample, 0)
	for _, sample := range rc.samples {
		if sample.timestamp.After(cutoff) {
			newSamples = append(newSamples, sample)
		}
	}
	rc.samples = newSamples
}

// Rate returns events per second
func (rc *RateCalculator) Rate() float64 {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rc.window)

	// Remove expired samples and count valid ones
	validSamples := make([]rateSample, 0)
	total := 0
	for _, sample := range rc.samples {
		if sample.timestamp.After(cutoff) {
			validSamples = append(validSamples, sample)
			total += sample.count
		}
	}
	rc.samples = validSamples

	if len(rc.samples) == 0 {
		return 0
	}

	// Calculate rate
	return float64(total) / rc.window.Seconds()
}