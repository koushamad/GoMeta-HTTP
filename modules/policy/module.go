package policy

import (
	"fmt"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/modules/parser"
)

// PolicyModule implements the core policy infrastructure for GoMeta
type PolicyModule struct {
	parser    *PolicyParser
	engine    *PolicyEngine
	store     *PolicyStore
	generator *PolicyGenerator
	config    *PolicyConfig
}

// NewPolicyModule creates a new policy module instance
func NewPolicyModule() *PolicyModule {
	return &PolicyModule{}
}

// Name returns the module name
func (p *PolicyModule) Name() string {
	return "policy"
}

// DependsOn returns the names of modules this module depends on
// Policy module depends on parser to extract struct metadata
func (p *PolicyModule) DependsOn() []string {
	return []string{"parser"}
}

// Priority returns the execution priority for this module
// Policy is an extension module with normal priority (P2)
func (p *PolicyModule) Priority() int {
	return core.PriorityNormal
}

// Init initializes the policy module components
func (p *PolicyModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("initializing policy module", "module", "policy")

	// Get policy configuration from context
	p.config = p.loadConfig(ctx)

	// Check if policy system is disabled
	if !p.config.Enabled {
		ctx.Logger.Info("policy system is disabled")
		ctx.Set("policy.enabled", false)
		return nil
	}

	// Initialize components
	p.store = NewPolicyStore()
	p.parser = NewPolicyParser(ctx.Logger)
	p.engine = NewPolicyEngine(p.store, ctx.Logger)
	p.generator = NewPolicyGenerator(p.config, ctx.Logger)

	// Store components in context for other modules to access
	ctx.Set("policy.store", p.store)
	ctx.Set("policy.engine", p.engine)
	ctx.Set("policy.generator", p.generator)
	ctx.Set("policy.config", p.config)
	ctx.Set("policy.enabled", true)

	ctx.Logger.Info("policy module initialized successfully")
	return nil
}

// Process parses policy annotations and generates policy code
func (p *PolicyModule) Process(ctx *core.Context) error {
	// Check if policy system is enabled
	if !p.isEnabled(ctx) {
		ctx.Logger.Debug("policy system disabled, skipping processing")
		return nil
	}

	ctx.Logger.Info("processing policy module", "module", "policy")

	// Publish before processing event
	ctx.EventBus.Publish("policy.before_process", p.Name(), map[string]interface{}{
		"module": p.Name(),
	})

	// Get parsed structs from parser module
	structs, err := p.getStructsFromContext(ctx)
	if err != nil {
		ctx.Logger.Error("failed to get structs from context", "error", err)
		return fmt.Errorf("failed to get structs from context: %w", err)
	}

	if len(structs) == 0 {
		ctx.Logger.Info("no structs to process for policy generation")
		ctx.Set("policy.count", 0)
		ctx.Set("policy.parsed", []*Policy{})
		return nil
	}

	// Parse policy annotations from structs
	policies, err := p.parser.ParsePolicies(structs)
	if err != nil {
		ctx.Logger.Error("failed to parse policies", "error", err)
		return fmt.Errorf("failed to parse policies: %w", err)
	}

	ctx.Logger.Info("parsed policies from structs", "policy_count", len(policies), "struct_count", len(structs))

	// Store parsed policies
	storedCount := 0
	for _, policy := range policies {
		if err := p.store.AddPolicy(policy); err != nil {
			ctx.Logger.Error("failed to store policy", "policy", policy.Name, "error", err)
			return fmt.Errorf("failed to store policy %s: %w", policy.Name, err)
		}
		storedCount++
	}

	// Store results in context
	ctx.Set("policy.parsed", policies)
	ctx.Set("policy.count", len(policies))

	// Publish policy parsed event
	ctx.EventBus.Publish("policy.parsed", p.Name(), map[string]interface{}{
		"count":    len(policies),
		"policies": getPolicyNames(policies),
		"stored":   storedCount,
	})

	ctx.Logger.Info("policy processing complete",
		"parsed", len(policies),
		"stored", storedCount)

	return nil
}

// Shutdown performs cleanup
func (p *PolicyModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("shutting down policy module", "module", "policy")

	// Check if policy system is enabled
	if !p.isEnabled(ctx) {
		ctx.Logger.Debug("policy system disabled, skipping shutdown")
		return nil
	}

	// Clear policy store
	if p.store != nil {
		p.store.Clear()
		ctx.Logger.Debug("policy store cleared")
	}

	// Publish shutdown event
	ctx.EventBus.Publish("policy.shutdown", p.Name(), map[string]interface{}{
		"status": "complete",
	})

	ctx.Logger.Info("policy module shutdown complete")
	return nil
}

// Helper methods

func (p *PolicyModule) isEnabled(ctx *core.Context) bool {
	enabled, ok := ctx.Get("policy.enabled")
	if !ok {
		return false
	}

	enabledBool, ok := enabled.(bool)
	if !ok {
		return false
	}

	return enabledBool
}

func (p *PolicyModule) loadConfig(ctx *core.Context) *PolicyConfig {
	if cfg, ok := ctx.Get("config.policy"); ok {
		if policyCfg, ok := cfg.(*PolicyConfig); ok {
			ctx.Logger.Debug("loaded policy config from context")
			return policyCfg
		}
		ctx.Logger.Warn("invalid policy config type in context, using defaults")
	} else {
		ctx.Logger.Debug("no policy config found in context, using defaults")
	}
	return DefaultPolicyConfig()
}

func (p *PolicyModule) getStructsFromContext(ctx *core.Context) ([]*parser.EnrichedStruct, error) {
	data, ok := ctx.Get("parser.enriched_structs")
	if !ok {
		return nil, fmt.Errorf("parser.enriched_structs not found in context")
	}

	structs, ok := data.([]*parser.EnrichedStruct)
	if !ok {
		return nil, fmt.Errorf("invalid type for parser.enriched_structs")
	}

	return structs, nil
}

func getPolicyNames(policies []*Policy) []string {
	names := make([]string, len(policies))
	for i, p := range policies {
		names[i] = p.Name
	}
	return names
}

// GetStore returns the policy store (for testing and external access)
func (p *PolicyModule) GetStore() *PolicyStore {
	return p.store
}

// GetEngine returns the policy engine (for testing and external access)
func (p *PolicyModule) GetEngine() *PolicyEngine {
	return p.engine
}

// GetParser returns the policy parser (for testing and external access)
func (p *PolicyModule) GetParser() *PolicyParser {
	return p.parser
}
