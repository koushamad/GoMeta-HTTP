// Package reload provides version management for hot reload capabilities
package reload

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/Masterminds/semver/v3"
)

// VersionManager manages plugin versions and version history
type VersionManager struct {
	mu              sync.RWMutex
	versions        map[string]*VersionInfo
	history         map[string][]*VersionHistoryEntry
	constraints     map[string]*VersionConstraints
	maxHistorySize  int
}

// VersionInfo contains information about a plugin version
type VersionInfo struct {
	// PluginName is the name of the plugin
	PluginName string `json:"plugin_name"`
	// CurrentVersion is the currently active version
	CurrentVersion string `json:"current_version"`
	// PreviousVersion is the previously active version
	PreviousVersion string `json:"previous_version"`
	// AvailableVersions lists all available versions
	AvailableVersions []string `json:"available_versions"`
	// LoadedAt is when the current version was loaded
	LoadedAt time.Time `json:"loaded_at"`
	// LastModified is when the plugin file was last modified
	LastModified time.Time `json:"last_modified"`
	// Checksum is the checksum of the current version
	Checksum string `json:"checksum"`
	// Metadata contains version-specific metadata
	Metadata map[string]string `json:"metadata"`
}

// VersionHistoryEntry represents a version change in history
type VersionHistoryEntry struct {
	// Version is the version string
	Version string `json:"version"`
	// LoadedAt is when this version was loaded
	LoadedAt time.Time `json:"loaded_at"`
	// UnloadedAt is when this version was unloaded
	UnloadedAt *time.Time `json:"unloaded_at,omitempty"`
	// Duration is how long this version was active
	Duration *time.Duration `json:"duration,omitempty"`
	// ReloadReason describes why the version was loaded
	ReloadReason string `json:"reload_reason"`
	// Success indicates if the version loaded successfully
	Success bool `json:"success"`
	// Error contains any error during loading
	Error string `json:"error,omitempty"`
}

// VersionConstraints defines version compatibility constraints
type VersionConstraints struct {
	// MinVersion is the minimum supported version
	MinVersion string `json:"min_version"`
	// MaxVersion is the maximum supported version
	MaxVersion string `json:"max_version"`
	// RequireExact requires an exact version match
	RequireExact bool `json:"require_exact"`
	// AllowPrerelease allows prerelease versions
	AllowPrerelease bool `json:"allow_prerelease"`
	// AllowMajorUpgrade allows major version upgrades
	AllowMajorUpgrade bool `json:"allow_major_upgrade"`
}

// VersionMigration defines a migration between versions
type VersionMigration struct {
	// FromVersion is the source version
	FromVersion string `json:"from_version"`
	// ToVersion is the target version
	ToVersion string `json:"to_version"`
	// MigrationFunc is the function to perform migration
	MigrationFunc func(state interface{}) (interface{}, error) `json:"-"`
	// Description describes what the migration does
	Description string `json:"description"`
	// Reversible indicates if the migration can be reversed
	Reversible bool `json:"reversible"`
	// ReverseFunc is the function to reverse the migration
	ReverseFunc func(state interface{}) (interface{}, error) `json:"-"`
}

// NewVersionManager creates a new version manager
func NewVersionManager() *VersionManager {
	return &VersionManager{
		versions:       make(map[string]*VersionInfo),
		history:        make(map[string][]*VersionHistoryEntry),
		constraints:    make(map[string]*VersionConstraints),
		maxHistorySize: 50,
	}
}

// RecordVersion records a new version for a plugin
func (vm *VersionManager) RecordVersion(pluginName, version string) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	// Validate version format
	if _, err := semver.NewVersion(version); err != nil {
		return fmt.Errorf("invalid version format '%s': %w", version, err)
	}

	// Get or create version info
	info, exists := vm.versions[pluginName]
	if !exists {
		info = &VersionInfo{
			PluginName:         pluginName,
			AvailableVersions:  []string{},
			Metadata:           make(map[string]string),
		}
		vm.versions[pluginName] = info
	}

	// Update version info
	if info.CurrentVersion != "" {
		info.PreviousVersion = info.CurrentVersion

		// Add to history
		vm.addToHistory(pluginName, info.CurrentVersion, "version_update", true)
	}

	info.CurrentVersion = version
	info.LoadedAt = time.Now()

	// Add to available versions if not present
	if !contains(info.AvailableVersions, version) {
		info.AvailableVersions = append(info.AvailableVersions, version)
		sort.Strings(info.AvailableVersions)
	}

	return nil
}

