---
title: "GoMeta Plugin Testing Framework"
type: "Guide"
description: "Comprehensive testing framework for GoMeta plugins with test harnesses, fixtures, mocks, assertions, benchmarks, and coverage analysis tools"
status: "published"
phase: "3"
priority: "P1"
created: "2025-11-01"
updated: "2025-11-02"
tags:
  - "plugin-system"
  - "testing"
  - "test-framework"
  - "fixtures"
  - "mocks"
  - "benchmarks"
  - "phase-3"
audience:
  - "developers"
  - "plugin-authors"
  - "qa-engineers"
complexity: "intermediate"
dependencies:
  - "plugins/README.md"
  - "plugins/INTERFACE_SPEC.md"
related_documents:
  - "plugins/events/README.md"
  - "plugins/reload/README.md"
  - "plugins/manager/LIFECYCLE_MANAGEMENT.md"
---

# Plugin Testing Framework

**Status**: ✅ Production Ready
**Coverage**: Full test coverage
**Priority**: P1 (High)
**Phase**: 3 - Plugin System

---

## Overview

The Plugin Testing Framework provides comprehensive testing utilities for GoMeta plugins. It includes test harnesses, fixtures, mocks, assertions, benchmarking tools, and coverage analysis to ensure plugin quality and reliability.

## Features

- **Test Harness**: Complete lifecycle testing framework
- **Fixtures**: Pre-configured test data and configurations
- **Mocks**: Mock implementations for plugin dependencies
- **Assertions**: Plugin-specific test assertions
- **Benchmarks**: Performance testing and profiling
- **Coverage Tools**: Code coverage analysis and reporting
- **Builder Pattern**: Fluent test setup API
- **Integration Tests**: End-to-end plugin testing

---

## Architecture

### Core Components

1. **Framework** (`framework.go`)
   - Main testing framework orchestrator
   - Test suite management
   - Fixture registry
   - Global test configuration

2. **TestHarness** (`harness.go`)
   - Plugin lifecycle testing
   - State management
   - Input/output validation
   - Cleanup automation

3. **Fixtures** (`fixtures.go`)
   - Pre-configured test data
   - Common test configurations
   - Reusable test scenarios
   - Data builders

4. **Assertions** (`assertions.go`)
   - Plugin-specific assertions
   - Output validation
   - State verification
   - Error checking

5. **Mocks** (`mocks.go`)
   - Mock plugin implementations
   - Mock plugin manager
   - Mock event bus
   - Mock context

6. **Benchmarks** (`benchmark.go`)
   - Performance benchmarking
   - Load testing
   - Profiling utilities
   - Metrics collection

7. **Coverage** (`coverage.go`)
   - Code coverage analysis
   - Coverage reporting
   - Gap identification
   - Trend tracking

8. **Builder** (`builder.go`)
   - Fluent test building API
   - Test scenario composition
   - Configuration chaining

---

## Quick Start

### Basic Plugin Test

```go
package myplugin_test

import (
    "testing"
    "github.com/kousha/gometa/plugins/testing"
)

func TestMyPlugin(t *testing.T) {
    // Create testing framework
    framework := testing.NewFramework()

    // Create plugin instance
    plugin := NewMyPlugin()

    // Create test harness
    harness := framework.NewHarness(plugin)

    // Get valid config fixture
    config := framework.FixtureConfig("valid")

    // Test lifecycle
    err := harness.Initialize(config)
    testing.AssertNoError(t, err)

    output, err := harness.Execute("test input")
    testing.AssertNoError(t, err)
    testing.AssertOutput(t, output, "expected output")

    err = harness.Cleanup()
    testing.AssertNoError(t, err)
}
```

### Test Suite

