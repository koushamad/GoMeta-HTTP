package cli

import (
	"fmt"
	"time"

	"github.com/kousha/gometa/modules/parser"
)

// GenerateCommand generates a Command from enriched struct and CLI annotations
func GenerateCommand(enrichedStruct *parser.EnrichedStruct, annotations *CLIAnnotations, config *CLIConfig) (*Command, error) {
	if enrichedStruct == nil {
		return nil, fmt.Errorf("enriched struct cannot be nil")
	}

	if annotations == nil {
		return nil, fmt.Errorf("annotations cannot be nil")
	}

	// Note: config parameter is accepted for future extensibility but not currently used

	// Validate annotations
	if err := ValidateAnnotations(annotations); err != nil {
		return nil, fmt.Errorf("annotation validation failed: %w", err)
	}

	// Create command
	command := &Command{
		Name:        annotations.CommandName,
		Description: annotations.Description,
		Usage:       annotations.Usage,
		Examples:    annotations.Examples,
		Aliases:     annotations.Aliases,
		Category:    annotations.Category,
		Hidden:      annotations.Hidden,
		Parent:      annotations.ParentCommand,
		Action:      annotations.Action,
		Source:      enrichedStruct.StructDefinition.Name,
		CreatedAt:   time.Now(),
		Flags:       make([]*Flag, 0),
		Subcommands: make(map[string]*Command),
	}

	// Generate flags from field annotations
	for _, field := range enrichedStruct.StructDefinition.Fields {
		if field == nil {
			continue
		}

		flagAnnotation, ok := annotations.FlagAnnotations[field.Name]
		if !ok {
			// No CLI flag annotation for this field
			continue
		}

		flag, err := generateFlag(field, flagAnnotation)
		if err != nil {
			return nil, fmt.Errorf("failed to generate flag for field %s: %w", field.Name, err)
		}

		command.Flags = append(command.Flags, flag)
	}

	return command, nil
}

// generateFlag generates a Flag from a struct field and flag annotation
func generateFlag(field *parser.FieldDefinition, annotation *FlagAnnotation) (*Flag, error) {
	if field == nil {
		return nil, fmt.Errorf("field cannot be nil")
	}

	if annotation == nil {
		return nil, fmt.Errorf("flag annotation cannot be nil")
	}

	// Validate flag annotation
	if err := validateFlagAnnotation(field.Name, annotation); err != nil {
		return nil, err
	}

	// Determine flag type
	flagType := FlagType(annotation.Type)
	if annotation.Type == "" {
		// Infer from field type
		inferredType := inferFlagType(field.Type)
		flagType = FlagType(inferredType)
	}

	flag := &Flag{
		Name:        annotation.Name,
		Short:       annotation.Short,
		Description: annotation.Description,
		Type:        flagType,
		Required:    annotation.Required,
		Default:     annotation.Default,
		Validation:  annotation.Validation,
		EnvVar:      annotation.EnvVar,
		Hidden:      annotation.Hidden,
		Field:       field.Name,
	}

	return flag, nil
}

// BuildCommandHierarchy builds a hierarchical command tree from flat command list
func BuildCommandHierarchy(commands map[string]*Command) (map[string]*Command, error) {
	if commands == nil {
		return nil, fmt.Errorf("commands map cannot be nil")
	}

	// Root commands (commands with no parent)
	rootCommands := make(map[string]*Command)

	// First pass: identify root commands
	for name, cmd := range commands {
		if cmd.Parent == "" {
			rootCommands[name] = cmd
		}
	}

	// Second pass: attach subcommands to parents
	for _, cmd := range commands {
		if cmd.Parent == "" {
			// Already added to root
			continue
		}

		// Find parent command
		parent, ok := commands[cmd.Parent]
		if !ok {
			return nil, fmt.Errorf("parent command %s not found for subcommand %s", cmd.Parent, cmd.Name)
		}

		// Add to parent's subcommands
		if parent.Subcommands == nil {
			parent.Subcommands = make(map[string]*Command)
		}
		parent.Subcommands[cmd.Name] = cmd
	}

	// Validate no circular dependencies
	if err := validateCommandHierarchy(rootCommands); err != nil {
		return nil, fmt.Errorf("command hierarchy validation failed: %w", err)
	}

	return rootCommands, nil
}

// validateCommandHierarchy validates the command hierarchy for circular dependencies
func validateCommandHierarchy(rootCommands map[string]*Command) error {
	visited := make(map[string]bool)

	var validateCommand func(cmd *Command, ancestors map[string]bool) error
	validateCommand = func(cmd *Command, ancestors map[string]bool) error {
		if cmd == nil {
			return nil
		}

		// Check for circular dependency
		if ancestors[cmd.Name] {
			return fmt.Errorf("circular dependency detected: command %s", cmd.Name)
		}

		// Mark as visited
		visited[cmd.Name] = true

		// Add to ancestors for this path
		ancestors[cmd.Name] = true

		// Validate subcommands
		for _, subcommand := range cmd.Subcommands {
			if err := validateCommand(subcommand, ancestors); err != nil {
				return err
			}
		}

		// Remove from ancestors after processing
		delete(ancestors, cmd.Name)

		return nil
	}

	// Validate each root command
	for _, rootCmd := range rootCommands {
		if err := validateCommand(rootCmd, make(map[string]bool)); err != nil {
			return err
		}
	}

	return nil
}

// MergeFlags merges flag lists, with priority given to the first list
func MergeFlags(flags1, flags2 []*Flag) []*Flag {
	if flags1 == nil && flags2 == nil {
		return nil
	}

	if flags1 == nil {
		return flags2
	}

	if flags2 == nil {
		return flags1
	}

	// Create map of flags from first list
	flagMap := make(map[string]*Flag)
	for _, flag := range flags1 {
		if flag != nil {
			flagMap[flag.Name] = flag
		}
	}

	// Add flags from second list if not already present
	for _, flag := range flags2 {
		if flag != nil {
			if _, exists := flagMap[flag.Name]; !exists {
				flagMap[flag.Name] = flag
			}
		}
	}

	// Convert map back to slice
	merged := make([]*Flag, 0, len(flagMap))
	for _, flag := range flagMap {
		merged = append(merged, flag)
	}

	return merged
}
