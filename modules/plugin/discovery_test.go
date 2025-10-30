package plugin

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestDiscoverPlugins tests the main discovery function
func TestDiscoverPlugins(t *testing.T) {
	// Get testdata directory
	testdataDir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatalf("failed to get testdata path: %v", err)
	}

	// Create mock executables
	mockExec1 := filepath.Join(testdataDir, "test-generator")
	mockExec2 := filepath.Join(testdataDir, "transformer-binary")

	if err := os.WriteFile(mockExec1, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create mock executable: %v", err)
	}
	defer os.Remove(mockExec1)

	if err := os.WriteFile(mockExec2, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create mock executable: %v", err)
	}
	defer os.Remove(mockExec2)

	config := &ManagerConfig{
		PluginDirs:    []string{testdataDir},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	result, err := DiscoverPlugins(config)
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	// Should find 2 valid plugins
	if result.GetValidCount() != 2 {
		t.Errorf("expected 2 valid plugins, got %d", result.GetValidCount())
	}

	// Should have 1 invalid plugin (invalid-plugin.plugin.json)
	if result.GetErrorCount() != 1 {
		t.Errorf("expected 1 invalid plugin, got %d", result.GetErrorCount())
	}

	// Should have skipped non-plugin files
	if len(result.SkippedPaths) == 0 {
		t.Error("expected some skipped paths")
	}
}

