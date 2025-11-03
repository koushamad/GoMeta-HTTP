// Package reload provides state management for plugin hot reload
package reload

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// StateStore manages plugin state persistence
type StateStore interface {
	// SaveState saves plugin state
	SaveState(pluginName string, state PluginState) error
	// LoadState loads plugin state
	LoadState(pluginName string) (PluginState, error)
	// RestoreState restores plugin state
	RestoreState(pluginName string, state PluginState) error
	// DeleteState deletes saved state
	DeleteState(pluginName string) error
	// HasState checks if state exists
	HasState(pluginName string) bool
	// ListStates lists all saved states
	ListStates() []string
}

// PluginState represents the state of a plugin
type PluginState interface {
	// GetVersion returns the version of the state
	GetVersion() string
	// GetTimestamp returns when the state was captured
	GetTimestamp() time.Time
	// GetData returns the state data
	GetData() interface{}
	// SetData sets the state data
	SetData(data interface{})
	// Validate validates the state
	Validate() error
	// Serialize serializes the state to bytes
	Serialize() ([]byte, error)
	// Deserialize deserializes the state from bytes
	Deserialize(data []byte) error
}

// DefaultPluginState is the default implementation of PluginState
type DefaultPluginState struct {
	// Version is the plugin version
	Version string `json:"version"`
	// Timestamp is when the state was captured
	Timestamp time.Time `json:"timestamp"`
	// Data contains the actual state data
	Data interface{} `json:"data"`
	// Metadata contains additional metadata
	Metadata map[string]string `json:"metadata"`
	// Checksum is a checksum of the state data
	Checksum string `json:"checksum,omitempty"`
}

// FileStateStore implements StateStore using file system
type FileStateStore struct {
	mu        sync.RWMutex
	basePath  string
	states    map[string]PluginState
	maxSize   int64 // Maximum file size in bytes
}

// MemoryStateStore implements StateStore using memory
type MemoryStateStore struct {
	mu     sync.RWMutex
	states map[string]PluginState
}

// NewStateStore creates a new file-based state store
func NewStateStore() StateStore {
	return NewFileStateStore("./plugin_states")
}

// NewFileStateStore creates a new file-based state store
func NewFileStateStore(basePath string) *FileStateStore {
	return &FileStateStore{
		basePath: basePath,
		states:   make(map[string]PluginState),
		maxSize:  10 * 1024 * 1024, // 10MB max
	}
}

// NewMemoryStateStore creates a new memory-based state store
func NewMemoryStateStore() *MemoryStateStore {
	return &MemoryStateStore{
		states: make(map[string]PluginState),
	}
}

// NewPluginState creates a new plugin state
func NewPluginState() PluginState {
	return &DefaultPluginState{
		Timestamp: time.Now(),
		Metadata:  make(map[string]string),
	}
}

// SaveState saves plugin state to file
func (fs *FileStateStore) SaveState(pluginName string, state PluginState) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	// Validate state
	if err := state.Validate(); err != nil {
		return fmt.Errorf("invalid state: %w", err)
	}

	// Serialize state
	data, err := state.Serialize()
	if err != nil {
		return fmt.Errorf("failed to serialize state: %w", err)
	}

	// Check size limit
	if int64(len(data)) > fs.maxSize {
		return fmt.Errorf("state size exceeds maximum (%d bytes)", fs.maxSize)
	}

	// Ensure base path exists
	if err := os.MkdirAll(fs.basePath, 0755); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	// Write to file
	filename := fs.getStateFilePath(pluginName)
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	// Cache in memory
	fs.states[pluginName] = state

	return nil
}

// LoadState loads plugin state from file
func (fs *FileStateStore) LoadState(pluginName string) (PluginState, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	// Check cache first
	if state, exists := fs.states[pluginName]; exists {
		return state, nil
	}

	// Read from file
	filename := fs.getStateFilePath(pluginName)
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no saved state for plugin '%s'", pluginName)
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	// Deserialize
	state := NewPluginState()
	if err := state.Deserialize(data); err != nil {
		return nil, fmt.Errorf("failed to deserialize state: %w", err)
	}

	// Validate
	if err := state.Validate(); err != nil {
		return nil, fmt.Errorf("invalid state data: %w", err)
	}

	return state, nil
}

// RestoreState restores plugin state
func (fs *FileStateStore) RestoreState(pluginName string, state PluginState) error {
	// For file store, this is the same as SaveState
	return fs.SaveState(pluginName, state)
}

// DeleteState deletes saved state
func (fs *FileStateStore) DeleteState(pluginName string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	// Delete from cache
	delete(fs.states, pluginName)

	// Delete file
	filename := fs.getStateFilePath(pluginName)
	if err := os.Remove(filename); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete state file: %w", err)
	}

	return nil
}

// HasState checks if state exists
func (fs *FileStateStore) HasState(pluginName string) bool {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	// Check cache first
	if _, exists := fs.states[pluginName]; exists {
		return true
	}

	// Check file
	filename := fs.getStateFilePath(pluginName)
	_, err := os.Stat(filename)
	return err == nil
}

// ListStates lists all saved states
func (fs *FileStateStore) ListStates() []string {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	states := []string{}

	// List state files
	entries, err := os.ReadDir(fs.basePath)
	if err != nil {
		return states
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			name := entry.Name()[:len(entry.Name())-5] // Remove .json extension
			states = append(states, name)
		}
	}

	return states
}

// getStateFilePath returns the file path for a plugin's state
func (fs *FileStateStore) getStateFilePath(pluginName string) string {
	return filepath.Join(fs.basePath, fmt.Sprintf("%s.json", pluginName))
}

