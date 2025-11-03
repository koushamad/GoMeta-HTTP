package commandreg

import (
	"bytes"
	"fmt"
	"text/template"
)

// ActionType represents the type of action
type ActionType string

const (
	// ActionTypeCRUD represents CRUD actions (list, create, read, update, delete)
	ActionTypeCRUD ActionType = "crud"
	// ActionTypeCustom represents custom actions with handler functions
	ActionTypeCustom ActionType = "custom"
)

// Action represents a command action configuration
type Action struct {
	Name    string     // Action name (e.g., "list", "create")
	Type    ActionType // Action type (crud, custom)
	Handler string     // Handler function name for custom actions
}

// ActionMapper generates action handler code
type ActionMapper struct {
	templates map[string]*template.Template
}

// NewActionMapper creates a new action mapper
func NewActionMapper() *ActionMapper {
	m := &ActionMapper{
		templates: make(map[string]*template.Template),
	}
	m.loadTemplates()
	return m
}

// loadTemplates loads action templates
func (m *ActionMapper) loadTemplates() {
	funcMap := template.FuncMap{
		"toCamelCase": toCamelCase,
	}

	m.templates["crud_list"] = template.Must(template.New("crud_list").Funcs(funcMap).Parse(crudListTemplate))
	m.templates["crud_create"] = template.Must(template.New("crud_create").Funcs(funcMap).Parse(crudCreateTemplate))
	m.templates["crud_read"] = template.Must(template.New("crud_read").Funcs(funcMap).Parse(crudReadTemplate))
	m.templates["crud_update"] = template.Must(template.New("crud_update").Funcs(funcMap).Parse(crudUpdateTemplate))
	m.templates["crud_delete"] = template.Must(template.New("crud_delete").Funcs(funcMap).Parse(crudDeleteTemplate))
	m.templates["custom"] = template.Must(template.New("custom").Funcs(funcMap).Parse(customActionTemplate))
	m.templates["empty"] = template.Must(template.New("empty").Funcs(funcMap).Parse(emptyHandlerTemplate))
}

// GenerateAction generates action handler code
func (m *ActionMapper) GenerateAction(action *Action, commandName string) string {
	if action == nil {
		return m.generateEmptyHandler(commandName)
	}

	var buf bytes.Buffer

	data := map[string]interface{}{
		"CommandName": commandName,
		"FuncName":    "handle" + toCamelCase(commandName) + "Command",
		"ActionName":  action.Name,
	}

	var tmpl *template.Template
	switch action.Type {
	case ActionTypeCRUD:
		switch action.Name {
		case "list":
			tmpl = m.templates["crud_list"]
		case "create":
			tmpl = m.templates["crud_create"]
		case "read":
			tmpl = m.templates["crud_read"]
		case "update":
			tmpl = m.templates["crud_update"]
		case "delete":
			tmpl = m.templates["crud_delete"]
		default:
			return m.generateEmptyHandler(commandName)
		}
	case ActionTypeCustom:
		data["Handler"] = action.Handler
		tmpl = m.templates["custom"]
	default:
		return m.generateEmptyHandler(commandName)
	}

	if tmpl == nil {
		return m.generateEmptyHandler(commandName)
	}

	if err := tmpl.Execute(&buf, data); err != nil {
		return m.generateEmptyHandler(commandName)
	}

	return buf.String()
}

// generateEmptyHandler generates a no-op handler
func (m *ActionMapper) generateEmptyHandler(commandName string) string {
	var buf bytes.Buffer

	data := map[string]interface{}{
		"CommandName": commandName,
		"FuncName":    "handle" + toCamelCase(commandName) + "Command",
	}

	if err := m.templates["empty"].Execute(&buf, data); err != nil {
		return fmt.Sprintf(`func handle%sCommand(cmd *cobra.Command, args []string) {
	// TODO: Implement %s command handler
}
`, toCamelCase(commandName), commandName)
	}

	return buf.String()
}

// Action templates
const crudListTemplate = `func {{.FuncName}}(cmd *cobra.Command, args []string) {
	// List all {{.CommandName}} items
	// TODO: Implement list logic
	fmt.Println("Listing {{.CommandName}}...")
}
`

const crudCreateTemplate = `func {{.FuncName}}(cmd *cobra.Command, args []string) {
	// Create new {{.CommandName}} item
	// TODO: Implement create logic
	fmt.Println("Creating {{.CommandName}}...")
}
`

const crudReadTemplate = `func {{.FuncName}}(cmd *cobra.Command, args []string) {
	// Read {{.CommandName}} item
	// TODO: Implement read logic
	fmt.Println("Reading {{.CommandName}}...")
}
`

const crudUpdateTemplate = `func {{.FuncName}}(cmd *cobra.Command, args []string) {
	// Update {{.CommandName}} item
	// TODO: Implement update logic
	fmt.Println("Updating {{.CommandName}}...")
}
`

const crudDeleteTemplate = `func {{.FuncName}}(cmd *cobra.Command, args []string) {
	// Delete {{.CommandName}} item
	// TODO: Implement delete logic
	fmt.Println("Deleting {{.CommandName}}...")
}
`

const customActionTemplate = `func {{.FuncName}}(cmd *cobra.Command, args []string) {
	// Custom action: {{.Handler}}
	// TODO: Call custom handler
	{{.Handler}}(cmd, args)
}
`

const emptyHandlerTemplate = `func {{.FuncName}}(cmd *cobra.Command, args []string) {
	// TODO: Implement {{.CommandName}} command handler
	fmt.Println("Executing {{.CommandName}} command...")
}
`
