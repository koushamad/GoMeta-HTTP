package manager

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Manager is the main plugin manager that coordinates all components
type Manager struct {
	mu        sync.RWMutex
	registry  *Registry
	state     *StateMachine
	errors    *ErrorHandler
	lifecycle *LifecycleManager
	metrics   *MetricsCollector
	hooks     *LifecycleHooks
	config    *ManagerConfig
	ctx       context.Context
	cancel    context.CancelFunc
	started   bool
}

// ManagerConfig contains configuration for the plugin manager
type ManagerConfig struct {
	// MaxPlugins is the maximum number of plugins that can be registered
	MaxPlugins int
	// HealthCheckInterval is the interval between health checks
	HealthCheckInterval time.Duration
	// ShutdownTimeout is the timeout for graceful shutdown
	ShutdownTimeout time.Duration
	// EnableMetrics enables Prometheus metrics collection
	EnableMetrics bool
	// EnableHealthChecks enables automatic health checking
	EnableHealthChecks bool
	// RetryPolicy defines the retry policy for failed operations
	RetryPolicy RetryPolicy
}

// DefaultManagerConfig returns a default configuration
func DefaultManagerConfig() *ManagerConfig {
	return &ManagerConfig{
		MaxPlugins:          100,
		HealthCheckInterval: 30 * time.Second,
		ShutdownTimeout:     30 * time.Second,
		EnableMetrics:       true,
		EnableHealthChecks:  true,
		RetryPolicy:         DefaultRetryPolicy(),
	}
}

// New creates a new plugin manager
func New(config *ManagerConfig) *Manager {
	if config == nil {
		config = DefaultManagerConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Create components
	registry := NewRegistry()
	stateMachine := NewStateMachine()
	errorHandler := NewErrorHandler()
	metricsCollector := NewMetricsCollector()
	lifecycleManager := NewLifecycleManager(registry, stateMachine, errorHandler)

	// Configure error handler
	errorHandler.SetRetryPolicy(config.RetryPolicy)

	return &Manager{
		registry:  registry,
		state:     stateMachine,
		errors:    errorHandler,
		lifecycle: lifecycleManager,
		metrics:   metricsCollector,
		hooks:     &LifecycleHooks{},
		config:    config,
		ctx:       ctx,
		cancel:    cancel,
		started:   false,
	}
}

// Register adds a new plugin to the manager
func (m *Manager) Register(plugin Plugin) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check max plugins limit
	if len(m.registry.List()) >= m.config.MaxPlugins {
		return fmt.Errorf("maximum number of plugins (%d) reached", m.config.MaxPlugins)
	}

	// Register with the registry
	if err := m.registry.Register(plugin); err != nil {
		return fmt.Errorf("failed to register plugin: %w", err)
	}

	// Record metric
	if m.config.EnableMetrics {
		m.metrics.RecordOperation(plugin.Name(), "register")
	}

	return nil
}

// Unregister removes a plugin from the manager
func (m *Manager) Unregister(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Measure unload time
	startTime := time.Now()

	// Get the plugin entry first
	entry, err := m.registry.Get(name)
	if err != nil {
		return fmt.Errorf("plugin not found: %w", err)
	}

	// Stop the plugin if it's running
	if entry.State == StateActive {
		if err := m.lifecycle.Stop(name); err != nil {
			return fmt.Errorf("failed to stop plugin before unregistering: %w", err)
		}
	}

	// Unregister from the registry
	if err := m.registry.Unregister(name); err != nil {
		return fmt.Errorf("failed to unregister plugin: %w", err)
	}

	// Record metrics
	if m.config.EnableMetrics {
		m.metrics.RecordUnloadTime(name, time.Since(startTime))
		m.metrics.RecordOperation(name, "unregister")
	}

	return nil
}

// Get retrieves a plugin by name
func (m *Manager) Get(name string) (Plugin, error) {
	entry, err := m.registry.Get(name)
	if err != nil {
		return nil, err
	}
	return entry.Plugin, nil
}