// SaveState saves plugin state to memory
func (ms *MemoryStateStore) SaveState(pluginName string, state PluginState) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	// Validate state
	if err := state.Validate(); err != nil {
		return fmt.Errorf("invalid state: %w", err)
	}

	// Store in memory
	ms.states[pluginName] = state

	return nil
}

// LoadState loads plugin state from memory
func (ms *MemoryStateStore) LoadState(pluginName string) (PluginState, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	state, exists := ms.states[pluginName]
	if !exists {
		return nil, fmt.Errorf("no saved state for plugin '%s'", pluginName)
	}

	return state, nil
}

// RestoreState restores plugin state
func (ms *MemoryStateStore) RestoreState(pluginName string, state PluginState) error {
	return ms.SaveState(pluginName, state)
}

// DeleteState deletes saved state
func (ms *MemoryStateStore) DeleteState(pluginName string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	delete(ms.states, pluginName)
	return nil
}

// HasState checks if state exists
func (ms *MemoryStateStore) HasState(pluginName string) bool {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	_, exists := ms.states[pluginName]
	return exists
}

// ListStates lists all saved states
func (ms *MemoryStateStore) ListStates() []string {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	states := make([]string, 0, len(ms.states))
	for name := range ms.states {
		states = append(states, name)
	}
	return states
}

// GetVersion returns the version of the state
func (s *DefaultPluginState) GetVersion() string {
	return s.Version
}

// GetTimestamp returns when the state was captured
func (s *DefaultPluginState) GetTimestamp() time.Time {
	return s.Timestamp
}

// GetData returns the state data
func (s *DefaultPluginState) GetData() interface{} {
	return s.Data
}

// SetData sets the state data
func (s *DefaultPluginState) SetData(data interface{}) {
	s.Data = data
}

// Validate validates the state
func (s *DefaultPluginState) Validate() error {
	if s.Version == "" {
		return fmt.Errorf("version is required")
	}
	if s.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}
	if s.Data == nil {
		return fmt.Errorf("data is required")
	}
	return nil
}

// Serialize serializes the state to JSON
func (s *DefaultPluginState) Serialize() ([]byte, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal state: %w", err)
	}
	return data, nil
}

// Deserialize deserializes the state from JSON
func (s *DefaultPluginState) Deserialize(data []byte) error {
	if err := json.Unmarshal(data, s); err != nil {
		return fmt.Errorf("failed to unmarshal state: %w", err)
	}
	return nil
}

// StateMigrator handles state migration between versions
type StateMigrator struct {
	migrations map[string]MigrationFunc
}

// MigrationFunc is a function that migrates state between versions
type MigrationFunc func(oldState PluginState, newVersion string) (PluginState, error)

// NewStateMigrator creates a new state migrator
func NewStateMigrator() *StateMigrator {
	return &StateMigrator{
		migrations: make(map[string]MigrationFunc),
	}
}

// RegisterMigration registers a migration function for a version transition
func (sm *StateMigrator) RegisterMigration(fromVersion, toVersion string, fn MigrationFunc) {
	key := fmt.Sprintf("%s->%s", fromVersion, toVersion)
	sm.migrations[key] = fn
}

// Migrate migrates state from one version to another
func (sm *StateMigrator) Migrate(state PluginState, fromVersion, toVersion string) (PluginState, error) {
	key := fmt.Sprintf("%s->%s", fromVersion, toVersion)
	fn, exists := sm.migrations[key]
	if !exists {
		// No specific migration - try default
		return sm.defaultMigration(state, toVersion)
	}

	return fn(state, toVersion)
}

// defaultMigration is the default migration that just updates the version
func (sm *StateMigrator) defaultMigration(state PluginState, newVersion string) (PluginState, error) {
	// Create new state with updated version
	newState := NewPluginState()
	newState.SetData(state.GetData())

	if defaultState, ok := newState.(*DefaultPluginState); ok {
		defaultState.Version = newVersion
		defaultState.Timestamp = time.Now()

		// Copy metadata if available
		if oldState, ok := state.(*DefaultPluginState); ok {
			defaultState.Metadata = oldState.Metadata
		}
	}

	return newState, nil
}

// StateValidator validates plugin state
type StateValidator interface {
	// ValidateState validates a plugin state
	ValidateState(state PluginState) error
	// ValidateTransition validates a state transition
	ValidateTransition(oldState, newState PluginState) error
}

// DefaultStateValidator is the default state validator
type DefaultStateValidator struct{}

// NewStateValidator creates a new state validator
func NewStateValidator() StateValidator {
	return &DefaultStateValidator{}
}

// ValidateState validates a plugin state
func (v *DefaultStateValidator) ValidateState(state PluginState) error {
	if state == nil {
		return fmt.Errorf("state is nil")
	}
	return state.Validate()
}

// ValidateTransition validates a state transition
func (v *DefaultStateValidator) ValidateTransition(oldState, newState PluginState) error {
	// Validate both states
	if err := v.ValidateState(oldState); err != nil {
		return fmt.Errorf("old state invalid: %w", err)
	}
	if err := v.ValidateState(newState); err != nil {
		return fmt.Errorf("new state invalid: %w", err)
	}

	// Check version progression
	// In a real implementation, this would use semantic versioning
	if oldState.GetVersion() == newState.GetVersion() {
		return fmt.Errorf("version did not change")
	}

	// Check timestamp
	if newState.GetTimestamp().Before(oldState.GetTimestamp()) {
		return fmt.Errorf("new state timestamp is before old state")
	}

	return nil
}