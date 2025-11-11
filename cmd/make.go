package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// getTemplatePath returns the absolute path to a template file
func getTemplatePath(filename string) string {
	_, currentFile, _, _ := runtime.Caller(0)
	cmdDir := filepath.Dir(currentFile)
	goMetaRoot := filepath.Dir(cmdDir)
	return filepath.Join(goMetaRoot, "modules", "scaffold", "templates", filename)
}

var (
	appDescription string
	makeVerbose    bool
)

// makeCmd represents the make command
var makeCmd = &cobra.Command{
	Use:   "make",
	Short: "Generate individual files (application, model, handler, service, etc.)",
	Long: `Generate individual files like Laravel's artisan make commands.

Available subcommands:
  application - Create a new application
  model       - Create a new model file (interactive)

Examples:
  GoMeta make application api
  GoMeta make model User`,
}

// makeApplicationCmd creates a new application
var makeApplicationCmd = &cobra.Command{
	Use:   "application <name>",
	Short: "Create a new application",
	Long: `Create a new application with its own main.go and provider.

This command creates:
  - cmd/<app-name>/main.go         - Application entry point
  - cmd/<app-name>/provider/       - Application provider
  - app/pkg/provider/              - Shared provider library (first time only)
  - Registers the app in GoMeta.yaml

Examples:
  GoMeta make application api
  GoMeta make application admin --description "Admin panel"`,
	Args: cobra.ExactArgs(1),
	RunE: runMakeApplication,
}

// makeModelCmd creates a model file (interactive)
var makeModelCmd = &cobra.Command{
	Use:   "model <name>",
	Short: "Create a new model file (interactive)",
	Long: `Create a new model file with interactive field builder.

Example:
  GoMeta make model User
  GoMeta make model Post`,
	Args: cobra.ExactArgs(1),
	RunE: runMakeModel,
}

func init() {
	rootCmd.AddCommand(makeCmd)
	makeCmd.AddCommand(makeApplicationCmd)
	makeCmd.AddCommand(makeModelCmd)
	makeApplicationCmd.Flags().StringVarP(&appDescription, "description", "d", "", "Application description")
	makeApplicationCmd.Flags().BoolVarP(&makeVerbose, "verbose", "v", false, "Show verbose output")
	makeModelCmd.Flags().BoolVarP(&makeVerbose, "verbose", "v", false, "Show verbose output")
}

// Helper functions

func loadProjectConfig() (*core.Config, error) {
	config, err := config.LoadWithDefaults()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return config, nil
}

func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && 'A' <= r && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

func toPascalCase(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	if runes[0] >= 'a' && runes[0] <= 'z' {
		runes[0] = runes[0] - 32
	}
	return string(runes)
}

func getModelPath(config *core.Config, name string) string {
	snakeName := toSnakeCase(name)
	return filepath.Join(config.Paths.Models, snakeName+".go")
}

// Command implementations

type ModelField struct {
	Name         string
	Type         string
	JSONTag      string
	DBTag        string
	Required     bool
	ReadOnly     bool
	Hidden       bool
	Validation   string
	DBType       string
	Unique       bool
	Index        bool
	DefaultValue string
}

func runMakeApplication(cmd *cobra.Command, args []string) error {
	appName := args[0]

	config, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load config: %w (make sure you're in a GoMeta project directory)", err)
	}

	// Make commands always show messages (they're interactive)
	// Verbose flag is available for consistency but doesn't change behavior
	return createApplication(config, appName, true)
}

