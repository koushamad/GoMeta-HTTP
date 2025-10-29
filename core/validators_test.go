package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
)

// TestGetValidator tests validator initialization
func TestGetValidator(t *testing.T) {
	v1 := getValidator()
	v2 := getValidator()

	if v1 != v2 {
		t.Error("getValidator() should return the same instance (singleton pattern)")
	}

	if v1 == nil {
		t.Error("getValidator() should not return nil")
	}
}

// TestValidateDirExists tests the direxists validator
func TestValidateDirExists(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "empty string",
			path:     "",
			expected: true, // Empty strings should pass (let "required" handle)
		},
		{
			name:     "existing directory",
			path:     tmpDir,
			expected: true,
		},
		{
			name:     "non-existent directory",
			path:     filepath.Join(tmpDir, "nonexistent"),
			expected: false,
		},
		{
			name:     "file instead of directory",
			path:     createTempFile(t, tmpDir),
			expected: false,
		},
	}

	type TestStruct struct {
		Path string `validate:"direxists"`
	}

	validate := getValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := TestStruct{Path: tt.path}
			err := validate.Struct(s)

			hasError := err != nil
			if hasError == tt.expected {
				t.Errorf("validateDirExists(%q) error = %v, expected valid = %v", tt.path, hasError, tt.expected)
			}
		})
	}
}

// TestValidateLogLevel tests the loglevel validator
func TestValidateLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		expected bool
	}{
		{"empty string", "", true},
		{"debug", "debug", true},
		{"info", "info", true},
		{"warn", "warn", true},
		{"error", "error", true},
		{"DEBUG uppercase", "DEBUG", true},
		{"Info mixed case", "Info", true},
		{"invalid level", "trace", false},
		{"invalid level", "fatal", false},
	}

	type TestStruct struct {
		Level string `validate:"loglevel"`
	}

	validate := getValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := TestStruct{Level: tt.level}
			err := validate.Struct(s)

			hasError := err != nil
			if hasError == tt.expected {
				t.Errorf("validateLogLevel(%q) error = %v, expected valid = %v", tt.level, hasError, tt.expected)
			}
		})
	}
}

// TestValidateLogFormat tests the logformat validator
func TestValidateLogFormat(t *testing.T) {
	tests := []struct {
		name     string
		format   string
		expected bool
	}{
		{"empty string", "", true},
		{"text", "text", true},
		{"json", "json", true},
		{"TEXT uppercase", "TEXT", true},
		{"Json mixed case", "Json", true},
		{"invalid format", "xml", false},
		{"invalid format", "yaml", false},
	}

	type TestStruct struct {
		Format string `validate:"logformat"`
	}

	validate := getValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := TestStruct{Format: tt.format}
			err := validate.Struct(s)

			hasError := err != nil
			if hasError == tt.expected {
				t.Errorf("validateLogFormat(%q) error = %v, expected valid = %v", tt.format, hasError, tt.expected)
			}
		})
	}
}

// TestValidateLogOutput tests the logoutput validator
func TestValidateLogOutput(t *testing.T) {
	tests := []struct {
		name     string
		output   string
		expected bool
	}{
		{"empty string", "", true},
		{"stdout", "stdout", true},
		{"stderr", "stderr", true},
		{"STDOUT uppercase", "STDOUT", true},
		{"Stderr mixed case", "Stderr", true},
		{"invalid output", "file", false},
		{"invalid output", "null", false},
	}

	type TestStruct struct {
		Output string `validate:"logoutput"`
	}

	validate := getValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := TestStruct{Output: tt.output}
			err := validate.Struct(s)

			hasError := err != nil
			if hasError == tt.expected {
				t.Errorf("validateLogOutput(%q) error = %v, expected valid = %v", tt.output, hasError, tt.expected)
			}
		})
	}
}

