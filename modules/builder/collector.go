package builder

import (
	"sync"
)

// ResultCollector collects and manages build results
type ResultCollector struct {
	// results stores all build results
	results []*BuildResult
	// mutex protects concurrent access
	mutex sync.RWMutex
}

// NewResultCollector creates a new result collector
func NewResultCollector() *ResultCollector {
	return &ResultCollector{
		results: make([]*BuildResult, 0),
	}
}

// Add adds a build result to the collector
func (c *ResultCollector) Add(result *BuildResult) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.results = append(c.results, result)
}

// AddAll adds multiple build results to the collector
func (c *ResultCollector) AddAll(results []*BuildResult) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.results = append(c.results, results...)
}

// GetAll returns all collected results
func (c *ResultCollector) GetAll() []*BuildResult {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// Return a copy to prevent external modification
	results := make([]*BuildResult, len(c.results))
	copy(results, c.results)
	return results
}

// GetSuccessful returns all successful build results
func (c *ResultCollector) GetSuccessful() []*BuildResult {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	successful := make([]*BuildResult, 0)
	for _, result := range c.results {
		if result.Success {
			successful = append(successful, result)
		}
	}
	return successful
}

// GetFailed returns all failed build results
func (c *ResultCollector) GetFailed() []*BuildResult {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	failed := make([]*BuildResult, 0)
	for _, result := range c.results {
		if !result.Success {
			failed = append(failed, result)
		}
	}
	return failed
}

// GetByTarget returns the build result for a specific target
func (c *ResultCollector) GetByTarget(target string) *BuildResult {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	for _, result := range c.results {
		if result.Target == target {
			return result
		}
	}
	return nil
}

// Count returns the total number of results
func (c *ResultCollector) Count() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return len(c.results)
}

// SuccessCount returns the number of successful builds
func (c *ResultCollector) SuccessCount() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	count := 0
	for _, result := range c.results {
		if result.Success {
			count++
		}
	}
	return count
}

// FailureCount returns the number of failed builds
func (c *ResultCollector) FailureCount() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	count := 0
	for _, result := range c.results {
		if !result.Success {
			count++
		}
	}
	return count
}

// HasErrors returns true if any builds failed
func (c *ResultCollector) HasErrors() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	for _, result := range c.results {
		if !result.Success {
			return true
		}
	}
	return false
}

// Clear removes all results from the collector
func (c *ResultCollector) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.results = make([]*BuildResult, 0)
}

// GetStats returns build statistics
func (c *ResultCollector) GetStats() *BuildStats {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	stats := &BuildStats{
		TotalBuilds:        len(c.results),
		SuccessfulBuilds:   0,
		FailedBuilds:       0,
		TotalCompileErrors: 0,
		TotalVetIssues:     0,
		TotalTestFailures:  0,
		TotalDuration:      0,
	}

	for _, result := range c.results {
		if result.Success {
			stats.SuccessfulBuilds++
		} else {
			stats.FailedBuilds++
		}

		stats.TotalDuration += result.Duration

		if result.ValidationResult != nil {
			stats.TotalCompileErrors += len(result.ValidationResult.CompileErrors)
			stats.TotalVetIssues += len(result.ValidationResult.VetIssues)
			stats.TotalTestFailures += len(result.ValidationResult.TestFailures)
		}
	}

	stats.UpdateAverageDuration()

	return stats
}

// Remove removes a specific result by target
func (c *ResultCollector) Remove(target string) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for i, result := range c.results {
		if result.Target == target {
			// Remove by creating a new slice without this element
			c.results = append(c.results[:i], c.results[i+1:]...)
			return true
		}
	}
	return false
}

// Filter returns results matching the given predicate
func (c *ResultCollector) Filter(predicate func(*BuildResult) bool) []*BuildResult {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	filtered := make([]*BuildResult, 0)
	for _, result := range c.results {
		if predicate(result) {
			filtered = append(filtered, result)
		}
	}
	return filtered
}

// GetTargets returns all target names
func (c *ResultCollector) GetTargets() []string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	targets := make([]string, 0, len(c.results))
	for _, result := range c.results {
		targets = append(targets, result.Target)
	}
	return targets
}

// Contains checks if a result for the given target exists
func (c *ResultCollector) Contains(target string) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	for _, result := range c.results {
		if result.Target == target {
			return true
		}
	}
	return false
}

// Update updates an existing result or adds it if not found
func (c *ResultCollector) Update(result *BuildResult) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for i, existing := range c.results {
		if existing.Target == result.Target {
			c.results[i] = result
			return
		}
	}

	// Not found, add it
	c.results = append(c.results, result)
}

// GetValidationErrors returns all validation errors across all results
func (c *ResultCollector) GetValidationErrors() []*CompileError {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	errors := make([]*CompileError, 0)
	for _, result := range c.results {
		if result.ValidationResult != nil {
			errors = append(errors, result.ValidationResult.CompileErrors...)
		}
	}
	return errors
}

// GetVetIssues returns all vet issues across all results
func (c *ResultCollector) GetVetIssues() []*VetIssue {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	issues := make([]*VetIssue, 0)
	for _, result := range c.results {
		if result.ValidationResult != nil {
			issues = append(issues, result.ValidationResult.VetIssues...)
		}
	}
	return issues
}

// GetTestFailures returns all test failures across all results
func (c *ResultCollector) GetTestFailures() []*TestFailure {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	failures := make([]*TestFailure, 0)
	for _, result := range c.results {
		if result.ValidationResult != nil {
			failures = append(failures, result.ValidationResult.TestFailures...)
		}
	}
	return failures
}

// HasTarget checks if a specific target exists in the results
func (c *ResultCollector) HasTarget(target string) bool {
	return c.Contains(target)
}

// IsEmpty returns true if there are no results
func (c *ResultCollector) IsEmpty() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return len(c.results) == 0
}

// Merge merges results from another collector
func (c *ResultCollector) Merge(other *ResultCollector) {
	if other == nil {
		return
	}

	otherResults := other.GetAll()
	c.AddAll(otherResults)
}

// Clone creates a deep copy of the collector
func (c *ResultCollector) Clone() *ResultCollector {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	clone := NewResultCollector()
	clone.results = make([]*BuildResult, len(c.results))
	copy(clone.results, c.results)

	return clone
}
