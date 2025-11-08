// Package core provides backward-compatible access to configuration.
//
// DEPRECATED: This package is deprecated and will be removed in Phase 2.
// New code should import "github.com/kousha/gometa/internal/config" directly.
//
// This facade maintains backward compatibility for existing code during
// the Phase 1 refactoring. All functionality has been moved to internal/config.
//
// Migration guide:
//
//	Old: import "github.com/kousha/gometa/core"
//	New: import "github.com/kousha/gometa/internal/config"
//
//	Old: cfg := core.DefaultConfig()
//	New: cfg := config.DefaultConfig()
//
//	Old: cfg, err := core.LoadConfig("gometa.yaml")
//	New: cfg, err := config.Load("gometa.yaml")
//
// See Task 1.5.9 for automated import migration tooling.
package core

import (
	"github.com/kousha/gometa/internal/config"
)

// Type aliases for backward compatibility.
// All types are now defined in internal/config package.
type (
	// Config is an alias for config.Config.
	// DEPRECATED: Use config.Config directly.
	Config = config.Config

	// AppConfig is an alias for config.AppConfig.
	// DEPRECATED: Use config.AppConfig directly.
	AppConfig = config.AppConfig

	// ProjectConfig is an alias for config.ProjectConfig.
	// DEPRECATED: Use config.ProjectConfig directly.
	ProjectConfig = config.ProjectConfig

	// PathsConfig is an alias for config.PathsConfig.
	// DEPRECATED: Use config.PathsConfig directly.
	PathsConfig = config.PathsConfig

	// ModulesConfig is an alias for config.ModulesConfig.
	// DEPRECATED: Use config.ModulesConfig directly.
	ModulesConfig = config.ModulesConfig

	// ModuleConfig is an alias for config.ModuleConfig.
	// DEPRECATED: Use config.ModuleConfig directly.
	ModuleConfig = config.ModuleConfig

	// LoggingConfig is an alias for config.LoggingConfig.
	// DEPRECATED: Use config.LoggingConfig directly.
	LoggingConfig = config.LoggingConfig

	// PluginsConfig is an alias for config.PluginsConfig.
	// DEPRECATED: Use config.PluginsConfig directly.
	PluginsConfig = config.PluginsConfig

	// DatabaseConfig is an alias for config.DatabaseConfig.
	// DEPRECATED: Use config.DatabaseConfig directly.
	DatabaseConfig = config.DatabaseConfig
)

// DefaultConfig returns a configuration with sensible defaults.
// DEPRECATED: Use config.DefaultConfig() directly.
func DefaultConfig() *Config {
	return config.DefaultConfig()
}

// LoadConfig loads configuration from a specific file path.
// DEPRECATED: Use config.Load() directly.
func LoadConfig(path string) (*Config, error) {
	return config.Load(path)
}

// LoadConfigWithDefaults loads configuration with fallback to defaults.
// DEPRECATED: Use config.LoadWithDefaults() directly.
func LoadConfigWithDefaults() (*Config, error) {
	return config.LoadWithDefaults()
}
