package policy

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"gopkg.in/yaml.v3"
)

// Test helper: create a test policy with rules
func createTestPolicy(id, name string) *Policy {
	return &Policy{
		ID:          id,
		Name:        name,
		Description: "Test policy for " + name,
		CreatedAt:   time.Date(2025, 11, 3, 12, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2025, 11, 3, 13, 0, 0, 0, time.UTC),
		Enabled:     true,
		Rules: []Rule{
			{
				ID:       id + "-rule-1",
				Resource: name,
				Action:   ActionRead,
				Effect:   EffectAllow,
				Priority: 100,
				Condition: &RoleCondition{
					Role: "admin",
				},
			},
			{
				ID:       id + "-rule-2",
				Resource: name,
				Action:   ActionWrite,
				Effect:   EffectDeny,
				Priority: 50,
				Condition: &OwnerCondition{
					SubjectKey:  "user_id",
					ResourceKey: "owner_id",
				},
			},
		},
	}
}

// TestNewRBACExporter tests exporter creation
func TestNewRBACExporter(t *testing.T) {
	tests := []struct {
		name         string
		registry     *PolicyRegistry
		logger       *slog.Logger
		shouldPanic  bool
		panicMessage string
	}{
		{
			name:        "valid constructor",
			registry:    NewPolicyRegistry(),
			logger:      createTestLogger(),
			shouldPanic: false,
		},
		{
			name:         "nil registry panics",
			registry:     nil,
			logger:       createTestLogger(),
			shouldPanic:  true,
			panicMessage: "non-nil PolicyRegistry",
		},
		{
			name:         "nil logger panics",
			registry:     NewPolicyRegistry(),
			logger:       nil,
			shouldPanic:  true,
			panicMessage: "non-nil logger",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.shouldPanic {
				defer func() {
					r := recover()
					if r == nil {
						t.Fatal("expected panic, got none")
					}
					panicMsg := r.(string)
					if !strings.Contains(panicMsg, tt.panicMessage) {
						t.Fatalf("expected panic message to contain %q, got %q", tt.panicMessage, panicMsg)
					}
				}()
			}

			exporter := NewRBACExporter(tt.registry, tt.logger)

			if !tt.shouldPanic {
				if exporter == nil {
					t.Fatal("expected non-nil exporter")
				}
				if exporter.registry != tt.registry {
					t.Fatal("registry not set correctly")
				}
				if exporter.logger != tt.logger {
					t.Fatal("logger not set correctly")
				}
			}
		})
	}
}

// TestExportPolicy tests single policy export
func TestExportPolicy(t *testing.T) {
	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	policy := createTestPolicy("test-1", "User")

	tests := []struct {
		name            string
		policy          *Policy
		format          ExportFormat
		includeMetadata bool
		wantError       bool
		errorMsg        string
	}{
		{
			name:            "export to YAML with metadata",
			policy:          policy,
			format:          FormatYAML,
			includeMetadata: true,
			wantError:       false,
		},
		{
			name:            "export to JSON with metadata",
			policy:          policy,
			format:          FormatJSON,
			includeMetadata: true,
			wantError:       false,
		},
		{
			name:            "export to YAML without metadata",
			policy:          policy,
			format:          FormatYAML,
			includeMetadata: false,
			wantError:       false,
		},
		{
			name:            "export to JSON without metadata",
			policy:          policy,
			format:          FormatJSON,
			includeMetadata: false,
			wantError:       false,
		},
		{
			name:      "nil policy returns error",
			policy:    nil,
			format:    FormatYAML,
			wantError: true,
			errorMsg:  "cannot export nil policy",
		},
		{
			name:      "invalid format returns error",
			policy:    policy,
			format:    ExportFormat("invalid"),
			wantError: true,
			errorMsg:  "unsupported export format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := exporter.ExportPolicy(tt.policy, tt.format, tt.includeMetadata)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected error, got none")
				}
				if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(data) == 0 {
				t.Fatal("expected non-empty data")
			}

			// Verify data can be unmarshaled
			var doc RBACDocument
			switch tt.format {
			case FormatYAML:
				if err := yaml.Unmarshal(data, &doc); err != nil {
					t.Fatalf("failed to unmarshal YAML: %v", err)
				}
			case FormatJSON:
				if err := json.Unmarshal(data, &doc); err != nil {
					t.Fatalf("failed to unmarshal JSON: %v", err)
				}
			}

			// Verify document structure
			if doc.Version != "1.0" {
				t.Fatalf("expected version 1.0, got %s", doc.Version)
			}
			if len(doc.Policies) != 1 {
				t.Fatalf("expected 1 policy, got %d", len(doc.Policies))
			}
			if doc.Policies[0].ID != policy.ID {
				t.Fatalf("expected policy ID %s, got %s", policy.ID, doc.Policies[0].ID)
			}

			// Verify metadata inclusion
			if tt.includeMetadata {
				if doc.Policies[0].CreatedAt.IsZero() {
					t.Fatal("expected CreatedAt to be set with metadata")
				}
			} else {
				if !doc.Policies[0].CreatedAt.IsZero() {
					t.Fatal("expected CreatedAt to be zero without metadata")
				}
			}
		})
	}
}

