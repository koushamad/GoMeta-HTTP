package template

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/kousha/gometa/errors"
)

// Registry manages a collection of templates with categorization
type Registry struct {
	mu         sync.RWMutex
	templates  map[string]string   // name -> content
	categories map[string][]string // category -> template names
	engine     *Engine
}

// NewRegistry creates a new template registry
func NewRegistry() *Registry {
	return &Registry{
		templates:  make(map[string]string),
		categories: make(map[string][]string),
		engine:     NewEngine(),
	}
}

// Register registers a template with a name and content
func (r *Registry) Register(name, content string) error {
	if name == "" {
		return errors.NewInvalidInput("template name", "cannot be empty").
			WithModule("template").
			WithOperation("Register")
	}
	if content == "" {
		return errors.NewInvalidInput("template content", "cannot be empty").
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("Register")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Store in registry
	r.templates[name] = content

	// Load into engine
	if err := r.engine.LoadTemplate(name, content); err != nil {
		return errors.WrapInternal(err, "failed to register template").
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("Register")
	}

	return nil
}

// RegisterWithCategory registers a template with a category
func (r *Registry) RegisterWithCategory(name, content, category string) error {
	if category == "" {
		return errors.NewInvalidInput("category", "cannot be empty").
			WithModule("template").
			WithOperation("RegisterWithCategory")
	}

	if err := r.Register(name, content); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Add to category
	if r.categories[category] == nil {
		r.categories[category] = make([]string, 0)
	}
	r.categories[category] = append(r.categories[category], name)

	return nil
}

// Get retrieves a template by name
func (r *Registry) Get(name string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	content, ok := r.templates[name]
	if !ok {
		return "", errors.NewNotFound("template", name).
			WithModule("template").
			WithOperation("Get")
	}

	return content, nil
}

// Exists checks if a template exists
func (r *Registry) Exists(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.templates[name]
	return ok
}

// List returns all template names
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.templates))
	for name := range r.templates {
		names = append(names, name)
	}
	return names
}

// ListByCategory returns template names in a category
func (r *Registry) ListByCategory(category string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if names, ok := r.categories[category]; ok {
		// Return a copy to prevent external modification
		result := make([]string, len(names))
		copy(result, names)
		return result
	}

	return []string{}
}

// Categories returns all category names
func (r *Registry) Categories() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	categories := make([]string, 0, len(r.categories))
	for category := range r.categories {
		categories = append(categories, category)
	}
	return categories
}

// Execute executes a template with data
func (r *Registry) Execute(name string, data interface{}) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, ok := r.templates[name]; !ok {
		return "", errors.NewNotFound("template", name).
			WithModule("template").
			WithOperation("Execute")
	}

	return r.engine.Execute(name, data)
}

// LoadFromFile loads a template from a file
func (r *Registry) LoadFromFile(name, filePath string) error {
	if name == "" {
		return errors.NewInvalidInput("template name", "cannot be empty").
			WithModule("template").
			WithOperation("LoadFromFile")
	}
	if filePath == "" {
		return errors.NewInvalidInput("file path", "cannot be empty").
			WithModule("template").
			WithOperation("LoadFromFile")
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return errors.WrapFileSystem(err, "read", filePath).
			WithModule("template").
			WithOperation("LoadFromFile")
	}

	return r.Register(name, string(content))
}

// LoadFromDirectory loads all templates from a directory
func (r *Registry) LoadFromDirectory(dir string) error {
	if dir == "" {
		return errors.NewInvalidInput("directory path", "cannot be empty").
			WithModule("template").
			WithOperation("LoadFromDirectory")
	}

	// Check if directory exists
	info, err := os.Stat(dir)
	if err != nil {
		return errors.WrapFileSystem(err, "stat", dir).
			WithModule("template").
			WithOperation("LoadFromDirectory")
	}
	if !info.IsDir() {
		return errors.NewInvalidInput("path", "not a directory").
			WithContext("path", dir).
			WithModule("template").
			WithOperation("LoadFromDirectory")
	}

	// Walk directory and load template files
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Only process template files (.tmpl, .tpl, .gotmpl)
		ext := filepath.Ext(path)
		if ext != ".tmpl" && ext != ".tpl" && ext != ".gotmpl" {
			return nil
		}

		// Use relative path as template name
		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return errors.WrapInternal(err, "failed to get relative path").
				WithContext("dir", dir).
				WithContext("path", path).
				WithModule("template").
				WithOperation("LoadFromDirectory")
		}

		// Remove extension and convert path separators to dots
		name := strings.TrimSuffix(relPath, ext)
		name = strings.ReplaceAll(name, string(filepath.Separator), ".")

		// Load template
		if err := r.LoadFromFile(name, path); err != nil {
			return errors.WrapInternal(err, "failed to load template from file").
				WithContext("path", path).
				WithContext("template_name", name).
				WithModule("template").
				WithOperation("LoadFromDirectory")
		}

		return nil
	})

	if err != nil {
		return errors.WrapInternal(err, "failed to load templates from directory").
			WithContext("directory", dir).
			WithModule("template").
			WithOperation("LoadFromDirectory")
	}

	return nil
}

// RegisterFunction registers a custom function in the engine
func (r *Registry) RegisterFunction(name string, fn interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.engine.RegisterFunction(name, fn)
}

// RegisterFunctions registers multiple custom functions
func (r *Registry) RegisterFunctions(funcs map[string]interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	funcMap := make(map[string]interface{})
	for k, v := range funcs {
		funcMap[k] = v
	}

	return r.engine.RegisterFunctions(funcMap)
}

// Clear removes all templates
func (r *Registry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.templates = make(map[string]string)
	r.categories = make(map[string][]string)
	r.engine = NewEngine()
}

// Remove removes a template by name
func (r *Registry) Remove(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.templates[name]; !ok {
		return errors.NewNotFound("template", name).
			WithModule("template").
			WithOperation("Remove")
	}

	delete(r.templates, name)

	// Remove from categories
	for category, names := range r.categories {
		for i, n := range names {
			if n == name {
				r.categories[category] = append(names[:i], names[i+1:]...)
				break
			}
		}
	}

	return nil
}

// Count returns the total number of templates
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.templates)
}
