package compiler

import (
	"os"
	"path/filepath"
	"testing"
)

// TestImportAnalyzer_New tests analyzer creation
func TestImportAnalyzer_New(t *testing.T) {
	analyzer := NewImportAnalyzer("github.com/test/project")

	if analyzer == nil {
		t.Fatal("expected non-nil analyzer")
	}

	if analyzer.modulePath != "github.com/test/project" {
		t.Error("module path not set correctly")
	}
}

// TestImportAnalyzer_AnalyzeFile tests import extraction from Go file
func TestImportAnalyzer_AnalyzeFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.go")

	content := `package test

import (
	"fmt"
	"os"

	"github.com/external/dep"
	"github.com/test/project/internal/pkg"
)

func main() {
	fmt.Println("Hello")
}
`
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	analyzer := NewImportAnalyzer("github.com/test/project")
	imports, err := analyzer.AnalyzeFile(filePath)

	if err != nil {
		t.Fatalf("AnalyzeFile() failed: %v", err)
	}

	if len(imports) != 4 {
		t.Errorf("expected 4 imports, got %d", len(imports))
	}

	// Verify imports found
	paths := make(map[string]bool)
	for _, imp := range imports {
		paths[imp.Path] = true
	}

	expectedImports := []string{"fmt", "os", "github.com/external/dep", "github.com/test/project/internal/pkg"}
	for _, expected := range expectedImports {
		if !paths[expected] {
			t.Errorf("expected import '%s' not found", expected)
		}
	}
}

// TestImportAnalyzer_ClassifyImport tests import classification
func TestImportAnalyzer_ClassifyImport(t *testing.T) {
	analyzer := NewImportAnalyzer("github.com/test/project")

	tests := []struct {
		name       string
		importPath string
		wantType   ImportType
	}{
		{
			name:       "stdlib fmt",
			importPath: "fmt",
			wantType:   ImportStdlib,
		},
		{
			name:       "stdlib os",
			importPath: "os",
			wantType:   ImportStdlib,
		},
		{
			name:       "stdlib path/filepath",
			importPath: "path/filepath",
			wantType:   ImportStdlib,
		},
		{
			name:       "internal package",
			importPath: "github.com/test/project/internal/pkg",
			wantType:   ImportInternal,
		},
		{
			name:       "internal subpackage",
			importPath: "github.com/test/project/pkg/sub",
			wantType:   ImportInternal,
		},
		{
			name:       "external package",
			importPath: "github.com/external/dep",
			wantType:   ImportExternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := analyzer.ClassifyImport(tt.importPath)
			if got != tt.wantType {
				t.Errorf("ClassifyImport(%q) = %v, want %v", tt.importPath, got, tt.wantType)
			}
		})
	}
}

// TestImportAnalyzer_IsStdlib tests standard library detection
func TestImportAnalyzer_IsStdlib(t *testing.T) {
	analyzer := NewImportAnalyzer("github.com/test/project")

	tests := []struct {
		name       string
		importPath string
		want       bool
	}{
		{"fmt", "fmt", true},
		{"os", "os", true},
		{"net/http", "net/http", true},
		{"encoding/json", "encoding/json", true},
		{"github.com/...", "github.com/external/dep", false},
		{"internal", "github.com/test/project/internal", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := analyzer.IsStdlib(tt.importPath)
			if got != tt.want {
				t.Errorf("IsStdlib(%q) = %v, want %v", tt.importPath, got, tt.want)
			}
		})
	}
}

// TestImportAnalyzer_AnalyzeFile_WithAliases tests aliased imports
func TestImportAnalyzer_AnalyzeFile_WithAliases(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.go")

	content := `package test

import (
	customfmt "fmt"
	. "os"
	_ "github.com/side/effect"
)
`
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	analyzer := NewImportAnalyzer("github.com/test/project")
	imports, err := analyzer.AnalyzeFile(filePath)

	if err != nil {
		t.Fatalf("AnalyzeFile() failed: %v", err)
	}

	if len(imports) != 3 {
		t.Errorf("expected 3 imports, got %d", len(imports))
	}

	// Verify aliases captured
	for _, imp := range imports {
		if imp.Path == "fmt" && imp.Name != "customfmt" {
			t.Errorf("expected alias 'customfmt', got '%s'", imp.Name)
		}
		if imp.Path == "os" && imp.Name != "." {
			t.Errorf("expected dot import, got '%s'", imp.Name)
		}
		if imp.Path == "github.com/side/effect" && imp.Name != "_" {
			t.Errorf("expected blank import, got '%s'", imp.Name)
		}
	}
}

