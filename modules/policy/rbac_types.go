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
	// ID of the policy (uses Name as identifier)
	ID string `json:"id" yaml:"id"`
	// Name of the policy
	Name string `json:"name" yaml:"name"`
	// Description of the policy
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	// Resource type this policy applies to
	Resource string `json:"resource,omitempty" yaml:"resource,omitempty"`
	// Scope of the policy (global, tenant, user)
	Scope string `json:"scope,omitempty" yaml:"scope,omitempty"`
	// CreatedAt timestamp (optional, controlled by IncludeMetadata)
	CreatedAt time.Time `json:"created_at,omitempty" yaml:"created_at,omitempty"`
	// Roles defined in this policy
	Roles []string `json:"roles,omitempty" yaml:"roles,omitempty"`
	// Permissions defined in this policy
	Permissions []string `json:"permissions,omitempty" yaml:"permissions,omitempty"`
	// Rules defined in this policy
	Rules []RBACRule `json:"rules" yaml:"rules"`
}

// RBACRule represents an authorization rule
type RBACRule struct {
	// ID is the unique rule identifier
	ID string `json:"id" yaml:"id"`
	// Name of the rule
	Name string `json:"name,omitempty" yaml:"name,omitempty"`
	// Description of the rule
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	// Roles that this rule applies to
	Roles []string `json:"roles,omitempty" yaml:"roles,omitempty"`
	// Permissions required for this rule
	Permissions []string `json:"permissions,omitempty" yaml:"permissions,omitempty"`
	// Effect of the rule (allow or deny)
	Effect string `json:"effect" yaml:"effect"`
	// Conditions for this rule
	Conditions []map[string]interface{} `json:"conditions,omitempty" yaml:"conditions,omitempty"`
}
