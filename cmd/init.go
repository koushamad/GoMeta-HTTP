package cmd

import (
	"fmt"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/scaffold"
	"github.com/spf13/cobra"
)

var (
	moduleName string
	outputDir  string
	serverPort int
	serverHost string
	dbDialect  string
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init <project-name>",
	Short: "Initialize a new GoMeta project",
	Long: `Initialize a new GoMeta project with the necessary directory structure,
configuration files, and example models.

Example:
  gometa init my-api --module github.com/user/my-api
  gometa init my-app -m github.com/company/my-app -o ./projects
  gometa init blog-api --dialect postgres`,
	Args: cobra.ExactArgs(1),
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Flags
	initCmd.Flags().StringVarP(&moduleName, "module", "m", "", "Go module name (e.g., github.com/user/project)")
	initCmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory (default: ./<project-name>)")
	initCmd.Flags().IntVar(&serverPort, "port", 8080, "Default server port")
	initCmd.Flags().StringVar(&serverHost, "host", "0.0.0.0", "Default server host")
	initCmd.Flags().StringVarP(&dbDialect, "dialect", "d", "sqlite3", "Database dialect (sqlite3, postgres, mysql)")
}

func runInit(cmd *cobra.Command, args []string) error {
	projectName := args[0]

	// Initialize CLI output with logger
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	cli := core.NewCLIOutput(logger)

	// Default output directory to project name
	if outputDir == "" {
		outputDir = "./" + projectName
	}

	// Default module name if not provided
	if moduleName == "" {
		moduleName = "github.com/user/" + projectName
		cli.Info("No module name provided, using: %s", moduleName)
	}

	// Create scaffold config
	config := &scaffold.ScaffoldConfig{
		ProjectName: projectName,
		ModuleName:  moduleName,
		OutputDir:   outputDir,
		ServerPort:  serverPort,
		ServerHost:  serverHost,
		DBDialect:   dbDialect,
	}

	// Create scaffolder
	scaffolder := scaffold.New()

	// Initialize project
	cli.Info("Initializing project '%s'...", projectName)
	if err := scaffolder.InitProject(config); err != nil {
		return fmt.Errorf("failed to initialize project: %w", err)
	}

	cli.Blank()
	cli.Success("Project '%s' created successfully!", projectName)
	cli.Blank()
	cli.Header("Next steps")
	cli.List("cd %s", projectName)
	cli.List("Run 'go mod tidy' to install dependencies")
	cli.List("Run 'gometa create <app-name>' to create your first application")
	cli.List("Run 'gometa make model <ModelName>' to create models")
	cli.List("Run 'gometa compile' to generate RESTful API code")
	cli.List("Run './bin/<app-name> serve' to start your application")

	return nil
}
