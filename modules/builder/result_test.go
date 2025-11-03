package builder

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestNewBuildReport(t *testing.T) {
	startTime := time.Now()
	endTime := startTime.Add(5 * time.Second)

	tests := []struct {
		name      string
		results   []*BuildResult
		checkFunc func(*testing.T, *BuildReport)
	}{
		{
			name:    "empty results",
			results: []*BuildResult{},
			checkFunc: func(t *testing.T, report *BuildReport) {
				if report.TotalTargets != 0 {
					t.Errorf("TotalTargets = %d, want 0", report.TotalTargets)
				}
				if report.SuccessfulTargets != 0 {
					t.Errorf("SuccessfulTargets = %d, want 0", report.SuccessfulTargets)
				}
			},
		},
		{
			name: "all successful builds",
			results: []*BuildResult{
				NewBuildResult("target1", "/path/1", nil, time.Second),
				NewBuildResult("target2", "/path/2", nil, time.Second),
			},
			checkFunc: func(t *testing.T, report *BuildReport) {
				if report.TotalTargets != 2 {
					t.Errorf("TotalTargets = %d, want 2", report.TotalTargets)
				}
				if report.SuccessfulTargets != 2 {
					t.Errorf("SuccessfulTargets = %d, want 2", report.SuccessfulTargets)
				}
				if report.FailedTargets != 0 {
					t.Errorf("FailedTargets = %d, want 0", report.FailedTargets)
				}
			},
		},
		{
			name: "mixed success and failure",
			results: []*BuildResult{
				NewBuildResult("target1", "/path/1", nil, time.Second),
				NewBuildError("target2", fmt.Errorf("build failed"), time.Second),
				NewBuildResult("target3", "/path/3", nil, time.Second),
			},
			checkFunc: func(t *testing.T, report *BuildReport) {
				if report.TotalTargets != 3 {
					t.Errorf("TotalTargets = %d, want 3", report.TotalTargets)
				}
				if report.SuccessfulTargets != 2 {
					t.Errorf("SuccessfulTargets = %d, want 2", report.SuccessfulTargets)
				}
				if report.FailedTargets != 1 {
					t.Errorf("FailedTargets = %d, want 1", report.FailedTargets)
				}
			},
		},
		{
			name: "builds with validation errors",
			results: []*BuildResult{
				NewBuildResult("target1", "/path/1", &ValidationResult{
					Success:       false,
					CompileErrors: []*CompileError{{Message: "error1"}},
				}, time.Second),
				NewBuildResult("target2", "/path/2", &ValidationResult{
					Success:   false,
					VetIssues: []*VetIssue{{Message: "issue1"}, {Message: "issue2"}},
				}, time.Second),
			},
			checkFunc: func(t *testing.T, report *BuildReport) {
				if report.Stats.TotalCompileErrors != 1 {
					t.Errorf("TotalCompileErrors = %d, want 1", report.Stats.TotalCompileErrors)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := NewBuildReport(tt.results, startTime, endTime)

			if report == nil {
				t.Fatal("NewBuildReport() returned nil")
			}

			if report.StartTime != startTime {
				t.Error("StartTime not set correctly")
			}

			if report.EndTime != endTime {
				t.Error("EndTime not set correctly")
			}

			if report.TotalDuration != endTime.Sub(startTime) {
				t.Errorf("TotalDuration = %v, want %v", report.TotalDuration, endTime.Sub(startTime))
			}

			if report.Stats == nil {
				t.Fatal("Stats should not be nil")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, report)
			}
		})
	}
}

