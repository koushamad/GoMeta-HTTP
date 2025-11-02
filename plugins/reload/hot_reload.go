// Package reload provides hot reload capabilities for GoMeta plugins.
// It enables dynamic reloading of plugins with state preservation and version management.
package reload

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/kousha/gometa/plugins"
	"github.com/kousha/gometa/plugins/manager"
)

// HotReloadManager manages hot reload capabilities for plugins
type HotReloadManager struct {
	mu                 sync.RWMutex
	manager            *manager.Manager
	versionManager     *VersionManager
	stateStore         StateStore
	watcher            *fsnotify.Watcher
	reloadStrategy     ReloadStrategy
	watchPaths         map[string]WatchConfig
	activeReloads      map[string]*ReloadContext
	config             *HotReloadConfig
	ctx                context.Context
	cancel             context.CancelFunc
	reloadHistory      []ReloadEvent
	maxHistorySize     int
	rollbackEnabled    bool
	metricsCollector   *ReloadMetrics
}

// HotReloadConfig contains configuration for hot reload
type HotReloadConfig struct {
	// EnableHotReload enables hot reload functionality
	EnableHotReload bool `yaml:"enable_hot_reload" json:"enable_hot_reload"`
	// WatchInterval is the interval between file system checks
	WatchInterval time.Duration `yaml:"watch_interval" json:"watch_interval"`
	// ReloadTimeout is the maximum time allowed for a reload operation
	ReloadTimeout time.Duration `yaml:"reload_timeout" json:"reload_timeout"`
	// GracefulShutdownTimeout is the time allowed for graceful shutdown
	GracefulShutdownTimeout time.Duration `yaml:"graceful_shutdown_timeout" json:"graceful_shutdown_timeout"`
	// StatePreservation enables state preservation during reload
	StatePreservation bool `yaml:"state_preservation" json:"state_preservation"`
	// EnableRollback enables automatic rollback on reload failure
	EnableRollback bool `yaml:"enable_rollback" json:"enable_rollback"`
	// MaxConcurrentReloads limits concurrent reload operations
	MaxConcurrentReloads int `yaml:"max_concurrent_reloads" json:"max_concurrent_reloads"`
	// PluginPaths lists directories to watch for plugin changes
	PluginPaths []string `yaml:"plugin_paths" json:"plugin_paths"`
	// BackupDirectory is where plugin backups are stored
	BackupDirectory string `yaml:"backup_directory" json:"backup_directory"`
	// MaxBackups is the maximum number of backups to retain per plugin
	MaxBackups int `yaml:"max_backups" json:"max_backups"`
}

// WatchConfig defines configuration for watching a specific path
type WatchConfig struct {
	// Path is the file system path to watch
	Path string
	// Pattern is the file pattern to match (e.g., "*.so", "*.plugin")
	Pattern string
	// PluginName is the name of the plugin associated with this path
	PluginName string
	// AutoReload determines if changes trigger automatic reload
	AutoReload bool
	// Debounce is the time to wait for file changes to settle
	Debounce time.Duration
	// LastModified tracks the last modification time
	LastModified time.Time
}

// ReloadContext represents the context of a reload operation
type ReloadContext struct {
	// PluginName is the name of the plugin being reloaded
	PluginName string
	// OldVersion is the version being replaced
	OldVersion string
	// NewVersion is the version being loaded
	NewVersion string
	// StartTime is when the reload started
	StartTime time.Time
	// State contains the preserved plugin state
	State PluginState
	// BackupPath is where the old plugin is backed up
	BackupPath string
	// Status tracks the current reload status
	Status ReloadStatus
	// Error contains any error that occurred
	Error error
}

// ReloadStatus represents the status of a reload operation
type ReloadStatus string

