package builder

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/kousha/gometa/errors"
)

// GoValidator implements the Validator interface using Go tools
type GoValidator struct {
	// goBinary is the path to the go binary
	goBinary string
	// vetFlags are additional flags to pass to go vet
	vetFlags []string
	// testFlags are additional flags to pass to go test
	testFlags []string
	// verbose enables verbose output
	verbose bool
}

// NewGoValidator creates a new Go validator
func NewGoValidator(vetFlags, testFlags []string, verbose bool) (*GoValidator, error) {
	// Find go binary
	goBinary, err := exec.LookPath("go")
	if err != nil {
		return nil, errors.WrapInternal(err, "go binary not found in PATH").
			WithModule("builder").
			WithOperation("NewGoValidator")
	}

	return &GoValidator{
		goBinary:  goBinary,
		vetFlags:  vetFlags,
		testFlags: testFlags,
		verbose:   verbose,
	}, nil
}

// Validate validates code at the given path with the specified level
func (v *GoValidator) Validate(path string, level ValidationLevel) (*ValidationResult, error) {
	switch level {
	case ValidationNone:
		// No validation
		return &ValidationResult{
			Level:         ValidationNone,
			Success:       true,
			CompileErrors: []*CompileError{},
			VetIssues:     []*VetIssue{},
			TestFailures:  []*TestFailure{},
			Duration:      0,
		}, nil

	case ValidationSyntax:
		// Just compilation check (handled by compiler)
		return &ValidationResult{
			Level:         ValidationSyntax,
			Success:       true,
			CompileErrors: []*CompileError{},
			VetIssues:     []*VetIssue{},
			TestFailures:  []*TestFailure{},
			Duration:      0,
			Output:        "syntax validation delegated to compiler",
		}, nil

	case ValidationVet:
		// Run go vet
		return v.RunVet(path)

	case ValidationTest:
		// Run go test
		return v.RunTests(path)

	default:
		return nil, errors.NewInvalidInput("validation level", "unknown validation level").
			WithContext("level", level).
			WithModule("builder").
			WithOperation("Validate")
	}
}

