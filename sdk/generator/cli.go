package generator

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// CLI provides command-line interface for plugin generation
type CLI struct {
	config *PluginConfig
	reader *bufio.Reader
}

// NewCLI creates a new CLI instance
func NewCLI() *CLI {
	return &CLI{
		config: &PluginConfig{},
		reader: bufio.NewReader(os.Stdin),
	}
}

// Run executes the CLI
func (c *CLI) Run() error {
	// Parse command-line flags
	c.parseFlags()

	// Interactive mode if required fields are missing
	if c.config.Name == "" || c.config.Author == "" {
		if err := c.runInteractive(); err != nil {
			return err
		}
	}

	// Generate the plugin
	fmt.Printf("\n🚀 Generating %s plugin: %s\n", c.config.Type, c.config.Name)
	fmt.Printf("   Output: %s\n\n", c.config.OutputPath)

	if err := Scaffold(c.config); err != nil {
		return fmt.Errorf("failed to generate plugin: %w", err)
	}

	// Print success message and next steps
	c.printSuccess()
	return nil
}

// parseFlags parses command-line flags
func (c *CLI) parseFlags() {
	flag.StringVar(&c.config.Name, "name", "", "Plugin name")
	flag.StringVar(&c.config.Package, "package", "", "Package name (defaults to lowercase name)")
	flag.StringVar(&c.config.Description, "description", "", "Plugin description")
	flag.StringVar(&c.config.Author, "author", "", "Plugin author")
	flag.StringVar(&c.config.Version, "version", "1.0.0", "Plugin version")
	flag.StringVar(&c.config.Type, "type", "simple", "Plugin type (simple, advanced, processor, generator)")
	flag.StringVar(&c.config.OutputPath, "output", "", "Output directory (defaults to ./<package>)")
	flag.Parse()

	// Set defaults
	if c.config.Package == "" && c.config.Name != "" {
		c.config.Package = strings.ToLower(strings.ReplaceAll(c.config.Name, " ", "_"))
	}
	if c.config.OutputPath == "" && c.config.Package != "" {
		c.config.OutputPath = "./" + c.config.Package
	}
	if c.config.Description == "" {
		c.config.Description = fmt.Sprintf("%s plugin for GoMeta", c.config.Name)
	}
}

// runInteractive runs the interactive configuration mode
func (c *CLI) runInteractive() error {
	fmt.Println("🔧 GoMeta Plugin Generator")
	fmt.Println("========================")
	fmt.Println()

	// Plugin name
	if c.config.Name == "" {
		c.config.Name = c.prompt("Plugin name", "MyPlugin")
	}

	// Package name
	if c.config.Package == "" {
		defaultPackage := strings.ToLower(strings.ReplaceAll(c.config.Name, " ", "_"))
		c.config.Package = c.prompt("Package name", defaultPackage)
	}

	// Description
	if c.config.Description == "" {
		defaultDesc := fmt.Sprintf("%s plugin for GoMeta", c.config.Name)
		c.config.Description = c.prompt("Description", defaultDesc)
	}

	// Author
	if c.config.Author == "" {
		c.config.Author = c.prompt("Author", os.Getenv("USER"))
	}

	// Version
	if c.config.Version == "" {
		c.config.Version = c.prompt("Version", "1.0.0")
	}

	// Plugin type
	if c.config.Type == "" {
		fmt.Println("\nPlugin types:")
		fmt.Println("  1. simple    - Basic plugin with minimal boilerplate")
		fmt.Println("  2. advanced  - Full-featured plugin with config, events, and metrics")
		fmt.Println("  3. processor - Data processing plugin")
		fmt.Println("  4. generator - Code generation plugin")
		fmt.Println()

		typeChoice := c.prompt("Select plugin type (1-4)", "1")
		switch typeChoice {
		case "1":
			c.config.Type = "simple"
		case "2":
			c.config.Type = "advanced"
		case "3":
			c.config.Type = "processor"
		case "4":
			c.config.Type = "generator"
		default:
			c.config.Type = "simple"
		}
	}

	// Output path
	if c.config.OutputPath == "" {
		defaultPath := "./" + c.config.Package
		c.config.OutputPath = c.prompt("Output directory", defaultPath)
	}

	// Confirmation
	fmt.Println("\n📋 Configuration Summary:")
	fmt.Println("  Name:        ", c.config.Name)
	fmt.Println("  Package:     ", c.config.Package)
	fmt.Println("  Description: ", c.config.Description)
	fmt.Println("  Author:      ", c.config.Author)
	fmt.Println("  Version:     ", c.config.Version)
	fmt.Println("  Type:        ", c.config.Type)
	fmt.Println("  Output:      ", c.config.OutputPath)
	fmt.Println()

	confirm := c.prompt("Generate plugin? (y/n)", "y")
	if strings.ToLower(confirm) != "y" {
		return fmt.Errorf("generation cancelled")
	}

	return nil
}