const (
	// ReloadStatusPending indicates reload is queued
	ReloadStatusPending ReloadStatus = "pending"
	// ReloadStatusInProgress indicates reload is in progress
	ReloadStatusInProgress ReloadStatus = "in_progress"
	// ReloadStatusPreservingState indicates state is being preserved
	ReloadStatusPreservingState ReloadStatus = "preserving_state"
	// ReloadStatusShuttingDown indicates old version is shutting down
	ReloadStatusShuttingDown ReloadStatus = "shutting_down"
	// ReloadStatusLoading indicates new version is loading
	ReloadStatusLoading ReloadStatus = "loading"
	// ReloadStatusRestoringState indicates state is being restored
	ReloadStatusRestoringState ReloadStatus = "restoring_state"
	// ReloadStatusValidating indicates validation is in progress
	ReloadStatusValidating ReloadStatus = "validating"
	// ReloadStatusCompleted indicates reload completed successfully
	ReloadStatusCompleted ReloadStatus = "completed"
	// ReloadStatusFailed indicates reload failed
	ReloadStatusFailed ReloadStatus = "failed"
	// ReloadStatusRolledBack indicates reload was rolled back
	ReloadStatusRolledBack ReloadStatus = "rolled_back"
)

// ReloadEvent represents a reload event in history
type ReloadEvent struct {
	// Timestamp is when the event occurred
	Timestamp time.Time `json:"timestamp"`
	// PluginName is the plugin involved
	PluginName string `json:"plugin_name"`
	// OldVersion is the previous version
	OldVersion string `json:"old_version"`
	// NewVersion is the new version
	NewVersion string `json:"new_version"`
	// Duration is how long the reload took
	Duration time.Duration `json:"duration"`
	// Status is the final status
	Status ReloadStatus `json:"status"`
	// Error contains any error message
	Error string `json:"error,omitempty"`
	// StatePreserved indicates if state was preserved
	StatePreserved bool `json:"state_preserved"`
	// RolledBack indicates if a rollback occurred
	RolledBack bool `json:"rolled_back"`
}

// ReloadStrategy defines the strategy for reloading plugins
type ReloadStrategy interface {
	// PrepareReload prepares for reload operation
	PrepareReload(ctx context.Context, pluginName string) error
	// ExecuteReload performs the reload operation
	ExecuteReload(ctx context.Context, reload *ReloadContext) error
	// ValidateReload validates the reload was successful
	ValidateReload(ctx context.Context, reload *ReloadContext) error
	// Rollback reverts to the previous version
	Rollback(ctx context.Context, reload *ReloadContext) error
}

// DefaultReloadStrategy implements the default reload strategy
type DefaultReloadStrategy struct {
	manager      *manager.Manager
	stateStore   StateStore
	versionMgr   *VersionManager
	backupMgr    *BackupManager
	healthCheck  HealthChecker
}

// NewHotReloadManager creates a new hot reload manager
func NewHotReloadManager(
	mgr *manager.Manager,
	config *HotReloadConfig,
) (*HotReloadManager, error) {
	if config == nil {
		config = DefaultHotReloadConfig()
	}

	// Create file watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create file watcher: %w", err)
	}

	// Create context for lifecycle management
	ctx, cancel := context.WithCancel(context.Background())

	// Create version manager
	versionMgr := NewVersionManager()

	// Create state store
	stateStore := NewStateStore()

	// Create backup manager
	backupMgr := NewBackupManager(config.BackupDirectory, config.MaxBackups)

	// Create default reload strategy
	strategy := &DefaultReloadStrategy{
		manager:     mgr,
		stateStore:  stateStore,
		versionMgr:  versionMgr,
		backupMgr:   backupMgr,
		healthCheck: NewHealthChecker(),
	}

	hrm := &HotReloadManager{
		manager:          mgr,
		versionManager:   versionMgr,
		stateStore:       stateStore,
		watcher:          watcher,
		reloadStrategy:   strategy,
		watchPaths:       make(map[string]WatchConfig),
		activeReloads:    make(map[string]*ReloadContext),
		config:           config,
		ctx:              ctx,
		cancel:           cancel,
		reloadHistory:    []ReloadEvent{},
		maxHistorySize:   100,
		rollbackEnabled:  config.EnableRollback,
		metricsCollector: NewReloadMetrics(),
	}

	// Note: Watch paths are not added automatically during construction
	// Call AddWatchPath() manually or use Start() which will add configured paths

	return hrm, nil
}

// DefaultHotReloadConfig returns default hot reload configuration
func DefaultHotReloadConfig() *HotReloadConfig {
	return &HotReloadConfig{
		EnableHotReload:         true,
		WatchInterval:           5 * time.Second,
		ReloadTimeout:           30 * time.Second,
		GracefulShutdownTimeout: 10 * time.Second,
		StatePreservation:       true,
		EnableRollback:          true,
		MaxConcurrentReloads:    2,
		PluginPaths:             []string{"./plugins"},
		BackupDirectory:         "./plugin_backups",
		MaxBackups:              5,
	}
}

