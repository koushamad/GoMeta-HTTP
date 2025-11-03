package policy

import (
	"fmt"
	"sort"
)

// PolicyEngine evaluates policies and makes access decisions
type PolicyEngine struct {
	registry *PolicyRegistry
}

// NewPolicyEngine creates a new policy engine
func NewPolicyEngine(registry *PolicyRegistry) *PolicyEngine {
	return &PolicyEngine{
		registry: registry,
	}
}

// EvaluationResult represents the result of policy evaluation
type EvaluationResult struct {
	Decision   Effect   // Final decision (Allow or Deny)
	Reason     string   // Reason for the decision
	MatchedRules []string // IDs of rules that matched
}

// Evaluate evaluates policies for a given context
func (e *PolicyEngine) Evaluate(ctx *EvaluationContext) (*EvaluationResult, error) {
	if ctx == nil {
		return nil, fmt.Errorf("evaluation context cannot be nil")
	}

	// Get all policies
	policies := e.registry.GetAll()

	// Collect matching rules
	var matchedRules []Rule
	var matchedRuleIDs []string

	for _, policy := range policies {
		if !policy.Enabled {
			continue
		}

		for _, rule := range policy.Rules {
			// Check if rule applies to this action
			if !e.actionMatches(rule.Action, ctx.Action) {
				continue
			}

			// Evaluate condition
			matches, err := e.evaluateCondition(rule.Condition, ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to evaluate rule %s: %w", rule.ID, err)
			}

			if matches {
				matchedRules = append(matchedRules, rule)
				matchedRuleIDs = append(matchedRuleIDs, rule.ID)
			}
		}
	}

	// Sort by priority (higher priority first)
	sort.Slice(matchedRules, func(i, j int) bool {
		return matchedRules[i].Priority > matchedRules[j].Priority
	})

	// Apply first matching rule (highest priority)
	if len(matchedRules) > 0 {
		firstRule := matchedRules[0]
		return &EvaluationResult{
			Decision:     firstRule.Effect,
			Reason:       fmt.Sprintf("Rule %s matched", firstRule.ID),
			MatchedRules: matchedRuleIDs,
		}, nil
	}

	// Default deny if no rules matched
	return &EvaluationResult{
		Decision:     EffectDeny,
		Reason:       "No matching rules (default deny)",
		MatchedRules: []string{},
	}, nil
}

// EvaluateForResource evaluates policies for a specific resource
func (e *PolicyEngine) EvaluateForResource(resource string, ctx *EvaluationContext) (*EvaluationResult, error) {
	if ctx == nil {
		return nil, fmt.Errorf("evaluation context cannot be nil")
	}

	// Get policies for this resource
	policies := e.registry.GetByResource(resource)

	// Collect matching rules
	var matchedRules []Rule
	var matchedRuleIDs []string

	for _, policy := range policies {
		if !policy.Enabled {
			continue
		}

		for _, rule := range policy.Rules {
			// Check resource match
			if !e.resourceMatches(rule.Resource, resource) {
				continue
			}

			// Check action match
			if !e.actionMatches(rule.Action, ctx.Action) {
				continue
			}

			// Evaluate condition
			matches, err := e.evaluateCondition(rule.Condition, ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to evaluate rule %s: %w", rule.ID, err)
			}

			if matches {
				matchedRules = append(matchedRules, rule)
				matchedRuleIDs = append(matchedRuleIDs, rule.ID)
			}
		}
	}

	// Sort by priority
	sort.Slice(matchedRules, func(i, j int) bool {
		return matchedRules[i].Priority > matchedRules[j].Priority
	})

	// Apply first matching rule
	if len(matchedRules) > 0 {
		firstRule := matchedRules[0]
		return &EvaluationResult{
			Decision:     firstRule.Effect,
			Reason:       fmt.Sprintf("Rule %s matched for resource %s", firstRule.ID, resource),
			MatchedRules: matchedRuleIDs,
		}, nil
	}

	// Default deny
	return &EvaluationResult{
		Decision:     EffectDeny,
		Reason:       fmt.Sprintf("No matching rules for resource %s (default deny)", resource),
		MatchedRules: []string{},
	}, nil
}

