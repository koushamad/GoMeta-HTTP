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

	// Validate configuration
	if err := Validate(config); err != nil {
		return nil, err
	}

	// Store metadata for watching (logger and eventBus can be set later)
	SetMetadata(config, path, nil, nil)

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
	foundFilename := ""
	for _, filename := range []string{"gometa.yaml", "gometa.yml", "gometa.json", "gometa.toml"} {
		if _, err := os.Stat(filename); err == nil {
			v.SetConfigFile(filename)
			if err := v.ReadInConfig(); err != nil {
				return nil, fmt.Errorf("failed to read config from %s: %w", filename, err)
			}
			configFound = true
			foundFilename = filename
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

	// Validate configuration
	if err := Validate(config); err != nil {
		return nil, err
	}

	// Store metadata for watching (only if config file was found)
	if configFound {
		SetMetadata(config, foundFilename, nil, nil)
	}

	return config, nil
}

// DefaultConfig returns a configuration with sensible defaults.
// This function has been moved to defaults.go for better organization.
// Kept here for backward compatibility and convenience.
//
// See defaults.go for implementation details.
