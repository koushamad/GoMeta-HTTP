package policy

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultMiddlewareConfig(t *testing.T) {
	config := DefaultMiddlewareConfig()

	if config == nil {
		t.Fatal("Expected non-nil config")
	}

	if config.PackageName != "middleware" {
		t.Errorf("Expected package name 'middleware', got '%s'", config.PackageName)
	}

	if config.SubjectExtractor.Strategy != "header" {
		t.Errorf("Expected subject strategy 'header', got '%s'", config.SubjectExtractor.Strategy)
	}

	if len(config.SubjectExtractor.HeaderNames) == 0 {
		t.Error("Expected at least one header name")
	}

	if config.ResourceExtractor.Strategy != "path" {
		t.Errorf("Expected resource strategy 'path', got '%s'", config.ResourceExtractor.Strategy)
	}

	if len(config.ResourceExtractor.PathParams) == 0 {
		t.Error("Expected at least one path param")
	}

	if config.ErrorHandler.UnauthorizedStatus != 401 {
		t.Errorf("Expected unauthorized status 401, got %d", config.ErrorHandler.UnauthorizedStatus)
	}

	if config.ErrorHandler.ForbiddenStatus != 403 {
		t.Errorf("Expected forbidden status 403, got %d", config.ErrorHandler.ForbiddenStatus)
	}

	if !config.ErrorHandler.JSONResponse {
		t.Error("Expected JSON response to be enabled")
	}

	if !config.AuditLogging {
		t.Error("Expected audit logging to be enabled")
	}

	if !config.IncludeComments {
		t.Error("Expected comments to be included")
	}
}

func TestValidateMiddlewareConfig_Valid(t *testing.T) {
	config := DefaultMiddlewareConfig()

	if err := ValidateMiddlewareConfig(config); err != nil {
		t.Errorf("Expected valid config, got error: %v", err)
	}
}

func TestValidateMiddlewareConfig_NilConfig(t *testing.T) {
	err := ValidateMiddlewareConfig(nil)

	if err == nil {
		t.Fatal("Expected error for nil config")
	}

	if !strings.Contains(err.Error(), "config cannot be nil") {
		t.Errorf("Expected 'config cannot be nil' error, got: %v", err)
	}
}

func TestValidateMiddlewareConfig_EmptyPackageName(t *testing.T) {
	config := DefaultMiddlewareConfig()
	config.PackageName = ""

	err := ValidateMiddlewareConfig(config)

	if err == nil {
		t.Fatal("Expected error for empty package name")
	}

	if !strings.Contains(err.Error(), "package name cannot be empty") {
		t.Errorf("Expected 'package name cannot be empty' error, got: %v", err)
	}
}

func TestValidateMiddlewareConfig_InvalidSubjectStrategy(t *testing.T) {
	config := DefaultMiddlewareConfig()
	config.SubjectExtractor.Strategy = "invalid"

	err := ValidateMiddlewareConfig(config)

	if err == nil {
		t.Fatal("Expected error for invalid subject strategy")
	}

	if !strings.Contains(err.Error(), "invalid subject extractor strategy") {
		t.Errorf("Expected 'invalid subject extractor strategy' error, got: %v", err)
	}
}

func TestValidateMiddlewareConfig_HeaderStrategyNoHeaders(t *testing.T) {
	config := DefaultMiddlewareConfig()
	config.SubjectExtractor.Strategy = "header"
	config.SubjectExtractor.HeaderNames = map[string]string{}

	err := ValidateMiddlewareConfig(config)

	if err == nil {
		t.Fatal("Expected error for header strategy with no headers")
	}

	if !strings.Contains(err.Error(), "header strategy requires at least one header name") {
		t.Errorf("Expected 'header strategy requires at least one header name' error, got: %v", err)
	}
}

func TestValidateMiddlewareConfig_JWTStrategyNoConfig(t *testing.T) {
	config := DefaultMiddlewareConfig()
	config.SubjectExtractor.Strategy = "jwt"
	config.SubjectExtractor.JWTConfig = nil

	err := ValidateMiddlewareConfig(config)

	if err == nil {
		t.Fatal("Expected error for jwt strategy with no config")
	}

	if !strings.Contains(err.Error(), "jwt strategy requires JWTConfig") {
		t.Errorf("Expected 'jwt strategy requires JWTConfig' error, got: %v", err)
	}
}

