# Observability Package Testing Guide

## Overview

This document describes the comprehensive test suite for the GoMeta observability package. The test suite ensures high quality, reliability, and thread-safety of all observability components.

## Test Coverage

**Current Coverage: 96.1%**

The test suite provides comprehensive coverage of all major components:

- ✅ MetricsCollector: 100% coverage
- ✅ TraceCollector: 100% coverage
- ✅ PerformanceTracker: 100% coverage
- ✅ PrometheusExporter: 100% coverage
- ✅ RuntimeMetricsCollector: 93.3%+
- ✅ Dashboard: 90%+
- ✅ HTTP Handlers: 85%+
- ✅ Log-Trace Correlation: 90%+
- ✅ Observable Logger: 95%+

## Test Files

### Core Component Tests

- **`metrics_test.go`** - MetricsCollector tests
  - Counter operations (increment, get, concurrent access)
  - Gauge operations (set, get, concurrent updates)
  - Histogram operations (record, percentile calculations)
  - Summary operations (sliding window, quantiles)
  - Label management
  - Thread-safety and race conditions

- **`trace_test.go`** - TraceCollector tests
  - Span lifecycle (start, complete, end)
  - Parent-child relationships
  - Trace context propagation
  - Span attributes and events
  - Concurrent span access
  - Capacity management and eviction

- **`performance_test.go`** - PerformanceTracker tests
  - Operation tracking
  - Module execution tracking
  - Pipeline stage tracking
  - Error handling and recording
  - Metrics/tracing enable/disable
  - Snapshot operations

- **`prometheus_test.go`** - PrometheusExporter tests
  - Counter export format
  - Gauge export format
  - Histogram export format
  - Summary export format
  - Metric name sanitization
  - Label formatting
  - HTTP handler integration

- **`runtime_metrics_test.go`** - RuntimeMetricsCollector tests
  - Start/stop lifecycle
  - Periodic collection
  - Forced collection
  - Interval management
  - Context cancellation
  - Integration with metrics collector

- **`dashboard_test.go`** - Dashboard tests
  - Report generation
  - Text rendering
  - JSON rendering
  - Compact rendering
  - Metric breakdown
  - Trace breakdown
  - Top modules/operations

- **`http_handlers_test.go`** - HTTP endpoint tests
  - Metrics endpoint
  - Dashboard endpoint (text, JSON, compact)
  - Health endpoint
  - Traces endpoint
  - Error handling
  - Content-Type headers

- **`logging_integration_test.go`** - Observable logger tests
  - Context logging with trace IDs
  - Log history management
  - Metric recording for log events
  - Concurrent logging
  - Memory management

- **`log_trace_correlation_test.go`** - Log-trace correlation tests
  - Finding spans with logs
  - Getting logs for span/trace
  - Log statistics calculation
  - Finding traces with error logs
  - Span logger integration

### Additional Test Files

- **`config_test.go`** - Configuration tests
  - Default config validation
  - Production config
  - Development config
  - Config validation rules
  - NewTrackerFromConfig

- **`module_wrapper_test.go`** - Module instrumentation tests
  - Module wrapping
  - Selective instrumentation
  - Metric recording for module operations
  - Trace generation for modules

- **`edge_cases_test.go`** - Edge case and boundary tests (NEW)
  - ID generation fallback paths
  - Nil safety checks
  - Empty/zero value handling
  - Concurrent modification scenarios
  - Capacity overflow handling
  - Error condition coverage

- **`benchmarks_test.go`** - Performance benchmarks
  - Metrics collection performance
  - Trace collection performance
  - Concurrent operations
  - Memory allocations
  - Full stack benchmarks

## Running Tests

### All Tests

```bash
go test ./internal/observability/
```

### With Coverage

```bash
go test -coverprofile=coverage.out ./internal/observability/
go tool cover -html=coverage.out  # View in browser
```

### With Race Detector

```bash
go test -race ./internal/observability/
```

### Specific Test

```bash
go test -v -run TestMetricsCollector_IncrementCounter ./internal/observability/
```

### Benchmarks

```bash
go test -bench=. -benchmem ./internal/observability/ -run=^$
```

### Specific Benchmark

```bash
go test -bench=BenchmarkMetricsCollector_IncrementCounter -benchmem ./internal/observability/
```

## Test Categories

### 1. Unit Tests

Test individual components in isolation:

```go
func TestNewMetricsCollector(t *testing.T) {
    collector := NewMetricsCollector()
    // Verify initialization
}
```

### 2. Integration Tests

Test interaction between components:

```go
func TestPerformanceTrackerIntegration(t *testing.T) {
    metrics := NewMetricsCollector()
    traces := NewTraceCollector(100)
    tracker := NewPerformanceTracker(metrics, traces)
    // Test full workflow
}
```

### 3. Concurrent Tests

Test thread-safety and race conditions:

```go
func TestConcurrentCounterAccess(t *testing.T) {
    var wg sync.WaitGroup
    // Spawn multiple goroutines
    // Verify no race conditions
}
```

### 4. Edge Case Tests

Test boundary conditions and error paths:

```go
func TestGenerateID_FallbackPath(t *testing.T) {
    // Test fallback when crypto/rand fails
}

func TestExtractTraceContext_WrongType(t *testing.T) {
    // Test with wrong context value type
}
```

### 5. Benchmark Tests

Measure performance and identify bottlenecks:

