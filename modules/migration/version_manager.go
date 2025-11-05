package migration

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

// VersionManager manages migration version tracking and history
type VersionManager struct {
	appliedVersions map[string]*MigrationRecord
	mu              sync.RWMutex
}

// MigrationRecord represents a record of an applied migration
type MigrationRecord struct {
	Version   string
	Name      string
	AppliedAt time.Time
	Status    MigrationStatus
	ErrorMsg  string
}

// MigrationStatus represents the status of a migration
type MigrationStatus string

const (
	// StatusPending migration is pending execution
	StatusPending MigrationStatus = "pending"
	// StatusApplied migration has been successfully applied
	StatusApplied MigrationStatus = "applied"
	// StatusFailed migration failed during execution
	StatusFailed MigrationStatus = "failed"
	// StatusRolledBack migration was rolled back
	StatusRolledBack MigrationStatus = "rolled_back"
)

// NewVersionManager creates a new version manager
func NewVersionManager() *VersionManager {
	return &VersionManager{
		appliedVersions: make(map[string]*MigrationRecord),
	}
}

// MarkAsApplied marks a migration version as applied
func (vm *VersionManager) MarkAsApplied(version, name string) error {
	if version == "" {
		return fmt.Errorf("version cannot be empty")
	}

	vm.mu.Lock()
	defer vm.mu.Unlock()

	record := &MigrationRecord{
		Version:   version,
		Name:      name,
		AppliedAt: time.Now(),
		Status:    StatusApplied,
	}

	vm.appliedVersions[version] = record
	return nil
}

// MarkAsFailed marks a migration version as failed
func (vm *VersionManager) MarkAsFailed(version, name, errorMsg string) error {
	if version == "" {
		return fmt.Errorf("version cannot be empty")
	}

	vm.mu.Lock()
	defer vm.mu.Unlock()

	record := &MigrationRecord{
		Version:   version,
		Name:      name,
		AppliedAt: time.Now(),
		Status:    StatusFailed,
		ErrorMsg:  errorMsg,
	}

	vm.appliedVersions[version] = record
	return nil
}

// MarkAsRolledBack marks a migration version as rolled back
func (vm *VersionManager) MarkAsRolledBack(version, name string) error {
	if version == "" {
		return fmt.Errorf("version cannot be empty")
	}

	vm.mu.Lock()
	defer vm.mu.Unlock()

	record := &MigrationRecord{
		Version:   version,
		Name:      name,
		AppliedAt: time.Now(),
		Status:    StatusRolledBack,
	}

	vm.appliedVersions[version] = record
	return nil
}

// IsApplied checks if a migration version has been applied
func (vm *VersionManager) IsApplied(version string) bool {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	record, exists := vm.appliedVersions[version]
	return exists && record.Status == StatusApplied
}

// GetRecord retrieves the migration record for a version
func (vm *VersionManager) GetRecord(version string) (*MigrationRecord, bool) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	record, exists := vm.appliedVersions[version]
	return record, exists
}

// GetAllRecords returns all migration records sorted by version
func (vm *VersionManager) GetAllRecords() []*MigrationRecord {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	records := make([]*MigrationRecord, 0, len(vm.appliedVersions))
	for _, record := range vm.appliedVersions {
		records = append(records, record)
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].Version < records[j].Version
	})

	return records
}

// GetAppliedVersions returns all applied migration versions sorted
func (vm *VersionManager) GetAppliedVersions() []string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	versions := make([]string, 0)
	for version, record := range vm.appliedVersions {
		if record.Status == StatusApplied {
			versions = append(versions, version)
		}
	}

	sort.Strings(versions)
	return versions
}

// GetFailedVersions returns all failed migration versions
func (vm *VersionManager) GetFailedVersions() []string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	versions := make([]string, 0)
	for version, record := range vm.appliedVersions {
		if record.Status == StatusFailed {
			versions = append(versions, version)
		}
	}

	sort.Strings(versions)
	return versions
}

