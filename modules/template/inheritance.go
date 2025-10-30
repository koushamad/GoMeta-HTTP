package template

import (
	"fmt"
	"strings"
)

// Composer handles template composition and inheritance
type Composer struct {
	registry *Registry
}

// NewComposer creates a new template composer
func NewComposer(registry *Registry) *Composer {
	return &Composer{
		registry: registry,
	}
}

// ComposeTemplate composes a template by combining base and child templates
// This uses Go's built-in {{define}} and {{template}} for composition
func (c *Composer) ComposeTemplate(name string, base string, blocks map[string]string) error {
	if name == "" {
		return fmt.Errorf("template name cannot be empty")
	}
	if base == "" {
		return fmt.Errorf("base template name cannot be empty")
	}

	// Get base template
	baseContent, err := c.registry.Get(base)
	if err != nil {
		return fmt.Errorf("failed to get base template '%s': %w", base, err)
	}

	// Build composed template
	var sb strings.Builder

	// Write block definitions first
	for blockName, blockContent := range blocks {
		sb.WriteString(fmt.Sprintf("{{define \"%s\"}}%s{{end}}\n", blockName, blockContent))
	}

	// Write base template content
	sb.WriteString(baseContent)

	// Register the composed template
	if err := c.registry.Register(name, sb.String()); err != nil {
		return fmt.Errorf("failed to register composed template '%s': %w", name, err)
	}

	return nil
}

// ExtendTemplate extends a base template by overriding specific blocks
func (c *Composer) ExtendTemplate(childName, parentName string, overrides map[string]string) error {
	if childName == "" {
		return fmt.Errorf("child template name cannot be empty")
	}
	if parentName == "" {
		return fmt.Errorf("parent template name cannot be empty")
	}

	// Check if parent exists
	if !c.registry.Exists(parentName) {
		return fmt.Errorf("parent template '%s' not found", parentName)
	}

	// Get parent content
	parentContent, err := c.registry.Get(parentName)
	if err != nil {
		return fmt.Errorf("failed to get parent template '%s': %w", parentName, err)
	}

	// Build extended template
	var sb strings.Builder

	// Write override blocks first
	for blockName, blockContent := range overrides {
		sb.WriteString(fmt.Sprintf("{{define \"%s\"}}%s{{end}}\n", blockName, blockContent))
	}

	// Write parent content
	sb.WriteString(parentContent)

	// Register the extended template
	if err := c.registry.Register(childName, sb.String()); err != nil {
		return fmt.Errorf("failed to register extended template '%s': %w", childName, err)
	}

	return nil
}

// DefineBlock creates a template block that can be overridden
func DefineBlock(name, content string) string {
	return fmt.Sprintf("{{define \"%s\"}}%s{{end}}", name, content)
}

// UseBlock references a template block
func UseBlock(name string) string {
	return fmt.Sprintf("{{template \"%s\" .}}", name)
}

// CreateBaseTemplate creates a base template with named blocks
func (c *Composer) CreateBaseTemplate(name string, blocks map[string]string) error {
	if name == "" {
		return fmt.Errorf("template name cannot be empty")
	}
	if blocks == nil || len(blocks) == 0 {
		return fmt.Errorf("blocks cannot be empty")
	}

	var sb strings.Builder

	// Define all blocks
	for blockName, defaultContent := range blocks {
		sb.WriteString(DefineBlock(blockName, defaultContent))
		sb.WriteString("\n")
	}

	// Register the base template
	if err := c.registry.Register(name, sb.String()); err != nil {
		return fmt.Errorf("failed to register base template '%s': %w", name, err)
	}

	return nil
}

// IncludePartial creates a partial template that can be included in other templates
func (c *Composer) IncludePartial(name, content string) error {
	if name == "" {
		return fmt.Errorf("partial name cannot be empty")
	}
	if content == "" {
		return fmt.Errorf("partial content cannot be empty")
	}

	// Create a defined block for the partial
	partialTemplate := DefineBlock(name, content)

	// Register as a partial
	partialName := fmt.Sprintf("partial_%s", name)
	if err := c.registry.Register(partialName, partialTemplate); err != nil {
		return fmt.Errorf("failed to register partial '%s': %w", name, err)
	}

	return nil
}

// CreateLayout creates a layout template with placeholders
func (c *Composer) CreateLayout(name string, layout string, placeholders []string) error {
	if name == "" {
		return fmt.Errorf("layout name cannot be empty")
	}
	if layout == "" {
		return fmt.Errorf("layout content cannot be empty")
	}

	var sb strings.Builder
	sb.WriteString(layout)
	sb.WriteString("\n")

	// Add default empty blocks for placeholders
	for _, placeholder := range placeholders {
		sb.WriteString(DefineBlock(placeholder, ""))
		sb.WriteString("\n")
	}

	// Register the layout
	if err := c.registry.Register(name, sb.String()); err != nil {
		return fmt.Errorf("failed to register layout '%s': %w", name, err)
	}

	return nil
}

// MergeTemplates merges multiple templates into a single template
func (c *Composer) MergeTemplates(name string, templateNames []string) error {
	if name == "" {
		return fmt.Errorf("merged template name cannot be empty")
	}
	if len(templateNames) == 0 {
		return fmt.Errorf("template names cannot be empty")
	}

	var sb strings.Builder

	for _, tmplName := range templateNames {
		content, err := c.registry.Get(tmplName)
		if err != nil {
			return fmt.Errorf("failed to get template '%s': %w", tmplName, err)
		}
		sb.WriteString(content)
		sb.WriteString("\n")
	}

	// Register merged template
	if err := c.registry.Register(name, sb.String()); err != nil {
		return fmt.Errorf("failed to register merged template '%s': %w", name, err)
	}

	return nil
}

// WrapTemplate wraps a template with prefix and suffix content
func (c *Composer) WrapTemplate(name string, templateName string, prefix string, suffix string) error {
	if name == "" {
		return fmt.Errorf("wrapped template name cannot be empty")
	}
	if templateName == "" {
		return fmt.Errorf("template name cannot be empty")
	}

	content, err := c.registry.Get(templateName)
	if err != nil {
		return fmt.Errorf("failed to get template '%s': %w", templateName, err)
	}

	wrappedContent := prefix + "\n" + content + "\n" + suffix

	// Register wrapped template
	if err := c.registry.Register(name, wrappedContent); err != nil {
		return fmt.Errorf("failed to register wrapped template '%s': %w", name, err)
	}

	return nil
}
