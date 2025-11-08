package migration

import (
	"fmt"
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

func TestNewRollbackManager(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	if rm == nil {
		t.Fatal("Expected non-nil rollback manager")
	}

	if rm.registry == nil {
		t.Error("Expected non-nil registry")
	}

	if rm.versionManager == nil {
		t.Error("Expected non-nil version manager")
	}
}

func TestRollbackToVersion(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create test migrations
	migrations := []*Migration{
		{
			Version: "001",
			Name:    "first",
			Up:      func(ctx *core.Context) error { ctx.Set("up_001", true); return nil },
			Down:    func(ctx *core.Context) error { ctx.Set("down_001", true); return nil },
		},
		{
			Version: "002",
			Name:    "second",
			Up:      func(ctx *core.Context) error { ctx.Set("up_002", true); return nil },
			Down:    func(ctx *core.Context) error { ctx.Set("down_002", true); return nil },
		},
		{
			Version: "003",
			Name:    "third",
			Up:      func(ctx *core.Context) error { ctx.Set("up_003", true); return nil },
			Down:    func(ctx *core.Context) error { ctx.Set("down_003", true); return nil },
		},
	}

	// Register and apply migrations
	for _, m := range migrations {
		registry.Register(m)
		m.Up(ctx)
		vm.MarkAsApplied(m.Version, m.Name)
	}

	// Rollback to version 001
	err := rm.RollbackToVersion(ctx, "001")
	if err != nil {
		t.Fatalf("RollbackToVersion failed: %v", err)
	}

	// Verify migrations 002 and 003 were rolled back
	if _, ok := ctx.Get("down_002"); !ok {
		t.Error("Expected migration 002 to be rolled back")
	}

	if _, ok := ctx.Get("down_003"); !ok {
		t.Error("Expected migration 003 to be rolled back")
	}

	// Verify version 001 is still applied
	if !vm.IsApplied("001") {
		t.Error("Expected version 001 to still be applied")
	}

	// Verify versions 002 and 003 are marked as rolled back
	record002, _ := vm.GetRecord("002")
	if record002.Status != StatusRolledBack {
		t.Errorf("Expected status rolled_back for 002, got %s", record002.Status)
	}

	record003, _ := vm.GetRecord("003")
	if record003.Status != StatusRolledBack {
		t.Errorf("Expected status rolled_back for 003, got %s", record003.Status)
	}
}

func TestRollbackToVersionErrors(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(*MigrationRegistry, *VersionManager)
		targetVersion string
		expectError   bool
		errorContains string
	}{
		{
			name: "no migrations applied",
			setup: func(r *MigrationRegistry, vm *VersionManager) {
				// No setup
			},
			targetVersion: "001",
			expectError:   true,
			errorContains: "no migrations to rollback",
		},
		{
			name: "target version ahead of current",
			setup: func(r *MigrationRegistry, vm *VersionManager) {
				vm.MarkAsApplied("001", "test")
			},
			targetVersion: "002",
			expectError:   true,
			errorContains: "cannot rollback",
		},
		{
			name: "already at target version",
			setup: func(r *MigrationRegistry, vm *VersionManager) {
				vm.MarkAsApplied("001", "test")
			},
			targetVersion: "001",
			expectError:   true,
			errorContains: "already at version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := NewMigrationRegistry()
			vm := NewVersionManager()
			rm := NewRollbackManager(registry, vm)

			cfg := config.DefaultConfig()
			logger := core.NewLogger(cfg.Logging)
			ctx := core.NewContext(cfg, logger)

			tt.setup(registry, vm)

			err := rm.RollbackToVersion(ctx, tt.targetVersion)

			if tt.expectError && err == nil {
				t.Fatal("Expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if tt.expectError && err != nil && tt.errorContains != "" {
				if len(err.Error()) == 0 {
					t.Errorf("Expected error to contain text")
				}
			}
		})
	}
}

func TestRollbackLast(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { ctx.Set("rolled_back", true); return nil },
	}

	registry.Register(migration)
	vm.MarkAsApplied("001", "test")

	err := rm.RollbackLast(ctx)
	if err != nil {
		t.Fatalf("RollbackLast failed: %v", err)
	}

	// Verify rollback was executed
	if _, ok := ctx.Get("rolled_back"); !ok {
		t.Error("Expected migration to be rolled back")
	}

	// Verify status
	record, _ := vm.GetRecord("001")
	if record.Status != StatusRolledBack {
		t.Errorf("Expected status rolled_back, got %s", record.Status)
	}
}

