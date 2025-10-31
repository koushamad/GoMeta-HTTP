package policy

import (
	"strings"
	"testing"
)

func TestNewMiddlewareGenerator(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	if generator == nil {
		t.Fatal("Expected non-nil generator")
	}

	if generator.registry != registry {
		t.Error("Expected generator to use provided registry")
	}

	if generator.engine != engine {
		t.Error("Expected generator to use provided engine")
	}
}

func TestGenerateMiddleware(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:        "/api/users",
			Method:      "GET",
			Resource:    "user",
			Action:      ActionList,
			RequireAuth: true,
			AllowedRoles: []string{"admin", "user"},
		},
	}

	config := MiddlewareConfig{
		PackageName:   "middleware",
		FrameworkType: "stdlib",
	}

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	if code == "" {
		t.Fatal("Expected non-empty code")
	}

	// Verify code contains expected elements
	expectedStrings := []string{
		"package middleware",
		"PolicyEnforcer",
		"NewPolicyEnforcer",
		"extractUserFromRequest",
		"ActionList",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(code, expected) {
			t.Errorf("Expected code to contain %q", expected)
		}
	}
}

func TestGenerateMiddlewareValidation(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	tests := []struct {
		name        string
		endpoints   []EndpointPolicy
		config      MiddlewareConfig
		expectError bool
	}{
		{
			name:        "empty endpoints",
			endpoints:   []EndpointPolicy{},
			config:      MiddlewareConfig{},
			expectError: true,
		},
		{
			name: "valid endpoints",
			endpoints: []EndpointPolicy{
				{Path: "/api/users", Method: "GET", Resource: "user", Action: ActionRead},
			},
			config:      MiddlewareConfig{},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := generator.GenerateMiddleware(tt.endpoints, tt.config)
			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestGenerateMiddlewareStdlib(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:         "/api/users/:id",
			Method:       "PUT",
			Resource:     "user",
			Action:       ActionUpdate,
			RequireAuth:  true,
			AllowedRoles: []string{"admin"},
			RequireOwnership: true,
			OwnershipField: "user_id",
		},
	}

	config := MiddlewareConfig{
		PackageName:    "middleware",
		FrameworkType:  "stdlib",
		UseContext:     true,
		AuthHeaderName: "X-Auth-Token",
	}

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	// Verify stdlib-specific elements
	expectedStrings := []string{
		"net/http",
		"http.HandlerFunc",
		"http.Error",
		"X-Auth-Token",
		"RequireOwnership",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(code, expected) {
			t.Errorf("Expected code to contain %q", expected)
		}
	}
}

func TestGenerateMiddlewareGin(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:        "/api/posts",
			Method:      "POST",
			Resource:    "post",
			Action:      ActionCreate,
			RequireAuth: true,
			AllowedRoles: []string{"user"},
		},
	}

	config := MiddlewareConfig{
		PackageName:   "middleware",
		FrameworkType: "gin",
	}

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	// Verify Gin-specific elements
	expectedStrings := []string{
		"github.com/gin-gonic/gin",
		"gin.HandlerFunc",
		"c.JSON",
		"c.Abort",
		"c.Next",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(code, expected) {
			t.Errorf("Expected code to contain %q", expected)
		}
	}
}

func TestGenerateMiddlewareEcho(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:        "/api/comments",
			Method:      "DELETE",
			Resource:    "comment",
			Action:      ActionDelete,
			RequireAuth: true,
		},
	}

	config := MiddlewareConfig{
		PackageName:   "middleware",
		FrameworkType: "echo",
	}

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	// Verify Echo-specific elements
	expectedStrings := []string{
		"github.com/labstack/echo/v4",
		"echo.MiddlewareFunc",
		"echo.HandlerFunc",
		"echo.NewHTTPError",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(code, expected) {
			t.Errorf("Expected code to contain %q", expected)
		}
	}
}

func TestGenerateMiddlewareChi(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:        "/api/products",
			Method:      "GET",
			Resource:    "product",
			Action:      ActionRead,
			RequireAuth: false,
		},
	}

	config := MiddlewareConfig{
		PackageName:   "middleware",
		FrameworkType: "chi",
	}

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	// Verify Chi-specific elements
	expectedStrings := []string{
		"net/http",
		"http.Handler",
		"http.HandlerFunc",
		"ServeHTTP",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(code, expected) {
			t.Errorf("Expected code to contain %q", expected)
		}
	}
}

