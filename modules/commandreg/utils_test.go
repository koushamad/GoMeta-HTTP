package commandreg

import (
	"testing"
)

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"UserCommand", "user_command"},
		{"User", "user"},
		{"HTTPServer", "http_server"}, // Fixed: our implementation groups consecutive capitals
		{"ListUsers", "list_users"},
		{"createUser", "create_user"},
		{"", ""},
		{"A", "a"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toSnakeCase(tt.input)
			if result != tt.expected {
				t.Errorf("toSnakeCase(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToCamelCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"user_command", "UserCommand"},
		{"user", "User"},
		{"list-users", "ListUsers"},
		{"create_user", "CreateUser"},
		{"user-list-all", "UserListAll"},
		{"", ""},
		{"a", "A"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toCamelCase(tt.input)
			if result != tt.expected {
				t.Errorf("toCamelCase(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToLowerCamelCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"user_command", "userCommand"},
		{"user", "user"},
		{"list-users", "listUsers"},
		{"create_user", "createUser"},
		{"", ""},
		{"a", "a"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toLowerCamelCase(tt.input)
			if result != tt.expected {
				t.Errorf("toLowerCamelCase(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestEscapeString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`Hello "World"`, `Hello \"World\"`},
		{`Line 1\nLine 2`, `Line 1\\nLine 2`},
		{`Tab\there`, `Tab\\there`},
		{"Simple text", "Simple text"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := escapeString(tt.input)
			if result != tt.expected {
				t.Errorf("escapeString(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestJoinStrings(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected string
	}{
		{
			name:     "multiple strings",
			input:    []string{"user", "u", "usr"},
			expected: `"user", "u", "usr"`,
		},
		{
			name:     "single string",
			input:    []string{"user"},
			expected: `"user"`,
		},
		{
			name:     "empty slice",
			input:    []string{},
			expected: "",
		},
		{
			name:     "strings with quotes",
			input:    []string{`test"quote`},
			expected: `"test\"quote"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := joinStrings(tt.input)
			if result != tt.expected {
				t.Errorf("joinStrings(%v) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}
