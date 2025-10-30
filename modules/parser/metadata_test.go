package parser

import (
	"strings"
	"testing"
)

// ==================== TYPE CLASSIFICATION TESTS ====================

// TestClassifyTypePrimitive tests classification of primitive types
func TestClassifyTypePrimitive(t *testing.T) {
	tests := []struct {
		name     string
		typeStr  string
		expected TypeClassification
	}{
		{"bool", "bool", TypePrimitive},
		{"int", "int", TypePrimitive},
		{"int64", "int64", TypePrimitive},
		{"string", "string", TypePrimitive},
		{"float64", "float64", TypePrimitive},
		{"byte", "byte", TypePrimitive},
		{"rune", "rune", TypePrimitive},
		{"error", "error", TypePrimitive},
		{"interface{}", "interface{}", TypePrimitive},
		{"time.Time", "time.Time", TypePrimitive},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := ClassifyType(tt.typeStr, []*StructDefinition{})
			if info.Classification != tt.expected {
				t.Errorf("got %s, want %s", info.Classification, tt.expected)
			}
		})
	}
}

// TestClassifyTypeCustom tests classification of custom types
func TestClassifyTypeCustom(t *testing.T) {
	structs := []*StructDefinition{
		{Name: "User", Package: "models"},
		{Name: "Order", Package: "models"},
		{Name: "Address", Package: "entities"},
	}

	tests := []struct {
		name     string
		typeStr  string
		expected TypeClassification
	}{
		{"User struct", "User", TypeCustom},
		{"pointer User", "*User", TypeCustom},
		{"Order struct", "Order", TypeCustom},
		{"Address struct", "Address", TypeCustom},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := ClassifyType(tt.typeStr, structs)
			if info.Classification != tt.expected {
				t.Errorf("got %s, want %s", info.Classification, tt.expected)
			}
		})
	}
}

// TestClassifyTypeMixed tests classification of mixed types
func TestClassifyTypeMixed(t *testing.T) {
	tests := []struct {
		name     string
		typeStr  string
		expected TypeClassification
	}{
		{"map", "map[string]interface{}", TypeMixed},
		{"interface{}", "interface{}", TypePrimitive},
		{"unknown", "UnknownType", TypeMixed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := ClassifyType(tt.typeStr, []*StructDefinition{})
			if info.Classification != tt.expected {
				t.Errorf("got %s, want %s", info.Classification, tt.expected)
			}
		})
	}
}

// TestClassifyTypeWithDecorators tests type classification with decorators
func TestClassifyTypeWithDecorators(t *testing.T) {
	structs := []*StructDefinition{
		{Name: "User", Package: "models"},
	}

	tests := []struct {
		name              string
		typeStr           string
		expectedClass     TypeClassification
		expectedCard      Cardinality
		expectedIsPointer bool
	}{
		{"slice of User", "[]User", TypeCustom, CardinalityMany, false},
		{"pointer User", "*User", TypeCustom, CardinalitySingleOptional, true},
		{"slice of pointer", "[]*User", TypeCustom, CardinalityMany, false},
		{"map", "map[string]User", TypeMixed, CardinalityMap, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := ClassifyType(tt.typeStr, structs)
			if info.Classification != tt.expectedClass {
				t.Errorf("classification: got %s, want %s", info.Classification, tt.expectedClass)
			}
			if info.Cardinality != tt.expectedCard {
				t.Errorf("cardinality: got %s, want %s", info.Cardinality, tt.expectedCard)
			}
			if info.IsPointer != tt.expectedIsPointer {
				t.Errorf("isPointer: got %v, want %v", info.IsPointer, tt.expectedIsPointer)
			}
		})
	}
}

// ==================== CARDINALITY TESTS ====================

// TestDetectCardinalitySingle tests single cardinality detection
func TestDetectCardinalitySingle(t *testing.T) {
	tests := []string{"int", "string", "User", "bool"}
	for _, typeStr := range tests {
		card := DetectCardinality(typeStr)
		if card != CardinalitySingle {
			t.Errorf("type %s: got %s, want single", typeStr, card)
		}
	}
}

// TestDetectCardinalityOptional tests optional cardinality detection
func TestDetectCardinalityOptional(t *testing.T) {
	tests := []string{"*int", "*string", "*User"}
	for _, typeStr := range tests {
		card := DetectCardinality(typeStr)
		if card != CardinalitySingleOptional {
			t.Errorf("type %s: got %s, want single_optional", typeStr, card)
		}
	}
}

// TestDetectCardinalityMany tests many cardinality detection
func TestDetectCardinalityMany(t *testing.T) {
	tests := []string{"[]int", "[]User", "[]*User"}
	for _, typeStr := range tests {
		card := DetectCardinality(typeStr)
		if card != CardinalityMany {
			t.Errorf("type %s: got %s, want many", typeStr, card)
		}
	}
}

// TestDetectCardinalityMap tests map cardinality detection
func TestDetectCardinalityMap(t *testing.T) {
	tests := []string{"map[string]int", "map[string]User", "map[int][]*User"}
	for _, typeStr := range tests {
		card := DetectCardinality(typeStr)
		if card != CardinalityMap {
			t.Errorf("type %s: got %s, want map", typeStr, card)
		}
	}
}

