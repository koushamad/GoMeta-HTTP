package generator

import (
	"testing"
	"time"
)

// TestNewResultCollector tests result collector creation
func TestNewResultCollector(t *testing.T) {
	collector := NewResultCollector()

	if collector == nil {
		t.Fatal("NewResultCollector returned nil")
	}

	if collector.results == nil {
		t.Fatal("results not initialized")
	}

	if collector.stats == nil {
		t.Fatal("stats not initialized")
	}

	if collector.Count() != 0 {
		t.Fatalf("Expected count to be 0, got %d", collector.Count())
	}
}

// TestResultCollector_Add tests adding results
func TestResultCollector_Add(t *testing.T) {
	collector := NewResultCollector()

	result := NewGenerationResult("User", TargetModel, "model.tmpl", "/path/to/file.go", "content", time.Second)

	collector.Add(result)

	if collector.Count() != 1 {
		t.Fatalf("Expected count to be 1, got %d", collector.Count())
	}

	// Test adding nil (should be handled gracefully)
	collector.Add(nil)

	if collector.Count() != 1 {
		t.Fatal("Adding nil should not increase count")
	}
}

// TestResultCollector_AddMultiple tests adding multiple results
func TestResultCollector_AddMultiple(t *testing.T) {
	collector := NewResultCollector()

	results := []*GenerationResult{
		NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content1", time.Second),
		NewGenerationResult("Post", TargetModel, "model.tmpl", "/path2", "content2", time.Second),
		NewGenerationResult("User", TargetHandler, "handler.tmpl", "/path3", "content3", time.Second),
	}

	collector.AddMultiple(results)

	if collector.Count() != 3 {
		t.Fatalf("Expected count to be 3, got %d", collector.Count())
	}
}

// TestResultCollector_GetAll tests getting all results
func TestResultCollector_GetAll(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationError("Post", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second)

	collector.Add(result1)
	collector.Add(result2)

	all := collector.GetAll()

	if len(all) != 2 {
		t.Fatalf("Expected 2 results, got %d", len(all))
	}
}

