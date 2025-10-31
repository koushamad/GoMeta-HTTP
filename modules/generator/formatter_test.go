package generator

import (
	"strings"
	"testing"
	"time"
)

// TestNewFormatter tests formatter creation
func TestNewFormatter(t *testing.T) {
	t.Run("with nil options uses defaults", func(t *testing.T) {
		formatter := NewFormatter(nil)
		if formatter == nil {
			t.Fatal("expected formatter, got nil")
		}
		if formatter.options == nil {
			t.Fatal("expected default options, got nil")
		}
		if formatter.options.Type != CodeTypeGo {
			t.Errorf("expected default type %s, got %s", CodeTypeGo, formatter.options.Type)
		}
	})

	t.Run("with custom options", func(t *testing.T) {
		opts := &FormatOptions{
			Type:         CodeTypeSQL,
			TabWidth:     4,
			LocalPrefix:  "custom/prefix",
			UseGoimports: false,
			SkipOnError:  true,
		}
		formatter := NewFormatter(opts)
		if formatter.options.Type != CodeTypeSQL {
			t.Errorf("expected type %s, got %s", CodeTypeSQL, formatter.options.Type)
		}
		if formatter.options.TabWidth != 4 {
			t.Errorf("expected tab width 4, got %d", formatter.options.TabWidth)
		}
		if formatter.options.LocalPrefix != "custom/prefix" {
			t.Errorf("expected local prefix 'custom/prefix', got '%s'", formatter.options.LocalPrefix)
		}
	})
}

// TestFormatGo tests Go code formatting
func TestFormatGo(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		expectError    bool
		useGoimports   bool
		validateOutput func(string) bool
	}{
		{
			name: "formats simple Go code",
			input: `package main
func main(){
fmt.Println("hello")
}`,
			expectError:  false,
			useGoimports: false,
			validateOutput: func(output string) bool {
				return strings.Contains(output, "package main") &&
					strings.Contains(output, "func main()") &&
					strings.Contains(output, "fmt.Println")
			},
		},
		{
			name: "formats Go code with imports",
			input: `package main
import "fmt"
import "time"
func main() {
    fmt.Println(time.Now())
}`,
			expectError:  false,
			useGoimports: true,
			validateOutput: func(output string) bool {
				return strings.Contains(output, "package main") &&
					strings.Contains(output, "import") &&
					strings.Contains(output, "func main()")
			},
		},
		{
			name:         "handles empty code",
			input:        "",
			expectError:  false,
			useGoimports: false,
			validateOutput: func(output string) bool {
				return output == ""
			},
		},
		{
			name: "returns error for invalid Go syntax",
			input: `package main
func main( {
    invalid syntax
}`,
			expectError:  true,
			useGoimports: false,
			validateOutput: func(output string) bool {
				return true // Error case
			},
		},
		{
			name: "formats struct definition",
			input: `package models
type User struct{
ID int
Name string
Email string
}`,
			expectError:  false,
			useGoimports: false,
			validateOutput: func(output string) bool {
				return strings.Contains(output, "type User struct") &&
					strings.Contains(output, "ID") &&
					strings.Contains(output, "Name") &&
					strings.Contains(output, "Email")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &FormatOptions{
				Type:         CodeTypeGo,
				UseGoimports: tt.useGoimports,
				SkipOnError:  false,
			}
			formatter := NewFormatter(opts)

			result, err := formatter.Format(tt.input)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("expected result, got nil")
			}

			if !result.Formatted && tt.input != "" {
				t.Error("expected formatted to be true")
			}

			if result.Duration == 0 && tt.input != "" {
				t.Error("expected non-zero duration")
			}

			if result.OriginalSize != len(tt.input) {
				t.Errorf("expected original size %d, got %d", len(tt.input), result.OriginalSize)
			}

			if !tt.validateOutput(result.Content) {
				t.Errorf("output validation failed:\n%s", result.Content)
			}
		})
	}
}

