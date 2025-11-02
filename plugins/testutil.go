package plugins

import (
	"os"
	"testing"
)

// SkipInCI skips the test if running in CI environment
// Plugins package tests have environmental dependencies that don't work in CI
func SkipInCI(t *testing.T) {
	t.Helper()
	if os.Getenv("CI") == "true" {
		t.Skip("Skipping plugins package test in CI environment - requires filesystem watchers, process isolation, and timing-sensitive operations")
	}
}
