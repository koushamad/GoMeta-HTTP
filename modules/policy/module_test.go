package policy

import (
	"sync"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/events"
	"github.com/kousha/gometa/modules/parser"
)

func TestPolicyModule_New(t *testing.T) {
	module := NewPolicyModule()

	if module == nil {
		t.Fatal("expected non-nil module")
	}
}

func TestPolicyModule_Name(t *testing.T) {
	module := NewPolicyModule()

	if module.Name() != "policy" {
		t.Errorf("expected module name 'policy', got '%s'", module.Name())
	}
}

func TestPolicyModule_DependsOn(t *testing.T) {
	module := NewPolicyModule()

	deps := module.DependsOn()

	if len(deps) != 1 {
		t.Fatalf("expected 1 dependency, got %d", len(deps))
	}

	if deps[0] != "parser" {
		t.Errorf("expected dependency on 'parser', got '%s'", deps[0])
	}
}

func TestPolicyModule_Priority(t *testing.T) {
	module := NewPolicyModule()

	priority := module.Priority()

	if priority != core.PriorityNormal {
		t.Errorf("expected priority %d, got %d", core.PriorityNormal, priority)
	}
}

func TestPolicyModule_Lifecycle_Disabled(t *testing.T) {
	// Test when policy system is disabled
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Set policy config to disabled
	policyConfig := DefaultPolicyConfig()
	policyConfig.Enabled = false
	ctx.Set("config.policy", policyConfig)

	module := NewPolicyModule()

	// Init
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	enabled, ok := ctx.Get("policy.enabled")
	if !ok {
		t.Fatal("policy.enabled not set in context")
	}

	if enabled.(bool) {
		t.Error("expected policy to be disabled")
	}

	// Process should skip when disabled
	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Shutdown
	if err := module.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

func TestPolicyModule_Lifecycle_Enabled(t *testing.T) {
	// Test full lifecycle when enabled
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Set policy config to enabled
	policyConfig := DefaultPolicyConfig()
	policyConfig.Enabled = true
	ctx.Set("config.policy", policyConfig)

	module := NewPolicyModule()

	// Init
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	enabled, ok := ctx.Get("policy.enabled")
	if !ok {
		t.Fatal("policy.enabled not set in context")
	}

	if !enabled.(bool) {
		t.Error("expected policy to be enabled")
	}

	// Verify components stored in context
	if _, ok := ctx.Get("policy.store"); !ok {
		t.Error("policy.store not set in context")
	}

	if _, ok := ctx.Get("policy.engine"); !ok {
		t.Error("policy.engine not set in context")
	}

	if _, ok := ctx.Get("policy.generator"); !ok {
		t.Error("policy.generator not set in context")
	}

	// Shutdown
	if err := module.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

func TestPolicyModule_Process_NoStructs(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	policyConfig := DefaultPolicyConfig()
	ctx.Set("config.policy", policyConfig)

	module := NewPolicyModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Set empty structs
	ctx.Set("parser.enriched_structs", []*parser.EnrichedStruct{})

	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	count, ok := ctx.Get("policy.count")
	if !ok {
		t.Fatal("policy.count not set in context")
	}

	if count.(int) != 0 {
		t.Errorf("expected count 0, got %d", count.(int))
	}
}

func TestPolicyModule_Process_WithStructs(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	policyConfig := DefaultPolicyConfig()
	ctx.Set("config.policy", policyConfig)

	module := NewPolicyModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Set test structs with policy annotations
	structs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name: "User",
				Fields: []*parser.FieldDefinition{
					{
						Name: "Email",
						Type: "string",
						Tags: map[string]string{
							"policy": "roles=admin,user;actions=read,write",
						},
					},
					{
						Name: "Password",
						Type: "string",
						Tags: map[string]string{
							"policy": "roles=admin;actions=write;sensitive=true",
						},
					},
				},
			},
		},
		{
			StructDefinition: &parser.StructDefinition{
				Name: "Article",
				Fields: []*parser.FieldDefinition{
					{
						Name: "Title",
						Type: "string",
						Tags: map[string]string{
							"policy": "roles=admin,editor;actions=read,write",
						},
					},
				},
			},
		},
	}

	ctx.Set("parser.enriched_structs", structs)

	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify results
	count, ok := ctx.Get("policy.count")
	if !ok {
		t.Fatal("policy.count not set in context")
	}

	if count.(int) != 2 {
		t.Errorf("expected count 2, got %d", count.(int))
	}

	policies, ok := ctx.Get("policy.parsed")
	if !ok {
		t.Fatal("policy.parsed not set in context")
	}

	policyList := policies.([]*Policy)

	if len(policyList) != 2 {
		t.Fatalf("expected 2 policies, got %d", len(policyList))
	}

	// Verify policy names
	foundUser := false
	foundArticle := false

	for _, policy := range policyList {
		if policy.Name == "User" {
			foundUser = true

			// Verify roles
			if len(policy.Roles) < 2 {
				t.Error("expected User to have at least 2 roles")
			}

			// Verify permissions
			if len(policy.Permissions) == 0 {
				t.Error("expected User to have permissions")
			}

			// Verify rules
			if len(policy.Rules) == 0 {
				t.Error("expected User to have rules")
			}

			// Verify sensitive annotation
			if policy.Annotations["field.Password.sensitive"] != "true" {
				t.Error("expected Password field to be marked as sensitive")
			}
		}

		if policy.Name == "Article" {
			foundArticle = true
		}
	}

	if !foundUser {
		t.Error("User policy not found")
	}

	if !foundArticle {
		t.Error("Article policy not found")
	}
}

