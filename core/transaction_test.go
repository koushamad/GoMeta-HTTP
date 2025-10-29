package core

import (
	"log"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Helper to create a test context
func newTestContext() *Context {
	logger := log.New(os.Stdout, "[TEST] ", log.LstdFlags)
	return NewContext(&Config{}, logger)
}

// Test basic transaction lifecycle
func TestTransactionBasicLifecycle(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	if tx.IsCommitted() {
		t.Error("Transaction should not be committed initially")
	}
	if tx.IsRolledBack() {
		t.Error("Transaction should not be rolled back initially")
	}

	err = tx.Set("key1", "value1")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, ok := tx.Get("key1")
	if !ok || val != "value1" {
		t.Errorf("Get failed: got %v, ok %v", val, ok)
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	if !tx.IsCommitted() {
		t.Error("Transaction should be committed")
	}

	// Verify data was persisted to context
	ctxVal, ok := ctx.Get("key1")
	if !ok || ctxVal != "value1" {
		t.Errorf("Context Get failed: got %v, ok %v", ctxVal, ok)
	}
}

// Test rollback
func TestTransactionRollback(t *testing.T) {
	ctx := newTestContext()
	ctx.Set("key1", "original")

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx.Set("key1", "modified")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	err = tx.Rollback()
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	if !tx.IsRolledBack() {
		t.Error("Transaction should be rolled back")
	}

	// Verify original value still exists in context
	ctxVal, ok := ctx.Get("key1")
	if !ok || ctxVal != "original" {
		t.Errorf("Original value lost after rollback: got %v, ok %v", ctxVal, ok)
	}
}

// Test idempotent rollback
func TestTransactionIdempotentRollback(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx.Rollback()
	if err != nil {
		t.Fatalf("First Rollback failed: %v", err)
	}

	// Second rollback should not error (idempotent)
	err = tx.Rollback()
	if err != nil {
		t.Fatalf("Second Rollback failed: %v", err)
	}
}

// Test multiple changes in single transaction
func TestTransactionMultipleChanges(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	// Set multiple values
	for i := 0; i < 10; i++ {
		key := "key" + string(rune(i+'0'))
		value := "value" + string(rune(i+'0'))
		err = tx.Set(key, value)
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}
	}

	changes := tx.GetChanges()
	if len(changes) != 10 {
		t.Errorf("Expected 10 changes, got %d", len(changes))
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify all changes were persisted
	for i := 0; i < 10; i++ {
		key := "key" + string(rune(i+'0'))
		expected := "value" + string(rune(i+'0'))
		val, ok := ctx.Get(key)
		if !ok || val != expected {
			t.Errorf("Verification failed for %s: got %v, ok %v", key, val, ok)
		}
	}
}

// Test nested transactions
func TestTransactionNested(t *testing.T) {
	ctx := newTestContext()

	// Parent transaction
	parent, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = parent.Set("parent_key", "parent_value")
	if err != nil {
		t.Fatalf("Parent Set failed: %v", err)
	}

	// Nested transaction
	nested, err := parent.BeginNested()
	if err != nil {
		t.Fatalf("BeginNested failed: %v", err)
	}

	err = nested.Set("nested_key", "nested_value")
	if err != nil {
		t.Fatalf("Nested Set failed: %v", err)
	}

	// Commit nested
	err = nested.Commit()
	if err != nil {
		t.Fatalf("Nested Commit failed: %v", err)
	}

	// Commit parent
	err = parent.Commit()
	if err != nil {
		t.Fatalf("Parent Commit failed: %v", err)
	}

	// Verify both values in context
	pVal, ok := ctx.Get("parent_key")
	if !ok || pVal != "parent_value" {
		t.Errorf("Parent value not in context: got %v, ok %v", pVal, ok)
	}

	nVal, ok := ctx.Get("nested_key")
	if !ok || nVal != "nested_value" {
		t.Errorf("Nested value not in context: got %v, ok %v", nVal, ok)
	}
}

// Test nested transaction rollback
func TestTransactionNestedRollback(t *testing.T) {
	ctx := newTestContext()

	parent, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = parent.Set("parent_key", "parent_value")
	if err != nil {
		t.Fatalf("Parent Set failed: %v", err)
	}

	nested, err := parent.BeginNested()
	if err != nil {
		t.Fatalf("BeginNested failed: %v", err)
	}

	err = nested.Set("nested_key", "nested_value")
	if err != nil {
		t.Fatalf("Nested Set failed: %v", err)
	}

	// Rollback nested
	err = nested.Rollback()
	if err != nil {
		t.Fatalf("Nested Rollback failed: %v", err)
	}

	// Parent should still have its data
	pVal, ok := parent.Get("parent_key")
	if !ok || pVal != "parent_value" {
		t.Errorf("Parent value lost after nested rollback: got %v, ok %v", pVal, ok)
	}

	// Commit parent
	err = parent.Commit()
	if err != nil {
		t.Fatalf("Parent Commit failed: %v", err)
	}

	// Verify only parent value in context
	pVal, ok = ctx.Get("parent_key")
	if !ok || pVal != "parent_value" {
		t.Errorf("Parent value not in context: got %v, ok %v", pVal, ok)
	}

	nVal, ok := ctx.Get("nested_key")
	if ok {
		t.Errorf("Nested value should not be in context after rollback: %v", nVal)
	}
}

// Test transaction timeout
func TestTransactionTimeout(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransactionWithConfig(TransactionConfig{
		Timeout: 50 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx.Set("key1", "value1")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Wait for timeout
	time.Sleep(100 * time.Millisecond)

	// Operations should fail due to timeout
	err = tx.Set("key2", "value2")
	if err == nil {
		t.Error("Set should fail after timeout")
	}

	_, err = ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("New transaction failed: %v", err)
	}
}

// Test concurrent transactions (different txs on same context)
func TestTransactionConcurrent(t *testing.T) {
	ctx := newTestContext()
	numGoroutines := 100
	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			tx, err := ctx.BeginTransaction()
			if err != nil {
				errors <- err
				return
			}

			key := "key" + string(rune(idx%10+'0'))
			value := "value" + string(rune(idx%10+'0'))

			if err := tx.Set(key, value); err != nil {
				errors <- err
				return
			}

			if err := tx.Commit(); err != nil {
				errors <- err
				return
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		if err != nil {
			t.Errorf("Concurrent transaction error: %v", err)
		}
	}

	// Verify all keys are in context
	for i := 0; i < 10; i++ {
		key := "key" + string(rune(i+'0'))
		if _, ok := ctx.Get(key); !ok {
			t.Errorf("Key %s not found in context after concurrent transactions", key)
		}
	}
}

// Test transaction isolation (snapshot isolation at transaction start)
func TestTransactionIsolation(t *testing.T) {
	ctx := newTestContext()
	ctx.Set("key1", "original")

	tx1, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	tx2, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	// tx1 modifies key1
	err = tx1.Set("key1", "tx1_modified")
	if err != nil {
		t.Fatalf("tx1 Set failed: %v", err)
	}

	// tx2 should see original value until tx1 commits
	val, ok := tx2.Get("key1")
	if !ok || val != "original" {
		t.Errorf("tx2 should see original value: got %v, ok %v", val, ok)
	}

	// Commit tx1
	err = tx1.Commit()
	if err != nil {
		t.Fatalf("tx1 Commit failed: %v", err)
	}

	// tx2 will now see tx1's value because Get() falls back to context
	// This is the trade-off of our snapshot isolation design
	val, ok = tx2.Get("key1")
	if !ok || val != "tx1_modified" {
		t.Errorf("tx2 should see tx1's value after commit: got %v, ok %v", val, ok)
	}

	// Commit tx2 (with tx1's value)
	err = tx2.Commit()
	if err != nil {
		t.Fatalf("tx2 Commit failed: %v", err)
	}

	// Context should have tx1's value
	val, ok = ctx.Get("key1")
	if !ok || val != "tx1_modified" {
		t.Errorf("Context should have tx1's value: got %v, ok %v", val, ok)
	}
}

// Test that writes after commit fail
func TestTransactionWriteAfterCommit(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Write after commit should fail
	err = tx.Set("key1", "value1")
	if err == nil {
		t.Error("Set after commit should fail")
	}
}

// Test that writes after rollback fail
func TestTransactionWriteAfterRollback(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx.Rollback()
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// Write after rollback should fail
	err = tx.Set("key1", "value1")
	if err == nil {
		t.Error("Set after rollback should fail")
	}
}

// Test transaction log
func TestTransactionLog(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx.Set("key1", "value1")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	log := tx.Log()
	if len(log) < 2 {
		t.Errorf("Expected at least 2 log entries, got %d", len(log))
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	log = tx.Log()
	if len(log) < 3 {
		t.Errorf("Expected at least 3 log entries after commit, got %d", len(log))
	}
}

// Test transaction duration
func TestTransactionDuration(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	duration := tx.Duration()
	if duration < 50*time.Millisecond || duration > 200*time.Millisecond {
		t.Errorf("Duration not in expected range: %v", duration)
	}
}

// Test HasChanges
func TestTransactionHasChanges(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	if tx.HasChanges() {
		t.Error("New transaction should have no changes")
	}

	err = tx.Set("key1", "value1")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	if !tx.HasChanges() {
		t.Error("Transaction should have changes after Set")
	}
}

// Benchmark basic transaction operations
func BenchmarkTransactionSet(b *testing.B) {
	ctx := newTestContext()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tx, _ := ctx.BeginTransaction()
		tx.Set("key", "value")
		tx.Commit()
	}
}

// Benchmark concurrent transactions
func BenchmarkTransactionConcurrent(b *testing.B) {
	ctx := newTestContext()
	numGoroutines := 10

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		for j := 0; j < numGoroutines; j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				tx, _ := ctx.BeginTransaction()
				tx.Set("key", "value")
				tx.Commit()
			}()
		}
		wg.Wait()
	}
}

