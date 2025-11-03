package policy

import (
	"testing"
	"time"
)

func TestNewPolicyEngine(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	if engine == nil {
		t.Fatal("Expected non-nil engine")
	}

	if engine.registry != registry {
		t.Error("Expected engine to use provided registry")
	}
}

func TestPolicyEngineEvaluate(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	policy := &Policy{
		ID:      "admin_policy",
		Name:    "Admin Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "allow_admin",
				Resource:  "user",
				Action:    ActionRead,
				Condition: &RoleCondition{Role: "admin"},
				Effect:    EffectAllow,
				Priority:  100,
			},
		},
	}

	registry.Register(policy)

	ctx := &EvaluationContext{
		Subject: map[string]interface{}{
			"roles": []string{"admin"},
		},
		Action: ActionRead,
	}

	result, err := engine.Evaluate(ctx)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if result.Decision != EffectAllow {
		t.Errorf("Expected allow, got %s", result.Decision)
	}

	if len(result.MatchedRules) != 1 {
		t.Errorf("Expected 1 matched rule, got %d", len(result.MatchedRules))
	}
}

func TestPolicyEngineEvaluateDefaultDeny(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	ctx := &EvaluationContext{
		Subject: map[string]interface{}{
			"roles": []string{"user"},
		},
		Action: ActionRead,
	}

	result, err := engine.Evaluate(ctx)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if result.Decision != EffectDeny {
		t.Errorf("Expected deny (default), got %s", result.Decision)
	}
}

func TestPolicyEngineEvaluatePriority(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	policy := &Policy{
		ID:      "priority_policy",
		Name:    "Priority Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "low_priority_deny",
				Resource:  "user",
				Action:    ActionRead,
				Condition: nil, // Always matches
				Effect:    EffectDeny,
				Priority:  10,
			},
			{
				ID:        "high_priority_allow",
				Resource:  "user",
				Action:    ActionRead,
				Condition: nil, // Always matches
				Effect:    EffectAllow,
				Priority:  100, // Higher priority
			},
		},
	}

	registry.Register(policy)

	ctx := &EvaluationContext{
		Action: ActionRead,
	}

	result, err := engine.Evaluate(ctx)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	// Should apply high priority rule (allow)
	if result.Decision != EffectAllow {
		t.Errorf("Expected allow (high priority), got %s", result.Decision)
	}
}

func TestPolicyEngineEvaluateForResource(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	userPolicy := &Policy{
		ID:      "user_policy",
		Name:    "User Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "allow_user_read",
				Resource:  "user",
				Action:    ActionRead,
				Condition: nil,
				Effect:    EffectAllow,
				Priority:  100,
			},
		},
	}

	postPolicy := &Policy{
		ID:      "post_policy",
		Name:    "Post Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "deny_post_delete",
				Resource:  "post",
				Action:    ActionDelete,
				Condition: nil,
				Effect:    EffectDeny,
				Priority:  100,
			},
		},
	}

	registry.Register(userPolicy)
	registry.Register(postPolicy)

	// Test user resource
	ctx := &EvaluationContext{
		Action: ActionRead,
	}

	result, err := engine.EvaluateForResource("user", ctx)
	if err != nil {
		t.Fatalf("EvaluateForResource failed: %v", err)
	}

	if result.Decision != EffectAllow {
		t.Errorf("Expected allow for user read, got %s", result.Decision)
	}

	// Test post resource
	ctx = &EvaluationContext{
		Action: ActionDelete,
	}

	result, err = engine.EvaluateForResource("post", ctx)
	if err != nil {
		t.Fatalf("EvaluateForResource failed: %v", err)
	}

	if result.Decision != EffectDeny {
		t.Errorf("Expected deny for post delete, got %s", result.Decision)
	}
}

func TestPolicyEngineIsAllowed(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	policy := &Policy{
		ID:      "allow_policy",
		Name:    "Allow Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "allow_read",
				Resource:  "*",
				Action:    ActionRead,
				Condition: nil,
				Effect:    EffectAllow,
				Priority:  100,
			},
		},
	}

	registry.Register(policy)

	// Test allowed action
	ctx := &EvaluationContext{
		Action: ActionRead,
	}

	allowed, err := engine.IsAllowed(ctx)
	if err != nil {
		t.Fatalf("IsAllowed failed: %v", err)
	}

	if !allowed {
		t.Error("Expected read to be allowed")
	}

	// Test denied action
	ctx = &EvaluationContext{
		Action: ActionDelete,
	}

	allowed, err = engine.IsAllowed(ctx)
	if err != nil {
		t.Fatalf("IsAllowed failed: %v", err)
	}

	if allowed {
		t.Error("Expected delete to be denied (default)")
	}
}

