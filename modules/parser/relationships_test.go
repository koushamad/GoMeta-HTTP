package parser

import (
	"testing"
)

// ==================== RELATIONSHIP DETECTION TESTS ====================

// TestDetectRelationships tests basic relationship detection
func TestDetectRelationships(t *testing.T) {
	// Create structs: User has Orders
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
				{Name: "Orders", Type: "[]*Order", IsExported: true},
			},
		},
		{
			Name:    "Order",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "int", IsExported: true},
				{Name: "User", Type: "*User", IsExported: true},
			},
		},
	}

	// Enrich metadata first
	enriched, err := EnrichMetadata(structs)
	if err != nil {
		t.Fatalf("EnrichMetadata failed: %v", err)
	}

	// Detect relationships
	relMap := DetectRelationships(enriched)

	// Verify User relationships
	userRels := relMap["User"]
	if userRels == nil {
		t.Fatal("expected relationships for User")
	}

	if len(userRels.Direct) != 1 {
		t.Errorf("User direct relationships: got %d, want 1", len(userRels.Direct))
	}

	if len(userRels.Reverse) != 1 {
		t.Errorf("User reverse relationships: got %d, want 1", len(userRels.Reverse))
	}

	// Verify Order relationships
	orderRels := relMap["Order"]
	if orderRels == nil {
		t.Fatal("expected relationships for Order")
	}

	if len(orderRels.Direct) != 1 {
		t.Errorf("Order direct relationships: got %d, want 1", len(orderRels.Direct))
	}

	if len(orderRels.Reverse) != 1 {
		t.Errorf("Order reverse relationships: got %d, want 1", len(orderRels.Reverse))
	}
}

// TestDetectRelationshipsEmbedded tests embedded struct detection
func TestDetectRelationshipsEmbedded(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "", Type: "Role", IsExported: true, IsEmbedded: true},
			},
		},
		{
			Name:    "Role",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "int", IsExported: true},
			},
		},
	}

	enriched, err := EnrichMetadata(structs)
	if err != nil {
		t.Fatalf("EnrichMetadata failed: %v", err)
	}

	relMap := DetectRelationships(enriched)

	userRels := relMap["User"]
	if len(userRels.Direct) != 1 {
		t.Errorf("embedded relationship: got %d, want 1", len(userRels.Direct))
	}

	if userRels.Direct[0].Type != RelationEmbedded {
		t.Errorf("relationship type: got %s, want embedded", userRels.Direct[0].Type)
	}
}

// TestDetectRelationshipsWithNil tests detection with nil input
func TestDetectRelationshipsWithNil(t *testing.T) {
	relMap := DetectRelationships(nil)
	if relMap == nil || len(relMap) != 0 {
		t.Error("expected empty relationship map for nil input")
	}
}

// TestDetectRelationshipsEmpty tests detection with empty structs
func TestDetectRelationshipsEmpty(t *testing.T) {
	relMap := DetectRelationships([]*EnrichedStruct{})
	if relMap == nil || len(relMap) != 0 {
		t.Error("expected empty relationship map for empty input")
	}
}

// ==================== STRUCT INDEX TESTS ====================

// TestBuildStructIndex tests building a struct lookup index
func TestBuildStructIndex(t *testing.T) {
	structs := []*StructDefinition{
		{Name: "User", Package: "models"},
		{Name: "Order", Package: "models"},
		{Name: "Address", Package: "entities"},
	}

	enriched, _ := EnrichMetadata(structs)
	index := BuildStructIndex(enriched)

	if len(index) != 3 {
		t.Errorf("index size: got %d, want 3", len(index))
	}

	if index["User"] == nil {
		t.Error("expected User in index")
	}
	if index["User"].Name != "User" {
		t.Errorf("User name: got %s, want User", index["User"].Name)
	}

	if index["NotExists"] != nil {
		t.Error("expected nil for non-existent struct")
	}
}

// ==================== CIRCULAR REFERENCE TESTS ====================

// TestIsCircularReference detects immediate circular references
func TestIsCircularReference(t *testing.T) {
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

	// User -> Order -> User (circular)
	isCircular := IsCircularReference("User", "Order", enriched)
	if !isCircular {
		t.Error("expected User->Order to be circular")
	}

	// Order -> User is also circular
	isCircular = IsCircularReference("Order", "User", enriched)
	if !isCircular {
		t.Error("expected Order->User to be circular")
	}
}

// TestIsNotCircularReference tests non-circular references
func TestIsNotCircularReference(t *testing.T) {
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
				{Name: "ID", Type: "int", IsExported: true},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)

	// User -> Order, but Order doesn't reference back
	isCircular := IsCircularReference("User", "Order", enriched)
	if isCircular {
		t.Error("expected User->Order to NOT be circular")
	}
}

// ==================== DIRECT REFERENCE TESTS ====================