// createApplication creates a new application (shared by init and make commands)
func createApplication(config *core.Config, appName string, showMessages bool) error {
	// Check if app already exists
	for _, app := range config.Apps {
		if app.Name == appName {
			return fmt.Errorf("application '%s' already exists", appName)
		}
	}

	// Create app/pkg/provider if it doesn't exist (shared library)
	pkgProviderPath := filepath.Join("app", "pkg", "provider")
	if _, err := os.Stat(pkgProviderPath); os.IsNotExist(err) {
		if err := os.MkdirAll(pkgProviderPath, 0755); err != nil {
			return fmt.Errorf("failed to create pkg/provider directory: %w", err)
		}
		if err := generatePkgProvider(config); err != nil {
			return fmt.Errorf("failed to generate pkg/provider: %w", err)
		}
		if showMessages {
			fmt.Println("✓ Created shared provider library: app/pkg/provider/")
		}
	}

	// Create app directories
	appPath := filepath.Join("cmd", appName)
	providerPath := filepath.Join(appPath, "provider")
	configPath := filepath.Join(appPath, "config")

	if err := os.MkdirAll(providerPath, 0755); err != nil {
		return fmt.Errorf("failed to create app directories: %w", err)
	}
	if err := os.MkdirAll(configPath, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Generate main.go
	if err := generateAppMain(config, appName, appPath); err != nil {
		return fmt.Errorf("failed to generate main.go: %w", err)
	}

	// Generate provider files
	if err := generateAppProvider(config, appName, providerPath); err != nil {
		return fmt.Errorf("failed to generate provider: %w", err)
	}

	// Generate provider.yaml
	if err := generateProviderYAML(config, appName, configPath); err != nil {
		return fmt.Errorf("failed to generate provider.yaml: %w", err)
	}

	// Update gometa.yaml
	if err := registerAppInConfig(appName, appPath); err != nil {
		return fmt.Errorf("failed to register app in config: %w", err)
	}

	if showMessages {
		fmt.Printf("\n✓ Application '%s' created successfully!\n\n", appName)
		fmt.Println("Application structure:")
		fmt.Printf("  %s/main.go\n", appPath)
		fmt.Printf("  %s/provider/\n", appPath)
		fmt.Println("\nNext steps:")
		fmt.Printf("  1. Run 'GoMeta make model <ModelName>' to create models for this app\n")
		fmt.Println("  2. Run 'GoMeta compile' to generate RESTful API code")
		fmt.Printf("  3. Run './bin/%s serve' to start the application\n", appName)
	}

	return nil
}

func generatePkgProvider(config *core.Config) error {
	templates := []string{
		"lib_provider_bootstrap.go.tmpl",
		"lib_provider_config.go.tmpl",
		"lib_provider_middleware_registry.go.tmpl",
		"lib_provider_service_provider.go.tmpl",
		"lib_provider_provider.go.tmpl",
	}

	outputNames := []string{
		"bootstrap.go",
		"config.go",
		"middleware_registry.go",
		"service_provider.go",
		"provider.go",
	}

	pkgProviderPath := filepath.Join("app", "pkg", "provider")
	for i, tmpl := range templates {
		templatePath := getTemplatePath(tmpl)
		content, err := os.ReadFile(templatePath)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", tmpl, err)
		}

		outputPath := filepath.Join(pkgProviderPath, outputNames[i])
		if err := os.WriteFile(outputPath, content, 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", outputNames[i], err)
		}
	}

	return nil
}

func generateAppMain(config *core.Config, appName, appPath string) error {
	content := fmt.Sprintf(`package main

import (
	"log"

	"%s/cmd/%s/provider"
)

func main() {
	if err := provider.Run(); err != nil {
		log.Fatalf("Application error: %%v", err)
	}
}
`, config.Project.Module, appName)

	mainPath := filepath.Join(appPath, "main.go")
	return os.WriteFile(mainPath, []byte(content), 0644)
}

func generateAppProvider(config *core.Config, appName, providerPath string) error {
	// Generate bootstrap.go
	templatePath := getTemplatePath("provider_bootstrap.go.tmpl")
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read bootstrap template: %w", err)
	}

	result := strings.ReplaceAll(string(content), "{{.ModuleName}}", config.Project.Module)
	result = strings.ReplaceAll(result, "{{.AppName}}", appName)
	outputPath := filepath.Join(providerPath, "bootstrap.go")
	if err := os.WriteFile(outputPath, []byte(result), 0644); err != nil {
		return fmt.Errorf("failed to write bootstrap.go: %w", err)
	}

	// Generate provider.go (domain loader)
	templatePath = getTemplatePath("provider_provider.go.tmpl")
	content, err = os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read provider template: %w", err)
	}

	result = strings.ReplaceAll(string(content), "{{.ModuleName}}", config.Project.Module)
	// Remove domain template sections since no domains exist yet
	// The template has two {{range .Domains}} blocks (one for imports, one for cases)
	// We need to remove both including their contents
	for strings.Contains(result, "{{range .Domains}}") {
		rangeStart := strings.Index(result, "{{range .Domains}}")
		if rangeStart == -1 {
			break
		}
		// Find the matching {{end}}
		rangeEnd := strings.Index(result[rangeStart:], "{{end}}")
		if rangeEnd == -1 {
			break
		}
		// Remove from rangeStart to the end of {{end}}
		endPos := rangeStart + rangeEnd + len("{{end}}")
		result = result[:rangeStart] + result[endPos:]
	}

	outputPath = filepath.Join(providerPath, "provider.go")
	return os.WriteFile(outputPath, []byte(result), 0644)
}

