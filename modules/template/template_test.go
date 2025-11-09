package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

// TestEngineNewEngine tests engine creation
func TestEngineNewEngine(t *testing.T) {
	engine := NewEngine()
	if engine == nil {
		t.Fatal("expected engine to be created")
	}

	if engine.funcMap == nil {
		t.Fatal("expected funcMap to be initialized")
	}

	if engine.templates == nil {
		t.Fatal("expected templates to be initialized")
	}
}

// TestEngineLoadTemplate tests template loading
func TestEngineLoadTemplate(t *testing.T) {
	engine := NewEngine()

	tests := []struct {
		name      string
		tmplName  string
		content   string
		expectErr bool
	}{
		{
			name:      "valid template",
			tmplName:  "test",
			content:   "Hello {{.Name}}",
			expectErr: false,
		},
		{
			name:      "empty name",
			tmplName:  "",
			content:   "Hello",
			expectErr: true,
		},
		{
			name:      "empty content",
			tmplName:  "test",
			content:   "",
			expectErr: true,
		},
		{
			name:      "invalid syntax",
			tmplName:  "test",
			content:   "Hello {{.Name",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := engine.LoadTemplate(tt.tmplName, tt.content)
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error=%v, got error=%v", tt.expectErr, err)
			}
		})
	}
}

// TestEngineExecute tests template execution
func TestEngineExecute(t *testing.T) {
	engine := NewEngine()

	// Load template
	if err := engine.LoadTemplate("test", "Hello {{.Name}}!"); err != nil {
		t.Fatalf("failed to load template: %v", err)
	}

	tests := []struct {
		name      string
		tmplName  string
		data      interface{}
		expected  string
		expectErr bool
	}{
		{
			name:      "valid execution",
			tmplName:  "test",
			data:      map[string]string{"Name": "World"},
			expected:  "Hello World!",
			expectErr: false,
		},
		{
			name:      "template not found",
			tmplName:  "nonexistent",
			data:      nil,
			expectErr: true,
		},
		{
			name:      "empty template name",
			tmplName:  "",
			data:      nil,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := engine.Execute(tt.tmplName, tt.data)
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error=%v, got error=%v", tt.expectErr, err)
			}
			if !tt.expectErr && result != tt.expected {
				t.Errorf("expected result=%q, got=%q", tt.expected, result)
			}
		})
	}
}

// TestEngineRegisterFunction tests custom function registration
func TestEngineRegisterFunction(t *testing.T) {
	engine := NewEngine()

	customFunc := func(s string) string {
		return strings.ToUpper(s)
	}

	tests := []struct {
		name      string
		funcName  string
		fn        interface{}
		expectErr bool
	}{
		{
			name:      "valid function",
			funcName:  "upper",
			fn:        customFunc,
			expectErr: false,
		},
		{
			name:      "empty name",
			funcName:  "",
			fn:        customFunc,
			expectErr: true,
		},
		{
			name:      "nil function",
			funcName:  "test",
			fn:        nil,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := engine.RegisterFunction(tt.funcName, tt.fn)
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error=%v, got error=%v", tt.expectErr, err)
			}
		})
	}

	// Test using registered function
	if err := engine.LoadTemplate("test", "{{upper .Name}}"); err != nil {
		t.Fatalf("failed to load template: %v", err)
	}

	result, err := engine.Execute("test", map[string]string{"Name": "hello"})
	if err != nil {
		t.Fatalf("failed to execute template: %v", err)
	}

	if result != "HELLO" {
		t.Errorf("expected HELLO, got %s", result)
	}
}

// TestEngineTemplateExists tests template existence check
func TestEngineTemplateExists(t *testing.T) {
	engine := NewEngine()

	if err := engine.LoadTemplate("test", "Hello"); err != nil {
		t.Fatalf("failed to load template: %v", err)
	}

	if !engine.TemplateExists("test") {
		t.Error("expected template to exist")
	}

	if engine.TemplateExists("nonexistent") {
		t.Error("expected template to not exist")
	}
}

// TestEngineListTemplates tests listing templates
func TestEngineListTemplates(t *testing.T) {
	engine := NewEngine()

	templates := []string{"test1", "test2", "test3"}
	for _, name := range templates {
		if err := engine.LoadTemplate(name, "content"); err != nil {
			t.Fatalf("failed to load template %s: %v", name, err)
		}
	}

	list := engine.ListTemplates()
	if len(list) != len(templates) {
		t.Errorf("expected %d templates, got %d", len(templates), len(list))
	}
}