func TestRollbackLastNoMigrations(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	err := rm.RollbackLast(ctx)
	if err == nil {
		t.Fatal("Expected error for no migrations")
	}

	if err.Error() != "no migrations to rollback" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRollbackAll(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create and apply multiple migrations
	for i := 1; i <= 3; i++ {
		version := fmt.Sprintf("00%d", i)
		migration := &Migration{
			Version: version,
			Name:    fmt.Sprintf("test%d", i),
			Up:      func(ctx *core.Context) error { return nil },
			Down:    func(ctx *core.Context) error { ctx.Set(fmt.Sprintf("down_%s", version), true); return nil },
		}
		registry.Register(migration)
		vm.MarkAsApplied(version, migration.Name)
	}

	err := rm.RollbackAll(ctx)
	if err != nil {
		t.Fatalf("RollbackAll failed: %v", err)
	}

	// Verify all were rolled back
	for i := 1; i <= 3; i++ {
		version := fmt.Sprintf("00%d", i)
		record, _ := vm.GetRecord(version)
		if record.Status != StatusRolledBack {
			t.Errorf("Expected version %s to be rolled back", version)
		}
	}
}

func TestRollbackWithError(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return fmt.Errorf("rollback error") },
	}

	registry.Register(migration)
	vm.MarkAsApplied("001", "test")

	err := rm.RollbackLast(ctx)
	if err == nil {
		t.Fatal("Expected error from failed rollback")
	}

	// Verify migration is marked as failed
	record, _ := vm.GetRecord("001")
	if record.Status != StatusFailed {
		t.Errorf("Expected status failed, got %s", record.Status)
	}

	if record.ErrorMsg == "" {
		t.Error("Expected error message to be recorded")
	}
}

func TestCanRollback(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(*MigrationRegistry, *VersionManager)
		targetVersion string
		canRollback   bool
		reason        string
	}{
		{
			name: "can rollback to earlier version",
			setup: func(r *MigrationRegistry, vm *VersionManager) {
				vm.MarkAsApplied("001", "test1")
				vm.MarkAsApplied("002", "test2")
			},
			targetVersion: "001",
			canRollback:   true,
		},
		{
			name: "cannot rollback when no migrations",
			setup: func(r *MigrationRegistry, vm *VersionManager) {
				// No migrations
			},
			targetVersion: "001",
			canRollback:   false,
			reason:        "no migrations applied",
		},
		{
			name: "cannot rollback to future version",
			setup: func(r *MigrationRegistry, vm *VersionManager) {
				vm.MarkAsApplied("001", "test")
			},
			targetVersion: "002",
			canRollback:   false,
			reason:        "ahead of current version",
		},
		{
			name: "cannot rollback to current version",
			setup: func(r *MigrationRegistry, vm *VersionManager) {
				vm.MarkAsApplied("001", "test")
			},
			targetVersion: "001",
			canRollback:   false,
			reason:        "already at version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := NewMigrationRegistry()
			vm := NewVersionManager()
			rm := NewRollbackManager(registry, vm)

			tt.setup(registry, vm)

			can, reason := rm.CanRollback(tt.targetVersion)

			if can != tt.canRollback {
				t.Errorf("Expected canRollback=%v, got %v (reason: %s)", tt.canRollback, can, reason)
			}

			if !can && tt.reason != "" && len(reason) == 0 {
				t.Errorf("Expected reason to contain text")
			}
		})
	}
}

func TestGetRollbackPlan(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	// Create and register migrations
	for i := 1; i <= 3; i++ {
		version := fmt.Sprintf("00%d", i)
		migration := &Migration{
			Version: version,
			Name:    fmt.Sprintf("test%d", i),
			Up:      func(ctx *core.Context) error { return nil },
			Down:    func(ctx *core.Context) error { return nil },
		}
		registry.Register(migration)
		vm.MarkAsApplied(version, migration.Name)
	}

	// Get rollback plan to version 001
	plan, err := rm.GetRollbackPlan("001")
	if err != nil {
		t.Fatalf("GetRollbackPlan failed: %v", err)
	}

	if len(plan) != 2 {
		t.Errorf("Expected 2 migrations in plan, got %d", len(plan))
	}

	// Verify order (should be reverse: 003, 002)
	if plan[0].Version != "003" {
		t.Errorf("Expected first migration to be 003, got %s", plan[0].Version)
	}

	if plan[1].Version != "002" {
		t.Errorf("Expected second migration to be 002, got %s", plan[1].Version)
	}
}

