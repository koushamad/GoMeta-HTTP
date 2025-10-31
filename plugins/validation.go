// Package plugins provides validation utilities for the plugin system
package plugins

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/go-playground/validator/v10"
)

// Validator provides validation for plugin configurations and schemas
type Validator struct {
	validate *validator.Validate
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	v := validator.New()

	// Register custom validators
	_ = v.RegisterValidation("semver", validateSemver)
	_ = v.RegisterValidation("plugin_name", validatePluginName)
	_ = v.RegisterValidation("capability", validateCapability)

	return &Validator{
		validate: v,
	}
}

// ValidatePluginConfig validates a plugin configuration
func (v *Validator) ValidatePluginConfig(config *PluginConfig) error {
	if config == nil {
		return fmt.Errorf("configuration cannot be nil")
	}

	// Validate using struct tags
	if err := v.validate.Struct(config); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	// Additional business logic validation
	if err := v.validateBusinessRules(config); err != nil {
		return err
	}

	return nil
}

// ValidateConfigAgainstSchema validates config settings against a schema
func (v *Validator) ValidateConfigAgainstSchema(config *PluginConfig, schema ConfigSchema) error {
	if config == nil || config.Settings == nil {
		if len(schema.Required) > 0 {
			return fmt.Errorf("missing required configuration fields: %v", schema.Required)
		}
		return nil
	}

	// Check required fields
	for _, required := range schema.Required {
		if _, ok := config.Settings[required]; !ok {
			return fmt.Errorf("missing required field: %s", required)
		}
	}

	// Validate each setting against schema
	for key, value := range config.Settings {
		propSchema, ok := schema.Properties[key]
		if !ok {
			// Field not in schema - could be additional property
			continue
		}

		if err := v.validateProperty(key, value, propSchema); err != nil {
			return fmt.Errorf("validation failed for field '%s': %w", key, err)
		}
	}

	return nil
}

// validateProperty validates a single property against its schema
func (v *Validator) validateProperty(key string, value interface{}, schema PropertySchema) error {
	// Check type
	if err := v.validateType(value, schema.Type); err != nil {
		return err
	}

	// Check enum values
	if len(schema.Enum) > 0 {
		if !v.isInEnum(value, schema.Enum) {
			return fmt.Errorf("value must be one of %v", schema.Enum)
		}
	}

	// Check numeric constraints
	if schema.Type == "number" || schema.Type == "integer" {
		if err := v.validateNumeric(value, schema); err != nil {
			return err
		}
	}

	// Check string pattern
	if schema.Type == "string" && schema.Pattern != "" {
		if err := v.validatePattern(value, schema.Pattern); err != nil {
			return err
		}
	}

	return nil
}

// validateType checks if a value matches the expected type
func (v *Validator) validateType(value interface{}, expectedType string) error {
	switch expectedType {
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("expected string, got %T", value)
		}
	case "number":
		switch value.(type) {
		case float32, float64, int, int32, int64:
			// Valid numeric types
		case string:
			// Allow string representation of numbers (will be validated in validateNumeric)
		default:
			return fmt.Errorf("expected number, got %T", value)
		}
	case "integer":
		switch value.(type) {
		case int, int32, int64:
			// Valid integer types
		case string:
			// Allow string representation of integers (will be validated in validateNumeric)
		default:
			return fmt.Errorf("expected integer, got %T", value)
		}
	case "boolean":
		switch v := value.(type) {
		case bool:
			// Valid boolean
		case string:
			// Allow string representation (will be validated as "true"/"false")
			if v != "true" && v != "false" && v != "1" && v != "0" {
				return fmt.Errorf("invalid boolean string: %s", v)
			}
		default:
			return fmt.Errorf("expected boolean, got %T", value)
		}
	case "array":
		switch value.(type) {
		case []interface{}, []string, []int:
			// Valid array types
		default:
			return fmt.Errorf("expected array, got %T", value)
		}
	case "object":
		switch value.(type) {
		case map[string]interface{}, map[string]string:
			// Valid object types
		default:
			return fmt.Errorf("expected object, got %T", value)
		}
	default:
		return fmt.Errorf("unknown type: %s", expectedType)
	}
	return nil
}

