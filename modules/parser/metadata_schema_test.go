package parser

import (
	"encoding/json"
	"testing"
)

func TestNewMetadataSchema(t *testing.T) {
	schema := NewMetadataSchema("test/pkg")

	if schema == nil {
		t.Fatal("expected schema, got nil")
	}

	if schema.Version == "" {
		t.Error("expected version to be set")
	}

	if schema.SourcePackage != "test/pkg" {
		t.Errorf("got source package %s, want test/pkg", schema.SourcePackage)
	}

	if schema.Structs == nil {
		t.Error("expected structs slice to be initialized")
	}

	if schema.Statistics == nil {
		t.Error("expected statistics to be initialized")
	}
}

func TestConvertToSchema(t *testing.T) {
	// Create test data
	structDef := &StructDefinition{
		Name:       "User",
		Package:    "models",
		File:       "user.go",
		IsExported: true,
		Fields: []*FieldDefinition{
			{
				Name:       "ID",
				Type:       "int",
				IsExported: true,
			},
			{
				Name:       "Name",
				Type:       "string",
				IsExported: true,
			},
		},
	}

	enriched := []*EnrichedStruct{
		enrichStruct(structDef, []*StructDefinition{structDef}),
	}

	relationships := make(map[string]*RelationshipMap)
	relationships["User"] = &RelationshipMap{
		Direct:  []*Relationship{},
		Reverse: []*Relationship{},
	}

	schema, err := ConvertToSchema(enriched, relationships)
	if err != nil {
		t.Fatalf("failed to convert to schema: %v", err)
	}

	if schema == nil {
		t.Fatal("expected schema, got nil")
	}

	if len(schema.Structs) != 1 {
		t.Errorf("got %d structs, want 1", len(schema.Structs))
	}

	if schema.Structs[0].Name != "User" {
		t.Errorf("got struct name %s, want User", schema.Structs[0].Name)
	}
}

func TestConvertToSchema_NilInput(t *testing.T) {
	_, err := ConvertToSchema(nil, nil)
	if err == nil {
		t.Error("expected error for nil input")
	}
}

func TestConvertStructToSchema(t *testing.T) {
	structDef := &StructDefinition{
		Name:       "Product",
		Package:    "models",
		File:       "product.go",
		Line:       10,
		Column:     1,
		IsExported: true,
		Comments:   []string{"Product represents a product"},
	}

	enriched := enrichStruct(structDef, []*StructDefinition{structDef})

	relMap := &RelationshipMap{
		Direct:  []*Relationship{},
		Reverse: []*Relationship{},
	}

	schema := convertStructToSchema(enriched, relMap)

	if schema == nil {
		t.Fatal("expected schema, got nil")
	}

	if schema.Name != "Product" {
		t.Errorf("got name %s, want Product", schema.Name)
	}

	if schema.Package != "models" {
		t.Errorf("got package %s, want models", schema.Package)
	}

	if schema.TypeInfo == nil {
		t.Error("expected type info to be set")
	}
}

func TestConvertFieldToSchema(t *testing.T) {
	field := &FieldDefinition{
		Name:       "Email",
		Type:       "string",
		IsExported: true,
		Tags: map[string]string{
			"json":     "email",
			"validate": "required,email",
		},
		Comments: []string{"Email address"},
	}

	typeInfo := ClassifyType(field.Type, []*StructDefinition{})

	enrichedField := &EnrichedField{
		FieldDefinition: field,
		TypeInfo:        typeInfo,
	}

	schema := convertFieldToSchema(enrichedField)

	if schema == nil {
		t.Fatal("expected schema, got nil")
	}

	if schema.Name != "Email" {
		t.Errorf("got name %s, want Email", schema.Name)
	}

	if schema.TypeClassification != "primitive" {
		t.Errorf("got classification %s, want primitive", schema.TypeClassification)
	}

	if len(schema.ValidationRules) == 0 {
		t.Error("expected validation rules to be parsed")
	}
}

func TestCalculateStructTypeInfo(t *testing.T) {
	structDef := &StructDefinition{
		Name:    "TestStruct",
		Package: "test",
		Fields: []*FieldDefinition{
			{Name: "ID", Type: "int", IsExported: true},
			{Name: "Name", Type: "string", IsExported: true},
			{Name: "internal", Type: "bool", IsExported: false},
		},
	}

	enriched := enrichStruct(structDef, []*StructDefinition{structDef})

	info := calculateStructTypeInfo(enriched)

	if info == nil {
		t.Fatal("expected type info, got nil")
	}

	if info.FieldCount != 3 {
		t.Errorf("got %d fields, want 3", info.FieldCount)
	}

	if info.ExportedCount != 2 {
		t.Errorf("got %d exported fields, want 2", info.ExportedCount)
	}

	if !info.HasPrimitiveFields {
		t.Error("expected HasPrimitiveFields to be true")
	}
}

