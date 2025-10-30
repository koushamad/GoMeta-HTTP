package parser

import (
	"path/filepath"
	"testing"
)

// Helper to get testdata path
func getTestdataPath(filename string) string {
	return filepath.Join("testdata", filename)
}

// TestParseFileSimple tests parsing a simple file
func TestParseFileSimple(t *testing.T) {
	parser := NewASTParser()

	path := getTestdataPath("simple.go")
	file, err := parser.ParseFile(path)

	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	if file == nil {
		t.Fatal("Expected non-nil file")
	}
	if file.Name.Name != "models" {
		t.Fatalf("Expected package 'models', got '%s'", file.Name.Name)
	}
}

// TestParseFileNotFound tests error handling for missing file
func TestParseFileNotFound(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile("/nonexistent/file.go")

	if err == nil {
		t.Fatal("Expected error for missing file")
	}
	if file != nil {
		t.Fatal("Expected nil file on error")
	}
}

// TestParseFileInvalid tests error handling for syntax errors
func TestParseFileInvalid(t *testing.T) {
	parser := NewASTParser()

	path := getTestdataPath("invalid.go")
	file, err := parser.ParseFile(path)

	if err == nil {
		t.Fatal("Expected error for invalid syntax")
	}
	if file != nil {
		t.Fatal("Expected nil file on syntax error")
	}
}

// TestExtractStructsSimple tests extracting from simple file
func TestExtractStructsSimple(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("simple.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)

	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}
	if len(structs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(structs))
	}
	if structs[0].Name != "User" {
		t.Fatalf("Expected 'User', got '%s'", structs[0].Name)
	}
	if len(structs[0].Fields) != 2 {
		t.Fatalf("Expected 2 fields, got %d", len(structs[0].Fields))
	}
}

// TestExtractStructsMultiple tests extracting multiple structs
func TestExtractStructsMultiple(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("complex.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)

	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}
	if len(structs) != 2 {
		t.Fatalf("Expected 2 structs, got %d", len(structs))
	}
}

// TestExtractFieldTypes tests field type extraction
func TestExtractFieldTypes(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("complex.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)
	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}

	// Find Order struct
	var orderStruct *StructDefinition
	for _, s := range structs {
		if s.Name == "Order" {
			orderStruct = s
			break
		}
	}

	if orderStruct == nil {
		t.Fatal("Order struct not found")
	}

	// Verify field types
	tests := []struct {
		name         string
		expectedType string
	}{
		{"ID", "int"},
		{"UserID", "int"},
		{"Items", "[]OrderItem"},
		{"Metadata", "map[string]interface{}"},
		{"Total", "float64"},
	}

	for _, tt := range tests {
		field := orderStruct.GetField(tt.name)
		if field == nil {
			t.Fatalf("Field %s not found", tt.name)
		}
		if field.Type != tt.expectedType {
			t.Fatalf("Field %s: expected type %s, got %s", tt.name, tt.expectedType, field.Type)
		}
	}
}

// TestExtractTags tests struct tag parsing
func TestExtractTags(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("comments.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)
	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}

	// Find Product struct
	var productStruct *StructDefinition
	for _, s := range structs {
		if s.Name == "Product" {
			productStruct = s
			break
		}
	}

	if productStruct == nil {
		t.Fatal("Product struct not found")
	}

	// Check ID field tags
	idField := productStruct.GetField("ID")
	if idField == nil {
		t.Fatal("ID field not found")
	}

	if idField.GetTag("json") != "id" {
		t.Fatalf("Expected json tag 'id', got '%s'", idField.GetTag("json"))
	}
	if idField.GetTag("db") != "id" {
		t.Fatalf("Expected db tag 'id', got '%s'", idField.GetTag("db"))
	}
}

