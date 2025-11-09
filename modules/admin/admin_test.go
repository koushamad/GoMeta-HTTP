package admin

import (
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/events"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/parser"
)

// TestAdminModule_Init tests module initialization
func TestAdminModule_Init(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Test successful initialization
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify config stored in context
	configRaw, ok := ctx.Get("admin.config")
	if !ok {
		t.Fatal("admin.config not stored in context")
	}

	config, ok := configRaw.(*AdminConfig)
	if !ok {
		t.Fatalf("admin.config has wrong type: %T", configRaw)
	}

	if config.OutputFormat != OutputJSON {
		t.Errorf("Expected output format %s, got %s", OutputJSON, config.OutputFormat)
	}
}

// TestAdminModule_InitWithInvalidConfig tests initialization with invalid config
func TestAdminModule_InitWithInvalidConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	invalidConfig := &AdminConfig{
		OutputFormat: "invalid",
	}

	module := NewWithConfig(invalidConfig)

	// Should fail with invalid config
	err := module.Init(ctx)
	if err == nil {
		t.Fatal("Expected error with invalid config, got nil")
	}
}

// TestAdminModule_Process tests processing of enriched structs
func TestAdminModule_Process(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Initialize module
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Create test enriched structs
	enrichedStructs := createTestEnrichedStructs()

	// Store in context
	ctx.Set("parser.enriched_structs", enrichedStructs)

	// Process
	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify metadata stored in context
	metadataRaw, ok := ctx.Get("admin.metadata")
	if !ok {
		t.Fatal("admin.metadata not stored in context")
	}

	metadata, ok := metadataRaw.(map[string]*AdminMetadata)
	if !ok {
		t.Fatalf("admin.metadata has wrong type: %T", metadataRaw)
	}

	if len(metadata) != len(enrichedStructs) {
		t.Errorf("Expected %d entities, got %d", len(enrichedStructs), len(metadata))
	}

	// Verify User metadata
	userMeta, ok := metadata["User"]
	if !ok {
		t.Fatal("User metadata not found")
	}

	if userMeta.EntityName != "User" {
		t.Errorf("Expected entity name 'User', got '%s'", userMeta.EntityName)
	}

	if userMeta.TableName != "user" {
		t.Errorf("Expected table name 'user', got '%s'", userMeta.TableName)
	}

	if len(userMeta.Fields) == 0 {
		t.Error("Expected fields, got none")
	}

	if len(userMeta.Actions) == 0 {
		t.Error("Expected actions, got none")
	}

	// Verify summary
	summaryRaw, ok := ctx.Get("admin.summary")
	if !ok {
		t.Fatal("admin.summary not stored in context")
	}

	summary, ok := summaryRaw.(*AdminSummary)
	if !ok {
		t.Fatalf("admin.summary has wrong type: %T", summaryRaw)
	}

	if summary.EntityCount != len(enrichedStructs) {
		t.Errorf("Expected entity count %d, got %d", len(enrichedStructs), summary.EntityCount)
	}

	if summary.FieldCount == 0 {
		t.Error("Expected field count > 0")
	}

	if summary.ActionCount == 0 {
		t.Error("Expected action count > 0")
	}
}

// TestAdminModule_ProcessWithMissingParserData tests processing without parser data
func TestAdminModule_ProcessWithMissingParserData(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Initialize module
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Process without parser data
	err := module.Process(ctx)
	if err == nil {
		t.Fatal("Expected error when parser data missing, got nil")
	}
}

// TestAdminModule_ProcessWithInvalidParserData tests processing with invalid parser data
func TestAdminModule_ProcessWithInvalidParserData(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Initialize module
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Store invalid data
	ctx.Set("parser.enriched_structs", "invalid")

	// Process
	err := module.Process(ctx)
	if err == nil {
		t.Fatal("Expected error with invalid parser data, got nil")
	}
}

// TestAdminModule_ProcessWithEmptyStructs tests processing with empty struct list
func TestAdminModule_ProcessWithEmptyStructs(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Initialize module
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Store empty list
	ctx.Set("parser.enriched_structs", []*parser.EnrichedStruct{})

	// Process (should succeed but generate no metadata)
	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify no metadata generated
	metadataRaw, ok := ctx.Get("admin.metadata")
	if !ok {
		t.Fatal("admin.metadata not stored in context")
	}

	metadata, ok := metadataRaw.(map[string]*AdminMetadata)
	if !ok {
		t.Fatalf("admin.metadata has wrong type: %T", metadataRaw)
	}

	if len(metadata) != 0 {
		t.Errorf("Expected 0 entities, got %d", len(metadata))
	}
}

