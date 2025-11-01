package reload

import (
	"context"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins/manager"
)

func TestNewHotReloadManager(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	if hrm == nil {
		t.Fatal("Expected non-nil hot reload manager")
	}

	if hrm.config != config {
		t.Error("Config not set correctly")
	}

	if hrm.manager != mgr {
		t.Error("Manager not set correctly")
	}

	if hrm.versionManager == nil {
		t.Error("Version manager not initialized")
	}

	if hrm.stateStore == nil {
		t.Error("State store not initialized")
	}

	if hrm.watcher == nil {
		t.Error("Watcher not initialized")
	}
}

func TestDefaultHotReloadConfig(t *testing.T) {
	config := DefaultHotReloadConfig()

	if !config.EnableHotReload {
		t.Error("Expected EnableHotReload to be true")
	}

	if config.WatchInterval != 5*time.Second {
		t.Errorf("Expected WatchInterval to be 5s, got %v", config.WatchInterval)
	}

	if config.ReloadTimeout != 30*time.Second {
		t.Errorf("Expected ReloadTimeout to be 30s, got %v", config.ReloadTimeout)
	}

	if config.GracefulShutdownTimeout != 10*time.Second {
		t.Errorf("Expected GracefulShutdownTimeout to be 10s, got %v", config.GracefulShutdownTimeout)
	}

	if !config.StatePreservation {
		t.Error("Expected StatePreservation to be true")
	}

	if !config.EnableRollback {
		t.Error("Expected EnableRollback to be true")
	}

	if config.MaxConcurrentReloads != 2 {
		t.Errorf("Expected MaxConcurrentReloads to be 2, got %d", config.MaxConcurrentReloads)
	}

	if config.MaxBackups != 5 {
		t.Errorf("Expected MaxBackups to be 5, got %d", config.MaxBackups)
	}
}

func TestHotReloadManager_Start(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	err = hrm.Start()
	if err != nil {
		t.Fatalf("Failed to start hot reload manager: %v", err)
	}

	// Stop immediately
	err = hrm.Stop()
	if err != nil {
		t.Fatalf("Failed to stop hot reload manager: %v", err)
	}
}

func TestHotReloadManager_StartDisabled(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()
	config.EnableHotReload = false

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	err = hrm.Start()
	if err == nil {
		t.Error("Expected error when starting with hot reload disabled")
	}
}

func TestHotReloadManager_AddWatchPath(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	// Create a temporary directory for testing
	tempDir := t.TempDir()

	err = hrm.AddWatchPath(tempDir, "*.so", true)
	if err != nil {
		t.Fatalf("Failed to add watch path: %v", err)
	}

	// Verify path was added
	hrm.mu.RLock()
	_, exists := hrm.watchPaths[tempDir]
	hrm.mu.RUnlock()

	if !exists {
		t.Error("Watch path not added")
	}
}

func TestHotReloadManager_RemoveWatchPath(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	tempDir := t.TempDir()

	// Add path
	err = hrm.AddWatchPath(tempDir, "*.so", true)
	if err != nil {
		t.Fatalf("Failed to add watch path: %v", err)
	}

	// Remove path
	err = hrm.RemoveWatchPath(tempDir)
	if err != nil {
		t.Fatalf("Failed to remove watch path: %v", err)
	}

	// Verify path was removed
	hrm.mu.RLock()
	_, exists := hrm.watchPaths[tempDir]
	hrm.mu.RUnlock()

	if exists {
		t.Error("Watch path not removed")
	}
}

func TestHotReloadManager_GetReloadHistory(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	// Initially empty
	history := hrm.GetReloadHistory()
	if len(history) != 0 {
		t.Errorf("Expected empty history, got %d events", len(history))
	}

	// Add a test event
	reloadCtx := &ReloadContext{
		PluginName: "test-plugin",
		OldVersion: "1.0.0",
		NewVersion: "1.1.0",
		StartTime:  time.Now(),
		Status:     ReloadStatusCompleted,
	}

	hrm.mu.Lock()
	hrm.addToHistory(reloadCtx)
	hrm.mu.Unlock()

	// Verify history
	history = hrm.GetReloadHistory()
	if len(history) != 1 {
		t.Errorf("Expected 1 event in history, got %d", len(history))
	}

	if history[0].PluginName != "test-plugin" {
		t.Errorf("Expected plugin name 'test-plugin', got '%s'", history[0].PluginName)
	}

	if history[0].OldVersion != "1.0.0" {
		t.Errorf("Expected old version '1.0.0', got '%s'", history[0].OldVersion)
	}

	if history[0].NewVersion != "1.1.0" {
		t.Errorf("Expected new version '1.1.0', got '%s'", history[0].NewVersion)
	}

	if history[0].Status != ReloadStatusCompleted {
		t.Errorf("Expected status 'completed', got '%s'", history[0].Status)
	}
}

func TestHotReloadManager_GetMetrics(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	metrics := hrm.GetMetrics()
	if metrics == nil {
		t.Fatal("Expected non-nil metrics")
	}

	// Check for expected metric keys
	expectedKeys := []string{
		"total_reloads",
		"total_successes",
		"total_failures",
		"total_rollbacks",
		"success_rate",
	}

	for _, key := range expectedKeys {
		if _, exists := metrics[key]; !exists {
			t.Errorf("Expected metric key '%s' not found", key)
		}
	}
}