```go
func TestMyPluginSuite(t *testing.T) {
    framework := testing.NewFramework()
    suite := framework.NewTestSuite("MyPlugin Tests")

    // Configure suite
    suite.Plugin = NewMyPlugin()
    suite.Setup = func() error {
        // Global setup
        return nil
    }
    suite.Teardown = func() error {
        // Global cleanup
        return nil
    }

    // Add test cases
    suite.AddTest("initialization", func(t *testing.T, h *testing.TestHarness) {
        config := framework.FixtureConfig("valid")
        err := h.Initialize(config)
        testing.AssertNoError(t, err)
    })

    suite.AddTest("execution", func(t *testing.T, h *testing.TestHarness) {
        h.Initialize(framework.FixtureConfig("valid"))
        output, err := h.Execute("input")
        testing.AssertNoError(t, err)
        testing.AssertNotNil(t, output)
    })

    suite.AddTest("error_handling", func(t *testing.T, h *testing.TestHarness) {
        h.Initialize(framework.FixtureConfig("invalid"))
        _, err := h.Execute("bad input")
        testing.AssertError(t, err)
    })

    // Run suite
    suite.Run(t)
}
```

---

## Test Harness

### Creating a Harness

```go
framework := testing.NewFramework()
plugin := NewMyPlugin()
harness := framework.NewHarness(plugin)
```

### Lifecycle Methods

```go
// Initialize plugin
config := framework.FixtureConfig("valid")
err := harness.Initialize(config)

// Execute plugin
output, err := harness.Execute(input)

// Stop plugin
err := harness.Stop()

// Cleanup resources
err := harness.Cleanup()
```

### State Inspection

```go
// Get plugin state
state := harness.GetState()

// Verify state
testing.AssertEqual(t, state.Status, "running")

// Get execution history
history := harness.GetExecutionHistory()
for _, execution := range history {
    fmt.Printf("Input: %v, Output: %v, Duration: %v\n",
        execution.Input,
        execution.Output,
        execution.Duration)
}
```

---

## Fixtures

### Using Fixtures

```go
framework := testing.NewFramework()

// Get predefined fixtures
validConfig := framework.FixtureConfig("valid")
invalidConfig := framework.FixtureConfig("invalid")
emptyInput := framework.FixtureInput("empty")
largeInput := framework.FixtureInput("large")
```

### Registering Custom Fixtures

```go
// Register config fixture
framework.RegisterFixture("my-config", testing.Fixture{
    Type: "config",
    Data: map[string]interface{}{
        "timeout": 30,
        "retries": 3,
    },
})

// Register input fixture
framework.RegisterFixture("special-input", testing.Fixture{
    Type: "input",
    Data: "special test data",
})

// Use custom fixture
config := framework.FixtureConfig("my-config")
input := framework.FixtureInput("special-input")
```

### Built-in Fixtures

- `valid` - Valid configuration
- `invalid` - Invalid configuration
- `minimal` - Minimal configuration
- `maximal` - Maximum configuration
- `empty` - Empty input
- `simple` - Simple input
- `complex` - Complex input
- `large` - Large input dataset

---

## Assertions

### Basic Assertions

```go
// Error assertions
testing.AssertNoError(t, err)
testing.AssertError(t, err)
testing.AssertErrorContains(t, err, "expected substring")

// Value assertions
testing.AssertEqual(t, actual, expected)
testing.AssertNotEqual(t, actual, notExpected)
testing.AssertNil(t, value)
testing.AssertNotNil(t, value)

// Boolean assertions
testing.AssertTrue(t, condition)
testing.AssertFalse(t, condition)
```

### Plugin-Specific Assertions

```go
// State assertions
testing.AssertPluginState(t, harness, "running")
testing.AssertPluginHealthy(t, harness)

// Output assertions
testing.AssertOutput(t, output, expected)
testing.AssertOutputContains(t, output, substring)
testing.AssertOutputType(t, output, expectedType)

// Execution assertions
testing.AssertExecutionTime(t, duration, maxDuration)
testing.AssertMemoryUsage(t, bytes, maxBytes)
```

---

## Mocks

### Mock Plugin

```go
// Create mock plugin
mock := testing.NewMockPlugin("test-plugin")

// Configure behavior
mock.InitializeFunc = func(config interface{}) error {
    return nil // Success
}

mock.ExecuteFunc = func(input interface{}) (interface{}, error) {
    return "mocked output", nil
}

mock.ShutdownFunc = func() error {
    return nil
}

// Use in tests
harness := framework.NewHarness(mock)
err := harness.Initialize(config)
output, err := harness.Execute(input)
```