```go
func BenchmarkMetricsCollector_IncrementCounter(b *testing.B) {
    collector := NewMetricsCollector()
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        collector.IncrementCounter("test.counter", 1)
    }
}
```

## Test Patterns

### Table-Driven Tests

Used for testing multiple scenarios:

```go
tests := []struct {
    name      string
    input     interface{}
    expectErr bool
}{
    {"valid input", validData, false},
    {"invalid input", invalidData, true},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        // Test logic
    })
}
```

### Setup and Teardown

Common test setup:

```go
func setupTest(t *testing.T) (*MetricsCollector, func()) {
    collector := NewMetricsCollector()
    cleanup := func() {
        collector.Reset()
    }
    return collector, cleanup
}

func TestSomething(t *testing.T) {
    collector, cleanup := setupTest(t)
    defer cleanup()
    // Test logic
}
```

### Parallel Testing

For independent tests:

```go
func TestConcurrentOperations(t *testing.T) {
    t.Parallel()
    // Test logic
}
```

## Thread Safety Verification

All tests pass with `-race` flag to detect data races:

```bash
go test -race ./internal/observability/
```

### Concurrent Access Patterns Tested

1. **Metrics Collection**
   - Multiple goroutines incrementing counters
   - Concurrent gauge updates
   - Parallel histogram recordings
   - Mixed read/write operations

2. **Trace Collection**
   - Concurrent span creation
   - Parallel span completion
   - Concurrent attribute updates
   - Simultaneous event additions

3. **Runtime Metrics**
   - Start/stop during collection
   - Interval changes while running
   - Forced collections during auto-collection

4. **Dashboard/Handlers**
   - Concurrent report generation
   - Parallel endpoint access
   - Mixed read/write to shared state

## Coverage Goals

- **Minimum Target**: 85% (required by issue #489)
- **Actual Achievement**: 96.1% ✅
- **Aspirational Goal**: 95%+ (exceeded) ✅

### Coverage by Component

| Component | Coverage | Status |
|-----------|----------|--------|
| MetricsCollector | 100% | ✅ |
| TraceCollector | 100% | ✅ |
| PerformanceTracker | 100% | ✅ |
| PrometheusExporter | 100% | ✅ |
| RuntimeMetrics | 93.3% | ✅ |
| Dashboard | 90%+ | ✅ |
| HTTPHandlers | 85%+ | ✅ |
| LogCorrelation | 90%+ | ✅ |
| ObservableLogger | 95%+ | ✅ |

## Edge Cases Covered

### Nil Safety
- ExtractTraceContext with nil context
- RuntimeMetricsCollector with nil metrics
- Empty label maps
- Nil attribute values

### Boundary Conditions
- Empty histograms
- Non-existent metrics
- Zero/negative values
- Maximum capacity handling
- Overflow scenarios

### Error Conditions
- Invalid percentile values
- Missing context data
- Type assertion failures
- Concurrent reset operations

### Concurrency
- Race conditions in all components
- Simultaneous read/write
- Rapid start/stop cycles
- Concurrent initialization

## Benchmark Results

Benchmarks verify performance characteristics:

- **Metrics Collection**: Sub-microsecond operations
- **Trace Creation**: Low overhead (<10μs)
- **Histogram Recording**: Efficient value tracking
- **Dashboard Generation**: Acceptable latency (<1ms)
- **Concurrent Operations**: Linear scaling

## Test Maintenance

### Adding New Tests

1. Follow existing patterns (table-driven, setup/teardown)
2. Include concurrent access tests for shared state
3. Add edge case coverage
4. Update this documentation

### Test Naming Convention

- `Test<Component>_<Method>` - Basic test
- `Test<Component>_<Method>_<Scenario>` - Specific scenario
- `Test<Component>_<Method>Edge` - Edge case
- `TestConcurrent<Operation>` - Race condition test
- `Benchmark<Component>_<Method>` - Performance test

### Test Comments

All tests include descriptive comments:

```go
// TestMetricsCollector_IncrementCounter tests the counter increment operation.
// Verifies:
// - Initial value is 0
// - Counter increments correctly
// - Multiple increments accumulate
// - Thread-safe access
func TestMetricsCollector_IncrementCounter(t *testing.T) {
    // Test implementation
}
```

## CI/CD Integration

Tests are run automatically in CI pipeline:

1. **Build & Test**: `go test ./...`
2. **Race Detection**: `go test -race ./...`
3. **Coverage Check**: Fails if <85%
4. **Benchmark Regression**: Track performance over time

## Known Limitations

1. Some HTTP handler error paths require mocking (85%+ coverage acceptable)
2. Crypto/rand fallback difficult to test deterministically
3. Some timing-dependent tests may be flaky in constrained environments

## Future Improvements

- [ ] Add property-based testing (quickcheck)
- [ ] Increase dashboard coverage to 95%+
- [ ] Add chaos testing for observability under stress
- [ ] Benchmark comparisons across versions
- [ ] Test coverage for OpenTelemetry export (if added)

## References

- [Go Testing Package](https://pkg.go.dev/testing)
- [Table-Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
- [Race Detector](https://go.dev/doc/articles/race_detector)
- [Benchmarking](https://pkg.go.dev/testing#hdr-Benchmarks)

---

**Last Updated**: 2025-11-10
**Test Coverage**: 96.1%
**Total Tests**: 150+
**Race Detection**: ✅ Clean
**Benchmark Tests**: 30+
