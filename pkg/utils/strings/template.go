package strings

import (
	"fmt"
	"strings"
)

// Indent adds the specified number of spaces to the beginning of each line.
//
// Example:
//
//	Indent("line1\nline2", 2) // returns "  line1\n  line2"
//	Indent("", 4)             // returns ""
func Indent(s string, spaces int) string {
	if s == "" || spaces <= 0 {
		return s
	}

	indent := strings.Repeat(" ", spaces)
	lines := strings.Split(s, "\n")

	for i, line := range lines {
		if line != "" { // Don't indent empty lines
			lines[i] = indent + line
		}
	}

	return strings.Join(lines, "\n")
}

// Prefix adds a prefix to each line of the string.
//
// Example:
//
//	Prefix("line1\nline2", "// ") // returns "// line1\n// line2"
//	Prefix("", "// ")             // returns ""
func Prefix(s string, prefix string) string {
	if s == "" {
		return s
	}

	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" { // Don't prefix empty lines
			lines[i] = prefix + line
		}
	}

	return strings.Join(lines, "\n")
}

// Comment converts a string into a Go comment block.
//
// Example:
//
//	Comment("This is a comment")        // returns "// This is a comment"
//	Comment("Line1\nLine2")             // returns "// Line1\n// Line2"
//	Comment("")                         // returns ""
func Comment(s string) string {
	if s == "" {
		return ""
	}

	return Prefix(s, "// ")
}

// BlockComment converts a string into a Go block comment.
//
// Example:
//
//	BlockComment("This is a comment")        // returns "/* This is a comment */"
//	BlockComment("Line1\nLine2")             // returns "/*\n * Line1\n * Line2\n */"
//	BlockComment("")                         // returns ""
func BlockComment(s string) string {
	if s == "" {
		return ""
	}

	lines := strings.Split(s, "\n")
	if len(lines) == 1 {
		return fmt.Sprintf("/* %s */", s)
	}

	var result strings.Builder
	result.WriteString("/*\n")
	for _, line := range lines {
		if line != "" {
			result.WriteString(" * ")
			result.WriteString(line)
		}
		result.WriteString("\n")
	}
	result.WriteString(" */")

	return result.String()
}

// Quote wraps a string in double quotes and escapes internal quotes.
//
// Example:
//
//	Quote("hello")           // returns "\"hello\""
//	Quote("say \"hi\"")      // returns "\"say \\\"hi\\\"\""
//	Quote("")                // returns "\"\""
func Quote(s string) string {
	return fmt.Sprintf("%q", s)
}

// Unquote removes surrounding quotes from a string.
//
// Example:
//
//	Unquote("\"hello\"")     // returns "hello"
//	Unquote("'hello'")       // returns "hello"
//	Unquote("hello")         // returns "hello"
//	Unquote("")              // returns ""
func Unquote(s string) string {
	if len(s) < 2 {
		return s
	}

	if (s[0] == '"' && s[len(s)-1] == '"') ||
		(s[0] == '\'' && s[len(s)-1] == '\'') ||
		(s[0] == '`' && s[len(s)-1] == '`') {
		return s[1 : len(s)-1]
	}

	return s
}

// Wrap wraps text to the specified line width.
//
// Example:
//
//	Wrap("This is a very long line that needs wrapping", 20)
//	// returns "This is a very long\nline that needs\nwrapping"
func Wrap(s string, width int) string {
	if s == "" || width <= 0 {
		return s
	}

	words := strings.Fields(s)
	if len(words) == 0 {
		return s
	}

	var lines []string
	var currentLine strings.Builder

	for _, word := range words {
		// If adding this word would exceed width, start new line
		if currentLine.Len() > 0 && currentLine.Len()+1+len(word) > width {
			lines = append(lines, currentLine.String())
			currentLine.Reset()
		}

		// Add space before word if not first word on line
		if currentLine.Len() > 0 {
			currentLine.WriteString(" ")
		}
		currentLine.WriteString(word)
	}

	// Add the last line
	if currentLine.Len() > 0 {
		lines = append(lines, currentLine.String())
	}

	return strings.Join(lines, "\n")
}