func TestValidateMiddlewareConfig_CustomStrategyNoFunction(t *testing.T) {
	config := DefaultMiddlewareConfig()
	config.SubjectExtractor.Strategy = "custom"
	config.SubjectExtractor.CustomFunctionName = ""

	err := ValidateMiddlewareConfig(config)

	if err == nil {
		t.Fatal("Expected error for custom strategy with no function name")
	}

	if !strings.Contains(err.Error(), "custom strategy requires function name") {
		t.Errorf("Expected 'custom strategy requires function name' error, got: %v", err)
	}
}

func TestValidateMiddlewareConfig_InvalidResourceStrategy(t *testing.T) {
	config := DefaultMiddlewareConfig()
	config.ResourceExtractor.Strategy = "invalid"

	err := ValidateMiddlewareConfig(config)

	if err == nil {
		t.Fatal("Expected error for invalid resource strategy")
	}

	if !strings.Contains(err.Error(), "invalid resource extractor strategy") {
		t.Errorf("Expected 'invalid resource extractor strategy' error, got: %v", err)
	}
}

func TestValidateMiddlewareConfig_PathStrategyNoParams(t *testing.T) {
	config := DefaultMiddlewareConfig()
	config.ResourceExtractor.Strategy = "path"
	config.ResourceExtractor.PathParams = []string{}

	err := ValidateMiddlewareConfig(config)

	if err == nil {
		t.Fatal("Expected error for path strategy with no params")
	}

	if !strings.Contains(err.Error(), "path strategy requires at least one path parameter") {
		t.Errorf("Expected 'path strategy requires at least one path parameter' error, got: %v", err)
	}
}

func TestValidateMiddlewareConfig_InvalidStatusCode(t *testing.T) {
	config := DefaultMiddlewareConfig()
	config.ErrorHandler.UnauthorizedStatus = 999

	err := ValidateMiddlewareConfig(config)

	if err == nil {
		t.Fatal("Expected error for invalid status code")
	}

	if !strings.Contains(err.Error(), "invalid unauthorized status code") {
		t.Errorf("Expected 'invalid unauthorized status code' error, got: %v", err)
	}
}

func TestValidateJWTConfig_Valid(t *testing.T) {
	config := &JWTConfig{
		HeaderName:    "Authorization",
		TokenPrefix:   "Bearer ",
		ClaimsMapping: map[string]string{"user_id": "sub"},
		SecretKeyVar:  "jwtSecret",
	}

	if err := validateJWTConfig(config); err != nil {
		t.Errorf("Expected valid JWT config, got error: %v", err)
	}
}

func TestValidateJWTConfig_EmptyHeaderName(t *testing.T) {
	config := &JWTConfig{
		HeaderName:    "",
		ClaimsMapping: map[string]string{"user_id": "sub"},
		SecretKeyVar:  "jwtSecret",
	}

	err := validateJWTConfig(config)

	if err == nil {
		t.Fatal("Expected error for empty header name")
	}

	if !strings.Contains(err.Error(), "jwt header name cannot be empty") {
		t.Errorf("Expected 'jwt header name cannot be empty' error, got: %v", err)
	}
}

func TestValidateJWTConfig_EmptyClaimsMapping(t *testing.T) {
	config := &JWTConfig{
		HeaderName:    "Authorization",
		ClaimsMapping: map[string]string{},
		SecretKeyVar:  "jwtSecret",
	}

	err := validateJWTConfig(config)

	if err == nil {
		t.Fatal("Expected error for empty claims mapping")
	}

	if !strings.Contains(err.Error(), "jwt claims mapping cannot be empty") {
		t.Errorf("Expected 'jwt claims mapping cannot be empty' error, got: %v", err)
	}
}

func TestValidateJWTConfig_NoKeyVars(t *testing.T) {
	config := &JWTConfig{
		HeaderName:    "Authorization",
		ClaimsMapping: map[string]string{"user_id": "sub"},
		SecretKeyVar:  "",
		PublicKeyVar:  "",
	}

	err := validateJWTConfig(config)

	if err == nil {
		t.Fatal("Expected error for no key vars")
	}

	if !strings.Contains(err.Error(), "jwt config must specify either SecretKeyVar or PublicKeyVar") {
		t.Errorf("Expected 'jwt config must specify either SecretKeyVar or PublicKeyVar' error, got: %v", err)
	}
}

