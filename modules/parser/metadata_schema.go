package parser

import (
	"encoding/json"
	"time"

	"github.com/kousha/gometa/errors"
)

// MetadataSchema defines the complete schema for parsed metadata
type MetadataSchema struct {
	// Version is the schema version
	Version string `json:"version"`

	// GeneratedAt is the timestamp when metadata was generated
	GeneratedAt time.Time `json:"generated_at"`

	// SourcePackage is the source package path
	SourcePackage string `json:"source_package"`

	// SourceFiles are the files that were parsed
	SourceFiles []string `json:"source_files"`

	// Structs are the parsed struct definitions
	Structs []*StructSchema `json:"structs"`

	// Relationships are all detected relationships
	Relationships []*RelationshipSchema `json:"relationships"`

	// Statistics contain parsing statistics
	Statistics *SchemaStatistics `json:"statistics"`

	// Metadata contains additional metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// StructSchema defines the schema for a single struct
type StructSchema struct {
	// Basic Information
	Name       string `json:"name"`
	Package    string `json:"package"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	IsExported bool   `json:"is_exported"`

	// Documentation
	Comments    []string          `json:"comments"`
	Annotations *AnnotationSchema `json:"annotations,omitempty"`

	// Fields
	Fields []*FieldSchema `json:"fields"`

	// Type Information
	TypeInfo *StructTypeInfo `json:"type_info"`

	// Relationships
	DirectRelationships  []*RelationshipSchema `json:"direct_relationships"`
	ReverseRelationships []*RelationshipSchema `json:"reverse_relationships"`

	// Validation
	ValidationRules []*ValidationRule `json:"validation_rules,omitempty"`

	// Tags
	Tags map[string]string `json:"tags,omitempty"`
}

// FieldSchema defines the schema for a struct field
type FieldSchema struct {
	// Basic Information
	Name       string `json:"name"`
	Type       string `json:"type"`
	IsExported bool   `json:"is_exported"`
	IsEmbedded bool   `json:"is_embedded"`

	// Type Classification
	TypeClassification string `json:"type_classification"`
	Cardinality        string `json:"cardinality"`

	// Tags (parsed)
	Tags    map[string]string   `json:"tags"`
	TagInfo map[string]*TagInfo `json:"tag_info,omitempty"`

	// Documentation
	Comments []string `json:"comments"`

	// Type Details
	TypeDetails *FieldTypeDetails `json:"type_details"`

	// References
	References *FieldReferenceSchema `json:"references,omitempty"`

	// Validation
	ValidationRules []*ValidationRule `json:"validation_rules,omitempty"`

	// Position
	Line   int `json:"line"`
	Column int `json:"column"`
}

// FieldTypeDetails contains detailed type information
type FieldTypeDetails struct {
	IsPointer   bool   `json:"is_pointer"`
	IsSlice     bool   `json:"is_slice"`
	IsMap       bool   `json:"is_map"`
	IsInterface bool   `json:"is_interface"`
	ElementType string `json:"element_type,omitempty"`
	KeyType     string `json:"key_type,omitempty"`
	ValueType   string `json:"value_type,omitempty"`
	Package     string `json:"package,omitempty"`
}

// FieldReferenceSchema describes field references
type FieldReferenceSchema struct {
	StructName string `json:"struct_name"`
	Package    string `json:"package"`
	Type       string `json:"type"`
	IsOptional bool   `json:"is_optional"`
}

// AnnotationSchema contains all annotations for a struct
type AnnotationSchema struct {
	Model  *SingleAnnotation   `json:"model,omitempty"`
	Table  *SingleAnnotation   `json:"table,omitempty"`
	HTTP   []*SingleAnnotation `json:"http,omitempty"`
	Policy []*SingleAnnotation `json:"policy,omitempty"`
	Count  int                 `json:"count"`
}

// SingleAnnotation represents one annotation
type SingleAnnotation struct {
	Name       string            `json:"name"`
	Value      string            `json:"value"`
	Properties map[string]string `json:"properties"`
	Raw        string            `json:"raw"`
	Line       int               `json:"line"`
}

// RelationshipSchema defines relationship metadata
type RelationshipSchema struct {
	Type          string `json:"type"`
	SourceStruct  string `json:"source_struct"`
	SourcePackage string `json:"source_package"`
	SourceField   string `json:"source_field"`
	TargetStruct  string `json:"target_struct"`
	TargetPackage string `json:"target_package"`
	Cardinality   string `json:"cardinality"`
	IsOptional    bool   `json:"is_optional"`
}

// StructTypeInfo contains type classification information
type StructTypeInfo struct {
	HasPrimitiveFields bool     `json:"has_primitive_fields"`
	HasCustomFields    bool     `json:"has_custom_fields"`
	HasCollections     bool     `json:"has_collections"`
	FieldCount         int      `json:"field_count"`
	ExportedCount      int      `json:"exported_count"`
	EmbeddedCount      int      `json:"embedded_count"`
	CustomTypes        []string `json:"custom_types"`
}

// ValidationRule represents a validation rule
type ValidationRule struct {
	Field      string            `json:"field"`
	Rule       string            `json:"rule"`
	Parameters map[string]string `json:"parameters,omitempty"`
	Message    string            `json:"message,omitempty"`
}

// SchemaStatistics contains parsing statistics
type SchemaStatistics struct {
	TotalStructs       int            `json:"total_structs"`
	TotalFields        int            `json:"total_fields"`
	TotalRelationships int            `json:"total_relationships"`
	FilesParsed        int            `json:"files_parsed"`
	ParsingDuration    time.Duration  `json:"parsing_duration_ms"`
	AnnotationCounts   map[string]int `json:"annotation_counts"`
	TypeCounts         map[string]int `json:"type_counts"`
}

// NewMetadataSchema creates a new metadata schema
func NewMetadataSchema(sourcePackage string) *MetadataSchema {
	return &MetadataSchema{
		Version:       "1.0.0",
		GeneratedAt:   time.Now(),
		SourcePackage: sourcePackage,
		SourceFiles:   make([]string, 0),
		Structs:       make([]*StructSchema, 0),
		Relationships: make([]*RelationshipSchema, 0),
		Statistics: &SchemaStatistics{
			AnnotationCounts: make(map[string]int),
			TypeCounts:       make(map[string]int),
		},
		Metadata: make(map[string]interface{}),
	}
}

// ConvertToSchema converts parsed structs to metadata schema
func ConvertToSchema(enrichedStructs []*EnrichedStruct, relationships map[string]*RelationshipMap) (*MetadataSchema, error) {
	if enrichedStructs == nil {
		return nil, errors.NewInvalidInput("enriched structs", "cannot be nil").
			WithModule("parser").
			WithOperation("ConvertToSchema")
	}

	schema := NewMetadataSchema("")

	// Convert structs
	for _, enriched := range enrichedStructs {
		structSchema := convertStructToSchema(enriched, relationships[enriched.Name])
		schema.Structs = append(schema.Structs, structSchema)

		// Update package
		if schema.SourcePackage == "" {
			schema.SourcePackage = enriched.Package
		}

		// Update source files
		if enriched.File != "" && !containsString(schema.SourceFiles, enriched.File) {
			schema.SourceFiles = append(schema.SourceFiles, enriched.File)
		}
	}

	// Collect all relationships
	for _, relMap := range relationships {
		for _, rel := range relMap.Direct {
			relSchema := convertRelationshipToSchema(rel)
			schema.Relationships = append(schema.Relationships, relSchema)
		}
	}

	// Calculate statistics
	schema.Statistics = calculateStatistics(schema)

	return schema, nil
}

// convertStructToSchema converts EnrichedStruct to StructSchema
func convertStructToSchema(enriched *EnrichedStruct, relMap *RelationshipMap) *StructSchema {
	structSchema := &StructSchema{
		Name:       enriched.Name,
		Package:    enriched.Package,
		File:       enriched.File,
		Line:       enriched.Line,
		Column:     enriched.Column,
		IsExported: enriched.IsExported,
		Comments:   enriched.Comments,
		Fields:     make([]*FieldSchema, 0, len(enriched.EnrichedFields)),
		TypeInfo:   calculateStructTypeInfo(enriched),
		Tags:       make(map[string]string),
	}

	// Convert annotations
	if enriched.Annotations != nil {
		structSchema.Annotations = convertAnnotationsToSchema(enriched.Annotations)
	}

	// Convert fields
	for _, field := range enriched.EnrichedFields {
		fieldSchema := convertFieldToSchema(field)
		structSchema.Fields = append(structSchema.Fields, fieldSchema)
	}

	// Add relationships
	if relMap != nil {
		structSchema.DirectRelationships = make([]*RelationshipSchema, 0, len(relMap.Direct))
		for _, rel := range relMap.Direct {
			structSchema.DirectRelationships = append(structSchema.DirectRelationships, convertRelationshipToSchema(rel))
		}

		structSchema.ReverseRelationships = make([]*RelationshipSchema, 0, len(relMap.Reverse))
		for _, rel := range relMap.Reverse {
			structSchema.ReverseRelationships = append(structSchema.ReverseRelationships, convertRelationshipToSchema(rel))
		}
	}

	return structSchema
}

// convertFieldToSchema converts EnrichedField to FieldSchema
func convertFieldToSchema(field *EnrichedField) *FieldSchema {
	fieldSchema := &FieldSchema{
		Name:               field.Name,
		Type:               field.Type,
		IsExported:         field.IsExported,
		IsEmbedded:         field.IsEmbedded,
		TypeClassification: string(field.TypeInfo.Classification),
		Cardinality:        string(field.TypeInfo.Cardinality),
		Tags:               field.Tags,
		Comments:           field.Comments,
		Line:               field.Line,
		Column:             field.Column,
		TypeDetails: &FieldTypeDetails{
			IsPointer:   field.TypeInfo.IsPointer,
			IsSlice:     field.TypeInfo.IsSlice,
			IsMap:       field.TypeInfo.IsMap,
			ElementType: field.TypeInfo.ElementType,
			KeyType:     field.TypeInfo.KeyType,
			ValueType:   field.TypeInfo.ValueType,
			Package:     field.TypeInfo.Package,
		},
	}

	// Parse tag info
	if len(field.Tags) > 0 {
		fieldSchema.TagInfo = make(map[string]*TagInfo)
		for key, value := range field.Tags {
			tagInfo, _ := ParseSingleTag(key, value)
			if tagInfo != nil {
				fieldSchema.TagInfo[key] = tagInfo
			}
		}
	}

	// Add reference
	if field.References != nil {
		fieldSchema.References = &FieldReferenceSchema{
			StructName: field.References.StructName,
			Package:    field.References.Package,
			Type:       field.References.Type,
			IsOptional: field.References.IsOptional,
		}
	}

	// Extract validation rules from tags
	if validateTag, ok := field.Tags["validate"]; ok {
		fieldSchema.ValidationRules = parseValidationRules(field.Name, validateTag)
	}

	return fieldSchema
}

// convertAnnotationsToSchema converts AnnotationSet to AnnotationSchema
func convertAnnotationsToSchema(annSet *AnnotationSet) *AnnotationSchema {
	if annSet == nil {
		return nil
	}

	schema := &AnnotationSchema{
		HTTP:   make([]*SingleAnnotation, 0),
		Policy: make([]*SingleAnnotation, 0),
		Count:  annSet.Count(),
	}

	if annSet.Model != nil {
		schema.Model = convertSingleAnnotation(annSet.Model)
	}

	if annSet.Table != nil {
		schema.Table = convertSingleAnnotation(annSet.Table)
	}

	for _, http := range annSet.HTTP {
		schema.HTTP = append(schema.HTTP, convertSingleAnnotation(http))
	}

	for _, policy := range annSet.Policy {
		schema.Policy = append(schema.Policy, convertSingleAnnotation(policy))
	}

	return schema
}

// convertSingleAnnotation converts Annotation to SingleAnnotation
func convertSingleAnnotation(ann *Annotation) *SingleAnnotation {
	return &SingleAnnotation{
		Name:       ann.Name,
		Value:      ann.Value,
		Properties: ann.Properties,
		Raw:        ann.Raw,
		Line:       ann.LineNumber,
	}
}

// convertRelationshipToSchema converts Relationship to RelationshipSchema
func convertRelationshipToSchema(rel *Relationship) *RelationshipSchema {
	return &RelationshipSchema{
		Type:          string(rel.Type),
		SourceStruct:  rel.SourceStruct,
		SourcePackage: rel.SourcePackage,
		SourceField:   rel.SourceField,
		TargetStruct:  rel.TargetStruct,
		TargetPackage: rel.TargetPackage,
		Cardinality:   string(rel.Cardinality),
		IsOptional:    rel.IsOptional,
	}
}

// calculateStructTypeInfo calculates type information for struct
func calculateStructTypeInfo(enriched *EnrichedStruct) *StructTypeInfo {
	info := &StructTypeInfo{
		FieldCount:  len(enriched.Fields),
		CustomTypes: make([]string, 0),
	}

	for _, field := range enriched.EnrichedFields {
		if field.IsExported {
			info.ExportedCount++
		}
		if field.IsEmbedded {
			info.EmbeddedCount++
		}

		switch field.TypeInfo.Classification {
		case TypePrimitive:
			info.HasPrimitiveFields = true
		case TypeCustom:
			info.HasCustomFields = true
			if field.TypeInfo.CustomType != "" && !containsString(info.CustomTypes, field.TypeInfo.CustomType) {
				info.CustomTypes = append(info.CustomTypes, field.TypeInfo.CustomType)
			}
		}

		if field.TypeInfo.IsSlice || field.TypeInfo.IsMap {
			info.HasCollections = true
		}
	}

	return info
}

// calculateStatistics calculates schema statistics
func calculateStatistics(schema *MetadataSchema) *SchemaStatistics {
	stats := &SchemaStatistics{
		TotalStructs:     len(schema.Structs),
		FilesParsed:      len(schema.SourceFiles),
		AnnotationCounts: make(map[string]int),
		TypeCounts:       make(map[string]int),
	}

	for _, structSchema := range schema.Structs {
		stats.TotalFields += len(structSchema.Fields)
		stats.TotalRelationships += len(structSchema.DirectRelationships)

		// Count annotations
		if structSchema.Annotations != nil {
			if structSchema.Annotations.Model != nil {
				stats.AnnotationCounts["model"]++
			}
			if structSchema.Annotations.Table != nil {
				stats.AnnotationCounts["table"]++
			}
			stats.AnnotationCounts["http"] += len(structSchema.Annotations.HTTP)
			stats.AnnotationCounts["policy"] += len(structSchema.Annotations.Policy)
		}

		// Count field types
		for _, field := range structSchema.Fields {
			stats.TypeCounts[field.TypeClassification]++
		}
	}

	return stats
}

// parseValidationRules parses validation tag into rules
func parseValidationRules(fieldName, validateTag string) []*ValidationRule {
	rules := make([]*ValidationRule, 0)

	// Split by comma
	parts := splitValidationRules(validateTag)

	for _, part := range parts {
		rule := &ValidationRule{
			Field:      fieldName,
			Parameters: make(map[string]string),
		}

		// Check for parameters (e.g., "min=5")
		if equalIdx := indexByte(part, '='); equalIdx != -1 {
			rule.Rule = part[:equalIdx]
			rule.Parameters["value"] = part[equalIdx+1:]
		} else {
			rule.Rule = part
		}

		rules = append(rules, rule)
	}

	return rules
}

// splitValidationRules splits validation rules by comma
func splitValidationRules(s string) []string {
	parts := make([]string, 0)
	current := make([]rune, 0)

	for _, ch := range s {
		if ch == ',' || ch == '|' {
			if len(current) > 0 {
				parts = append(parts, string(current))
				current = make([]rune, 0)
			}
		} else {
			current = append(current, ch)
		}
	}

	if len(current) > 0 {
		parts = append(parts, string(current))
	}

	return parts
}

// indexByte returns index of byte in string
func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// ToJSON serializes schema to JSON
func (ms *MetadataSchema) ToJSON() ([]byte, error) {
	return json.Marshal(ms)
}

// ToJSONPretty serializes schema to pretty JSON
func (ms *MetadataSchema) ToJSONPretty() ([]byte, error) {
	return json.MarshalIndent(ms, "", "  ")
}

// FromJSON deserializes schema from JSON
func FromJSONSchema(data []byte) (*MetadataSchema, error) {
	var schema MetadataSchema
	err := json.Unmarshal(data, &schema)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to unmarshal schema").
			WithModule("parser").
			WithOperation("FromJSONSchema")
	}
	return &schema, nil
}

// Validate validates the metadata schema
func (ms *MetadataSchema) Validate() error {
	if ms.Version == "" {
		return errors.NewInvalidInput("schema version", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	if ms.SourcePackage == "" {
		return errors.NewInvalidInput("source package", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	if len(ms.Structs) == 0 {
		return errors.NewInvalidInput("schema structs", "must contain at least one struct").
			WithModule("parser").
			WithOperation("Validate")
	}
	return nil
}

// Helper function to check if string slice contains value
func containsString(slice []string, value string) bool {
	for _, item := range slice {
		if item == value {
			return true
		}
	}
	return false
}