func TestCalculateStatistics(t *testing.T) {
	schema := &MetadataSchema{
		Structs: []*StructSchema{
			{
				Name:   "User",
				Fields: []*FieldSchema{{Name: "ID"}, {Name: "Name"}},
				DirectRelationships: []*RelationshipSchema{
					{Type: "has_one"},
				},
				Annotations: &AnnotationSchema{
					Model: &SingleAnnotation{Name: "model"},
					Count: 1,
				},
			},
			{
				Name:   "Product",
				Fields: []*FieldSchema{{Name: "ID"}},
			},
		},
		SourceFiles: []string{"user.go", "product.go"},
	}

	stats := calculateStatistics(schema)

	if stats == nil {
		t.Fatal("expected statistics, got nil")
	}

	if stats.TotalStructs != 2 {
		t.Errorf("got %d structs, want 2", stats.TotalStructs)
	}

	if stats.TotalFields != 3 {
		t.Errorf("got %d fields, want 3", stats.TotalFields)
	}

	if stats.FilesParsed != 2 {
		t.Errorf("got %d files parsed, want 2", stats.FilesParsed)
	}

	if stats.AnnotationCounts["model"] != 1 {
		t.Errorf("got %d model annotations, want 1", stats.AnnotationCounts["model"])
	}
}

func TestParseValidationRules(t *testing.T) {
	rules := parseValidationRules("email", "required,email")

	if len(rules) != 2 {
		t.Errorf("got %d rules, want 2", len(rules))
	}

	if rules[0].Field != "email" {
		t.Errorf("got field %s, want email", rules[0].Field)
	}

	if rules[0].Rule != "required" {
		t.Errorf("got rule %s, want required", rules[0].Rule)
	}
}

func TestParseValidationRules_WithParameters(t *testing.T) {
	rules := parseValidationRules("age", "min=18,max=100")

	if len(rules) != 2 {
		t.Errorf("got %d rules, want 2", len(rules))
	}

	if rules[0].Rule != "min" {
		t.Errorf("got rule %s, want min", rules[0].Rule)
	}

	if rules[0].Parameters["value"] != "18" {
		t.Errorf("got parameter value %s, want 18", rules[0].Parameters["value"])
	}
}

func TestSplitValidationRules(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "single rule",
			input:    "required",
			expected: 1,
		},
		{
			name:     "multiple rules comma",
			input:    "required,email",
			expected: 2,
		},
		{
			name:     "multiple rules pipe",
			input:    "required|email",
			expected: 2,
		},
		{
			name:     "empty",
			input:    "",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitValidationRules(tt.input)
			if len(result) != tt.expected {
				t.Errorf("got %d parts, want %d", len(result), tt.expected)
			}
		})
	}
}

func TestIndexByte(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		b        byte
		expected int
	}{
		{
			name:     "found",
			s:        "hello=world",
			b:        '=',
			expected: 5,
		},
		{
			name:     "not found",
			s:        "hello",
			b:        '=',
			expected: -1,
		},
		{
			name:     "first char",
			s:        "=hello",
			b:        '=',
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := indexByte(tt.s, tt.b)
			if result != tt.expected {
				t.Errorf("got %d, want %d", result, tt.expected)
			}
		})
	}
}

func TestMetadataSchema_ToJSON(t *testing.T) {
	schema := NewMetadataSchema("test")
	schema.Structs = []*StructSchema{
		{
			Name:    "User",
			Package: "models",
			Fields:  []*FieldSchema{},
		},
	}

	bytes, err := schema.ToJSON()
	if err != nil {
		t.Fatalf("failed to convert to JSON: %v", err)
	}

	if len(bytes) == 0 {
		t.Error("expected JSON bytes, got empty")
	}

	// Verify it's valid JSON
	var result map[string]interface{}
	if err := json.Unmarshal(bytes, &result); err != nil {
		t.Errorf("invalid JSON: %v", err)
	}
}

func TestMetadataSchema_ToJSONPretty(t *testing.T) {
	schema := NewMetadataSchema("test")
	schema.Structs = []*StructSchema{
		{Name: "User", Package: "models"},
	}

	bytes, err := schema.ToJSONPretty()
	if err != nil {
		t.Fatalf("failed to convert to pretty JSON: %v", err)
	}

	if len(bytes) == 0 {
		t.Error("expected JSON bytes, got empty")
	}

	// Pretty JSON should have newlines
	if !containsByte(bytes, '\n') {
		t.Error("expected pretty JSON to contain newlines")
	}
}