func TestBuildReportSuccessRate(t *testing.T) {
	tests := []struct {
		name          string
		results       []*BuildResult
		expectedRate  float64
		tolerance     float64
	}{
		{
			name:         "no builds",
			results:      []*BuildResult{},
			expectedRate: 0.0,
		},
		{
			name: "100% success",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", nil, time.Second),
				NewBuildResult("t2", "/p2", nil, time.Second),
			},
			expectedRate: 100.0,
		},
		{
			name: "50% success",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", nil, time.Second),
				NewBuildError("t2", fmt.Errorf("error"), time.Second),
			},
			expectedRate: 50.0,
		},
		{
			name: "0% success",
			results: []*BuildResult{
				NewBuildError("t1", fmt.Errorf("error"), time.Second),
				NewBuildError("t2", fmt.Errorf("error"), time.Second),
			},
			expectedRate: 0.0,
		},
		{
			name: "33% success",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", nil, time.Second),
				NewBuildError("t2", fmt.Errorf("error"), time.Second),
				NewBuildError("t3", fmt.Errorf("error"), time.Second),
			},
			expectedRate: 33.33,
			tolerance:    0.01,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := NewBuildReport(tt.results, time.Now(), time.Now())
			rate := report.SuccessRate()

			tolerance := tt.tolerance
			if tolerance == 0 {
				tolerance = 0.01
			}

			if rate < tt.expectedRate-tolerance || rate > tt.expectedRate+tolerance {
				t.Errorf("SuccessRate() = %f, want %f (±%f)", rate, tt.expectedRate, tolerance)
			}
		})
	}
}

func TestBuildReportHasFailures(t *testing.T) {
	tests := []struct {
		name        string
		results     []*BuildResult
		expectFails bool
	}{
		{
			name:        "no results",
			results:     []*BuildResult{},
			expectFails: false,
		},
		{
			name: "all successful",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", nil, time.Second),
			},
			expectFails: false,
		},
		{
			name: "has failures",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", nil, time.Second),
				NewBuildError("t2", fmt.Errorf("error"), time.Second),
			},
			expectFails: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := NewBuildReport(tt.results, time.Now(), time.Now())

			if report.HasFailures() != tt.expectFails {
				t.Errorf("HasFailures() = %v, want %v", report.HasFailures(), tt.expectFails)
			}
		})
	}
}

func TestBuildReportGetSuccessful(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("t1", "/p1", nil, time.Second),
		NewBuildError("t2", fmt.Errorf("error"), time.Second),
		NewBuildResult("t3", "/p3", nil, time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now())
	successful := report.GetSuccessful()

	if len(successful) != 2 {
		t.Errorf("GetSuccessful() returned %d results, want 2", len(successful))
	}

	for _, result := range successful {
		if !result.Success {
			t.Error("GetSuccessful() returned non-successful result")
		}
	}
}

func TestBuildReportGetFailed(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("t1", "/p1", nil, time.Second),
		NewBuildError("t2", fmt.Errorf("error"), time.Second),
		NewBuildError("t3", fmt.Errorf("error"), time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now())
	failed := report.GetFailed()

	if len(failed) != 2 {
		t.Errorf("GetFailed() returned %d results, want 2", len(failed))
	}

	for _, result := range failed {
		if result.Success {
			t.Error("GetFailed() returned successful result")
		}
	}
}

func TestBuildReportSummary(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("t1", "/p1", nil, time.Second),
		NewBuildError("t2", fmt.Errorf("error"), time.Second),
		NewBuildResult("t3", "/p3", &ValidationResult{
			CompileErrors: []*CompileError{{Message: "compile error"}},
			VetIssues:     []*VetIssue{{Message: "vet warning"}},
		}, time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now().Add(3*time.Second))
	summary := report.Summary()

	if summary == "" {
		t.Error("Summary() returned empty string")
	}

	// Verify summary contains expected information
	expectedStrings := []string{
		"Build Summary:",
		"Total Targets:",
		"Successful:",
		"Failed:",
		"Success Rate:",
		"Total Duration:",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(summary, expected) {
			t.Errorf("Summary should contain '%s'", expected)
		}
	}
}

