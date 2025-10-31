package parser

import (
	"fmt"
)

// Annotation represents a parsed directive comment (@model, @table, @http, @policy)
type Annotation struct {
	// Name is the directive name: "model", "table", "http", or "policy"
	Name string

	// Value is the primary value after the colon/equals separator
	// Examples:
	//   "@model: User" → Value = "User"
	//   "@table: users schema=public" → Value = "users schema=public"
	//   "@http: GET /api/users" → Value = "GET /api/users"
	Value string

	// Properties are key=value pairs extracted from the directive value
	// Empty map if no properties present
	// Examples:
	//   "@table: users schema=public pk=id" → {"schema": "public", "pk": "id"}
	//   "@policy: authenticated role=admin" → {"role": "admin"}
	Properties map[string]string

	// Raw is the original comment line (for debugging and error reporting)
	Raw string

	// LineNumber is the line number in the source file (0-indexed)
	LineNumber int
}

// AnnotationSet groups annotations by directive type for a single struct
// All fields are optional (nil when not present)
type AnnotationSet struct {
	// Model annotation (@model directive)
	// At most one @model per struct
	Model *Annotation

	// Table annotation (@table directive)
	// At most one @table per struct
	Table *Annotation

	// HTTP annotations (@http directives)
	// Multiple @http lines create multiple Annotation entries
	HTTP []*Annotation

	// Policy annotations (@policy directives)
	// Multiple @policy lines create multiple Annotation entries
	Policy []*Annotation
}

// Get returns annotations by name
func (as *AnnotationSet) Get(name string) []*Annotation {
	if as == nil {
		return nil
	}
	switch name {
	case "model":
		if as.Model != nil {
			return []*Annotation{as.Model}
		}
		return nil
	case "table":
		if as.Table != nil {
			return []*Annotation{as.Table}
		}
		return nil
	case "http":
		return as.HTTP
	case "policy":
		return as.Policy
	default:
		return nil
	}
}

// Has checks if annotation type exists
func (as *AnnotationSet) Has(name string) bool {
	if as == nil {
		return false
	}
	switch name {
	case "model":
		return as.Model != nil
	case "table":
		return as.Table != nil
	case "http":
		return len(as.HTTP) > 0
	case "policy":
		return len(as.Policy) > 0
	default:
		return false
	}
}

// Count returns total number of annotations
func (as *AnnotationSet) Count() int {
	if as == nil {
		return 0
	}
	count := 0
	if as.Model != nil {
		count++
	}
	if as.Table != nil {
		count++
	}
	count += len(as.HTTP)
	count += len(as.Policy)
	return count
}

// StructDefinition represents a parsed Go struct definition
type StructDefinition struct {
	// Name is the struct's identifier
	Name string

	// Package is the package this struct belongs to
	Package string

	// File is the source file path
	File string

	// Comments are documentation comments
	Comments []string

	// Fields are the struct fields
	Fields []*FieldDefinition

	// IsExported indicates if struct name starts with uppercase
	IsExported bool

	// Position information
	Line   int
	Column int

	// Annotations contains parsed directive comments
	// Nil if struct has no directives
	// Populated by Annotation Parser after AST parsing
	Annotations *AnnotationSet
}

// FieldDefinition represents a struct field
type FieldDefinition struct {
	// Name is the field identifier
	Name string

	// Type is the Go type (e.g., "string", "*User", "[]int")
	Type string

	// Tags are parsed struct tags
	Tags map[string]string

	// Comments are field documentation
	Comments []string

	// IsExported indicates uppercase start
	IsExported bool

	// IsEmbedded indicates anonymous/embedded field
	IsEmbedded bool

	// Position information
	Line   int
	Column int
}

// Helper Methods for StructDefinition

// String returns formatted struct representation
func (s *StructDefinition) String() string {
	return fmt.Sprintf("Struct{Name: %s, Package: %s, Fields: %d}",
		s.Name, s.Package, len(s.Fields))
}

// Validate checks struct definition validity
func (s *StructDefinition) Validate() error {
	if s.Name == "" {
		return fmt.Errorf("struct name cannot be empty")
	}
	if s.Package == "" {
		return fmt.Errorf("struct package cannot be empty")
	}
	for _, field := range s.Fields {
		if err := field.Validate(); err != nil {
			return fmt.Errorf("field %s: %w", field.Name, err)
		}
	}
	return nil
}

// FieldCount returns the number of fields
func (s *StructDefinition) FieldCount() int {
	return len(s.Fields)
}

// ExportedFields returns only exported fields
func (s *StructDefinition) ExportedFields() []*FieldDefinition {
	var exported []*FieldDefinition
	for _, f := range s.Fields {
		if f.IsExported {
			exported = append(exported, f)
		}
	}
	return exported
}

// GetField finds a field by name
func (s *StructDefinition) GetField(name string) *FieldDefinition {
	for _, f := range s.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// Helper Methods for FieldDefinition

// String returns formatted field representation
func (f *FieldDefinition) String() string {
	return fmt.Sprintf("Field{Name: %s, Type: %s}", f.Name, f.Type)
}

// Validate checks field definition validity
func (f *FieldDefinition) Validate() error {
	if f.Name == "" && !f.IsEmbedded {
		return fmt.Errorf("field name cannot be empty for non-embedded field")
	}
	if f.Type == "" {
		return fmt.Errorf("field type cannot be empty")
	}
	return nil
}

// GetTag retrieves tag value for key
func (f *FieldDefinition) GetTag(key string) string {
	return f.Tags[key]
}

// HasTag checks if tag exists
func (f *FieldDefinition) HasTag(key string) bool {
	_, ok := f.Tags[key]
	return ok
}

// TagList returns all tags
func (f *FieldDefinition) TagList() map[string]string {
	return f.Tags
}
