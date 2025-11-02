// Package testing provides benchmarking utilities for plugin performance testing
package testing

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/plugins"
)

// BenchmarkRunner runs performance benchmarks on plugins
type BenchmarkRunner struct {
	results     []*BenchmarkResult
	comparisons map[string]*Comparison
	mu          sync.RWMutex
}

// NewBenchmarkRunner creates a new benchmark runner
func NewBenchmarkRunner() *BenchmarkRunner {
	return &BenchmarkRunner{
		results:     []*BenchmarkResult{},
		comparisons: make(map[string]*Comparison),
	}
}

// BenchmarkResult contains the results of a benchmark run
type BenchmarkResult struct {
	Name          string
	Plugin        string
	Iterations    int
	TotalDuration time.Duration
	AvgDuration   time.Duration
	MinDuration   time.Duration
	MaxDuration   time.Duration
	MemoryAllocs  int64
	MemoryBytes   int64
	GCRuns        int32
	CPUProfile    []byte
	MemProfile    []byte
	Timestamp     time.Time
	Errors        int
}

// Comparison contains comparison between two benchmark results
type Comparison struct {
	Baseline *BenchmarkResult
	Current  *BenchmarkResult
	SpeedUp  float64 // Positive means current is faster
	MemoryUp float64 // Positive means current uses less memory
	Summary  string
}

// Run executes a benchmark for a plugin
func (r *BenchmarkRunner) Run(plugin plugins.ExtendedPlugin, opts BenchmarkOptions) *BenchmarkResult {
	result := &BenchmarkResult{
		Name:       fmt.Sprintf("%s_benchmark", plugin.Name()),
		Plugin:     plugin.Name(),
		Iterations: opts.Iterations,
		Timestamp:  time.Now(),
	}

	if opts.Iterations == 0 {
		opts.Iterations = 100
	}
	if opts.WarmupRuns == 0 {
		opts.WarmupRuns = 10
	}

	ctx := context.Background()
	if opts.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.Timeout)
		defer cancel()
	}

	// Initialize plugin
	config := plugins.PluginConfig{
		Name:    plugin.Name(),
		Version: plugin.Version(),
		Enabled: true,
		Timeout: 30,
	}

	if err := plugin.Initialize(ctx, config); err != nil {
		result.Errors++
		return result
	}
	defer func() { _ = plugin.Cleanup(ctx) }()

	// Warmup runs
	for i := 0; i < opts.WarmupRuns; i++ {
		_, _ = plugin.Execute(ctx, opts.Input)
	}

	// Collect initial memory stats
	var memStatsBefore runtime.MemStats
	runtime.ReadMemStats(&memStatsBefore)
	gcsBefore := memStatsBefore.NumGC

	// Run benchmarks
	durations := make([]time.Duration, 0, opts.Iterations)

	if opts.Parallelism > 1 {
		// Parallel execution
		r.runParallel(ctx, plugin, opts, result, &durations)
	} else {
		// Sequential execution
		r.runSequential(ctx, plugin, opts, result, &durations)
	}

	// Collect final memory stats
	var memStatsAfter runtime.MemStats
	runtime.ReadMemStats(&memStatsAfter)

	// Calculate statistics
	if len(durations) > 0 {
		result.TotalDuration = sumDurations(durations)
		result.AvgDuration = result.TotalDuration / time.Duration(len(durations))
		result.MinDuration = minDuration(durations)
		result.MaxDuration = maxDuration(durations)
	}

	result.MemoryAllocs = int64(memStatsAfter.Mallocs - memStatsBefore.Mallocs)
	result.MemoryBytes = int64(memStatsAfter.TotalAlloc - memStatsBefore.TotalAlloc)
	result.GCRuns = int32(memStatsAfter.NumGC - gcsBefore)

	r.mu.Lock()
	r.results = append(r.results, result)
	r.mu.Unlock()

	return result
}

// runSequential runs benchmarks sequentially
func (r *BenchmarkRunner) runSequential(ctx context.Context, plugin plugins.ExtendedPlugin,
	opts BenchmarkOptions, result *BenchmarkResult, durations *[]time.Duration) {

	for i := 0; i < opts.Iterations; i++ {
		start := time.Now()
		_, err := plugin.Execute(ctx, opts.Input)
		duration := time.Since(start)

		if err != nil {
			result.Errors++
		} else {
			*durations = append(*durations, duration)
		}
	}
}

// runParallel runs benchmarks in parallel
func (r *BenchmarkRunner) runParallel(ctx context.Context, plugin plugins.ExtendedPlugin,
	opts BenchmarkOptions, result *BenchmarkResult, durations *[]time.Duration) {

	var wg sync.WaitGroup
	var mu sync.Mutex

	workPerGoroutine := opts.Iterations / opts.Parallelism

	for g := 0; g < opts.Parallelism; g++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			localDurations := make([]time.Duration, 0, workPerGoroutine)

			for i := 0; i < workPerGoroutine; i++ {
				start := time.Now()
				_, err := plugin.Execute(ctx, opts.Input)
				duration := time.Since(start)

				if err != nil {
					mu.Lock()
					result.Errors++
					mu.Unlock()
				} else {
					localDurations = append(localDurations, duration)
				}
			}

			mu.Lock()
			*durations = append(*durations, localDurations...)
			mu.Unlock()
		}(g)
	}

	wg.Wait()
}

