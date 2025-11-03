package admin

import (
	"testing"

	"github.com/kousha/gometa/modules/parser"
)

// Helper function to create test fields
func makeField(name, fieldType string, tags map[string]string) *parser.EnrichedField {
	return &parser.EnrichedField{
		FieldDefinition: &parser.FieldDefinition{
			Name: name,
			Type: fieldType,
			Tags: tags,
		},
	}
}

// TestInferWidget_BasicTypes tests widget inference for basic Go types
func TestInferWidget_BasicTypes(t *testing.T) {
	config := DefaultAdminConfig()

	tests := []struct {
		name           string
		field          *parser.EnrichedField
		expectedWidget WidgetType
	}{
		{"string field", makeField("Name", "string", map[string]string{"json": "name"}), WidgetText},
		{"int field", makeField("Age", "int", map[string]string{"json": "age"}), WidgetNumber},
		{"bool field", makeField("Active", "bool", map[string]string{"json": "active"}), WidgetCheckbox},
		{"time field", makeField("CreatedAt", "time.Time", map[string]string{"json": "created_at"}), WidgetDateTime},
		{"email field", makeField("Email", "string", map[string]string{"json": "email", "validate": "email"}), WidgetEmail},
		{"url field", makeField("Website", "string", map[string]string{"json": "website", "validate": "url"}), WidgetURL},
		{"password field", makeField("Password", "string", map[string]string{"json": "password"}), WidgetPassword},
		{"bio field", makeField("Bio", "string", map[string]string{"json": "bio"}), WidgetTextArea},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			widget := InferWidget(tt.field, config)
			if widget != tt.expectedWidget {
				t.Errorf("Expected widget %s, got %s", tt.expectedWidget, widget)
			}
		})
	}
}

// TestIsReadOnly tests read-only field detection
func TestIsReadOnly(t *testing.T) {
	tests := []struct {
		name     string
		field    *parser.EnrichedField
		expected bool
	}{
		{"ID field", makeField("ID", "uint", map[string]string{"json": "id"}), true},
		{"CreatedAt field", makeField("CreatedAt", "time.Time", map[string]string{"json": "created_at"}), true},
		{"UpdatedAt field", makeField("UpdatedAt", "time.Time", map[string]string{"json": "updated_at"}), true},
		{"Name field", makeField("Name", "string", map[string]string{"json": "name"}), false},
		{"json omit", makeField("Password", "string", map[string]string{"json": "-"}), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsReadOnly(tt.field)
			if result != tt.expected {
				t.Errorf("Expected IsReadOnly=%v, got %v", tt.expected, result)
			}
		})
	}
}

// TestIsRequired tests required field detection
func TestIsRequired(t *testing.T) {
	tests := []struct {
		name     string
		field    *parser.EnrichedField
		expected bool
	}{
		{"required validator", makeField("Email", "string", map[string]string{"json": "email", "validate": "required,email"}), true},
		{"not required", makeField("Bio", "string", map[string]string{"json": "bio"}), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsRequired(tt.field)
			if result != tt.expected {
				t.Errorf("Expected IsRequired=%v, got %v", tt.expected, result)
			}
		})
	}
}

// TestIsSortable tests sortable field detection
func TestIsSortable(t *testing.T) {
	if !IsSortable(makeField("Name", "string", map[string]string{"json": "name"})) {
		t.Error("Expected string field to be sortable")
	}
	if !IsSortable(makeField("Age", "int", map[string]string{"json": "age"})) {
		t.Error("Expected int field to be sortable")
	}
	if IsSortable(makeField("Author", "User", map[string]string{"json": "author"})) {
		t.Error("Expected struct field to not be sortable")
	}
}

// TestIsSearchable tests searchable field detection
func TestIsSearchable(t *testing.T) {
	if !IsSearchable(makeField("Name", "string", map[string]string{"json": "name"})) {
		t.Error("Expected string field to be searchable")
	}
	if IsSearchable(makeField("Age", "int", map[string]string{"json": "age"})) {
		t.Error("Expected int field to not be searchable")
	}
}

// TestExtractFieldOptions tests option extraction
func TestExtractFieldOptions(t *testing.T) {
	field := makeField("Role", "string", map[string]string{"json": "role", "validate": "oneof=admin user guest"})
	options := ExtractFieldOptions(field)

	if len(options) != 3 {
		t.Errorf("Expected 3 options, got %d", len(options))
	}

	expectedValues := []string{"admin", "user", "guest"}
	for i, expected := range expectedValues {
		if i >= len(options) || options[i].Value != expected {
			t.Errorf("Expected option value %s at index %d", expected, i)
		}
	}
}

// TestIsStructType tests struct type detection
func TestIsStructType(t *testing.T) {
	tests := []struct {
		goType   string
		expected bool
	}{
		{"string", false},
		{"int", false},
		{"bool", false},
		{"User", true},
		{"*User", true},
		{"time.Time", false}, // time.Time is not detected as struct by our simple logic
		{"interface{}", false},
	}

	for _, tt := range tests {
		t.Run(tt.goType, func(t *testing.T) {
			result := isStructType(tt.goType)
			if result != tt.expected {
				t.Errorf("isStructType(%s): expected %v, got %v", tt.goType, tt.expected, result)
			}
		})
	}
}

// TestFormatLabel tests label formatting
func TestFormatLabel(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"user_name", "User Name"},
		{"first-name", "First Name"},
		{"email", "Email"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := formatLabel(tt.input)
			if result != tt.expected {
				t.Errorf("formatLabel(%s): expected %s, got %s", tt.input, tt.expected, result)
			}
		})
	}
}
