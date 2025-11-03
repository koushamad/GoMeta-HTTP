package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewGoCompiler(t *testing.T) {
	tests := []struct {
		name      string
		flags     []string
		verbose   bool
		expectErr bool
	}{
		{
			name:      "create compiler with no flags",
			flags:     []string{},
			verbose:   false,
			expectErr: false,
		},
		{
			name:      "create compiler with flags",
			flags:     []string{"-v", "-x"},
			verbose:   true,
			expectErr: false,
		},
		{
			name:      "create compiler with custom flags",
			flags:     []string{"-ldflags", "-s -w"},
			verbose:   false,
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiler, err := NewGoCompiler(tt.flags, tt.verbose)

			if (err != nil) != tt.expectErr {
				t.Fatalf("NewGoCompiler() error = %v, expectErr %v", err, tt.expectErr)
			}

			if !tt.expectErr {
				if compiler == nil {
					t.Fatal("NewGoCompiler() returned nil compiler")
				}
				if compiler.goBinary == "" {
					t.Error("goBinary should not be empty")
				}
				if len(compiler.flags) != len(tt.flags) {
					t.Errorf("flags count = %d, want %d", len(compiler.flags), len(tt.flags))
				}
				if compiler.verbose != tt.verbose {
					t.Errorf("verbose = %v, want %v", compiler.verbose, tt.verbose)
				}
			}
		})
	}
}

func TestGoCompilerCompile(t *testing.T) {
	compiler, err := NewGoCompiler([]string{}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	tests := []struct {
		name         string
		setupFunc    func(t *testing.T) string
		expectErr    bool
		expectResult func(*testing.T, *ValidationResult)
	}{
		{
			name: "compile valid go file",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "main.go")
				code := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
				if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				return testFile
			},
			expectErr: false,
			expectResult: func(t *testing.T, result *ValidationResult) {
				if !result.Success {
					t.Error("Expected successful compilation")
				}
				if len(result.CompileErrors) > 0 {
					t.Errorf("Expected no compile errors, got %d", len(result.CompileErrors))
				}
				if result.Level != ValidationSyntax {
					t.Errorf("Level = %v, want %v", result.Level, ValidationSyntax)
				}
			},
		},
		{
			name: "compile file with syntax error",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "bad.go")
				code := `package main

func main() {
	// Missing closing brace
	fmt.Println("test"
}
`
				if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				return testFile
			},
			expectErr: false, // Error is in result, not returned
			expectResult: func(t *testing.T, result *ValidationResult) {
				if result.Success {
					t.Error("Expected compilation to fail")
				}
				if len(result.CompileErrors) == 0 {
					t.Error("Expected compile errors")
				}
			},
		},
		{
			name: "compile file with undefined variable",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "undefined.go")
				code := `package main

func main() {
	undefinedVar++
}
`
				if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				return testFile
			},
			expectErr: false,
			expectResult: func(t *testing.T, result *ValidationResult) {
				if result.Success {
					t.Error("Expected compilation to fail")
				}
				if len(result.CompileErrors) == 0 {
					t.Error("Expected compile errors for undefined variable")
				}
			},
		},
		{
			name: "compile package with valid code",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "lib.go")
				code := `package testlib

type Model struct {
	ID   int64
	Name string
}

func NewModel(id int64, name string) *Model {
	return &Model{ID: id, Name: name}
}
`
				if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				return testFile
			},
			expectErr: false,
			expectResult: func(t *testing.T, result *ValidationResult) {
				if !result.Success {
					t.Errorf("Expected successful compilation, got error: %v", result.Output)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setupFunc(t)

			result, err := compiler.Compile(path)

			if (err != nil) != tt.expectErr {
				t.Fatalf("Compile() error = %v, expectErr %v", err, tt.expectErr)
			}

			if result == nil {
				t.Fatal("Compile() returned nil result")
			}

			if tt.expectResult != nil {
				tt.expectResult(t, result)
			}
		})
	}
}

