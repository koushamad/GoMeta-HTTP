# Authentication & Authorization Guide

**Last Updated**: November 10, 2025

## Overview

GoMeta provides a comprehensive Role-Based Access Control (RBAC) system through its Policy Module. This guide covers authentication implementation, policy definition, middleware generation, and access control patterns.

## Table of Contents

1. [Quick Start](#quick-start)
2. [Policy System Overview](#policy-system-overview)
3. [Defining Policies](#defining-policies)
4. [Policy Conditions](#policy-conditions)
5. [Policy Evaluation](#policy-evaluation)
6. [RBAC Rule Export](#rbac-rule-export)
7. [Middleware Integration](#middleware-integration)
8. [Authentication Patterns](#authentication-patterns)
9. [Best Practices](#best-practices)
10. [Troubleshooting](#troubleshooting)

---

## Quick Start

### Step 1: Enable Policy Module

```yaml
# gometa.yaml
modules:
  policy:
    enabled: true
    config:
      output: "./generated/policy"
      format: "yaml"
```

### Step 2: Define a Policy

```go
package policies

import (
    "github.com/kousha/gometa/modules/policy"
)

func init() {
    // Create policy
    userPolicy := &policy.Policy{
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
                Condition: &policy.RoleCondition{
                    Role: "admin",
                },
            },
            {
                ID:       "user-read-own",
                Resource: "User",
                Action:   policy.ActionRead,
                Effect:   policy.EffectAllow,
                Priority: 50,
                Condition: &policy.OwnerCondition{
                    SubjectKey:  "user_id",
                    ResourceKey: "id",
                },
            },
        },
    }

    // Register policy
    policy.GetRegistry().Register(userPolicy)
}
```

### Step 3: Evaluate Authorization

```go
package handlers

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
    // Create evaluation context
    ctx := &policy.EvaluationContext{
        Subject: map[string]interface{}{
            "user_id": getUserIDFromRequest(r),
            "roles":   getUserRolesFromRequest(r),
        },
        Resource: map[string]interface{}{
            "id": chi.URLParam(r, "id"),
        },
        Action: policy.ActionRead,
    }

    // Evaluate policy
    result, err := h.policyEngine.Evaluate(ctx)
    if err != nil {
        h.respondError(w, http.StatusInternalServerError, "authorization failed")
        return
    }

    if result.Decision == policy.EffectDeny {
        h.respondError(w, http.StatusForbidden, "access denied")
        return
    }

    // Proceed with request...
}
```

---

## Policy System Overview

### Core Concepts

**Policy**: A collection of rules defining access control
**Rule**: A single authorization rule with conditions
**Condition**: Requirements that must be met for a rule to apply
**Effect**: The result of a rule evaluation (Allow or Deny)

### Policy Structure

```
Policy
├── ID (unique identifier)
├── Name (human-readable name)
├── Description (optional)
├── Enabled (active/inactive)
└── Rules []
    ├── ID
    ├── Resource (what is being accessed)
    ├── Action (read, write, delete, etc.)
    ├── Effect (allow or deny)
    ├── Priority (evaluation order)
    └── Condition (when rule applies)
```

### Actions

GoMeta defines standard CRUD actions:

```go
const (
    ActionCreate = "create"  // POST requests
    ActionRead   = "read"    // GET requests
    ActionUpdate = "update"  // PUT/PATCH requests
    ActionDelete = "delete"  // DELETE requests
    ActionList   = "list"    // GET collection
)
```

Custom actions:
```go
const (
    ActionPublish   = "publish"
    ActionArchive   = "archive"
    ActionExport    = "export"
)
```

### Effects

```go
const (
    EffectAllow = "allow"  // Grant access
    EffectDeny  = "deny"   // Deny access
)
```

---

## Defining Policies

### Basic Policy

```go
policy := &policy.Policy{
    ID:      "basic-policy",
    Name:    "Basic Access Policy",
    Enabled: true,
    Rules: []policy.Rule{
        {
            ID:       "allow-read",
            Resource: "Post",
            Action:   policy.ActionRead,
            Effect:   policy.EffectAllow,
            Priority: 100,
        },
    },
}
```

### Multi-Rule Policy

```go
policy := &policy.Policy{
    ID:      "post-policy",
    Name:    "Post Access Policy",
    Enabled: true,
    Rules: []policy.Rule{
        // Admins can do everything
        {
            ID:       "admin-full-access",
            Resource: "Post",
            Action:   policy.ActionRead,
            Effect:   policy.EffectAllow,
            Priority: 100,
            Condition: &policy.RoleCondition{Role: "admin"},
        },
        {
            ID:       "admin-write",
            Resource: "Post",
            Action:   policy.ActionUpdate,
            Effect:   policy.EffectAllow,
            Priority: 100,
            Condition: &policy.RoleCondition{Role: "admin"},
        },
        // Users can read published posts
        {
            ID:       "user-read-published",
            Resource: "Post",
            Action:   policy.ActionRead,
            Effect:   policy.EffectAllow,
            Priority: 50,
            Condition: &policy.AndCondition{
                Conditions: []policy.Condition{
                    &policy.RoleCondition{Role: "user"},
                    &policy.AttributeCondition{
                        Key:   "status",
                        Value: "published",
                    },
                },
            },
        },
        // Users can edit their own posts
        {
            ID:       "user-edit-own",
            Resource: "Post",
            Action:   policy.ActionUpdate,
            Effect:   policy.EffectAllow,
            Priority: 50,
            Condition: &policy.AndCondition{
                Conditions: []policy.Condition{
                    &policy.RoleCondition{Role: "user"},
                    &policy.OwnerCondition{
                        SubjectKey:  "user_id",
                        ResourceKey: "author_id",
                    },
                },
            },
        },
    },
}
```

### Priority-Based Evaluation

Rules are evaluated in priority order (higher priority first). First matching rule determines the decision.

```go
// High priority rule (evaluated first)
{
    Priority: 100,
    Effect:   policy.EffectDeny,  // If this matches, access denied
}

// Low priority rule (evaluated second)
{
    Priority: 50,
    Effect:   policy.EffectAllow,  // Only checked if high priority doesn't match
}
```

---

## Policy Conditions

### Role Condition

Check if subject has a specific role:

```go
condition := &policy.RoleCondition{
    Role: "admin",
}
```

**Usage**:
```go
ctx := &policy.EvaluationContext{
    Subject: map[string]interface{}{
        "roles": []string{"admin", "user"},
    },
}
// Evaluates to true if "admin" is in roles
```

### Owner Condition

Check if subject owns the resource:

```go
condition := &policy.OwnerCondition{
    SubjectKey:  "user_id",      // Field in subject
    ResourceKey: "owner_id",     // Field in resource
}
```

**Usage**:
```go
ctx := &policy.EvaluationContext{
    Subject: map[string]interface{}{
        "user_id": "123",
    },
    Resource: map[string]interface{}{
        "owner_id": "123",
    },
}
// Evaluates to true if user_id == owner_id
```

### Time Condition

Check if current time is within a range:

```go
condition := &policy.TimeCondition{
    After:  time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
    Before: time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC),
}
```

### Attribute Condition

Check resource attribute value:

```go
condition := &policy.AttributeCondition{
    Key:   "status",
    Value: "published",
}
```

### AND Condition

All conditions must be true:

```go
condition := &policy.AndCondition{
    Conditions: []policy.Condition{
        &policy.RoleCondition{Role: "user"},
        &policy.OwnerCondition{
            SubjectKey:  "user_id",
            ResourceKey: "creator_id",
        },
        &policy.AttributeCondition{
            Key:   "status",
            Value: "draft",
        },
    },
}
```

### OR Condition

At least one condition must be true:

```go
condition := &policy.OrCondition{
    Conditions: []policy.Condition{
        &policy.RoleCondition{Role: "admin"},
        &policy.RoleCondition{Role: "moderator"},
    },
}
```

### NOT Condition

Negates a condition:

```go
condition := &policy.NotCondition{
    Condition: &policy.RoleCondition{Role: "banned"},
}
```

---

## Policy Evaluation

### Basic Evaluation

```go
// Create policy engine
engine := policy.NewPolicyEngine(registry)

// Create evaluation context
ctx := &policy.EvaluationContext{
    Subject: map[string]interface{}{
        "user_id": "123",
        "roles":   []string{"user"},
    },
    Resource: map[string]interface{}{
        "id":       "456",
        "owner_id": "123",
    },
    Action: policy.ActionRead,
}

// Evaluate
result, err := engine.Evaluate(ctx)
if err != nil {
    log.Fatal(err)
}

if result.Decision == policy.EffectAllow {
    // Grant access
    log.Println("Access granted")
} else {
    // Deny access
    log.Printf("Access denied: %s", result.Reason)
}
```

### Resource-Specific Evaluation

```go
// Evaluate for specific resource type
result, err := engine.EvaluateForResource("Post", ctx)
```

### Evaluation Result

```go
type EvaluationResult struct {
    Decision    string  // "allow" or "deny"
    Reason      string  // Why decision was made
    MatchedRule *Rule   // Which rule matched
}
```

---

## RBAC Rule Export

### Export to YAML

```go
logger := core.NewLogger(config.Logging)
exporter := policy.NewRBACExporter(registry, logger)

// Export single policy
yamlData, err := exporter.ExportPolicy(policy, policy.FormatYAML, true)
if err != nil {
    log.Fatal(err)
}

// Write to file
err = os.WriteFile("rbac_rules.yaml", yamlData, 0644)
```

**Generated YAML**:
```yaml
version: "1.0"
generated: "2025-11-10T12:00:00Z"
policies:
  - id: user-policy
    name: User Access Policy
    description: Defines access rules for user resources
    enabled: true
    created_at: "2025-11-10T12:00:00Z"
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

### Export to JSON

```go
jsonData, err := exporter.ExportPolicy(policy, policy.FormatJSON, true)
```

### Batch Export

```go
options := &policy.ExportOptions{
    Format:          policy.FormatYAML,
    OutputDir:       "generated/rbac",
    PerPolicy:       true,   // One file per policy
    IncludeMetadata: true,   // Include timestamps
    Compact:         false,  // Pretty-printed
}

err := exporter.ExportAllPolicies(options)
```

---

## Middleware Integration

### Policy Middleware

```go
package middleware

func PolicyMiddleware(engine *policy.PolicyEngine, resource string, action string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extract user from request (JWT, session, etc.)
            user := extractUserFromRequest(r)

            // Create evaluation context
            ctx := &policy.EvaluationContext{
                Subject: map[string]interface{}{
                    "user_id": user.ID,
                    "roles":   user.Roles,
                },
                Action: action,
            }

            // Evaluate policy
            result, err := engine.EvaluateForResource(resource, ctx)
            if err != nil {
                http.Error(w, "Authorization failed", http.StatusInternalServerError)
                return
            }

            if result.Decision == policy.EffectDeny {
                http.Error(w, "Access denied", http.StatusForbidden)
                return
            }

            // Continue to next handler
            next.ServeHTTP(w, r)
        })
    }
}
```

### Apply to Routes

```go
func RegisterUserRoutes(r chi.Router, handler *handlers.UserHandler, engine *policy.PolicyEngine) {
    r.Route("/api/v1/users", func(r chi.Router) {
        // Public endpoint
        r.With(middleware.PolicyMiddleware(engine, "User", policy.ActionList)).
            Get("/", handler.List)

        // Protected endpoints
        r.With(middleware.PolicyMiddleware(engine, "User", policy.ActionCreate)).
            Post("/", handler.Create)

        r.With(middleware.PolicyMiddleware(engine, "User", policy.ActionRead)).
            Get("/{id}", handler.Get)

        r.With(middleware.PolicyMiddleware(engine, "User", policy.ActionUpdate)).
            Put("/{id}", handler.Update)

        r.With(middleware.PolicyMiddleware(engine, "User", policy.ActionDelete)).
            Delete("/{id}", handler.Delete)
    })
}
```

---

## Authentication Patterns

### JWT Authentication

```go
package auth

import (
    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID string   `json:"user_id"`
    Roles  []string `json:"roles"`
    jwt.RegisteredClaims
}

func ValidateJWT(tokenString string, secret []byte) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return secret, nil
    })

    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }

    return nil, errors.New("invalid token")
}

// Middleware
func JWTMiddleware(secret []byte) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                http.Error(w, "Missing authorization header", http.StatusUnauthorized)
                return
            }

            // Extract token (Bearer <token>)
            tokenString := strings.TrimPrefix(authHeader, "Bearer ")

            // Validate token
            claims, err := ValidateJWT(tokenString, secret)
            if err != nil {
                http.Error(w, "Invalid token", http.StatusUnauthorized)
                return
            }

            // Store claims in context
            ctx := context.WithValue(r.Context(), "user_claims", claims)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

### Session-Based Authentication

```go
package auth

import "github.com/gorilla/sessions"

var store = sessions.NewCookieStore([]byte("secret-key"))

func SessionMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        session, err := store.Get(r, "session-name")
        if err != nil {
            http.Error(w, "Session error", http.StatusInternalServerError)
            return
        }

        // Check if user is authenticated
        userID, ok := session.Values["user_id"].(string)
        if !ok || userID == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        // Load user and roles
        user := loadUser(userID)

        // Store in context
        ctx := context.WithValue(r.Context(), "user", user)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

---

## Best Practices

### 1. Principle of Least Privilege

Grant minimum necessary permissions:

```go
// Good: Specific permissions
{
    Resource: "User",
    Action:   policy.ActionRead,
    Effect:   policy.EffectAllow,
}

// Bad: Overly broad permissions
{
    Resource: "*",
    Action:   "*",
    Effect:   policy.EffectAllow,
}
```

### 2. Use Deny Rules Sparingly

Prefer explicit allow rules over deny rules:

```go
// Good: Explicit allow
{
    Resource: "User",
    Action:   policy.ActionRead,
    Effect:   policy.EffectAllow,
    Condition: &policy.RoleCondition{Role: "user"},
}

// Avoid: Deny unless necessary
{
    Effect:   policy.EffectDeny,  // Use only for exceptions
}
```

### 3. Organize Policies by Resource

One policy per resource type:

```
policies/
├── user_policy.go
├── post_policy.go
├── comment_policy.go
└── admin_policy.go
```

### 4. Document Policy Intent

Add clear descriptions:

```go
policy := &policy.Policy{
    ID:   "user-policy",
    Name: "User Access Policy",
    Description: `
        Defines access control for User resources:
        - Admins have full access
        - Users can read all users
        - Users can update their own profile
        - Users can delete their own account
    `,
    Rules: [...]
}
```

### 5. Test Policy Evaluation

Write tests for all policies:

```go
func TestUserPolicy_AdminAccess(t *testing.T) {
    engine := policy.NewPolicyEngine(registry)

    ctx := &policy.EvaluationContext{
        Subject: map[string]interface{}{
            "roles": []string{"admin"},
        },
        Action: policy.ActionDelete,
    }

    result, err := engine.EvaluateForResource("User", ctx)
    if err != nil {
        t.Fatal(err)
    }

    if result.Decision != policy.EffectAllow {
        t.Error("expected admin to have delete access")
    }
}
```

---

## Troubleshooting

### Policy Not Evaluated

**Problem**: Policy evaluation returns unexpected result

**Solution**:
```go
// Enable debug logging
logger.Debug("evaluating policy",
    "resource", ctx.Resource,
    "action", ctx.Action,
    "subject", ctx.Subject)

// Check matched rule
result, _ := engine.Evaluate(ctx)
logger.Debug("policy result",
    "decision", result.Decision,
    "matched_rule", result.MatchedRule.ID)
```

### Condition Not Matching

**Problem**: Condition always evaluates to false

**Solution**: Check subject/resource keys match exactly:

```go
// Condition expects "user_id"
Condition: &policy.OwnerCondition{
    SubjectKey: "user_id",
}

// But subject has "userId" (mismatch!)
Subject: map[string]interface{}{
    "userId": "123",  // Wrong key!
}
```

### Priority Issues

**Problem**: Wrong rule matches first

**Solution**: Adjust priorities:

```go
// Higher priority matches first
{
    Priority: 100,  // Checked first
    Effect:   policy.EffectDeny,
}
{
    Priority: 50,   // Checked second
    Effect:   policy.EffectAllow,
}
```

---

## Related Documentation

- [Policy Module README](../../modules/policy/README.md)
- [REST API Generation](./rest-api-generation.md)
- [YAML Configuration](./yaml-configuration.md)
- [Troubleshooting](./troubleshooting.md)

---

**Policy Module Version**: 1.0
**Test Coverage**: 92.4%
**Last Updated**: November 10, 2025
