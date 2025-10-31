package policy

import (
	"testing"
	"time"

	"github.com/kousha/gometa/core"
)

func TestNewPolicyModule(t *testing.T) {
	module := New()
	if module == nil {
		t.Fatal("Expected non-nil module")
	}

	if module.Name() != "policy" {
		t.Errorf("Expected name 'policy', got %s", module.Name())
	}

	if module.Priority() != core.PriorityHigh {
		t.Errorf("Expected priority PriorityHigh, got %v", module.Priority())
	}

	deps := module.DependsOn()
	if len(deps) != 1 || deps[0] != "parser" {
		t.Errorf("Expected dependency on parser, got %v", deps)
	}
}

func TestPolicyModuleLifecycle(t *testing.T) {
	cfg := core.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Test Init
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify registry created
	_, ok := ctx.Get("policy.registry")
	if !ok {
		t.Error("Expected policy.registry in context")
	}

	// Verify engine created
	_, ok = ctx.Get("policy.engine")
	if !ok {
		t.Error("Expected policy.engine in context")
	}

	// Test Process
	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify ready flag
	ready, ok := ctx.Get("policy.engine.ready")
	if !ok || ready != true {
		t.Error("Expected policy.engine.ready to be true")
	}

	// Test Shutdown
	if err := module.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

func TestNewPolicyRegistry(t *testing.T) {
	registry := NewPolicyRegistry()
	if registry == nil {
		t.Fatal("Expected non-nil registry")
	}

	if registry.Count() != 0 {
		t.Errorf("Expected count 0, got %d", registry.Count())
	}
}

func TestPolicyRegistryRegister(t *testing.T) {
	registry := NewPolicyRegistry()

	policy := &Policy{
		ID:      "policy1",
		Name:    "Test Policy",
		Enabled: true,
		Rules: []Rule{
			{
				ID:       "rule1",
				Resource: "user",
				Action:   ActionRead,
				Effect:   EffectAllow,
			},
		},
	}

	if err := registry.Register(policy); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if registry.Count() != 1 {
		t.Errorf("Expected count 1, got %d", registry.Count())
	}

	// Test duplicate registration
	err := registry.Register(policy)
	if err == nil {
		t.Error("Expected error for duplicate registration")
	}
}

func TestPolicyRegistryRegisterValidation(t *testing.T) {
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
			},
			expectError: true,
		},
		{
			name: "empty name",
			policy: &Policy{
				ID:   "policy1",
				Name: "",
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
			registry := NewPolicyRegistry()
			err := registry.Register(tt.policy)
			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestPolicyRegistryGet(t *testing.T) {
	registry := NewPolicyRegistry()

	policy := &Policy{
		ID:   "policy1",
		Name: "Test Policy",
		Rules: []Rule{
			{ID: "rule1", Resource: "user", Action: ActionRead, Effect: EffectAllow},
		},
	}

	registry.Register(policy)

	// Test existing policy
	retrieved, ok := registry.Get("policy1")
	if !ok {
		t.Fatal("Expected to find policy1")
	}

	if retrieved.ID != "policy1" {
		t.Errorf("Expected ID policy1, got %s", retrieved.ID)
	}

	// Test non-existent policy
	_, ok = registry.Get("nonexistent")
	if ok {
		t.Error("Expected not to find nonexistent policy")
	}
}

func TestPolicyRegistryGetAll(t *testing.T) {
	registry := NewPolicyRegistry()

	policy1 := &Policy{
		ID:   "policy1",
		Name: "Test Policy 1",
		Rules: []Rule{
			{ID: "rule1", Resource: "user", Action: ActionRead, Effect: EffectAllow},
		},
	}

	policy2 := &Policy{
		ID:   "policy2",
		Name: "Test Policy 2",
		Rules: []Rule{
			{ID: "rule2", Resource: "post", Action: ActionWrite, Effect: EffectDeny},
		},
	}

	registry.Register(policy1)
	registry.Register(policy2)

	policies := registry.GetAll()
	if len(policies) != 2 {
		t.Errorf("Expected 2 policies, got %d", len(policies))
	}
}

func TestPolicyRegistryGetByResource(t *testing.T) {
	registry := NewPolicyRegistry()

	userPolicy := &Policy{
		ID:   "user_policy",
		Name: "User Policy",
		Rules: []Rule{
			{ID: "rule1", Resource: "user", Action: ActionRead, Effect: EffectAllow},
		},
	}

	postPolicy := &Policy{
		ID:   "post_policy",
		Name: "Post Policy",
		Rules: []Rule{
			{ID: "rule2", Resource: "post", Action: ActionWrite, Effect: EffectDeny},
		},
	}

	wildcardPolicy := &Policy{
		ID:   "wildcard_policy",
		Name: "Wildcard Policy",
		Rules: []Rule{
			{ID: "rule3", Resource: "*", Action: ActionAll, Effect: EffectAllow},
		},
	}

	registry.Register(userPolicy)
	registry.Register(postPolicy)
	registry.Register(wildcardPolicy)

	// Test user resource
	userPolicies := registry.GetByResource("user")
	if len(userPolicies) != 2 { // user_policy + wildcard_policy
		t.Errorf("Expected 2 policies for user, got %d", len(userPolicies))
	}

	// Test post resource
	postPolicies := registry.GetByResource("post")
	if len(postPolicies) != 2 { // post_policy + wildcard_policy
		t.Errorf("Expected 2 policies for post, got %d", len(postPolicies))
	}
}

func TestPolicyRegistryClear(t *testing.T) {
	registry := NewPolicyRegistry()

	policy := &Policy{
		ID:   "policy1",
		Name: "Test Policy",
		Rules: []Rule{
			{ID: "rule1", Resource: "user", Action: ActionRead, Effect: EffectAllow},
		},
	}

	registry.Register(policy)
	if registry.Count() != 1 {
		t.Error("Expected count 1 after registration")
	}

	registry.Clear()
	if registry.Count() != 0 {
		t.Error("Expected count 0 after clear")
	}
}

func TestRoleCondition(t *testing.T) {
	condition := &RoleCondition{Role: "admin"}

	tests := []struct {
		name     string
		context  *EvaluationContext
		expected bool
	}{
		{
			name: "has role",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles": []string{"admin", "user"},
				},
			},
			expected: true,
		},
		{
			name: "missing role",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles": []string{"user"},
				},
			},
			expected: false,
		},
		{
			name: "no roles",
			context: &EvaluationContext{
				Subject: map[string]interface{}{},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := condition.Evaluate(tt.context)
			if err != nil {
				t.Fatalf("Evaluate failed: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestOwnerCondition(t *testing.T) {
	condition := &OwnerCondition{
		SubjectKey:  "user_id",
		ResourceKey: "owner_id",
	}

	tests := []struct {
		name     string
		context  *EvaluationContext
		expected bool
	}{
		{
			name: "is owner",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "123",
				},
			},
			expected: true,
		},
		{
			name: "not owner",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "456",
				},
			},
			expected: false,
		},
		{
			name: "missing subject key",
			context: &EvaluationContext{
				Subject: map[string]interface{}{},
				Resource: map[string]interface{}{
					"owner_id": "123",
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := condition.Evaluate(tt.context)
			if err != nil {
				t.Fatalf("Evaluate failed: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestTimeCondition(t *testing.T) {
	now := time.Now()
	before := now.Add(-1 * time.Hour)
	after := now.Add(1 * time.Hour)

	tests := []struct {
		name      string
		condition *TimeCondition
		context   *EvaluationContext
		expected  bool
	}{
		{
			name: "within range",
			condition: &TimeCondition{
				After:  before,
				Before: after,
			},
			context: &EvaluationContext{
				Time: now,
			},
			expected: true,
		},
		{
			name: "before allowed time",
			condition: &TimeCondition{
				After: after,
			},
			context: &EvaluationContext{
				Time: now,
			},
			expected: false,
		},
		{
			name: "after allowed time",
			condition: &TimeCondition{
				Before: before,
			},
			context: &EvaluationContext{
				Time: now,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.condition.Evaluate(tt.context)
			if err != nil {
				t.Fatalf("Evaluate failed: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestAndCondition(t *testing.T) {
	condition := &AndCondition{
		Conditions: []Condition{
			&RoleCondition{Role: "admin"},
			&OwnerCondition{SubjectKey: "user_id", ResourceKey: "owner_id"},
		},
	}

	tests := []struct {
		name     string
		context  *EvaluationContext
		expected bool
	}{
		{
			name: "both conditions true",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles":   []string{"admin"},
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "123",
				},
			},
			expected: true,
		},
		{
			name: "first condition false",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles":   []string{"user"},
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "123",
				},
			},
			expected: false,
		},
		{
			name: "second condition false",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles":   []string{"admin"},
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "456",
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := condition.Evaluate(tt.context)
			if err != nil {
				t.Fatalf("Evaluate failed: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestOrCondition(t *testing.T) {
	condition := &OrCondition{
		Conditions: []Condition{
			&RoleCondition{Role: "admin"},
			&OwnerCondition{SubjectKey: "user_id", ResourceKey: "owner_id"},
		},
	}

	tests := []struct {
		name     string
		context  *EvaluationContext
		expected bool
	}{
		{
			name: "both conditions true",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles":   []string{"admin"},
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "123",
				},
			},
			expected: true,
		},
		{
			name: "first condition true",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles":   []string{"admin"},
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "456",
				},
			},
			expected: true,
		},
		{
			name: "second condition true",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles":   []string{"user"},
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "123",
				},
			},
			expected: true,
		},
		{
			name: "both conditions false",
			context: &EvaluationContext{
				Subject: map[string]interface{}{
					"roles":   []string{"user"},
					"user_id": "123",
				},
				Resource: map[string]interface{}{
					"owner_id": "456",
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := condition.Evaluate(tt.context)
			if err != nil {
				t.Fatalf("Evaluate failed: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}