// RunVet runs go vet on the code
func (v *GoValidator) RunVet(path string) (*ValidationResult, error) {
	startTime := time.Now()

	// Build command arguments
	args := []string{"vet"}
	args = append(args, v.vetFlags...)
	args = append(args, path)

	// Execute go vet
	cmd := exec.Command(v.goBinary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if v.verbose {
		fmt.Printf("Executing: %s %s\n", v.goBinary, strings.Join(args, " "))
	}

	err := cmd.Run()
	duration := time.Since(startTime)

	// Create validation result
	result := &ValidationResult{
		Level:         ValidationVet,
		Success:       err == nil,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      duration,
		Output:        stdout.String() + stderr.String(),
	}

	// Parse vet issues if there were any
	if err != nil || stderr.Len() > 0 {
		issues := v.parseVetIssues(stderr.String())
		result.VetIssues = issues
		// vet issues are warnings, not hard failures
		result.Success = len(issues) == 0
	}

	return result, nil
}

// RunTests runs go test on the code
func (v *GoValidator) RunTests(path string) (*ValidationResult, error) {
	startTime := time.Now()

	// Build command arguments
	args := []string{"test"}
	args = append(args, v.testFlags...)
	args = append(args, path)

	// Execute go test
	cmd := exec.Command(v.goBinary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if v.verbose {
		fmt.Printf("Executing: %s %s\n", v.goBinary, strings.Join(args, " "))
	}

	err := cmd.Run()
	duration := time.Since(startTime)

	// Create validation result
	result := &ValidationResult{
		Level:         ValidationTest,
		Success:       err == nil,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      duration,
		Output:        stdout.String() + stderr.String(),
	}

	// Parse test failures if there were any
	if err != nil {
		failures := v.parseTestFailures(stdout.String() + stderr.String())
		result.TestFailures = failures
	}

	return result, nil
}

// parseVetIssues parses issues from go vet output
func (v *GoValidator) parseVetIssues(output string) []*VetIssue {
	issues := []*VetIssue{}

	// Regular expression to match go vet output
	// Format: file.go:line:column: message
	vetRegex := regexp.MustCompile(`^(.+?):(\d+):(?:\d+:)?\s*(.+)$`)

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := vetRegex.FindStringSubmatch(line)
		if len(matches) >= 4 {
			lineNum, _ := strconv.Atoi(matches[2])

			issues = append(issues, &VetIssue{
				File:     matches[1],
				Line:     lineNum,
				Message:  matches[3],
				Severity: "warning",
			})
		} else if strings.Contains(line, "warning") || strings.Contains(line, "suspicious") {
			// Fallback for issues that don't match the standard format
			issues = append(issues, &VetIssue{
				File:     "",
				Line:     0,
				Message:  line,
				Severity: "warning",
			})
		}
	}

	return issues
}

// parseTestFailures parses test failures from go test output
func (v *GoValidator) parseTestFailures(output string) []*TestFailure {
	failures := []*TestFailure{}

	// Regular expression to match test failures
	// Format: --- FAIL: TestName (duration)
	failRegex := regexp.MustCompile(`--- FAIL:\s+(\S+)\s+\([\d.]+s\)`)

	// Also match package failure line
	// Format: FAIL	package/name	duration
	pkgRegex := regexp.MustCompile(`^FAIL\s+(\S+)\s+[\d.]+s`)

	lines := strings.Split(output, "\n")
	var currentPackage string
	var currentTest string
	var currentOutput []string

	for _, line := range lines {
		// Check for package failure
		pkgMatches := pkgRegex.FindStringSubmatch(line)
		if len(pkgMatches) == 2 {
			currentPackage = pkgMatches[1]
			continue
		}

		// Check for test failure
		failMatches := failRegex.FindStringSubmatch(line)
		if len(failMatches) == 2 {
			// Save previous test failure if any
			if currentTest != "" {
				failures = append(failures, &TestFailure{
					Package: currentPackage,
					Test:    currentTest,
					Message: strings.Join(currentOutput, "\n"),
					Output:  strings.Join(currentOutput, "\n"),
				})
			}

			// Start new failure
			currentTest = failMatches[1]
			currentOutput = []string{}
			continue
		}

		// Collect output for current test
		if currentTest != "" && strings.TrimSpace(line) != "" {
			currentOutput = append(currentOutput, line)
		}
	}

	// Save last test failure if any
	if currentTest != "" {
		failures = append(failures, &TestFailure{
			Package: currentPackage,
			Test:    currentTest,
			Message: strings.Join(currentOutput, "\n"),
			Output:  strings.Join(currentOutput, "\n"),
		})
	}

	// If no structured failures found but tests failed, create generic failure
	if len(failures) == 0 && (strings.Contains(output, "FAIL") || strings.Contains(output, "panic")) {
		failures = append(failures, &TestFailure{
			Package: currentPackage,
			Test:    "unknown",
			Message: "test execution failed",
			Output:  output,
		})
	}

	return failures
}

// RunTestWithCoverage runs go test with coverage
func (v *GoValidator) RunTestWithCoverage(path string, coverprofile string) (*ValidationResult, error) {
	startTime := time.Now()

	// Build command arguments
	args := []string{"test", "-coverprofile=" + coverprofile}
	args = append(args, v.testFlags...)
	args = append(args, path)

	// Execute go test
	cmd := exec.Command(v.goBinary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if v.verbose {
		fmt.Printf("Executing: %s %s\n", v.goBinary, strings.Join(args, " "))
	}

	err := cmd.Run()
	duration := time.Since(startTime)

	// Create validation result
	result := &ValidationResult{
		Level:         ValidationTest,
		Success:       err == nil,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      duration,
		Output:        stdout.String() + stderr.String(),
	}

	// Parse test failures if there were any
	if err != nil {
		failures := v.parseTestFailures(stdout.String() + stderr.String())
		result.TestFailures = failures
	}

	return result, nil
}

// RunBenchmark runs go test with benchmarks
func (v *GoValidator) RunBenchmark(path string) (*ValidationResult, error) {
	startTime := time.Now()

	// Build command arguments
	args := []string{"test", "-bench=."}
	args = append(args, v.testFlags...)
	args = append(args, path)

	// Execute go test
	cmd := exec.Command(v.goBinary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if v.verbose {
		fmt.Printf("Executing: %s %s\n", v.goBinary, strings.Join(args, " "))
	}

	err := cmd.Run()
	duration := time.Since(startTime)

	// Create validation result
	result := &ValidationResult{
		Level:         ValidationTest,
		Success:       err == nil,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      duration,
		Output:        stdout.String() + stderr.String(),
	}

	// Parse failures if there were any
	if err != nil {
		failures := v.parseTestFailures(stdout.String() + stderr.String())
		result.TestFailures = failures
	}

	return result, nil
}

// SetVetFlags updates the vet flags
func (v *GoValidator) SetVetFlags(flags []string) {
	v.vetFlags = flags
}

// SetTestFlags updates the test flags
func (v *GoValidator) SetTestFlags(flags []string) {
	v.testFlags = flags
}

// AddVetFlag adds a single vet flag
func (v *GoValidator) AddVetFlag(flag string) {
	v.vetFlags = append(v.vetFlags, flag)
}

// AddTestFlag adds a single test flag
func (v *GoValidator) AddTestFlag(flag string) {
	v.testFlags = append(v.testFlags, flag)
}

// SetVerbose enables or disables verbose output
func (v *GoValidator) SetVerbose(verbose bool) {
	v.verbose = verbose
}
