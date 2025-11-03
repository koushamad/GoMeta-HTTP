package policy

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestPolicyStore_NewPolicyStore(t *testing.T) {
	store := NewPolicyStore()

	if store == nil {
		t.Fatal("expected non-nil store")
	}

	if store.Count() != 0 {
		t.Errorf("expected count 0, got %d", store.Count())
	}
}

func TestPolicyStore_AddPolicy(t *testing.T) {
	store := NewPolicyStore()

	policy := &Policy{
		Name:     "TestPolicy",
		Resource: "TestResource",
	}

	err := store.AddPolicy(policy)
	if err != nil {
		t.Fatalf("AddPolicy failed: %v", err)
	}

	if store.Count() != 1 {
		t.Errorf("expected count 1, got %d", store.Count())
	}
}

func TestPolicyStore_AddPolicy_NilPolicy(t *testing.T) {
	store := NewPolicyStore()

	err := store.AddPolicy(nil)
	if err == nil {
		t.Fatal("expected error for nil policy")
	}
}

func TestPolicyStore_AddPolicy_EmptyName(t *testing.T) {
	store := NewPolicyStore()

	policy := &Policy{
		Name:     "",
		Resource: "TestResource",
	}

	err := store.AddPolicy(policy)
	if err == nil {
		t.Fatal("expected error for empty policy name")
	}
}

func TestPolicyStore_GetPolicy(t *testing.T) {
	store := NewPolicyStore()

	policy := &Policy{
		Name:     "TestPolicy",
		Resource: "TestResource",
	}

	_ = store.AddPolicy(policy)

	retrieved, err := store.GetPolicy("TestPolicy")
	if err != nil {
		t.Fatalf("GetPolicy failed: %v", err)
	}

	if retrieved.Name != "TestPolicy" {
		t.Errorf("expected name TestPolicy, got %s", retrieved.Name)
	}
}

func TestPolicyStore_GetPolicy_NotFound(t *testing.T) {
	store := NewPolicyStore()

	_, err := store.GetPolicy("NonExistent")
	if err == nil {
		t.Fatal("expected error for non-existent policy")
	}
}

func TestPolicyStore_GetPoliciesByResource(t *testing.T) {
	store := NewPolicyStore()

	policy1 := &Policy{
		Name:     "Policy1",
		Resource: "User",
	}

	policy2 := &Policy{
		Name:     "Policy2",
		Resource: "User",
	}

	policy3 := &Policy{
		Name:     "Policy3",
		Resource: "Article",
	}

	_ = store.AddPolicy(policy1)
	_ = store.AddPolicy(policy2)
	_ = store.AddPolicy(policy3)

	userPolicies, err := store.GetPoliciesByResource("User")
	if err != nil {
		t.Fatalf("GetPoliciesByResource failed: %v", err)
	}

	if len(userPolicies) != 2 {
		t.Errorf("expected 2 user policies, got %d", len(userPolicies))
	}

	articlePolicies, err := store.GetPoliciesByResource("Article")
	if err != nil {
		t.Fatalf("GetPoliciesByResource failed: %v", err)
	}

	if len(articlePolicies) != 1 {
		t.Errorf("expected 1 article policy, got %d", len(articlePolicies))
	}
}

func TestPolicyStore_GetPoliciesByResource_NotFound(t *testing.T) {
	store := NewPolicyStore()

	policies, err := store.GetPoliciesByResource("NonExistent")
	if err != nil {
		t.Fatalf("GetPoliciesByResource failed: %v", err)
	}

	if len(policies) != 0 {
		t.Errorf("expected 0 policies, got %d", len(policies))
	}
}

func TestPolicyStore_ListPolicies(t *testing.T) {
	store := NewPolicyStore()

	policy1 := &Policy{Name: "Policy1", Resource: "User"}
	policy2 := &Policy{Name: "Policy2", Resource: "Article"}

	_ = store.AddPolicy(policy1)
	_ = store.AddPolicy(policy2)

	policies := store.ListPolicies()

	if len(policies) != 2 {
		t.Errorf("expected 2 policies, got %d", len(policies))
	}
}

func TestPolicyStore_DeletePolicy(t *testing.T) {
	store := NewPolicyStore()

	policy := &Policy{
		Name:     "TestPolicy",
		Resource: "TestResource",
	}

	_ = store.AddPolicy(policy)

	err := store.DeletePolicy("TestPolicy")
	if err != nil {
		t.Fatalf("DeletePolicy failed: %v", err)
	}

	if store.Count() != 0 {
		t.Errorf("expected count 0 after delete, got %d", store.Count())
	}
}

func TestPolicyStore_DeletePolicy_NotFound(t *testing.T) {
	store := NewPolicyStore()

	err := store.DeletePolicy("NonExistent")
	if err == nil {
		t.Fatal("expected error for deleting non-existent policy")
	}
}

func TestPolicyStore_Clear(t *testing.T) {
	store := NewPolicyStore()

	policy1 := &Policy{Name: "Policy1", Resource: "User"}
	policy2 := &Policy{Name: "Policy2", Resource: "Article"}

	_ = store.AddPolicy(policy1)
	_ = store.AddPolicy(policy2)

	store.Clear()

	if store.Count() != 0 {
		t.Errorf("expected count 0 after clear, got %d", store.Count())
	}
}

func TestPolicyStore_HasPolicy(t *testing.T) {
	store := NewPolicyStore()

	policy := &Policy{
		Name:     "TestPolicy",
		Resource: "TestResource",
	}

	_ = store.AddPolicy(policy)

	if !store.HasPolicy("TestPolicy") {
		t.Error("expected HasPolicy to return true")
	}

	if store.HasPolicy("NonExistent") {
		t.Error("expected HasPolicy to return false for non-existent policy")
	}
}

func TestPolicyStore_Concurrency(t *testing.T) {
	store := NewPolicyStore()

	var wg sync.WaitGroup
	numGoroutines := 100
	policiesPerGoroutine := 10

	// Concurrent adds
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < policiesPerGoroutine; j++ {
				policy := &Policy{
					Name:      fmt.Sprintf("Policy_%d_%d", id, j),
					Resource:  "TestResource",
					CreatedAt: time.Now(),
				}
				_ = store.AddPolicy(policy)
			}
		}(i)
	}

	wg.Wait()

	expectedCount := numGoroutines * policiesPerGoroutine
	actualCount := store.Count()

	if actualCount != expectedCount {
		t.Errorf("expected count %d, got %d (concurrency issue)", expectedCount, actualCount)
	}

	// Concurrent reads
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = store.ListPolicies()
			_, _ = store.GetPoliciesByResource("TestResource")
		}()
	}

	wg.Wait()
}

func TestPolicyStore_AddDuplicatePolicy(t *testing.T) {
	store := NewPolicyStore()

	policy1 := &Policy{
		Name:     "TestPolicy",
		Resource: "User",
	}

	policy2 := &Policy{
		Name:     "TestPolicy",
		Resource: "User",
	}

	_ = store.AddPolicy(policy1)
	_ = store.AddPolicy(policy2) // Should overwrite

	if store.Count() != 1 {
		t.Errorf("expected count 1 after duplicate add, got %d", store.Count())
	}
}
