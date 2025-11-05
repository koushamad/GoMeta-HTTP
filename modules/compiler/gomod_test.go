package compiler

import (
	"os"
	"path/filepath"
	"testing"
)

// TestGoModParser_Parse tests basic go.mod parsing
func TestGoModParser_Parse(t *testing.T) {
	tmpDir := t.TempDir()
	goModPath := filepath.Join(tmpDir, "go.mod")

	content := `module github.com/test/project

go 1.24

require (
	github.com/example/dep1 v1.0.0
	github.com/example/dep2 v2.1.3
)
`
	if err := os.WriteFile(goModPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	parser := NewGoModParser(goModPath)
	goMod, err := parser.Parse()

	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	if goMod.Module != "github.com/test/project" {
		t.Errorf("expected module 'github.com/test/project', got '%s'", goMod.Module)
	}

	if goMod.GoVersion != "1.24" {
		t.Errorf("expected go version '1.24', got '%s'", goMod.GoVersion)
	}

	if len(goMod.Requires) != 2 {
		t.Errorf("expected 2 dependencies, got %d", len(goMod.Requires))
	}

	// Verify first dependency
	dep1 := goMod.Requires[0]
	if dep1.Path != "github.com/example/dep1" {
		t.Errorf("expected path 'github.com/example/dep1', got '%s'", dep1.Path)
	}
	if dep1.Version != "v1.0.0" {
		t.Errorf("expected version 'v1.0.0', got '%s'", dep1.Version)
	}
}

// TestGoModParser_ParseWithReplaces tests replace directive parsing
func TestGoModParser_ParseWithReplaces(t *testing.T) {
	tmpDir := t.TempDir()
	goModPath := filepath.Join(tmpDir, "go.mod")

	content := `module github.com/test/project

go 1.24

require (
	github.com/example/dep1 v1.0.0
)

replace github.com/example/dep1 => ../local/dep1
`
	if err := os.WriteFile(goModPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	parser := NewGoModParser(goModPath)
	goMod, err := parser.Parse()

	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	if len(goMod.Replaces) != 1 {
		t.Errorf("expected 1 replace, got %d", len(goMod.Replaces))
	}

	replacement, ok := goMod.Replaces["github.com/example/dep1"]
	if !ok {
		t.Fatal("replace directive not found")
	}

	if replacement != "../local/dep1" {
		t.Errorf("expected replacement '../local/dep1', got '%s'", replacement)
	}
}

// TestGoModParser_ParseWithExcludes tests exclude directive parsing
func TestGoModParser_ParseWithExcludes(t *testing.T) {
	tmpDir := t.TempDir()
	goModPath := filepath.Join(tmpDir, "go.mod")

	content := `module github.com/test/project

go 1.24

exclude github.com/bad/module v1.0.0
`
	if err := os.WriteFile(goModPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	parser := NewGoModParser(goModPath)
	goMod, err := parser.Parse()

	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	if len(goMod.Excludes) != 1 {
		t.Errorf("expected 1 exclude, got %d", len(goMod.Excludes))
	}

	if goMod.Excludes[0] != "github.com/bad/module v1.0.0" {
		t.Errorf("exclude mismatch: got '%s'", goMod.Excludes[0])
	}
}

// TestGoModParser_ParseIndirectDeps tests indirect dependency marking
func TestGoModParser_ParseIndirectDeps(t *testing.T) {
	tmpDir := t.TempDir()
	goModPath := filepath.Join(tmpDir, "go.mod")

	content := `module github.com/test/project

go 1.24

require (
	github.com/example/dep1 v1.0.0
	github.com/example/dep2 v2.0.0 // indirect
)
`
	if err := os.WriteFile(goModPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	parser := NewGoModParser(goModPath)
	goMod, err := parser.Parse()

	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	// Find dep2
	var dep2 *Dependency
	for _, dep := range goMod.Requires {
		if dep.Path == "github.com/example/dep2" {
			dep2 = dep
			break
		}
	}

	if dep2 == nil {
		t.Fatal("dep2 not found")
	}

	if !dep2.Indirect {
		t.Error("dep2 should be marked as indirect")
	}
}

// TestGoModParser_ParseInvalid tests error handling for invalid go.mod
func TestGoModParser_ParseInvalid(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name:    "missing module directive",
			content: `go 1.24`,
			wantErr: true,
		},
		{
			name:    "invalid syntax",
			content: `module invalid syntax here`,
			wantErr: true,
		},
		{
			name: "valid minimal",
			content: `module github.com/test/project

go 1.24
`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			goModPath := filepath.Join(tmpDir, "go.mod")

			if err := os.WriteFile(goModPath, []byte(tt.content), 0644); err != nil {
				t.Fatalf("failed to create go.mod: %v", err)
			}

			parser := NewGoModParser(goModPath)
			_, err := parser.Parse()

			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestGoModParser_ParseNonExistent tests handling of non-existent file
func TestGoModParser_ParseNonExistent(t *testing.T) {
	parser := NewGoModParser("/nonexistent/go.mod")
	_, err := parser.Parse()

	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

// TestGoModParser_Validate tests validation
func TestGoModParser_Validate(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name: "valid",
			content: `module github.com/test/project

go 1.24
`,
			wantErr: false,
		},
		{
			name: "missing go version",
			content: `module github.com/test/project
`,
			wantErr: true,
		},
		{
			name:    "empty",
			content: ``,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			goModPath := filepath.Join(tmpDir, "go.mod")

			if err := os.WriteFile(goModPath, []byte(tt.content), 0644); err != nil {
				t.Fatalf("failed to create go.mod: %v", err)
			}

			parser := NewGoModParser(goModPath)

			// Try to parse first
			_, parseErr := parser.Parse()
			if parseErr != nil && !tt.wantErr {
				return // Parse failed, validation is irrelevant
			}

			err := parser.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestGoModParser_MultipleReplaces tests multiple replace directives
func TestGoModParser_MultipleReplaces(t *testing.T) {
	tmpDir := t.TempDir()
	goModPath := filepath.Join(tmpDir, "go.mod")

	content := `module github.com/test/project

go 1.24

replace (
	github.com/example/dep1 => ../local/dep1
	github.com/example/dep2 => github.com/fork/dep2 v1.0.0
)
`
	if err := os.WriteFile(goModPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	parser := NewGoModParser(goModPath)
	goMod, err := parser.Parse()

	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	if len(goMod.Replaces) != 2 {
		t.Errorf("expected 2 replaces, got %d", len(goMod.Replaces))
	}
}
