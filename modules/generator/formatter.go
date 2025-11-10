package generator

import (
	"encoding/json"
	"fmt"
	"go/format"
	"strings"
	"time"

	"github.com/kousha/gometa/errors"
	"golang.org/x/tools/imports"
)

// CodeType represents the type of code to format
type CodeType string

const (
	// CodeTypeGo represents Go source code
	CodeTypeGo CodeType = "go"

	// CodeTypeSQL represents SQL code
	CodeTypeSQL CodeType = "sql"

	// CodeTypeJSON represents JSON code
	CodeTypeJSON CodeType = "json"

	// CodeTypeYAML represents YAML code
	CodeTypeYAML CodeType = "yaml"
)

// FormatOptions configures code formatting behavior
type FormatOptions struct {
	// Type specifies the code type to format
	Type CodeType

	// TabWidth specifies the tab width for gofmt (default: 0 uses tabs)
	TabWidth int

	// LocalPrefix specifies the local import prefix for goimports
	// Example: "github.com/kousha/gometa"
	LocalPrefix string

	// UseGoimports enables import organization with goimports
	// Falls back to gofmt if goimports fails
	UseGoimports bool

	// SkipOnError returns the original code if formatting fails
	// Instead of returning an error
	SkipOnError bool
}

// DefaultFormatOptions returns default formatting options
func DefaultFormatOptions() *FormatOptions {
	return &FormatOptions{
		Type:         CodeTypeGo,
		TabWidth:     0, // Use tabs
		LocalPrefix:  "github.com/kousha/gometa",
		UseGoimports: true,
		SkipOnError:  false,
	}
}

// FormatResult contains the result of a formatting operation
type FormatResult struct {
	// Content is the formatted code
	Content string

	// Formatted indicates if formatting was applied
	Formatted bool

	// Error contains any error that occurred
	Error error

	// Duration is how long formatting took
	Duration time.Duration

	// Method indicates which formatter was used
	Method string

	// OriginalSize is the size of the input code
	OriginalSize int

	// FormattedSize is the size of the output code
	FormattedSize int
}

// Formatter handles code formatting for different code types
type Formatter struct {
	options *FormatOptions
}

// NewFormatter creates a new formatter with the given options
func NewFormatter(opts *FormatOptions) *Formatter {
	if opts == nil {
		opts = DefaultFormatOptions()
	}
	return &Formatter{
		options: opts,
	}
}

// Format formats code based on the configured code type
func (f *Formatter) Format(code string) (*FormatResult, error) {
	startTime := time.Now()

	result := &FormatResult{
		Content:      code,
		Formatted:    false,
		OriginalSize: len(code),
		Duration:     0,
	}

	// Detect code type if not specified or auto-detect
	codeType := f.options.Type
	if codeType == "" {
		codeType = f.detectCodeType(code)
	}

	var formatted string
	var err error
	var method string

	// Format based on code type
	switch codeType {
	case CodeTypeGo:
		formatted, method, err = f.formatGo(code)
	case CodeTypeSQL:
		formatted, method, err = f.formatSQL(code)
	case CodeTypeJSON:
		formatted, method, err = f.formatJSON(code)
	case CodeTypeYAML:
		formatted, method, err = f.formatYAML(code)
	default:
		err = errors.NewInvalidInput("code_type", fmt.Sprintf("unsupported: %s", codeType)).
			WithContext("code_type", string(codeType)).
			WithModule("generator").
			WithOperation("Format")
	}

	result.Duration = time.Since(startTime)
	result.Method = method

	// Handle formatting errors
	if err != nil {
		if f.options.SkipOnError {
			result.Content = code
			result.Formatted = false
			result.Error = err
			result.FormattedSize = len(code)
			return result, nil
		}
		result.Error = err
		return result, errors.NewInternal(fmt.Sprintf("failed to format %s code", codeType)).
			WithCause(err).
			WithContext("code_type", string(codeType)).
			WithContext("method", method).
			WithModule("generator").
			WithOperation("Format")
	}

	// Success
	result.Content = formatted
	result.Formatted = true
	result.FormattedSize = len(formatted)
	return result, nil
}

// formatGo formats Go source code using goimports or gofmt
func (f *Formatter) formatGo(code string) (string, string, error) {
	if code == "" {
		return "", "none", nil
	}

	// Try goimports first if enabled
	if f.options.UseGoimports {
		formatted, err := f.formatWithGoimports(code)
		if err == nil {
			return formatted, "goimports", nil
		}
		// Fall through to gofmt if goimports fails
	}

	// Use gofmt as fallback
	formatted, err := f.formatWithGofmt(code)
	if err != nil {
		return "", "gofmt", err
	}

	return formatted, "gofmt", nil
}

