package parser

import (
	"fmt"
	"strings"
	"unicode"
)

// ParseAnnotations extracts and parses all directive comments from a comment slice
//
// It processes each comment line looking for directives matching @name: value format
// Groups results by directive type into AnnotationSet
// Returns nil if no directives found (backwards compatible)
//
// Args:
//
//	comments: []string of comment lines from StructDefinition.Comments
//
// Returns:
//
//	*AnnotationSet: Grouped annotations by type, or nil if none found
//	error: If validation fails (never returns partial results)
//
// Example:
//
//	comments := []string{"// @model: User", "// @table: users"}
//	annSet, err := ParseAnnotations(comments)
//	if err != nil {
//	    return fmt.Errorf("invalid annotations: %w", err)
//	}
func ParseAnnotations(comments []string) (*AnnotationSet, error) {
	if len(comments) == 0 {
		return nil, nil
	}

	annotations := &AnnotationSet{
		HTTP:   []*Annotation{},
		Policy: []*Annotation{},
	}

	for lineNum, line := range comments {
		ann, err := parseAnnotation(line, lineNum)
		if err != nil {
			return nil, err
		}

		if ann == nil {
			continue // Not a directive
		}

		// Validate annotation
		if err := ValidateAnnotation(ann); err != nil {
			return nil, err
		}

		// Group by type
		switch ann.Name {
		case "model":
			if annotations.Model != nil {
				return nil, fmt.Errorf("line %d: duplicate @model directive (already defined at line %d)",
					lineNum, annotations.Model.LineNumber)
			}
			annotations.Model = ann
		case "table":
			if annotations.Table != nil {
				return nil, fmt.Errorf("line %d: duplicate @table directive (already defined at line %d)",
					lineNum, annotations.Table.LineNumber)
			}
			annotations.Table = ann
		case "http":
			annotations.HTTP = append(annotations.HTTP, ann)
		case "policy":
			annotations.Policy = append(annotations.Policy, ann)
		}
	}

	// Return nil if empty (backwards compatible)
	if annotations.Count() == 0 {
		return nil, nil
	}

	return annotations, nil
}

// parseAnnotation parses a single comment line for a directive
//
// Returns nil (no error) if line is not a directive
// Returns error if line looks like a directive but is malformed
//
// Format: @name: value [key=value ...]
// Note: The "//" prefix is already removed by extractComments()
//
// Example:
//
//	"@model: User" → Annotation{Name: "model", Value: "User"}
//	"@table: users schema=public" → Annotation{Name: "table", Value: "users schema=public", Properties: {...}}
//	"not a directive" → nil (no error)
//	"@bad syntax" → error
func parseAnnotation(line string, lineNum int) (*Annotation, error) {
	// Preserve original line for Raw field
	originalLine := line

	// Trim whitespace
	line = strings.TrimSpace(line)

	// Check if it's a directive (starts with @)
	if !strings.HasPrefix(line, "@") {
		return nil, nil
	}

	// Extract directive name and rest
	// Format: @name: value or @name=value
	rest := strings.TrimPrefix(line, "@")

	// Find separator (: or =)
	var name, value string
	separatorIdx := -1
	for i, ch := range rest {
		if ch == ':' || ch == '=' {
			separatorIdx = i
			break
		}
	}

	if separatorIdx == -1 {
		// Malformed: @something without separator
		return nil, fmt.Errorf("line %d: invalid directive syntax: missing ':' after @%s",
			lineNum, rest)
	}

	name = strings.TrimSpace(rest[:separatorIdx])
	value = strings.TrimSpace(rest[separatorIdx+1:])

	// Normalize name to lowercase
	name = strings.ToLower(name)

	// Validate directive name
	if !isValidDirectiveName(name) {
		return nil, fmt.Errorf("line %d: unknown directive @%s (expected @model, @table, @http, or @policy)",
			lineNum, name)
	}

	// Value cannot be empty
	if value == "" {
		return nil, fmt.Errorf("line %d: @%s directive requires a value", lineNum, name)
	}

	// Parse properties
	properties := parseProperties(value)

	return &Annotation{
		Name:       name,
		Value:      value,
		Properties: properties,
		Raw:        originalLine,
		LineNumber: lineNum,
	}, nil
}

// parseProperties extracts key=value pairs from a directive value
//
// Handles multiple formats:
//
//	"users" → {} (no properties)
//	"users schema=public" → {"schema": "public"}
//	"users schema=public pk=id" → {"schema": "public", "pk": "id"}
//	"GET /api/users" → {} (path not a property)
//	"method=GET path=/api/users" → {"method": "GET", "path": "/api/users"}
//
// Rules:
//   - Split on whitespace or comma
//   - Property format: key=value
//   - Key: alphanumeric + underscore
//   - Value: any non-whitespace
//   - Ignore non-property tokens (like paths)
func parseProperties(value string) map[string]string {
	props := make(map[string]string)

	// Split on whitespace/comma
	tokens := strings.FieldsFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || r == ','
	})

	for _, token := range tokens {
		if !strings.Contains(token, "=") {
			continue // Not a property
		}

		parts := strings.SplitN(token, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		// Validate key
		if key == "" || !isValidPropertyKey(key) {
			continue // Skip invalid keys
		}

		// Skip empty values
		if val == "" {
			continue
		}

		props[key] = val
	}

	return props
}

// ValidateAnnotation checks annotation validity and returns descriptive errors
//
// Validates:
//   - Name is one of: model, table, http, policy
//   - Value is not empty
//   - Properties have valid keys (alphanumeric + underscore)
//   - Properties have non-empty values
//
// Returns error with line number and suggestion for fix
func ValidateAnnotation(ann *Annotation) error {
	if ann == nil {
		return fmt.Errorf("annotation cannot be nil")
	}

	// Validate name
	if !isValidDirectiveName(ann.Name) {
		return fmt.Errorf("line %d: invalid directive @%s: must be one of @model, @table, @http, @policy",
			ann.LineNumber, ann.Name)
	}

	// Validate value
	if strings.TrimSpace(ann.Value) == "" {
		return fmt.Errorf("line %d: @%s directive requires a non-empty value",
			ann.LineNumber, ann.Name)
	}

	// Validate properties
	for key, val := range ann.Properties {
		if !isValidPropertyKey(key) {
			return fmt.Errorf("line %d: invalid property key '%s': must be alphanumeric and underscore only",
				ann.LineNumber, key)
		}
		if val == "" {
			return fmt.Errorf("line %d: property '%s' has empty value",
				ann.LineNumber, key)
		}
	}

	return nil
}

// isValidDirectiveName checks if name is one of the four allowed directives
func isValidDirectiveName(name string) bool {
	switch strings.ToLower(name) {
	case "model", "table", "http", "policy":
		return true
	default:
		return false
	}
}

// isValidPropertyKey validates property key format (alphanumeric + underscore)
func isValidPropertyKey(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return true
}