// List returns all registered plugins
func (m *Manager) List() []Plugin {
	entries := m.registry.List()
	plugins := make([]Plugin, 0, len(entries))
	for _, entry := range entries {
		plugins = append(plugins, entry.Plugin)
	}
	return plugins
}

// Start activates a plugin
func (m *Manager) Start(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Measure start time
	startTime := time.Now()

	// Call before start hook if defined
	if m.hooks.BeforeStart != nil {
		plugin, err := m.Get(name)
		if err == nil {
			if err := m.hooks.BeforeStart(plugin); err != nil {
				return fmt.Errorf("before start hook failed: %w", err)
			}
		}
	}

	// Start the plugin
	err := m.lifecycle.Start(name)

	// Record metrics
	if m.config.EnableMetrics {
		m.metrics.RecordLoadTime(name, time.Since(startTime))
		m.metrics.RecordOperation(name, "start")

		if err != nil {
			m.metrics.RecordError(name, ErrorTypeStart)
		} else {
			// Update state gauge
			entry, _ := m.registry.Get(name)
			if entry != nil {
				m.metrics.UpdateState(name, entry.State)
			}
		}
	}

	// Call after start hook if successful
	if err == nil && m.hooks.AfterStart != nil {
		plugin, _ := m.Get(name)
		if plugin != nil {
			m.hooks.AfterStart(plugin)
		}
	}

	// Call error hook if failed
	if err != nil && m.hooks.OnError != nil {
		plugin, _ := m.Get(name)
		if plugin != nil {
			m.hooks.OnError(plugin, err)
		}
	}

	return err
}

// Stop deactivates a plugin
func (m *Manager) Stop(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Measure stop time
	startTime := time.Now()

	// Call before stop hook if defined
	if m.hooks.BeforeStop != nil {
		plugin, err := m.Get(name)
		if err == nil {
			if err := m.hooks.BeforeStop(plugin); err != nil {
				return fmt.Errorf("before stop hook failed: %w", err)
			}
		}
	}

	// Stop the plugin
	err := m.lifecycle.Stop(name)

	// Record metrics
	if m.config.EnableMetrics {
		m.metrics.RecordExecTime(name, "stop", time.Since(startTime))
		m.metrics.RecordOperation(name, "stop")

		if err != nil {
			m.metrics.RecordError(name, ErrorTypeStop)
		} else {
			// Update state gauge
			entry, _ := m.registry.Get(name)
			if entry != nil {
				m.metrics.UpdateState(name, entry.State)
			}
		}
	}

	// Call after stop hook if successful
	if err == nil && m.hooks.AfterStop != nil {
		plugin, _ := m.Get(name)
		if plugin != nil {
			m.hooks.AfterStop(plugin)
		}
	}

	// Call error hook if failed
	if err != nil && m.hooks.OnError != nil {
		plugin, _ := m.Get(name)
		if plugin != nil {
			m.hooks.OnError(plugin, err)
		}
	}

	return err
}

// Restart restarts a plugin
func (m *Manager) Restart(name string) error {
	// Measure reload time (hot-reload)
	startTime := time.Now()

	err := m.lifecycle.Restart(name)

	// Record reload metrics
	if m.config.EnableMetrics {
		m.metrics.RecordReloadTime(name, time.Since(startTime))
		m.metrics.RecordOperation(name, "restart")

		if err != nil {
			m.metrics.RecordError(name, ErrorTypeStart)
		}
	}

	return err
}

// GetState returns the current state of a plugin
func (m *Manager) GetState(name string) PluginState {
	entry, err := m.registry.Get(name)
	if err != nil {
		return StateUnloaded
	}
	return entry.State
}

// GetMetrics returns metrics for all plugins
func (m *Manager) GetMetrics() PluginMetrics {
	metrics := m.metrics.GetAllMetrics()

	// Add state information from registry
	for _, entry := range m.registry.List() {
		if metrics.PluginStates == nil {
			metrics.PluginStates = make(map[string]PluginState)
		}
		metrics.PluginStates[entry.Plugin.Name()] = entry.State

		// Count active and failed plugins
		switch entry.State {
		case StateActive:
			metrics.ActivePlugins++
		case StateFailed:
			metrics.FailedPlugins++
		}
	}

	return metrics
}

