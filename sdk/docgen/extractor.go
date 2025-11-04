package docgen

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Extractor extracts documentation metadata from parsed plugin data
type Extractor struct {
	parser *Parser
}

// NewExtractor creates a new metadata extractor
func NewExtractor(parser *Parser) *Extractor {
	return &Extractor{
		parser: parser,
	}
}

// Extract converts parsed plugin data to documentation model
func (e *Extractor) Extract(parsed *ParsedPlugin) (*PluginDocumentation, error) {
	doc := &PluginDocumentation{
		Package:    parsed.Package,
		ImportPath: parsed.ImportPath,
		Generated:  time.Now(),
	}

	// Extract basic metadata from annotations
	e.extractBasicInfo(parsed, doc)

	// Extract methods documentation
	doc.Methods = e.extractMethods(parsed.Methods)

	// Extract type definitions
	doc.Types = e.extractTypes(parsed.TypeDefs)

	// Extract configuration schema
	if configType := e.findConfigType(parsed); configType != nil {
		doc.ConfigSchema = e.extractConfigSchema(configType)
	}

	// Extract dependencies and capabilities
	e.extractDependencies(parsed, doc)

	// Extract examples from comments
	doc.Examples = e.extractExamples(parsed)

	// Extract additional documentation sections
	e.extractAdditionalSections(parsed, doc)

	return doc, nil
}

// extractBasicInfo extracts basic plugin information
func (e *Extractor) extractBasicInfo(parsed *ParsedPlugin, doc *PluginDocumentation) {
	// Default name from struct
	doc.Name = parsed.StructName

	// Override with annotations
	for _, ann := range parsed.Annotations {
		switch ann.Name {
		case "plugin-name", "name":
			doc.Name = ann.Value
		case "version":
			doc.Version = ann.Value
		case "description", "desc":
			doc.Description = ann.Value
		case "author":
			doc.Author = ann.Value
		case "license":
			doc.License = ann.Value
		case "repository", "repo":
			doc.Repository = ann.Value
		}
	}

	// Extract from comments if not in annotations
	if doc.Description == "" && len(parsed.Comments) > 0 {
		doc.Description = strings.Join(parsed.Comments, " ")
	}

	// Try to extract version from Name() method if not annotated
	if doc.Version == "" {
		for _, method := range parsed.Methods {
			if method.Name == "Version" && len(method.Returns) > 0 {
				// Look for version in method comments
				for _, comment := range method.Comments {
					if v := e.extractVersionFromComment(comment); v != "" {
						doc.Version = v
						break
					}
				}
			}
		}
	}

	// Set default version if still empty
	if doc.Version == "" {
		doc.Version = "0.0.0"
	}
}

// extractMethods converts parsed methods to method documentation
func (e *Extractor) extractMethods(methods []ParsedMethod) []MethodDoc {
	var docs []MethodDoc

	for _, method := range methods {
		// Skip private methods
		if !isExported(method.Name) {
			continue
		}

		md := MethodDoc{
			Name:        method.Name,
			Receiver:    method.Receiver,
			Signature:   e.buildMethodSignature(method),
			Description: e.extractMethodDescription(method.Comments),
		}

		// Extract parameters
		for _, param := range method.Params {
			md.Parameters = append(md.Parameters, Parameter{
				Name:        param.Name,
				Type:        param.Type,
				Description: e.extractParamDescription(param.Name, method.Comments),
				Required:    true, // Go params are always required
			})
		}

		// Extract returns
		for i, ret := range method.Returns {
			md.Returns = append(md.Returns, Return{
				Type:        ret.Type,
				Description: e.extractReturnDescription(i, method.Comments),
			})
		}

		// Extract examples from comments
		md.Examples = e.extractCodeExamples(method.Comments)

		// Extract additional metadata
		for _, comment := range method.Comments {
			if strings.HasPrefix(comment, "@since ") {
				md.Since = strings.TrimPrefix(comment, "@since ")
			} else if strings.HasPrefix(comment, "@deprecated ") {
				md.Deprecated = strings.TrimPrefix(comment, "@deprecated ")
			} else if strings.HasPrefix(comment, "@see ") {
				md.SeeAlso = append(md.SeeAlso, strings.TrimPrefix(comment, "@see "))
			}
		}

		docs = append(docs, md)
	}

	return docs
}

