package provider

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// MiddlewareFunc is a function that returns Echo middleware
type MiddlewareFunc func(*Config) echo.MiddlewareFunc

// MiddlewareRegistry stores middleware mappings
type MiddlewareRegistry struct {
	middlewares map[string]MiddlewareFunc
	config      *Config
}

// NewMiddlewareRegistry creates a new middleware registry
func NewMiddlewareRegistry(config *Config) *MiddlewareRegistry {
	registry := &MiddlewareRegistry{
		middlewares: make(map[string]MiddlewareFunc),
		config:      config,
	}

	// Register built-in middleware
	registry.registerBuiltInMiddleware()

	return registry
}

// registerBuiltInMiddleware registers all built-in middleware
func (r *MiddlewareRegistry) registerBuiltInMiddleware() {
	// Logger middleware
	r.Register("logger", func(cfg *Config) echo.MiddlewareFunc {
		return middleware.LoggerWithConfig(middleware.LoggerConfig{
			Format: "[${time_rfc3339}] ${status} ${method} ${uri} (${latency_human})\n",
		})
	})

	// Recover middleware
	r.Register("recover", func(cfg *Config) echo.MiddlewareFunc {
		return middleware.Recover()
	})

	// CORS middleware
	r.Register("cors", func(cfg *Config) echo.MiddlewareFunc {
		return middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins:     cfg.CORS.AllowedOrigins,
			AllowMethods:     cfg.CORS.AllowedMethods,
			AllowHeaders:     cfg.CORS.AllowedHeaders,
			ExposeHeaders:    cfg.CORS.ExposedHeaders,
			AllowCredentials: cfg.CORS.AllowCredentials,
			MaxAge:           cfg.CORS.MaxAge,
		})
	})

	// Body limit middleware
	r.Register("body_limit", func(cfg *Config) echo.MiddlewareFunc {
		return middleware.BodyLimit(cfg.Server.MaxBodySize)
	})

	// Request ID middleware
	r.Register("request_id", func(cfg *Config) echo.MiddlewareFunc {
		return middleware.RequestID()
	})

	// Secure middleware
	r.Register("secure", func(cfg *Config) echo.MiddlewareFunc {
		return middleware.Secure()
	})

	// Gzip middleware
	r.Register("gzip", func(cfg *Config) echo.MiddlewareFunc {
		return middleware.Gzip()
	})
}

// Register adds a middleware to the registry
func (r *MiddlewareRegistry) Register(name string, fn MiddlewareFunc) {
	r.middlewares[name] = fn
}

// Get retrieves a middleware by name
func (r *MiddlewareRegistry) Get(name string) (echo.MiddlewareFunc, error) {
	fn, ok := r.middlewares[name]
	if !ok {
		return nil, fmt.Errorf("middleware %s not found in registry", name)
	}
	return fn(r.config), nil
}

// Has checks if middleware exists in registry
func (r *MiddlewareRegistry) Has(name string) bool {
	_, ok := r.middlewares[name]
	return ok
}

// GetMiddlewareList returns middleware functions for a list of names
func (r *MiddlewareRegistry) GetMiddlewareList(names []string) ([]echo.MiddlewareFunc, error) {
	var middlewares []echo.MiddlewareFunc
	for _, name := range names {
		mw, err := r.Get(name)
		if err != nil {
			return nil, err
		}
		middlewares = append(middlewares, mw)
	}
	return middlewares, nil
}

// ValidateMiddleware validates that all middleware in the list exist
func (r *MiddlewareRegistry) ValidateMiddleware(names []string) error {
	for _, name := range names {
		if !r.Has(name) {
			return fmt.Errorf("middleware %s is not registered", name)
		}
	}
	return nil
}

// ListRegistered returns a list of all registered middleware names
func (r *MiddlewareRegistry) ListRegistered() []string {
	names := make([]string, 0, len(r.middlewares))
	for name := range r.middlewares {
		names = append(names, name)
	}
	return names
}
