package plugins

import (
	"fmt"

	"github.com/kousha/gometa/core"
)

// TestValidatorPlugin is a simple validation plugin for E2E testing
type TestValidatorPlugin struct{}

func NewTestValidatorPlugin() *TestValidatorPlugin {
	return &TestValidatorPlugin{}
}

func (p *TestValidatorPlugin) Name() string {
	return "test_validator"
}

func (p *TestValidatorPlugin) DependsOn() []string {
	return []string{"parser"}
}

func (p *TestValidatorPlugin) Priority() core.ModulePriority {
	return core.PriorityNormal
}

func (p *TestValidatorPlugin) Init(ctx *core.Context) error {
	ctx.Logger.Info("Initializing test validator plugin")
	return nil
}

func (p *TestValidatorPlugin) Process(ctx *core.Context) error {
	ctx.Logger.Info("Processing test validator plugin")

	// Get parsed data from context
	data, ok := ctx.Get("parser.output")
	if !ok {
		return fmt.Errorf("parser output not found in context")
	}

	// Simple validation: ensure data is not nil
	if data == nil {
		return fmt.Errorf("validation failed: parser output is nil")
	}

	// Store validation result
	ctx.Set("test_validator.output", map[string]interface{}{
		"validated": true,
		"plugin":    "test_validator",
	})

	ctx.EventBus.Publish("test_validator.complete", true)
	return nil
}

func (p *TestValidatorPlugin) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Shutting down test validator plugin")
	return nil
}