// extractTypes converts parsed types to type documentation
func (e *Extractor) extractTypes(types []ParsedType) []TypeDoc {
	var docs []TypeDoc

	for _, t := range types {
		// Skip private types
		if !isExported(t.Name) {
			continue
		}

		td := TypeDoc{
			Name:        t.Name,
			Kind:        t.Kind,
			Description: strings.Join(t.Comments, " "),
		}

		// Extract fields for structs
		if t.Kind == "struct" {
			for _, field := range t.Fields {
				if isExported(field.Name) {
					fd := FieldDoc{
						Name:        field.Name,
						Type:        field.Type,
						Description: strings.Join(field.Comments, " "),
						Tags:        field.Tags,
					}

					// Check if required based on tags
					if validate, ok := field.Tags["validate"]; ok {
						fd.Required = strings.Contains(validate, "required")
					}

					// Extract default from tags
					if def, ok := field.Tags["default"]; ok {
						fd.Default = def
					}

					td.Fields = append(td.Fields, fd)
				}
			}
		}

		docs = append(docs, td)
	}

	return docs
}

// findConfigType finds the configuration struct type
func (e *Extractor) findConfigType(parsed *ParsedPlugin) *ParsedType {
	// Look for a type named Config, PluginConfig, or {PluginName}Config
	configNames := []string{
		"Config",
		"PluginConfig",
		parsed.StructName + "Config",
		strings.TrimSuffix(parsed.StructName, "Plugin") + "Config",
	}

	for _, t := range parsed.TypeDefs {
		for _, name := range configNames {
			if t.Name == name && t.Kind == "struct" {
				return &t
			}
		}
	}

	return nil
}

// extractConfigSchema extracts configuration schema from config type
func (e *Extractor) extractConfigSchema(configType *ParsedType) *ConfigurationSchema {
	schema := &ConfigurationSchema{
		Description: strings.Join(configType.Comments, " "),
		Fields:      []ConfigField{},
		Required:    []string{},
		Defaults:    make(map[string]interface{}),
	}

	for _, field := range configType.Fields {
		if !isExported(field.Name) {
			continue
		}

		cf := ConfigField{
			Name:        field.Name,
			Type:        e.mapGoTypeToJSONType(field.Type),
			Description: strings.Join(field.Comments, " "),
		}

		// Parse validation tags
		if validate, ok := field.Tags["validate"]; ok {
			cf.Required = strings.Contains(validate, "required")
			if cf.Required {
				schema.Required = append(schema.Required, field.Name)
			}

			// Extract validation rules
			if pattern := e.extractPattern(validate); pattern != "" {
				cf.Pattern = pattern
			}
			if min := e.extractMin(validate); min != nil {
				cf.Min = min
			}
			if max := e.extractMax(validate); max != nil {
				cf.Max = max
			}
		}

		// Parse default tag
		if def, ok := field.Tags["default"]; ok {
			cf.Default = def
			schema.Defaults[field.Name] = def
		}

		// Parse enum tag
		if enum, ok := field.Tags["enum"]; ok {
			cf.Enum = e.parseEnum(enum)
		}

		// Handle nested structs
		// TODO: Implement proper nested struct resolution using file TypeDefs
		// Currently not supported without access to parent ParsedFile context
		if strings.HasPrefix(field.Type, "struct") || !e.isPrimitiveType(field.Type) {
			// Mark as object type for now
			cf.Type = "object"
		}

		// Handle arrays
		if strings.HasPrefix(field.Type, "[]") {
			cf.Items = &ConfigField{
				Type: e.mapGoTypeToJSONType(strings.TrimPrefix(field.Type, "[]")),
			}
		}

		schema.Fields = append(schema.Fields, cf)
	}

	return schema
}

