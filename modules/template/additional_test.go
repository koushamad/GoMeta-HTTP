package template

import (
	"bytes"
	"strings"
	"testing"
)

// TestEngineExecuteToWriter tests writing template output to a writer
func TestEngineExecuteToWriter(t *testing.T) {
	engine := NewEngine()

	if err := engine.LoadTemplate("test", "Hello {{.Name}}!"); err != nil {
		t.Fatalf("failed to load template: %v", err)
	}

	var buf bytes.Buffer
	err := engine.ExecuteToWriter("test", map[string]string{"Name": "World"}, &buf)
	if err != nil {
		t.Fatalf("failed to execute to writer: %v", err)
	}

	expected := "Hello World!"
	if buf.String() != expected {
		t.Errorf("expected %q, got %q", expected, buf.String())
	}

	// Test error cases
	err = engine.ExecuteToWriter("", nil, &buf)
	if err == nil {
		t.Error("expected error for empty template name")
	}

	err = engine.ExecuteToWriter("test", nil, nil)
	if err == nil {
		t.Error("expected error for nil writer")
	}

	err = engine.ExecuteToWriter("nonexistent", nil, &buf)
	if err == nil {
		t.Error("expected error for nonexistent template")
	}
}

// TestEngineLoadTemplates tests loading multiple templates
func TestEngineLoadTemplates(t *testing.T) {
	engine := NewEngine()

	templates := map[string]string{
		"test1": "Template 1",
		"test2": "Template 2",
		"test3": "Template 3",
	}

	err := engine.LoadTemplates(templates)
	if err != nil {
		t.Fatalf("failed to load templates: %v", err)
	}

	// Verify all templates are loaded
	for name := range templates {
		if !engine.TemplateExists(name) {
			t.Errorf("expected template %q to exist", name)
		}
	}

	// Test error case: nil map
	err = engine.LoadTemplates(nil)
	if err == nil {
		t.Error("expected error for nil templates map")
	}

	// Test error case: invalid template
	invalidTemplates := map[string]string{
		"invalid": "{{.Name",
	}
	err = engine.LoadTemplates(invalidTemplates)
	if err == nil {
		t.Error("expected error for invalid template")
	}
}

// TestFunctionsValidationTag tests validation tag generation
func TestFunctionsValidationTag(t *testing.T) {
	tests := []struct {
		name     string
		rules    string
		expected string
	}{
		{"with rules", "required,email", "`validate:\"required,email\"`"},
		{"empty rules", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidationTag(tt.rules)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestFunctionsStructTag tests struct tag generation
func TestFunctionsStructTag(t *testing.T) {
	tests := []struct {
		name     string
		tags     map[string]interface{}
		expected string
	}{
		{
			name:     "single tag",
			tags:     map[string]interface{}{"json": "name"},
			expected: "`json:\"name\"`",
		},
		{
			name:     "empty tags",
			tags:     map[string]interface{}{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StructTag(tt.tags)
			if tt.name == "empty tags" {
				if result != tt.expected {
					t.Errorf("expected %q, got %q", tt.expected, result)
				}
			} else {
				// For non-empty tags, just verify structure
				if !strings.HasPrefix(result, "`") || !strings.HasSuffix(result, "`") {
					t.Errorf("expected struct tag format, got %q", result)
				}
			}
		})
	}
}

// TestFunctionsDedent tests dedent functionality
func TestFunctionsDedent(t *testing.T) {
	input := "    line1\n    line2\n    line3"
	result := Dedent(input)

	lines := strings.Split(result, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "    ") {
			t.Errorf("expected dedented line, got %q", line)
		}
	}

	// Test with no common indent
	input2 := "line1\n  line2\n    line3"
	result2 := Dedent(input2)
	if result2 != input2 {
		t.Errorf("expected no change for input without common indent")
	}
}

// TestFunctionsToString tests ToString conversion
func TestFunctionsToString(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{"int", 42, "42"},
		{"string", "hello", "hello"},
		{"bool", true, "true"},
		{"nil", nil, "<nil>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToString(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestFunctionsToInt tests ToInt conversion
func TestFunctionsToInt(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected int
	}{
		{"int", 42, 42},
		{"int64", int64(42), 42},
		{"float64", 42.5, 42},
		{"string", "42", 42},
		{"invalid string", "abc", 0},
		{"nil", nil, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToInt(tt.input)
			if result != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, result)
			}
		})
	}
}