// TestImportAnalyzer_AnalyzeFile_NoImports tests file with no imports
func TestImportAnalyzer_AnalyzeFile_NoImports(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.go")

	content := `package test

func main() {
	println("Hello")
}
`
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	analyzer := NewImportAnalyzer("github.com/test/project")
	imports, err := analyzer.AnalyzeFile(filePath)

	if err != nil {
		t.Fatalf("AnalyzeFile() failed: %v", err)
	}

	if len(imports) != 0 {
		t.Errorf("expected 0 imports, got %d", len(imports))
	}
}

// TestImportAnalyzer_AnalyzeFile_InvalidSyntax tests error handling
func TestImportAnalyzer_AnalyzeFile_InvalidSyntax(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.go")

	content := `package test

import (
	"fmt" this is invalid
)
`
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	analyzer := NewImportAnalyzer("github.com/test/project")
	_, err := analyzer.AnalyzeFile(filePath)

	if err == nil {
		t.Error("expected error for invalid syntax")
	}
}

// TestImportAnalyzer_AnalyzeFile_NonExistent tests handling of missing file
func TestImportAnalyzer_AnalyzeFile_NonExistent(t *testing.T) {
	analyzer := NewImportAnalyzer("github.com/test/project")
	_, err := analyzer.AnalyzeFile("/nonexistent/file.go")

	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

// TestImportAnalyzer_ClassifyImport_EdgeCases tests edge cases
func TestImportAnalyzer_ClassifyImport_EdgeCases(t *testing.T) {
	analyzer := NewImportAnalyzer("github.com/test/project")

	tests := []struct {
		name       string
		importPath string
		wantType   ImportType
	}{
		{
			name:       "C import",
			importPath: "C",
			wantType:   ImportStdlib, // C is special stdlib
		},
		{
			name:       "empty path",
			importPath: "",
			wantType:   ImportUnknown,
		},
		{
			name:       "relative path",
			importPath: "./pkg",
			wantType:   ImportUnknown,
		},
		{
			name:       "internal stdlib",
			importPath: "internal/cpu",
			wantType:   ImportStdlib,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := analyzer.ClassifyImport(tt.importPath)
			if got != tt.wantType {
				t.Errorf("ClassifyImport(%q) = %v, want %v", tt.importPath, got, tt.wantType)
			}
		})
	}
}

// TestImportAnalyzer_MultipleFiles tests analyzing multiple files
func TestImportAnalyzer_MultipleFiles(t *testing.T) {
	tmpDir := t.TempDir()

	files := []struct {
		name    string
		content string
	}{
		{
			name: "file1.go",
			content: `package test
import "fmt"
`,
		},
		{
			name: "file2.go",
			content: `package test
import "os"
`,
		},
	}

	analyzer := NewImportAnalyzer("github.com/test/project")
	allImports := make(map[string]bool)

	for _, file := range files {
		filePath := filepath.Join(tmpDir, file.name)
		if err := os.WriteFile(filePath, []byte(file.content), 0644); err != nil {
			t.Fatalf("failed to create %s: %v", file.name, err)
		}

		imports, err := analyzer.AnalyzeFile(filePath)
		if err != nil {
			t.Fatalf("AnalyzeFile(%s) failed: %v", file.name, err)
		}

		for _, imp := range imports {
			allImports[imp.Path] = true
		}
	}

	if len(allImports) != 2 {
		t.Errorf("expected 2 unique imports, got %d", len(allImports))
	}

	if !allImports["fmt"] || !allImports["os"] {
		t.Error("expected both fmt and os imports")
	}
}

// Benchmark tests
func BenchmarkImportAnalyzer_ClassifyImport(b *testing.B) {
	analyzer := NewImportAnalyzer("github.com/test/project")

	imports := []string{
		"fmt",
		"os",
		"github.com/external/dep",
		"github.com/test/project/internal/pkg",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, imp := range imports {
			analyzer.ClassifyImport(imp)
		}
	}
}

func BenchmarkImportAnalyzer_IsStdlib(b *testing.B) {
	analyzer := NewImportAnalyzer("github.com/test/project")

	paths := []string{
		"fmt",
		"os",
		"net/http",
		"encoding/json",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, path := range paths {
			analyzer.IsStdlib(path)
		}
	}
}
