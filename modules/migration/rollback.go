package migration

import (
	"fmt"

	"github.com/kousha/gometa/core"
)

// RollbackManager handles migration rollback operations
type RollbackManager struct {
	registry       *MigrationRegistry
	versionManager *VersionManager
}

// NewRollbackManager creates a new rollback manager
func NewRollbackManager(registry *MigrationRegistry, versionManager *VersionManager) *RollbackManager {
	return &RollbackManager{
		registry:       registry,
		versionManager: versionManager,
	}
}

// RollbackToVersion rolls back migrations to a specific version
func (rm *RollbackManager) RollbackToVersion(ctx *core.Context, targetVersion string) error {
	currentVersion := rm.versionManager.GetCurrentVersion()

	if currentVersion == "" {
		return fmt.Errorf("no migrations to rollback")
	}

	if targetVersion > currentVersion {
		return fmt.Errorf("cannot rollback to version %s: current version is %s", targetVersion, currentVersion)
	}

	if targetVersion == currentVersion {
		return fmt.Errorf("already at version %s", targetVersion)
	}

	// Get all applied versions
	appliedVersions := rm.versionManager.GetAppliedVersions()

	// Determine migrations to rollback (in reverse order)
	toRollback := make([]*Migration, 0)
	for i := len(appliedVersions) - 1; i >= 0; i-- {
		version := appliedVersions[i]
		if version <= targetVersion {
			break
		}

		migration, exists := rm.registry.Get(version)
		if !exists {
			return fmt.Errorf("migration %s not found in registry", version)
		}

		toRollback = append(toRollback, migration)
	}

	if len(toRollback) == 0 {
		return fmt.Errorf("no migrations to rollback")
	}

	ctx.Logger.Info("Rolling back migrations", "count", len(toRollback), "target_version", targetVersion)

	// Execute rollbacks
	for _, migration := range toRollback {
		ctx.Logger.Info("Rolling back migration", "version", migration.Version, "name", migration.Name)

		if err := migration.Down(ctx); err != nil {
			_ = rm.versionManager.MarkAsFailed(migration.Version, migration.Name, fmt.Sprintf("rollback failed: %v", err))
			return fmt.Errorf("failed to rollback migration %s: %w", migration.Version, err)
		}

		if err := rm.versionManager.MarkAsRolledBack(migration.Version, migration.Name); err != nil {
			return fmt.Errorf("failed to mark migration %s as rolled back: %w", migration.Version, err)
		}

		ctx.Logger.Info("Successfully rolled back migration", "version", migration.Version)
	}

	return nil
}

// RollbackLast rolls back the most recent migration
func (rm *RollbackManager) RollbackLast(ctx *core.Context) error {
	currentVersion := rm.versionManager.GetCurrentVersion()

	if currentVersion == "" {
		return fmt.Errorf("no migrations to rollback")
	}

	migration, exists := rm.registry.Get(currentVersion)
	if !exists {
		return fmt.Errorf("migration %s not found in registry", currentVersion)
	}

	ctx.Logger.Info("Rolling back last migration", "version", migration.Version, "name", migration.Name)

	if err := migration.Down(ctx); err != nil {
		_ = rm.versionManager.MarkAsFailed(migration.Version, migration.Name, fmt.Sprintf("rollback failed: %v", err))
		return fmt.Errorf("failed to rollback migration %s: %w", migration.Version, err)
	}

	if err := rm.versionManager.MarkAsRolledBack(migration.Version, migration.Name); err != nil {
		return fmt.Errorf("failed to mark migration %s as rolled back: %w", migration.Version, err)
	}

	ctx.Logger.Info("Successfully rolled back migration", "version", migration.Version)
	return nil
}

// RollbackAll rolls back all applied migrations
func (rm *RollbackManager) RollbackAll(ctx *core.Context) error {
	appliedVersions := rm.versionManager.GetAppliedVersions()

	if len(appliedVersions) == 0 {
		return fmt.Errorf("no migrations to rollback")
	}

	ctx.Logger.Info("Rolling back all migrations", "count", len(appliedVersions))

	// Rollback in reverse order
	for i := len(appliedVersions) - 1; i >= 0; i-- {
		version := appliedVersions[i]

		migration, exists := rm.registry.Get(version)
		if !exists {
			return fmt.Errorf("migration %s not found in registry", version)
		}

		ctx.Logger.Info("Rolling back migration", "version", migration.Version, "name", migration.Name)

		if err := migration.Down(ctx); err != nil {
			_ = rm.versionManager.MarkAsFailed(migration.Version, migration.Name, fmt.Sprintf("rollback failed: %v", err))
			return fmt.Errorf("failed to rollback migration %s: %w", migration.Version, err)
		}

		if err := rm.versionManager.MarkAsRolledBack(migration.Version, migration.Name); err != nil {
			return fmt.Errorf("failed to mark migration %s as rolled back: %w", migration.Version, err)
		}

		ctx.Logger.Info("Successfully rolled back migration", "version", migration.Version)
	}

	return nil
}