// IsAllowed checks if an action is allowed
func (e *PolicyEngine) IsAllowed(ctx *EvaluationContext) (bool, error) {
	result, err := e.Evaluate(ctx)
	if err != nil {
		return false, err
	}
	return result.Decision == EffectAllow, nil
}

// IsAllowedForResource checks if an action is allowed for a specific resource
func (e *PolicyEngine) IsAllowedForResource(resource string, ctx *EvaluationContext) (bool, error) {
	result, err := e.EvaluateForResource(resource, ctx)
	if err != nil {
		return false, err
	}
	return result.Decision == EffectAllow, nil
}

// GetMatchingPolicies returns all policies that match the context
func (e *PolicyEngine) GetMatchingPolicies(ctx *EvaluationContext) ([]*Policy, error) {
	if ctx == nil {
		return nil, fmt.Errorf("evaluation context cannot be nil")
	}

	policies := e.registry.GetAll()
	var matched []*Policy

	for _, policy := range policies {
		if !policy.Enabled {
			continue
		}

		for _, rule := range policy.Rules {
			if !e.actionMatches(rule.Action, ctx.Action) {
				continue
			}

			matches, err := e.evaluateCondition(rule.Condition, ctx)
			if err != nil {
				return nil, err
			}

			if matches {
				matched = append(matched, policy)
				break
			}
		}
	}

	return matched, nil
}

// actionMatches checks if rule action matches context action
func (e *PolicyEngine) actionMatches(ruleAction, contextAction Action) bool {
	if ruleAction == ActionAll {
		return true
	}
	return ruleAction == contextAction
}

// resourceMatches checks if rule resource matches target resource
func (e *PolicyEngine) resourceMatches(ruleResource, targetResource string) bool {
	if ruleResource == "*" {
		return true
	}
	return ruleResource == targetResource
}

// evaluateCondition evaluates a condition
func (e *PolicyEngine) evaluateCondition(condition Condition, ctx *EvaluationContext) (bool, error) {
	if condition == nil {
		// No condition means always match
		return true, nil
	}
	return condition.Evaluate(ctx)
}

// ValidatePolicy validates a policy's structure
func (e *PolicyEngine) ValidatePolicy(policy *Policy) error {
	if policy == nil {
		return fmt.Errorf("policy cannot be nil")
	}

	if policy.ID == "" {
		return fmt.Errorf("policy ID cannot be empty")
	}

	if policy.Name == "" {
		return fmt.Errorf("policy name cannot be empty")
	}

	if len(policy.Rules) == 0 {
		return fmt.Errorf("policy must have at least one rule")
	}

	// Validate each rule
	for i, rule := range policy.Rules {
		if rule.ID == "" {
			return fmt.Errorf("rule %d missing ID", i)
		}

		if rule.Resource == "" {
			return fmt.Errorf("rule %s missing resource", rule.ID)
		}

		if rule.Action == "" {
			return fmt.Errorf("rule %s missing action", rule.ID)
		}

		if rule.Effect != EffectAllow && rule.Effect != EffectDeny {
			return fmt.Errorf("rule %s has invalid effect: %s", rule.ID, rule.Effect)
		}
	}

	return nil
}

// GetPolicyStats returns statistics about policies
func (e *PolicyEngine) GetPolicyStats() PolicyStats {
	policies := e.registry.GetAll()

	stats := PolicyStats{
		TotalPolicies: len(policies),
		EnabledPolicies: 0,
		DisabledPolicies: 0,
		TotalRules: 0,
		AllowRules: 0,
		DenyRules: 0,
	}

	for _, policy := range policies {
		if policy.Enabled {
			stats.EnabledPolicies++
		} else {
			stats.DisabledPolicies++
		}

		stats.TotalRules += len(policy.Rules)

		for _, rule := range policy.Rules {
			if rule.Effect == EffectAllow {
				stats.AllowRules++
			} else {
				stats.DenyRules++
			}
		}
	}

	return stats
}

// PolicyStats represents statistics about policies
type PolicyStats struct {
	TotalPolicies    int
	EnabledPolicies  int
	DisabledPolicies int
	TotalRules       int
	AllowRules       int
	DenyRules        int
}