// TestExportAllPolicies tests batch policy export
func TestExportAllPolicies(t *testing.T) {
	// Create temporary directory for test output
	tempDir := t.TempDir()

	registry := NewPolicyRegistry()
	logger := createTestLogger()

	// Register test policies
	policy1 := createTestPolicy("pol-1", "User")
	policy2 := createTestPolicy("pol-2", "Article")
	registry.Register(policy1)
	registry.Register(policy2)

	exporter := NewRBACExporter(registry, logger)

	tests := []struct {
		name      string
		options   *ExportOptions
		wantError bool
		errorMsg  string
		validate  func(t *testing.T, outputDir string)
	}{
		{
			name: "per-policy YAML export",
			options: &ExportOptions{
				Format:          FormatYAML,
				OutputDir:       filepath.Join(tempDir, "per-policy-yaml"),
				PerPolicy:       true,
				IncludeMetadata: true,
			},
			wantError: false,
			validate: func(t *testing.T, outputDir string) {
				// Check that two files were created
				files, err := os.ReadDir(outputDir)
				if err != nil {
					t.Fatalf("failed to read output dir: %v", err)
				}
				if len(files) != 2 {
					t.Fatalf("expected 2 files, got %d", len(files))
				}

				// Verify file names
				expectedFiles := []string{"user_policy.yaml", "article_policy.yaml"}
				for _, expectedFile := range expectedFiles {
					found := false
					for _, file := range files {
						if file.Name() == expectedFile {
							found = true
							break
						}
					}
					if !found {
						t.Fatalf("expected file %s not found", expectedFile)
					}
				}
			},
		},
		{
			name: "consolidated JSON export",
			options: &ExportOptions{
				Format:          FormatJSON,
				OutputDir:       filepath.Join(tempDir, "consolidated-json"),
				PerPolicy:       false,
				IncludeMetadata: false,
				Compact:         false,
			},
			wantError: false,
			validate: func(t *testing.T, outputDir string) {
				// Check that one file was created
				files, err := os.ReadDir(outputDir)
				if err != nil {
					t.Fatalf("failed to read output dir: %v", err)
				}
				if len(files) != 1 {
					t.Fatalf("expected 1 file, got %d", len(files))
				}
				if files[0].Name() != "policies.json" {
					t.Fatalf("expected policies.json, got %s", files[0].Name())
				}

				// Read and verify JSON
				data, err := os.ReadFile(filepath.Join(outputDir, "policies.json"))
				if err != nil {
					t.Fatalf("failed to read file: %v", err)
				}

				var doc RBACDocument
				if err := json.Unmarshal(data, &doc); err != nil {
					t.Fatalf("failed to unmarshal JSON: %v", err)
				}

				if len(doc.Policies) != 2 {
					t.Fatalf("expected 2 policies, got %d", len(doc.Policies))
				}
			},
		},
		{
			name: "compact JSON export",
			options: &ExportOptions{
				Format:          FormatJSON,
				OutputDir:       filepath.Join(tempDir, "compact-json"),
				PerPolicy:       false,
				IncludeMetadata: false,
				Compact:         true,
			},
			wantError: false,
			validate: func(t *testing.T, outputDir string) {
				data, err := os.ReadFile(filepath.Join(outputDir, "policies.json"))
				if err != nil {
					t.Fatalf("failed to read file: %v", err)
				}

				// Compact JSON should not have newlines (except final)
				lines := strings.Split(string(data), "\n")
				if len(lines) > 2 {
					t.Fatal("expected compact JSON with minimal lines")
				}
			},
		},
		{
			name:      "nil options returns error",
			options:   nil,
			wantError: true,
			errorMsg:  "export options cannot be nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := exporter.ExportAllPolicies(tt.options)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected error, got none")
				}
				if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.validate != nil {
				tt.validate(t, tt.options.OutputDir)
			}
		})
	}
}

