package policy

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/kousha/gometa/modules/parser"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// PolicyParser extracts policy definitions from struct annotations
type PolicyParser struct {
	logger *slog.Logger
}

// NewPolicyParser creates a new policy parser
func NewPolicyParser(logger *slog.Logger) *PolicyParser {
	return &PolicyParser{
		logger: logger,
	}
}

// ParsePolicies extracts policies from enriched structs
func (p *PolicyParser) ParsePolicies(structs []*parser.EnrichedStruct) ([]*Policy, error) {
	if structs == nil {
		return []*Policy{}, nil
	}

	policies := make([]*Policy, 0)

	for _, s := range structs {
		policy, err := p.parseStructPolicy(s)
		if err != nil {
			p.logger.Warn("skipping struct with invalid policy", "struct", s.Name, "error", err)
			continue
		}

		if policy != nil {
			policies = append(policies, policy)
		}
	}

	return policies, nil
}

// parseStructPolicy extracts policy from a single struct
func (p *PolicyParser) parseStructPolicy(s *parser.EnrichedStruct) (*Policy, error) {
	// Check if struct has policy annotations
	if !p.hasPolicyAnnotations(s) {
		return nil, nil // No policy annotations, skip
	}

	policy := &Policy{
		Name:        s.Name,
		Resource:    s.Name,
		Description: fmt.Sprintf("Auto-generated policy for %s", s.Name),
		CreatedAt:   time.Now(),
		Roles:       []Role{},
		Permissions: []Permission{},
		Rules:       []Rule{},
		Scope:       ScopeGlobal,
		Annotations: make(map[string]string),
	}

	// Extract struct-level policy annotations
	if s.Annotations != nil && len(s.Annotations.Policy) > 0 {
		for _, ann := range s.Annotations.Policy {
			p.parseStructAnnotation(ann, policy)
		}
	}

	// Extract field-level policies from field tags
	for _, field := range s.Fields {
		if err := p.parseFieldPolicy(field, policy); err != nil {
			p.logger.Warn("failed to parse field policy", "struct", s.Name, "field", field.Name, "error", err)
		}
	}

	// Generate default permissions for CRUD operations
	p.generateDefaultPermissions(policy)

	// Generate default rules
	p.generateDefaultRules(policy)

	return policy, nil
}

// parseStructAnnotation parses struct-level @policy annotations
func (p *PolicyParser) parseStructAnnotation(ann *parser.Annotation, policy *Policy) {
	// Parse properties from annotation
	// Example: @policy: scope=tenant roles=admin,user
	for key, value := range ann.Properties {
		switch key {
		case "scope":
			policy.Scope = PolicyScope(value)
		case "roles":
			roles := strings.Split(value, ",")
			for _, role := range roles {
				p.ensureRole(strings.TrimSpace(role), policy)
			}
		case "description":
			policy.Description = value
		}
	}
}

// parseFieldPolicy extracts policy from a struct field's tags
func (p *PolicyParser) parseFieldPolicy(field *parser.FieldDefinition, policy *Policy) error {
	policyTag, ok := field.Tags["policy"]
	if !ok {
		return nil // No policy tag
	}

	// Parse policy tag: "roles=admin,user;actions=read,write;sensitive=true"
	parts := strings.Split(policyTag, ";")
	for _, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}

		key := strings.TrimSpace(kv[0])
		value := strings.TrimSpace(kv[1])

		switch key {
		case "roles":
			roles := strings.Split(value, ",")
			for _, role := range roles {
				p.ensureRole(strings.TrimSpace(role), policy)
			}
		case "actions":
			actions := strings.Split(value, ",")
			for _, action := range actions {
				p.addFieldPermission(field.Name, Action(strings.TrimSpace(action)), policy)
			}
		case "sensitive":
			if value == "true" {
				policy.Annotations[fmt.Sprintf("field.%s.sensitive", field.Name)] = "true"
			}
		}
	}

	return nil
}

// Helper methods

func (p *PolicyParser) hasPolicyAnnotations(s *parser.EnrichedStruct) bool {
	// Check struct-level annotations
	if s.Annotations != nil && len(s.Annotations.Policy) > 0 {
		return true
	}

	// Check field-level tags
	for _, field := range s.Fields {
		if _, ok := field.Tags["policy"]; ok {
			return true
		}
	}

	return false
}