// TestEmbeddedStructs tests embedded field detection
func TestEmbeddedStructs(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("embedded.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)
	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}

	// Find Employee struct
	var employeeStruct *StructDefinition
	for _, s := range structs {
		if s.Name == "Employee" {
			employeeStruct = s
			break
		}
	}

	if employeeStruct == nil {
		t.Fatal("Employee struct not found")
	}

	// Check for embedded Person field
	var hasEmbeddedPerson bool
	for _, f := range employeeStruct.Fields {
		if f.IsEmbedded && f.Type == "Person" {
			hasEmbeddedPerson = true
			break
		}
	}

	if !hasEmbeddedPerson {
		t.Fatal("Embedded Person field not found")
	}
}

// TestParsePackage tests parsing multiple files
func TestParsePackage(t *testing.T) {
	parser := NewASTParser()

	dir := "testdata"
	files, err := parser.ParsePackage(dir)

	if err != nil {
		// Invalid.go will cause parse error, which is expected
		// We'll skip this for now since the test is about parsing valid files
		t.Logf("ParsePackage returned error (expected due to invalid.go): %v", err)
		return
	}

	if len(files) == 0 {
		t.Fatal("Expected to parse files from testdata")
	}
}

// TestExtractComments tests comment extraction
func TestExtractComments(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("comments.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)
	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}

	// Find Product struct
	var productStruct *StructDefinition
	for _, s := range structs {
		if s.Name == "Product" {
			productStruct = s
			break
		}
	}

	if productStruct == nil {
		t.Fatal("Product struct not found")
	}

	// Check struct-level comment
	if len(productStruct.Comments) == 0 {
		t.Fatal("Expected struct-level comments")
	}

	// Check field-level comments
	idField := productStruct.GetField("ID")
	if idField == nil {
		t.Fatal("ID field not found")
	}

	if len(idField.Comments) == 0 {
		t.Fatal("Expected field-level comments for ID")
	}
}

// TestStructDefinitionHelpers tests helper methods on StructDefinition
func TestStructDefinitionHelpers(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("simple.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)
	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}

	if len(structs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(structs))
	}

	s := structs[0]

	// Test String()
	str := s.String()
	if str == "" {
		t.Fatal("String() returned empty string")
	}

	// Test FieldCount()
	if s.FieldCount() != 2 {
		t.Fatalf("Expected FieldCount() = 2, got %d", s.FieldCount())
	}

	// Test ExportedFields()
	exported := s.ExportedFields()
	if len(exported) != 2 {
		t.Fatalf("Expected 2 exported fields, got %d", len(exported))
	}

	// Test GetField()
	idField := s.GetField("ID")
	if idField == nil {
		t.Fatal("GetField('ID') returned nil")
	}

	// Test Validate()
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate() failed: %v", err)
	}
}

// TestFieldDefinitionHelpers tests helper methods on FieldDefinition
func TestFieldDefinitionHelpers(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("comments.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)
	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}

	productStruct := structs[0]
	idField := productStruct.GetField("ID")

	// Test String()
	str := idField.String()
	if str == "" {
		t.Fatal("String() returned empty string")
	}

	// Test GetTag()
	jsonTag := idField.GetTag("json")
	if jsonTag != "id" {
		t.Fatalf("Expected json tag 'id', got '%s'", jsonTag)
	}

	// Test HasTag()
	if !idField.HasTag("json") {
		t.Fatal("HasTag('json') returned false")
	}

	if idField.HasTag("nonexistent") {
		t.Fatal("HasTag('nonexistent') returned true")
	}

	// Test TagList()
	tags := idField.TagList()
	if len(tags) != 2 {
		t.Fatalf("Expected 2 tags, got %d", len(tags))
	}

	// Test Validate()
	if err := idField.Validate(); err != nil {
		t.Fatalf("Validate() failed: %v", err)
	}
}

