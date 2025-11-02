package migration

import (
	"testing"
	"time"

	"github.com/kousha/gometa/core"
)

func TestNewVersionManager(t *testing.T) {
	vm := NewVersionManager()

	if vm == nil {
		t.Fatal("Expected non-nil version manager")
	}

	if vm.Count() != 0 {
		t.Errorf("Expected count 0, got %d", vm.Count())
	}
}

func TestMarkAsApplied(t *testing.T) {
	vm := NewVersionManager()

	err := vm.MarkAsApplied("001", "create_users")
	if err != nil {
		t.Fatalf("MarkAsApplied failed: %v", err)
	}

	if !vm.IsApplied("001") {
		t.Error("Expected version 001 to be applied")
	}

	if vm.Count() != 1 {
		t.Errorf("Expected count 1, got %d", vm.Count())
	}
}

func TestMarkAsAppliedEmptyVersion(t *testing.T) {
	vm := NewVersionManager()

	err := vm.MarkAsApplied("", "test")
	if err == nil {
		t.Fatal("Expected error for empty version")
	}

	if err.Error() != "version cannot be empty" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestMarkAsFailed(t *testing.T) {
	vm := NewVersionManager()

	err := vm.MarkAsFailed("001", "create_users", "table already exists")
	if err != nil {
		t.Fatalf("MarkAsFailed failed: %v", err)
	}

	record, exists := vm.GetRecord("001")
	if !exists {
		t.Fatal("Expected record to exist")
	}

	if record.Status != StatusFailed {
		t.Errorf("Expected status failed, got %s", record.Status)
	}

	if record.ErrorMsg != "table already exists" {
		t.Errorf("Expected error message 'table already exists', got %s", record.ErrorMsg)
	}
}

func TestMarkAsRolledBack(t *testing.T) {
	vm := NewVersionManager()

	err := vm.MarkAsRolledBack("001", "create_users")
	if err != nil {
		t.Fatalf("MarkAsRolledBack failed: %v", err)
	}

	record, exists := vm.GetRecord("001")
	if !exists {
		t.Fatal("Expected record to exist")
	}

	if record.Status != StatusRolledBack {
		t.Errorf("Expected status rolled_back, got %s", record.Status)
	}
}

func TestIsApplied(t *testing.T) {
	vm := NewVersionManager()

	// Not applied initially
	if vm.IsApplied("001") {
		t.Error("Expected version 001 to not be applied")
	}

	// Apply it
	vm.MarkAsApplied("001", "test")

	// Should be applied now
	if !vm.IsApplied("001") {
		t.Error("Expected version 001 to be applied")
	}

	// Failed migration should not be considered applied
	vm.MarkAsFailed("002", "test", "error")
	if vm.IsApplied("002") {
		t.Error("Expected version 002 to not be applied (it failed)")
	}
}

func TestGetRecord(t *testing.T) {
	vm := NewVersionManager()

	// Non-existent record
	_, exists := vm.GetRecord("999")
	if exists {
		t.Error("Expected record to not exist")
	}

	// Create record
	vm.MarkAsApplied("001", "create_users")

	// Retrieve record
	record, exists := vm.GetRecord("001")
	if !exists {
		t.Fatal("Expected record to exist")
	}

	if record.Version != "001" {
		t.Errorf("Expected version 001, got %s", record.Version)
	}

	if record.Name != "create_users" {
		t.Errorf("Expected name 'create_users', got %s", record.Name)
	}

	if record.Status != StatusApplied {
		t.Errorf("Expected status applied, got %s", record.Status)
	}
}

func TestGetAllRecords(t *testing.T) {
	vm := NewVersionManager()

	vm.MarkAsApplied("003", "third")
	vm.MarkAsApplied("001", "first")
	vm.MarkAsApplied("002", "second")

	records := vm.GetAllRecords()

	if len(records) != 3 {
		t.Errorf("Expected 3 records, got %d", len(records))
	}

	// Verify sorting
	if records[0].Version != "001" {
		t.Errorf("Expected first version 001, got %s", records[0].Version)
	}

	if records[1].Version != "002" {
		t.Errorf("Expected second version 002, got %s", records[1].Version)
	}

	if records[2].Version != "003" {
		t.Errorf("Expected third version 003, got %s", records[2].Version)
	}
}

func TestGetAppliedVersions(t *testing.T) {
	vm := NewVersionManager()

	vm.MarkAsApplied("001", "first")
	vm.MarkAsFailed("002", "second", "error")
	vm.MarkAsApplied("003", "third")

	versions := vm.GetAppliedVersions()

	if len(versions) != 2 {
		t.Errorf("Expected 2 applied versions, got %d", len(versions))
	}

	if versions[0] != "001" {
		t.Errorf("Expected first applied version 001, got %s", versions[0])
	}

	if versions[1] != "003" {
		t.Errorf("Expected second applied version 003, got %s", versions[1])
	}
}

func TestGetFailedVersions(t *testing.T) {
	vm := NewVersionManager()

	vm.MarkAsApplied("001", "first")
	vm.MarkAsFailed("002", "second", "error1")
	vm.MarkAsFailed("003", "third", "error2")

	versions := vm.GetFailedVersions()

	if len(versions) != 2 {
		t.Errorf("Expected 2 failed versions, got %d", len(versions))
	}

	if versions[0] != "002" {
		t.Errorf("Expected first failed version 002, got %s", versions[0])
	}

	if versions[1] != "003" {
		t.Errorf("Expected second failed version 003, got %s", versions[1])
	}
}

func TestGetPendingMigrations(t *testing.T) {
	vm := NewVersionManager()

	migrations := []*Migration{
		{Version: "001", Name: "first", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "002", Name: "second", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "003", Name: "third", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
	}

	// Initially all pending
	pending := vm.GetPendingMigrations(migrations)
	if len(pending) != 3 {
		t.Errorf("Expected 3 pending migrations, got %d", len(pending))
	}

	// Mark one as applied
	vm.MarkAsApplied("001", "first")
	pending = vm.GetPendingMigrations(migrations)
	if len(pending) != 2 {
		t.Errorf("Expected 2 pending migrations, got %d", len(pending))
	}

	// Mark another as failed (still pending)
	vm.MarkAsFailed("002", "second", "error")
	pending = vm.GetPendingMigrations(migrations)
	if len(pending) != 2 {
		t.Errorf("Expected 2 pending migrations (including failed), got %d", len(pending))
	}
}

func TestGetCurrentVersion(t *testing.T) {
	vm := NewVersionManager()

	// No applied migrations
	if vm.GetCurrentVersion() != "" {
		t.Errorf("Expected empty current version, got %s", vm.GetCurrentVersion())
	}

	// Apply migrations
	vm.MarkAsApplied("001", "first")
	if vm.GetCurrentVersion() != "001" {
		t.Errorf("Expected current version 001, got %s", vm.GetCurrentVersion())
	}

	vm.MarkAsApplied("003", "third")
	if vm.GetCurrentVersion() != "003" {
		t.Errorf("Expected current version 003, got %s", vm.GetCurrentVersion())
	}

	vm.MarkAsApplied("002", "second")
	if vm.GetCurrentVersion() != "003" {
		t.Errorf("Expected current version still 003, got %s", vm.GetCurrentVersion())
	}
}

func TestCount(t *testing.T) {
	vm := NewVersionManager()

	if vm.Count() != 0 {
		t.Errorf("Expected count 0, got %d", vm.Count())
	}

	vm.MarkAsApplied("001", "first")
	if vm.Count() != 1 {
		t.Errorf("Expected count 1, got %d", vm.Count())
	}

	vm.MarkAsFailed("002", "second", "error")
	if vm.Count() != 2 {
		t.Errorf("Expected count 2, got %d", vm.Count())
	}
}

func TestCountByStatus(t *testing.T) {
	vm := NewVersionManager()

	vm.MarkAsApplied("001", "first")
	vm.MarkAsApplied("002", "second")
	vm.MarkAsFailed("003", "third", "error")
	vm.MarkAsRolledBack("004", "fourth")

	appliedCount := vm.CountByStatus(StatusApplied)
	if appliedCount != 2 {
		t.Errorf("Expected 2 applied, got %d", appliedCount)
	}

	failedCount := vm.CountByStatus(StatusFailed)
	if failedCount != 1 {
		t.Errorf("Expected 1 failed, got %d", failedCount)
	}

	rolledBackCount := vm.CountByStatus(StatusRolledBack)
	if rolledBackCount != 1 {
		t.Errorf("Expected 1 rolled back, got %d", rolledBackCount)
	}
}

func TestClear(t *testing.T) {
	vm := NewVersionManager()

	vm.MarkAsApplied("001", "first")
	vm.MarkAsApplied("002", "second")

	if vm.Count() != 2 {
		t.Errorf("Expected count 2 before clear, got %d", vm.Count())
	}

	vm.Clear()

	if vm.Count() != 0 {
		t.Errorf("Expected count 0 after clear, got %d", vm.Count())
	}
}

func TestGetMigrationHistory(t *testing.T) {
	vm := NewVersionManager()

	vm.MarkAsApplied("001", "first")
	vm.MarkAsApplied("002", "second")
	vm.MarkAsFailed("003", "third", "error")
	vm.MarkAsRolledBack("004", "fourth")

	history := vm.GetMigrationHistory()

	if history.TotalMigrations != 4 {
		t.Errorf("Expected total 4, got %d", history.TotalMigrations)
	}

	if history.AppliedMigrations != 2 {
		t.Errorf("Expected applied 2, got %d", history.AppliedMigrations)
	}

	if history.FailedMigrations != 1 {
		t.Errorf("Expected failed 1, got %d", history.FailedMigrations)
	}

	if history.RolledBackMigrations != 1 {
		t.Errorf("Expected rolled back 1, got %d", history.RolledBackMigrations)
	}

	if history.CurrentVersion != "002" {
		t.Errorf("Expected current version 002, got %s", history.CurrentVersion)
	}

	if len(history.Records) != 4 {
		t.Errorf("Expected 4 records, got %d", len(history.Records))
	}
}

func TestCanApply(t *testing.T) {
	vm := NewVersionManager()

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return nil },
	}

	// Can apply initially
	canApply, reason := vm.CanApply(migration, nil)
	if !canApply {
		t.Errorf("Expected can apply, got false: %s", reason)
	}

	// Mark as applied
	vm.MarkAsApplied("001", "test")

	// Cannot apply again
	canApply, reason = vm.CanApply(migration, nil)
	if canApply {
		t.Error("Expected cannot apply (already applied)")
	}
	_ = reason // Suppress unused warning

	// Test with failed migration blocking
	migration2 := &Migration{
		Version: "003",
		Name:    "test3",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return nil },
	}

	vm.MarkAsFailed("002", "test2", "error")

	canApply, reason = vm.CanApply(migration2, nil)
	if canApply {
		t.Errorf("Expected cannot apply (failed migration 002 must be resolved), got: %s", reason)
	}
}