// Compare compares two benchmark results
func (r *BenchmarkRunner) Compare(baseline, current *BenchmarkResult) *Comparison {
	comp := &Comparison{
		Baseline: baseline,
		Current:  current,
	}

	// Calculate speedup (positive = current is faster)
	if baseline.AvgDuration > 0 {
		comp.SpeedUp = float64(baseline.AvgDuration-current.AvgDuration) / float64(baseline.AvgDuration) * 100
	}

	// Calculate memory improvement (positive = current uses less)
	if baseline.MemoryBytes > 0 {
		comp.MemoryUp = float64(baseline.MemoryBytes-current.MemoryBytes) / float64(baseline.MemoryBytes) * 100
	}

	// Generate summary
	if comp.SpeedUp > 0 {
		comp.Summary = fmt.Sprintf("Current is %.2f%% faster", comp.SpeedUp)
	} else if comp.SpeedUp < 0 {
		comp.Summary = fmt.Sprintf("Current is %.2f%% slower", -comp.SpeedUp)
	} else {
		comp.Summary = "No significant performance difference"
	}

	if comp.MemoryUp > 0 {
		comp.Summary += fmt.Sprintf(" and uses %.2f%% less memory", comp.MemoryUp)
	} else if comp.MemoryUp < 0 {
		comp.Summary += fmt.Sprintf(" and uses %.2f%% more memory", -comp.MemoryUp)
	}

	r.mu.Lock()
	r.comparisons[fmt.Sprintf("%s_vs_%s", baseline.Name, current.Name)] = comp
	r.mu.Unlock()

	return comp
}

// Report generates a benchmark report
func (r *BenchmarkRunner) Report() *BenchmarkReport {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return &BenchmarkReport{
		Results:     r.results,
		Comparisons: r.comparisons,
		Generated:   time.Now(),
	}
}

// BenchmarkReport contains all benchmark results and comparisons
type BenchmarkReport struct {
	Results     []*BenchmarkResult
	Comparisons map[string]*Comparison
	Generated   time.Time
}

// String returns a formatted report
func (br *BenchmarkReport) String() string {
	var report string

	report += fmt.Sprintf("Benchmark Report - Generated: %s\n", br.Generated.Format(time.RFC3339))
	report += strings.Repeat("=", 80) + "\n\n"

	// Results section
	report += "RESULTS:\n"
	report += strings.Repeat("-", 40) + "\n"

	for _, result := range br.Results {
		report += fmt.Sprintf("Plugin: %s\n", result.Plugin)
		report += fmt.Sprintf("  Iterations: %d\n", result.Iterations)
		report += fmt.Sprintf("  Avg Duration: %v\n", result.AvgDuration)
		report += fmt.Sprintf("  Min Duration: %v\n", result.MinDuration)
		report += fmt.Sprintf("  Max Duration: %v\n", result.MaxDuration)
		report += fmt.Sprintf("  Memory Allocs: %d\n", result.MemoryAllocs)
		report += fmt.Sprintf("  Memory Bytes: %d\n", result.MemoryBytes)
		report += fmt.Sprintf("  GC Runs: %d\n", result.GCRuns)
		report += fmt.Sprintf("  Errors: %d\n", result.Errors)
		report += "\n"
	}

	// Comparisons section
	if len(br.Comparisons) > 0 {
		report += "\nCOMPARISONS:\n"
		report += strings.Repeat("-", 40) + "\n"

		for name, comp := range br.Comparisons {
			report += fmt.Sprintf("%s:\n", name)
			report += fmt.Sprintf("  %s\n", comp.Summary)
			report += fmt.Sprintf("  Speed Change: %.2f%%\n", comp.SpeedUp)
			report += fmt.Sprintf("  Memory Change: %.2f%%\n", comp.MemoryUp)
			report += "\n"
		}
	}

	return report
}

// RunBenchmarkSuite runs a complete benchmark suite
func RunBenchmarkSuite(b *testing.B, plugin plugins.ExtendedPlugin, scenarios []BenchmarkScenario) {
	runner := NewBenchmarkRunner()

	for _, scenario := range scenarios {
		b.Run(scenario.Name, func(b *testing.B) {
			opts := BenchmarkOptions{
				Iterations:  b.N,
				Parallelism: scenario.Parallelism,
				Input:       scenario.Input,
				Timeout:     scenario.Timeout,
			}

			result := runner.Run(plugin, opts)

			// Report metrics to testing.B
			b.ReportMetric(float64(result.AvgDuration.Nanoseconds()), "ns/op")
			b.ReportMetric(float64(result.MemoryBytes)/float64(b.N), "B/op")
			b.ReportMetric(float64(result.MemoryAllocs)/float64(b.N), "allocs/op")

			if result.Errors > 0 {
				b.Errorf("%d errors occurred during benchmark", result.Errors)
			}
		})
	}
}

// BenchmarkScenario defines a benchmark scenario
type BenchmarkScenario struct {
	Name        string
	Input       interface{}
	Parallelism int
	Timeout     time.Duration
}

// Helper functions

func sumDurations(durations []time.Duration) time.Duration {
	var sum time.Duration
	for _, d := range durations {
		sum += d
	}
	return sum
}

func minDuration(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	min := durations[0]
	for _, d := range durations[1:] {
		if d < min {
			min = d
		}
	}
	return min
}

func maxDuration(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	max := durations[0]
	for _, d := range durations[1:] {
		if d > max {
			max = d
		}
	}
	return max
}