// GetPendingMigrations returns migrations that haven't been applied yet
func (vm *VersionManager) GetPendingMigrations(allMigrations []*Migration) []*Migration {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	pending := make([]*Migration, 0)
	for _, migration := range allMigrations {
		record, exists := vm.appliedVersions[migration.Version]
		if !exists || record.Status != StatusApplied {
			pending = append(pending, migration)
		}
	}

	return pending
}

// GetCurrentVersion returns the latest applied migration version
func (vm *VersionManager) GetCurrentVersion() string {
	versions := vm.GetAppliedVersions()
	if len(versions) == 0 {
		return ""
	}
	return versions[len(versions)-1]
}

// Count returns the number of migration records
func (vm *VersionManager) Count() int {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	return len(vm.appliedVersions)
}

// CountByStatus returns the count of migrations by status
func (vm *VersionManager) CountByStatus(status MigrationStatus) int {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	count := 0
	for _, record := range vm.appliedVersions {
		if record.Status == status {
			count++
		}
	}
	return count
}

// Clear removes all migration records
func (vm *VersionManager) Clear() {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	vm.appliedVersions = make(map[string]*MigrationRecord)
}

// GetMigrationHistory returns a summary of migration history
func (vm *VersionManager) GetMigrationHistory() *MigrationHistory {
	vm.mu.RLock()
	defer vm.mu.RUnlock()

	history := &MigrationHistory{
		TotalMigrations:      len(vm.appliedVersions),
		AppliedMigrations:    0,
		FailedMigrations:     0,
		RolledBackMigrations: 0,
		CurrentVersion:       vm.GetCurrentVersion(),
		Records:              vm.GetAllRecords(),
	}

	for _, record := range vm.appliedVersions {
		switch record.Status {
		case StatusApplied:
			history.AppliedMigrations++
		case StatusFailed:
			history.FailedMigrations++
		case StatusRolledBack:
			history.RolledBackMigrations++
		}
	}

	return history
}

// MigrationHistory represents a summary of migration history
type MigrationHistory struct {
	TotalMigrations      int
	AppliedMigrations    int
	FailedMigrations     int
	RolledBackMigrations int
	CurrentVersion       string
	Records              []*MigrationRecord
}

// CanApply checks if a migration can be applied based on dependencies
func (vm *VersionManager) CanApply(migration *Migration, allMigrations []*Migration) (bool, string) {
	// If no dependencies, can apply
	if len(migration.Version) == 0 {
		return false, "migration has no version"
	}

	// Check if already applied
	if vm.IsApplied(migration.Version) {
		return false, fmt.Sprintf("migration %s already applied", migration.Version)
	}

	// Check if there are any failed migrations that should be resolved first
	failedVersions := vm.GetFailedVersions()
	if len(failedVersions) > 0 {
		// If there's a failed migration with a lower version, block
		for _, failedVersion := range failedVersions {
			if failedVersion < migration.Version {
				return false, fmt.Sprintf("cannot apply: migration %s failed and must be resolved first", failedVersion)
			}
		}
	}

	return true, ""
}

// ValidateSequence checks if migrations are being applied in order
func (vm *VersionManager) ValidateSequence(migrations []*Migration) error {
	if len(migrations) == 0 {
		return nil
	}

	// Check if migrations are sorted
	for i := 1; i < len(migrations); i++ {
		if migrations[i].Version < migrations[i-1].Version {
			return fmt.Errorf("migrations not in order: %s comes before %s",
				migrations[i].Version, migrations[i-1].Version)
		}
	}

	// Check for gaps in applied migrations
	appliedVersions := vm.GetAppliedVersions()
	if len(appliedVersions) > 0 {
		lastApplied := appliedVersions[len(appliedVersions)-1]
		firstToApply := migrations[0].Version

		// Ensure we're not skipping versions
		for _, migration := range migrations {
			if migration.Version < lastApplied && !vm.IsApplied(migration.Version) {
				return fmt.Errorf("cannot skip version %s: it comes before last applied version %s",
					migration.Version, lastApplied)
			}
		}

		// Ensure first migration to apply is next in sequence
		if firstToApply <= lastApplied {
			return fmt.Errorf("cannot apply version %s: already at version %s",
				firstToApply, lastApplied)
		}
	}

	return nil
}
