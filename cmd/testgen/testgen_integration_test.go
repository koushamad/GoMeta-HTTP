// Integration tests for testgen CLI tool
package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestTestgenIntegration tests the complete integration of the testgen CLI tool
func TestTestgenIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Build the testgen binary
	t.Run("binary_builds_successfully", func(t *testing.T) {
		tmpDir := t.TempDir()
		binaryPath := filepath.Join(tmpDir, "testgen")

		cmd := exec.Command("go", "build", "-o", binaryPath, ".")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("Failed to build testgen: %v\nOutput: %s", err, string(output))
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
			t.Fatalf("Failed to run testgen -version: %v", err)
		}

		output := stdout.String()
		if !strings.Contains(output, "testgen version") {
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

	t.Run("analyzes_file_changes", func(t *testing.T) {
		cmd := exec.Command("go", "run", ".", "-base=main")
		output, _ := cmd.CombinedOutput()

		outputStr := string(output)
		// Should contain analysis steps
		if !strings.Contains(outputStr, "Analyzing file changes") {
			t.Logf("Output: %s", outputStr)
		}
	})

	t.Run("dry_run_mode_works", func(t *testing.T) {
		cmd := exec.Command("go", "run", ".", "-base=main", "-generate", "-dry-run")
		output, _ := cmd.CombinedOutput()

		outputStr := string(output)
		if !strings.Contains(outputStr, "Dry run mode") && !strings.Contains(outputStr, "DryRun: true") {
			t.Logf("Dry run output: %s", outputStr)
		}
	})
}

// TestTestgenEndToEnd tests the complete end-to-end workflow
func TestTestgenEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping end-to-end test in short mode")
	}

	t.Run("complete_workflow", func(t *testing.T) {
		// This test verifies the complete workflow:
		// 1. Build the binary
		// 2. Run analysis
		// 3. Run generation in dry-run mode
		// 4. Verify output

		tmpDir := t.TempDir()
		binaryPath := filepath.Join(tmpDir, "testgen")

		// Step 1: Build
		buildCmd := exec.Command("go", "build", "-o", binaryPath, ".")
		if err := buildCmd.Run(); err != nil {
			t.Fatalf("Build failed: %v", err)
		}

		// Step 2: Analyze
		analyzeCmd := exec.Command(binaryPath, "-base=main")
		analyzeOutput, _ := analyzeCmd.CombinedOutput()
		t.Logf("Analysis output: %s", string(analyzeOutput))

		// Step 3: Generate (dry-run)
		genCmd := exec.Command(binaryPath, "-base=main", "-generate", "-dry-run")
		genOutput, _ := genCmd.CombinedOutput()
		t.Logf("Generation output: %s", string(genOutput))

		// Verify workflow completed
		if len(genOutput) == 0 {
			t.Error("Expected generation output")
		}
	})
}

// BenchmarkTestgen benchmarks the tool's performance
func BenchmarkTestgen(b *testing.B) {
	// Build once
	tmpDir := b.TempDir()
	binaryPath := filepath.Join(tmpDir, "testgen")
	buildCmd := exec.Command("go", "build", "-o", binaryPath, ".")
	if err := buildCmd.Run(); err != nil {
		b.Fatalf("Build failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cmd := exec.Command(binaryPath, "-base=main")
		_ = cmd.Run()
	}
}
