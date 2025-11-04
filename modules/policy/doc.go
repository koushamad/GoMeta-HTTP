// Package policy provides Role-Based Access Control (RBAC) with policy export and middleware generation.
//
// # Overview
//
// The policy module is a Phase 4 component that implements comprehensive RBAC:
//   - Role-based access control system (PO-053)
//   - Policy evaluation and enforcement (PO-053)
//   - YAML/JSON policy export (PO-054)
//   - HTTP middleware generation (PO-055)
//   - Dynamic policy updates
//   - Policy auditing and logging
//
// # Module Interface
//
//	type Policy struct {
//	    rbacEngine      *RBACEngine       // PO-053: Core RBAC
//	    exporter        *RBACExporter     // PO-054: Export support
//	    middlewareGen   *MiddlewareGenerator // PO-055: Middleware generation
//	}
//
//	func New() *Policy
//	func (p *Policy) Name() string                      // Returns "policy"
//	func (p *Policy) DependsOn() []string               // Returns []string{"parser"}
//	func (p *Policy) Priority() core.ModulePriority     // Returns PriorityNormal
//	func (p *Policy) Init(ctx *core.Context) error
//	func (p *Policy) Process(ctx *core.Context) error
//	func (p *Policy) Shutdown(ctx *core.Context) error
//
// # RBAC System Architecture (PO-053)
//
// ## Policy Structure
//
// Policies consist of rules that define access control:
//
//	type Policy struct {
//	    ID          string            // Unique policy identifier
//	    Resource    string            // Resource being protected (e.g., "user", "post")
//	    Actions     []string          // Allowed actions (e.g., "read", "write", "delete")
//	    Roles       []string          // Roles with access
//	    Conditions  []Condition       // Additional conditions
//	    Priority    int               // Policy priority (higher = more important)
//	    Effect      PolicyEffect      // Allow or Deny
//	    Metadata    map[string]string // Additional metadata
//	}
//
// ## Policy Effect (PO-053)
//
//	type PolicyEffect int
//
//	const (
//	    EffectAllow PolicyEffect = iota // Grant access
//	    EffectDeny                       // Deny access (overrides Allow)
//	)
//
// ## Role Definition (PO-053)
//
//	type Role struct {
//	    ID          string            // Unique role identifier
//	    Name        string            // Display name
//	    Description string            // Role description
//	    Permissions []string          // Permissions granted to this role
//	    Inherits    []string          // Roles this role inherits from
//	    Metadata    map[string]string // Additional metadata
//	}
//
// ## Permission Structure (PO-053)
//
//	type Permission struct {
//	    Resource string   // Resource (e.g., "user")
//	    Action   string   // Action (e.g., "read", "write")
//	    Scope    string   // Scope (e.g., "own", "all")
//	}
//
// ## Policy Evaluation (PO-053)
//
//	func (re *RBACEngine) Evaluate(ctx *PolicyContext) (bool, error) {
//	    // 1. Get user roles
//	    roles, err := re.getUserRoles(ctx.UserID)
//	    if err != nil {
//	        return false, err
//	    }
//
//	    // 2. Get applicable policies
//	    policies := re.getPolicies(ctx.Resource, ctx.Action)
//
//	    // 3. Evaluate policies (Deny takes precedence)
//	    var allowFound bool
//	    for _, policy := range policies {
//	        // Check if user has required role
//	        if !hasRequiredRole(roles, policy.Roles) {
//	            continue
//	        }
//
//	        // Check conditions
//	        if !evaluateConditions(ctx, policy.Conditions) {
//	            continue
//	        }
//
//	        // Deny immediately returns false
//	        if policy.Effect == EffectDeny {
//	            return false, nil
//	        }
//
//	        // Track if Allow found
//	        if policy.Effect == EffectAllow {
//	            allowFound = true
//	        }
//	    }
//
//	    // 4. Return result (default deny if no Allow found)
//	    return allowFound, nil
//	}
//
// ## Policy Context (PO-053)
//
//	type PolicyContext struct {
//	    UserID     string            // User making request
//	    Resource   string            // Resource being accessed
//	    Action     string            // Action being performed
//	    Attributes map[string]interface{} // Additional context
//	}
//
// # RBAC Export (PO-054)
//
// ## Export Formats
//
// The RBACExporter supports multiple output formats:
//
//	type RBACExporter struct {
//	    engine *RBACEngine
//	}
//
//	// Export to YAML
//	func (e *RBACExporter) ExportYAML() ([]byte, error)
//
//	// Export to JSON
//	func (e *RBACExporter) ExportJSON() ([]byte, error)
//
// ## YAML Export Format (PO-054)
//
//	# Generated RBAC policies
//	roles:
//	  - id: admin
//	    name: Administrator
//	    description: Full system access
//	    permissions:
//	      - resource: "*"
//	        action: "*"
//	        scope: all
//
//	  - id: user
//	    name: Regular User
//	    description: Standard user access
//	    permissions:
//	      - resource: user
//	        action: read
//	        scope: own
//	      - resource: post
//	        action: write
//	        scope: own
//
//	policies:
//	  - id: admin_full_access
//	    resource: "*"
//	    actions: ["*"]
//	    roles: [admin]
//	    effect: allow
//	    priority: 100
//
//	  - id: user_read_own
//	    resource: user
//	    actions: [read, update]
//	    roles: [user]
//	    effect: allow
//	    conditions:
//	      - type: ownership
//	        field: user_id
//	        operator: equals
//	        value: "{{user_id}}"
//
//	  - id: deny_user_delete_others
//	    resource: user
//	    actions: [delete]
//	    roles: [user]
//	    effect: deny
//	    conditions:
//	      - type: ownership
//	        field: user_id
//	        operator: not_equals
//	        value: "{{user_id}}"
//
// ## JSON Export Format (PO-054)
//
//	{
//	  "roles": [
//	    {
//	      "id": "admin",
//	      "name": "Administrator",
//	      "description": "Full system access",
//	      "permissions": [
//	        {
//	          "resource": "*",
//	          "action": "*",
//	          "scope": "all"
//	        }
//	      ]
//	    },
//	    {
//	      "id": "user",
//	      "name": "Regular User",
//	      "permissions": [
//	        {
//	          "resource": "user",
//	          "action": "read",
//	          "scope": "own"
//	        }
//	      ]
//	    }
//	  ],
//	  "policies": [
//	    {
//	      "id": "admin_full_access",
//	      "resource": "*",
//	      "actions": ["*"],
//	      "roles": ["admin"],
//	      "effect": "allow",
//	      "priority": 100
//	    }
//	  ]
//	}
//
// ## Export Implementation (PO-054)
//
//	func (e *RBACExporter) ExportYAML() ([]byte, error) {
//	    // Gather all roles and policies
//	    export := &RBACExport{
//	        Roles:    e.engine.GetAllRoles(),
//	        Policies: e.engine.GetAllPolicies(),
//	    }
//
//	    // Marshal to YAML
//	    data, err := yaml.Marshal(export)
//	    if err != nil {
//	        return nil, fmt.Errorf("YAML marshal failed: %w", err)
//	    }
//
//	    return data, nil
//	}
//
//	func (e *RBACExporter) ExportJSON() ([]byte, error) {
//	    export := &RBACExport{
//	        Roles:    e.engine.GetAllRoles(),
//	        Policies: e.engine.GetAllPolicies(),
//	    }
//
//	    // Marshal to JSON with indentation
//	    data, err := json.MarshalIndent(export, "", "  ")
//	    if err != nil {
//	        return nil, fmt.Errorf("JSON marshal failed: %w", err)
//	    }
//
//	    return data, nil
//	}
//
// # Middleware Generation (PO-055)
//
// ## Middleware Types
//
// The MiddlewareGenerator produces several middleware types:
//
//	type MiddlewareGenerator struct {
//	    engine *RBACEngine
//	}
//
//	// Generate HTTP middleware
//	func (mg *MiddlewareGenerator) GenerateHTTPMiddleware() (string, error)
//
//	// Generate gRPC interceptor
//	func (mg *MiddlewareGenerator) GenerateGRPCInterceptor() (string, error)
//
//	// Generate GraphQL directive
//	func (mg *MiddlewareGenerator) GenerateGraphQLDirective() (string, error)
//
// ## HTTP Middleware Generation (PO-055)
//
// Generated HTTP middleware for Gin framework:
//
//	// Auto-generated RBAC middleware
//	package middleware
//
//	import (
//	    "net/http"
//	    "github.com/gin-gonic/gin"
//	    "myapp/rbac"
//	)
//
//	// RBACMiddleware enforces role-based access control
//	func RBACMiddleware(resource, action string) gin.HandlerFunc {
//	    return func(c *gin.Context) {
//	        // Extract user from context
//	        userID, exists := c.Get("user_id")
//	        if !exists {
//	            c.JSON(http.StatusUnauthorized, gin.H{
//	                "error": "authentication required",
//	            })
//	            c.Abort()
//	            return
//	        }
//
//	        // Create policy context
//	        policyCtx := &rbac.PolicyContext{
//	            UserID:   userID.(string),
//	            Resource: resource,
//	            Action:   action,
//	            Attributes: map[string]interface{}{
//	                "ip":     c.ClientIP(),
//	                "method": c.Request.Method,
//	                "path":   c.Request.URL.Path,
//	            },
//	        }
//
//	        // Evaluate policy
//	        allowed, err := rbac.Engine.Evaluate(policyCtx)
//	        if err != nil {
//	            c.JSON(http.StatusInternalServerError, gin.H{
//	                "error": "policy evaluation failed",
//	            })
//	            c.Abort()
//	            return
//	        }
//
//	        if !allowed {
//	            c.JSON(http.StatusForbidden, gin.H{
//	                "error": "access denied",
//	            })
//	            c.Abort()
//	            return
//	        }
//
//	        c.Next()
//	    }
//	}
//
// ## Middleware Usage (PO-055)
//
// Generated middleware is used in route definitions:
//
//	router := gin.Default()
//
//	// User routes
//	users := router.Group("/users")
//	{
//	    // List users - requires 'user:read' permission
//	    users.GET("", middleware.RBACMiddleware("user", "read"), handler.ListUsers)
//
//	    // Create user - requires 'user:write' permission
//	    users.POST("", middleware.RBACMiddleware("user", "write"), handler.CreateUser)
//
//	    // Update user - requires 'user:update' permission
//	    users.PUT("/:id", middleware.RBACMiddleware("user", "update"), handler.UpdateUser)
//
//	    // Delete user - requires 'user:delete' permission
//	    users.DELETE("/:id", middleware.RBACMiddleware("user", "delete"), handler.DeleteUser)
//	}
//
// ## Resource-Specific Middleware (PO-055)
//
// Generated middleware for specific resources:
//
//	// UserMiddleware provides RBAC for user operations
//	func UserMiddleware() gin.HandlerFunc {
//	    return RBACMiddleware("user", "*")
//	}
//
//	// PostMiddleware provides RBAC for post operations
//	func PostMiddleware(action string) gin.HandlerFunc {
//	    return RBACMiddleware("post", action)
//	}
//
// # Conditions System
//
// ## Condition Types
//
//	type Condition struct {
//	    Type     string      // "ownership", "time", "ip", "custom"
//	    Field    string      // Field to check
//	    Operator string      // "equals", "not_equals", "in", "gt", "lt"
//	    Value    interface{} // Value to compare
//	}
//
// ## Ownership Condition
//
//	{
//	    "type": "ownership",
//	    "field": "user_id",
//	    "operator": "equals",
//	    "value": "{{user_id}}"
//	}
//
// ## Time-Based Condition
//
//	{
//	    "type": "time",
//	    "field": "hour",
//	    "operator": "between",
//	    "value": [9, 17]  // Business hours only
//	}
//
// ## IP-Based Condition
//
//	{
//	    "type": "ip",
//	    "field": "client_ip",
//	    "operator": "in_cidr",
//	    "value": "10.0.0.0/8"  // Internal network only
//	}
//
// # Policy Loading
//
// ## From Annotations (PO-053)
//
//	// @policy resource=user actions=read,write,delete roles=admin,user
//	type User struct {
//	    ID   int    `json:"id"`
//	    Name string `json:"name"`
//	}
//
// Parsed as:
//
//	Policy{
//	    Resource: "user",
//	    Actions:  []string{"read", "write", "delete"},
//	    Roles:    []string{"admin", "user"},
//	    Effect:   EffectAllow,
//	}
//
// ## From Configuration File
//
//	// Load policies from YAML
//	func LoadPolicies(path string) ([]*Policy, error) {
//	    data, err := os.ReadFile(path)
//	    if err != nil {
//	        return nil, err
//	    }
//
//	    var config RBACConfig
//	    if err := yaml.Unmarshal(data, &config); err != nil {
//	        return nil, err
//	    }
//
//	    return config.Policies, nil
//	}
//
// # Context Integration
//
// ## Input
//
//	models, ok := ctx.Get("parser.models")
//	if !ok {
//	    return fmt.Errorf("parser output required")
//	}
//
// ## Output
//
//	ctx.Set("policy.rbac_engine", engine)          // *RBACEngine
//	ctx.Set("policy.policies", policies)           // []*Policy
//	ctx.Set("policy.roles", roles)                 // []*Role
//	ctx.Set("policy.middleware_generated", true)   // bool
//
// ## Events
//
//	// Policy evaluation
//	ctx.EventBus.Publish("policy.evaluated", PolicyEvent{
//	    UserID:   userID,
//	    Resource: resource,
//	    Action:   action,
//	    Allowed:  allowed,
//	})
//
//	// Middleware generated
//	ctx.EventBus.Publish("policy.middleware_generated", MiddlewareEvent{
//	    Path:   outputPath,
//	    Type:   "http",
//	})
//
//	// Export completed
//	ctx.EventBus.Publish("policy.exported", ExportEvent{
//	    Format: "yaml",
//	    Path:   exportPath,
//	})
//
// # Testing
//
//	func TestPolicyEvaluation(t *testing.T) {
//	    engine := NewRBACEngine()
//
//	    // Add policy
//	    policy := &Policy{
//	        Resource: "user",
//	        Actions:  []string{"read"},
//	        Roles:    []string{"user"},
//	        Effect:   EffectAllow,
//	    }
//	    engine.AddPolicy(policy)
//
//	    // Test evaluation
//	    ctx := &PolicyContext{
//	        UserID:   "user123",
//	        Resource: "user",
//	        Action:   "read",
//	    }
//
//	    allowed, err := engine.Evaluate(ctx)
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    if !allowed {
//	        t.Error("expected access to be allowed")
//	    }
//	}
//
//	func TestMiddlewareGeneration(t *testing.T) {
//	    generator := NewMiddlewareGenerator(engine)
//
//	    middleware, err := generator.GenerateHTTPMiddleware()
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    if !strings.Contains(middleware, "RBACMiddleware") {
//	        t.Error("expected RBACMiddleware function")
//	    }
//	}
//
//	func TestYAMLExport(t *testing.T) {
//	    exporter := NewRBACExporter(engine)
//
//	    yaml, err := exporter.ExportYAML()
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    // Verify YAML structure
//	    var export RBACExport
//	    err = yaml.Unmarshal(yaml, &export)
//	    if err != nil {
//	        t.Fatal(err)
//	    }
//
//	    if len(export.Policies) == 0 {
//	        t.Error("expected at least one policy")
//	    }
//	}
//
// # CLI Commands
//
//	// Generate middleware
//	gometa policy generate-middleware
//
//	// Export policies to YAML
//	gometa policy export --format=yaml --output=policies.yaml
//
//	// Export policies to JSON
//	gometa policy export --format=json --output=policies.json
//
//	// Validate policies
//	gometa policy validate
//
// # See Also
//
//   - modules/parser - Extracts @policy annotations
//   - modules/generator - Integrates RBAC into generated code
//   - core.Module - Module interface
//
// # Related Documentation
//
//   - docs/MODULE_API.md - Policy API specification (PO-053, PO-054, PO-055)
//   - tasks/phase-4-extension-modules/PO-053-RBAC-Core.md
//   - tasks/phase-4-extension-modules/PO-054-RBAC-Export.md
//   - tasks/phase-4-extension-modules/PO-055-Middleware-Generation.md
//   - ARCHITECTURE.md - Policy system architecture
package policy
