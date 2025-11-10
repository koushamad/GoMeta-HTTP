package parser

import (
	"fmt"

	"github.com/kousha/gometa/errors"
)

// RelationType categorizes the relationship
type RelationType string

const (
	RelationEmbedded     RelationType = "embedded"
	RelationHasOne       RelationType = "has_one"
	RelationHasMany      RelationType = "has_many"
	RelationHasMap       RelationType = "has_map"
	RelationReferencedBy RelationType = "referenced_by"
)

// Relationship describes connection between two structs
type Relationship struct {
	Type          RelationType
	SourceStruct  string
	SourcePackage string
	SourceField   string
	TargetStruct  string
	TargetPackage string
	Cardinality   Cardinality
	IsOptional    bool
}

// RelationshipMap stores all relationships for a struct
type RelationshipMap struct {
	Direct  []*Relationship
	Reverse []*Relationship
}

// StructMetadata combines struct with enriched data
type StructMetadata struct {
	Struct        *EnrichedStruct
	Relationships *RelationshipMap
}

// DetectRelationships identifies relationships between structs
func DetectRelationships(enriched []*EnrichedStruct) map[string]*RelationshipMap {
	if enriched == nil {
		return make(map[string]*RelationshipMap)
	}

	// Build struct index for quick lookup
	index := BuildStructIndex(enriched)

	// Create relationship map for each struct
	relationshipMap := make(map[string]*RelationshipMap)

	for _, struct1 := range enriched {
		relationships := &RelationshipMap{
			Direct:  make([]*Relationship, 0),
			Reverse: make([]*Relationship, 0),
		}

		// Find direct relationships (what this struct references)
		directRefs := FindDirectReferences(struct1, index)
		relationships.Direct = append(relationships.Direct, directRefs...)

		// Find reverse relationships (what references this struct)
		reverseRefs := FindReverseReferences(struct1, enriched)
		relationships.Reverse = append(relationships.Reverse, reverseRefs...)

		relationshipMap[struct1.Name] = relationships
	}

	return relationshipMap
}

// BuildStructIndex creates lookup map for quick struct finding
func BuildStructIndex(structs []*EnrichedStruct) map[string]*EnrichedStruct {
	index := make(map[string]*EnrichedStruct)
	for _, s := range structs {
		index[s.Name] = s
	}
	return index
}

// FindDirectReferences finds what this struct directly references
func FindDirectReferences(enrichedStruct *EnrichedStruct, index map[string]*EnrichedStruct) []*Relationship {
	relationships := make([]*Relationship, 0)

	for _, enrichedField := range enrichedStruct.EnrichedFields {
		if enrichedField.References == nil {
			continue
		}

		// Create relationship for this reference
		rel := &Relationship{
			SourceStruct:  enrichedStruct.Name,
			SourcePackage: enrichedStruct.Package,
			SourceField:   enrichedField.Name,
			TargetStruct:  enrichedField.References.StructName,
			TargetPackage: enrichedField.References.Package,
			Cardinality:   enrichedField.TypeInfo.Cardinality,
			IsOptional:    enrichedField.References.IsOptional,
		}

		// Determine relationship type
		rel.Type = determineRelationType(enrichedField.References.Type, enrichedField.TypeInfo)

		relationships = append(relationships, rel)
	}

	return relationships
}

// FindReverseReferences finds what references this struct
func FindReverseReferences(targetStruct *EnrichedStruct, allStructs []*EnrichedStruct) []*Relationship {
	relationships := make([]*Relationship, 0)

	for _, struct1 := range allStructs {
		// Skip self-references (for now, we still include them as reverse)
		if struct1.Name == targetStruct.Name {
			continue
		}

		for _, field := range struct1.EnrichedFields {
			if field.References == nil {
				continue
			}

			// Check if this field references our target struct
			if field.References.StructName == targetStruct.Name {
				rel := &Relationship{
					Type:          RelationReferencedBy,
					SourceStruct:  struct1.Name,
					SourcePackage: struct1.Package,
					SourceField:   field.Name,
					TargetStruct:  targetStruct.Name,
					TargetPackage: targetStruct.Package,
					Cardinality:   field.TypeInfo.Cardinality,
					IsOptional:    field.References.IsOptional,
				}

				relationships = append(relationships, rel)
			}
		}
	}

	return relationships
}

// determineRelationType determines the specific relationship type
func determineRelationType(refType string, typeInfo *TypeInfo) RelationType {
	switch refType {
	case "embedded":
		return RelationEmbedded
	case "slice_reference":
		return RelationHasMany
	case "map_reference":
		return RelationHasMap
	case "direct_reference":
		return RelationHasOne
	default:
		return RelationHasOne
	}
}

// IsCircularReference detects if relationship creates a cycle
// Note: This is a simple check for immediate cycles (A -> B -> A)
// A full cycle detection would require graph traversal
func IsCircularReference(source, target string, allStructs []*EnrichedStruct) bool {
	// Find target struct
	var targetStruct *EnrichedStruct
	for _, s := range allStructs {
		if s.Name == target {
			targetStruct = s
			break
		}
	}

	if targetStruct == nil {
		return false
	}

	// Check if target references source
	for _, field := range targetStruct.EnrichedFields {
		if field.References != nil && field.References.StructName == source {
			return true
		}
	}

	return false
}

