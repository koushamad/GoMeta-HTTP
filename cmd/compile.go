package cmd

import (
	"fmt"
	"log/slog"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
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
)

// compileCmd represents the compile command
var compileCmd = &cobra.Command{
	Use:   "compile",
	Short: "Generate code and build executable",
	Long: `Compile parses your models, generates code (handlers, services, repositories, etc.),
generates the main.go file with HTTP server and routing, and builds the executable.

Example:
  gometa compile
  gometa compile --config custom.yaml
  gometa compile --no-build  # Generate code only, don't build`,
	RunE: runCompile,
}

func init() {
	rootCmd.AddCommand(compileCmd)

	// Flags
	compileCmd.Flags().BoolVar(&noBuild, "no-build", false, "Generate code only, don't build executable")
	compileCmd.Flags().BoolVarP(&generateOnly, "generate-only", "g", false, "Alias for --no-build")
}

func runCompile(cmd *cobra.Command, args []string) error {
	// Load configuration with validation
	config, err := config.LoadWithDefaults()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create logger
	logger := core.NewLogger(config.Logging)

	// Create runtime
	runtime := core.NewRuntime(config)

	logger.Info("Starting code generation pipeline")

	// Register modules in dependency order
	// 1. Parser - parses models
	if err := runtime.Register(parser.NewParser()); err != nil {
		return fmt.Errorf("failed to register parser: %w", err)
	}

	// 2. Template - loads templates
	if err := runtime.Register(template.NewTemplateModule()); err != nil {
		return fmt.Errorf("failed to register template module: %w", err)
	}

	// 3. Generator - generates code from templates
	if err := runtime.Register(generator.New()); err != nil {
		return fmt.Errorf("failed to register generator: %w", err)
	}

	// 4. Route Generator - generates route registration for Echo
	if err := runtime.Register(scaffold.NewRouteGenerator()); err != nil {
		return fmt.Errorf("failed to register route generator: %w", err)
	}

	// 5. Builder - builds executable (if enabled)
	if !noBuild && !generateOnly {
		if err := runtime.Register(builder.New()); err != nil {
			return fmt.Errorf("failed to register builder: %w", err)
		}
	}

	// Initialize modules
	if err := runtime.Init(); err != nil {
		return fmt.Errorf("failed to initialize runtime: %w", err)
	}

	// Run modules
	if err := runtime.Run(); err != nil {
		return fmt.Errorf("failed to run modules: %w", err)
	}

	// Shutdown
	if err := runtime.Shutdown(); err != nil {
		logger.Error("Failed to shutdown runtime",
			slog.Any("error", err),
		)
	}

	// Success message
	if noBuild || generateOnly {
		logger.Info("Code generation completed successfully")
		fmt.Println("\n✓ Code generation complete!")
		fmt.Println("\nGenerated files in ./generated/")
		fmt.Println("Run 'gometa compile' without --no-build to build the executable")
	} else {
		logger.Info("Build completed successfully")
		fmt.Println("\n✓ Build complete!")
		fmt.Printf("\nExecutable: ./bin/%s\n", config.Project.Name)
		fmt.Printf("Run: ./bin/%s serve\n", config.Project.Name)
	}

	return nil
}