// formatWithGoimports formats Go code using goimports
func (f *Formatter) formatWithGoimports(code string) (string, error) {
	options := &imports.Options{
		TabWidth:  f.options.TabWidth,
		TabIndent: f.options.TabWidth == 0, // Use tabs if width is 0
		Comments:  true,
		Fragment:  true, // Allow code fragments (not complete files)
	}

	// Set local prefix if specified
	if f.options.LocalPrefix != "" {
		imports.LocalPrefix = f.options.LocalPrefix
	}

	formatted, err := imports.Process("", []byte(code), options)
	if err != nil {
		return "", errors.NewInternal("goimports formatting failed").
			WithCause(err).
			WithContext("tab_width", f.options.TabWidth).
			WithContext("local_prefix", f.options.LocalPrefix).
			WithModule("generator").
			WithOperation("formatWithGoimports")
	}

	return string(formatted), nil
}

// formatWithGofmt formats Go code using go/format
func (f *Formatter) formatWithGofmt(code string) (string, error) {
	formatted, err := format.Source([]byte(code))
	if err != nil {
		return "", errors.NewInternal("gofmt formatting failed").
			WithCause(err).
			WithContext("code_length", len(code)).
			WithModule("generator").
			WithOperation("formatWithGofmt")
	}

	return string(formatted), nil
}

// replaceCaseInsensitive replaces all case-insensitive occurrences of old with new
func replaceCaseInsensitive(s, old string) string {
	// Find all occurrences (case-insensitive) and replace with exact case
	oldLower := strings.ToLower(old)

	result := s
	offset := 0
	for {
		idx := strings.Index(strings.ToLower(result[offset:]), oldLower)
		if idx == -1 {
			break
		}
		idx += offset
		result = result[:idx] + old + result[idx+len(old):]
		offset = idx + len(old)
	}
	return result
}

// formatSQL formats SQL code (basic formatting)
func (f *Formatter) formatSQL(code string) (string, string, error) {
	if code == "" {
		return "", "none", nil
	}

	// Basic SQL formatting:
	// 1. Normalize whitespace
	// 2. Uppercase keywords
	// 3. Add indentation

	lines := strings.Split(code, "\n")
	formatted := make([]string, 0, len(lines))

	keywords := []string{
		"SELECT", "FROM", "WHERE", "JOIN", "LEFT", "RIGHT", "INNER", "OUTER",
		"ON", "AND", "OR", "ORDER BY", "GROUP BY", "HAVING", "LIMIT", "OFFSET",
		"INSERT", "INTO", "VALUES", "UPDATE", "SET", "DELETE", "CREATE", "TABLE",
		"ALTER", "DROP", "INDEX", "PRIMARY KEY", "FOREIGN KEY", "REFERENCES",
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Uppercase SQL keywords (handles both single and multi-word keywords)
		upper := trimmed
		for _, keyword := range keywords {
			// For multi-word keywords (e.g., "PRIMARY KEY"), do case-insensitive replacement
			// For single-word keywords, use word boundary matching
			if strings.Contains(keyword, " ") {
				// Multi-word keyword: replace case-insensitively
				upper = replaceCaseInsensitive(upper, keyword)
			} else {
				// Single-word keyword: replace whole words only
				words := strings.Fields(upper)
				for i, word := range words {
					// Remove punctuation for comparison
					cleanWord := strings.TrimFunc(word, func(r rune) bool {
						return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'))
					})
					if strings.EqualFold(cleanWord, keyword) {
						// Preserve punctuation
						prefix := word[:len(word)-len(cleanWord)]
						suffix := word[len(prefix)+len(cleanWord):]
						words[i] = prefix + keyword + suffix
					}
				}
				upper = strings.Join(words, " ")
			}
		}

		formatted = append(formatted, upper)
	}

	return strings.Join(formatted, "\n"), "sql-basic", nil
}