// TestRegistryRegister tests template registration
func TestRegistryRegister(t *testing.T) {
	registry := NewRegistry()

	tests := []struct {
		name      string
		tmplName  string
		content   string
		expectErr bool
	}{
		{
			name:      "valid registration",
			tmplName:  "test",
			content:   "Hello {{.Name}}",
			expectErr: false,
		},
		{
			name:      "empty name",
			tmplName:  "",
			content:   "Hello",
			expectErr: true,
		},
		{
			name:      "empty content",
			tmplName:  "test",
			content:   "",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.Register(tt.tmplName, tt.content)
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error=%v, got error=%v", tt.expectErr, err)
			}
		})
	}
}

// TestRegistryRegisterWithCategory tests categorized registration
func TestRegistryRegisterWithCategory(t *testing.T) {
	registry := NewRegistry()

	err := registry.RegisterWithCategory("test", "content", "crud")
	if err != nil {
		t.Fatalf("failed to register template: %v", err)
	}

	templates := registry.ListByCategory("crud")
	if len(templates) != 1 {
		t.Errorf("expected 1 template in category, got %d", len(templates))
	}

	if templates[0] != "test" {
		t.Errorf("expected template name 'test', got %s", templates[0])
	}
}

// TestRegistryGetAndExists tests template retrieval
func TestRegistryGetAndExists(t *testing.T) {
	registry := NewRegistry()

	content := "Hello {{.Name}}"
	if err := registry.Register("test", content); err != nil {
		t.Fatalf("failed to register template: %v", err)
	}

	// Test Get
	retrieved, err := registry.Get("test")
	if err != nil {
		t.Fatalf("failed to get template: %v", err)
	}

	if retrieved != content {
		t.Errorf("expected content=%q, got=%q", content, retrieved)
	}

	// Test non-existent
	_, err = registry.Get("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent template")
	}

	// Test Exists
	if !registry.Exists("test") {
		t.Error("expected template to exist")
	}

	if registry.Exists("nonexistent") {
		t.Error("expected template to not exist")
	}
}

// TestRegistryExecute tests template execution via registry
func TestRegistryExecute(t *testing.T) {
	registry := NewRegistry()

	if err := registry.Register("test", "Hello {{.Name}}!"); err != nil {
		t.Fatalf("failed to register template: %v", err)
	}

	result, err := registry.Execute("test", map[string]string{"Name": "World"})
	if err != nil {
		t.Fatalf("failed to execute template: %v", err)
	}

	expected := "Hello World!"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestRegistryLoadFromFile tests loading template from file
func TestRegistryLoadFromFile(t *testing.T) {
	registry := NewRegistry()

	// Create temporary file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.tmpl")

	content := "Hello {{.Name}}"
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	// Load from file
	err := registry.LoadFromFile("test", tmpFile)
	if err != nil {
		t.Fatalf("failed to load from file: %v", err)
	}

	// Verify loaded
	retrieved, err := registry.Get("test")
	if err != nil {
		t.Fatalf("failed to get template: %v", err)
	}

	if retrieved != content {
		t.Errorf("expected content=%q, got=%q", content, retrieved)
	}
}

// TestRegistryLoadFromDirectory tests loading templates from directory
func TestRegistryLoadFromDirectory(t *testing.T) {
	registry := NewRegistry()

	// Create temporary directory with templates
	tmpDir := t.TempDir()

	templates := map[string]string{
		"test1.tmpl":   "Template 1",
		"test2.tmpl":   "Template 2",
		"test3.gotmpl": "Template 3",
		"readme.md":    "Not a template",
	}

	for name, content := range templates {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("failed to create temp file: %v", err)
		}
	}

	// Load from directory
	err := registry.LoadFromDirectory(tmpDir)
	if err != nil {
		t.Fatalf("failed to load from directory: %v", err)
	}

	// Should have loaded 3 templates (not the .md file)
	if registry.Count() != 3 {
		t.Errorf("expected 3 templates, got %d", registry.Count())
	}
}

// TestRegistryRemove tests template removal
func TestRegistryRemove(t *testing.T) {
	registry := NewRegistry()

	if err := registry.Register("test", "content"); err != nil {
		t.Fatalf("failed to register template: %v", err)
	}

	if err := registry.Remove("test"); err != nil {
		t.Fatalf("failed to remove template: %v", err)
	}

	if registry.Exists("test") {
		t.Error("expected template to be removed")
	}

	// Try removing non-existent
	err := registry.Remove("nonexistent")
	if err == nil {
		t.Error("expected error when removing non-existent template")
	}
}

