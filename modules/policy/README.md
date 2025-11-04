---
title: "GoMeta Policy Module"
type: "module-readme"
description: "Comprehensive Role-Based Access Control (RBAC) module for GoMeta providing policy management, evaluation engine with flexible conditions, and YAML/JSON RBAC rule file generation"
status: "published"
created: "2025-11-03"
updated: "2025-11-04"
tags:
  - "policy"
  - "rbac"
  - "access-control"
  - "authorization"
  - "security"
  - "module"
  - "gometa"
audience:
  - "developers"
  - "module-authors"
  - "security-engineers"
structure:
  has_toc: true
  has_code_examples: true
  has_tables: false
  sections:
    - "Features"
    - "Quick Start"
    - "Policy Evaluation"
    - "RBAC Rule Export"
    - "Condition Types"
    - "Module Integration"
    - "API Reference"
    - "Testing"
    - "Examples"
    - "Related Tasks"
coverage: "Complete RBAC implementation with policy registry, evaluation engine, condition system, and YAML/JSON export"
language: "go"
complexity: "intermediate"
dependencies:
  - "parser"
related_documents:
  - "PO-053"
  - "PO-054"
  - "PO-055"
module_info:
  name: "policy"
  priority: "P1"
  depends_on:
    - "parser"
  test_coverage: "92.4%"
version: "1.0"
last_updated: "2025-11-04"
---

# Policy Module

The Policy Module provides comprehensive Role-Based Access Control (RBAC) support for GoMeta, including policy management, evaluation, and RBAC rule file generation.

## Features

- **Policy Management**: Register and manage access control policies
- **Policy Evaluation**: Evaluate authorization requests with conditions
- **RBAC Rule Export**: Generate YAML and JSON RBAC rule files (PO-054)
- **Flexible Conditions**: Role, owner, time, and composite conditions
- **Thread-Safe**: Concurrent policy operations with RW mutexes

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

### RBAC Rule Export (PO-054)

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

#### YAML Export Example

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

#### JSON Export Example

```json
{
  "version": "1.0",
  "generated": "2025-11-03T12:00:00Z",
  "policies": [
    {
      "id": "user-policy",
      "name": "User Access Policy",
      "enabled": true,
      "rules": [
        {
          "id": "admin-full-access",
          "resource": "User",
          "action": "read",
          "effect": "allow",
          "priority": 100,
          "condition_type": "role",
          "condition_details": {
            "role": "admin"
          }
        }
      ]
    }
  ]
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

### RBACExporter (PO-054)

```go
type RBACExporter struct { ... }

func NewRBACExporter(registry *PolicyRegistry, logger *slog.Logger) *RBACExporter
func (e *RBACExporter) ExportPolicy(policy *Policy, format ExportFormat, includeMetadata bool) ([]byte, error)
func (e *RBACExporter) ExportAllPolicies(options *ExportOptions) error
func (e *RBACExporter) ExportToFile(policy *Policy, filePath string, format ExportFormat, includeMetadata bool) error
```

### Export Options

```go
type ExportOptions struct {
    Format          ExportFormat  // FormatYAML or FormatJSON
    OutputDir       string        // Output directory path
    Compact         bool          // Compact JSON formatting
    IncludeMetadata bool          // Include creation timestamps
    PerPolicy       bool          // One file per policy or consolidated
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

# RBAC exporter tests only
go test -v ./modules/policy -run "RBAC|TestExport"
```

**Current Coverage**: 92.4% (exceeds 90% target)

## Examples

See the `testdata/golden/` directory for complete examples of exported RBAC rule files in both YAML and JSON formats.

## Related Tasks

- **PO-053**: Policy Module Core (completed)
- **PO-054**: RBAC Rule Generation (completed - this feature)
- **PO-055**: Policy Middleware Generator (future)

## Contributing

When adding new features:

1. Follow GoMeta module patterns (see `CLAUDE.md`)
2. Maintain 90%+ test coverage
3. Use structured logging (`logger.Info`, `logger.Debug`)
4. Document all public APIs
5. Add golden test files for new export formats

## License

See project LICENSE file.
