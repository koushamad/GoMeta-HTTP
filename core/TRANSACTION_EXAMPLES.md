---
title: "GoMeta Transaction System Examples"
type: "Guide"
description: "Comprehensive examples for using the transaction system including basic usage, error handling, nested transactions, concurrency, timeouts, and best practices"
status: "published"
phase: "1"
priority: "P2"
created: "2025-10-28"
updated: "2025-10-28"
tags:
  - "transactions"
  - "context"
  - "examples"
  - "concurrency"
  - "best-practices"
  - "phase-1"
audience:
  - "developers"
  - "module-authors"
complexity: "intermediate"
dependencies:
  - "core/context.go"
related_documents:
  - "LOGGING.md"
  - "docs/ERROR_RECOVERY_GUIDE.md"
  - "errors/README.md"
---

# Transaction System Examples

This document provides comprehensive examples for using the GoMeta transaction system.

## Table of Contents

1. [Basic Usage](#basic-usage)
2. [Error Handling](#error-handling)
3. [Nested Transactions](#nested-transactions)
4. [Concurrent Transactions](#concurrent-transactions)
5. [Custom Timeouts](#custom-timeouts)
6. [Debugging with Logs](#debugging-with-logs)
7. [Best Practices](#best-practices)

## Basic Usage

The simplest case - begin a transaction, make changes, and commit:

```go
package main

import (
	"github.com/kousha/gometa/core"
)

func updateModels(ctx *core.Context, models []Model) error {
	// Begin a transaction
	tx, err := ctx.BeginTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback() // Automatic cleanup on error

	// Make changes
	if err := tx.Set("models", models); err != nil {
		return err
	}

	// Commit atomically
	return tx.Commit()
}
```

## Error Handling

Always defer Rollback() to ensure cleanup, even if Commit succeeds:

```go
func processData(ctx *core.Context) error {
	tx, err := ctx.BeginTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback() // Safe to call after Commit (idempotent)

	// Step 1: Parse input
	data, err := parseInput()
	if err != nil {
		return err // Automatic rollback via defer
	}

	if err := tx.Set("parsed_data", data); err != nil {
		return err
	}

	// Step 2: Validate
	if !isValid(data) {
		return fmt.Errorf("validation failed")
	}

	if err := tx.Set("validation_status", "passed"); err != nil {
		return err
	}

	// Step 3: Commit (rollback still safe in defer)
	return tx.Commit()
}
```

## Nested Transactions

Use nested transactions for fine-grained rollback control:

```go
func processWithFallback(ctx *core.Context) error {
	parent, err := ctx.BeginTransaction()
	if err != nil {
		return err
	}
	defer parent.Rollback()

	// Parent level changes
	if err := parent.Set("start_time", time.Now()); err != nil {
		return err
	}

	// Nested transaction for optional feature
	nested, err := parent.BeginNested()
	if err != nil {
		return err
	}

	if err := nested.Set("feature_flag", true); err != nil {
		return err
	}

	// If feature processing fails, only nested is rolled back
	if err := processPremiumFeatures(nested); err != nil {
		nested.Rollback() // Only rollback feature changes
		// Continue with parent transaction
		if err := parent.Set("feature_enabled", false); err != nil {
			return err
		}
	} else {
		if err := nested.Commit(); err != nil {
			return err
		}
	}

	return parent.Commit()
}

func processPremiumFeatures(tx *core.Transaction) error {
	if err := tx.Set("premium_data", []string{"data1", "data2"}); err != nil {
		return err
	}
	return nil
}
```

## Concurrent Transactions

Each goroutine can have its own transaction safely:

```go
func processDataConcurrently(ctx *core.Context, items []Item) error {
	results := make([]Result, len(items))
	errors := make(chan error, len(items))

	for i, item := range items {
		go func(idx int, it Item) {
			tx, err := ctx.BeginTransaction()
			if err != nil {
				errors <- err
				return
			}
			defer tx.Rollback()

			// Process item
			result, err := processItem(it)
			if err != nil {
				errors <- err
				return
			}

			key := fmt.Sprintf("result_%d", idx)
			if err := tx.Set(key, result); err != nil {
				errors <- err
				return
			}

			if err := tx.Commit(); err != nil {
				errors <- err
				return
			}

			results[idx] = result
		}(i, item)
	}

	// Collect errors
	for i := 0; i < len(items); i++ {
		select {
		case err := <-errors:
			if err != nil {
				return err
			}
		}
	}

	return nil
}
```

## Custom Timeouts

Set longer timeouts for long-running operations:

```go
func longRunningOperation(ctx *core.Context) error {
	config := core.TransactionConfig{
		Timeout: 5 * time.Minute,
	}

	tx, err := ctx.BeginTransactionWithConfig(config)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Process data over several seconds
	for batch := 0; batch < 100; batch++ {
		if err := processBatch(tx, batch); err != nil {
			return err
		}

		// Transaction timeout will trigger if we exceed 5 minutes
	}

	return tx.Commit()
}
```

## Debugging with Logs

Access transaction logs for debugging:

```go
func processWithDebug(ctx *core.Context) error {
	tx, err := ctx.BeginTransaction()
	if err != nil {
		return err
	}
	defer func() {
		if tx.IsRolledBack() {
			// Log debug information on rollback
			log.Println("Transaction rolled back. Log entries:")
			for _, entry := range tx.Log() {
				log.Println("  " + entry)
			}
		}
	}()

	if err := tx.Set("step1", "data1"); err != nil {
		return err
	}

	if err := tx.Set("step2", "data2"); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	// Log transaction duration
	log.Printf("Transaction completed in %v", tx.Duration())
	log.Println("Transaction log entries:")
	for _, entry := range tx.Log() {
		log.Println("  " + entry)
	}

	return nil
}
```

## Checking Transaction State

Inspect transaction state before committing:

```go
func processWithValidation(ctx *core.Context) error {
	tx, err := ctx.BeginTransaction()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Make changes
	if err := tx.Set("data1", "value1"); err != nil {
		return err
	}

	// Check if we have changes
	if !tx.HasChanges() {
		fmt.Println("No changes to commit")
		return nil
	}

	// Get all changes for inspection
	changes := tx.GetChanges()
	fmt.Printf("About to commit %d changes: %v\n", len(changes), changes)

	// Commit
	if err := tx.Commit(); err != nil {
		return err
	}

	// Verify
	if !tx.IsCommitted() {
		return fmt.Errorf("transaction not committed")
	}

	fmt.Println("Transaction committed successfully")
	return nil
}
```

## Transaction in a Module

Real-world example in a GoMeta module:

```go
package mymodule

import (
	"fmt"
	"github.com/kousha/gometa/core"
)

type MyModule struct{}

func (m *MyModule) Name() string {
	return "mymodule"
}

func (m *MyModule) Init(ctx *core.Context) error {
	ctx.Logger.Println("Initializing mymodule")
	return nil
}

func (m *MyModule) Process(ctx *core.Context) error {
	// Start transaction for atomic updates
	tx, err := ctx.BeginTransaction()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Step 1: Load data
	data, ok := tx.Get("input_data")
	if !ok {
		return fmt.Errorf("input_data not found in context")
	}

	// Step 2: Process
	processedData, err := m.process(data)
	if err != nil {
		return fmt.Errorf("processing failed: %w", err)
	}

	// Step 3: Store results
	if err := tx.Set("processed_data", processedData); err != nil {
		return fmt.Errorf("failed to set processed_data: %w", err)
	}

	// Step 4: Set status
	if err := tx.Set("process_status", "completed"); err != nil {
		return fmt.Errorf("failed to set status: %w", err)
	}

	// Commit all changes atomically
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	ctx.Logger.Println("mymodule completed successfully")
	return nil
}

func (m *MyModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Println("Shutting down mymodule")
	return nil
}

func (m *MyModule) process(data interface{}) (interface{}, error) {
	// Process data here
	return data, nil
}
```

## Best Practices

### 1. Always defer Rollback()

```go
tx, _ := ctx.BeginTransaction()
defer tx.Rollback() // Never forget this
// ... rest of code
```

### 2. Check errors from Set()

```go
if err := tx.Set("key", value); err != nil {
	return err // Could be timeout, committed, or rolled back
}
```

### 3. Use for coordinated updates

```go
// Good: Related changes in one transaction
tx, _ := ctx.BeginTransaction()
tx.Set("models", models)
tx.Set("metadata", metadata)
tx.Set("validation_results", results)
tx.Commit()

// Avoid: One key-value at a time
ctx.Set("models", models)
ctx.Set("metadata", metadata)
ctx.Set("validation_results", results)
```

### 4. Keep transactions short

```go
// Good: Minimal work in transaction
tx, _ := ctx.BeginTransaction()
tx.Set("data", precomputedData) // Fast operation
tx.Commit()

// Avoid: Long operations holding locks
tx, _ := ctx.BeginTransaction()
tx.Set("data", doExpensiveComputation()) // Slow operation
tx.Commit()
```

### 5. Handle timeouts gracefully

```go
tx, err := ctx.BeginTransactionWithConfig(core.TransactionConfig{
	Timeout: 5 * time.Second,
})
if err != nil {
	return err
}

if err := tx.Set("data", data); err != nil {
	if strings.Contains(err.Error(), "timeout") {
		ctx.Logger.Println("Transaction timeout - data too large?")
	}
	return err
}
```

### 6. Use nested transactions for optional features

```go
// If nested fails, main transaction can continue
parent, _ := ctx.BeginTransaction()
defer parent.Rollback()

if shouldEnableFeature {
	nested, _ := parent.BeginNested()
	if enableOptionalFeature(nested) == nil {
		nested.Commit()
	}
	// If nested fails, continue anyway
}

parent.Commit()
```

## Performance Considerations

Transactions have minimal overhead (typically <1ms for small transactions):

- **Snapshot isolation**: Creates a view of context data at transaction start
- **Copy-on-write**: Changes only stored locally until commit
- **Atomic commit**: Uses context's RWMutex for atomic updates
- **Nested transactions**: Minimal overhead, just pointer chain

For benchmarks, see `transaction_test.go`:
- `BenchmarkTransactionSet`: Set and commit cycle
- `BenchmarkTransactionConcurrent`: 10 concurrent transactions
- `BenchmarkTransactionNested`: Parent and nested commits