// GetVersionInfo returns version information for a plugin
func (vm *VersionManager) GetVersionInfo(pluginName string) (*VersionInfo, error) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	info, exists := vm.versions[pluginName]
	if !exists {
		return nil, fmt.Errorf("no version information for plugin '%s'", pluginName)
	}

	// Return a copy
	infoCopy := *info
	return &infoCopy, nil
}

// GetLatestVersion returns the latest version for a plugin
func (vm *VersionManager) GetLatestVersion(pluginName string) string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	info, exists := vm.versions[pluginName]
	if !exists || len(info.AvailableVersions) == 0 {
		return ""
	}

	// Parse all versions and find the latest
	var latest *semver.Version
	for _, v := range info.AvailableVersions {
		version, err := semver.NewVersion(v)
		if err != nil {
			continue
		}
		if latest == nil || version.GreaterThan(latest) {
			latest = version
		}
	}

	if latest != nil {
		return latest.String()
	}

	return info.AvailableVersions[len(info.AvailableVersions)-1]
}

// IsVersionCompatible checks if a version is compatible with constraints
func (vm *VersionManager) IsVersionCompatible(pluginName, version string) (bool, error) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	constraints, exists := vm.constraints[pluginName]
	if !exists {
		// No constraints means any version is acceptable
		return true, nil
	}

	// Parse the version
	v, err := semver.NewVersion(version)
	if err != nil {
		return false, fmt.Errorf("invalid version '%s': %w", version, err)
	}

	// Check exact match requirement
	if constraints.RequireExact {
		return version == constraints.MinVersion, nil
	}

	// Check minimum version
	if constraints.MinVersion != "" {
		minVer, err := semver.NewVersion(constraints.MinVersion)
		if err != nil {
			return false, fmt.Errorf("invalid min version constraint: %w", err)
		}
		if v.LessThan(minVer) {
			return false, nil
		}
	}

	// Check maximum version
	if constraints.MaxVersion != "" {
		maxVer, err := semver.NewVersion(constraints.MaxVersion)
		if err != nil {
			return false, fmt.Errorf("invalid max version constraint: %w", err)
		}
		if v.GreaterThan(maxVer) {
			return false, nil
		}
	}

	// Check prerelease constraint
	if v.Prerelease() != "" && !constraints.AllowPrerelease {
		return false, nil
	}

	// Check major version upgrade constraint
	if !constraints.AllowMajorUpgrade && constraints.MinVersion != "" {
		minVer, _ := semver.NewVersion(constraints.MinVersion)
		if v.Major() > minVer.Major() {
			return false, nil
		}
	}

	return true, nil
}

// SetVersionConstraints sets version constraints for a plugin
func (vm *VersionManager) SetVersionConstraints(pluginName string, constraints *VersionConstraints) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	// Validate constraints
	if constraints.MinVersion != "" {
		if _, err := semver.NewVersion(constraints.MinVersion); err != nil {
			return fmt.Errorf("invalid min version: %w", err)
		}
	}
	if constraints.MaxVersion != "" {
		if _, err := semver.NewVersion(constraints.MaxVersion); err != nil {
			return fmt.Errorf("invalid max version: %w", err)
		}
	}

	vm.constraints[pluginName] = constraints
	return nil
}

// GetVersionHistory returns the version history for a plugin
func (vm *VersionManager) GetVersionHistory(pluginName string) []*VersionHistoryEntry {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	history, exists := vm.history[pluginName]
	if !exists {
		return []*VersionHistoryEntry{}
	}

	// Return a copy
	historyCopy := make([]*VersionHistoryEntry, len(history))
	copy(historyCopy, history)
	return historyCopy
}

// CalculateVersionDiff calculates the difference between two versions
func (vm *VersionManager) CalculateVersionDiff(v1, v2 string) (*VersionDiff, error) {
	version1, err := semver.NewVersion(v1)
	if err != nil {
		return nil, fmt.Errorf("invalid version '%s': %w", v1, err)
	}

	version2, err := semver.NewVersion(v2)
	if err != nil {
		return nil, fmt.Errorf("invalid version '%s': %w", v2, err)
	}

	diff := &VersionDiff{
		From: v1,
		To:   v2,
	}

	// Calculate diff type
	if version1.Equal(version2) {
		diff.Type = VersionDiffNone
	} else if version2.Major() > version1.Major() {
		diff.Type = VersionDiffMajor
	} else if version2.Minor() > version1.Minor() {
		diff.Type = VersionDiffMinor
	} else if version2.Patch() > version1.Patch() {
		diff.Type = VersionDiffPatch
	} else if version2.Prerelease() != version1.Prerelease() {
		diff.Type = VersionDiffPrerelease
	} else {
		diff.Type = VersionDiffDowngrade
	}

	// Determine if breaking change
	diff.IsBreaking = diff.Type == VersionDiffMajor
	diff.IsUpgrade = version2.GreaterThan(version1)
	diff.IsDowngrade = version2.LessThan(version1)

	return diff, nil
}

