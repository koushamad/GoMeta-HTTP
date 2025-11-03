# Policy Module

The Policy Module provides the core infrastructure for Role-Based Access Control (RBAC) and authorization in GoMeta.

## Overview

This module parses policy annotations from struct definitions and generates policy rules for authorization and access control. It serves as the foundation for PO-054 (RBAC Rule Generation) and PO-055 (Policy Middleware Generator).

## Features

- **Annotation Parsing**: Extract policy definitions from struct field tags and comments
- **Policy Engine**: Evaluate authorization requests against defined policies
- **Thread-Safe Storage**: In-memory policy store with concurrent access support
- **Flexible RBAC**: Support for roles, permissions, rules, and conditions
- **Multiple Scopes**: Global, tenant, and user-level policy scopes

## Usage

### Basic Example

```go
// Define a struct with policy annotations
type User struct {
    ID       uint   `gorm:"primaryKey" policy:"roles=admin,user;actions=read,write"`
    Name     string `policy:"actions=read"`
    Email    string `policy:"actions=read;roles=admin,user"`
    Password string `policy:"actions=write;roles=admin;sensitive=true"`
}
```

### Module Integration

The Policy Module integrates into GoMeta's module system:

```go
// In main.go or your runtime setup
policyModule := policy.NewPolicyModule()
runtime.Register(policyModule)
```

### Configuration

Configure the policy module via context:

```go
policyConfig := &policy.PolicyConfig{
    Enabled:         true,
    EnforcementMode: policy.EnforcementModeStrict,
    CacheEnabled:    true,
    CacheTTL:        300, // 5 minutes
    OutputDir:       "generated/policy",
    PackageName:     "policy",
}

ctx.Set("config.policy", policyConfig)
```

### Policy Evaluation

```go
// Get the policy engine from context
engine, _ := ctx.Get("policy.engine")
policyEngine := engine.(*policy.PolicyEngine)

// Create a policy request
request := &policy.PolicyRequest{
    UserID:   "user-123",
    Roles:    []string{"user"},
    Resource: "User",
    Action:   policy.ActionRead,
    Context: map[string]string{
        "department": "engineering",
    },
}

// Evaluate the request
evaluation, err := policyEngine.Evaluate(request)
if err != nil {
    // Handle error
}

if evaluation.Allowed {
    // Grant access
} else {
    // Deny access, reason in evaluation.Reason
}
```

## Architecture

### Components

1. **PolicyParser**: Extracts policy definitions from struct annotations
2. **PolicyEngine**: Evaluates authorization requests
3. **PolicyStore**: Thread-safe in-memory policy storage
4. **PolicyGenerator**: Code generation (placeholder for PO-055)

### Policy Structure

```go
type Policy struct {
    Name        string          // Policy name (e.g., "User")
    Resource    string          // Resource type
    Roles       []Role          // Available roles
    Permissions []Permission    // Available permissions
    Rules       []Rule          // Authorization rules
    Scope       PolicyScope     // Global, tenant, or user scope
}
```

### Annotation Format

#### Struct-Level Annotations

```go
// @policy: scope=tenant roles=admin,editor description=Article policies
type Article struct {
    // ...
}
```

#### Field-Level Annotations

```go
type User struct {
    Email    string `policy:"roles=admin,user;actions=read,write"`
    Password string `policy:"roles=admin;actions=write;sensitive=true"`
}
```

**Supported Tags:**

- `roles`: Comma-separated list of roles (e.g., "admin,user,guest")
- `actions`: Comma-separated list of actions (e.g., "read,write,delete")
- `sensitive`: Mark field as sensitive (value: "true")

## Module Lifecycle

1. **Init**: Initialize components (parser, engine, store, generator)
2. **Process**: Parse policies from structs and store them
3. **Shutdown**: Clear policy store

## Dependencies

- **Parser Module**: Depends on parser module for struct metadata (`parser.enriched_structs`)

## Events

The module publishes the following events:

- `policy.before_process`: Before processing starts
- `policy.parsed`: After policies are parsed and stored
- `policy.shutdown`: On module shutdown

## Testing

Run tests with coverage:

```bash
go test -v -coverprofile=coverage.out ./modules/policy
go tool cover -html=coverage.out
```

Current coverage: **90.4%**

## Performance

- **Thread-Safe**: All operations are thread-safe with RW mutexes
- **Concurrent Testing**: Passes race detection (`go test -race`)
- **Benchmarking**: Store operations handle 1000+ concurrent goroutines

## Future Enhancements

### PO-054: RBAC Rule Generation

- Generate complete RBAC rule files (YAML/JSON)
- Support complex role hierarchies
- Export policies for external systems

### PO-055: Policy Middleware Generator

- Generate HTTP middleware for authorization
- Generate gRPC interceptors
- Runtime policy enforcement

## API Reference

### PolicyModule

```go
type PolicyModule struct {
    // ...
}

func NewPolicyModule() *PolicyModule
func (p *PolicyModule) Name() string
func (p *PolicyModule) DependsOn() []string
func (p *PolicyModule) Priority() int
func (p *PolicyModule) Init(ctx *core.Context) error
func (p *PolicyModule) Process(ctx *core.Context) error
func (p *PolicyModule) Shutdown(ctx *core.Context) error
func (p *PolicyModule) GetStore() *PolicyStore
func (p *PolicyModule) GetEngine() *PolicyEngine
func (p *PolicyModule) GetParser() *PolicyParser
```

### PolicyEngine

```go
func (e *PolicyEngine) Evaluate(req *PolicyRequest) (*PolicyEvaluation, error)
func (e *PolicyEngine) EvaluateBatch(requests []*PolicyRequest) ([]*PolicyEvaluation, error)
func (e *PolicyEngine) GetPermissions(userID string, roles []string, resource string) ([]string, error)
```

### PolicyStore

```go
func (s *PolicyStore) AddPolicy(policy *Policy) error
func (s *PolicyStore) GetPolicy(name string) (*Policy, error)
func (s *PolicyStore) GetPoliciesByResource(resource string) ([]*Policy, error)
func (s *PolicyStore) ListPolicies() []*Policy
func (s *PolicyStore) DeletePolicy(name string) error
func (s *PolicyStore) Count() int
func (s *PolicyStore) Clear()
func (s *PolicyStore) HasPolicy(name string) bool
```

## Contributing

When adding new features:

1. Follow GoMeta module patterns (see CLAUDE.md)
2. Maintain 90%+ test coverage
3. Use structured logging (`ctx.Logger`)
4. Publish events for major operations
5. Document all public APIs

## Related Tasks

- **PO-053** (this task): Policy Module Core
- **PO-054**: RBAC Rule Generation
- **PO-055**: Policy Middleware Generator

## License

See project LICENSE file.
