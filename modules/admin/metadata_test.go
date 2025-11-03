package admin

import (
	"testing"

	"github.com/kousha/gometa/modules/parser"
)

// TestGenerateAdminMetadata tests metadata generation
func TestGenerateAdminMetadata(t *testing.T) {
	config := DefaultAdminConfig()

	enrichedStruct := &parser.EnrichedStruct{
		StructDefinition: &parser.StructDefinition{
			Name:     "User",
			Comments: []string{"User represents a user account"},
		},
		EnrichedFields: []*parser.EnrichedField{
			{
				FieldDefinition: &parser.FieldDefinition{
					Name: "ID",
					Type: "uint",
					Tags: map[string]string{"json": "id"},
				},
			},
			{
				FieldDefinition: &parser.FieldDefinition{
					Name: "Email",
					Type: "string",
					Tags: map[string]string{"json": "email", "validate": "required,email"},
				},
			},
			{
				FieldDefinition: &parser.FieldDefinition{
					Name: "Name",
					Type: "string",
					Tags: map[string]string{"json": "name", "validate": "required,min=2,max=100"},
				},
			},
		},
	}

	metadata, err := GenerateAdminMetadata(enrichedStruct, config)
	if err != nil {
		t.Fatalf("GenerateAdminMetadata failed: %v", err)
	}

	if metadata.EntityName != "User" {
		t.Errorf("Expected entity name 'User', got '%s'", metadata.EntityName)
	}

	if metadata.TableName != "user" {
		t.Errorf("Expected table name 'user', got '%s'", metadata.TableName)
	}

	if metadata.PluralName != "Users" {
		t.Errorf("Expected plural name 'Users', got '%s'", metadata.PluralName)
	}

	if len(metadata.Fields) != 3 {
		t.Errorf("Expected 3 fields, got %d", len(metadata.Fields))
	}

	if len(metadata.Actions) == 0 {
		t.Error("Expected actions to be generated")
	}
}

// TestGenerateAdminMetadata_WithValidation tests validation rule extraction
func TestGenerateAdminMetadata_WithValidation(t *testing.T) {
	config := DefaultAdminConfig()
	config.IncludeValidation = true

	enrichedStruct := &parser.EnrichedStruct{
		StructDefinition: &parser.StructDefinition{
			Name: "User",
		},
		EnrichedFields: []*parser.EnrichedField{
			{
				FieldDefinition: &parser.FieldDefinition{
					Name: "Email",
					Type: "string",
					Tags: map[string]string{"json": "email", "validate": "required,email"},
				},
			},
			{
				FieldDefinition: &parser.FieldDefinition{
					Name: "Name",
					Type: "string",
					Tags: map[string]string{"json": "name", "validate": "required,min=2,max=100"},
				},
			},
		},
	}

	metadata, err := GenerateAdminMetadata(enrichedStruct, config)
	if err != nil {
		t.Fatalf("GenerateAdminMetadata failed: %v", err)
	}

	if len(metadata.ValidationRules) != 2 {
		t.Errorf("Expected 2 validation rules, got %d", len(metadata.ValidationRules))
	}
}

// TestGenerateAdminMetadata_InvalidInput tests error handling
func TestGenerateAdminMetadata_InvalidInput(t *testing.T) {
	config := DefaultAdminConfig()

	tests := []struct {
		name           string
		enrichedStruct *parser.EnrichedStruct
	}{
		{
			name:           "nil struct",
			enrichedStruct: nil,
		},
		{
			name: "nil struct definition",
			enrichedStruct: &parser.EnrichedStruct{
				StructDefinition: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := GenerateAdminMetadata(tt.enrichedStruct, config)
			if err == nil {
				t.Error("Expected error with invalid input, got nil")
			}
		})
	}
}

// TestToSnakeCase tests camel case to snake case conversion
func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"User", "user"},
		{"UserProfile", "user_profile"},
		{"HTTPServer", "h_t_t_p_server"},
		{"", ""},
		{"A", "a"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toSnakeCase(tt.input)
			if result != tt.expected {
				t.Errorf("toSnakeCase(%s): expected %s, got %s", tt.input, tt.expected, result)
			}
		})
	}
}

// TestPluralize tests word pluralization
func TestPluralize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"User", "Users"},
		{"Post", "Posts"},
		{"Category", "Categories"},
		{"Box", "Boxes"},
		{"Class", "Classes"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := pluralize(tt.input)
			if result != tt.expected {
				t.Errorf("pluralize(%s): expected %s, got %s", tt.input, tt.expected, result)
			}
		})
	}
}

// TestExtractTargetEntity tests target entity extraction
func TestExtractTargetEntity(t *testing.T) {
	tests := []struct {
		fieldType string
		expected  string
	}{
		{"User", "User"},
		{"*User", "User"},
		{"[]User", "User"},
		{"[]*User", "User"},
		{"models.User", "User"},
		{"*models.User", "User"},
	}

	for _, tt := range tests {
		t.Run(tt.fieldType, func(t *testing.T) {
			result := extractTargetEntity(tt.fieldType)
			if result != tt.expected {
				t.Errorf("extractTargetEntity(%s): expected %s, got %s", tt.fieldType, tt.expected, result)
			}
		})
	}
}