// extractDependencies extracts plugin dependencies and capabilities
func (e *Extractor) extractDependencies(parsed *ParsedPlugin, doc *PluginDocumentation) {
	// Look for Dependencies() method
	for _, method := range parsed.Methods {
		if method.Name == "Dependencies" {
			// Parse return values or comments
			for _, comment := range method.Comments {
				if strings.Contains(comment, "depends on") || strings.Contains(comment, "requires") {
					// Extract dependency names
					deps := e.extractDependencyNames(comment)
					for _, dep := range deps {
						doc.Dependencies = append(doc.Dependencies, Dependency{
							Name:     dep,
							Required: true,
						})
					}
				}
			}
		}

		if method.Name == "Capabilities" {
			// Parse capabilities from comments
			for _, comment := range method.Comments {
				if strings.Contains(comment, "provides") || strings.Contains(comment, "capability") {
					caps := e.extractCapabilityNames(comment)
					doc.Capabilities = append(doc.Capabilities, caps...)
				}
			}
		}
	}

	// Also check annotations
	for _, ann := range parsed.Annotations {
		switch ann.Name {
		case "dependency", "depends-on":
			doc.Dependencies = append(doc.Dependencies, Dependency{
				Name:     ann.Value,
				Required: true,
			})
		case "capability", "provides":
			doc.Capabilities = append(doc.Capabilities, ann.Value)
		}
	}
}

// extractExamples extracts code examples from comments
func (e *Extractor) extractExamples(parsed *ParsedPlugin) []Example {
	var examples []Example

	// Look for @example annotations
	for _, ann := range parsed.Annotations {
		if ann.Name == "example" || ann.Name == "usage-example" {
			examples = append(examples, Example{
				Title:    "Usage Example",
				Code:     ann.Value,
				Language: "go",
			})
		}
	}

	// Extract from method comments
	for _, method := range parsed.Methods {
		exs := e.extractCodeExamplesWithTitle(method.Comments)
		for _, ex := range exs {
			examples = append(examples, Example{
				Title:    fmt.Sprintf("%s Example", method.Name),
				Code:     ex,
				Language: "go",
			})
		}
	}

	return examples
}

// extractAdditionalSections extracts installation, usage, FAQ sections
func (e *Extractor) extractAdditionalSections(parsed *ParsedPlugin, doc *PluginDocumentation) {
	for _, ann := range parsed.Annotations {
		switch ann.Name {
		case "installation":
			doc.Installation = ann.Value
		case "usage":
			doc.Usage = ann.Value
		case "faq-q":
			// Next annotation should be faq-a
			for i, a := range parsed.Annotations {
				if a == ann && i+1 < len(parsed.Annotations) {
					if parsed.Annotations[i+1].Name == "faq-a" {
						doc.FAQ = append(doc.FAQ, FAQItem{
							Question: ann.Value,
							Answer:   parsed.Annotations[i+1].Value,
						})
					}
				}
			}
		}
	}
}

// Helper functions

func (e *Extractor) buildMethodSignature(method ParsedMethod) string {
	var params []string
	for _, p := range method.Params {
		params = append(params, fmt.Sprintf("%s %s", p.Name, p.Type))
	}

	var returns []string
	for _, r := range method.Returns {
		returns = append(returns, r.Type)
	}

	sig := fmt.Sprintf("(%s)", strings.Join(params, ", "))
	if len(returns) > 0 {
		if len(returns) == 1 {
			sig += " " + returns[0]
		} else {
			sig += fmt.Sprintf(" (%s)", strings.Join(returns, ", "))
		}
	}

	return sig
}

func (e *Extractor) extractMethodDescription(comments []string) string {
	for _, c := range comments {
		// Skip annotations and parameter descriptions
		if !strings.HasPrefix(c, "@") && !strings.Contains(c, "param:") && !strings.Contains(c, "return:") {
			return c
		}
	}
	return ""
}

