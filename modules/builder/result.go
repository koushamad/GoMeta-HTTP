package builder

import (
	"fmt"
	"strings"
	"time"
)

// BuildReport contains a summary of all build results
type BuildReport struct {
	// TotalTargets is the total number of targets attempted
	TotalTargets int
	// SuccessfulTargets is the number of successfully built targets
	SuccessfulTargets int
	// FailedTargets is the number of failed targets
	FailedTargets int
	// TotalDuration is the total build duration
	TotalDuration time.Duration
	// StartTime is when the build started
	StartTime time.Time
	// EndTime is when the build completed
	EndTime time.Time
	// Results contains all build results
	Results []*BuildResult
	// Stats contains aggregated statistics
	Stats *BuildStats
}

// NewBuildReport creates a new build report
func NewBuildReport(results []*BuildResult, startTime, endTime time.Time) *BuildReport {
	report := &BuildReport{
		TotalTargets:      len(results),
		SuccessfulTargets: 0,
		FailedTargets:     0,
		TotalDuration:     endTime.Sub(startTime),
		StartTime:         startTime,
		EndTime:           endTime,
		Results:           results,
		Stats:             &BuildStats{},
	}

	// Calculate stats
	for _, result := range results {
		if result.Success {
			report.SuccessfulTargets++
			report.Stats.SuccessfulBuilds++
		} else {
			report.FailedTargets++
			report.Stats.FailedBuilds++
		}

		report.Stats.TotalBuilds++
		report.Stats.TotalDuration += result.Duration

		if result.ValidationResult != nil {
			report.Stats.TotalCompileErrors += len(result.ValidationResult.CompileErrors)
			report.Stats.TotalVetIssues += len(result.ValidationResult.VetIssues)
			report.Stats.TotalTestFailures += len(result.ValidationResult.TestFailures)
		}
	}

	report.Stats.UpdateAverageDuration()

	return report
}

// SuccessRate returns the build success rate as a percentage
func (r *BuildReport) SuccessRate() float64 {
	if r.TotalTargets == 0 {
		return 0.0
	}
	return float64(r.SuccessfulTargets) / float64(r.TotalTargets) * 100.0
}

// HasFailures returns true if any builds failed
func (r *BuildReport) HasFailures() bool {
	return r.FailedTargets > 0
}

// GetSuccessful returns all successful build results
func (r *BuildReport) GetSuccessful() []*BuildResult {
	successful := []*BuildResult{}
	for _, result := range r.Results {
		if result.Success {
			successful = append(successful, result)
		}
	}
	return successful
}

// GetFailed returns all failed build results
func (r *BuildReport) GetFailed() []*BuildResult {
	failed := []*BuildResult{}
	for _, result := range r.Results {
		if !result.Success {
			failed = append(failed, result)
		}
	}
	return failed
}

// Summary returns a human-readable summary of the build
func (r *BuildReport) Summary() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Build Summary:\n"))
	sb.WriteString(fmt.Sprintf("  Total Targets: %d\n", r.TotalTargets))
	sb.WriteString(fmt.Sprintf("  Successful: %d\n", r.SuccessfulTargets))
	sb.WriteString(fmt.Sprintf("  Failed: %d\n", r.FailedTargets))
	sb.WriteString(fmt.Sprintf("  Success Rate: %.1f%%\n", r.SuccessRate()))
	sb.WriteString(fmt.Sprintf("  Total Duration: %v\n", r.TotalDuration))
	sb.WriteString(fmt.Sprintf("  Average Duration: %v\n", r.Stats.AverageDuration))

	if r.Stats.TotalCompileErrors > 0 {
		sb.WriteString(fmt.Sprintf("  Compile Errors: %d\n", r.Stats.TotalCompileErrors))
	}
	if r.Stats.TotalVetIssues > 0 {
		sb.WriteString(fmt.Sprintf("  Vet Issues: %d\n", r.Stats.TotalVetIssues))
	}
	if r.Stats.TotalTestFailures > 0 {
		sb.WriteString(fmt.Sprintf("  Test Failures: %d\n", r.Stats.TotalTestFailures))
	}

	return sb.String()
}

