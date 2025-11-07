package provider

import (
	"database/sql"
	"fmt"

	"github.com/labstack/echo/v4"
)

// DomainLoader is a function type that loads domain service providers
// This allows applications to inject their domain-specific loading logic
type DomainLoader func(name string, config *DomainConfig) (ServiceProvider, error)

// Provider manages the application's service providers
type Provider struct {
	config             *Config
	echo               *echo.Echo
	db                 *sql.DB
	middlewareRegistry *MiddlewareRegistry
	serviceProviders   []ServiceProvider
	domainLoader       DomainLoader
}

// NewProvider creates a new provider instance
func NewProvider(configPath string, db *sql.DB, domainLoader DomainLoader) (*Provider, error) {
	// Load configuration
	config, err := LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Create middleware registry
	middlewareRegistry := NewMiddlewareRegistry(config)

	// Validate all middleware in configuration exists
	if err := middlewareRegistry.ValidateMiddleware(config.GlobalMiddleware); err != nil {
		return nil, fmt.Errorf("global middleware validation failed: %w", err)
	}

	for group, middlewares := range config.MiddlewareGroups {
		if err := middlewareRegistry.ValidateMiddleware(middlewares); err != nil {
			return nil, fmt.Errorf("middleware group %s validation failed: %w", group, err)
		}
	}

	return &Provider{
		config:             config,
		echo:               e,
		db:                 db,
		middlewareRegistry: middlewareRegistry,
		serviceProviders:   make([]ServiceProvider, 0),
		domainLoader:       domainLoader,
	}, nil
}

// RegisterGlobalMiddleware registers global middleware
func (p *Provider) RegisterGlobalMiddleware() error {
	middlewares, err := p.middlewareRegistry.GetMiddlewareList(p.config.GlobalMiddleware)
	if err != nil {
		return fmt.Errorf("failed to get global middleware: %w", err)
	}

	for _, mw := range middlewares {
		p.echo.Use(mw)
	}

	return nil
}

// RegisterDomains registers all enabled domains
func (p *Provider) RegisterDomains() error {
	for name, domainConfig := range p.config.Domains {
		if !domainConfig.Enabled {
			continue
		}

		// Load domain's service provider using the injected loader
		provider, err := p.domainLoader(name, domainConfig)
		if err != nil {
			return fmt.Errorf("failed to load domain %s: %w", name, err)
		}

		// Create route group with prefix
		group := p.echo.Group(domainConfig.RoutePrefix)

		// Apply middleware group if specified
		if domainConfig.MiddlewareGroup != "" {
			middlewareNames, ok := p.config.MiddlewareGroups[domainConfig.MiddlewareGroup]
			if ok {
				middlewares, err := p.middlewareRegistry.GetMiddlewareList(middlewareNames)
				if err != nil {
					return fmt.Errorf("failed to get middleware for group %s: %w", domainConfig.MiddlewareGroup, err)
				}
				for _, mw := range middlewares {
					group.Use(mw)
				}
			}
		}

		// Register domain-specific middleware
		if err := provider.RegisterMiddleware(group); err != nil {
			return fmt.Errorf("failed to register middleware for domain %s: %w", name, err)
		}

		// Register domain routes
		if domainConfig.AutoRegister {
			if err := provider.RegisterRoutes(group, p.db); err != nil {
				return fmt.Errorf("failed to register routes for domain %s: %w", name, err)
			}
		}

		// Store provider for boot phase
		p.serviceProviders = append(p.serviceProviders, provider)
	}

	return nil
}

// Boot calls the Boot method on all registered service providers
func (p *Provider) Boot() error {
	for _, provider := range p.serviceProviders {
		if err := provider.Boot(); err != nil {
			return fmt.Errorf("failed to boot provider %s: %w", provider.GetName(), err)
		}
	}
	return nil
}

// GetEcho returns the Echo instance
func (p *Provider) GetEcho() *echo.Echo {
	return p.echo
}

// GetConfig returns the configuration
func (p *Provider) GetConfig() *Config {
	return p.config
}

// GetDB returns the database connection
func (p *Provider) GetDB() *sql.DB {
	return p.db
}

// GetMiddlewareRegistry returns the middleware registry
func (p *Provider) GetMiddlewareRegistry() *MiddlewareRegistry {
	return p.middlewareRegistry
}

// Setup performs the complete provider setup
func (p *Provider) Setup() error {
	// Register global middleware
	if err := p.RegisterGlobalMiddleware(); err != nil {
		return fmt.Errorf("failed to register global middleware: %w", err)
	}

	// Register all domains
	if err := p.RegisterDomains(); err != nil {
		return fmt.Errorf("failed to register domains: %w", err)
	}

	// Boot all service providers
	if err := p.Boot(); err != nil {
		return fmt.Errorf("failed to boot providers: %w", err)
	}

	return nil
}

// Start starts the HTTP server
func (p *Provider) Start() error {
	address := fmt.Sprintf("%s:%d", p.config.Server.Host, p.config.Server.Port)
	return p.echo.Start(address)
}
