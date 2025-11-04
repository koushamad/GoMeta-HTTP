// Package migration provides a comprehensive database migration system for
// GoMeta-HTTP with version tracking, up/down migration support, rollback
// capabilities, and thread-safe operations. It enables version-controlled
// schema changes with full bidirectional migration support and state tracking.
//
// # Overview
//
// The migration module manages database schema evolution through versioned
// migration files with both forward (up) and backward (down) operations.
// It provides a migration registry for organizing migrations, a version
// manager for tracking migration state, a rollback manager for safe
// schema reversions, and automated SQL generation for common operations.
//
// This module depends on the parser module and runs with normal priority
// (PriorityNormal). It supports multiple databases, provides concurrency-safe
// operations, and includes comprehensive validation and error handling.
//
// # Core Components
//
// The migration package consists of several specialized components:
//
//   - **MigrationModule**: Core module implementing the Module interface
//   - **MigrationRegistry**: Thread-safe migration storage and retrieval
//   - **VersionManager**: Migration version tracking and state management (PO-051)
//   - **RollbackManager**: Safe rollback operations with validation (PO-052)
//   - **SQLGenerator**: Automated SQL generation from struct definitions
//   - **Migration**: Individual migration with up/down functions
//   - **MigrationPlan**: Execution strategy for ordered migration runs
//
// # Migration Workflow
//
// The migration module executes the following workflow during Process():
//
//  1. **Registry Retrieval**: Get all registered migrations from registry
//  2. **Version Sorting**: Order migrations by version (lexicographical)
//  3. **Validation**: Validate migration structure and completeness
//  4. **Plan Creation**: Create execution plan with direction (up/down)
//  5. **State Checking**: Verify current migration state from version manager
//  6. **Execution**: Execute migrations in order with error handling
//  7. **State Recording**: Record migration status after execution
//  8. **Event Publishing**: Notify other modules of migration completion
//  9. **Context Storage**: Store migration results and state
//
// # Version Management (PO-051)
//
// ## Version Tracking
//
// The VersionManager provides comprehensive version tracking:
//
//   - **MigrationRecord**: Stores version, name, timestamp, status, errors
//   - **Status Types**: Pending, Applied, Failed, RolledBack
//   - **State Queries**: Check if version is applied, get current version
//   - **History**: Track all applied versions chronologically
//   - **Thread-Safety**: All operations protected with read/write locks
//
// ## Version Manager Operations
//
// Available operations for version tracking:
//
//   - **MarkAsApplied**: Record successful migration execution
//   - **MarkAsFailed**: Record migration failure with error message
//   - **MarkAsRolledBack**: Record successful rollback
//   - **IsApplied**: Check if specific version was applied
//   - **GetCurrentVersion**: Get most recent applied version
//   - **GetAppliedVersions**: Get all applied versions in order
//   - **GetRecord**: Retrieve migration record with full details
//   - **GetHistory**: Get complete migration history
//
// ## State Persistence
//
// Migration state is tracked in-memory during execution and can be
// persisted to various backends:
//
//   - **Database**: Store in migrations table (default)
//   - **File System**: Write to migration history file
//   - **External Service**: POST to migration tracking API
//
// The VersionManager provides hooks for custom persistence strategies.
//
// # Rollback Support (PO-052)
//
// ## Rollback Manager
//
// The RollbackManager provides safe rollback operations:
//
//   - **RollbackToVersion**: Rollback to specific target version
//   - **RollbackLast**: Rollback most recent migration only
//   - **RollbackAll**: Rollback all applied migrations (danger!)
//   - **CanRollback**: Check if rollback is safe before executing
//   - **GetRollbackPlan**: Preview migrations to be rolled back
//
// ## Safety Checks
//
// Rollback operations include comprehensive safety validation:
//
//   - **Version Existence**: Target version must exist in registry
//   - **State Verification**: Target must be less than current version
//   - **Migration Presence**: All down migrations must be available
//   - **Dependency Checks**: Verify no dependent migrations exist
//   - **Pre-Rollback Hooks**: Allow custom validation before rollback
//
// ## Rollback Workflow
//
// Rollback execution follows a safe, ordered process:
//
//  1. **Validation**: Verify rollback is safe and possible
//  2. **Plan Creation**: Determine migrations to rollback (reverse order)
//  3. **Confirmation**: Log rollback plan (optional user confirmation)
//  4. **Execution**: Execute down migrations in reverse order
//  5. **State Update**: Mark migrations as rolled back
//  6. **Event Publishing**: Notify of rollback completion
//  7. **Error Recovery**: Handle partial rollback failures
//
// ## Rollback Strategies
//
// Different rollback approaches for different scenarios:
//
//   - **Single**: Rollback one migration (RollbackLast)
//   - **Targeted**: Rollback to specific version (RollbackToVersion)
//   - **Complete**: Rollback everything (RollbackAll - use with caution)
//   - **Partial**: Rollback subset based on custom criteria
//
// # Data Structures
//
// ## Migration
//
// The Migration type represents a single database migration:
//
//   - **Version**: Unique version identifier (e.g., "001", "20231030_1430")
//   - **Name**: Human-readable migration name (e.g., "create_users_table")
//   - **Description**: Detailed description of migration purpose
//   - **Up**: Forward migration function (apply changes)
//   - **Down**: Backward migration function (revert changes)
//   - **Timestamp**: Creation timestamp for ordering
//
// ## MigrationRegistry
//
// Thread-safe registry for migration storage:
//
//   - **Register**: Add migration to registry with validation
//   - **Get**: Retrieve migration by version
//   - **GetAll**: Get all migrations sorted by version
//   - **GetRange**: Get migrations within version range
//   - **Has**: Check if version exists
//   - **Count**: Get total migration count
//   - **GetVersions**: Get all version identifiers
//   - **Clear**: Remove all migrations (testing only)
//
// ## MigrationPlan
//
// Execution plan for migrations:
//
//   - **Migrations**: Ordered list of migrations to execute
//   - **Direction**: Up (apply) or Down (rollback)
//   - **CreatedAt**: Plan creation timestamp
//   - **Execute**: Run migrations in order with error handling
//   - **Validate**: Verify plan completeness and correctness
//
// ## MigrationRecord
//
// Historical record of migration execution:
//
//   - **Version**: Migration version identifier
//   - **Name**: Migration name
//   - **AppliedAt**: Execution timestamp
//   - **Status**: Pending, Applied, Failed, RolledBack
//   - **ErrorMsg**: Error message if failed
//
// ## SQLGenerator
//
// Automated SQL generation from Go structs:
//
//   - **CREATE TABLE**: Generate table creation SQL
//   - **ALTER TABLE**: Generate schema modification SQL
//   - **DROP TABLE**: Generate table deletion SQL
//   - **CREATE INDEX**: Generate index creation SQL
//   - **Foreign Keys**: Generate relationship constraints
//
// # Context Data Contracts
//
// ## Input Data (from parser module)
//
// The migration module expects the following data in Context:
//
//   - **parser.struct_metadata**: Struct definitions with table annotations
//   - **parser.relationships**: Inter-table relationships for foreign keys
//
// ## Output Data (stored by migration module)
//
// After successful processing, the module stores:
//
//   - **migration.all**: All registered migrations ([]*Migration)
//   - **migration.count**: Total migration count (int)
//   - **migration.plan**: Current execution plan (*MigrationPlan)
//   - **migration.version_manager**: Version manager instance (*VersionManager)
//   - **migration.rollback_manager**: Rollback manager instance (*RollbackManager)
//   - **migration.applied**: Applied migration versions ([]string)
//   - **migration.current_version**: Current database version (string)
//
// # Events
//
// The migration module publishes the following events via EventBus:
//
//   - **before.migrate**: Before starting migration execution
//   - **migration.up.start**: Before executing specific up migration
//   - **migration.up.complete**: After successful up migration
//   - **migration.down.start**: Before executing specific down migration
//   - **migration.down.complete**: After successful down migration
//   - **migration.failed**: When migration execution fails
//   - **rollback.start**: Before starting rollback operation
//   - **rollback.complete**: After successful rollback
//   - **after.migrate**: After all migrations complete
//
// Other modules can subscribe to these events for logging, metrics, or
// post-migration operations.
//
// # Error Handling
//
// The migration module returns errors in the following scenarios:
//
//   - **Missing parser data**: Required struct metadata not found
//   - **Invalid migration**: Missing version, name, or up/down function
//   - **Duplicate version**: Version already registered
//   - **Migration execution failed**: SQL error, constraint violation
//   - **Rollback failed**: Down migration error
//   - **Invalid version**: Target version doesn't exist
//   - **State inconsistency**: Applied version not in registry
//   - **Concurrent modification**: Race condition detected
//
// All errors include full context (version, name, error message) for debugging.
//
// # Module Integration
//
// ## Dependencies
//
// The migration module depends on:
//
//   - **parser**: Provides struct metadata for SQL generation
//
// The parser must complete successfully before migration runs.
//
// ## Dependents
//
// These modules may depend on migration output:
//
//   - **builder**: Includes migration files in build artifacts
//   - **deployment**: Executes migrations during deployment
//   - **testing**: Uses migrations for test database setup
//
// ## Priority
//
// The migration module runs with PriorityNormal, executing after parser
// and before modules that need schema definitions.
//
// # Configuration
//
// Migration behavior is configured via core.Config:
//
//   - **Config.Migration.Directory**: Migration file directory
//   - **Config.Migration.AutoExecute**: Auto-execute on startup (default: false)
//   - **Config.Migration.VersionFormat**: Version identifier format
//   - **Config.Migration.HistoryTable**: Table for version tracking
//
// # SQL Generation
//
// ## Automatic SQL Generation
//
// The SQLGenerator produces SQL from struct definitions:
//
//	type User struct {
//	    ID        int       `db:"id,pk,auto"`
//	    Email     string    `db:"email,unique"`
//	    Name      string    `db:"name"`
//	    CreatedAt time.Time `db:"created_at"`
//	}
//
//	// Generated SQL:
//	// CREATE TABLE users (
//	//     id SERIAL PRIMARY KEY,
//	//     email VARCHAR(255) UNIQUE NOT NULL,
//	//     name VARCHAR(255) NOT NULL,
//	//     created_at TIMESTAMP DEFAULT NOW()
//	// );
//
// ## Supported Features
//
//   - **Primary Keys**: Auto-increment, composite keys
//   - **Foreign Keys**: With ON DELETE/ON UPDATE actions
//   - **Indexes**: Unique, partial, multi-column
//   - **Constraints**: NOT NULL, CHECK, DEFAULT
//   - **Types**: All standard SQL types with Go type mapping
//
// # Performance Considerations
//
// ## Transaction Wrapping
//
// All migrations should be wrapped in transactions when possible:
//
//   - **Atomicity**: All changes succeed or all fail
//   - **Isolation**: No partial states visible to other connections
//   - **Rollback**: Easy revert on error
//
// The migration system provides transaction helpers for common patterns.
//
// ## Batch Operations
//
// For large data migrations, use batching:
//
//   - Process records in chunks (1000-10000 at a time)
//   - Commit after each batch for progress tracking
//   - Log progress for long-running migrations
//   - Use cursors for very large datasets
//
// ## Performance Testing
//
// Test migrations against production-sized datasets:
//
//   - Create test database with representative data volume
//   - Measure migration execution time
//   - Monitor memory usage during migration
//   - Test rollback performance
//
// # Testing
//
// ## Unit Tests
//
// Each component has comprehensive unit tests:
//
//   - migration_test.go: Core module tests
//   - registry_test.go: Registry operations tests
//   - version_manager_test.go: Version tracking tests (PO-051)
//   - rollback_test.go: Rollback operations tests (PO-052)
//   - sql_generator_test.go: SQL generation tests
//
// ## Integration Tests
//
// Integration tests verify end-to-end migration workflows with real
// database connections (PostgreSQL, MySQL, SQLite).
//
// ## Test Coverage
//
// Current coverage: 93%+ for core migration logic.
// Run coverage: go test -coverprofile=coverage.out ./modules/migration/
//
// # Usage Examples
//
// ## Basic Migration Definition
//
// Define a migration with up and down functions:
//
//	migration := &migration.Migration{
//	    Version: "001",
//	    Name:    "create_users_table",
//	    Description: "Create users table with basic fields",
//	    Up: func(ctx *core.Context) error {
//	        ctx.Logger.Info("Creating users table")
//	        // Execute: CREATE TABLE users (...)
//	        return nil
//	    },
//	    Down: func(ctx *core.Context) error {
//	        ctx.Logger.Info("Dropping users table")
//	        // Execute: DROP TABLE users
//	        return nil
//	    },
//	    Timestamp: time.Now(),
//	}
//
// ## Using the Migration Module
//
// Register and execute migrations:
//
//	module := migration.NewMigrationModule()
//	if err := module.Register(migration); err != nil {
//	    log.Fatal(err)
//	}
//
//	cfg := core.DefaultConfig()
//	logger := core.NewLogger(cfg.Logging)
//	ctx := core.NewContext(cfg, logger)
//
//	module.Init(ctx)
//	module.Process(ctx)
//
// ## Version Management (PO-051)
//
// Track migration state:
//
//	vm := migration.NewVersionManager()
//
//	// Mark migration as applied
//	vm.MarkAsApplied("001", "create_users_table")
//
//	// Check if applied
//	if vm.IsApplied("001") {
//	    log.Println("Migration 001 already applied")
//	}
//
//	// Get current version
//	current := vm.GetCurrentVersion()
//	fmt.Printf("Current database version: %s\n", current)
//
//	// Get migration history
//	history := vm.GetHistory()
//	for _, record := range history {
//	    fmt.Printf("%s: %s (%s) - %s\n",
//	        record.Version,
//	        record.Name,
//	        record.Status,
//	        record.AppliedAt)
//	}
//
// ## Rollback Operations (PO-052)
//
// Safely rollback migrations:
//
//	registry := migration.NewMigrationRegistry()
//	vm := migration.NewVersionManager()
//	rm := migration.NewRollbackManager(registry, vm)
//
//	// Check if rollback is safe
//	can, reason := rm.CanRollback("003")
//	if !can {
//	    log.Printf("Cannot rollback: %s", reason)
//	    return
//	}
//
//	// Preview rollback plan
//	plan, err := rm.GetRollbackPlan("003")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Will rollback %d migrations:\n", len(plan))
//	for _, m := range plan {
//	    fmt.Printf("  - %s: %s\n", m.Version, m.Name)
//	}
//
//	// Execute rollback
//	if err := rm.RollbackToVersion(ctx, "003"); err != nil {
//	    log.Fatal(err)
//	}
//
// ## Rollback Last Migration
//
// Rollback the most recent change:
//
//	rm := migration.NewRollbackManager(registry, vm)
//
//	if err := rm.RollbackLast(ctx); err != nil {
//	    log.Fatalf("Rollback failed: %v", err)
//	}
//
// ## Creating Execution Plans
//
// Define and validate migration plans:
//
//	plan := &migration.MigrationPlan{
//	    Migrations: registry.GetRange("001", "005"),
//	    Direction:  migration.DirectionUp,
//	    CreatedAt:  time.Now(),
//	}
//
//	if err := plan.Validate(); err != nil {
//	    log.Fatal(err)
//	}
//
//	if err := plan.Execute(ctx); err != nil {
//	    log.Fatal(err)
//	}
//
// ## SQL Generation
//
// Generate SQL from struct definitions:
//
//	generator := migration.NewSQLGenerator()
//	sql, err := generator.GenerateCreateTable(userStruct)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(sql)
//
// # Best Practices
//
// ## Version Naming
//
// Use consistent version naming conventions:
//
//   - **Sequential**: 001, 002, 003 (simple, predictable)
//   - **Timestamp**: 20231030_143000 (time-based, no conflicts)
//   - **Semantic**: 1.0.0, 1.0.1 (version-based)
//   - **Hybrid**: 001_20231030 (both sequential and time)
//
// Choose one convention and stick to it throughout the project.
//
// ## Migration Atomicity
//
// Keep migrations atomic and focused:
//
//   - One logical change per migration
//   - Avoid mixing schema and data changes
//   - Use transactions where supported
//   - Test both up and down migrations
//
// ## Down Migration Design
//
// Always provide working down migrations:
//
//   - Mirror up operations exactly
//   - Preserve data when possible
//   - Document data loss scenarios
//   - Test rollback before production
//
// ## Testing Strategy
//
// Test migrations thoroughly:
//
//   - Unit test up and down functions
//   - Integration test with real database
//   - Test rollback after each migration
//   - Test migration on production-sized data
//
// ## Production Rollout
//
// Deploy migrations safely:
//
//   - Review migration plan before execution
//   - Backup database before migrating
//   - Test in staging environment first
//   - Monitor migration progress
//   - Have rollback plan ready
//
// # Common Patterns
//
// ## Adding a Table
//
//	Up: func(ctx *core.Context) error {
//	    sql := `CREATE TABLE posts (
//	        id SERIAL PRIMARY KEY,
//	        user_id INT NOT NULL REFERENCES users(id),
//	        title VARCHAR(255) NOT NULL,
//	        content TEXT,
//	        created_at TIMESTAMP DEFAULT NOW()
//	    )`
//	    // Execute SQL
//	    return nil
//	}
//
//	Down: func(ctx *core.Context) error {
//	    sql := "DROP TABLE posts"
//	    // Execute SQL
//	    return nil
//	}
//
// ## Adding a Column
//
//	Up: func(ctx *core.Context) error {
//	    sql := "ALTER TABLE users ADD COLUMN phone VARCHAR(20)"
//	    // Execute SQL
//	    return nil
//	}
//
//	Down: func(ctx *core.Context) error {
//	    sql := "ALTER TABLE users DROP COLUMN phone"
//	    // Execute SQL
//	    return nil
//	}
//
// ## Data Migration
//
//	Up: func(ctx *core.Context) error {
//	    sql := `UPDATE users SET status = 'active' WHERE created_at > NOW() - INTERVAL '30 days'`
//	    // Execute SQL
//	    return nil
//	}
//
//	Down: func(ctx *core.Context) error {
//	    sql := `UPDATE users SET status = NULL`
//	    // Execute SQL
//	    return nil
//	}
//
// # Troubleshooting
//
// ## Migration Failed Mid-Execution
//
// **Problem**: Migration fails partway through
//
// **Solution**:
//   - Check if database supports transactions
//   - Wrap migration in transaction for atomicity
//   - Manually rollback partial changes
//   - Fix issue and re-run migration
//
// ## Rollback Not Working
//
// **Problem**: Down migration fails or is incomplete
//
// **Solution**:
//   - Verify down function mirrors up function
//   - Test down migration independently
//   - Check for missing rollback logic
//   - Manually revert changes if needed
//
// ## Version Conflict
//
// **Problem**: Two migrations with same version
//
// **Solution**:
//   - Use timestamp-based versions to avoid conflicts
//   - Coordinate with team on version assignment
//   - Renumber conflicting migration
//
// ## Missing Migration File
//
// **Problem**: Version recorded but migration file missing
//
// **Solution**:
//   - Recreate migration file from version history
//   - Or manually mark version as not applied
//   - Document why migration is missing
//
// # See Also
//
// Related documentation:
//
//   - [Parser Module](../parser/doc.go) - Provides struct metadata for SQL generation
//   - [Core Package](../../core/doc.go) - Module interface and lifecycle
//   - [PO-051 Completion Report](/Users/kousha/Sites/Local/GoMeta1/reports/COMPLETION/PO-051-FINAL-COMPLETION-REPORT.md) - Migration Versioning
//   - [PO-052 Completion Report](/Users/kousha/Sites/Local/GoMeta1/reports/COMPLETION/PO-052-completion-report.md) - Rollback Support
//   - [ARCHITECTURE.md](/Users/kousha/Sites/Local/GoMeta1/ARCHITECTURE.md) - System architecture
//   - [CLAUDE.md](/Users/kousha/Sites/Local/GoMeta1/CLAUDE.md) - Development patterns
//   - [MODULES.md](/Users/kousha/Sites/Local/GoMeta1/docs/TECHNICAL/MODULES.md) - Module system reference
//
// For more information about database migrations:
//   - https://en.wikipedia.org/wiki/Schema_migration
//   - https://www.martinfowler.com/articles/evodb.html
package migration