// ==================== POINTER TYPE TESTS ====================

// TestIsPointerType tests pointer type detection
func TestIsPointerType(t *testing.T) {
	tests := []struct {
		typeStr  string
		expected bool
	}{
		{"*int", true},
		{"*User", true},
		{"int", false},
		{"User", false},
		{"[]User", false},
		{"[]*User", false},
		{"*[]User", true},
	}

	for _, tt := range tests {
		if got := IsPointerType(tt.typeStr); got != tt.expected {
			t.Errorf("type %s: got %v, want %v", tt.typeStr, got, tt.expected)
		}
	}
}

// ==================== TYPE EXTRACTION TESTS ====================

// TestExtractElementType tests element type extraction from slices
func TestExtractElementType(t *testing.T) {
	tests := []struct {
		typeStr  string
		expected string
	}{
		{"[]User", "User"},
		{"[]*User", "*User"},
		{"[]int", "int"},
		{"[]map[string]int", "map[string]int"},
		{"User", "User"},
	}

	for _, tt := range tests {
		got := ExtractElementType(tt.typeStr)
		if got != tt.expected {
			t.Errorf("type %s: got %s, want %s", tt.typeStr, got, tt.expected)
		}
	}
}

// TestExtractMapTypes tests key and value type extraction
func TestExtractMapTypes(t *testing.T) {
	tests := []struct {
		typeStr     string
		expectedKey string
		expectedVal string
	}{
		{"map[string]int", "string", "int"},
		{"map[int]User", "int", "User"},
		{"map[string]*User", "string", "*User"},
		{"map[string][]*User", "string", "[]*User"},
		{"not a map", "", ""},
	}

	for _, tt := range tests {
		key, val := ExtractMapTypes(tt.typeStr)
		if key != tt.expectedKey || val != tt.expectedVal {
			t.Errorf("type %s: got (%s, %s), want (%s, %s)",
				tt.typeStr, key, val, tt.expectedKey, tt.expectedVal)
		}
	}
}

// ==================== METADATA ENRICHMENT TESTS ====================

// TestEnrichMetadata tests struct metadata enrichment
func TestEnrichMetadata(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:       "User",
			Package:    "models",
			IsExported: true,
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
				{Name: "Name", Type: "string", IsExported: true},
				{Name: "Email", Type: "*string", IsExported: true},
				{Name: "Orders", Type: "[]*Order", IsExported: true},
			},
		},
		{
			Name:       "Order",
			Package:    "models",
			IsExported: true,
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
			},
		},
	}

	enriched, err := EnrichMetadata(structs)
	if err != nil {
		t.Fatalf("EnrichMetadata failed: %v", err)
	}

	if len(enriched) != 2 {
		t.Errorf("got %d enriched structs, want 2", len(enriched))
	}

	// Find the User struct (may be at index 0 or 1)
	var enrichedStruct *EnrichedStruct
	for _, s := range enriched {
		if s.Name == "User" {
			enrichedStruct = s
			break
		}
	}
	if enrichedStruct == nil {
		t.Fatal("expected User struct in enriched results")
	}

	if len(enrichedStruct.EnrichedFields) != 4 {
		t.Errorf("got %d enriched fields, want 4", len(enrichedStruct.EnrichedFields))
	}

	// Test ID field (string, single, primitive)
	idField := enrichedStruct.EnrichedFields[0]
	if idField.TypeInfo.Classification != TypePrimitive {
		t.Errorf("ID classification: got %s, want primitive", idField.TypeInfo.Classification)
	}
	if idField.TypeInfo.Cardinality != CardinalitySingle {
		t.Errorf("ID cardinality: got %s, want single", idField.TypeInfo.Cardinality)
	}

	// Test Email field (*string, optional, primitive)
	emailField := enrichedStruct.EnrichedFields[2]
	if emailField.TypeInfo.Cardinality != CardinalitySingleOptional {
		t.Errorf("Email cardinality: got %s, want single_optional", emailField.TypeInfo.Cardinality)
	}

	// Test Orders field ([]*Order, many, custom)
	ordersField := enrichedStruct.EnrichedFields[3]
	if ordersField.TypeInfo.Classification != TypeCustom {
		t.Errorf("Orders classification: got %s, want custom", ordersField.TypeInfo.Classification)
	}
	if ordersField.TypeInfo.Cardinality != CardinalityMany {
		t.Errorf("Orders cardinality: got %s, want many", ordersField.TypeInfo.Cardinality)
	}
}

// TestEnrichMetadataWithNilFields tests enrichment with no structs
func TestEnrichMetadataWithNilFields(t *testing.T) {
	enriched, err := EnrichMetadata(nil)
	if err != nil {
		t.Fatalf("EnrichMetadata with nil failed: %v", err)
	}
	if len(enriched) != 0 {
		t.Errorf("got %d enriched structs, want 0", len(enriched))
	}
}

