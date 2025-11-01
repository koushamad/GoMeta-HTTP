// Package testing provides mock implementations for plugin testing
package testing

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/kousha/gometa/plugins"
	"github.com/kousha/gometa/plugins/manager"
)

// MockPluginManager provides a mock implementation of the plugin manager
type MockPluginManager struct {
	plugins    map[string]plugins.ExtendedPlugin
	registered []string
	started    []string
	stopped    []string
	errors     map[string]error
	mu         sync.RWMutex

	// Configurable behaviors
	ShouldFailRegister bool
	ShouldFailStart    bool
	ShouldFailStop     bool
	RegisterDelay      time.Duration
	StartDelay         time.Duration
}

// NewMockPluginManager creates a new mock plugin manager
func NewMockPluginManager() *MockPluginManager {
	return &MockPluginManager{
		plugins:    make(map[string]plugins.ExtendedPlugin),
		registered: []string{},
		started:    []string{},
		stopped:    []string{},
		errors:     make(map[string]error),
	}
}

// Register registers a plugin with the mock manager
func (m *MockPluginManager) Register(plugin plugins.ExtendedPlugin) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.RegisterDelay > 0 {
		time.Sleep(m.RegisterDelay)
	}

	if m.ShouldFailRegister {
		err := fmt.Errorf("mock register failure")
		m.errors[plugin.Name()] = err
		return err
	}

	m.plugins[plugin.Name()] = plugin
	m.registered = append(m.registered, plugin.Name())
	return nil
}

// Start starts a plugin
func (m *MockPluginManager) Start(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.StartDelay > 0 {
		time.Sleep(m.StartDelay)
	}

	if m.ShouldFailStart {
		err := fmt.Errorf("mock start failure for %s", name)
		m.errors[name] = err
		return err
	}

	if _, exists := m.plugins[name]; !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	m.started = append(m.started, name)
	return nil
}

// Stop stops a plugin
func (m *MockPluginManager) Stop(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.ShouldFailStop {
		err := fmt.Errorf("mock stop failure for %s", name)
		m.errors[name] = err
		return err
	}

	if _, exists := m.plugins[name]; !exists {
		return fmt.Errorf("plugin %s not found", name)
	}

	m.stopped = append(m.stopped, name)
	return nil
}

// GetPlugin returns a registered plugin
func (m *MockPluginManager) GetPlugin(name string) (plugins.ExtendedPlugin, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	plugin, exists := m.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", name)
	}
	return plugin, nil
}

// GetRegistered returns list of registered plugin names
func (m *MockPluginManager) GetRegistered() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.registered
}

// GetStarted returns list of started plugin names
func (m *MockPluginManager) GetStarted() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.started
}

// GetStopped returns list of stopped plugin names
func (m *MockPluginManager) GetStopped() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stopped
}

// Reset resets the mock manager state
func (m *MockPluginManager) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.plugins = make(map[string]plugins.ExtendedPlugin)
	m.registered = []string{}
	m.started = []string{}
	m.stopped = []string{}
	m.errors = make(map[string]error)
	m.ShouldFailRegister = false
	m.ShouldFailStart = false
	m.ShouldFailStop = false
	m.RegisterDelay = 0
	m.StartDelay = 0
}

// MockContext provides a mock context with controlled state
type MockContext struct {
	ctx        context.Context
	values     map[string]interface{}
	cancelled  bool
	deadline   time.Time
	mu         sync.RWMutex
	recordings []ContextOperation
}

// ContextOperation represents a recorded context operation
type ContextOperation struct {
	Type      string
	Key       string
	Value     interface{}
	Timestamp time.Time
}

// NewMockContext creates a new mock context
func NewMockContext() *MockContext {
	return &MockContext{
		ctx:        context.Background(),
		values:     make(map[string]interface{}),
		recordings: []ContextOperation{},
	}
}

// WithValue adds a value to the context
func (m *MockContext) WithValue(key, value interface{}) *MockContext {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.values[fmt.Sprintf("%v", key)] = value
	m.recordings = append(m.recordings, ContextOperation{
		Type:      "set",
		Key:       fmt.Sprintf("%v", key),
		Value:     value,
		Timestamp: time.Now(),
	})
	return m
}

// Value retrieves a value from the context
func (m *MockContext) Value(key interface{}) interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	keyStr := fmt.Sprintf("%v", key)
	m.recordings = append(m.recordings, ContextOperation{
		Type:      "get",
		Key:       keyStr,
		Timestamp: time.Now(),
	})
	return m.values[keyStr]
}

// Done returns the context's done channel
func (m *MockContext) Done() <-chan struct{} {
	return m.ctx.Done()
}

// Err returns the context's error
func (m *MockContext) Err() error {
	if m.cancelled {
		return context.Canceled
	}
	return m.ctx.Err()
}

// Deadline returns the context's deadline
func (m *MockContext) Deadline() (deadline time.Time, ok bool) {
	if m.deadline.IsZero() {
		return time.Time{}, false
	}
	return m.deadline, true
}

