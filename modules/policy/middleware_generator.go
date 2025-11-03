package policy

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// MiddlewareFramework represents supported HTTP frameworks
type MiddlewareFramework string

const (
	// FrameworkHTTP is the standard net/http framework
	FrameworkHTTP MiddlewareFramework = "http"
	// FrameworkGin is the Gin web framework
	FrameworkGin MiddlewareFramework = "gin"
	// FrameworkEcho is the Echo web framework
	FrameworkEcho MiddlewareFramework = "echo"
)

// MiddlewareConfig configures middleware generation
type MiddlewareConfig struct {
	// PackageName for generated code
	PackageName string

	// SubjectExtractor configuration
	SubjectExtractor SubjectExtractorConfig

	// ResourceExtractor configuration
	ResourceExtractor ResourceExtractorConfig

	// ErrorHandler configuration
	ErrorHandler ErrorHandlerConfig

	// AuditLogging enables audit logging in generated middleware
	AuditLogging bool

	// IncludeComments includes documentation comments
	IncludeComments bool
}

// SubjectExtractorConfig defines how to extract subject from request
type SubjectExtractorConfig struct {
	// Strategy: "header", "jwt", "session", "custom"
	Strategy string

	// For "header" strategy: header names to extract
	HeaderNames map[string]string // map[contextKey]headerName

	// For "jwt" strategy: JWT configuration
	JWTConfig *JWTConfig

	// For "custom" strategy: custom function name
	CustomFunctionName string
}

// JWTConfig configures JWT parsing
type JWTConfig struct {
	// HeaderName for JWT token (default: "Authorization")
	HeaderName string

	// TokenPrefix (default: "Bearer ")
	TokenPrefix string

	// ClaimsMapping maps JWT claims to context keys
	ClaimsMapping map[string]string // map[contextKey]claimName

	// SecretKeyVar variable name (for HS256)
	SecretKeyVar string

	// PublicKeyVar variable name (for RS256)
	PublicKeyVar string
}

// ResourceExtractorConfig defines how to extract resource from request
type ResourceExtractorConfig struct {
	// Strategy: "path", "query", "body", "custom"
	Strategy string

	// PathParams to extract (e.g., []string{"id", "user_id"})
	PathParams []string

	// QueryParams to extract
	QueryParams []string

	// BodyFields to extract (JSON field names)
	BodyFields []string

	// CustomFunctionName for custom extraction
	CustomFunctionName string
}

// ErrorHandlerConfig defines error response behavior
type ErrorHandlerConfig struct {
	// UnauthorizedStatus (default: 401)
	UnauthorizedStatus int

	// ForbiddenStatus (default: 403)
	ForbiddenStatus int

	// UnauthorizedMessage (default: "Unauthorized")
	UnauthorizedMessage string

	// ForbiddenMessage (default: "Forbidden")
	ForbiddenMessage string

	// JSONResponse formats errors as JSON
	JSONResponse bool

	// CustomHandlerName uses custom error handler function
	CustomHandlerName string
}

// DefaultMiddlewareConfig returns sensible defaults
func DefaultMiddlewareConfig() *MiddlewareConfig {
	return &MiddlewareConfig{
		PackageName: "middleware",
		SubjectExtractor: SubjectExtractorConfig{
			Strategy: "header",
			HeaderNames: map[string]string{
				"user_id": "X-User-ID",
				"roles":   "X-User-Roles",
			},
		},
		ResourceExtractor: ResourceExtractorConfig{
			Strategy:   "path",
			PathParams: []string{"id"},
		},
		ErrorHandler: ErrorHandlerConfig{
			UnauthorizedStatus:  401,
			ForbiddenStatus:     403,
			UnauthorizedMessage: "Unauthorized",
			ForbiddenMessage:    "Forbidden",
			JSONResponse:        true,
		},
		AuditLogging:    true,
		IncludeComments: true,
	}
}