// Start begins watching for plugin changes
func (hrm *HotReloadManager) Start() error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	if !hrm.config.EnableHotReload {
		return fmt.Errorf("hot reload is disabled")
	}

	// Add configured plugin paths to watcher
	for _, path := range hrm.config.PluginPaths {
		// Only add if path exists
		if _, err := os.Stat(path); err == nil {
			config := WatchConfig{
				Path:       path,
				Pattern:    "*.so",
				AutoReload: true,
				Debounce:   2 * time.Second,
			}

			// Add to watcher
			if err := hrm.watcher.Add(path); err == nil {
				hrm.watchPaths[path] = config
			}
		}
	}

	// Start file watcher goroutine
	go hrm.watchLoop()

	return nil
}

// Stop stops the hot reload manager
func (hrm *HotReloadManager) Stop() error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	// Cancel context to stop watch loop
	hrm.cancel()

	// Close watcher
	if err := hrm.watcher.Close(); err != nil {
		return fmt.Errorf("failed to close watcher: %w", err)
	}

	// Wait for active reloads to complete or timeout
	timeout := time.After(hrm.config.ReloadTimeout)
	for len(hrm.activeReloads) > 0 {
		select {
		case <-timeout:
			return fmt.Errorf("timeout waiting for active reloads to complete")
		default:
			time.Sleep(100 * time.Millisecond)
		}
	}

	return nil
}

// ReloadPlugin manually triggers a plugin reload
func (hrm *HotReloadManager) ReloadPlugin(pluginName string) error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	// Check if reload is already in progress
	if _, exists := hrm.activeReloads[pluginName]; exists {
		return fmt.Errorf("reload already in progress for plugin '%s'", pluginName)
	}

	// Check concurrent reload limit
	if len(hrm.activeReloads) >= hrm.config.MaxConcurrentReloads {
		return fmt.Errorf("maximum concurrent reloads (%d) reached", hrm.config.MaxConcurrentReloads)
	}

	// Get plugin from manager
	plugin, err := hrm.manager.Get(pluginName)
	if err != nil {
		return fmt.Errorf("plugin '%s' not found: %w", pluginName, err)
	}

	// Create reload context
	reloadCtx := &ReloadContext{
		PluginName: pluginName,
		OldVersion: plugin.Version(),
		StartTime:  time.Now(),
		Status:     ReloadStatusPending,
	}

	// Add to active reloads
	hrm.activeReloads[pluginName] = reloadCtx

	// Execute reload asynchronously
	go hrm.executeReload(reloadCtx)

	return nil
}

