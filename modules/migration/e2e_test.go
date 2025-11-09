//go:build e2e
// +build e2e

package migration_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/migration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestE2E_Migration_FullPipeline tests the complete migration module pipeline
func TestE2E_Migration_FullPipeline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Migration Full Pipeline E2E ===")

	// Create migration module
	module := migration.NewMigrationModule()
	require.NotNil(t, module, "Migration module should be created")
	t.Log("✓ Created migration module")

	// Verify module metadata
	assert.Equal(t, "migration", module.Name(), "Module name should be 'migration'")
	assert.Equal(t, []string{"parser"}, module.DependsOn(), "Should depend on parser")
	assert.Equal(t, core.PriorityNormal, module.Priority(), "Should have normal priority")
	t.Log("✓ Verified module metadata")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Register some test migrations
	migration1 := &migration.Migration{
		Version:     "001",
		Name:        "create_users",
		Description: "Create users table",
		Up: func(ctx *core.Context) error {
			ctx.Logger.Info("Running migration 001 UP")
			return nil
		},
		Down: func(ctx *core.Context) error {
			ctx.Logger.Info("Running migration 001 DOWN")
			return nil
		},
		Timestamp: time.Now(),
	}

	migration2 := &migration.Migration{
		Version:     "002",
		Name:        "create_products",
		Description: "Create products table",
		Up: func(ctx *core.Context) error {
			ctx.Logger.Info("Running migration 002 UP")
			return nil
		},
		Down: func(ctx *core.Context) error {
			ctx.Logger.Info("Running migration 002 DOWN")
			return nil
		},
		Timestamp: time.Now(),
	}

	err := module.Register(migration1)
	require.NoError(t, err, "Migration 1 should register successfully")

	err = module.Register(migration2)
	require.NoError(t, err, "Migration 2 should register successfully")
	t.Log("✓ Registered test migrations")

	// Test initialization
	t.Log("Initializing migration module...")
	err = module.Init(ctx)
	require.NoError(t, err, "Migration module Init should succeed")
	t.Log("✓ Migration module initialized")

	// Test processing
	t.Log("Processing migration module...")
	err = module.Process(ctx)
	require.NoError(t, err, "Migration module Process should succeed")
	t.Log("✓ Processing completed")

	// Verify migrations stored in context
	allMigrations, ok := ctx.Get("migration.all")
	require.True(t, ok, "migration.all should be in context")
	require.NotNil(t, allMigrations, "All migrations should not be nil")
	migrationList := allMigrations.([]*migration.Migration)
	assert.Len(t, migrationList, 2, "Should have 2 migrations")
	t.Log("✓ All migrations available in context")

	// Verify migration count
	count, ok := ctx.Get("migration.count")
	require.True(t, ok, "migration.count should be in context")
	assert.Equal(t, 2, count, "Migration count should be 2")
	t.Log("✓ Migration count available in context")

	// Verify migration plan
	plan, ok := ctx.Get("migration.plan")
	require.True(t, ok, "migration.plan should be in context")
	require.NotNil(t, plan, "Migration plan should not be nil")
	migrationPlan := plan.(*migration.MigrationPlan)
	assert.Len(t, migrationPlan.Migrations, 2, "Plan should have 2 migrations")
	assert.Equal(t, migration.DirectionUp, migrationPlan.Direction, "Plan direction should be UP")
	t.Log("✓ Migration plan available in context")

	// Verify migrations are sorted by version
	assert.Equal(t, "001", migrationList[0].Version, "First migration should be 001")
	assert.Equal(t, "002", migrationList[1].Version, "Second migration should be 002")
	t.Log("✓ Migrations sorted correctly by version")

	// Test shutdown
	err = module.Shutdown(ctx)
	require.NoError(t, err, "Migration module Shutdown should succeed")
	t.Log("✓ Migration module shutdown complete")

	t.Log("✅ Migration full pipeline E2E test passed")
}

