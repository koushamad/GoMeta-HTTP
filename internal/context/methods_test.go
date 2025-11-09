package context_test

import (
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/context"
	"log/slog"
	"os"
)

// TestContextSet tests the Set method
func TestContextSet(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("test_key", "test_value")

	if val, ok := ctx.Data["test_key"]; !ok || val != "test_value" {
		t.Errorf("Set failed: expected 'test_value', got '%v'", val)
	}
}

// TestContextGet tests the Get method
func TestContextGet(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("test_key", "test_value")
	value, ok := ctx.Get("test_key")

	if !ok {
		t.Error("Get failed: key not found")
	}
	if value != "test_value" {
		t.Errorf("Get failed: expected 'test_value', got '%v'", value)
	}
}

// TestContextGetMissing tests Get with missing key
func TestContextGetMissing(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	_, ok := ctx.Get("nonexistent")
	if ok {
		t.Error("Get should return false for missing key")
	}
}

// TestContextHas tests the Has method
func TestContextHas(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("test_key", "test_value")

	if !ctx.Has("test_key") {
		t.Error("Has returned false for existing key")
	}
	if ctx.Has("nonexistent") {
		t.Error("Has returned true for nonexistent key")
	}
}

// TestContextDelete tests the Delete method
func TestContextDelete(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("test_key", "test_value")
	ctx.Delete("test_key")

	if ctx.Has("test_key") {
		t.Error("Delete failed: key still exists")
	}
}

// TestContextMustGet tests the MustGet method
func TestContextMustGet(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("test_key", 42)
	value := ctx.MustGet("test_key")

	if value != 42 {
		t.Errorf("MustGet failed: expected 42, got %v", value)
	}
}

// TestContextMustGetPanic tests MustGet panics on missing key
func TestContextMustGetPanic(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	defer func() {
		if r := recover(); r == nil {
			t.Error("MustGet did not panic on missing key")
		}
	}()

	ctx.MustGet("nonexistent")
}

// TestContextGetString tests typed string getter
func TestContextGetString(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("name", "test_name")
	val, ok := ctx.GetString("name")

	if !ok || val != "test_name" {
		t.Errorf("GetString failed: expected 'test_name', got '%s'", val)
	}
}

// TestContextGetStringWrongType tests GetString with wrong type
func TestContextGetStringWrongType(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("count", 42)
	_, ok := ctx.GetString("count")

	if ok {
		t.Error("GetString should return false for non-string value")
	}
}

// TestContextGetInt tests typed int getter
func TestContextGetInt(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("count", 42)
	val, ok := ctx.GetInt("count")

	if !ok || val != 42 {
		t.Errorf("GetInt failed: expected 42, got %d", val)
	}
}

// TestContextGetBool tests typed bool getter
func TestContextGetBool(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("enabled", true)
	val, ok := ctx.GetBool("enabled")

	if !ok || val != true {
		t.Errorf("GetBool failed: expected true, got %v", val)
	}
}

// TestContextGetFloat64 tests typed float64 getter
func TestContextGetFloat64(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("price", 99.99)
	val, ok := ctx.GetFloat64("price")

	if !ok || val != 99.99 {
		t.Errorf("GetFloat64 failed: expected 99.99, got %f", val)
	}
}

// TestContextGetStringSlice tests typed string slice getter
func TestContextGetStringSlice(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tags := []string{"tag1", "tag2", "tag3"}
	ctx.Set("tags", tags)
	val, ok := ctx.GetStringSlice("tags")

	if !ok || len(val) != 3 {
		t.Errorf("GetStringSlice failed: expected 3 tags, got %d", len(val))
	}
}

// TestContextGetStringMap tests typed map getter
func TestContextGetStringMap(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	metadata := map[string]interface{}{"key1": "value1", "key2": 42}
	ctx.Set("metadata", metadata)
	val, ok := ctx.GetStringMap("metadata")

	if !ok || len(val) != 2 {
		t.Errorf("GetStringMap failed: expected 2 keys, got %d", len(val))
	}
}

