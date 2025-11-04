---
title: "Architecture Brief: PO-054 RBAC Rule Generation"
type: "architecture-brief"
description: "Architecture brief for RBAC Rule Generation extending the Policy Module with rule file export capabilities supporting YAML and JSON formats"
status: "completed"
created: "2025-11-03"
updated: "2025-11-04"
tags:
  - "architecture-brief"
  - "rbac"
  - "policy"
  - "export"
  - "PO-054"
audience:
  - "architects"
structure:
  has_toc: true
  has_code_examples: true
coverage: "Current state analysis and requirements for RBAC rule generation"
language: "go"
complexity: "intermediate"
phase: "4"
priority: "P1"
related_documents:
  - "ARCHITECTURE_DESIGN_PO-054.md"
  - "modules/policy/README.md"
version: "1.0"
last_updated: "2025-11-04"
---

# Architecture Brief: PO-054 RBAC Rule Generation

## Task Overview

**Task ID**: PO-054
**Title**: RBAC Rule Generation
**Phase**: 4 - Extension Modules
**Priority**: P1 (High)
**Dependencies**: PO-053 (Policy Module Core) - COMPLETED ✅

## Current State Analysis

### What Exists (PO-053)

The Policy Module Core provides:

1. **Policy Types** (`types.go`):
   - `Policy`: Complete policy definition with roles, permissions, rules
   - `Role`: User roles with permissions and priority
   - `Permission`: Actions on resources with field-level granularity
   - `Rule`: Authorization rules with conditions and effects
   - `Action`: Standard actions (create, read, update, delete, list, search, export, import)
   - `Effect`: Allow/Deny
   - `Operator`: Condition operators (eq, ne, gt, lt, in, nin, contains, etc.)
   - `PolicyScope`: Global, Tenant, User scopes

2. **PolicyParser** (`parser.go`):
   - Extracts policies from struct annotations
   - Parses field-level policy tags: `policy:"roles=admin,user;actions=read,write;sensitive=true"`
   - Parses struct-level comments: `@policy: scope=tenant roles=admin,editor`

3. **PolicyEngine** (`engine.go`):
   - Evaluates authorization requests
   - RBAC logic with role hierarchy
   - Condition evaluation

4. **PolicyStore** (`store.go`):
   - Thread-safe in-memory storage
   - Policy retrieval by name or resource

5. **PolicyGenerator** (`generator.go` - basic):
   - `GeneratePolicyFile()`: Basic policy definitions
   - `GenerateMiddleware()`: HTTP middleware placeholder
   - `GenerateRBACHelpers()`: Role helper functions

**Current Generator Limitation**: Only generates Go code, not RBAC rule files.

## Requirements for PO-054

### Functional Requirements

1. **RBAC Rule File Export**:
   - Generate complete RBAC rule files from parsed policies
   - Support multiple formats: YAML, JSON
   - Export all policy components: roles, permissions, rules, conditions

2. **Format Standards**:
   - YAML format for human readability
   - JSON format for programmatic consumption
   - Support industry-standard RBAC schemas (OPA-compatible, Casbin-compatible, or custom)

3. **Export Capabilities**:
   - Export single policy to file
   - Export all policies to consolidated file
   - Export per-resource policy files
   - Configurable output directory structure

4. **Rule Completeness**:
   - All roles with permissions
   - All permissions with actions
   - All rules with conditions
   - Role hierarchies (if applicable)
   - Policy metadata (name, description, scope, timestamps)

5. **Integration**:
   - Use existing PolicyStore to retrieve policies
   - Integrate with PolicyGenerator or create new RBACExporter
   - Generate files during module Process() phase

### Non-Functional Requirements

1. **Code Quality**: Follow GoMeta patterns (CLAUDE.md)
2. **Test Coverage**: 90%+ (current policy module: 90.4%)
3. **Performance**: Efficient for large policy sets
4. **Maintainability**: Clean separation of concerns
5. **Documentation**: Comprehensive API docs and examples

### Acceptance Criteria

- [ ] YAML format export implemented
- [ ] JSON format export implemented
- [ ] Single policy export function
- [ ] Batch policy export function
- [ ] Configurable output paths
- [ ] File naming conventions
- [ ] Tests with 90%+ coverage
- [ ] Integration tests with sample policies
- [ ] Documentation complete
- [ ] Code review score ≥8/10

## Design Questions for Architect

1. **File Format**:
   - Which RBAC standard should we align with? (OPA, Casbin, AWS IAM, custom)
   - Should we support multiple standards or create our own?