// TestE2E_Migration_MultipleMigrations tests multiple migration registration
func TestE2E_Migration_MultipleMigrations(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Migration Multiple Migrations E2E ===")

	// Create migration module
	module := migration.NewMigrationModule()
	t.Log("✓ Created migration module")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Register migrations in non-sequential order to test sorting
	migrations := []*migration.Migration{
		{
			Version:     "003",
			Name:        "add_indexes",
			Description: "Add database indexes",
			Up:          func(ctx *core.Context) error { return nil },
			Down:        func(ctx *core.Context) error { return nil },
			Timestamp:   time.Now(),
		},
		{
			Version:     "001",
			Name:        "init_schema",
			Description: "Initialize database schema",
			Up:          func(ctx *core.Context) error { return nil },
			Down:        func(ctx *core.Context) error { return nil },
			Timestamp:   time.Now(),
		},
		{
			Version:     "002",
			Name:        "add_tables",
			Description: "Add application tables",
			Up:          func(ctx *core.Context) error { return nil },
			Down:        func(ctx *core.Context) error { return nil },
			Timestamp:   time.Now(),
		},
	}

	for _, mig := range migrations {
		err := module.Register(mig)
		require.NoError(t, err, "Migration %s should register successfully", mig.Version)
	}
	t.Logf("✓ Registered %d migrations", len(migrations))

	// Get registry
	registry := module.GetRegistry()
	require.NotNil(t, registry, "Registry should not be nil")

	// Verify count
	count := registry.Count()
	assert.Equal(t, 3, count, "Should have 3 registered migrations")
	t.Logf("✓ Registry count: %d", count)

	// Verify all migrations are present
	allMigs := registry.GetAll()
	assert.Len(t, allMigs, 3, "GetAll should return 3 migrations")
	t.Log("✓ GetAll returns correct number of migrations")

	// Verify sorting (should be 001, 002, 003)
	assert.Equal(t, "001", allMigs[0].Version, "First should be version 001")
	assert.Equal(t, "002", allMigs[1].Version, "Second should be version 002")
	assert.Equal(t, "003", allMigs[2].Version, "Third should be version 003")
	t.Log("✓ Migrations sorted correctly: 001 → 002 → 003")

	// Test GetVersions
	versions := registry.GetVersions()
	assert.Equal(t, []string{"001", "002", "003"}, versions, "GetVersions should return sorted versions")
	t.Log("✓ GetVersions returns sorted list")

	// Test Has
	assert.True(t, registry.Has("001"), "Should have version 001")
	assert.True(t, registry.Has("002"), "Should have version 002")
	assert.True(t, registry.Has("003"), "Should have version 003")
	assert.False(t, registry.Has("004"), "Should not have version 004")
	t.Log("✓ Has method works correctly")

	// Test Get
	mig, exists := registry.Get("002")
	require.True(t, exists, "Should find migration 002")
	assert.Equal(t, "add_tables", mig.Name, "Migration 002 should be 'add_tables'")
	t.Log("✓ Get method retrieves correct migration")

	// Initialize and process
	require.NoError(t, module.Init(ctx))
	err := module.Process(ctx)
	require.NoError(t, err, "Process should succeed")
	t.Log("✓ Processing completed")

	// Verify context data
	contextMigs, ok := ctx.Get("migration.all")
	require.True(t, ok)
	assert.Len(t, contextMigs.([]*migration.Migration), 3, "Context should have 3 migrations")
	t.Log("✓ All migrations stored in context")

	// Shutdown
	require.NoError(t, module.Shutdown(ctx))
	t.Log("✅ Migration multiple migrations E2E test passed")
}

