package policy

import (
	"fmt"
	"strings"
	"text/template"
)

// MiddlewareGenerator generates HTTP middleware for policy enforcement
type MiddlewareGenerator struct {
	registry *PolicyRegistry
	engine   *PolicyEngine
}

// NewMiddlewareGenerator creates a new middleware generator
func NewMiddlewareGenerator(registry *PolicyRegistry, engine *PolicyEngine) *MiddlewareGenerator {
	return &MiddlewareGenerator{
		registry: registry,
		engine:   engine,
	}
}

// EndpointPolicy represents policy configuration for an HTTP endpoint
type EndpointPolicy struct {
	Path        string   // URL path (e.g., "/api/users/:id")
	Method      string   // HTTP method (GET, POST, PUT, DELETE)
	Resource    string   // Resource name (e.g., "user")
	Action      Action   // Action to check (e.g., ActionRead, ActionUpdate)
	RequireAuth bool     // Whether authentication is required
	AllowedRoles []string // Roles allowed to access this endpoint
	RequireOwnership bool // Whether ownership check is required
	OwnershipField string // Field to check for ownership (e.g., "user_id")
}

// MiddlewareConfig configures middleware generation
type MiddlewareConfig struct {
	PackageName    string
	ImportPath     string
	FrameworkType  string // "stdlib", "gin", "echo", "chi"
	UseContext     bool   // Whether to use context for user info
	AuthHeaderName string // Header name for auth token (default: "Authorization")
}

type middlewareTemplateData struct {
	PackageName    string
	ImportPath     string
	FrameworkType  string
	UseContext     bool
	AuthHeaderName string
	Endpoints      []endpointData
}

type endpointData struct {
	Path             string
	Method           string
	Resource         string
	Action           string
	ActionConstant   string
	RequireAuth      bool
	AllowedRoles     []string
	RequireOwnership bool
	OwnershipField   string
	FunctionName     string
}

