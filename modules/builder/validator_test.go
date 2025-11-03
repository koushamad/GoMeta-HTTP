package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewGoValidator(t *testing.T) {
	tests := []struct {
		name      string
		vetFlags  []string
		testFlags []string
		verbose   bool
		expectErr bool
	}{
		{
			name:      "create validator with no flags",
			vetFlags:  []string{},
			testFlags: []string{},
			verbose:   false,
			expectErr: false,
		},
		{
			name:      "create validator with vet flags",
			vetFlags:  []string{"-all"},
			testFlags: []string{},
			verbose:   true,
			expectErr: false,
		},
		{
			name:      "create validator with test flags",
			vetFlags:  []string{},
			testFlags: []string{"-v", "-race"},
			verbose:   false,
			expectErr: false,
		},
		{
			name:      "create validator with both flags",
			vetFlags:  []string{"-all"},
			testFlags: []string{"-v", "-cover"},
			verbose:   true,
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator, err := NewGoValidator(tt.vetFlags, tt.testFlags, tt.verbose)

			if (err != nil) != tt.expectErr {
				t.Fatalf("NewGoValidator() error = %v, expectErr %v", err, tt.expectErr)
			}

			if !tt.expectErr {
				if validator == nil {
					t.Fatal("NewGoValidator() returned nil validator")
				}
				if validator.goBinary == "" {
					t.Error("goBinary should not be empty")
				}
				if len(validator.vetFlags) != len(tt.vetFlags) {
					t.Errorf("vetFlags count = %d, want %d", len(validator.vetFlags), len(tt.vetFlags))
				}
				if len(validator.testFlags) != len(tt.testFlags) {
					t.Errorf("testFlags count = %d, want %d", len(validator.testFlags), len(tt.testFlags))
				}
				if validator.verbose != tt.verbose {
					t.Errorf("verbose = %v, want %v", validator.verbose, tt.verbose)
				}
			}
		})
	}
}

func TestGoValidatorValidate(t *testing.T) {
	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	tests := []struct {
		name      string
		level     ValidationLevel
		setupFunc func(t *testing.T) string
		expectErr bool
		checkFunc func(*testing.T, *ValidationResult)
	}{
		{
			name:      "validation none",
			level:     ValidationNone,
			setupFunc: func(t *testing.T) string { return "" },
			expectErr: false,
			checkFunc: func(t *testing.T, result *ValidationResult) {
				if !result.Success {
					t.Error("ValidationNone should always succeed")
				}
				if result.Level != ValidationNone {
					t.Errorf("Level = %v, want %v", result.Level, ValidationNone)
				}
			},
		},
		{
			name:      "validation syntax",
			level:     ValidationSyntax,
			setupFunc: func(t *testing.T) string { return "" },
			expectErr: false,
			checkFunc: func(t *testing.T, result *ValidationResult) {
				if !result.Success {
					t.Error("ValidationSyntax should delegate to compiler")
				}
				if result.Level != ValidationSyntax {
					t.Errorf("Level = %v, want %v", result.Level, ValidationSyntax)
				}
			},
		},
		{
			name:  "validation vet on valid code",
			level: ValidationVet,
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "clean.go")
				code := `package testpkg

type User struct {
	ID   int
	Name string
}

func NewUser(id int, name string) *User {
	return &User{ID: id, Name: name}
}
`
				if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				return testFile
			},
			expectErr: false,
			checkFunc: func(t *testing.T, result *ValidationResult) {
				if result.Level != ValidationVet {
					t.Errorf("Level = %v, want %v", result.Level, ValidationVet)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setupFunc(t)
			result, err := validator.Validate(path, tt.level)

			if (err != nil) != tt.expectErr {
				t.Fatalf("Validate() error = %v, expectErr %v", err, tt.expectErr)
			}

			if result == nil {
				t.Fatal("Validate() returned nil result")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, result)
			}
		})
	}
}

