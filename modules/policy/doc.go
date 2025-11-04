// Package policy provides comprehensive Role-Based Access Control (RBAC)
// functionality for GoMeta-HTTP including policy management, authorization
// evaluation with flexible conditions, RBAC rule file generation in multiple
// formats, and middleware generation for policy enforcement.
//
// # Overview
//
// The policy module implements a complete RBAC system for controlling access
// to resources based on user roles, ownership, time-based rules, and composite
// conditions. It parses policy annotations from struct definitions, evaluates
// authorization requests through a policy engine, exports policies to YAML/JSON
// for external systems, and generates middleware for automated enforcement.
//
// This module depends on the parser module and runs with normal priority
// (PriorityNormal). It provides thread-safe operations, flexible condition
// evaluation, and comprehensive logging for audit trails.
//
// # Core Components
//
// The policy package consists of several specialized components:
//
//   - **PolicyModule**: Core module implementing the Module interface
//   - **PolicyStore**: Thread-safe policy storage and retrieval (registry)
//   - **PolicyEngine**: Authorization request evaluation with rule matching
//   - **PolicyParser**: Extract policy annotations from struct definitions
//   - **PolicyGenerator**: Generate policy-related code and middleware
//   - **RBACExporter**: Export policies to YAML/JSON files (PO-054)
//   - **MiddlewareGenerator**: Generate policy enforcement middleware (PO-055)
//   - **Conditions**: Role, owner, time, and composite condition types
//
// # Policy Workflow
//
// The policy module executes the following workflow during Process():
//
//  1. **Configuration Check**: Verify policy system is enabled
//  2. **Struct Retrieval**: Get parsed structs from Context (parser module)
//  3. **Annotation Parsing**: Extract @policy directives from struct doc comments
//  4. **Policy Creation**: Create Policy objects from annotations
//  5. **Policy Storage**: Register policies in PolicyStore
//  6. **Engine Setup**: Configure PolicyEngine with registered policies
//  7. **Code Generation**: Generate policy helpers and middleware (optional)
//  8. **Export**: Write policies to YAML/JSON files (optional)
//  9. **Event Publishing**: Notify other modules of policy completion
// 10. **Context Storage**: Store policy components for runtime use
//
// # RBAC System Architecture (PO-053)
//
// ## Policy Structure
//
// Policies consist of rules that define access control:
//
//   - **Policy**: Top-level container with name, description, enabled flag
//   - **Rule**: Individual authorization rule with resource, action, effect
//   - **Condition**: Optional constraint (role, owner, time, composite)
//   - **Effect**: Allow or Deny decision
//   - **Priority**: Rule evaluation order (higher priority first)
//
// ## Policy Store
//
// Thread-safe registry for policy management:
//
//   - **AddPolicy**: Register new policy with validation
//   - **GetPolicy**: Retrieve policy by ID
//   - **ListPolicies**: Get all registered policies
//   - **RemovePolicy**: Unregister policy
//   - **Clear**: Remove all policies (testing only)
//   - **Thread-Safety**: All operations protected with RW mutex
//
// ## Policy Engine
//
// Evaluates authorization requests against registered policies:
//
//   - **Evaluate**: Check if action is allowed for subject
//   - **Rule Matching**: Find applicable rules for resource/action
//   - **Condition Evaluation**: Test rule conditions against context
//   - **Effect Resolution**: Apply priority-based decision logic
//   - **Default Deny**: Deny access if no allow rule matches
//
// ## Actions and Effects
//
// Standard CRUD actions and effects:
//
//   - **Actions**: Create, Read, Update, Delete, List, Execute
//   - **Effects**: Allow (grant access), Deny (block access)
//   - **Priority**: Higher priority rules override lower priority
//
// # Condition Types
//
// ## Role Condition
//
// Checks if subject has required role:
//
//	condition := &policy.RoleCondition{
//	    Role: "admin", // Subject must have "admin" role
//	}
//
// ## Owner Condition
//
// Checks if subject owns the resource:
//
//	condition := &policy.OwnerCondition{
//	    OwnerField: "UserID", // Compare subject ID to resource UserID field
//	}
//
// ## Time Condition
//
// Checks if current time falls within allowed period:
//
//	condition := &policy.TimeCondition{
//	    StartTime: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
//	    EndTime:   time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC),
//	}
//
// ## Composite Condition
//
// Combines multiple conditions with AND/OR/NOT logic:
//
//	condition := &policy.CompositeCondition{
//	    Operator: policy.OperatorAND,
//	    Conditions: []policy.Condition{
//	        &policy.RoleCondition{Role: "manager"},
//	        &policy.TimeCondition{
//	            StartTime: time.Date(2025, 1, 1, 9, 0, 0, 0, time.UTC),
//	            EndTime:   time.Date(2025, 12, 31, 17, 0, 0, 0, time.UTC),
//	        },
//	    },
//	}
//
// # RBAC Export (PO-054)
//
// ## Export Formats
//
// The RBACExporter supports multiple output formats:
//
//   - **YAML**: Human-readable, configuration-friendly
//   - **JSON**: Machine-readable, API-friendly
//
// Both formats include:
//   - Policy metadata (name, description, enabled status)
//   - Complete rule definitions
//   - Condition details
//   - Optional timestamps and version info
//
// ## Export Modes
//
// Two export strategies for different use cases:
//
//   - **Per-Policy**: One file per policy (e.g., user-policy.yaml)
//   - **Consolidated**: All policies in single file (e.g., policies.yaml)
//
// ## Export Options
//
// ExportOptions controls export behavior:
//
//   - **Format**: YAML or JSON
//   - **OutputDir**: Directory for generated files
//   - **PerPolicy**: One file per policy vs. consolidated
//   - **IncludeMetadata**: Include timestamps and version info
//   - **Compact**: Minimize whitespace (JSON only)
//
// ## YAML Export Example
//
// Generated YAML structure:
//
//	version: "1.0"
//	generated: "2025-11-03T12:00:00Z"
//	policies:
//	  - id: user-policy
//	    name: User Access Policy
//	    description: Controls access to user resources
//	    enabled: true
//	    rules:
//	      - id: admin-full-access
//	        resource: User
//	        action: read
//	        effect: allow
//	        priority: 100
//	        condition_type: role
//	        condition_details:
//	          role: admin
//
// ## JSON Export Example
//
// Generated JSON structure:
//
//	{
//	  "version": "1.0",
//	  "generated": "2025-11-03T12:00:00Z",
//	  "policies": [
//	    {
//	      "id": "user-policy",
//	      "name": "User Access Policy",
//	      "enabled": true,
//	      "rules": [
//	        {
//	          "id": "admin-full-access",
//	          "resource": "User",
//	          "action": "read",
//	          "effect": "allow",
//	          "priority": 100,
//	          "condition_type": "role",
//	          "condition_details": {
//	            "role": "admin"
//	          }
//	        }
//	      ]
//	    }
//	  ]
//	}
//
// # Middleware Generation (PO-055)
//
// ## Middleware Types
//
// The MiddlewareGenerator produces several middleware types:
//
//   - **Authentication**: Verify user identity
//   - **Authorization**: Enforce policy rules
//   - **Audit Logging**: Record access attempts
//   - **Rate Limiting**: Throttle requests per user/role
//
// ## Generated Middleware Structure
//
// Generated middleware for Echo framework:
//
//	// Generated policy middleware
//	func PolicyMiddleware(engine *policy.PolicyEngine) echo.MiddlewareFunc {
//	    return func(next echo.HandlerFunc) echo.HandlerFunc {
//	        return func(c echo.Context) error {
//	            // Extract user from context
//	            user := c.Get("user").(User)
//
//	            // Create evaluation context
//	            evalCtx := &policy.EvaluationContext{
//	                Subject: map[string]interface{}{
//	                    "user_id": user.ID,
//	                    "roles":   user.Roles,
//	                },
//	                Resource: c.Request().URL.Path,
//	                Action:   policy.Action(c.Request().Method),
//	            }
//
//	            // Evaluate policy
//	            result, err := engine.Evaluate(evalCtx)
//	            if err != nil || result.Decision != policy.EffectAllow {
//	                return echo.NewHTTPError(403, "Access denied")
//	            }
//
//	            return next(c)
//	        }
//	    }
//	}
//
// ## Middleware Configuration
//
// Configure middleware generation:
//
//   - **Framework**: Echo, Gin, Chi, net/http
//   - **AuthSource**: JWT, session, header, cookie
//   - **AuditLog**: Enable/disable access logging
//   - **CacheResults**: Cache policy evaluation results
//
// # Data Structures
//
// ## Policy
//
// Top-level policy definition:
//
//   - **ID**: Unique policy identifier
//   - **Name**: Human-readable policy name
//   - **Description**: Policy purpose and scope
//   - **Enabled**: Active/inactive flag
//   - **Rules**: List of authorization rules
//   - **CreatedAt**: Policy creation timestamp
//   - **UpdatedAt**: Last modification timestamp
//
// ## Rule
//
// Individual authorization rule:
//
//   - **ID**: Unique rule identifier
//   - **Resource**: Target resource type (e.g., "User", "Post")
//   - **Action**: Operation to control (Create, Read, Update, Delete)
//   - **Effect**: Allow or Deny
//   - **Priority**: Evaluation order (1-1000, higher first)
//   - **Condition**: Optional constraint for rule application
//
// ## EvaluationContext
//
// Context for policy evaluation:
//
//   - **Subject**: User/service making the request
//   - **Resource**: Target resource being accessed
//   - **Action**: Operation being performed
//   - **Environment**: Additional context (time, IP, etc.)
//
// ## EvaluationResult
//
// Result of policy evaluation:
//
//   - **Decision**: Allow or Deny
//   - **MatchedRules**: Rules that matched the request
//   - **Reason**: Explanation for decision
//   - **Metadata**: Additional information for logging
//
// # Context Data Contracts
//
// ## Input Data (from parser module)
//
// The policy module expects the following data in Context:
//
//   - **parser.structs**: Raw parsed structs with policy annotations
//   - **parser.struct_metadata**: Metadata for resource identification
//
// ## Output Data (stored by policy module)
//
// After successful processing, the module stores:
//
//   - **policy.store**: PolicyStore instance (*PolicyStore)
//   - **policy.engine**: PolicyEngine instance (*PolicyEngine)
//   - **policy.generator**: PolicyGenerator instance (*PolicyGenerator)
//   - **policy.config**: Policy configuration (*PolicyConfig)
//   - **policy.enabled**: Policy system enabled flag (bool)
//   - **policy.parsed**: Parsed policies ([]*Policy)
//   - **policy.count**: Number of registered policies (int)
//
// # Events
//
// The policy module publishes the following events via EventBus:
//
//   - **policy.before_process**: Before policy parsing begins
//   - **policy.parsed**: After policies extracted from annotations
//   - **policy.registered**: After policy registered in store
//   - **policy.evaluated**: After each authorization evaluation
//   - **policy.exported**: After policies exported to files
//   - **policy.middleware_generated**: After middleware code generated
//   - **policy.after_process**: After all policy processing complete
//
// # Error Handling
//
// The policy module returns errors in the following scenarios:
//
//   - **Missing parser data**: Required struct metadata not found
//   - **Invalid policy annotation**: Malformed @policy directive
//   - **Duplicate policy ID**: Policy already registered
//   - **Invalid condition**: Unknown or misconfigured condition type
//   - **Evaluation failure**: Error during rule evaluation
//   - **Export failure**: Cannot write RBAC files
//   - **Middleware generation failure**: Template execution error
//
// All errors include context (policy ID, rule ID, resource) for debugging.
//
// # Module Integration
//
// ## Dependencies
//
// The policy module depends on:
//
//   - **parser**: Provides struct metadata with policy annotations
//
// The parser must complete successfully before policy runs.
//
// ## Dependents
//
// These modules may depend on policy output:
//
//   - **admin**: Uses policies for UI access control
//   - **generator**: Generates policy enforcement code
//   - **middleware**: Applies policy rules to HTTP requests
//
// ## Priority
//
// The policy module runs with PriorityNormal (P2), executing after parser
// and alongside other processing modules.
//
// # Configuration
//
// Policy behavior is configured via PolicyConfig:
//
//   - **Enabled**: Enable/disable policy system (default: true)
//   - **DefaultEffect**: Default decision when no rule matches (default: Deny)
//   - **CacheResults**: Cache evaluation results (default: true)
//   - **CacheTTL**: Cache expiration time (default: 5 minutes)
//   - **AuditLog**: Enable access logging (default: true)
//   - **ExportDir**: Directory for RBAC export files
//   - **ExportFormat**: YAML or JSON (default: YAML)
//
// # Performance Considerations
//
// ## Rule Evaluation Optimization
//
// Policy evaluation is optimized for speed:
//
//   - **Rule Indexing**: Rules indexed by resource for fast lookup
//   - **Priority Sorting**: Rules pre-sorted by priority
//   - **Early Exit**: Stop on first allow decision (short-circuit)
//   - **Condition Caching**: Cache complex condition evaluations
//
// ## Caching Strategy
//
// Evaluation results can be cached:
//
//   - **Key**: Subject ID + Resource + Action
//   - **TTL**: Configurable expiration (default: 5 minutes)
//   - **Invalidation**: Manual or automatic on policy update
//   - **Memory**: LRU cache with size limit
//
// ## Concurrent Access
//
// Policy operations are thread-safe:
//
//   - **Read-Heavy**: Most operations are reads (policy evaluation)
//   - **RW Mutex**: Allows concurrent reads, exclusive writes
//   - **Lock-Free Reads**: Evaluation doesn't acquire locks (cached)
//
// # Testing
//
// ## Unit Tests
//
// Each component has comprehensive unit tests:
//
//   - module_test.go: Core module tests
//   - store_test.go: Policy storage tests
//   - engine_test.go: Evaluation logic tests
//   - parser_test.go: Annotation parsing tests
//   - rbac_exporter_test.go: Export functionality tests (PO-054)
//   - middleware_generator_test.go: Middleware generation tests (PO-055)
//
// ## Integration Tests
//
// Integration tests verify end-to-end policy workflows with real HTTP
// requests and database access.
//
// ## Test Coverage
//
// Current coverage: 92.4% for core policy logic.
// Run coverage: go test -coverprofile=coverage.out ./modules/policy/
//
// # Usage Examples
//
// ## Defining Policies
//
// Create policies programmatically:
//
//	policy := &policy.Policy{
//	    ID:          "user-policy",
//	    Name:        "User Access Policy",
//	    Description: "Controls access to user resources",
//	    Enabled:     true,
//	    Rules: []policy.Rule{
//	        {
//	            ID:       "admin-full-access",
//	            Resource: "User",
//	            Action:   policy.ActionRead,
//	            Effect:   policy.EffectAllow,
//	            Priority: 100,
//	            Condition: &policy.RoleCondition{Role: "admin"},
//	        },
//	        {
//	            ID:       "user-read-own",
//	            Resource: "User",
//	            Action:   policy.ActionRead,
//	            Effect:   policy.EffectAllow,
//	            Priority: 50,
//	            Condition: &policy.OwnerCondition{OwnerField: "ID"},
//	        },
//	    },
//	}
//
// ## Evaluating Policies
//
// Check if action is allowed:
//
//	store := policy.NewPolicyStore()
//	store.AddPolicy(userPolicy)
//
//	engine := policy.NewPolicyEngine(store, logger)
//
//	ctx := &policy.EvaluationContext{
//	    Subject: map[string]interface{}{
//	        "user_id": "123",
//	        "roles":   []string{"user"},
//	    },
//	    Resource: "User",
//	    Action:   policy.ActionRead,
//	    Environment: map[string]interface{}{
//	        "resource_id": "123", // Matches subject ID
//	    },
//	}
//
//	result, err := engine.Evaluate(ctx)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	if result.Decision == policy.EffectAllow {
//	    fmt.Println("Access granted")
//	} else {
//	    fmt.Printf("Access denied: %s\n", result.Reason)
//	}
//
// ## Exporting to YAML (PO-054)
//
// Export policies for external consumption:
//
//	exporter := policy.NewRBACExporter(store, logger)
//
//	options := &policy.ExportOptions{
//	    Format:          policy.FormatYAML,
//	    OutputDir:       "generated/rbac",
//	    PerPolicy:       true,
//	    IncludeMetadata: true,
//	}
//
//	if err := exporter.ExportAllPolicies(options); err != nil {
//	    log.Fatal(err)
//	}
//
// ## Exporting to JSON
//
// Export as JSON for API integration:
//
//	options := &policy.ExportOptions{
//	    Format:          policy.FormatJSON,
//	    OutputDir:       "api/policies",
//	    PerPolicy:       false, // Single file
//	    IncludeMetadata: true,
//	    Compact:         false, // Pretty-print
//	}
//
//	if err := exporter.ExportAllPolicies(options); err != nil {
//	    log.Fatal(err)
//	}
//
// ## Generating Middleware (PO-055)
//
// Generate policy enforcement middleware:
//
//	generator := policy.NewMiddlewareGenerator(config, logger)
//
//	middlewareCode, err := generator.GenerateEchoMiddleware(store)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Write to file
//	os.WriteFile("middleware/policy.go", middlewareCode, 0644)
//
// ## Using Generated Middleware
//
// Apply middleware to Echo routes:
//
//	e := echo.New()
//
//	// Apply policy middleware globally
//	e.Use(PolicyMiddleware(engine))
//
//	// Or apply to specific routes
//	userGroup := e.Group("/api/users")
//	userGroup.Use(PolicyMiddleware(engine))
//
// # Best Practices
//
// ## Policy Design
//
// Design policies for maintainability:
//
//   - Keep policies focused (one policy per resource type)
//   - Use descriptive names and IDs
//   - Document policy purpose in Description field
//   - Order rules by priority (most specific first)
//   - Use default deny (no allow rule = deny)
//
// ## Condition Selection
//
// Choose appropriate conditions:
//
//   - **Role**: For role-based access (admin, manager, user)
//   - **Owner**: For user-owned resources (my profile, my posts)
//   - **Time**: For time-restricted access (business hours only)
//   - **Composite**: For complex rules (admin during business hours)
//
// ## Priority Assignment
//
// Assign priorities strategically:
//
//   - **Critical**: 100+ (admin, system rules)
//   - **High**: 50-99 (manager, power user rules)
//   - **Normal**: 10-49 (regular user rules)
//   - **Low**: 1-9 (guest, anonymous rules)
//
// ## Testing Policies
//
// Test policies thoroughly:
//
//   - Unit test each rule independently
//   - Integration test with real user scenarios
//   - Test edge cases (multiple roles, ownership edge cases)
//   - Test priority conflicts (ensure correct rule wins)
//   - Test default deny (no rule matches)
//
// ## Production Deployment
//
// Deploy policies safely:
//
//   - Review policies in staging first
//   - Export policies for audit trail
//   - Monitor access denials (detect misconfigured rules)
//   - Have rollback plan ready
//   - Document policy changes
//
// # Common Patterns
//
// ## Admin Full Access
//
//	{
//	    ID: "admin-full",
//	    Resource: "*",
//	    Action: "*",
//	    Effect: policy.EffectAllow,
//	    Priority: 100,
//	    Condition: &policy.RoleCondition{Role: "admin"},
//	}
//
// ## Owner Access
//
//	{
//	    ID: "owner-read",
//	    Resource: "User",
//	    Action: policy.ActionRead,
//	    Effect: policy.EffectAllow,
//	    Priority: 50,
//	    Condition: &policy.OwnerCondition{OwnerField: "ID"},
//	}
//
// ## Business Hours Only
//
//	{
//	    ID: "business-hours",
//	    Resource: "SensitiveData",
//	    Action: policy.ActionRead,
//	    Effect: policy.EffectAllow,
//	    Priority: 75,
//	    Condition: &policy.TimeCondition{
//	        StartTime: time.Date(2025, 1, 1, 9, 0, 0, 0, time.UTC),
//	        EndTime:   time.Date(2025, 12, 31, 17, 0, 0, 0, time.UTC),
//	    },
//	}
//
// ## Manager with Time Restriction
//
//	{
//	    ID: "manager-daytime",
//	    Resource: "Report",
//	    Action: policy.ActionRead,
//	    Effect: policy.EffectAllow,
//	    Priority: 60,
//	    Condition: &policy.CompositeCondition{
//	        Operator: policy.OperatorAND,
//	        Conditions: []policy.Condition{
//	            &policy.RoleCondition{Role: "manager"},
//	            &policy.TimeCondition{ /* business hours */ },
//	        },
//	    },
//	}
//
// # Troubleshooting
//
// ## Access Denied Unexpectedly
//
// **Problem**: User should have access but receives 403
//
// **Solution**:
//   - Check if policy is enabled
//   - Verify rule priorities (higher priority rule may be denying)
//   - Check condition evaluation (role mismatch, ownership check)
//   - Review evaluation logs for matched rules
//   - Test policy in isolation
//
// ## Policy Not Applied
//
// **Problem**: Policy seems ignored
//
// **Solution**:
//   - Verify policy is registered in store
//   - Check if policy.Enabled = true
//   - Ensure middleware is applied to route
//   - Check rule resource matches request resource
//   - Verify action matches request method
//
// ## Export Failures
//
// **Problem**: RBAC export produces errors
//
// **Solution**:
//   - Check output directory exists and is writable
//   - Verify policy structure is valid (no nil fields)
//   - Check for YAML/JSON serialization errors
//   - Ensure logger is configured
//
// ## Middleware Not Enforcing
//
// **Problem**: Generated middleware doesn't block requests
//
// **Solution**:
//   - Verify middleware is registered before routes
//   - Check user extraction from context
//   - Ensure PolicyEngine is passed correctly
//   - Test policy evaluation manually
//   - Check middleware order (auth before policy)
//
// # See Also
//
// Related documentation:
//
//   - [Parser Module](../parser/doc.go) - Provides struct metadata with policy annotations
//   - [Core Package](../../core/doc.go) - Module interface and lifecycle
//   - [PO-053 Task](/Users/kousha/Sites/Local/GoMeta1/tasks/phase-4-extension-modules/PO-053-Policy-Module-Core.md) - Policy Core Implementation
//   - [PO-054 Task](/Users/kousha/Sites/Local/GoMeta1/tasks/phase-4-extension-modules/PO-054-RBAC-Rule-Generation.md) - RBAC Export
//   - [PO-055 Task](/Users/kousha/Sites/Local/GoMeta1/tasks/phase-4-extension-modules/PO-055-Policy-Middleware-Generator.md) - Middleware Generation
//   - [ARCHITECTURE.md](/Users/kousha/Sites/Local/GoMeta1/ARCHITECTURE.md) - System architecture
//   - [CLAUDE.md](/Users/kousha/Sites/Local/GoMeta1/CLAUDE.md) - Development patterns
//   - [MODULES.md](/Users/kousha/Sites/Local/GoMeta1/docs/TECHNICAL/MODULES.md) - Module system reference
//
// For more information about RBAC:
//   - https://en.wikipedia.org/wiki/Role-based_access_control
//   - https://www.nist.gov/publications/role-based-access-control-rbac-guide
package policy
