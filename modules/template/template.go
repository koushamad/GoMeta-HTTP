package template

import (
	"fmt"

	"github.com/kousha/gometa/core"
)

// TemplateModule is the template engine module
type TemplateModule struct {
	registry *Registry
	composer *Composer
}

// NewTemplateModule creates a new template module
func NewTemplateModule() *TemplateModule {
	registry := NewRegistry()
	return &TemplateModule{
		registry: registry,
		composer: NewComposer(registry),
	}
}

// Name returns the module name
func (m *TemplateModule) Name() string {
	return "template"
}

// DependsOn returns the names of modules this module depends on
func (m *TemplateModule) DependsOn() []string {
	return []string{"parser"} // Depends on parser for struct metadata
}

// Priority returns the execution priority for this module.
// Template is a core module with high priority.
func (m *TemplateModule) Priority() int {
	return core.PriorityHigh
}

// Init initializes the template module
func (m *TemplateModule) Init(ctx *core.Context) error {
	ctx.Logger.Info("Initializing template module", "module", "template")

	// Register built-in templates
	if err := RegisterBuiltinTemplates(m.registry); err != nil {
		ctx.Logger.Error("Failed to register built-in templates", "error", err)
		return fmt.Errorf("failed to register built-in templates: %w", err)
	}

	ctx.Logger.Info("Registered built-in templates",
		"count", m.registry.Count(),
		"categories", m.registry.Categories())

	// Load templates from filesystem if templates path is configured
	if ctx.Config.Paths.Templates != "" {
		ctx.Logger.Info("Loading templates from directory", "directory", ctx.Config.Paths.Templates)
		if err := m.registry.LoadFromDirectory(ctx.Config.Paths.Templates); err != nil {
			ctx.Logger.Warn("Failed to load templates from directory", "error", err, "directory", ctx.Config.Paths.Templates)
			// Don't fail - just log warning and continue with built-in templates
		} else {
			ctx.Logger.Info("Loaded templates from directory",
				"directory", ctx.Config.Paths.Templates,
				"total_count", m.registry.Count())
		}
	}

	// Store registry and composer in context for other modules
	ctx.Set("template.registry", m.registry)
	ctx.Set("template.composer", m.composer)
	ctx.Set("template.engine", m.registry.engine)

	return nil
}

// Process executes the template module's main functionality
func (m *TemplateModule) Process(ctx *core.Context) error {
	ctx.Logger.Info("Processing template module", "module", "template")

	// Publish before.template event
	ctx.EventBus.Publish("before.template", m.Name(), map[string]interface{}{
		"template_count": m.registry.Count(),
		"categories":     m.registry.Categories(),
	})

	// Get parser output (struct metadata)
	structMetadata, ok := ctx.Get("parser.struct_metadata")
	if !ok {
		ctx.Logger.Warn("Parser struct metadata not found, skipping template processing")
		return nil
	}

	ctx.Logger.Info("Found parser output", "type", fmt.Sprintf("%T", structMetadata))

	// Store template statistics
	stats := map[string]interface{}{
		"total_templates": m.registry.Count(),
		"categories":      m.registry.Categories(),
		"templates":       m.registry.List(),
	}

	ctx.Set("template.stats", stats)

	// Publish after.template event
	ctx.EventBus.Publish("after.template", m.Name(), map[string]interface{}{
		"stats":          stats,
		"templates":      m.registry.List(),
		"category_count": len(m.registry.Categories()),
	})

	ctx.Logger.Info("Template module processing complete",
		"total_templates", m.registry.Count(),
		"categories", len(m.registry.Categories()))

	return nil
}

// Shutdown performs cleanup
func (m *TemplateModule) Shutdown(ctx *core.Context) error {
	ctx.Logger.Info("Shutting down template module", "module", "template")

	// Clear registry
	m.registry.Clear()

	return nil
}

// GetRegistry returns the template registry
func (m *TemplateModule) GetRegistry() *Registry {
	return m.registry
}

// GetComposer returns the template composer
func (m *TemplateModule) GetComposer() *Composer {
	return m.composer
}
