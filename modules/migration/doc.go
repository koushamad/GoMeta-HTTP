// Package migration provides database migration management with versioning and rollback support.
//
// # Overview
//
// The migration module is a Phase 4 component that manages database schema evolution:
//   - Creates and applies database migrations
//   - Tracks migration version history (PO-051)
//   - Supports safe rollback operations (PO-052)
//   - Validates migration integrity
//   - Handles migration dependencies
//   - Provides migration status reporting
//
// # Module Interface
//
//	type Migration struct {
//	    versionManager *VersionManager  // PO-051: Version tracking
//	    rollbackManager *RollbackManager // PO-052: Rollback support
//	}
//
//	func New() *Migration
//	func (m *Migration) Name() string                      // Returns "migration"
//	func (m *Migration) DependsOn() []string               // Returns []string{"generator"}
//	func (m *Migration) Priority() core.ModulePriority     // Returns PriorityNormal
//	func (m *Migration) Init(ctx *core.Context) error
//	func (m *Migration) Process(ctx *core.Context) error
//	func (m *Migration) Shutdown(ctx *core.Context) error
//
// # Version Management (PO-051)
//
// ## Version Tracking
//
// The VersionManager provides comprehensive version tracking:
//
//	type VersionManager struct {
//	    db       *sql.DB
//	    recorder *MigrationRecorder
//	}
//
// Version operations:
//
//	// Get current database version
//	version, err := vm.CurrentVersion()
//
//	// Check if version is applied
//	applied, err := vm.IsApplied(version)
//
//	// Get all applied versions
//	versions, err := vm.AppliedVersions()
//
//	// Get migration history
//	history, err := vm.GetHistory()
//
// ## Migration Record (PO-051)
//
// Each migration is tracked with full metadata:
//
//	type MigrationRecord struct {
//	    Version     string       // Migration version (e.g., "20250101_000001")
//	    Name        string       // Migration name (e.g., "create_users_table")
//	    AppliedAt   time.Time    // When migration was applied
//	    Status      MigrationStatus // Applied, Pending, Failed, RolledBack
//	    Checksum    string       // Migration file checksum
//	    ExecutionTime time.Duration // How long migration took
//	    Error       string       // Error message if failed
//	}
//
// ## Migration Status (PO-051)
//
//	type MigrationStatus int
//
//	const (
//	    StatusPending    MigrationStatus = iota // Not yet applied
//	    StatusApplied                           // Successfully applied
//	    StatusFailed                            // Failed to apply
//	    StatusRolledBack                        // Successfully rolled back
//	)
//
// ## Version Queries (PO-051)
//
//	// Check current version
//	func (vm *VersionManager) CurrentVersion() (string, error) {
//	    var version string
//	    err := vm.db.QueryRow(
//	        "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1",
//	    ).Scan(&version)
//	    return version, err
//	}
//
//	// Get all applied migrations
//	func (vm *VersionManager) AppliedVersions() ([]string, error) {
//	    rows, err := vm.db.Query(
//	        "SELECT version FROM schema_migrations ORDER BY version ASC",
//	    )
//	    if err != nil {
//	        return nil, err
//	    }
//	    defer rows.Close()
//
//	    var versions []string
//	    for rows.Next() {
//	        var version string
//	        if err := rows.Scan(&version); err != nil {
//	            return nil, err
//	        }
//	        versions = append(versions, version)
//	    }
//	    return versions, nil
//	}
//
//	// Check if specific version is applied
//	func (vm *VersionManager) IsApplied(version string) (bool, error) {
//	    var count int
//	    err := vm.db.QueryRow(
//	        "SELECT COUNT(*) FROM schema_migrations WHERE version = $1",
//	        version,
//	    ).Scan(&count)
//	    return count > 0, err
//	}
//
// ## Migration History (PO-051)
//
//	// Get detailed migration history
//	func (vm *VersionManager) GetHistory() ([]*MigrationRecord, error) {
//	    rows, err := vm.db.Query(`
//	        SELECT version, name, applied_at, status, checksum, execution_time, error
//	        FROM migration_history
//	        ORDER BY applied_at DESC
//	    `)
//	    if err != nil {
//	        return nil, err
//	    }
//	    defer rows.Close()
//
//	    var history []*MigrationRecord
//	    for rows.Next() {
//	        record := &MigrationRecord{}
//	        err := rows.Scan(
//	            &record.Version,
//	            &record.Name,
//	            &record.AppliedAt,
//	            &record.Status,
//	            &record.Checksum,
//	            &record.ExecutionTime,
//	            &record.Error,
//	        )
//	        if err != nil {
//	            return nil, err
//	        }
//	        history = append(history, record)
//	    }
//	    return history, nil
//	}
//
// # Rollback Support (PO-052)
//
// ## Rollback Manager
//
// The RollbackManager provides safe rollback operations:
//
//	type RollbackManager struct {
//	    db             *sql.DB
//	    versionManager *VersionManager
//	    validator      *RollbackValidator
//	}
//
// ## Rollback Operations (PO-052)
//
//	// Rollback to specific version
//	func (rm *RollbackManager) RollbackToVersion(target string) error
//
//	// Rollback last N migrations
//	func (rm *RollbackManager) RollbackLast(count int) error
//
//	// Rollback all migrations (danger!)
//	func (rm *RollbackManager) RollbackAll() error
//
// ## Safe Rollback Process (PO-052)
//
//	func (rm *RollbackManager) RollbackToVersion(target string) error {
//	    // 1. Validate rollback is safe
//	    if err := rm.validator.ValidateRollback(target); err != nil {
//	        return fmt.Errorf("rollback validation failed: %w", err)
//	    }
//
//	    // 2. Get migrations to rollback (in reverse order)
//	    migrations, err := rm.getMigrationsToRollback(target)
//	    if err != nil {
//	        return err
//	    }
//
//	    // 3. Begin transaction
//	    tx, err := rm.db.Begin()
//	    if err != nil {
//	        return err
//	    }
//	    defer tx.Rollback()
//
//	    // 4. Execute down migrations in reverse order
//	    for _, migration := range migrations {
//	        ctx.Logger.Info("rolling back migration",
//	            "version", migration.Version,
//	            "name", migration.Name)
//
//	        // Execute down migration
//	        if err := rm.executeDown(tx, migration); err != nil {
//	            return fmt.Errorf("rollback failed at %s: %w",
//	                migration.Version, err)
//	        }
//
//	        // Update migration record
//	        if err := rm.recordRollback(tx, migration); err != nil {
//	            return err
//	        }
//	    }
//
//	    // 5. Commit transaction
//	    if err := tx.Commit(); err != nil {
//	        return fmt.Errorf("commit failed: %w", err)
//	    }
//
//	    ctx.Logger.Info("rollback complete", "target", target)
//	    return nil
//	}
//
// ## Rollback Validation (PO-052)
//
//	type RollbackValidator struct {
//	    db *sql.DB
//	}
//
//	// Validate rollback is safe
//	func (rv *RollbackValidator) ValidateRollback(target string) error {
//	    // Check if target version exists
//	    exists, err := rv.versionExists(target)
//	    if err != nil || !exists {
//	        return fmt.Errorf("target version %s not found", target)
//	    }
//
//	    // Check if data loss will occur
//	    if rv.willCauseDataLoss(target) {
//	        return fmt.Errorf("rollback will cause data loss")
//	    }
//
//	    // Check for foreign key constraints
//	    if err := rv.checkForeignKeyConstraints(target); err != nil {
//	        return fmt.Errorf("foreign key violations: %w", err)
//	    }
//
//	    // All validations passed
//	    return nil
//	}
//
// ## Rollback with Backup (PO-052)
//
//	// Create backup before rollback
//	func (rm *RollbackManager) RollbackWithBackup(target string) error {
//	    // Create backup
//	    backup, err := rm.createBackup()
//	    if err != nil {
//	        return fmt.Errorf("backup failed: %w", err)
//	    }
//	    ctx.Logger.Info("backup created", "path", backup)
//
//	    // Attempt rollback
//	    if err := rm.RollbackToVersion(target); err != nil {
//	        // Restore from backup on failure
//	        ctx.Logger.Error("rollback failed, restoring backup")
//	        if restoreErr := rm.restoreBackup(backup); restoreErr != nil {
//	            return fmt.Errorf("rollback and restore failed: %w, %w",
//	                err, restoreErr)
//	        }
//	        return err
//	    }
//
//	    return nil
//	}
//
// # Migration Creation
//
// ## Migration Files
//
// Migrations consist of up and down files:
//
//	migrations/
//	├── 20250101_000001_create_users_table.up.sql
//	├── 20250101_000001_create_users_table.down.sql
//	├── 20250101_000002_add_email_to_users.up.sql
//	└── 20250101_000002_add_email_to_users.down.sql
//
// ## Up Migration (20250101_000001_create_users_table.up.sql)
//
//	-- Create users table
//	CREATE TABLE users (
//	    id SERIAL PRIMARY KEY,
//	    name VARCHAR(255) NOT NULL,
//	    email VARCHAR(255) UNIQUE NOT NULL,
//	    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
//	    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
//	);
//
//	-- Create index on email
//	CREATE INDEX idx_users_email ON users(email);
//
// ## Down Migration (20250101_000001_create_users_table.down.sql)
//
//	-- Drop index
//	DROP INDEX IF EXISTS idx_users_email;
//
//	-- Drop table
//	DROP TABLE IF EXISTS users;
//
// ## Migration Naming Convention
//
//	{version}_{name}.{direction}.sql
//
//	version:   YYYYMMDD_HHMMSS (timestamp)
//	name:      snake_case description
//	direction: up or down
//
// Examples:
//
//	20250101_120000_create_users_table.up.sql
//	20250101_120000_create_users_table.down.sql
//	20250102_150000_add_role_to_users.up.sql
//	20250102_150000_add_role_to_users.down.sql
//
// # Migration Application
//
// ## Apply All Pending
//
//	func (m *Migration) ApplyAll(ctx *core.Context) error {
//	    pending, err := m.getPendingMigrations()
//	    if err != nil {
//	        return err
//	    }
//
//	    for _, migration := range pending {
//	        if err := m.applyMigration(migration); err != nil {
//	            return fmt.Errorf("failed to apply %s: %w",
//	                migration.Version, err)
//	        }
//	    }
//
//	    return nil
//	}
//
// ## Apply Single Migration
//
//	func (m *Migration) applyMigration(migration *MigrationFile) error {
//	    // Begin transaction
//	    tx, err := m.db.Begin()
//	    if err != nil {
//	        return err
//	    }
//	    defer tx.Rollback()
//
//	    // Record start time
//	    startTime := time.Now()
//
//	    // Execute up migration
//	    if err := m.executeSQL(tx, migration.UpSQL); err != nil {
//	        return err
//	    }
//
//	    // Record migration
//	    record := &MigrationRecord{
//	        Version:       migration.Version,
//	        Name:          migration.Name,
//	        AppliedAt:     startTime,
//	        Status:        StatusApplied,
//	        Checksum:      migration.Checksum,
//	        ExecutionTime: time.Since(startTime),
//	    }
//
//	    if err := m.recordMigration(tx, record); err != nil {
//	        return err
//	    }
//
//	    // Commit transaction
//	    return tx.Commit()
//	}
//
// # Context Integration
//
// ## Input
//
//	dbConfig, ok := ctx.Get("database.config")
//	if !ok {
//	    return fmt.Errorf("database configuration required")
//	}
//
//	migrationsPath := ctx.Config.Paths.Migrations
//
// ## Output
//
//	ctx.Set("migration.current_version", currentVersion)
//	ctx.Set("migration.applied_count", len(appliedMigrations))
//	ctx.Set("migration.pending_count", len(pendingMigrations))
//
// ## Events
//
//	// Migration started
//	ctx.EventBus.Publish("migration.started", MigrationEvent{
//	    Version: migration.Version,
//	    Name:    migration.Name,
//	})
//
//	// Migration completed
//	ctx.EventBus.Publish("migration.complete", MigrationEvent{
//	    Version:       migration.Version,
//	    ExecutionTime: duration,
//	})
//
//	// Rollback started
//	ctx.EventBus.Publish("migration.rollback_started", RollbackEvent{
//	    Target:          targetVersion,
//	    MigrationsCount: len(migrationsToRollback),
//	})
//
//	// Rollback completed
//	ctx.EventBus.Publish("migration.rollback_complete", RollbackEvent{
//	    Target: targetVersion,
//	})
//
// # Schema Migrations Table (PO-051)
//
//	CREATE TABLE schema_migrations (
//	    version VARCHAR(255) PRIMARY KEY,
//	    applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
//	);
//
// # Migration History Table (PO-051)
//
//	CREATE TABLE migration_history (
//	    id SERIAL PRIMARY KEY,
//	    version VARCHAR(255) NOT NULL,
//	    name VARCHAR(255) NOT NULL,
//	    applied_at TIMESTAMP NOT NULL,
//	    status VARCHAR(50) NOT NULL,
//	    checksum VARCHAR(64),
//	    execution_time BIGINT,
//	    error TEXT,
//	    INDEX idx_version (version),
//	    INDEX idx_status (status),
//	    INDEX idx_applied_at (applied_at)
//	);
//
// # Testing
//
//	func TestApplyMigration(t *testing.T) {
//	    db := setupTestDB(t)
//	    migration := New()
//
//	    // Apply migration
//	    err := migration.ApplyAll(ctx)
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    // Verify migration applied
//	    version, err := migration.versionManager.CurrentVersion()
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    if version == "" {
//	        t.Error("expected version to be set")
//	    }
//	}
//
//	func TestRollbackMigration(t *testing.T) {
//	    db := setupTestDB(t)
//	    migration := New()
//
//	    // Apply migration
//	    migration.ApplyAll(ctx)
//
//	    // Get current version
//	    beforeVersion, _ := migration.versionManager.CurrentVersion()
//
//	    // Rollback last migration
//	    err := migration.rollbackManager.RollbackLast(1)
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    // Verify rollback
//	    afterVersion, _ := migration.versionManager.CurrentVersion()
//	    if afterVersion == beforeVersion {
//	        t.Error("version should have changed after rollback")
//	    }
//	}
//
// # CLI Commands
//
//	// Apply all pending migrations
//	gometa migrate up
//
//	// Rollback last migration
//	gometa migrate down
//
//	// Rollback to specific version
//	gometa migrate down --target=20250101_120000
//
//	// Show migration status
//	gometa migrate status
//
//	// Create new migration
//	gometa migrate create add_email_to_users
//
// # See Also
//
//   - golang-migrate/migrate - Migration library
//   - modules/generator - Generates migration files
//   - core.Module - Module interface
//
// # Related Documentation
//
//   - docs/MODULE_API.md - Migration API specification (PO-051, PO-052)
//   - tasks/phase-4-extension-modules/PO-051-Migration-Versioning.md
//   - tasks/phase-4-extension-modules/PO-052-Migration-Rollback.md
//   - ARCHITECTURE.md - Migration in pipeline
package migration