func TestGoCompilerGetVersion(t *testing.T) {
	compiler, err := NewGoCompiler([]string{}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	version, err := compiler.GetVersion()
	if err != nil {
		t.Fatalf("GetVersion() error = %v", err)
	}

	if version == "" {
		t.Error("GetVersion() returned empty string")
	}

	if !strings.Contains(version, "go version") {
		t.Errorf("GetVersion() = %s, should contain 'go version'", version)
	}
}

func TestGoCompilerParseCompileErrors(t *testing.T) {
	compiler, err := NewGoCompiler([]string{}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	tests := []struct {
		name         string
		output       string
		expectErrors int
		checkFunc    func(*testing.T, []*CompileError)
	}{
		{
			name:         "empty output",
			output:       "",
			expectErrors: 0,
		},
		{
			name:         "standard error format",
			output:       "main.go:10:5: undefined: foo",
			expectErrors: 1,
			checkFunc: func(t *testing.T, errors []*CompileError) {
				if errors[0].File != "main.go" {
					t.Errorf("File = %s, want main.go", errors[0].File)
				}
				if errors[0].Line != 10 {
					t.Errorf("Line = %d, want 10", errors[0].Line)
				}
				if errors[0].Column != 5 {
					t.Errorf("Column = %d, want 5", errors[0].Column)
				}
				if !strings.Contains(errors[0].Message, "undefined: foo") {
					t.Errorf("Message = %s, should contain 'undefined: foo'", errors[0].Message)
				}
			},
		},
		{
			name: "multiple errors",
			output: `main.go:10:5: undefined: foo
main.go:15:3: syntax error: unexpected newline`,
			expectErrors: 2,
		},
		{
			name:         "error without location",
			output:       "compile error: something went wrong",
			expectErrors: 1,
			checkFunc: func(t *testing.T, errors []*CompileError) {
				if errors[0].File != "" {
					t.Errorf("File should be empty for generic error")
				}
				if errors[0].Line != 0 {
					t.Errorf("Line should be 0 for generic error")
				}
			},
		},
		{
			name: "mixed error formats",
			output: `main.go:5:10: syntax error
undefined: someFunc
model.go:20:1: missing return`,
			expectErrors: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := compiler.parseCompileErrors(tt.output)

			if len(errors) != tt.expectErrors {
				t.Errorf("parseCompileErrors() returned %d errors, want %d", len(errors), tt.expectErrors)
			}

			if tt.checkFunc != nil && len(errors) > 0 {
				tt.checkFunc(t, errors)
			}
		})
	}
}

func TestGoCompilerCompileSyntaxOnly(t *testing.T) {
	compiler, err := NewGoCompiler([]string{}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	tests := []struct {
		name      string
		setupFunc func(t *testing.T) string
		expectErr bool
		checkFunc func(*testing.T, *ValidationResult)
	}{
		{
			name: "syntax check valid file",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "valid.go")
				code := `package main

func main() {
	x := 42
	_ = x
}
`
				if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				return testFile
			},
			expectErr: false,
			checkFunc: func(t *testing.T, result *ValidationResult) {
				if !result.Success {
					t.Errorf("Expected syntax check to pass: %s", result.Output)
				}
			},
		},
		{
			name: "syntax check invalid file",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "invalid.go")
				code := `package main

func main() {
	x :=
}
`
				if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				return testFile
			},
			expectErr: false,
			checkFunc: func(t *testing.T, result *ValidationResult) {
				if result.Success {
					t.Error("Expected syntax check to fail")
				}
				if len(result.CompileErrors) == 0 {
					t.Error("Expected compile errors")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setupFunc(t)
			result, err := compiler.CompileSyntaxOnly(path)

			if (err != nil) != tt.expectErr {
				t.Fatalf("CompileSyntaxOnly() error = %v, expectErr %v", err, tt.expectErr)
			}

			if result == nil {
				t.Fatal("CompileSyntaxOnly() returned nil result")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, result)
			}
		})
	}
}

