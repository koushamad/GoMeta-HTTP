package migration

import (
	"fmt"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

func TestNewMigrationModule(t *testing.T) {
	module := NewMigrationModule()

	if module == nil {
		t.Fatal("Expected non-nil module")
	}

	if module.registry == nil {
		t.Fatal("Expected non-nil registry")
	}
}

func TestMigrationModuleName(t *testing.T) {
	module := NewMigrationModule()

	if module.Name() != "migration" {
		t.Errorf("Expected name 'migration', got %s", module.Name())
	}
}

func TestMigrationModuleDependsOn(t *testing.T) {
	module := NewMigrationModule()
	deps := module.DependsOn()

	if len(deps) != 1 {
		t.Errorf("Expected 1 dependency, got %d", len(deps))
	}

	if deps[0] != "parser" {
		t.Errorf("Expected dependency 'parser', got %s", deps[0])
	}
}

func TestMigrationModulePriority(t *testing.T) {
	module := NewMigrationModule()
	priority := module.Priority()

	if priority != core.PriorityNormal {
		t.Errorf("Expected priority %d, got %d", core.PriorityNormal, priority)
	}
}

func TestMigrationModuleInit(t *testing.T) {
	module := NewMigrationModule()
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	err := module.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
}

func TestMigrationModuleProcess(t *testing.T) {
	module := NewMigrationModule()
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Register some test migrations
	migration1 := &Migration{
		Version:     "001",
		Name:        "create_users",
		Description: "Create users table",
		Up: func(ctx *core.Context) error {
			return nil
		},
		Down: func(ctx *core.Context) error {
			return nil
		},
		Timestamp: time.Now(),
	}

	migration2 := &Migration{
		Version:     "002",
		Name:        "create_posts",
		Description: "Create posts table",
		Up: func(ctx *core.Context) error {
			return nil
		},
		Down: func(ctx *core.Context) error {
			return nil
		},
		Timestamp: time.Now(),
	}

	if err := module.Register(migration1); err != nil {
		t.Fatalf("Failed to register migration1: %v", err)
	}

	if err := module.Register(migration2); err != nil {
		t.Fatalf("Failed to register migration2: %v", err)
	}

	// Initialize and process
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify migrations were stored in context
	migrations, ok := ctx.Get("migration.all")
	if !ok {
		t.Fatal("Expected migrations in context")
	}

	migrationsSlice, ok := migrations.([]*Migration)
	if !ok {
		t.Fatal("Expected migrations to be []*Migration")
	}

	if len(migrationsSlice) != 2 {
		t.Errorf("Expected 2 migrations, got %d", len(migrationsSlice))
	}

	// Verify count
	count, ok := ctx.Get("migration.count")
	if !ok {
		t.Fatal("Expected migration count in context")
	}

	if count != 2 {
		t.Errorf("Expected count 2, got %d", count)
	}

	// Verify migration plan
	plan, ok := ctx.Get("migration.plan")
	if !ok {
		t.Fatal("Expected migration plan in context")
	}

	migrationPlan, ok := plan.(*MigrationPlan)
	if !ok {
		t.Fatal("Expected plan to be *MigrationPlan")
	}

	if len(migrationPlan.Migrations) != 2 {
		t.Errorf("Expected 2 migrations in plan, got %d", len(migrationPlan.Migrations))
	}

	if migrationPlan.Direction != DirectionUp {
		t.Errorf("Expected direction UP, got %s", migrationPlan.Direction)
	}
}

func TestMigrationModuleShutdown(t *testing.T) {
	module := NewMigrationModule()
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	err := module.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

func TestMigrationModuleRegister(t *testing.T) {
	module := NewMigrationModule()

	migration := &Migration{
		Version:     "001",
		Name:        "test",
		Description: "Test migration",
		Up: func(ctx *core.Context) error {
			return nil
		},
		Down: func(ctx *core.Context) error {
			return nil
		},
		Timestamp: time.Now(),
	}

	err := module.Register(migration)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	// Verify registration
	if module.GetRegistry().Count() != 1 {
		t.Errorf("Expected 1 migration, got %d", module.GetRegistry().Count())
	}
}

func TestMigrationPlanExecute(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	upExecuted := false
	downExecuted := false

	migration := &Migration{
		Version:     "001",
		Name:        "test",
		Description: "Test migration",
		Up: func(ctx *core.Context) error {
			upExecuted = true
			ctx.Set("test.up", true)
			return nil
		},
		Down: func(ctx *core.Context) error {
			downExecuted = true
			ctx.Set("test.down", true)
			return nil
		},
		Timestamp: time.Now(),
	}

	// Test UP direction
	plan := &MigrationPlan{
		Migrations: []*Migration{migration},
		Direction:  DirectionUp,
		CreatedAt:  time.Now(),
	}

	if err := plan.Execute(ctx); err != nil {
		t.Fatalf("Execute UP failed: %v", err)
	}

	if !upExecuted {
		t.Error("Expected Up to be executed")
	}

	if downExecuted {
		t.Error("Did not expect Down to be executed")
	}

	// Reset and test DOWN direction
	upExecuted = false
	downExecuted = false

	plan.Direction = DirectionDown
	if err := plan.Execute(ctx); err != nil {
		t.Fatalf("Execute DOWN failed: %v", err)
	}

	if upExecuted {
		t.Error("Did not expect Up to be executed")
	}

	if !downExecuted {
		t.Error("Expected Down to be executed")
	}
}

func TestMigrationPlanExecuteWithError(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	migration := &Migration{
		Version:     "001",
		Name:        "test",
		Description: "Test migration",
		Up: func(ctx *core.Context) error {
			return fmt.Errorf("test error")
		},
		Down: func(ctx *core.Context) error {
			return nil
		},
		Timestamp: time.Now(),
	}

	plan := &MigrationPlan{
		Migrations: []*Migration{migration},
		Direction:  DirectionUp,
		CreatedAt:  time.Now(),
	}

	err := plan.Execute(ctx)
	if err == nil {
		t.Fatal("Expected error from Execute")
	}

	if err.Error() != "migration 001 up failed: test error" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestMigrationPlanValidate(t *testing.T) {
	tests := []struct {
		name      string
		plan      *MigrationPlan
		expectErr bool
		errorMsg  string
	}{
		{
			name: "valid plan",
			plan: &MigrationPlan{
				Migrations: []*Migration{
					{
						Version: "001",
						Name:    "test",
						Up:      func(ctx *core.Context) error { return nil },
						Down:    func(ctx *core.Context) error { return nil },
					},
				},
				Direction: DirectionUp,
			},
			expectErr: false,
		},
		{
			name: "empty plan",
			plan: &MigrationPlan{
				Migrations: []*Migration{},
				Direction:  DirectionUp,
			},
			expectErr: true,
			errorMsg:  "migration plan is empty",
		},
		{
			name: "duplicate versions",
			plan: &MigrationPlan{
				Migrations: []*Migration{
					{
						Version: "001",
						Name:    "test1",
						Up:      func(ctx *core.Context) error { return nil },
						Down:    func(ctx *core.Context) error { return nil },
					},
					{
						Version: "001",
						Name:    "test2",
						Up:      func(ctx *core.Context) error { return nil },
						Down:    func(ctx *core.Context) error { return nil },
					},
				},
				Direction: DirectionUp,
			},
			expectErr: true,
			errorMsg:  "duplicate migration version: 001",
		},
		{
			name: "missing Up function",
			plan: &MigrationPlan{
				Migrations: []*Migration{
					{
						Version: "001",
						Name:    "test",
						Up:      nil,
						Down:    func(ctx *core.Context) error { return nil },
					},
				},
				Direction: DirectionUp,
			},
			expectErr: true,
			errorMsg:  "migration 001 missing Up function",
		},
		{
			name: "missing Down function",
			plan: &MigrationPlan{
				Migrations: []*Migration{
					{
						Version: "001",
						Name:    "test",
						Up:      func(ctx *core.Context) error { return nil },
						Down:    nil,
					},
				},
				Direction: DirectionUp,
			},
			expectErr: true,
			errorMsg:  "migration 001 missing Down function",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.plan.Validate()

			if tt.expectErr && err == nil {
				t.Fatal("Expected error but got none")
			}

			if !tt.expectErr && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if tt.expectErr && err.Error() != tt.errorMsg {
				t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
			}
		})
	}
}

func TestMigrationSorting(t *testing.T) {
	module := NewMigrationModule()
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Register migrations in random order
	migrations := []*Migration{
		{Version: "003", Name: "third", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }, Timestamp: time.Now()},
		{Version: "001", Name: "first", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }, Timestamp: time.Now()},
		{Version: "002", Name: "second", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }, Timestamp: time.Now()},
	}

	for _, migration := range migrations {
		if err := module.Register(migration); err != nil {
			t.Fatalf("Failed to register migration: %v", err)
		}
	}

	// Process
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Get sorted migrations
	result, ok := ctx.Get("migration.all")
	if !ok {
		t.Fatal("Expected migrations in context")
	}

	sortedMigrations := result.([]*Migration)

	// Verify sorting
	if sortedMigrations[0].Version != "001" {
		t.Errorf("Expected first version '001', got %s", sortedMigrations[0].Version)
	}

	if sortedMigrations[1].Version != "002" {
		t.Errorf("Expected second version '002', got %s", sortedMigrations[1].Version)
	}

	if sortedMigrations[2].Version != "003" {
		t.Errorf("Expected third version '003', got %s", sortedMigrations[2].Version)
	}
}