// validateNumeric validates numeric constraints
func (v *Validator) validateNumeric(value interface{}, schema PropertySchema) error {
	var numValue float64

	switch v := value.(type) {
	case float32:
		numValue = float64(v)
	case float64:
		numValue = v
	case int:
		numValue = float64(v)
	case int32:
		numValue = float64(v)
	case int64:
		numValue = float64(v)
	case string:
		// Try to parse string as number
		parsed, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return fmt.Errorf("invalid numeric string: %s", v)
		}
		numValue = parsed
	default:
		return fmt.Errorf("invalid numeric type: %T", value)
	}

	if schema.Min != nil && numValue < *schema.Min {
		return fmt.Errorf("value %v is below minimum %v", numValue, *schema.Min)
	}

	if schema.Max != nil && numValue > *schema.Max {
		return fmt.Errorf("value %v exceeds maximum %v", numValue, *schema.Max)
	}

	return nil
}

// validatePattern validates a string against a regex pattern
func (v *Validator) validatePattern(value interface{}, pattern string) error {
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("pattern validation requires string value")
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return fmt.Errorf("invalid regex pattern: %w", err)
	}

	if !re.MatchString(str) {
		return fmt.Errorf("value does not match pattern %s", pattern)
	}

	return nil
}

// isInEnum checks if a value is in the enum list
func (v *Validator) isInEnum(value interface{}, enum []interface{}) bool {
	for _, e := range enum {
		if value == e {
			return true
		}
	}
	return false
}

// validateBusinessRules validates additional business logic
func (v *Validator) validateBusinessRules(config *PluginConfig) error {
	// Validate plugin name format
	if !isValidPluginName(config.Name) {
		return fmt.Errorf("invalid plugin name: must contain only alphanumeric characters, hyphens, and underscores")
	}

	// Validate version format
	if _, err := semver.NewVersion(config.Version); err != nil {
		return fmt.Errorf("invalid version format: %w", err)
	}

	// Validate timeout range
	if config.Timeout < 1 || config.Timeout > 300 {
		return fmt.Errorf("timeout must be between 1 and 300 seconds")
	}

	// Validate retry policy
	if config.RetryPolicy != nil {
		if config.RetryPolicy.MaxAttempts < 0 || config.RetryPolicy.MaxAttempts > 10 {
			return fmt.Errorf("max_attempts must be between 0 and 10")
		}
		if config.RetryPolicy.InitialDelaySeconds < 1 || config.RetryPolicy.InitialDelaySeconds > 60 {
			return fmt.Errorf("initial_delay_seconds must be between 1 and 60")
		}
		if config.RetryPolicy.BackoffMultiplier < 1 || config.RetryPolicy.BackoffMultiplier > 10 {
			return fmt.Errorf("backoff_multiplier must be between 1 and 10")
		}
	}

	return nil
}

// Custom validator functions for struct tags

// validateSemver validates semantic version strings
func validateSemver(fl validator.FieldLevel) bool {
	version := fl.Field().String()
	_, err := semver.NewVersion(version)
	return err == nil
}

// validatePluginName validates plugin name format
func validatePluginName(fl validator.FieldLevel) bool {
	name := fl.Field().String()
	return isValidPluginName(name)
}

// validateCapability validates plugin capability strings
func validateCapability(fl validator.FieldLevel) bool {
	capability := fl.Field().String()
	validCapabilities := []string{
		string(CapabilityGenerate),
		string(CapabilityValidate),
		string(CapabilityTransform),
		string(CapabilityAnalyze),
		string(CapabilityMigrate),
		string(CapabilityTest),
		string(CapabilityDocument),
	}

	for _, valid := range validCapabilities {
		if capability == valid {
			return true
		}
	}
	return false
}

// isValidPluginName checks if a plugin name is valid
func isValidPluginName(name string) bool {
	if name == "" {
		return false
	}
	// Plugin names can contain alphanumeric, hyphens, and underscores
	re := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	return re.MatchString(name)
}

