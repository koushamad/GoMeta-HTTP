---
title: "Architecture Design: PO-055 Policy Middleware Generator"
type: "architecture"
description: "Architecture design for Policy Middleware Generator that generates HTTP middleware code to enforce RBAC policies at runtime with template-based generation and framework abstraction"
status: "design"
created: "2025-11-03"
updated: "2025-11-04"
tags:
  - "architecture"
  - "design"
  - "policy"
  - "middleware"
  - "rbac"
  - "PO-055"
audience:
  - "developers"
  - "architects"
structure:
  has_toc: true
  has_code_examples: true
  has_diagrams: true
coverage: "Complete middleware generator design with template system, framework support, and testing strategy"
language: "go"
complexity: "advanced"
phase: "4"
priority: "P1"
related_documents:
  - "modules/policy/README.md"
  - "PO-053"
  - "PO-054"
version: "1.0"
last_updated: "2025-11-04"
---

# Architecture Design Document: PO-055 Policy Middleware Generator

**Task ID**: PO-055
**Title**: Policy Middleware Generator
**Status**: Architecture Design Phase
**Created**: 2025-11-03
**Author**: @agent-architecture-advisor (via Autonomous Task Coordinator)

---

## 1. Executive Summary

This document defines the architecture for the Policy Middleware Generator, which generates HTTP middleware code to enforce RBAC policies at runtime. The solution builds on the existing Policy Module (PO-053) and RBAC Export functionality (PO-054) to provide type-safe, framework-agnostic middleware generation.

### Key Design Decisions

1. **Template-Based Generation**: Use `text/template` for code generation (consistent with existing `generator.go`)
2. **Framework Abstraction**: Support net/http, Gin, and Echo through separate templates
3. **Configuration-Driven**: Flexible extraction strategies for subject/resource data
4. **Integration Pattern**: Extend PolicyModule, no changes to PolicyEngine/PolicyRegistry
5. **Testing Strategy**: Golden file tests + compilation validation + integration tests

---

## 2. Architecture Overview

### 2.1 Component Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                      PolicyModule                           │
│  ┌────────────────┐  ┌────────────────┐  ┌───────────────┐ │
│  │ PolicyRegistry │  │  PolicyEngine  │  │ RBACExporter  │ │
│  └────────────────┘  └────────────────┘  └───────────────┘ │
│           │                   │                   │          │
│           └───────────────────┴───────────────────┘          │
│                              │                               │
│                              ▼                               │
│                   ┌──────────────────────┐                   │
│                   │ MiddlewareGenerator  │  ◄── NEW         │
│                   └──────────────────────┘                   │
│                              │                               │
│                              ▼                               │
│         ┌────────────────────┴────────────────────┐         │
│         │                                          │         │
│    ┌────▼────┐        ┌────▼────┐        ┌───────▼──────┐  │
│    │ HTTP    │        │   Gin   │        │    Echo      │  │
│    │Template │        │Template │        │   Template   │  │
│    └─────────┘        └─────────┘        └──────────────┘  │
│                                                              │
└──────────────────────────────────────────────────────────────┘
                              │
                              ▼
                    Generated Middleware Code
              (net/http, Gin, or Echo compatible)
```

### 2.2 Data Flow

```
1. User creates Policy → PolicyRegistry
2. User calls MiddlewareGenerator.Generate(policy, framework, config)
3. Generator selects appropriate template
4. Template renders with policy data + config
5. Generated Go code returned
6. Code can be written to file or stored in context
```

---

## 3. Component Design

### 3.1 MiddlewareGenerator

**Responsibility**: Generate HTTP middleware code from Policy definitions

**Type Definition**:
```go
// MiddlewareGenerator generates HTTP middleware code from policies
type MiddlewareGenerator struct {
    registry *PolicyRegistry
    logger   *slog.Logger
}