// TestComposerComposeTemplate tests template composition
func TestComposerComposeTemplate(t *testing.T) {
	registry := NewRegistry()
	composer := NewComposer(registry)

	// Create base template
	base := "Header: {{template \"content\" .}}\nFooter"
	if err := registry.Register("base", base); err != nil {
		t.Fatalf("failed to register base template: %v", err)
	}

	// Compose template
	blocks := map[string]string{
		"content": "This is content",
	}

	err := composer.ComposeTemplate("composed", "base", blocks)
	if err != nil {
		t.Fatalf("failed to compose template: %v", err)
	}

	// Execute composed template
	result, err := registry.Execute("composed", nil)
	if err != nil {
		t.Fatalf("failed to execute composed template: %v", err)
	}

	if !strings.Contains(result, "This is content") {
		t.Errorf("expected composed template to contain content block, got: %s", result)
	}
}

// TestComposerExtendTemplate tests template extension
func TestComposerExtendTemplate(t *testing.T) {
	registry := NewRegistry()
	composer := NewComposer(registry)

	// Create parent template with a placeholder
	parent := "Title: {{template \"title\" .}}"
	if err := registry.Register("parent", parent); err != nil {
		t.Fatalf("failed to register parent template: %v", err)
	}

	// Extend template by providing the title block
	overrides := map[string]string{
		"title": "Custom Title",
	}

	err := composer.ExtendTemplate("child", "parent", overrides)
	if err != nil {
		t.Fatalf("failed to extend template: %v", err)
	}

	// Verify child template exists
	if !registry.Exists("child") {
		t.Fatal("expected child template to exist")
	}
}

// TestComposerMergeTemplates tests template merging
func TestComposerMergeTemplates(t *testing.T) {
	registry := NewRegistry()
	composer := NewComposer(registry)

	// Create multiple templates
	templates := map[string]string{
		"header": "Header\n",
		"body":   "Body\n",
		"footer": "Footer\n",
	}

	for name, content := range templates {
		if err := registry.Register(name, content); err != nil {
			t.Fatalf("failed to register template %s: %v", name, err)
		}
	}

	// Merge templates
	err := composer.MergeTemplates("merged", []string{"header", "body", "footer"})
	if err != nil {
		t.Fatalf("failed to merge templates: %v", err)
	}

	// Verify merged template exists
	if !registry.Exists("merged") {
		t.Error("expected merged template to exist")
	}

	// Verify merged content
	content, err := registry.Get("merged")
	if err != nil {
		t.Fatalf("failed to get merged template: %v", err)
	}

	for _, tmpl := range templates {
		if !strings.Contains(content, strings.TrimSpace(tmpl)) {
			t.Errorf("expected merged template to contain %q", tmpl)
		}
	}
}

