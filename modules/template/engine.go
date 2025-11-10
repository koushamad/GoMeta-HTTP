package template

import (
	"bytes"
	"io"
	"text/template"

	"github.com/kousha/gometa/errors"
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
		return errors.NewInvalidInput("function name", "cannot be empty").
			WithModule("template").
			WithOperation("RegisterFunction")
	}
	if fn == nil {
		return errors.NewInvalidInput("function", "cannot be nil").
			WithContext("function_name", name).
			WithModule("template").
			WithOperation("RegisterFunction")
	}

	e.funcMap[name] = fn

	// Update template funcMap
	e.templates = e.templates.Funcs(e.funcMap)

	return nil
}

// RegisterFunctions registers multiple custom functions
func (e *Engine) RegisterFunctions(funcs template.FuncMap) error {
	if funcs == nil {
		return errors.NewInvalidInput("function map", "cannot be nil").
			WithModule("template").
			WithOperation("RegisterFunctions")
	}

	for name, fn := range funcs {
		if name == "" {
			return errors.NewInvalidInput("function name", "cannot be empty").
				WithModule("template").
				WithOperation("RegisterFunctions")
		}
		if fn == nil {
			return errors.NewInvalidInput("function", "cannot be nil").
				WithContext("function_name", name).
				WithModule("template").
				WithOperation("RegisterFunctions")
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
		return errors.NewInvalidInput("template name", "cannot be empty").
			WithModule("template").
			WithOperation("LoadTemplate")
	}
	if content == "" {
		return errors.NewInvalidInput("template content", "cannot be empty").
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("LoadTemplate")
	}

	_, err := e.templates.New(name).Parse(content)
	if err != nil {
		return errors.WrapInternal(err, "failed to parse template").
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("LoadTemplate")
	}

	return nil
}

// LoadTemplates loads multiple templates from strings
func (e *Engine) LoadTemplates(templates map[string]string) error {
	if templates == nil {
		return errors.NewInvalidInput("templates map", "cannot be nil").
			WithModule("template").
			WithOperation("LoadTemplates")
	}

	for name, content := range templates {
		if err := e.LoadTemplate(name, content); err != nil {
			return errors.WrapInternal(err, "failed to load template").
				WithContext("template_name", name).
				WithModule("template").
				WithOperation("LoadTemplates")
		}
	}

	return nil
}

// Execute executes a template with the given data
func (e *Engine) Execute(name string, data interface{}) (string, error) {
	if name == "" {
		return "", errors.NewInvalidInput("template name", "cannot be empty").
			WithModule("template").
			WithOperation("Execute")
	}

	tmpl := e.templates.Lookup(name)
	if tmpl == nil {
		return "", errors.NewNotFound("template", name).
			WithModule("template").
			WithOperation("Execute")
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", errors.WrapInternal(err, "failed to execute template").
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("Execute")
	}

	return buf.String(), nil
}

// ExecuteToWriter executes a template and writes the result to a writer
func (e *Engine) ExecuteToWriter(name string, data interface{}, w io.Writer) error {
	if name == "" {
		return errors.NewInvalidInput("template name", "cannot be empty").
			WithModule("template").
			WithOperation("ExecuteToWriter")
	}
	if w == nil {
		return errors.NewInvalidInput("writer", "cannot be nil").
			WithModule("template").
			WithOperation("ExecuteToWriter")
	}

	tmpl := e.templates.Lookup(name)
	if tmpl == nil {
		return errors.NewNotFound("template", name).
			WithModule("template").
			WithOperation("ExecuteToWriter")
	}

	if err := tmpl.Execute(w, data); err != nil {
		return errors.WrapInternal(err, "failed to execute template").
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("ExecuteToWriter")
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
