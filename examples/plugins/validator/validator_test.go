package main

import (
	"context"
	"encoding/json"
	"testing"

	pluginpkg "github.com/kousha/gometa/modules/plugin"
)

// TestValidatorPlugin_Init tests plugin initialization
func TestValidatorPlugin_Init(t *testing.T) {
	tmpDir := t.TempDir()

	config := &pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  tmpDir,
		LogLevel: "info",
	}

	plugin := &ValidatorPlugin{}
	err := plugin.Init(config)

	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if plugin.validationCount != 0 {
		t.Errorf("Expected validation count 0, got %d", plugin.validationCount)
	}
}

// TestValidatorPlugin_RequiredField tests required field validation
func TestValidatorPlugin_RequiredField(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	req := ValidationRequest{
		Data: map[string]interface{}{
			"email": "test@example.com",
		},
		Rules: []ValidationRule{
			{Field: "email", Type: "required"},
			{Field: "name", Type: "required"},
		},
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "validate",
		Data: reqJSON,
	}

	output, err := plugin.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if output.Success {
		t.Error("Expected validation to fail for missing required field")
	}

	var result ValidationResult
	json.Unmarshal(output.Data, &result)

	if result.Valid {
		t.Error("Expected result.Valid to be false")
	}

	if len(result.Errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(result.Errors))
	}

	if result.Errors[0].Field != "name" {
		t.Errorf("Expected error on 'name' field, got '%s'", result.Errors[0].Field)
	}
}

// TestValidatorPlugin_EmailValidation tests email validation
func TestValidatorPlugin_EmailValidation(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	tests := []struct {
		email string
		valid bool
	}{
		{"test@example.com", true},
		{"user.name@domain.co.uk", true},
		{"invalid-email", false},
		{"@example.com", false},
		{"test@", false},
	}

	for _, tt := range tests {
		req := ValidationRequest{
			Data: map[string]interface{}{
				"email": tt.email,
			},
			Rules: []ValidationRule{
				{Field: "email", Type: "email"},
			},
		}

		reqJSON, _ := json.Marshal(req)
		input := &pluginpkg.PluginInput{
			Type: "validate",
			Data: reqJSON,
		}

		output, _ := plugin.Execute(context.Background(), input)

		var result ValidationResult
		json.Unmarshal(output.Data, &result)

		if result.Valid != tt.valid {
			t.Errorf("Email '%s': expected valid=%v, got %v", tt.email, tt.valid, result.Valid)
		}
	}
}

// TestValidatorPlugin_RegexValidation tests regex pattern validation
func TestValidatorPlugin_RegexValidation(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	req := ValidationRequest{
		Data: map[string]interface{}{
			"username": "user123",
			"invalid":  "user@#$",
		},
		Rules: []ValidationRule{
			{Field: "username", Type: "regex", Pattern: "^[a-zA-Z0-9]+$"},
			{Field: "invalid", Type: "regex", Pattern: "^[a-zA-Z0-9]+$"},
		},
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "validate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	var result ValidationResult
	json.Unmarshal(output.Data, &result)

	if result.Valid {
		t.Error("Expected validation to fail for invalid regex pattern")
	}

	if len(result.Errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(result.Errors))
	}
}

