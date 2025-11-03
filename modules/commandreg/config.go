package commandreg

import (
	"fmt"
)

// Framework represents supported CLI frameworks
type Framework string

const (
	FrameworkCobra   Framework = "cobra"   // spf13/cobra
	FrameworkUrfave  Framework = "urfave"  // urfave/cli
	FrameworkKingpin Framework = "kingpin" // alecthomas/kingpin
	FrameworkGeneric Framework = "generic" // Framework-agnostic
)

// Config holds command registration configuration
type Config struct {
	Framework        Framework // Target CLI framework
	OutputDir        string    // Output directory for generated files
	PackageName      string    // Package name for generated code
	EnableFormatting bool      // Format generated code with goimports
	EnableValidation bool      // Validate generated code syntax
	OverwriteFiles   bool      // Overwrite existing files
	GenerateInit     bool      // Generate init() function
	GenerateRoot     bool      // Generate root command
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		Framework:        FrameworkCobra,
		OutputDir:        "cmd/commands",
		PackageName:      "commands",
		EnableFormatting: true,
		EnableValidation: true,
		OverwriteFiles:   true,
		GenerateInit:     true,
		GenerateRoot:     true,
	}
}

// Validate checks configuration validity
func (c *Config) Validate() error {
	// Validate framework
	switch c.Framework {
	case FrameworkCobra, FrameworkUrfave, FrameworkKingpin, FrameworkGeneric:
		// Valid
	default:
		return fmt.Errorf("unsupported framework: %s", c.Framework)
	}

	// Validate output directory
	if c.OutputDir == "" {
		return fmt.Errorf("output directory cannot be empty")
	}

	// Validate package name
	if c.PackageName == "" {
		return fmt.Errorf("package name cannot be empty")
	}

	return nil
}
