package parser

import (
	"encoding/json"
	"fmt"
)

// JSONFieldMetadata represents field in JSON format
type JSONFieldMetadata struct {
	Name               string              `json:"name"`
	Type               string              `json:"type"`
	TypeClassification string              `json:"type_classification"`
	Cardinality        string              `json:"cardinality"`
	Exported           bool                `json:"exported"`
	Embedded           bool                `json:"embedded"`
	Tags               map[string]string   `json:"tags"`
	Comments           []string            `json:"comments"`
	References         *JSONFieldReference `json:"references"`
}

// JSONFieldReference represents field reference in JSON
type JSONFieldReference struct {
	Struct  string `json:"struct"`
	Package string `json:"package"`
	Type    string `json:"type"`
}

// JSONRelationship represents relationship in JSON
type JSONRelationship struct {
	Type          string `json:"type"`
	Field         string `json:"field"`
	TargetStruct  string `json:"target_struct"`
	TargetPackage string `json:"target_package"`
	Cardinality   string `json:"cardinality"`
}

// JSONStructMetadata represents complete struct metadata in JSON
type JSONStructMetadata struct {
	StructName           string               `json:"struct_name"`
	Package              string               `json:"package"`
	File                 string               `json:"file"`
	Line                 int                  `json:"line"`
	Column               int                  `json:"column"`
	Exported             bool                 `json:"exported"`
	Comments             []string             `json:"comments"`
	Fields               []*JSONFieldMetadata `json:"fields"`
	Relationships        []*JSONRelationship  `json:"relationships"`
	ReverseRelationships []*JSONRelationship  `json:"reverse_relationships"`
}

// ToJSON converts enriched struct to JSON structure
func ToJSON(metadata *StructMetadata) (*JSONStructMetadata, error) {
	if metadata == nil {
		return nil, fmt.Errorf("metadata cannot be nil")
	}

	if err := metadata.Validate(); err != nil {
		return nil, fmt.Errorf("invalid metadata: %w", err)
	}

	jsonMeta := &JSONStructMetadata{
		StructName:           metadata.Struct.Name,
		Package:              metadata.Struct.Package,
		File:                 metadata.Struct.File,
		Line:                 metadata.Struct.Line,
		Column:               metadata.Struct.Column,
		Exported:             metadata.Struct.IsExported,
		Comments:             metadata.Struct.Comments,
		Fields:               make([]*JSONFieldMetadata, 0),
		Relationships:        make([]*JSONRelationship, 0),
		ReverseRelationships: make([]*JSONRelationship, 0),
	}

	// Convert fields
	for _, enrichedField := range metadata.Struct.EnrichedFields {
		jsonField := fieldToJSON(enrichedField)
		jsonMeta.Fields = append(jsonMeta.Fields, jsonField)
	}

	// Convert direct relationships
	for _, rel := range metadata.Relationships.Direct {
		jsonRel := relationshipToJSON(rel)
		jsonMeta.Relationships = append(jsonMeta.Relationships, jsonRel)
	}

	// Convert reverse relationships
	for _, rel := range metadata.Relationships.Reverse {
		jsonRel := relationshipToJSON(rel)
		jsonMeta.ReverseRelationships = append(jsonMeta.ReverseRelationships, jsonRel)
	}

	return jsonMeta, nil
}

// fieldToJSON converts EnrichedField to JSONFieldMetadata
func fieldToJSON(enrichedField *EnrichedField) *JSONFieldMetadata {
	jsonField := &JSONFieldMetadata{
		Name:               enrichedField.Name,
		Type:               enrichedField.Type,
		TypeClassification: string(enrichedField.TypeInfo.Classification),
		Cardinality:        string(enrichedField.TypeInfo.Cardinality),
		Exported:           enrichedField.IsExported,
		Embedded:           enrichedField.IsEmbedded,
		Tags:               enrichedField.Tags,
		Comments:           enrichedField.Comments,
	}

	// Handle tags being nil
	if jsonField.Tags == nil {
		jsonField.Tags = make(map[string]string)
	}

	// Handle comments being nil
	if jsonField.Comments == nil {
		jsonField.Comments = make([]string, 0)
	}

	// Add reference if applicable
	if enrichedField.References != nil {
		jsonField.References = &JSONFieldReference{
			Struct:  enrichedField.References.StructName,
			Package: enrichedField.References.Package,
			Type:    enrichedField.References.Type,
		}
	}

	return jsonField
}

// relationshipToJSON converts Relationship to JSONRelationship
func relationshipToJSON(rel *Relationship) *JSONRelationship {
	return &JSONRelationship{
		Type:          string(rel.Type),
		Field:         rel.SourceField,
		TargetStruct:  rel.TargetStruct,
		TargetPackage: rel.TargetPackage,
		Cardinality:   string(rel.Cardinality),
	}
}