// CanRollback checks if a rollback operation is safe
func (rm *RollbackManager) CanRollback(targetVersion string) (bool, string) {
	currentVersion := rm.versionManager.GetCurrentVersion()

	if currentVersion == "" {
		return false, "no migrations applied"
	}

	if targetVersion == "" {
		// Rolling back all is always allowed if there are migrations
		return true, ""
	}

	if targetVersion > currentVersion {
		return false, fmt.Sprintf("target version %s is ahead of current version %s", targetVersion, currentVersion)
	}

	if targetVersion == currentVersion {
		return false, fmt.Sprintf("already at version %s", targetVersion)
	}

	// Check if target version exists in registry
	if !rm.versionManager.IsApplied(targetVersion) {
		return false, fmt.Sprintf("target version %s was never applied", targetVersion)
	}

	return true, ""
}

// GetRollbackPlan returns the migrations that would be rolled back
func (rm *RollbackManager) GetRollbackPlan(targetVersion string) ([]*Migration, error) {
	currentVersion := rm.versionManager.GetCurrentVersion()

	if currentVersion == "" {
		return nil, fmt.Errorf("no migrations to rollback")
	}

	appliedVersions := rm.versionManager.GetAppliedVersions()

	// Determine migrations to rollback
	toRollback := make([]*Migration, 0)
	for i := len(appliedVersions) - 1; i >= 0; i-- {
		version := appliedVersions[i]

		if targetVersion != "" && version <= targetVersion {
			break
		}

		migration, exists := rm.registry.Get(version)
		if !exists {
			return nil, fmt.Errorf("migration %s not found in registry", version)
		}

		toRollback = append(toRollback, migration)

		if targetVersion == "" {
			// For rollback all, continue to the beginning
			continue
		}
	}

	return toRollback, nil
}

// RollbackPlan represents a rollback execution plan
type RollbackPlan struct {
	Migrations     []*Migration
	TargetVersion  string
	CurrentVersion string
	Direction      MigrationDirection
}

// NewRollbackPlan creates a new rollback plan
func NewRollbackPlan(migrations []*Migration, targetVersion, currentVersion string) *RollbackPlan {
	return &RollbackPlan{
		Migrations:     migrations,
		TargetVersion:  targetVersion,
		CurrentVersion: currentVersion,
		Direction:      DirectionDown,
	}
}

// Execute executes the rollback plan
func (rp *RollbackPlan) Execute(ctx *core.Context, versionManager *VersionManager) error {
	for _, migration := range rp.Migrations {
		ctx.Logger.Info("Executing rollback", "version", migration.Version, "name", migration.Name)

		if err := migration.Down(ctx); err != nil {
			_ = versionManager.MarkAsFailed(migration.Version, migration.Name, fmt.Sprintf("rollback failed: %v", err))
			return fmt.Errorf("rollback failed for migration %s: %w", migration.Version, err)
		}

		if err := versionManager.MarkAsRolledBack(migration.Version, migration.Name); err != nil {
			return fmt.Errorf("failed to mark migration %s as rolled back: %w", migration.Version, err)
		}
	}

	return nil
}

// Validate validates the rollback plan
func (rp *RollbackPlan) Validate() error {
	if len(rp.Migrations) == 0 {
		return fmt.Errorf("rollback plan is empty")
	}

	if rp.TargetVersion != "" && rp.TargetVersion > rp.CurrentVersion {
		return fmt.Errorf("target version %s is ahead of current version %s", rp.TargetVersion, rp.CurrentVersion)
	}

	// Verify all migrations have Down functions
	for _, migration := range rp.Migrations {
		if migration.Down == nil {
			return fmt.Errorf("migration %s missing Down function", migration.Version)
		}
	}

	return nil
}
