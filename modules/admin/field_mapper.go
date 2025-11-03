package admin

import (
	"strconv"
	"strings"

	"github.com/kousha/gometa/modules/parser"
)

// InferWidget determines the appropriate UI widget for a field
func InferWidget(field *parser.EnrichedField, config *AdminConfig) WidgetType {
	// 1. Check for explicit widget annotation
	tags := field.Tags
	if widget := tags["admin:widget"]; widget != "" {
		return WidgetType(widget)
	}

	// 2. Check custom mappers
	for _, mapper := range config.CustomFieldMappers {
		if mapper.CanHandle(field.Type, tags) {
			return mapper.MapWidget(field.Type, tags)
		}
	}

	// 3. Check validation tags for hints
	validators := tags["validate"]
	if strings.Contains(validators, "email") {
		return WidgetEmail
	}
	if strings.Contains(validators, "url") {
		return WidgetURL
	}

	// 4. Check for relationships (foreign keys)
	if isRelationshipField(field) {
		if isSliceType(field.Type) {
			return WidgetMultiSelect
		}
		return WidgetReference
	}

	// 5. Check JSON tag for special cases
	jsonTag := tags["json"]
	if jsonTag == "-" {
		return "" // Skip this field
	}

	// 6. Check field name hints
	fieldNameLower := strings.ToLower(field.Name)
	if strings.Contains(fieldNameLower, "password") || strings.HasSuffix(fieldNameLower, "pwd") {
		return WidgetPassword
	}
	if strings.Contains(fieldNameLower, "email") {
		return WidgetEmail
	}
	if strings.Contains(fieldNameLower, "url") || strings.Contains(fieldNameLower, "website") || strings.Contains(fieldNameLower, "link") {
		return WidgetURL
	}
	if strings.Contains(fieldNameLower, "image") || strings.Contains(fieldNameLower, "avatar") || strings.Contains(fieldNameLower, "photo") {
		return WidgetImage
	}
	if strings.Contains(fieldNameLower, "file") {
		return WidgetFile
	}
	if strings.Contains(fieldNameLower, "bio") || strings.Contains(fieldNameLower, "description") || strings.Contains(fieldNameLower, "content") {
		return WidgetTextArea
	}

	// 7. Map Go type to widget
	widget := mapGoTypeToWidget(field.Type, config)
	if widget != "" {
		return widget
	}

	// 8. Check validation for textarea hint (max length > 100)
	if maxTag := tags["validate:max"]; maxTag != "" {
		if max, err := strconv.Atoi(maxTag); err == nil && max > 100 {
			return WidgetTextArea
		}
	}

	// Default to text
	return WidgetText
}

// mapGoTypeToWidget maps a Go type to a widget
func mapGoTypeToWidget(goType string, config *AdminConfig) WidgetType {
	// Check default widgets first
	if widget, ok := config.DefaultWidgets[goType]; ok {
		return widget
	}

	// Handle pointer types
	if strings.HasPrefix(goType, "*") {
		return mapGoTypeToWidget(strings.TrimPrefix(goType, "*"), config)
	}

	// Handle slice types
	if strings.HasPrefix(goType, "[]") {
		elemType := strings.TrimPrefix(goType, "[]")
		if elemType == "byte" {
			return WidgetFile
		}
		// For other slices, use multiselect if it's a reference type
		if isStructType(elemType) {
			return WidgetMultiSelect
		}
		return WidgetJSON
	}

	// Handle map types
	if strings.HasPrefix(goType, "map[") {
		return WidgetJSON
	}

	// Handle struct types
	if isStructType(goType) {
		return WidgetJSON
	}

	// Default to text for unknown types
	return WidgetText
}

// isRelationshipField checks if a field represents a relationship
func isRelationshipField(field *parser.EnrichedField) bool {
	// Check if field type is a struct (not a primitive)
	if isStructType(field.Type) && field.Type != "time.Time" {
		return true
	}

	// Check if field type is a slice of structs
	if strings.HasPrefix(field.Type, "[]") {
		elemType := strings.TrimPrefix(field.Type, "[]")
		if strings.HasPrefix(elemType, "*") {
			elemType = strings.TrimPrefix(elemType, "*")
		}
		if isStructType(elemType) && elemType != "time.Time" {
			return true
		}
	}

	// Check if field type is a pointer to struct
	if strings.HasPrefix(field.Type, "*") {
		elemType := strings.TrimPrefix(field.Type, "*")
		if isStructType(elemType) && elemType != "time.Time" {
			return true
		}
	}

	return false
}

// isStructType checks if a type is a struct
func isStructType(goType string) bool {
	// Remove pointer prefix
	goType = strings.TrimPrefix(goType, "*")

	// Primitive types
	primitives := map[string]bool{
		"string": true, "int": true, "int8": true, "int16": true, "int32": true, "int64": true,
		"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
		"float32": true, "float64": true, "bool": true, "byte": true, "rune": true,
		"interface{}": true, "any": true,
	}

	if primitives[goType] {
		return false
	}

	// If it starts with lowercase, it's not exported (probably a primitive or builtin)
	if len(goType) > 0 && goType[0] >= 'a' && goType[0] <= 'z' {
		return false
	}

	// If it contains a dot, it's a qualified type (likely a struct from another package)
	if strings.Contains(goType, ".") {
		return true
	}

	// If it starts with uppercase, assume it's a struct
	return len(goType) > 0 && goType[0] >= 'A' && goType[0] <= 'Z'
}

// isSliceType checks if a type is a slice
func isSliceType(goType string) bool {
	return strings.HasPrefix(goType, "[]")
}