// ValidateMiddlewareConfig validates the middleware configuration
func ValidateMiddlewareConfig(config *MiddlewareConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	if config.PackageName == "" {
		return fmt.Errorf("package name cannot be empty")
	}

	// Validate subject extractor
	switch config.SubjectExtractor.Strategy {
	case "header":
		if len(config.SubjectExtractor.HeaderNames) == 0 {
			return fmt.Errorf("header strategy requires at least one header name")
		}
	case "jwt":
		if config.SubjectExtractor.JWTConfig == nil {
			return fmt.Errorf("jwt strategy requires JWTConfig")
		}
		if err := validateJWTConfig(config.SubjectExtractor.JWTConfig); err != nil {
			return fmt.Errorf("invalid jwt config: %w", err)
		}
	case "session":
		// Session strategy validation (future implementation)
	case "custom":
		if config.SubjectExtractor.CustomFunctionName == "" {
			return fmt.Errorf("custom strategy requires function name")
		}
	default:
		return fmt.Errorf("invalid subject extractor strategy: %s", config.SubjectExtractor.Strategy)
	}

	// Validate resource extractor
	switch config.ResourceExtractor.Strategy {
	case "path":
		if len(config.ResourceExtractor.PathParams) == 0 {
			return fmt.Errorf("path strategy requires at least one path parameter")
		}
	case "query":
		if len(config.ResourceExtractor.QueryParams) == 0 {
			return fmt.Errorf("query strategy requires at least one query parameter")
		}
	case "body":
		if len(config.ResourceExtractor.BodyFields) == 0 {
			return fmt.Errorf("body strategy requires at least one body field")
		}
	case "custom":
		if config.ResourceExtractor.CustomFunctionName == "" {
			return fmt.Errorf("custom strategy requires function name")
		}
	default:
		return fmt.Errorf("invalid resource extractor strategy: %s", config.ResourceExtractor.Strategy)
	}

	// Validate error handler
	if config.ErrorHandler.UnauthorizedStatus < 100 || config.ErrorHandler.UnauthorizedStatus > 599 {
		return fmt.Errorf("invalid unauthorized status code: %d", config.ErrorHandler.UnauthorizedStatus)
	}
	if config.ErrorHandler.ForbiddenStatus < 100 || config.ErrorHandler.ForbiddenStatus > 599 {
		return fmt.Errorf("invalid forbidden status code: %d", config.ErrorHandler.ForbiddenStatus)
	}

	return nil
}

// validateJWTConfig validates JWT configuration
func validateJWTConfig(config *JWTConfig) error {
	if config.HeaderName == "" {
		return fmt.Errorf("jwt header name cannot be empty")
	}
	if len(config.ClaimsMapping) == 0 {
		return fmt.Errorf("jwt claims mapping cannot be empty")
	}
	if config.SecretKeyVar == "" && config.PublicKeyVar == "" {
		return fmt.Errorf("jwt config must specify either SecretKeyVar or PublicKeyVar")
	}
	return nil
}

// MiddlewareGenerator generates HTTP middleware code from policies
type MiddlewareGenerator struct {
	registry *PolicyStore
	logger   *slog.Logger
}

// NewMiddlewareGenerator creates a new middleware generator
func NewMiddlewareGenerator(registry *PolicyStore, logger *slog.Logger) *MiddlewareGenerator {
	if registry == nil {
		panic("registry cannot be nil")
	}
	if logger == nil {
		panic("logger cannot be nil")
	}

	return &MiddlewareGenerator{
		registry: registry,
		logger:   logger,
	}
}

// middlewareTemplateData holds data for template rendering
type middlewareTemplateData struct {
	// Package information
	PackageName     string
	IncludeComments bool

	// Policy information
	PolicyID          string
	PolicyName        string
	PolicyDescription string
	SafeName          string // Safe Go identifier

	// Configuration
	Config *MiddlewareConfig

	// Helper flags for templates
	UseJWT            bool
	UseCustomSubject  bool
	UseCustomResource bool
	UseCustomError    bool
}

// GenerateMiddleware generates middleware for a single policy
func (g *MiddlewareGenerator) GenerateMiddleware(
	policy *Policy,
	framework MiddlewareFramework,
	config *MiddlewareConfig,
) ([]byte, error) {
	if policy == nil {
		return nil, fmt.Errorf("policy cannot be nil")
	}

	if config == nil {
		config = DefaultMiddlewareConfig()
	}

	if err := ValidateMiddlewareConfig(config); err != nil {
		return nil, fmt.Errorf("invalid middleware config: %w", err)
	}

	g.logger.Debug("Generating middleware",
		"policy_id", policy.Name,
		"framework", framework,
		"package", config.PackageName)

	// Prepare template data
	data := &middlewareTemplateData{
		PackageName:       config.PackageName,
		IncludeComments:   config.IncludeComments,
		PolicyID:          policy.Name,
		PolicyName:        policy.Name,
		PolicyDescription: policy.Description,
		SafeName:          toSafeName(policy.Name),
		Config:            config,
		UseJWT:            config.SubjectExtractor.Strategy == "jwt",
		UseCustomSubject:  config.SubjectExtractor.Strategy == "custom",
		UseCustomResource: config.ResourceExtractor.Strategy == "custom",
		UseCustomError:    config.ErrorHandler.CustomHandlerName != "",
	}

	// Select template based on framework
	var tmpl *template.Template
	var err error

	switch framework {
	case FrameworkHTTP:
		tmpl, err = g.getHTTPTemplate()
	case FrameworkGin:
		tmpl, err = g.getGinTemplate()
	case FrameworkEcho:
		tmpl, err = g.getEchoTemplate()
	default:
		return nil, fmt.Errorf("unsupported framework: %s", framework)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get template for framework %s: %w", framework, err)
	}

	// Execute template
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	g.logger.Info("Middleware generated successfully",
		"policy_id", policy.Name,
		"framework", framework,
		"code_size", buf.Len())

	return buf.Bytes(), nil
}

