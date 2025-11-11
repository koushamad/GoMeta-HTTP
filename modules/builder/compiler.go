package builder

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/kousha/gometa/errors"
)

// GoCompiler implements the Compiler interface using the Go toolchain
type GoCompiler struct {
	// goBinary is the path to the go binary
	goBinary string
	// flags are additional flags to pass to go build
	flags []string
	// verbose enables verbose output
	verbose bool
}

// NewGoCompiler creates a new Go compiler
func NewGoCompiler(flags []string, verbose bool) (*GoCompiler, error) {
	// Find go binary
	goBinary, err := exec.LookPath("go")
	if err != nil {
		return nil, errors.WrapInternal(err, "go binary not found in PATH").
			WithModule("builder").
			WithOperation("NewGoCompiler")
	}

	return &GoCompiler{
		goBinary: goBinary,
		flags:    flags,
		verbose:  verbose,
	}, nil
}

// Compile compiles the code at the given path
func (c *GoCompiler) Compile(path string) (*ValidationResult, error) {
	startTime := time.Now()

	// Build command arguments
	args := []string{"build"}
	args = append(args, c.flags...)
	args = append(args, path)

	// Execute go build
	cmd := exec.Command(c.goBinary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if c.verbose {
		fmt.Printf("Executing: %s %s\n", c.goBinary, strings.Join(args, " "))
	}

	err := cmd.Run()
	duration := time.Since(startTime)

	// Create validation result
	result := &ValidationResult{
		Level:         ValidationSyntax,
		Success:       err == nil,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      duration,
		Output:        stdout.String() + stderr.String(),
	}

	// Parse errors if compilation failed
	if err != nil {
		errors := c.parseCompileErrors(stderr.String())
		result.CompileErrors = errors
		return result, nil // Return result, not error (errors are in result)
	}

	return result, nil
}

// GetVersion returns the Go compiler version
func (c *GoCompiler) GetVersion() (string, error) {
	cmd := exec.Command(c.goBinary, "version")
	output, err := cmd.Output()
	if err != nil {
		return "", errors.WrapInternal(err, "failed to get go version").
			WithModule("builder").
			WithOperation("GetVersion")
	}

	return strings.TrimSpace(string(output)), nil
}

// parseCompileErrors parses compilation errors from go build output
func (c *GoCompiler) parseCompileErrors(output string) []*CompileError {
	errors := []*CompileError{}

	// Regular expression to match Go compiler errors
	// Format: file.go:line:column: error message
	errorRegex := regexp.MustCompile(`^(.+?):(\d+):(\d+):\s*(.+)$`)

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := errorRegex.FindStringSubmatch(line)
		if len(matches) == 5 {
			lineNum, _ := strconv.Atoi(matches[2])
			colNum, _ := strconv.Atoi(matches[3])

			errors = append(errors, &CompileError{
				File:    matches[1],
				Line:    lineNum,
				Column:  colNum,
				Message: matches[4],
			})
		} else if strings.Contains(line, "error") || strings.Contains(line, "undefined") {
			// Fallback for errors that don't match the standard format
			errors = append(errors, &CompileError{
				File:    "",
				Line:    0,
				Column:  0,
				Message: line,
			})
		}
	}

	return errors
}

// CompileSyntaxOnly performs a syntax-only check (go build -o /dev/null)
func (c *GoCompiler) CompileSyntaxOnly(path string) (*ValidationResult, error) {
	startTime := time.Now()

	// Build command arguments for syntax-only check
	args := []string{"build", "-o", "/dev/null"}
	args = append(args, c.flags...)
	args = append(args, path)

	// Execute go build
	cmd := exec.Command(c.goBinary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if c.verbose {
		fmt.Printf("Executing: %s %s\n", c.goBinary, strings.Join(args, " "))
	}

	err := cmd.Run()
	duration := time.Since(startTime)

	// Create validation result
	result := &ValidationResult{
		Level:         ValidationSyntax,
		Success:       err == nil,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      duration,
		Output:        stdout.String() + stderr.String(),
	}

	// Parse errors if compilation failed
	if err != nil {
		errors := c.parseCompileErrors(stderr.String())
		result.CompileErrors = errors
	}

	return result, nil
}

// CompilePackage compiles a specific Go package
func (c *GoCompiler) CompilePackage(pkgPath string) (*ValidationResult, error) {
	startTime := time.Now()

	// Build command arguments
	args := []string{"build"}
	args = append(args, c.flags...)
	args = append(args, pkgPath)

	// Execute go build
	cmd := exec.Command(c.goBinary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if c.verbose {
		fmt.Printf("Executing: %s %s\n", c.goBinary, strings.Join(args, " "))
	}

	err := cmd.Run()
	duration := time.Since(startTime)

	// Create validation result
	result := &ValidationResult{
		Level:         ValidationSyntax,
		Success:       err == nil,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      duration,
		Output:        stdout.String() + stderr.String(),
	}

	// Parse errors if compilation failed
	if err != nil {
		errors := c.parseCompileErrors(stderr.String())
		result.CompileErrors = errors
	}

	return result, nil
}

// CompileWithOutput compiles and produces an output binary
func (c *GoCompiler) CompileWithOutput(path string, outputPath string) (*ValidationResult, error) {
	startTime := time.Now()

	// Build command arguments
	args := []string{"build", "-o", outputPath}
	args = append(args, c.flags...)
	args = append(args, path)

	// Execute go build
	cmd := exec.Command(c.goBinary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Set working directory to current directory
	// This ensures go build runs in the project directory
	wd, wdErr := os.Getwd()
	if wdErr == nil {
		cmd.Dir = wd
	}

	if c.verbose {
		fmt.Printf("Executing: %s %s\n", c.goBinary, strings.Join(args, " "))
	}

	err := cmd.Run()
	duration := time.Since(startTime)

	// Create validation result
	result := &ValidationResult{
		Level:         ValidationSyntax,
		Success:       err == nil,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      duration,
		Output:        stdout.String() + stderr.String(),
	}

	// Parse errors if compilation failed
	if err != nil {
		errors := c.parseCompileErrors(stderr.String())
		result.CompileErrors = errors
	}

	return result, nil
}

// SetFlags updates the compiler flags
func (c *GoCompiler) SetFlags(flags []string) {
	c.flags = flags
}

// AddFlag adds a single compiler flag
func (c *GoCompiler) AddFlag(flag string) {
	c.flags = append(c.flags, flag)
}

// SetVerbose enables or disables verbose output
func (c *GoCompiler) SetVerbose(verbose bool) {
	c.verbose = verbose
}

// RunModTidy runs go mod tidy to resolve and update dependencies
func (c *GoCompiler) RunModTidy() error {
	cmd := exec.Command(c.goBinary, "mod", "tidy")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if c.verbose {
		fmt.Printf("Executing: %s mod tidy\n", c.goBinary)
	}

	if err := cmd.Run(); err != nil {
		return errors.WrapInternal(err, "go mod tidy failed").
			WithContext("output", stderr.String()).
			WithModule("builder").
			WithOperation("RunModTidy")
	}

	return nil
}

// RunModDownload runs go mod download to download all dependencies
func (c *GoCompiler) RunModDownload() error {
	cmd := exec.Command(c.goBinary, "mod", "download")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if c.verbose {
		fmt.Printf("Executing: %s mod download\n", c.goBinary)
	}

	if err := cmd.Run(); err != nil {
		return errors.WrapInternal(err, "go mod download failed").
			WithContext("output", stderr.String()).
			WithModule("builder").
			WithOperation("RunModDownload")
	}

	return nil
}