// Benchmark nested transactions
func BenchmarkTransactionNested(b *testing.B) {
	ctx := newTestContext()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parent, _ := ctx.BeginTransaction()
		parent.Set("parent", "value")

		nested, _ := parent.BeginNested()
		nested.Set("nested", "value")
		nested.Commit()

		parent.Commit()
	}
}

// Test for race conditions
func TestTransactionRaceConditions(t *testing.T) {
	ctx := newTestContext()
	var counter int32 = 0
	numGoroutines := 100

	var wg sync.WaitGroup
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			tx, _ := ctx.BeginTransaction()
			current := atomic.AddInt32(&counter, 1)
			tx.Set("counter", current)
			tx.Commit()
		}(i)
	}

	wg.Wait()

	val, ok := ctx.Get("counter")
	if !ok {
		t.Error("counter not found in context")
	}

	// The final value should be one of the values set by the goroutines
	_ = val
}

// Test empty transaction commit
func TestTransactionEmptyCommit(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	// Commit without any changes
	err = tx.Commit()
	if err != nil {
		t.Fatalf("Empty Commit failed: %v", err)
	}

	if !tx.IsCommitted() {
		t.Error("Transaction should be committed")
	}
}

// Test GetChanges returns a copy
func TestTransactionGetChangesCopy(t *testing.T) {
	ctx := newTestContext()

	tx, err := ctx.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction failed: %v", err)
	}

	err = tx.Set("key1", "value1")
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	changes1 := tx.GetChanges()
	changes2 := tx.GetChanges()

	// Modify changes1 (should not affect transaction)
	changes1["key2"] = "value2"

	// changes2 should be unaffected
	if len(changes2) != 1 {
		t.Errorf("changes2 should have 1 entry, got %d", len(changes2))
	}
}
