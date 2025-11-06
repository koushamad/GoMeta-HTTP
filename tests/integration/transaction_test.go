//go:build integration

package integration

import (
	"fmt"
	"sync"
	"testing"
)

func TestTransaction_AtomicCommit(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Start transaction
	tx, err := env.Context.BeginTransaction()
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}

	// Add multiple values
	tx.Set("key1", "value1")
	tx.Set("key2", "value2")
	tx.Set("key3", "value3")

	// Values not visible before commit
	if _, ok := env.Context.Get("key1"); ok {
		t.Error("expected key1 to not exist before commit")
	}

	// Commit
	tx.Commit()

	// Values visible after commit
	if _, ok := env.Context.Get("key1"); !ok {
		t.Error("expected key1 to exist after commit")
	}
	if _, ok := env.Context.Get("key2"); !ok {
		t.Error("expected key2 to exist after commit")
	}
	if _, ok := env.Context.Get("key3"); !ok {
		t.Error("expected key3 to exist after commit")
	}
}

func TestTransaction_Rollback(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Set initial value
	env.Context.Set("existing", "original")

	// Start transaction
	tx, err := env.Context.BeginTransaction()
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}
	tx.Set("existing", "modified")
	tx.Set("new", "value")

	// Rollback
	tx.Rollback()

	// Original value preserved
	value, ok := env.Context.Get("existing")
	if !ok {
		t.Error("expected existing key to remain")
	}
	if value != "original" {
		t.Errorf("got %v, want original", value)
	}

	// New value not committed
	if _, ok := env.Context.Get("new"); ok {
		t.Error("expected new key to not exist after rollback")
	}
}

func TestTransaction_IsolationBetweenTransactions(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Transaction 1
	tx1, err := env.Context.BeginTransaction()
	if err != nil {
		t.Fatalf("failed to begin transaction 1: %v", err)
	}
	tx1.Set("shared", "tx1-value")

	// Transaction 2 (concurrent)
	tx2, err := env.Context.BeginTransaction()
	if err != nil {
		t.Fatalf("failed to begin transaction 2: %v", err)
	}
	tx2.Set("shared", "tx2-value")

	// Commit tx1
	tx1.Commit()

	// Verify tx1 value visible
	value, _ := env.Context.Get("shared")
	if value != "tx1-value" {
		t.Errorf("after tx1 commit: got %v, want tx1-value", value)
	}

	// Commit tx2 (overwrites)
	tx2.Commit()

	// Verify tx2 value visible
	value, _ = env.Context.Get("shared")
	if value != "tx2-value" {
		t.Errorf("after tx2 commit: got %v, want tx2-value", value)
	}
}

func TestTransaction_NestedTransactions(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Outer transaction
	tx1, err := env.Context.BeginTransaction()
	if err != nil {
		t.Fatalf("failed to begin outer transaction: %v", err)
	}
	tx1.Set("level1", "outer")

	// Inner transaction
	tx2, err := env.Context.BeginTransaction()
	if err != nil {
		t.Fatalf("failed to begin inner transaction: %v", err)
	}
	tx2.Set("level2", "inner")

	// Commit inner
	tx2.Commit()

	// Verify inner committed
	if _, ok := env.Context.Get("level2"); !ok {
		t.Error("expected level2 to exist after inner commit")
	}

	// Rollback outer
	tx1.Rollback()

	// Verify outer rolled back
	if _, ok := env.Context.Get("level1"); ok {
		t.Error("expected level1 to not exist after outer rollback")
	}

	// Inner commit should persist
	if _, ok := env.Context.Get("level2"); !ok {
		t.Error("expected level2 to persist after outer rollback")
	}
}

func TestTransaction_ConcurrentTransactions(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	const numTransactions = 100

	var wg sync.WaitGroup
	wg.Add(numTransactions)

	// Concurrent transactions
	for i := 0; i < numTransactions; i++ {
		go func(id int) {
			defer wg.Done()

			tx, err := env.Context.BeginTransaction()
			if err != nil {
				t.Errorf("transaction %d: failed to begin: %v", id, err)
				return
			}

			// Write unique values
			key := fmt.Sprintf("concurrent_%d", id)
			value := fmt.Sprintf("value_%d", id)
			tx.Set(key, value)

			// Commit
			tx.Commit()

			// Verify committed
			retrieved, ok := env.Context.Get(key)
			if !ok {
				t.Errorf("transaction %d: key not found after commit", id)
				return
			}

			if retrieved != value {
				t.Errorf("transaction %d: got %v, want %v", id, retrieved, value)
			}
		}(i)
	}

	wg.Wait()
}