func TestNewMiddlewareGenerator(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	generator := NewMiddlewareGenerator(registry, logger)

	if generator == nil {
		t.Fatal("Expected non-nil generator")
	}

	if generator.registry != registry {
		t.Error("Expected generator to have correct registry")
	}

	if generator.logger != logger {
		t.Error("Expected generator to have correct logger")
	}
}

func TestNewMiddlewareGenerator_NilRegistry_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for nil registry")
		}
	}()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	NewMiddlewareGenerator(nil, logger)
}

func TestNewMiddlewareGenerator_NilLogger_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for nil logger")
		}
	}()

	registry := NewPolicyStore()
	NewMiddlewareGenerator(registry, nil)
}

func TestGenerateMiddleware_HTTP_Basic(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := DefaultMiddlewareConfig()

	code, err := generator.GenerateMiddleware(policy, FrameworkHTTP, config)

	if err != nil {
		t.Fatalf("Failed to generate middleware: %v", err)
	}

	if len(code) == 0 {
		t.Fatal("Expected non-empty generated code")
	}

	codeStr := string(code)

	// Verify package declaration
	if !strings.Contains(codeStr, "package middleware") {
		t.Error("Expected package middleware declaration")
	}

	// Verify imports
	if !strings.Contains(codeStr, "net/http") {
		t.Error("Expected net/http import")
	}

	if !strings.Contains(codeStr, "github.com/kousha/gometa/modules/policy") {
		t.Error("Expected policy module import")
	}

	// Verify middleware function
	// Safe name for "Test Policy" is "Test_Policy" (converts to safe name with underscore)
	if !strings.Contains(codeStr, "func Test_PolicyMiddleware(engine *policy.PolicyEngine)") {
		t.Errorf("Expected middleware function declaration, got:\n%s", codeStr)
	}

	// Verify subject extraction
	if !strings.Contains(codeStr, "X-User-ID") {
		t.Error("Expected header extraction for X-User-ID")
	}

	// Verify resource extraction
	if !strings.Contains(codeStr, "extractPathParam") {
		t.Error("Expected path param extraction")
	}

	// Verify error handling
	if !strings.Contains(codeStr, "401") {
		t.Error("Expected 401 status code")
	}

	if !strings.Contains(codeStr, "403") {
		t.Error("Expected 403 status code")
	}
}

func TestGenerateMiddleware_Gin_Basic(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := DefaultMiddlewareConfig()

	code, err := generator.GenerateMiddleware(policy, FrameworkGin, config)

	if err != nil {
		t.Fatalf("Failed to generate middleware: %v", err)
	}

	if len(code) == 0 {
		t.Fatal("Expected non-empty generated code")
	}

	codeStr := string(code)

	// Verify Gin-specific imports
	if !strings.Contains(codeStr, "github.com/gin-gonic/gin") {
		t.Error("Expected Gin import")
	}

	// Verify Gin middleware signature
	if !strings.Contains(codeStr, "gin.HandlerFunc") {
		t.Error("Expected Gin HandlerFunc signature")
	}

	// Verify Gin context usage
	if !strings.Contains(codeStr, "c.GetHeader") {
		t.Error("Expected Gin GetHeader usage")
	}

	// Verify Gin error handling
	if !strings.Contains(codeStr, "c.AbortWithStatusJSON") {
		t.Error("Expected Gin AbortWithStatusJSON usage")
	}

	// Verify c.Next() call
	if !strings.Contains(codeStr, "c.Next()") {
		t.Error("Expected c.Next() call")
	}
}

func TestGenerateMiddleware_Echo_Basic(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := DefaultMiddlewareConfig()

	code, err := generator.GenerateMiddleware(policy, FrameworkEcho, config)

	if err != nil {
		t.Fatalf("Failed to generate middleware: %v", err)
	}

	if len(code) == 0 {
		t.Fatal("Expected non-empty generated code")
	}

	codeStr := string(code)

	// Verify Echo-specific imports
	if !strings.Contains(codeStr, "github.com/labstack/echo/v4") {
		t.Error("Expected Echo import")
	}

	// Verify Echo middleware signature
	if !strings.Contains(codeStr, "echo.MiddlewareFunc") {
		t.Error("Expected Echo MiddlewareFunc signature")
	}

	// Verify Echo context usage
	if !strings.Contains(codeStr, "c.Request().Header.Get") {
		t.Error("Expected Echo Request().Header.Get usage")
	}

	// Verify Echo error handling
	if !strings.Contains(codeStr, "c.JSON") {
		t.Error("Expected Echo JSON usage")
	}

	// Verify return next(c) call
	if !strings.Contains(codeStr, "return next(c)") {
		t.Error("Expected return next(c) call")
	}
}