// TestTypedKeys tests the typed key system
func TestTypedKeys(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Create typed keys
	stringKey := context.NewKey[string]("test.string")
	intKey := context.NewKey[int]("test.int")

	// Test SetTyped and GetTyped
	context.SetTyped(ctx, stringKey, "typed_value")
	context.SetTyped(ctx, intKey, 123)

	strVal, ok := context.GetTyped(ctx, stringKey)
	if !ok || strVal != "typed_value" {
		t.Errorf("GetTyped failed for string: expected 'typed_value', got '%s'", strVal)
	}

	intVal, ok := context.GetTyped(ctx, intKey)
	if !ok || intVal != 123 {
		t.Errorf("GetTyped failed for int: expected 123, got %d", intVal)
	}
}

// TestTypedKeyHasDelete tests HasTyped and DeleteTyped
func TestTypedKeyHasDelete(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	key := context.NewKey[string]("test.key")
	context.SetTyped(ctx, key, "value")

	if !context.HasTyped(ctx, key) {
		t.Error("HasTyped returned false for existing key")
	}

	context.DeleteTyped(ctx, key)

	if context.HasTyped(ctx, key) {
		t.Error("HasTyped returned true after delete")
	}
}

// TestTransaction tests basic transaction functionality
func TestTransaction(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Set("key1", "value1")
	tx.Set("key2", "value2")

	// Changes not visible until commit
	if ctx.Has("key1") {
		t.Error("Changes visible before commit")
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Now changes are visible
	if !ctx.Has("key1") || !ctx.Has("key2") {
		t.Error("Changes not visible after commit")
	}
}

// TestTransactionRollback tests transaction rollback
func TestTransactionRollback(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Set("key1", "value1")
	tx.Rollback()

	// Changes should not be applied
	if ctx.Has("key1") {
		t.Error("Changes applied after rollback")
	}
}

// TestTransactionReadYourWrites tests read-your-writes semantics
func TestTransactionReadYourWrites(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Set("key1", "value1")

	// Should be able to read staged changes
	val, ok := tx.Get("key1")
	if !ok || val != "value1" {
		t.Error("Transaction does not support read-your-writes")
	}
}

// TestTransactionDelete tests transaction delete
func TestTransactionDelete(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	ctx.Set("key1", "value1")
	tx := ctx.BeginTransaction()
	tx.Delete("key1")

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	if ctx.Has("key1") {
		t.Error("Key not deleted after transaction commit")
	}
}

// TestTransactionDoubleCommit tests commit can only happen once
func TestTransactionDoubleCommit(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Set("key1", "value1")

	if err := tx.Commit(); err != nil {
		t.Fatalf("First commit failed: %v", err)
	}

	err := tx.Commit()
	if err == nil {
		t.Error("Expected error on double commit")
	}
}

// TestConcurrentContextAccess tests thread-safe access
func TestConcurrentContextAccess(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	done := make(chan bool)

	// Writer goroutine
	go func() {
		for i := 0; i < 100; i++ {
			ctx.Set("counter", i)
		}
		done <- true
	}()

	// Reader goroutine
	go func() {
		for i := 0; i < 100; i++ {
			_, _ = ctx.Get("counter")
		}
		done <- true
	}()

	<-done
	<-done
}

// TestTypedKeyString tests Key.String() method
func TestTypedKeyString(t *testing.T) {
	key := context.NewKey[string]("test.key.name")
	if key.String() != "test.key.name" {
		t.Errorf("Key.String() failed: expected 'test.key.name', got '%s'", key.String())
	}
}

// TestGetTypedWrongType tests GetTyped with type mismatch
func TestGetTypedWrongType(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	// Store int, try to retrieve as string
	ctx.Set("value", 42)
	key := context.NewKey[string]("value")
	_, ok := context.GetTyped(ctx, key)

	if ok {
		t.Error("GetTyped should return false for type mismatch")
	}
}

// TestTransactionHas tests Transaction.Has method
func TestTransactionHas(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Set("key1", "value1")

	if !tx.Has("key1") {
		t.Error("Transaction.Has failed for staged key")
	}
	if tx.Has("nonexistent") {
		t.Error("Transaction.Has returned true for nonexistent key")
	}
}

// TestTransactionIsCommitted tests IsCommitted method
func TestTransactionIsCommitted(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()

	if tx.IsCommitted() {
		t.Error("IsCommitted returned true before commit")
	}

	tx.Commit()

	if !tx.IsCommitted() {
		t.Error("IsCommitted returned false after commit")
	}
}

// TestTransactionIsRolledBack tests IsRolledBack method
func TestTransactionIsRolledBack(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()

	if tx.IsRolledBack() {
		t.Error("IsRolledBack returned true before rollback")
	}

	tx.Rollback()

	if !tx.IsRolledBack() {
		t.Error("IsRolledBack returned false after rollback")
	}
}

// TestTransactionData tests Transaction.Data method
func TestTransactionData(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Set("key1", "value1")
	tx.Set("key2", "value2")

	data := tx.Data()

	if len(data) != 2 {
		t.Errorf("Transaction.Data failed: expected 2 keys, got %d", len(data))
	}
	if data["key1"] != "value1" || data["key2"] != "value2" {
		t.Error("Transaction.Data returned incorrect values")
	}
}

// TestTransactionSetAfterCommit tests panic when setting after commit
func TestTransactionSetAfterCommit(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Commit()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when setting after commit")
		}
	}()

	tx.Set("key", "value")
}

