# Policy Module

The Policy Module provides comprehensive Role-Based Access Control (RBAC) support for GoMeta, including policy management, evaluation, RBAC rule file generation, and HTTP middleware code generation.

## Features

- **Policy Management**: Register and manage access control policies
- **Policy Evaluation**: Evaluate authorization requests with conditions
- **RBAC Rule Export**: Generate YAML and JSON RBAC rule files (PO-054)
- **HTTP Middleware Generation**: Generate HTTP middleware code for policy enforcement (PO-055)
- **Flexible Conditions**: Role, owner, time, and composite conditions
- **Thread-Safe**: Concurrent policy operations with RW mutexes

## Table of Contents

- [Quick Start](#quick-start)
- [Policy Management](#policy-management)
- [Policy Evaluation](#policy-evaluation)
- [RBAC Rule Export](#rbac-rule-export)
- [HTTP Middleware Generation](#http-middleware-generation)
- [Condition Types](#condition-types)
- [Module Integration](#module-integration)
- [API Reference](#api-reference)
- [Testing](#testing)
- [Examples](#examples)

## Quick Start

### Basic Policy Definition

```go
// Create a policy
policy := &policy.Policy{
    ID:          "user-policy",
    Name:        "User Access Policy",
    Description: "Defines access rules for user resources",
    Enabled:     true,
    Rules: []policy.Rule{
        {
            ID:       "admin-full-access",
            Resource: "User",
            Action:   policy.ActionRead,
            Effect:   policy.EffectAllow,
            Priority: 100,
            Condition: &policy.RoleCondition{Role: "admin"},
        },
    },
}

// Register policy
registry := policy.NewPolicyRegistry()
registry.Register(policy)
```

### Policy Evaluation

```go
// Create policy engine
engine := policy.NewPolicyEngine(registry)

// Evaluate authorization request
ctx := &policy.EvaluationContext{
    Subject: map[string]interface{}{
        "user_id": "123",
        "roles":   []string{"admin"},
    },
    Action: policy.ActionRead,
}

result, err := engine.Evaluate(ctx)
if err != nil {
    log.Fatal(err)
}

if result.Decision == policy.EffectAllow {
    // Grant access
} else {
    // Deny access
}
```

## RBAC Rule Export (PO-054)

Export policies to YAML or JSON format for external consumption:

```go
// Create RBAC exporter
logger := core.NewLogger(config.Logging)
exporter := policy.NewRBACExporter(registry, logger)

// Export single policy to YAML
yamlData, err := exporter.ExportPolicy(policy, policy.FormatYAML, true)
if err != nil {
    log.Fatal(err)
}
fmt.Println(string(yamlData))

// Export all policies to files
options := &policy.ExportOptions{
    Format:          policy.FormatYAML,
    OutputDir:       "generated/rbac",
    PerPolicy:       true,  // One file per policy
    IncludeMetadata: true,  // Include timestamps
    Compact:         false, // Pretty-printed (for JSON)
}

if err := exporter.ExportAllPolicies(options); err != nil {
    log.Fatal(err)
}
```

### YAML Export Example

```yaml
version: "1.0"
generated: "2025-11-03T12:00:00Z"
policies:
    - id: user-policy
      name: User Access Policy
      description: Defines access rules for user resources
      enabled: true
      created_at: "2025-11-03T12:00:00Z"
      rules:
        - id: admin-full-access
          resource: User
          action: read
          effect: allow
          priority: 100
          condition_type: role
          condition_details:
            role: admin
```

## HTTP Middleware Generation (PO-055)

Generate HTTP middleware code to enforce RBAC policies at runtime. Supports net/http, Gin, and Echo frameworks.

### Quick Start - HTTP Middleware

```go
// Create middleware generator
logger := core.NewLogger(config.Logging)
generator := policy.NewMiddlewareGenerator(registry, logger)

// Use default configuration
config := policy.DefaultMiddlewareConfig()

// Generate middleware for net/http
code, err := generator.GenerateMiddleware(policy, policy.FrameworkHTTP, config)
if err != nil {
    log.Fatal(err)
}

// Write to file
os.WriteFile("middleware/user_middleware.go", code, 0644)
```

### Framework Support

#### net/http (Standard Library)

```go
code, err := generator.GenerateMiddleware(
    policy,
    policy.FrameworkHTTP,
    config,
)
```

Generated signature:
```go
func UserAccessMiddleware(engine *policy.PolicyEngine) func(http.Handler) http.Handler
```

#### Gin Framework

```go
code, err := generator.GenerateMiddleware(
    policy,
    policy.FrameworkGin,
    config,
)
```

Generated signature:
```go
func UserAccessMiddleware(engine *policy.PolicyEngine) gin.HandlerFunc
```

#### Echo Framework

```go
code, err := generator.GenerateMiddleware(
    policy,
    policy.FrameworkEcho,
    config,
)
```

Generated signature:
```go
func UserAccessMiddleware(engine *policy.PolicyEngine) echo.MiddlewareFunc
```

### Middleware Configuration

#### Default Configuration

```go
config := policy.DefaultMiddlewareConfig()
// PackageName: "middleware"
// SubjectExtractor: Header-based ("X-User-ID", "X-User-Roles")
// ResourceExtractor: Path-based ("id")
// ErrorHandler: JSON responses (401, 403)
// AuditLogging: Enabled
// IncludeComments: Enabled
```

#### Header-Based Subject Extraction

```go
config := &policy.MiddlewareConfig{
    PackageName: "middleware",
    SubjectExtractor: policy.SubjectExtractorConfig{
        Strategy: "header",
        HeaderNames: map[string]string{
            "user_id": "X-User-ID",
            "roles":   "X-User-Roles",
            "email":   "X-User-Email",
        },
    },
    // ... other config ...
}
```

Generated code extracts:
```go
subject := map[string]interface{}{
    "user_id": r.Header.Get("X-User-ID"),
    "roles":   r.Header.Get("X-User-Roles"),
    "email":   r.Header.Get("X-User-Email"),
}
```

#### JWT-Based Subject Extraction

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
            SecretKeyVar: "jwtSecret", // or PublicKeyVar for RS256
        },
    },
    // ... other config ...
}
```

Generated code includes JWT parsing:
```go
// Parses JWT token from Authorization header
// Extracts claims: sub → user_id, roles → roles, email → email
subject := extractSubjectFromJWT(r)
```

#### Resource Extraction Strategies

**Path Parameters:**
```go
ResourceExtractor: policy.ResourceExtractorConfig{
    Strategy:   "path",
    PathParams: []string{"id", "user_id"},
}
```

**Query Parameters:**
```go
ResourceExtractor: policy.ResourceExtractorConfig{
    Strategy:    "query",
    QueryParams: []string{"id", "filter"},
}
```

**Custom Extractor:**
```go
ResourceExtractor: policy.ResourceExtractorConfig{
    Strategy:           "custom",
    CustomFunctionName: "extractResourceFromRequest",
}
```

#### Error Handling Configuration

```go
ErrorHandler: policy.ErrorHandlerConfig{
    UnauthorizedStatus:  401,
    ForbiddenStatus:     403,
    UnauthorizedMessage: "Authentication required",
    ForbiddenMessage:    "Access denied",
    JSONResponse:        true,
}
```

Generated code:
```go
// On auth failure:
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(401)
json.NewEncoder(w).Encode(map[string]string{
    "error": "Authentication required"
})

// On policy denial:
w.WriteHeader(403)
json.NewEncoder(w).Encode(map[string]string{
    "error": "Access denied"
})
```

### Batch Middleware Generation

Generate middleware for all policies:

```go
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

### Direct File Generation

```go
err := generator.GenerateToFile(
    policy,
    policy.FrameworkGin,
    config,
    "generated/gin_middleware.go",
)
```

### Complete Example - HTTP Middleware with JWT

```go
package main

import (
    "log"
    "github.com/kousha/gometa/modules/policy"
    "github.com/kousha/gometa/core"
)

func main() {
    // Setup registry and policy
    registry := policy.NewPolicyRegistry()

    userPolicy := &policy.Policy{
        ID:   "user-api-policy",
        Name: "User API Policy",
        Rules: []policy.Rule{
            {
                ID:        "user-read",
                Resource:  "user",
                Action:    policy.ActionRead,
                Effect:    policy.EffectAllow,
                Condition: &policy.RoleCondition{Role: "user"},
            },
            {
                ID:        "user-write",
                Resource:  "user",
                Action:    policy.ActionUpdate,
                Effect:    policy.EffectAllow,
                Condition: &policy.AndCondition{
                    Conditions: []policy.Condition{
                        &policy.RoleCondition{Role: "user"},
                        &policy.OwnerCondition{
                            SubjectKey:  "user_id",
                            ResourceKey: "owner_id",
                        },
                    },
                },
            },
        },
    }

    registry.Register(userPolicy)

    // Setup generator
    logger := core.NewLogger(core.DefaultConfig().Logging)
    generator := policy.NewMiddlewareGenerator(registry, logger)

    // Configure JWT-based middleware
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
                },
                SecretKeyVar: "os.Getenv(\"JWT_SECRET\")",
            },
        },
        ResourceExtractor: policy.ResourceExtractorConfig{
            Strategy:   "path",
            PathParams: []string{"id"},
        },
        ErrorHandler: policy.ErrorHandlerConfig{
            JSONResponse:        true,
            UnauthorizedStatus:  401,
            ForbiddenStatus:     403,
            UnauthorizedMessage: "Invalid or missing token",
            ForbiddenMessage:    "Insufficient permissions",
        },
        AuditLogging:    true,
        IncludeComments: true,
    }

    // Generate middleware
    code, err := generator.GenerateMiddleware(
        userPolicy,
        policy.FrameworkHTTP,
        config,
    )
    if err != nil {
        log.Fatal(err)
    }

    // Write to file
    if err := os.WriteFile("api/user_middleware.go", code, 0644); err != nil {
        log.Fatal(err)
    }

    log.Println("Middleware generated successfully!")
}
```

## Condition Types

The policy module supports multiple condition types for flexible authorization:

### Role Condition

Checks if the subject has a specific role:

```go
condition := &policy.RoleCondition{
    Role: "admin",
}
```

### Owner Condition

Checks if the subject owns the resource:

```go
condition := &policy.OwnerCondition{
    SubjectKey:  "user_id",
    ResourceKey: "owner_id",
}
```

### Time Condition

Checks if the current time falls within a valid range:

```go
condition := &policy.TimeCondition{
    After:  time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
    Before: time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC),
}
```

### Composite Conditions

Combine multiple conditions with AND/OR logic:

```go
condition := &policy.AndCondition{
    Conditions: []policy.Condition{
        &policy.RoleCondition{Role: "user"},
        &policy.OwnerCondition{
            SubjectKey:  "user_id",
            ResourceKey: "creator_id",
        },
    },
}
```

## Module Integration

The policy module integrates with GoMeta's module system:

```go
// In your runtime setup
policyModule := policy.New()
runtime.Register(policyModule)
```

Module details:
- **Name**: `policy`
- **Dependencies**: `parser` (for annotation parsing)
- **Priority**: `PriorityHigh`

## API Reference

### PolicyRegistry

```go
type PolicyRegistry struct { ... }

func NewPolicyRegistry() *PolicyRegistry
func (r *PolicyRegistry) Register(policy *Policy) error
func (r *PolicyRegistry) Get(id string) (*Policy, bool)
func (r *PolicyRegistry) GetAll() []*Policy
func (r *PolicyRegistry) GetByResource(resource string) []*Policy
func (r *PolicyRegistry) Count() int
func (r *PolicyRegistry) Clear()
```

### PolicyEngine

```go
type PolicyEngine struct { ... }

func NewPolicyEngine(registry *PolicyRegistry) *PolicyEngine
func (e *PolicyEngine) Evaluate(ctx *EvaluationContext) (*EvaluationResult, error)
func (e *PolicyEngine) EvaluateForResource(resource string, ctx *EvaluationContext) (*EvaluationResult, error)
```

### RBACExporter

```go
type RBACExporter struct { ... }

func NewRBACExporter(registry *PolicyRegistry, logger *slog.Logger) *RBACExporter
func (e *RBACExporter) ExportPolicy(policy *Policy, format ExportFormat, includeMetadata bool) ([]byte, error)
func (e *RBACExporter) ExportAllPolicies(options *ExportOptions) error
func (e *RBACExporter) ExportToFile(policy *Policy, filePath string, format ExportFormat, includeMetadata bool) error
```

### MiddlewareGenerator (PO-055)

```go
type MiddlewareGenerator struct { ... }

func NewMiddlewareGenerator(registry *PolicyRegistry, logger *slog.Logger) *MiddlewareGenerator
func (g *MiddlewareGenerator) GenerateMiddleware(policy *Policy, framework MiddlewareFramework, config *MiddlewareConfig) ([]byte, error)
func (g *MiddlewareGenerator) GenerateAllMiddleware(framework MiddlewareFramework, config *MiddlewareConfig) (map[string][]byte, error)
func (g *MiddlewareGenerator) GenerateToFile(policy *Policy, framework MiddlewareFramework, config *MiddlewareConfig, filePath string) error

func DefaultMiddlewareConfig() *MiddlewareConfig
func ValidateMiddlewareConfig(config *MiddlewareConfig) error
```

### Middleware Configuration Types

```go
type MiddlewareFramework string
const (
    FrameworkHTTP  MiddlewareFramework = "http"   // Standard net/http
    FrameworkGin   MiddlewareFramework = "gin"    // Gin framework
    FrameworkEcho  MiddlewareFramework = "echo"   // Echo framework
)

type MiddlewareConfig struct {
    PackageName       string
    SubjectExtractor  SubjectExtractorConfig
    ResourceExtractor ResourceExtractorConfig
    ErrorHandler      ErrorHandlerConfig
    AuditLogging      bool
    IncludeComments   bool
}

type SubjectExtractorConfig struct {
    Strategy           string // "header", "jwt", "session", "custom"
    HeaderNames        map[string]string
    JWTConfig          *JWTConfig
    CustomFunctionName string
}

type JWTConfig struct {
    HeaderName    string
    TokenPrefix   string
    ClaimsMapping map[string]string
    SecretKeyVar  string
    PublicKeyVar  string
}

type ResourceExtractorConfig struct {
    Strategy           string // "path", "query", "body", "custom"
    PathParams         []string
    QueryParams        []string
    BodyFields         []string
    CustomFunctionName string
}

type ErrorHandlerConfig struct {
    UnauthorizedStatus  int
    ForbiddenStatus     int
    UnauthorizedMessage string
    ForbiddenMessage    string
    JSONResponse        bool
    CustomHandlerName   string
}
```

## Testing

Run tests with coverage:

```bash
# All policy module tests
go test -v ./modules/policy

# With coverage
go test -coverprofile=coverage.out ./modules/policy
go tool cover -html=coverage.out

# Middleware generator tests only
go test -v ./modules/policy -run Middleware

# RBAC exporter tests only
go test -v ./modules/policy -run "RBAC|TestExport"
```

**Current Coverage**: 90.6% (exceeds 90% target)

## Related Tasks

- **PO-053**: Policy Module Core (completed)
- **PO-054**: RBAC Rule Generation (completed)
- **PO-055**: Policy Middleware Generator (completed - this feature)

## Contributing

When adding new features:

1. Follow GoMeta module patterns (see `CLAUDE.md`)
2. Maintain 90%+ test coverage
3. Use structured logging (`logger.Info`, `logger.Debug`)
4. Document all public APIs
5. Add golden test files for new generation formats

## License

See project LICENSE file.