// StartAll starts all registered plugins
func (m *Manager) StartAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.started {
		return fmt.Errorf("manager already started")
	}

	// Start all plugins respecting dependencies
	if err := m.lifecycle.StartAll(); err != nil {
		return fmt.Errorf("failed to start all plugins: %w", err)
	}

	m.started = true
	return nil
}

// StopAll stops all active plugins
func (m *Manager) StopAll() error {
	// Don't lock here as lifecycle.StopAll will need to acquire locks
	// Stop all plugins in reverse dependency order
	if err := m.lifecycle.StopAll(); err != nil {
		return fmt.Errorf("failed to stop all plugins: %w", err)
	}

	m.mu.Lock()
	m.started = false
	m.mu.Unlock()

	return nil
}

// Shutdown gracefully shuts down the plugin manager
func (m *Manager) Shutdown() error {
	// Cancel context first (no lock needed)
	m.cancel()

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), m.config.ShutdownTimeout)
	defer cancel()

	// Shutdown channel
	done := make(chan error, 1)

	go func() {
		// Stop all plugins (this will handle its own locking)
		if err := m.StopAll(); err != nil {
			done <- err
			return
		}

		// Shutdown lifecycle manager
		if err := m.lifecycle.Shutdown(); err != nil {
			done <- err
			return
		}

		done <- nil
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("shutdown timeout exceeded")
	}
}

// SetHooks sets lifecycle hooks for the manager
func (m *Manager) SetHooks(hooks *LifecycleHooks) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hooks = hooks
}

// GetPluginsByCapability returns plugins that provide a specific capability
func (m *Manager) GetPluginsByCapability(capability string) []Plugin {
	entries := m.registry.ListByCapability(capability)
	plugins := make([]Plugin, 0, len(entries))
	for _, entry := range entries {
		plugins = append(plugins, entry.Plugin)
	}
	return plugins
}

// SetAlias creates an alias for a plugin
func (m *Manager) SetAlias(alias, name string) error {
	return m.registry.SetAlias(alias, name)
}

// GetHealthStatus returns the health status of a plugin
func (m *Manager) GetHealthStatus(name string) (bool, error) {
	if !m.config.EnableHealthChecks {
		return true, nil
	}
	return m.lifecycle.GetHealthStatus(name)
}

// ResetCircuitBreaker resets the circuit breaker for a plugin
func (m *Manager) ResetCircuitBreaker(name string) {
	m.errors.ResetCircuitBreaker(name)

	// Clear errors in registry (best effort)
	_ = m.registry.ClearErrors(name)
}

// GetStateHistory returns the state history for a plugin
func (m *Manager) GetStateHistory(name string) ([]StateTransition, error) {
	return m.registry.GetStateHistory(name)
}

// GetStats returns comprehensive statistics about the plugin manager
func (m *Manager) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := map[string]interface{}{
		"started":   m.started,
		"config":    m.config,
		"registry":  m.registry.GetMetrics(),
		"errors":    m.errors.GetStats(),
		"lifecycle": m.lifecycle.GetLifecycleStats(),
		"metrics":   m.metrics.GetSummary(),
	}

	// Count plugins by state
	stateCounts := make(map[string]int)
	for _, entry := range m.registry.List() {
		state := entry.State.String()
		stateCounts[state]++
	}
	stats["plugins_by_state"] = stateCounts

	// Add uptime
	stats["uptime_seconds"] = time.Since(time.Now()).Seconds()

	return stats
}

// ValidateDependencies validates that all plugin dependencies are satisfied
func (m *Manager) ValidateDependencies() error {
	for _, entry := range m.registry.List() {
		for _, dep := range entry.Plugin.Dependencies() {
			if _, err := m.registry.Get(dep); err != nil {
				return fmt.Errorf("plugin '%s' has unmet dependency '%s'",
					entry.Plugin.Name(), dep)
			}
		}
	}
	return nil
}

// IsStarted returns whether the manager has been started
func (m *Manager) IsStarted() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.started
}
