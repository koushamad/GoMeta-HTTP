package admin

import (
	"fmt"
	"strings"

	"github.com/kousha/gometa/modules/parser"
)

// GenerateAdminMetadata generates admin metadata from an enriched struct
func GenerateAdminMetadata(enrichedStruct *parser.EnrichedStruct, config *AdminConfig) (*AdminMetadata, error) {
	if enrichedStruct == nil || enrichedStruct.StructDefinition == nil {
		return nil, fmt.Errorf("invalid enriched struct")
	}

	structDef := enrichedStruct.StructDefinition

	// Get description from first comment
	description := ""
	if len(structDef.Comments) > 0 {
		description = structDef.Comments[0]
	}

	metadata := &AdminMetadata{
		EntityName:  structDef.Name,
		TableName:   toSnakeCase(structDef.Name),
		PluralName:  pluralize(structDef.Name),
		Description: description,
		Fields:      make([]FieldMetadata, 0),
		Actions:     make([]ActionMetadata, 0),
	}

	// Process fields
	for _, field := range enrichedStruct.EnrichedFields {
		fieldMeta := generateFieldMetadata(field, config)
		if fieldMeta != nil {
			metadata.Fields = append(metadata.Fields, *fieldMeta)
		}
	}

	// Generate relationships if enabled
	if config.IncludeRelationships {
		metadata.Relationships = generateRelationships(enrichedStruct, metadata.Fields)
	}

	// Generate actions if enabled
	if config.IncludeActions {
		metadata.Actions = generateStandardActions(metadata.EntityName, metadata.TableName)
	}

	// Extract validation rules if enabled
	if config.IncludeValidation {
		metadata.ValidationRules = extractValidationRules(metadata.Fields)
	}

	// Set default sort (typically ID or CreatedAt descending)
	if sortField := findDefaultSortField(metadata.Fields); sortField != "" {
		metadata.SortField = sortField
		metadata.SortOrder = "desc"
	}

	return metadata, nil
}

// generateFieldMetadata generates metadata for a single field
func generateFieldMetadata(field *parser.EnrichedField, config *AdminConfig) *FieldMetadata {
	tags := field.Tags

	// Skip fields with json:"-"
	if tags["json"] == "-" {
		return nil
	}

	// Determine JSON name
	jsonName := field.Name
	if jsonTag := tags["json"]; jsonTag != "" && jsonTag != "-" {
		// Parse JSON tag (format: "name,omitempty")
		parts := strings.Split(jsonTag, ",")
		if len(parts) > 0 && parts[0] != "" {
			jsonName = parts[0]
		}
	}

	// Infer widget
	widget := InferWidget(field, config)

	// Extract options for select/radio fields
	var options []FieldOption
	if widget == WidgetSelect || widget == WidgetRadio {
		options = ExtractFieldOptions(field)
	}

	// Check if this is a relationship field
	var relationship *RelationshipRef
	if isRelationshipField(field) {
		relationship = &RelationshipRef{
			Name:         field.Name,
			TargetEntity: extractTargetEntity(field.Type),
			DisplayField: "name", // Default display field
		}
	}

	// Get description from first comment
	description := ""
	if len(field.Comments) > 0 {
		description = field.Comments[0]
	}

	fieldMeta := &FieldMetadata{
		Name:         field.Name,
		Type:         field.Type,
		JSONName:     jsonName,
		Label:        formatLabel(field.Name),
		Description:  description,
		Widget:       widget,
		Required:     IsRequired(field),
		ReadOnly:     IsReadOnly(field),
		Sortable:     IsSortable(field),
		Searchable:   IsSearchable(field),
		Filterable:   IsFilterable(field),
		Options:      options,
		Relationship: relationship,
	}

	// Set display configuration
	setDisplayConfiguration(fieldMeta, tags)

	// Extract validation constraints
	extractValidationConstraints(fieldMeta, tags)

	return fieldMeta
}

// setDisplayConfiguration sets display configuration for a field
func setDisplayConfiguration(field *FieldMetadata, tags map[string]string) {
	// Check for explicit admin:show tags
	if showTag := tags["admin:show"]; showTag != "" {
		parts := strings.Split(showTag, ",")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			switch part {
			case "list":
				field.ShowInList = true
			case "detail":
				field.ShowInDetail = true
			case "create":
				field.ShowInCreate = true
			case "edit":
				field.ShowInEdit = true
			case "all":
				field.ShowInList = true
				field.ShowInDetail = true
				field.ShowInCreate = true
				field.ShowInEdit = true
			}
		}
	} else {
		// Default behavior based on field properties
		if field.ReadOnly {
			field.ShowInList = true
			field.ShowInDetail = true
			field.ShowInCreate = false
			field.ShowInEdit = false
		} else {
			field.ShowInList = !isLargeField(field.Widget)
			field.ShowInDetail = true
			field.ShowInCreate = true
			field.ShowInEdit = true
		}

		// Special cases
		if field.Name == "ID" {
			field.ShowInList = true
			field.ShowInDetail = true
			field.ShowInCreate = false
			field.ShowInEdit = false
		}

		if field.Widget == WidgetPassword {
			field.ShowInList = false
			field.ShowInDetail = false
			field.ShowInCreate = true
			field.ShowInEdit = true
		}
	}
}

// isLargeField checks if a field is a large field (not suitable for list view)
func isLargeField(widget WidgetType) bool {
	return widget == WidgetTextArea || widget == WidgetRichText || widget == WidgetJSON
}