// GetMigrationPath returns the migration path between versions
func (vm *VersionManager) GetMigrationPath(pluginName, fromVersion, toVersion string) ([]*VersionMigration, error) {
	// This is a simplified implementation
	// In a real system, this would build a migration graph and find the shortest path

	from, err := semver.NewVersion(fromVersion)
	if err != nil {
		return nil, fmt.Errorf("invalid from version: %w", err)
	}

	to, err := semver.NewVersion(toVersion)
	if err != nil {
		return nil, fmt.Errorf("invalid to version: %w", err)
	}

	migrations := []*VersionMigration{}

	// Direct migration if versions are adjacent
	migration := &VersionMigration{
		FromVersion: fromVersion,
		ToVersion:   toVersion,
		Description: fmt.Sprintf("Migrate from %s to %s", fromVersion, toVersion),
		Reversible:  true,
	}

	// Add migration steps based on version difference
	if to.Major() > from.Major() {
		migration.Description += " (major upgrade)"
	} else if to.Minor() > from.Minor() {
		migration.Description += " (minor upgrade)"
	} else if to.Patch() > from.Patch() {
		migration.Description += " (patch upgrade)"
	}

	migrations = append(migrations, migration)

	return migrations, nil
}

// CleanupOldVersions removes old versions from history
func (vm *VersionManager) CleanupOldVersions(pluginName string, keepCount int) {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	info, exists := vm.versions[pluginName]
	if !exists {
		return
	}

	if len(info.AvailableVersions) <= keepCount {
		return
	}

	// Sort versions and keep only the latest
	versions := make([]*semver.Version, 0, len(info.AvailableVersions))
	for _, v := range info.AvailableVersions {
		if ver, err := semver.NewVersion(v); err == nil {
			versions = append(versions, ver)
		}
	}

	sort.Slice(versions, func(i, j int) bool {
		return versions[i].GreaterThan(versions[j])
	})

	// Keep only the specified number of versions
	kept := []string{}
	for i := 0; i < keepCount && i < len(versions); i++ {
		kept = append(kept, versions[i].String())
	}

	info.AvailableVersions = kept
}

// addToHistory adds an entry to version history
func (vm *VersionManager) addToHistory(pluginName, version, reason string, success bool) {
	entry := &VersionHistoryEntry{
		Version:      version,
		LoadedAt:     time.Now(),
		ReloadReason: reason,
		Success:      success,
	}

	// Initialize history if needed
	if _, exists := vm.history[pluginName]; !exists {
		vm.history[pluginName] = []*VersionHistoryEntry{}
	}

	// Add to history
	vm.history[pluginName] = append(vm.history[pluginName], entry)

	// Trim history if needed
	if len(vm.history[pluginName]) > vm.maxHistorySize {
		vm.history[pluginName] = vm.history[pluginName][1:]
	}
}

// VersionDiff represents the difference between two versions
type VersionDiff struct {
	// From is the source version
	From string `json:"from"`
	// To is the target version
	To string `json:"to"`
	// Type is the type of version change
	Type VersionDiffType `json:"type"`
	// IsBreaking indicates if this is a breaking change
	IsBreaking bool `json:"is_breaking"`
	// IsUpgrade indicates if this is an upgrade
	IsUpgrade bool `json:"is_upgrade"`
	// IsDowngrade indicates if this is a downgrade
	IsDowngrade bool `json:"is_downgrade"`
}

// VersionDiffType represents the type of version difference
type VersionDiffType string

const (
	// VersionDiffNone indicates no version change
	VersionDiffNone VersionDiffType = "none"
	// VersionDiffMajor indicates major version change
	VersionDiffMajor VersionDiffType = "major"
	// VersionDiffMinor indicates minor version change
	VersionDiffMinor VersionDiffType = "minor"
	// VersionDiffPatch indicates patch version change
	VersionDiffPatch VersionDiffType = "patch"
	// VersionDiffPrerelease indicates prerelease version change
	VersionDiffPrerelease VersionDiffType = "prerelease"
	// VersionDiffDowngrade indicates a downgrade
	VersionDiffDowngrade VersionDiffType = "downgrade"
)

// contains checks if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}