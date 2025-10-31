package generator

import (
	"fmt"
	"sort"
	"time"
)

// ResultCollector collects and aggregates generation results
type ResultCollector struct {
	results []*GenerationResult
	stats   *GenerationStats
}

// NewResultCollector creates a new result collector
func NewResultCollector() *ResultCollector {
	return &ResultCollector{
		results: make([]*GenerationResult, 0),
		stats:   NewGenerationStats(),
	}
}

// Add adds a generation result
func (rc *ResultCollector) Add(result *GenerationResult) {
	if result == nil {
		return
	}

	rc.results = append(rc.results, result)
	rc.stats.AddResult(result)
}

// AddMultiple adds multiple generation results
func (rc *ResultCollector) AddMultiple(results []*GenerationResult) {
	for _, result := range results {
		rc.Add(result)
	}
}

// GetAll returns all results
func (rc *ResultCollector) GetAll() []*GenerationResult {
	return rc.results
}

// GetSuccessful returns only successful results
func (rc *ResultCollector) GetSuccessful() []*GenerationResult {
	successful := make([]*GenerationResult, 0)
	for _, result := range rc.results {
		if result.Success {
			successful = append(successful, result)
		}
	}
	return successful
}

// GetFailed returns only failed results
func (rc *ResultCollector) GetFailed() []*GenerationResult {
	failed := make([]*GenerationResult, 0)
	for _, result := range rc.results {
		if !result.Success {
			failed = append(failed, result)
		}
	}
	return failed
}

// GetByTarget returns results for a specific target
func (rc *ResultCollector) GetByTarget(target GenerationTarget) []*GenerationResult {
	return rc.stats.ResultsByTarget[target]
}

// GetByStruct returns results for a specific struct
func (rc *ResultCollector) GetByStruct(structName string) []*GenerationResult {
	return rc.stats.ResultsByStruct[structName]
}

// Count returns total number of results
func (rc *ResultCollector) Count() int {
	return len(rc.results)
}

// SuccessCount returns number of successful generations
func (rc *ResultCollector) SuccessCount() int {
	return rc.stats.SuccessCount
}

// ErrorCount returns number of failed generations
func (rc *ResultCollector) ErrorCount() int {
	return rc.stats.ErrorCount
}

// GetStats returns generation statistics
func (rc *ResultCollector) GetStats() *GenerationStats {
	return rc.stats
}

// Clear removes all results
func (rc *ResultCollector) Clear() {
	rc.results = make([]*GenerationResult, 0)
	rc.stats = NewGenerationStats()
}

// GetErrors returns all errors that occurred
func (rc *ResultCollector) GetErrors() []error {
	return rc.stats.Errors
}

// HasErrors returns true if any errors occurred
func (rc *ResultCollector) HasErrors() bool {
	return rc.stats.HasErrors()
}

// SortByDuration sorts results by generation duration (descending)
func (rc *ResultCollector) SortByDuration() {
	sort.Slice(rc.results, func(i, j int) bool {
		return rc.results[i].Duration > rc.results[j].Duration
	})
}

// SortBySize sorts results by content size (descending)
func (rc *ResultCollector) SortBySize() {
	sort.Slice(rc.results, func(i, j int) bool {
		return rc.results[i].Size > rc.results[j].Size
	})
}

// SortByStruct sorts results by struct name (ascending)
func (rc *ResultCollector) SortByStruct() {
	sort.Slice(rc.results, func(i, j int) bool {
		return rc.results[i].StructName < rc.results[j].StructName
	})
}

// GetSummary returns a human-readable summary
func (rc *ResultCollector) GetSummary() string {
	stats := rc.stats
	return fmt.Sprintf(
		"Generation Summary:\n"+
			"  Total Results: %d\n"+
			"  Successful: %d (%.1f%%)\n"+
			"  Failed: %d\n"+
			"  Files Generated: %d\n"+
			"  Total Size: %d bytes\n"+
			"  Total Duration: %v\n"+
			"  Average Duration: %v\n",
		rc.Count(),
		stats.SuccessCount,
		stats.SuccessRate(),
		stats.ErrorCount,
		stats.TotalFiles,
		stats.TotalSize,
		stats.TotalDuration,
		rc.getAverageDuration(),
	)
}

// getAverageDuration calculates average generation time
func (rc *ResultCollector) getAverageDuration() time.Duration {
	if len(rc.results) == 0 {
		return 0
	}
	return rc.stats.TotalDuration / time.Duration(len(rc.results))
}

// GenerationReport provides detailed reporting about generation results
type GenerationReport struct {
	// StartTime is when generation started
	StartTime time.Time

	// EndTime is when generation completed
	EndTime time.Time

	// Duration is total generation time
	Duration time.Duration

	// Stats contains aggregated statistics
	Stats *GenerationStats

	// Results contains all generation results
	Results []*GenerationResult

	// TargetSummary provides per-target statistics
	TargetSummary map[GenerationTarget]*TargetStats

	// StructSummary provides per-struct statistics
	StructSummary map[string]*StructStats
}

