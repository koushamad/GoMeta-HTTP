package plugins

import (
	"fmt"

	"github.com/kousha/gometa/core"
)

// TestTransformerPlugin is a simple transformation plugin for E2E testing
type TestTransformerPlugin struct{}

func NewTestTransformerPlugin() *TestTransformerPlugin {
	return &TestTransformerPlugin{}
}

func (p *TestTransformerPlugin) Name() string {
	return "test_transformer"
}

func (p *TestTransformerPlugin) DependsOn() []string {
	return []string{"parser", "test_validator"}
}

func (p *TestTransformerPlugin) Priority() core.ModulePriority {
	return core.PriorityLow
}

func (p *TestTransformerPlugin) Init(ctx *core.Context) error {
	ctx.Logger.Info("Initializing test transformer plugin")
	return nil
}

func (p *TestTransformerPlugin) Process(ctx *core.Context) error {
	ctx.Logger.Info("Processing test transformer plugin")

	// Get validated data from context
	data, ok := ctx.Get("test_validator.output")
	if !ok {
		return fmt.Errorf("test_validator output not found in context")
	}

	// Simple transformation: add metadata
	transformed := map[string]interface{}{
		"original":    data,
		"transformed": true,
		"plugin":      "test_transformer",
	}

	// Store transformed result
	ctx.Set("test_transformer.output", transformed)

	ctx.EventBus.Publish("test_transformer.complete", transformed)
	return nil
}

func (p *TestTransformerPlugin) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Shutting down test transformer plugin")
	return nil
}
