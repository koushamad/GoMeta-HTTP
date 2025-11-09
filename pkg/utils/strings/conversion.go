// Package strings provides string manipulation utilities for GoMeta.
//
// This package contains functions for case conversion (camelCase, snake_case,
// kebab-case, PascalCase), pluralization, and other string operations commonly
// needed in code generation and template processing.
package strings

import (
	"strings"
	"unicode"
)

// CaseStyle represents different string casing conventions.
type CaseStyle int

const (
	// CamelCase represents camelCase format (e.g., "userId")
	CamelCase CaseStyle = iota
	// PascalCase represents PascalCase format (e.g., "UserId")
	PascalCase
	// SnakeCase represents snake_case format (e.g., "user_id")
	SnakeCase
	// KebabCase represents kebab-case format (e.g., "user-id")
	KebabCase
	// ScreamingSnakeCase represents SCREAMING_SNAKE_CASE format (e.g., "USER_ID")
	ScreamingSnakeCase
)

// ToCamelCase converts a string to camelCase format.
//
// Example:
//
//	ToCamelCase("user_name") // returns "userName"
//	ToCamelCase("User-Name") // returns "userName"
//	ToCamelCase("USER NAME") // returns "userName"
//	ToCamelCase("") // returns ""
func ToCamelCase(s string) string {
	if s == "" {
		return ""
	}

	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	// First word lowercase, rest capitalized
	result := strings.ToLower(words[0])
	for i := 1; i < len(words); i++ {
		result += capitalize(words[i])
	}

	return result
}

// ToPascalCase converts a string to PascalCase format.
//
// Example:
//
//	ToPascalCase("user_name") // returns "UserName"
//	ToPascalCase("user-name") // returns "UserName"
//	ToPascalCase("USER NAME") // returns "UserName"
//	ToPascalCase("") // returns ""
func ToPascalCase(s string) string {
	if s == "" {
		return ""
	}

	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	var result string
	for _, word := range words {
		result += capitalize(word)
	}

	return result
}

// ToSnakeCase converts a string to snake_case format.
//
// Example:
//
//	ToSnakeCase("userName") // returns "user_name"
//	ToSnakeCase("UserName") // returns "user_name"
//	ToSnakeCase("user-name") // returns "user_name"
//	ToSnakeCase("") // returns ""
func ToSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	var result []string
	for _, word := range words {
		result = append(result, strings.ToLower(word))
	}

	return strings.Join(result, "_")
}

// ToKebabCase converts a string to kebab-case format.
//
// Example:
//
//	ToKebabCase("userName") // returns "user-name"
//	ToKebabCase("UserName") // returns "user-name"
//	ToKebabCase("user_name") // returns "user-name"
//	ToKebabCase("") // returns ""
func ToKebabCase(s string) string {
	if s == "" {
		return ""
	}

	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	var result []string
	for _, word := range words {
		result = append(result, strings.ToLower(word))
	}

	return strings.Join(result, "-")
}

// ToScreamingSnakeCase converts a string to SCREAMING_SNAKE_CASE format.
//
// Example:
//
//	ToScreamingSnakeCase("userName") // returns "USER_NAME"
//	ToScreamingSnakeCase("UserName") // returns "USER_NAME"
//	ToScreamingSnakeCase("user-name") // returns "USER_NAME"
//	ToScreamingSnakeCase("") // returns ""
func ToScreamingSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	var result []string
	for _, word := range words {
		result = append(result, strings.ToUpper(word))
	}

	return strings.Join(result, "_")
}

// ConvertCase converts a string to the specified case style.
//
// Example:
//
//	ConvertCase("user_name", PascalCase) // returns "UserName"
//	ConvertCase("UserName", SnakeCase)   // returns "user_name"
//	ConvertCase("userName", KebabCase)   // returns "user-name"
func ConvertCase(s string, targetCase CaseStyle) string {
	switch targetCase {
	case CamelCase:
		return ToCamelCase(s)
	case PascalCase:
		return ToPascalCase(s)
	case SnakeCase:
		return ToSnakeCase(s)
	case KebabCase:
		return ToKebabCase(s)
	case ScreamingSnakeCase:
		return ToScreamingSnakeCase(s)
	default:
		return s
	}
}

// splitWords splits a string into words based on common delimiters and case changes.
// Handles: underscores, hyphens, spaces, and camelCase/PascalCase transitions.
func splitWords(s string) []string {
	if s == "" {
		return []string{}
	}

	var words []string
	var currentWord strings.Builder

	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]

		// Split on common delimiters
		if r == '_' || r == '-' || r == ' ' || r == '.' {
			if currentWord.Len() > 0 {
				words = append(words, currentWord.String())
				currentWord.Reset()
			}
			continue
		}

		// Split on case transitions (camelCase or PascalCase)
		if i > 0 && unicode.IsUpper(r) {
			prevRune := runes[i-1]
			// Split if:
			// 1. Previous char is lowercase (userID -> user, ID)
			// 2. Next char is lowercase and previous is uppercase (HTMLParser -> HTML, Parser)
			if unicode.IsLower(prevRune) ||
				(i+1 < len(runes) && unicode.IsLower(runes[i+1]) && unicode.IsUpper(prevRune)) {
				if currentWord.Len() > 0 {
					words = append(words, currentWord.String())
					currentWord.Reset()
				}
			}
		}

		currentWord.WriteRune(r)
	}

	// Add the last word
	if currentWord.Len() > 0 {
		words = append(words, currentWord.String())
	}

	return words
}

// capitalize capitalizes the first letter of a string and lowercases the rest.
func capitalize(s string) string {
	if s == "" {
		return ""
	}

	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}

	return string(runes)
}