func TestRollbackPlan(t *testing.T) {
	migrations := []*Migration{
		{
			Version: "001",
			Name:    "test",
			Up:      func(ctx *core.Context) error { return nil },
			Down:    func(ctx *core.Context) error { ctx.Set("down_001", true); return nil },
		},
	}

	plan := NewRollbackPlan(migrations, "", "001")

	if plan == nil {
		t.Fatal("Expected non-nil plan")
	}

	if len(plan.Migrations) != 1 {
		t.Errorf("Expected 1 migration, got %d", len(plan.Migrations))
	}

	if plan.Direction != DirectionDown {
		t.Errorf("Expected direction DOWN, got %s", plan.Direction)
	}
}

func TestRollbackPlanExecute(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	vm := NewVersionManager()

	executed := false
	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { executed = true; return nil },
	}

	plan := NewRollbackPlan([]*Migration{migration}, "", "001")

	err := plan.Execute(ctx, vm)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !executed {
		t.Error("Expected Down to be executed")
	}

	// Verify status
	record, _ := vm.GetRecord("001")
	if record.Status != StatusRolledBack {
		t.Errorf("Expected status rolled_back, got %s", record.Status)
	}
}

func TestRollbackPlanValidate(t *testing.T) {
	tests := []struct {
		name        string
		plan        *RollbackPlan
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid plan",
			plan: NewRollbackPlan(
				[]*Migration{
					{Version: "001", Name: "test", Down: func(ctx *core.Context) error { return nil }},
				},
				"",
				"001",
			),
			expectError: false,
		},
		{
			name:        "empty plan",
			plan:        NewRollbackPlan([]*Migration{}, "", "001"),
			expectError: true,
			errorMsg:    "rollback plan is empty",
		},
		{
			name: "target ahead of current",
			plan: &RollbackPlan{
				Migrations:     []*Migration{{Version: "001", Down: func(ctx *core.Context) error { return nil }}},
				TargetVersion:  "002",
				CurrentVersion: "001",
			},
			expectError: true,
			errorMsg:    "ahead of current version",
		},
		{
			name: "missing Down function",
			plan: NewRollbackPlan(
				[]*Migration{
					{Version: "001", Name: "test", Down: nil},
				},
				"",
				"001",
			),
			expectError: true,
			errorMsg:    "missing Down function",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.plan.Validate()

			if tt.expectError && err == nil {
				t.Fatal("Expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if tt.expectError && err != nil && tt.errorMsg != "" {
				if len(err.Error()) == 0 {
					t.Errorf("Expected error to contain text")
				}
			}
		})
	}
}

func TestRollbackAllNoMigrations(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	err := rm.RollbackAll(ctx)
	if err == nil {
		t.Fatal("Expected error when no migrations to rollback")
	}

	if err.Error() != "no migrations to rollback" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRollbackAllWithMigrationNotInRegistry(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Mark migration as applied but don't register it
	vm.MarkAsApplied("001", "test")

	err := rm.RollbackAll(ctx)
	if err == nil {
		t.Fatal("Expected error when migration not in registry")
	}

	if err.Error() != "migration 001 not found in registry" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRollbackAllWithFailedRollback(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create migration that fails during rollback
	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return fmt.Errorf("down failed") },
	}
	registry.Register(migration)
	vm.MarkAsApplied("001", "test")

	err := rm.RollbackAll(ctx)
	if err == nil {
		t.Fatal("Expected error from failed rollback")
	}

	// Verify migration marked as failed
	record, _ := vm.GetRecord("001")
	if record.Status != StatusFailed {
		t.Errorf("Expected status failed, got %s", record.Status)
	}
}

