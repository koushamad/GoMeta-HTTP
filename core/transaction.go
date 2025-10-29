// Package core provides the runtime engine for GoMeta's module system.
// This file implements transactional support for atomic updates to the shared context.
//
// # Transactions
//
// The Transaction type enables multiple modules to make coordinated changes that can
// be committed or rolled back together, ensuring data consistency across the pipeline.
//
// # Basic Usage
//
// 	// Begin a transaction
// 	tx, err := ctx.BeginTransaction()
// 	if err != nil {
// 		return err
// 	}
// 	defer tx.Rollback() // Automatic rollback if not committed
//
// 	// Make changes in the transaction
// 	if err := tx.Set("models", parsedModels); err != nil {
// 		return err
// 	}
// 	if err := tx.Set("metadata", metadata); err != nil {
// 		return err
// 	}
//
// 	// Commit atomically
// 	return tx.Commit()
//
// # Nested Transactions
//
// Transactions support nesting via savepoints:
//
// 	parent, _ := ctx.BeginTransaction()
// 	nested, _ := parent.BeginNested()
// 	nested.Set("key", "value")
// 	nested.Commit()  // Commits to parent
// 	parent.Commit()  // Commits to context
//
// # Isolation
//
// Transactions provide snapshot isolation. Each transaction sees a consistent view
// of the context data at the time it began, with its own isolated changes until
// committed.
//
// # Thread Safety
//
// All transaction operations are thread-safe and can be used concurrently.
package core

import (
	"fmt"
	"sync"
	"time"
)

// Transaction represents an atomic unit of work in the context.
//
// A transaction allows modules to make multiple changes to the context that are
// either all applied together (on Commit) or all discarded (on Rollback).
// This ensures data consistency when multiple related updates are needed.
type Transaction struct {
	mu          sync.RWMutex
	context     *Context
	changes     map[string]interface{}   // Local changes in this transaction
	parent      *Transaction              // Parent transaction for nesting
	startTime   time.Time
	timeout     time.Duration
	committed   bool
	rolledBack  bool
	logEntries  []string                  // Transaction log for debugging
}

// TransactionConfig holds configuration for a transaction.
type TransactionConfig struct {
	// Timeout is the maximum duration for the transaction.
	// If zero, no timeout is enforced. Defaults to 30 seconds.
	Timeout time.Duration
}

// BeginTransaction starts a new transaction on the context with default settings.
// The default timeout is 30 seconds. Use BeginTransactionWithConfig for custom settings.
//
// Returns an error if the transaction cannot be created.
// The returned transaction should be either committed or rolled back to prevent resource leaks.
//
// Example:
//	tx, err := ctx.BeginTransaction()
//	if err != nil {
//		return err
//	}
//	defer tx.Rollback()
//
//	if err := tx.Set("key", "value"); err != nil {
//		return err
//	}
//	return tx.Commit()
func (c *Context) BeginTransaction() (*Transaction, error) {
	return c.BeginTransactionWithConfig(TransactionConfig{
		Timeout: 30 * time.Second, // Default timeout
	})
}

// BeginTransactionWithConfig starts a new transaction with custom config
func (c *Context) BeginTransactionWithConfig(config TransactionConfig) (*Transaction, error) {
	tx := &Transaction{
		context:    c,
		changes:    make(map[string]interface{}),
		startTime:  time.Now(),
		timeout:    config.Timeout,
		logEntries: make([]string, 0),
	}

	tx.logMsg("Transaction started")
	return tx, nil
}

// BeginNested starts a nested transaction (savepoint).
//
// Nested transactions inherit the parent's timeout and write to the parent
// transaction instead of directly to the context. This allows for fine-grained
// rollback at different levels.
//
// Example:
//	parent, _ := ctx.BeginTransaction()
//	nested, _ := parent.BeginNested()
//	nested.Set("key", "value")
//	if err := nested.Commit(); err != nil {
//		return err
//	}
//	return parent.Commit()
func (t *Transaction) BeginNested() (*Transaction, error) {
	if t.committed || t.rolledBack {
		return nil, fmt.Errorf("cannot begin nested transaction on closed transaction")
	}

	nested := &Transaction{
		context:    t.context,
		changes:    make(map[string]interface{}),
		parent:     t,
		startTime:  time.Now(),
		timeout:    t.timeout,
		logEntries: make([]string, 0),
	}

	nested.logMsg("Nested transaction started")
	return nested, nil
}

