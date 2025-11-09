package strings

import (
	"testing"
)

func TestIndent(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		spaces   int
		expected string
	}{
		{"single line", "hello", 2, "  hello"},
		{"multiple lines", "line1\nline2", 2, "  line1\n  line2"},
		{"empty line preserved", "line1\n\nline2", 2, "  line1\n\n  line2"},
		{"zero spaces", "hello", 0, "hello"},
		{"negative spaces", "hello", -1, "hello"},
		{"empty string", "", 2, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Indent(tt.input, tt.spaces)
			if result != tt.expected {
				t.Errorf("Indent(%q, %d) = %q, want %q", tt.input, tt.spaces, result, tt.expected)
			}
		})
	}
}

func TestPrefix(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		prefix   string
		expected string
	}{
		{"single line", "hello", ">> ", ">> hello"},
		{"multiple lines", "line1\nline2", ">> ", ">> line1\n>> line2"},
		{"empty line preserved", "line1\n\nline2", ">> ", ">> line1\n\n>> line2"},
		{"empty prefix", "hello", "", "hello"},
		{"empty string", "", ">> ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Prefix(tt.input, tt.prefix)
			if result != tt.expected {
				t.Errorf("Prefix(%q, %q) = %q, want %q", tt.input, tt.prefix, result, tt.expected)
			}
		})
	}
}

func TestComment(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"single line", "This is a comment", "// This is a comment"},
		{"multiple lines", "Line1\nLine2", "// Line1\n// Line2"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Comment(tt.input)
			if result != tt.expected {
				t.Errorf("Comment(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestBlockComment(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"single line", "comment", "/* comment */"},
		{"multiple lines", "Line1\nLine2", "/*\n * Line1\n * Line2\n */"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BlockComment(tt.input)
			if result != tt.expected {
				t.Errorf("BlockComment(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestQuote(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple string", "hello", `"hello"`},
		{"empty string", "", `""`},
		{"with quotes", `say "hi"`, `"say \"hi\""`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Quote(tt.input)
			if result != tt.expected {
				t.Errorf("Quote(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestUnquote(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"double quotes", `"hello"`, "hello"},
		{"single quotes", "'hello'", "hello"},
		{"backticks", "`hello`", "hello"},
		{"no quotes", "hello", "hello"},
		{"empty string", "", ""},
		{"single char", `"`, `"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Unquote(tt.input)
			if result != tt.expected {
				t.Errorf("Unquote(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestWrap(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		width    int
		expected string
	}{
		{"wrap needed", "This is a very long line that needs wrapping", 20, "This is a very long\nline that needs\nwrapping"},
		{"no wrap needed", "Short line", 20, "Short line"},
		{"zero width", "hello", 0, "hello"},
		{"empty string", "", 20, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Wrap(tt.input, tt.width)
			if result != tt.expected {
				t.Errorf("Wrap(%q, %d) = %q, want %q", tt.input, tt.width, result, tt.expected)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{"truncate needed", "This is a long string", 10, "This is..."},
		{"no truncate needed", "Short", 10, "Short"},
		{"exact length", "1234567890", 10, "1234567890"},
		{"empty string", "", 10, ""},
		{"maxLen <= 3", "hello", 3, "hel"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Truncate(tt.input, tt.maxLen)
			if result != tt.expected {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, result, tt.expected)
			}
		})
	}
}

func TestRepeat(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		n         int
		separator string
		expected  string
	}{
		{"no separator", "*", 5, "", "*****"},
		{"with separator", "abc", 3, "-", "abc-abc-abc"},
		{"empty string", "", 5, "-", ""},
		{"zero times", "abc", 0, "-", ""},
		{"negative times", "abc", -1, "-", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Repeat(tt.input, tt.n, tt.separator)
			if result != tt.expected {
				t.Errorf("Repeat(%q, %d, %q) = %q, want %q", tt.input, tt.n, tt.separator, result, tt.expected)
			}
		})
	}
}

func TestPadLeft(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		length   int
		expected string
	}{
		{"pad needed", "5", 3, "  5"},
		{"no pad needed", "hello", 3, "hello"},
		{"exact length", "abc", 3, "abc"},
		{"empty string", "", 5, "     "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PadLeft(tt.input, tt.length)
			if result != tt.expected {
				t.Errorf("PadLeft(%q, %d) = %q, want %q", tt.input, tt.length, result, tt.expected)
			}
		})
	}
}

func TestPadRight(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		length   int
		expected string
	}{
		{"pad needed", "5", 3, "5  "},
		{"no pad needed", "hello", 3, "hello"},
		{"exact length", "abc", 3, "abc"},
		{"empty string", "", 5, "     "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PadRight(tt.input, tt.length)
			if result != tt.expected {
				t.Errorf("PadRight(%q, %d) = %q, want %q", tt.input, tt.length, result, tt.expected)
			}
		})
	}
}

func TestCenter(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		length   int
		expected string
	}{
		{"even padding", "hello", 11, "   hello   "},
		{"odd padding", "hi", 5, " hi  "}, // leftPad=1, rightPad=2 when totalPad=3
		{"no pad needed", "hello", 3, "hello"},
		{"exact length", "abc", 3, "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Center(tt.input, tt.length)
			if result != tt.expected {
				t.Errorf("Center(%q, %d) = %q, want %q", tt.input, tt.length, result, tt.expected)
			}
		})
	}
}

func TestLines(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		removeEmpty bool
		expected    []string
	}{
		{"keep empty lines", "line1\nline2\n\nline3", false, []string{"line1", "line2", "", "line3"}},
		{"remove empty lines", "line1\nline2\n\nline3", true, []string{"line1", "line2", "line3"}},
		{"empty string keep", "", false, []string{}},
		{"empty string remove", "", true, []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Lines(tt.input, tt.removeEmpty)
			if len(result) != len(tt.expected) {
				t.Errorf("Lines(%q, %v) returned %d lines, want %d", tt.input, tt.removeEmpty, len(result), len(tt.expected))
				return
			}
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("Lines(%q, %v)[%d] = %q, want %q", tt.input, tt.removeEmpty, i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestJoin(t *testing.T) {
	tests := []struct {
		name      string
		parts     []string
		separator string
		expected  string
	}{
		{"with empty strings", []string{"a", "", "b", "c"}, ", ", "a, b, c"},
		{"no empty strings", []string{"a", "b", "c"}, ", ", "a, b, c"},
		{"single element", []string{"a"}, ", ", "a"},
		{"all empty", []string{"", "", ""}, ", ", ""},
		{"empty slice", []string{}, ", ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Join(tt.parts, tt.separator)
			if result != tt.expected {
				t.Errorf("Join(%v, %q) = %q, want %q", tt.parts, tt.separator, result, tt.expected)
			}
		})
	}
}

func TestTitle(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"lowercase", "hello world", "Hello World"},
		{"uppercase", "HELLO WORLD", "Hello World"},
		{"mixed", "hELLo WOrLD", "Hello World"},
		{"empty string", "", ""},
		{"single word", "hello", "Hello"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Title(tt.input)
			if result != tt.expected {
				t.Errorf("Title(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