func (e *Extractor) extractParamDescription(paramName string, comments []string) string {
	for _, c := range comments {
		if strings.Contains(c, fmt.Sprintf("param %s:", paramName)) {
			parts := strings.SplitN(c, ":", 2)
			if len(parts) > 1 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

func (e *Extractor) extractReturnDescription(index int, comments []string) string {
	for _, c := range comments {
		if strings.Contains(c, "return:") || strings.Contains(c, "returns:") {
			parts := strings.SplitN(c, ":", 2)
			if len(parts) > 1 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

func (e *Extractor) extractCodeExamples(comments []string) []string {
	var examples []string
	inExample := false
	var current []string

	for _, c := range comments {
		if strings.Contains(c, "Example:") || strings.Contains(c, "Usage:") {
			inExample = true
			continue
		}
		if inExample {
			if strings.TrimSpace(c) == "" {
				if len(current) > 0 {
					examples = append(examples, strings.Join(current, "\n"))
					current = nil
				}
				inExample = false
			} else {
				current = append(current, c)
			}
		}
	}

	if len(current) > 0 {
		examples = append(examples, strings.Join(current, "\n"))
	}

	return examples
}

func (e *Extractor) extractCodeExamplesWithTitle(comments []string) []string {
	return e.extractCodeExamples(comments)
}

func (e *Extractor) extractVersionFromComment(comment string) string {
	// Look for version patterns like 1.0.0, v1.0.0, etc.
	re := regexp.MustCompile(`v?(\d+\.\d+\.\d+)`)
	if matches := re.FindStringSubmatch(comment); len(matches) > 1 {
		return matches[1]
	}
	return ""
}

func (e *Extractor) extractDependencyNames(comment string) []string {
	// Simple extraction - can be improved
	var deps []string
	parts := strings.Fields(comment)
	for _, p := range parts {
		if strings.HasPrefix(p, "\"") || strings.HasPrefix(p, "'") {
			deps = append(deps, strings.Trim(p, `"'`))
		}
	}
	return deps
}

func (e *Extractor) extractCapabilityNames(comment string) []string {
	return e.extractDependencyNames(comment) // Similar logic
}

func (e *Extractor) mapGoTypeToJSONType(goType string) string {
	switch goType {
	case "string":
		return "string"
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64":
		return "integer"
	case "float32", "float64":
		return "number"
	case "bool":
		return "boolean"
	default:
		if strings.HasPrefix(goType, "[]") {
			return "array"
		}
		if strings.HasPrefix(goType, "map[") {
			return "object"
		}
		if strings.Contains(goType, "time.Time") {
			return "string" // ISO 8601
		}
		return "object"
	}
}

func (e *Extractor) isPrimitiveType(goType string) bool {
	primitives := []string{
		"string", "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"float32", "float64", "bool", "byte", "rune",
	}
	for _, p := range primitives {
		if goType == p {
			return true
		}
	}
	return false
}

func (e *Extractor) extractPattern(validate string) string {
	if idx := strings.Index(validate, "regexp="); idx != -1 {
		pattern := validate[idx+7:]
		if end := strings.Index(pattern, ","); end != -1 {
			pattern = pattern[:end]
		}
		return pattern
	}
	return ""
}

func (e *Extractor) extractMin(validate string) interface{} {
	if idx := strings.Index(validate, "min="); idx != -1 {
		min := validate[idx+4:]
		if end := strings.Index(min, ","); end != -1 {
			min = min[:end]
		}
		return min
	}
	return nil
}

func (e *Extractor) extractMax(validate string) interface{} {
	if idx := strings.Index(validate, "max="); idx != -1 {
		max := validate[idx+4:]
		if end := strings.Index(max, ","); end != -1 {
			max = max[:end]
		}
		return max
	}
	return nil
}

func (e *Extractor) parseEnum(enumStr string) []interface{} {
	var values []interface{}
	parts := strings.Split(enumStr, "|")
	for _, p := range parts {
		values = append(values, strings.TrimSpace(p))
	}
	return values
}

//nolint:unused // Reserved for nested field extraction functionality
func (e *Extractor) extractNestedFields(fields []ParsedField) map[string]ConfigField {
	result := make(map[string]ConfigField)
	for _, field := range fields {
		if isExported(field.Name) {
			result[field.Name] = ConfigField{
				Name:        field.Name,
				Type:        e.mapGoTypeToJSONType(field.Type),
				Description: strings.Join(field.Comments, " "),
			}
		}
	}
	return result
}

func isExported(name string) bool {
	if name == "" {
		return false
	}
	return strings.ToUpper(name[:1]) == name[:1]
}
