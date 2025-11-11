package cmd

import (
	"fmt"
	"os"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/scaffold"
	"github.com/spf13/cobra"
)

var (
	moduleName  string
	outputDir   string
	serverPort  int
	serverHost  string
	dbDialect   string
	initVerbose bool
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init <project-name>",
	Short: "Initialize a new GoMeta project",
	Long: `Initialize a new GoMeta project with the necessary directory structure,
configuration files, and shared libraries.

This creates the project structure but does not create any applications.
After initialization, use 'GoMeta make application <app-name>' to create your first application.

Examples:
  # Initialize with auto-generated module name
  GoMeta init my-api

  # Initialize with custom module name (recommended)
  GoMeta init my-api --module github.com/user/my-api

  # Initialize with PostgreSQL instead of SQLite
  GoMeta init blog-api --module github.com/company/blog-api --dialect postgres

  # Initialize in a specific directory
  GoMeta init my-app -m github.com/company/my-app -o ./projects/my-app`,
	Args: cobra.ExactArgs(1),
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Flags
	initCmd.Flags().StringVarP(&moduleName, "module", "m", "", "Go module name (e.g., github.com/user/project) - RECOMMENDED")
	initCmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory (default: current directory/<project-name>)")
	initCmd.Flags().IntVar(&serverPort, "port", 8080, "Default server port for applications")
	initCmd.Flags().StringVar(&serverHost, "host", "0.0.0.0", "Default server host for applications")
	initCmd.Flags().StringVarP(&dbDialect, "dialect", "d", "sqlite3", "Database dialect: sqlite3 (default), postgres, or mysql")
	initCmd.Flags().BoolVarP(&initVerbose, "verbose", "v", false, "Show verbose output with logs")
}

func runInit(cmd *cobra.Command, args []string) error {
	projectName := args[0]

	// Initialize CLI output with logger
	cfg := config.DefaultConfig()

	// Configure logging based on verbose flag
	if initVerbose {
		// Show logs in stdout with colors when verbose
		stdout := "stdout"
		cfg.Logging.Output = &stdout
		cfg.Logging.Format = "text"
	} else {
		// Disable logger output when not verbose (only show CLI output)
		discard := "/dev/null"
		cfg.Logging.Output = &discard
	}

	logger := core.NewLogger(cfg.Logging)
	cli := core.NewCLIOutput(logger)

	// Default output directory to project name
	if outputDir == "" {
		outputDir = "./" + projectName
	}

	// Default module name if not provided
	if moduleName == "" {
		moduleName = "github.com/user/" + projectName
		cli.Blank()
		cli.Warning("No module name provided. Using default: %s", moduleName)
		cli.Info("💡 Tip: Use --module flag to specify your Go module name")
		cli.Info("   Example: GoMeta init %s --module github.com/yourname/%s", projectName, projectName)
		cli.Blank()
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
	cli.Info("  Module: %s", moduleName)
	cli.Info("  Database: %s", dbDialect)
	cli.Info("  Location: %s", outputDir)
	cli.Blank()

	if err := scaffolder.InitProject(config); err != nil {
		cli.Blank()
		cli.Error("Failed to initialize project: %v", err)
		cli.Blank()
		cli.Info("Common issues:")
		cli.List("Directory '%s' may already exist", outputDir)
		cli.List("Insufficient permissions to create directories")
		cli.List("Invalid project or module name")
		cli.Blank()
		return fmt.Errorf("initialization failed: %w", err)
	}

	cli.Success("✅ Project '%s' created successfully!", projectName)

	// Auto-create default application
	cli.Blank()
	cli.Info("Creating default application 'main'...")
	if err := createDefaultApplication(outputDir, projectName); err != nil {
		cli.Warning("Failed to create default application: %v", err)
		cli.Info("You can manually create it later with: GoMeta make application main")
	} else {
		cli.Success("✅ Default application 'main' created!")
	}

	cli.Blank()
	cli.Header("📁 Project Structure")
	cli.List("Configuration: %s/gometa.yaml", projectName)
	cli.List("Models: %s/app/domain/", projectName)
	cli.List("Generated Code: %s/generated/", projectName)
	cli.List("Application: %s/cmd/main/", projectName)
	cli.List("Migrations: %s/database/migrations/", projectName)
	cli.Blank()
	cli.Header("🚀 Next Steps")
	cli.List("1. cd %s", projectName)
	cli.List("2. go mod tidy                         # Install dependencies")
	cli.List("3. GoMeta make model User              # Create a model")
	cli.List("4. GoMeta compile                      # Generate CRUD API code")
	cli.List("5. ./bin/main serve                    # Run your application")
	cli.Blank()
	cli.Info("📖 Read QUICK_START.md for detailed instructions")
	cli.Blank()

	return nil
}

// createDefaultApplication creates the default "main" application after project initialization
func createDefaultApplication(projectDir, projectName string) error {
	// Save current directory
	origDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}
	defer os.Chdir(origDir) // Always return to original directory

	// Change to project directory
	if err := os.Chdir(projectDir); err != nil {
		return fmt.Errorf("failed to change to project directory: %w", err)
	}

	// Load the newly created project config
	cfg, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load project config: %w", err)
	}

	// Create the default "main" application
	return createApplication(cfg, "main", false)
}
