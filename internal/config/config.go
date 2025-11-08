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

import "fmt"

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
	Version string `yaml:"version" mapstructure:"version" validate:"required"`

	// Project contains project-specific settings such as name, module path, and root directory.
	Project ProjectConfig `yaml:"project" mapstructure:"project" validate:"required"`

	// Apps contains application-specific configurations.
	// Applications are logical subdivisions within a project.
	Apps []AppConfig `yaml:"apps" mapstructure:"apps"`

	// Paths defines directory paths used by GoMeta for input and output operations.
	Paths PathsConfig `yaml:"paths" mapstructure:"paths" validate:"required,paths_differ"`

	// Logging configures the logging behavior including level, format, and output destination.
	Logging LoggingConfig `yaml:"logging" mapstructure:"logging" validate:"required"`

	// Modules configures individual modules (parser, generator, builder, etc.)
	// and their module-specific settings.
	Modules ModulesConfig `yaml:"modules" mapstructure:"modules" validate:"required"`

	// Plugins configures the plugin system (optional feature).
	// If nil, the plugin system is disabled.
	Plugins *PluginsConfig `yaml:"plugins,omitempty" mapstructure:"plugins"`

	// Database contains database-specific settings.
	// Used for metadata generation and migration planning.
	Database DatabaseConfig `yaml:"database" mapstructure:"database"`
}

// AppConfig represents a single application in the project.
// Applications are logical subdivisions within a project, each with its own
// domain models and generated code.
type AppConfig struct {
	// Name is the application identifier (alphanumeric with dashes/underscores).
	// Used in generated code and file paths.
	Name string `yaml:"name" mapstructure:"name" validate:"required,alphanum_dash"`

	// Path is the directory containing this application's models.
	// Relative to project root or absolute path.
	Path string `yaml:"path" mapstructure:"path" validate:"required"`

	// Description is a human-readable description of the application (optional).
	Description string `yaml:"description" mapstructure:"description"`

	// Domains is the list of domain names this application uses (optional).
	// Used for code organization and import path generation.
	Domains []string `yaml:"domains" mapstructure:"domains"`
}

// ProjectConfig contains project-specific metadata.
// These settings identify the project and control where GoMeta operates.
type ProjectConfig struct {
	// Name is the project name.
	// Used in generated code comments, logs, and documentation.
	Name string `yaml:"name" mapstructure:"name" validate:"required"`

	// Module is the Go module path (e.g., github.com/user/myapp).
	// Used for import path generation in generated code.
	Module string `yaml:"module" mapstructure:"module" validate:"required"`

	// Root is the project root directory (relative or absolute path).
	// All other paths are resolved relative to this directory.
	// Default: "." (current directory)
	Root string `yaml:"root" mapstructure:"root" validate:"required"`
}

// PathsConfig defines directory paths used by GoMeta for input and output.
// All paths can be either absolute or relative to the project root.
type PathsConfig struct {
	// Models is the directory containing Go model files to be parsed.
	// GoMeta scans this directory recursively for annotated struct definitions.
	Models string `yaml:"models" mapstructure:"models" validate:"required,valid_path_format"`

	// Generated is the directory where generated code will be written.
	// This should be different from the models directory to avoid conflicts.
	Generated string `yaml:"generated" mapstructure:"generated" validate:"required,valid_path_format"`

	// Templates is the directory containing code generation templates.
	// Templates define how generated code is structured and formatted.
	Templates string `yaml:"templates" mapstructure:"templates" validate:"required,valid_path_format"`

	// Plugins is the directory containing plugin binaries (optional).
	// If nil, plugins are not used or are loaded from the default location.
	Plugins *string `yaml:"plugins,omitempty" mapstructure:"plugins"`
}

// LoggingConfig configures the logging behavior for GoMeta.
// It uses the same structure as internal/logger.Config for consistency.
type LoggingConfig struct {
	// Level specifies the minimum log level.
	// Valid values: "debug", "info", "warn", "error"
	// Default: "info"
	Level string `yaml:"level" mapstructure:"level" validate:"required,oneof=debug info warn error"`

	// Format specifies the output format.
	// Valid values: "text", "json"
	// Default: "text"
	Format string `yaml:"format" mapstructure:"format" validate:"required,oneof=text json"`

	// Output specifies the output destination (optional).
	// Valid values: "stdout", "stderr"
	// Default: "stdout"
	Output *string `yaml:"output,omitempty" mapstructure:"output" validate:"omitempty,oneof=stdout stderr"`
}

// ModulesConfig configures individual modules.
// Each module can be enabled/disabled and have module-specific configuration.
// Modules are optional and default to enabled for core modules (parser, generator)
// and disabled for optional modules (builder).
type ModulesConfig struct {
	// Parser configures the model parsing module.
	// The parser scans model files and extracts metadata from struct annotations.
	Parser *ModuleConfig `yaml:"parser,omitempty" mapstructure:"parser"`

	// Generator configures the code generation module.
	// The generator uses templates and metadata to produce Go code.
	Generator *ModuleConfig `yaml:"generator,omitempty" mapstructure:"generator"`

	// Builder configures the build/compilation module (optional).
	// The builder compiles generated code and produces executable binaries.
	Builder *ModuleConfig `yaml:"builder,omitempty" mapstructure:"builder"`
}

// ModuleConfig represents configuration for a single module.
// This structure is used for all modules to provide consistent configuration patterns.
type ModuleConfig struct {
	// Enabled determines whether this module is active.
	// Default: true for core modules (parser, generator)
	// Default: false for optional modules (builder)
	Enabled bool `yaml:"enabled" mapstructure:"enabled"`

	// Config contains module-specific configuration (free-form map).
	// The structure depends on the specific module.
	// Each module is responsible for validating and parsing its own config section.
	//
	// Example for parser module:
	//   config:
	//     exclude:
	//       - "*_test.go"
	//       - "*.bak"
	Config map[string]interface{} `yaml:"config,omitempty" mapstructure:"config"`
}

// PluginsConfig configures the plugin system (optional feature).
// If the entire Plugins section is omitted from Config, the plugin system is disabled.
type PluginsConfig struct {
	// Enabled determines whether the plugin system is active.
	// Default: false
	Enabled bool `yaml:"enabled" mapstructure:"enabled"`

	// Autoload determines whether plugins are loaded automatically on startup.
	// If false, plugins must be loaded manually via API calls.
	// Default: false
	Autoload bool `yaml:"autoload" mapstructure:"autoload"`
}

// DatabaseConfig contains database-specific settings.
// Currently used for metadata generation and migration planning.
type DatabaseConfig struct {
	// Dialect specifies the target database type.
	// Valid values: "sqlite", "sqlite3", "postgres", "mysql"
	// Default: "sqlite"
	Dialect string `yaml:"dialect" mapstructure:"dialect" validate:"omitempty,oneof=sqlite sqlite3 postgres mysql"`
}

// Watch watches for configuration file changes and calls the callback.
// This method is not yet implemented.
// DEPRECATED: This feature is planned for Phase 2.
func (c *Config) Watch(callback func(*Config)) error {
	return fmt.Errorf("configuration watching not yet implemented")
}
