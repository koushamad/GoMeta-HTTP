package plugin

import (
	"strings"

	"github.com/kousha/gometa/errors"
)

// PluginCapabilities declares what features a plugin provides.
// Hosts use this to determine whether a plugin is suitable for a given task.
// Plugins declare their capabilities during discovery/initialization.
type PluginCapabilities struct {
	// CanGenerate indicates the plugin can generate code/files
	CanGenerate bool `json:"can_generate"`

	// CanValidate indicates the plugin can validate models or code
	CanValidate bool `json:"can_validate"`

	// CanTransform indicates the plugin can transform data or code
	CanTransform bool `json:"can_transform"`

	// CanAnalyze indicates the plugin can analyze code for insights
	CanAnalyze bool `json:"can_analyze"`

	// SupportedTypes lists the model/data types the plugin handles
	// Examples: "struct", "interface", "enum", "api", "database"
	// Empty slice means all types are supported
	SupportedTypes []string `json:"supported_types,omitempty"`

	// SupportedFormats lists the file formats the plugin handles
	// Examples: "go", "json", "yaml", "proto", "openapi"
	// Empty slice means all formats are supported
	SupportedFormats []string `json:"supported_formats,omitempty"`

	// RequiresContext indicates the plugin needs execution context
	// Context includes source paths, project info, environment variables
	RequiresContext bool `json:"requires_context"`

	// IsAsync indicates the plugin performs asynchronous operations
	// Async plugins may take longer and require special timeout handling
	IsAsync bool `json:"is_async"`

	// CustomCapabilities provides plugin-specific capabilities
	// Plugins can define custom capability flags here
	CustomCapabilities map[string]bool `json:"custom_capabilities,omitempty"`
}

// Capability represents a specific plugin capability flag
type Capability string

const (
	// CapabilityGenerate represents code/file generation capability
	CapabilityGenerate Capability = "generate"

	// CapabilityValidate represents validation capability
	CapabilityValidate Capability = "validate"

	// CapabilityTransform represents transformation capability
	CapabilityTransform Capability = "transform"

	// CapabilityAnalyze represents code analysis capability
	CapabilityAnalyze Capability = "analyze"
)

// String returns the string representation of a capability
func (c Capability) String() string {
	return string(c)
}

// NewPluginCapabilities creates a new PluginCapabilities with no capabilities enabled
func NewPluginCapabilities() *PluginCapabilities {
	return &PluginCapabilities{
		CanGenerate:        false,
		CanValidate:        false,
		CanTransform:       false,
		CanAnalyze:         false,
		SupportedTypes:     []string{},
		SupportedFormats:   []string{},
		RequiresContext:    false,
		IsAsync:            false,
		CustomCapabilities: make(map[string]bool),
	}
}

// WithGenerate enables code generation capability
func (pc *PluginCapabilities) WithGenerate() *PluginCapabilities {
	pc.CanGenerate = true
	return pc
}

// WithValidate enables validation capability
func (pc *PluginCapabilities) WithValidate() *PluginCapabilities {
	pc.CanValidate = true
	return pc
}

// WithTransform enables transformation capability
func (pc *PluginCapabilities) WithTransform() *PluginCapabilities {
	pc.CanTransform = true
	return pc
}

// WithAnalyze enables analysis capability
func (pc *PluginCapabilities) WithAnalyze() *PluginCapabilities {
	pc.CanAnalyze = true
	return pc
}

// WithSupportedTypes sets the supported model/data types
func (pc *PluginCapabilities) WithSupportedTypes(types ...string) *PluginCapabilities {
	pc.SupportedTypes = append([]string{}, types...)
	return pc
}

// WithSupportedFormats sets the supported file formats
func (pc *PluginCapabilities) WithSupportedFormats(formats ...string) *PluginCapabilities {
	pc.SupportedFormats = append([]string{}, formats...)
	return pc
}

// WithContext indicates the plugin requires execution context
func (pc *PluginCapabilities) WithContext() *PluginCapabilities {
	pc.RequiresContext = true
	return pc
}

// WithAsync indicates the plugin performs async operations
func (pc *PluginCapabilities) WithAsync() *PluginCapabilities {
	pc.IsAsync = true
	return pc
}