// ToJSONString converts to JSON string
func ToJSONString(metadata *StructMetadata) (string, error) {
	jsonMeta, err := ToJSON(metadata)
	if err != nil {
		return "", err
	}

	bytes, err := json.Marshal(jsonMeta)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return string(bytes), nil
}

// ToJSONBytes converts to JSON bytes
func ToJSONBytes(metadata *StructMetadata) ([]byte, error) {
	jsonMeta, err := ToJSON(metadata)
	if err != nil {
		return nil, err
	}

	bytes, err := json.Marshal(jsonMeta)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return bytes, nil
}

// ToJSONPretty pretty-prints JSON for debugging
func ToJSONPretty(metadata *StructMetadata) (string, error) {
	jsonMeta, err := ToJSON(metadata)
	if err != nil {
		return "", err
	}

	bytes, err := json.MarshalIndent(jsonMeta, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return string(bytes), nil
}

// FromJSON parses JSON back to JSONStructMetadata
func FromJSON(jsonStr string) (*JSONStructMetadata, error) {
	if jsonStr == "" {
		return nil, fmt.Errorf("json string cannot be empty")
	}

	var jsonMeta JSONStructMetadata
	err := json.Unmarshal([]byte(jsonStr), &jsonMeta)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return &jsonMeta, nil
}

// ValidateJSON validates JSON structure conforms to schema
func ValidateJSON(jsonBytes []byte) error {
	var jsonMeta JSONStructMetadata
	err := json.Unmarshal(jsonBytes, &jsonMeta)
	if err != nil {
		return fmt.Errorf("invalid JSON format: %w", err)
	}

	// Validate required fields
	if jsonMeta.StructName == "" {
		return fmt.Errorf("struct_name is required")
	}
	if jsonMeta.Package == "" {
		return fmt.Errorf("package is required")
	}

	return nil
}

// ValidateJSONSchema validates against schema
func ValidateJSONSchema(data interface{}) error {
	// This is a placeholder for comprehensive schema validation
	// In production, you might use a library like github.com/xeipuuv/gojsonschema

	jsonMeta, ok := data.(*JSONStructMetadata)
	if !ok {
		return fmt.Errorf("data must be *JSONStructMetadata")
	}

	if jsonMeta.StructName == "" {
		return fmt.Errorf("struct_name is required")
	}
	if jsonMeta.Package == "" {
		return fmt.Errorf("package is required")
	}

	for i, field := range jsonMeta.Fields {
		if field.Name == "" {
			return fmt.Errorf("field %d: name is required", i)
		}
		if field.Type == "" {
			return fmt.Errorf("field %d: type is required", i)
		}
		if field.TypeClassification == "" {
			return fmt.Errorf("field %d: type_classification is required", i)
		}
		if field.Cardinality == "" {
			return fmt.Errorf("field %d: cardinality is required", i)
		}
	}

	return nil
}

// String returns formatted JSON metadata representation
func (jm *JSONStructMetadata) String() string {
	return fmt.Sprintf("JSONStructMetadata{Name: %s, Package: %s, Fields: %d}",
		jm.StructName, jm.Package, len(jm.Fields))
}

// Validate checks JSONStructMetadata validity
func (jm *JSONStructMetadata) Validate() error {
	if jm.StructName == "" {
		return fmt.Errorf("struct_name cannot be empty")
	}
	if jm.Package == "" {
		return fmt.Errorf("package cannot be empty")
	}
	if jm.Fields == nil {
		jm.Fields = make([]*JSONFieldMetadata, 0)
	}
	if jm.Comments == nil {
		jm.Comments = make([]string, 0)
	}
	return nil
}

// String returns formatted JSON field metadata representation
func (jf *JSONFieldMetadata) String() string {
	return fmt.Sprintf("JSONFieldMetadata{Name: %s, Type: %s, Classification: %s}",
		jf.Name, jf.Type, jf.TypeClassification)
}

// Validate checks JSONFieldMetadata validity
func (jf *JSONFieldMetadata) Validate() error {
	if jf.Name == "" && !jf.Embedded {
		return fmt.Errorf("name cannot be empty for non-embedded field")
	}
	if jf.Type == "" {
		return fmt.Errorf("type cannot be empty")
	}
	if jf.TypeClassification == "" {
		return fmt.Errorf("type_classification cannot be empty")
	}
	if jf.Cardinality == "" {
		return fmt.Errorf("cardinality cannot be empty")
	}
	return nil
}
