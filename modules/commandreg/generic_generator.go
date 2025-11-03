package commandreg

import (
	"fmt"
	"strings"

)

// GenericGenerator generates framework-agnostic CLI code
type GenericGenerator struct{}

// NewGenericGenerator creates a new generic generator
func NewGenericGenerator() *GenericGenerator {
	return &GenericGenerator{}
}

// GenerateCommand generates generic command code
func (g *GenericGenerator) GenerateCommand(cmd *Command) (string, error) {
	if cmd == nil {
		return "", fmt.Errorf("command cannot be nil")
	}

	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("// Command: %s\n", cmd.Name))
	sb.WriteString(fmt.Sprintf("// Description: %s\n", cmd.Description))
	if len(cmd.Aliases) > 0 {
		sb.WriteString(fmt.Sprintf("// Aliases: %s\n", strings.Join(cmd.Aliases, ", ")))
	}
	sb.WriteString(fmt.Sprintf("func %sCommand() {\n", toCamelCase(cmd.Name)))
	sb.WriteString("\t// TODO: Implement command logic\n")
	sb.WriteString("}\n")

	return sb.String(), nil
}

// GenerateFlags generates generic flag code
func (g *GenericGenerator) GenerateFlags(cmdName string, flags []*Flag) (string, error) {
	if len(flags) == 0 {
		return "", nil
	}

	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("// Flags for %s command\n", cmdName))
	for _, flag := range flags {
		sb.WriteString(fmt.Sprintf("// --%s (-%s): %s\n", flag.Name, flag.Short, flag.Description))
	}

	return sb.String(), nil
}

// GenerateSubcommands generates generic subcommand code
func (g *GenericGenerator) GenerateSubcommands(parentName string, cmds []*Command) (string, error) {
	if len(cmds) == 0 {
		return "", nil
	}

	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("// Subcommands for %s\n", parentName))
	for _, cmd := range cmds {
		sb.WriteString(fmt.Sprintf("// - %s: %s\n", cmd.Name, cmd.Description))
	}

	return sb.String(), nil
}

// GenerateInit generates generic init code
func (g *GenericGenerator) GenerateInit(rootCmd string, commands []*Command) (string, error) {
	return "// Generic framework - no init needed\n", nil
}

// GenerateRoot generates generic root command
func (g *GenericGenerator) GenerateRoot() (string, error) {
	return "// Generic framework - no root command\n", nil
}

// GetImports returns generic imports (none)
func (g *GenericGenerator) GetImports() []string {
	return []string{}
}

// GetFrameworkName returns framework name
func (g *GenericGenerator) GetFrameworkName() string {
	return "generic"
}