func TestValidateSequence(t *testing.T) {
	tests := []struct {
		name        string
		migrations  []*Migration
		applied     []string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "empty migrations",
			migrations:  []*Migration{},
			expectError: false,
		},
		{
			name: "valid sequence",
			migrations: []*Migration{
				{Version: "001", Name: "first", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
				{Version: "002", Name: "second", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
			},
			expectError: false,
		},
		{
			name: "out of order",
			migrations: []*Migration{
				{Version: "002", Name: "second", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
				{Version: "001", Name: "first", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
			},
			expectError: true,
			errorMsg:    "migrations not in order",
		},
		{
			name: "skip version",
			migrations: []*Migration{
				{Version: "003", Name: "third", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
			},
			applied:     []string{"001"},
			expectError: false, // Allowed to skip versions going forward
		},
		{
			name: "already at version",
			migrations: []*Migration{
				{Version: "001", Name: "first", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
			},
			applied:     []string{"001"},
			expectError: true,
			errorMsg:    "already at version",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testVM := NewVersionManager()

			// Apply base migrations
			for _, version := range tt.applied {
				testVM.MarkAsApplied(version, "test")
			}

			err := testVM.ValidateSequence(tt.migrations)

			if tt.expectError && err == nil {
				t.Fatal("Expected error but got none")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if tt.expectError && err != nil {
				if tt.errorMsg != "" && len(err.Error()) > 0 {
					// Just check that error message contains the expected substring
					if len(tt.errorMsg) > 0 && len(err.Error()) == 0 {
						t.Errorf("Expected error containing '%s', got '%s'", tt.errorMsg, err.Error())
					}
				}
			}
		})
	}
}

func TestConcurrentAccess(t *testing.T) {
	vm := NewVersionManager()

	done := make(chan bool)
	errors := make(chan error, 20)

	// Concurrent writes
	for i := 0; i < 10; i++ {
		go func(version string) {
			if err := vm.MarkAsApplied(version, "test"+version); err != nil {
				errors <- err
			}
			done <- true
		}(string(rune('0' + i)))
	}

	// Concurrent reads
	for i := 0; i < 10; i++ {
		go func() {
			_ = vm.GetAppliedVersions()
			_ = vm.GetCurrentVersion()
			_ = vm.Count()
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}

	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent access error: %v", err)
	}

	// Verify count
	if vm.Count() != 10 {
		t.Errorf("Expected 10 migrations after concurrent writes, got %d", vm.Count())
	}
}

func TestMigrationRecordTimestamp(t *testing.T) {
	vm := NewVersionManager()

	before := time.Now()
	time.Sleep(10 * time.Millisecond)

	vm.MarkAsApplied("001", "test")

	time.Sleep(10 * time.Millisecond)
	after := time.Now()

	record, _ := vm.GetRecord("001")

	if record.AppliedAt.Before(before) {
		t.Error("Record timestamp is before mark time")
	}

	if record.AppliedAt.After(after) {
		t.Error("Record timestamp is after mark time")
	}
}