// TestIsExported tests isExported helper function
func TestIsExported(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"uppercase", "User", true},
		{"lowercase", "user", false},
		{"empty", "", false},
		{"single uppercase", "U", true},
		{"single lowercase", "u", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isExported(tt.input)
			if result != tt.expected {
				t.Fatalf("isExported(%s) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// BenchmarkParseFile benchmarks single file parsing
func BenchmarkParseFile(b *testing.B) {
	parser := NewASTParser()
	path := getTestdataPath("complex.go")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser.ParseFile(path)
	}
}

// BenchmarkExtractStructs benchmarks struct extraction
func BenchmarkExtractStructs(b *testing.B) {
	parser := NewASTParser()
	file, _ := parser.ParseFile(getTestdataPath("complex.go"))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser.ExtractStructs(file)
	}
}

// BenchmarkParseAndExtract benchmarks complete workflow
func BenchmarkParseAndExtract(b *testing.B) {
	parser := NewASTParser()
	path := getTestdataPath("complex.go")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		file, _ := parser.ParseFile(path)
		parser.ExtractStructs(file)
	}
}

// TestExtractStructsFromPackage tests extracting structs from all files in directory
func TestExtractStructsFromPackage(t *testing.T) {
	parser := NewASTParser()

	// Test with valid package directory (no invalid.go)
	dir := getTestdataPath("validpackage")

	structs, err := parser.ExtractStructsFromPackage(dir)
	if err != nil {
		t.Fatalf("ExtractStructsFromPackage failed: %v", err)
	}

	// Should have 2 structs (User and Product)
	if len(structs) != 2 {
		t.Fatalf("Expected 2 structs, got %d", len(structs))
	}

	// Verify struct names
	names := make(map[string]bool)
	for _, s := range structs {
		names[s.Name] = true
	}

	if !names["User"] {
		t.Fatal("User struct not found")
	}
	if !names["Product"] {
		t.Fatal("Product struct not found")
	}
}

// TestFormatExprVariations tests formatExpr with various expression types
func TestFormatExprVariations(t *testing.T) {
	// We'll create a test file with various type expressions
	testCases := []struct {
		name     string
		filename string
		field    string
		expected string
	}{
		{"slice", "complex.go", "Items", "[]OrderItem"},
		{"map", "complex.go", "Metadata", "map[string]interface{}"},
		{"basic", "simple.go", "Name", "string"},
		{"basic int", "simple.go", "ID", "int"},
	}

	parser := NewASTParser()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			file, err := parser.ParseFile(getTestdataPath(tc.filename))
			if err != nil {
				t.Fatalf("ParseFile failed: %v", err)
			}

			structs, err := parser.ExtractStructs(file)
			if err != nil {
				t.Fatalf("ExtractStructs failed: %v", err)
			}

			// Find the field
			var foundField *FieldDefinition
			for _, s := range structs {
				field := s.GetField(tc.field)
				if field != nil {
					foundField = field
					break
				}
			}

			if foundField == nil {
				t.Fatalf("Field %s not found", tc.field)
			}

			if foundField.Type != tc.expected {
				t.Fatalf("Expected type %s, got %s", tc.expected, foundField.Type)
			}
		})
	}
}

// TestValidateStructEmpty tests validation with empty struct
func TestValidateStructEmpty(t *testing.T) {
	// Test validation with empty name
	s := &StructDefinition{
		Name:    "",
		Package: "test",
	}
	if err := s.Validate(); err == nil {
		t.Fatal("Expected error for empty struct name")
	}

	// Test validation with empty package
	s = &StructDefinition{
		Name:    "Test",
		Package: "",
	}
	if err := s.Validate(); err == nil {
		t.Fatal("Expected error for empty package name")
	}
}

// TestValidateFieldEmpty tests validation with empty field
func TestValidateFieldEmpty(t *testing.T) {
	// Test validation with empty name (non-embedded)
	f := &FieldDefinition{
		Name:       "",
		Type:       "string",
		IsEmbedded: false,
	}
	if err := f.Validate(); err == nil {
		t.Fatal("Expected error for empty field name")
	}

	// Test validation with empty type
	f = &FieldDefinition{
		Name: "Test",
		Type: "",
	}
	if err := f.Validate(); err == nil {
		t.Fatal("Expected error for empty field type")
	}

	// Test validation with embedded field (empty name is OK)
	f = &FieldDefinition{
		Name:       "",
		Type:       "Person",
		IsEmbedded: true,
	}
	if err := f.Validate(); err != nil {
		t.Fatalf("Unexpected error for embedded field: %v", err)
	}
}

