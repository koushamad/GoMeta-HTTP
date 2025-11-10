package parser

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/kousha/gometa/errors"
)

// TagParser handles struct tag parsing and validation
type TagParser struct {
	// SupportedKeys are the tag keys this parser recognizes
	SupportedKeys []string
}

// NewTagParser creates a new tag parser
func NewTagParser() *TagParser {
	return &TagParser{
		SupportedKeys: []string{
			"json", "db", "validate", "xml", "yaml", "form", "binding",
			"gorm", "sql", "bson", "toml", "mapstructure", "protobuf",
		},
	}
}

// TagInfo contains parsed tag information with metadata
type TagInfo struct {
	// Key is the tag key (e.g., "json", "db")
	Key string

	// Value is the complete tag value
	Value string

	// Options are parsed options from the tag value
	// For "json:name,omitempty" -> Options = ["name", "omitempty"]
	Options []string

	// PrimaryValue is the first option (usually the field name)
	PrimaryValue string

	// Flags are boolean flags in the tag (omitempty, omitzero, etc.)
	Flags map[string]bool
}

// ParseTagString parses a complete tag string and returns all tags
// Input: `json:"name,omitempty" db:"user_name" validate:"required"`
// Output: map of TagInfo for each key
func ParseTagString(tagStr string) (map[string]*TagInfo, error) {
	if tagStr == "" {
		return make(map[string]*TagInfo), nil
	}

	// Use reflect.StructTag for robust parsing
	tag := reflect.StructTag(tagStr)

	result := make(map[string]*TagInfo)

	// Split by space to get all tag keys
	parts := strings.Fields(tagStr)
	for _, part := range parts {
		// Extract key before colon
		colonIdx := strings.Index(part, ":")
		if colonIdx == -1 {
			continue
		}

		key := part[:colonIdx]
		value, ok := tag.Lookup(key)
		if !ok {
			continue
		}

		tagInfo, err := ParseSingleTag(key, value)
		if err != nil {
			return nil, errors.WrapInternal(err, "failed to parse tag").
				WithContext("tag_key", key).
				WithModule("parser").
				WithOperation("ParseTagString")
		}

		result[key] = tagInfo
	}

	return result, nil
}

// ParseSingleTag parses a single tag key-value pair
// Input: key="json", value="name,omitempty"
// Output: TagInfo with parsed options
func ParseSingleTag(key, value string) (*TagInfo, error) {
	if key == "" {
		return nil, errors.NewInvalidInput("tag key", "cannot be empty").
			WithModule("parser").
			WithOperation("ParseSingleTag")
	}

	info := &TagInfo{
		Key:   key,
		Value: value,
		Flags: make(map[string]bool),
	}

	// Split value by comma to get options
	if value != "" {
		info.Options = strings.Split(value, ",")

		// First option is usually the primary value (field name)
		if len(info.Options) > 0 {
			info.PrimaryValue = strings.TrimSpace(info.Options[0])
		}

		// Parse flags from remaining options
		for i := 1; i < len(info.Options); i++ {
			flag := strings.TrimSpace(info.Options[i])
			if flag != "" {
				info.Flags[flag] = true
			}
		}
	}

	return info, nil
}

// ValidateTag validates tag syntax and semantics
func ValidateTag(key, value string) error {
	if key == "" {
		return errors.NewInvalidInput("tag key", "cannot be empty").
			WithModule("parser").
			WithOperation("ValidateTag")
	}

	// Check for common syntax errors
	if strings.Contains(value, "\"") {
		return errors.NewInvalidInput("tag value", fmt.Sprintf("contains quotes: %s", value)).
			WithContext("tag_key", key).
			WithContext("tag_value", value).
			WithModule("parser").
			WithOperation("ValidateTag")
	}

	// Validate specific tag formats
	switch key {
	case "json":
		return validateJSONTag(value)
	case "db", "gorm", "sql":
		return validateDBTag(value)
	case "validate":
		return validateValidateTag(value)
	}

	return nil
}

// validateJSONTag validates json tag syntax
func validateJSONTag(value string) error {
	if value == "" {
		return nil // Empty is valid (means use field name)
	}

	if value == "-" {
		return nil // "-" means skip this field
	}

	parts := strings.Split(value, ",")
	fieldName := parts[0]

	// Field name validation
	if fieldName != "" && !isValidJSONFieldName(fieldName) {
		return errors.NewInvalidInput("json field name", fieldName).
			WithContext("field_name", fieldName).
			WithModule("parser").
			WithOperation("validateJSONTag")
	}

	// Validate flags
	for i := 1; i < len(parts); i++ {
		flag := strings.TrimSpace(parts[i])
		if !isValidJSONFlag(flag) {
			return errors.NewInvalidInput("json flag", flag).
				WithContext("flag", flag).
				WithModule("parser").
				WithOperation("validateJSONTag")
		}
	}

	return nil
}

// validateDBTag validates database tag syntax
func validateDBTag(value string) error {
	if value == "" {
		return errors.NewInvalidInput("db tag", "cannot be empty").
			WithModule("parser").
			WithOperation("validateDBTag")
	}

	if value == "-" {
		return nil // "-" means skip
	}

	// Basic validation: must be valid identifier
	parts := strings.Split(value, ",")
	columnName := parts[0]

	if !isValidIdentifier(columnName) {
		return errors.NewInvalidInput("database column name", columnName).
			WithContext("column_name", columnName).
			WithModule("parser").
			WithOperation("validateDBTag")
	}

	return nil
}

