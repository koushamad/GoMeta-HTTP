package cmd

import (
	"fmt"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/internal/runtime"
	"github.com/kousha/gometa/modules/builder"
	"github.com/kousha/gometa/modules/generator"
	"github.com/kousha/gometa/modules/parser"
	"github.com/kousha/gometa/modules/scaffold"
	"github.com/kousha/gometa/modules/template"
	"github.com/spf13/cobra"
)

var (
	generateOnly bool
	noBuild      bool
	verbose      bool
)

// compileCmd represents the compile command
var compileCmd = &cobra.Command{
	Use:   "compile",
	Short: "Generate code and build executable",
	Long: `Compile parses your models, generates code (handlers, services, repositories, etc.),
generates the main.go file with HTTP server and routing, and builds the executable.

Example:
  GoMeta compile
  GoMeta compile --config custom.yaml
  GoMeta compile --no-build  # Generate code only, don't build`,
	RunE: runCompile,
}

func init() {
	rootCmd.AddCommand(compileCmd)

	// Flags
	compileCmd.Flags().BoolVar(&noBuild, "no-build", false, "Generate code only, don't build executable")
	compileCmd.Flags().BoolVarP(&generateOnly, "generate-only", "g", false, "Alias for --no-build")
	compileCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show verbose output with colors")
}

func runCompile(cmd *cobra.Command, args []string) error {
	// Load configuration with validation
	config, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Configure logging based on verbose flag
	if verbose {
		// Show logs in stdout with colors when verbose
		stdout := "stdout"
		config.Logging.Output = &stdout
		config.Logging.Format = "text" // Use text format for colored output
	} else {
		// Disable logger output when not verbose (use configured log file or discard)
		// If no log file is configured, discard logs
		if config.Logging.Output == nil || *config.Logging.Output == "stdout" || *config.Logging.Output == "stderr" {
			discard := "/dev/null"
			config.Logging.Output = &discard
		}
	}

	// Create logger
	logger := core.NewLogger(config.Logging)

	// Create runtime
	rt := runtime.NewRuntime(config)

	logger.Info("Starting code generation pipeline")

	// Register modules in dependency order

	// 1. Parser - parses models
	if err := rt.RegisterModule(parser.NewParser()); err != nil {
		return fmt.Errorf("failed to register parser: %w", err)
	}

	// 2. Template - loads templates
	if err := rt.RegisterModule(template.NewTemplateModule()); err != nil {
		return fmt.Errorf("failed to register template module: %w", err)
	}

	// 3. Generator - generates code from templates
	if err := rt.RegisterModule(generator.New()); err != nil {
		return fmt.Errorf("failed to register generator: %w", err)
	}

	// 4. Route Generator - generates route registration for Echo
	if err := rt.RegisterModule(scaffold.NewRouteGenerator()); err != nil {
		return fmt.Errorf("failed to register route generator: %w", err)
	}

	// 5. Builder - builds executable (if enabled)
	if !noBuild && !generateOnly {
		if err := rt.RegisterModule(builder.New()); err != nil {
			return fmt.Errorf("failed to register builder: %w", err)
		}
	}

	// Create context for execution
	ctx := core.NewContext(config, logger)

	// Run the complete pipeline
	if err := rt.Run(ctx); err != nil {
		return fmt.Errorf("pipeline execution failed: %w", err)
	}

	// Success message
	if noBuild || generateOnly {
		logger.Info("Code generation completed successfully")
		if !verbose {
			fmt.Println("Code generation complete!")
			fmt.Println("Generated files in ./generated/")
		}
	} else {
		logger.Info("Build completed successfully")

		if !verbose {
			fmt.Println("Build complete!")
			if len(config.Apps) > 0 {
				fmt.Printf("Built %d application(s):\n", len(config.Apps))
				for _, app := range config.Apps {
					fmt.Printf("  - %s: ./build/artifacts/%s\n", app.Name, app.Name)
				}
			} else {
				fmt.Printf("Binary: ./build/artifacts/%s\n", config.Project.Name)
			}
		}
	}

	return nil
}