// TestResultCollector_GetSuccessful tests getting successful results
func TestResultCollector_GetSuccessful(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationError("Post", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second)
	result3 := NewGenerationResult("Comment", TargetService, "service.tmpl", "/path3", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	successful := collector.GetSuccessful()

	if len(successful) != 2 {
		t.Fatalf("Expected 2 successful results, got %d", len(successful))
	}

	for _, result := range successful {
		if !result.Success {
			t.Fatal("GetSuccessful returned a failed result")
		}
	}
}

// TestResultCollector_GetFailed tests getting failed results
func TestResultCollector_GetFailed(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationError("Post", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second)
	result3 := NewGenerationError("Comment", TargetService, "service.tmpl", &testError{"error2"}, time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	failed := collector.GetFailed()

	if len(failed) != 2 {
		t.Fatalf("Expected 2 failed results, got %d", len(failed))
	}

	for _, result := range failed {
		if result.Success {
			t.Fatal("GetFailed returned a successful result")
		}
	}
}

// TestResultCollector_GetByTarget tests getting results by target
func TestResultCollector_GetByTarget(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationResult("Post", TargetModel, "model.tmpl", "/path2", "content", time.Second)
	result3 := NewGenerationResult("User", TargetHandler, "handler.tmpl", "/path3", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	modelResults := collector.GetByTarget(TargetModel)

	if len(modelResults) != 2 {
		t.Fatalf("Expected 2 model results, got %d", len(modelResults))
	}

	handlerResults := collector.GetByTarget(TargetHandler)

	if len(handlerResults) != 1 {
		t.Fatalf("Expected 1 handler result, got %d", len(handlerResults))
	}

	// Test non-existent target
	serviceResults := collector.GetByTarget(TargetService)
	if serviceResults != nil && len(serviceResults) != 0 {
		t.Fatalf("Expected 0 service results, got %d", len(serviceResults))
	}
}

// TestResultCollector_GetByStruct tests getting results by struct name
func TestResultCollector_GetByStruct(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationResult("User", TargetHandler, "handler.tmpl", "/path2", "content", time.Second)
	result3 := NewGenerationResult("Post", TargetModel, "model.tmpl", "/path3", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	userResults := collector.GetByStruct("User")

	if len(userResults) != 2 {
		t.Fatalf("Expected 2 User results, got %d", len(userResults))
	}

	postResults := collector.GetByStruct("Post")

	if len(postResults) != 1 {
		t.Fatalf("Expected 1 Post result, got %d", len(postResults))
	}
}

// TestResultCollector_Counts tests count methods
func TestResultCollector_Counts(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationError("Post", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second)
	result3 := NewGenerationResult("Comment", TargetService, "service.tmpl", "/path3", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	if collector.Count() != 3 {
		t.Fatalf("Expected total count 3, got %d", collector.Count())
	}

	if collector.SuccessCount() != 2 {
		t.Fatalf("Expected success count 2, got %d", collector.SuccessCount())
	}

	if collector.ErrorCount() != 1 {
		t.Fatalf("Expected error count 1, got %d", collector.ErrorCount())
	}
}

// TestResultCollector_GetStats tests getting statistics
func TestResultCollector_GetStats(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	collector.Add(result1)

	stats := collector.GetStats()

	if stats == nil {
		t.Fatal("GetStats returned nil")
	}

	if stats.SuccessCount != 1 {
		t.Fatalf("Expected stats.SuccessCount to be 1, got %d", stats.SuccessCount)
	}
}

// TestResultCollector_Clear tests clearing results
func TestResultCollector_Clear(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationResult("Post", TargetHandler, "handler.tmpl", "/path2", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)

	if collector.Count() != 2 {
		t.Fatalf("Expected count 2 before clear, got %d", collector.Count())
	}

	collector.Clear()

	if collector.Count() != 0 {
		t.Fatalf("Expected count 0 after clear, got %d", collector.Count())
	}

	if collector.SuccessCount() != 0 {
		t.Fatalf("Expected success count 0 after clear, got %d", collector.SuccessCount())
	}
}

// TestResultCollector_GetErrors tests getting all errors
func TestResultCollector_GetErrors(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationError("Post", TargetHandler, "handler.tmpl", &testError{"error1"}, time.Second)
	result3 := NewGenerationError("Comment", TargetService, "service.tmpl", &testError{"error2"}, time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	errors := collector.GetErrors()

	if len(errors) != 2 {
		t.Fatalf("Expected 2 errors, got %d", len(errors))
	}
}

// TestResultCollector_HasErrors tests HasErrors method
func TestResultCollector_HasErrors(t *testing.T) {
	collector := NewResultCollector()

	// Initially no errors
	if collector.HasErrors() {
		t.Fatal("Expected HasErrors to be false initially")
	}

	// Add successful result
	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	collector.Add(result1)

	if collector.HasErrors() {
		t.Fatal("Expected HasErrors to be false after successful result")
	}

	// Add error result
	result2 := NewGenerationError("Post", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second)
	collector.Add(result2)

	if !collector.HasErrors() {
		t.Fatal("Expected HasErrors to be true after error result")
	}
}

// TestResultCollector_SortByDuration tests sorting by duration
func TestResultCollector_SortByDuration(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Millisecond*100)
	result2 := NewGenerationResult("Post", TargetHandler, "handler.tmpl", "/path2", "content", time.Millisecond*300)
	result3 := NewGenerationResult("Comment", TargetService, "service.tmpl", "/path3", "content", time.Millisecond*200)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	collector.SortByDuration()

	results := collector.GetAll()

	// Should be sorted descending: 300ms, 200ms, 100ms
	if results[0].Duration != time.Millisecond*300 {
		t.Fatalf("Expected first result to have 300ms duration, got %v", results[0].Duration)
	}

	if results[1].Duration != time.Millisecond*200 {
		t.Fatalf("Expected second result to have 200ms duration, got %v", results[1].Duration)
	}

	if results[2].Duration != time.Millisecond*100 {
		t.Fatalf("Expected third result to have 100ms duration, got %v", results[2].Duration)
	}
}

// TestResultCollector_SortBySize tests sorting by size
func TestResultCollector_SortBySize(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "small", time.Second)
	result2 := NewGenerationResult("Post", TargetHandler, "handler.tmpl", "/path2", "medium content", time.Second)
	result3 := NewGenerationResult("Comment", TargetService, "service.tmpl", "/path3", "large", time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	collector.SortBySize()

	results := collector.GetAll()

	// Should be sorted descending by size
	if results[0].Size < results[1].Size {
		t.Fatal("Results not sorted by size correctly")
	}

	if results[1].Size < results[2].Size {
		t.Fatal("Results not sorted by size correctly")
	}
}

// TestResultCollector_SortByStruct tests sorting by struct name
func TestResultCollector_SortByStruct(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationResult("Comment", TargetHandler, "handler.tmpl", "/path2", "content", time.Second)
	result3 := NewGenerationResult("Post", TargetService, "service.tmpl", "/path3", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	collector.SortByStruct()

	results := collector.GetAll()

	// Should be sorted ascending: Comment, Post, User
	if results[0].StructName != "Comment" {
		t.Fatalf("Expected first struct to be 'Comment', got '%s'", results[0].StructName)
	}

	if results[1].StructName != "Post" {
		t.Fatalf("Expected second struct to be 'Post', got '%s'", results[1].StructName)
	}

	if results[2].StructName != "User" {
		t.Fatalf("Expected third struct to be 'User', got '%s'", results[2].StructName)
	}
}

// TestResultCollector_GetSummary tests summary generation
func TestResultCollector_GetSummary(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationError("Post", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second)

	collector.Add(result1)
	collector.Add(result2)

	summary := collector.GetSummary()

	if summary == "" {
		t.Fatal("GetSummary returned empty string")
	}

	// Summary should contain key information
	// (just verify it's not empty, detailed content checking is brittle)
}

// TestNewGenerationReport tests report creation
func TestNewGenerationReport(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationResult("Post", TargetModel, "model.tmpl", "/path2", "content", time.Second)
	result3 := NewGenerationResult("User", TargetHandler, "handler.tmpl", "/path3", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)
	collector.Add(result3)

	startTime := time.Now().Add(-time.Minute)
	endTime := time.Now()

	report := NewGenerationReport(collector, startTime, endTime)

	if report == nil {
		t.Fatal("NewGenerationReport returned nil")
	}

	if report.StartTime != startTime {
		t.Fatal("StartTime not set correctly")
	}

	if report.EndTime != endTime {
		t.Fatal("EndTime not set correctly")
	}

	if report.Stats == nil {
		t.Fatal("Stats not set")
	}

	if len(report.Results) != 3 {
		t.Fatalf("Expected 3 results, got %d", len(report.Results))
	}

	if report.TargetSummary == nil {
		t.Fatal("TargetSummary not initialized")
	}

	if report.StructSummary == nil {
		t.Fatal("StructSummary not initialized")
	}

	// Check target summary
	modelStats, ok := report.TargetSummary[TargetModel]
	if !ok {
		t.Fatal("TargetModel not in TargetSummary")
	}

	if modelStats.TotalCount != 2 {
		t.Fatalf("Expected 2 model results, got %d", modelStats.TotalCount)
	}

	// Check struct summary
	userStats, ok := report.StructSummary["User"]
	if !ok {
		t.Fatal("User not in StructSummary")
	}

	if userStats.TotalTargets != 2 {
		t.Fatalf("Expected User to have 2 targets, got %d", userStats.TotalTargets)
	}
}

// TestGenerationReport_String tests report String method
func TestGenerationReport_String(t *testing.T) {
	collector := NewResultCollector()
	result := NewGenerationResult("User", TargetModel, "model.tmpl", "/path", "content", time.Second)
	collector.Add(result)

	startTime := time.Now()
	endTime := time.Now().Add(time.Second)

	report := NewGenerationReport(collector, startTime, endTime)

	str := report.String()

	if str == "" {
		t.Fatal("String() returned empty string")
	}
}

// TestGenerationReport_GetTargetReport tests target-specific report
func TestGenerationReport_GetTargetReport(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationResult("Post", TargetModel, "model.tmpl", "/path2", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)

	report := NewGenerationReport(collector, time.Now(), time.Now())

	targetReport := report.GetTargetReport(TargetModel)

	if targetReport == "" {
		t.Fatal("GetTargetReport returned empty string")
	}

	// Test non-existent target
	noReport := report.GetTargetReport(TargetService)
	if noReport == "" {
		t.Fatal("GetTargetReport should return message for missing target")
	}
}

// TestGenerationReport_GetStructReport tests struct-specific report
func TestGenerationReport_GetStructReport(t *testing.T) {
	collector := NewResultCollector()

	result1 := NewGenerationResult("User", TargetModel, "model.tmpl", "/path1", "content", time.Second)
	result2 := NewGenerationResult("User", TargetHandler, "handler.tmpl", "/path2", "content", time.Second)

	collector.Add(result1)
	collector.Add(result2)

	report := NewGenerationReport(collector, time.Now(), time.Now())

	structReport := report.GetStructReport("User")

	if structReport == "" {
		t.Fatal("GetStructReport returned empty string")
	}

	// Test non-existent struct
	noReport := report.GetStructReport("NonExistent")
	if noReport == "" {
		t.Fatal("GetStructReport should return message for missing struct")
	}
}

// TestGenerationReport_HasErrors tests error detection
func TestGenerationReport_HasErrors(t *testing.T) {
	collector := NewResultCollector()

	result := NewGenerationResult("User", TargetModel, "model.tmpl", "/path", "content", time.Second)
	collector.Add(result)

	report := NewGenerationReport(collector, time.Now(), time.Now())

	if report.HasErrors() {
		t.Fatal("Expected HasErrors to be false")
	}

	// Add error
	errorResult := NewGenerationError("Post", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second)
	collector.Add(errorResult)

	report = NewGenerationReport(collector, time.Now(), time.Now())

	if !report.HasErrors() {
		t.Fatal("Expected HasErrors to be true")
	}
}

// TestGenerationReport_GetErrorSummary tests error summary
func TestGenerationReport_GetErrorSummary(t *testing.T) {
	collector := NewResultCollector()

	// No errors
	report := NewGenerationReport(collector, time.Now(), time.Now())
	summary := report.GetErrorSummary()

	if summary == "" {
		t.Fatal("GetErrorSummary returned empty string")
	}

	// With errors
	errorResult := NewGenerationError("User", TargetModel, "model.tmpl", &testError{"test error"}, time.Second)
	collector.Add(errorResult)

	report = NewGenerationReport(collector, time.Now(), time.Now())
	summary = report.GetErrorSummary()

	if summary == "" {
		t.Fatal("GetErrorSummary returned empty string for errors")
	}
}