// TestTransactionSetAfterRollback tests panic when setting after rollback
func TestTransactionSetAfterRollback(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Rollback()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when setting after rollback")
		}
	}()

	tx.Set("key", "value")
}

// TestTransactionDeleteAfterCommit tests panic when deleting after commit
func TestTransactionDeleteAfterCommit(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Commit()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when deleting after commit")
		}
	}()

	tx.Delete("key")
}

// TestTransactionDeleteAfterRollback tests panic when deleting after rollback
func TestTransactionDeleteAfterRollback(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Rollback()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when deleting after rollback")
		}
	}()

	tx.Delete("key")
}

// TestTransactionCommitAfterRollback tests error when committing after rollback
func TestTransactionCommitAfterRollback(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Rollback()

	err := tx.Commit()
	if err == nil {
		t.Error("Expected error when committing after rollback")
	}
}

// TestTransactionRollbackAfterCommit tests panic when rolling back after commit
func TestTransactionRollbackAfterCommit(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	tx := ctx.BeginTransaction()
	tx.Commit()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when rolling back after commit")
		}
	}()

	tx.Rollback()
}

// TestGetStringMissing tests GetString with missing key
func TestGetStringMissing(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	_, ok := ctx.GetString("nonexistent")
	if ok {
		t.Error("GetString should return false for missing key")
	}
}

// TestGetIntMissing tests GetInt with missing key
func TestGetIntMissing(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	_, ok := ctx.GetInt("nonexistent")
	if ok {
		t.Error("GetInt should return false for missing key")
	}
}

// TestGetBoolMissing tests GetBool with missing key
func TestGetBoolMissing(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	_, ok := ctx.GetBool("nonexistent")
	if ok {
		t.Error("GetBool should return false for missing key")
	}
}

// TestGetFloat64Missing tests GetFloat64 with missing key
func TestGetFloat64Missing(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	_, ok := ctx.GetFloat64("nonexistent")
	if ok {
		t.Error("GetFloat64 should return false for missing key")
	}
}

// TestGetStringSliceMissing tests GetStringSlice with missing key
func TestGetStringSliceMissing(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	_, ok := ctx.GetStringSlice("nonexistent")
	if ok {
		t.Error("GetStringSlice should return false for missing key")
	}
}

// TestGetStringMapMissing tests GetStringMap with missing key
func TestGetStringMapMissing(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx := context.NewContext(cfg, logger)

	_, ok := ctx.GetStringMap("nonexistent")
	if ok {
		t.Error("GetStringMap should return false for missing key")
	}
}