func TestReloadStatus_String(t *testing.T) {
	tests := []struct {
		status   ReloadStatus
		expected string
	}{
		{ReloadStatusPending, "pending"},
		{ReloadStatusInProgress, "in_progress"},
		{ReloadStatusCompleted, "completed"},
		{ReloadStatusFailed, "failed"},
		{ReloadStatusRolledBack, "rolled_back"},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(tt.status))
			}
		})
	}
}

func TestDefaultReloadStrategy_PrepareReload(t *testing.T) {
	mgr := manager.New(nil)
	versionMgr := NewVersionManager()
	stateStore := NewStateStore()
	backupDir := t.TempDir()
	backupMgr := NewBackupManager(backupDir, 5)
	healthCheck := NewHealthChecker()

	strategy := &DefaultReloadStrategy{
		manager:     mgr,
		stateStore:  stateStore,
		versionMgr:  versionMgr,
		backupMgr:   backupMgr,
		healthCheck: healthCheck,
	}

	ctx := context.Background()

	// Test with non-existent plugin
	err := strategy.PrepareReload(ctx, "non-existent")
	if err == nil {
		t.Error("Expected error for non-existent plugin")
	}
}

func TestDefaultReloadStrategy_ValidateReload(t *testing.T) {
	mgr := manager.New(nil)
	versionMgr := NewVersionManager()
	stateStore := NewStateStore()
	backupDir := t.TempDir()
	backupMgr := NewBackupManager(backupDir, 5)
	healthCheck := NewHealthChecker()

	strategy := &DefaultReloadStrategy{
		manager:     mgr,
		stateStore:  stateStore,
		versionMgr:  versionMgr,
		backupMgr:   backupMgr,
		healthCheck: healthCheck,
	}

	ctx := context.Background()
	reloadCtx := &ReloadContext{
		PluginName: "test-plugin",
		OldVersion: "1.0.0",
		NewVersion: "1.1.0",
	}

	// This will fail because plugin doesn't exist
	err := strategy.ValidateReload(ctx, reloadCtx)
	if err == nil {
		t.Error("Expected error for non-existent plugin")
	}
}

func TestConvertToStringMap(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]interface{}
		expected map[string]string
	}{
		{
			name: "string values",
			input: map[string]interface{}{
				"key1": "value1",
				"key2": "value2",
			},
			expected: map[string]string{
				"key1": "value1",
				"key2": "value2",
			},
		},
		{
			name: "mixed types",
			input: map[string]interface{}{
				"string": "value",
				"number": 42,
				"bool":   true,
			},
			expected: map[string]string{
				"string": "value",
				"number": "42",
				"bool":   "true",
			},
		},
		{
			name:     "empty map",
			input:    map[string]interface{}{},
			expected: map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertToStringMap(tt.input)

			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d entries, got %d", len(tt.expected), len(result))
			}

			for k, v := range tt.expected {
				if result[k] != v {
					t.Errorf("For key '%s', expected '%s', got '%s'", k, v, result[k])
				}
			}
		})
	}
}

func TestHotReloadManager_ConcurrentReloadLimit(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()
	config.MaxConcurrentReloads = 1 // Set to 1 for testing

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	// Simulate an active reload
	hrm.mu.Lock()
	hrm.activeReloads["plugin1"] = &ReloadContext{
		PluginName: "plugin1",
		Status:     ReloadStatusInProgress,
	}
	hrm.mu.Unlock()

	// Try to start another reload (should fail due to limit)
	err = hrm.ReloadPlugin("plugin2")
	if err == nil {
		t.Error("Expected error when exceeding concurrent reload limit")
	}
}

func TestHotReloadManager_ReloadAlreadyInProgress(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	// Simulate an active reload
	hrm.mu.Lock()
	hrm.activeReloads["test-plugin"] = &ReloadContext{
		PluginName: "test-plugin",
		Status:     ReloadStatusInProgress,
	}
	hrm.mu.Unlock()

	// Try to reload the same plugin again
	err = hrm.ReloadPlugin("test-plugin")
	if err == nil {
		t.Error("Expected error when reload already in progress")
	}
}

func TestHotReloadManager_HistoryLimit(t *testing.T) {
	mgr := manager.New(nil)
	config := DefaultHotReloadConfig()

	hrm, err := NewHotReloadManager(mgr, config)
	if err != nil {
		t.Fatalf("Failed to create hot reload manager: %v", err)
	}

	// Set a small history limit for testing
	hrm.maxHistorySize = 5

	// Add more events than the limit
	for i := 0; i < 10; i++ {
		reloadCtx := &ReloadContext{
			PluginName: "test-plugin",
			OldVersion: "1.0.0",
			NewVersion: "1.1.0",
			StartTime:  time.Now(),
			Status:     ReloadStatusCompleted,
		}

		hrm.mu.Lock()
		hrm.addToHistory(reloadCtx)
		hrm.mu.Unlock()
	}

	// Verify history was trimmed
	history := hrm.GetReloadHistory()
	if len(history) > hrm.maxHistorySize {
		t.Errorf("Expected history size <= %d, got %d", hrm.maxHistorySize, len(history))
	}
}