func (p *PolicyParser) ensureRole(roleName string, policy *Policy) {
	// Check if role already exists
	for _, role := range policy.Roles {
		if role.Name == roleName {
			return
		}
	}

	// Add new role
	policy.Roles = append(policy.Roles, Role{
		Name:        roleName,
		Description: fmt.Sprintf("Auto-generated %s role", roleName),
		Permissions: []string{},
		Priority:    p.getRolePriority(roleName),
	})
}

func (p *PolicyParser) getRolePriority(roleName string) int {
	priorities := map[string]int{
		"admin":     100,
		"moderator": 50,
		"editor":    40,
		"user":      10,
		"guest":     1,
	}

	if priority, ok := priorities[roleName]; ok {
		return priority
	}
	return 10 // default
}

func (p *PolicyParser) addFieldPermission(fieldName string, action Action, policy *Policy) {
	permID := fmt.Sprintf("%s:%s:%s", strings.ToLower(policy.Resource), action, fieldName)

	// Check if permission already exists
	for _, perm := range policy.Permissions {
		if perm.ID == permID {
			return
		}
	}

	policy.Permissions = append(policy.Permissions, Permission{
		ID:          permID,
		Action:      action,
		Resource:    policy.Resource,
		Description: fmt.Sprintf("%s %s on %s.%s", cases.Title(language.English).String(string(action)), policy.Resource, policy.Resource, fieldName),
		Fields:      []string{fieldName},
	})
}

func (p *PolicyParser) generateDefaultPermissions(policy *Policy) {
	// Generate CRUD permissions for the resource
	actions := []Action{ActionCreate, ActionRead, ActionUpdate, ActionDelete}

	for _, action := range actions {
		permID := fmt.Sprintf("%s:%s", strings.ToLower(policy.Resource), action)

		// Skip if permission already exists
		exists := false
		for _, perm := range policy.Permissions {
			if perm.ID == permID {
				exists = true
				break
			}
		}

		if !exists {
			policy.Permissions = append(policy.Permissions, Permission{
				ID:          permID,
				Action:      action,
				Resource:    policy.Resource,
				Description: fmt.Sprintf("%s %s", cases.Title(language.English).String(string(action)), policy.Resource),
				Fields:      []string{},
			})
		}
	}
}

func (p *PolicyParser) generateDefaultRules(policy *Policy) {
	// Only generate default rules if we have roles
	if len(policy.Roles) == 0 {
		p.logger.Debug("no roles defined, skipping default rules", "policy", policy.Name)
		return
	}

	// Check if admin role exists
	hasAdmin := false
	for _, role := range policy.Roles {
		if role.Name == "admin" {
			hasAdmin = true
			break
		}
	}

	// Generate basic rule: admin can do everything
	if hasAdmin {
		adminRule := Rule{
			ID:          fmt.Sprintf("%s:admin:all", strings.ToLower(policy.Resource)),
			Name:        "Admin Full Access",
			Description: "Administrators have full access to all operations",
			Roles:       []string{"admin"},
			Permissions: p.getAllPermissionIDs(policy),
			Conditions:  []Condition{},
			Effect:      EffectAllow,
		}
		policy.Rules = append(policy.Rules, adminRule)
	}

	// Generate basic rule: users can read
	hasUser := false
	for _, role := range policy.Roles {
		if role.Name == "user" {
			hasUser = true
			break
		}
	}

	if hasUser {
		userRule := Rule{
			ID:          fmt.Sprintf("%s:user:read", strings.ToLower(policy.Resource)),
			Name:        "User Read Access",
			Description: "Regular users can read data",
			Roles:       []string{"user"},
			Permissions: []string{fmt.Sprintf("%s:read", strings.ToLower(policy.Resource))},
			Conditions:  []Condition{},
			Effect:      EffectAllow,
		}
		policy.Rules = append(policy.Rules, userRule)
	}
}

func (p *PolicyParser) getAllPermissionIDs(policy *Policy) []string {
	ids := make([]string, len(policy.Permissions))
	for i, perm := range policy.Permissions {
		ids[i] = perm.ID
	}
	return ids
}
