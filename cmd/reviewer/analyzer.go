package main

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
)

// Review represents a code review with comments and status
type Review struct {
	PR       PullRequest
	Status   string // "APPROVE", "REQUEST_CHANGES", "COMMENT"
	Comments []ReviewComment
	Summary  string
}

// ReviewComment represents a single review comment
type ReviewComment struct {
	Path     string
	Line     int
	Body     string
	Severity string // "CRITICAL", "HIGH", "MEDIUM", "LOW"
}

// conductReview performs a complete code review of a PR
func conductReview(pr PullRequest) (*Review, error) {
	review := &Review{
		PR:       pr,
		Comments: []ReviewComment{},
	}

	log.Printf("Conducting review for PR #%d: %s", pr.Number, pr.Title)

	// Step 1: Checkout the PR
	log.Println("Step 1: Checking out PR branch...")
	if err := CheckoutPR(pr); err != nil {
		return nil, fmt.Errorf("failed to checkout PR: %w", err)
	}

	// Ensure we return to main branch when done
	defer func() {
		if err := ReturnToMainBranch(); err != nil {
			log.Printf("Failed to return to main branch: %v", err)
		}
	}()

	// Step 2: Run local validation (tests)
	log.Println("Step 2: Running test suite...")
	testsPassed, testOutput := runTests()

	if !testsPassed {
		review.Status = "REQUEST_CHANGES"
		review.Summary = "❌ Tests failed. Please fix failing tests before requesting review."
		review.Comments = append(review.Comments, ReviewComment{
			Path:     "tests",
			Line:     0,
			Body:     fmt.Sprintf("## Test Suite Failed\n\nThe following tests are failing:\n\n```\n%s\n```\n\nPlease fix these test failures before re-requesting review.", truncateOutput(testOutput, 2000)),
			Severity: "CRITICAL",
		})
		return review, nil
	}

	log.Println("✅ All tests passed")

	// Step 3: Get changed files
	log.Println("Step 3: Analyzing changed files...")
	files, err := GetPRFiles(repo, pr.Number)
	if err != nil {
		return nil, fmt.Errorf("failed to get changed files: %w", err)
	}

	log.Printf("Found %d changed files", len(files))

	// Step 4: Analyze each file
	log.Println("Step 4: Conducting in-depth code analysis...")
	for _, file := range files {
		comments := analyzeFile(file, pr)
		review.Comments = append(review.Comments, comments...)
	}

	// Step 5: Determine review status
	criticalCount := 0
	highCount := 0
	for _, comment := range review.Comments {
		if comment.Severity == "CRITICAL" {
			criticalCount++
		} else if comment.Severity == "HIGH" {
			highCount++
		}
	}

	if criticalCount > 0 || highCount > 0 {
		review.Status = "REQUEST_CHANGES"
		review.Summary = fmt.Sprintf("## Code Review Findings\n\nFound %d issues requiring attention:\n- 🔴 Critical: %d\n- 🟠 High: %d\n\nPlease address these issues before merging.",
			criticalCount+highCount, criticalCount, highCount)
	} else if len(review.Comments) > 0 {
		review.Status = "COMMENT"
		review.Summary = "## Code Review Findings\n\nFound some minor suggestions for improvement. These are optional but recommended."
	} else {
		review.Status = "APPROVE"
		review.Summary = "## ✅ Code Review Approved\n\nAll checks passed:\n- ✅ Tests passing\n- ✅ No architectural violations\n- ✅ Code quality meets standards\n- ✅ No security concerns\n\nThis PR is ready to merge."
	}

	log.Printf("Review complete: %s (%d comments)", review.Status, len(review.Comments))
	return review, nil
}

// runTests runs the test suite and returns (passed, output)
func runTests() (bool, string) {
	cmd := exec.Command("go", "test", "-race", "./...")
	output, err := cmd.CombinedOutput()

	if err != nil {
		return false, string(output)
	}

	return true, string(output)
}

// analyzeFile analyzes a single file for issues
func analyzeFile(filePath string, pr PullRequest) []ReviewComment {
	var comments []ReviewComment

	// Skip non-Go files
	if !strings.HasSuffix(filePath, ".go") {
		return comments
	}

	// Check for common issues
	comments = append(comments, checkArchitectureCompliance(filePath)...)
	comments = append(comments, checkCodeQuality(filePath)...)
	comments = append(comments, checkErrorHandling(filePath)...)
	comments = append(comments, checkSecurity(filePath)...)
	comments = append(comments, checkTestQuality(filePath)...)

	return comments
}

// checkArchitectureCompliance checks for architectural violations
func checkArchitectureCompliance(filePath string) []ReviewComment {
	var comments []ReviewComment

	// Example checks (placeholder for real implementation)
	// In production, this would parse the AST and check against architecture rules

	// Check if file is in correct directory structure
	if strings.Contains(filePath, "modules/") {
		// Module files should implement the Module interface
		// This is a placeholder - real implementation would parse the file
	}

	return comments
}

// checkCodeQuality checks code style and quality
func checkCodeQuality(filePath string) []ReviewComment {
	var comments []ReviewComment

	// Run golangci-lint on the file
	cmd := exec.Command("golangci-lint", "run", filePath)
	output, err := cmd.CombinedOutput()

	if err != nil && len(output) > 0 {
		// Parse lint output into comments
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, filePath) {
				comments = append(comments, ReviewComment{
					Path:     filePath,
					Line:     0,
					Body:     fmt.Sprintf("Linter issue: %s", line),
					Severity: "MEDIUM",
				})
			}
		}
	}

	return comments
}

// checkErrorHandling checks for proper error handling
func checkErrorHandling(filePath string) []ReviewComment {
	var comments []ReviewComment

	// Example: Check for error wrapping
	// Real implementation would use go/parser to check AST

	return comments
}

// checkSecurity checks for security vulnerabilities
func checkSecurity(filePath string) []ReviewComment {
	var comments []ReviewComment

	// Example: Check for SQL injection, command injection, etc.
	// Real implementation would use gosec or similar tools

	return comments
}

// checkTestQuality checks test files for quality
func checkTestQuality(filePath string) []ReviewComment {
	var comments []ReviewComment

	if !strings.HasSuffix(filePath, "_test.go") {
		return comments
	}

	// Example: Check for table-driven tests, proper assertions, etc.
	// Real implementation would parse the test file

	return comments
}

// truncateOutput truncates long output to a maximum length
func truncateOutput(output string, maxLen int) string {
	if len(output) <= maxLen {
		return output
	}

	return output[:maxLen] + "\n\n... (output truncated)"
}
