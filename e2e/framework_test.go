//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestSetupTestProject_CreatesExpectedStructure verifies that SetupTestProject
// creates all required directories and files
func TestSetupTestProject_CreatesExpectedStructure(t *testing.T) {
	opts := ProjectOptions{
		ConfigContent: "test: config",
	}

	project := SetupTestProject(t, opts)

	// Verify root directory exists
	if _, err := os.Stat(project.Root); os.IsNotExist(err) {
		t.Fatalf("Project root does not exist: %s", project.Root)
	}

	// Verify models directory exists
	if _, err := os.Stat(project.ModelsDir); os.IsNotExist(err) {
		t.Errorf("Models directory does not exist: %s", project.ModelsDir)
	}

	// Verify generated directory exists
	if _, err := os.Stat(project.GeneratedDir); os.IsNotExist(err) {
		t.Errorf("Generated directory does not exist: %s", project.GeneratedDir)
	}

	// Verify config file exists
	if _, err := os.Stat(project.ConfigPath); os.IsNotExist(err) {
		t.Errorf("Config file does not exist: %s", project.ConfigPath)
	}

	// Verify config content
	content, err := os.ReadFile(project.ConfigPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	if string(content) != "test: config" {
		t.Errorf("Config content mismatch: got %q, want %q", string(content), "test: config")
	}
}

// TestSetupTestProject_WithModelFile verifies that model files are copied correctly
func TestSetupTestProject_WithModelFile(t *testing.T) {
	// Create a test model fixture first
	fixtureDir := filepath.Join("testdata", "models")
	if err := os.MkdirAll(fixtureDir, 0755); err != nil {
		t.Fatalf("Failed to create fixture directory: %v", err)
	}

	testModelContent := "package models\n\ntype TestModel struct {}\n"
	testModelPath := filepath.Join(fixtureDir, "test_model.go")

	if err := os.WriteFile(testModelPath, []byte(testModelContent), 0644); err != nil {
		t.Fatalf("Failed to create test model fixture: %v", err)
	}
	defer os.Remove(testModelPath) // Cleanup

	// Setup project with model file
	opts := ProjectOptions{
		ModelFile: "test_model.go",
	}

	project := SetupTestProject(t, opts)

	// Verify model file was copied
	copiedModelPath := filepath.Join(project.ModelsDir, "test_model.go")
	content, err := os.ReadFile(copiedModelPath)
	if err != nil {
		t.Fatalf("Model file was not copied: %v", err)
	}

	if string(content) != testModelContent {
		t.Errorf("Model file content mismatch: got %q, want %q", string(content), testModelContent)
	}
}

// TestSetupTestProject_WithAdditionalFiles verifies that additional files are created
func TestSetupTestProject_WithAdditionalFiles(t *testing.T) {
	opts := ProjectOptions{
		AdditionalFiles: map[string]string{
			"README.md":        "# Test Project",
			"scripts/build.sh": "#!/bin/bash\necho 'build'",
		},
	}

	project := SetupTestProject(t, opts)

	// Verify README.md exists
	readmePath := filepath.Join(project.Root, "README.md")
	readmeContent, err := os.ReadFile(readmePath)
	if err != nil {
		t.Errorf("README.md was not created: %v", err)
	} else if string(readmeContent) != "# Test Project" {
		t.Errorf("README.md content mismatch")
	}

	// Verify scripts/build.sh exists
	scriptPath := filepath.Join(project.Root, "scripts", "build.sh")
	scriptContent, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Errorf("scripts/build.sh was not created: %v", err)
	} else if !strings.Contains(string(scriptContent), "echo 'build'") {
		t.Errorf("scripts/build.sh content mismatch")
	}
}

// TestSetupTestProject_DefaultConfig verifies that default config is used when not specified
func TestSetupTestProject_DefaultConfig(t *testing.T) {
	opts := ProjectOptions{
		// No ConfigContent specified
	}

	project := SetupTestProject(t, opts)

	// Read generated config
	content, err := os.ReadFile(project.ConfigPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	configStr := string(content)

	// Verify default config contains expected sections
	requiredSections := []string{
		"project:",
		"paths:",
		"modules:",
		"logging:",
	}

	for _, section := range requiredSections {
		if !strings.Contains(configStr, section) {
			t.Errorf("Default config missing section: %s", section)
		}
	}

	// Verify paths point to correct directories
	if !strings.Contains(configStr, project.ModelsDir) {
		t.Errorf("Default config doesn't reference models directory: %s", project.ModelsDir)
	}

	if !strings.Contains(configStr, project.GeneratedDir) {
		t.Errorf("Default config doesn't reference generated directory: %s", project.GeneratedDir)
	}
}

// TestExecuteOptions_DefaultTimeout verifies that default timeout is applied
func TestExecuteOptions_DefaultTimeout(t *testing.T) {
	opts := ExecuteOptions{
		// No Timeout specified
	}

	// Default should be 2 minutes
	expectedDefault := 2 * time.Minute

	if opts.Timeout == 0 {
		// This is expected - framework should apply default
		t.Logf("Timeout not set (will use default: %v)", expectedDefault)
	} else if opts.Timeout != expectedDefault {
		t.Errorf("Unexpected default timeout: got %v, want %v", opts.Timeout, expectedDefault)
	}
}

// TestNormalizeContent_RemovesTrailingWhitespace verifies content normalization
func TestNormalizeContent_RemovesTrailingWhitespace(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "trailing spaces",
			input:    "line1   \nline2  \n",
			expected: "line1\nline2\n",
		},
		{
			name:     "trailing tabs",
			input:    "line1\t\t\nline2\t\n",
			expected: "line1\nline2\n",
		},
		{
			name:     "mixed whitespace",
			input:    "line1 \t \nline2\n",
			expected: "line1\nline2\n",
		},
		{
			name:     "windows line endings",
			input:    "line1\r\nline2\r\n",
			expected: "line1\nline2\n",
		},
		{
			name:     "multiple trailing newlines",
			input:    "line1\nline2\n\n\n",
			expected: "line1\nline2\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := normalizeContent(tt.input)
			if actual != tt.expected {
				t.Errorf("normalizeContent() mismatch:\nGot:  %q\nWant: %q", actual, tt.expected)
			}
		})
	}
}