// WithCustomCapability adds a custom capability flag
func (pc *PluginCapabilities) WithCustomCapability(name string, enabled bool) *PluginCapabilities {
	if pc.CustomCapabilities == nil {
		pc.CustomCapabilities = make(map[string]bool)
	}
	pc.CustomCapabilities[name] = enabled
	return pc
}

// Has checks if a specific capability is enabled
func (pc *PluginCapabilities) Has(capability Capability) bool {
	switch capability {
	case CapabilityGenerate:
		return pc.CanGenerate
	case CapabilityValidate:
		return pc.CanValidate
	case CapabilityTransform:
		return pc.CanTransform
	case CapabilityAnalyze:
		return pc.CanAnalyze
	default:
		return false
	}
}

// HasCustomCapability checks if a custom capability is enabled
func (pc *PluginCapabilities) HasCustomCapability(name string) bool {
	if pc.CustomCapabilities == nil {
		return false
	}
	return pc.CustomCapabilities[name]
}

// SupportsType checks if the plugin supports a specific type
func (pc *PluginCapabilities) SupportsType(typeName string) bool {
	// Empty list means all types are supported
	if len(pc.SupportedTypes) == 0 {
		return true
	}
	return contains(pc.SupportedTypes, typeName)
}

// SupportsFormat checks if the plugin supports a specific format
func (pc *PluginCapabilities) SupportsFormat(format string) bool {
	// Empty list means all formats are supported
	if len(pc.SupportedFormats) == 0 {
		return true
	}
	return contains(pc.SupportedFormats, format)
}

// HasAnyCapability returns true if at least one capability is enabled
func (pc *PluginCapabilities) HasAnyCapability() bool {
	return pc.CanGenerate || pc.CanValidate || pc.CanTransform || pc.CanAnalyze
}

// ListCapabilities returns a list of enabled standard capabilities
func (pc *PluginCapabilities) ListCapabilities() []Capability {
	var caps []Capability
	if pc.CanGenerate {
		caps = append(caps, CapabilityGenerate)
	}
	if pc.CanValidate {
		caps = append(caps, CapabilityValidate)
	}
	if pc.CanTransform {
		caps = append(caps, CapabilityTransform)
	}
	if pc.CanAnalyze {
		caps = append(caps, CapabilityAnalyze)
	}
	return caps
}

// ListCustomCapabilities returns a list of enabled custom capabilities
func (pc *PluginCapabilities) ListCustomCapabilities() []string {
	var caps []string
	for name, enabled := range pc.CustomCapabilities {
		if enabled {
			caps = append(caps, name)
		}
	}
	return caps
}

// String returns a human-readable representation of capabilities
func (pc *PluginCapabilities) String() string {
	var parts []string

	if pc.CanGenerate {
		parts = append(parts, "generate")
	}
	if pc.CanValidate {
		parts = append(parts, "validate")
	}
	if pc.CanTransform {
		parts = append(parts, "transform")
	}
	if pc.CanAnalyze {
		parts = append(parts, "analyze")
	}

	if len(parts) == 0 {
		return "no capabilities"
	}

	return strings.Join(parts, ", ")
}

// Validate checks if capabilities are valid
func (pc *PluginCapabilities) Validate() error {
	// Must have at least one capability enabled
	if !pc.HasAnyCapability() && len(pc.CustomCapabilities) == 0 {
		return ErrNoCapabilities
	}

	// Validate supported types
	for _, t := range pc.SupportedTypes {
		if strings.TrimSpace(t) == "" {
			return ErrInvalidSupportedType
		}
	}

	// Validate supported formats
	for _, f := range pc.SupportedFormats {
		if strings.TrimSpace(f) == "" {
			return ErrInvalidSupportedFormat
		}
	}

	return nil
}

