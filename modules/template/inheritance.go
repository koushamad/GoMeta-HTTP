package template

import (
	"fmt"
	"strings"

	"github.com/kousha/gometa/errors"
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
		return errors.NewInvalidInput("template name", "cannot be empty").
			WithModule("template").
			WithOperation("ComposeTemplate")
	}
	if base == "" {
		return errors.NewInvalidInput("base template name", "cannot be empty").
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("ComposeTemplate")
	}

	// Get base template
	baseContent, err := c.registry.Get(base)
	if err != nil {
		return errors.WrapInternal(err, "failed to get base template").
			WithContext("base_template", base).
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("ComposeTemplate")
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
		return errors.WrapInternal(err, "failed to register composed template").
			WithContext("template_name", name).
			WithContext("base_template", base).
			WithModule("template").
			WithOperation("ComposeTemplate")
	}

	return nil
}

// ExtendTemplate extends a base template by overriding specific blocks
func (c *Composer) ExtendTemplate(childName, parentName string, overrides map[string]string) error {
	if childName == "" {
		return errors.NewInvalidInput("child template name", "cannot be empty").
			WithModule("template").
			WithOperation("ExtendTemplate")
	}
	if parentName == "" {
		return errors.NewInvalidInput("parent template name", "cannot be empty").
			WithContext("child_template", childName).
			WithModule("template").
			WithOperation("ExtendTemplate")
	}

	// Check if parent exists
	if !c.registry.Exists(parentName) {
		return errors.NewNotFound("parent template", parentName).
			WithContext("child_template", childName).
			WithModule("template").
			WithOperation("ExtendTemplate")
	}

	// Get parent content
	parentContent, err := c.registry.Get(parentName)
	if err != nil {
		return errors.WrapInternal(err, "failed to get parent template").
			WithContext("parent_template", parentName).
			WithContext("child_template", childName).
			WithModule("template").
			WithOperation("ExtendTemplate")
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
		return errors.WrapInternal(err, "failed to register extended template").
			WithContext("child_template", childName).
			WithContext("parent_template", parentName).
			WithModule("template").
			WithOperation("ExtendTemplate")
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
		return errors.NewInvalidInput("template name", "cannot be empty").
			WithModule("template").
			WithOperation("CreateBaseTemplate")
	}
	if len(blocks) == 0 {
		return errors.NewInvalidInput("blocks", "cannot be empty").
			WithContext("template_name", name).
			WithModule("template").
			WithOperation("CreateBaseTemplate")
	}

	var sb strings.Builder

	// Define all blocks
	for blockName, defaultContent := range blocks {
		sb.WriteString(DefineBlock(blockName, defaultContent))
		sb.WriteString("\n")
	}

	// Register the base template
	if err := c.registry.Register(name, sb.String()); err != nil {
		return errors.WrapInternal(err, "failed to register base template").
			WithContext("template_name", name).
			WithContext("block_count", len(blocks)).
			WithModule("template").
			WithOperation("CreateBaseTemplate")
	}

	return nil
}

// IncludePartial creates a partial template that can be included in other templates
func (c *Composer) IncludePartial(name, content string) error {
	if name == "" {
		return errors.NewInvalidInput("partial name", "cannot be empty").
			WithModule("template").
			WithOperation("IncludePartial")
	}
	if content == "" {
		return errors.NewInvalidInput("partial content", "cannot be empty").
			WithContext("partial_name", name).
			WithModule("template").
			WithOperation("IncludePartial")
	}

	// Create a defined block for the partial
	partialTemplate := DefineBlock(name, content)

	// Register as a partial
	partialName := fmt.Sprintf("partial_%s", name)
	if err := c.registry.Register(partialName, partialTemplate); err != nil {
		return errors.WrapInternal(err, "failed to register partial").
			WithContext("partial_name", name).
			WithModule("template").
			WithOperation("IncludePartial")
	}

	return nil
}

// CreateLayout creates a layout template with placeholders
func (c *Composer) CreateLayout(name string, layout string, placeholders []string) error {
	if name == "" {
		return errors.NewInvalidInput("layout name", "cannot be empty").
			WithModule("template").
			WithOperation("CreateLayout")
	}
	if layout == "" {
		return errors.NewInvalidInput("layout content", "cannot be empty").
			WithContext("layout_name", name).
			WithModule("template").
			WithOperation("CreateLayout")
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
		return errors.WrapInternal(err, "failed to register layout").
			WithContext("layout_name", name).
			WithContext("placeholder_count", len(placeholders)).
			WithModule("template").
			WithOperation("CreateLayout")
	}

	return nil
}

// MergeTemplates merges multiple templates into a single template
func (c *Composer) MergeTemplates(name string, templateNames []string) error {
	if name == "" {
		return errors.NewInvalidInput("merged template name", "cannot be empty").
			WithModule("template").
			WithOperation("MergeTemplates")
	}
	if len(templateNames) == 0 {
		return errors.NewInvalidInput("template names", "cannot be empty").
			WithContext("merged_template_name", name).
			WithModule("template").
			WithOperation("MergeTemplates")
	}

	var sb strings.Builder

	for _, tmplName := range templateNames {
		content, err := c.registry.Get(tmplName)
		if err != nil {
			return errors.WrapInternal(err, "failed to get template for merge").
				WithContext("template_name", tmplName).
				WithContext("merged_template_name", name).
				WithModule("template").
				WithOperation("MergeTemplates")
		}
		sb.WriteString(content)
		sb.WriteString("\n")
	}

	// Register merged template
	if err := c.registry.Register(name, sb.String()); err != nil {
		return errors.WrapInternal(err, "failed to register merged template").
			WithContext("template_name", name).
			WithContext("source_count", len(templateNames)).
			WithModule("template").
			WithOperation("MergeTemplates")
	}

	return nil
}

// WrapTemplate wraps a template with prefix and suffix content
func (c *Composer) WrapTemplate(name string, templateName string, prefix string, suffix string) error {
	if name == "" {
		return errors.NewInvalidInput("wrapped template name", "cannot be empty").
			WithModule("template").
			WithOperation("WrapTemplate")
	}
	if templateName == "" {
		return errors.NewInvalidInput("template name", "cannot be empty").
			WithContext("wrapped_template", name).
			WithModule("template").
			WithOperation("WrapTemplate")
	}

	content, err := c.registry.Get(templateName)
	if err != nil {
		return errors.WrapInternal(err, "failed to get template").
			WithContext("template_name", templateName).
			WithContext("wrapped_template", name).
			WithModule("template").
			WithOperation("WrapTemplate")
	}

	wrappedContent := prefix + "\n" + content + "\n" + suffix

	// Register wrapped template
	if err := c.registry.Register(name, wrappedContent); err != nil {
		return errors.WrapInternal(err, "failed to register wrapped template").
			WithContext("wrapped_template", name).
			WithContext("source_template", templateName).
			WithModule("template").
			WithOperation("WrapTemplate")
	}

	return nil
}