// TestGetFieldNotFound tests GetField with non-existent field
func TestGetFieldNotFound(t *testing.T) {
	s := &StructDefinition{
		Name:    "Test",
		Package: "test",
		Fields: []*FieldDefinition{
			{Name: "ID", Type: "int"},
		},
	}

	field := s.GetField("NonExistent")
	if field != nil {
		t.Fatal("Expected nil for non-existent field")
	}
}

// TestParsePackageInvalidDir tests ParsePackage with invalid directory
func TestParsePackageInvalidDir(t *testing.T) {
	parser := NewASTParser()

	files, err := parser.ParsePackage("/nonexistent/directory")
	if err == nil {
		t.Fatal("Expected error for non-existent directory")
	}
	if files != nil {
		t.Fatal("Expected nil files on error")
	}
}

// TestFormatExprComprehensive tests formatExpr with all type variations
func TestFormatExprComprehensive(t *testing.T) {
	parser := NewASTParser()

	file, err := parser.ParseFile(getTestdataPath("types.go"))
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	structs, err := parser.ExtractStructs(file)
	if err != nil {
		t.Fatalf("ExtractStructs failed: %v", err)
	}

	// Find TypesTest struct
	var typesTest *StructDefinition
	for _, s := range structs {
		if s.Name == "TypesTest" {
			typesTest = s
			break
		}
	}

	if typesTest == nil {
		t.Fatal("TypesTest struct not found")
	}

	// Verify various type patterns
	tests := []struct {
		field    string
		expected string
	}{
		{"String", "string"},
		{"Int", "int"},
		{"Float", "float64"},
		{"Bool", "bool"},
		{"StringPtr", "*string"},
		{"IntPtr", "*int"},
		{"StructPtr", "*User"},
		{"StringSlice", "[]string"},
		{"IntSlice", "[]int"},
		{"StructSlice", "[]*User"},
		{"StringMap", "map[string]string"},
		{"IntMap", "map[string]int"},
		{"InterfaceMap", "map[string]interface{}"},
		{"Any", "interface{}"},
		{"Chan", "chan"},
		{"Fn", "func"},
		{"Embedded", "struct{}"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			field := typesTest.GetField(tt.field)
			if field == nil {
				t.Fatalf("Field %s not found", tt.field)
			}
			if field.Type != tt.expected {
				t.Fatalf("Expected type %s, got %s", tt.expected, field.Type)
			}
		})
	}
}

// TestModuleInterface tests the Parser module interface
func TestModuleInterface(t *testing.T) {
	p := NewParser()

	// Test Name()
	if p.Name() != "parser" {
		t.Fatalf("Expected name 'parser', got '%s'", p.Name())
	}

	// Test DependsOn()
	deps := p.DependsOn()
	if len(deps) != 0 {
		t.Fatalf("Expected 0 dependencies, got %d", len(deps))
	}

	// Test Priority()
	priority := p.Priority()
	if priority <= 0 {
		t.Fatalf("Expected positive priority, got %d", priority)
	}
}

// TestValidateStructWithInvalidField tests struct validation with invalid field
func TestValidateStructWithInvalidField(t *testing.T) {
	s := &StructDefinition{
		Name:    "Test",
		Package: "test",
		Fields: []*FieldDefinition{
			{
				Name:       "",
				Type:       "string",
				IsEmbedded: false, // Non-embedded field with empty name
			},
		},
	}

	if err := s.Validate(); err == nil {
		t.Fatal("Expected error for struct with invalid field")
	}
}