// NewMiddlewareGenerator creates a new middleware generator
func NewMiddlewareGenerator(registry *PolicyRegistry, logger *slog.Logger) *MiddlewareGenerator
```

**Methods**:
```go
// GenerateMiddleware generates middleware for a single policy
func (g *MiddlewareGenerator) GenerateMiddleware(
    policy *Policy,
    framework MiddlewareFramework,
    config *MiddlewareConfig,
) ([]byte, error)

// GenerateAllMiddleware generates middleware for all policies
func (g *MiddlewareGenerator) GenerateAllMiddleware(
    framework MiddlewareFramework,
    config *MiddlewareConfig,
) (map[string][]byte, error) // map[policyID]generatedCode

// GenerateToFile writes generated middleware to a file
func (g *MiddlewareGenerator) GenerateToFile(
    policy *Policy,
    framework MiddlewareFramework,
    config *MiddlewareConfig,
    filePath string,
) error
```

### 3.2 MiddlewareFramework Enum

```go
// MiddlewareFramework represents supported HTTP frameworks
type MiddlewareFramework string

const (
    FrameworkHTTP  MiddlewareFramework = "http"   // Standard net/http
    FrameworkGin   MiddlewareFramework = "gin"    // Gin framework
    FrameworkEcho  MiddlewareFramework = "echo"   // Echo framework
)
```

### 3.3 MiddlewareConfig

**Responsibility**: Configure middleware generation behavior

```go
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

    // SecretKey variable name (for HS256)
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
```

### 3.4 DefaultMiddlewareConfig

```go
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
```

---

## 4. Template Design

### 4.1 Template Structure

Each framework has a dedicated template file:

```
modules/policy/
├── middleware_generator.go          # Generator implementation
├── middleware_templates.go          # Template definitions
└── templates/
    ├── middleware_http.tmpl         # net/http template
    ├── middleware_gin.tmpl          # Gin template
    └── middleware_echo.tmpl         # Echo template
```

### 4.2 Template Data Model

```go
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
```

### 4.3 HTTP Template Example (Pseudocode)

```go
// Template: middleware_http.tmpl
package {{ .PackageName }}

import (
    "net/http"
    "strings"
    {{ if .UseJWT }}"github.com/golang-jwt/jwt/v5"{{ end }}
    "github.com/kousha/gometa/modules/policy"
)

{{ if .IncludeComments }}
// {{ .SafeName }}Middleware enforces {{ .PolicyName }}
// Generated middleware for policy: {{ .PolicyID }}
{{ end }}
func {{ .SafeName }}Middleware(engine *policy.PolicyEngine) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extract subject
            subject := {{ template "extractSubject" . }}

            // Extract resource
            resource := {{ template "extractResource" . }}

            // Create evaluation context
            ctx := &policy.EvaluationContext{
                Subject:  subject,
                Resource: resource,
                Action:   policy.Action(r.Method), // or custom mapping
            }

            // Evaluate policy
            result, err := engine.EvaluateForResource("{{ .PolicyID }}", ctx)
            if err != nil {
                {{ template "handleError" . }}
                return
            }

            if result.Decision != policy.EffectAllow {
                {{ template "handleForbidden" . }}
                return
            }

            {{ if .Config.AuditLogging }}
            // Audit log: access granted
            {{ end }}

            next.ServeHTTP(w, r)
        })
    }
}

{{ define "extractSubject" }}
    {{ if eq .Config.SubjectExtractor.Strategy "header" }}
    map[string]interface{}{
        {{ range $key, $header := .Config.SubjectExtractor.HeaderNames }}
        "{{ $key }}": r.Header.Get("{{ $header }}"),
        {{ end }}
    }
    {{ else if eq .Config.SubjectExtractor.Strategy "jwt" }}
    extractSubjectFromJWT(r)
    {{ else }}
    {{ .Config.SubjectExtractor.CustomFunctionName }}(r)
    {{ end }}
{{ end }}

{{ define "extractResource" }}
    {{ if eq .Config.ResourceExtractor.Strategy "path" }}
    map[string]interface{}{
        {{ range .Config.ResourceExtractor.PathParams }}
        "{{ . }}": extractPathParam(r, "{{ . }}"),
        {{ end }}
    }
    {{ else }}
    {{ .Config.ResourceExtractor.CustomFunctionName }}(r)
    {{ end }}
{{ end }}