func generateProviderYAML(config *core.Config, appName, configPath string) error {
	templatePath := getTemplatePath("provider_yaml.tmpl")
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read YAML template: %w", err)
	}

	result := string(content)
	result = replaceTemplateVar(result, "AppName", appName)
	result = replaceTemplateVar(result, "Port", "8080")
	result = replaceTemplateVar(result, "Host", "0.0.0.0")

	dbDialect := config.Database.Dialect
	if dbDialect == "" {
		dbDialect = "sqlite3"
	}
	result = replaceTemplateVar(result, "DBDialect", dbDialect)

	defaultDSN := "./database/sqlite.db"
	if dbDialect == "postgres" {
		defaultDSN = "postgres://user:pass@localhost:5432/dbname?sslmode=disable"
	} else if dbDialect == "mysql" {
		defaultDSN = "user:pass@tcp(localhost:3306)/dbname"
	}
	result = replaceTemplateVar(result, "DefaultDSN", defaultDSN)

	outputPath := filepath.Join(configPath, "provider.yaml")
	return os.WriteFile(outputPath, []byte(result), 0644)
}

func replaceTemplateVar(template, varName, value string) string {
	placeholder := fmt.Sprintf("{{.%s}}", varName)
	return strings.ReplaceAll(template, placeholder, value)
}

func registerAppInConfig(appName, appPath string) error {
	data, err := os.ReadFile("gometa.yaml")
	if err != nil {
		return fmt.Errorf("failed to read gometa.yaml: %w", err)
	}

	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse gometa.yaml: %w", err)
	}

	apps, ok := config["apps"].([]interface{})
	if !ok {
		apps = []interface{}{}
	}

	newApp := map[string]interface{}{
		"name":        appName,
		"path":        appPath,
		"description": appDescription,
		"domains":     []string{},
	}
	apps = append(apps, newApp)
	config["apps"] = apps

	output, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	return os.WriteFile("gometa.yaml", output, 0644)
}

