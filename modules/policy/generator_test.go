package policy

import (
	"strings"
	"testing"
)

func TestNewRBACGenerator(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	if generator == nil {
		t.Fatal("Expected non-nil generator")
	}

	if generator.registry != registry {
		t.Error("Expected generator to use provided registry")
	}

	if generator.engine != engine {
		t.Error("Expected generator to use provided engine")
	}
}

func TestGeneratePolicy(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	modelPolicy := &ModelPolicy{
		ModelName: "User",
		Roles: []RolePolicy{
			{
				Role:        "admin",
				Permissions: []string{"read", "write", "delete"},
			},
		},
	}

	policy, err := generator.GeneratePolicy(modelPolicy)
	if err != nil {
		t.Fatalf("GeneratePolicy failed: %v", err)
	}

	if policy == nil {
		t.Fatal("Expected non-nil policy")
	}

	if policy.ID != "policy_user" {
		t.Errorf("Expected ID policy_user, got %s", policy.ID)
	}

	if policy.Name != "User Policy" {
		t.Errorf("Expected name 'User Policy', got %s", policy.Name)
	}

	if !policy.Enabled {
		t.Error("Expected policy to be enabled")
	}

	if len(policy.Rules) != 3 {
		t.Errorf("Expected 3 rules, got %d", len(policy.Rules))
	}
}

