package commandreg

import (
	"bytes"
	"fmt"
	"text/template"

)

// CobraGenerator generates spf13/cobra code
type CobraGenerator struct {
	templates map[string]*template.Template
}

// NewCobraGenerator creates a new Cobra generator
func NewCobraGenerator() *CobraGenerator {
	g := &CobraGenerator{
		templates: make(map[string]*template.Template),
	}
	g.loadTemplates()
	return g
}

// loadTemplates loads all Cobra templates
func (g *CobraGenerator) loadTemplates() {
	funcMap := template.FuncMap{
		"toCamelCase":      toCamelCase,
		"toLowerCamelCase": toLowerCamelCase,
		"escapeString":     escapeString,
		"joinStrings":      joinStrings,
		"flagTypeMethod":   g.flagTypeMethod,
		"flagDefaultValue": g.flagDefaultValue,
	}

	g.templates["command"] = template.Must(template.New("command").Funcs(funcMap).Parse(cobraCommandTemplate))
	g.templates["flags"] = template.Must(template.New("flags").Funcs(funcMap).Parse(cobraFlagsTemplate))
	g.templates["subcommands"] = template.Must(template.New("subcommands").Funcs(funcMap).Parse(cobraSubcommandsTemplate))
	g.templates["init"] = template.Must(template.New("init").Funcs(funcMap).Parse(cobraInitTemplate))
	g.templates["root"] = template.Must(template.New("root").Funcs(funcMap).Parse(cobraRootTemplate))
}

// GenerateCommand generates Cobra command code
func (g *CobraGenerator) GenerateCommand(cmd *Command) (string, error) {
	if cmd == nil {
		return "", fmt.Errorf("command cannot be nil")
	}

	var buf bytes.Buffer

	data := map[string]interface{}{
		"Name":     cmd.Name,
		"VarName":  toLowerCamelCase(cmd.Name) + "Cmd",
		"Use":      cmd.Name,
		"Short":    cmd.Description,
		"Long":     cmd.Description,
		"Aliases":  cmd.Aliases,
		"Examples": cmd.Examples,
		"Hidden":   cmd.Hidden,
		"FuncName": "handle" + toCamelCase(cmd.Name) + "Command",
	}

	if err := g.templates["command"].Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute command template: %w", err)
	}

	return buf.String(), nil
}

// GenerateFlags generates Cobra flag code
func (g *CobraGenerator) GenerateFlags(cmdName string, flags []*Flag) (string, error) {
	if len(flags) == 0 {
		return "", nil
	}

	var buf bytes.Buffer

	data := map[string]interface{}{
		"VarName": toLowerCamelCase(cmdName) + "Cmd",
		"Flags":   flags,
	}

	if err := g.templates["flags"].Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute flags template: %w", err)
	}

	return buf.String(), nil
}

// GenerateSubcommands generates subcommand registration code
func (g *CobraGenerator) GenerateSubcommands(parentName string, cmds []*Command) (string, error) {
	if len(cmds) == 0 {
		return "", nil
	}

	var buf bytes.Buffer

	data := map[string]interface{}{
		"ParentVarName": toLowerCamelCase(parentName) + "Cmd",
		"Subcommands":   cmds,
	}

	if err := g.templates["subcommands"].Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute subcommands template: %w", err)
	}

	return buf.String(), nil
}

// GenerateInit generates init() function
func (g *CobraGenerator) GenerateInit(rootCmd string, commands []*Command) (string, error) {
	if len(commands) == 0 {
		return "", nil
	}

	var buf bytes.Buffer

	data := map[string]interface{}{
		"RootVarName": rootCmd,
		"Commands":    commands,
	}

	if err := g.templates["init"].Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute init template: %w", err)
	}

	return buf.String(), nil
}

// GenerateRoot generates root command
func (g *CobraGenerator) GenerateRoot() (string, error) {
	var buf bytes.Buffer

	if err := g.templates["root"].Execute(&buf, nil); err != nil {
		return "", fmt.Errorf("failed to execute root template: %w", err)
	}

	return buf.String(), nil
}

// GetImports returns Cobra imports
func (g *CobraGenerator) GetImports() []string {
	return []string{
		"github.com/spf13/cobra",
	}
}

// GetFrameworkName returns framework name
func (g *CobraGenerator) GetFrameworkName() string {
	return "cobra"
}

// flagTypeMethod returns the Cobra Flags method for a flag type
func (g *CobraGenerator) flagTypeMethod(flagType FlagType) string {
	switch flagType {
	case FlagTypeString:
		return "StringP"
	case FlagTypeInt:
		return "IntP"
	case FlagTypeInt64:
		return "Int64P"
	case FlagTypeBool:
		return "BoolP"
	case FlagTypeFloat64:
		return "Float64P"
	case FlagTypeStringSlice:
		return "StringSliceP"
	case FlagTypeIntSlice:
		return "IntSliceP"
	case FlagTypeDuration:
		return "DurationP"
	default:
		return "StringP" // Default to string
	}
}

// flagDefaultValue returns the default value for a flag type
func (g *CobraGenerator) flagDefaultValue(flag *Flag) string {
	if flag.Default != "" {
		// Use provided default
		switch flag.Type {
		case FlagTypeString:
			return `"` + escapeString(flag.Default) + `"`
		case FlagTypeBool:
			return flag.Default
		case FlagTypeStringSlice, FlagTypeIntSlice:
			return "nil"
		default:
			return flag.Default
		}
	}

	// Zero values
	switch flag.Type {
	case FlagTypeString:
		return `""`
	case FlagTypeInt, FlagTypeInt64, FlagTypeFloat64:
		return "0"
	case FlagTypeBool:
		return "false"
	case FlagTypeStringSlice, FlagTypeIntSlice:
		return "nil"
	case FlagTypeDuration:
		return "0"
	default:
		return `""`
	}
}

// Templates
const cobraCommandTemplate = `var {{.VarName}} = &cobra.Command{
	Use:   "{{.Use}}",
	Short: "{{escapeString .Short}}",
	Long:  "{{escapeString .Long}}",
{{- if .Aliases}}
	Aliases: []string{ {{joinStrings .Aliases}} },
{{- end}}
{{- if .Examples}}
	Example: ` + "`" + `{{range .Examples}}{{.}}
{{end}}` + "`" + `,
{{- end}}
{{- if .Hidden}}
	Hidden: true,
{{- end}}
	Run: func(cmd *cobra.Command, args []string) {
		{{.FuncName}}(cmd, args)
	},
}
`

const cobraFlagsTemplate = `func init() {
{{- range .Flags}}
	{{$.VarName}}.Flags().{{flagTypeMethod .Type}}("{{.Name}}", "{{.Short}}", {{flagDefaultValue .}}, "{{escapeString .Description}}")
{{- if .Required}}
	{{$.VarName}}.MarkFlagRequired("{{.Name}}")
{{- end}}
{{- if .EnvVar}}
	// Environment variable binding: {{.EnvVar}}
{{- end}}
{{- end}}
}
`

const cobraSubcommandsTemplate = `func init() {
{{- range .Subcommands}}
	{{$.ParentVarName}}.AddCommand({{toLowerCamelCase .Name}}Cmd)
{{- end}}
}
`

const cobraInitTemplate = `func init() {
{{- range .Commands}}
	{{$.RootVarName}}.AddCommand({{toLowerCamelCase .Name}}Cmd)
{{- end}}
}
`

const cobraRootTemplate = `var rootCmd = &cobra.Command{
	Use:   "app",
	Short: "Application CLI",
	Long:  "Application command-line interface",
}
`
