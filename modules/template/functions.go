package template

import (
	"fmt"
	"regexp"
	"strings"
	"text/template"
	"unicode"
)

// DefaultFunctions returns the default template functions for code generation
func DefaultFunctions() template.FuncMap {
	return template.FuncMap{
		// String case conversions
		"camelCase":  ToCamelCase,
		"pascalCase": ToPascalCase,
		"snakeCase":  ToSnakeCase,
		"kebabCase":  ToKebabCase,
		"title":      ToTitle,
		"lower":      strings.ToLower,
		"upper":      strings.ToUpper,

		// Pluralization
		"pluralize":   Pluralize,
		"singularize": Singularize,

		// String operations
		"join":      strings.Join,
		"split":     strings.Split,
		"trim":      strings.TrimSpace,
		"trimLeft":  strings.TrimLeft,
		"trimRight": strings.TrimRight,
		"replace":   strings.ReplaceAll,
		"contains":  strings.Contains,
		"hasPrefix": strings.HasPrefix,
		"hasSuffix": strings.HasSuffix,
		"repeat":    strings.Repeat,

		// Type conversions
		"toString": ToString,
		"toInt":    ToInt,

		// Code generation helpers
		"goType":         GoType,
		"jsonTag":        JSONTag,
		"dbTag":          DBTag,
		"validationTag":  ValidationTag,
		"structTag":      StructTag,
		"goDefaultValue": GoDefaultValue,

		// Formatting
		"indent":      Indent,
		"dedent":      Dedent,
		"comment":     Comment,
		"lineComment": LineComment,

		// Logic helpers
		"default": Default,
		"add":     Add,
		"sub":     Sub,
		"mul":     Mul,
		"div":     Div,
		"mod":     Mod,

		// Map/dict helpers
		"dict": Dict,
	}
}

// ToCamelCase converts a string to camelCase
func ToCamelCase(s string) string {
	if s == "" {
		return ""
	}

	// Handle PascalCase -> camelCase
	if unicode.IsUpper(rune(s[0])) && !strings.Contains(s, "_") && !strings.Contains(s, "-") {
		// Convert first character to lowercase
		runes := []rune(s)
		runes[0] = unicode.ToLower(runes[0])
		return string(runes)
	}

	// Split by non-alphanumeric characters
	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	// First word lowercase, rest title case
	result := strings.ToLower(words[0])
	for i := 1; i < len(words); i++ {
		result += strings.Title(strings.ToLower(words[i]))
	}

	return result
}

// ToPascalCase converts a string to PascalCase
func ToPascalCase(s string) string {
	if s == "" {
		return ""
	}

	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	result := ""
	for _, word := range words {
		result += strings.Title(strings.ToLower(word))
	}

	return result
}

// ToSnakeCase converts a string to snake_case
func ToSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	// Handle camelCase and PascalCase
	var result strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			// Add underscore before uppercase letter
			if i > 0 && !unicode.IsUpper(rune(s[i-1])) {
				result.WriteRune('_')
			}
		}
		result.WriteRune(unicode.ToLower(r))
	}

	// Replace non-alphanumeric with underscore
	re := regexp.MustCompile(`[^a-z0-9]+`)
	return re.ReplaceAllString(result.String(), "_")
}

// ToKebabCase converts a string to kebab-case
func ToKebabCase(s string) string {
	snake := ToSnakeCase(s)
	return strings.ReplaceAll(snake, "_", "-")
}

// ToTitle converts a string to Title Case
func ToTitle(s string) string {
	return strings.Title(strings.ToLower(s))
}

// Pluralize converts a word to its plural form (simple English rules)
func Pluralize(word string) string {
	if word == "" {
		return ""
	}

	// Simple pluralization rules
	lower := strings.ToLower(word)

	// Irregular plurals
	irregulars := map[string]string{
		"person": "people",
		"child":  "children",
		"man":    "men",
		"woman":  "women",
		"tooth":  "teeth",
		"foot":   "feet",
		"mouse":  "mice",
		"goose":  "geese",
	}

	if plural, ok := irregulars[lower]; ok {
		return matchCase(word, plural)
	}

	// Words ending in s, x, z, ch, sh
	if strings.HasSuffix(lower, "s") || strings.HasSuffix(lower, "x") ||
		strings.HasSuffix(lower, "z") || strings.HasSuffix(lower, "ch") ||
		strings.HasSuffix(lower, "sh") {
		return word + "es"
	}

	// Words ending in y preceded by consonant
	if strings.HasSuffix(lower, "y") && len(lower) > 1 {
		prevChar := lower[len(lower)-2]
		if !isVowel(rune(prevChar)) {
			return word[:len(word)-1] + "ies"
		}
	}

	// Words ending in f or fe
	if strings.HasSuffix(lower, "f") {
		return word[:len(word)-1] + "ves"
	}
	if strings.HasSuffix(lower, "fe") {
		return word[:len(word)-2] + "ves"
	}

	// Default: add s
	return word + "s"
}