func TestBuildReportDetailedSummary(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("target1", "/p1", nil, time.Second),
		NewBuildError("target2", fmt.Errorf("build error"), time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now().Add(2*time.Second))
	summary := report.DetailedSummary()

	if summary == "" {
		t.Error("DetailedSummary() returned empty string")
	}

	// Verify detailed summary contains target information
	if !strings.Contains(summary, "Target Results:") {
		t.Error("DetailedSummary should contain 'Target Results:'")
	}

	if !strings.Contains(summary, "target1") {
		t.Error("DetailedSummary should contain target names")
	}

	// Should contain success/failure indicators
	if !strings.Contains(summary, "✓") && !strings.Contains(summary, "✗") {
		t.Error("DetailedSummary should contain status indicators")
	}
}

func TestBuildReportErrorSummary(t *testing.T) {
	tests := []struct {
		name      string
		results   []*BuildResult
		checkFunc func(*testing.T, string)
	}{
		{
			name: "no errors",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", nil, time.Second),
			},
			checkFunc: func(t *testing.T, summary string) {
				if !strings.Contains(summary, "No errors") {
					t.Error("ErrorSummary should indicate no errors")
				}
			},
		},
		{
			name: "with compile errors",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", &ValidationResult{
					CompileErrors: []*CompileError{
						{File: "main.go", Line: 10, Message: "undefined: foo"},
					},
				}, time.Second),
			},
			checkFunc: func(t *testing.T, summary string) {
				if !strings.Contains(summary, "Compile Errors") {
					t.Error("ErrorSummary should contain compile errors section")
				}
				if !strings.Contains(summary, "main.go") {
					t.Error("ErrorSummary should contain file names")
				}
			},
		},
		{
			name: "with vet issues",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", &ValidationResult{
					VetIssues: []*VetIssue{
						{File: "lib.go", Line: 20, Message: "suspicious call"},
					},
				}, time.Second),
			},
			checkFunc: func(t *testing.T, summary string) {
				if !strings.Contains(summary, "Vet Issues") {
					t.Error("ErrorSummary should contain vet issues section")
				}
			},
		},
		{
			name: "with test failures",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", &ValidationResult{
					TestFailures: []*TestFailure{
						{Test: "TestExample", Message: "assertion failed"},
					},
				}, time.Second),
			},
			checkFunc: func(t *testing.T, summary string) {
				if !strings.Contains(summary, "Test Failures") {
					t.Error("ErrorSummary should contain test failures section")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := NewBuildReport(tt.results, time.Now(), time.Now())
			summary := report.ErrorSummary()

			if summary == "" {
				t.Error("ErrorSummary() returned empty string")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, summary)
			}
		})
	}
}

func TestBuildReportGetResult(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("target1", "/p1", nil, time.Second),
		NewBuildResult("target2", "/p2", nil, time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now())

	// Test getting existing result
	result := report.GetResult("target1")
	if result == nil {
		t.Error("GetResult() should return result for existing target")
		return
	}
	if result.Target != "target1" {
		t.Errorf("GetResult() returned wrong target: %s", result.Target)
	}

	// Test getting non-existent result
	result = report.GetResult("nonexistent")
	if result != nil {
		t.Error("GetResult() should return nil for non-existent target")
	}
}

func TestBuildReportFormatForLog(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("target1", "/p1", nil, time.Second),
		NewBuildError("target2", fmt.Errorf("error"), time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now().Add(2*time.Second))
	logOutput := report.FormatForLog()

	if logOutput == nil {
		t.Error("FormatForLog() returned nil")
	}

	// Verify log format contains key fields
	if _, ok := logOutput["total_targets"]; !ok {
		t.Error("FormatForLog should contain 'total_targets' field")
	}

	if _, ok := logOutput["successful_targets"]; !ok {
		t.Error("FormatForLog should contain 'successful_targets' field")
	}
}

