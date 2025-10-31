package parser

import (
	"go/types"
	"testing"
)

func TestNewTypeResolver(t *testing.T) {
	tr := NewTypeResolver()

	if tr == nil {
		t.Fatal("expected type resolver, got nil")
	}

	if tr.fset == nil {
		t.Error("expected file set, got nil")
	}

	if tr.packages == nil {
		t.Error("expected packages map, got nil")
	}

	if tr.info == nil {
		t.Error("expected type info, got nil")
	}
}

func TestResolveType_BasicTypes(t *testing.T) {
	tr := NewTypeResolver()

	tests := []struct {
		name        string
		typeStr     string
		expectError bool
		checkBasic  bool
	}{
		{
			name:        "int",
			typeStr:     "int",
			expectError: false,
			checkBasic:  true,
		},
		{
			name:        "string",
			typeStr:     "string",
			expectError: false,
			checkBasic:  true,
		},
		{
			name:        "bool",
			typeStr:     "bool",
			expectError: false,
			checkBasic:  true,
		},
		{
			name:        "float64",
			typeStr:     "float64",
			expectError: false,
			checkBasic:  true,
		},
		{
			name:        "time.Time",
			typeStr:     "time.Time",
			expectError: false,
			checkBasic:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolved, err := tr.ResolveType(tt.typeStr, "")

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}

			if !tt.expectError {
				if resolved == nil {
					t.Fatal("expected resolved type, got nil")
				}

				if tt.checkBasic && !resolved.IsBasic {
					t.Error("expected basic type")
				}

				if resolved.Name != tt.typeStr {
					t.Errorf("got name %s, want %s", resolved.Name, tt.typeStr)
				}
			}
		})
	}
}

func TestResolveType_PointerTypes(t *testing.T) {
	tr := NewTypeResolver()

	tests := []struct {
		name        string
		typeStr     string
		expectError bool
	}{
		{
			name:        "pointer to int",
			typeStr:     "*int",
			expectError: false,
		},
		{
			name:        "pointer to string",
			typeStr:     "*string",
			expectError: false,
		},
		{
			name:        "pointer to custom type",
			typeStr:     "*User",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolved, err := tr.ResolveType(tt.typeStr, "models")

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}

			if !tt.expectError {
				if resolved == nil {
					t.Fatal("expected resolved type, got nil")
				}

				if !resolved.IsPointer {
					t.Error("expected pointer type")
				}

				if resolved.ElementType == nil {
					t.Error("expected element type to be set")
				}
			}
		})
	}
}

func TestResolveType_SliceTypes(t *testing.T) {
	tr := NewTypeResolver()

	tests := []struct {
		name        string
		typeStr     string
		expectError bool
	}{
		{
			name:        "slice of int",
			typeStr:     "[]int",
			expectError: false,
		},
		{
			name:        "slice of string",
			typeStr:     "[]string",
			expectError: false,
		},
		{
			name:        "slice of pointers",
			typeStr:     "[]*User",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolved, err := tr.ResolveType(tt.typeStr, "models")

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}

			if !tt.expectError {
				if resolved == nil {
					t.Fatal("expected resolved type, got nil")
				}

				if !resolved.IsSlice {
					t.Error("expected slice type")
				}

				if resolved.ElementType == nil {
					t.Error("expected element type to be set")
				}
			}
		})
	}
}

func TestResolveType_MapTypes(t *testing.T) {
	tr := NewTypeResolver()

	tests := []struct {
		name        string
		typeStr     string
		expectError bool
	}{
		{
			name:        "map[string]int",
			typeStr:     "map[string]int",
			expectError: false,
		},
		{
			name:        "map[int]string",
			typeStr:     "map[int]string",
			expectError: false,
		},
		{
			name:        "map[string]*User",
			typeStr:     "map[string]*User",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolved, err := tr.ResolveType(tt.typeStr, "models")

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}

			if !tt.expectError {
				if resolved == nil {
					t.Fatal("expected resolved type, got nil")
				}

				if !resolved.IsMap {
					t.Error("expected map type")
				}

				if resolved.KeyType == nil {
					t.Error("expected key type to be set")
				}

				if resolved.ValueType == nil {
					t.Error("expected value type to be set")
				}
			}
		})
	}
}

