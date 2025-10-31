package policy

import (
	"fmt"
	"strings"
	"text/template"
	"time"
)

// RBACGenerator generates RBAC policy code from model definitions
type RBACGenerator struct {
	registry *PolicyRegistry
	engine   *PolicyEngine
}

// NewRBACGenerator creates a new RBAC generator
func NewRBACGenerator(registry *PolicyRegistry, engine *PolicyEngine) *RBACGenerator {
	return &RBACGenerator{
		registry: registry,
		engine:   engine,
	}
}

// ModelPolicy represents policy configuration for a model
type ModelPolicy struct {
	ModelName   string
	Roles       []RolePolicy
	Operations  []OperationPolicy
	Fields      []FieldPolicy
	CustomRules []CustomRule
}

// RolePolicy defines role-based access for a model
type RolePolicy struct {
	Role        string
	Permissions []string // read, write, create, update, delete
	Conditions  []string // Optional conditions
}

// OperationPolicy defines operation-specific access control
type OperationPolicy struct {
	Operation string // create, read, update, delete
	AllowedRoles []string
	DeniedRoles  []string
	RequireOwnership bool
	CustomCondition string
}

// FieldPolicy defines field-level access control
type FieldPolicy struct {
	FieldName   string
	ReadRoles   []string
	WriteRoles  []string
	HideFrom    []string
}

// CustomRule represents a custom policy rule
type CustomRule struct {
	ID          string
	Description string
	Condition   string // Go expression
	Effect      string // allow or deny
	Priority    int
}