// validateValidateTag validates validation tag syntax
func validateValidateTag(value string) error {
	if value == "" {
		return nil
	}

	// Validate contains valid validation rules
	// Rules are comma or pipe separated
	rules := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '|'
	})

	for _, rule := range rules {
		rule = strings.TrimSpace(rule)
		if rule == "" {
			continue
		}

		// Check if it's a known validation rule
		if !isValidValidationRule(rule) {
			return errors.NewInvalidInput("validation rule", rule).
				WithContext("rule", rule).
				WithModule("parser").
				WithOperation("validateValidateTag")
		}
	}

	return nil
}

// isValidJSONFieldName checks if field name is valid for JSON
func isValidJSONFieldName(name string) bool {
	if name == "" || name == "-" {
		return true
	}

	// JSON field names can be any string, but we check for common issues
	return !strings.Contains(name, "\"") && !strings.Contains(name, "`")
}

// isValidJSONFlag checks if flag is valid JSON marshal flag
func isValidJSONFlag(flag string) bool {
	validFlags := map[string]bool{
		"omitempty": true,
		"string":    true,
		"omitzero":  true, // Go 1.19+
	}
	return validFlags[flag]
}

// isValidIdentifier checks if string is valid Go identifier
func isValidIdentifier(s string) bool {
	if s == "" {
		return false
	}

	// First character must be letter or underscore
	first := rune(s[0])
	if !isLetter(first) && first != '_' {
		return false
	}

	// Remaining characters must be letter, digit, or underscore
	for _, ch := range s[1:] {
		if !isLetter(ch) && !isDigit(ch) && ch != '_' {
			return false
		}
	}

	return true
}

// isValidValidationRule checks if rule is a known validation rule
func isValidValidationRule(rule string) bool {
	// Common validation rules
	validRules := map[string]bool{
		// Required/Optional
		"required":  true,
		"optional":  true,
		"omitempty": true,

		// String
		"email":    true,
		"url":      true,
		"uuid":     true,
		"alpha":    true,
		"alphanum": true,
		"numeric":  true,

		// Comparison
		"eq":  true,
		"ne":  true,
		"gt":  true,
		"gte": true,
		"lt":  true,
		"lte": true,

		// Length
		"min": true,
		"max": true,
		"len": true,

		// Format
		"datetime": true,
		"date":     true,
		"time":     true,
	}

	// Check for rules with parameters (min=10, max=100, etc.)
	if strings.Contains(rule, "=") {
		parts := strings.SplitN(rule, "=", 2)
		ruleName := strings.TrimSpace(parts[0])
		return validRules[ruleName]
	}

	return validRules[rule]
}

// isLetter checks if rune is a letter
func isLetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

// isDigit checks if rune is a digit
func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

// ExtractTagValue extracts the primary value from a tag
// For "json:name,omitempty" returns "name"
// For "db:user_name" returns "user_name"
func ExtractTagValue(tags map[string]string, key string) string {
	value, ok := tags[key]
	if !ok {
		return ""
	}

	// Split by comma and return first part
	parts := strings.Split(value, ",")
	if len(parts) > 0 {
		return strings.TrimSpace(parts[0])
	}

	return ""
}

// HasTagFlag checks if a tag has a specific flag
// For "json:name,omitempty" HasTagFlag("omitempty") returns true
func HasTagFlag(tags map[string]string, key, flag string) bool {
	value, ok := tags[key]
	if !ok {
		return false
	}

	parts := strings.Split(value, ",")
	for i := 1; i < len(parts); i++ {
		if strings.TrimSpace(parts[i]) == flag {
			return true
		}
	}

	return false
}

// GetTagFlags returns all flags for a tag key
func GetTagFlags(tags map[string]string, key string) []string {
	value, ok := tags[key]
	if !ok {
		return []string{}
	}

	parts := strings.Split(value, ",")
	flags := make([]string, 0, len(parts)-1)

	for i := 1; i < len(parts); i++ {
		flag := strings.TrimSpace(parts[i])
		if flag != "" {
			flags = append(flags, flag)
		}
	}

	return flags
}

// MergeTagInfo merges multiple tag info maps
func MergeTagInfo(maps ...map[string]*TagInfo) map[string]*TagInfo {
	result := make(map[string]*TagInfo)

	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}

	return result
}

// String returns formatted tag info representation
func (ti *TagInfo) String() string {
	return fmt.Sprintf("TagInfo{Key: %s, Value: %s, Flags: %d}",
		ti.Key, ti.Value, len(ti.Flags))
}

// Validate checks TagInfo validity
func (ti *TagInfo) Validate() error {
	if ti.Key == "" {
		return errors.NewInvalidInput("tag key", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	return nil
}

// HasFlag checks if a specific flag is set
func (ti *TagInfo) HasFlag(flag string) bool {
	return ti.Flags[flag]
}

// GetOption returns the option at index, or empty string if not exists
func (ti *TagInfo) GetOption(index int) string {
	if index < 0 || index >= len(ti.Options) {
		return ""
	}
	return ti.Options[index]
}