func TestGoCompilerCompilePackage(t *testing.T) {
	// Skip in CI - requires complex Go module setup (Go 1.25.3 constraint)
	// See PO-062 code review for justification
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		t.Skip("Skipping in CI due to Go 1.25.3 module boundary constraints")
	}

	compiler, err := NewGoCompiler([]string{}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	// Create a valid package
	tempDir := t.TempDir()
	pkgDir := filepath.Join(tempDir, "testpkg")
	if err := os.MkdirAll(pkgDir, 0755); err != nil {
		t.Fatalf("Failed to create package dir: %v", err)
	}

	code := `package testpkg

type User struct {
	ID   int
	Name string
}
`
	if err := os.WriteFile(filepath.Join(pkgDir, "user.go"), []byte(code), 0644); err != nil {
		t.Fatalf("Failed to write package file: %v", err)
	}

	result, err := compiler.CompilePackage(pkgDir)
	if err != nil {
		t.Fatalf("CompilePackage() error = %v", err)
	}

	if result == nil {
		t.Fatal("CompilePackage() returned nil result")
	}

	if !result.Success {
		t.Errorf("Expected package compilation to succeed: %s", result.Output)
	}
}

func TestGoCompilerCompileWithOutput(t *testing.T) {
	compiler, err := NewGoCompiler([]string{}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "main.go")
	outputPath := filepath.Join(tempDir, "output_binary")

	code := `package main

import "fmt"

func main() {
	fmt.Println("Test")
}
`
	if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	result, err := compiler.CompileWithOutput(testFile, outputPath)
	if err != nil {
		t.Fatalf("CompileWithOutput() error = %v", err)
	}

	if result == nil {
		t.Fatal("CompileWithOutput() returned nil result")
	}

	if !result.Success {
		t.Errorf("Expected compilation to succeed: %s", result.Output)
	}

	// Verify output file was created
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Error("Output binary was not created")
	}
}

func TestGoCompilerSetFlags(t *testing.T) {
	compiler, err := NewGoCompiler([]string{"-v"}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	if len(compiler.flags) != 1 {
		t.Errorf("Initial flags count = %d, want 1", len(compiler.flags))
	}

	newFlags := []string{"-ldflags", "-s -w", "-trimpath"}
	compiler.SetFlags(newFlags)

	if len(compiler.flags) != len(newFlags) {
		t.Errorf("After SetFlags, count = %d, want %d", len(compiler.flags), len(newFlags))
	}

	for i, flag := range compiler.flags {
		if flag != newFlags[i] {
			t.Errorf("Flag[%d] = %s, want %s", i, flag, newFlags[i])
		}
	}
}

func TestGoCompilerAddFlag(t *testing.T) {
	compiler, err := NewGoCompiler([]string{}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	if len(compiler.flags) != 0 {
		t.Errorf("Initial flags count = %d, want 0", len(compiler.flags))
	}

	compiler.AddFlag("-v")
	if len(compiler.flags) != 1 {
		t.Errorf("After AddFlag, count = %d, want 1", len(compiler.flags))
	}

	compiler.AddFlag("-x")
	if len(compiler.flags) != 2 {
		t.Errorf("After second AddFlag, count = %d, want 2", len(compiler.flags))
	}

	if compiler.flags[0] != "-v" || compiler.flags[1] != "-x" {
		t.Errorf("Flags = %v, want [-v -x]", compiler.flags)
	}
}

func TestGoCompilerSetVerbose(t *testing.T) {
	compiler, err := NewGoCompiler([]string{}, false)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	if compiler.verbose {
		t.Error("verbose should be false initially")
	}

	compiler.SetVerbose(true)
	if !compiler.verbose {
		t.Error("verbose should be true after SetVerbose(true)")
	}

	compiler.SetVerbose(false)
	if compiler.verbose {
		t.Error("verbose should be false after SetVerbose(false)")
	}
}

func TestGoCompilerWithCustomFlags(t *testing.T) {
	compiler, err := NewGoCompiler([]string{"-tags", "integration"}, true)
	if err != nil {
		t.Fatalf("NewGoCompiler() failed: %v", err)
	}

	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "main.go")
	code := `// +build integration

package main

func main() {}
`
	if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	result, err := compiler.Compile(testFile)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	if result == nil {
		t.Fatal("Compile() returned nil result")
	}

	// Should compile successfully with the tag
	if !result.Success {
		t.Errorf("Expected compilation with build tags to succeed: %s", result.Output)
	}
}
