// Package config provides configuration loading and validation for GoMeta.
//
// This file (defaults.go) defines all default configuration values used when
// no configuration file is present or when specific fields are omitted.
//
// Default values are production-ready and follow these principles:
//   - Core modules enabled (parser, generator)
//   - Optional modules disabled (builder, plugins)
//   - Human-readable logging (text format, info level)
//   - Standard directory conventions (app/models, generated)
//
// See DefaultConfig() for complete default configuration.
package config

// Default configuration constants.
// These values are chosen for production readiness and sensible behavior.
const (
	// DefaultVersion is the configuration format version.
	// Why: Version 1.0 is the stable configuration format.
	DefaultVersion = "1.0"

	// DefaultProjectName is the default project identifier.
	// Why: Provides a clear placeholder that users will replace.
	DefaultProjectName = "gometa"

	// DefaultProjectModule is the default Go module path.
	// Why: Matches the project's canonical import path.
	DefaultProjectModule = "github.com/kousha/gometa"

	// DefaultProjectRoot is the default project root directory.
	// Why: "." represents the current directory (most common use case).
	DefaultProjectRoot = "."

	// Path defaults

	// DefaultModelsPath is the default location for model files.
	// Why: "./app/models" follows Rails/Laravel convention for domain models.
	DefaultModelsPath = "./app/models"

	// DefaultGeneratedPath is the default output directory for generated code.
	// Why: "./generated" clearly indicates auto-generated content.
	DefaultGeneratedPath = "./generated"

	// DefaultTemplatesPath is the default location for code templates.
	// Why: "./templates" is standard for template storage.
	DefaultTemplatesPath = "./templates"

	// DefaultPluginsPath is the default location for plugin binaries.
	// Why: "./plugins" provides clear separation of plugin code.
	DefaultPluginsPath = "./plugins"

	// Logging defaults

	// DefaultLoggingLevel is the default log level.
	// Why: "info" balances verbosity and usefulness (not too noisy, not too quiet).
	DefaultLoggingLevel = "info"

	// DefaultLoggingFormat is the default log output format.
	// Why: "text" is human-readable for development and debugging.
	DefaultLoggingFormat = "text"

	// DefaultLoggingOutput is the default log output destination.
	// Why: "stdout" is standard for CLI tools and containerized applications.
	DefaultLoggingOutput = "stdout"

	// Module defaults

	// DefaultParserEnabled indicates if parser module is enabled by default.
	// Why: Core functionality - required for GoMeta to work.
	DefaultParserEnabled = true

	// DefaultGeneratorEnabled indicates if generator module is enabled by default.
	// Why: Core functionality - required for code generation.
	DefaultGeneratorEnabled = true

	// DefaultBuilderEnabled indicates if builder module is enabled by default.
	// Why: Optional feature - users opt-in for compilation.
	DefaultBuilderEnabled = false

	// Plugin defaults

	// DefaultPluginsEnabled indicates if plugin system is enabled by default.
	// Why: Optional feature - reduces complexity for basic use cases.
	DefaultPluginsEnabled = false

	// DefaultPluginsAutoload indicates if plugins auto-load on startup.
	// Why: Explicit loading gives users control over plugin initialization.
	DefaultPluginsAutoload = false
)

// DefaultConfig returns a Config with production-ready default values.
//
// All fields are populated with sensible defaults that allow GoMeta to run
// without a configuration file. Users can override specific values using:
//   - Configuration files (gometa.yaml)
//   - Environment variables (GOMETA_* prefix)
//   - Programmatic configuration
//
// The returned configuration:
//   - Enables core modules (parser, generator)
//   - Disables optional modules (builder, plugins)
//   - Uses human-readable logging (text format, info level)
//   - Follows common directory conventions (app/models, generated)
//
// Example usage:
//
//	cfg := config.DefaultConfig()
//	cfg.Project.Name = "myapp"
//	cfg.Logging.Level = "debug"
//
// See also:
//   - Load() to load from a specific file
//   - LoadWithDefaults() for automatic file discovery
func DefaultConfig() *Config {
	return &Config{
		Version:  DefaultVersion,
		Project:  defaultProjectConfig(),
		Apps:     []AppConfig{}, // Empty by default
		Paths:    defaultPathsConfig(),
		Logging:  defaultLoggingConfig(),
		Modules:  defaultModulesConfig(),
		Plugins:  defaultPluginsConfig(),
		Database: defaultDatabaseConfig(),
	}
}