func TestRollbackToVersionWithMigrationNotInRegistry(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Mark migrations as applied but don't register them
	vm.MarkAsApplied("001", "test1")
	vm.MarkAsApplied("002", "test2")

	err := rm.RollbackToVersion(ctx, "001")
	if err == nil {
		t.Fatal("Expected error when migration not in registry")
	}

	if err.Error() != "migration 002 not found in registry" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRollbackLastWithMigrationNotInRegistry(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Mark migration as applied but don't register it
	vm.MarkAsApplied("001", "test")

	err := rm.RollbackLast(ctx)
	if err == nil {
		t.Fatal("Expected error when migration not in registry")
	}

	if err.Error() != "migration 001 not found in registry" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestGetRollbackPlanWithMigrationNotInRegistry(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	// Mark migrations as applied but don't register them
	vm.MarkAsApplied("001", "test1")
	vm.MarkAsApplied("002", "test2")

	_, err := rm.GetRollbackPlan("001")
	if err == nil {
		t.Fatal("Expected error when migration not in registry")
	}

	if err.Error() != "migration 002 not found in registry" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestGetRollbackPlanNoMigrations(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	_, err := rm.GetRollbackPlan("001")
	if err == nil {
		t.Fatal("Expected error when no migrations")
	}

	if err.Error() != "no migrations to rollback" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestGetRollbackPlanForRollbackAll(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	// Create and register migrations
	for i := 1; i <= 3; i++ {
		version := fmt.Sprintf("00%d", i)
		migration := &Migration{
			Version: version,
			Name:    fmt.Sprintf("test%d", i),
			Up:      func(ctx *core.Context) error { return nil },
			Down:    func(ctx *core.Context) error { return nil },
		}
		registry.Register(migration)
		vm.MarkAsApplied(version, migration.Name)
	}

	// Get rollback plan for rollback all (empty target)
	plan, err := rm.GetRollbackPlan("")
	if err != nil {
		t.Fatalf("GetRollbackPlan failed: %v", err)
	}

	if len(plan) != 3 {
		t.Errorf("Expected 3 migrations in plan, got %d", len(plan))
	}

	// Verify order (should be reverse: 003, 002, 001)
	if plan[0].Version != "003" {
		t.Errorf("Expected first migration to be 003, got %s", plan[0].Version)
	}
	if plan[1].Version != "002" {
		t.Errorf("Expected second migration to be 002, got %s", plan[1].Version)
	}
	if plan[2].Version != "001" {
		t.Errorf("Expected third migration to be 001, got %s", plan[2].Version)
	}
}

func TestCanRollbackEmptyTarget(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	// Mark some migrations as applied
	vm.MarkAsApplied("001", "test1")
	vm.MarkAsApplied("002", "test2")

	can, reason := rm.CanRollback("")
	if !can {
		t.Errorf("Expected to be able to rollback all, got reason: %s", reason)
	}

	if reason != "" {
		t.Errorf("Expected empty reason for valid rollback, got: %s", reason)
	}
}

func TestCanRollbackNotAppliedTarget(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	// Mark migration as applied
	vm.MarkAsApplied("002", "test2")

	// Try to rollback to version that was never applied
	can, reason := rm.CanRollback("001")
	if can {
		t.Error("Expected rollback to fail for unapplied target version")
	}

	if reason != "target version 001 was never applied" {
		t.Errorf("Unexpected reason: %s", reason)
	}
}

func TestRollbackPlanExecuteWithError(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)
	vm := NewVersionManager()

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return fmt.Errorf("execution failed") },
	}

	plan := NewRollbackPlan([]*Migration{migration}, "", "001")

	err := plan.Execute(ctx, vm)
	if err == nil {
		t.Fatal("Expected error from failed execution")
	}

	if err.Error() != "rollback failed for migration 001: execution failed" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}

	// Verify migration marked as failed
	record, _ := vm.GetRecord("001")
	if record.Status != StatusFailed {
		t.Errorf("Expected status failed, got %s", record.Status)
	}
}

func TestRollbackToVersionWithNoMigrationsToRollback(t *testing.T) {
	registry := NewMigrationRegistry()
	vm := NewVersionManager()
	rm := NewRollbackManager(registry, vm)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Mark migration as applied
	vm.MarkAsApplied("001", "test")

	// Try to rollback to version 001 (already at 001, so nothing to rollback)
	err := rm.RollbackToVersion(ctx, "001")
	if err == nil {
		t.Fatal("Expected error when already at target version")
	}

	if err.Error() != "already at version 001" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}