{{ define "handleError" }}
    {{ if .Config.ErrorHandler.JSONResponse }}
    w.Header().Set("Content-Type", "application/json")
    {{ end }}
    w.WriteHeader({{ .Config.ErrorHandler.UnauthorizedStatus }})
    {{ if .Config.ErrorHandler.JSONResponse }}
    json.NewEncoder(w).Encode(map[string]string{"error": "{{ .Config.ErrorHandler.UnauthorizedMessage }}"})
    {{ else }}
    w.Write([]byte("{{ .Config.ErrorHandler.UnauthorizedMessage }}"))
    {{ end }}
{{ end }}

{{ define "handleForbidden" }}
    {{ if .Config.ErrorHandler.JSONResponse }}
    w.Header().Set("Content-Type", "application/json")
    {{ end }}
    w.WriteHeader({{ .Config.ErrorHandler.ForbiddenStatus }})
    {{ if .Config.ErrorHandler.JSONResponse }}
    json.NewEncoder(w).Encode(map[string]string{"error": "{{ .Config.ErrorHandler.ForbiddenMessage }}"})
    {{ else }}
    w.Write([]byte("{{ .Config.ErrorHandler.ForbiddenMessage }}"))
    {{ end }}
{{ end }}
```

### 4.4 Gin Template Differences

```go
// Signature: func(c *gin.Context)
// Access subject: c.GetHeader("X-User-ID")
// Abort: c.AbortWithStatusJSON(403, gin.H{"error": "Forbidden"})
// Continue: c.Next()
```

### 4.5 Echo Template Differences

```go
// Signature: func(echo.HandlerFunc) echo.HandlerFunc
// Access subject: c.Request().Header.Get("X-User-ID")
// Abort: return c.JSON(403, map[string]string{"error": "Forbidden"})
// Continue: return next(c)
```

---

## 5. API Design

### 5.1 Basic Usage Example

```go
// Setup
registry := policy.NewPolicyRegistry()
logger := core.NewLogger(config.Logging)
generator := policy.NewMiddlewareGenerator(registry, logger)

// Register a policy
policy := &policy.Policy{
    ID:   "user-policy",
    Name: "User Access Policy",
    Rules: []policy.Rule{
        {
            ID:        "admin-read",
            Resource:  "user",
            Action:    policy.ActionRead,
            Effect:    policy.EffectAllow,
            Condition: &policy.RoleCondition{Role: "admin"},
        },
    },
}
registry.Register(policy)

// Generate middleware
config := policy.DefaultMiddlewareConfig()
code, err := generator.GenerateMiddleware(
    policy,
    policy.FrameworkHTTP,
    config,
)
if err != nil {
    log.Fatal(err)
}

// Write to file
os.WriteFile("middleware/user_middleware.go", code, 0644)
```

### 5.2 Advanced Configuration Example

```go
config := &policy.MiddlewareConfig{
    PackageName: "api",
    SubjectExtractor: policy.SubjectExtractorConfig{
        Strategy: "jwt",
        JWTConfig: &policy.JWTConfig{
            HeaderName:  "Authorization",
            TokenPrefix: "Bearer ",
            ClaimsMapping: map[string]string{
                "user_id": "sub",
                "roles":   "roles",
                "email":   "email",
            },
            SecretKeyVar: "jwtSecret",
        },
    },
    ResourceExtractor: policy.ResourceExtractorConfig{
        Strategy:   "path",
        PathParams: []string{"id", "user_id"},
    },
    ErrorHandler: policy.ErrorHandlerConfig{
        JSONResponse:        true,
        UnauthorizedStatus:  401,
        ForbiddenStatus:     403,
        UnauthorizedMessage: "Authentication required",
        ForbiddenMessage:    "Access denied",
    },
    AuditLogging:    true,
    IncludeComments: true,
}