// defaultDatabaseConfig returns default database configuration.
func defaultDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Dialect: "sqlite", // Default to SQLite
	}
}

// defaultProjectConfig returns default project configuration.
func defaultProjectConfig() ProjectConfig {
	return ProjectConfig{
		Name:   DefaultProjectName,
		Module: DefaultProjectModule,
		Root:   DefaultProjectRoot,
	}
}

// defaultPathsConfig returns default paths configuration.
func defaultPathsConfig() PathsConfig {
	plugins := DefaultPluginsPath
	return PathsConfig{
		Models:    DefaultModelsPath,
		Generated: DefaultGeneratedPath,
		Templates: DefaultTemplatesPath,
		Plugins:   &plugins,
	}
}

// defaultLoggingConfig returns default logging configuration.
func defaultLoggingConfig() LoggingConfig {
	output := DefaultLoggingOutput
	return LoggingConfig{
		Level:  DefaultLoggingLevel,
		Format: DefaultLoggingFormat,
		Output: &output,
	}
}

// defaultModulesConfig returns default modules configuration.
func defaultModulesConfig() ModulesConfig {
	return ModulesConfig{
		Parser:    defaultParserConfig(),
		Generator: defaultGeneratorConfig(),
		Builder:   defaultBuilderConfig(),
	}
}

// defaultParserConfig returns default parser module configuration.
func defaultParserConfig() *ModuleConfig {
	return &ModuleConfig{
		Enabled: DefaultParserEnabled,
		Config:  make(map[string]interface{}),
	}
}

// defaultGeneratorConfig returns default generator module configuration.
func defaultGeneratorConfig() *ModuleConfig {
	return &ModuleConfig{
		Enabled: DefaultGeneratorEnabled,
		Config:  make(map[string]interface{}),
	}
}

// defaultBuilderConfig returns default builder module configuration.
func defaultBuilderConfig() *ModuleConfig {
	return &ModuleConfig{
		Enabled: DefaultBuilderEnabled,
		Config:  make(map[string]interface{}),
	}
}

// defaultPluginsConfig returns default plugins configuration.
func defaultPluginsConfig() *PluginsConfig {
	return &PluginsConfig{
		Enabled:  DefaultPluginsEnabled,
		Autoload: DefaultPluginsAutoload,
	}
}

// setViperDefaults applies default values to a Viper instance.
//
// This function is used internally by Load() and LoadWithDefaults() to ensure
// that when configuration fields are omitted, sensible defaults are used.
//
// The defaults set here MUST match the values returned by DefaultConfig()
// to ensure consistency between file-based and programmatic configuration.
//
// Internal use only - not exported for public API.
func setViperDefaults(v interface{ SetDefault(string, interface{}) }) {
	// Version
	v.SetDefault("version", DefaultVersion)

	// Project defaults
	v.SetDefault("project.name", DefaultProjectName)
	v.SetDefault("project.module", DefaultProjectModule)
	v.SetDefault("project.root", DefaultProjectRoot)

	// Apps defaults (empty array)
	v.SetDefault("apps", []AppConfig{})

	// Paths defaults
	v.SetDefault("paths.models", DefaultModelsPath)
	v.SetDefault("paths.generated", DefaultGeneratedPath)
	v.SetDefault("paths.templates", DefaultTemplatesPath)
	v.SetDefault("paths.plugins", DefaultPluginsPath)

	// Logging defaults
	v.SetDefault("logging.level", DefaultLoggingLevel)
	v.SetDefault("logging.format", DefaultLoggingFormat)
	v.SetDefault("logging.output", DefaultLoggingOutput)

	// Modules defaults
	v.SetDefault("modules.parser.enabled", DefaultParserEnabled)
	v.SetDefault("modules.parser.config", map[string]interface{}{})
	v.SetDefault("modules.generator.enabled", DefaultGeneratorEnabled)
	v.SetDefault("modules.generator.config", map[string]interface{}{})
	v.SetDefault("modules.builder.enabled", DefaultBuilderEnabled)
	v.SetDefault("modules.builder.config", map[string]interface{}{})

	// Plugins defaults
	v.SetDefault("plugins.enabled", DefaultPluginsEnabled)
	v.SetDefault("plugins.autoload", DefaultPluginsAutoload)

	// Database defaults
	v.SetDefault("database.dialect", "sqlite")
}
