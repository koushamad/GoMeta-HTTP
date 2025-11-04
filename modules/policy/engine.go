package policy

import (
	"fmt"
	"log/slog"
)

// PolicyEngine evaluates policy requests against stored policies
type PolicyEngine struct {
	store  *PolicyStore
	logger *slog.Logger
}

// NewPolicyEngine creates a new policy engine
func NewPolicyEngine(store *PolicyStore, logger *slog.Logger) *PolicyEngine {
	return &PolicyEngine{
		store:  store,
		logger: logger,
	}
}

// Evaluate evaluates a policy request and returns the evaluation result
func (e *PolicyEngine) Evaluate(req *PolicyRequest) (*PolicyEvaluation, error) {
	if req == nil {
		return nil, fmt.Errorf("policy request cannot be nil")
	}

	if req.Resource == "" {
		return nil, fmt.Errorf("resource cannot be empty")
	}

	if req.UserID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	e.logger.Debug("evaluating policy request",
		"user", req.UserID,
		"resource", req.Resource,
		"action", req.Action,
		"roles", req.Roles)

	// Get policies for the resource
	policies, err := e.store.GetPoliciesByResource(req.Resource)
	if err != nil {
		e.logger.Error("failed to get policies", "resource", req.Resource, "error", err)
		return nil, fmt.Errorf("failed to get policies for resource %s: %w", req.Resource, err)
	}

	if len(policies) == 0 {
		// No policies found - default deny
		e.logger.Debug("no policies found for resource, defaulting to deny", "resource", req.Resource)
		return &PolicyEvaluation{
			Allowed:     false,
			Matched:     []string{},
			Permissions: []string{},
			Reason:      fmt.Sprintf("no policies defined for resource '%s'", req.Resource),
			Metadata:    map[string]string{"default": "deny"},
		}, nil
	}

	// Evaluate all policies
	matched := make([]string, 0)
	permissions := make([]string, 0)
	allowed := false
	reason := "default deny"

	for _, policy := range policies {
		// Check each rule in the policy
		for _, rule := range policy.Rules {
			// Check if user has any of the required roles
			if !e.hasAnyRole(req.Roles, rule.Roles) {
				continue
			}

			// Check if the rule applies to this action
			if !e.actionMatches(req.Action, rule) {
				continue
			}

			// Evaluate conditions
			if !e.evaluateConditions(req, rule.Conditions) {
				continue
			}

			// Rule matched
			matched = append(matched, rule.ID)

			// Apply effect
			if rule.Effect == EffectAllow {
				allowed = true
				reason = fmt.Sprintf("rule '%s' allows action", rule.Name)
				// Add permissions from this rule
				permissions = append(permissions, rule.Permissions...)
			} else if rule.Effect == EffectDeny {
				// Explicit deny overrides allow
				allowed = false
				reason = fmt.Sprintf("rule '%s' denies action", rule.Name)
				// Stop evaluation on explicit deny
				break
			}
		}

		// If we hit an explicit deny, stop evaluating other policies
		if !allowed && len(matched) > 0 {
			break
		}
	}

	result := &PolicyEvaluation{
		Allowed:     allowed,
		Matched:     matched,
		Permissions: permissions,
		Reason:      reason,
		Metadata: map[string]string{
			"policy_count":  fmt.Sprintf("%d", len(policies)),
			"rules_matched": fmt.Sprintf("%d", len(matched)),
		},
	}

	e.logger.Debug("policy evaluation complete",
		"allowed", allowed,
		"matched_rules", len(matched),
		"permissions", len(permissions))

	return result, nil
}

// hasAnyRole checks if user has any of the required roles
func (e *PolicyEngine) hasAnyRole(userRoles []string, requiredRoles []string) bool {
	if len(requiredRoles) == 0 {
		return true // No role requirement
	}

	for _, userRole := range userRoles {
		for _, reqRole := range requiredRoles {
			if userRole == reqRole {
				return true
			}
		}
	}

	return false
}

// actionMatches checks if the requested action matches the rule
func (e *PolicyEngine) actionMatches(requestedAction Action, rule Rule) bool {
	// Get permissions for this rule
	if len(rule.Permissions) == 0 {
		return false
	}

	// Check if any permission matches the action
	for _, permID := range rule.Permissions {
		// Permission ID format: "resource:action" (e.g., "user:read")
		// Check if the permission matches the requested action
		if e.permissionMatchesAction(permID, requestedAction) {
			return true
		}
	}

	return false
}

// permissionMatchesAction checks if a permission ID matches an action
func (e *PolicyEngine) permissionMatchesAction(permissionID string, action Action) bool {
	// Simple matching: permission ID should contain the action
	// e.g., "user:read" matches ActionRead
	// TODO: Implement more sophisticated matching logic
	return permissionID != "" // Placeholder implementation
}

