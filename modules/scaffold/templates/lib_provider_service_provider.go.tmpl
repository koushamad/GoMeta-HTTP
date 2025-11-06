package provider

import (
	"database/sql"

	"github.com/labstack/echo/v4"
)

// ServiceProvider is the interface that all domain providers must implement
type ServiceProvider interface {
	// RegisterMiddleware registers domain-specific middleware
	// This is called before routes are registered
	RegisterMiddleware(group *echo.Group) error

	// RegisterRoutes registers all routes for the domain
	RegisterRoutes(group *echo.Group, db *sql.DB) error

	// Boot is called after all providers have registered their routes
	// Use this for any initialization that requires the full application to be set up
	Boot() error

	// GetName returns the name of the service provider
	GetName() string
}

// BaseServiceProvider provides a base implementation of ServiceProvider
// Domains can embed this to get default implementations
type BaseServiceProvider struct {
	name string
}

// NewBaseServiceProvider creates a new base service provider
func NewBaseServiceProvider(name string) *BaseServiceProvider {
	return &BaseServiceProvider{name: name}
}

// RegisterMiddleware provides a default empty implementation
func (b *BaseServiceProvider) RegisterMiddleware(group *echo.Group) error {
	return nil
}

// RegisterRoutes provides a default empty implementation
func (b *BaseServiceProvider) RegisterRoutes(group *echo.Group, db *sql.DB) error {
	return nil
}

// Boot provides a default empty implementation
func (b *BaseServiceProvider) Boot() error {
	return nil
}

// GetName returns the name of the service provider
func (b *BaseServiceProvider) GetName() string {
	return b.name
}