func TestPolicyEngineIsAllowedForResource(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	policy := &Policy{
		ID:      "user_policy",
		Name:    "User Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "allow_user_read",
				Resource:  "user",
				Action:    ActionRead,
				Condition: nil,
				Effect:    EffectAllow,
				Priority:  100,
			},
		},
	}

	registry.Register(policy)

	ctx := &EvaluationContext{
		Action: ActionRead,
	}

	// Test allowed resource
	allowed, err := engine.IsAllowedForResource("user", ctx)
	if err != nil {
		t.Fatalf("IsAllowedForResource failed: %v", err)
	}

	if !allowed {
		t.Error("Expected user read to be allowed")
	}

	// Test different resource
	allowed, err = engine.IsAllowedForResource("post", ctx)
	if err != nil {
		t.Fatalf("IsAllowedForResource failed: %v", err)
	}

	if allowed {
		t.Error("Expected post read to be denied (no matching policy)")
	}
}

func TestPolicyEngineGetMatchingPolicies(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	policy1 := &Policy{
		ID:      "policy1",
		Name:    "Policy 1",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "rule1",
				Resource:  "user",
				Action:    ActionRead,
				Condition: &RoleCondition{Role: "admin"},
				Effect:    EffectAllow,
				Priority:  100,
			},
		},
	}

	policy2 := &Policy{
		ID:      "policy2",
		Name:    "Policy 2",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "rule2",
				Resource:  "post",
				Action:    ActionWrite,
				Condition: nil,
				Effect:    EffectDeny,
				Priority:  100,
			},
		},
	}

	registry.Register(policy1)
	registry.Register(policy2)

	ctx := &EvaluationContext{
		Subject: map[string]interface{}{
			"roles": []string{"admin"},
		},
		Action: ActionRead,
	}

	matched, err := engine.GetMatchingPolicies(ctx)
	if err != nil {
		t.Fatalf("GetMatchingPolicies failed: %v", err)
	}

	// Only policy1 should match (admin role + read action)
	if len(matched) != 1 {
		t.Errorf("Expected 1 matched policy, got %d", len(matched))
	}

	if matched[0].ID != "policy1" {
		t.Errorf("Expected policy1, got %s", matched[0].ID)
	}
}

func TestPolicyEngineDisabledPolicy(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	policy := &Policy{
		ID:      "disabled_policy",
		Name:    "Disabled Policy",
		Enabled: false, // Disabled
		Rules: []Rule{
			{
				ID:        "allow_all",
				Resource:  "*",
				Action:    ActionAll,
				Condition: nil,
				Effect:    EffectAllow,
				Priority:  100,
			},
		},
	}

	registry.Register(policy)

	ctx := &EvaluationContext{
		Action: ActionRead,
	}

	result, err := engine.Evaluate(ctx)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	// Should be denied because policy is disabled
	if result.Decision != EffectDeny {
		t.Errorf("Expected deny (disabled policy), got %s", result.Decision)
	}
}