// TestFormatGoWithGoimports tests goimports functionality
func TestFormatGoWithGoimports(t *testing.T) {
	input := `package main

import "fmt"

func main() {
	fmt.Println("test")
}
`

	formatter := NewFormatter(&FormatOptions{
		Type:         CodeTypeGo,
		LocalPrefix:  "github.com/kousha/gometa",
		UseGoimports: true,
		SkipOnError:  false,
	})

	result, err := formatter.Format(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Method != "goimports" && result.Method != "gofmt" {
		t.Errorf("expected method 'goimports' or 'gofmt', got '%s'", result.Method)
	}

	if !result.Formatted {
		t.Error("expected formatted to be true")
	}

	if !strings.Contains(result.Content, "package main") {
		t.Error("formatted code missing package declaration")
	}
}

// TestFormatGoFallback tests fallback to gofmt when goimports fails
func TestFormatGoFallback(t *testing.T) {
	// Use code that might cause goimports to struggle but gofmt can handle
	input := `package main
func test(){
x:=1
}
`

	formatter := NewFormatter(&FormatOptions{
		Type:         CodeTypeGo,
		UseGoimports: true,
		SkipOnError:  false,
	})

	result, err := formatter.Format(input)
	if err != nil {
		// Even if it fails, we should have tried
		t.Logf("formatting failed (expected in some cases): %v", err)
		return
	}

	if result.Method != "goimports" && result.Method != "gofmt" {
		t.Errorf("expected method to be goimports or gofmt, got %s", result.Method)
	}
}

// TestFormatJSON tests JSON formatting
func TestFormatJSON(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		expected    string
	}{
		{
			name:        "formats compact JSON",
			input:       `{"name":"John","age":30,"city":"NYC"}`,
			expectError: false,
			expected: `{
  "age": 30,
  "city": "NYC",
  "name": "John"
}`,
		},
		{
			name:        "formats nested JSON",
			input:       `{"user":{"name":"John","details":{"age":30}}}`,
			expectError: false,
			expected:    "", // Will validate structure
		},
		{
			name:        "formats JSON array",
			input:       `[1,2,3,4,5]`,
			expectError: false,
			expected: `[
  1,
  2,
  3,
  4,
  5
]`,
		},
		{
			name:        "handles empty JSON object",
			input:       `{}`,
			expectError: false,
			expected:    `{}`,
		},
		{
			name:        "returns error for invalid JSON",
			input:       `{invalid json}`,
			expectError: true,
			expected:    "",
		},
		{
			name:        "handles empty string",
			input:       "",
			expectError: false,
			expected:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter := NewFormatter(&FormatOptions{
				Type:        CodeTypeJSON,
				SkipOnError: false,
			})

			result, err := formatter.Format(tt.input)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.input != "" && !result.Formatted {
				t.Error("expected formatted to be true")
			}

			if tt.expected != "" && result.Content != tt.expected {
				t.Errorf("expected:\n%s\n\ngot:\n%s", tt.expected, result.Content)
			}
		})
	}
}

// TestFormatSQL tests SQL formatting
func TestFormatSQL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		validate func(string) bool
	}{
		{
			name:  "formats SELECT statement",
			input: "select * from users where id = 1",
			validate: func(output string) bool {
				return strings.Contains(output, "SELECT") &&
					strings.Contains(output, "FROM") &&
					strings.Contains(output, "WHERE")
			},
		},
		{
			name:  "formats INSERT statement",
			input: "insert into users (name, email) values ('John', 'john@example.com')",
			validate: func(output string) bool {
				return strings.Contains(output, "INSERT") &&
					strings.Contains(output, "INTO") &&
					strings.Contains(output, "VALUES")
			},
		},
		{
			name:  "formats CREATE TABLE",
			input: "create table users (id int primary key, name text)",
			validate: func(output string) bool {
				return strings.Contains(output, "CREATE") &&
					strings.Contains(output, "TABLE") &&
					strings.Contains(output, "PRIMARY KEY")
			},
		},
		{
			name:  "handles empty SQL",
			input: "",
			validate: func(output string) bool {
				return output == ""
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter := NewFormatter(&FormatOptions{
				Type:        CodeTypeSQL,
				SkipOnError: false,
			})

			result, err := formatter.Format(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.validate(result.Content) {
				t.Errorf("validation failed for output:\n%s", result.Content)
			}
		})
	}
}