// executeReload performs the actual reload operation
func (hrm *HotReloadManager) executeReload(reloadCtx *ReloadContext) {
	defer func() {
		hrm.mu.Lock()
		delete(hrm.activeReloads, reloadCtx.PluginName)
		hrm.addToHistory(reloadCtx)
		hrm.mu.Unlock()
	}()

	// Create timeout context
	ctx, cancel := context.WithTimeout(hrm.ctx, hrm.config.ReloadTimeout)
	defer cancel()

	// Update status
	reloadCtx.Status = ReloadStatusInProgress
	hrm.metricsCollector.RecordReloadStart(reloadCtx.PluginName)

	// Step 1: Preserve state if enabled
	if hrm.config.StatePreservation {
		reloadCtx.Status = ReloadStatusPreservingState
		state, err := hrm.preserveState(ctx, reloadCtx.PluginName)
		if err != nil {
			reloadCtx.Error = fmt.Errorf("failed to preserve state: %w", err)
			reloadCtx.Status = ReloadStatusFailed
			hrm.metricsCollector.RecordReloadFailure(reloadCtx.PluginName, "state_preservation")
			return
		}
		reloadCtx.State = state
	}

	// Step 2: Prepare reload
	if err := hrm.reloadStrategy.PrepareReload(ctx, reloadCtx.PluginName); err != nil {
		reloadCtx.Error = fmt.Errorf("failed to prepare reload: %w", err)
		reloadCtx.Status = ReloadStatusFailed
		hrm.metricsCollector.RecordReloadFailure(reloadCtx.PluginName, "preparation")
		return
	}

	// Step 3: Execute reload
	reloadCtx.Status = ReloadStatusShuttingDown
	if err := hrm.reloadStrategy.ExecuteReload(ctx, reloadCtx); err != nil {
		reloadCtx.Error = fmt.Errorf("failed to execute reload: %w", err)
		reloadCtx.Status = ReloadStatusFailed
		hrm.metricsCollector.RecordReloadFailure(reloadCtx.PluginName, "execution")

		// Attempt rollback if enabled
		if hrm.rollbackEnabled {
			hrm.attemptRollback(ctx, reloadCtx)
		}
		return
	}

	// Step 4: Restore state if preserved
	if hrm.config.StatePreservation && reloadCtx.State != nil {
		reloadCtx.Status = ReloadStatusRestoringState
		if err := hrm.restoreState(ctx, reloadCtx.PluginName, reloadCtx.State); err != nil {
			reloadCtx.Error = fmt.Errorf("failed to restore state: %w", err)
			reloadCtx.Status = ReloadStatusFailed
			hrm.metricsCollector.RecordReloadFailure(reloadCtx.PluginName, "state_restoration")

			// Attempt rollback
			if hrm.rollbackEnabled {
				hrm.attemptRollback(ctx, reloadCtx)
			}
			return
		}
	}

	// Step 5: Validate reload
	reloadCtx.Status = ReloadStatusValidating
	if err := hrm.reloadStrategy.ValidateReload(ctx, reloadCtx); err != nil {
		reloadCtx.Error = fmt.Errorf("validation failed: %w", err)
		reloadCtx.Status = ReloadStatusFailed
		hrm.metricsCollector.RecordReloadFailure(reloadCtx.PluginName, "validation")

		// Attempt rollback
		if hrm.rollbackEnabled {
			hrm.attemptRollback(ctx, reloadCtx)
		}
		return
	}

	// Success
	reloadCtx.Status = ReloadStatusCompleted
	duration := time.Since(reloadCtx.StartTime)
	hrm.metricsCollector.RecordReloadSuccess(reloadCtx.PluginName, duration)

	// Update version in version manager
	_ = hrm.versionManager.RecordVersion(reloadCtx.PluginName, reloadCtx.NewVersion)
}

// preserveState preserves the current state of a plugin
func (hrm *HotReloadManager) preserveState(ctx context.Context, pluginName string) (PluginState, error) {
	plugin, err := hrm.manager.Get(pluginName)
	if err != nil {
		return nil, fmt.Errorf("failed to get plugin: %w", err)
	}

	// Get plugin as ExtendedPlugin for state access
	extPlugin, ok := plugin.(plugins.ExtendedPlugin)
	if !ok {
		return nil, fmt.Errorf("plugin does not support state preservation")
	}

	// Get current status which may contain state
	status := extPlugin.Status()

	// Create plugin state
	state := NewPluginState()
	if defaultState, ok := state.(*DefaultPluginState); ok {
		defaultState.Version = extPlugin.Version()
		defaultState.Timestamp = time.Now()
		defaultState.Data = status.Metrics // Store metrics as state data
	}

	// Store in state store
	if err := hrm.stateStore.SaveState(pluginName, state); err != nil {
		return nil, fmt.Errorf("failed to save state: %w", err)
	}

	return state, nil
}

// restoreState restores preserved state to a plugin
func (hrm *HotReloadManager) restoreState(ctx context.Context, pluginName string, state PluginState) error {
	plugin, err := hrm.manager.Get(pluginName)
	if err != nil {
		return fmt.Errorf("failed to get plugin: %w", err)
	}

	// Get plugin as ExtendedPlugin
	extPlugin, ok := plugin.(plugins.ExtendedPlugin)
	if !ok {
		return fmt.Errorf("plugin does not support state restoration")
	}

	// Restore state via re-initialization with preserved config
	if stateData, ok := state.GetData().(map[string]interface{}); ok {
		// Convert state data to plugin config
		config := plugins.PluginConfig{
			Name:     pluginName,
			Version:  extPlugin.Version(),
			Enabled:  true,
			Settings: convertToStringMap(stateData),
		}

		// Re-initialize with preserved state
		if err := extPlugin.Initialize(ctx, config); err != nil {
			return fmt.Errorf("failed to restore state: %w", err)
		}
	}

	return nil
}