func TestPolicyModule_Process_MissingParserOutput(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	policyConfig := DefaultPolicyConfig()
	ctx.Set("config.policy", policyConfig)

	module := NewPolicyModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Don't set parser.enriched_structs in context

	err := module.Process(ctx)
	if err == nil {
		t.Fatal("expected error when parser output is missing")
	}
}

func TestPolicyModule_GetStore(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	policyConfig := DefaultPolicyConfig()
	ctx.Set("config.policy", policyConfig)

	module := NewPolicyModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	store := module.GetStore()

	if store == nil {
		t.Error("expected non-nil store")
	}
}

func TestPolicyModule_GetEngine(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	policyConfig := DefaultPolicyConfig()
	ctx.Set("config.policy", policyConfig)

	module := NewPolicyModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	engine := module.GetEngine()

	if engine == nil {
		t.Error("expected non-nil engine")
	}
}

func TestPolicyModule_GetParser(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	policyConfig := DefaultPolicyConfig()
	ctx.Set("config.policy", policyConfig)

	module := NewPolicyModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	parser := module.GetParser()

	if parser == nil {
		t.Error("expected non-nil parser")
	}
}

func TestPolicyModule_EventPublishing(t *testing.T) {
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	policyConfig := DefaultPolicyConfig()
	ctx.Set("config.policy", policyConfig)

	// Track events (with mutex for concurrent access)
	var mu sync.Mutex
	eventsCaptured := make(map[string]bool)

	// Subscribe to events
	ctx.EventBus.Subscribe("policy.before_process", func(event events.Event) {
		mu.Lock()
		eventsCaptured["before_process"] = true
		mu.Unlock()
	})

	ctx.EventBus.Subscribe("policy.parsed", func(event events.Event) {
		mu.Lock()
		eventsCaptured["parsed"] = true
		mu.Unlock()
	})

	ctx.EventBus.Subscribe("policy.shutdown", func(event events.Event) {
		mu.Lock()
		eventsCaptured["shutdown"] = true
		mu.Unlock()
	})

	module := NewPolicyModule()

	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Set test structs
	structs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name: "User",
				Fields: []*parser.FieldDefinition{
					{
						Name: "Email",
						Type: "string",
						Tags: map[string]string{
							"policy": "roles=admin;actions=read",
						},
					},
				},
			},
		},
	}

	ctx.Set("parser.enriched_structs", structs)

	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	if err := module.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	// Give async handlers time to execute
	time.Sleep(100 * time.Millisecond)

	// Verify events were published
	mu.Lock()
	defer mu.Unlock()

	if !eventsCaptured["before_process"] {
		t.Error("before_process event was not published")
	}

	if !eventsCaptured["parsed"] {
		t.Error("parsed event was not published")
	}

	if !eventsCaptured["shutdown"] {
		t.Error("shutdown event was not published")
	}
}
