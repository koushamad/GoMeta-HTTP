package commandreg

import (
	"strings"
	"unicode"
)

// toSnakeCase converts CamelCase to snake_case
func toSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	var result []rune
	for i, r := range s {
		if i > 0 && isUpper(r) && (i+1 < len(s) && !isUpper(rune(s[i+1])) || i > 0 && !isUpper(rune(s[i-1]))) {
			result = append(result, '_')
		}
		result = append(result, toLower(r))
	}

	return string(result)
}

// toCamelCase converts snake_case or kebab-case to CamelCase
func toCamelCase(s string) string {
	if s == "" {
		return ""
	}

	// Split on underscore or hyphen
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-'
	})

	var result strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		// Capitalize first letter, lowercase the rest
		result.WriteString(strings.ToUpper(part[:1]))
		if len(part) > 1 {
			result.WriteString(strings.ToLower(part[1:]))
		}
	}

	return result.String()
}

// toLowerCamelCase converts to camelCase (first letter lowercase)
func toLowerCamelCase(s string) string {
	camel := toCamelCase(s)
	if camel == "" {
		return ""
	}
	return strings.ToLower(camel[:1]) + camel[1:]
}

// isUpper checks if a rune is uppercase
func isUpper(r rune) bool {
	return unicode.IsUpper(r)
}

// toLower converts a rune to lowercase
func toLower(r rune) rune {
	return unicode.ToLower(r)
}

// escapeString escapes quotes in a string for code generation
func escapeString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}

// joinStrings joins strings with comma and quotes for code generation
func joinStrings(items []string) string {
	if len(items) == 0 {
		return ""
	}

	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = `"` + escapeString(item) + `"`
	}

	return strings.Join(quoted, ", ")
}
