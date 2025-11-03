package policy

import (
	"log/slog"
	"os"
	"testing"

	"github.com/kousha/gometa/modules/parser"
)

func createTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError, // Only show errors in tests
	}))
}

func TestPolicyParser_New(t *testing.T) {
	logger := createTestLogger()
	p := NewPolicyParser(logger)

	if p == nil {
		t.Fatal("expected non-nil parser")
	}
}

func TestPolicyParser_ParsePolicies_Nil(t *testing.T) {
	logger := createTestLogger()
	p := NewPolicyParser(logger)

	policies, err := p.ParsePolicies(nil)
	if err != nil {
		t.Fatalf("ParsePolicies failed: %v", err)
	}

	if len(policies) != 0 {
		t.Errorf("expected 0 policies, got %d", len(policies))
	}
}

func TestPolicyParser_ParsePolicies_EmptyList(t *testing.T) {
	logger := createTestLogger()
	p := NewPolicyParser(logger)

	policies, err := p.ParsePolicies([]*parser.EnrichedStruct{})
	if err != nil {
		t.Fatalf("ParsePolicies failed: %v", err)
	}

	if len(policies) != 0 {
		t.Errorf("expected 0 policies, got %d", len(policies))
	}
}

func TestPolicyParser_ParsePolicies_NoAnnotations(t *testing.T) {
	logger := createTestLogger()
	p := NewPolicyParser(logger)

	structs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name:   "User",
				Fields: []*parser.FieldDefinition{},
			},
		},
	}

	policies, err := p.ParsePolicies(structs)
	if err != nil {
		t.Fatalf("ParsePolicies failed: %v", err)
	}

	// Should skip structs without policy annotations
	if len(policies) != 0 {
		t.Errorf("expected 0 policies for struct without annotations, got %d", len(policies))
	}
}

func TestPolicyParser_ParsePolicies_WithFieldTags(t *testing.T) {
	logger := createTestLogger()
	p := NewPolicyParser(logger)

	structs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name: "User",
				Fields: []*parser.FieldDefinition{
					{
						Name: "Email",
						Type: "string",
						Tags: map[string]string{
							"policy": "roles=admin,user;actions=read,write",
						},
					},
				},
			},
		},
	}

	policies, err := p.ParsePolicies(structs)
	if err != nil {
		t.Fatalf("ParsePolicies failed: %v", err)
	}

	if len(policies) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(policies))
	}

	policy := policies[0]

	if policy.Name != "User" {
		t.Errorf("expected policy name User, got %s", policy.Name)
	}

	if len(policy.Roles) < 2 {
		t.Errorf("expected at least 2 roles, got %d", len(policy.Roles))
	}

	// Check roles are created
	hasAdmin := false
	hasUser := false
	for _, role := range policy.Roles {
		if role.Name == "admin" {
			hasAdmin = true
		}
		if role.Name == "user" {
			hasUser = true
		}
	}

	if !hasAdmin {
		t.Error("expected admin role to be created")
	}

	if !hasUser {
		t.Error("expected user role to be created")
	}

	// Should have field permissions + default CRUD
	if len(policy.Permissions) == 0 {
		t.Error("expected permissions to be generated")
	}

	// Should have default rules
	if len(policy.Rules) == 0 {
		t.Error("expected default rules to be generated")
	}
}

func TestPolicyParser_ParsePolicies_WithStructAnnotations(t *testing.T) {
	logger := createTestLogger()
	p := NewPolicyParser(logger)

	structs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name: "Article",
				Fields: []*parser.FieldDefinition{
					{
						Name: "Title",
						Type: "string",
						Tags: map[string]string{
							"policy": "actions=read",
						},
					},
				},
				Annotations: &parser.AnnotationSet{
					Policy: []*parser.Annotation{
						{
							Name:  "policy",
							Value: "scope=tenant roles=editor",
							Properties: map[string]string{
								"scope": "tenant",
								"roles": "editor",
							},
						},
					},
				},
			},
		},
	}

	policies, err := p.ParsePolicies(structs)
	if err != nil {
		t.Fatalf("ParsePolicies failed: %v", err)
	}

	if len(policies) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(policies))
	}

	policy := policies[0]

	if policy.Scope != ScopeTenant {
		t.Errorf("expected scope tenant, got %s", policy.Scope)
	}

	hasEditor := false
	for _, role := range policy.Roles {
		if role.Name == "editor" {
			hasEditor = true
		}
	}

	if !hasEditor {
		t.Error("expected editor role from struct annotation")
	}
}

func TestPolicyParser_ParsePolicies_SensitiveFields(t *testing.T) {
	logger := createTestLogger()
	p := NewPolicyParser(logger)

	structs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name: "User",
				Fields: []*parser.FieldDefinition{
					{
						Name: "Password",
						Type: "string",
						Tags: map[string]string{
							"policy": "sensitive=true;roles=admin;actions=write",
						},
					},
				},
			},
		},
	}

	policies, err := p.ParsePolicies(structs)
	if err != nil {
		t.Fatalf("ParsePolicies failed: %v", err)
	}

	policy := policies[0]

	// Check sensitive annotation is recorded
	if policy.Annotations["field.Password.sensitive"] != "true" {
		t.Error("expected Password field to be marked as sensitive")
	}
}

func TestPolicyParser_GetRolePriority(t *testing.T) {
	logger := createTestLogger()
	p := NewPolicyParser(logger)

	tests := []struct {
		role     string
		priority int
	}{
		{"admin", 100},
		{"moderator", 50},
		{"editor", 40},
		{"user", 10},
		{"guest", 1},
		{"unknown", 10}, // default
	}

	for _, tt := range tests {
		t.Run(tt.role, func(t *testing.T) {
			priority := p.getRolePriority(tt.role)
			if priority != tt.priority {
				t.Errorf("expected priority %d for role %s, got %d", tt.priority, tt.role, priority)
			}
		})
	}
}
