// Package testing provides test suite builder functionality for plugin testing
package testing

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins"
)

// TestSuite represents a collection of related tests for a plugin
type TestSuite struct {
	Name       string
	Plugin     plugins.ExtendedPlugin
	Setup      func() error
	Teardown   func() error
	Tests      []TestCase
	Benchmarks []BenchmarkCase
	framework  *Framework
}

// TestCase represents an individual test case
type TestCase struct {
	Name     string
	Run      func(t *testing.T, h *TestHarness)
	Parallel bool
	Timeout  time.Duration
	Skip     bool
	SkipMsg  string
}

// BenchmarkCase represents a benchmark test case
type BenchmarkCase struct {
	Name    string
	Run     func(b *testing.B, h *TestHarness)
	Options BenchmarkOptions
}

// NewTestSuiteBuilder creates a new test suite builder
func NewTestSuiteBuilder(name string) *TestSuiteBuilder {
	return &TestSuiteBuilder{
		suite: &TestSuite{
			Name:       name,
			Tests:      []TestCase{},
			Benchmarks: []BenchmarkCase{},
		},
	}
}

// TestSuiteBuilder provides a fluent interface for building test suites
type TestSuiteBuilder struct {
	suite *TestSuite
}

// WithPlugin sets the plugin to test
func (b *TestSuiteBuilder) WithPlugin(plugin plugins.ExtendedPlugin) *TestSuiteBuilder {
	b.suite.Plugin = plugin
	return b
}

// WithSetup sets the setup function
func (b *TestSuiteBuilder) WithSetup(setup func() error) *TestSuiteBuilder {
	b.suite.Setup = setup
	return b
}

// WithTeardown sets the teardown function
func (b *TestSuiteBuilder) WithTeardown(teardown func() error) *TestSuiteBuilder {
	b.suite.Teardown = teardown
	return b
}

// AddTest adds a test case to the suite
func (b *TestSuiteBuilder) AddTest(name string, run func(t *testing.T, h *TestHarness)) *TestSuiteBuilder {
	b.suite.Tests = append(b.suite.Tests, TestCase{
		Name:    name,
		Run:     run,
		Timeout: 30 * time.Second,
	})
	return b
}

// AddParallelTest adds a parallel test case
func (b *TestSuiteBuilder) AddParallelTest(name string, run func(t *testing.T, h *TestHarness)) *TestSuiteBuilder {
	b.suite.Tests = append(b.suite.Tests, TestCase{
		Name:     name,
		Run:      run,
		Parallel: true,
		Timeout:  30 * time.Second,
	})
	return b
}

// AddBenchmark adds a benchmark case
func (b *TestSuiteBuilder) AddBenchmark(name string, run func(b *testing.B, h *TestHarness)) *TestSuiteBuilder {
	b.suite.Benchmarks = append(b.suite.Benchmarks, BenchmarkCase{
		Name: name,
		Run:  run,
		Options: BenchmarkOptions{
			Iterations:  100,
			Parallelism: 1,
			WarmupRuns:  10,
		},
	})
	return b
}

// Build returns the constructed test suite
func (b *TestSuiteBuilder) Build() *TestSuite {
	return b.suite
}

// Run executes all tests in the suite
func (s *TestSuite) Run(t *testing.T) {
	if s.Setup != nil {
		if err := s.Setup(); err != nil {
			t.Fatalf("suite setup failed: %v", err)
		}
	}

	if s.Teardown != nil {
		defer func() {
			if err := s.Teardown(); err != nil {
				t.Errorf("suite teardown failed: %v", err)
			}
		}()
	}

	for _, test := range s.Tests {
		test := test // Capture for closure
		t.Run(test.Name, func(t *testing.T) {
			if test.Skip {
				t.Skip(test.SkipMsg)
			}

			if test.Parallel {
				t.Parallel()
			}

			// Reset plugin state before each test to ensure clean slate
			// This is safe to ignore errors on - plugin might not have been initialized yet
			_ = s.Plugin.Cleanup(context.Background())

			// Create harness for this test
			harness := s.framework.NewHarness(s.Plugin)

			// Set timeout if specified
			if test.Timeout > 0 {
				timer := time.NewTimer(test.Timeout)
				done := make(chan bool)

				go func() {
					test.Run(t, harness)
					done <- true
				}()

				select {
				case <-done:
					timer.Stop()
				case <-timer.C:
					t.Fatalf("test timeout after %v", test.Timeout)
				}
			} else {
				test.Run(t, harness)
			}
		})
	}
}