// GenerateMiddleware generates middleware code for endpoints
func (g *MiddlewareGenerator) GenerateMiddleware(endpoints []EndpointPolicy, config MiddlewareConfig) (string, error) {
	if len(endpoints) == 0 {
		return "", fmt.Errorf("at least one endpoint required")
	}

	if config.PackageName == "" {
		config.PackageName = "middleware"
	}

	if config.FrameworkType == "" {
		config.FrameworkType = "stdlib"
	}

	if config.AuthHeaderName == "" {
		config.AuthHeaderName = "Authorization"
	}

	tmpl := g.getTemplate(config.FrameworkType)

	data := middlewareTemplateData{
		PackageName:    config.PackageName,
		ImportPath:     config.ImportPath,
		FrameworkType:  config.FrameworkType,
		UseContext:     config.UseContext,
		AuthHeaderName: config.AuthHeaderName,
		Endpoints:      []endpointData{},
	}

	for _, endpoint := range endpoints {
		ed := endpointData{
			Path:             endpoint.Path,
			Method:           endpoint.Method,
			Resource:         endpoint.Resource,
			Action:           string(endpoint.Action),
			ActionConstant:   toActionConstant(endpoint.Action),
			RequireAuth:      endpoint.RequireAuth,
			AllowedRoles:     endpoint.AllowedRoles,
			RequireOwnership: endpoint.RequireOwnership,
			OwnershipField:   endpoint.OwnershipField,
			FunctionName:     g.generateFunctionName(endpoint),
		}
		data.Endpoints = append(data.Endpoints, ed)
	}

	t, err := template.New("middleware").Parse(tmpl)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// generateFunctionName creates a function name from endpoint
func (g *MiddlewareGenerator) generateFunctionName(endpoint EndpointPolicy) string {
	// Convert path to function name: /api/users/:id -> ApiUsersId
	path := strings.ReplaceAll(endpoint.Path, "/", " ")
	path = strings.ReplaceAll(path, ":", "")
	path = strings.ReplaceAll(path, "-", " ")
	path = strings.Title(path)
	path = strings.ReplaceAll(path, " ", "")

	method := strings.Title(strings.ToLower(endpoint.Method))

	return fmt.Sprintf("Require%s%s", method, path)
}

// getTemplate returns the appropriate template for the framework
func (g *MiddlewareGenerator) getTemplate(framework string) string {
	switch framework {
	case "gin":
		return g.getGinTemplate()
	case "echo":
		return g.getEchoTemplate()
	case "chi":
		return g.getChiTemplate()
	default:
		return g.getStdlibTemplate()
	}
}

// getStdlibTemplate returns standard library HTTP middleware template
func (g *MiddlewareGenerator) getStdlibTemplate() string {
	return `package {{ .PackageName }}

import (
	"context"
	"net/http"
	"strings"

	"github.com/kousha/gometa/modules/policy"
{{ if .ImportPath }}	"{{ .ImportPath }}"{{ end }}
)

// PolicyEnforcer enforces policy on HTTP endpoints
type PolicyEnforcer struct {
	engine *policy.PolicyEngine
}

// NewPolicyEnforcer creates a new policy enforcer
func NewPolicyEnforcer(engine *policy.PolicyEngine) *PolicyEnforcer {
	return &PolicyEnforcer{
		engine: engine,
	}
}

// extractUserFromRequest extracts user information from request
func (pe *PolicyEnforcer) extractUserFromRequest(r *http.Request) map[string]interface{} {
	user := make(map[string]interface{})

	// Extract from Authorization header
	authHeader := r.Header.Get("{{ .AuthHeaderName }}")
	if authHeader != "" {
		// Parse Bearer token or custom auth
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 {
			user["token"] = parts[1]
		}
	}

{{ if .UseContext }}
	// Extract from context if available
	if userID := r.Context().Value("user_id"); userID != nil {
		user["user_id"] = userID
	}
	if roles := r.Context().Value("roles"); roles != nil {
		user["roles"] = roles
	}
{{ end }}

	return user
}

{{ range .Endpoints }}
// {{ .FunctionName }} enforces policy for {{ .Method }} {{ .Path }}
func (pe *PolicyEnforcer) {{ .FunctionName }}(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		{{ if .RequireAuth }}
		// Extract user information
		user := pe.extractUserFromRequest(r)

		// Check authentication
		if len(user) == 0 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		{{ end }}

		{{ if .AllowedRoles }}
		// Check roles
		userRoles, ok := user["roles"].([]string)
		if !ok {
			http.Error(w, "Forbidden: missing roles", http.StatusForbidden)
			return
		}

		allowed := false
		allowedRoles := []string{ {{ range .AllowedRoles }}"{{ . }}", {{ end }} }
		for _, role := range userRoles {
			for _, allowedRole := range allowedRoles {
				if role == allowedRole {
					allowed = true
					break
				}
			}
		}

		if !allowed {
			http.Error(w, "Forbidden: insufficient permissions", http.StatusForbidden)
			return
		}
		{{ end }}

		{{ if .RequireOwnership }}
		// RequireOwnership: Check ownership
		resourceID := r.URL.Query().Get("id")
		if resourceID == "" {
			http.Error(w, "Bad Request: missing resource ID", http.StatusBadRequest)
			return
		}

		userID, ok := user["user_id"].(string)
		if !ok {
			http.Error(w, "Forbidden: cannot verify ownership", http.StatusForbidden)
			return
		}

		// Ownership check would be implemented here
		// This is a placeholder for the actual ownership verification
		{{ end }}

		// Evaluate policy
		ctx := &policy.EvaluationContext{
			Subject:  user,
			Resource: map[string]interface{}{"type": "{{ .Resource }}"},
			Action:   policy.{{ .ActionConstant }},
		}

		result, err := pe.engine.Evaluate(ctx)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if result.Decision != policy.EffectAllow {
			http.Error(w, "Forbidden: " + result.Reason, http.StatusForbidden)
			return
		}

		// Policy check passed, proceed
		next(w, r)
	}
}
{{ end }}
`
}

// getGinTemplate returns Gin framework middleware template
func (g *MiddlewareGenerator) getGinTemplate() string {
	return `package {{ .PackageName }}

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/kousha/gometa/modules/policy"
{{ if .ImportPath }}	"{{ .ImportPath }}"{{ end }}
)

// PolicyEnforcer enforces policy on Gin endpoints
type PolicyEnforcer struct {
	engine *policy.PolicyEngine
}

// NewPolicyEnforcer creates a new policy enforcer
func NewPolicyEnforcer(engine *policy.PolicyEngine) *PolicyEnforcer {
	return &PolicyEnforcer{
		engine: engine,
	}
}

{{ range .Endpoints }}
// {{ .FunctionName }} enforces policy for {{ .Method }} {{ .Path }}
func (pe *PolicyEnforcer) {{ .FunctionName }}() gin.HandlerFunc {
	return func(c *gin.Context) {
		{{ if .RequireAuth }}
		// Extract user from context
		userVal, exists := c.Get("user")
		if !exists {
			c.JSON(401, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		user := userVal.(map[string]interface{})
		{{ else }}
		user := make(map[string]interface{})
		{{ end }}

		{{ if .AllowedRoles }}
		// Check roles
		roles, ok := user["roles"].([]string)
		if !ok {
			c.JSON(403, gin.H{"error": "Forbidden: missing roles"})
			c.Abort()
			return
		}

		allowed := false
		allowedRoles := []string{ {{ range .AllowedRoles }}"{{ . }}", {{ end }} }
		for _, role := range roles {
			for _, allowedRole := range allowedRoles {
				if role == allowedRole {
					allowed = true
					break
				}
			}
		}

		if !allowed {
			c.JSON(403, gin.H{"error": "Forbidden: insufficient permissions"})
			c.Abort()
			return
		}
		{{ end }}

		// Evaluate policy
		ctx := &policy.EvaluationContext{
			Subject:  user,
			Resource: map[string]interface{}{"type": "{{ .Resource }}"},
			Action:   policy.{{ .ActionConstant }},
		}

		result, err := pe.engine.Evaluate(ctx)
		if err != nil {
			c.JSON(500, gin.H{"error": "Internal Server Error"})
			c.Abort()
			return
		}

		if result.Decision != policy.EffectAllow {
			c.JSON(403, gin.H{"error": result.Reason})
			c.Abort()
			return
		}

		c.Next()
	}
}
{{ end }}
`
}

// getEchoTemplate returns Echo framework middleware template
func (g *MiddlewareGenerator) getEchoTemplate() string {
	return `package {{ .PackageName }}

import (
	"github.com/labstack/echo/v4"
	"github.com/kousha/gometa/modules/policy"
{{ if .ImportPath }}	"{{ .ImportPath }}"{{ end }}
)

// PolicyEnforcer enforces policy on Echo endpoints
type PolicyEnforcer struct {
	engine *policy.PolicyEngine
}

// NewPolicyEnforcer creates a new policy enforcer
func NewPolicyEnforcer(engine *policy.PolicyEngine) *PolicyEnforcer {
	return &PolicyEnforcer{
		engine: engine,
	}
}

{{ range .Endpoints }}
// {{ .FunctionName }} enforces policy for {{ .Method }} {{ .Path }}
func (pe *PolicyEnforcer) {{ .FunctionName }}() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			{{ if .RequireAuth }}
			user := c.Get("user").(map[string]interface{})
			if user == nil {
				return echo.NewHTTPError(401, "Unauthorized")
			}
			{{ else }}
			user := make(map[string]interface{})
			{{ end }}

			// Evaluate policy
			ctx := &policy.EvaluationContext{
				Subject:  user,
				Resource: map[string]interface{}{"type": "{{ .Resource }}"},
				Action:   policy.{{ .ActionConstant }},
			}

			result, err := pe.engine.Evaluate(ctx)
			if err != nil {
				return echo.NewHTTPError(500, "Internal Server Error")
			}

			if result.Decision != policy.EffectAllow {
				return echo.NewHTTPError(403, result.Reason)
			}

			return next(c)
		}
	}
}
{{ end }}
`
}

// getChiTemplate returns Chi framework middleware template
func (g *MiddlewareGenerator) getChiTemplate() string {
	return `package {{ .PackageName }}

import (
	"net/http"

	"github.com/kousha/gometa/modules/policy"
{{ if .ImportPath }}	"{{ .ImportPath }}"{{ end }}
)

// PolicyEnforcer enforces policy on Chi endpoints
type PolicyEnforcer struct {
	engine *policy.PolicyEngine
}

// NewPolicyEnforcer creates a new policy enforcer
func NewPolicyEnforcer(engine *policy.PolicyEngine) *PolicyEnforcer {
	return &PolicyEnforcer{
		engine: engine,
	}
}

{{ range .Endpoints }}
// {{ .FunctionName }} enforces policy for {{ .Method }} {{ .Path }}
func (pe *PolicyEnforcer) {{ .FunctionName }}(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		{{ if .RequireAuth }}
		user := r.Context().Value("user").(map[string]interface{})
		if user == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		{{ else }}
		user := make(map[string]interface{})
		{{ end }}

		// Evaluate policy
		ctx := &policy.EvaluationContext{
			Subject:  user,
			Resource: map[string]interface{}{"type": "{{ .Resource }}"},
			Action:   policy.{{ .ActionConstant }},
		}

		result, err := pe.engine.Evaluate(ctx)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if result.Decision != policy.EffectAllow {
			http.Error(w, result.Reason, http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
{{ end }}
`
}
