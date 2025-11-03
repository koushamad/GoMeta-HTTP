package commandreg

import (
	"time"
)

// GenerationResult represents the result of generating code for a command
type GenerationResult struct {
	CommandName string        // Command name
	FilePath    string        // Output file path
	Code        string        // Generated code
	Size        int           // Code size in bytes
	Duration    time.Duration // Generation duration
	Success     bool          // Whether generation succeeded
	Error       error         // Error if generation failed
}

// NewResult creates a successful result
func NewResult(name, path, code string, duration time.Duration) *GenerationResult {
	return &GenerationResult{
		CommandName: name,
		FilePath:    path,
		Code:        code,
		Size:        len(code),
		Duration:    duration,
		Success:     true,
		Error:       nil,
	}
}

// NewError creates a failed result
func NewError(name string, err error, duration time.Duration) *GenerationResult {
	return &GenerationResult{
		CommandName: name,
		Duration:    duration,
		Success:     false,
		Error:       err,
	}
}

// ResultCollector collects generation results
type ResultCollector struct {
	results []*GenerationResult
}

// NewResultCollector creates a new result collector
func NewResultCollector() *ResultCollector {
	return &ResultCollector{
		results: make([]*GenerationResult, 0),
	}
}

// Add adds a result
func (c *ResultCollector) Add(result *GenerationResult) {
	c.results = append(c.results, result)
}

// GetAll returns all results
func (c *ResultCollector) GetAll() []*GenerationResult {
	return c.results
}

// GetSuccessful returns successful results
func (c *ResultCollector) GetSuccessful() []*GenerationResult {
	successful := make([]*GenerationResult, 0)
	for _, r := range c.results {
		if r.Success {
			successful = append(successful, r)
		}
	}
	return successful
}

// GetFailed returns failed results
func (c *ResultCollector) GetFailed() []*GenerationResult {
	failed := make([]*GenerationResult, 0)
	for _, r := range c.results {
		if !r.Success {
			failed = append(failed, r)
		}
	}
	return failed
}

// SuccessCount returns count of successful generations
func (c *ResultCollector) SuccessCount() int {
	count := 0
	for _, r := range c.results {
		if r.Success {
			count++
		}
	}
	return count
}

// ErrorCount returns count of failed generations
func (c *ResultCollector) ErrorCount() int {
	count := 0
	for _, r := range c.results {
		if !r.Success {
			count++
		}
	}
	return count
}

// TotalSize returns total size of generated code
func (c *ResultCollector) TotalSize() int {
	total := 0
	for _, r := range c.results {
		if r.Success {
			total += r.Size
		}
	}
	return total
}

// Count returns total number of results
func (c *ResultCollector) Count() int {
	return len(c.results)
}

// Clear clears all results
func (c *ResultCollector) Clear() {
	c.results = make([]*GenerationResult, 0)
}

// HasErrors returns true if any result has errors
func (c *ResultCollector) HasErrors() bool {
	for _, r := range c.results {
		if !r.Success {
			return true
		}
	}
	return false
}

// Summary contains generation summary
type Summary struct {
	TotalCommands  int           // Total number of commands
	GeneratedFiles int           // Number of successfully generated files
	FailedFiles    int           // Number of failed generations
	TotalSize      int           // Total size of generated code in bytes
	ProcessingTime time.Duration // Total processing time
	Framework      string        // Framework used
}
