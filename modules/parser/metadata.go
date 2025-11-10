package parser

import (
	"fmt"
	"strings"

	"github.com/kousha/gometa/errors"
)

// TypeClassification categorizes field types
type TypeClassification string

const (
	TypePrimitive TypeClassification = "primitive"
	TypeCustom    TypeClassification = "custom"
	TypeMixed     TypeClassification = "mixed"
)

// Cardinality indicates field relationship cardinality
type Cardinality string

const (
	CardinalitySingle         Cardinality = "single"
	CardinalitySingleOptional Cardinality = "single_optional"
	CardinalityMany           Cardinality = "many"
	CardinalityMap            Cardinality = "map"
)

// TypeInfo contains type classification information
type TypeInfo struct {
	Classification TypeClassification
	Cardinality    Cardinality

	// For primitive types
	PrimitiveType string

	// For custom types
	CustomType string
	Package    string

	// For collections
	IsPointer   bool
	ElementType string
	KeyType     string
	ValueType   string

	// Metadata
	IsSlice bool
	IsMap   bool
}

// EnrichedField extends FieldDefinition with type metadata
type EnrichedField struct {
	*FieldDefinition
	TypeInfo   *TypeInfo
	References *FieldReference
}

// FieldReference describes what this field references
type FieldReference struct {
	StructName string
	Package    string
	Type       string
	IsOptional bool
}

// EnrichedStruct contains struct with enriched field metadata
type EnrichedStruct struct {
	*StructDefinition
	EnrichedFields []*EnrichedField
	TypeInfo       map[string]*TypeInfo
}

// Primitive type definitions
var primitiveTypes = map[string]bool{
	"bool":        true,
	"byte":        true,
	"rune":        true,
	"int":         true,
	"int8":        true,
	"int16":       true,
	"int32":       true,
	"int64":       true,
	"uint":        true,
	"uint8":       true,
	"uint16":      true,
	"uint32":      true,
	"uint64":      true,
	"uintptr":     true,
	"float32":     true,
	"float64":     true,
	"complex64":   true,
	"complex128":  true,
	"string":      true,
	"error":       true,
	"interface{}": true,
	// Time types
	"time.Time":       true,
	"time.Duration":   true,
	"time.Location":   true,
	"sql.NullTime":    true,
	"sql.NullInt64":   true,
	"sql.NullFloat64": true,
	"sql.NullString":  true,
	"sql.NullBool":    true,
}

// EnrichMetadata enriches all structs with type metadata
func EnrichMetadata(structs []*StructDefinition) ([]*EnrichedStruct, error) {
	if structs == nil {
		return []*EnrichedStruct{}, nil
	}

	enriched := make([]*EnrichedStruct, 0, len(structs))

	for _, structDef := range structs {
		enrichedStruct := enrichStruct(structDef, structs)
		enriched = append(enriched, enrichedStruct)
	}

	return enriched, nil
}

// enrichStruct enriches a single struct definition
func enrichStruct(structDef *StructDefinition, allStructs []*StructDefinition) *EnrichedStruct {
	enrichedFields := make([]*EnrichedField, 0, len(structDef.Fields))
	typeInfoMap := make(map[string]*TypeInfo)

	for _, field := range structDef.Fields {
		typeInfo := ClassifyType(field.Type, allStructs)
		reference := resolveReference(field.Type, allStructs, field.IsEmbedded)

		enrichedField := &EnrichedField{
			FieldDefinition: field,
			TypeInfo:        typeInfo,
			References:      reference,
		}

		enrichedFields = append(enrichedFields, enrichedField)
		typeInfoMap[field.Name] = typeInfo
	}

	return &EnrichedStruct{
		StructDefinition: structDef,
		EnrichedFields:   enrichedFields,
		TypeInfo:         typeInfoMap,
	}
}

// ClassifyType analyzes type string and classifies it
func ClassifyType(typeStr string, allStructs []*StructDefinition) *TypeInfo {
	if typeStr == "" {
		return &TypeInfo{
			Classification: TypeMixed,
			Cardinality:    CardinalitySingle,
		}
	}

	info := &TypeInfo{}
	info.Cardinality = DetectCardinality(typeStr)
	info.IsPointer = IsPointerType(typeStr)

	// Handle slice types
	if strings.HasPrefix(typeStr, "[]") {
		info.IsSlice = true
		elementType := strings.TrimPrefix(typeStr, "[]")
		elementType = strings.TrimPrefix(elementType, "*")
		info.ElementType = elementType
		info.Classification = classifyBaseType(elementType, allStructs)
		return info
	}

	// Handle map types
	if strings.HasPrefix(typeStr, "map[") {
		info.IsMap = true
		info.Classification = TypeMixed
		keyType, valueType := ExtractMapTypes(typeStr)
		info.KeyType = keyType
		info.ValueType = valueType
		return info
	}

	// Handle pointer types
	baseType := strings.TrimPrefix(typeStr, "*")

	info.Classification = classifyBaseType(baseType, allStructs)

	if info.Classification == TypePrimitive {
		info.PrimitiveType = baseType
	} else if info.Classification == TypeCustom {
		info.CustomType = extractStructName(baseType)
		info.Package = extractPackage(baseType)
	}

	return info
}