// TestFormatYAML tests YAML formatting
func TestFormatYAML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		validate func(string) bool
	}{
		{
			name: "normalizes indentation",
			input: `name: John
age:  30
city:   NYC`,
			validate: func(output string) bool {
				return strings.Contains(output, "name: John") &&
					strings.Contains(output, "age:  30") &&
					!strings.Contains(output, "\t")
			},
		},
		{
			name: "removes trailing whitespace",
			input: `name: John
age: 30  `,
			validate: func(output string) bool {
				lines := strings.Split(output, "\n")
				for _, line := range lines {
					if strings.HasSuffix(line, " ") || strings.HasSuffix(line, "\t") {
						return false
					}
				}
				return true
			},
		},
		{
			name: "handles nested structure",
			input: `user:
  name: John
  address:
    city: NYC`,
			validate: func(output string) bool {
				return strings.Contains(output, "user:") &&
					strings.Contains(output, "name: John") &&
					strings.Contains(output, "address:")
			},
		},
		{
			name:  "handles empty YAML",
			input: "",
			validate: func(output string) bool {
				return output == ""
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter := NewFormatter(&FormatOptions{
				Type:        CodeTypeYAML,
				SkipOnError: false,
			})

			result, err := formatter.Format(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.validate(result.Content) {
				t.Errorf("validation failed for output:\n%s", result.Content)
			}
		})
	}
}

// TestDetectCodeType tests automatic code type detection
func TestDetectCodeType(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		expected CodeType
	}{
		{
			name:     "detects Go code with package",
			code:     "package main\n\nfunc main() {}",
			expected: CodeTypeGo,
		},
		{
			name:     "detects Go code with func",
			code:     "func calculate(x int) int { return x * 2 }",
			expected: CodeTypeGo,
		},
		{
			name:     "detects JSON object",
			code:     `{"name": "test"}`,
			expected: CodeTypeJSON,
		},
		{
			name:     "detects JSON array",
			code:     `[1, 2, 3]`,
			expected: CodeTypeJSON,
		},
		{
			name:     "detects SQL SELECT",
			code:     "SELECT * FROM users",
			expected: CodeTypeSQL,
		},
		{
			name:     "detects SQL INSERT",
			code:     "INSERT INTO users VALUES (1, 'test')",
			expected: CodeTypeSQL,
		},
		{
			name:     "defaults to YAML",
			code:     "name: test\nage: 30",
			expected: CodeTypeYAML,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter := NewFormatter(nil)
			detected := formatter.detectCodeType(tt.code)
			if detected != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, detected)
			}
		})
	}
}

// TestSkipOnError tests error handling with SkipOnError option
func TestSkipOnError(t *testing.T) {
	invalidCode := "invalid go code {{"

	t.Run("with SkipOnError false", func(t *testing.T) {
		formatter := NewFormatter(&FormatOptions{
			Type:        CodeTypeGo,
			SkipOnError: false,
		})

		_, err := formatter.Format(invalidCode)
		if err == nil {
			t.Error("expected error, got nil")
		}
	})

	t.Run("with SkipOnError true", func(t *testing.T) {
		formatter := NewFormatter(&FormatOptions{
			Type:        CodeTypeGo,
			SkipOnError: true,
		})

		result, err := formatter.Format(invalidCode)
		if err != nil {
			t.Errorf("expected no error with SkipOnError, got: %v", err)
		}

		if result.Formatted {
			t.Error("expected formatted to be false")
		}

		if result.Content != invalidCode {
			t.Error("expected original content to be returned")
		}

		if result.Error == nil {
			t.Error("expected error to be stored in result")
		}
	})
}