// attemptRollback attempts to rollback to the previous plugin version
func (hrm *HotReloadManager) attemptRollback(ctx context.Context, reloadCtx *ReloadContext) {
	reloadCtx.Status = ReloadStatusRolledBack

	if err := hrm.reloadStrategy.Rollback(ctx, reloadCtx); err != nil {
		// Rollback failed - critical error
		reloadCtx.Error = fmt.Errorf("rollback failed: %w (original error: %v)", err, reloadCtx.Error)
		hrm.metricsCollector.RecordRollbackFailure(reloadCtx.PluginName)
	} else {
		hrm.metricsCollector.RecordRollbackSuccess(reloadCtx.PluginName)
	}
}

// watchLoop monitors file changes and triggers reloads
func (hrm *HotReloadManager) watchLoop() {
	debounceTimers := make(map[string]*time.Timer)

	for {
		select {
		case <-hrm.ctx.Done():
			return

		case event, ok := <-hrm.watcher.Events:
			if !ok {
				return
			}

			// Handle file change event
			hrm.handleFileChange(event, debounceTimers)

		case err, ok := <-hrm.watcher.Errors:
			if !ok {
				return
			}
			// Log watcher error
			hrm.metricsCollector.RecordWatchError(err.Error())
		}
	}
}

// handleFileChange handles a file change event
func (hrm *HotReloadManager) handleFileChange(event fsnotify.Event, timers map[string]*time.Timer) {
	// Check if this is a write or create event
	if event.Op&fsnotify.Write == 0 && event.Op&fsnotify.Create == 0 {
		return
	}

	// Find matching watch config
	for _, config := range hrm.watchPaths {
		if matched, _ := filepath.Match(filepath.Join(config.Path, config.Pattern), event.Name); matched {
			// Check if auto-reload is enabled
			if !config.AutoReload {
				continue
			}

			// Cancel existing debounce timer
			if timer, exists := timers[config.PluginName]; exists {
				timer.Stop()
			}

			// Create new debounce timer
			timers[config.PluginName] = time.AfterFunc(config.Debounce, func() {
				// Trigger reload
				if err := hrm.ReloadPlugin(config.PluginName); err != nil {
					hrm.metricsCollector.RecordAutoReloadFailure(config.PluginName)
				}
			})

			break
		}
	}
}

// AddWatchPath adds a path to watch for changes
func (hrm *HotReloadManager) AddWatchPath(path, pattern string, autoReload bool) error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	// Create watch config
	config := WatchConfig{
		Path:       path,
		Pattern:    pattern,
		AutoReload: autoReload,
		Debounce:   2 * time.Second,
	}

	// Add to watcher
	if err := hrm.watcher.Add(path); err != nil {
		return fmt.Errorf("failed to add watch path: %w", err)
	}

	// Store config
	hrm.watchPaths[path] = config

	return nil
}

// RemoveWatchPath removes a watch path
func (hrm *HotReloadManager) RemoveWatchPath(path string) error {
	hrm.mu.Lock()
	defer hrm.mu.Unlock()

	// Remove from watcher
	if err := hrm.watcher.Remove(path); err != nil {
		return fmt.Errorf("failed to remove watch path: %w", err)
	}

	// Remove config
	delete(hrm.watchPaths, path)

	return nil
}

// GetReloadHistory returns the reload history
func (hrm *HotReloadManager) GetReloadHistory() []ReloadEvent {
	hrm.mu.RLock()
	defer hrm.mu.RUnlock()

	// Return copy of history
	history := make([]ReloadEvent, len(hrm.reloadHistory))
	copy(history, hrm.reloadHistory)
	return history
}

