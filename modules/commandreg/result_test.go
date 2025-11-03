package commandreg

import (
	"errors"
	"testing"
	"time"
)

func TestNewResult(t *testing.T) {
	name := "test"
	path := "/path/to/test.go"
	code := "package test\n\nfunc main() {}"
	duration := time.Millisecond * 100

	result := NewResult(name, path, code, duration)

	if result.CommandName != name {
		t.Errorf("expected command name %s, got %s", name, result.CommandName)
	}

	if result.FilePath != path {
		t.Errorf("expected file path %s, got %s", path, result.FilePath)
	}

	if result.Code != code {
		t.Errorf("expected code %s, got %s", code, result.Code)
	}

	if result.Size != len(code) {
		t.Errorf("expected size %d, got %d", len(code), result.Size)
	}

	if result.Duration != duration {
		t.Errorf("expected duration %v, got %v", duration, result.Duration)
	}

	if !result.Success {
		t.Error("expected success to be true")
	}

	if result.Error != nil {
		t.Errorf("expected no error, got %v", result.Error)
	}
}

func TestNewError(t *testing.T) {
	name := "test"
	err := errors.New("test error")
	duration := time.Millisecond * 50

	result := NewError(name, err, duration)

	if result.CommandName != name {
		t.Errorf("expected command name %s, got %s", name, result.CommandName)
	}

	if result.Success {
		t.Error("expected success to be false")
	}

	if result.Error != err {
		t.Errorf("expected error %v, got %v", err, result.Error)
	}

	if result.Duration != duration {
		t.Errorf("expected duration %v, got %v", duration, result.Duration)
	}
}

func TestResultCollector(t *testing.T) {
	collector := NewResultCollector()

	if collector.Count() != 0 {
		t.Errorf("expected count 0, got %d", collector.Count())
	}

	// Add successful result
	successResult := NewResult("test1", "/path/test1.go", "code1", time.Millisecond)
	collector.Add(successResult)

	if collector.Count() != 1 {
		t.Errorf("expected count 1, got %d", collector.Count())
	}

	if collector.SuccessCount() != 1 {
		t.Errorf("expected success count 1, got %d", collector.SuccessCount())
	}

	if collector.ErrorCount() != 0 {
		t.Errorf("expected error count 0, got %d", collector.ErrorCount())
	}

	// Add failed result
	failedResult := NewError("test2", errors.New("error"), time.Millisecond)
	collector.Add(failedResult)

	if collector.Count() != 2 {
		t.Errorf("expected count 2, got %d", collector.Count())
	}

	if collector.SuccessCount() != 1 {
		t.Errorf("expected success count 1, got %d", collector.SuccessCount())
	}

	if collector.ErrorCount() != 1 {
		t.Errorf("expected error count 1, got %d", collector.ErrorCount())
	}

	if !collector.HasErrors() {
		t.Error("expected HasErrors to be true")
	}

	// Test GetAll
	all := collector.GetAll()
	if len(all) != 2 {
		t.Errorf("expected 2 results, got %d", len(all))
	}

	// Test GetSuccessful
	successful := collector.GetSuccessful()
	if len(successful) != 1 {
		t.Errorf("expected 1 successful result, got %d", len(successful))
	}

	// Test GetFailed
	failed := collector.GetFailed()
	if len(failed) != 1 {
		t.Errorf("expected 1 failed result, got %d", len(failed))
	}

	// Test TotalSize
	totalSize := collector.TotalSize()
	if totalSize != len("code1") {
		t.Errorf("expected total size %d, got %d", len("code1"), totalSize)
	}

	// Test Clear
	collector.Clear()
	if collector.Count() != 0 {
		t.Errorf("expected count 0 after clear, got %d", collector.Count())
	}

	if collector.HasErrors() {
		t.Error("expected HasErrors to be false after clear")
	}
}

func TestResultCollector_Empty(t *testing.T) {
	collector := NewResultCollector()

	if collector.HasErrors() {
		t.Error("expected HasErrors to be false for empty collector")
	}

	if collector.TotalSize() != 0 {
		t.Errorf("expected total size 0, got %d", collector.TotalSize())
	}

	successful := collector.GetSuccessful()
	if len(successful) != 0 {
		t.Errorf("expected 0 successful results, got %d", len(successful))
	}

	failed := collector.GetFailed()
	if len(failed) != 0 {
		t.Errorf("expected 0 failed results, got %d", len(failed))
	}
}