// TestValidateAlphanumDash tests the alphanum_dash validator
func TestValidateAlphanumDash(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected bool
	}{
		{"empty string", "", true},
		{"alphanumeric only", "gometa", true},
		{"with dashes", "go-meta", true},
		{"with numbers", "gometa123", true},
		{"complex valid", "my-project-123", true},
		{"uppercase", "GoMeta", true},
		{"with underscore", "go_meta", false},
		{"with space", "go meta", false},
		{"with special char", "gometa!", false},
		{"with dot", "go.meta", false},
	}

	type TestStruct struct {
		Name string `validate:"alphanum_dash"`
	}

	validate := getValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := TestStruct{Name: tt.value}
			err := validate.Struct(s)

			hasError := err != nil
			if hasError == tt.expected {
				t.Errorf("validateAlphanumDash(%q) error = %v, expected valid = %v", tt.value, hasError, tt.expected)
			}
		})
	}
}

// TestStructFieldToYAMLPath tests YAML path conversion
func TestStructFieldToYAMLPath(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		expected  string
	}{
		{
			name:      "simple field",
			namespace: "Config.Version",
			expected:  "version",
		},
		{
			name:      "nested config",
			namespace: "Config.PathsConfig.Models",
			expected:  "paths.models",
		},
		{
			name:      "logging config",
			namespace: "Config.LoggingConfig.Level",
			expected:  "logging.level",
		},
		{
			name:      "project config",
			namespace: "Config.ProjectConfig.Name",
			expected:  "project.name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := structFieldToYAMLPath(tt.namespace)
			if result != tt.expected {
				t.Errorf("structFieldToYAMLPath(%q) = %q, want %q", tt.namespace, result, tt.expected)
			}
		})
	}
}

// TestFormatFieldError tests error message formatting
func TestFormatFieldError(t *testing.T) {
	validate := getValidator()

	// Test required field error
	type RequiredTest struct {
		Name string `validate:"required"`
	}
	s := RequiredTest{Name: ""}
	err := validate.Struct(s)
	if err != nil {
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			for _, fieldErr := range validationErrs {
				formatted := formatFieldError(fieldErr)
				if formatted == "" {
					t.Error("formatFieldError should not return empty string")
				}
				// Should contain suggested fix
				if len(formatted) < 20 {
					t.Errorf("formatFieldError returned too short message: %s", formatted)
				}
			}
		}
	}

	// Test direxists error
	type DirTest struct {
		Path string `validate:"direxists"`
	}
	d := DirTest{Path: "/nonexistent/path"}
	err = validate.Struct(d)
	if err != nil {
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			for _, fieldErr := range validationErrs {
				formatted := formatFieldError(fieldErr)
				if formatted == "" {
					t.Error("formatFieldError should not return empty string")
				}
			}
		}
	}
}

// TestFormatValidationErrors tests formatting of multiple errors
func TestFormatValidationErrors(t *testing.T) {
	validate := getValidator()

	type TestStruct struct {
		Name  string `validate:"required"`
		Level string `validate:"loglevel"`
		Path  string `validate:"direxists"`
	}

	s := TestStruct{
		Name:  "",
		Level: "invalid",
		Path:  "/nonexistent",
	}

	err := validate.Struct(s)
	if err != nil {
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			formatted := formatValidationErrors(validationErrs)

			if formatted == "" {
				t.Error("formatValidationErrors should not return empty string")
			}

			// Should contain header
			if len(formatted) < 50 {
				t.Errorf("formatValidationErrors returned too short message: %s", formatted)
			}

			// Should mention "Configuration validation failed"
			if len(formatted) > 0 && !strings.HasPrefix(formatted, "Configuration validation failed") {
				// Get first 50 chars for error message
				prefix := formatted
				if len(prefix) > 50 {
					prefix = prefix[:50]
				}
				t.Errorf("formatValidationErrors should start with 'Configuration validation failed', got: %s", prefix)
			}
		}
	}
}

// BenchmarkConfigValidation benchmarks config validation performance
func BenchmarkConfigValidation(b *testing.B) {
	// Create valid config
	config := DefaultConfig()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = config.Validate()
	}
}

// Helper function to create a temporary file
func createTempFile(t *testing.T, dir string) string {
	t.Helper()
	f, err := os.CreateTemp(dir, "testfile")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer f.Close()
	return f.Name()
}