// RunBenchmarks executes all benchmarks in the suite
func (s *TestSuite) RunBenchmarks(b *testing.B) {
	for _, bench := range s.Benchmarks {
		bench := bench // Capture for closure
		b.Run(bench.Name, func(b *testing.B) {
			harness := s.framework.NewHarness(s.Plugin)
			bench.Run(b, harness)
		})
	}
}

// AddTest adds a test case to the suite
func (s *TestSuite) AddTest(name string, run func(t *testing.T, h *TestHarness)) {
	s.Tests = append(s.Tests, TestCase{
		Name:    name,
		Run:     run,
		Timeout: 30 * time.Second,
	})
}

// AddParallelTest adds a parallel test case to the suite
func (s *TestSuite) AddParallelTest(name string, run func(t *testing.T, h *TestHarness)) {
	s.Tests = append(s.Tests, TestCase{
		Name:     name,
		Run:      run,
		Parallel: true,
		Timeout:  30 * time.Second,
	})
}

// AddBenchmark adds a benchmark case to the suite
func (s *TestSuite) AddBenchmark(name string, run func(b *testing.B, h *TestHarness)) {
	s.Benchmarks = append(s.Benchmarks, BenchmarkCase{
		Name: name,
		Run:  run,
		Options: BenchmarkOptions{
			Iterations:  100,
			Parallelism: 1,
			WarmupRuns:  10,
		},
	})
}

// Validate validates the test suite configuration
func (s *TestSuite) Validate() error {
	if s.Name == "" {
		return fmt.Errorf("test suite name is required")
	}

	if s.Plugin == nil {
		return fmt.Errorf("plugin is required for test suite")
	}

	if len(s.Tests) == 0 && len(s.Benchmarks) == 0 {
		return fmt.Errorf("test suite must have at least one test or benchmark")
	}

	return nil
}

// TableDrivenTestBuilder helps create table-driven tests
type TableDrivenTestBuilder struct {
	name  string
	cases []TableTestCase
}

// TableTestCase represents a single case in a table-driven test
type TableTestCase struct {
	Name      string
	Input     interface{}
	Expected  interface{}
	WantError bool
	Setup     func()
	Validate  func(t *testing.T, actual interface{})
}

// NewTableDrivenTest creates a new table-driven test builder
func NewTableDrivenTest(name string) *TableDrivenTestBuilder {
	return &TableDrivenTestBuilder{
		name:  name,
		cases: []TableTestCase{},
	}
}

// AddCase adds a test case to the table
func (b *TableDrivenTestBuilder) AddCase(tc TableTestCase) *TableDrivenTestBuilder {
	b.cases = append(b.cases, tc)
	return b
}

// Build creates a test function from the table cases
func (b *TableDrivenTestBuilder) Build() func(t *testing.T, h *TestHarness) {
	return func(t *testing.T, h *TestHarness) {
		for _, tc := range b.cases {
			tc := tc // Capture for closure
			t.Run(tc.Name, func(t *testing.T) {
				if tc.Setup != nil {
					tc.Setup()
				}

				// Initialize plugin
				config := h.framework.FixtureConfig("valid")
				if err := h.Initialize(config); err != nil {
					t.Fatalf("initialization failed: %v", err)
				}

				// Execute with input
				actual, err := h.Execute(tc.Input)

				// Check error expectation
				if tc.WantError && err == nil {
					t.Error("expected error but got none")
				} else if !tc.WantError && err != nil {
					t.Errorf("unexpected error: %v", err)
				}

				// Custom validation if provided
				if tc.Validate != nil {
					tc.Validate(t, actual)
				} else if tc.Expected != nil {
					// Default validation
					h.framework.AssertOutput(t, actual, tc.Expected)
				}

				// Cleanup
				if err := h.Cleanup(); err != nil {
					t.Errorf("cleanup failed: %v", err)
				}
			})
		}
	}
}