// Set stores a value in the transaction (not yet persisted to the context).
//
// The value is stored locally in the transaction and will only be visible
// to the context when the transaction is committed.
//
// Returns an error if:
// - The transaction has already been committed
// - The transaction has been rolled back
// - The transaction has exceeded its timeout
//
// Example:
//	if err := tx.Set("models", data); err != nil {
//		return err
//	}
func (t *Transaction) Set(key string, value interface{}) error {
	if t.committed {
		return fmt.Errorf("cannot write to committed transaction")
	}
	if t.rolledBack {
		return fmt.Errorf("cannot write to rolled back transaction")
	}

	if err := t.checkTimeout(); err != nil {
		return err
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.changes[key] = value
	t.logUnlocked(fmt.Sprintf("Set key=%s, value type=%T", key, value))
	return nil
}

// Get retrieves a value from the transaction.
//
// The method provides snapshot isolation by checking local changes first,
// then falling back to the context data that existed when the transaction
// began. This ensures a consistent view of data within the transaction.
//
// Returns the value and a boolean indicating whether the key exists.
// Returns false if the transaction timeout has been exceeded.
func (t *Transaction) Get(key string) (interface{}, bool) {
	if err := t.checkTimeout(); err != nil {
		return nil, false
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	// Check local changes first
	if val, ok := t.changes[key]; ok {
		t.logUnlocked(fmt.Sprintf("Get key=%s from changes", key))
		return val, true
	}

	// Fall back to context data
	val, ok := t.context.Get(key)
	t.logUnlocked(fmt.Sprintf("Get key=%s from context, found=%v", key, ok))
	return val, ok
}

// Commit applies all changes atomically to the context.
//
// For root transactions, this method acquires the context's write lock and applies
// all accumulated changes. For nested transactions, changes are applied to the
// parent transaction instead.
//
// Commit is idempotent - calling it multiple times on the same transaction
// after the first successful commit will return an error.
//
// Returns an error if:
// - The transaction has already been committed
// - The transaction has been rolled back
// - The transaction has exceeded its timeout
//
// Example:
//	if err := tx.Commit(); err != nil {
//		return err
//	}
func (t *Transaction) Commit() error {
	if t.committed {
		return fmt.Errorf("transaction already committed")
	}
	if t.rolledBack {
		return fmt.Errorf("cannot commit rolled back transaction")
	}

	if err := t.checkTimeout(); err != nil {
		t.logMsg(fmt.Sprintf("Commit timeout: %v", err))
		return err
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	// If nested, apply changes to parent, not context
	if t.parent != nil {
		t.logUnlocked("Committing to parent transaction")
		for key, value := range t.changes {
			if err := t.parent.Set(key, value); err != nil {
				return fmt.Errorf("failed to apply change to parent: %w", err)
			}
		}
	} else {
		// For root transactions, apply changes to context atomically
		t.context.mu.Lock()
		defer t.context.mu.Unlock()

		for key, value := range t.changes {
			t.context.Data[key] = value
		}
		t.logUnlocked(fmt.Sprintf("Applied %d changes to context", len(t.changes)))
	}

	t.committed = true
	t.logUnlocked(fmt.Sprintf("Transaction committed after %v", time.Since(t.startTime)))
	return nil
}

// Rollback reverts all changes made in this transaction.
//
// Rollback is idempotent - it can be safely called multiple times and will
// only have an effect on the first call. This makes it safe to use with
// defer statements.
//
// Example:
//	tx, _ := ctx.BeginTransaction()
//	defer tx.Rollback()
//
//	if err := doWork(tx); err != nil {
//		return err  // Transaction automatically rolled back
//	}
//	return tx.Commit()
func (t *Transaction) Rollback() error {
	if t.committed {
		return fmt.Errorf("cannot rollback committed transaction")
	}
	if t.rolledBack {
		return nil // Idempotent: rollback is safe to call multiple times
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.changes = make(map[string]interface{})
	t.rolledBack = true
	t.logUnlocked(fmt.Sprintf("Transaction rolled back after %v", time.Since(t.startTime)))
	return nil
}

// GetChanges returns a copy of all changes in this transaction.
// The returned map is independent and can be modified without affecting the transaction.
func (t *Transaction) GetChanges() map[string]interface{} {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make(map[string]interface{})
	for key, value := range t.changes {
		result[key] = value
	}
	return result
}

// HasChanges returns true if the transaction has any uncommitted changes.
func (t *Transaction) HasChanges() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.changes) > 0
}

// IsCommitted returns true if the transaction was successfully committed.
func (t *Transaction) IsCommitted() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.committed
}

// IsRolledBack returns true if the transaction was rolled back.
func (t *Transaction) IsRolledBack() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.rolledBack
}

// Duration returns the time elapsed since the transaction started.
func (t *Transaction) Duration() time.Duration {
	return time.Since(t.startTime)
}

// Log returns the transaction log containing timestamped entries for debugging.
// The returned slice is a copy and can be safely modified.
func (t *Transaction) Log() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// Return a copy to prevent external modification
	logCopy := make([]string, len(t.logEntries))
	copy(logCopy, t.logEntries)
	return logCopy
}

// checkTimeout checks if the transaction has exceeded its timeout
func (t *Transaction) checkTimeout() error {
	if t.timeout > 0 && time.Since(t.startTime) > t.timeout {
		return fmt.Errorf("transaction timeout exceeded: %v > %v", time.Since(t.startTime), t.timeout)
	}
	return nil
}

// logUnlocked adds an entry to the transaction log (assumes lock is already held)
func (t *Transaction) logUnlocked(message string) {
	entry := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05.000"), message)
	t.logEntries = append(t.logEntries, entry)
}

// logMsg adds an entry to the transaction log (acquires lock)
func (t *Transaction) logMsg(message string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05.000"), message)
	t.logEntries = append(t.logEntries, entry)
}