// ValidateVersionCompatibility checks if two versions are compatible
func ValidateVersionCompatibility(required, provided string) error {
	reqVersion, err := semver.NewVersion(required)
	if err != nil {
		return fmt.Errorf("invalid required version: %w", err)
	}

	provVersion, err := semver.NewVersion(provided)
	if err != nil {
		return fmt.Errorf("invalid provided version: %w", err)
	}

	// Check major version compatibility
	if reqVersion.Major() != provVersion.Major() {
		return fmt.Errorf("major version mismatch: required %d, provided %d",
			reqVersion.Major(), provVersion.Major())
	}

	// Check if provided version is at least the required version
	if provVersion.LessThan(reqVersion) {
		return fmt.Errorf("version %s is less than required version %s", provided, required)
	}

	return nil
}

// ValidateDependencies validates plugin dependencies
func ValidateDependencies(plugin ExtendedPlugin, registry PluginRegistry) error {
	deps := plugin.Dependencies()
	if len(deps) == 0 {
		return nil
	}

	for _, dep := range deps {
		depName := dep
		requiredVersion := ""

		// Check if version is specified
		if strings.Contains(dep, "@") {
			parts := strings.Split(dep, "@")
			if len(parts) == 2 {
				depName = parts[0]
				requiredVersion = parts[1]
			}
		}

		// Get the dependency plugin
		depPlugin, err := registry.Get(depName)
		if err != nil {
			return fmt.Errorf("dependency '%s' not found: %w", depName, err)
		}

		// Check version compatibility if specified
		if requiredVersion != "" {
			if err := ValidateVersionCompatibility(requiredVersion, depPlugin.Version()); err != nil {
				return fmt.Errorf("dependency version mismatch for '%s': %w", depName, err)
			}
		}

		// Check for circular dependencies (basic check)
		if depPlugin != nil {
			for _, depDep := range depPlugin.Dependencies() {
				if depDep == plugin.Name() {
					return fmt.Errorf("circular dependency detected: %s -> %s -> %s",
						plugin.Name(), dep, plugin.Name())
				}
			}
		}
	}

	return nil
}

// SchemaBuilder helps build configuration schemas
type SchemaBuilder struct {
	schema ConfigSchema
}

// NewSchemaBuilder creates a new schema builder
func NewSchemaBuilder(description string) *SchemaBuilder {
	return &SchemaBuilder{
		schema: ConfigSchema{
			Description: description,
			Required:    []string{},
			Properties:  make(map[string]PropertySchema),
		},
	}
}

// AddStringProperty adds a string property to the schema
func (sb *SchemaBuilder) AddStringProperty(name, description string, required bool, pattern string) *SchemaBuilder {
	sb.schema.Properties[name] = PropertySchema{
		Type:        "string",
		Description: description,
		Required:    required,
		Pattern:     pattern,
	}
	if required {
		sb.schema.Required = append(sb.schema.Required, name)
	}
	return sb
}

// AddNumberProperty adds a number property to the schema
func (sb *SchemaBuilder) AddNumberProperty(name, description string, required bool, min, max *float64) *SchemaBuilder {
	sb.schema.Properties[name] = PropertySchema{
		Type:        "number",
		Description: description,
		Required:    required,
		Min:         min,
		Max:         max,
	}
	if required {
		sb.schema.Required = append(sb.schema.Required, name)
	}
	return sb
}

// AddBooleanProperty adds a boolean property to the schema
func (sb *SchemaBuilder) AddBooleanProperty(name, description string, required bool, defaultValue bool) *SchemaBuilder {
	sb.schema.Properties[name] = PropertySchema{
		Type:        "boolean",
		Description: description,
		Required:    required,
		Default:     defaultValue,
	}
	if required {
		sb.schema.Required = append(sb.schema.Required, name)
	}
	return sb
}

// AddEnumProperty adds an enum property to the schema
func (sb *SchemaBuilder) AddEnumProperty(name, description string, required bool, values []interface{}) *SchemaBuilder {
	sb.schema.Properties[name] = PropertySchema{
		Type:        "string",
		Description: description,
		Required:    required,
		Enum:        values,
	}
	if required {
		sb.schema.Required = append(sb.schema.Required, name)
	}
	return sb
}

// Build returns the constructed schema
func (sb *SchemaBuilder) Build() ConfigSchema {
	return sb.schema
}
