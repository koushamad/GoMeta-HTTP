package plugin

import (
	"encoding/json"
	"testing"
	"time"
)

func TestMarshalInput(t *testing.T) {
	t.Run("valid input", func(t *testing.T) {
		data := GenerateInput{
			Models: []Model{
				{Name: "User", Type: "struct"},
			},
			OutputDir: "/output",
		}

		input, err := MarshalInput("generate", data)
		if err != nil {
			t.Fatalf("MarshalInput failed: %v", err)
		}
		if input.Type != "generate" {
			t.Errorf("expected type 'generate', got '%s'", input.Type)
		}
		if input.Data == nil {
			t.Error("expected non-nil data")
		}
	})
}

func TestUnmarshalInput(t *testing.T) {
	t.Run("valid unmarshal", func(t *testing.T) {
		original := GenerateInput{
			Models: []Model{
				{Name: "User", Type: "struct"},
			},
			OutputDir: "/output",
		}

		input, _ := MarshalInput("generate", original)

		var result GenerateInput
		err := UnmarshalInput(input, &result)
		if err != nil {
			t.Fatalf("UnmarshalInput failed: %v", err)
		}
		if result.OutputDir != "/output" {
			t.Errorf("expected '/output', got '%s'", result.OutputDir)
		}
	})

	t.Run("nil input", func(t *testing.T) {
		var result GenerateInput
		err := UnmarshalInput(nil, &result)
		if err == nil {
			t.Error("expected error for nil input")
		}
	})

	t.Run("nil data", func(t *testing.T) {
		input := &PluginInput{Type: "generate"}
		var result GenerateInput
		err := UnmarshalInput(input, &result)
		if err == nil {
			t.Error("expected error for nil data")
		}
	})
}

func TestMarshalOutput(t *testing.T) {
	t.Run("valid output", func(t *testing.T) {
		data := GenerateOutput{
			FilesGenerated: []GeneratedFile{
				{Path: "/file.go", Lines: 100},
			},
			TotalLines: 100,
		}

		output, err := MarshalOutput(data)
		if err != nil {
			t.Fatalf("MarshalOutput failed: %v", err)
		}
		if output == nil {
			t.Error("expected non-nil output")
		}
	})
}

func TestUnmarshalOutput(t *testing.T) {
	t.Run("valid unmarshal", func(t *testing.T) {
		original := GenerateOutput{
			FilesGenerated: []GeneratedFile{
				{Path: "/file.go", Lines: 100},
			},
			TotalLines: 100,
		}

		jsonData, _ := MarshalOutput(original)
		pluginOutput := &PluginOutput{
			Success: true,
			Data:    jsonData,
		}

		var result GenerateOutput
		err := UnmarshalOutput(pluginOutput, &result)
		if err != nil {
			t.Fatalf("UnmarshalOutput failed: %v", err)
		}
		if result.TotalLines != 100 {
			t.Errorf("expected 100 lines, got %d", result.TotalLines)
		}
	})

	t.Run("nil output", func(t *testing.T) {
		var result GenerateOutput
		err := UnmarshalOutput(nil, &result)
		if err == nil {
			t.Error("expected error for nil output")
		}
	})
}

func TestCreateSuccessOutput(t *testing.T) {
	metrics := NewExecutionMetrics()
	data := GenerateOutput{TotalLines: 100}

	output, err := CreateSuccessOutput(data, metrics)
	if err != nil {
		t.Fatalf("CreateSuccessOutput failed: %v", err)
	}
	if !output.Success {
		t.Error("output should be marked as success")
	}
	if output.Data == nil {
		t.Error("output data should not be nil")
	}
	if output.Metrics != metrics {
		t.Error("metrics not set correctly")
	}
}

func TestCreateErrorOutput(t *testing.T) {
	metrics := NewExecutionMetrics()
	errors := []string{"error 1", "error 2"}

	output := CreateErrorOutput(errors, metrics)
	if output.Success {
		t.Error("output should be marked as failure")
	}
	if len(output.Errors) != 2 {
		t.Errorf("expected 2 errors, got %d", len(output.Errors))
	}
	if output.Metrics != metrics {
		t.Error("metrics not set correctly")
	}
}

func TestCreateErrorOutputFromError(t *testing.T) {
	metrics := NewExecutionMetrics()
	err := newPluginError("test error")

	output := CreateErrorOutputFromError(err, metrics)
	if output.Success {
		t.Error("output should be marked as failure")
	}
	if len(output.Errors) != 1 {
		t.Errorf("expected 1 error, got %d", len(output.Errors))
	}
	if output.Errors[0] != "test error" {
		t.Errorf("expected 'test error', got '%s'", output.Errors[0])
	}
}

func TestGenerateInput(t *testing.T) {
	input := GenerateInput{
		Models: []Model{
			{
				Name: "User",
				Type: "struct",
				Fields: []Field{
					{Name: "ID", Type: "int"},
					{Name: "Name", Type: "string"},
				},
			},
		},
		Templates: []string{"crud", "api"},
		OutputDir: "/output",
		Options: map[string]interface{}{
			"packageName": "models",
		},
	}

	if len(input.Models) != 1 {
		t.Error("expected 1 model")
	}
	if len(input.Models[0].Fields) != 2 {
		t.Error("expected 2 fields")
	}
	if input.OutputDir != "/output" {
		t.Error("output dir not set correctly")
	}
}

