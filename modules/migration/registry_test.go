package migration

import (
	"testing"
	"time"

	"github.com/kousha/gometa/core"
)

func TestNewMigrationRegistry(t *testing.T) {
	registry := NewMigrationRegistry()

	if registry == nil {
		t.Fatal("Expected non-nil registry")
	}

	if registry.Count() != 0 {
		t.Errorf("Expected count 0, got %d", registry.Count())
	}
}

func TestRegistryRegister(t *testing.T) {
	registry := NewMigrationRegistry()

	migration := &Migration{
		Version:     "001",
		Name:        "test",
		Description: "Test migration",
		Up:          func(ctx *core.Context) error { return nil },
		Down:        func(ctx *core.Context) error { return nil },
		Timestamp:   time.Now(),
	}

	err := registry.Register(migration)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if registry.Count() != 1 {
		t.Errorf("Expected count 1, got %d", registry.Count())
	}
}

func TestRegistryRegisterNil(t *testing.T) {
	registry := NewMigrationRegistry()

	err := registry.Register(nil)
	if err == nil {
		t.Fatal("Expected error for nil migration")
	}

	if err.Error() != "migration cannot be nil" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRegistryRegisterEmptyVersion(t *testing.T) {
	registry := NewMigrationRegistry()

	migration := &Migration{
		Version: "",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return nil },
	}

	err := registry.Register(migration)
	if err == nil {
		t.Fatal("Expected error for empty version")
	}

	if err.Error() != "migration version cannot be empty" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRegistryRegisterMissingUp(t *testing.T) {
	registry := NewMigrationRegistry()

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      nil,
		Down:    func(ctx *core.Context) error { return nil },
	}

	err := registry.Register(migration)
	if err == nil {
		t.Fatal("Expected error for missing Up function")
	}

	if err.Error() != "migration 001 missing Up function" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRegistryRegisterMissingDown(t *testing.T) {
	registry := NewMigrationRegistry()

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    nil,
	}

	err := registry.Register(migration)
	if err == nil {
		t.Fatal("Expected error for missing Down function")
	}

	if err.Error() != "migration 001 missing Down function" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRegistryRegisterDuplicate(t *testing.T) {
	registry := NewMigrationRegistry()

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return nil },
	}

	// First registration should succeed
	if err := registry.Register(migration); err != nil {
		t.Fatalf("First registration failed: %v", err)
	}

	// Second registration should fail
	err := registry.Register(migration)
	if err == nil {
		t.Fatal("Expected error for duplicate version")
	}

	if err.Error() != "migration version 001 already registered" {
		t.Errorf("Unexpected error message: %s", err.Error())
	}
}

func TestRegistryGet(t *testing.T) {
	registry := NewMigrationRegistry()

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return nil },
	}

	if err := registry.Register(migration); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	// Get existing migration
	result, exists := registry.Get("001")
	if !exists {
		t.Fatal("Expected migration to exist")
	}

	if result.Version != "001" {
		t.Errorf("Expected version '001', got %s", result.Version)
	}

	// Get non-existing migration
	_, exists = registry.Get("999")
	if exists {
		t.Error("Expected migration to not exist")
	}
}

func TestRegistryGetAll(t *testing.T) {
	registry := NewMigrationRegistry()

	migrations := []*Migration{
		{Version: "003", Name: "third", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "001", Name: "first", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "002", Name: "second", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
	}

	for _, migration := range migrations {
		if err := registry.Register(migration); err != nil {
			t.Fatalf("Register failed: %v", err)
		}
	}

	all := registry.GetAll()

	if len(all) != 3 {
		t.Errorf("Expected 3 migrations, got %d", len(all))
	}

	// Verify sorting
	if all[0].Version != "001" {
		t.Errorf("Expected first version '001', got %s", all[0].Version)
	}

	if all[1].Version != "002" {
		t.Errorf("Expected second version '002', got %s", all[1].Version)
	}

	if all[2].Version != "003" {
		t.Errorf("Expected third version '003', got %s", all[2].Version)
	}
}

func TestRegistryCount(t *testing.T) {
	registry := NewMigrationRegistry()

	if registry.Count() != 0 {
		t.Errorf("Expected count 0, got %d", registry.Count())
	}

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return nil },
	}

	if err := registry.Register(migration); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if registry.Count() != 1 {
		t.Errorf("Expected count 1, got %d", registry.Count())
	}
}