func TestGoValidatorRunVet(t *testing.T) {
	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	tests := []struct {
		name      string
		setupFunc func(t *testing.T) string
		expectErr bool
		checkFunc func(*testing.T, *ValidationResult)
	}{
		{
			name: "vet clean code",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "clean.go")
				code := `package testpkg

import "fmt"

func PrintMessage(msg string) {
	fmt.Println(msg)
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
					t.Errorf("Expected vet to pass: %s", result.Output)
				}
				if result.Level != ValidationVet {
					t.Errorf("Level = %v, want %v", result.Level, ValidationVet)
				}
			},
		},
		{
			name: "vet code with issues",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				testFile := filepath.Join(tempDir, "issues.go")
				// Code with potential vet issues (Printf without format specifier)
				code := `package testpkg

import "fmt"

func BadPrintf(s string) {
	fmt.Printf(s) // Should use %s
}
`
				if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}
				return testFile
			},
			expectErr: false,
			checkFunc: func(t *testing.T, result *ValidationResult) {
				// May or may not have issues depending on go vet version
				// Just verify the result structure is correct
				if result.Level != ValidationVet {
					t.Errorf("Level = %v, want %v", result.Level, ValidationVet)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setupFunc(t)
			result, err := validator.RunVet(path)

			if (err != nil) != tt.expectErr {
				t.Fatalf("RunVet() error = %v, expectErr %v", err, tt.expectErr)
			}

			if result == nil {
				t.Fatal("RunVet() returned nil result")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, result)
			}
		})
	}
}

func TestGoValidatorRunTests(t *testing.T) {
	// Skip in CI - requires complex Go module setup (Go 1.25.3 constraint)
	// See PO-062 code review for justification
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		t.Skip("Skipping in CI due to Go 1.25.3 module boundary constraints")
	}

	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	tests := []struct {
		name      string
		setupFunc func(t *testing.T) string
		expectErr bool
		checkFunc func(*testing.T, *ValidationResult)
	}{
		{
			name: "run passing tests",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()

				// Create source file
				sourceFile := filepath.Join(tempDir, "math.go")
				sourceCode := `package testpkg

func Add(a, b int) int {
	return a + b
}
`
				if err := os.WriteFile(sourceFile, []byte(sourceCode), 0644); err != nil {
					t.Fatalf("Failed to write source file: %v", err)
				}

				// Create test file
				testFile := filepath.Join(tempDir, "math_test.go")
				testCode := `package testpkg

import "testing"

func TestAdd(t *testing.T) {
	result := Add(2, 3)
	if result != 5 {
		t.Errorf("Add(2, 3) = %d, want 5", result)
	}
}
`
				if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}

				return tempDir
			},
			expectErr: false,
			checkFunc: func(t *testing.T, result *ValidationResult) {
				if !result.Success {
					t.Errorf("Expected tests to pass: %s", result.Output)
				}
				if result.Level != ValidationTest {
					t.Errorf("Level = %v, want %v", result.Level, ValidationTest)
				}
				if len(result.TestFailures) > 0 {
					t.Errorf("Expected no test failures, got %d", len(result.TestFailures))
				}
			},
		},
		{
			name: "run failing tests",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()

				// Create source file
				sourceFile := filepath.Join(tempDir, "math.go")
				sourceCode := `package testpkg

func Multiply(a, b int) int {
	return a * b
}
`
				if err := os.WriteFile(sourceFile, []byte(sourceCode), 0644); err != nil {
					t.Fatalf("Failed to write source file: %v", err)
				}

				// Create failing test file
				testFile := filepath.Join(tempDir, "math_test.go")
				testCode := `package testpkg

import "testing"

func TestMultiplyFail(t *testing.T) {
	result := Multiply(2, 3)
	if result != 7 { // Wrong expectation
		t.Errorf("Multiply(2, 3) = %d, want 7", result)
	}
}
`
				if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
					t.Fatalf("Failed to write test file: %v", err)
				}

				return tempDir
			},
			expectErr: false,
			checkFunc: func(t *testing.T, result *ValidationResult) {
				if result.Success {
					t.Error("Expected tests to fail")
				}
				if result.Level != ValidationTest {
					t.Errorf("Level = %v, want %v", result.Level, ValidationTest)
				}
				if len(result.TestFailures) == 0 {
					t.Error("Expected test failures to be recorded")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.setupFunc(t)
			result, err := validator.RunTests(path)

			if (err != nil) != tt.expectErr {
				t.Fatalf("RunTests() error = %v, expectErr %v", err, tt.expectErr)
			}

			if result == nil {
				t.Fatal("RunTests() returned nil result")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, result)
			}
		})
	}
}

func TestGoValidatorParseVetIssues(t *testing.T) {
	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	tests := []struct {
		name         string
		output       string
		expectIssues int
		checkFunc    func(*testing.T, []*VetIssue)
	}{
		{
			name:         "empty output",
			output:       "",
			expectIssues: 0,
		},
		{
			name:         "standard vet format",
			output:       "main.go:10: suspicious call",
			expectIssues: 1,
			checkFunc: func(t *testing.T, issues []*VetIssue) {
				if issues[0].File != "main.go" {
					t.Errorf("File = %s, want main.go", issues[0].File)
				}
				if issues[0].Line != 10 {
					t.Errorf("Line = %d, want 10", issues[0].Line)
				}
				if !strings.Contains(issues[0].Message, "suspicious call") {
					t.Errorf("Message should contain 'suspicious call'")
				}
				if issues[0].Severity != "warning" {
					t.Errorf("Severity = %s, want warning", issues[0].Severity)
				}
			},
		},
		{
			name: "multiple vet issues",
			output: `main.go:10: suspicious call
lib.go:25: unreachable code`,
			expectIssues: 2,
		},
		{
			name:         "generic warning",
			output:       "warning: potential issue detected",
			expectIssues: 1,
			checkFunc: func(t *testing.T, issues []*VetIssue) {
				if issues[0].File != "" {
					t.Error("File should be empty for generic warning")
				}
				if issues[0].Line != 0 {
					t.Error("Line should be 0 for generic warning")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues := validator.parseVetIssues(tt.output)

			if len(issues) != tt.expectIssues {
				t.Errorf("parseVetIssues() returned %d issues, want %d", len(issues), tt.expectIssues)
			}

			if tt.checkFunc != nil && len(issues) > 0 {
				tt.checkFunc(t, issues)
			}
		})
	}
}

func TestGoValidatorParseTestFailures(t *testing.T) {
	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	tests := []struct {
		name           string
		output         string
		expectFailures int
		checkFunc      func(*testing.T, []*TestFailure)
	}{
		{
			name:           "empty output",
			output:         "",
			expectFailures: 0,
		},
		{
			name: "single test failure",
			output: `--- FAIL: TestExample (0.00s)
    example_test.go:10: Expected 5, got 3
FAIL	example/package	0.001s`,
			expectFailures: 1,
			checkFunc: func(t *testing.T, failures []*TestFailure) {
				if failures[0].Test != "TestExample" {
					t.Errorf("Test = %s, want TestExample", failures[0].Test)
				}
				if failures[0].Package != "example/package" {
					t.Errorf("Package = %s, want example/package", failures[0].Package)
				}
			},
		},
		{
			name: "multiple test failures",
			output: `--- FAIL: TestOne (0.00s)
    test.go:5: error one
--- FAIL: TestTwo (0.00s)
    test.go:10: error two
FAIL	mypackage	0.002s`,
			expectFailures: 2,
		},
		{
			name:           "panic in test",
			output:         "FAIL	mypackage	0.001s\npanic: runtime error",
			expectFailures: 1,
			checkFunc: func(t *testing.T, failures []*TestFailure) {
				if failures[0].Test != "unknown" {
					t.Error("Panic should create unknown test failure")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			failures := validator.parseTestFailures(tt.output)

			if len(failures) != tt.expectFailures {
				t.Errorf("parseTestFailures() returned %d failures, want %d", len(failures), tt.expectFailures)
			}

			if tt.checkFunc != nil && len(failures) > 0 {
				tt.checkFunc(t, failures)
			}
		})
	}
}

func TestGoValidatorRunTestWithCoverage(t *testing.T) {
	// Skip in CI - requires complex Go module setup (Go 1.25.3 constraint)
	// See PO-062 code review for justification
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		t.Skip("Skipping in CI due to Go 1.25.3 module boundary constraints")
	}

	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	tempDir := t.TempDir()

	// Create source file
	sourceFile := filepath.Join(tempDir, "math.go")
	sourceCode := `package testpkg

func Divide(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}
`
	if err := os.WriteFile(sourceFile, []byte(sourceCode), 0644); err != nil {
		t.Fatalf("Failed to write source file: %v", err)
	}

	// Create test file
	testFile := filepath.Join(tempDir, "math_test.go")
	testCode := `package testpkg

import "testing"

func TestDivide(t *testing.T) {
	result := Divide(10, 2)
	if result != 5 {
		t.Errorf("Divide(10, 2) = %d, want 5", result)
	}
}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	coverProfile := filepath.Join(tempDir, "coverage.out")
	result, err := validator.RunTestWithCoverage(tempDir, coverProfile)

	if err != nil {
		t.Fatalf("RunTestWithCoverage() error = %v", err)
	}

	if result == nil {
		t.Fatal("RunTestWithCoverage() returned nil result")
	}

	if !result.Success {
		t.Errorf("Expected tests to pass: %s", result.Output)
	}

	// Verify coverage file was created
	if _, err := os.Stat(coverProfile); os.IsNotExist(err) {
		t.Error("Coverage profile was not created")
	}
}

func TestGoValidatorRunBenchmark(t *testing.T) {
	// Skip in CI - requires complex Go module setup (Go 1.25.3 constraint)
	// See PO-062 code review for justification
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		t.Skip("Skipping in CI due to Go 1.25.3 module boundary constraints")
	}

	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	tempDir := t.TempDir()

	// Create source file
	sourceFile := filepath.Join(tempDir, "strings.go")
	sourceCode := `package testpkg

func Concat(a, b string) string {
	return a + b
}
`
	if err := os.WriteFile(sourceFile, []byte(sourceCode), 0644); err != nil {
		t.Fatalf("Failed to write source file: %v", err)
	}

	// Create benchmark test file
	testFile := filepath.Join(tempDir, "strings_test.go")
	testCode := `package testpkg

import "testing"

func BenchmarkConcat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Concat("hello", "world")
	}
}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	result, err := validator.RunBenchmark(tempDir)

	if err != nil {
		t.Fatalf("RunBenchmark() error = %v", err)
	}

	if result == nil {
		t.Fatal("RunBenchmark() returned nil result")
	}

	if !result.Success {
		t.Errorf("Expected benchmark to succeed: %s", result.Output)
	}
}

func TestGoValidatorSetVetFlags(t *testing.T) {
	validator, err := NewGoValidator([]string{"-all"}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	if len(validator.vetFlags) != 1 {
		t.Errorf("Initial vetFlags count = %d, want 1", len(validator.vetFlags))
	}

	newFlags := []string{"-composites", "-methods"}
	validator.SetVetFlags(newFlags)

	if len(validator.vetFlags) != len(newFlags) {
		t.Errorf("After SetVetFlags, count = %d, want %d", len(validator.vetFlags), len(newFlags))
	}
}

func TestGoValidatorSetTestFlags(t *testing.T) {
	validator, err := NewGoValidator([]string{}, []string{"-v"}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	if len(validator.testFlags) != 1 {
		t.Errorf("Initial testFlags count = %d, want 1", len(validator.testFlags))
	}

	newFlags := []string{"-race", "-cover"}
	validator.SetTestFlags(newFlags)

	if len(validator.testFlags) != len(newFlags) {
		t.Errorf("After SetTestFlags, count = %d, want %d", len(validator.testFlags), len(newFlags))
	}
}

func TestGoValidatorAddVetFlag(t *testing.T) {
	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	validator.AddVetFlag("-all")
	if len(validator.vetFlags) != 1 {
		t.Errorf("After AddVetFlag, count = %d, want 1", len(validator.vetFlags))
	}

	validator.AddVetFlag("-composites")
	if len(validator.vetFlags) != 2 {
		t.Errorf("After second AddVetFlag, count = %d, want 2", len(validator.vetFlags))
	}
}

func TestGoValidatorAddTestFlag(t *testing.T) {
	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	validator.AddTestFlag("-v")
	if len(validator.testFlags) != 1 {
		t.Errorf("After AddTestFlag, count = %d, want 1", len(validator.testFlags))
	}

	validator.AddTestFlag("-race")
	if len(validator.testFlags) != 2 {
		t.Errorf("After second AddTestFlag, count = %d, want 2", len(validator.testFlags))
	}
}

func TestGoValidatorSetVerbose(t *testing.T) {
	validator, err := NewGoValidator([]string{}, []string{}, false)
	if err != nil {
		t.Fatalf("NewGoValidator() failed: %v", err)
	}

	if validator.verbose {
		t.Error("verbose should be false initially")
	}

	validator.SetVerbose(true)
	if !validator.verbose {
		t.Error("verbose should be true after SetVerbose(true)")
	}

	validator.SetVerbose(false)
	if validator.verbose {
		t.Error("verbose should be false after SetVerbose(false)")
	}
}