func TestValidateInput(t *testing.T) {
	input := ValidateInput{
		Models: []Model{
			{Name: "User", Type: "struct"},
		},
		Rules:  []string{"naming", "types"},
		Strict: true,
	}

	if len(input.Models) != 1 {
		t.Error("expected 1 model")
	}
	if !input.Strict {
		t.Error("strict should be true")
	}
	if len(input.Rules) != 2 {
		t.Error("expected 2 rules")
	}
}

func TestValidateOutput(t *testing.T) {
	stats := &ValidationStatistics{
		ModelsValidated: 5,
		TotalViolations: 3,
		ErrorCount:      1,
		WarningCount:    2,
		Duration:        100 * time.Millisecond,
	}

	output := ValidateOutput{
		Valid: false,
		Violations: []Violation{
			{
				Severity:   "error",
				Rule:       "naming",
				Message:    "Invalid name",
				Location:   "User.name",
				Suggestion: "Use camelCase",
			},
		},
		ModelsValidated: 5,
		Statistics:      stats,
	}

	if output.Valid {
		t.Error("output should not be valid")
	}
	if len(output.Violations) != 1 {
		t.Error("expected 1 violation")
	}
	if output.Statistics.ErrorCount != 1 {
		t.Error("expected 1 error in statistics")
	}
}

func TestTransformInput(t *testing.T) {
	input := TransformInput{
		Source:       map[string]interface{}{"key": "value"},
		SourceFormat: "json",
		TargetFormat: "yaml",
		Options: map[string]interface{}{
			"indent": 2,
		},
	}

	if input.SourceFormat != "json" {
		t.Error("source format not set correctly")
	}
	if input.TargetFormat != "yaml" {
		t.Error("target format not set correctly")
	}
}

func TestAnalyzeInput(t *testing.T) {
	input := AnalyzeInput{
		Source:     "package main\n\nfunc main() {}",
		SourceType: "go",
		Analyses:   []string{"complexity", "duplication"},
	}

	if input.SourceType != "go" {
		t.Error("source type not set correctly")
	}
	if len(input.Analyses) != 2 {
		t.Error("expected 2 analyses")
	}
}

func TestAnalyzeOutput(t *testing.T) {
	output := AnalyzeOutput{
		Findings: []Finding{
			{
				Type:     "complexity",
				Severity: "high",
				Message:  "Function too complex",
				Location: "main.go:10",
			},
		},
		Metrics: map[string]interface{}{
			"cyclomatic_complexity": 15,
			"lines_of_code":         500,
		},
		Statistics: &AnalysisStatistics{
			SourcesAnalyzed: 1,
			FindingsCount:   1,
			MetricsCount:    2,
		},
	}

	if len(output.Findings) != 1 {
		t.Error("expected 1 finding")
	}
	if len(output.Metrics) != 2 {
		t.Error("expected 2 metrics")
	}
}

func TestExecutionContext(t *testing.T) {
	ctx := ExecutionContext{
		RequestID:     "req-123",
		PluginName:    "test-plugin",
		OperationType: "generate",
		ProjectRoot:   "/project",
		SourcePath:    "/project/models.go",
		OutputPath:    "/project/generated",
		Environment: map[string]string{
			"GO_ENV": "test",
		},
		Metadata: map[string]interface{}{
			"version": "1.0.0",
		},
		StartTime: time.Now(),
		Timeout:   30 * time.Second,
	}

	if ctx.RequestID != "req-123" {
		t.Error("request ID not set correctly")
	}
	if ctx.OperationType != "generate" {
		t.Error("operation type not set correctly")
	}
	if ctx.Timeout != 30*time.Second {
		t.Error("timeout not set correctly")
	}
}

func TestModel(t *testing.T) {
	model := Model{
		Name: "User",
		Type: "struct",
		Fields: []Field{
			{
				Name: "ID",
				Type: "int",
				Tags: map[string]string{
					"json": "id",
					"db":   "id",
				},
				Annotations: map[string]string{
					"primary": "true",
				},
			},
		},
		Methods: []Method{
			{
				Name: "GetID",
				Parameters: []Parameter{
					{Name: "ctx", Type: "context.Context"},
				},
				Returns: []string{"int", "error"},
			},
		},
		Annotations: map[string]string{
			"table": "users",
		},
	}

	if model.Name != "User" {
		t.Error("model name not set correctly")
	}
	if len(model.Fields) != 1 {
		t.Error("expected 1 field")
	}
	if len(model.Methods) != 1 {
		t.Error("expected 1 method")
	}
	if model.Fields[0].Tags["json"] != "id" {
		t.Error("field tags not set correctly")
	}
}