// Singularize converts a plural word to its singular form
func Singularize(word string) string {
	if word == "" {
		return ""
	}

	lower := strings.ToLower(word)

	// Irregular plurals (reversed)
	irregulars := map[string]string{
		"people":   "person",
		"children": "child",
		"men":      "man",
		"women":    "woman",
		"teeth":    "tooth",
		"feet":     "foot",
		"mice":     "mouse",
		"geese":    "goose",
	}

	if singular, ok := irregulars[lower]; ok {
		return matchCase(word, singular)
	}

	// Words ending in ies
	if strings.HasSuffix(lower, "ies") && len(lower) > 3 {
		return word[:len(word)-3] + "y"
	}

	// Words ending in ves
	if strings.HasSuffix(lower, "ves") && len(lower) > 3 {
		return word[:len(word)-3] + "f"
	}

	// Words ending in es
	if strings.HasSuffix(lower, "es") && len(lower) > 2 {
		return word[:len(word)-2]
	}

	// Words ending in s
	if strings.HasSuffix(lower, "s") && len(lower) > 1 {
		return word[:len(word)-1]
	}

	return word
}

// GoType returns the Go type for a given type string
func GoType(typeStr string) string {
	typeMap := map[string]string{
		"string":    "string",
		"int":       "int",
		"int64":     "int64",
		"float":     "float64",
		"float64":   "float64",
		"bool":      "bool",
		"time":      "time.Time",
		"date":      "time.Time",
		"datetime":  "time.Time",
		"timestamp": "time.Time",
		"uuid":      "string",
		"json":      "map[string]interface{}",
	}

	if goType, ok := typeMap[strings.ToLower(typeStr)]; ok {
		return goType
	}

	return typeStr
}

// JSONTag creates a JSON struct tag
func JSONTag(fieldName string, omitempty bool) string {
	tag := ToSnakeCase(fieldName)
	if omitempty {
		tag += ",omitempty"
	}
	return fmt.Sprintf("`json:\"%s\"`", tag)
}

// DBTag creates a database struct tag
func DBTag(fieldName string) string {
	return fmt.Sprintf("`db:\"%s\"`", ToSnakeCase(fieldName))
}

// ValidationTag creates a validation struct tag
func ValidationTag(rules string) string {
	if rules == "" {
		return ""
	}
	return fmt.Sprintf("`validate:\"%s\"`", rules)
}

// StructTag creates a complete struct tag
func StructTag(tags map[string]string) string {
	if len(tags) == 0 {
		return ""
	}

	parts := make([]string, 0, len(tags))
	for key, value := range tags {
		parts = append(parts, fmt.Sprintf("%s:\"%s\"", key, value))
	}

	return "`" + strings.Join(parts, " ") + "`"
}

// GoDefaultValue returns the default value for a Go type
func GoDefaultValue(goType string) string {
	defaults := map[string]string{
		"string":  `""`,
		"int":     "0",
		"int64":   "0",
		"float64": "0.0",
		"bool":    "false",
	}

	if def, ok := defaults[goType]; ok {
		return def
	}

	return "nil"
}

// Indent indents each line of text by the specified number of spaces
func Indent(spaces int, text string) string {
	indent := strings.Repeat(" ", spaces)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = indent + line
		}
	}
	return strings.Join(lines, "\n")
}

// Dedent removes common leading whitespace from each line
func Dedent(text string) string {
	lines := strings.Split(text, "\n")

	// Find minimum indent
	minIndent := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if minIndent == -1 || indent < minIndent {
			minIndent = indent
		}
	}

	if minIndent <= 0 {
		return text
	}

	// Remove common indent
	for i, line := range lines {
		if len(line) >= minIndent {
			lines[i] = line[minIndent:]
		}
	}

	return strings.Join(lines, "\n")
}

// Comment wraps text in a block comment
func Comment(text string) string {
	return "/*\n" + text + "\n*/"
}

// LineComment adds line comment prefix to each line
func LineComment(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = "// " + line
	}
	return strings.Join(lines, "\n")
}

// ToString converts any value to string
func ToString(v interface{}) string {
	return fmt.Sprintf("%v", v)
}

// ToInt converts a value to int
func ToInt(v interface{}) int {
	switch val := v.(type) {
	case int:
		return val
	case int64:
		return int(val)
	case float64:
		return int(val)
	case string:
		var i int
		_, _ = fmt.Sscanf(val, "%d", &i)
		return i
	default:
		return 0
	}
}

// Default returns the default value if the value is empty
func Default(defaultValue, value interface{}) interface{} {
	if value == nil || value == "" {
		return defaultValue
	}
	return value
}

// Add adds two integers
func Add(a, b int) int {
	return a + b
}

// Sub subtracts b from a
func Sub(a, b int) int {
	return a - b
}

// Mul multiplies two integers
func Mul(a, b int) int {
	return a * b
}

// Div divides a by b
func Div(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

// Mod returns the modulo of a and b
func Mod(a, b int) int {
	if b == 0 {
		return 0
	}
	return a % b
}

// Dict creates a map from alternating key-value pairs
func Dict(values ...interface{}) (map[string]interface{}, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("dict requires an even number of arguments")
	}

	dict := make(map[string]interface{}, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict keys must be strings")
		}
		dict[key] = values[i+1]
	}

	return dict, nil
}

// Helper functions

func splitWords(s string) []string {
	// Split by non-alphanumeric characters
	re := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	parts := re.Split(s, -1)

	words := make([]string, 0)
	for _, part := range parts {
		if part != "" {
			words = append(words, part)
		}
	}

	return words
}

func isVowel(r rune) bool {
	vowels := "aeiouAEIOU"
	return strings.ContainsRune(vowels, r)
}

func matchCase(original, replacement string) string {
	if len(original) == 0 {
		return replacement
	}

	if unicode.IsUpper(rune(original[0])) {
		return strings.Title(replacement)
	}

	return replacement
}
