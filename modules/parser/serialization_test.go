package parser

import (
	"encoding/json"
	"strings"
	"testing"
)

// ==================== JSON CONVERSION TESTS ====================

// TestToJSON tests basic struct to JSON conversion
func TestToJSON(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:       "User",
			Package:    "models",
			File:       "user.go",
			IsExported: true,
			Line:       10,
			Column:     1,
			Comments:   []string{"User represents a system user"},
			Fields: []*FieldDefinition{
				{
					Name:       "ID",
					Type:       "string",
					IsExported: true,
					Tags:       map[string]string{"json": "id"},
					Comments:   []string{"ID is the primary key"},
				},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)
	relMap := DetectRelationships(enriched)

	metadata := &StructMetadata{
		Struct:        enriched[0],
		Relationships: relMap["User"],
	}

	jsonMeta, err := ToJSON(metadata)
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	if jsonMeta.StructName != "User" {
		t.Errorf("struct name: got %s, want User", jsonMeta.StructName)
	}
	if jsonMeta.Package != "models" {
		t.Errorf("package: got %s, want models", jsonMeta.Package)
	}
	if !jsonMeta.Exported {
		t.Error("expected exported to be true")
	}
	if len(jsonMeta.Fields) != 1 {
		t.Errorf("fields: got %d, want 1", len(jsonMeta.Fields))
	}

	field := jsonMeta.Fields[0]
	if field.Name != "ID" {
		t.Errorf("field name: got %s, want ID", field.Name)
	}
	if field.Type != "string" {
		t.Errorf("field type: got %s, want string", field.Type)
	}
	if field.TypeClassification != "primitive" {
		t.Errorf("type classification: got %s, want primitive", field.TypeClassification)
	}
}

// TestToJSONWithReferences tests JSON conversion with references
func TestToJSONWithReferences(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "Orders", Type: "[]*Order", IsExported: true},
			},
		},
		{
			Name:    "Order",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "User", Type: "*User", IsExported: true},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)
	relMap := DetectRelationships(enriched)

	// Convert User struct
	userMeta := &StructMetadata{
		Struct:        enriched[0],
		Relationships: relMap["User"],
	}

	jsonMeta, err := ToJSON(userMeta)
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	// Check relationships
	if len(jsonMeta.Relationships) != 1 {
		t.Errorf("relationships: got %d, want 1", len(jsonMeta.Relationships))
	}

	rel := jsonMeta.Relationships[0]
	if rel.Type != "has_many" {
		t.Errorf("relationship type: got %s, want has_many", rel.Type)
	}
	if rel.TargetStruct != "Order" {
		t.Errorf("target struct: got %s, want Order", rel.TargetStruct)
	}

	// Check reverse relationships
	if len(jsonMeta.ReverseRelationships) != 1 {
		t.Errorf("reverse relationships: got %d, want 1", len(jsonMeta.ReverseRelationships))
	}
}

// TestToJSONString tests JSON string conversion
func TestToJSONString(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)
	relMap := DetectRelationships(enriched)

	metadata := &StructMetadata{
		Struct:        enriched[0],
		Relationships: relMap["User"],
	}

	jsonStr, err := ToJSONString(metadata)
	if err != nil {
		t.Fatalf("ToJSONString failed: %v", err)
	}

	if !strings.Contains(jsonStr, "User") {
		t.Error("expected 'User' in JSON string")
	}

	// Verify it's valid JSON
	var result map[string]interface{}
	err = json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		t.Errorf("invalid JSON: %v", err)
	}
}

// TestToJSONBytes tests JSON bytes conversion
func TestToJSONBytes(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)
	relMap := DetectRelationships(enriched)

	metadata := &StructMetadata{
		Struct:        enriched[0],
		Relationships: relMap["User"],
	}

	jsonBytes, err := ToJSONBytes(metadata)
	if err != nil {
		t.Fatalf("ToJSONBytes failed: %v", err)
	}

	if len(jsonBytes) == 0 {
		t.Error("expected non-empty JSON bytes")
	}

	// Verify it's valid JSON
	var result map[string]interface{}
	err = json.Unmarshal(jsonBytes, &result)
	if err != nil {
		t.Errorf("invalid JSON: %v", err)
	}
}

// TestToJSONPretty tests pretty JSON printing
func TestToJSONPretty(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)
	relMap := DetectRelationships(enriched)

	metadata := &StructMetadata{
		Struct:        enriched[0],
		Relationships: relMap["User"],
	}

	prettyJSON, err := ToJSONPretty(metadata)
	if err != nil {
		t.Fatalf("ToJSONPretty failed: %v", err)
	}

	// Check for indentation (pretty print should have newlines)
	if !strings.Contains(prettyJSON, "\n") {
		t.Error("expected indentation in pretty JSON")
	}

	if !strings.Contains(prettyJSON, "  ") {
		t.Error("expected spaces in pretty JSON")
	}
}