func TestAggregateValidationResult(t *testing.T) {
	tests := []struct {
		name      string
		results   []*BuildResult
		checkFunc func(*testing.T, *ValidationResult)
	}{
		{
			name:    "empty results",
			results: []*BuildResult{},
			checkFunc: func(t *testing.T, vr *ValidationResult) {
				if !vr.Success {
					t.Error("Aggregate of empty results should be successful")
				}
			},
		},
		{
			name: "all successful validations",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", &ValidationResult{Success: true}, time.Second),
				NewBuildResult("t2", "/p2", &ValidationResult{Success: true}, time.Second),
			},
			checkFunc: func(t *testing.T, vr *ValidationResult) {
				if !vr.Success {
					t.Error("Aggregate should be successful when all validations succeed")
				}
			},
		},
		{
			name: "with validation failures",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", &ValidationResult{
					Success:       false,
					CompileErrors: []*CompileError{{Message: "error1"}},
				}, time.Second),
				NewBuildResult("t2", "/p2", &ValidationResult{
					Success:       false,
					CompileErrors: []*CompileError{{Message: "error2"}},
				}, time.Second),
			},
			checkFunc: func(t *testing.T, vr *ValidationResult) {
				if vr.Success {
					t.Error("Aggregate should fail when validations fail")
				}
				if len(vr.CompileErrors) != 2 {
					t.Errorf("Should aggregate compile errors, got %d", len(vr.CompileErrors))
				}
			},
		},
		{
			name: "nil validation results",
			results: []*BuildResult{
				NewBuildResult("t1", "/p1", nil, time.Second),
			},
			checkFunc: func(t *testing.T, vr *ValidationResult) {
				if !vr.Success {
					t.Error("Nil validation results should be treated as successful")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := NewBuildReport(tt.results, time.Now(), time.Now())
			aggregated := report.AggregateValidationResult()

			if aggregated == nil {
				t.Fatal("AggregateValidationResult() returned nil")
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, aggregated)
			}
		})
	}
}

func TestValidationErrorCount(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("t1", "/p1", &ValidationResult{
			CompileErrors: []*CompileError{{Message: "e1"}, {Message: "e2"}},
		}, time.Second),
		NewBuildResult("t2", "/p2", &ValidationResult{
			CompileErrors: []*CompileError{{Message: "e3"}},
		}, time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now())
	count := report.ValidationErrorCount()

	if count != 3 {
		t.Errorf("ValidationErrorCount() = %d, want 3", count)
	}
}

func TestValidationWarningCount(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("t1", "/p1", &ValidationResult{
			VetIssues: []*VetIssue{{Message: "w1"}, {Message: "w2"}},
		}, time.Second),
		NewBuildResult("t2", "/p2", &ValidationResult{
			VetIssues: []*VetIssue{{Message: "w3"}},
		}, time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now())
	count := report.ValidationWarningCount()

	if count != 3 {
		t.Errorf("ValidationWarningCount() = %d, want 3", count)
	}
}

func TestErrorSummaryDetails(t *testing.T) {
	results := []*BuildResult{
		NewBuildResult("t1", "/p1", &ValidationResult{
			CompileErrors: []*CompileError{
				{File: "main.go", Line: 10, Column: 5, Message: "undefined: foo"},
			},
			VetIssues: []*VetIssue{
				{File: "lib.go", Line: 20, Message: "suspicious call", Severity: "warning"},
			},
			TestFailures: []*TestFailure{
				{Package: "mypackage", Test: "TestExample", Message: "assertion failed"},
			},
		}, time.Second),
	}

	report := NewBuildReport(results, time.Now(), time.Now())
	errorSummary := report.ErrorSummary()

	if errorSummary == "" {
		t.Error("ErrorSummary() returned empty string")
	}

	// Verify it contains error information
	expectedStrings := []string{
		"Compile Errors",
		"main.go",
		"Vet Issues",
		"lib.go",
		"Test Failures",
		"TestExample",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(errorSummary, expected) {
			t.Errorf("ErrorSummary should contain '%s'", expected)
		}
	}
}