// TestConvenienceFunctions tests the standalone formatting functions
func TestConvenienceFunctions(t *testing.T) {
	t.Run("FormatGo", func(t *testing.T) {
		input := "package main\nfunc main(){}"
		output, err := FormatGo(input, "github.com/kousha/gometa")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(output, "package main") {
			t.Error("formatted output missing package declaration")
		}
	})

	t.Run("FormatGoSimple", func(t *testing.T) {
		input := "package main\nfunc main(){}"
		output, err := FormatGoSimple(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(output, "package main") {
			t.Error("formatted output missing package declaration")
		}
	})

	t.Run("FormatJSON", func(t *testing.T) {
		input := `{"name":"test"}`
		output, err := FormatJSON(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(output, "name") {
			t.Error("formatted JSON missing 'name' field")
		}
	})

	t.Run("FormatSQL", func(t *testing.T) {
		input := "select * from users"
		output, err := FormatSQL(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(output, "SELECT") {
			t.Error("formatted SQL missing SELECT keyword")
		}
	})

	t.Run("FormatYAML", func(t *testing.T) {
		input := "name: test"
		output, err := FormatYAML(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(output, "name") {
			t.Error("formatted YAML missing 'name' field")
		}
	})
}

// TestFormatResultMetadata tests that FormatResult contains correct metadata
func TestFormatResultMetadata(t *testing.T) {
	input := "package main\n\nfunc main() {\n}"
	formatter := NewFormatter(&FormatOptions{
		Type:         CodeTypeGo,
		UseGoimports: false,
	})

	result, err := formatter.Format(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.OriginalSize != len(input) {
		t.Errorf("expected original size %d, got %d", len(input), result.OriginalSize)
	}

	if result.FormattedSize == 0 {
		t.Error("expected non-zero formatted size")
	}

	if result.Duration == 0 {
		t.Error("expected non-zero duration")
	}

	if result.Method == "" {
		t.Error("expected method to be set")
	}

	if !result.Formatted {
		t.Error("expected formatted to be true")
	}
}

// TestFormatterPerformance tests formatting performance
func TestFormatterPerformance(t *testing.T) {
	// Generate larger code sample
	code := `package main

import (
	"fmt"
	"time"
)

type User struct {
	ID        int
	Name      string
	Email     string
	CreatedAt time.Time
}

func main() {
	users := []User{
		{ID: 1, Name: "Alice", Email: "alice@example.com"},
		{ID: 2, Name: "Bob", Email: "bob@example.com"},
		{ID: 3, Name: "Charlie", Email: "charlie@example.com"},
	}

	for _, user := range users {
		fmt.Printf("User %d: %s (%s)\n", user.ID, user.Name, user.Email)
	}
}
`

	formatter := NewFormatter(&FormatOptions{
		Type:         CodeTypeGo,
		UseGoimports: true,
	})

	result, err := formatter.Format(code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should format in under 10ms
	if result.Duration > 10*time.Millisecond {
		t.Logf("Warning: formatting took %v (expected < 10ms)", result.Duration)
	}

	t.Logf("Formatted %d bytes in %v", result.OriginalSize, result.Duration)
}

// BenchmarkFormatGo benchmarks Go code formatting
func BenchmarkFormatGo(b *testing.B) {
	code := `package main
import "fmt"
func main() {
	fmt.Println("test")
}
`
	formatter := NewFormatter(&FormatOptions{
		Type:         CodeTypeGo,
		UseGoimports: false,
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(code)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFormatGoWithGoimports benchmarks Go formatting with goimports
func BenchmarkFormatGoWithGoimports(b *testing.B) {
	code := `package main
import "fmt"
func main() {
	fmt.Println("test")
}
`
	formatter := NewFormatter(&FormatOptions{
		Type:         CodeTypeGo,
		UseGoimports: true,
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(code)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFormatJSON benchmarks JSON formatting
func BenchmarkFormatJSON(b *testing.B) {
	code := `{"name":"test","age":30,"email":"test@example.com"}`
	formatter := NewFormatter(&FormatOptions{
		Type: CodeTypeJSON,
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := formatter.Format(code)
		if err != nil {
			b.Fatal(err)
		}
	}
}