// GenerateAllMiddleware generates middleware for all policies in the registry
func (g *MiddlewareGenerator) GenerateAllMiddleware(
	framework MiddlewareFramework,
	config *MiddlewareConfig,
) (map[string][]byte, error) {
	policies := g.registry.ListPolicies()

	if len(policies) == 0 {
		g.logger.Warn("No policies found in registry")
		return make(map[string][]byte), nil
	}

	g.logger.Info("Generating middleware for all policies",
		"count", len(policies),
		"framework", framework)

	result := make(map[string][]byte, len(policies))

	for _, policy := range policies {
		code, err := g.GenerateMiddleware(policy, framework, config)
		if err != nil {
			return nil, fmt.Errorf("failed to generate middleware for policy %s: %w", policy.Name, err)
		}
		result[policy.Name] = code
	}

	g.logger.Info("All middleware generated successfully",
		"policies_count", len(result))

	return result, nil
}

// GenerateToFile writes generated middleware to a file
func (g *MiddlewareGenerator) GenerateToFile(
	policy *Policy,
	framework MiddlewareFramework,
	config *MiddlewareConfig,
	filePath string,
) error {
	if filePath == "" {
		return fmt.Errorf("file path cannot be empty")
	}

	code, err := g.GenerateMiddleware(policy, framework, config)
	if err != nil {
		return fmt.Errorf("failed to generate middleware: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Write file
	if err := os.WriteFile(filePath, code, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", filePath, err)
	}

	g.logger.Info("Middleware written to file",
		"policy_id", policy.Name,
		"file_path", filePath,
		"size", len(code))

	return nil
}

// getHTTPTemplate returns the template for net/http middleware
func (g *MiddlewareGenerator) getHTTPTemplate() (*template.Template, error) {
	return template.New("http").Parse(httpMiddlewareTemplate)
}

// getGinTemplate returns the template for Gin middleware
func (g *MiddlewareGenerator) getGinTemplate() (*template.Template, error) {
	return template.New("gin").Parse(ginMiddlewareTemplate)
}

// getEchoTemplate returns the template for Echo middleware
func (g *MiddlewareGenerator) getEchoTemplate() (*template.Template, error) {
	return template.New("echo").Parse(echoMiddlewareTemplate)
}

// Helper function to convert policy name to safe Go identifier
func toSafeMiddlewareName(name string) string {
	// Remove "Policy" suffix if present
	name = strings.TrimSuffix(name, " Policy")
	// Remove spaces and special characters
	safe := strings.ReplaceAll(name, " ", "")
	safe = strings.ReplaceAll(safe, "-", "")
	safe = strings.ReplaceAll(safe, "_", "")
	return safe
}

// toSafeName converts a string to a safe Go identifier
func toSafeName(s string) string {
	if s == "" {
		return "GeneratedPolicy"
	}

	// Replace spaces, hyphens, and other non-alphanumeric chars with underscores
	var result strings.Builder
	for i, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			result.WriteRune(r)
		} else if i > 0 && result.Len() > 0 {
			// Add underscore if not at start and we have content
			lastChar := result.String()[result.Len()-1]
			if lastChar != '_' {
				result.WriteRune('_')
			}
		}
	}

	name := result.String()

	// Ensure it starts with a letter
	if len(name) > 0 && (name[0] < 'A' || (name[0] > 'Z' && name[0] < 'a') || name[0] > 'z') {
		name = "Policy_" + name
	}

	// Handle empty result
	if name == "" {
		return "GeneratedPolicy"
	}

	return name
}
