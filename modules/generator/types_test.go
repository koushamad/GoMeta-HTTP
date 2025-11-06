package generator

import (
	"testing"
	"time"

	"github.com/kousha/gometa/modules/parser"
)

// TestAllTargets tests AllTargets function
func TestAllTargets(t *testing.T) {
	targets := AllTargets()

	expectedCount := 8 // model, handler, service, migration, repository, validator, dto, test

	if len(targets) != expectedCount {
		t.Fatalf("Expected %d targets, got %d", expectedCount, len(targets))
	}

	// Verify all expected targets are present
	expectedTargets := []GenerationTarget{
		TargetModel,
		TargetHandler,
		TargetService,
		TargetMigration,
		TargetRepository,
		TargetValidator,
		TargetDTO,
		TargetTest,
	}

	targetMap := make(map[GenerationTarget]bool)
	for _, target := range targets {
		targetMap[target] = true
	}

	for _, expected := range expectedTargets {
		if !targetMap[expected] {
			t.Errorf("Missing expected target: %s", expected)
		}
	}
}

// TestIsValidTarget tests IsValidTarget function
func TestIsValidTarget(t *testing.T) {
	tests := []struct {
		target   GenerationTarget
		expected bool
	}{
		{TargetModel, true},
		{TargetHandler, true},
		{TargetService, true},
		{TargetMigration, true},
		{TargetRepository, true},
		{TargetValidator, true},
		{TargetDTO, true},
		{TargetTest, true},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(string(tt.target), func(t *testing.T) {
			result := IsValidTarget(tt.target)
			if result != tt.expected {
				t.Fatalf("Expected %v for target '%s', got %v", tt.expected, tt.target, result)
			}
		})
	}
}

// TestDefaultGeneratorConfig tests default config creation
func TestDefaultGeneratorConfig(t *testing.T) {
	config := DefaultGeneratorConfig()

	if config == nil {
		t.Fatal("DefaultGeneratorConfig returned nil")
	}

	if config.OutputDir != "./generated" {
		t.Fatalf("Expected output dir './generated', got '%s'", config.OutputDir)
	}

	if len(config.Targets) != len(AllTargets()) {
		t.Fatalf("Expected %d targets, got %d", len(AllTargets()), len(config.Targets))
	}

	if !config.EnableFormatting {
		t.Fatal("Expected EnableFormatting to be true")
	}

	if !config.EnableImports {
		t.Fatal("Expected EnableImports to be true")
	}

	if config.DryRun {
		t.Fatal("Expected DryRun to be false")
	}

	if config.Overwrite {
		t.Fatal("Expected Overwrite to be false")
	}
}

// TestGeneratorConfig_Validate tests config validation
func TestGeneratorConfig_Validate(t *testing.T) {
	tests := []struct {
		name      string
		config    *GeneratorConfig
		expectErr bool
	}{
		{
			name:      "nil config",
			config:    nil,
			expectErr: true,
		},
		{
			name: "empty output dir",
			config: &GeneratorConfig{
				OutputDir: "",
			},
			expectErr: true,
		},
		{
			name: "invalid target",
			config: &GeneratorConfig{
				OutputDir: "./generated",
				Targets:   []GenerationTarget{"invalid"},
			},
			expectErr: true,
		},
		{
			name: "valid config",
			config: &GeneratorConfig{
				OutputDir: "./generated",
				Targets:   []GenerationTarget{TargetModel, TargetHandler},
			},
			expectErr: false,
		},
		{
			name: "valid config with all targets",
			config: &GeneratorConfig{
				OutputDir: "./output",
				Targets:   AllTargets(),
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.expectErr && err == nil {
				t.Fatal("Expected validation error, got nil")
			}

			if !tt.expectErr && err != nil {
				t.Fatalf("Expected no error, got: %v", err)
			}
		})
	}
}

