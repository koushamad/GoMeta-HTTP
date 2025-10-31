package policy

import (
	"fmt"
	"sync"
	"time"

	"github.com/kousha/gometa/core"
)

// PolicyModule implements Module interface for policy management
type PolicyModule struct{}

// New creates a new PolicyModule instance
func New() *PolicyModule {
	return &PolicyModule{}
}

// Name returns the module name
func (m *PolicyModule) Name() string {
	return "policy"
}

// DependsOn returns module dependencies
func (m *PolicyModule) DependsOn() []string {
	return []string{"parser"} // Needs parsed model data
}

// Priority returns module execution priority
func (m *PolicyModule) Priority() int {
	return core.PriorityHigh // High priority
}

// Init initializes the policy module
func (m *PolicyModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("Initializing policy module")

	// Create policy registry
	registry := NewPolicyRegistry()
	ctx.Set("policy.registry", registry)

	// Create policy engine
	engine := NewPolicyEngine(registry)
	ctx.Set("policy.engine", engine)

	return nil
}

// Process processes policies from context
func (m *PolicyModule) Process(ctx *core.Context) error {
	ctx.Logger.Info("Processing policies")

	// Get policy engine
	engineData, ok := ctx.Get("policy.engine")
	if !ok {
		return fmt.Errorf("policy engine not found in context")
	}
	engine := engineData.(*PolicyEngine)

	// Process any policies from parser output
	parserOutput, ok := ctx.Get("parser.output")
	if ok {
		ctx.Logger.Debug("Found parser output", "type", fmt.Sprintf("%T", parserOutput))
	}

	// Store policy data for other modules
	ctx.Set("policy.engine.ready", true)

	// Emit completion event
	ctx.EventBus.Publish("policy.complete", "policy", engine)

	ctx.Logger.Info("Policy processing complete")
	return nil
}

// Shutdown cleans up the policy module
func (m *PolicyModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Shutting down policy module")
	return nil
}

// Policy represents an access control policy
type Policy struct {
	ID          string
	Name        string
	Description string
	Rules       []Rule
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Enabled     bool
}

// Rule represents a policy rule
type Rule struct {
	ID         string
	Resource   string       // Resource being protected (e.g., "user", "post")
	Action     Action       // Action being performed (e.g., Read, Write)
	Condition  Condition    // Condition for rule evaluation
	Effect     Effect       // Allow or Deny
	Priority   int          // Rule priority (higher = evaluated first)
}

// Action represents an action in a policy
type Action string

const (
	ActionRead   Action = "read"
	ActionWrite  Action = "write"
	ActionCreate Action = "create"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
	ActionList   Action = "list"
	ActionAll    Action = "*"
)

// Effect represents the effect of a rule
type Effect string

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

// Condition represents a rule condition
type Condition interface {
	Evaluate(context *EvaluationContext) (bool, error)
}

// EvaluationContext provides context for policy evaluation
type EvaluationContext struct {
	Subject  map[string]interface{} // User/principal attributes
	Resource map[string]interface{} // Resource attributes
	Action   Action
	Time     time.Time
}

// RoleCondition checks if subject has required role
type RoleCondition struct {
	Role string
}

// Evaluate checks if subject has the required role
func (c *RoleCondition) Evaluate(ctx *EvaluationContext) (bool, error) {
	roles, ok := ctx.Subject["roles"]
	if !ok {
		return false, nil
	}

	roleList, ok := roles.([]string)
	if !ok {
		return false, fmt.Errorf("roles must be []string")
	}

	for _, role := range roleList {
		if role == c.Role {
			return true, nil
		}
	}

	return false, nil
}

// OwnerCondition checks if subject owns the resource
type OwnerCondition struct {
	SubjectKey  string // Key in subject (e.g., "user_id")
	ResourceKey string // Key in resource (e.g., "owner_id")
}

// Evaluate checks if subject owns the resource
func (c *OwnerCondition) Evaluate(ctx *EvaluationContext) (bool, error) {
	subjectVal, ok := ctx.Subject[c.SubjectKey]
	if !ok {
		return false, nil
	}

	resourceVal, ok := ctx.Resource[c.ResourceKey]
	if !ok {
		return false, nil
	}

	return subjectVal == resourceVal, nil
}

// TimeCondition checks if current time is within allowed range
type TimeCondition struct {
	After  time.Time
	Before time.Time
}

// Evaluate checks if current time is within range
func (c *TimeCondition) Evaluate(ctx *EvaluationContext) (bool, error) {
	now := ctx.Time
	if now.IsZero() {
		now = time.Now()
	}

	if !c.After.IsZero() && now.Before(c.After) {
		return false, nil
	}

	if !c.Before.IsZero() && now.After(c.Before) {
		return false, nil
	}

	return true, nil
}

// AndCondition combines multiple conditions with AND logic
type AndCondition struct {
	Conditions []Condition
}

// Evaluate returns true if all conditions are true
func (c *AndCondition) Evaluate(ctx *EvaluationContext) (bool, error) {
	for _, condition := range c.Conditions {
		result, err := condition.Evaluate(ctx)
		if err != nil {
			return false, err
		}
		if !result {
			return false, nil
		}
	}
	return true, nil
}

// OrCondition combines multiple conditions with OR logic
type OrCondition struct {
	Conditions []Condition
}

// Evaluate returns true if any condition is true
func (c *OrCondition) Evaluate(ctx *EvaluationContext) (bool, error) {
	for _, condition := range c.Conditions {
		result, err := condition.Evaluate(ctx)
		if err != nil {
			return false, err
		}
		if result {
			return true, nil
		}
	}
	return false, nil
}

// PolicyRegistry manages registered policies
type PolicyRegistry struct {
	policies map[string]*Policy
	mu       sync.RWMutex
}

// NewPolicyRegistry creates a new policy registry
func NewPolicyRegistry() *PolicyRegistry {
	return &PolicyRegistry{
		policies: make(map[string]*Policy),
	}
}

// Register adds a policy to the registry
func (r *PolicyRegistry) Register(policy *Policy) error {
	if policy == nil {
		return fmt.Errorf("policy cannot be nil")
	}

	if policy.ID == "" {
		return fmt.Errorf("policy ID cannot be empty")
	}

	if policy.Name == "" {
		return fmt.Errorf("policy name cannot be empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.policies[policy.ID]; exists {
		return fmt.Errorf("policy %s already registered", policy.ID)
	}

	r.policies[policy.ID] = policy
	return nil
}

// Get retrieves a policy by ID
func (r *PolicyRegistry) Get(id string) (*Policy, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	policy, exists := r.policies[id]
	return policy, exists
}

// GetAll returns all registered policies
func (r *PolicyRegistry) GetAll() []*Policy {
	r.mu.RLock()
	defer r.mu.RUnlock()

	policies := make([]*Policy, 0, len(r.policies))
	for _, policy := range r.policies {
		policies = append(policies, policy)
	}

	return policies
}

// GetByResource returns policies for a specific resource
func (r *PolicyRegistry) GetByResource(resource string) []*Policy {
	r.mu.RLock()
	defer r.mu.RUnlock()

	policies := make([]*Policy, 0)
	for _, policy := range r.policies {
		for _, rule := range policy.Rules {
			if rule.Resource == resource || rule.Resource == "*" {
				policies = append(policies, policy)
				break
			}
		}
	}

	return policies
}

// Count returns the number of registered policies
func (r *PolicyRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.policies)
}

// Clear removes all policies
func (r *PolicyRegistry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.policies = make(map[string]*Policy)
}