// TestE2E_Migration_PlanExecution tests migration plan execution
func TestE2E_Migration_PlanExecution(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Migration Plan Execution E2E ===")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Track execution
	var upExecuted, downExecuted bool

	// Create test migrations
	testMigration := &migration.Migration{
		Version:     "001",
		Name:        "test_migration",
		Description: "Test migration",
		Up: func(ctx *core.Context) error {
			upExecuted = true
			ctx.Logger.Info("Test migration UP executed")
			return nil
		},
		Down: func(ctx *core.Context) error {
			downExecuted = true
			ctx.Logger.Info("Test migration DOWN executed")
			return nil
		},
		Timestamp: time.Now(),
	}

	// Test UP direction
	t.Log("Testing UP migration...")
	planUp := &migration.MigrationPlan{
		Migrations: []*migration.Migration{testMigration},
		Direction:  migration.DirectionUp,
		CreatedAt:  time.Now(),
	}

	err := planUp.Execute(ctx)
	require.NoError(t, err, "UP migration should execute successfully")
	assert.True(t, upExecuted, "UP function should be executed")
	t.Log("✓ UP migration executed successfully")

	// Reset flags
	upExecuted = false
	downExecuted = false

	// Test DOWN direction
	t.Log("Testing DOWN migration...")
	planDown := &migration.MigrationPlan{
		Migrations: []*migration.Migration{testMigration},
		Direction:  migration.DirectionDown,
		CreatedAt:  time.Now(),
	}

	err = planDown.Execute(ctx)
	require.NoError(t, err, "DOWN migration should execute successfully")
	assert.True(t, downExecuted, "DOWN function should be executed")
	assert.False(t, upExecuted, "UP function should not be executed in DOWN direction")
	t.Log("✓ DOWN migration executed successfully")

	// Test plan validation
	t.Log("Testing plan validation...")
	emptyPlan := &migration.MigrationPlan{
		Migrations: []*migration.Migration{},
		Direction:  migration.DirectionUp,
		CreatedAt:  time.Now(),
	}

	err = emptyPlan.Validate()
	assert.Error(t, err, "Empty plan should fail validation")
	assert.Contains(t, err.Error(), "empty", "Error should mention empty plan")
	t.Log("✓ Empty plan validation works")

	// Test valid plan validation
	validPlan := &migration.MigrationPlan{
		Migrations: []*migration.Migration{testMigration},
		Direction:  migration.DirectionUp,
		CreatedAt:  time.Now(),
	}

	err = validPlan.Validate()
	require.NoError(t, err, "Valid plan should pass validation")
	t.Log("✓ Valid plan passes validation")

	t.Log("✅ Migration plan execution E2E test passed")
}

// TestE2E_Migration_Events tests event publishing
func TestE2E_Migration_Events(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}

	t.Log("=== Testing Migration Events E2E ===")

	// Create migration module
	module := migration.NewMigrationModule()
	t.Log("✓ Created migration module")

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Setup event tracking with mutex for race-free access
	var mu sync.Mutex
	var beforeMigrateReceived, afterMigrateReceived bool
	var beforeMigrateCount, afterMigrateCount int

	ctx.EventBus.Subscribe("before.migrate", func(event core.Event) {
		mu.Lock()
		defer mu.Unlock()
		beforeMigrateReceived = true
		if data, ok := event.Data.(map[string]interface{}); ok {
			if count, ok := data["migration_count"].(int); ok {
				beforeMigrateCount = count
			}
		}
		t.Log("✓ Received before.migrate event")
	})

	ctx.EventBus.Subscribe("after.migrate", func(event core.Event) {
		mu.Lock()
		defer mu.Unlock()
		afterMigrateReceived = true
		if data, ok := event.Data.(map[string]interface{}); ok {
			if count, ok := data["migration_count"].(int); ok {
				afterMigrateCount = count
			}
		}
		t.Log("✓ Received after.migrate event")
	})

	// Register test migrations
	for i := 1; i <= 3; i++ {
		mig := &migration.Migration{
			Version:     fmt.Sprintf("00%d", i),
			Name:        fmt.Sprintf("migration_%d", i),
			Description: fmt.Sprintf("Test migration %d", i),
			Up:          func(ctx *core.Context) error { return nil },
			Down:        func(ctx *core.Context) error { return nil },
			Timestamp:   time.Now(),
		}
		err := module.Register(mig)
		require.NoError(t, err)
	}
	t.Log("✓ Registered 3 test migrations")

	// Initialize and process
	require.NoError(t, module.Init(ctx))
	err := module.Process(ctx)
	require.NoError(t, err, "Process should succeed")
	t.Log("✓ Processing completed")

	// Give events a moment to propagate
	time.Sleep(10 * time.Millisecond)

	// Verify events were published (with mutex protection)
	mu.Lock()
	beforeReceived := beforeMigrateReceived
	afterReceived := afterMigrateReceived
	beforeCount := beforeMigrateCount
	afterCount := afterMigrateCount
	mu.Unlock()

	assert.True(t, beforeReceived, "before.migrate event should be published")
	assert.True(t, afterReceived, "after.migrate event should be published")
	t.Log("✓ All migration events published")

	// Verify event data
	assert.Equal(t, 3, beforeCount, "before.migrate should have count 3")
	assert.Equal(t, 3, afterCount, "after.migrate should have count 3")
	t.Log("✓ Event data contains correct migration count")

	// Shutdown
	require.NoError(t, module.Shutdown(ctx))
	t.Log("✅ Migration events E2E test passed")
}