// TestGeneratorConfig_HasTarget tests HasTarget method
func TestGeneratorConfig_HasTarget(t *testing.T) {
	config := &GeneratorConfig{
		OutputDir: "./generated",
		Targets:   []GenerationTarget{TargetModel, TargetHandler},
	}

	// Test included targets
	if !config.HasTarget(TargetModel) {
		t.Fatal("Expected HasTarget(TargetModel) to be true")
	}

	if !config.HasTarget(TargetHandler) {
		t.Fatal("Expected HasTarget(TargetHandler) to be true")
	}

	// Test excluded target
	if config.HasTarget(TargetService) {
		t.Fatal("Expected HasTarget(TargetService) to be false")
	}

	// Test empty targets (means all targets)
	emptyConfig := &GeneratorConfig{
		OutputDir: "./generated",
		Targets:   []GenerationTarget{},
	}

	if !emptyConfig.HasTarget(TargetModel) {
		t.Fatal("Expected HasTarget to return true for empty targets list")
	}
}

// TestGeneratorConfig_GetTemplateName tests GetTemplateName method
func TestGeneratorConfig_GetTemplateName(t *testing.T) {
	config := &GeneratorConfig{
		OutputDir: "./generated",
		Targets:   []GenerationTarget{TargetModel},
	}

	// Test default template name (without .tmpl extension)
	// Note: LoadFromDirectory strips the .tmpl extension when registering templates
	templateName := config.GetTemplateName(TargetModel)
	if templateName != "model" {
		t.Fatalf("Expected 'model', got '%s'", templateName)
	}

	// Test with override
	config.TemplateOverrides = map[GenerationTarget]string{
		TargetModel: "custom_model",
	}

	templateName = config.GetTemplateName(TargetModel)
	if templateName != "custom_model" {
		t.Fatalf("Expected 'custom_model', got '%s'", templateName)
	}

	// Test target without override
	templateName = config.GetTemplateName(TargetHandler)
	if templateName != "handler" {
		t.Fatalf("Expected 'handler', got '%s'", templateName)
	}
}

// TestNewGenerationResult tests successful result creation
func TestNewGenerationResult(t *testing.T) {
	structName := "User"
	target := TargetModel
	templateName := "model.tmpl"
	filePath := "/path/to/user_model.go"
	content := "package generated\n\ntype User struct {}"
	duration := time.Millisecond * 100

	result := NewGenerationResult(structName, target, templateName, filePath, content, duration)

	if result == nil {
		t.Fatal("NewGenerationResult returned nil")
	}

	if result.StructName != structName {
		t.Fatalf("Expected struct name '%s', got '%s'", structName, result.StructName)
	}

	if result.Target != target {
		t.Fatalf("Expected target '%s', got '%s'", target, result.Target)
	}

	if result.TemplateName != templateName {
		t.Fatalf("Expected template name '%s', got '%s'", templateName, result.TemplateName)
	}

	if result.FilePath != filePath {
		t.Fatalf("Expected file path '%s', got '%s'", filePath, result.FilePath)
	}

	if result.Content != content {
		t.Fatalf("Expected content '%s', got '%s'", content, result.Content)
	}

	if result.Size != len(content) {
		t.Fatalf("Expected size %d, got %d", len(content), result.Size)
	}

	if !result.Success {
		t.Fatal("Expected Success to be true")
	}

	if result.Error != nil {
		t.Fatalf("Expected Error to be nil, got %v", result.Error)
	}

	if result.Duration != duration {
		t.Fatalf("Expected duration %v, got %v", duration, result.Duration)
	}

	if result.Metadata == nil {
		t.Fatal("Expected Metadata to be initialized")
	}
}

// TestNewGenerationError tests error result creation
func TestNewGenerationError(t *testing.T) {
	structName := "User"
	target := TargetModel
	templateName := "model.tmpl"
	testErr := &testError{"test error"}
	duration := time.Millisecond * 50

	result := NewGenerationError(structName, target, templateName, testErr, duration)

	if result == nil {
		t.Fatal("NewGenerationError returned nil")
	}

	if result.StructName != structName {
		t.Fatalf("Expected struct name '%s', got '%s'", structName, result.StructName)
	}

	if result.Target != target {
		t.Fatalf("Expected target '%s', got '%s'", target, result.Target)
	}

	if result.TemplateName != templateName {
		t.Fatalf("Expected template name '%s', got '%s'", templateName, result.TemplateName)
	}

	if result.Success {
		t.Fatal("Expected Success to be false")
	}

	if result.Error != testErr {
		t.Fatalf("Expected Error to be %v, got %v", testErr, result.Error)
	}

	if result.Duration != duration {
		t.Fatalf("Expected duration %v, got %v", duration, result.Duration)
	}
}