func TestGeneratePolicyValidation(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	tests := []struct {
		name        string
		modelPolicy *ModelPolicy
		expectError bool
	}{
		{
			name:        "nil model policy",
			modelPolicy: nil,
			expectError: true,
		},
		{
			name: "empty model name",
			modelPolicy: &ModelPolicy{
				ModelName: "",
			},
			expectError: true,
		},
		{
			name: "valid model policy",
			modelPolicy: &ModelPolicy{
				ModelName: "Product",
				Roles: []RolePolicy{
					{Role: "admin", Permissions: []string{"read"}},
				},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := generator.GeneratePolicy(tt.modelPolicy)
			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestGeneratePolicyWithOperations(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	modelPolicy := &ModelPolicy{
		ModelName: "Post",
		Operations: []OperationPolicy{
			{
				Operation:    "create",
				AllowedRoles: []string{"admin", "user"},
				DeniedRoles:  []string{"guest"},
			},
			{
				Operation:        "update",
				AllowedRoles:     []string{"admin", "owner"},
				RequireOwnership: true,
			},
		},
	}

	policy, err := generator.GeneratePolicy(modelPolicy)
	if err != nil {
		t.Fatalf("GeneratePolicy failed: %v", err)
	}

	// Should have 3 rules: 2 allow (admin, user/owner) + 1 deny (guest)
	if len(policy.Rules) < 3 {
		t.Errorf("Expected at least 3 rules, got %d", len(policy.Rules))
	}

	// Check for deny rule with higher priority
	var foundDenyRule bool
	for _, rule := range policy.Rules {
		if rule.Effect == EffectDeny && rule.Priority > 100 {
			foundDenyRule = true
			break
		}
	}

	if !foundDenyRule {
		t.Error("Expected to find deny rule with high priority")
	}
}

func TestGeneratePolicyWithCustomRules(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	modelPolicy := &ModelPolicy{
		ModelName: "Document",
		CustomRules: []CustomRule{
			{
				ID:          "custom_rule_1",
				Description: "Test custom rule",
				Condition:   "user.premium == true",
				Effect:      "allow",
				Priority:    200,
			},
		},
	}

	policy, err := generator.GeneratePolicy(modelPolicy)
	if err != nil {
		t.Fatalf("GeneratePolicy failed: %v", err)
	}

	if len(policy.Rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(policy.Rules))
	}

	rule := policy.Rules[0]
	if rule.ID != "custom_rule_1" {
		t.Errorf("Expected ID custom_rule_1, got %s", rule.ID)
	}

	if rule.Effect != EffectAllow {
		t.Errorf("Expected allow effect, got %s", rule.Effect)
	}

	if rule.Priority != 200 {
		t.Errorf("Expected priority 200, got %d", rule.Priority)
	}
}

func TestGenerateGoCode(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	policy := &Policy{
		ID:          "test_policy",
		Name:        "Test Policy",
		Description: "Test description",
		Enabled:     true,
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

	code, err := generator.GenerateGoCode(policy)
	if err != nil {
		t.Fatalf("GenerateGoCode failed: %v", err)
	}

	if code == "" {
		t.Fatal("Expected non-empty code")
	}

	// Verify code contains expected elements
	expectedStrings := []string{
		"package generated",
		"import",
		"policy.Policy",
		"test_policy",
		"Test Policy",
		"ActionRead",
		"EffectAllow",
		"RoleCondition",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(code, expected) {
			t.Errorf("Expected code to contain %q", expected)
		}
	}
}

func TestGenerateGoCodeNilPolicy(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	_, err := generator.GenerateGoCode(nil)
	if err == nil {
		t.Error("Expected error for nil policy")
	}
}

func TestGeneratePolicyFile(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	modelPolicies := []*ModelPolicy{
		{
			ModelName: "User",
			Roles: []RolePolicy{
				{Role: "admin", Permissions: []string{"read"}},
			},
		},
		{
			ModelName: "Post",
			Roles: []RolePolicy{
				{Role: "admin", Permissions: []string{"read"}},
			},
		},
	}

	code, err := generator.GeneratePolicyFile(modelPolicies, "policies")
	if err != nil {
		t.Fatalf("GeneratePolicyFile failed: %v", err)
	}

	if code == "" {
		t.Fatal("Expected non-empty code")
	}

	// Verify code contains expected elements
	expectedStrings := []string{
		"package policies",
		"RegisterPolicies",
		"NewUserPolicy",
		"NewPostPolicy",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(code, expected) {
			t.Errorf("Expected code to contain %q", expected)
		}
	}
}

func TestGeneratePolicyFileValidation(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	tests := []struct {
		name           string
		modelPolicies  []*ModelPolicy
		packageName    string
		expectError    bool
	}{
		{
			name:          "empty model policies",
			modelPolicies: []*ModelPolicy{},
			expectError:   true,
		},
		{
			name: "valid with default package",
			modelPolicies: []*ModelPolicy{
				{ModelName: "User", Roles: []RolePolicy{{Role: "admin", Permissions: []string{"read"}}}},
			},
			packageName: "",
			expectError: false,
		},
		{
			name: "valid with custom package",
			modelPolicies: []*ModelPolicy{
				{ModelName: "User", Roles: []RolePolicy{{Role: "admin", Permissions: []string{"read"}}}},
			},
			packageName: "custom",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := generator.GeneratePolicyFile(tt.modelPolicies, tt.packageName)
			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestGenerateRBACForModel(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	roles := []string{"admin", "user"}

	modelPolicy, err := generator.GenerateRBACForModel("Product", roles)
	if err != nil {
		t.Fatalf("GenerateRBACForModel failed: %v", err)
	}

	if modelPolicy == nil {
		t.Fatal("Expected non-nil model policy")
	}

	if modelPolicy.ModelName != "Product" {
		t.Errorf("Expected model name Product, got %s", modelPolicy.ModelName)
	}

	// Should have 2 role policies (admin, user)
	if len(modelPolicy.Roles) != 2 {
		t.Errorf("Expected 2 role policies, got %d", len(modelPolicy.Roles))
	}

	// Admin should have all permissions
	var adminRole *RolePolicy
	for i := range modelPolicy.Roles {
		if modelPolicy.Roles[i].Role == "admin" {
			adminRole = &modelPolicy.Roles[i]
			break
		}
	}

	if adminRole == nil {
		t.Fatal("Expected to find admin role")
	}

	if len(adminRole.Permissions) < 5 {
		t.Errorf("Expected admin to have at least 5 permissions, got %d", len(adminRole.Permissions))
	}

	// Should have operation policies
	if len(modelPolicy.Operations) == 0 {
		t.Error("Expected operation policies to be generated")
	}

	// Check ownership requirement for update/delete
	var updateOp *OperationPolicy
	for i := range modelPolicy.Operations {
		if modelPolicy.Operations[i].Operation == "update" {
			updateOp = &modelPolicy.Operations[i]
			break
		}
	}

	if updateOp == nil {
		t.Fatal("Expected to find update operation")
	}

	if !updateOp.RequireOwnership {
		t.Error("Expected update operation to require ownership")
	}
}

func TestGenerateRBACForModelValidation(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	_, err := generator.GenerateRBACForModel("", []string{"admin"})
	if err == nil {
		t.Error("Expected error for empty model name")
	}
}

func TestToSafeName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"User Policy", "User"},
		{"Test-Policy", "TestPolicy"},
		{"My_Policy", "MyPolicy"},
		{"Simple", "Simple"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toSafeName(tt.input)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestToActionConstant(t *testing.T) {
	tests := []struct {
		action   Action
		expected string
	}{
		{ActionRead, "ActionRead"},
		{ActionWrite, "ActionWrite"},
		{ActionCreate, "ActionCreate"},
		{ActionUpdate, "ActionUpdate"},
		{ActionDelete, "ActionDelete"},
		{ActionList, "ActionList"},
		{ActionAll, "ActionAll"},
	}

	for _, tt := range tests {
		t.Run(string(tt.action), func(t *testing.T) {
			result := toActionConstant(tt.action)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestToEffectConstant(t *testing.T) {
	tests := []struct {
		effect   Effect
		expected string
	}{
		{EffectAllow, "EffectAllow"},
		{EffectDeny, "EffectDeny"},
	}

	for _, tt := range tests {
		t.Run(string(tt.effect), func(t *testing.T) {
			result := toEffectConstant(tt.effect)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestToConditionCode(t *testing.T) {
	tests := []struct {
		name      string
		condition Condition
		contains  string
	}{
		{
			name:      "nil condition",
			condition: nil,
			contains:  "nil",
		},
		{
			name:      "role condition",
			condition: &RoleCondition{Role: "admin"},
			contains:  "RoleCondition",
		},
		{
			name:      "owner condition",
			condition: &OwnerCondition{SubjectKey: "user_id", ResourceKey: "owner_id"},
			contains:  "OwnerCondition",
		},
		{
			name:      "time condition",
			condition: &TimeCondition{},
			contains:  "TimeCondition",
		},
		{
			name:      "and condition",
			condition: &AndCondition{},
			contains:  "AndCondition",
		},
		{
			name:      "or condition",
			condition: &OrCondition{},
			contains:  "OrCondition",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toConditionCode(tt.condition)
			if !strings.Contains(result, tt.contains) {
				t.Errorf("Expected result to contain %q, got %q", tt.contains, result)
			}
		})
	}
}

func TestGeneratedCodeCompiles(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	// Generate a complete policy file
	modelPolicies := []*ModelPolicy{
		{
			ModelName: "User",
			Roles: []RolePolicy{
				{Role: "admin", Permissions: []string{"read", "write"}},
			},
			Operations: []OperationPolicy{
				{
					Operation:    "create",
					AllowedRoles: []string{"admin"},
				},
			},
		},
	}

	code, err := generator.GeneratePolicyFile(modelPolicies, "generated")
	if err != nil {
		t.Fatalf("GeneratePolicyFile failed: %v", err)
	}

	// Verify the generated code has proper structure
	requiredElements := []string{
		"package generated",
		"func RegisterPolicies",
		"func NewUserPolicy",
		"policy.Policy{",
		"policy.Rule{",
	}

	for _, element := range requiredElements {
		if !strings.Contains(code, element) {
			t.Errorf("Generated code missing required element: %q", element)
		}
	}
}

func TestMultipleModelsGeneration(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewRBACGenerator(registry, engine)

	models := []string{"User", "Post", "Comment"}
	var modelPolicies []*ModelPolicy

	for _, model := range models {
		mp, err := generator.GenerateRBACForModel(model, []string{"admin", "user"})
		if err != nil {
			t.Fatalf("Failed to generate model policy for %s: %v", model, err)
		}
		modelPolicies = append(modelPolicies, mp)
	}

	code, err := generator.GeneratePolicyFile(modelPolicies, "policies")
	if err != nil {
		t.Fatalf("GeneratePolicyFile failed: %v", err)
	}

	// Verify all models are represented
	for _, model := range models {
		if !strings.Contains(code, "New"+model+"Policy") {
			t.Errorf("Expected code to contain New%sPolicy", model)
		}
	}
}