2. **API Design**:
   - Extend existing `PolicyGenerator` or create new `RBACExporter`?
   - What should the API surface look like?

3. **File Structure**:
   - Single monolithic file or per-resource files?
   - Directory structure: `generated/rbac/[resource].yaml`?
   - Naming convention: `[resource]_policy.yaml` or `rbac_[resource].yaml`?

4. **YAML/JSON Schema**:
   ```yaml
   # Example desired output
   policy:
     name: "User"
     resource: "User"
     description: "User resource policies"
     scope: "tenant"
     created_at: "2025-11-03T..."

     roles:
       - name: "admin"
         description: "Administrator role"
         permissions: ["user:create", "user:read", "user:update", "user:delete"]
         priority: 100

       - name: "user"
         description: "Regular user"
         permissions: ["user:read", "user:update"]
         priority: 50

     permissions:
       - id: "user:read"
         action: "read"
         resource: "User"
         description: "Read user data"
         fields: ["ID", "Name", "Email"]

       - id: "user:write"
         action: "write"
         resource: "User"
         description: "Write user data"
         fields: ["Name", "Email"]

     rules:
       - id: "rule-001"
         name: "Admin Full Access"
         description: "Admins have full access"
         roles: ["admin"]
         permissions: ["user:create", "user:read", "user:update", "user:delete"]
         effect: "allow"

       - id: "rule-002"
         name: "User Self Access"
         description: "Users can read/update their own data"
         roles: ["user"]
         permissions: ["user:read", "user:update"]
         conditions:
           - field: "user_id"
             operator: "eq"
             value: "{{context.user_id}}"
         effect: "allow"
   ```

5. **Generator Options**:
   - Should we support format options (compact vs. verbose)?
   - Minified JSON option?
   - Should metadata be optional?

## Proposed Architecture

### Option 1: Extend PolicyGenerator

Add methods to existing `PolicyGenerator`:
- `GenerateRBACYAML(policies []*Policy) (string, error)`
- `GenerateRBACJSON(policies []*Policy) (string, error)`
- `ExportRBACFiles(outputDir string, format string) error`

**Pros**: Single generator, cohesive API
**Cons**: Generator becomes large, multiple responsibilities

### Option 2: New RBACExporter Component

Create new `rbac_exporter.go`:
- `type RBACExporter struct`
- `ExportToYAML(policy *Policy) ([]byte, error)`
- `ExportToJSON(policy *Policy) ([]byte, error)`
- `ExportAllPolicies(store *PolicyStore, format string, outputDir string) error`

**Pros**: Separation of concerns, focused component
**Cons**: More files, need to update module initialization

### Option 3: Format-Specific Exporters

Create specialized exporters:
- `yaml_exporter.go`: YAML-specific logic
- `json_exporter.go`: JSON-specific logic
- `exporter.go`: Interface and factory

**Pros**: Maximum flexibility, easy to add formats
**Cons**: More complex, might be over-engineered

## Technical Considerations

1. **YAML Library**: Use `gopkg.in/yaml.v3` (standard, well-maintained)
2. **JSON Library**: Use `encoding/json` (standard library)
3. **File Operations**: Use `os` and `path/filepath` for cross-platform compatibility
4. **Error Handling**: Wrap errors with context per GoMeta patterns
5. **Logging**: Use structured logging (`ctx.Logger`)
6. **Testing**: Table-driven tests with golden files

## Expected Deliverables

1. **Implementation Files**:
   - `rbac_exporter.go` (or extend `generator.go`)
   - `rbac_exporter_test.go`
   - `testdata/golden/` (expected YAML/JSON outputs)

2. **Integration**:
   - Update `module.go` to call exporter
   - Add configuration to `config.go`

3. **Documentation**:
   - Update `README.md` with RBAC export examples
   - API documentation
   - Format specification document

4. **Tests**:
   - Unit tests for YAML export
   - Unit tests for JSON export
   - Integration tests with PolicyStore
   - Golden file tests

## Questions for Architect

1. Which architectural option (1, 2, or 3) is recommended?
2. What RBAC format standard should we follow?
3. Should we support custom templates for different standards?
4. What configuration options should be exposed?
5. Should export happen automatically in Process() or on-demand via API?
6. How should we handle large policy sets (streaming, batching)?
7. Should we support policy validation before export?
8. What file naming convention is best?

## Success Metrics

- Implementation Score: ≥8/10
- Test Coverage: ≥90%
- Code Review Score: ≥8/10
- CI/CD: All checks pass
- Documentation Score: ≥7/10

---

**Architect Agent**: Please provide detailed design recommendations addressing the questions above and proposing the best implementation approach.