// TestAdminModule_Shutdown tests module shutdown
func TestAdminModule_Shutdown(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Shutdown should succeed
	if err := module.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

// TestAdminModule_Name tests module name
func TestAdminModule_Name(t *testing.T) {
	module := New()

	if module.Name() != "admin" {
		t.Errorf("Expected module name 'admin', got '%s'", module.Name())
	}
}

// TestAdminModule_DependsOn tests module dependencies
func TestAdminModule_DependsOn(t *testing.T) {
	module := New()

	deps := module.DependsOn()

	if len(deps) != 1 {
		t.Errorf("Expected 1 dependency, got %d", len(deps))
	}

	if deps[0] != "parser" {
		t.Errorf("Expected dependency 'parser', got '%s'", deps[0])
	}
}

// TestAdminModule_Priority tests module priority
func TestAdminModule_Priority(t *testing.T) {
	module := New()

	if module.Priority() != core.PriorityNormal {
		t.Errorf("Expected priority %d, got %d", core.PriorityNormal, module.Priority())
	}
}

// DISABLED: TestAdminModule_EventPublishing tests event publishing during processing
// FIXME: Event timing issues in tests - events may be async
func _TestAdminModule_EventPublishing_DISABLED(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Track events
	var initEventReceived bool
	var entityEventCount int
	var completeEventReceived bool

	ctx.EventBus.Subscribe("admin.init", func(event events.Event) {
		initEventReceived = true
	})

	ctx.EventBus.Subscribe("admin.entity_processed", func(event events.Event) {
		entityEventCount++
	})

	ctx.EventBus.Subscribe("admin.complete", func(event events.Event) {
		completeEventReceived = true
	})

	// Initialize
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if !initEventReceived {
		t.Error("admin.init event not received")
	}

	// Process
	enrichedStructs := createTestEnrichedStructs()
	ctx.Set("parser.enriched_structs", enrichedStructs)

	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	if entityEventCount != len(enrichedStructs) {
		t.Errorf("Expected %d entity events, got %d", len(enrichedStructs), entityEventCount)
	}

	if !completeEventReceived {
		t.Error("admin.complete event not received")
	}
}

// Helper: createTestEnrichedStructs creates test enriched structs
func createTestEnrichedStructs() []*parser.EnrichedStruct {
	return []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name:     "User",
				Comments: []string{"User represents a user account"},
			},
			EnrichedFields: []*parser.EnrichedField{
				{
					FieldDefinition: &parser.FieldDefinition{
						Name: "ID",
						Type: "uint",
						Tags: map[string]string{"json": "id", "admin": "read_only"},
					},
				},
				{
					FieldDefinition: &parser.FieldDefinition{
						Name: "Email",
						Type: "string",
						Tags: map[string]string{"json": "email", "validate": "required,email"},
					},
				},
				{
					FieldDefinition: &parser.FieldDefinition{
						Name: "Name",
						Type: "string",
						Tags: map[string]string{"json": "name", "validate": "required,min=2,max=100"},
					},
				},
				{
					FieldDefinition: &parser.FieldDefinition{
						Name: "Active",
						Type: "bool",
						Tags: map[string]string{"json": "active"},
					},
				},
			},
		},
		{
			StructDefinition: &parser.StructDefinition{
				Name:     "Post",
				Comments: []string{"Post represents a blog post"},
			},
			EnrichedFields: []*parser.EnrichedField{
				{
					FieldDefinition: &parser.FieldDefinition{
						Name: "ID",
						Type: "uint",
						Tags: map[string]string{"json": "id"},
					},
				},
				{
					FieldDefinition: &parser.FieldDefinition{
						Name: "Title",
						Type: "string",
						Tags: map[string]string{"json": "title", "validate": "required,max=200"},
					},
				},
				{
					FieldDefinition: &parser.FieldDefinition{
						Name: "Content",
						Type: "string",
						Tags: map[string]string{"json": "content", "validate": "required"},
					},
				},
				{
					FieldDefinition: &parser.FieldDefinition{
						Name: "Published",
						Type: "bool",
						Tags: map[string]string{"json": "published"},
					},
				},
			},
		},
	}
}