// TestDiscoverPluginsDisabled tests discovery when plugin system is disabled
func TestDiscoverPluginsDisabled(t *testing.T) {
	config := &ManagerConfig{
		PluginDirs:    []string{"./testdata"},
		Enabled:       false,
		MaxPlugins:    100,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	result, err := DiscoverPlugins(config)
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	if result.GetValidCount() != 0 {
		t.Errorf("expected 0 plugins when disabled, got %d", result.GetValidCount())
	}
}

// TestDiscoverPluginsNonExistentDirectory tests discovery with missing directory
func TestDiscoverPluginsNonExistentDirectory(t *testing.T) {
	config := &ManagerConfig{
		PluginDirs:    []string{"/non/existent/directory"},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	result, err := DiscoverPlugins(config)
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	// Should return empty result, not error
	if result.GetValidCount() != 0 {
		t.Errorf("expected 0 plugins from non-existent directory, got %d", result.GetValidCount())
	}
}

// TestDiscoverPluginsMultipleDirectories tests discovery across multiple directories
func TestDiscoverPluginsMultipleDirectories(t *testing.T) {
	// Create temporary directories
	tempDir1, err := os.MkdirTemp("", "plugins1-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir1)

	tempDir2, err := os.MkdirTemp("", "plugins2-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir2)

	// Create plugin in first directory
	metadata1 := `{
		"name": "plugin1",
		"version": "1.0.0",
		"entry_point": "plugin1-exec"
	}`
	if err := os.WriteFile(filepath.Join(tempDir1, "plugin1.plugin.json"), []byte(metadata1), 0644); err != nil {
		t.Fatalf("failed to write metadata: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tempDir1, "plugin1-exec"), []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to write executable: %v", err)
	}

	// Create plugin in second directory
	metadata2 := `{
		"name": "plugin2",
		"version": "2.0.0",
		"entry_point": "plugin2-exec"
	}`
	if err := os.WriteFile(filepath.Join(tempDir2, "plugin2.plugin.json"), []byte(metadata2), 0644); err != nil {
		t.Fatalf("failed to write metadata: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tempDir2, "plugin2-exec"), []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to write executable: %v", err)
	}

	config := &ManagerConfig{
		PluginDirs:    []string{tempDir1, tempDir2},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	result, err := DiscoverPlugins(config)
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	if result.GetValidCount() != 2 {
		t.Errorf("expected 2 plugins from 2 directories, got %d", result.GetValidCount())
	}
}

// TestLoadPluginMetadata tests metadata file parsing
func TestLoadPluginMetadata(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		expectErr bool
	}{
		{
			name: "valid metadata",
			content: `{
				"name": "test-plugin",
				"version": "1.0.0",
				"author": "Test Author",
				"description": "Test description",
				"capabilities": ["generator"],
				"entry_point": "test-exec"
			}`,
			expectErr: false,
		},
		{
			name: "missing name",
			content: `{
				"version": "1.0.0",
				"entry_point": "test-exec"
			}`,
			expectErr: true,
		},
		{
			name: "missing version",
			content: `{
				"name": "test-plugin",
				"entry_point": "test-exec"
			}`,
			expectErr: true,
		},
		{
			name: "missing entry_point",
			content: `{
				"name": "test-plugin",
				"version": "1.0.0"
			}`,
			expectErr: true,
		},
		{
			name:      "invalid json",
			content:   `{invalid json}`,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp file
			tmpFile, err := os.CreateTemp("", "metadata-*.json")
			if err != nil {
				t.Fatalf("failed to create temp file: %v", err)
			}
			defer os.Remove(tmpFile.Name())

			if _, err := tmpFile.WriteString(tt.content); err != nil {
				t.Fatalf("failed to write temp file: %v", err)
			}
			tmpFile.Close()

			// Test loading
			metadata, err := loadPluginMetadata(tmpFile.Name())

			if tt.expectErr && err == nil {
				t.Error("expected error but got none")
			}

			if !tt.expectErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.expectErr && metadata == nil {
				t.Error("expected metadata but got nil")
			}
		})
	}
}

// TestIsPluginAllowed tests whitelist/blacklist filtering
func TestIsPluginAllowed(t *testing.T) {
	tests := []struct {
		name     string
		plugin   string
		config   *ManagerConfig
		expected bool
	}{
		{
			name:   "empty whitelist and blacklist",
			plugin: "test-plugin",
			config: &ManagerConfig{
				AllowedPlugins: []string{},
				BlockedPlugins: []string{},
			},
			expected: true,
		},
		{
			name:   "in whitelist",
			plugin: "test-plugin",
			config: &ManagerConfig{
				AllowedPlugins: []string{"test-plugin", "other-plugin"},
				BlockedPlugins: []string{},
			},
			expected: true,
		},
		{
			name:   "not in whitelist",
			plugin: "test-plugin",
			config: &ManagerConfig{
				AllowedPlugins: []string{"other-plugin"},
				BlockedPlugins: []string{},
			},
			expected: false,
		},
		{
			name:   "in blacklist",
			plugin: "test-plugin",
			config: &ManagerConfig{
				AllowedPlugins: []string{},
				BlockedPlugins: []string{"test-plugin"},
			},
			expected: false,
		},
		{
			name:   "in both whitelist and blacklist",
			plugin: "test-plugin",
			config: &ManagerConfig{
				AllowedPlugins: []string{"test-plugin"},
				BlockedPlugins: []string{"test-plugin"},
			},
			expected: false, // Blacklist takes precedence
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPluginAllowed(tt.plugin, tt.config)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestDiscoveryResultFindPluginByName tests finding plugins by name
func TestDiscoveryResultFindPluginByName(t *testing.T) {
	result := &DiscoveryResult{
		ValidPlugins: []*PluginMetadata{
			{Name: "plugin1", Version: "1.0.0"},
			{Name: "plugin2", Version: "2.0.0"},
			{Name: "plugin3", Version: "3.0.0"},
		},
	}

	// Find existing plugin
	plugin := result.FindPluginByName("plugin2")
	if plugin == nil {
		t.Fatal("expected to find plugin2")
	}
	if plugin.Version != "2.0.0" {
		t.Errorf("expected version 2.0.0, got %s", plugin.Version)
	}

	// Find non-existent plugin
	plugin = result.FindPluginByName("non-existent")
	if plugin != nil {
		t.Error("expected nil for non-existent plugin")
	}
}

// TestDiscoveryResultHasErrors tests error detection
func TestDiscoveryResultHasErrors(t *testing.T) {
	// No errors
	result := &DiscoveryResult{
		InvalidPlugins: make(map[string]error),
	}
	if result.HasErrors() {
		t.Error("expected HasErrors to be false with no errors")
	}

	// With errors
	result.InvalidPlugins["plugin1"] = os.ErrNotExist
	if !result.HasErrors() {
		t.Error("expected HasErrors to be true with errors")
	}
}

// TestDiscoveryResultSummary tests summary generation
func TestDiscoveryResultSummary(t *testing.T) {
	result := &DiscoveryResult{
		PluginsFound: 5,
		ValidPlugins: []*PluginMetadata{
			{Name: "plugin1"},
			{Name: "plugin2"},
		},
		InvalidPlugins: map[string]error{
			"bad-plugin": os.ErrInvalid,
		},
		SkippedPaths: []string{"file1.txt", "file2.txt"},
	}

	summary := result.Summary()
	if summary == "" {
		t.Error("expected non-empty summary")
	}

	// Summary should mention all counts
	if result.GetValidCount() != 2 {
		t.Errorf("expected 2 valid plugins, got %d", result.GetValidCount())
	}
	if result.GetErrorCount() != 1 {
		t.Errorf("expected 1 error, got %d", result.GetErrorCount())
	}
}

// TestDiscoverInDirectoryNotADirectory tests error when path is not a directory
func TestDiscoverInDirectoryNotADirectory(t *testing.T) {
	// Create a regular file
	tmpFile, err := os.CreateTemp("", "not-a-dir-")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	config := &ManagerConfig{
		PluginDirs:    []string{tmpFile.Name()},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	result := &DiscoveryResult{
		ValidPlugins:   make([]*PluginMetadata, 0),
		InvalidPlugins: make(map[string]error),
		SkippedPaths:   make([]string, 0),
	}

	err = discoverInDirectory(tmpFile.Name(), config, result)
	if err == nil {
		t.Error("expected error when path is not a directory")
	}
}

// TestDiscoverPluginsWithMissingExecutable tests handling of missing executables
func TestDiscoverPluginsWithMissingExecutable(t *testing.T) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "plugins-test-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create metadata file but no executable
	metadata := `{
		"name": "missing-exec-plugin",
		"version": "1.0.0",
		"entry_point": "non-existent-executable"
	}`
	if err := os.WriteFile(filepath.Join(tempDir, "plugin.plugin.json"), []byte(metadata), 0644); err != nil {
		t.Fatalf("failed to write metadata: %v", err)
	}

	config := &ManagerConfig{
		PluginDirs:    []string{tempDir},
		Enabled:       true,
		MaxPlugins:    100,
		LoadTimeout:   30 * time.Second,
		PluginTimeout: 10 * time.Second,
	}

	result, err := DiscoverPlugins(config)
	if err != nil {
		t.Fatalf("DiscoverPlugins failed: %v", err)
	}

	// Should be marked as invalid
	if result.GetValidCount() != 0 {
		t.Errorf("expected 0 valid plugins, got %d", result.GetValidCount())
	}

	if result.GetErrorCount() != 1 {
		t.Errorf("expected 1 invalid plugin, got %d", result.GetErrorCount())
	}
}
