package builder

import (
	"fmt"
	"time"
)

// ValidationLevel defines the level of validation to perform on generated code
type ValidationLevel int

const (
	// ValidationNone performs no validation (compilation only)
	ValidationNone ValidationLevel = iota
	// ValidationSyntax performs syntax checking only (go build)
	ValidationSyntax
	// ValidationVet performs static analysis with go vet
	ValidationVet
	// ValidationTest runs go test to verify generated test files
	ValidationTest
)

// String returns the string representation of ValidationLevel
func (v ValidationLevel) String() string {
	switch v {
	case ValidationNone:
		return "none"
	case ValidationSyntax:
		return "syntax"
	case ValidationVet:
		return "vet"
	case ValidationTest:
		return "test"
	default:
		return "unknown"
	}
}

// BuildStrategy defines how to build generated code
type BuildStrategy int

const (
	// StrategyUnified builds all generated code as a single unit
	StrategyUnified BuildStrategy = iota
	// StrategyPerTarget builds each target (model, handler, etc.) separately
	StrategyPerTarget
)

// String returns the string representation of BuildStrategy
func (s BuildStrategy) String() string {
	switch s {
	case StrategyUnified:
		return "unified"
	case StrategyPerTarget:
		return "per-target"
	default:
		return "unknown"
	}
}

// BuildTarget represents a specific build target (e.g., models, handlers)
type BuildTarget struct {
	// Name is the target identifier (e.g., "models", "handlers")
	Name string
	// Path is the relative path to the target directory
	Path string
	// Package is the Go package name for this target
	Package string
	// Enabled indicates if this target should be built
	Enabled bool
}

// CompileError represents a compilation error from go build
type CompileError struct {
	// File is the source file where the error occurred
	File string
	// Line is the line number where the error occurred
	Line int
	// Column is the column number where the error occurred
	Column int
	// Message is the error message from the compiler
	Message string
	// Code is the relevant code snippet (optional)
	Code string
}