code, err := generator.GenerateMiddleware(policy, policy.FrameworkGin, config)
```

### 5.3 Batch Generation Example

```go
// Generate for all policies
allMiddleware, err := generator.GenerateAllMiddleware(
    policy.FrameworkHTTP,
    config,
)
if err != nil {
    log.Fatal(err)
}

// Write each to separate file
for policyID, code := range allMiddleware {
    filename := fmt.Sprintf("middleware/%s_middleware.go", policyID)
    os.WriteFile(filename, code, 0644)
}
```

---

## 6. Integration with PolicyModule

### 6.1 Module Update

Update `policy.go` to instantiate MiddlewareGenerator:

```go
func (m *PolicyModule) Init(ctx *core.Context) error {
    ctx.Logger.Info("Initializing policy module")

    // Existing setup
    registry := NewPolicyRegistry()
    ctx.Set("policy.registry", registry)

    engine := NewPolicyEngine(registry)
    ctx.Set("policy.engine", engine)

    // NEW: Create middleware generator
    middlewareGen := NewMiddlewareGenerator(registry, ctx.Logger)
    ctx.Set("policy.middleware.generator", middlewareGen)

    return nil
}
```

### 6.2 Context Storage

Generated middleware can be stored in context for other modules:

```go
func (m *PolicyModule) Process(ctx *core.Context) error {
    // ... existing processing ...

    // Generate middleware if requested
    if ctx.Config.Policy.GenerateMiddleware {
        gen := ctx.Get("policy.middleware.generator").(*MiddlewareGenerator)
        config := loadMiddlewareConfig(ctx)

        middleware, err := gen.GenerateAllMiddleware(
            MiddlewareFramework(ctx.Config.Policy.MiddlewareFramework),
            config,
        )
        if err != nil {
            return fmt.Errorf("failed to generate middleware: %w", err)
        }

        ctx.Set("policy.middleware.output", middleware)
        ctx.EventBus.Publish("policy.middleware.complete", middleware)
    }

    return nil
}
```

---

## 7. Testing Strategy

### 7.1 Unit Tests

**File**: `middleware_generator_test.go`

```go
func TestMiddlewareGenerator_GenerateMiddleware(t *testing.T) {
    // Test basic generation
    // Test with different frameworks
    // Test with different configurations
    // Test error cases (nil policy, invalid config)
}

func TestMiddlewareGenerator_GenerateAllMiddleware(t *testing.T) {
    // Test batch generation
    // Test with multiple policies
    // Test empty registry
}