// TestGenerationResult_String tests String method
func TestGenerationResult_String(t *testing.T) {
	// Test successful result
	successResult := NewGenerationResult("User", TargetModel, "model.tmpl", "/path/to/file.go", "content", time.Second)
	str := successResult.String()

	if str == "" {
		t.Fatal("String() returned empty string")
	}

	// Test error result
	errorResult := NewGenerationError("User", TargetModel, "model.tmpl", &testError{"test error"}, time.Second)
	str = errorResult.String()

	if str == "" {
		t.Fatal("String() returned empty string for error result")
	}
}

// TestNewGenerationContext tests generation context creation
func TestNewGenerationContext(t *testing.T) {
	enrichedStruct := createTestEnrichedStruct("User")
	metadata := &parser.StructMetadata{
		Struct: enrichedStruct,
		Relationships: &parser.RelationshipMap{
			Direct:  make([]*parser.Relationship, 0),
			Reverse: make([]*parser.Relationship, 0),
		},
	}
	target := TargetModel

	ctx := NewGenerationContext(enrichedStruct, metadata, target)

	if ctx == nil {
		t.Fatal("NewGenerationContext returned nil")
	}

	if ctx.Struct != enrichedStruct {
		t.Fatal("Struct not set correctly")
	}

	if ctx.Metadata != metadata {
		t.Fatal("Metadata not set correctly")
	}

	if ctx.Target != target {
		t.Fatal("Target not set correctly")
	}

	if ctx.Config == nil {
		t.Fatal("Config not initialized")
	}

	if ctx.Data == nil {
		t.Fatal("Data not initialized")
	}
}

// TestGenerationContext_SetGet tests Set and Get methods
func TestGenerationContext_SetGet(t *testing.T) {
	ctx := NewGenerationContext(nil, nil, TargetModel)

	// Test Set and Get
	ctx.Set("key1", "value1")
	ctx.Set("key2", 42)

	value1, ok := ctx.Get("key1")
	if !ok {
		t.Fatal("Expected key1 to exist")
	}
	if value1 != "value1" {
		t.Fatalf("Expected 'value1', got '%v'", value1)
	}

	value2, ok := ctx.Get("key2")
	if !ok {
		t.Fatal("Expected key2 to exist")
	}
	if value2 != 42 {
		t.Fatalf("Expected 42, got %v", value2)
	}

	// Test non-existent key
	_, ok = ctx.Get("nonexistent")
	if ok {
		t.Fatal("Expected nonexistent key to not exist")
	}
}

// TestGenerationContext_SetGetConfig tests SetConfig and GetConfig methods
func TestGenerationContext_SetGetConfig(t *testing.T) {
	ctx := NewGenerationContext(nil, nil, TargetModel)

	// Test SetConfig and GetConfig
	ctx.SetConfig("project_name", "MyProject")
	ctx.SetConfig("version", "1.0.0")

	name, ok := ctx.GetConfig("project_name")
	if !ok {
		t.Fatal("Expected project_name to exist")
	}
	if name != "MyProject" {
		t.Fatalf("Expected 'MyProject', got '%v'", name)
	}

	version, ok := ctx.GetConfig("version")
	if !ok {
		t.Fatal("Expected version to exist")
	}
	if version != "1.0.0" {
		t.Fatalf("Expected '1.0.0', got '%v'", version)
	}
}

// TestNewGenerationStats tests stats creation
func TestNewGenerationStats(t *testing.T) {
	stats := NewGenerationStats()

	if stats == nil {
		t.Fatal("NewGenerationStats returned nil")
	}

	if stats.TotalStructs != 0 {
		t.Fatal("Expected TotalStructs to be 0")
	}

	if stats.SuccessCount != 0 {
		t.Fatal("Expected SuccessCount to be 0")
	}

	if stats.ErrorCount != 0 {
		t.Fatal("Expected ErrorCount to be 0")
	}

	if stats.ResultsByTarget == nil {
		t.Fatal("ResultsByTarget not initialized")
	}

	if stats.ResultsByStruct == nil {
		t.Fatal("ResultsByStruct not initialized")
	}

	if stats.Errors == nil {
		t.Fatal("Errors not initialized")
	}
}