func runMakeModel(cmd *cobra.Command, args []string) error {
	name := args[0]
	config, err := loadProjectConfig()
	if err != nil {
		return err
	}

	fmt.Println("\n🚀 GoMeta Interactive Model Builder")
	fmt.Println("=====================================")

	// Select app
	var selectedApp string
	if len(config.Apps) == 0 {
		return fmt.Errorf("no applications found. Please run 'GoMeta make application <app-name>' first")
	} else if len(config.Apps) == 1 {
		selectedApp = config.Apps[0].Name
		fmt.Printf("✓ Using application: %s\n\n", selectedApp)
	} else {
		fmt.Println("📱 Select which application this model belongs to:")
		for i, app := range config.Apps {
			desc := app.Description
			if desc == "" {
				desc = "No description"
			}
			fmt.Printf("  [%d] %s - %s\n", i+1, app.Name, desc)
		}
		fmt.Print("\nEnter number: ")
		var choice int
		if _, err := fmt.Scanf("%d", &choice); err != nil || choice < 1 || choice > len(config.Apps) {
			return fmt.Errorf("invalid selection")
		}
		selectedApp = config.Apps[choice-1].Name
		fmt.Printf("\n✓ Selected application: %s\n\n", selectedApp)
	}

	// Add fields interactively
	fmt.Println("📋 Let's add fields to your model")
	fmt.Println("(Default fields ID, CreatedAt, UpdatedAt are automatically included)")

	fields := []ModelField{}

	for {
		fmt.Println("─────────────────────────────────")
		fmt.Print("Enter field name (or press Enter to finish): ")
		var fieldName string
		_, _ = fmt.Scanln(&fieldName) // Error ignored: empty input is valid (ends field entry)

		if fieldName == "" {
			break
		}

		field := ModelField{
			Name:    toPascalCase(fieldName),
			JSONTag: toSnakeCase(fieldName),
			DBTag:   toSnakeCase(fieldName),
		}

		// Field type
		fmt.Println("\nSelect field type:")
		fmt.Println("  [1] string")
		fmt.Println("  [2] int64")
		fmt.Println("  [3] int")
		fmt.Println("  [4] bool")
		fmt.Println("  [5] float64")
		fmt.Println("  [6] time.Time")
		fmt.Print("Enter number [1]: ")
		var typeChoice int
		_, _ = fmt.Scanln(&typeChoice) // Error ignored: zero value (0) is valid, handled below
		if typeChoice == 0 {
			typeChoice = 1
		}

		switch typeChoice {
		case 1:
			field.Type = "string"
		case 2:
			field.Type = "int64"
		case 3:
			field.Type = "int"
		case 4:
			field.Type = "bool"
		case 5:
			field.Type = "float64"
		case 6:
			field.Type = "time.Time"
		default:
			field.Type = "string"
		}

		// Required?
		fmt.Print("Is this field required? (y/N): ")
		var required string
		_, _ = fmt.Scanln(&required) // Error ignored: empty means "no"
		field.Required = strings.ToLower(required) == "y" || strings.ToLower(required) == "yes"

		// Read-only?
		fmt.Print("Is this field read-only? (y/N): ")
		var readonly string
		_, _ = fmt.Scanln(&readonly) // Error ignored: empty means "no"
		field.ReadOnly = strings.ToLower(readonly) == "y" || strings.ToLower(readonly) == "yes"

		// Validation
		if field.Type == "string" && !field.ReadOnly {
			fmt.Print("Add validation (email/url/phone or leave empty): ")
			_, _ = fmt.Scanln(&field.Validation) // Error ignored: empty is valid (no validation)
		}

		// Database attributes
		fmt.Print("Should this field be unique? (y/N): ")
		var unique string
		_, _ = fmt.Scanln(&unique) // Error ignored: empty means "no"
		field.Unique = strings.ToLower(unique) == "y" || strings.ToLower(unique) == "yes"

		fmt.Print("Should this field be indexed? (y/N): ")
		var index string
		_, _ = fmt.Scanln(&index) // Error ignored: empty means "no"
		field.Index = strings.ToLower(index) == "y" || strings.ToLower(index) == "yes"

		// Custom database type
		if field.Type == "string" {
			fmt.Print("Custom database type (TEXT/VARCHAR(255) or leave empty for TEXT): ")
			_, _ = fmt.Scanln(&field.DBType) // Error ignored: empty is valid (defaults to TEXT)
			if field.DBType == "" {
				field.DBType = "TEXT"
			}
		}

		fields = append(fields, field)
		fmt.Printf("\n✓ Added field: %s (%s)\n\n", field.Name, field.Type)
	}

	// Generate model file
	pascalName := toPascalCase(name)
	snakeName := toSnakeCase(name)
	filePath := getModelPath(config, name)
	content := generateModelContent(pascalName, snakeName, selectedApp, fields)

	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write file
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	// Register domain in app's config
	if err := registerDomainInApp(selectedApp, snakeName); err != nil {
		fmt.Printf("Warning: failed to register domain in app config: %v\n", err)
	}

	fmt.Println("\n=====================================")
	fmt.Printf("✓ Created model: %s\n", filePath)
	fmt.Printf("✓ Registered '%s' domain in app '%s'\n", snakeName, selectedApp)
	fmt.Printf("✓ Added %d custom fields\n", len(fields))
	fmt.Println("\n📝 Next steps:")
	fmt.Println("  1. Review the generated model file")
	fmt.Println("  2. Run 'GoMeta compile' to generate RESTful API code")
	fmt.Printf("  3. Run './bin/%s serve' to start the application\n", selectedApp)
	return nil
}