func TestFromJSONSchema(t *testing.T) {
	original := NewMetadataSchema("test")
	original.Structs = []*StructSchema{
		{Name: "User", Package: "models", Fields: []*FieldSchema{}},
	}

	bytes, err := original.ToJSON()
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	parsed, err := FromJSONSchema(bytes)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if parsed.SourcePackage != "test" {
		t.Errorf("got source package %s, want test", parsed.SourcePackage)
	}

	if len(parsed.Structs) != 1 {
		t.Errorf("got %d structs, want 1", len(parsed.Structs))
	}
}

func TestFromJSONSchema_Invalid(t *testing.T) {
	_, err := FromJSONSchema([]byte("invalid json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestMetadataSchema_Validate(t *testing.T) {
	tests := []struct {
		name        string
		schema      *MetadataSchema
		expectError bool
	}{
		{
			name: "valid",
			schema: &MetadataSchema{
				Version:       "1.0.0",
				SourcePackage: "test",
				Structs:       []*StructSchema{{Name: "User"}},
			},
			expectError: false,
		},
		{
			name: "empty version",
			schema: &MetadataSchema{
				Version:       "",
				SourcePackage: "test",
				Structs:       []*StructSchema{{Name: "User"}},
			},
			expectError: true,
		},
		{
			name: "empty package",
			schema: &MetadataSchema{
				Version:       "1.0.0",
				SourcePackage: "",
				Structs:       []*StructSchema{{Name: "User"}},
			},
			expectError: true,
		},
		{
			name: "no structs",
			schema: &MetadataSchema{
				Version:       "1.0.0",
				SourcePackage: "test",
				Structs:       []*StructSchema{},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.schema.Validate()

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestContainsString(t *testing.T) {
	slice := []string{"foo", "bar", "baz"}

	if !containsString(slice, "bar") {
		t.Error("expected to find bar")
	}

	if containsString(slice, "qux") {
		t.Error("expected not to find qux")
	}

	// Empty slice
	if containsString([]string{}, "foo") {
		t.Error("expected not to find in empty slice")
	}
}

func TestConvertAnnotationsToSchema(t *testing.T) {
	annSet := &AnnotationSet{
		Model: &Annotation{
			Name:  "model",
			Value: "User",
		},
		HTTP: []*Annotation{
			{Name: "http", Value: "GET /users"},
		},
	}

	schema := convertAnnotationsToSchema(annSet)

	if schema == nil {
		t.Fatal("expected schema, got nil")
	}

	if schema.Model == nil {
		t.Error("expected model annotation")
	}

	if len(schema.HTTP) != 1 {
		t.Errorf("got %d HTTP annotations, want 1", len(schema.HTTP))
	}

	if schema.Count != 2 {
		t.Errorf("got count %d, want 2", schema.Count)
	}
}

func TestConvertAnnotationsToSchema_Nil(t *testing.T) {
	schema := convertAnnotationsToSchema(nil)
	if schema != nil {
		t.Error("expected nil for nil input")
	}
}

func TestConvertSingleAnnotation(t *testing.T) {
	ann := &Annotation{
		Name:       "model",
		Value:      "User",
		Properties: map[string]string{"table": "users"},
		Raw:        "@model: User table=users",
		LineNumber: 10,
	}

	single := convertSingleAnnotation(ann)

	if single == nil {
		t.Fatal("expected annotation, got nil")
	}

	if single.Name != "model" {
		t.Errorf("got name %s, want model", single.Name)
	}

	if single.Line != 10 {
		t.Errorf("got line %d, want 10", single.Line)
	}
}

func TestConvertRelationshipToSchema(t *testing.T) {
	rel := &Relationship{
		Type:          RelationHasOne,
		SourceStruct:  "User",
		SourcePackage: "models",
		SourceField:   "Profile",
		TargetStruct:  "Profile",
		TargetPackage: "models",
		Cardinality:   CardinalitySingle,
		IsOptional:    true,
	}

	schema := convertRelationshipToSchema(rel)

	if schema == nil {
		t.Fatal("expected schema, got nil")
	}

	if schema.Type != string(RelationHasOne) {
		t.Errorf("got type %s, want has_one", schema.Type)
	}

	if schema.SourceStruct != "User" {
		t.Errorf("got source struct %s, want User", schema.SourceStruct)
	}
}

// Helper function
func containsByte(data []byte, b byte) bool {
	for _, c := range data {
		if c == b {
			return true
		}
	}
	return false
}