func TestRegistryHas(t *testing.T) {
	registry := NewMigrationRegistry()

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return nil },
	}

	if err := registry.Register(migration); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if !registry.Has("001") {
		t.Error("Expected migration '001' to exist")
	}

	if registry.Has("999") {
		t.Error("Expected migration '999' to not exist")
	}
}

func TestRegistryClear(t *testing.T) {
	registry := NewMigrationRegistry()

	migration := &Migration{
		Version: "001",
		Name:    "test",
		Up:      func(ctx *core.Context) error { return nil },
		Down:    func(ctx *core.Context) error { return nil },
	}

	if err := registry.Register(migration); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if registry.Count() != 1 {
		t.Errorf("Expected count 1 before clear, got %d", registry.Count())
	}

	registry.Clear()

	if registry.Count() != 0 {
		t.Errorf("Expected count 0 after clear, got %d", registry.Count())
	}
}

func TestRegistryGetVersions(t *testing.T) {
	registry := NewMigrationRegistry()

	migrations := []*Migration{
		{Version: "003", Name: "third", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "001", Name: "first", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "002", Name: "second", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
	}

	for _, migration := range migrations {
		if err := registry.Register(migration); err != nil {
			t.Fatalf("Register failed: %v", err)
		}
	}

	versions := registry.GetVersions()

	if len(versions) != 3 {
		t.Errorf("Expected 3 versions, got %d", len(versions))
	}

	// Verify sorting
	if versions[0] != "001" {
		t.Errorf("Expected first version '001', got %s", versions[0])
	}

	if versions[1] != "002" {
		t.Errorf("Expected second version '002', got %s", versions[1])
	}

	if versions[2] != "003" {
		t.Errorf("Expected third version '003', got %s", versions[2])
	}
}

func TestRegistryGetRange(t *testing.T) {
	registry := NewMigrationRegistry()

	migrations := []*Migration{
		{Version: "001", Name: "first", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "002", Name: "second", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "003", Name: "third", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "004", Name: "fourth", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
		{Version: "005", Name: "fifth", Up: func(ctx *core.Context) error { return nil }, Down: func(ctx *core.Context) error { return nil }},
	}

	for _, migration := range migrations {
		if err := registry.Register(migration); err != nil {
			t.Fatalf("Register failed: %v", err)
		}
	}

	// Get range 002-004
	rangeResult := registry.GetRange("002", "004")

	if len(rangeResult) != 3 {
		t.Errorf("Expected 3 migrations in range, got %d", len(rangeResult))
	}

	if rangeResult[0].Version != "002" {
		t.Errorf("Expected first in range '002', got %s", rangeResult[0].Version)
	}

	if rangeResult[2].Version != "004" {
		t.Errorf("Expected last in range '004', got %s", rangeResult[2].Version)
	}

	// Get range with no matches
	emptyRange := registry.GetRange("099", "100")
	if len(emptyRange) != 0 {
		t.Errorf("Expected 0 migrations in range, got %d", len(emptyRange))
	}
}

func TestRegistryConcurrency(t *testing.T) {
	registry := NewMigrationRegistry()

	// Test concurrent registration
	done := make(chan bool)
	errors := make(chan error, 10)

	for i := 0; i < 10; i++ {
		go func(version string) {
			migration := &Migration{
				Version: version,
				Name:    "test" + version,
				Up:      func(ctx *core.Context) error { return nil },
				Down:    func(ctx *core.Context) error { return nil },
			}
			if err := registry.Register(migration); err != nil {
				errors <- err
			}
			done <- true
		}(string(rune('0' + i)))
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent registration error: %v", err)
	}

	// Verify count
	if registry.Count() != 10 {
		t.Errorf("Expected 10 migrations after concurrent registration, got %d", registry.Count())
	}
}
