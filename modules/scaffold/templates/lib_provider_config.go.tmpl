package provider

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// AppConfig represents application metadata
type AppConfig struct {
	Name        string `yaml:"name"`
	Version     string `yaml:"version"`
	Environment string `yaml:"environment"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port        int    `yaml:"port"`
	Host        string `yaml:"host"`
	Timeout     string `yaml:"timeout"`
	MaxBodySize string `yaml:"max_body_size"`
}

// GetTimeoutDuration converts timeout string to time.Duration
func (s *ServerConfig) GetTimeoutDuration() (time.Duration, error) {
	return time.ParseDuration(s.Timeout)
}

// DomainConfig represents a single domain configuration
type DomainConfig struct {
	Enabled         bool   `yaml:"enabled"`
	Path            string `yaml:"path"`
	RoutePrefix     string `yaml:"route_prefix"`
	MiddlewareGroup string `yaml:"middleware_group"`
	AutoRegister    bool   `yaml:"auto_register"`
}

// CORSConfig represents CORS configuration
type CORSConfig struct {
	AllowedOrigins   []string `yaml:"allowed_origins"`
	AllowedMethods   []string `yaml:"allowed_methods"`
	AllowedHeaders   []string `yaml:"allowed_headers"`
	ExposedHeaders   []string `yaml:"exposed_headers"`
	AllowCredentials bool     `yaml:"allow_credentials"`
	MaxAge           int      `yaml:"max_age"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Dialect         string `yaml:"dialect"`
	DSN             string `yaml:"dsn"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime string `yaml:"conn_max_lifetime"`
}

// GetConnMaxLifetime converts connection lifetime string to time.Duration
func (d *DatabaseConfig) GetConnMaxLifetime() (time.Duration, error) {
	if d.ConnMaxLifetime == "" {
		return 0, nil
	}
	return time.ParseDuration(d.ConnMaxLifetime)
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// Config represents the complete provider configuration
type Config struct {
	App              AppConfig                `yaml:"app"`
	Server           ServerConfig             `yaml:"server"`
	GlobalMiddleware []string                 `yaml:"global_middleware"`
	MiddlewareGroups map[string][]string      `yaml:"middleware_groups"`
	Domains          map[string]*DomainConfig `yaml:"domains"`
	CORS             CORSConfig               `yaml:"cors"`
	Database         DatabaseConfig           `yaml:"database"`
	Logging          LoggingConfig            `yaml:"logging"`
}

// LoadConfig loads configuration with hierarchical override:
// 1. Load base config from root gometa.yaml
// 2. Optionally load and merge app-specific config from basePath/provider.yaml
// 3. Environment variables override both
func LoadConfig(basePath string) (*Config, error) {
	// Get environment
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = os.Getenv("ENV")
	}
	if env == "" {
		env = "development"
	}

	// Load root configuration from gometa.yaml
	var config Config
	rootConfig := "gometa.yaml"
	if data, err := os.ReadFile(rootConfig); err == nil {
		// Parse root config (gometa.yaml structure is different, extract relevant parts)
		var rootCfg map[string]interface{}
		if err := yaml.Unmarshal(data, &rootCfg); err == nil {
			// Extract project name for app defaults
			if project, ok := rootCfg["project"].(map[string]interface{}); ok {
				if name, ok := project["name"].(string); ok {
					config.App.Name = name
					config.App.Version = "1.0.0"
					config.App.Environment = env
				}
			}

			// Extract and set base configuration from gometa.yaml
			if db, ok := rootCfg["database"].(map[string]interface{}); ok {
				if dialect, ok := db["dialect"].(string); ok {
					config.Database.Dialect = dialect
				}
			}
			if server, ok := rootCfg["server"].(map[string]interface{}); ok {
				if host, ok := server["host"].(string); ok {
					config.Server.Host = host
				}
				if port, ok := server["port"].(int); ok {
					config.Server.Port = port
				}
			}
			if logging, ok := rootCfg["logging"].(map[string]interface{}); ok {
				if format, ok := logging["format"].(string); ok {
					config.Logging.Format = format
				}
				if level, ok := logging["level"].(string); ok {
					config.Logging.Level = level
				}
				if output, ok := logging["output"].(string); ok {
					config.Logging.Output = output
				}
			}

			// Extract CORS defaults if they exist
			// Set default CORS settings
			config.CORS = CORSConfig{
				AllowedOrigins:   []string{"*"},
				AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
				AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization"},
				ExposedHeaders:   []string{},
				AllowCredentials: false,
				MaxAge:           3600,
			}

			// Set default middleware
			config.GlobalMiddleware = []string{"logger", "recover", "cors"}
			config.MiddlewareGroups = map[string][]string{
				"api": {"request_id", "body_limit"},
				"web": {"secure"},
			}
		}
	}

	// Try to load app-specific configuration (optional override)
	appConfigFile := basePath + "/provider.yaml"
	if data, err := os.ReadFile(appConfigFile); err == nil {
		// App-specific config exists, merge it over base config
		var appConfig Config
		if err := yaml.Unmarshal(data, &appConfig); err != nil {
			return nil, fmt.Errorf("failed to parse app config file %s: %w", appConfigFile, err)
		}
		// Merge app config over base config (app config takes precedence)
		mergeConfig(&config, &appConfig)
	}

	// Set defaults if not provided
	if config.Server.Timeout == "" {
		config.Server.Timeout = "30s"
	}
	if config.Server.MaxBodySize == "" {
		config.Server.MaxBodySize = "10M"
	}
	if config.Database.MaxOpenConns == 0 {
		config.Database.MaxOpenConns = 25
	}
	if config.Database.MaxIdleConns == 0 {
		config.Database.MaxIdleConns = 5
	}
	if config.Database.ConnMaxLifetime == "" {
		config.Database.ConnMaxLifetime = "5m"
	}
	if config.Database.DSN == "" {
		config.Database.DSN = "./database/sqlite.db"
	}

	// Expand environment variables in configuration
	expandEnvVars(&config)

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &config, nil
}

// mergeConfig merges source config into destination (source takes precedence)
func mergeConfig(dst, src *Config) {
	// Merge App config
	if src.App.Name != "" {
		dst.App = src.App
	}

	// Merge Server config
	if src.Server.Port != 0 {
		dst.Server.Port = src.Server.Port
	}
	if src.Server.Host != "" {
		dst.Server.Host = src.Server.Host
	}
	if src.Server.Timeout != "" {
		dst.Server.Timeout = src.Server.Timeout
	}
	if src.Server.MaxBodySize != "" {
		dst.Server.MaxBodySize = src.Server.MaxBodySize
	}

	// Merge Database config
	if src.Database.Dialect != "" {
		dst.Database.Dialect = src.Database.Dialect
	}
	if src.Database.DSN != "" {
		dst.Database.DSN = src.Database.DSN
	}
	if src.Database.MaxOpenConns != 0 {
		dst.Database.MaxOpenConns = src.Database.MaxOpenConns
	}
	if src.Database.MaxIdleConns != 0 {
		dst.Database.MaxIdleConns = src.Database.MaxIdleConns
	}
	if src.Database.ConnMaxLifetime != "" {
		dst.Database.ConnMaxLifetime = src.Database.ConnMaxLifetime
	}

	// Merge Logging config
	if src.Logging.Level != "" {
		dst.Logging.Level = src.Logging.Level
	}
	if src.Logging.Format != "" {
		dst.Logging.Format = src.Logging.Format
	}
	if src.Logging.Output != "" {
		dst.Logging.Output = src.Logging.Output
	}

	// Merge CORS config
	if len(src.CORS.AllowedOrigins) > 0 {
		dst.CORS = src.CORS
	}

	// Merge Middleware
	if len(src.GlobalMiddleware) > 0 {
		dst.GlobalMiddleware = src.GlobalMiddleware
	}
	if len(src.MiddlewareGroups) > 0 {
		dst.MiddlewareGroups = src.MiddlewareGroups
	}

	// Merge Domains
	if len(src.Domains) > 0 {
		dst.Domains = src.Domains
	}
}

// expandEnvVars expands environment variables in configuration values
func expandEnvVars(config *Config) {
	// Expand database DSN
	config.Database.DSN = expandEnvVar(config.Database.DSN)

	// Expand logging output
	config.Logging.Output = expandEnvVar(config.Logging.Output)
}

// expandEnvVar expands environment variables in format ${VAR:default}
func expandEnvVar(value string) string {
	if !strings.Contains(value, "${") {
		return value
	}

	// Simple implementation for ${VAR:default} format
	start := strings.Index(value, "${")
	end := strings.Index(value, "}")
	if start == -1 || end == -1 || end <= start {
		return value
	}

	varExpr := value[start+2 : end]
	parts := strings.SplitN(varExpr, ":", 2)
	varName := parts[0]
	defaultValue := ""
	if len(parts) > 1 {
		defaultValue = parts[1]
	}

	envValue := os.Getenv(varName)
	if envValue == "" {
		envValue = defaultValue
	}

	return value[:start] + envValue + value[end+1:]
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	// Validate app config
	if config.App.Name == "" {
		return fmt.Errorf("app.name is required")
	}

	// Validate server config
	if config.Server.Port <= 0 || config.Server.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535")
	}
	if config.Server.Host == "" {
		return fmt.Errorf("server.host is required")
	}

	// Validate timeout format
	if config.Server.Timeout != "" {
		if _, err := time.ParseDuration(config.Server.Timeout); err != nil {
			return fmt.Errorf("server.timeout has invalid format: %w", err)
		}
	}

	// Validate database config
	if config.Database.Dialect == "" {
		return fmt.Errorf("database.dialect is required")
	}
	if config.Database.DSN == "" {
		return fmt.Errorf("database.dsn is required")
	}

	// Validate domains
	for name, domain := range config.Domains {
		if domain.Enabled && domain.Path == "" {
			return fmt.Errorf("domain %s: path is required when enabled", name)
		}
		if domain.Enabled && domain.RoutePrefix == "" {
			return fmt.Errorf("domain %s: route_prefix is required when enabled", name)
		}
	}

	return nil
}

// GetEnabledDomains returns a list of enabled domain names
func (c *Config) GetEnabledDomains() []string {
	var enabled []string
	for name, domain := range c.Domains {
		if domain.Enabled {
			enabled = append(enabled, name)
		}
	}
	return enabled
}