// extractValidationConstraints extracts validation constraints from tags
func extractValidationConstraints(field *FieldMetadata, tags map[string]string) {
	validators := tags["validate"]
	if validators == "" {
		return
	}

	// Parse validators
	parts := strings.Split(validators, ",")
	field.Validators = make([]string, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		field.Validators = append(field.Validators, part)

		// Extract specific constraints
		if strings.HasPrefix(part, "min=") {
			if field.Type == "string" {
				// String min length
				if val := extractIntValue(part, "min="); val != nil {
					field.MinLength = val
				}
			} else {
				// Numeric min value
				if val := extractFloatValue(part, "min="); val != nil {
					field.MinValue = val
				}
			}
		} else if strings.HasPrefix(part, "max=") {
			if field.Type == "string" {
				// String max length
				if val := extractIntValue(part, "max="); val != nil {
					field.MaxLength = val
				}
			} else {
				// Numeric max value
				if val := extractFloatValue(part, "max="); val != nil {
					field.MaxValue = val
				}
			}
		} else {
			// Check for regexp pattern
			pattern := strings.TrimPrefix(part, "regexp=")
			if pattern != part {
				// Prefix was found and removed
				field.Pattern = pattern
			}
		}
	}
}

// extractIntValue extracts an integer value from a validator string
func extractIntValue(validator string, prefix string) *int {
	valueStr := strings.TrimPrefix(validator, prefix)
	var value int
	if _, err := fmt.Sscanf(valueStr, "%d", &value); err == nil {
		return &value
	}
	return nil
}

// extractFloatValue extracts a float value from a validator string
func extractFloatValue(validator string, prefix string) *float64 {
	valueStr := strings.TrimPrefix(validator, prefix)
	var value float64
	if _, err := fmt.Sscanf(valueStr, "%f", &value); err == nil {
		return &value
	}
	return nil
}

// generateRelationships generates relationship metadata
func generateRelationships(enrichedStruct *parser.EnrichedStruct, fields []FieldMetadata) []RelationshipMetadata {
	relationships := make([]RelationshipMetadata, 0)

	for _, field := range fields {
		if field.Relationship == nil {
			continue
		}

		// Determine relationship type
		relType := RelationBelongsTo
		cardinality := "one"

		if isSliceType(field.Type) {
			relType = RelationHasMany
			cardinality = "many"
		}

		relationship := RelationshipMetadata{
			Name:         field.Relationship.Name,
			Type:         relType,
			TargetEntity: field.Relationship.TargetEntity,
			DisplayField: field.Relationship.DisplayField,
			SearchFields: []string{field.Relationship.DisplayField},
			SortField:    field.Relationship.DisplayField,
			Cardinality:  cardinality,
		}

		// Find foreign key field
		if relType == RelationBelongsTo {
			fkField := field.Name + "ID"
			for _, f := range fields {
				if f.Name == fkField {
					relationship.ForeignKey = f.JSONName
					break
				}
			}
		}

		relationships = append(relationships, relationship)
	}

	return relationships
}

// extractTargetEntity extracts the target entity name from a field type
func extractTargetEntity(fieldType string) string {
	// Remove pointer
	fieldType = strings.TrimPrefix(fieldType, "*")

	// Remove slice
	fieldType = strings.TrimPrefix(fieldType, "[]")

	// Remove pointer again (for []*Type)
	fieldType = strings.TrimPrefix(fieldType, "*")

	// Remove package prefix if present
	if idx := strings.LastIndex(fieldType, "."); idx != -1 {
		fieldType = fieldType[idx+1:]
	}

	return fieldType
}

// extractValidationRules extracts validation rules from fields
func extractValidationRules(fields []FieldMetadata) []ValidationRule {
	rules := make([]ValidationRule, 0)

	for _, field := range fields {
		if len(field.Validators) > 0 {
			rules = append(rules, ValidationRule{
				Field: field.JSONName,
				Rules: field.Validators,
			})
		}
	}

	return rules
}

// findDefaultSortField finds a suitable default sort field
func findDefaultSortField(fields []FieldMetadata) string {
	// Prefer CreatedAt or UpdatedAt
	for _, field := range fields {
		nameLower := strings.ToLower(field.Name)
		if nameLower == "createdat" || nameLower == "created_at" {
			return field.JSONName
		}
	}

	// Fallback to ID
	for _, field := range fields {
		if field.Name == "ID" || field.Name == "Id" {
			return field.JSONName
		}
	}

	return ""
}

// toSnakeCase converts CamelCase to snake_case
func toSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	var result []rune
	for i, r := range s {
		if i > 0 && isUpper(r) {
			result = append(result, '_')
		}
		result = append(result, toLower(r))
	}

	return string(result)
}

// pluralize returns the plural form of a word (simple implementation)
func pluralize(word string) string {
	if word == "" {
		return ""
	}

	// Simple pluralization rules
	if strings.HasSuffix(word, "y") && len(word) > 1 {
		// Check if the letter before 'y' is not a vowel
		if !isVowel(rune(word[len(word)-2])) {
			return word[:len(word)-1] + "ies"
		}
	}

	if strings.HasSuffix(word, "s") || strings.HasSuffix(word, "x") ||
		strings.HasSuffix(word, "z") || strings.HasSuffix(word, "ch") ||
		strings.HasSuffix(word, "sh") {
		return word + "es"
	}

	return word + "s"
}

// isUpper checks if a rune is uppercase
func isUpper(r rune) bool {
	return r >= 'A' && r <= 'Z'
}

// toLower converts a rune to lowercase
func toLower(r rune) rune {
	if isUpper(r) {
		return r + ('a' - 'A')
	}
	return r
}

// isVowel checks if a rune is a vowel
func isVowel(r rune) bool {
	vowels := "aeiouAEIOU"
	return strings.ContainsRune(vowels, r)
}