// Truncate shortens a string to the specified length, adding ellipsis if truncated.
//
// Example:
//
//	Truncate("This is a long string", 10)  // returns "This is..."
//	Truncate("Short", 10)                   // returns "Short"
//	Truncate("", 10)                        // returns ""
func Truncate(s string, maxLen int) string {
	if s == "" || len(s) <= maxLen {
		return s
	}

	if maxLen <= 3 {
		return s[:maxLen]
	}

	return s[:maxLen-3] + "..."
}

// Repeat repeats a string n times with an optional separator.
//
// Example:
//
//	Repeat("*", 5, "")       // returns "*****"
//	Repeat("abc", 3, "-")    // returns "abc-abc-abc"
//	Repeat("", 5, "-")       // returns ""
func Repeat(s string, n int, separator string) string {
	if s == "" || n <= 0 {
		return ""
	}

	parts := make([]string, n)
	for i := 0; i < n; i++ {
		parts[i] = s
	}

	return strings.Join(parts, separator)
}

// PadLeft pads a string to the specified length by adding spaces to the left.
//
// Example:
//
//	PadLeft("5", 3)      // returns "  5"
//	PadLeft("hello", 3)  // returns "hello" (no padding if already long enough)
//	PadLeft("", 5)       // returns "     "
func PadLeft(s string, length int) string {
	if len(s) >= length {
		return s
	}

	return strings.Repeat(" ", length-len(s)) + s
}

// PadRight pads a string to the specified length by adding spaces to the right.
//
// Example:
//
//	PadRight("5", 3)      // returns "5  "
//	PadRight("hello", 3)  // returns "hello" (no padding if already long enough)
//	PadRight("", 5)       // returns "     "
func PadRight(s string, length int) string {
	if len(s) >= length {
		return s
	}

	return s + strings.Repeat(" ", length-len(s))
}

// Center centers a string within the specified length by adding spaces on both sides.
//
// Example:
//
//	Center("hello", 11)  // returns "   hello   "
//	Center("hi", 5)      // returns "  hi "
//	Center("hello", 3)   // returns "hello" (no padding if already long enough)
func Center(s string, length int) string {
	if len(s) >= length {
		return s
	}

	totalPad := length - len(s)
	leftPad := totalPad / 2
	rightPad := totalPad - leftPad

	return strings.Repeat(" ", leftPad) + s + strings.Repeat(" ", rightPad)
}

// Lines splits a string into lines, removing empty lines if specified.
//
// Example:
//
//	Lines("line1\nline2\n\nline3", false)  // returns []string{"line1", "line2", "", "line3"}
//	Lines("line1\nline2\n\nline3", true)   // returns []string{"line1", "line2", "line3"}
//	Lines("", false)                        // returns []string{}
func Lines(s string, removeEmpty bool) []string {
	if s == "" {
		return []string{}
	}

	lines := strings.Split(s, "\n")

	if !removeEmpty {
		return lines
	}

	var result []string
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			result = append(result, line)
		}
	}

	return result
}

// Join joins strings with a separator, ignoring empty strings.
//
// Example:
//
//	Join([]string{"a", "", "b", "c"}, ", ")  // returns "a, b, c"
//	Join([]string{"a"}, ", ")                // returns "a"
//	Join([]string{}, ", ")                   // returns ""
func Join(parts []string, separator string) string {
	var nonEmpty []string
	for _, part := range parts {
		if part != "" {
			nonEmpty = append(nonEmpty, part)
		}
	}

	return strings.Join(nonEmpty, separator)
}

// Title converts a string to title case (first letter of each word capitalized).
//
// Example:
//
//	Title("hello world")  // returns "Hello World"
//	Title("HELLO WORLD")  // returns "Hello World"
//	Title("")             // returns ""
func Title(s string) string {
	if s == "" {
		return ""
	}

	words := strings.Fields(s)
	for i, word := range words {
		words[i] = capitalize(word)
	}

	return strings.Join(words, " ")
}
