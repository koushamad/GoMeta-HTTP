package builder

import (
	"fmt"
	"testing"
	"time"
)

func TestNewResultCollector(t *testing.T) {
	collector := NewResultCollector()

	if collector == nil {
		t.Fatal("NewResultCollector() returned nil")
	}

	if collector.Count() != 0 {
		t.Errorf("New collector should be empty, got %d results", collector.Count())
	}
}

func TestResultCollectorAdd(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewBuildResult("target1", "/path/1", nil, time.Second)
	result2 := NewBuildError("target2", fmt.Errorf("error"), time.Second)

	collector.Add(result1)
	collector.Add(result2)

	if collector.Count() != 2 {
		t.Errorf("Count() = %d, want 2", collector.Count())
	}
}

func TestResultCollectorAddAll(t *testing.T) {
	collector := NewResultCollector()

	results := []*BuildResult{
		NewBuildResult("target1", "/path/1", nil, time.Second),
		NewBuildResult("target2", "/path/2", nil, time.Second),
		NewBuildError("target3", fmt.Errorf("error"), time.Second),
	}

	collector.AddAll(results)

	if collector.Count() != 3 {
		t.Errorf("Count() = %d, want 3", collector.Count())
	}
}

func TestResultCollectorGetSuccessful(t *testing.T) {
	collector := NewResultCollector()

	collector.Add(NewBuildResult("target1", "/path/1", nil, time.Second))
	collector.Add(NewBuildError("target2", fmt.Errorf("error"), time.Second))
	collector.Add(NewBuildResult("target3", "/path/3", nil, time.Second))

	successful := collector.GetSuccessful()

	if len(successful) != 2 {
		t.Errorf("GetSuccessful() returned %d results, want 2", len(successful))
	}

	for _, result := range successful {
		if !result.Success {
			t.Error("GetSuccessful() returned non-successful result")
		}
	}
}

func TestResultCollectorGetFailed(t *testing.T) {
	collector := NewResultCollector()

	collector.Add(NewBuildResult("target1", "/path/1", nil, time.Second))
	collector.Add(NewBuildError("target2", fmt.Errorf("error"), time.Second))
	collector.Add(NewBuildError("target3", fmt.Errorf("error"), time.Second))

	failed := collector.GetFailed()

	if len(failed) != 2 {
		t.Errorf("GetFailed() returned %d results, want 2", len(failed))
	}

	for _, result := range failed {
		if result.Success {
			t.Error("GetFailed() returned successful result")
		}
	}
}

func TestResultCollectorGetByTarget(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewBuildResult("target1", "/path/1", nil, time.Second)
	result2 := NewBuildResult("target2", "/path/2", nil, time.Second)

	collector.Add(result1)
	collector.Add(result2)

	found := collector.GetByTarget("target1")
	if found == nil {
		t.Fatal("GetByTarget('target1') returned nil")
	}

	if found.Target != "target1" {
		t.Errorf("GetByTarget() returned wrong target: %s", found.Target)
	}

	notFound := collector.GetByTarget("nonexistent")
	if notFound != nil {
		t.Error("GetByTarget() should return nil for non-existent target")
	}
}

func TestResultCollectorHasErrors(t *testing.T) {
	collector := NewResultCollector()

	if collector.HasErrors() {
		t.Error("Empty collector should not have errors")
	}

	collector.Add(NewBuildResult("target1", "/path/1", nil, time.Second))

	if collector.HasErrors() {
		t.Error("Collector with only successful results should not have errors")
	}

	collector.Add(NewBuildError("target2", fmt.Errorf("error"), time.Second))

	if !collector.HasErrors() {
		t.Error("Collector with failed result should have errors")
	}
}

func TestResultCollectorClear(t *testing.T) {
	collector := NewResultCollector()

	collector.Add(NewBuildResult("target1", "/path/1", nil, time.Second))
	collector.Add(NewBuildResult("target2", "/path/2", nil, time.Second))

	collector.Clear()

	if collector.Count() != 0 {
		t.Errorf("Count() after Clear() = %d, want 0", collector.Count())
	}
}

