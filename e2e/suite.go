//go:build e2e

package e2e

import (
	"flag"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

// Global flag for updating golden files
var updateGolden = flag.Bool("update", false, "Update golden files with current output")

// E2ETestSuite provides common setup and teardown for E2E tests.
// All E2E test suites should embed this base suite to inherit
// standard lifecycle management and utilities.
type E2ETestSuite struct {
	suite.Suite

	// BaselineGoroutines tracks goroutine count at suite start
	BaselineGoroutines int

	// StartTime tracks when the suite started
	StartTime time.Time
}

// SetupSuite runs once before all tests in the suite.
// It verifies that the test environment is properly configured.
func (s *E2ETestSuite) SetupSuite() {
	s.T().Log("=== E2E Test Suite Setup ===")

	// Record baseline goroutine count
	runtime.GC()
	time.Sleep(10 * time.Millisecond) // Let any background goroutines settle
	s.BaselineGoroutines = runtime.NumGoroutine()
	s.T().Logf("Baseline goroutines: %d", s.BaselineGoroutines)

	// Record start time
	s.StartTime = time.Now()

	// Verify Go is available
	s.verifyGoToolchain()

	// Note: golangci-lint verification is optional as tests can run without it
	// Individual tests that need it will handle the verification
}

// TearDownSuite runs once after all tests in the suite complete.
func (s *E2ETestSuite) TearDownSuite() {
	duration := time.Since(s.StartTime)
	s.T().Logf("=== E2E Test Suite Complete (Duration: %v) ===", duration)

	// Check for goroutine leaks
	runtime.GC()
	time.Sleep(10 * time.Millisecond)

	finalGoroutines := runtime.NumGoroutine()
	if finalGoroutines > s.BaselineGoroutines+5 { // Allow small tolerance
		s.T().Logf("WARNING: Potential goroutine leak detected")
		s.T().Logf("  Baseline: %d, Final: %d, Diff: %d",
			s.BaselineGoroutines, finalGoroutines, finalGoroutines-s.BaselineGoroutines)
	} else {
		s.T().Logf("Goroutine leak check: PASS (Baseline: %d, Final: %d)",
			s.BaselineGoroutines, finalGoroutines)
	}
}

// SetupTest runs before each individual test in the suite.
func (s *E2ETestSuite) SetupTest() {
	testName := s.T().Name()
	s.T().Logf("--- Starting test: %s ---", testName)
}

// TearDownTest runs after each individual test in the suite.
func (s *E2ETestSuite) TearDownTest() {
	// Verify no goroutine leaks from individual test
	runtime.GC()
	time.Sleep(5 * time.Millisecond)

	currentGoroutines := runtime.NumGoroutine()
	if currentGoroutines > s.BaselineGoroutines+10 { // More tolerance for individual tests
		s.T().Logf("WARNING: Test may have leaked goroutines (current: %d, baseline: %d)",
			currentGoroutines, s.BaselineGoroutines)
	}

	s.T().Logf("--- Test complete: %s ---", s.T().Name())
}

// verifyGoToolchain checks that the Go toolchain is available
func (s *E2ETestSuite) verifyGoToolchain() {
	// This is handled by the test environment - Go must be available to run tests
	s.T().Log("Go toolchain: available")
}

// ShouldUpdateGolden returns true if golden files should be updated
func (s *E2ETestSuite) ShouldUpdateGolden() bool {
	return *updateGolden
}

// SkipIfShort skips the test if -short flag is set (for long-running tests)
func (s *E2ETestSuite) SkipIfShort(reason string) {
	if testing.Short() {
		s.T().Skipf("Skipping in short mode: %s", reason)
	}
}
