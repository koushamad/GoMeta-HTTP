package parser

import (
	"testing"
)

// ==================== METADATA HELPER TESTS ====================

// TestTypeInfoString tests String() method of TypeInfo
func TestTypeInfoString(t *testing.T) {
	info := &TypeInfo{
		Classification: TypePrimitive,
		Cardinality:    CardinalitySingle,
	}
	str := info.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
	if len(str) == 0 {
		t.Error("String() returned empty result")
	}
}

// TestTypeInfoValidate tests Validate() method of TypeInfo
func TestTypeInfoValidate(t *testing.T) {
	validInfo := &TypeInfo{
		Classification: TypePrimitive,
		Cardinality:    CardinalitySingle,
	}
	if err := validInfo.Validate(); err != nil {
		t.Errorf("valid TypeInfo failed validation: %v", err)
	}

	invalidInfo := &TypeInfo{}
	if err := invalidInfo.Validate(); err == nil {
		t.Error("expected error for invalid TypeInfo")
	}
}

// TestParseCustomType tests ParseCustomType function
func TestParseCustomType(t *testing.T) {
	tests := []struct {
		typeStr  string
		expected string
	}{
		{"User", "User"},
		{"*User", "User"},
		{"models.User", "User"},
		{"*models.User", "User"},
	}

	for _, tt := range tests {
		got := ParseCustomType(tt.typeStr)
		if got != tt.expected {
			t.Errorf("type %s: got %s, want %s", tt.typeStr, got, tt.expected)
		}
	}
}

// ==================== RELATIONSHIP HELPER TESTS ====================

// TestRelationshipString tests String() method of Relationship
func TestRelationshipString(t *testing.T) {
	rel := &Relationship{
		Type:          RelationHasMany,
		SourceStruct:  "User",
		SourceField:   "Orders",
		TargetStruct:  "Order",
		TargetPackage: "models",
		Cardinality:   CardinalityMany,
	}
	str := rel.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
	if len(str) == 0 {
		t.Error("String() returned empty result")
	}
}

// TestRelationshipMapString tests String() method of RelationshipMap
func TestRelationshipMapString(t *testing.T) {
	relMap := &RelationshipMap{
		Direct: []*Relationship{
			{
				Type:         RelationHasMany,
				SourceStruct: "User",
				TargetStruct: "Order",
			},
		},
		Reverse: []*Relationship{},
	}
	str := relMap.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
	if len(str) == 0 {
		t.Error("String() returned empty result")
	}
}

// TestStructMetadataString tests String() method of StructMetadata
func TestStructMetadataString(t *testing.T) {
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

	str := metadata.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
	if len(str) == 0 {
		t.Error("String() returned empty result")
	}
}

// TestStructMetadataValidate tests Validate() method of StructMetadata
func TestStructMetadataValidate(t *testing.T) {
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

	validMeta := &StructMetadata{
		Struct:        enriched[0],
		Relationships: relMap["User"],
	}

	if err := validMeta.Validate(); err != nil {
		t.Errorf("valid metadata failed validation: %v", err)
	}

	invalidMeta := &StructMetadata{
		Struct:        nil,
		Relationships: relMap["User"],
	}

	if err := invalidMeta.Validate(); err == nil {
		t.Error("expected error for invalid metadata")
	}
}

// ==================== JSON HELPER TESTS ====================

// TestJSONStructMetadataValidate tests Validate() method of JSONStructMetadata
func TestJSONStructMetadataValidate(t *testing.T) {
	validJSON := &JSONStructMetadata{
		StructName: "User",
		Package:    "models",
		Fields:     make([]*JSONFieldMetadata, 0),
		Comments:   make([]string, 0),
	}

	if err := validJSON.Validate(); err != nil {
		t.Errorf("valid JSON metadata failed validation: %v", err)
	}

	invalidJSON := &JSONStructMetadata{
		StructName: "",
		Package:    "models",
	}

	if err := invalidJSON.Validate(); err == nil {
		t.Error("expected error for invalid JSON metadata")
	}
}