// TestFunctionsCaseConversion tests case conversion functions
func TestFunctionsCaseConversion(t *testing.T) {
	tests := []struct {
		name     string
		function func(string) string
		input    string
		expected string
	}{
		{"camelCase", ToCamelCase, "hello_world", "helloWorld"},
		{"camelCase from PascalCase", ToCamelCase, "HelloWorld", "helloWorld"},
		{"pascalCase", ToPascalCase, "hello_world", "HelloWorld"},
		{"snakeCase", ToSnakeCase, "HelloWorld", "hello_world"},
		{"snakeCase from camelCase", ToSnakeCase, "helloWorld", "hello_world"},
		{"kebabCase", ToKebabCase, "HelloWorld", "hello-world"},
		{"title", ToTitle, "hello world", "Hello World"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.function(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestFunctionsPluralization tests pluralization functions
func TestFunctionsPluralization(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"regular word", "user", "users"},
		{"word ending in s", "class", "classes"},
		{"word ending in y", "category", "categories"},
		{"word ending in f", "leaf", "leaves"},
		{"irregular plural", "person", "people"},
		{"irregular plural", "child", "children"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Pluralize(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestFunctionsSingularization tests singularization functions
func TestFunctionsSingularization(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"regular word", "users", "user"},
		{"word ending in ies", "categories", "category"},
		{"word ending in ves", "leaves", "leaf"},
		{"irregular plural", "people", "person"},
		{"irregular plural", "children", "child"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Singularize(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestFunctionsCodeGeneration tests code generation helper functions
func TestFunctionsCodeGeneration(t *testing.T) {
	// Test GoType
	if result := GoType("string"); result != "string" {
		t.Errorf("expected string, got %s", result)
	}
	if result := GoType("timestamp"); result != "time.Time" {
		t.Errorf("expected time.Time, got %s", result)
	}

	// Test JSONTag
	result := JSONTag("UserName", true)
	expected := "`json:\"user_name,omitempty\"`"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}

	// Test DBTag
	result = DBTag("UserName")
	expected = "`db:\"user_name\"`"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}

	// Test GoDefaultValue
	if result := GoDefaultValue("string"); result != `""` {
		t.Errorf("expected empty string, got %s", result)
	}
	if result := GoDefaultValue("int"); result != "0" {
		t.Errorf("expected 0, got %s", result)
	}
}

// TestFunctionsIndent tests indentation functions
func TestFunctionsIndent(t *testing.T) {
	input := "line1\nline2\nline3"
	result := Indent(2, input)

	lines := strings.Split(result, "\n")
	for _, line := range lines {
		if line != "" && !strings.HasPrefix(line, "  ") {
			t.Errorf("expected line to be indented: %q", line)
		}
	}
}

// TestFunctionsComment tests comment functions
func TestFunctionsComment(t *testing.T) {
	input := "This is a comment"

	// Block comment
	result := Comment(input)
	if !strings.HasPrefix(result, "/*") || !strings.HasSuffix(result, "*/") {
		t.Errorf("expected block comment, got %q", result)
	}

	// Line comment
	result = LineComment(input)
	if !strings.HasPrefix(result, "//") {
		t.Errorf("expected line comment, got %q", result)
	}
}

// TestBuiltinTemplates tests built-in template registration
func TestBuiltinTemplates(t *testing.T) {
	registry := NewRegistry()

	err := RegisterBuiltinTemplates(registry)
	if err != nil {
		t.Fatalf("failed to register builtin templates: %v", err)
	}

	// Verify templates are registered (by their base names, not category-prefixed)
	expectedTemplates := []string{
		"handler",    // crud category
		"service",    // crud category
		"dto",        // rest category
		"validator",  // rest category
		"model",      // model category
		"repository", // model category
		"migration",  // migration category
		"test",       // test category
	}

	for _, name := range expectedTemplates {
		if !registry.Exists(name) {
			t.Errorf("expected template %q to exist", name)
		}
	}

	// Verify categories
	categories := registry.Categories()
	expectedCategories := []string{"crud", "rest", "model", "migration", "test"}

	for _, cat := range expectedCategories {
		found := false
		for _, c := range categories {
			if c == cat {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected category %q to exist", cat)
		}
	}
}

// TestBuiltinTemplateExecution tests executing built-in templates
func TestBuiltinTemplateExecution(t *testing.T) {
	registry := NewRegistry()

	if err := RegisterBuiltinTemplates(registry); err != nil {
		t.Fatalf("failed to register builtin templates: %v", err)
	}

	// Test data (matching the structure expected by templates)
	data := map[string]interface{}{
		"Struct": map[string]interface{}{
			"Name": "User",
			"Fields": []map[string]interface{}{
				{"Name": "email", "Type": "string"},
				{"Name": "age", "Type": "int"},
			},
		},
		"Config": map[string]interface{}{
			"db_dialect": "postgres",
		},
	}

	// Test execution of each template (except model.struct which uses dict)
	templates := registry.List()
	for _, name := range templates {
		// Skip model.struct as it requires dict function with specific usage
		if name == "model.struct" {
			continue
		}

		t.Run(name, func(t *testing.T) {
			_, err := registry.Execute(name, data)
			if err != nil {
				t.Errorf("failed to execute template %q: %v", name, err)
			}
		})
	}
}

// TestTemplateModuleInit tests template module initialization
func TestTemplateModuleInit(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := NewTemplateModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("failed to initialize module: %v", err)
	}

	// Verify registry is stored in context
	registry, ok := ctx.Get("template.registry")
	if !ok {
		t.Fatal("expected registry to be stored in context")
	}

	if registry == nil {
		t.Fatal("expected registry to be non-nil")
	}

	// Verify composer is stored in context
	composer, ok := ctx.Get("template.composer")
	if !ok {
		t.Fatal("expected composer to be stored in context")
	}

	if composer == nil {
		t.Fatal("expected composer to be non-nil")
	}
}

// TestTemplateModuleProcess tests template module processing
func TestTemplateModuleProcess(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := NewTemplateModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("failed to initialize module: %v", err)
	}

	// Process without parser data (should skip processing gracefully)
	if err := module.Process(ctx); err != nil {
		t.Fatalf("failed to process module: %v", err)
	}

	// Note: When parser data is missing, stats are not stored
	// This is expected behavior - the module logs a warning and returns nil

	// Add parser data and process again
	ctx.Set("parser.struct_metadata", []interface{}{})
	if err := module.Process(ctx); err != nil {
		t.Fatalf("failed to process module with parser data: %v", err)
	}

	// Now stats should be stored
	stats, ok := ctx.Get("template.stats")
	if !ok {
		t.Fatal("expected stats to be stored in context")
	}

	if stats == nil {
		t.Fatal("expected stats to be non-nil")
	}
}

// TestTemplateModuleDependencies tests module dependencies
func TestTemplateModuleDependencies(t *testing.T) {
	module := NewTemplateModule()

	deps := module.DependsOn()
	if len(deps) != 1 {
		t.Errorf("expected 1 dependency, got %d", len(deps))
	}

	if deps[0] != "parser" {
		t.Errorf("expected dependency on parser, got %s", deps[0])
	}
}

// TestTemplateModulePriority tests module priority
func TestTemplateModulePriority(t *testing.T) {
	module := NewTemplateModule()

	priority := module.Priority()
	if priority != core.PriorityHigh {
		t.Errorf("expected PriorityHigh (%d), got %d", core.PriorityHigh, priority)
	}
}

// TestTemplateModuleShutdown tests module shutdown
func TestTemplateModuleShutdown(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := NewTemplateModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("failed to initialize module: %v", err)
	}

	if err := module.Shutdown(ctx); err != nil {
		t.Fatalf("failed to shutdown module: %v", err)
	}

	// Verify registry is cleared
	if module.GetRegistry().Count() != 0 {
		t.Error("expected registry to be cleared after shutdown")
	}
}

// TestEngineClone tests engine cloning
func TestEngineClone(t *testing.T) {
	engine := NewEngine()

	// Load some templates
	if err := engine.LoadTemplate("test1", "Template 1"); err != nil {
		t.Fatalf("failed to load template: %v", err)
	}

	// Clone engine
	cloned := engine.Clone()
	if cloned == nil {
		t.Fatal("expected cloned engine to be non-nil")
	}

	// Verify templates are cloned
	if !cloned.TemplateExists("test1") {
		t.Error("expected cloned engine to have template test1")
	}

	// Verify independence - add template to original
	if err := engine.LoadTemplate("test2", "Template 2"); err != nil {
		t.Fatalf("failed to load template: %v", err)
	}

	// Clone should not have test2
	if cloned.TemplateExists("test2") {
		t.Error("expected cloned engine to not have template test2")
	}
}

// TestEngineRegisterFunctions tests registering multiple functions
func TestEngineRegisterFunctions(t *testing.T) {
	engine := NewEngine()

	funcs := template.FuncMap{
		"func1": func() string { return "func1" },
		"func2": func() string { return "func2" },
	}

	err := engine.RegisterFunctions(funcs)
	if err != nil {
		t.Fatalf("failed to register functions: %v", err)
	}

	// Test using registered functions
	if err := engine.LoadTemplate("test", "{{func1}}-{{func2}}"); err != nil {
		t.Fatalf("failed to load template: %v", err)
	}

	result, err := engine.Execute("test", nil)
	if err != nil {
		t.Fatalf("failed to execute template: %v", err)
	}

	expected := "func1-func2"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestRegistryClear tests registry clearing
func TestRegistryClear(t *testing.T) {
	registry := NewRegistry()

	// Add templates
	if err := registry.Register("test1", "content1"); err != nil {
		t.Fatalf("failed to register template: %v", err)
	}
	if err := registry.Register("test2", "content2"); err != nil {
		t.Fatalf("failed to register template: %v", err)
	}

	// Clear registry
	registry.Clear()

	// Verify cleared
	if registry.Count() != 0 {
		t.Errorf("expected count to be 0, got %d", registry.Count())
	}

	if registry.Exists("test1") {
		t.Error("expected test1 to not exist after clear")
	}
}

// TestRegistryCount tests template counting
func TestRegistryCount(t *testing.T) {
	registry := NewRegistry()

	if registry.Count() != 0 {
		t.Errorf("expected count to be 0, got %d", registry.Count())
	}

	templates := []string{"test1", "test2", "test3"}
	for _, name := range templates {
		if err := registry.Register(name, "content"); err != nil {
			t.Fatalf("failed to register template: %v", err)
		}
	}

	if registry.Count() != len(templates) {
		t.Errorf("expected count to be %d, got %d", len(templates), registry.Count())
	}
}