// Error implements the error interface
func (e *CompileError) Error() string {
	if e.Line > 0 && e.Column > 0 {
		return fmt.Sprintf("%s:%d:%d: %s", e.File, e.Line, e.Column, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.File, e.Message)
}

// VetIssue represents a static analysis issue from go vet
type VetIssue struct {
	// File is the source file where the issue was found
	File string
	// Line is the line number where the issue was found
	Line int
	// Message is the warning/error message from go vet
	Message string
	// Severity indicates the severity level (warning, error)
	Severity string
}

// TestFailure represents a failed test case
type TestFailure struct {
	// Package is the package containing the failed test
	Package string
	// Test is the name of the failed test function
	Test string
	// Message is the failure message
	Message string
	// Output is the full test output
	Output string
}

// ValidationResult represents the result of code validation
type ValidationResult struct {
	// Level is the validation level that was performed
	Level ValidationLevel
	// Success indicates if validation passed
	Success bool
	// CompileErrors contains compilation errors (if any)
	CompileErrors []*CompileError
	// VetIssues contains static analysis issues (if any)
	VetIssues []*VetIssue
	// TestFailures contains test failures (if any)
	TestFailures []*TestFailure
	// Duration is how long validation took
	Duration time.Duration
	// Output is the raw output from validation commands
	Output string
}

// HasErrors returns true if there are any errors
func (v *ValidationResult) HasErrors() bool {
	return len(v.CompileErrors) > 0 || len(v.TestFailures) > 0
}

// HasWarnings returns true if there are any warnings
func (v *ValidationResult) HasWarnings() bool {
	return len(v.VetIssues) > 0
}

// ErrorCount returns the total number of errors
func (v *ValidationResult) ErrorCount() int {
	return len(v.CompileErrors) + len(v.TestFailures)
}

// WarningCount returns the total number of warnings
func (v *ValidationResult) WarningCount() int {
	return len(v.VetIssues)
}

// BuildResult represents the result of a build operation
type BuildResult struct {
	// Target is the build target (or "unified" for unified builds)
	Target string
	// Success indicates if the build was successful
	Success bool
	// Compiled indicates if compilation succeeded
	Compiled bool
	// Validated indicates if validation succeeded
	Validated bool
	// ArtifactPath is the path to the generated artifact (if any)
	ArtifactPath string
	// ValidationResult contains validation details
	ValidationResult *ValidationResult
	// Duration is the total build duration
	Duration time.Duration
	// StartTime is when the build started
	StartTime time.Time
	// EndTime is when the build completed
	EndTime time.Time
	// Error is the error that occurred (if any)
	Error error
	// Metadata contains additional build metadata
	Metadata map[string]interface{}
}

// NewBuildResult creates a new successful BuildResult
func NewBuildResult(target string, artifactPath string, validationResult *ValidationResult, duration time.Duration) *BuildResult {
	now := time.Now()
	return &BuildResult{
		Target:           target,
		Success:          true,
		Compiled:         true,
		Validated:        validationResult != nil && validationResult.Success,
		ArtifactPath:     artifactPath,
		ValidationResult: validationResult,
		Duration:         duration,
		StartTime:        now.Add(-duration),
		EndTime:          now,
		Metadata:         make(map[string]interface{}),
	}
}

// NewBuildError creates a new failed BuildResult
func NewBuildError(target string, err error, duration time.Duration) *BuildResult {
	now := time.Now()
	return &BuildResult{
		Target:    target,
		Success:   false,
		Compiled:  false,
		Validated: false,
		Error:     err,
		Duration:  duration,
		StartTime: now.Add(-duration),
		EndTime:   now,
		Metadata:  make(map[string]interface{}),
	}
}

// ArtifactMetadata contains metadata about a build artifact
type ArtifactMetadata struct {
	// Target is the build target
	Target string
	// Version is the artifact version
	Version string
	// Timestamp is when the artifact was created
	Timestamp time.Time
	// Hash is the SHA-256 hash of the artifact
	Hash string
	// Size is the artifact size in bytes
	Size int64
	// BuildDuration is how long the build took
	BuildDuration time.Duration
	// ValidationLevel is the validation level used
	ValidationLevel ValidationLevel
	// GoVersion is the Go version used to build
	GoVersion string
	// Platform is the target platform (GOOS/GOARCH)
	Platform string
	// Extra contains additional custom metadata
	Extra map[string]interface{}
}

// BuildStats tracks statistics across multiple builds
type BuildStats struct {
	// TotalBuilds is the total number of builds attempted
	TotalBuilds int
	// SuccessfulBuilds is the number of successful builds
	SuccessfulBuilds int
	// FailedBuilds is the number of failed builds
	FailedBuilds int
	// TotalCompileErrors is the total number of compilation errors
	TotalCompileErrors int
	// TotalVetIssues is the total number of vet issues
	TotalVetIssues int
	// TotalTestFailures is the total number of test failures
	TotalTestFailures int
	// TotalDuration is the total time spent building
	TotalDuration time.Duration
	// AverageDuration is the average build duration
	AverageDuration time.Duration
}

// SuccessRate returns the build success rate as a percentage
func (s *BuildStats) SuccessRate() float64 {
	if s.TotalBuilds == 0 {
		return 0.0
	}
	return float64(s.SuccessfulBuilds) / float64(s.TotalBuilds) * 100.0
}

// UpdateAverageDuration recalculates the average duration
func (s *BuildStats) UpdateAverageDuration() {
	if s.TotalBuilds > 0 {
		s.AverageDuration = s.TotalDuration / time.Duration(s.TotalBuilds)
	}
}

// Compiler defines the interface for code compilation
type Compiler interface {
	// Compile compiles the code at the given path
	Compile(path string) (*ValidationResult, error)
	// CompileWithOutput compiles and produces an output binary
	CompileWithOutput(path string, outputPath string) (*ValidationResult, error)
	// GetVersion returns the compiler version
	GetVersion() (string, error)
	// RunModTidy runs go mod tidy to resolve dependencies
	RunModTidy() error
	// RunModDownload runs go mod download to download dependencies
	RunModDownload() error
}

// Validator defines the interface for code validation
type Validator interface {
	// Validate validates code at the given path with the specified level
	Validate(path string, level ValidationLevel) (*ValidationResult, error)
	// RunVet runs go vet on the code
	RunVet(path string) (*ValidationResult, error)
	// RunTests runs go test on the code
	RunTests(path string) (*ValidationResult, error)
}

// ArtifactManager defines the interface for artifact management
type ArtifactManager interface {
	// Store stores an artifact with metadata
	Store(artifactPath string, metadata *ArtifactMetadata) error
	// Get retrieves an artifact by target and version
	Get(target string, version string) (string, error)
	// List lists all artifacts for a target
	List(target string) ([]*ArtifactMetadata, error)
	// Delete deletes an artifact
	Delete(target string, version string) error
	// GetMetadata retrieves artifact metadata
	GetMetadata(target string, version string) (*ArtifactMetadata, error)
}