// TargetStats contains statistics for a specific generation target
type TargetStats struct {
	Target       GenerationTarget
	TotalCount   int
	SuccessCount int
	ErrorCount   int
	TotalSize    int
	TotalTime    time.Duration
}

// StructStats contains statistics for a specific struct
type StructStats struct {
	StructName   string
	TotalTargets int
	SuccessCount int
	ErrorCount   int
	TotalSize    int
	TotalTime    time.Duration
}

// NewGenerationReport creates a report from a result collector
func NewGenerationReport(collector *ResultCollector, startTime, endTime time.Time) *GenerationReport {
	report := &GenerationReport{
		StartTime:     startTime,
		EndTime:       endTime,
		Duration:      endTime.Sub(startTime),
		Stats:         collector.GetStats(),
		Results:       collector.GetAll(),
		TargetSummary: make(map[GenerationTarget]*TargetStats),
		StructSummary: make(map[string]*StructStats),
	}

	// Build target summary
	for target, results := range collector.stats.ResultsByTarget {
		stats := &TargetStats{
			Target:     target,
			TotalCount: len(results),
		}

		for _, result := range results {
			if result.Success {
				stats.SuccessCount++
				stats.TotalSize += result.Size
			} else {
				stats.ErrorCount++
			}
			stats.TotalTime += result.Duration
		}

		report.TargetSummary[target] = stats
	}

	// Build struct summary
	for structName, results := range collector.stats.ResultsByStruct {
		stats := &StructStats{
			StructName:   structName,
			TotalTargets: len(results),
		}

		for _, result := range results {
			if result.Success {
				stats.SuccessCount++
				stats.TotalSize += result.Size
			} else {
				stats.ErrorCount++
			}
			stats.TotalTime += result.Duration
		}

		report.StructSummary[structName] = stats
	}

	return report
}

// String returns formatted report
func (r *GenerationReport) String() string {
	return fmt.Sprintf(
		"Generation Report:\n"+
			"  Started: %s\n"+
			"  Completed: %s\n"+
			"  Duration: %v\n"+
			"  Total Generations: %d\n"+
			"  Successful: %d (%.1f%%)\n"+
			"  Failed: %d\n"+
			"  Files: %d\n"+
			"  Total Size: %d bytes\n",
		r.StartTime.Format(time.RFC3339),
		r.EndTime.Format(time.RFC3339),
		r.Duration,
		r.Stats.SuccessCount+r.Stats.ErrorCount,
		r.Stats.SuccessCount,
		r.Stats.SuccessRate(),
		r.Stats.ErrorCount,
		r.Stats.TotalFiles,
		r.Stats.TotalSize,
	)
}

// GetTargetReport returns formatted report for a specific target
func (r *GenerationReport) GetTargetReport(target GenerationTarget) string {
	stats, ok := r.TargetSummary[target]
	if !ok {
		return fmt.Sprintf("No results for target: %s\n", target)
	}

	return fmt.Sprintf(
		"Target: %s\n"+
			"  Total: %d\n"+
			"  Success: %d\n"+
			"  Errors: %d\n"+
			"  Size: %d bytes\n"+
			"  Time: %v\n",
		stats.Target,
		stats.TotalCount,
		stats.SuccessCount,
		stats.ErrorCount,
		stats.TotalSize,
		stats.TotalTime,
	)
}

// GetStructReport returns formatted report for a specific struct
func (r *GenerationReport) GetStructReport(structName string) string {
	stats, ok := r.StructSummary[structName]
	if !ok {
		return fmt.Sprintf("No results for struct: %s\n", structName)
	}

	return fmt.Sprintf(
		"Struct: %s\n"+
			"  Targets: %d\n"+
			"  Success: %d\n"+
			"  Errors: %d\n"+
			"  Size: %d bytes\n"+
			"  Time: %v\n",
		stats.StructName,
		stats.TotalTargets,
		stats.SuccessCount,
		stats.ErrorCount,
		stats.TotalSize,
		stats.TotalTime,
	)
}

// HasErrors returns true if any errors occurred
func (r *GenerationReport) HasErrors() bool {
	return r.Stats.HasErrors()
}

// GetErrorSummary returns a formatted list of errors
func (r *GenerationReport) GetErrorSummary() string {
	if !r.HasErrors() {
		return "No errors occurred"
	}

	summary := fmt.Sprintf("Errors (%d):\n", len(r.Stats.Errors))
	for i, err := range r.Stats.Errors {
		summary += fmt.Sprintf("  %d. %v\n", i+1, err)
	}

	return summary
}