// TestEnrichMetadataEmptyStructs tests enrichment with empty struct list
func TestEnrichMetadataEmptyStructs(t *testing.T) {
	enriched, err := EnrichMetadata([]*StructDefinition{})
	if err != nil {
		t.Fatalf("EnrichMetadata with empty list failed: %v", err)
	}
	if len(enriched) != 0 {
		t.Errorf("got %d enriched structs, want 0", len(enriched))
	}
}

// ==================== PRIMITIVE TYPE TESTS ====================

// TestIsPrimitiveType tests primitive type detection
func TestIsPrimitiveType(t *testing.T) {
	primitives := []string{
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64",
		"bool", "byte", "rune", "string", "error",
		"time.Time", "interface{}",
	}

	for _, typeStr := range primitives {
		if !IsPrimitiveType(typeStr) {
			t.Errorf("type %s should be primitive", typeStr)
		}
	}

	nonPrimitives := []string{"User", "Order", "CustomType", "unknown"}
	for _, typeStr := range nonPrimitives {
		if IsPrimitiveType(typeStr) {
			t.Errorf("type %s should not be primitive", typeStr)
		}
	}
}

// ==================== TYPE REFERENCE RESOLUTION TESTS ====================

// TestResolveReference tests field reference resolution
func TestResolveReference(t *testing.T) {
	structs := []*StructDefinition{
		{Name: "User", Package: "models"},
		{Name: "Order", Package: "models"},
		{Name: "Address", Package: "entities"},
	}

	tests := []struct {
		name       string
		typeStr    string
		isEmbedded bool
		expectRef  bool
		expectName string
		expectType string
	}{
		{"User reference", "User", false, true, "User", "direct_reference"},
		{"pointer User", "*User", false, true, "User", "direct_reference"},
		{"slice User", "[]*User", false, true, "User", "slice_reference"},
		{"embedded User", "User", true, true, "User", "embedded"},
		{"string (no ref)", "string", false, false, "", ""},
		{"Order reference", "Order", false, true, "Order", "direct_reference"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref := resolveReference(tt.typeStr, structs, tt.isEmbedded)
			if tt.expectRef && ref == nil {
				t.Error("expected reference, got nil")
			} else if !tt.expectRef && ref != nil {
				t.Errorf("expected no reference, got %v", ref)
			} else if tt.expectRef && ref != nil {
				if ref.StructName != tt.expectName {
					t.Errorf("name: got %s, want %s", ref.StructName, tt.expectName)
				}
				if ref.Type != tt.expectType {
					t.Errorf("type: got %s, want %s", ref.Type, tt.expectType)
				}
			}
		})
	}
}

// ==================== EDGE CASE TESTS ====================

// TestClassifyTypeEmptyString tests classification of empty string
func TestClassifyTypeEmptyString(t *testing.T) {
	info := ClassifyType("", []*StructDefinition{})
	if info.Classification != TypeMixed {
		t.Errorf("empty string: got %s, want mixed", info.Classification)
	}
}

// TestDetectCardinalityEmptyString tests cardinality of empty string
func TestDetectCardinalityEmptyString(t *testing.T) {
	card := DetectCardinality("")
	if card != CardinalitySingle {
		t.Errorf("empty string: got %s, want single", card)
	}
}

// TestComplexTypeScenarios tests complex type combinations
func TestComplexTypeScenarios(t *testing.T) {
	structs := []*StructDefinition{
		{Name: "User", Package: "models"},
		{Name: "Order", Package: "models"},
	}

	tests := []struct {
		name    string
		typeStr string
	}{
		{"map[string][]User", "map[string][]User"},
		{"[]*map[string]User", "[]*map[string]User"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := ClassifyType(tt.typeStr, structs)
			if info == nil {
				t.Error("expected non-nil TypeInfo")
			}
		})
	}
}

// ==================== PARALLEL TESTS ====================

// TestClassifyTypeParallel runs type classification in parallel
func TestClassifyTypeParallel(t *testing.T) {
	structs := []*StructDefinition{
		{Name: "User", Package: "models"},
	}

	typeTests := []string{"int", "string", "*User", "[]User", "map[string]User"}

	t.Run("parallel classification", func(t *testing.T) {
		for _, typeStr := range typeTests {
			tt := typeStr // Capture for closure
			t.Run(tt, func(t *testing.T) {
				t.Parallel()
				info := ClassifyType(tt, structs)
				if info == nil {
					t.Error("expected non-nil TypeInfo")
				}
			})
		}
	})
}

// TestEnrichMetadataParallel tests metadata enrichment in parallel
func TestEnrichMetadataParallel(t *testing.T) {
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
					{Name: "OrderID", Type: "int", IsExported: true},
				},
			},
		},
	}

	t.Run("parallel enrichment", func(t *testing.T) {
		for i, structs := range structSets {
			ss := structs
			idx := i
			t.Run(strings.Join([]string{"set", string(rune(idx))}, "-"), func(t *testing.T) {
				t.Parallel()
				enriched, err := EnrichMetadata(ss)
				if err != nil {
					t.Fatalf("EnrichMetadata failed: %v", err)
				}
				if len(enriched) != len(ss) {
					t.Errorf("got %d enriched structs, want %d", len(enriched), len(ss))
				}
			})
		}
	})
}