func TestGenerateMiddleware_JWT(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := &MiddlewareConfig{
		PackageName: "middleware",
		SubjectExtractor: SubjectExtractorConfig{
			Strategy: "jwt",
			JWTConfig: &JWTConfig{
				HeaderName:  "Authorization",
				TokenPrefix: "Bearer ",
				ClaimsMapping: map[string]string{
					"user_id": "sub",
					"roles":   "roles",
				},
				SecretKeyVar: "jwtSecret",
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

	code, err := generator.GenerateMiddleware(policy, FrameworkHTTP, config)

	if err != nil {
		t.Fatalf("Failed to generate middleware with JWT: %v", err)
	}

	codeStr := string(code)

	// Verify JWT import
	if !strings.Contains(codeStr, "github.com/golang-jwt/jwt/v5") {
		t.Error("Expected JWT import")
	}

	// Verify JWT extraction function
	if !strings.Contains(codeStr, "extractSubjectFromJWT") {
		t.Error("Expected JWT extraction function")
	}

	// Verify JWT parsing
	if !strings.Contains(codeStr, "jwt.Parse") {
		t.Error("Expected JWT parsing")
	}

	// Verify claims mapping
	if !strings.Contains(codeStr, `"sub"`) {
		t.Error("Expected 'sub' claim")
	}
}

func TestGenerateMiddleware_NilPolicy(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	config := DefaultMiddlewareConfig()

	_, err := generator.GenerateMiddleware(nil, FrameworkHTTP, config)

	if err == nil {
		t.Fatal("Expected error for nil policy")
	}

	if !strings.Contains(err.Error(), "policy cannot be nil") {
		t.Errorf("Expected 'policy cannot be nil' error, got: %v", err)
	}
}

func TestGenerateMiddleware_InvalidConfig(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := &MiddlewareConfig{
		PackageName: "", // Invalid: empty package name
	}

	_, err := generator.GenerateMiddleware(policy, FrameworkHTTP, config)

	if err == nil {
		t.Fatal("Expected error for invalid config")
	}

	if !strings.Contains(err.Error(), "invalid middleware config") {
		t.Errorf("Expected 'invalid middleware config' error, got: %v", err)
	}
}

func TestGenerateMiddleware_UnsupportedFramework(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := DefaultMiddlewareConfig()

	_, err := generator.GenerateMiddleware(policy, MiddlewareFramework("unsupported"), config)

	if err == nil {
		t.Fatal("Expected error for unsupported framework")
	}

	if !strings.Contains(err.Error(), "unsupported framework") {
		t.Errorf("Expected 'unsupported framework' error, got: %v", err)
	}
}

func TestGenerateAllMiddleware(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	// Register multiple policies
	policy1 := createTestMiddlewarePolicy()
	policy2 := &Policy{
		Name:        "Admin Policy",
		Resource:    "Admin",
		Description: "Admin access policy",
		Scope:       ScopeGlobal,
		Roles: []Role{
			{
				Name:        "admin",
				Description: "Administrator role",
				Permissions: []string{"admin:read", "admin:write"},
				Priority:    100,
			},
		},
		Permissions: []Permission{
			{
				ID:          "admin:read",
				Action:      ActionRead,
				Resource:    "admin",
				Description: "Read admin resources",
			},
			{
				ID:          "admin:write",
				Action:      ActionUpdate,
				Resource:    "admin",
				Description: "Write admin resources",
			},
		},
		Rules: []Rule{
			{
				ID:          "admin-all",
				Name:        "Admin All Access",
				Description: "Admins can access all",
				Roles:       []string{"admin"},
				Permissions: []string{"admin:read", "admin:write"},
				Effect:      EffectAllow,
				Conditions: []Condition{
					{
						Field:    "role",
						Operator: OperatorEqual,
						Value:    "admin",
					},
				},
			},
		},
	}

	if err := registry.AddPolicy(policy1); err != nil {
		t.Fatalf("Failed to add policy1: %v", err)
	}
	if err := registry.AddPolicy(policy2); err != nil {
		t.Fatalf("Failed to add policy2: %v", err)
	}

	config := DefaultMiddlewareConfig()

	allMiddleware, err := generator.GenerateAllMiddleware(FrameworkHTTP, config)

	if err != nil {
		t.Fatalf("Failed to generate all middleware: %v", err)
	}

	if len(allMiddleware) != 2 {
		t.Errorf("Expected 2 middleware, got %d", len(allMiddleware))
	}

	// Verify both policies have generated code (use policy names as keys)
	if _, ok := allMiddleware["Test Policy"]; !ok {
		t.Error("Expected middleware for Test Policy")
	}

	if _, ok := allMiddleware["Admin Policy"]; !ok {
		t.Error("Expected middleware for Admin Policy")
	}

	// Verify generated code is non-empty
	for policyName, code := range allMiddleware {
		if len(code) == 0 {
			t.Errorf("Expected non-empty code for policy %s", policyName)
		}
	}
}

func TestGenerateAllMiddleware_EmptyRegistry(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	config := DefaultMiddlewareConfig()

	allMiddleware, err := generator.GenerateAllMiddleware(FrameworkHTTP, config)

	if err != nil {
		t.Fatalf("Expected no error for empty registry, got: %v", err)
	}

	if len(allMiddleware) != 0 {
		t.Errorf("Expected empty map, got %d entries", len(allMiddleware))
	}
}

func TestGenerateToFile(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := DefaultMiddlewareConfig()

	// Use temporary directory
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test_middleware.go")

	err := generator.GenerateToFile(policy, FrameworkHTTP, config, filePath)

	if err != nil {
		t.Fatalf("Failed to generate to file: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Fatal("Expected file to be created")
	}

	// Verify file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	if len(content) == 0 {
		t.Fatal("Expected non-empty file content")
	}

	if !bytes.Contains(content, []byte("package middleware")) {
		t.Error("Expected package middleware declaration in file")
	}
}

func TestGenerateToFile_EmptyFilePath(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := DefaultMiddlewareConfig()

	err := generator.GenerateToFile(policy, FrameworkHTTP, config, "")

	if err == nil {
		t.Fatal("Expected error for empty file path")
	}

	if !strings.Contains(err.Error(), "file path cannot be empty") {
		t.Errorf("Expected 'file path cannot be empty' error, got: %v", err)
	}
}

func TestGenerateToFile_InvalidDirectory(t *testing.T) {
	registry := NewPolicyStore()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	generator := NewMiddlewareGenerator(registry, logger)

	policy := createTestMiddlewarePolicy()
	config := DefaultMiddlewareConfig()

	// Use a path with invalid characters (platform-dependent)
	filePath := "/invalid\x00path/test.go"

	err := generator.GenerateToFile(policy, FrameworkHTTP, config, filePath)

	if err == nil {
		t.Fatal("Expected error for invalid directory")
	}
}

func TestToSafeMiddlewareName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple name",
			input:    "Test",
			expected: "Test",
		},
		{
			name:     "with spaces",
			input:    "User Access Policy",
			expected: "UserAccess",
		},
		{
			name:     "with Policy suffix",
			input:    "Admin Policy",
			expected: "Admin",
		},
		{
			name:     "with dashes",
			input:    "User-Access-Policy",
			expected: "UserAccessPolicy",
		},
		{
			name:     "with underscores",
			input:    "User_Access_Policy",
			expected: "UserAccessPolicy",
		},
		{
			name:     "complex name",
			input:    "Complex-User_Access Policy",
			expected: "ComplexUserAccess",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toSafeMiddlewareName(tt.input)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

// Helper function to create a test policy
func createTestMiddlewarePolicy() *Policy {
	return &Policy{
		Name:        "Test Policy",
		Resource:    "User",
		Description: "Test policy for middleware generation",
		Scope:       ScopeGlobal,
		Roles: []Role{
			{
				Name:        "admin",
				Description: "Administrator role",
				Permissions: []string{"user:read"},
				Priority:    100,
			},
		},
		Permissions: []Permission{
			{
				ID:          "user:read",
				Action:      ActionRead,
				Resource:    "user",
				Description: "Read user resources",
			},
		},
		Rules: []Rule{
			{
				ID:          "test-rule",
				Name:        "Test Rule",
				Description: "Test rule for admins",
				Roles:       []string{"admin"},
				Permissions: []string{"user:read"},
				Effect:      EffectAllow,
				Conditions: []Condition{
					{
						Field:    "role",
						Operator: OperatorEqual,
						Value:    "admin",
					},
				},
			},
		},
	}
}