func TestResolveType_EmptyType(t *testing.T) {
	tr := NewTypeResolver()

	_, err := tr.ResolveType("", "")
	if err == nil {
		t.Error("expected error for empty type")
	}
}

func TestResolveType_CustomTypes(t *testing.T) {
	tr := NewTypeResolver()

	tests := []struct {
		name        string
		typeStr     string
		pkgPath     string
		expectError bool
	}{
		{
			name:        "simple custom type",
			typeStr:     "User",
			pkgPath:     "models",
			expectError: false,
		},
		{
			name:        "qualified custom type",
			typeStr:     "models.User",
			pkgPath:     "main",
			expectError: false,
		},
		{
			name:        "custom type no package",
			typeStr:     "User",
			pkgPath:     "",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolved, err := tr.ResolveType(tt.typeStr, tt.pkgPath)

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}

			if !tt.expectError && resolved == nil {
				t.Fatal("expected resolved type, got nil")
			}
		})
	}
}

func TestResolvedType_String(t *testing.T) {
	tests := []struct {
		name     string
		rt       *ResolvedType
		expected string
	}{
		{
			name: "basic type",
			rt: &ResolvedType{
				Name:          "int",
				QualifiedName: "int",
			},
			expected: "int",
		},
		{
			name: "pointer type",
			rt: &ResolvedType{
				Name:          "User",
				QualifiedName: "models.User",
				IsPointer:     true,
			},
			expected: "*User",
		},
		{
			name: "slice type",
			rt: &ResolvedType{
				Name:          "string",
				QualifiedName: "string",
				IsSlice:       true,
			},
			expected: "[]string",
		},
		{
			name: "map type",
			rt: &ResolvedType{
				Name:  "map[string]int",
				IsMap: true,
			},
			expected: "map[...]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.rt.String()
			if result != tt.expected {
				t.Errorf("got %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestResolvedType_Validate(t *testing.T) {
	tests := []struct {
		name        string
		rt          *ResolvedType
		expectError bool
	}{
		{
			name: "valid type",
			rt: &ResolvedType{
				Name:          "User",
				QualifiedName: "models.User",
			},
			expectError: false,
		},
		{
			name: "empty name",
			rt: &ResolvedType{
				Name: "",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rt.Validate()

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestResolvedType_IsExported(t *testing.T) {
	tests := []struct {
		name     string
		rt       *ResolvedType
		expected bool
	}{
		{
			name: "exported type",
			rt: &ResolvedType{
				Name: "User",
			},
			expected: true,
		},
		{
			name: "unexported type",
			rt: &ResolvedType{
				Name: "user",
			},
			expected: false,
		},
		{
			name: "empty name",
			rt: &ResolvedType{
				Name: "",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.rt.IsExported()
			if result != tt.expected {
				t.Errorf("got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestResolveImport(t *testing.T) {
	tr := NewTypeResolver()

	// Test with standard library package
	pkg, err := tr.ResolveImport("fmt")
	if err != nil {
		t.Fatalf("failed to import fmt: %v", err)
	}

	if pkg == nil {
		t.Fatal("expected package, got nil")
	}

	if pkg.Name() != "fmt" {
		t.Errorf("got package name %s, want fmt", pkg.Name())
	}

	// Verify caching - packages map should contain the imported package
	if _, ok := tr.packages["fmt"]; !ok {
		t.Error("expected package to be cached")
	}
}

func TestFindTypeInPackage(t *testing.T) {
	tr := NewTypeResolver()

	// Import a standard library package
	pkg, err := tr.ResolveImport("fmt")
	if err != nil {
		t.Fatalf("failed to import fmt: %v", err)
	}

	// Try to find a type (Stringer interface)
	resolved, err := tr.FindTypeInPackage(pkg, "Stringer")
	if err != nil {
		t.Fatalf("failed to find Stringer: %v", err)
	}

	if resolved == nil {
		t.Fatal("expected resolved type, got nil")
	}

	if resolved.Name != "Stringer" {
		t.Errorf("got name %s, want Stringer", resolved.Name)
	}
}

func TestFindTypeInPackage_NotFound(t *testing.T) {
	tr := NewTypeResolver()

	pkg, err := tr.ResolveImport("fmt")
	if err != nil {
		t.Fatalf("failed to import fmt: %v", err)
	}

	_, err = tr.FindTypeInPackage(pkg, "NonExistentType")
	if err == nil {
		t.Error("expected error for non-existent type")
	}
}

func TestFindTypeInPackage_NilPackage(t *testing.T) {
	tr := NewTypeResolver()

	_, err := tr.FindTypeInPackage(nil, "SomeType")
	if err == nil {
		t.Error("expected error for nil package")
	}
}

func TestConvertTypesObject(t *testing.T) {
	tr := NewTypeResolver()

	// Create a simple types.Object for testing
	pkg := types.NewPackage("test", "test")
	obj := types.NewTypeName(0, pkg, "TestType", types.Typ[types.Int])

	resolved := tr.convertTypesObject(obj)

	if resolved == nil {
		t.Fatal("expected resolved type, got nil")
	}

	if resolved.Name != "TestType" {
		t.Errorf("got name %s, want TestType", resolved.Name)
	}

	if !resolved.IsBasic {
		t.Error("expected basic type (int underlying)")
	}
}

func TestConvertTypesObject_Nil(t *testing.T) {
	tr := NewTypeResolver()

	resolved := tr.convertTypesObject(nil)
	if resolved != nil {
		t.Error("expected nil for nil object")
	}
}

func TestResolveBasicType(t *testing.T) {
	tr := NewTypeResolver()

	resolved := tr.resolveBasicType("string")

	if resolved == nil {
		t.Fatal("expected resolved type, got nil")
	}

	if resolved.Name != "string" {
		t.Errorf("got name %s, want string", resolved.Name)
	}

	if !resolved.IsBasic {
		t.Error("expected IsBasic to be true")
	}
}

func TestResolveCustomType(t *testing.T) {
	tr := NewTypeResolver()

	tests := []struct {
		name     string
		typeStr  string
		pkgPath  string
		wantName string
		wantPkg  string
	}{
		{
			name:     "unqualified type",
			typeStr:  "User",
			pkgPath:  "models",
			wantName: "User",
			wantPkg:  "models",
		},
		{
			name:     "qualified type",
			typeStr:  "models.User",
			pkgPath:  "main",
			wantName: "User",
			wantPkg:  "models",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolved, err := tr.resolveCustomType(tt.typeStr, tt.pkgPath)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if resolved.Name != tt.wantName {
				t.Errorf("got name %s, want %s", resolved.Name, tt.wantName)
			}

			if resolved.Package != tt.wantPkg {
				t.Errorf("got package %s, want %s", resolved.Package, tt.wantPkg)
			}
		})
	}
}

func TestExtractStructFields(t *testing.T) {
	tr := NewTypeResolver()

	// Create a simple struct type for testing
	fields := []*types.Var{
		types.NewField(0, nil, "Name", types.Typ[types.String], false),
		types.NewField(0, nil, "Age", types.Typ[types.Int], false),
	}
	tags := []string{`json:"name"`, `json:"age"`}

	st := types.NewStruct(fields, tags)

	resolvedFields := tr.extractStructFields(st)

	if len(resolvedFields) != 2 {
		t.Errorf("got %d fields, want 2", len(resolvedFields))
	}

	if resolvedFields[0].Name != "Name" {
		t.Errorf("got first field name %s, want Name", resolvedFields[0].Name)
	}

	if resolvedFields[1].Name != "Age" {
		t.Errorf("got second field name %s, want Age", resolvedFields[1].Name)
	}
}

func TestExtractMethods(t *testing.T) {
	tr := NewTypeResolver()

	// Create a named type with methods
	pkg := types.NewPackage("test", "test")
	typeName := types.NewTypeName(0, pkg, "TestType", types.Typ[types.Int])
	named := types.NewNamed(typeName, types.Typ[types.Int], nil)

	// Add a method
	sig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	method := types.NewFunc(0, pkg, "String", sig)
	named.AddMethod(method)

	methods := tr.extractMethods(named)

	if len(methods) != 1 {
		t.Errorf("got %d methods, want 1", len(methods))
	}

	if methods[0].Name != "String" {
		t.Errorf("got method name %s, want String", methods[0].Name)
	}

	if !methods[0].Exported {
		t.Error("expected String method to be exported")
	}
}
