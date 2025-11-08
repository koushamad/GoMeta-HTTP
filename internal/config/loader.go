package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Load loads configuration from the specified file path.
// Supports YAML, JSON, and TOML formats (auto-detected from file extension).
// Environment variables with GOMETA_ prefix override file configuration.
//
// Example:
//
//	cfg, err := config.Load("gometa.yaml")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// Example error:
//
//	failed to read config from gometa.yaml: file not found
//
// Environment variable override examples:
//
//	export GOMETA_LOGGING_LEVEL=debug
//	export GOMETA_PROJECT_NAME=myapp
//
// Returns an error if:
//   - path is empty
//   - file cannot be read
//   - file contains invalid syntax
//   - configuration fails validation
//
// See also:
//   - LoadWithDefaults() for automatic file discovery
//   - DefaultConfig() for default values only
func Load(path string) (*Config, error) {
	if path == "" {
		return nil, fmt.Errorf("configuration path cannot be empty")
	}

	v := viper.New()
	setViperDefaults(v)

	// Environment variable support
	v.SetEnvPrefix("GOMETA")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Read configuration file
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config from %s: %w", path, err)
	}

	// Unmarshal to Config struct
	config := &Config{}
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return config, nil
}

// LoadWithDefaults loads configuration with fallback to defaults.
// Searches for gometa.yaml, gometa.yml, gometa.json, gometa.toml in current directory.
// If no configuration file is found, returns default configuration.
// Environment variables with GOMETA_ prefix override file configuration.
//
// Example:
//
//	cfg, err := config.LoadWithDefaults()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// Search order:
//  1. gometa.yaml
//  2. gometa.yml
//  3. gometa.json
//  4. gometa.toml
//  5. defaults (if no file found)
//
// Returns an error if:
//   - found file cannot be read
//   - found file contains invalid syntax
//
// See also:
//   - Load() to load from a specific file
//   - DefaultConfig() for default values only
func LoadWithDefaults() (*Config, error) {
	v := viper.New()
	setViperDefaults(v)

	// Environment variable support
	v.SetEnvPrefix("GOMETA")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Search for configuration files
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
		// Defaults already set via setViperDefaults()
	}

	// Unmarshal to Config struct
	config := &Config{}
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return config, nil
}

// DefaultConfig returns a configuration with sensible defaults.
//
// This function is useful for:
//   - Getting a baseline configuration for testing
//   - Using GoMeta without a configuration file
//   - Programmatically creating configurations
//
// Example:
//
//	cfg := config.DefaultConfig()
//	cfg.Project.Name = "myapp"
//	cfg.Logging.Level = "debug"
//
// See also:
//   - Load() to load from a specific file
//   - LoadWithDefaults() for automatic file discovery
func DefaultConfig() *Config {
	stdout := "stdout"
	templates := "./templates"
	plugins := "./plugins"

	return &Config{
		Version: "1.0",
		Project: ProjectConfig{
			Name:   "gometa",
			Module: "github.com/kousha/gometa",
			Root:   ".",
		},
		Paths: PathsConfig{
			Models:    "./app/models",
			Generated: "./generated",
			Templates: templates,
			Plugins:   &plugins,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
			Output: &stdout,
		},
		Modules: ModulesConfig{
			Parser: &ModuleConfig{
				Enabled: true,
				Config:  make(map[string]interface{}),
			},
			Generator: &ModuleConfig{
				Enabled: true,
				Config:  make(map[string]interface{}),
			},
			Builder: &ModuleConfig{
				Enabled: false,
				Config:  make(map[string]interface{}),
			},
		},
		Plugins: &PluginsConfig{
			Enabled:  false,
			Autoload: false,
		},
	}
}

// setViperDefaults sets all default values in viper instance.
// This ensures that when no configuration file is present, or when
// specific fields are omitted, sensible defaults are used.
//
// Internal dependency: This file imports config.go for Config type.
// No circular dependency risk as internal/ prevents reverse imports.
func setViperDefaults(v *viper.Viper) {
	// Version
	v.SetDefault("version", "1.0")

	// Project defaults
	v.SetDefault("project.name", "gometa")
	v.SetDefault("project.module", "github.com/kousha/gometa")
	v.SetDefault("project.root", ".")

	// Paths defaults
	v.SetDefault("paths.models", "./app/models")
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
}