// TestJSONStructMetadataString tests String() method of JSONStructMetadata
func TestJSONStructMetadataString(t *testing.T) {
	meta := &JSONStructMetadata{
		StructName: "User",
		Package:    "models",
	}
	str := meta.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
}

// TestJSONFieldMetadataValidate tests Validate() method of JSONFieldMetadata
func TestJSONFieldMetadataValidate(t *testing.T) {
	validField := &JSONFieldMetadata{
		Name:               "ID",
		Type:               "string",
		TypeClassification: "primitive",
		Cardinality:        "single",
		Exported:           true,
		Embedded:           false,
	}

	if err := validField.Validate(); err != nil {
		t.Errorf("valid field failed validation: %v", err)
	}

	invalidField := &JSONFieldMetadata{
		Name:               "",
		Type:               "string",
		TypeClassification: "primitive",
		Cardinality:        "single",
		Embedded:           false,
	}

	if err := invalidField.Validate(); err == nil {
		t.Error("expected error for invalid field")
	}
}

// TestJSONFieldMetadataString tests String() method of JSONFieldMetadata
func TestJSONFieldMetadataString(t *testing.T) {
	field := &JSONFieldMetadata{
		Name:               "ID",
		Type:               "string",
		TypeClassification: "primitive",
	}
	str := field.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
}

// ==================== RELATIONSHIP TYPE DETERMINATION TESTS ====================

// TestDetermineRelationType tests determining relationship type
func TestDetermineRelationType(t *testing.T) {
	tests := []struct {
		refType  string
		typeInfo *TypeInfo
		expected RelationType
	}{
		{"embedded", &TypeInfo{Cardinality: CardinalitySingle}, RelationEmbedded},
		{"slice_reference", &TypeInfo{Cardinality: CardinalityMany}, RelationHasMany},
		{"map_reference", &TypeInfo{Cardinality: CardinalityMap}, RelationHasMap},
		{"direct_reference", &TypeInfo{Cardinality: CardinalitySingle}, RelationHasOne},
		{"unknown", &TypeInfo{Cardinality: CardinalitySingle}, RelationHasOne},
	}

	for _, tt := range tests {
		relType := determineRelationType(tt.refType, tt.typeInfo)
		if relType != tt.expected {
			t.Errorf("refType %s: got %s, want %s", tt.refType, relType, tt.expected)
		}
	}
}

// ==================== RESOLVE TYPE REFERENCE TESTS ====================

// TestResolveTypeReference tests type reference resolution
func TestResolveTypeReference(t *testing.T) {
	structs := []*StructDefinition{
		{Name: "User", Package: "models"},
	}

	enriched, _ := EnrichMetadata(structs)
	index := BuildStructIndex(enriched)

	// Test finding existing struct
	result := ResolveTypeReference("User", index)
	if result == nil {
		t.Fatal("expected non-nil result for User")
	}
	if result.Name != "User" {
		t.Errorf("expected User, got %s", result.Name)
	}

	// Test finding non-existent struct
	result = ResolveTypeReference("NonExistent", index)
	if result != nil {
		t.Error("expected nil for non-existent struct")
	}

	// Test empty type string
	result = ResolveTypeReference("", index)
	if result != nil {
		t.Error("expected nil for empty type string")
	}
}

// ==================== GET ALL REFERENCES TESTS ====================

// TestGetAllReferences tests getting all references from a struct
func TestGetAllReferences(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "Address", Type: "*Address", IsExported: true},
			},
		},
		{
			Name:    "Address",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "Country", Type: "*Country", IsExported: true},
			},
		},
		{
			Name:    "Country",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "Code", Type: "string", IsExported: true},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)

	// Get all references from User
	userStruct := enriched[0]
	allRefs := GetAllReferences(userStruct, enriched, 0)

	if len(allRefs) < 1 {
		t.Errorf("expected at least Address in references, got %d", len(allRefs))
	}

	if allRefs["Address"] == nil {
		t.Error("expected Address in all references")
	}
}

