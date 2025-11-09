package strings

import (
	"testing"
)

func TestToCamelCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"snake_case", "user_name", "userName"},
		{"kebab-case", "user-name", "userName"},
		{"space separated", "user name", "userName"},
		{"PascalCase", "UserName", "userName"},
		{"already camelCase", "userName", "userName"},
		{"single word", "user", "user"},
		{"empty string", "", ""},
		{"with numbers", "user_id_123", "userId123"},
		{"multiple underscores", "user__name", "userName"},
		{"acronym", "HTTP_API", "httpApi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToCamelCase(tt.input)
			if result != tt.expected {
				t.Errorf("ToCamelCase(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToPascalCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"snake_case", "user_name", "UserName"},
		{"kebab-case", "user-name", "UserName"},
		{"space separated", "user name", "UserName"},
		{"camelCase", "userName", "UserName"},
		{"already PascalCase", "UserName", "UserName"},
		{"single word", "user", "User"},
		{"empty string", "", ""},
		{"with numbers", "user_id_123", "UserId123"},
		{"acronym", "HTTP_API", "HttpApi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToPascalCase(tt.input)
			if result != tt.expected {
				t.Errorf("ToPascalCase(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"camelCase", "userName", "user_name"},
		{"PascalCase", "UserName", "user_name"},
		{"kebab-case", "user-name", "user_name"},
		{"space separated", "user name", "user_name"},
		{"already snake_case", "user_name", "user_name"},
		{"single word", "user", "user"},
		{"empty string", "", ""},
		{"with numbers", "userId123", "user_id123"},
		{"acronym", "HTTPApi", "http_api"},
		{"consecutive uppercase", "URLParser", "url_parser"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToSnakeCase(tt.input)
			if result != tt.expected {
				t.Errorf("ToSnakeCase(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToKebabCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"camelCase", "userName", "user-name"},
		{"PascalCase", "UserName", "user-name"},
		{"snake_case", "user_name", "user-name"},
		{"space separated", "user name", "user-name"},
		{"already kebab-case", "user-name", "user-name"},
		{"single word", "user", "user"},
		{"empty string", "", ""},
		{"with numbers", "userId123", "user-id123"},
		{"acronym", "HTTPApi", "http-api"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToKebabCase(tt.input)
			if result != tt.expected {
				t.Errorf("ToKebabCase(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToScreamingSnakeCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"camelCase", "userName", "USER_NAME"},
		{"PascalCase", "UserName", "USER_NAME"},
		{"snake_case", "user_name", "USER_NAME"},
		{"kebab-case", "user-name", "USER_NAME"},
		{"space separated", "user name", "USER_NAME"},
		{"already SCREAMING_SNAKE_CASE", "USER_NAME", "USER_NAME"},
		{"single word", "user", "USER"},
		{"empty string", "", ""},
		{"with numbers", "userId123", "USER_ID123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToScreamingSnakeCase(tt.input)
			if result != tt.expected {
				t.Errorf("ToScreamingSnakeCase(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestConvertCase(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		targetCase CaseStyle
		expected   string
	}{
		{"to camelCase", "user_name", CamelCase, "userName"},
		{"to PascalCase", "user_name", PascalCase, "UserName"},
		{"to snake_case", "userName", SnakeCase, "user_name"},
		{"to kebab-case", "userName", KebabCase, "user-name"},
		{"to SCREAMING_SNAKE_CASE", "userName", ScreamingSnakeCase, "USER_NAME"},
		{"invalid case style", "userName", CaseStyle(99), "userName"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertCase(tt.input, tt.targetCase)
			if result != tt.expected {
				t.Errorf("ConvertCase(%q, %v) = %q, want %q", tt.input, tt.targetCase, result, tt.expected)
			}
		})
	}
}

func TestSplitWords(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{"camelCase", "userName", []string{"user", "Name"}},
		{"PascalCase", "UserName", []string{"User", "Name"}},
		{"snake_case", "user_name", []string{"user", "name"}},
		{"kebab-case", "user-name", []string{"user", "name"}},
		{"space separated", "user name", []string{"user", "name"}},
		{"mixed", "user_Name-id", []string{"user", "Name", "id"}},
		{"acronym", "HTTPServer", []string{"HTTP", "Server"}},
		{"empty string", "", []string{}},
		{"single word", "user", []string{"user"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitWords(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("splitWords(%q) returned %d words, want %d", tt.input, len(result), len(tt.expected))
				return
			}
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("splitWords(%q)[%d] = %q, want %q", tt.input, i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestCapitalize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"lowercase", "hello", "Hello"},
		{"uppercase", "HELLO", "Hello"},
		{"mixed case", "hELLO", "Hello"},
		{"single char", "h", "H"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := capitalize(tt.input)
			if result != tt.expected {
				t.Errorf("capitalize(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// Benchmark tests
func BenchmarkToCamelCase(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ToCamelCase("user_name_example")
	}
}

func BenchmarkToPascalCase(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ToPascalCase("user_name_example")
	}
}

func BenchmarkToSnakeCase(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ToSnakeCase("UserNameExample")
	}
}

func BenchmarkToKebabCase(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ToKebabCase("UserNameExample")
	}
}