// DetailedSummary returns a detailed summary including per-target results
func (r *BuildReport) DetailedSummary() string {
	var sb strings.Builder

	sb.WriteString(r.Summary())
	sb.WriteString("\nTarget Results:\n")

	for _, result := range r.Results {
		status := "✓"
		if !result.Success {
			status = "✗"
		}

		sb.WriteString(fmt.Sprintf("  %s %s (%v)\n", status, result.Target, result.Duration))

		if !result.Success && result.Error != nil {
			sb.WriteString(fmt.Sprintf("      Error: %v\n", result.Error))
		}

		if result.ValidationResult != nil {
			if len(result.ValidationResult.CompileErrors) > 0 {
				sb.WriteString(fmt.Sprintf("      Compile Errors: %d\n", len(result.ValidationResult.CompileErrors)))
			}
			if len(result.ValidationResult.VetIssues) > 0 {
				sb.WriteString(fmt.Sprintf("      Vet Issues: %d\n", len(result.ValidationResult.VetIssues)))
			}
			if len(result.ValidationResult.TestFailures) > 0 {
				sb.WriteString(fmt.Sprintf("      Test Failures: %d\n", len(result.ValidationResult.TestFailures)))
			}
		}
	}

	return sb.String()
}

// ErrorSummary returns a summary of all errors
func (r *BuildReport) ErrorSummary() string {
	var sb strings.Builder
	hasAnyErrors := false
	hasCompileErrors := false
	hasVetIssues := false
	hasTestFailures := false

	// Check for errors in any result (regardless of Success flag)
	for _, result := range r.Results {
		// Build error (only if explicitly set)
		if result.Error != nil {
			hasAnyErrors = true
			if !r.HasFailures() {
				sb.WriteString("Build Errors:\n")
			}
			if sb.Len() == 0 {
				sb.WriteString("Build Errors:\n")
			}
			sb.WriteString(fmt.Sprintf("\n%s:\n", result.Target))
			sb.WriteString(fmt.Sprintf("  Build Error: %v\n", result.Error))
		}

		// Validation errors
		if result.ValidationResult != nil {
			// Compile errors
			if len(result.ValidationResult.CompileErrors) > 0 {
				hasAnyErrors = true
				hasCompileErrors = true
			}

			// Vet issues
			if len(result.ValidationResult.VetIssues) > 0 {
				hasAnyErrors = true
				hasVetIssues = true
			}

			// Test failures
			if len(result.ValidationResult.TestFailures) > 0 {
				hasAnyErrors = true
				hasTestFailures = true
			}
		}
	}

	// If no errors at all, return early
	if !hasAnyErrors {
		if r.HasFailures() {
			return "Build failed but no specific errors were recorded\n"
		}
		return "No errors\n"
	}

	// Start building error summary if not already started
	if sb.Len() == 0 {
		sb.WriteString("Build Errors:\n")
	}

	// Output compile errors section
	if hasCompileErrors {
		sb.WriteString("\nCompile Errors:\n")
		for _, result := range r.Results {
			if result.ValidationResult != nil && len(result.ValidationResult.CompileErrors) > 0 {
				for _, err := range result.ValidationResult.CompileErrors {
					sb.WriteString(fmt.Sprintf("  %s\n", err.Error()))
				}
			}
		}
	}

	// Output vet issues section
	if hasVetIssues {
		sb.WriteString("\nVet Issues:\n")
		for _, result := range r.Results {
			if result.ValidationResult != nil && len(result.ValidationResult.VetIssues) > 0 {
				for _, issue := range result.ValidationResult.VetIssues {
					sb.WriteString(fmt.Sprintf("  %s:%d: %s\n", issue.File, issue.Line, issue.Message))
				}
			}
		}
	}

	// Output test failures section
	if hasTestFailures {
		sb.WriteString("\nTest Failures:\n")
		for _, result := range r.Results {
			if result.ValidationResult != nil && len(result.ValidationResult.TestFailures) > 0 {
				for _, failure := range result.ValidationResult.TestFailures {
					sb.WriteString(fmt.Sprintf("  Test %s in %s failed: %s\n", failure.Test, failure.Package, failure.Message))
				}
			}
		}
	}

	return sb.String()
}

// GetResult returns the build result for a specific target
func (r *BuildReport) GetResult(target string) *BuildResult {
	for _, result := range r.Results {
		if result.Target == target {
			return result
		}
	}
	return nil
}