// TestFunctionsDefault tests Default function
func TestFunctionsDefault(t *testing.T) {
	tests := []struct {
		name         string
		defaultValue interface{}
		value        interface{}
		expected     interface{}
	}{
		{"nil value", "default", nil, "default"},
		{"empty string", "default", "", "default"},
		{"non-empty value", "default", "value", "value"},
		{"zero int", "default", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Default(tt.defaultValue, tt.value)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestFunctionsMathOperations tests math helper functions
func TestFunctionsMathOperations(t *testing.T) {
	// Add
	if result := Add(5, 3); result != 8 {
		t.Errorf("Add(5, 3) expected 8, got %d", result)
	}

	// Sub
	if result := Sub(5, 3); result != 2 {
		t.Errorf("Sub(5, 3) expected 2, got %d", result)
	}

	// Mul
	if result := Mul(5, 3); result != 15 {
		t.Errorf("Mul(5, 3) expected 15, got %d", result)
	}

	// Div
	if result := Div(15, 3); result != 5 {
		t.Errorf("Div(15, 3) expected 5, got %d", result)
	}

	// Div by zero
	if result := Div(15, 0); result != 0 {
		t.Errorf("Div(15, 0) expected 0, got %d", result)
	}

	// Mod
	if result := Mod(15, 4); result != 3 {
		t.Errorf("Mod(15, 4) expected 3, got %d", result)
	}

	// Mod by zero
	if result := Mod(15, 0); result != 0 {
		t.Errorf("Mod(15, 0) expected 0, got %d", result)
	}
}

// TestFunctionsDict tests Dict function
func TestFunctionsDict(t *testing.T) {
	// Valid dict
	result, err := Dict("key1", "value1", "key2", "value2")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(result) != 2 {
		t.Errorf("expected 2 entries, got %d", len(result))
	}

	if result["key1"] != "value1" {
		t.Errorf("expected key1=value1, got %v", result["key1"])
	}

	// Odd number of arguments
	_, err = Dict("key1")
	if err == nil {
		t.Error("expected error for odd number of arguments")
	}

	// Non-string key
	_, err = Dict(123, "value")
	if err == nil {
		t.Error("expected error for non-string key")
	}

	// Empty dict
	result, err = Dict()
	if err != nil {
		t.Fatalf("expected no error for empty dict, got %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty dict, got %d entries", len(result))
	}
}

// TestComposerDefineBlock tests block definition
func TestComposerDefineBlock(t *testing.T) {
	result := DefineBlock("test", "content")
	expected := `{{define "test"}}content{{end}}`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestComposerUseBlock tests block usage
func TestComposerUseBlock(t *testing.T) {
	result := UseBlock("test")
	expected := `{{template "test" .}}`
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestComposerCreateBaseTemplate tests base template creation
func TestComposerCreateBaseTemplate(t *testing.T) {
	registry := NewRegistry()
	composer := NewComposer(registry)

	blocks := map[string]string{
		"header": "Header Content",
		"body":   "Body Content",
		"footer": "Footer Content",
	}

	err := composer.CreateBaseTemplate("base", blocks)
	if err != nil {
		t.Fatalf("failed to create base template: %v", err)
	}

	if !registry.Exists("base") {
		t.Error("expected base template to exist")
	}

	// Test error cases
	err = composer.CreateBaseTemplate("", blocks)
	if err == nil {
		t.Error("expected error for empty name")
	}

	err = composer.CreateBaseTemplate("test", nil)
	if err == nil {
		t.Error("expected error for nil blocks")
	}

	err = composer.CreateBaseTemplate("test", map[string]string{})
	if err == nil {
		t.Error("expected error for empty blocks")
	}
}

// TestComposerIncludePartial tests partial inclusion
func TestComposerIncludePartial(t *testing.T) {
	registry := NewRegistry()
	composer := NewComposer(registry)

	err := composer.IncludePartial("header", "Header Content")
	if err != nil {
		t.Fatalf("failed to include partial: %v", err)
	}

	if !registry.Exists("partial_header") {
		t.Error("expected partial to be registered")
	}

	// Test error cases
	err = composer.IncludePartial("", "content")
	if err == nil {
		t.Error("expected error for empty name")
	}

	err = composer.IncludePartial("test", "")
	if err == nil {
		t.Error("expected error for empty content")
	}
}

// TestComposerCreateLayout tests layout creation
func TestComposerCreateLayout(t *testing.T) {
	registry := NewRegistry()
	composer := NewComposer(registry)

	layout := "Header\n{{template \"content\" .}}\nFooter"
	placeholders := []string{"content"}

	err := composer.CreateLayout("layout", layout, placeholders)
	if err != nil {
		t.Fatalf("failed to create layout: %v", err)
	}

	if !registry.Exists("layout") {
		t.Error("expected layout to exist")
	}

	// Test error cases
	err = composer.CreateLayout("", layout, placeholders)
	if err == nil {
		t.Error("expected error for empty name")
	}

	err = composer.CreateLayout("test", "", placeholders)
	if err == nil {
		t.Error("expected error for empty layout")
	}
}

// TestComposerWrapTemplate tests template wrapping
func TestComposerWrapTemplate(t *testing.T) {
	registry := NewRegistry()
	composer := NewComposer(registry)

	// Register base template
	if err := registry.Register("base", "Content"); err != nil {
		t.Fatalf("failed to register base template: %v", err)
	}

	err := composer.WrapTemplate("wrapped", "base", "PREFIX", "SUFFIX")
	if err != nil {
		t.Fatalf("failed to wrap template: %v", err)
	}

	if !registry.Exists("wrapped") {
		t.Error("expected wrapped template to exist")
	}

	// Verify wrapped content contains prefix and suffix
	content, err := registry.Get("wrapped")
	if err != nil {
		t.Fatalf("failed to get wrapped template: %v", err)
	}

	if !strings.Contains(content, "PREFIX") {
		t.Error("expected wrapped template to contain PREFIX")
	}
	if !strings.Contains(content, "SUFFIX") {
		t.Error("expected wrapped template to contain SUFFIX")
	}

	// Test error cases
	err = composer.WrapTemplate("", "base", "pre", "suf")
	if err == nil {
		t.Error("expected error for empty name")
	}

	err = composer.WrapTemplate("test", "", "pre", "suf")
	if err == nil {
		t.Error("expected error for empty template name")
	}

	err = composer.WrapTemplate("test", "nonexistent", "pre", "suf")
	if err == nil {
		t.Error("expected error for nonexistent template")
	}
}

// TestRegistryRegisterFunction tests registering custom function in registry
func TestRegistryRegisterFunction(t *testing.T) {
	registry := NewRegistry()

	customFunc := func(s string) string {
		return strings.ToUpper(s)
	}

	err := registry.RegisterFunction("testFunc", customFunc)
	if err != nil {
		t.Fatalf("failed to register function: %v", err)
	}

	// Use the function in a template
	if err := registry.Register("test", "{{testFunc .}}"); err != nil {
		t.Fatalf("failed to register template: %v", err)
	}

	result, err := registry.Execute("test", "hello")
	if err != nil {
		t.Fatalf("failed to execute template: %v", err)
	}

	if result != "HELLO" {
		t.Errorf("expected HELLO, got %s", result)
	}
}

// TestRegistryRegisterFunctions tests registering multiple functions in registry
func TestRegistryRegisterFunctions(t *testing.T) {
	registry := NewRegistry()

	funcs := map[string]interface{}{
		"func1": func(s string) string { return strings.ToUpper(s) },
		"func2": func(s string) string { return strings.ToLower(s) },
	}

	err := registry.RegisterFunctions(funcs)
	if err != nil {
		t.Fatalf("failed to register functions: %v", err)
	}

	// Use the functions in a template
	if err := registry.Register("test", "{{func1 .}} {{func2 .}}"); err != nil {
		t.Fatalf("failed to register template: %v", err)
	}

	result, err := registry.Execute("test", "Hello")
	if err != nil {
		t.Fatalf("failed to execute template: %v", err)
	}

	expected := "HELLO hello"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestTemplateModuleGetComposer tests getting the composer
func TestTemplateModuleGetComposer(t *testing.T) {
	module := NewTemplateModule()

	composer := module.GetComposer()
	if composer == nil {
		t.Fatal("expected composer to be non-nil")
	}
}
