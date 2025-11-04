package docgen

import (
	"time"
)

// PluginDocumentation represents the complete documentation for a plugin
type PluginDocumentation struct {
	// Basic Information
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Description string    `json:"description"`
	Author      string    `json:"author,omitempty"`
	License     string    `json:"license,omitempty"`
	Repository  string    `json:"repository,omitempty"`
	Generated   time.Time `json:"generated"`

	// Package Information
	Package    string `json:"package"`
	ImportPath string `json:"import_path"`

	// API Documentation
	Methods []MethodDoc `json:"methods"`

	// Type Definitions
	Types []TypeDoc `json:"types,omitempty"`

	// Configuration
	ConfigSchema *ConfigurationSchema `json:"config_schema,omitempty"`

	// Dependencies
	Dependencies []Dependency `json:"dependencies,omitempty"`
	Capabilities []string     `json:"capabilities,omitempty"`

	// Examples
	Examples []Example `json:"examples,omitempty"`

	// Additional sections
	Installation string      `json:"installation,omitempty"`
	Usage        string      `json:"usage,omitempty"`
	FAQ          []FAQItem   `json:"faq,omitempty"`
	Changelog    []ChangeLog `json:"changelog,omitempty"`
}

// MethodDoc represents documentation for a single method
type MethodDoc struct {
	Name        string      `json:"name"`
	Receiver    string      `json:"receiver,omitempty"`
	Signature   string      `json:"signature"`
	Description string      `json:"description"`
	Parameters  []Parameter `json:"parameters,omitempty"`
	Returns     []Return    `json:"returns,omitempty"`
	Examples    []string    `json:"examples,omitempty"`
	Since       string      `json:"since,omitempty"`
	Deprecated  string      `json:"deprecated,omitempty"`
	SeeAlso     []string    `json:"see_also,omitempty"`
}

// TypeDoc represents documentation for a type definition
type TypeDoc struct {
	Name        string      `json:"name"`
	Kind        string      `json:"kind"` // struct, interface, type alias
	Description string      `json:"description"`
	Fields      []FieldDoc  `json:"fields,omitempty"`
	Methods     []MethodDoc `json:"methods,omitempty"`
	Examples    []string    `json:"examples,omitempty"`
}

// FieldDoc represents documentation for a struct field
type FieldDoc struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Description string            `json:"description"`
	Tags        map[string]string `json:"tags,omitempty"`
	Required    bool              `json:"required"`
	Default     interface{}       `json:"default,omitempty"`
}

// Parameter represents a method parameter
type Parameter struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// Return represents a method return value
type Return struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

// ConfigurationSchema represents the configuration schema for a plugin
type ConfigurationSchema struct {
	Description string                 `json:"description,omitempty"`
	Fields      []ConfigField          `json:"fields"`
	Required    []string               `json:"required,omitempty"`
	Defaults    map[string]interface{} `json:"defaults,omitempty"`
	Examples    []interface{}          `json:"examples,omitempty"`
}

// ConfigField represents a configuration field
type ConfigField struct {
	Name        string                 `json:"name"`
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Required    bool                   `json:"required"`
	Default     interface{}            `json:"default,omitempty"`
	Enum        []interface{}          `json:"enum,omitempty"`
	Pattern     string                 `json:"pattern,omitempty"`
	Min         interface{}            `json:"min,omitempty"`
	Max         interface{}            `json:"max,omitempty"`
	Properties  map[string]ConfigField `json:"properties,omitempty"` // For nested objects
	Items       *ConfigField           `json:"items,omitempty"`      // For arrays
}

// Dependency represents a plugin dependency
type Dependency struct {
	Name        string `json:"name"`
	Version     string `json:"version,omitempty"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required"`
}

// Example represents a code example
type Example struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Code        string `json:"code"`
	Language    string `json:"language"`
	Output      string `json:"output,omitempty"`
}

// FAQItem represents a frequently asked question
type FAQItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// ChangeLog represents a changelog entry
type ChangeLog struct {
	Version string    `json:"version"`
	Date    time.Time `json:"date"`
	Changes []string  `json:"changes"`
}

// Annotation represents a custom annotation from comments
type Annotation struct {
	Name  string
	Value string
}

// ParsedPlugin represents the raw parsed plugin data from AST
type ParsedPlugin struct {
	Package      string
	ImportPath   string
	StructName   string
	EmbeddedBase bool
	Methods      []ParsedMethod
	Fields       []ParsedField
	Comments     []string
	Annotations  []Annotation
	Imports      []string
	TypeDefs     []ParsedType
}

// ParsedMethod represents a parsed method from AST
type ParsedMethod struct {
	Name       string
	Receiver   string
	Params     []ParsedParam
	Returns    []ParsedReturn
	Body       string
	Comments   []string
	LineNumber int
}

// ParsedParam represents a parsed parameter
type ParsedParam struct {
	Name string
	Type string
}

// ParsedReturn represents a parsed return value
type ParsedReturn struct {
	Type string
}

// ParsedField represents a parsed struct field
type ParsedField struct {
	Name     string
	Type     string
	Tags     map[string]string
	Comments []string
}

// ParsedType represents a parsed type definition
type ParsedType struct {
	Name     string
	Kind     string // struct, interface, alias
	Fields   []ParsedField
	Methods  []ParsedMethod
	Comments []string
}
