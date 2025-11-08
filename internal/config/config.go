// Package config provides configuration loading and validation for GoMeta.
//
// The Config struct defines the complete configuration schema, typically
// loaded from a YAML file (gometa.yaml). Configuration can be overridden
// using environment variables with the GOMETA_ prefix.
//
// Example usage:
//
//	cfg, err := config.Load("gometa.yaml")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println("Project:", cfg.Project.Name)
package config

// Config represents the complete configuration for GoMeta.
// It is typically loaded from a YAML file (gometa.yaml) and can be
// overridden by environment variables with the GOMETA_ prefix.
//
// Example YAML:
//
//	version: "1.0"
//	project:
//	  name: "myapp"
//	  module: "github.com/user/myapp"
//	paths:
//	  models: "./app/models"
//	  generated: "./generated"
//	logging:
//	  level: "info"
//	  format: "text"
type Config struct {
	// Version specifies the configuration format version.
	// This enables future configuration format migrations and compatibility checks.
	Version string `yaml:"version" validate:"required"`

	// Project contains project-specific settings such as name, module path, and root directory.
	Project ProjectConfig `yaml:"project" validate:"required"`

	// Paths defines directory paths used by GoMeta for input and output operations.
	Paths PathsConfig `yaml:"paths" validate:"required,paths_differ"`

	// Logging configures the logging behavior including level, format, and output destination.
	Logging LoggingConfig `yaml:"logging" validate:"required"`

	// Modules configures individual modules (parser, generator, builder, etc.)
	// and their module-specific settings.
	Modules ModulesConfig `yaml:"modules" validate:"required"`

	// Plugins configures the plugin system (optional feature).
	// If nil, the plugin system is disabled.
	Plugins *PluginsConfig `yaml:"plugins,omitempty"`
}

// ProjectConfig contains project-specific metadata.
// These settings identify the project and control where GoMeta operates.
type ProjectConfig struct {
	// Name is the project name.
	// Used in generated code comments, logs, and documentation.
	Name string `yaml:"name" validate:"required"`

	// Module is the Go module path (e.g., github.com/user/myapp).
	// Used for import path generation in generated code.
	Module string `yaml:"module" validate:"required"`

	// Root is the project root directory (relative or absolute path).
	// All other paths are resolved relative to this directory.
	// Default: "." (current directory)
	Root string `yaml:"root" validate:"required"`
}

// PathsConfig defines directory paths used by GoMeta for input and output.
// All paths can be either absolute or relative to the project root.
type PathsConfig struct {
	// Models is the directory containing Go model files to be parsed.
	// GoMeta scans this directory recursively for annotated struct definitions.
	Models string `yaml:"models" validate:"required,valid_path_format"`

	// Generated is the directory where generated code will be written.
	// This should be different from the models directory to avoid conflicts.
	Generated string `yaml:"generated" validate:"required,valid_path_format"`

	// Templates is the directory containing code generation templates.
	// Templates define how generated code is structured and formatted.
	Templates string `yaml:"templates" validate:"required,valid_path_format"`

	// Plugins is the directory containing plugin binaries (optional).
	// If nil, plugins are not used or are loaded from the default location.
	Plugins *string `yaml:"plugins,omitempty"`
}

// LoggingConfig configures the logging behavior for GoMeta.
// It uses the same structure as internal/logger.Config for consistency.
type LoggingConfig struct {
	// Level specifies the minimum log level.
	// Valid values: "debug", "info", "warn", "error"
	// Default: "info"
	Level string `yaml:"level" validate:"required,oneof=debug info warn error"`

	// Format specifies the output format.
	// Valid values: "text", "json"
	// Default: "text"
	Format string `yaml:"format" validate:"required,oneof=text json"`

	// Output specifies the output destination (optional).
	// Valid values: "stdout", "stderr"
	// Default: "stdout"
	Output *string `yaml:"output,omitempty" validate:"omitempty,oneof=stdout stderr"`
}

// ModulesConfig configures individual modules.
// Each module can be enabled/disabled and have module-specific configuration.
// Modules are optional and default to enabled for core modules (parser, generator)
// and disabled for optional modules (builder).
type ModulesConfig struct {
	// Parser configures the model parsing module.
	// The parser scans model files and extracts metadata from struct annotations.
	Parser *ModuleConfig `yaml:"parser,omitempty"`

	// Generator configures the code generation module.
	// The generator uses templates and metadata to produce Go code.
	Generator *ModuleConfig `yaml:"generator,omitempty"`

	// Builder configures the build/compilation module (optional).
	// The builder compiles generated code and produces executable binaries.
	Builder *ModuleConfig `yaml:"builder,omitempty"`
}

// ModuleConfig represents configuration for a single module.
// This structure is used for all modules to provide consistent configuration patterns.
type ModuleConfig struct {
	// Enabled determines whether this module is active.
	// Default: true for core modules (parser, generator)
	// Default: false for optional modules (builder)
	Enabled bool `yaml:"enabled"`

	// Config contains module-specific configuration (free-form map).
	// The structure depends on the specific module.
	// Each module is responsible for validating and parsing its own config section.
	//
	// Example for parser module:
	//   config:
	//     exclude:
	//       - "*_test.go"
	//       - "*.bak"
	Config map[string]interface{} `yaml:"config,omitempty"`
}

// PluginsConfig configures the plugin system (optional feature).
// If the entire Plugins section is omitted from Config, the plugin system is disabled.
type PluginsConfig struct {
	// Enabled determines whether the plugin system is active.
	// Default: false
	Enabled bool `yaml:"enabled"`

	// Autoload determines whether plugins are loaded automatically on startup.
	// If false, plugins must be loaded manually via API calls.
	// Default: false
	Autoload bool `yaml:"autoload"`
}