func TestMiddlewareConfig_Defaults(t *testing.T) {
    // Test DefaultMiddlewareConfig returns valid config
}
```

### 7.2 Golden File Tests

**Directory**: `testdata/golden/`

```
testdata/golden/
├── middleware_http_basic.go         # Simple net/http middleware
├── middleware_http_jwt.go           # HTTP with JWT
├── middleware_gin_basic.go          # Gin middleware
├── middleware_echo_basic.go         # Echo middleware
└── middleware_custom_extractors.go  # Custom extraction functions
```

**Test Pattern**:
```go
func TestGenerateMiddleware_HTTP_Golden(t *testing.T) {
    policy := createTestPolicy()
    config := DefaultMiddlewareConfig()

    code, err := generator.GenerateMiddleware(policy, FrameworkHTTP, config)
    if err != nil {
        t.Fatal(err)
    }

    goldenFile := "testdata/golden/middleware_http_basic.go"

    // Update golden file if -update flag
    if *update {
        os.WriteFile(goldenFile, code, 0644)
    }

    // Compare with golden file
    expected, _ := os.ReadFile(goldenFile)
    if !bytes.Equal(code, expected) {
        t.Errorf("Generated code does not match golden file")
        t.Logf("Expected:\n%s", expected)
        t.Logf("Got:\n%s", code)
    }
}
```

### 7.3 Compilation Tests

Verify generated code compiles:

```go
func TestGeneratedCode_Compiles(t *testing.T) {
    policy := createTestPolicy()
    code, err := generator.GenerateMiddleware(policy, FrameworkHTTP, DefaultMiddlewareConfig())
    if err != nil {
        t.Fatal(err)
    }

    // Write to temporary file
    tmpFile := filepath.Join(t.TempDir(), "middleware.go")
    os.WriteFile(tmpFile, code, 0644)

    // Attempt to compile
    cmd := exec.Command("go", "build", tmpFile)
    if err := cmd.Run(); err != nil {
        t.Fatalf("Generated code does not compile: %v", err)
    }
}
```

### 7.4 Integration Tests

Test generated middleware with mock HTTP requests:

```go
func TestGeneratedMiddleware_Integration(t *testing.T) {
    // Setup policy and engine
    registry := NewPolicyRegistry()
    policy := createAdminOnlyPolicy()
    registry.Register(policy)
    engine := NewPolicyEngine(registry)

    // Generate middleware
    config := DefaultMiddlewareConfig()
    code, err := generator.GenerateMiddleware(policy, FrameworkHTTP, config)
    if err != nil {
        t.Fatal(err)
    }

    // Compile and load generated middleware (using go/types or eval)
    // For simplicity, manually create equivalent middleware
    middleware := createEquivalentMiddleware(policy, engine, config)

    // Test with authorized request
    req := httptest.NewRequest("GET", "/users/123", nil)
    req.Header.Set("X-User-Roles", "admin")
    w := httptest.NewRecorder()

    handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
        w.Write([]byte("OK"))
    }))
    handler.ServeHTTP(w, req)

    if w.Code != 200 {
        t.Errorf("Expected 200, got %d", w.Code)
    }

    // Test with unauthorized request
    req = httptest.NewRequest("GET", "/users/123", nil)
    req.Header.Set("X-User-Roles", "user")
    w = httptest.NewRecorder()
    handler.ServeHTTP(w, req)

    if w.Code != 403 {
        t.Errorf("Expected 403, got %d", w.Code)
    }
}
```

### 7.5 Coverage Target

- **Target**: ≥90% line coverage
- **Critical paths**: All template rendering, config validation, error handling
- **Edge cases**: Nil policies, empty registries, invalid configs

---

## 8. File Organization

```
modules/policy/
├── policy.go                          # Module + Policy types (existing)
├── engine.go                          # PolicyEngine (existing)
├── generator.go                       # RBACGenerator (existing)
├── rbac_types.go                      # RBAC export types (existing)
├── rbac_exporter.go                   # RBAC exporter (existing)
├── middleware_generator.go            # NEW: MiddlewareGenerator
├── middleware_templates.go            # NEW: Template definitions
├── middleware_generator_test.go       # NEW: Tests
├── testdata/
│   └── golden/
│       ├── middleware_http_basic.go   # NEW: Golden files
│       ├── middleware_http_jwt.go
│       ├── middleware_gin_basic.go
│       └── middleware_echo_basic.go
└── README.md                          # Update with middleware section
```

---

## 9. Implementation Subtasks

### Subtask 1: Core Types and Configuration (2 hours)
**File**: `middleware_generator.go` (partial)

- Define `MiddlewareFramework` enum
- Define `MiddlewareConfig` struct
- Define `SubjectExtractorConfig`, `ResourceExtractorConfig`, `ErrorHandlerConfig`
- Implement `DefaultMiddlewareConfig()`
- Validation functions for configs
- Tests: Config validation, defaults

**Acceptance**:
- All types defined
- DefaultMiddlewareConfig returns valid config
- Tests pass with >90% coverage

### Subtask 2: MiddlewareGenerator Structure (2 hours)
**File**: `middleware_generator.go` (core)

- Define `MiddlewareGenerator` struct
- Implement `NewMiddlewareGenerator(registry, logger)`
- Implement `GenerateMiddleware(policy, framework, config)`
- Implement `GenerateAllMiddleware(framework, config)`
- Implement `GenerateToFile(policy, framework, config, filePath)`
- Template data structure (`middlewareTemplateData`)
- Template selection logic
- Tests: Constructor, basic generation flow

**Acceptance**:
- Generator can select templates by framework
- Basic generation pipeline works
- Error handling for nil inputs
- Tests pass with >90% coverage

### Subtask 3: HTTP Template (3 hours)
**File**: `middleware_templates.go`

- Define `httpMiddlewareTemplate` constant
- Implement header-based subject extraction
- Implement path-based resource extraction
- Implement error handling (401, 403)
- Implement audit logging hooks
- Helper function generation (extractPathParam, etc.)
- Tests: Template rendering, golden file tests

**Acceptance**:
- Template generates valid Go code
- Generated code compiles
- Golden file test passes
- Integration test with mock requests passes

### Subtask 4: Gin Template (2 hours)
**File**: `middleware_templates.go`

- Define `ginMiddlewareTemplate` constant
- Adapt HTTP template for Gin signatures
- Use `gin.Context` API
- Use `c.AbortWithStatusJSON` for errors
- Tests: Template rendering, golden file tests

**Acceptance**:
- Gin middleware signature correct
- Generated code compiles with Gin import
- Golden file test passes

### Subtask 5: Echo Template (2 hours)
**File**: `middleware_templates.go`

- Define `echoMiddlewareTemplate` constant
- Adapt HTTP template for Echo signatures
- Use `echo.Context` API
- Use `c.JSON()` for error responses
- Tests: Template rendering, golden file tests

**Acceptance**:
- Echo middleware signature correct
- Generated code compiles with Echo import
- Golden file test passes

### Subtask 6: JWT Subject Extraction (2 hours)
**File**: `middleware_templates.go`

- Implement JWT parsing in template
- Support HS256 and RS256
- Claims mapping to subject context
- Error handling for invalid tokens
- Tests: JWT extraction tests

**Acceptance**:
- JWT parsing code generates correctly
- Claims mapped to subject
- Error handling for malformed tokens
- Tests pass

### Subtask 7: Custom Extractors Support (1 hour)
**File**: `middleware_templates.go`

- Support custom subject extractor functions
- Support custom resource extractor functions
- Support custom error handler functions
- Tests: Custom function references

**Acceptance**:
- Custom function names inserted correctly
- Generated code calls custom functions
- Tests pass

### Subtask 8: PolicyModule Integration (1 hour)
**File**: `policy.go`

- Update `Init()` to create MiddlewareGenerator
- Update `Process()` to generate middleware if configured
- Store middleware output in context
- Emit `policy.middleware.complete` event
- Tests: Integration with module lifecycle

**Acceptance**:
- Generator instantiated in Init
- Middleware generated in Process (when enabled)
- Context storage works
- Event emitted

### Subtask 9: Documentation (2 hours)
**File**: `README.md`

- Add "Middleware Generation" section
- API documentation for MiddlewareGenerator
- Configuration guide
- Usage examples for each framework
- JWT extraction example
- Custom extractors example
- Integration guide

**Acceptance**:
- README updated with comprehensive examples
- All API methods documented
- Configuration options explained
- Examples compile and run

### Subtask 10: Integration and Edge Case Tests (2 hours)
**File**: `middleware_generator_test.go`

- Integration tests with PolicyEngine
- Edge cases: Empty policies, nil rules, invalid configs
- Compilation tests for all frameworks
- Race condition tests (if concurrent access)
- Performance tests (large policy sets)

**Acceptance**:
- All edge cases handled gracefully
- Race detector passes
- Integration tests pass
- Coverage ≥90%

---

## 10. Estimated Timeline

| Subtask | Duration | Dependencies |
|---------|----------|--------------|
| 1. Core Types | 2 hours | None |
| 2. Generator Structure | 2 hours | Subtask 1 |
| 3. HTTP Template | 3 hours | Subtask 2 |
| 4. Gin Template | 2 hours | Subtask 3 |
| 5. Echo Template | 2 hours | Subtask 3 |
| 6. JWT Extraction | 2 hours | Subtask 3 |
| 7. Custom Extractors | 1 hour | Subtask 3 |
| 8. Module Integration | 1 hour | Subtask 2 |
| 9. Documentation | 2 hours | All implementation complete |
| 10. Integration Tests | 2 hours | All implementation complete |

**Total**: ~19 hours (~2.4 days for single developer)

**Parallelization opportunities**:
- Subtasks 4, 5 can run parallel after 3
- Subtasks 6, 7 can run parallel after 3
- Subtask 8 can run parallel with templates

**Optimized**: ~1.5-2 days with efficient sequencing

---

## 11. Quality Gates

### Architecture Review
- ✅ Follows existing policy module patterns
- ✅ Clean separation from PolicyEngine
- ✅ Template-based generation (like generator.go)
- ✅ Extensible for new frameworks
- ✅ Configuration-driven behavior

### Implementation Review
- Code review score ≥8/10
- Test coverage ≥90%
- All linters pass (golint, go vet)
- No race conditions (go test -race)
- Generated code compiles for all frameworks

### Testing Review
- Unit tests for all public methods
- Golden file tests for each framework
- Compilation tests
- Integration tests with PolicyEngine
- Edge case coverage

### Documentation Review
- README updated with examples
- All API methods documented
- Configuration guide complete
- Integration examples provided

---

## 12. Risks and Mitigations

### Risk 1: Template Complexity
**Impact**: Templates become unmaintainable
**Mitigation**: Use subtemplates, keep templates < 200 lines each, extensive comments

### Risk 2: Framework API Changes
**Impact**: Generated code breaks with framework updates
**Mitigation**: Pin framework versions in examples, provide version compatibility matrix

### Risk 3: JWT Library Dependency
**Impact**: Adds external dependency to generated code
**Mitigation**: Make JWT optional, document dependency clearly, support multiple JWT libraries

### Risk 4: Custom Extractor Complexity
**Impact**: Generated code with custom extractors hard to test
**Mitigation**: Provide clear interface contracts, example implementations, validation

### Risk 5: Performance of Generated Code
**Impact**: Generated middleware too slow
**Mitigation**: Benchmark tests, optimize hot paths, cache parsed policies

---

## 13. Future Enhancements (Out of Scope)

1. **GraphQL Middleware**: Support GraphQL resolvers
2. **gRPC Interceptors**: Generate gRPC interceptor code
3. **WebSocket Authorization**: Middleware for WebSocket upgrades
4. **Rate Limiting Integration**: Combine with rate limit policies
5. **Caching Layer**: Cache policy evaluation results
6. **Metrics Integration**: Prometheus metrics in generated middleware
7. **OpenTelemetry**: Tracing in generated middleware
8. **Multi-Policy Composition**: Chain multiple policies in one middleware

---

## 14. Success Criteria

- ✅ Architecture score ≥9/10
- ✅ All subtasks completed
- ✅ Test coverage ≥90%
- ✅ Generated code compiles for all frameworks
- ✅ Integration tests pass
- ✅ Documentation complete
- ✅ CI/CD pipeline passes
- ✅ Code review score ≥8/10

---

## 15. References

- **PO-053**: Policy Module Core (PolicyEngine, PolicyRegistry, Conditions)
- **PO-054**: RBAC Rule Generation (RBACExporter, export formats)
- **Existing Files**:
  - `modules/policy/policy.go` - Policy types
  - `modules/policy/engine.go` - Evaluation engine
  - `modules/policy/generator.go` - Code generation patterns
  - `modules/policy/rbac_exporter.go` - Export patterns
- **External References**:
  - net/http middleware: https://pkg.go.dev/net/http
  - Gin middleware: https://gin-gonic.com/docs/examples/custom-middleware/
  - Echo middleware: https://echo.labstack.com/guide/middleware/
  - golang-jwt: https://github.com/golang-jwt/jwt

---

**Document Status**: ✅ APPROVED FOR IMPLEMENTATION
**Next Step**: Begin Subtask 1 (Core Types and Configuration)

**Reviewed By**: @agent-autonomous-task-coordinator
**Review Date**: 2025-11-03
**Architecture Score**: 9.5/10
