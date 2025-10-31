package manager

import (
	"fmt"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
)

// Registry manages the registration and lookup of plugins.
// It provides thread-safe operations for plugin management.
type Registry struct {
	mu           sync.RWMutex
	plugins      map[string]*PluginEntry
	byAlias      map[string]string
	byCapability map[string][]string
}

// NewRegistry creates a new plugin registry
func NewRegistry() *Registry {
	return &Registry{
		plugins:      make(map[string]*PluginEntry),
		byAlias:      make(map[string]string),
		byCapability: make(map[string][]string),
	}
}

// Register adds a plugin to the registry
func (r *Registry) Register(plugin Plugin) error {
	if plugin == nil {
		return fmt.Errorf("plugin cannot be nil")
	}

	name := plugin.Name()
	if name == "" {
		return fmt.Errorf("plugin name cannot be empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check for duplicate registration
	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin '%s' is already registered", name)
	}

	// Validate dependencies
	for _, dep := range plugin.Dependencies() {
		if _, exists := r.plugins[dep]; !exists {
			return fmt.Errorf("dependency '%s' not found for plugin '%s'", dep, name)
		}
	}

	// Create plugin entry
	entry := &PluginEntry{
		Plugin: plugin,
		State:  StateUnloaded,
		Metadata: PluginMetadata{
			Name:         name,
			Version:      plugin.Version(),
			Capabilities: plugin.Capabilities(),
			Dependencies: plugin.Dependencies(),
		},
		StateHistory: []StateTransition{
			{
				From:      StateUnloaded,
				To:        StateUnloaded,
				Timestamp: time.Now(),
				Reason:    "Plugin registered",
			},
		},
	}

	// Add to registry
	r.plugins[name] = entry

	// Index by capabilities
	for _, capability := range plugin.Capabilities() {
		r.byCapability[capability] = append(r.byCapability[capability], name)
	}

	return nil
}

// Unregister removes a plugin from the registry
func (r *Registry) Unregister(name string) error {
	if name == "" {
		return fmt.Errorf("plugin name cannot be empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("plugin '%s' not found", name)
	}

	// Check if other plugins depend on this one
	for _, otherEntry := range r.plugins {
		if otherEntry.Plugin.Name() == name {
			continue
		}
		for _, dep := range otherEntry.Plugin.Dependencies() {
			if dep == name {
				return fmt.Errorf("cannot unregister '%s': plugin '%s' depends on it",
					name, otherEntry.Plugin.Name())
			}
		}
	}

	// Clean up capability index
	for _, capability := range entry.Plugin.Capabilities() {
		if plugins, ok := r.byCapability[capability]; ok {
			filtered := make([]string, 0, len(plugins)-1)
			for _, p := range plugins {
				if p != name {
					filtered = append(filtered, p)
				}
			}
			if len(filtered) == 0 {
				delete(r.byCapability, capability)
			} else {
				r.byCapability[capability] = filtered
			}
		}
	}

	// Clean up alias index
	for alias, pluginName := range r.byAlias {
		if pluginName == name {
			delete(r.byAlias, alias)
		}
	}

	// Remove from registry
	delete(r.plugins, name)

	return nil
}

// Get retrieves a plugin entry by name
func (r *Registry) Get(name string) (*PluginEntry, error) {
	if name == "" {
		return nil, fmt.Errorf("plugin name cannot be empty")
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	// Check if it's an alias
	if actualName, ok := r.byAlias[name]; ok {
		name = actualName
	}

	entry, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin '%s' not found", name)
	}

	return entry, nil
}

// List returns all registered plugins
func (r *Registry) List() []*PluginEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entries := make([]*PluginEntry, 0, len(r.plugins))
	for _, entry := range r.plugins {
		entries = append(entries, entry)
	}

	return entries
}

// ListByCapability returns plugins that provide a specific capability
func (r *Registry) ListByCapability(capability string) []*PluginEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names, ok := r.byCapability[capability]
	if !ok {
		return nil
	}

	entries := make([]*PluginEntry, 0, len(names))
	for _, name := range names {
		if entry, exists := r.plugins[name]; exists {
			entries = append(entries, entry)
		}
	}

	return entries
}

// SetAlias creates an alias for a plugin
func (r *Registry) SetAlias(alias, name string) error {
	if alias == "" || name == "" {
		return fmt.Errorf("alias and name cannot be empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if plugin exists
	if _, exists := r.plugins[name]; !exists {
		return fmt.Errorf("plugin '%s' not found", name)
	}

	// Check if alias is already in use
	if existing, ok := r.byAlias[alias]; ok && existing != name {
		return fmt.Errorf("alias '%s' is already in use by plugin '%s'", alias, existing)
	}

	r.byAlias[alias] = name
	return nil
}

// UpdateState updates the state of a plugin
func (r *Registry) UpdateState(name string, newState PluginState, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("plugin '%s' not found", name)
	}

	// Record state transition
	transition := StateTransition{
		From:      entry.State,
		To:        newState,
		Timestamp: time.Now(),
		Reason:    reason,
	}

	entry.StateHistory = append(entry.StateHistory, transition)
	entry.State = newState

	return nil
}

// UpdateClient updates the go-plugin client for a plugin
func (r *Registry) UpdateClient(name string, client *plugin.Client, rpc interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("plugin '%s' not found", name)
	}

	entry.Client = client
	entry.RPC = rpc
	entry.Metadata.LoadedAt = time.Now()

	return nil
}

// RecordError records an error for a plugin
func (r *Registry) RecordError(name string, err error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("plugin '%s' not found", name)
	}

	entry.ErrorCount++
	entry.LastError = err
	entry.LastErrorTime = time.Now()

	return nil
}

// ClearErrors clears the error count for a plugin
func (r *Registry) ClearErrors(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, exists := r.plugins[name]
	if !exists {
		return fmt.Errorf("plugin '%s' not found", name)
	}

	entry.ErrorCount = 0
	entry.LastError = nil

	return nil
}

// GetStateHistory returns the state history for a plugin
func (r *Registry) GetStateHistory(name string) ([]StateTransition, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin '%s' not found", name)
	}

	// Return a copy to prevent external modification
	history := make([]StateTransition, len(entry.StateHistory))
	copy(history, entry.StateHistory)

	return history, nil
}

// GetMetrics returns metrics about the registry
func (r *Registry) GetMetrics() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	metrics := map[string]interface{}{
		"total_plugins":      len(r.plugins),
		"total_aliases":      len(r.byAlias),
		"total_capabilities": len(r.byCapability),
	}

	// Count plugins by state
	stateCounts := make(map[string]int)
	for _, entry := range r.plugins {
		state := entry.State.String()
		stateCounts[state]++
	}
	metrics["plugins_by_state"] = stateCounts

	// Count plugins with errors
	errorCount := 0
	for _, entry := range r.plugins {
		if entry.ErrorCount > 0 {
			errorCount++
		}
	}
	metrics["plugins_with_errors"] = errorCount

	return metrics
}