// evaluateConditions evaluates all conditions for a rule
func (e *PolicyEngine) evaluateConditions(req *PolicyRequest, conditions []Condition) bool {
	if len(conditions) == 0 {
		return true // No conditions means always true
	}

	for _, condition := range conditions {
		if !e.evaluateCondition(req, condition) {
			return false // All conditions must be true
		}
	}

	return true
}

// evaluateCondition evaluates a single condition
func (e *PolicyEngine) evaluateCondition(req *PolicyRequest, condition Condition) bool {
	// Get the field value from request context
	fieldValue, ok := req.Context[condition.Field]
	if !ok {
		e.logger.Debug("condition field not found in context", "field", condition.Field)
		return false
	}

	// Evaluate based on operator
	switch condition.Operator {
	case OperatorEqual:
		return e.evaluateEqual(fieldValue, condition.Value)
	case OperatorNotEqual:
		return !e.evaluateEqual(fieldValue, condition.Value)
	case OperatorGreaterThan:
		return e.evaluateGreaterThan(fieldValue, condition.Value)
	case OperatorLessThan:
		return e.evaluateLessThan(fieldValue, condition.Value)
	case OperatorIn:
		return e.evaluateIn(fieldValue, condition.Value)
	case OperatorNotIn:
		return !e.evaluateIn(fieldValue, condition.Value)
	case OperatorContains:
		return e.evaluateContains(fieldValue, condition.Value)
	case OperatorStartsWith:
		return e.evaluateStartsWith(fieldValue, condition.Value)
	case OperatorEndsWith:
		return e.evaluateEndsWith(fieldValue, condition.Value)
	default:
		e.logger.Warn("unknown operator", "operator", condition.Operator)
		return false
	}
}

// Operator evaluation helpers
func (e *PolicyEngine) evaluateEqual(a, b interface{}) bool {
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

func (e *PolicyEngine) evaluateGreaterThan(a, b interface{}) bool {
	// Simplified comparison - would need proper type handling in production
	return fmt.Sprintf("%v", a) > fmt.Sprintf("%v", b)
}

func (e *PolicyEngine) evaluateLessThan(a, b interface{}) bool {
	// Simplified comparison - would need proper type handling in production
	return fmt.Sprintf("%v", a) < fmt.Sprintf("%v", b)
}

func (e *PolicyEngine) evaluateIn(value interface{}, list interface{}) bool {
	// Simplified - would need proper slice handling in production
	listStr := fmt.Sprintf("%v", list)
	valueStr := fmt.Sprintf("%v", value)
	return contains(listStr, valueStr)
}

func (e *PolicyEngine) evaluateContains(haystack, needle interface{}) bool {
	haystackStr := fmt.Sprintf("%v", haystack)
	needleStr := fmt.Sprintf("%v", needle)
	return contains(haystackStr, needleStr)
}

func (e *PolicyEngine) evaluateStartsWith(str, prefix interface{}) bool {
	strVal := fmt.Sprintf("%v", str)
	prefixVal := fmt.Sprintf("%v", prefix)
	return len(strVal) >= len(prefixVal) && strVal[:len(prefixVal)] == prefixVal
}

func (e *PolicyEngine) evaluateEndsWith(str, suffix interface{}) bool {
	strVal := fmt.Sprintf("%v", str)
	suffixVal := fmt.Sprintf("%v", suffix)
	return len(strVal) >= len(suffixVal) && strVal[len(strVal)-len(suffixVal):] == suffixVal
}

// Helper function for string contains
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ValidatePolicy validates a policy structure
func (e *PolicyEngine) ValidatePolicy(policy *Policy) error {
	if policy == nil {
		return fmt.Errorf("policy cannot be nil")
	}

	if policy.Name == "" {
		return fmt.Errorf("policy name cannot be empty")
	}

	if policy.Resource == "" {
		return fmt.Errorf("policy resource cannot be empty")
	}

	// Validate roles
	for i, role := range policy.Roles {
		if role.Name == "" {
			return fmt.Errorf("role %d: name cannot be empty", i)
		}
	}

	// Validate permissions
	for i, perm := range policy.Permissions {
		if perm.ID == "" {
			return fmt.Errorf("permission %d: ID cannot be empty", i)
		}
		if perm.Resource == "" {
			return fmt.Errorf("permission %d: resource cannot be empty", i)
		}
	}

	// Validate rules
	for i, rule := range policy.Rules {
		if rule.ID == "" {
			return fmt.Errorf("rule %d: ID cannot be empty", i)
		}
		if rule.Effect != EffectAllow && rule.Effect != EffectDeny {
			return fmt.Errorf("rule %d: invalid effect '%s'", i, rule.Effect)
		}
	}

	return nil
}

// GetPolicyCount returns the number of policies in the store
func (e *PolicyEngine) GetPolicyCount() int {
	return e.store.Count()
}

// GetPolicyNames returns all policy names
func (e *PolicyEngine) GetPolicyNames() []string {
	policies := e.store.ListPolicies()
	names := make([]string, len(policies))
	for i, p := range policies {
		names[i] = p.Name
	}
	return names
}
