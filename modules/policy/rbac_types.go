package policy

import "time"

// ExportFormat specifies the output format for RBAC rule export
type ExportFormat string

const (
	// FormatYAML exports policies in YAML format
	FormatYAML ExportFormat = "yaml"
	// FormatJSON exports policies in JSON format
	FormatJSON ExportFormat = "json"
)

// ExportOptions configures RBAC export behavior
type ExportOptions struct {
	// Format specifies the output format (yaml or json)
	Format ExportFormat
	// OutputDir is the directory where files will be written
	OutputDir string
	// Compact enables compact JSON formatting (ignored for YAML)
	Compact bool
	// IncludeMetadata includes timestamps and generation metadata
	IncludeMetadata bool
	// PerPolicy generates one file per policy (true) or single consolidated file (false)
	PerPolicy bool
}

// RBACDocument represents the top-level RBAC export structure
type RBACDocument struct {
	// Version of the RBAC format
	Version string `json:"version" yaml:"version"`
	// Generated timestamp
	Generated time.Time `json:"generated" yaml:"generated"`
	// Policies contained in this document
	Policies []*RBACPolicy `json:"policies" yaml:"policies"`
}

// RBACPolicy is the export-friendly policy structure
type RBACPolicy struct {
	// ID of the policy
	ID string `json:"id" yaml:"id"`
	// Name of the policy
	Name string `json:"name" yaml:"name"`
	// Description of the policy
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	// Enabled indicates if policy is active
	Enabled bool `json:"enabled" yaml:"enabled"`
	// CreatedAt timestamp (optional, controlled by IncludeMetadata)
	CreatedAt time.Time `json:"created_at,omitempty" yaml:"created_at,omitempty"`
	// UpdatedAt timestamp (optional, controlled by IncludeMetadata)
	UpdatedAt time.Time `json:"updated_at,omitempty" yaml:"updated_at,omitempty"`
	// Rules defined in this policy
	Rules []RBACRule `json:"rules" yaml:"rules"`
}

// RBACRule represents an authorization rule
type RBACRule struct {
	// ID is the unique rule identifier
	ID string `json:"id" yaml:"id"`
	// Resource that this rule applies to
	Resource string `json:"resource" yaml:"resource"`
	// Action is the operation type (create, read, update, delete, list, etc.)
	Action string `json:"action" yaml:"action"`
	// Effect of the rule (allow or deny)
	Effect string `json:"effect" yaml:"effect"`
	// Priority for rule evaluation (higher priority rules are evaluated first)
	Priority int `json:"priority" yaml:"priority"`
	// ConditionType describes the type of condition (role, owner, time, and, or)
	ConditionType string `json:"condition_type,omitempty" yaml:"condition_type,omitempty"`
	// ConditionDetails contains condition-specific configuration as JSON
	ConditionDetails map[string]interface{} `json:"condition_details,omitempty" yaml:"condition_details,omitempty"`
}