// TestExportToFile tests single policy file export
func TestExportToFile(t *testing.T) {
	tempDir := t.TempDir()

	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	policy := createTestPolicy("test-1", "User")

	tests := []struct {
		name            string
		policy          *Policy
		filePath        string
		format          ExportFormat
		includeMetadata bool
		wantError       bool
		errorMsg        string
	}{
		{
			name:            "export to YAML file",
			policy:          policy,
			filePath:        filepath.Join(tempDir, "test-yaml", "policy.yaml"),
			format:          FormatYAML,
			includeMetadata: true,
			wantError:       false,
		},
		{
			name:            "export to JSON file",
			policy:          policy,
			filePath:        filepath.Join(tempDir, "test-json", "policy.json"),
			format:          FormatJSON,
			includeMetadata: true,
			wantError:       false,
		},
		{
			name:      "nil policy returns error",
			policy:    nil,
			filePath:  filepath.Join(tempDir, "nil-policy.yaml"),
			format:    FormatYAML,
			wantError: true,
			errorMsg:  "cannot export nil policy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := exporter.ExportToFile(tt.policy, tt.filePath, tt.format, tt.includeMetadata)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected error, got none")
				}
				if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Fatalf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Verify file exists
			if _, err := os.Stat(tt.filePath); os.IsNotExist(err) {
				t.Fatal("expected file to exist")
			}

			// Verify file content
			data, err := os.ReadFile(tt.filePath)
			if err != nil {
				t.Fatalf("failed to read file: %v", err)
			}

			if len(data) == 0 {
				t.Fatal("expected non-empty file")
			}
		})
	}
}

// TestConvertToRBACPolicy tests policy conversion
func TestConvertToRBACPolicy(t *testing.T) {
	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	policy := createTestPolicy("test-1", "User")

	tests := []struct {
		name            string
		includeMetadata bool
	}{
		{
			name:            "with metadata",
			includeMetadata: true,
		},
		{
			name:            "without metadata",
			includeMetadata: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rbacPolicy := exporter.convertToRBACPolicy(policy, tt.includeMetadata)

			if rbacPolicy.ID != policy.ID {
				t.Fatalf("expected ID %s, got %s", policy.ID, rbacPolicy.ID)
			}
			if rbacPolicy.Name != policy.Name {
				t.Fatalf("expected name %s, got %s", policy.Name, rbacPolicy.Name)
			}
			if rbacPolicy.Description != policy.Description {
				t.Fatalf("expected description %s, got %s", policy.Description, rbacPolicy.Description)
			}
			if rbacPolicy.Enabled != policy.Enabled {
				t.Fatalf("expected enabled %v, got %v", policy.Enabled, rbacPolicy.Enabled)
			}

			// Check metadata
			if tt.includeMetadata {
				if rbacPolicy.CreatedAt.IsZero() {
					t.Fatal("expected CreatedAt to be set")
				}
				if rbacPolicy.UpdatedAt.IsZero() {
					t.Fatal("expected UpdatedAt to be set")
				}
			} else {
				if !rbacPolicy.CreatedAt.IsZero() {
					t.Fatal("expected CreatedAt to be zero")
				}
				if !rbacPolicy.UpdatedAt.IsZero() {
					t.Fatal("expected UpdatedAt to be zero")
				}
			}

			// Check rules
			if len(rbacPolicy.Rules) != len(policy.Rules) {
				t.Fatalf("expected %d rules, got %d", len(policy.Rules), len(rbacPolicy.Rules))
			}
		})
	}
}