func TestGeneratedFile(t *testing.T) {
	file := GeneratedFile{
		Path:     "/output/user.go",
		Lines:    150,
		Size:     4096,
		Language: "go",
	}

	if file.Path != "/output/user.go" {
		t.Error("path not set correctly")
	}
	if file.Lines != 150 {
		t.Error("lines not set correctly")
	}
	if file.Size != 4096 {
		t.Error("size not set correctly")
	}
}

func TestViolation(t *testing.T) {
	violation := Violation{
		Severity:   "warning",
		Rule:       "naming",
		Message:    "Variable name too short",
		Location:   "main.go:15",
		Suggestion: "Use more descriptive name",
	}

	if violation.Severity != "warning" {
		t.Error("severity not set correctly")
	}
	if violation.Rule != "naming" {
		t.Error("rule not set correctly")
	}
}

func TestFinding(t *testing.T) {
	finding := Finding{
		Type:     "security",
		Severity: "critical",
		Message:  "SQL injection vulnerability",
		Location: "user.go:42",
		Details: map[string]interface{}{
			"cwe":        "CWE-89",
			"confidence": "high",
		},
	}

	if finding.Type != "security" {
		t.Error("type not set correctly")
	}
	if finding.Severity != "critical" {
		t.Error("severity not set correctly")
	}
	if finding.Details["cwe"] != "CWE-89" {
		t.Error("details not set correctly")
	}
}

func TestStatistics(t *testing.T) {
	t.Run("GenerationStatistics", func(t *testing.T) {
		stats := &GenerationStatistics{
			ModelsProcessed: 5,
			FilesGenerated:  10,
			TotalLines:      1500,
			Duration:        2 * time.Second,
		}

		if stats.ModelsProcessed != 5 {
			t.Error("models processed not set correctly")
		}
		if stats.Duration != 2*time.Second {
			t.Error("duration not set correctly")
		}
	})

	t.Run("ValidationStatistics", func(t *testing.T) {
		stats := &ValidationStatistics{
			ModelsValidated: 8,
			TotalViolations: 12,
			ErrorCount:      3,
			WarningCount:    9,
			Duration:        500 * time.Millisecond,
		}

		if stats.ErrorCount != 3 {
			t.Error("error count not set correctly")
		}
		if stats.WarningCount != 9 {
			t.Error("warning count not set correctly")
		}
	})

	t.Run("TransformationStatistics", func(t *testing.T) {
		stats := &TransformationStatistics{
			ItemsTransformed: 100,
			SourceSize:       10240,
			ResultSize:       8192,
			Duration:         1 * time.Second,
		}

		if stats.ItemsTransformed != 100 {
			t.Error("items transformed not set correctly")
		}
		if stats.SourceSize != 10240 {
			t.Error("source size not set correctly")
		}
	})

	t.Run("AnalysisStatistics", func(t *testing.T) {
		stats := &AnalysisStatistics{
			SourcesAnalyzed: 20,
			FindingsCount:   15,
			MetricsCount:    50,
			Duration:        3 * time.Second,
		}

		if stats.FindingsCount != 15 {
			t.Error("findings count not set correctly")
		}
		if stats.MetricsCount != 50 {
			t.Error("metrics count not set correctly")
		}
	})
}

func TestRoundTripMarshalUnmarshal(t *testing.T) {
	// Test complete round-trip: marshal input -> execute -> unmarshal output

	// Create input
	originalInput := GenerateInput{
		Models: []Model{
			{
				Name: "User",
				Type: "struct",
				Fields: []Field{
					{Name: "ID", Type: "int"},
					{Name: "Name", Type: "string"},
				},
			},
		},
		OutputDir: "/output",
	}

	// Marshal to PluginInput
	pluginInput, err := MarshalInput("generate", originalInput)
	if err != nil {
		t.Fatalf("MarshalInput failed: %v", err)
	}

	// Unmarshal back
	var unmarshaled GenerateInput
	err = UnmarshalInput(pluginInput, &unmarshaled)
	if err != nil {
		t.Fatalf("UnmarshalInput failed: %v", err)
	}

	// Verify
	if unmarshaled.OutputDir != originalInput.OutputDir {
		t.Error("output dir mismatch after round trip")
	}
	if len(unmarshaled.Models) != len(originalInput.Models) {
		t.Error("models count mismatch after round trip")
	}
}

func TestJSONSerialization(t *testing.T) {
	// Test that all exchange types can be serialized to/from JSON

	t.Run("GenerateInput", func(t *testing.T) {
		input := GenerateInput{
			Models:    []Model{{Name: "User", Type: "struct"}},
			OutputDir: "/output",
		}
		data, err := json.Marshal(input)
		if err != nil {
			t.Fatalf("marshal failed: %v", err)
		}

		var result GenerateInput
		err = json.Unmarshal(data, &result)
		if err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
	})

	t.Run("ValidateInput", func(t *testing.T) {
		input := ValidateInput{
			Models: []Model{{Name: "User", Type: "struct"}},
			Strict: true,
		}
		data, err := json.Marshal(input)
		if err != nil {
			t.Fatalf("marshal failed: %v", err)
		}

		var result ValidateInput
		err = json.Unmarshal(data, &result)
		if err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
	})
}