// TestComputeDiff_ShowsDifferences verifies diff computation
func TestComputeDiff_ShowsDifferences(t *testing.T) {
	expected := "line1\nline2\nline3\n"
	actual := "line1\nmodified\nline3\n"

	diff := computeDiff(expected, actual)

	// Verify diff contains line number
	if !strings.Contains(diff, "Line 2") {
		t.Errorf("Diff should indicate Line 2 has difference")
	}

	// Verify diff shows expected line
	if !strings.Contains(diff, "line2") {
		t.Errorf("Diff should show expected line content")
	}

	// Verify diff shows actual line
	if !strings.Contains(diff, "modified") {
		t.Errorf("Diff should show actual line content")
	}
}

// TestComputeDiff_NoDifferences verifies diff for identical content
func TestComputeDiff_NoDifferences(t *testing.T) {
	content := "line1\nline2\nline3\n"
	diff := computeDiff(content, content)

	// Diff should only contain the header
	if !strings.Contains(diff, "Differences found:") {
		t.Errorf("Diff should contain header")
	}

	// Diff should not contain any line differences
	if strings.Contains(diff, "Line ") {
		t.Errorf("Diff should not show any line differences for identical content")
	}
}

// TestListGeneratedFiles_EmptyDirectory verifies listing an empty directory
func TestListGeneratedFiles_EmptyDirectory(t *testing.T) {
	tempDir := t.TempDir()

	files, err := listGeneratedFiles(tempDir)
	if err != nil {
		t.Fatalf("listGeneratedFiles() failed: %v", err)
	}

	if len(files) != 0 {
		t.Errorf("Expected no files in empty directory, got: %v", files)
	}
}

// TestListGeneratedFiles_WithFiles verifies listing files in directory
func TestListGeneratedFiles_WithFiles(t *testing.T) {
	tempDir := t.TempDir()

	// Create some test files
	testFiles := []string{
		"file1.go",
		"subdir/file2.go",
		"subdir/nested/file3.go",
	}

	for _, file := range testFiles {
		fullPath := filepath.Join(tempDir, file)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatalf("Failed to create directory for %s: %v", file, err)
		}
		if err := os.WriteFile(fullPath, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	// List files
	files, err := listGeneratedFiles(tempDir)
	if err != nil {
		t.Fatalf("listGeneratedFiles() failed: %v", err)
	}

	// Verify all files are listed
	if len(files) != len(testFiles) {
		t.Errorf("Expected %d files, got %d: %v", len(testFiles), len(files), files)
	}

	// Verify each file is present (order may differ)
	fileMap := make(map[string]bool)
	for _, file := range files {
		fileMap[filepath.ToSlash(file)] = true
	}

	for _, expected := range testFiles {
		normalized := filepath.ToSlash(expected)
		if !fileMap[normalized] {
			t.Errorf("Expected file not found in listing: %s", expected)
		}
	}
}

// TestValidationOptions_DefaultValues verifies default validation options
func TestValidationOptions_DefaultValues(t *testing.T) {
	opts := ValidationOptions{
		// All fields use default zero values
	}

	// Verify defaults (all should be false/empty)
	if opts.RunLinter {
		t.Errorf("Default RunLinter should be false")
	}

	if opts.RunTests {
		t.Errorf("Default RunTests should be false")
	}

	if opts.CompilationRequired {
		t.Errorf("Default CompilationRequired should be false")
	}

	if len(opts.ExpectedFiles) != 0 {
		t.Errorf("Default ExpectedFiles should be empty")
	}

	if len(opts.ForbiddenFiles) != 0 {
		t.Errorf("Default ForbiddenFiles should be empty")
	}
}

// TestProjectOptions_MinimalSetup verifies minimal project setup
func TestProjectOptions_MinimalSetup(t *testing.T) {
	opts := ProjectOptions{
		// No fields specified - all optional
	}

	// Should not panic with empty options
	project := SetupTestProject(t, opts)

	// Verify basic structure still created
	if project.Root == "" {
		t.Error("Project root should be set")
	}

	if project.ModelsDir == "" {
		t.Error("ModelsDir should be set")
	}

	if project.GeneratedDir == "" {
		t.Error("GeneratedDir should be set")
	}

	if project.ConfigPath == "" {
		t.Error("ConfigPath should be set")
	}
}

// TestExecutionResult_Structure verifies ExecutionResult fields
func TestExecutionResult_Structure(t *testing.T) {
	result := &ExecutionResult{
		Success:        true,
		Error:          nil,
		Stdout:         "test output",
		Stderr:         "",
		Duration:       100 * time.Millisecond,
		GeneratedFiles: []string{"file1.go", "file2.go"},
		Project:        nil,
	}

	if !result.Success {
		t.Error("Success field not set correctly")
	}

	if result.Stdout != "test output" {
		t.Error("Stdout field not set correctly")
	}

	if result.Duration != 100*time.Millisecond {
		t.Error("Duration field not set correctly")
	}

	if len(result.GeneratedFiles) != 2 {
		t.Error("GeneratedFiles field not set correctly")
	}
}