// String returns formatted relationship representation
func (r *Relationship) String() string {
	return fmt.Sprintf("Relationship{%s.%s -> %s.%s, Type: %s, Card: %s}",
		r.SourceStruct, r.SourceField, r.TargetStruct, r.TargetPackage, r.Type, r.Cardinality)
}

// Validate checks relationship validity
func (r *Relationship) Validate() error {
	if r.SourceStruct == "" {
		return errors.NewInvalidInput("source struct", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	if r.TargetStruct == "" {
		return errors.NewInvalidInput("target struct", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	if r.Type == "" {
		return errors.NewInvalidInput("relationship type", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	return nil
}

// FindCircularRelationships detects all circular relationships in a struct set
func FindCircularRelationships(enriched []*EnrichedStruct) [][]string {
	cycles := make([][]string, 0)

	// Simple cycle detection: for each struct, check if anything that references it
	// also references something that references it
	for _, struct1 := range enriched {
		// Build graph of references from this struct
		visited := make(map[string]bool)
		path := make([]string, 0)

		if hasCycle(struct1, struct1.Name, visited, path, enriched) {
			cycles = append(cycles, path)
		}
	}

	return cycles
}

// hasCycle checks if there's a cycle starting from startStruct
func hasCycle(current *EnrichedStruct, startName string, visited map[string]bool, path []string, allStructs []*EnrichedStruct) bool {
	visited[current.Name] = true
	path = append(path, current.Name)

	for _, field := range current.EnrichedFields {
		if field.References == nil {
			continue
		}

		targetName := field.References.StructName

		// Found our starting point again - cycle!
		if targetName == startName && len(path) > 1 {
			return true
		}

		// Haven't visited this yet, recurse
		if !visited[targetName] {
			// Find target struct
			var targetStruct *EnrichedStruct
			for _, s := range allStructs {
				if s.Name == targetName {
					targetStruct = s
					break
				}
			}

			if targetStruct != nil {
				if hasCycle(targetStruct, startName, visited, path, allStructs) {
					return true
				}
			}
		}
	}

	return false
}

// ResolveTypeReference finds struct definition for type string
func ResolveTypeReference(typeStr string, index map[string]*EnrichedStruct) *EnrichedStruct {
	if typeStr == "" {
		return nil
	}

	// Extract struct name
	structName := extractStructName(typeStr)

	// Look up in index
	if enriched, ok := index[structName]; ok {
		return enriched
	}

	return nil
}

// GetAllReferences returns all structs referenced by a struct (direct and indirect)
func GetAllReferences(struct1 *EnrichedStruct, allStructs []*EnrichedStruct, depth int) map[string]*EnrichedStruct {
	references := make(map[string]*EnrichedStruct)

	// Limit recursion depth to prevent infinite loops
	if depth > 10 {
		return references
	}

	// Find direct references
	for _, field := range struct1.EnrichedFields {
		if field.References == nil {
			continue
		}

		// Find the referenced struct
		for _, s := range allStructs {
			if s.Name == field.References.StructName {
				references[s.Name] = s

				// Recursively find what it references
				subRefs := GetAllReferences(s, allStructs, depth+1)
				for k, v := range subRefs {
					references[k] = v
				}
				break
			}
		}
	}

	return references
}

// String returns formatted relationship map representation
func (rm *RelationshipMap) String() string {
	return fmt.Sprintf("RelationshipMap{Direct: %d, Reverse: %d}", len(rm.Direct), len(rm.Reverse))
}

// Validate checks RelationshipMap validity
func (rm *RelationshipMap) Validate() error {
	for _, rel := range rm.Direct {
		if err := rel.Validate(); err != nil {
			return err
		}
	}
	for _, rel := range rm.Reverse {
		if err := rel.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// String returns formatted metadata representation
func (sm *StructMetadata) String() string {
	return fmt.Sprintf("StructMetadata{Name: %s, Fields: %d, Relationships: %s}",
		sm.Struct.Name, len(sm.Struct.Fields), sm.Relationships.String())
}

// Validate checks StructMetadata validity
func (sm *StructMetadata) Validate() error {
	if sm.Struct == nil {
		return errors.NewInvalidInput("struct", "cannot be nil").
			WithModule("parser").
			WithOperation("Validate")
	}
	if err := sm.Struct.Validate(); err != nil {
		return errors.WrapInternal(err, "failed to validate struct").
			WithModule("parser").
			WithOperation("Validate")
	}
	if sm.Relationships == nil {
		return errors.NewInvalidInput("relationships", "cannot be nil").
			WithModule("parser").
			WithOperation("Validate")
	}
	if err := sm.Relationships.Validate(); err != nil {
		return errors.WrapInternal(err, "failed to validate relationships").
			WithModule("parser").
			WithOperation("Validate")
	}
	return nil
}
