// Integration tests for reviewer CLI tool
package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestReviewerIntegration tests the complete integration of the reviewer CLI tool
func TestReviewerIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Build the reviewer binary
	t.Run("binary_builds_successfully", func(t *testing.T) {
		tmpDir := t.TempDir()
		binaryPath := filepath.Join(tmpDir, "reviewer")

		cmd := exec.Command("go", "build", "-o", binaryPath, ".")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Failed to build reviewer: %v\nOutput: %s", err, string(output))
		}

		// Verify binary exists
		if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
			t.Fatal("Binary was not created")
		}
	})

	t.Run("version_flag_works", func(t *testing.T) {
		cmd := exec.Command("go", "run", ".", "-version")
		var stdout bytes.Buffer
		cmd.Stdout = &stdout

		err := cmd.Run()
		if err != nil {
			t.Fatalf("Failed to run reviewer -version: %v", err)
		}

		output := stdout.String()
		if !strings.Contains(output, "reviewer version") {
			t.Errorf("Expected version output, got: %s", output)
		}
	})

	t.Run("help_flag_works", func(t *testing.T) {
		cmd := exec.Command("go", "run", ".", "-help")
		output, _ := cmd.CombinedOutput()

		outputStr := string(output)
		if !strings.Contains(outputStr, "Usage") && !strings.Contains(outputStr, "flag") {
			t.Errorf("Expected help output, got: %s", outputStr)
		}
	})

	t.Run("state_management", func(t *testing.T) {
		// Test state loading and creation
		tmpDir := t.TempDir()
		statePath := filepath.Join(tmpDir, "test_state.json")

		state, err := LoadState(statePath)
		if err != nil {
			t.Fatalf("Failed to load state: %v", err)
		}

		// Verify state is initialized
		if state.Reviewed == nil {
			t.Error("State.Reviewed map should be initialized")
		}

		// Test marking a PR as reviewed
		state.MarkReviewed(123, "abc123def456")

		// Save state
		if err := state.Save(statePath); err != nil {
			t.Fatalf("Failed to save state: %v", err)
		}

		// Load again and verify
		state2, err := LoadState(statePath)
		if err != nil {
			t.Fatalf("Failed to reload state: %v", err)
		}

		commit, exists := state2.GetReviewedCommit(123)
		if !exists {
			t.Error("PR 123 should exist in reloaded state")
		}
		if commit != "abc123def456" {
			t.Errorf("Expected commit abc123def456, got %s", commit)
		}
	})

	t.Run("needs_review_logic", func(t *testing.T) {
		tmpDir := t.TempDir()
		statePath := filepath.Join(tmpDir, "test_state.json")
		state, _ := LoadState(statePath)

		pr := PullRequest{
			Number:  100,
			Title:   "Test PR",
			HeadSHA: "abc123",
		}

		// New PR should need review
		needsReview, reason := state.NeedsReview(pr)
		if !needsReview {
			t.Error("New PR should need review")
		}
		if !strings.Contains(reason, "new PR") {
			t.Errorf("Expected 'new PR' reason, got: %s", reason)
		}

		// Mark as reviewed
		state.MarkReviewed(pr.Number, pr.HeadSHA)

		// Same commit should not need review
		needsReview, reason = state.NeedsReview(pr)
		if needsReview {
			t.Errorf("Already reviewed PR should not need review, reason: %s", reason)
		}

		// Updated PR should need review
		pr.HeadSHA = "def456"
		needsReview, reason = state.NeedsReview(pr)
		if !needsReview {
			t.Error("Updated PR should need review")
		}
		if !strings.Contains(reason, "updated") {
			t.Errorf("Expected 'updated' reason, got: %s", reason)
		}
	})
}

// TestReviewerEndToEnd tests the complete end-to-end workflow
func TestReviewerEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping end-to-end test in short mode")
	}

	t.Run("complete_workflow", func(t *testing.T) {
		// This test verifies the complete workflow:
		// 1. Build the binary
		// 2. Test state management
		// 3. Test PR structures
		// 4. Verify components work together

		tmpDir := t.TempDir()
		binaryPath := filepath.Join(tmpDir, "reviewer")

		// Step 1: Build
		buildCmd := exec.Command("go", "build", "-o", binaryPath, ".")
		if err := buildCmd.Run(); err != nil {
			t.Fatalf("Build failed: %v", err)
		}

		// Step 2: Test state initialization
		statePath := filepath.Join(tmpDir, "state.json")
		state, err := LoadState(statePath)
		if err != nil {
			t.Fatalf("State load failed: %v", err)
		}

		// Step 3: Simulate PR workflow
		pr := PullRequest{
			Number:  201,
			Title:   "Test Integration",
			HeadSHA: "test123",
			State:   "open",
			Author:  "testuser",
		}

		// Check needs review
		if needsReview, _ := state.NeedsReview(pr); !needsReview {
			t.Error("New PR should need review")
		}

		// Mark as reviewed
		state.MarkReviewed(pr.Number, pr.HeadSHA)

		// Verify state persists
		if err := state.Save(statePath); err != nil {
			t.Fatalf("State save failed: %v", err)
		}

		// Reload and verify
		state2, _ := LoadState(statePath)
		if needsReview, _ := state2.NeedsReview(pr); needsReview {
			t.Error("Reviewed PR should not need review")
		}

		t.Log("End-to-end workflow completed successfully")
	})
}

// BenchmarkReviewer benchmarks the tool's performance
func BenchmarkReviewer(b *testing.B) {
	tmpDir := b.TempDir()
	statePath := filepath.Join(tmpDir, "state.json")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state, _ := LoadState(statePath)
		pr := PullRequest{
			Number:  i,
			HeadSHA: "abc123",
		}
		state.NeedsReview(pr)
		state.MarkReviewed(pr.Number, pr.HeadSHA)
		state.Save(statePath)
	}
}
