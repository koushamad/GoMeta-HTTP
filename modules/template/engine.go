package template

import (
	"bytes"
	"fmt"
	"io"
	"text/template"
)

// Engine is the core template engine using text/template
type Engine struct {
	templates *template.Template
	funcMap   template.FuncMap
}

// NewEngine creates a new template engine with default functions
func NewEngine() *Engine {
	funcMap := DefaultFunctions()

	engine := &Engine{
		funcMap:   funcMap,
		templates: template.New("root").Funcs(funcMap),
	}

	return engine
}

// RegisterFunction registers a single custom function
func (e *Engine) RegisterFunction(name string, fn interface{}) error {
	if name == "" {
		return fmt.Errorf("function name cannot be empty")
	}
	if fn == nil {
		return fmt.Errorf("function cannot be nil")
	}

	e.funcMap[name] = fn

	// Update template funcMap
	e.templates = e.templates.Funcs(e.funcMap)

	return nil
}

// RegisterFunctions registers multiple custom functions
func (e *Engine) RegisterFunctions(funcs template.FuncMap) error {
	if funcs == nil {
		return fmt.Errorf("function map cannot be nil")
	}

	for name, fn := range funcs {
		if name == "" {
			return fmt.Errorf("function name cannot be empty")
		}
		if fn == nil {
			return fmt.Errorf("function cannot be nil")
		}
		e.funcMap[name] = fn
	}

	// Update template funcMap
	e.templates = e.templates.Funcs(e.funcMap)

	return nil
}

// LoadTemplate loads a template from a string
func (e *Engine) LoadTemplate(name, content string) error {
	if name == "" {
		return fmt.Errorf("template name cannot be empty")
	}
	if content == "" {
		return fmt.Errorf("template content cannot be empty")
	}

	_, err := e.templates.New(name).Parse(content)
	if err != nil {
		return fmt.Errorf("failed to parse template '%s': %w", name, err)
	}

	return nil
}

// LoadTemplates loads multiple templates from strings
func (e *Engine) LoadTemplates(templates map[string]string) error {
	if templates == nil {
		return fmt.Errorf("templates map cannot be nil")
	}

	for name, content := range templates {
		if err := e.LoadTemplate(name, content); err != nil {
			return fmt.Errorf("failed to load template '%s': %w", name, err)
		}
	}

	return nil
}

// Execute executes a template with the given data
func (e *Engine) Execute(name string, data interface{}) (string, error) {
	if name == "" {
		return "", fmt.Errorf("template name cannot be empty")
	}

	tmpl := e.templates.Lookup(name)
	if tmpl == nil {
		return "", fmt.Errorf("template '%s' not found", name)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template '%s': %w", name, err)
	}

	return buf.String(), nil
}

// ExecuteToWriter executes a template and writes the result to a writer
func (e *Engine) ExecuteToWriter(name string, data interface{}, w io.Writer) error {
	if name == "" {
		return fmt.Errorf("template name cannot be empty")
	}
	if w == nil {
		return fmt.Errorf("writer cannot be nil")
	}

	tmpl := e.templates.Lookup(name)
	if tmpl == nil {
		return fmt.Errorf("template '%s' not found", name)
	}

	if err := tmpl.Execute(w, data); err != nil {
		return fmt.Errorf("failed to execute template '%s': %w", name, err)
	}

	return nil
}

// TemplateExists checks if a template exists
func (e *Engine) TemplateExists(name string) bool {
	return e.templates.Lookup(name) != nil
}

// ListTemplates returns a list of all loaded template names
func (e *Engine) ListTemplates() []string {
	templates := make([]string, 0)
	for _, t := range e.templates.Templates() {
		if t.Name() != "root" && t.Name() != "" {
			templates = append(templates, t.Name())
		}
	}
	return templates
}

// Clone creates a copy of the engine with the same templates and functions
func (e *Engine) Clone() *Engine {
	clone := &Engine{
		funcMap:   make(template.FuncMap),
		templates: template.Must(e.templates.Clone()),
	}

	// Copy funcMap
	for k, v := range e.funcMap {
		clone.funcMap[k] = v
	}

	return clone
}