func TestResultCollectorGetStats(t *testing.T) {
	collector := NewResultCollector()

	// Add successful result
	successValidation := &ValidationResult{
		Success: true,
	}
	collector.Add(NewBuildResult("target1", "/path/1", successValidation, time.Second))

	// Add failed result
	collector.Add(NewBuildError("target2", fmt.Errorf("error"), time.Second))

	// Add result with validation errors (still marked as successful BuildResult)
	validationResult := &ValidationResult{
		Success:       false,
		CompileErrors: []*CompileError{{Message: "error"}},
		VetIssues:     []*VetIssue{{Message: "warning"}},
		TestFailures:  []*TestFailure{{Message: "failed"}},
	}
	collector.Add(NewBuildResult("target3", "", validationResult, time.Second))

	stats := collector.GetStats()

	if stats.TotalBuilds != 3 {
		t.Errorf("TotalBuilds = %d, want 3", stats.TotalBuilds)
	}

	// Both BuildResult with success=true are counted as successful
	// (The validation result doesn't affect BuildResult.Success)
	if stats.SuccessfulBuilds != 2 {
		t.Errorf("SuccessfulBuilds = %d, want 2", stats.SuccessfulBuilds)
	}

	if stats.FailedBuilds != 1 {
		t.Errorf("FailedBuilds = %d, want 1", stats.FailedBuilds)
	}

	if stats.TotalCompileErrors != 1 {
		t.Errorf("TotalCompileErrors = %d, want 1", stats.TotalCompileErrors)
	}

	if stats.TotalVetIssues != 1 {
		t.Errorf("TotalVetIssues = %d, want 1", stats.TotalVetIssues)
	}

	if stats.TotalTestFailures != 1 {
		t.Errorf("TotalTestFailures = %d, want 1", stats.TotalTestFailures)
	}
}

func TestResultCollectorFilter(t *testing.T) {
	collector := NewResultCollector()

	collector.Add(NewBuildResult("target1", "/path/1", nil, time.Second))
	collector.Add(NewBuildError("target2", fmt.Errorf("error"), time.Second))
	collector.Add(NewBuildResult("target3", "/path/3", nil, time.Second*2))

	// Filter successful results
	filtered := collector.Filter(func(r *BuildResult) bool {
		return r.Success
	})

	if len(filtered) != 2 {
		t.Errorf("Filter() returned %d results, want 2", len(filtered))
	}

	// Filter by duration
	filtered = collector.Filter(func(r *BuildResult) bool {
		return r.Duration > time.Second
	})

	if len(filtered) != 1 {
		t.Errorf("Filter() returned %d results, want 1", len(filtered))
	}
}

func TestResultCollectorUpdate(t *testing.T) {
	collector := NewResultCollector()

	original := NewBuildResult("target1", "/path/1", nil, time.Second)
	collector.Add(original)

	updated := NewBuildResult("target1", "/path/2", nil, time.Second*2)
	collector.Update(updated)

	if collector.Count() != 1 {
		t.Errorf("Count() after Update() = %d, want 1", collector.Count())
	}

	result := collector.GetByTarget("target1")
	if result.ArtifactPath != "/path/2" {
		t.Errorf("ArtifactPath = %s, want /path/2", result.ArtifactPath)
	}

	if result.Duration != time.Second*2 {
		t.Errorf("Duration = %v, want %v", result.Duration, time.Second*2)
	}
}

func TestResultCollectorMerge(t *testing.T) {
	collector1 := NewResultCollector()
	collector1.Add(NewBuildResult("target1", "/path/1", nil, time.Second))

	collector2 := NewResultCollector()
	collector2.Add(NewBuildResult("target2", "/path/2", nil, time.Second))
	collector2.Add(NewBuildResult("target3", "/path/3", nil, time.Second))

	collector1.Merge(collector2)

	if collector1.Count() != 3 {
		t.Errorf("Count() after Merge() = %d, want 3", collector1.Count())
	}
}

func TestResultCollectorClone(t *testing.T) {
	original := NewResultCollector()
	original.Add(NewBuildResult("target1", "/path/1", nil, time.Second))

	clone := original.Clone()

	if clone.Count() != original.Count() {
		t.Error("Clone has different count than original")
	}

	// Verify independence
	clone.Add(NewBuildResult("target2", "/path/2", nil, time.Second))

	if original.Count() == clone.Count() {
		t.Error("Modifying clone affected original")
	}
}

func TestResultCollectorConcurrency(t *testing.T) {
	collector := NewResultCollector()

	// Concurrent writes
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(n int) {
			result := NewBuildResult(fmt.Sprintf("target%d", n), "/path", nil, time.Second)
			collector.Add(result)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	if collector.Count() != 10 {
		t.Errorf("Count() after concurrent adds = %d, want 10", collector.Count())
	}
}
