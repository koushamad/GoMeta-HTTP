package cli

import (
	"fmt"
)

// CLIConfig contains configuration for the CLI module
type CLIConfig struct {
	// Framework specifies the CLI framework to generate for
	Framework CLIFramework

	// OutputFormat specifies the metadata output format
	OutputFormat OutputFormat

	// GenerateHelp enables help text generation
	GenerateHelp bool

	// GenerateCompletion enables shell completion generation
	GenerateCompletion bool

	// DefaultFlagPrefix is the default prefix for flags (e.g., "--")
	DefaultFlagPrefix string

	// EnableEnvVars enables environment variable binding
	EnableEnvVars bool

	// EnableValidation enables flag validation
	EnableValidation bool

	// StrictMode enables strict validation of annotations
	StrictMode bool
}

// CLIFramework represents supported CLI frameworks
type CLIFramework string

const (
	// FrameworkCobra is the only supported CLI framework
	// Other frameworks (urfave, kingpin, generic) were removed as they were not implemented
	// See FRAMEWORK_SUPPORT.md for details on cobra-only support
	FrameworkCobra CLIFramework = "cobra"
)

// OutputFormat represents the CLI metadata output format
type OutputFormat string

const (
	OutputJSON OutputFormat = "json"
	OutputYAML OutputFormat = "yaml"
	OutputTOML OutputFormat = "toml"
)

// DefaultCLIConfig returns default CLI configuration
func DefaultCLIConfig() *CLIConfig {
	return &CLIConfig{
		Framework:          FrameworkCobra,
		OutputFormat:       OutputJSON,
		GenerateHelp:       true,
		GenerateCompletion: true,
		DefaultFlagPrefix:  "--",
		EnableEnvVars:      true,
		EnableValidation:   true,
		StrictMode:         false,
	}
}

// Validate validates the CLI configuration
func (c *CLIConfig) Validate() error {
	// Validate framework (only Cobra is supported)
	if c.Framework != FrameworkCobra {
		return fmt.Errorf("unsupported CLI framework: '%s' (only 'cobra' is supported)\n\n"+
			"GoMeta currently supports only the Cobra CLI framework.\n"+
			"See modules/cli/FRAMEWORK_SUPPORT.md for details.\n\n"+
			"To use Cobra:\n"+
			"  framework: cobra\n\n"+
			"For other frameworks, please file a feature request at:\n"+
			"https://github.com/iRavenIO/GoMeta-HTTP/issues",
			c.Framework)
	}

	// Validate output format
	switch c.OutputFormat {
	case OutputJSON, OutputYAML, OutputTOML:
		// Valid
	default:
		return fmt.Errorf("invalid output format: %s", c.OutputFormat)
	}

	// Validate flag prefix
	if c.DefaultFlagPrefix == "" {
		return fmt.Errorf("default flag prefix cannot be empty")
	}

	return nil
}