// TestConvertToRBACRule tests rule conversion
func TestConvertToRBACRule(t *testing.T) {
	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	tests := []struct {
		name              string
		rule              Rule
		expectedCondType  string
		validateCondition func(t *testing.T, details map[string]interface{})
	}{
		{
			name: "role condition",
			rule: Rule{
				ID:       "rule-1",
				Resource: "User",
				Action:   ActionRead,
				Effect:   EffectAllow,
				Priority: 100,
				Condition: &RoleCondition{
					Role: "admin",
				},
			},
			expectedCondType: "role",
			validateCondition: func(t *testing.T, details map[string]interface{}) {
				if role, ok := details["role"]; !ok || role != "admin" {
					t.Fatalf("expected role 'admin', got %v", details)
				}
			},
		},
		{
			name: "owner condition",
			rule: Rule{
				ID:       "rule-2",
				Resource: "Article",
				Action:   ActionWrite,
				Effect:   EffectAllow,
				Priority: 90,
				Condition: &OwnerCondition{
					SubjectKey:  "user_id",
					ResourceKey: "owner_id",
				},
			},
			expectedCondType: "owner",
			validateCondition: func(t *testing.T, details map[string]interface{}) {
				if subKey, ok := details["subject_key"]; !ok || subKey != "user_id" {
					t.Fatalf("expected subject_key 'user_id', got %v", details)
				}
				if resKey, ok := details["resource_key"]; !ok || resKey != "owner_id" {
					t.Fatalf("expected resource_key 'owner_id', got %v", details)
				}
			},
		},
		{
			name: "time condition",
			rule: Rule{
				ID:       "rule-3",
				Resource: "Document",
				Action:   ActionRead,
				Effect:   EffectAllow,
				Priority: 80,
				Condition: &TimeCondition{
					After:  time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					Before: time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC),
				},
			},
			expectedCondType: "time",
			validateCondition: func(t *testing.T, details map[string]interface{}) {
				if _, ok := details["after"]; !ok {
					t.Fatal("expected 'after' in details")
				}
				if _, ok := details["before"]; !ok {
					t.Fatal("expected 'before' in details")
				}
			},
		},
		{
			name: "and condition",
			rule: Rule{
				ID:       "rule-4",
				Resource: "File",
				Action:   ActionDelete,
				Effect:   EffectDeny,
				Priority: 70,
				Condition: &AndCondition{
					Conditions: []Condition{
						&RoleCondition{Role: "user"},
						&OwnerCondition{SubjectKey: "id", ResourceKey: "creator_id"},
					},
				},
			},
			expectedCondType: "and",
			validateCondition: func(t *testing.T, details map[string]interface{}) {
				conditions, ok := details["conditions"]
				if !ok {
					t.Fatal("expected 'conditions' in details")
				}
				condList, ok := conditions.([]map[string]interface{})
				if !ok || len(condList) != 2 {
					t.Fatalf("expected 2 sub-conditions, got %v", conditions)
				}
			},
		},
		{
			name: "nil condition",
			rule: Rule{
				ID:        "rule-5",
				Resource:  "Public",
				Action:    ActionRead,
				Effect:    EffectAllow,
				Priority:  60,
				Condition: nil,
			},
			expectedCondType: "",
			validateCondition: func(t *testing.T, details map[string]interface{}) {
				if details != nil {
					t.Fatalf("expected nil details for nil condition, got %v", details)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rbacRule := exporter.convertToRBACRule(tt.rule)

			if rbacRule.ID != tt.rule.ID {
				t.Fatalf("expected ID %s, got %s", tt.rule.ID, rbacRule.ID)
			}
			if rbacRule.Resource != tt.rule.Resource {
				t.Fatalf("expected resource %s, got %s", tt.rule.Resource, rbacRule.Resource)
			}
			if rbacRule.Action != string(tt.rule.Action) {
				t.Fatalf("expected action %s, got %s", tt.rule.Action, rbacRule.Action)
			}
			if rbacRule.Effect != string(tt.rule.Effect) {
				t.Fatalf("expected effect %s, got %s", tt.rule.Effect, rbacRule.Effect)
			}
			if rbacRule.Priority != tt.rule.Priority {
				t.Fatalf("expected priority %d, got %d", tt.rule.Priority, rbacRule.Priority)
			}

			// Check condition type
			if rbacRule.ConditionType != tt.expectedCondType {
				t.Fatalf("expected condition type %s, got %s", tt.expectedCondType, rbacRule.ConditionType)
			}

			// Validate condition details
			if tt.validateCondition != nil {
				tt.validateCondition(t, rbacRule.ConditionDetails)
			}
		})
	}
}