// FormatForLog returns a log-friendly summary
func (r *BuildReport) FormatForLog() map[string]interface{} {
	return map[string]interface{}{
		"total_targets":      r.TotalTargets,
		"successful_targets": r.SuccessfulTargets,
		"failed_targets":     r.FailedTargets,
		"success_rate":       r.SuccessRate(),
		"total_duration":     r.TotalDuration.String(),
		"average_duration":   r.Stats.AverageDuration.String(),
		"compile_errors":     r.Stats.TotalCompileErrors,
		"vet_issues":         r.Stats.TotalVetIssues,
		"test_failures":      r.Stats.TotalTestFailures,
	}
}

// AggregateValidationResult aggregates validation results from all builds
func (r *BuildReport) AggregateValidationResult() *ValidationResult {
	aggregated := &ValidationResult{
		Level:         ValidationNone,
		Success:       true,
		CompileErrors: []*CompileError{},
		VetIssues:     []*VetIssue{},
		TestFailures:  []*TestFailure{},
		Duration:      0,
	}

	for _, result := range r.Results {
		if result.ValidationResult == nil {
			continue
		}

		// Aggregate errors
		aggregated.CompileErrors = append(aggregated.CompileErrors, result.ValidationResult.CompileErrors...)
		aggregated.VetIssues = append(aggregated.VetIssues, result.ValidationResult.VetIssues...)
		aggregated.TestFailures = append(aggregated.TestFailures, result.ValidationResult.TestFailures...)

		// Update success status
		if !result.ValidationResult.Success {
			aggregated.Success = false
		}

		// Update validation level to highest encountered
		if result.ValidationResult.Level > aggregated.Level {
			aggregated.Level = result.ValidationResult.Level
		}

		// Sum durations
		aggregated.Duration += result.ValidationResult.Duration
	}

	return aggregated
}

// ValidationErrorCount returns the total number of validation errors
func (r *BuildReport) ValidationErrorCount() int {
	count := 0
	for _, result := range r.Results {
		if result.ValidationResult != nil {
			count += result.ValidationResult.ErrorCount()
		}
	}
	return count
}

// ValidationWarningCount returns the total number of validation warnings
func (r *BuildReport) ValidationWarningCount() int {
	count := 0
	for _, result := range r.Results {
		if result.ValidationResult != nil {
			count += result.ValidationResult.WarningCount()
		}
	}
	return count
}

// FormatCompileErrors returns formatted compile errors
func FormatCompileErrors(errors []*CompileError) string {
	var sb strings.Builder

	for i, err := range errors {
		if i > 0 {
			sb.WriteString("\n")
		}
		if err.File != "" && err.Line > 0 && err.Column > 0 {
			sb.WriteString(fmt.Sprintf("%s:%d:%d: %s", err.File, err.Line, err.Column, err.Message))
		} else if err.File != "" {
			sb.WriteString(fmt.Sprintf("%s: %s", err.File, err.Message))
		} else {
			sb.WriteString(err.Message)
		}
	}

	return sb.String()
}

// FormatVetIssues returns formatted vet issues
func FormatVetIssues(issues []*VetIssue) string {
	var sb strings.Builder

	for i, issue := range issues {
		if i > 0 {
			sb.WriteString("\n")
		}
		if issue.File != "" && issue.Line > 0 {
			sb.WriteString(fmt.Sprintf("%s:%d: %s (%s)", issue.File, issue.Line, issue.Message, issue.Severity))
		} else if issue.File != "" {
			sb.WriteString(fmt.Sprintf("%s: %s (%s)", issue.File, issue.Message, issue.Severity))
		} else {
			sb.WriteString(fmt.Sprintf("%s (%s)", issue.Message, issue.Severity))
		}
	}

	return sb.String()
}

// FormatTestFailures returns formatted test failures
func FormatTestFailures(failures []*TestFailure) string {
	var sb strings.Builder

	for i, failure := range failures {
		if i > 0 {
			sb.WriteString("\n")
		}
		if failure.Package != "" && failure.Test != "" {
			sb.WriteString(fmt.Sprintf("FAIL: %s.%s\n", failure.Package, failure.Test))
		} else if failure.Test != "" {
			sb.WriteString(fmt.Sprintf("FAIL: %s\n", failure.Test))
		} else {
			sb.WriteString("FAIL: unknown test\n")
		}

		if failure.Message != "" {
			sb.WriteString(fmt.Sprintf("  %s", failure.Message))
		}
	}

	return sb.String()
}
