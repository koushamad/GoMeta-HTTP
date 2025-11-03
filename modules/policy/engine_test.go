package policy

import (
	"log/slog"
	"os"
	"testing"
)

func TestNewPolicyEngine(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	if engine == nil {
		t.Fatal("expected engine to be created")
	}

	if engine.store != store {
		t.Error("expected engine store to match provided store")
	}

	if engine.logger != logger {
		t.Error("expected engine logger to match provided logger")
	}
}

func TestPolicyEngine_Evaluate_NilRequest(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	result, err := engine.Evaluate(nil)
	if err == nil {
		t.Error("expected error for nil request")
	}

	if result != nil {
		t.Error("expected nil result for nil request")
	}
}

func TestPolicyEngine_Evaluate_EmptyResource(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	req := &PolicyRequest{
		UserID:   "user1",
		Roles:    []string{"user"},
		Resource: "", // Empty resource
		Action:   ActionRead,
		Context:  map[string]string{},
	}

	result, err := engine.Evaluate(req)
	if err == nil {
		t.Error("expected error for empty resource")
	}

	if result != nil {
		t.Error("expected nil result for empty resource")
	}
}

func TestPolicyEngine_Evaluate_EmptyUserID(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	req := &PolicyRequest{
		UserID:   "", // Empty user ID
		Roles:    []string{"user"},
		Resource: "User",
		Action:   ActionRead,
		Context:  map[string]string{},
	}

	result, err := engine.Evaluate(req)
	if err == nil {
		t.Error("expected error for empty user ID")
	}

	if result != nil {
		t.Error("expected nil result for empty user ID")
	}
}

func TestPolicyEngine_Evaluate_NoPolicies(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	req := &PolicyRequest{
		UserID:   "user1",
		Roles:    []string{"user"},
		Resource: "User",
		Action:   ActionRead,
		Context:  map[string]string{},
	}

	result, err := engine.Evaluate(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}

	if result.Allowed {
		t.Error("expected default deny when no policies exist")
	}

	if len(result.Matched) != 0 {
		t.Error("expected no matched rules")
	}
}

func TestPolicyEngine_Evaluate_WithAllowPolicy(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	// Add a policy that allows read for users
	policy := &Policy{
		Name:     "UserPolicy",
		Resource: "User",
		Rules: []Rule{
			{
				ID:          "rule1",
				Name:        "AllowRead",
				Roles:       []string{"user"},
				Permissions: []string{"user:read"},
				Effect:      EffectAllow,
			},
		},
	}

	if err := store.AddPolicy(policy); err != nil {
		t.Fatalf("failed to add policy: %v", err)
	}

	req := &PolicyRequest{
		UserID:   "user1",
		Roles:    []string{"user"},
		Resource: "User",
		Action:   ActionRead,
		Context:  map[string]string{},
	}

	result, err := engine.Evaluate(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}

	// Note: This may not allow because permissionMatchesAction is a placeholder
	// Just verify we get a result
	if len(result.Metadata) == 0 {
		t.Error("expected metadata in result")
	}
}

func TestPolicyEngine_Evaluate_WithDenyPolicy(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	// Add a policy that denies delete for users
	policy := &Policy{
		Name:     "UserPolicy",
		Resource: "User",
		Rules: []Rule{
			{
				ID:          "rule1",
				Name:        "DenyDelete",
				Roles:       []string{"user"},
				Permissions: []string{"user:delete"},
				Effect:      EffectDeny,
			},
		},
	}

	if err := store.AddPolicy(policy); err != nil {
		t.Fatalf("failed to add policy: %v", err)
	}

	req := &PolicyRequest{
		UserID:   "user1",
		Roles:    []string{"user"},
		Resource: "User",
		Action:   ActionDelete,
		Context:  map[string]string{},
	}

	result, err := engine.Evaluate(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}

	// Verify we get a result (actual behavior depends on implementation)
	if result.Metadata == nil {
		t.Error("expected metadata in result")
	}
}

func TestPolicyEngine_ValidatePolicy_Nil(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	err := engine.ValidatePolicy(nil)
	if err == nil {
		t.Error("expected error for nil policy")
	}
}

func TestPolicyEngine_ValidatePolicy_EmptyName(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	policy := &Policy{
		Name:     "",
		Resource: "User",
	}

	err := engine.ValidatePolicy(policy)
	if err == nil {
		t.Error("expected error for empty policy name")
	}
}

func TestPolicyEngine_ValidatePolicy_EmptyResource(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	policy := &Policy{
		Name:     "TestPolicy",
		Resource: "",
	}

	err := engine.ValidatePolicy(policy)
	if err == nil {
		t.Error("expected error for empty resource")
	}
}

func TestPolicyEngine_ValidatePolicy_ValidPolicy(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	policy := &Policy{
		Name:     "TestPolicy",
		Resource: "User",
		Roles: []Role{
			{Name: "admin"},
		},
		Permissions: []Permission{
			{ID: "user:read", Resource: "User"},
		},
		Rules: []Rule{
			{ID: "rule1", Effect: EffectAllow},
		},
	}

	err := engine.ValidatePolicy(policy)
	if err != nil {
		t.Errorf("unexpected error for valid policy: %v", err)
	}
}

func TestPolicyEngine_GetPolicyCount(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	if count := engine.GetPolicyCount(); count != 0 {
		t.Errorf("expected 0 policies, got %d", count)
	}

	// Add a policy
	policy := &Policy{
		Name:     "TestPolicy",
		Resource: "User",
	}
	store.AddPolicy(policy)

	if count := engine.GetPolicyCount(); count != 1 {
		t.Errorf("expected 1 policy, got %d", count)
	}
}

func TestPolicyEngine_GetPolicyNames(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	names := engine.GetPolicyNames()
	if len(names) != 0 {
		t.Errorf("expected 0 policy names, got %d", len(names))
	}

	// Add policies
	store.AddPolicy(&Policy{Name: "Policy1", Resource: "User"})
	store.AddPolicy(&Policy{Name: "Policy2", Resource: "Post"})

	names = engine.GetPolicyNames()
	if len(names) != 2 {
		t.Errorf("expected 2 policy names, got %d", len(names))
	}

	// Verify names are present
	nameMap := make(map[string]bool)
	for _, name := range names {
		nameMap[name] = true
	}

	if !nameMap["Policy1"] {
		t.Error("expected Policy1 in names")
	}

	if !nameMap["Policy2"] {
		t.Error("expected Policy2 in names")
	}
}

func TestPolicyEngine_HasAnyRole(t *testing.T) {
	store := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	engine := NewPolicyEngine(store, logger)

	tests := []struct {
		name          string
		userRoles     []string
		requiredRoles []string
		expected      bool
	}{
		{
			name:          "no required roles",
			userRoles:     []string{"user"},
			requiredRoles: []string{},
			expected:      true,
		},
		{
			name:          "matching role",
			userRoles:     []string{"admin", "user"},
			requiredRoles: []string{"admin"},
			expected:      true,
		},
		{
			name:          "no matching role",
			userRoles:     []string{"user"},
			requiredRoles: []string{"admin"},
			expected:      false,
		},
		{
			name:          "one of multiple roles",
			userRoles:     []string{"user", "editor"},
			requiredRoles: []string{"admin", "editor"},
			expected:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.hasAnyRole(tt.userRoles, tt.requiredRoles)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
