package parser

import (
	"fmt"
)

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