// TestGenerationStats_AddResult tests adding results to stats
func TestGenerationStats_AddResult(t *testing.T) {
	stats := NewGenerationStats()

	// Add successful result
	successResult := NewGenerationResult("User", TargetModel, "model.tmpl", "/path/to/file.go", "content", time.Second)
	stats.AddResult(successResult)

	if stats.SuccessCount != 1 {
		t.Fatalf("Expected SuccessCount to be 1, got %d", stats.SuccessCount)
	}

	if stats.TotalFiles != 1 {
		t.Fatalf("Expected TotalFiles to be 1, got %d", stats.TotalFiles)
	}

	if stats.TotalSize != len("content") {
		t.Fatalf("Expected TotalSize to be %d, got %d", len("content"), stats.TotalSize)
	}

	// Add error result
	errorResult := NewGenerationError("User", TargetHandler, "handler.tmpl", &testError{"test error"}, time.Millisecond*500)
	stats.AddResult(errorResult)

	if stats.ErrorCount != 1 {
		t.Fatalf("Expected ErrorCount to be 1, got %d", stats.ErrorCount)
	}

	if len(stats.Errors) != 1 {
		t.Fatalf("Expected 1 error in Errors slice, got %d", len(stats.Errors))
	}

	// Check grouping by target
	if len(stats.ResultsByTarget[TargetModel]) != 1 {
		t.Fatal("Expected 1 result for TargetModel")
	}

	if len(stats.ResultsByTarget[TargetHandler]) != 1 {
		t.Fatal("Expected 1 result for TargetHandler")
	}

	// Check grouping by struct
	if len(stats.ResultsByStruct["User"]) != 2 {
		t.Fatal("Expected 2 results for User struct")
	}
}

// TestGenerationStats_SuccessRate tests success rate calculation
func TestGenerationStats_SuccessRate(t *testing.T) {
	stats := NewGenerationStats()

	// Empty stats should return 0
	if stats.SuccessRate() != 0.0 {
		t.Fatalf("Expected 0.0 for empty stats, got %f", stats.SuccessRate())
	}

	// Add 3 successful, 1 failed
	for i := 0; i < 3; i++ {
		stats.AddResult(NewGenerationResult("User", TargetModel, "model.tmpl", "/path", "content", time.Second))
	}
	stats.AddResult(NewGenerationError("User", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second))

	expectedRate := 75.0 // 3 out of 4 = 75%
	rate := stats.SuccessRate()

	if rate != expectedRate {
		t.Fatalf("Expected success rate %.1f%%, got %.1f%%", expectedRate, rate)
	}
}

// TestGenerationStats_HasErrors tests HasErrors method
func TestGenerationStats_HasErrors(t *testing.T) {
	stats := NewGenerationStats()

	// No errors initially
	if stats.HasErrors() {
		t.Fatal("Expected HasErrors to be false initially")
	}

	// Add successful result
	stats.AddResult(NewGenerationResult("User", TargetModel, "model.tmpl", "/path", "content", time.Second))

	if stats.HasErrors() {
		t.Fatal("Expected HasErrors to be false after successful result")
	}

	// Add error result
	stats.AddResult(NewGenerationError("User", TargetHandler, "handler.tmpl", &testError{"error"}, time.Second))

	if !stats.HasErrors() {
		t.Fatal("Expected HasErrors to be true after error result")
	}
}

// TestGenerationStats_String tests String method
func TestGenerationStats_String(t *testing.T) {
	stats := NewGenerationStats()
	stats.TotalStructs = 2
	stats.TotalTargets = 3

	str := stats.String()

	if str == "" {
		t.Fatal("String() returned empty string")
	}
}

// testError is a simple error implementation for testing
type testError struct {
	message string
}

func (e *testError) Error() string {
	return e.message
}