// formatJSON formats JSON code
func (f *Formatter) formatJSON(code string) (string, string, error) {
	if code == "" {
		return "", "none", nil
	}

	// Parse JSON
	var data interface{}
	if err := json.Unmarshal([]byte(code), &data); err != nil {
		return "", "json", errors.NewInvalidInput("json_code", "invalid JSON syntax").
			WithCause(err).
			WithContext("code_length", len(code)).
			WithModule("generator").
			WithOperation("formatJSON")
	}

	// Format with indentation
	formatted, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", "json", errors.NewInternal("JSON marshal failed").
			WithCause(err).
			WithModule("generator").
			WithOperation("formatJSON")
	}

	return string(formatted), "json", nil
}

// formatYAML formats YAML code (basic formatting)
func (f *Formatter) formatYAML(code string) (string, string, error) {
	if code == "" {
		return "", "none", nil
	}

	// Basic YAML formatting:
	// 1. Normalize indentation to 2 spaces
	// 2. Remove trailing whitespace
	// 3. Ensure single blank line between top-level keys

	lines := strings.Split(code, "\n")
	formatted := make([]string, 0, len(lines))
	prevWasEmpty := false

	for _, line := range lines {
		// Remove trailing whitespace
		trimmed := strings.TrimRight(line, " \t")

		// Skip multiple consecutive empty lines
		if trimmed == "" {
			if !prevWasEmpty {
				formatted = append(formatted, "")
				prevWasEmpty = true
			}
			continue
		}

		prevWasEmpty = false

		// Normalize indentation (convert tabs to 2 spaces)
		normalized := strings.ReplaceAll(trimmed, "\t", "  ")
		formatted = append(formatted, normalized)
	}

	// Remove trailing empty lines
	for len(formatted) > 0 && formatted[len(formatted)-1] == "" {
		formatted = formatted[:len(formatted)-1]
	}

	return strings.Join(formatted, "\n"), "yaml-basic", nil
}

// detectCodeType attempts to detect the code type from content
func (f *Formatter) detectCodeType(code string) CodeType {
	trimmed := strings.TrimSpace(code)

	// Check for Go code
	if strings.Contains(trimmed, "package ") ||
		strings.Contains(trimmed, "func ") ||
		strings.Contains(trimmed, "import (") {
		return CodeTypeGo
	}

	// Check for JSON
	if (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
		(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]")) {
		return CodeTypeJSON
	}

	// Check for SQL
	upper := strings.ToUpper(trimmed)
	if strings.HasPrefix(upper, "SELECT ") ||
		strings.HasPrefix(upper, "INSERT ") ||
		strings.HasPrefix(upper, "UPDATE ") ||
		strings.HasPrefix(upper, "DELETE ") ||
		strings.HasPrefix(upper, "CREATE ") {
		return CodeTypeSQL
	}

	// Default to YAML
	return CodeTypeYAML
}

// FormatGo is a convenience function for formatting Go code
func FormatGo(code string, localPrefix string) (string, error) {
	formatter := NewFormatter(&FormatOptions{
		Type:         CodeTypeGo,
		LocalPrefix:  localPrefix,
		UseGoimports: true,
		SkipOnError:  false,
	})

	result, err := formatter.Format(code)
	if err != nil {
		return "", err
	}

	return result.Content, nil
}

// FormatGoSimple formats Go code with gofmt only (no import organization)
func FormatGoSimple(code string) (string, error) {
	formatter := NewFormatter(&FormatOptions{
		Type:         CodeTypeGo,
		UseGoimports: false,
		SkipOnError:  false,
	})

	result, err := formatter.Format(code)
	if err != nil {
		return "", err
	}

	return result.Content, nil
}

// FormatJSON is a convenience function for formatting JSON code
func FormatJSON(code string) (string, error) {
	formatter := NewFormatter(&FormatOptions{
		Type:        CodeTypeJSON,
		SkipOnError: false,
	})

	result, err := formatter.Format(code)
	if err != nil {
		return "", err
	}

	return result.Content, nil
}

// FormatSQL is a convenience function for formatting SQL code
func FormatSQL(code string) (string, error) {
	formatter := NewFormatter(&FormatOptions{
		Type:        CodeTypeSQL,
		SkipOnError: false,
	})

	result, err := formatter.Format(code)
	if err != nil {
		return "", err
	}

	return result.Content, nil
}

// FormatYAML is a convenience function for formatting YAML code
func FormatYAML(code string) (string, error) {
	formatter := NewFormatter(&FormatOptions{
		Type:        CodeTypeYAML,
		SkipOnError: false,
	})

	result, err := formatter.Format(code)
	if err != nil {
		return "", err
	}

	return result.Content, nil
}