// addToHistory adds a reload event to history
func (hrm *HotReloadManager) addToHistory(reloadCtx *ReloadContext) {
	event := ReloadEvent{
		Timestamp:      reloadCtx.StartTime,
		PluginName:     reloadCtx.PluginName,
		OldVersion:     reloadCtx.OldVersion,
		NewVersion:     reloadCtx.NewVersion,
		Duration:       time.Since(reloadCtx.StartTime),
		Status:         reloadCtx.Status,
		StatePreserved: reloadCtx.State != nil,
		RolledBack:     reloadCtx.Status == ReloadStatusRolledBack,
	}

	if reloadCtx.Error != nil {
		event.Error = reloadCtx.Error.Error()
	}

	// Add to history
	hrm.reloadHistory = append(hrm.reloadHistory, event)

	// Trim history if needed
	if len(hrm.reloadHistory) > hrm.maxHistorySize {
		hrm.reloadHistory = hrm.reloadHistory[1:]
	}
}

// GetMetrics returns reload metrics
func (hrm *HotReloadManager) GetMetrics() map[string]interface{} {
	hrm.mu.RLock()
	defer hrm.mu.RUnlock()

	return hrm.metricsCollector.GetMetrics()
}

// convertToStringMap converts map[string]interface{} to map[string]string
func convertToStringMap(data map[string]interface{}) map[string]string {
	result := make(map[string]string)
	for k, v := range data {
		if str, ok := v.(string); ok {
			result[k] = str
		} else {
			// Convert to JSON string for complex types
			if bytes, err := json.Marshal(v); err == nil {
				result[k] = string(bytes)
			} else {
				// Log marshaling error to prevent silent data loss
				log.Printf("Warning: failed to marshal key '%s' to JSON: %v", k, err)
			}
		}
	}
	return result
}

// PrepareReload prepares for reload operation
func (s *DefaultReloadStrategy) PrepareReload(ctx context.Context, pluginName string) error {
	// Verify plugin exists
	if _, err := s.manager.Get(pluginName); err != nil {
		return fmt.Errorf("plugin not found: %w", err)
	}

	// Create backup of current plugin
	if err := s.backupMgr.CreateBackup(pluginName); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	return nil
}

// ExecuteReload performs the reload operation
func (s *DefaultReloadStrategy) ExecuteReload(ctx context.Context, reload *ReloadContext) error {
	// Stop current plugin
	if err := s.manager.Stop(reload.PluginName); err != nil {
		return fmt.Errorf("failed to stop plugin: %w", err)
	}

	// Wait for graceful shutdown
	time.Sleep(2 * time.Second)

	// Unregister old version
	if err := s.manager.Unregister(reload.PluginName); err != nil {
		return fmt.Errorf("failed to unregister old version: %w", err)
	}

	// Load new version (would involve reloading the plugin binary)
	// This is a placeholder - actual implementation would reload the .so file

	// Re-register and start new version
	if err := s.manager.Start(reload.PluginName); err != nil {
		return fmt.Errorf("failed to start new version: %w", err)
	}

	// Update version info
	reload.NewVersion = s.versionMgr.GetLatestVersion(reload.PluginName)

	return nil
}

// ValidateReload validates the reload was successful
func (s *DefaultReloadStrategy) ValidateReload(ctx context.Context, reload *ReloadContext) error {
	// Perform health check
	healthy, err := s.healthCheck.CheckHealth(ctx, reload.PluginName)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	if !healthy {
		return fmt.Errorf("plugin is not healthy after reload")
	}

	// Verify version change
	plugin, err := s.manager.Get(reload.PluginName)
	if err != nil {
		return fmt.Errorf("failed to get plugin after reload: %w", err)
	}

	currentVersion := plugin.Version()
	if currentVersion == reload.OldVersion {
		return fmt.Errorf("version did not change (still %s)", reload.OldVersion)
	}

	return nil
}

// Rollback reverts to the previous version
func (s *DefaultReloadStrategy) Rollback(ctx context.Context, reload *ReloadContext) error {
	// Stop current (failed) version
	_ = s.manager.Stop(reload.PluginName)

	// Restore from backup
	if err := s.backupMgr.RestoreBackup(reload.PluginName); err != nil {
		return fmt.Errorf("failed to restore backup: %w", err)
	}

	// Re-register and start old version
	if err := s.manager.Start(reload.PluginName); err != nil {
		return fmt.Errorf("failed to start restored version: %w", err)
	}

	// Restore preserved state if available
	if reload.State != nil {
		if err := s.stateStore.RestoreState(reload.PluginName, reload.State); err != nil {
			return fmt.Errorf("failed to restore state: %w", err)
		}
	}

	return nil
}