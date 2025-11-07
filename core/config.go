package core

import (
	"fmt"
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// Config holds application-wide configuration
type Config struct {
	// Version of the configuration format
	Version string `mapstructure:"version"`

	// Project configuration
	Project ProjectConfig `mapstructure:"project"`

	// Applications in this project
	Apps []AppConfig `mapstructure:"apps"`

	// Paths configuration
	Paths PathsConfig `mapstructure:"paths"`

	// Modules configuration
	Modules ModulesConfig `mapstructure:"modules"`

	// Logging configuration
	Logging LoggingConfig `mapstructure:"logging"`

	// Plugins configuration
	Plugins PluginsConfig `mapstructure:"plugins"`

	// Database configuration
	Database DatabaseConfig `mapstructure:"database"`
}

// AppConfig represents a single application in the project
type AppConfig struct {
	Name        string   `mapstructure:"name" validate:"required,alphanum_dash"`
	Path        string   `mapstructure:"path" validate:"required"`
	Description string   `mapstructure:"description"`
	Domains     []string `mapstructure:"domains"` // List of domain names this app uses
}

// ProjectConfig contains project-level settings
type ProjectConfig struct {
	Name   string `mapstructure:"name" validate:"required,alphanum_dash"`
	Module string `mapstructure:"module" validate:"required"`
	Root   string `mapstructure:"root" validate:"required,direxists"`
}

// PathsConfig contains all path configurations
type PathsConfig struct {
	Models    string `mapstructure:"models" validate:"required,direxists"`
	Generated string `mapstructure:"generated" validate:"required"`
	Templates string `mapstructure:"templates" validate:"omitempty,direxists"`
	Plugins   string `mapstructure:"plugins" validate:"omitempty,direxists"`
}

// ModulesConfig contains module-specific settings
type ModulesConfig struct {
	Parser    ModuleConfig `mapstructure:"parser"`
	Generator ModuleConfig `mapstructure:"generator"`
	Builder   ModuleConfig `mapstructure:"builder"`
}

// ModuleConfig represents configuration for a single module
type ModuleConfig struct {
	Enabled bool                   `mapstructure:"enabled"`
	Config  map[string]interface{} `mapstructure:"config"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `mapstructure:"level" validate:"required,loglevel"`
	Format string `mapstructure:"format" validate:"required,logformat"`
	Output string `mapstructure:"output" validate:"required,logoutput"` // "stdout" or "stderr"
}

// PluginsConfig contains plugin system settings
type PluginsConfig struct {
	Enabled  bool `mapstructure:"enabled"`
	Autoload bool `mapstructure:"autoload"`
}

// DatabaseConfig contains database settings
type DatabaseConfig struct {
	Dialect string `mapstructure:"dialect" validate:"omitempty,oneof=sqlite sqlite3 postgres mysql"` // sqlite, sqlite3, postgres, mysql
}

// DefaultConfig returns a configuration with sensible defaults
// Kept for backward compatibility with existing code
func DefaultConfig() *Config {
	return &Config{
		Version: "1.0",
		Project: ProjectConfig{
			Name:   "gometa",
			Module: "github.com/kousha/gometa",
			Root:   ".",
		},
		Paths: PathsConfig{
			Models:    "./app",
			Generated: "./generated",
			Templates: "./templates",
			Plugins:   "./plugins",
		},
		Modules: ModulesConfig{
			Parser: ModuleConfig{
				Enabled: true,
				Config:  make(map[string]interface{}),
			},
			Generator: ModuleConfig{
				Enabled: true,
				Config:  make(map[string]interface{}),
			},
			Builder: ModuleConfig{
				Enabled: false,
				Config:  make(map[string]interface{}),
			},
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
			Output: "stdout",
		},
		Plugins: PluginsConfig{
			Enabled:  false,
			Autoload: false,
		},
		Database: DatabaseConfig{
			Dialect: "sqlite", // Default to SQLite
		},
	}
}

// setViperDefaults sets all default values in viper
func setViperDefaults(v *viper.Viper) {
	// Version
	v.SetDefault("version", "1.0")

	// Project defaults
	v.SetDefault("project.name", "gometa")
	v.SetDefault("project.module", "github.com/kousha/gometa")
	v.SetDefault("project.root", ".")

	// Paths defaults
	v.SetDefault("paths.models", "./app")
	v.SetDefault("paths.generated", "./generated")
	v.SetDefault("paths.templates", "./templates")
	v.SetDefault("paths.plugins", "./plugins")

	// Modules defaults
	v.SetDefault("modules.parser.enabled", true)
	v.SetDefault("modules.parser.config", map[string]interface{}{})
	v.SetDefault("modules.generator.enabled", true)
	v.SetDefault("modules.generator.config", map[string]interface{}{})
	v.SetDefault("modules.builder.enabled", false)
	v.SetDefault("modules.builder.config", map[string]interface{}{})

	// Logging defaults
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "text")
	v.SetDefault("logging.output", "stdout")

	// Plugins defaults
	v.SetDefault("plugins.enabled", false)
	v.SetDefault("plugins.autoload", false)

	// Database defaults
	v.SetDefault("database.dialect", "sqlite")
}

// LoadConfig loads configuration from a specific file path
// Supports YAML, JSON, and TOML formats
// Environment variables with GOMETA_ prefix override file configuration
func LoadConfig(path string) (*Config, error) {
	if path == "" {
		return nil, fmt.Errorf("configuration path cannot be empty")
	}

	v := viper.New()

	// Set all defaults
	setViperDefaults(v)

	// Set environment variable support
	v.SetEnvPrefix("GOMETA")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Set and read configuration file
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config from %s: %w", path, err)
	}

	// Unmarshal to Config struct
	config := &Config{}
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// LoadConfigWithDefaults loads configuration with fallback to defaults
// Searches for gometa.yaml, gometa.json, gometa.toml in current directory
// If none found, returns defaults
// Environment variables with GOMETA_ prefix override file configuration
func LoadConfigWithDefaults() (*Config, error) {
	v := viper.New()

	// Set all defaults
	setViperDefaults(v)

	// Set environment variable support
	v.SetEnvPrefix("GOMETA")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Try to read configuration file from current directory
	// Searches in order: gometa.yaml, gometa.json, gometa.toml
	configFound := false
	for _, filename := range []string{"gometa.yaml", "gometa.yml", "gometa.json", "gometa.toml"} {
		if _, err := os.Stat(filename); err == nil {
			v.SetConfigFile(filename)
			if err := v.ReadInConfig(); err != nil {
				return nil, fmt.Errorf("failed to read config from %s: %w", filename, err)
			}
			configFound = true
			break
		}
	}

	// If no config file found, use defaults only
	if !configFound {
		// Defaults already set, no file to read
	}

	// Unmarshal to Config struct
	config := &Config{}
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// validateBusinessRules validates business logic rules that go beyond struct validation.
// Returns a slice of errors for all violations found.
func (c *Config) validateBusinessRules() []error {
	var errors []error

	// Rule 1: REMOVED - In DDD architecture, models are inside domain directories
	// Models and generated can now be the same path (./app/domain)

	// Rule 2: Templates directory must exist if specified (non-empty)
	if c.Paths.Templates != "" {
		if _, err := os.Stat(c.Paths.Templates); os.IsNotExist(err) {
			errors = append(errors, fmt.Errorf(
				"paths.templates is specified ('%s') but does not exist\n"+
					"  Suggested fix: Create the directory with: mkdir -p %s",
				c.Paths.Templates, c.Paths.Templates,
			))
		}
	}

	// Rule 3: Plugins directory must exist if plugins are enabled
	if c.Plugins.Enabled {
		if c.Paths.Plugins == "" {
			errors = append(errors, fmt.Errorf(
				"plugins.enabled is true but paths.plugins is not specified\n"+
					"  Suggested fix: Set paths.plugins to a valid directory path (e.g., './plugins')",
			))
		} else if _, err := os.Stat(c.Paths.Plugins); os.IsNotExist(err) {
			errors = append(errors, fmt.Errorf(
				"plugins.enabled is true but paths.plugins ('%s') does not exist\n"+
					"  Suggested fix: Create the directory with: mkdir -p %s",
				c.Paths.Plugins, c.Paths.Plugins,
			))
		}
	}

	// Rule 4: Project root must exist and be a directory
	if c.Project.Root != "" {
		info, err := os.Stat(c.Project.Root)
		if os.IsNotExist(err) {
			errors = append(errors, fmt.Errorf(
				"project.root ('%s') does not exist\n"+
					"  Suggested fix: Create the directory with: mkdir -p %s",
				c.Project.Root, c.Project.Root,
			))
		} else if err == nil && !info.IsDir() {
			errors = append(errors, fmt.Errorf(
				"project.root ('%s') exists but is not a directory\n"+
					"  Suggested fix: Specify a valid directory path for project.root",
				c.Project.Root,
			))
		}
	}

	return errors
}

// Validate validates the configuration using a two-phase approach:
// Phase 1: Struct validation using validation tags
// Phase 2: Business rule validation
// Returns an error with all violations formatted in a user-friendly way
func (c *Config) Validate() error {
	var allErrors []string

	// Phase 1: Struct validation using go-playground/validator
	validate := getValidator()
	if err := validate.Struct(c); err != nil {
		// Check if it's validation errors
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			// Format validation errors
			formattedErr := formatValidationErrors(validationErrs)
			allErrors = append(allErrors, formattedErr)
		} else {
			// Unexpected error type
			return fmt.Errorf("validation error: %w", err)
		}
	}

	// Phase 2: Business rule validation
	businessErrors := c.validateBusinessRules()
	for _, err := range businessErrors {
		allErrors = append(allErrors, err.Error())
	}

	// If there are any errors, combine them and return
	if len(allErrors) > 0 {
		// If we have both struct validation errors and business rule errors
		// struct validation errors are already formatted with "Configuration validation failed:"
		// so we need to handle this carefully
		if len(allErrors) == 1 {
			return fmt.Errorf("%s", allErrors[0])
		}

		// Multiple error groups - combine them
		var finalErrors []string
		for _, errStr := range allErrors {
			// Strip "Configuration validation failed:\n" prefix if present
			cleaned := strings.TrimPrefix(errStr, "Configuration validation failed:\n")
			finalErrors = append(finalErrors, cleaned)
		}

		return fmt.Errorf("Configuration validation failed:\n%s",
			strings.Join(finalErrors, "\n"))
	}

	return nil
}

// Watch watches for configuration file changes and calls the callback
// This is optional and can be used for hot-reload functionality
func (c *Config) Watch(callback func(*Config)) error {
	// TODO: Implement configuration watching with Viper
	// This is an optional feature for Phase 2
	return fmt.Errorf("configuration watching not yet implemented")
}