// Cancel cancels the context
func (m *MockContext) Cancel() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cancelled = true
}

// SetDeadline sets the context's deadline
func (m *MockContext) SetDeadline(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deadline = t
}

// GetRecordings returns all recorded operations
func (m *MockContext) GetRecordings() []ContextOperation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.recordings
}

// Reset resets the mock context
func (m *MockContext) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.values = make(map[string]interface{})
	m.recordings = []ContextOperation{}
	m.cancelled = false
	m.deadline = time.Time{}
}

// MockRegistry provides a mock plugin registry
type MockRegistry struct {
	plugins      map[string]manager.Plugin
	dependencies map[string][]string
	versions     map[string]string
	mu           sync.RWMutex

	// Configurable behaviors
	ShouldFailRegister bool
	ShouldFailResolve  bool
}

// NewMockRegistry creates a new mock registry
func NewMockRegistry() *MockRegistry {
	return &MockRegistry{
		plugins:      make(map[string]manager.Plugin),
		dependencies: make(map[string][]string),
		versions:     make(map[string]string),
	}
}

// Register registers a plugin in the registry
func (r *MockRegistry) Register(plugin manager.Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.ShouldFailRegister {
		return fmt.Errorf("mock register failure")
	}

	r.plugins[plugin.Name()] = plugin
	r.versions[plugin.Name()] = plugin.Version()
	r.dependencies[plugin.Name()] = plugin.Dependencies()
	return nil
}

// Get retrieves a plugin from the registry
func (r *MockRegistry) Get(name string) (manager.Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugin, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", name)
	}
	return plugin, nil
}

// List returns all registered plugins
func (r *MockRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.plugins))
	for name := range r.plugins {
		names = append(names, name)
	}
	return names
}

// ResolveDependencies resolves plugin dependencies
func (r *MockRegistry) ResolveDependencies(name string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.ShouldFailResolve {
		return nil, fmt.Errorf("mock dependency resolution failure")
	}

	deps, exists := r.dependencies[name]
	if !exists {
		return nil, fmt.Errorf("plugin %s not found", name)
	}

	// Recursively resolve dependencies
	resolved := []string{}
	visited := make(map[string]bool)

	var resolve func(string) error
	resolve = func(n string) error {
		if visited[n] {
			return nil // Already visited
		}
		visited[n] = true

		if pluginDeps, ok := r.dependencies[n]; ok {
			for _, dep := range pluginDeps {
				if err := resolve(dep); err != nil {
					return err
				}
			}
		}

		resolved = append(resolved, n)
		return nil
	}

	for _, dep := range deps {
		if err := resolve(dep); err != nil {
			return nil, err
		}
	}

	return resolved, nil
}

// Reset resets the mock registry
func (r *MockRegistry) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.plugins = make(map[string]manager.Plugin)
	r.dependencies = make(map[string][]string)
	r.versions = make(map[string]string)
	r.ShouldFailRegister = false
	r.ShouldFailResolve = false
}

// MockEventBus provides a mock event bus for testing
type MockEventBus struct {
	subscribers map[string][]func(interface{})
	events      []EventRecord
	mu          sync.RWMutex

	// Configurable behaviors
	ShouldFailPublish bool
	PublishDelay      time.Duration
}

// EventRecord represents a recorded event
type EventRecord struct {
	Topic     string
	Data      interface{}
	Timestamp time.Time
}

// NewMockEventBus creates a new mock event bus
func NewMockEventBus() *MockEventBus {
	return &MockEventBus{
		subscribers: make(map[string][]func(interface{})),
		events:      []EventRecord{},
	}
}

// Subscribe subscribes to an event topic
func (e *MockEventBus) Subscribe(topic string, handler func(interface{})) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.subscribers[topic]; !exists {
		e.subscribers[topic] = []func(interface{}){}
	}
	e.subscribers[topic] = append(e.subscribers[topic], handler)
}

// Publish publishes an event
func (e *MockEventBus) Publish(topic string, data interface{}) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.PublishDelay > 0 {
		time.Sleep(e.PublishDelay)
	}

	if e.ShouldFailPublish {
		return fmt.Errorf("mock publish failure")
	}

	e.events = append(e.events, EventRecord{
		Topic:     topic,
		Data:      data,
		Timestamp: time.Now(),
	})

	// Notify subscribers
	if handlers, exists := e.subscribers[topic]; exists {
		for _, handler := range handlers {
			go handler(data)
		}
	}

	return nil
}

// GetEvents returns all recorded events
func (e *MockEventBus) GetEvents() []EventRecord {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.events
}

// GetEventCount returns the number of events for a topic
func (e *MockEventBus) GetEventCount(topic string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()

	count := 0
	for _, event := range e.events {
		if event.Topic == topic {
			count++
		}
	}
	return count
}

// Reset resets the mock event bus
func (e *MockEventBus) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.subscribers = make(map[string][]func(interface{}))
	e.events = []EventRecord{}
	e.ShouldFailPublish = false
	e.PublishDelay = 0
}
