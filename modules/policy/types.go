package policy

import "time"

// Policy represents a complete policy definition for a resource
type Policy struct {
	// Metadata
	Name        string    `json:"name"`        // Policy name (e.g., "User")
	Resource    string    `json:"resource"`    // Resource type (struct name)
	Description string    `json:"description"` // Policy description
	CreatedAt   time.Time `json:"created_at"`  // Creation timestamp

	// Access Control
	Roles       []Role       `json:"roles"`       // Available roles
	Permissions []Permission `json:"permissions"` // Available permissions
	Rules       []Rule       `json:"rules"`       // Authorization rules

	// Scope
	Scope PolicyScope `json:"scope"` // Policy scope (global, tenant, user)

	// Metadata from struct annotations
	Annotations map[string]string `json:"annotations"` // Raw annotations
}

// Role represents a user role in the system
type Role struct {
	Name        string   `json:"name"`        // Role name (e.g., "admin", "user")
	Description string   `json:"description"` // Role description
	Permissions []string `json:"permissions"` // Permission IDs this role has
	Priority    int      `json:"priority"`    // Role priority (higher = more permissions)
}

// Permission represents a specific action on a resource
type Permission struct {
	ID          string   `json:"id"`          // Permission ID (e.g., "user:read")
	Action      Action   `json:"action"`      // Action type (read, write, delete, etc.)
	Resource    string   `json:"resource"`    // Resource type
	Description string   `json:"description"` // Permission description
	Fields      []string `json:"fields"`      // Allowed fields (for field-level permissions)
}

// Rule represents an authorization rule
type Rule struct {
	ID          string      `json:"id"`          // Rule ID
	Name        string      `json:"name"`        // Rule name
	Description string      `json:"description"` // Rule description
	Roles       []string    `json:"roles"`       // Applicable roles
	Permissions []string    `json:"permissions"` // Required permissions
	Conditions  []Condition `json:"conditions"`  // Additional conditions
	Effect      Effect      `json:"effect"`      // Allow or Deny
}

// Condition represents a rule condition
type Condition struct {
	Field    string      `json:"field"`    // Field to check
	Operator Operator    `json:"operator"` // Comparison operator
	Value    interface{} `json:"value"`    // Value to compare against
}

// Action represents an action type
type Action string

const (
	ActionCreate Action = "create"
	ActionRead   Action = "read"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
	ActionList   Action = "list"
	ActionSearch Action = "search"
	ActionExport Action = "export"
	ActionImport Action = "import"
)

// Effect represents a rule effect
type Effect string

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

// Operator represents a condition operator
type Operator string

const (
	OperatorEqual       Operator = "eq"
	OperatorNotEqual    Operator = "ne"
	OperatorGreaterThan Operator = "gt"
	OperatorLessThan    Operator = "lt"
	OperatorIn          Operator = "in"
	OperatorNotIn       Operator = "nin"
	OperatorContains    Operator = "contains"
	OperatorStartsWith  Operator = "startswith"
	OperatorEndsWith    Operator = "endswith"
)

// PolicyScope represents the scope of a policy
type PolicyScope string

const (
	ScopeGlobal PolicyScope = "global" // Applies to all tenants
	ScopeTenant PolicyScope = "tenant" // Applies within a tenant
	ScopeUser   PolicyScope = "user"   // Applies to specific user
)

// PolicyEvaluation represents the result of policy evaluation
type PolicyEvaluation struct {
	Allowed     bool              `json:"allowed"`     // Whether action is allowed
	Matched     []string          `json:"matched"`     // Matched rule IDs
	Permissions []string          `json:"permissions"` // Granted permissions
	Reason      string            `json:"reason"`      // Reason for decision
	Metadata    map[string]string `json:"metadata"`    // Additional metadata
}

// PolicyRequest represents a request for policy evaluation
type PolicyRequest struct {
	UserID     string            `json:"user_id"`     // User ID
	Roles      []string          `json:"roles"`       // User roles
	Resource   string            `json:"resource"`    // Resource type
	Action     Action            `json:"action"`      // Requested action
	ResourceID string            `json:"resource_id"` // Specific resource ID
	Context    map[string]string `json:"context"`     // Request context
}