// prompt displays a prompt and returns user input
func (c *CLI) prompt(label, defaultValue string) string {
	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", label, defaultValue)
	} else {
		fmt.Printf("%s: ", label)
	}

	input, err := c.reader.ReadString('\n')
	if err != nil {
		return defaultValue
	}

	input = strings.TrimSpace(input)
	if input == "" {
		return defaultValue
	}

	return input
}

// printSuccess prints success message and next steps
func (c *CLI) printSuccess() {
	fmt.Println("✅ Plugin generated successfully!")
	fmt.Println()
	fmt.Println("📂 Files created in:", c.config.OutputPath)

	switch c.config.Type {
	case "simple":
		fmt.Println("  • main.go         - Entry point")
		fmt.Println("  • plugin.go       - Plugin implementation")
		fmt.Println("  • plugin_test.go  - Unit tests")
	case "advanced":
		fmt.Println("  • main.go         - Entry point with CLI flags")
		fmt.Println("  • plugin.go       - Advanced plugin implementation")
		fmt.Println("  • config.go       - Configuration structures")
		fmt.Println("  • handlers.go     - Event handlers")
		fmt.Println("  • config.yaml     - Default configuration")
		fmt.Println("  • *_test.go       - Comprehensive tests")
	case "processor":
		fmt.Println("  • main.go         - Entry point")
		fmt.Println("  • processor.go    - Data processing logic")
		fmt.Println("  • processor_test.go - Unit tests")
	case "generator":
		fmt.Println("  • main.go         - Entry point")
		fmt.Println("  • generator.go    - Code generation logic")
		fmt.Println("  • templates.go    - Template definitions")
		fmt.Println("  • generator_test.go - Unit tests")
	}

	fmt.Println("  • README.md       - Documentation")
	fmt.Println("  • Makefile        - Build automation")
	fmt.Println("  • go.mod          - Go module file")

	fmt.Println()
	fmt.Println("🚀 Next steps:")
	fmt.Println()
	fmt.Printf("  cd %s\n", c.config.OutputPath)
	fmt.Println("  go mod tidy        # Download dependencies")
	fmt.Println("  make test          # Run tests")
	fmt.Println("  make build         # Build the plugin")
	fmt.Println("  make run           # Run the plugin")
	fmt.Println()
	fmt.Println("📚 Documentation:")
	fmt.Println("  • Edit plugin.go to implement your business logic")
	fmt.Println("  • See README.md for usage instructions")
	fmt.Println("  • Run 'make help' for available commands")

	if c.config.Type == "advanced" {
		fmt.Println()
		fmt.Println("⚙️  Advanced features:")
		fmt.Println("  • Hot-reload configuration by editing config.yaml")
		fmt.Println("  • Monitor performance with built-in metrics")
		fmt.Println("  • Subscribe to events in handlers.go")
		fmt.Println("  • Enable profiling for performance analysis")
	}

	fmt.Println()
	fmt.Println("Happy coding! 🎉")
}

// RunCLI is the main entry point for the CLI
func RunCLI() {
	cli := NewCLI()
	if err := cli.Run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err) // Error ignored: about to exit anyway
		os.Exit(1)
	}
}