### Mock Plugin Manager

```go
mockManager := testing.NewMockPluginManager()

// Configure mock behavior
mockManager.LoadPluginFunc = func(name string) error {
    return nil // Simulate success
}

mockManager.GetPluginFunc = func(name string) (Plugin, error) {
    return mockPlugin, nil
}

// Use in tests
manager := mockManager
err := manager.LoadPlugin("test-plugin")
plugin, err := manager.GetPlugin("test-plugin")
```

### Mock Event Bus

```go
mockEventBus := testing.NewMockEventBus()

// Record published events
mockEventBus.RecordEvents = true

// Verify event was published
mockEventBus.AssertEventPublished(t, "plugin.loaded")
mockEventBus.AssertEventData(t, "plugin.loaded", expectedData)
```

---

## Benchmarking

### Basic Benchmark

```go
func BenchmarkPluginExecution(b *testing.B) {
    framework := testing.NewFramework()
    plugin := NewMyPlugin()
    harness := framework.NewHarness(plugin)

    config := framework.FixtureConfig("valid")
    harness.Initialize(config)

    input := framework.FixtureInput("simple")

    // Reset timer before test loop
    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        harness.Execute(input)
    }
}
```

### Performance Benchmarks

```go
// Throughput benchmark
func BenchmarkPluginThroughput(b *testing.B) {
    framework := testing.NewFramework()
    benchmark := framework.NewBenchmark(plugin)

    result := benchmark.MeasureThroughput(b, input, time.Second)
    b.Logf("Throughput: %d ops/sec", result.OpsPerSecond)
}

// Latency benchmark
func BenchmarkPluginLatency(b *testing.B) {
    framework := testing.NewFramework()
    benchmark := framework.NewBenchmark(plugin)

    result := benchmark.MeasureLatency(b, input, 1000)
    b.Logf("P50: %v, P95: %v, P99: %v",
        result.P50,
        result.P95,
        result.P99)
}

// Memory benchmark
func BenchmarkPluginMemory(b *testing.B) {
    framework := testing.NewFramework()
    benchmark := framework.NewBenchmark(plugin)

    result := benchmark.MeasureMemory(b, input)
    b.Logf("Memory allocated: %d bytes", result.BytesAllocated)
}
```

---

## Coverage Analysis

### Generate Coverage Report

```go
func TestMain(m *testing.M) {
    framework := testing.NewFramework()
    coverage := framework.NewCoverageAnalyzer()

    // Run tests with coverage
    coverage.Start()
    exitCode := m.Run()
    coverage.Stop()

    // Generate report
    report := coverage.GenerateReport()
    report.SaveHTML("coverage.html")
    report.SaveJSON("coverage.json")

    // Check coverage threshold
    if report.Percentage < 80.0 {
        fmt.Printf("Coverage %0.2f%% below threshold 80%%\n", report.Percentage)
        os.Exit(1)
    }

    os.Exit(exitCode)
}
```

### Coverage Report

```go
report := coverage.GenerateReport()

fmt.Printf("Overall Coverage: %0.2f%%\n", report.Percentage)
fmt.Printf("Lines Covered: %d / %d\n", report.LinesCovered, report.TotalLines)
fmt.Printf("Functions Covered: %d / %d\n", report.FunctionsCovered, report.TotalFunctions)

// Uncovered lines
for file, lines := range report.UncoveredLines {
    fmt.Printf("%s: lines %v not covered\n", file, lines)
}
```

---

## Builder Pattern

### Fluent Test Building

```go
framework := testing.NewFramework()

// Build complex test scenario
test := framework.NewBuilder().
    WithPlugin(NewMyPlugin()).
    WithConfig(customConfig).
    WithInput("test input").
    WithExpectedOutput("expected output").
    WithTimeout(30 * time.Second).
    WithCleanup(func() {
        // Custom cleanup
    }).
    Build()

// Run test
err := test.Run(t)
testing.AssertNoError(t, err)
```

