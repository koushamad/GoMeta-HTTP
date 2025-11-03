package commandreg

import (
	"bytes"
	"fmt"
	"go/format"
	"strings"
	"text/template"

	"golang.org/x/tools/imports"
)

// Assembler assembles complete Go files from components
type Assembler struct {
	fileTemplate *template.Template
}

// NewAssembler creates a new code assembler
func NewAssembler() *Assembler {
	return &Assembler{
		fileTemplate: template.Must(template.New("file").Parse(fileTemplate)),
	}
}

// AssemblyInput contains components to assemble
type AssemblyInput struct {
	CommandCode     string    // Command definition code
	FlagsCode       string    // Flag definitions code
	SubcommandsCode string    // Subcommand registration code
	ActionCode      string    // Action handler code
	Imports         []string  // Import statements
	PackageName     string    // Package name
	Framework       Framework // Framework being used
}

// Assemble combines components into a complete file
func (a *Assembler) Assemble(input *AssemblyInput) string {
	var buf bytes.Buffer

	// Build imports string
	importsStr := a.buildImports(input.Imports)

	data := map[string]interface{}{
		"PackageName":     input.PackageName,
		"Imports":         importsStr,
		"CommandCode":     input.CommandCode,
		"FlagsCode":       input.FlagsCode,
		"SubcommandsCode": input.SubcommandsCode,
		"ActionCode":      input.ActionCode,
	}

	if err := a.fileTemplate.Execute(&buf, data); err != nil {
		return ""
	}

	return buf.String()
}

// buildImports creates import statement from import list
func (a *Assembler) buildImports(imports []string) string {
	if len(imports) == 0 {
		return ""
	}

	var sb strings.Builder
	for _, imp := range imports {
		sb.WriteString(fmt.Sprintf("\t\"%s\"\n", imp))
	}

	return sb.String()
}

// Format formats Go code with goimports
func (a *Assembler) Format(code string) (string, error) {
	// First pass: gofmt
	formatted, err := format.Source([]byte(code))
	if err != nil {
		return "", fmt.Errorf("gofmt failed: %w", err)
	}

	// Second pass: goimports
	options := &imports.Options{
		Comments:   true,
		TabIndent:  true,
		TabWidth:   4,
		FormatOnly: false,
	}

	result, err := imports.Process("", formatted, options)
	if err != nil {
		// Return gofmt result if goimports fails
		return string(formatted), fmt.Errorf("goimports failed (gofmt succeeded): %w", err)
	}

	return string(result), nil
}

// ValidateSyntax checks if code has valid Go syntax
func (a *Assembler) ValidateSyntax(code string) error {
	_, err := format.Source([]byte(code))
	if err != nil {
		return fmt.Errorf("invalid Go syntax: %w", err)
	}
	return nil
}

const fileTemplate = `package {{.PackageName}}

import (
{{.Imports}}
)

{{.CommandCode}}

{{.FlagsCode}}

{{.SubcommandsCode}}

{{.ActionCode}}
`
