//go:build integration

package integration

import (
	"fmt"
	"testing"

	"github.com/kousha/gometa/core"
)

func TestErrorHandling_ModuleFailureIsolation(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create modules where one fails
	module1 := NewTestModule("module1", []string{}, core.PriorityNormal)
	module2 := NewTestModule("module2", []string{"module1"}, core.PriorityNormal)
	module2.SetProcessError(fmt.Errorf("simulated failure"))
	module3 := NewTestModule("module3", []string{}, core.PriorityNormal)

	RegisterTestModules(t, env.Runtime, module1, module2, module3)

	// Execute pipeline (should fail)
	err := ExecutePipeline(t, env)
	AssertError(t, err, "pipeline with failing module")

	// Verify module1 succeeded
	AssertContextContains(t, env.Context, "module1.processed")

	// Verify module3 also executed (isolation)
	AssertContextContains(t, env.Context, "module3.processed")
}

func TestErrorHandling_TransactionRollback(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Start transaction
	tx, err := env.Context.BeginTransaction()
	if err != nil {
		t.Fatalf("failed to begin transaction: %v", err)
	}
	tx.Set("key1", "value1")
	tx.Set("key2", "value2")

	// Rollback
	tx.Rollback()

	// Verify data not committed
	_, ok := env.Context.Get("key1")
	if ok {
		t.Error("expected key1 to not exist after rollback")
	}

	_, ok = env.Context.Get("key2")
	if ok {
		t.Error("expected key2 to not exist after rollback")
	}
}

func TestErrorHandling_GracefulDegradation(t *testing.T) {
	t.Parallel()

	env := NewIntegrationEnvironment(t)

	// Create optional module that fails
	optional := NewTestModule("optional", []string{}, core.PriorityLow)
	optional.SetProcessError(fmt.Errorf("optional feature failed"))

	// Create critical module
	critical := NewTestModule("critical", []string{}, core.PriorityCritical)

	RegisterTestModules(t, env.Runtime, optional, critical)

	// Execute pipeline
	err := ExecutePipeline(t, env)
	// Should fail due to optional module error
	AssertError(t, err, "pipeline with failing optional module")

	// But critical module should have executed first
	AssertContextContains(t, env.Context, "critical.processed")
}