// Merge combines capabilities from another PluginCapabilities
// Useful for composing capabilities from multiple sources
func (pc *PluginCapabilities) Merge(other *PluginCapabilities) *PluginCapabilities {
	if other == nil {
		return pc
	}

	// Merge boolean flags (OR operation)
	pc.CanGenerate = pc.CanGenerate || other.CanGenerate
	pc.CanValidate = pc.CanValidate || other.CanValidate
	pc.CanTransform = pc.CanTransform || other.CanTransform
	pc.CanAnalyze = pc.CanAnalyze || other.CanAnalyze
	pc.RequiresContext = pc.RequiresContext || other.RequiresContext
	pc.IsAsync = pc.IsAsync || other.IsAsync

	// Merge supported types (union)
	pc.SupportedTypes = union(pc.SupportedTypes, other.SupportedTypes)

	// Merge supported formats (union)
	pc.SupportedFormats = union(pc.SupportedFormats, other.SupportedFormats)

	// Merge custom capabilities
	if pc.CustomCapabilities == nil {
		pc.CustomCapabilities = make(map[string]bool)
	}
	for name, enabled := range other.CustomCapabilities {
		pc.CustomCapabilities[name] = enabled || pc.CustomCapabilities[name]
	}

	return pc
}

// Clone creates a deep copy of PluginCapabilities
func (pc *PluginCapabilities) Clone() *PluginCapabilities {
	clone := &PluginCapabilities{
		CanGenerate:      pc.CanGenerate,
		CanValidate:      pc.CanValidate,
		CanTransform:     pc.CanTransform,
		CanAnalyze:       pc.CanAnalyze,
		RequiresContext:  pc.RequiresContext,
		IsAsync:          pc.IsAsync,
		SupportedTypes:   append([]string{}, pc.SupportedTypes...),
		SupportedFormats: append([]string{}, pc.SupportedFormats...),
	}

	if pc.CustomCapabilities != nil {
		clone.CustomCapabilities = make(map[string]bool)
		for k, v := range pc.CustomCapabilities {
			clone.CustomCapabilities[k] = v
		}
	}

	return clone
}

// IsCompatibleWith checks if this plugin's capabilities are compatible
// with another plugin or requirement set
func (pc *PluginCapabilities) IsCompatibleWith(required *PluginCapabilities) bool {
	if required == nil {
		return true
	}

	// Check standard capabilities
	if required.CanGenerate && !pc.CanGenerate {
		return false
	}
	if required.CanValidate && !pc.CanValidate {
		return false
	}
	if required.CanTransform && !pc.CanTransform {
		return false
	}
	if required.CanAnalyze && !pc.CanAnalyze {
		return false
	}

	// Check supported types (if required types are specified)
	if len(required.SupportedTypes) > 0 {
		for _, reqType := range required.SupportedTypes {
			if !pc.SupportsType(reqType) {
				return false
			}
		}
	}

	// Check supported formats (if required formats are specified)
	if len(required.SupportedFormats) > 0 {
		for _, reqFormat := range required.SupportedFormats {
			if !pc.SupportsFormat(reqFormat) {
				return false
			}
		}
	}

	// Check custom capabilities
	for name, requiredEnabled := range required.CustomCapabilities {
		if requiredEnabled && !pc.HasCustomCapability(name) {
			return false
		}
	}

	return true
}

// contains checks if a string slice contains a specific string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, item) {
			return true
		}
	}
	return false
}

// union returns the union of two string slices (no duplicates)
func union(a, b []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, s := range a {
		lower := strings.ToLower(s)
		if !seen[lower] {
			seen[lower] = true
			result = append(result, s)
		}
	}

	for _, s := range b {
		lower := strings.ToLower(s)
		if !seen[lower] {
			seen[lower] = true
			result = append(result, s)
		}
	}

	return result
}

// Capability-related errors
var (
	// ErrNoCapabilities indicates the plugin has no capabilities enabled
	ErrNoCapabilities = errors.NewInvalidInput("plugin capabilities", "plugin must have at least one capability").
				WithModule("plugin").
				WithOperation("CapabilityValidation")

	// ErrInvalidSupportedType indicates a supported type is invalid
	ErrInvalidSupportedType = errors.NewInvalidInput("supported type", "supported type cannot be empty").
				WithModule("plugin").
				WithOperation("CapabilityValidation")

	// ErrInvalidSupportedFormat indicates a supported format is invalid
	ErrInvalidSupportedFormat = errors.NewInvalidInput("supported format", "supported format cannot be empty").
					WithModule("plugin").
					WithOperation("CapabilityValidation")
)
