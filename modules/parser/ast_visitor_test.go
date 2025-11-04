package parser

import (
	"go/ast"
	"testing"
)

// TestFormatExpr_BasicTypes tests formatExpr with basic type expressions
func TestFormatExpr_BasicTypes(t *testing.T) {
	tests := []struct {
		name     string
		expr     ast.Expr
		expected string
	}{
		{
			name:     "nil expression",
			expr:     nil,
			expected: "",
		},
		{
			name:     "identifier",
			expr:     &ast.Ident{Name: "string"},
			expected: "string",
		},
		{
			name: "pointer",
			expr: &ast.StarExpr{
				X: &ast.Ident{Name: "User"},
			},
			expected: "*User",
		},
		{
			name: "array",
			expr: &ast.ArrayType{
				Elt: &ast.Ident{Name: "int"},
			},
			expected: "[]int",
		},
		{
			name: "map",
			expr: &ast.MapType{
				Key:   &ast.Ident{Name: "string"},
				Value: &ast.Ident{Name: "int"},
			},
			expected: "map[string]int",
		},
		{
			name: "selector",
			expr: &ast.SelectorExpr{
				X:   &ast.Ident{Name: "time"},
				Sel: &ast.Ident{Name: "Time"},
			},
			expected: "time.Time",
		},
		{
			name:     "interface",
			expr:     &ast.InterfaceType{},
			expected: "interface{}",
		},
		{
			name:     "struct",
			expr:     &ast.StructType{},
			expected: "struct{}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatExpr(tt.expr)
			if result != tt.expected {
				t.Errorf("formatExpr() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestFormatExpr_FuncType tests formatExpr with function types
func TestFormatExpr_FuncType(t *testing.T) {
	funcType := &ast.FuncType{
		Params: &ast.FieldList{},
	}

	result := formatExpr(funcType)
	if result != "func" {
		t.Errorf("formatExpr(FuncType) = %v, want func", result)
	}
}

// TestFormatExpr_ChanType tests formatExpr with channel types
func TestFormatExpr_ChanType(t *testing.T) {
	chanType := &ast.ChanType{
		Value: &ast.Ident{Name: "int"},
	}

	result := formatExpr(chanType)
	if result != "chan" {
		t.Errorf("formatExpr(ChanType) = %v, want chan", result)
	}
}

// TestFormatExpr_IndexExpr tests formatExpr with generic single type parameter
func TestFormatExpr_IndexExpr(t *testing.T) {
	// Represents: List[T]
	indexExpr := &ast.IndexExpr{
		X:     &ast.Ident{Name: "List"},
		Index: &ast.Ident{Name: "T"},
	}

	result := formatExpr(indexExpr)
	expected := "List[T]"
	if result != expected {
		t.Errorf("formatExpr(IndexExpr) = %v, want %v", result, expected)
	}
}

// TestFormatExpr_IndexListExpr tests formatExpr with generic multiple type parameters
func TestFormatExpr_IndexListExpr(t *testing.T) {
	// Represents: Map[K, V]
	indexListExpr := &ast.IndexListExpr{
		X: &ast.Ident{Name: "Map"},
		Indices: []ast.Expr{
			&ast.Ident{Name: "K"},
			&ast.Ident{Name: "V"},
		},
	}

	result := formatExpr(indexListExpr)
	expected := "Map[K, V]"
	if result != expected {
		t.Errorf("formatExpr(IndexListExpr) = %v, want %v", result, expected)
	}
}

// TestFormatExpr_ComplexNested tests formatExpr with nested complex types
func TestFormatExpr_ComplexNested(t *testing.T) {
	tests := []struct {
		name     string
		expr     ast.Expr
		expected string
	}{
		{
			name: "pointer to array",
			expr: &ast.StarExpr{
				X: &ast.ArrayType{
					Elt: &ast.Ident{Name: "string"},
				},
			},
			expected: "*[]string",
		},
		{
			name: "map with pointer values",
			expr: &ast.MapType{
				Key: &ast.Ident{Name: "string"},
				Value: &ast.StarExpr{
					X: &ast.Ident{Name: "User"},
				},
			},
			expected: "map[string]*User",
		},
		{
			name: "array of maps",
			expr: &ast.ArrayType{
				Elt: &ast.MapType{
					Key:   &ast.Ident{Name: "string"},
					Value: &ast.Ident{Name: "interface{}"},
				},
			},
			expected: "[]map[string]interface{}",
		},
		{
			name: "selector with package",
			expr: &ast.SelectorExpr{
				X: &ast.SelectorExpr{
					X:   &ast.Ident{Name: "github"},
					Sel: &ast.Ident{Name: "com"},
				},
				Sel: &ast.Ident{Name: "User"},
			},
			expected: "github.com.User",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatExpr(tt.expr)
			if result != tt.expected {
				t.Errorf("formatExpr() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestParseTags tests parsing struct field tags
func TestParseTags(t *testing.T) {
	tests := []struct {
		name     string
		tag      *ast.BasicLit
		expected map[string]string
	}{
		{
			name:     "nil tag",
			tag:      nil,
			expected: map[string]string{},
		},
		{
			name: "single tag",
			tag: &ast.BasicLit{
				Value: "`json:\"name\"`",
			},
			expected: map[string]string{
				"json": "name",
			},
		},
		{
			name: "multiple tags",
			tag: &ast.BasicLit{
				Value: "`json:\"name\" gometa:\"required\" db:\"user_name\"`",
			},
			expected: map[string]string{
				"json":   "name",
				"gometa": "required",
				"db":     "user_name",
			},
		},
		{
			name: "tag with options",
			tag: &ast.BasicLit{
				Value: "`json:\"name,omitempty\"`",
			},
			expected: map[string]string{
				"json": "name,omitempty",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseTags(tt.tag)

			if len(result) != len(tt.expected) {
				t.Errorf("parseTags() returned %d tags, want %d", len(result), len(tt.expected))
			}

			for key, expectedValue := range tt.expected {
				if actualValue, ok := result[key]; !ok {
					t.Errorf("parseTags() missing key %s", key)
				} else if actualValue != expectedValue {
					t.Errorf("parseTags()[%s] = %v, want %v", key, actualValue, expectedValue)
				}
			}
		})
	}
}

// Note: TestExtractComments and TestIsExported already exist in ast_parser_test.go