func TestGenerateFunctionName(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	tests := []struct {
		endpoint EndpointPolicy
		expected string
	}{
		{
			endpoint: EndpointPolicy{Path: "/api/users", Method: "GET"},
			expected: "RequireGetApiUsers",
		},
		{
			endpoint: EndpointPolicy{Path: "/api/users/:id", Method: "PUT"},
			expected: "RequirePutApiUsersId",
		},
		{
			endpoint: EndpointPolicy{Path: "/api/posts/:id/comments", Method: "POST"},
			expected: "RequirePostApiPostsIdComments",
		},
	}

	for _, tt := range tests {
		t.Run(tt.endpoint.Path, func(t *testing.T) {
			result := generator.generateFunctionName(tt.endpoint)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestGenerateMiddlewareMultipleEndpoints(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:        "/api/users",
			Method:      "GET",
			Resource:    "user",
			Action:      ActionList,
			RequireAuth: true,
		},
		{
			Path:        "/api/users/:id",
			Method:      "GET",
			Resource:    "user",
			Action:      ActionRead,
			RequireAuth: true,
		},
		{
			Path:        "/api/users",
			Method:      "POST",
			Resource:    "user",
			Action:      ActionCreate,
			RequireAuth: true,
			AllowedRoles: []string{"admin"},
		},
	}

	config := MiddlewareConfig{
		PackageName:   "middleware",
		FrameworkType: "stdlib",
	}

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	// Verify all endpoint functions are generated
	expectedFunctions := []string{
		"RequireGetApiUsers",
		"RequireGetApiUsersId",
		"RequirePostApiUsers",
	}

	for _, funcName := range expectedFunctions {
		if !strings.Contains(code, funcName) {
			t.Errorf("Expected code to contain function %q", funcName)
		}
	}
}

func TestGenerateMiddlewareWithOwnership(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:             "/api/posts/:id",
			Method:           "PUT",
			Resource:         "post",
			Action:           ActionUpdate,
			RequireAuth:      true,
			RequireOwnership: true,
			OwnershipField:   "author_id",
		},
	}

	config := MiddlewareConfig{
		PackageName:   "middleware",
		FrameworkType: "stdlib",
	}

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	// Verify ownership check elements
	expectedStrings := []string{
		"RequireOwnership",
		"Check ownership",
		"resourceID",
		"userID",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(code, expected) {
			t.Errorf("Expected code to contain %q", expected)
		}
	}
}

func TestGenerateMiddlewareDefaultConfig(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:     "/api/test",
			Method:   "GET",
			Resource: "test",
			Action:   ActionRead,
		},
	}

	config := MiddlewareConfig{} // Empty config

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	// Verify defaults are applied
	if !strings.Contains(code, "package middleware") {
		t.Error("Expected default package name 'middleware'")
	}

	if !strings.Contains(code, "Authorization") {
		t.Error("Expected default auth header 'Authorization'")
	}
}

func TestGenerateMiddlewareAllFrameworks(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:        "/api/test",
			Method:      "GET",
			Resource:    "test",
			Action:      ActionRead,
			RequireAuth: true,
		},
	}

	frameworks := []string{"stdlib", "gin", "echo", "chi"}

	for _, framework := range frameworks {
		t.Run(framework, func(t *testing.T) {
			config := MiddlewareConfig{
				PackageName:   "middleware",
				FrameworkType: framework,
			}

			code, err := generator.GenerateMiddleware(endpoints, config)
			if err != nil {
				t.Fatalf("GenerateMiddleware failed for %s: %v", framework, err)
			}

			if code == "" {
				t.Errorf("Expected non-empty code for %s", framework)
			}

			// Verify basic structure
			if !strings.Contains(code, "package middleware") {
				t.Errorf("Missing package declaration for %s", framework)
			}

			if !strings.Contains(code, "PolicyEnforcer") {
				t.Errorf("Missing PolicyEnforcer for %s", framework)
			}
		})
	}
}

func TestGenerateMiddlewareCustomImport(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	endpoints := []EndpointPolicy{
		{
			Path:     "/api/test",
			Method:   "GET",
			Resource: "test",
			Action:   ActionRead,
		},
	}

	config := MiddlewareConfig{
		PackageName:   "auth",
		ImportPath:    "github.com/example/models",
		FrameworkType: "stdlib",
	}

	code, err := generator.GenerateMiddleware(endpoints, config)
	if err != nil {
		t.Fatalf("GenerateMiddleware failed: %v", err)
	}

	if !strings.Contains(code, "package auth") {
		t.Error("Expected custom package name")
	}

	if !strings.Contains(code, "github.com/example/models") {
		t.Error("Expected custom import path")
	}
}

func TestGenerateMiddlewareActions(t *testing.T) {
	registry := NewPolicyRegistry()
	engine := NewPolicyEngine(registry)
	generator := NewMiddlewareGenerator(registry, engine)

	actions := []Action{ActionRead, ActionWrite, ActionCreate, ActionUpdate, ActionDelete, ActionList}

	for _, action := range actions {
		t.Run(string(action), func(t *testing.T) {
			endpoints := []EndpointPolicy{
				{
					Path:     "/api/test",
					Method:   "GET",
					Resource: "test",
					Action:   action,
				},
			}

			config := MiddlewareConfig{
				FrameworkType: "stdlib",
			}

			code, err := generator.GenerateMiddleware(endpoints, config)
			if err != nil {
				t.Fatalf("GenerateMiddleware failed: %v", err)
			}

			expectedConstant := toActionConstant(action)
			if !strings.Contains(code, expectedConstant) {
				t.Errorf("Expected code to contain action constant %q", expectedConstant)
			}
		})
	}
}
