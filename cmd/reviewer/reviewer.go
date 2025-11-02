package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// submitReview submits a code review to GitHub
func submitReview(pr PullRequest, review *Review) error {
	// Create review body
	body := buildReviewBody(review)

	// Determine review event type
	event := mapStatusToEvent(review.Status)

	// Submit review using gh CLI
	cmd := exec.Command("gh", "pr", "review", fmt.Sprintf("%d", pr.Number),
		"--repo", repo,
		"--"+event,
		"--body", body,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to submit review: %w\nOutput: %s", err, string(output))
	}

	// Submit inline comments if any
	if len(review.Comments) > 0 {
		if err := submitInlineComments(pr, review.Comments); err != nil {
			// Log error but don't fail the whole review
			fmt.Printf("Warning: failed to submit some inline comments: %v\n", err)
		}
	}

	return nil
}

// buildReviewBody creates the review body text
func buildReviewBody(review *Review) string {
	var body strings.Builder

	// Add summary
	body.WriteString(review.Summary)
	body.WriteString("\n\n")

	// Add detailed findings if any
	if len(review.Comments) > 0 {
		body.WriteString("## Detailed Findings\n\n")

		criticalComments := filterCommentsBySeverity(review.Comments, "CRITICAL")
		if len(criticalComments) > 0 {
			body.WriteString("### 🔴 Critical Issues\n\n")
			for _, comment := range criticalComments {
				body.WriteString(fmt.Sprintf("- **%s**: %s\n", comment.Path, summarizeComment(comment.Body)))
			}
			body.WriteString("\n")
		}

		highComments := filterCommentsBySeverity(review.Comments, "HIGH")
		if len(highComments) > 0 {
			body.WriteString("### 🟠 High Priority Issues\n\n")
			for _, comment := range highComments {
				body.WriteString(fmt.Sprintf("- **%s**: %s\n", comment.Path, summarizeComment(comment.Body)))
			}
			body.WriteString("\n")
		}

		mediumComments := filterCommentsBySeverity(review.Comments, "MEDIUM")
		if len(mediumComments) > 0 {
			body.WriteString("### 🟡 Medium Priority Suggestions\n\n")
			for _, comment := range mediumComments {
				body.WriteString(fmt.Sprintf("- **%s**: %s\n", comment.Path, summarizeComment(comment.Body)))
			}
			body.WriteString("\n")
		}
	}

	// Add footer
	body.WriteString("---\n\n")
	body.WriteString("🤖 **Automated Code Review** by `reviewer` v1.0.0\n\n")
	body.WriteString("This review was conducted according to:\n")
	body.WriteString("- [WORKFLOWS.md](../../docs/WORKFLOWS.md) - Code Review standards\n")
	body.WriteString("- [STANDARDS.md](../../STANDARDS.md) - Quality gates\n")
	body.WriteString("- [CLAUDE.md](../../CLAUDE.md) - Go coding standards\n")

	return body.String()
}

// submitInlineComments submits inline comments on specific lines
func submitInlineComments(pr PullRequest, comments []ReviewComment) error {
	// GitHub API requires inline comments in a specific format
	// For now, we'll add them as general comments
	// In production, this would use the GitHub API to create inline comments

	for _, comment := range comments {
		if comment.Path == "" || comment.Path == "tests" {
			continue
		}

		// Create a comment body with file path context
		body := fmt.Sprintf("**File:** `%s`\n\n%s", comment.Path, comment.Body)

		// Submit as a PR comment
		cmd := exec.Command("gh", "pr", "comment", fmt.Sprintf("%d", pr.Number),
			"--repo", repo,
			"--body", body,
		)

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to submit comment for %s: %w", comment.Path, err)
		}
	}

	return nil
}

// mapStatusToEvent maps review status to GitHub review event
func mapStatusToEvent(status string) string {
	switch status {
	case "APPROVE":
		return "approve"
	case "REQUEST_CHANGES":
		return "request-changes"
	case "COMMENT":
		return "comment"
	default:
		return "comment"
	}
}

// filterCommentsBySeverity filters comments by severity level
func filterCommentsBySeverity(comments []ReviewComment, severity string) []ReviewComment {
	var filtered []ReviewComment
	for _, comment := range comments {
		if comment.Severity == severity {
			filtered = append(filtered, comment)
		}
	}
	return filtered
}

// summarizeComment creates a one-line summary of a comment
func summarizeComment(body string) string {
	// Take first line or first 100 characters
	lines := strings.Split(body, "\n")
	summary := lines[0]

	if len(summary) > 100 {
		summary = summary[:97] + "..."
	}

	return summary
}

// CreateReviewTemplate creates a template for manual review
func CreateReviewTemplate(pr PullRequest) string {
	template := fmt.Sprintf(`# Code Review for PR #%d: %s

## Overview
- **Author:** %s
- **Branch:** %s
- **Commit:** %s

## Review Checklist

### Architectural Compliance
- [ ] Changes follow established architecture patterns
- [ ] No circular dependencies introduced
- [ ] Module interfaces correctly implemented

### Code Quality
- [ ] Code is readable and maintainable
- [ ] Follows Go idioms and best practices
- [ ] No code smells or anti-patterns
- [ ] Cyclomatic complexity is reasonable

### Testing
- [ ] Tests cover new functionality
- [ ] Test coverage >= 80%%
- [ ] Tests are meaningful and not just for coverage
- [ ] Edge cases are tested

### Error Handling
- [ ] Errors are properly wrapped with context
- [ ] Error messages are clear and actionable
- [ ] No silent error swallowing

### Security
- [ ] No SQL injection vulnerabilities
- [ ] No command injection vulnerabilities
- [ ] Input validation is present
- [ ] Sensitive data is not logged

### Performance
- [ ] No obvious performance issues
- [ ] Resource usage is reasonable
- [ ] Goroutines are properly managed

## Findings

### Critical Issues
(None found)

### High Priority
(None found)

### Suggestions
(None found)

## Verdict
- [ ] Approve
- [ ] Request Changes
- [ ] Comment Only

---
Generated by reviewer v1.0.0
`, pr.Number, pr.Title, pr.Author, pr.Branch, pr.HeadSHA[:7])

	return template
}

// ExportReviewToFile exports a review to a file for manual editing
func ExportReviewToFile(review *Review, filePath string) error {
	data, err := json.MarshalIndent(review, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal review: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write review file: %w", err)
	}

	return nil
}

// ImportReviewFromFile imports a review from a file
func ImportReviewFromFile(filePath string) (*Review, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read review file: %w", err)
	}

	var review Review
	if err := json.Unmarshal(data, &review); err != nil {
		return nil, fmt.Errorf("failed to parse review file: %w", err)
	}

	return &review, nil
}
