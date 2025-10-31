package migration

import (
	"fmt"
	"sort"
	"sync"
)

// MigrationRegistry manages registered migrations
type MigrationRegistry struct {
	migrations map[string]*Migration
	mu         sync.RWMutex
}

// NewMigrationRegistry creates a new migration registry
func NewMigrationRegistry() *MigrationRegistry {
	return &MigrationRegistry{
		migrations: make(map[string]*Migration),
	}
}

// Register registers a migration
func (r *MigrationRegistry) Register(migration *Migration) error {
	if migration == nil {
		return fmt.Errorf("migration cannot be nil")
	}

	if migration.Version == "" {
		return fmt.Errorf("migration version cannot be empty")
	}

	if migration.Up == nil {
		return fmt.Errorf("migration %s missing Up function", migration.Version)
	}

	if migration.Down == nil {
		return fmt.Errorf("migration %s missing Down function", migration.Version)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.migrations[migration.Version]; exists {
		return fmt.Errorf("migration version %s already registered", migration.Version)
	}

	r.migrations[migration.Version] = migration
	return nil
}

// Get retrieves a migration by version
func (r *MigrationRegistry) Get(version string) (*Migration, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	migration, exists := r.migrations[version]
	return migration, exists
}

// GetAll returns all registered migrations sorted by version
func (r *MigrationRegistry) GetAll() []*Migration {
	r.mu.RLock()
	defer r.mu.RUnlock()

	migrations := make([]*Migration, 0, len(r.migrations))
	for _, migration := range r.migrations {
		migrations = append(migrations, migration)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations
}

// Count returns the number of registered migrations
func (r *MigrationRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.migrations)
}

// Has checks if a migration version is registered
func (r *MigrationRegistry) Has(version string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.migrations[version]
	return exists
}

// Clear removes all registered migrations
func (r *MigrationRegistry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.migrations = make(map[string]*Migration)
}

// GetVersions returns all migration versions sorted
func (r *MigrationRegistry) GetVersions() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	versions := make([]string, 0, len(r.migrations))
	for version := range r.migrations {
		versions = append(versions, version)
	}

	sort.Strings(versions)
	return versions
}

// GetRange returns migrations within a version range (inclusive)
func (r *MigrationRegistry) GetRange(fromVersion, toVersion string) []*Migration {
	all := r.GetAll()
	result := make([]*Migration, 0)

	for _, migration := range all {
		if migration.Version >= fromVersion && migration.Version <= toVersion {
			result = append(result, migration)
		}
	}

	return result
}
