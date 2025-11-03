package admin

import "time"

// AdminMetadata represents complete admin panel metadata for a struct
type AdminMetadata struct {
	// Entity information
	EntityName  string `json:"entity_name"`  // e.g., "User"
	TableName   string `json:"table_name"`   // e.g., "users"
	PluralName  string `json:"plural_name"`  // e.g., "Users"
	Description string `json:"description"`  // From struct doc comment

	// UI Configuration
	Icon      string `json:"icon,omitempty"`       // Icon name for menu
	SortField string `json:"sort_field,omitempty"` // Default sort field
	SortOrder string `json:"sort_order,omitempty"` // "asc" or "desc"

	// Field definitions
	Fields []FieldMetadata `json:"fields"`

	// Relationships
	Relationships []RelationshipMetadata `json:"relationships,omitempty"`

	// Actions
	Actions []ActionMetadata `json:"actions"`

	// Validation
	ValidationRules []ValidationRule `json:"validation_rules,omitempty"`

	// Permissions (future extension)
	Permissions PermissionConfig `json:"permissions,omitempty"`
}

// FieldMetadata describes a single field in the admin interface
type FieldMetadata struct {
	// Basic info
	Name        string `json:"name"`        // Field name
	Type        string `json:"type"`        // Go type
	JSONName    string `json:"json_name"`   // JSON tag name
	Label       string `json:"label"`       // Display label
	Description string `json:"description"` // Help text

	// UI Configuration
	Widget     WidgetType `json:"widget"`     // Input widget type
	Required   bool       `json:"required"`   // Is field required?
	ReadOnly   bool       `json:"read_only"`  // Is field read-only?
	Sortable   bool       `json:"sortable"`   // Can field be sorted?
	Searchable bool       `json:"searchable"` // Can field be searched?
	Filterable bool       `json:"filterable"` // Can field be filtered?

	// Display configuration
	ShowInList   bool `json:"show_in_list"`   // Show in list view?
	ShowInDetail bool `json:"show_in_detail"` // Show in detail view?
	ShowInCreate bool `json:"show_in_create"` // Show in create form?
	ShowInEdit   bool `json:"show_in_edit"`   // Show in edit form?

	// Validation
	Validators []string `json:"validators,omitempty"`    // Validation tags
	MinLength  *int     `json:"min_length,omitempty"`    // Min string length
	MaxLength  *int     `json:"max_length,omitempty"`    // Max string length
	Pattern    string   `json:"pattern,omitempty"`       // Regex pattern
	MinValue   *float64 `json:"min_value,omitempty"`     // Min numeric value
	MaxValue   *float64 `json:"max_value,omitempty"`     // Max numeric value

	// Options (for select, radio, etc.)
	Options []FieldOption `json:"options,omitempty"`

	// Relationship (if foreign key)
	Relationship *RelationshipRef `json:"relationship,omitempty"`
}

// FieldOption represents an option for select/radio fields
type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// RelationshipRef references a relationship for a field
type RelationshipRef struct {
	Name         string `json:"name"`
	TargetEntity string `json:"target_entity"`
	DisplayField string `json:"display_field"`
}

// WidgetType defines the UI widget for a field
type WidgetType string

const (
	WidgetText         WidgetType = "text"
	WidgetTextArea     WidgetType = "textarea"
	WidgetNumber       WidgetType = "number"
	WidgetEmail        WidgetType = "email"
	WidgetURL          WidgetType = "url"
	WidgetPassword     WidgetType = "password"
	WidgetCheckbox     WidgetType = "checkbox"
	WidgetSelect       WidgetType = "select"
	WidgetMultiSelect  WidgetType = "multiselect"
	WidgetRadio        WidgetType = "radio"
	WidgetDate         WidgetType = "date"
	WidgetDateTime     WidgetType = "datetime"
	WidgetTime         WidgetType = "time"
	WidgetFile         WidgetType = "file"
	WidgetImage        WidgetType = "image"
	WidgetRichText     WidgetType = "richtext"
	WidgetAutocomplete WidgetType = "autocomplete"
	WidgetReference    WidgetType = "reference" // For foreign keys
	WidgetJSON         WidgetType = "json"
)

// RelationshipMetadata describes a relationship between entities
type RelationshipMetadata struct {
	Name         string       `json:"name"`
	Type         RelationType `json:"type"`
	TargetEntity string       `json:"target_entity"`
	ForeignKey   string       `json:"foreign_key,omitempty"`
	DisplayField string       `json:"display_field"`    // Field to show in UI
	SearchFields []string     `json:"search_fields"`    // Fields to search
	SortField    string       `json:"sort_field"`       // Field to sort by
	Cardinality  string       `json:"cardinality"`      // "one", "many"
}

// RelationType defines the type of relationship
type RelationType string

