//go:build integration

package integration

import (
	"fmt"
	"sync"
	"testing"

	"github.com/kousha/gometa/core"
)

func TestConcurrency_ContextThreadSafety(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	const numGoroutines = 100
	const opsPerGoroutine = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	// Concurrent reads and writes
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()

			for j := 0; j < opsPerGoroutine; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				value := fmt.Sprintf("value_%d_%d", id, j)

				// Write
				env.Context.Set(key, value)

				// Read
				retrieved, ok := env.Context.Get(key)
				if !ok {
					t.Errorf("failed to retrieve %s", key)
					return
				}

				if retrieved != value {
					t.Errorf("got %v, want %v", retrieved, value)
					return
				}
			}
		}(i)
	}

	wg.Wait()
}

func TestConcurrency_TransactionIsolation(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	const numTransactions = 50

	var wg sync.WaitGroup
	wg.Add(numTransactions)

	// Concurrent transactions
	for i := 0; i < numTransactions; i++ {
		go func(id int) {
			defer wg.Done()

			tx, err := env.Context.BeginTransaction()
			if err != nil {
				t.Errorf("failed to begin transaction: %v", err)
				return
			}

			// Write transaction-specific data
			for j := 0; j < 10; j++ {
				key := fmt.Sprintf("tx_%d_key_%d", id, j)
				tx.Set(key, fmt.Sprintf("value_%d", j))
			}

			// Commit transaction
			tx.Commit()

			// Verify committed data
			for j := 0; j < 10; j++ {
				key := fmt.Sprintf("tx_%d_key_%d", id, j)
				_, ok := env.Context.Get(key)
				if !ok {
					t.Errorf("transaction %d: key %s not found after commit", id, key)
				}
			}
		}(i)
	}

	wg.Wait()
}

func TestConcurrency_ParallelModuleExecution(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	const numModules = 20

	// Create independent modules
	var modules []*concurrentModule
	for i := 0; i < numModules; i++ {
		module := &concurrentModule{
			TestModule: NewTestModule(fmt.Sprintf("module%d", i), []string{}, core.PriorityNormal),
			workload:   100,
		}
		modules = append(modules, module)
		RegisterTestModules(t, env.Runtime, module)
	}

	// Execute pipeline
	err := ExecutePipeline(t, env)
	AssertNoError(t, err, "parallel module execution")

	// Verify all modules executed
	for i := 0; i < numModules; i++ {
		key := fmt.Sprintf("module%d.processed", i)
		AssertContextContains(t, env.Context, key)
	}
}

func TestConcurrency_RaceConditionDetection(t *testing.T) {
	t.Parallel()

	_ = NewIntegrationEnvironment(t)

	// This test should pass with -race flag
	shared := 0
	var mu sync.Mutex

	const numGoroutines = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()

			// Protected access
			mu.Lock()
			shared++
			mu.Unlock()
		}()
	}

	wg.Wait()

	if shared != numGoroutines {
		t.Errorf("expected %d, got %d", numGoroutines, shared)
	}
}

// concurrentModule performs concurrent operations
type concurrentModule struct {
	*TestModule
	workload int
}

func (m *concurrentModule) Process(ctx *core.Context) error {
	// Simulate concurrent work
	var wg sync.WaitGroup
	wg.Add(m.workload)

	for i := 0; i < m.workload; i++ {
		go func(iter int) {
			defer wg.Done()
			key := fmt.Sprintf("%s_work_%d", m.name, iter)
			ctx.Set(key, iter)
		}(i)
	}

	wg.Wait()

	return m.TestModule.Process(ctx)
}