// GeneratePolicy creates a Policy from ModelPolicy
func (g *RBACGenerator) GeneratePolicy(modelPolicy *ModelPolicy) (*Policy, error) {
	if modelPolicy == nil {
		return nil, fmt.Errorf("model policy cannot be nil")
	}

	if modelPolicy.ModelName == "" {
		return nil, fmt.Errorf("model name cannot be empty")
	}

	policy := &Policy{
		ID:          fmt.Sprintf("policy_%s", strings.ToLower(modelPolicy.ModelName)),
		Name:        fmt.Sprintf("%s Policy", modelPolicy.ModelName),
		Description: fmt.Sprintf("Generated RBAC policy for %s model", modelPolicy.ModelName),
		Rules:       []Rule{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Enabled:     true,
	}

	// Generate rules from role policies
	for _, rolePolicy := range modelPolicy.Roles {
		for _, permission := range rolePolicy.Permissions {
			rule := Rule{
				ID:        fmt.Sprintf("rule_%s_%s_%s", modelPolicy.ModelName, rolePolicy.Role, permission),
				Resource:  strings.ToLower(modelPolicy.ModelName),
				Action:    Action(permission),
				Condition: &RoleCondition{Role: rolePolicy.Role},
				Effect:    EffectAllow,
				Priority:  100,
			}
			policy.Rules = append(policy.Rules, rule)
		}
	}

	// Generate rules from operation policies
	for i, opPolicy := range modelPolicy.Operations {
		// Allow rules for allowed roles
		for _, role := range opPolicy.AllowedRoles {
			var condition Condition
			if opPolicy.RequireOwnership {
				condition = &AndCondition{
					Conditions: []Condition{
						&RoleCondition{Role: role},
						&OwnerCondition{SubjectKey: "user_id", ResourceKey: "owner_id"},
					},
				}
			} else {
				condition = &RoleCondition{Role: role}
			}

			rule := Rule{
				ID:        fmt.Sprintf("rule_%s_op_%s_allow_%d", modelPolicy.ModelName, opPolicy.Operation, i),
				Resource:  strings.ToLower(modelPolicy.ModelName),
				Action:    Action(opPolicy.Operation),
				Condition: condition,
				Effect:    EffectAllow,
				Priority:  90,
			}
			policy.Rules = append(policy.Rules, rule)
		}

		// Deny rules for denied roles
		for _, role := range opPolicy.DeniedRoles {
			rule := Rule{
				ID:        fmt.Sprintf("rule_%s_op_%s_deny_%d", modelPolicy.ModelName, opPolicy.Operation, i),
				Resource:  strings.ToLower(modelPolicy.ModelName),
				Action:    Action(opPolicy.Operation),
				Condition: &RoleCondition{Role: role},
				Effect:    EffectDeny,
				Priority:  110, // Higher priority than allow rules
			}
			policy.Rules = append(policy.Rules, rule)
		}
	}

	// Generate custom rules
	for _, customRule := range modelPolicy.CustomRules {
		var effect Effect
		if strings.ToLower(customRule.Effect) == "allow" {
			effect = EffectAllow
		} else {
			effect = EffectDeny
		}

		rule := Rule{
			ID:        customRule.ID,
			Resource:  strings.ToLower(modelPolicy.ModelName),
			Action:    ActionAll, // Custom rules apply to all actions by default
			Condition: nil,       // Custom condition evaluation not implemented yet
			Effect:    effect,
			Priority:  customRule.Priority,
		}
		policy.Rules = append(policy.Rules, rule)
	}

	return policy, nil
}

type templateData struct {
	ID          string
	Name        string
	SafeName    string
	Description string
	Enabled     bool
	Rules       []templateRule
}

type templateRule struct {
	ID               string
	Resource         string
	Action           string
	ActionConstant   string
	Condition        Condition
	ConditionCode    string
	Effect           string
	EffectConstant   string
	Priority         int
}

type templateFileData struct {
	PackageName string
	Policies    []policyInfo
	PolicyCode  []string
}

type policyInfo struct {
	SafeName string
}

// GenerateGoCode generates Go code for a policy
func (g *RBACGenerator) GenerateGoCode(policy *Policy) (string, error) {
	if policy == nil {
		return "", fmt.Errorf("policy cannot be nil")
	}

	tmpl := `package generated

import (
	"time"
	"github.com/kousha/gometa/modules/policy"
)

// {{ .Name }} - Generated RBAC policy
func New{{ .SafeName }}Policy() *policy.Policy {
	return &policy.Policy{
		ID:          "{{ .ID }}",
		Name:        "{{ .Name }}",
		Description: "{{ .Description }}",
		Enabled:     {{ .Enabled }},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Rules: []policy.Rule{
{{- range .Rules }}
			{
				ID:        "{{ .ID }}",
				Resource:  "{{ .Resource }}",
				Action:    policy.{{ .ActionConstant }},
				Condition: {{ .ConditionCode }},
				Effect:    policy.{{ .EffectConstant }},
				Priority:  {{ .Priority }},
			},
{{- end }}
		},
	}
}
`

	data := templateData{
		ID:          policy.ID,
		Name:        policy.Name,
		SafeName:    toSafeName(policy.Name),
		Description: policy.Description,
		Enabled:     policy.Enabled,
		Rules:       []templateRule{},
	}

	for _, rule := range policy.Rules {
		templateRule := templateRule{
			ID:             rule.ID,
			Resource:       rule.Resource,
			Action:         string(rule.Action),
			ActionConstant: toActionConstant(rule.Action),
			Condition:      rule.Condition,
			ConditionCode:  toConditionCode(rule.Condition),
			Effect:         string(rule.Effect),
			EffectConstant: toEffectConstant(rule.Effect),
			Priority:       rule.Priority,
		}
		data.Rules = append(data.Rules, templateRule)
	}

	t, err := template.New("policy").Parse(tmpl)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// GeneratePolicyFile generates a complete policy file with registration
func (g *RBACGenerator) GeneratePolicyFile(modelPolicies []*ModelPolicy, packageName string) (string, error) {
	if len(modelPolicies) == 0 {
		return "", fmt.Errorf("at least one model policy required")
	}

	if packageName == "" {
		packageName = "generated"
	}

	var policies []*Policy
	for _, mp := range modelPolicies {
		policy, err := g.GeneratePolicy(mp)
		if err != nil {
			return "", fmt.Errorf("failed to generate policy for %s: %w", mp.ModelName, err)
		}
		policies = append(policies, policy)
	}

	tmpl := `package {{ .PackageName }}

import (
	"github.com/kousha/gometa/modules/policy"
)

// RegisterPolicies registers all generated policies
func RegisterPolicies(registry *policy.PolicyRegistry) error {
{{- range .Policies }}
	if err := registry.Register(New{{ .SafeName }}()); err != nil {
		return err
	}
{{- end }}
	return nil
}

{{ range .PolicyCode }}
{{ . }}
{{ end }}
`

	data := templateFileData{
		PackageName: packageName,
		Policies:    []policyInfo{},
		PolicyCode:  []string{},
	}

	for _, policy := range policies {
		data.Policies = append(data.Policies, policyInfo{
			SafeName: toSafeName(policy.Name),
		})

		code, err := g.GenerateGoCode(policy)
		if err != nil {
			return "", fmt.Errorf("failed to generate code for %s: %w", policy.Name, err)
		}
		data.PolicyCode = append(data.PolicyCode, code)
	}

	t, err := template.New("policyfile").Parse(tmpl)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// toSafeName converts a name to a safe Go identifier
func toSafeName(name string) string {
	// Remove "Policy" suffix if present
	name = strings.TrimSuffix(name, " Policy")
	// Remove spaces and special characters
	safe := strings.ReplaceAll(name, " ", "")
	safe = strings.ReplaceAll(safe, "-", "")
	safe = strings.ReplaceAll(safe, "_", "")
	return safe
}

// toActionConstant converts an Action to its constant name
func toActionConstant(action Action) string {
	switch action {
	case ActionRead:
		return "ActionRead"
	case ActionWrite:
		return "ActionWrite"
	case ActionCreate:
		return "ActionCreate"
	case ActionUpdate:
		return "ActionUpdate"
	case ActionDelete:
		return "ActionDelete"
	case ActionList:
		return "ActionList"
	case ActionAll:
		return "ActionAll"
	default:
		return "ActionRead"
	}
}

// toEffectConstant converts an Effect to its constant name
func toEffectConstant(effect Effect) string {
	if effect == EffectAllow {
		return "EffectAllow"
	}
	return "EffectDeny"
}

// toConditionCode generates Go code for a condition
func toConditionCode(condition Condition) string {
	if condition == nil {
		return "nil"
	}

	switch c := condition.(type) {
	case *RoleCondition:
		return fmt.Sprintf("&policy.RoleCondition{Role: %q}", c.Role)
	case *OwnerCondition:
		return fmt.Sprintf("&policy.OwnerCondition{SubjectKey: %q, ResourceKey: %q}", c.SubjectKey, c.ResourceKey)
	case *TimeCondition:
		return "&policy.TimeCondition{}" // Simplified
	case *AndCondition:
		return "&policy.AndCondition{}" // Simplified
	case *OrCondition:
		return "&policy.OrCondition{}" // Simplified
	default:
		return "nil"
	}
}

// GenerateRBACForModel generates RBAC policy for a single model
func (g *RBACGenerator) GenerateRBACForModel(modelName string, roles []string) (*ModelPolicy, error) {
	if modelName == "" {
		return nil, fmt.Errorf("model name cannot be empty")
	}

	modelPolicy := &ModelPolicy{
		ModelName: modelName,
		Roles:     []RolePolicy{},
		Operations: []OperationPolicy{},
	}

	// Generate default role policies
	for _, role := range roles {
		rolePolicy := RolePolicy{
			Role: role,
			Permissions: []string{},
		}

		// Admin gets all permissions
		if role == "admin" {
			rolePolicy.Permissions = []string{"read", "write", "create", "update", "delete", "list"}
		} else if role == "user" {
			// Regular users get read and limited write
			rolePolicy.Permissions = []string{"read", "list"}
		}

		modelPolicy.Roles = append(modelPolicy.Roles, rolePolicy)
	}

	// Generate default operation policies
	operations := []string{"create", "read", "update", "delete", "list"}
	for _, op := range operations {
		opPolicy := OperationPolicy{
			Operation:     op,
			AllowedRoles:  []string{"admin"},
			DeniedRoles:   []string{},
			RequireOwnership: false,
		}

		// For update and delete, require ownership for non-admin users
		if op == "update" || op == "delete" {
			opPolicy.RequireOwnership = true
			opPolicy.AllowedRoles = append(opPolicy.AllowedRoles, "user")
		}

		// Read and list are allowed for users
		if op == "read" || op == "list" {
			opPolicy.AllowedRoles = append(opPolicy.AllowedRoles, "user")
		}

		modelPolicy.Operations = append(modelPolicy.Operations, opPolicy)
	}

	return modelPolicy, nil
}