// TestGenerateFilename tests filename generation
func TestGenerateFilename(t *testing.T) {
	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	tests := []struct {
		name       string
		policyName string
		format     ExportFormat
		expected   string
	}{
		{
			name:       "simple name YAML",
			policyName: "User",
			format:     FormatYAML,
			expected:   "user_policy.yaml",
		},
		{
			name:       "simple name JSON",
			policyName: "Article",
			format:     FormatJSON,
			expected:   "article_policy.json",
		},
		{
			name:       "name with spaces",
			policyName: "User Account",
			format:     FormatYAML,
			expected:   "user_account_policy.yaml",
		},
		{
			name:       "mixed case",
			policyName: "UserProfile",
			format:     FormatJSON,
			expected:   "userprofile_policy.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := exporter.generateFilename(tt.policyName, tt.format)
			if filename != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, filename)
			}
		})
	}
}

// TestGenerateConsolidatedFilename tests consolidated filename generation
func TestGenerateConsolidatedFilename(t *testing.T) {
	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	tests := []struct {
		name     string
		format   ExportFormat
		expected string
	}{
		{
			name:     "YAML format",
			format:   FormatYAML,
			expected: "policies.yaml",
		},
		{
			name:     "JSON format",
			format:   FormatJSON,
			expected: "policies.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := exporter.generateConsolidatedFilename(tt.format)
			if filename != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, filename)
			}
		})
	}
}

// TestEmptyRegistry tests export with no policies
func TestEmptyRegistry(t *testing.T) {
	tempDir := t.TempDir()

	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	options := &ExportOptions{
		Format:    FormatYAML,
		OutputDir: filepath.Join(tempDir, "empty"),
		PerPolicy: false,
	}

	// Should not error, but should log warning
	err := exporter.ExportAllPolicies(options)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify no files were created
	if _, err := os.Stat(options.OutputDir); os.IsNotExist(err) {
		// Expected: directory was created but no files written
		return
	}

	files, err := os.ReadDir(options.OutputDir)
	if err != nil {
		t.Fatalf("failed to read dir: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("expected no files for empty registry, got %d", len(files))
	}
}

// Custom test condition for reflection test
type testCustomCondition struct {
	Field1 string
	Field2 int
}

func (c *testCustomCondition) Evaluate(ctx *EvaluationContext) (bool, error) {
	return true, nil
}

// TestExtractConditionInfo tests condition extraction and reflection fallback
func TestExtractConditionInfo(t *testing.T) {
	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	// Test OR condition
	orCondition := &OrCondition{
		Conditions: []Condition{
			&RoleCondition{Role: "editor"},
			&RoleCondition{Role: "reviewer"},
		},
	}
	condType, details := exporter.extractConditionInfo(orCondition)
	if condType != "or" {
		t.Fatalf("expected 'or' condition type, got %s", condType)
	}
	if details == nil || details["conditions"] == nil {
		t.Fatal("expected conditions in details")
	}

	// Test custom condition (fallback to reflection)
	customCond := &testCustomCondition{Field1: "test", Field2: 42}
	condType2, details2 := exporter.extractConditionInfo(customCond)
	if condType2 != "custom" {
		t.Fatalf("expected 'custom' condition type, got %s", condType2)
	}
	if details2["field1"] != "test" {
		t.Fatalf("expected field1='test', got %v", details2["field1"])
	}
	if details2["field2"] != 42 {
		t.Fatalf("expected field2=42, got %v", details2["field2"])
	}
}

// TestGenerateFilenameEdgeCases tests filename generation edge cases
func TestGenerateFilenameEdgeCases(t *testing.T) {
	registry := NewPolicyRegistry()
	logger := createTestLogger()
	exporter := NewRBACExporter(registry, logger)

	// Test unsupported format
	filename := exporter.generateFilename("Test", ExportFormat("unknown"))
	if filename != "test_policy.txt" {
		t.Fatalf("expected test_policy.txt for unknown format, got %s", filename)
	}

	// Test consolidated filename with unsupported format
	consolidatedName := exporter.generateConsolidatedFilename(ExportFormat("unknown"))
	if consolidatedName != "policies.txt" {
		t.Fatalf("expected policies.txt for unknown format, got %s", consolidatedName)
	}
}

// Helper: create test logger
func createTestLogger() *slog.Logger {
	config := core.DefaultConfig()
	return core.NewLogger(config.Logging)
}