// classifyBaseType classifies the base type without decorators
func classifyBaseType(typeStr string, allStructs []*StructDefinition) TypeClassification {
	// Check primitive types
	if IsPrimitiveType(typeStr) {
		return TypePrimitive
	}

	// Check if it's a custom type (exists in structs)
	structName := extractStructName(typeStr)
	for _, s := range allStructs {
		if s.Name == structName {
			return TypeCustom
		}
	}

	// Default to mixed
	return TypeMixed
}

// DetectCardinality determines cardinality from type string
func DetectCardinality(typeStr string) Cardinality {
	if typeStr == "" {
		return CardinalitySingle
	}

	// Map type
	if strings.HasPrefix(typeStr, "map[") {
		return CardinalityMap
	}

	// Slice type
	if strings.HasPrefix(typeStr, "[]") {
		return CardinalityMany
	}

	// Pointer type (optional)
	if strings.HasPrefix(typeStr, "*") {
		return CardinalitySingleOptional
	}

	// Single required type
	return CardinalitySingle
}

// IsPointerType checks if type is pointer
func IsPointerType(typeStr string) bool {
	trimmed := strings.TrimSpace(typeStr)
	return strings.HasPrefix(trimmed, "*")
}

// ExtractElementType extracts element type from []Type
func ExtractElementType(typeStr string) string {
	if !strings.HasPrefix(typeStr, "[]") {
		return typeStr
	}
	return strings.TrimPrefix(typeStr, "[]")
}

// ExtractMapTypes extracts key and value types from map[K]V
func ExtractMapTypes(typeStr string) (string, string) {
	if !strings.HasPrefix(typeStr, "map[") {
		return "", ""
	}

	// Remove "map[" prefix
	trimmed := strings.TrimPrefix(typeStr, "map[")

	// Find the closing bracket of the key type
	bracketCount := 0
	keyEnd := 0
	for i, ch := range trimmed {
		if ch == '[' {
			bracketCount++
		} else if ch == ']' {
			if bracketCount == 0 {
				keyEnd = i
				break
			}
			bracketCount--
		}
	}

	if keyEnd == 0 {
		return "", ""
	}

	keyType := trimmed[:keyEnd]
	valueType := trimmed[keyEnd+1:]

	return strings.TrimSpace(keyType), strings.TrimSpace(valueType)
}

// IsPrimitiveType checks if type is primitive Go type
func IsPrimitiveType(typeStr string) bool {
	return primitiveTypes[strings.TrimSpace(typeStr)]
}

// ParseCustomType extracts struct name from type string
func ParseCustomType(typeStr string) string {
	return extractStructName(typeStr)
}

// extractStructName extracts struct name from type string like "models.User" or "*models.User"
func extractStructName(typeStr string) string {
	// Remove leading pointer
	typeStr = strings.TrimPrefix(typeStr, "*")

	// Split by package separator
	parts := strings.Split(typeStr, ".")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}

	return typeStr
}

// extractPackage extracts package from qualified type like "models.User"
func extractPackage(typeStr string) string {
	// Remove leading pointer
	typeStr = strings.TrimPrefix(typeStr, "*")

	// Split by package separator
	parts := strings.Split(typeStr, ".")
	if len(parts) > 1 {
		return strings.Join(parts[:len(parts)-1], ".")
	}

	return ""
}

// resolveReference creates a FieldReference if the field references another struct
func resolveReference(typeStr string, allStructs []*StructDefinition, isEmbedded bool) *FieldReference {
	// Get base type without decorators
	baseType := typeStr
	baseType = strings.TrimPrefix(baseType, "*")

	// Handle slice element type
	if strings.HasPrefix(baseType, "[]") {
		baseType = strings.TrimPrefix(baseType, "[]")
		baseType = strings.TrimPrefix(baseType, "*")
	}

	// Extract struct name
	structName := extractStructName(baseType)

	// Check if it's a known custom struct
	for _, s := range allStructs {
		if s.Name == structName {
			refType := "direct_reference"
			if isEmbedded {
				refType = "embedded"
			} else if strings.HasPrefix(typeStr, "[]") {
				refType = "slice_reference"
			} else if strings.HasPrefix(typeStr, "map[") {
				refType = "map_reference"
			}

			return &FieldReference{
				StructName: structName,
				Package:    s.Package,
				Type:       refType,
				IsOptional: IsPointerType(typeStr) || strings.HasPrefix(typeStr, "[]"),
			}
		}
	}

	return nil
}

// String returns formatted type info representation
func (t *TypeInfo) String() string {
	return fmt.Sprintf("TypeInfo{Classification: %s, Cardinality: %s}", t.Classification, t.Cardinality)
}

// Validate checks TypeInfo validity
func (t *TypeInfo) Validate() error {
	if t.Classification == "" {
		return errors.NewInvalidInput("classification", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	if t.Cardinality == "" {
		return errors.NewInvalidInput("cardinality", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	return nil
}