// ==================== JSON PARSING TESTS ====================

// TestFromJSON tests parsing JSON back to structure
func TestFromJSON(t *testing.T) {
	jsonStr := `{
		"struct_name": "User",
		"package": "models",
		"file": "user.go",
		"line": 10,
		"column": 1,
		"exported": true,
		"comments": ["User struct"],
		"fields": [
			{
				"name": "ID",
				"type": "string",
				"type_classification": "primitive",
				"cardinality": "single",
				"exported": true,
				"embedded": false,
				"tags": {"json": "id"},
				"comments": ["ID field"],
				"references": null
			}
		],
		"relationships": [],
		"reverse_relationships": []
	}`

	jsonMeta, err := FromJSON(jsonStr)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	if jsonMeta.StructName != "User" {
		t.Errorf("struct name: got %s, want User", jsonMeta.StructName)
	}
	if jsonMeta.Package != "models" {
		t.Errorf("package: got %s, want models", jsonMeta.Package)
	}
	if len(jsonMeta.Fields) != 1 {
		t.Errorf("fields: got %d, want 1", len(jsonMeta.Fields))
	}
}

// TestFromJSONInvalid tests parsing invalid JSON
func TestFromJSONInvalid(t *testing.T) {
	jsonStr := "not valid json {"

	_, err := FromJSON(jsonStr)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

// TestFromJSONEmpty tests parsing empty JSON string
func TestFromJSONEmpty(t *testing.T) {
	_, err := FromJSON("")
	if err == nil {
		t.Error("expected error for empty JSON")
	}
}

// ==================== JSON VALIDATION TESTS ====================

// TestValidateJSON tests JSON validation
func TestValidateJSON(t *testing.T) {
	validJSON := []byte(`{
		"struct_name": "User",
		"package": "models",
		"file": "user.go",
		"line": 10,
		"column": 1,
		"exported": true,
		"comments": [],
		"fields": [],
		"relationships": [],
		"reverse_relationships": []
	}`)

	err := ValidateJSON(validJSON)
	if err != nil {
		t.Errorf("valid JSON failed validation: %v", err)
	}
}

// TestValidateJSONInvalid tests validation of invalid JSON
func TestValidateJSONInvalid(t *testing.T) {
	// Missing struct_name
	invalidJSON := []byte(`{
		"package": "models"
	}`)

	err := ValidateJSON(invalidJSON)
	if err == nil {
		t.Error("expected error for missing struct_name")
	}
}

// ==================== FIELD TO JSON TESTS ====================

// TestFieldToJSONBasic tests basic field to JSON conversion
func TestFieldToJSONBasic(t *testing.T) {
	field := &FieldDefinition{
		Name:       "Name",
		Type:       "string",
		IsExported: true,
		Tags:       map[string]string{"json": "name"},
		Comments:   []string{"Name of the user"},
	}

	typeInfo := &TypeInfo{
		Classification: TypePrimitive,
		Cardinality:    CardinalitySingle,
		PrimitiveType:  "string",
	}

	enrichedField := &EnrichedField{
		FieldDefinition: field,
		TypeInfo:        typeInfo,
		References:      nil,
	}

	jsonField := fieldToJSON(enrichedField)

	if jsonField.Name != "Name" {
		t.Errorf("field name: got %s, want Name", jsonField.Name)
	}
	if jsonField.Type != "string" {
		t.Errorf("field type: got %s, want string", jsonField.Type)
	}
	if jsonField.TypeClassification != "primitive" {
		t.Errorf("type classification: got %s, want primitive", jsonField.TypeClassification)
	}
	if jsonField.Cardinality != "single" {
		t.Errorf("cardinality: got %s, want single", jsonField.Cardinality)
	}
}

// TestFieldToJSONWithReference tests field with reference to JSON
func TestFieldToJSONWithReference(t *testing.T) {
	field := &FieldDefinition{
		Name:       "Owner",
		Type:       "*User",
		IsExported: true,
		Tags:       map[string]string{},
		Comments:   []string{},
	}

	typeInfo := &TypeInfo{
		Classification: TypeCustom,
		Cardinality:    CardinalitySingleOptional,
		CustomType:     "User",
		Package:        "models",
		IsPointer:      true,
	}

	reference := &FieldReference{
		StructName: "User",
		Package:    "models",
		Type:       "direct_reference",
		IsOptional: true,
	}

	enrichedField := &EnrichedField{
		FieldDefinition: field,
		TypeInfo:        typeInfo,
		References:      reference,
	}

	jsonField := fieldToJSON(enrichedField)

	if jsonField.References == nil {
		t.Error("expected references to be populated")
	} else {
		if jsonField.References.Struct != "User" {
			t.Errorf("reference struct: got %s, want User", jsonField.References.Struct)
		}
		if jsonField.References.Type != "direct_reference" {
			t.Errorf("reference type: got %s, want direct_reference", jsonField.References.Type)
		}
	}
}

// ==================== RELATIONSHIP TO JSON TESTS ====================

// TestRelationshipToJSON tests relationship to JSON conversion
func TestRelationshipToJSON(t *testing.T) {
	rel := &Relationship{
		Type:          RelationHasMany,
		SourceStruct:  "User",
		SourcePackage: "models",
		SourceField:   "Orders",
		TargetStruct:  "Order",
		TargetPackage: "models",
		Cardinality:   CardinalityMany,
		IsOptional:    false,
	}

	jsonRel := relationshipToJSON(rel)

	if jsonRel.Type != "has_many" {
		t.Errorf("type: got %s, want has_many", jsonRel.Type)
	}
	if jsonRel.Field != "Orders" {
		t.Errorf("field: got %s, want Orders", jsonRel.Field)
	}
	if jsonRel.TargetStruct != "Order" {
		t.Errorf("target struct: got %s, want Order", jsonRel.TargetStruct)
	}
	if jsonRel.Cardinality != "many" {
		t.Errorf("cardinality: got %s, want many", jsonRel.Cardinality)
	}
}

// ==================== ROUND TRIP TESTS ====================

// TestJSONRoundTrip tests converting struct -> JSON -> struct
func TestJSONRoundTrip(t *testing.T) {
	original := `{
		"struct_name": "User",
		"package": "models",
		"file": "user.go",
		"line": 10,
		"column": 1,
		"exported": true,
		"comments": ["User struct"],
		"fields": [
			{
				"name": "ID",
				"type": "string",
				"type_classification": "primitive",
				"cardinality": "single",
				"exported": true,
				"embedded": false,
				"tags": {"json": "id"},
				"comments": [],
				"references": null
			}
		],
		"relationships": [],
		"reverse_relationships": []
	}`

	// Parse JSON
	jsonMeta, err := FromJSON(original)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	// Verify parsed data
	if jsonMeta.StructName != "User" {
		t.Errorf("struct name: got %s, want User", jsonMeta.StructName)
	}

	// Validate JSON
	jsonBytes, _ := json.Marshal(jsonMeta)
	err = ValidateJSON(jsonBytes)
	if err != nil {
		t.Errorf("round trip validation failed: %v", err)
	}
}

// ==================== EDGE CASE TESTS ====================

// TestToJSONWithNilMetadata tests JSON conversion with nil metadata
func TestToJSONWithNilMetadata(t *testing.T) {
	_, err := ToJSON(nil)
	if err == nil {
		t.Error("expected error for nil metadata")
	}
}

// TestToJSONStringWithNilMetadata tests JSON string with nil metadata
func TestToJSONStringWithNilMetadata(t *testing.T) {
	_, err := ToJSONString(nil)
	if err == nil {
		t.Error("expected error for nil metadata")
	}
}

// TestJSONFieldMetadataWithNilTags tests field JSON with nil tags
func TestJSONFieldMetadataWithNilTags(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{
					Name:       "ID",
					Type:       "string",
					IsExported: true,
					Tags:       nil, // nil tags
				},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)
	relMap := DetectRelationships(enriched)

	metadata := &StructMetadata{
		Struct:        enriched[0],
		Relationships: relMap["User"],
	}

	jsonMeta, err := ToJSON(metadata)
	if err != nil {
		t.Fatalf("ToJSON with nil tags failed: %v", err)
	}

	// Check tags are initialized to empty map
	if jsonMeta.Fields[0].Tags == nil {
		t.Error("expected tags to be non-nil empty map")
	}
}

// ==================== PARALLEL JSON TESTS ====================

// TestToJSONParallel tests JSON conversion in parallel
func TestToJSONParallel(t *testing.T) {
	structSets := [][]*StructDefinition{
		{
			{
				Name:    "User",
				Package: "models",
				Fields: []*FieldDefinition{
					{Name: "ID", Type: "string", IsExported: true},
				},
			},
		},
		{
			{
				Name:    "Order",
				Package: "models",
				Fields: []*FieldDefinition{
					{Name: "ID", Type: "int", IsExported: true},
				},
			},
		},
	}

	t.Run("parallel JSON conversion", func(t *testing.T) {
		for i, structs := range structSets {
			ss := structs
			idx := i
			t.Run(string(rune(idx)), func(t *testing.T) {
				t.Parallel()
				enriched, err := EnrichMetadata(ss)
				if err != nil {
					t.Fatalf("EnrichMetadata failed: %v", err)
				}
				relMap := DetectRelationships(enriched)

				metadata := &StructMetadata{
					Struct:        enriched[0],
					Relationships: relMap[enriched[0].Name],
				}

				_, err = ToJSON(metadata)
				if err != nil {
					t.Fatalf("ToJSON failed: %v", err)
				}
			})
		}
	})
}