const (
	RelationBelongsTo  RelationType = "belongs_to"  // Foreign key in this entity
	RelationHasOne     RelationType = "has_one"     // Foreign key in related entity
	RelationHasMany    RelationType = "has_many"    // One-to-many
	RelationManyToMany RelationType = "many_to_many" // Many-to-many
)

// ActionMetadata describes an action available for the entity
type ActionMetadata struct {
	Name         string      `json:"name"`
	Type         ActionType  `json:"type"`
	Label        string      `json:"label"`
	Icon         string      `json:"icon,omitempty"`
	Description  string      `json:"description,omitempty"`
	Scope        ActionScope `json:"scope"`        // "single" or "bulk"
	Confirmation bool        `json:"confirmation"` // Require confirmation?
	Endpoint     string      `json:"endpoint"`     // API endpoint
	Method       string      `json:"method"`       // HTTP method
}

// ActionType defines the type of action
type ActionType string

const (
	ActionCreate ActionType = "create"
	ActionRead   ActionType = "read"
	ActionUpdate ActionType = "update"
	ActionDelete ActionType = "delete"
	ActionList   ActionType = "list"
	ActionCustom ActionType = "custom"
	ActionBulk   ActionType = "bulk"
)

// ActionScope defines the scope of an action
type ActionScope string

const (
	ScopeSingle ActionScope = "single" // Applies to one record
	ScopeBulk   ActionScope = "bulk"   // Applies to multiple records
	ScopeGlobal ActionScope = "global" // Applies globally
)

// ValidationRule describes a validation rule for a field
type ValidationRule struct {
	Field string   `json:"field"`
	Rules []string `json:"rules"`
}

// PermissionConfig defines permission configuration (future extension)
type PermissionConfig struct {
	Read   []string `json:"read,omitempty"`
	Create []string `json:"create,omitempty"`
	Update []string `json:"update,omitempty"`
	Delete []string `json:"delete,omitempty"`
}

// AdminSummary provides summary statistics
type AdminSummary struct {
	EntityCount       int           `json:"entity_count"`
	FieldCount        int           `json:"field_count"`
	ActionCount       int           `json:"action_count"`
	RelationshipCount int           `json:"relationship_count"`
	ProcessingTime    time.Duration `json:"processing_time"`
}

// AdminConfig holds configuration for the admin module
type AdminConfig struct {
	// OutputFormat specifies the output format
	OutputFormat OutputFormat

	// GenerateJSONSchema enables JSON Schema generation
	GenerateJSONSchema bool

	// IncludeRelationships includes relationship metadata
	IncludeRelationships bool

	// IncludeActions generates action definitions
	IncludeActions bool

	// IncludeValidation includes validation rules
	IncludeValidation bool

	// DefaultWidgets maps Go types to default widgets
	DefaultWidgets map[string]WidgetType

	// CustomFieldMappers allows custom field type detection
	CustomFieldMappers []FieldMapper
}

// OutputFormat defines the output format
type OutputFormat string

const (
	OutputJSON       OutputFormat = "json"
	OutputJSONSchema OutputFormat = "json_schema"
	OutputYAML       OutputFormat = "yaml"
)

// FieldMapper defines custom field type detection
type FieldMapper interface {
	// CanHandle returns true if this mapper can handle the field
	CanHandle(fieldType string, tags map[string]string) bool

	// MapWidget returns the widget type for the field
	MapWidget(fieldType string, tags map[string]string) WidgetType
}

// DefaultAdminConfig returns a config with sensible defaults
func DefaultAdminConfig() *AdminConfig {
	return &AdminConfig{
		OutputFormat:         OutputJSON,
		GenerateJSONSchema:   true,
		IncludeRelationships: true,
		IncludeActions:       true,
		IncludeValidation:    true,
		DefaultWidgets:       defaultWidgetMapping(),
		CustomFieldMappers:   []FieldMapper{},
	}
}

// defaultWidgetMapping returns the default widget mapping
func defaultWidgetMapping() map[string]WidgetType {
	return map[string]WidgetType{
		"string":    WidgetText,
		"int":       WidgetNumber,
		"int8":      WidgetNumber,
		"int16":     WidgetNumber,
		"int32":     WidgetNumber,
		"int64":     WidgetNumber,
		"uint":      WidgetNumber,
		"uint8":     WidgetNumber,
		"uint16":    WidgetNumber,
		"uint32":    WidgetNumber,
		"uint64":    WidgetNumber,
		"float32":   WidgetNumber,
		"float64":   WidgetNumber,
		"bool":      WidgetCheckbox,
		"time.Time": WidgetDateTime,
		"[]byte":    WidgetFile,
	}
}

// Validate validates the admin configuration
func (c *AdminConfig) Validate() error {
	// Validate output format
	switch c.OutputFormat {
	case OutputJSON, OutputJSONSchema, OutputYAML:
		// Valid
	default:
		return &ValidationError{
			Field:   "output_format",
			Message: "invalid output format",
		}
	}

	return nil
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return "admin: " + e.Field + ": " + e.Message
}
