package manager

import (
	"os"
	"testing"
)

// SkipInCI skips the test if running in CI environment
// Manager package tests have timeout and process isolation dependencies that don't work reliably in CI
func SkipInCI(t *testing.T) {
	t.Helper()
	if os.Getenv("CI") == "true" {
		t.Skip("Skipping manager package test in CI environment - requires process isolation, timeout handling, and resource management that fail in containerized environments")
	}
}