// TestValidatorPlugin_MinLength tests minimum length validation
func TestValidatorPlugin_MinLength(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	req := ValidationRequest{
		Data: map[string]interface{}{
			"password": "abc",
		},
		Rules: []ValidationRule{
			{Field: "password", Type: "minLength", Min: float64(8)},
		},
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "validate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	var result ValidationResult
	json.Unmarshal(output.Data, &result)

	if result.Valid {
		t.Error("Expected validation to fail for short password")
	}

	if len(result.Errors) != 1 {
		t.Errorf("Expected 1 error, got %d", len(result.Errors))
	}
}

// TestValidatorPlugin_MaxLength tests maximum length validation
func TestValidatorPlugin_MaxLength(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	req := ValidationRequest{
		Data: map[string]interface{}{
			"bio": "This is a very long biography that exceeds the maximum allowed length",
		},
		Rules: []ValidationRule{
			{Field: "bio", Type: "maxLength", Max: float64(20)},
		},
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "validate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	var result ValidationResult
	json.Unmarshal(output.Data, &result)

	if result.Valid {
		t.Error("Expected validation to fail for long text")
	}
}

// TestValidatorPlugin_RangeValidation tests numeric range validation
func TestValidatorPlugin_RangeValidation(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	tests := []struct {
		age   float64
		valid bool
	}{
		{25, true},
		{18, true},
		{65, true},
		{10, false},
		{70, false},
	}

	for _, tt := range tests {
		req := ValidationRequest{
			Data: map[string]interface{}{
				"age": tt.age,
			},
			Rules: []ValidationRule{
				{Field: "age", Type: "range", Min: float64(18), Max: float64(65)},
			},
		}

		reqJSON, _ := json.Marshal(req)
		input := &pluginpkg.PluginInput{
			Type: "validate",
			Data: reqJSON,
		}

		output, _ := plugin.Execute(context.Background(), input)

		var result ValidationResult
		json.Unmarshal(output.Data, &result)

		if result.Valid != tt.valid {
			t.Errorf("Age %v: expected valid=%v, got %v", tt.age, tt.valid, result.Valid)
		}
	}
}

// TestValidatorPlugin_MultipleRules tests multiple validation rules
func TestValidatorPlugin_MultipleRules(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	req := ValidationRequest{
		Data: map[string]interface{}{
			"email":    "test@example.com",
			"password": "secure123",
			"age":      float64(30),
		},
		Rules: []ValidationRule{
			{Field: "email", Type: "required"},
			{Field: "email", Type: "email"},
			{Field: "password", Type: "required"},
			{Field: "password", Type: "minLength", Min: float64(8)},
			{Field: "age", Type: "range", Min: float64(18), Max: float64(100)},
		},
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "validate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	if !output.Success {
		t.Error("Expected validation to succeed")
	}

	var result ValidationResult
	json.Unmarshal(output.Data, &result)

	if !result.Valid {
		t.Errorf("Expected valid result, got errors: %v", result.Errors)
	}

	if len(result.Errors) != 0 {
		t.Errorf("Expected 0 errors, got %d", len(result.Errors))
	}
}

// TestValidatorPlugin_CustomMessages tests custom error messages
func TestValidatorPlugin_CustomMessages(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	customMsg := "Please provide your email address"
	req := ValidationRequest{
		Data: map[string]interface{}{},
		Rules: []ValidationRule{
			{Field: "email", Type: "required", Message: customMsg},
		},
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "validate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	var result ValidationResult
	json.Unmarshal(output.Data, &result)

	if len(result.Errors) != 1 {
		t.Fatalf("Expected 1 error, got %d", len(result.Errors))
	}

	if result.Errors[0].Message != customMsg {
		t.Errorf("Expected custom message '%s', got '%s'", customMsg, result.Errors[0].Message)
	}
}

// TestValidatorPlugin_InvalidInput tests error handling for invalid input
func TestValidatorPlugin_InvalidInput(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	input := &pluginpkg.PluginInput{
		Type: "validate",
		Data: json.RawMessage(`{invalid json}`),
	}

	output, _ := plugin.Execute(context.Background(), input)

	if output == nil {
		t.Fatal("Expected output with error, got nil")
	}

	if output.Success {
		t.Error("Expected failure for invalid JSON")
	}

	if len(output.Errors) == 0 {
		t.Error("Expected error message for invalid JSON")
	}
}

// TestValidatorPlugin_ValidationCount tests validation counter
func TestValidatorPlugin_ValidationCount(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	for i := 1; i <= 3; i++ {
		req := ValidationRequest{
			Data:  map[string]interface{}{"field": "value"},
			Rules: []ValidationRule{{Field: "field", Type: "required"}},
		}

		reqJSON, _ := json.Marshal(req)
		input := &pluginpkg.PluginInput{
			Type: "validate",
			Data: reqJSON,
		}

		output, _ := plugin.Execute(context.Background(), input)

		var result ValidationResult
		json.Unmarshal(output.Data, &result)

		if result.Count != i {
			t.Errorf("Expected count %d, got %d", i, result.Count)
		}
	}
}

// TestValidatorPlugin_Capabilities tests plugin capabilities
func TestValidatorPlugin_Capabilities(t *testing.T) {
	plugin := &ValidatorPlugin{}
	caps := plugin.Capabilities()

	if !caps.CanValidate {
		t.Error("Expected CanValidate to be true")
	}

	if len(caps.CustomCapabilities) == 0 {
		t.Error("Expected custom capabilities to be non-empty")
	}

	if !caps.CustomCapabilities["field-validation"] {
		t.Error("Expected 'field-validation' capability")
	}

	if !caps.CustomCapabilities["email-validation"] {
		t.Error("Expected 'email-validation' capability")
	}
}

// TestValidatorPlugin_Metadata tests plugin metadata
func TestValidatorPlugin_Metadata(t *testing.T) {
	plugin := &ValidatorPlugin{}
	metadata := plugin.Metadata()

	if metadata.Name != "validator" {
		t.Errorf("Expected name 'validator', got %s", metadata.Name)
	}

	if metadata.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got %s", metadata.Version)
	}

	if len(metadata.Capabilities) == 0 {
		t.Error("Expected capabilities to be non-empty")
	}
}

// TestValidatorPlugin_ProtocolVersion tests protocol version
func TestValidatorPlugin_ProtocolVersion(t *testing.T) {
	plugin := &ValidatorPlugin{}
	version := plugin.ProtocolVersion()

	if version != 1 {
		t.Errorf("Expected protocol version 1, got %d", version)
	}
}

// TestValidatorPlugin_Metrics tests execution metrics
func TestValidatorPlugin_Metrics(t *testing.T) {
	plugin := &ValidatorPlugin{}
	plugin.Init(&pluginpkg.PluginConfig{
		Name:     "validator",
		Version:  "1.0.0",
		WorkDir:  t.TempDir(),
		LogLevel: "info",
	})

	req := ValidationRequest{
		Data: map[string]interface{}{"email": "test@example.com"},
		Rules: []ValidationRule{
			{Field: "email", Type: "required"},
			{Field: "email", Type: "email"},
		},
	}

	reqJSON, _ := json.Marshal(req)
	input := &pluginpkg.PluginInput{
		Type: "validate",
		Data: reqJSON,
	}

	output, _ := plugin.Execute(context.Background(), input)

	if output.Metrics == nil {
		t.Fatal("Expected metrics, got nil")
	}

	if output.Metrics.LinesProcessed != 2 {
		t.Errorf("Expected 2 rules processed, got %d", output.Metrics.LinesProcessed)
	}

	if output.Metrics.FilesAffected != 1 {
		t.Errorf("Expected 1 file affected, got %d", output.Metrics.FilesAffected)
	}

	if output.Metrics.Duration == 0 {
		t.Error("Expected non-zero duration")
	}
}