### Table-Driven Tests with Builder

```go
tests := []struct {
    name    string
    builder *testing.TestBuilder
}{
    {
        name: "valid input",
        builder: framework.NewBuilder().
            WithPlugin(plugin).
            WithInput("valid").
            ExpectSuccess(),
    },
    {
        name: "invalid input",
        builder: framework.NewBuilder().
            WithPlugin(plugin).
            WithInput("invalid").
            ExpectError("validation failed"),
    },
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        err := tt.builder.Build().Run(t)
        testing.AssertNoError(t, err)
    })
}
```

---

## Integration Testing

### End-to-End Plugin Test

```go
func TestPluginIntegration(t *testing.T) {
    framework := testing.NewFramework()

    // Setup complete environment
    manager := setupPluginManager(t)
    eventBus := setupEventBus(t)
    storage := setupStorage(t)

    // Create integration test
    integration := framework.NewIntegrationTest().
        WithPluginManager(manager).
        WithEventBus(eventBus).
        WithStorage(storage)

    // Load plugin
    err := integration.LoadPlugin("my-plugin")
    testing.AssertNoError(t, err)

    // Execute workflow
    result, err := integration.ExecuteWorkflow([]string{
        "initialize",
        "process",
        "finalize",
    })
    testing.AssertNoError(t, err)
    testing.AssertEqual(t, result.Status, "success")

    // Verify side effects
    events := integration.GetPublishedEvents()
    testing.AssertEqual(t, len(events), 3)

    storage := integration.GetStorageWrites()
    testing.AssertEqual(t, len(storage), 1)
}
```

---

## API Reference

### Framework Methods

| Method | Description |
|--------|-------------|
| `NewFramework()` | Create new test framework |
| `NewHarness(plugin)` | Create test harness for plugin |
| `NewTestSuite(name)` | Create test suite |
| `FixtureConfig(name)` | Get config fixture |
| `FixtureInput(name)` | Get input fixture |
| `RegisterFixture(name, fixture)` | Register custom fixture |
| `NewBenchmark(plugin)` | Create benchmark harness |
| `NewCoverageAnalyzer()` | Create coverage analyzer |

### TestHarness Methods

| Method | Description |
|--------|-------------|
| `Initialize(config)` | Initialize plugin |
| `Execute(input)` | Execute plugin |
| `Stop()` | Stop plugin |
| `Cleanup()` | Cleanup resources |
| `GetState()` | Get plugin state |
| `GetExecutionHistory()` | Get execution history |

### Assertion Functions

| Function | Description |
|----------|-------------|
| `AssertNoError(t, err)` | Assert no error occurred |
| `AssertError(t, err)` | Assert error occurred |
| `AssertEqual(t, actual, expected)` | Assert values equal |
| `AssertOutput(t, output, expected)` | Assert output matches |
| `AssertPluginState(t, harness, state)` | Assert plugin state |

---

## Best Practices

1. **Use fixtures** for common test data
2. **Test all lifecycle phases**: init, execute, stop, cleanup
3. **Test error conditions** not just happy path
4. **Use table-driven tests** for multiple scenarios
5. **Mock external dependencies** for isolation
6. **Measure performance** with benchmarks
7. **Track coverage** and maintain 80%+ threshold
8. **Clean up resources** in test cleanup functions

---

## Examples

See the `examples/` directory for complete examples:
- `basic_test_example.go` - Simple plugin testing
- `suite_test_example.go` - Test suite usage
- `benchmark_example.go` - Performance benchmarking
- `integration_test_example.go` - End-to-end testing

---

## Dependencies

- Standard library `testing` package
- Compatible with all Go testing tools

---

## License

Part of GoMeta - Code Generation Framework
See main repository for license details

---

## Maintainer

Plugin Testing Framework - Phase 3 Implementation
Generated with [Claude Code](https://claude.com/claude-code)
Co-Authored-By: Claude <noreply@anthropic.com>

---

**Last Updated**: November 2, 2025
**PR #200**: Plugin Testing Framework Implementation
**Status**: ✅ Production Ready