// TestGetAllReferencesWithDepthLimit tests depth limiting in GetAllReferences
func TestGetAllReferencesWithDepthLimit(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "A",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "B", Type: "*B", IsExported: true},
			},
		},
		{
			Name:    "B",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "C", Type: "*C", IsExported: true},
			},
		},
		{
			Name:    "C",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)

	// Call with max depth (10)
	allRefs := GetAllReferences(enriched[0], enriched, 10)
	if allRefs == nil {
		t.Error("expected non-nil result")
	}
}

// ==================== CARDINALITY DETECTION EDGE CASES ====================

// TestDetectCardinalityEdgeCases tests cardinality detection edge cases
func TestDetectCardinalityEdgeCases(t *testing.T) {
	tests := []struct {
		typeStr  string
		expected Cardinality
	}{
		{"", CardinalitySingle},
		{"*map[string]int", CardinalitySingleOptional},
		{"[][][]int", CardinalityMany},
	}

	for _, tt := range tests {
		got := DetectCardinality(tt.typeStr)
		if got != tt.expected {
			t.Errorf("type %s: got %s, want %s", tt.typeStr, got, tt.expected)
		}
	}
}

// ==================== VALIDATE OPTIONAL COVERAGE ====================

// TestValidateJSONSchema tests JSON schema validation (currently a placeholder)
func TestValidateJSONSchema(t *testing.T) {
	validJSON := &JSONStructMetadata{
		StructName: "User",
		Package:    "models",
		Fields:     make([]*JSONFieldMetadata, 0),
	}

	err := ValidateJSONSchema(validJSON)
	if err != nil {
		t.Errorf("valid schema failed validation: %v", err)
	}

	// Invalid type
	err = ValidateJSONSchema("not a schema")
	if err == nil {
		t.Error("expected error for invalid type")
	}
}

// TestFindCircularRelationships tests finding circular relationships
func TestFindCircularRelationships(t *testing.T) {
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

	cycles := FindCircularRelationships(enriched)
	// Should find at least one cycle
	if len(cycles) == 0 {
		t.Error("expected to find circular relationships")
	}
}

// TestProcessWithJSON tests the full Process flow with JSON serialization
func TestProcessWithJSON(t *testing.T) {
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

	// Test serialization path
	jsonStr, err := ToJSONString(metadata)
	if err != nil {
		t.Fatalf("ToJSONString failed: %v", err)
	}

	// Test pretty printing
	prettyJSON, err := ToJSONPretty(metadata)
	if err != nil {
		t.Fatalf("ToJSONPretty failed: %v", err)
	}

	if len(jsonStr) == 0 {
		t.Error("expected non-empty JSON string")
	}

	if len(prettyJSON) == 0 {
		t.Error("expected non-empty pretty JSON")
	}
}

// ==================== FIELD CLASSIFICATION EDGE CASES ====================

// TestExtractStructNameWithPackages tests struct name extraction with packages
func TestExtractStructNameWithPackages(t *testing.T) {
	tests := []struct {
		typeStr  string
		expected string
	}{
		{"User", "User"},
		{"*User", "User"},
		{"models.User", "User"},
		{"*models.User", "User"},
		{"github.com/org/models.User", "User"},
	}

	for _, tt := range tests {
		got := extractStructName(tt.typeStr)
		if got != tt.expected {
			t.Errorf("type %s: got %s, want %s", tt.typeStr, got, tt.expected)
		}
	}
}

// TestResolveReferenceWithEmbedded tests reference resolution for embedded structs
func TestResolveReferenceWithEmbedded(t *testing.T) {
	structs := []*StructDefinition{
		{Name: "Role", Package: "models"},
	}

	ref := resolveReference("Role", structs, true)
	if ref == nil {
		t.Error("expected non-nil reference")
	} else if ref.Type != "embedded" {
		t.Errorf("expected embedded type, got %s", ref.Type)
	}
}

// TestHandleNullPackageFields tests handling fields with null/empty packages
func TestHandleNullPackageFields(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true, Tags: nil},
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

	if jsonMeta.Fields[0].Tags == nil {
		t.Error("expected non-nil tags map")
	}
}