func TestPolicyEngineValidatePolicy(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	tests := []struct {
		name        string
		policy      *Policy
		expectError bool
	}{
		{
			name:        "nil policy",
			policy:      nil,
			expectError: true,
		},
		{
			name: "empty ID",
			policy: &Policy{
				ID:   "",
				Name: "Test",
				Rules: []Rule{
					{ID: "rule1", Resource: "user", Action: ActionRead, Effect: EffectAllow},
				},
			},
			expectError: true,
		},
		{
			name: "empty name",
			policy: &Policy{
				ID:   "policy1",
				Name: "",
				Rules: []Rule{
					{ID: "rule1", Resource: "user", Action: ActionRead, Effect: EffectAllow},
				},
			},
			expectError: true,
		},
		{
			name: "no rules",
			policy: &Policy{
				ID:    "policy1",
				Name:  "Test",
				Rules: []Rule{},
			},
			expectError: true,
		},
		{
			name: "rule missing ID",
			policy: &Policy{
				ID:   "policy1",
				Name: "Test",
				Rules: []Rule{
					{ID: "", Resource: "user", Action: ActionRead, Effect: EffectAllow},
				},
			},
			expectError: true,
		},
		{
			name: "rule missing resource",
			policy: &Policy{
				ID:   "policy1",
				Name: "Test",
				Rules: []Rule{
					{ID: "rule1", Resource: "", Action: ActionRead, Effect: EffectAllow},
				},
			},
			expectError: true,
		},
		{
			name: "rule missing action",
			policy: &Policy{
				ID:   "policy1",
				Name: "Test",
				Rules: []Rule{
					{ID: "rule1", Resource: "user", Action: "", Effect: EffectAllow},
				},
			},
			expectError: true,
		},
		{
			name: "invalid effect",
			policy: &Policy{
				ID:   "policy1",
				Name: "Test",
				Rules: []Rule{
					{ID: "rule1", Resource: "user", Action: ActionRead, Effect: "invalid"},
				},
			},
			expectError: true,
		},
		{
			name: "valid policy",
			policy: &Policy{
				ID:   "policy1",
				Name: "Test Policy",
				Rules: []Rule{
					{ID: "rule1", Resource: "user", Action: ActionRead, Effect: EffectAllow},
				},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := engine.ValidatePolicy(tt.policy)
			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestPolicyEngineGetPolicyStats(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	policy1 := &Policy{
		ID:      "policy1",
		Name:    "Policy 1",
		Enabled: true,
		Rules: []Rule{
			{ID: "rule1", Resource: "user", Action: ActionRead, Effect: EffectAllow, Priority: 100},
			{ID: "rule2", Resource: "user", Action: ActionWrite, Effect: EffectDeny, Priority: 50},
		},
	}

	policy2 := &Policy{
		ID:      "policy2",
		Name:    "Policy 2",
		Enabled: false,
		Rules: []Rule{
			{ID: "rule3", Resource: "post", Action: ActionDelete, Effect: EffectAllow, Priority: 100},
		},
	}

	registry.Register(policy1)
	registry.Register(policy2)

	stats := engine.GetPolicyStats()

	if stats.TotalPolicies != 2 {
		t.Errorf("Expected 2 total policies, got %d", stats.TotalPolicies)
	}

	if stats.EnabledPolicies != 1 {
		t.Errorf("Expected 1 enabled policy, got %d", stats.EnabledPolicies)
	}

	if stats.DisabledPolicies != 1 {
		t.Errorf("Expected 1 disabled policy, got %d", stats.DisabledPolicies)
	}

	if stats.TotalRules != 3 {
		t.Errorf("Expected 3 total rules, got %d", stats.TotalRules)
	}

	if stats.AllowRules != 2 {
		t.Errorf("Expected 2 allow rules, got %d", stats.AllowRules)
	}

	if stats.DenyRules != 1 {
		t.Errorf("Expected 1 deny rule, got %d", stats.DenyRules)
	}
}

func TestPolicyEngineWildcardMatching(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	policy := &Policy{
		ID:      "wildcard_policy",
		Name:    "Wildcard Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:        "allow_all",
				Resource:  "*",
				Action:    ActionAll,
				Condition: nil,
				Effect:    EffectAllow,
				Priority:  100,
			},
		},
	}

	registry.Register(policy)

	tests := []struct {
		resource string
		action   Action
	}{
		{"user", ActionRead},
		{"post", ActionWrite},
		{"comment", ActionDelete},
	}

	for _, tt := range tests {
		t.Run(string(tt.action)+"_"+tt.resource, func(t *testing.T) {
			ctx := &EvaluationContext{
				Action: tt.action,
			}

			result, err := engine.EvaluateForResource(tt.resource, ctx)
			if err != nil {
				t.Fatalf("EvaluateForResource failed: %v", err)
			}

			if result.Decision != EffectAllow {
				t.Errorf("Expected allow for wildcard, got %s", result.Decision)
			}
		})
	}
}

func TestPolicyEngineNilContext(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	_, err := engine.Evaluate(nil)
	if err == nil {
		t.Error("Expected error for nil context")
	}

	_, err = engine.EvaluateForResource("user", nil)
	if err == nil {
		t.Error("Expected error for nil context")
	}

	_, err = engine.GetMatchingPolicies(nil)
	if err == nil {
		t.Error("Expected error for nil context")
	}
}

func TestPolicyEngineTimeBasedAccess(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)

	now := time.Now()
	allowedStart := now.Add(-1 * time.Hour)
	allowedEnd := now.Add(1 * time.Hour)

	policy := &Policy{
		ID:      "time_policy",
		Name:    "Time-Based Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:       "business_hours_only",
				Resource: "sensitive_data",
				Action:   ActionRead,
				Condition: &TimeCondition{
					After:  allowedStart,
					Before: allowedEnd,
				},
				Effect:   EffectAllow,
				Priority: 100,
			},
		},
	}

	registry.Register(policy)

	ctx := &EvaluationContext{
		Action: ActionRead,
		Time:   now,
	}

	result, err := engine.EvaluateForResource("sensitive_data", ctx)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if result.Decision != EffectAllow {
		t.Error("Expected allow during business hours")
	}

	// Test outside business hours
	ctx.Time = allowedEnd.Add(1 * time.Hour)

	result, err = engine.EvaluateForResource("sensitive_data", ctx)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if result.Decision != EffectDeny {
		t.Error("Expected deny outside business hours")
	}
}