func generateModelContent(pascalName, snakeName, selectedApp string, fields []ModelField) string {
	var content strings.Builder

	// All models in the models directory use the domain package
	content.WriteString("package domain\n\n")

	// Add imports if needed
	needsTime := false
	for _, field := range fields {
		if field.Type == "time.Time" {
			needsTime = true
			break
		}
	}
	if needsTime {
		content.WriteString("import \"time\"\n\n")
	}

	// Model comment
	content.WriteString(fmt.Sprintf("// %s represents a %s entity in the system.\n", pascalName, snakeName))
	content.WriteString("//\n")
	content.WriteString("// This model was generated using GoMeta's interactive model builder.\n")
	content.WriteString(fmt.Sprintf("// @gometa:model table=%ss app=%s\n", snakeName, selectedApp))
	content.WriteString(fmt.Sprintf("type %s struct {\n", pascalName))

	// ID field
	content.WriteString("\t// @gometa:api readonly=true\n")
	content.WriteString("\tID int64 `json:\"id\" db:\"id\"`\n\n")

	// Custom fields
	for _, field := range fields {
		// API annotations
		apiAnnotations := []string{}
		if field.Required {
			apiAnnotations = append(apiAnnotations, "required=true")
		}
		if field.ReadOnly {
			apiAnnotations = append(apiAnnotations, "readonly=true")
		}
		if field.Hidden {
			apiAnnotations = append(apiAnnotations, "hidden=true")
		}
		if field.Validation != "" {
			apiAnnotations = append(apiAnnotations, fmt.Sprintf("validate=\"%s\"", field.Validation))
		}

		if len(apiAnnotations) > 0 {
			content.WriteString(fmt.Sprintf("\t// @gometa:api %s\n", strings.Join(apiAnnotations, " ")))
		}

		// DB annotations
		dbAnnotations := []string{}
		if field.DBType != "" {
			dbAnnotations = append(dbAnnotations, fmt.Sprintf("type=\"%s\"", field.DBType))
		}
		if field.Unique {
			dbAnnotations = append(dbAnnotations, "unique=true")
		}
		if field.Index {
			dbAnnotations = append(dbAnnotations, "index=true")
		}
		if field.DefaultValue != "" {
			dbAnnotations = append(dbAnnotations, fmt.Sprintf("default=\"%s\"", field.DefaultValue))
		}

		if len(dbAnnotations) > 0 {
			content.WriteString(fmt.Sprintf("\t// @gometa:db %s\n", strings.Join(dbAnnotations, " ")))
		}

		// Field definition
		content.WriteString(fmt.Sprintf("\t%s %s `json:\"%s\" db:\"%s\"`\n\n",
			field.Name, field.Type, field.JSONTag, field.DBTag))
	}

	// Timestamp fields
	content.WriteString("\t// @gometa:api readonly=true\n")
	content.WriteString("\tCreatedAt string `json:\"created_at\" db:\"created_at\"`\n\n")
	content.WriteString("\t// @gometa:api readonly=true\n")
	content.WriteString("\tUpdatedAt string `json:\"updated_at\" db:\"updated_at\"`\n")

	content.WriteString("}\n")

	return content.String()
}

func registerDomainInApp(appName, domainName string) error {
	data, err := os.ReadFile("gometa.yaml")
	if err != nil {
		return fmt.Errorf("failed to read gometa.yaml: %w", err)
	}

	var config map[string]interface{}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse gometa.yaml: %w", err)
	}

	apps, ok := config["apps"].([]interface{})
	if !ok {
		return fmt.Errorf("apps not found in config")
	}

	for i, a := range apps {
		app, ok := a.(map[string]interface{})
		if !ok {
			continue
		}
		if app["name"] == appName {
			domains, ok := app["domains"].([]interface{})
			if !ok {
				domains = []interface{}{}
			}

			// Check if domain already exists
			domainExists := false
			for _, d := range domains {
				if d == domainName {
					domainExists = true
					break
				}
			}

			if !domainExists {
				domains = append(domains, domainName)
				app["domains"] = domains
				apps[i] = app
			}
			break
		}
	}

	config["apps"] = apps

	output, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	return os.WriteFile("gometa.yaml", output, 0644)
}
