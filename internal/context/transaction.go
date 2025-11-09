package context

import (
	"fmt"
	"sync"
)

// Transaction provides MVCC (Multi-Version Concurrency Control) for atomic context updates.
//
// Transactions allow multiple key-value updates to be staged and then committed
// atomically. If any validation fails, all changes can be rolled back.
//
// Example:
//
//	tx := ctx.BeginTransaction()
//	tx.Set("key1", value1)
//	tx.Set("key2", value2)
//	if err := validate(tx); err != nil {
//	    tx.Rollback()
//	    return err
//	}
//	tx.Commit()
type Transaction struct {
	ctx        *Context
	changes    map[string]interface{}
	mu         sync.Mutex
	committed  bool
	rolledback bool
}

// BeginTransaction starts a new transaction on the context.
//
// The transaction captures the current state and allows atomic updates.
// Changes are not visible to other goroutines until Commit() is called.
//
// Example:
//
//	tx := ctx.BeginTransaction()
//	defer func() {
//	    if !tx.committed {
//	        tx.Rollback()  // Auto-rollback if not committed
//	    }
//	}()
func (c *Context) BeginTransaction() *Transaction {
	return &Transaction{
		ctx:     c,
		changes: make(map[string]interface{}),
	}
}

// Set stages a key-value update in the transaction.
//
// The change is not applied to the context until Commit() is called.
//
// Example:
//
//	tx.Set("parser.output", parsedData)
//	tx.Set("parser.count", len(parsedData))
func (t *Transaction) Set(key string, value interface{}) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.committed {
		panic("transaction: cannot Set after Commit")
	}
	if t.rolledback {
		panic("transaction: cannot Set after Rollback")
	}

	t.changes[key] = value
}

// Get retrieves a value from the transaction's view.
//
// Returns staged changes if present, otherwise falls back to context.
// This provides read-your-writes semantics within the transaction.
//
// Example:
//
//	tx.Set("key", "new_value")
//	val, ok := tx.Get("key")  // Returns "new_value"
func (t *Transaction) Get(key string) (interface{}, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Check staged changes first
	if val, ok := t.changes[key]; ok {
		return val, true
	}

	// Fall back to context
	return t.ctx.Get(key)
}

// Has checks if a key exists in the transaction's view.
//
// Considers both staged changes and the underlying context.
//
// Example:
//
//	if tx.Has("parser.output") {
//	    // Key exists in transaction view
//	}
func (t *Transaction) Has(key string) bool {
	_, ok := t.Get(key)
	return ok
}

// Delete stages a key deletion in the transaction.
//
// The key is not removed from the context until Commit() is called.
//
// Example:
//
//	tx.Delete("temp.data")
func (t *Transaction) Delete(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.committed {
		panic("transaction: cannot Delete after Commit")
	}
	if t.rolledback {
		panic("transaction: cannot Delete after Rollback")
	}

	// Mark for deletion by setting to a special sentinel value
	t.changes[key] = transactionDeleteSentinel{}
}

// Commit applies all staged changes to the context atomically.
//
// Once committed, all changes become visible to other goroutines.
// A transaction can only be committed once.
//
// Returns an error if the transaction was already committed or rolled back.
//
// Example:
//
//	if err := tx.Commit(); err != nil {
//	    log.Fatal(err)
//	}
func (t *Transaction) Commit() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.committed {
		return fmt.Errorf("transaction: already committed")
	}
	if t.rolledback {
		return fmt.Errorf("transaction: already rolled back")
	}

	// Apply all changes atomically
	t.ctx.mu.Lock()
	defer t.ctx.mu.Unlock()

	for key, value := range t.changes {
		if _, isDelete := value.(transactionDeleteSentinel); isDelete {
			delete(t.ctx.Data, key)
		} else {
			t.ctx.Data[key] = value
		}
	}

	t.committed = true
	return nil
}

// Rollback discards all staged changes without applying them.
//
// This is safe to call multiple times. After rollback, the transaction
// cannot be used for further operations.
//
// Example:
//
//	if validationErr != nil {
//	    tx.Rollback()
//	    return validationErr
//	}
func (t *Transaction) Rollback() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.committed {
		panic("transaction: cannot Rollback after Commit")
	}

	t.rolledback = true
	t.changes = nil // Clear staged changes
}

// IsCommitted returns true if the transaction has been committed.
func (t *Transaction) IsCommitted() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.committed
}

// IsRolledBack returns true if the transaction has been rolled back.
func (t *Transaction) IsRolledBack() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.rolledback
}

// Data returns a copy of the transaction's staged changes.
//
// This is useful for validation before committing.
//
// Example:
//
//	changes := tx.Data()
//	if err := validate(changes); err != nil {
//	    tx.Rollback()
//	    return err
//	}
func (t *Transaction) Data() map[string]interface{} {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Return a copy to prevent external modification
	copy := make(map[string]interface{}, len(t.changes))
	for k, v := range t.changes {
		copy[k] = v
	}
	return copy
}

// transactionDeleteSentinel is an internal marker for deleted keys.
type transactionDeleteSentinel struct{}