// parseTags parses struct field tags into a map
func parseTags(tag string) map[string]string {
	tags := make(map[string]string)
	if tag == "" {
		return tags
	}

	// Parse tag string (format: `key:"value" key2:"value2"`)
	parts := strings.Split(tag, " ")
	for _, part := range parts {
		if part == "" {
			continue
		}

		// Find the colon
		colonIdx := strings.Index(part, ":")
		if colonIdx == -1 {
			continue
		}

		key := part[:colonIdx]
		value := part[colonIdx+1:]

		// Remove quotes
		value = strings.Trim(value, `"`)
		value = strings.Trim(value, "`")

		tags[key] = value
	}

	return tags
}

// ExtractFieldOptions extracts options for select/radio fields
func ExtractFieldOptions(field *parser.EnrichedField) []FieldOption {
	tags := field.Tags

	// Check for oneof validator
	validators := tags["validate"]
	if strings.Contains(validators, "oneof=") {
		return extractOneOfOptions(validators)
	}

	// Check for enum annotation
	if enumTag := tags["admin:enum"]; enumTag != "" {
		return parseEnumTag(enumTag)
	}

	return nil
}

// extractOneOfOptions extracts options from oneof validator
func extractOneOfOptions(validators string) []FieldOption {
	// Find oneof= part
	parts := strings.Split(validators, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "oneof=") {
			values := strings.TrimPrefix(part, "oneof=")
			valueList := strings.Split(values, " ")

			options := make([]FieldOption, 0, len(valueList))
			for _, value := range valueList {
				value = strings.TrimSpace(value)
				if value == "" {
					continue
				}
				options = append(options, FieldOption{
					Value: value,
					Label: formatLabel(value),
				})
			}
			return options
		}
	}

	return nil
}

// parseEnumTag parses the admin:enum tag
func parseEnumTag(enumTag string) []FieldOption {
	values := strings.Split(enumTag, ",")
	options := make([]FieldOption, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		// Check if value contains label (format: "value:label")
		if strings.Contains(value, ":") {
			parts := strings.SplitN(value, ":", 2)
			options = append(options, FieldOption{
				Value: strings.TrimSpace(parts[0]),
				Label: strings.TrimSpace(parts[1]),
			})
		} else {
			options = append(options, FieldOption{
				Value: value,
				Label: formatLabel(value),
			})
		}
	}

	return options
}

// formatLabel formats a value as a display label
func formatLabel(value string) string {
	// Convert snake_case or kebab-case to Title Case
	value = strings.ReplaceAll(value, "_", " ")
	value = strings.ReplaceAll(value, "-", " ")

	// Capitalize first letter of each word
	words := strings.Split(value, " ")
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
		}
	}

	return strings.Join(words, " ")
}

// IsReadOnly determines if a field should be read-only
func IsReadOnly(field *parser.EnrichedField) bool {
	tags := field.Tags

	// Check for explicit admin:read_only tag
	if tags["admin:read_only"] == "true" || tags["admin"] == "read_only" {
		return true
	}

	// Check for json:"-" (field is not exported)
	if tags["json"] == "-" {
		return true
	}

	// Common read-only field names
	fieldNameLower := strings.ToLower(field.Name)
	if fieldNameLower == "id" || strings.HasSuffix(fieldNameLower, "id") && len(field.Name) > 2 {
		// ID fields are typically read-only, except for foreign keys
		if !strings.HasSuffix(fieldNameLower, "_id") && fieldNameLower != "id" {
			return false // Foreign keys are not read-only
		}
		if fieldNameLower == "id" {
			return true // Primary key is read-only
		}
	}

	if strings.HasSuffix(fieldNameLower, "createdat") || strings.HasSuffix(fieldNameLower, "updatedat") {
		return true
	}

	if strings.HasSuffix(fieldNameLower, "deletedat") {
		return true
	}

	return false
}

// IsRequired determines if a field is required
func IsRequired(field *parser.EnrichedField) bool {
	tags := field.Tags

	// Check for required validator
	validators := tags["validate"]
	if strings.Contains(validators, "required") {
		return true
	}

	// Check for explicit admin:required tag
	if tags["admin:required"] == "true" {
		return true
	}

	return false
}

// IsSortable determines if a field is sortable
func IsSortable(field *parser.EnrichedField) bool {
	// Most primitive types are sortable
	sortableTypes := map[string]bool{
		"string": true, "int": true, "int8": true, "int16": true, "int32": true, "int64": true,
		"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
		"float32": true, "float64": true, "bool": true, "time.Time": true,
	}

	return sortableTypes[field.Type]
}

// IsSearchable determines if a field is searchable
func IsSearchable(field *parser.EnrichedField) bool {
	// String fields and text fields are searchable
	if field.Type == "string" {
		return true
	}

	return false
}

// IsFilterable determines if a field is filterable
func IsFilterable(field *parser.EnrichedField) bool {
	// Most fields are filterable except large text fields
	tags := field.Tags

	// Check if it's a textarea (not filterable)
	widget := InferWidget(field, DefaultAdminConfig())
	if widget == WidgetTextArea || widget == WidgetRichText || widget == WidgetJSON {
		return false
	}

	// Check if field has oneof validator (filterable by options)
	validators := tags["validate"]
	if strings.Contains(validators, "oneof=") {
		return true
	}

	// Primitive types are filterable
	filterableTypes := map[string]bool{
		"string": true, "int": true, "int8": true, "int16": true, "int32": true, "int64": true,
		"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
		"float32": true, "float64": true, "bool": true, "time.Time": true,
	}

	return filterableTypes[field.Type]
}