// TestFindDirectReferences finds what a struct references
func TestFindDirectReferences(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
				{Name: "Address", Type: "*Address", IsExported: true},
				{Name: "Orders", Type: "[]*Order", IsExported: true},
			},
		},
		{Name: "Address", Package: "models", Fields: []*FieldDefinition{}},
		{Name: "Order", Package: "models", Fields: []*FieldDefinition{}},
	}

	enriched, _ := EnrichMetadata(structs)
	index := BuildStructIndex(enriched)

	userStruct := enriched[0]
	refs := FindDirectReferences(userStruct, index)

	if len(refs) != 2 {
		t.Errorf("direct references: got %d, want 2", len(refs))
	}

	// Check for Address reference (has_one)
	hasAddressRef := false
	for _, ref := range refs {
		if ref.TargetStruct == "Address" && ref.Type == RelationHasOne {
			hasAddressRef = true
		}
	}
	if !hasAddressRef {
		t.Error("expected Address has_one reference")
	}

	// Check for Orders reference (has_many)
	hasOrdersRef := false
	for _, ref := range refs {
		if ref.TargetStruct == "Order" && ref.Type == RelationHasMany {
			hasOrdersRef = true
		}
	}
	if !hasOrdersRef {
		t.Error("expected Orders has_many reference")
	}
}

// ==================== REVERSE REFERENCE TESTS ====================

// TestFindReverseReferences finds what references a struct
func TestFindReverseReferences(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "ID", Type: "string", IsExported: true},
			},
		},
		{
			Name:    "Order",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "User", Type: "*User", IsExported: true},
			},
		},
		{
			Name:    "Review",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "Author", Type: "*User", IsExported: true},
			},
		},
	}

	enriched, _ := EnrichMetadata(structs)

	// Find what references User
	userStruct := enriched[0]
	reverseRefs := FindReverseReferences(userStruct, enriched)

	if len(reverseRefs) != 2 {
		t.Errorf("reverse references: got %d, want 2", len(reverseRefs))
	}

	// Check that Order and Review both reference User
	orderReferences := false
	reviewReferences := false
	for _, ref := range reverseRefs {
		if ref.SourceStruct == "Order" {
			orderReferences = true
		}
		if ref.SourceStruct == "Review" {
			reviewReferences = true
		}
	}
	if !orderReferences || !reviewReferences {
		t.Error("expected Order and Review to reference User")
	}
}

// ==================== RELATIONSHIP CARDINALITY TESTS ====================

// TestRelationshipCardinalityDetection tests cardinality in relationships
func TestRelationshipCardinalityDetection(t *testing.T) {
	structs := []*StructDefinition{
		{
			Name:    "User",
			Package: "models",
			Fields: []*FieldDefinition{
				{Name: "Home", Type: "*Address", IsExported: true},
				{Name: "Orders", Type: "[]*Order", IsExported: true},
				{Name: "Tags", Type: "map[string]string", IsExported: true},
			},
		},
		{Name: "Address", Package: "models", Fields: []*FieldDefinition{}},
		{Name: "Order", Package: "models", Fields: []*FieldDefinition{}},
	}

	enriched, _ := EnrichMetadata(structs)
	index := BuildStructIndex(enriched)

	userStruct := enriched[0]
	refs := FindDirectReferences(userStruct, index)

	// Check Home cardinality (single_optional)
	for _, ref := range refs {
		if ref.TargetStruct == "Address" {
			if ref.Cardinality != CardinalitySingleOptional {
				t.Errorf("Home cardinality: got %s, want single_optional", ref.Cardinality)
			}
		}
		if ref.TargetStruct == "Order" {
			if ref.Cardinality != CardinalityMany {
				t.Errorf("Orders cardinality: got %s, want many", ref.Cardinality)
			}
		}
	}
}

// ==================== VALIDATION TESTS ====================

// TestRelationshipValidation tests relationship validation
func TestRelationshipValidation(t *testing.T) {
	validRel := &Relationship{
		SourceStruct: "User",
		TargetStruct: "Order",
		Type:         RelationHasMany,
	}

	if err := validRel.Validate(); err != nil {
		t.Errorf("valid relationship failed validation: %v", err)
	}

	// Invalid: empty source
	invalidRel := &Relationship{
		SourceStruct: "",
		TargetStruct: "Order",
		Type:         RelationHasMany,
	}

	if err := invalidRel.Validate(); err == nil {
		t.Error("expected error for invalid relationship")
	}
}

// TestRelationshipMapValidation tests relationship map validation
func TestRelationshipMapValidation(t *testing.T) {
	relMap := &RelationshipMap{
		Direct: []*Relationship{
			{
				SourceStruct: "User",
				TargetStruct: "Order",
				Type:         RelationHasMany,
			},
		},
		Reverse: []*Relationship{},
	}

	if err := relMap.Validate(); err != nil {
		t.Errorf("valid relationship map failed validation: %v", err)
	}
}

// ==================== PARALLEL RELATIONSHIP TESTS ====================

// TestDetectRelationshipsParallel tests relationship detection in parallel
func TestDetectRelationshipsParallel(t *testing.T) {
	structSets := [][]*StructDefinition{
		{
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
				Fields:  []*FieldDefinition{},
			},
		},
		{
			{
				Name:    "Product",
				Package: "models",
				Fields:  []*FieldDefinition{},
			},
		},
	}

	t.Run("parallel relationship detection", func(t *testing.T) {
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
				if relMap == nil {
					t.Error("expected non-nil relationship map")
				}
			})
		}
	})
}
