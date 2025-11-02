---
title: "GoMeta Plugin Interface Specification"
type: "Reference"
description: "Complete specification of plugin interface contracts including ExtendedPlugin interface, RPC protocols, configuration management, and validation requirements"
status: "published"
phase: "3"
priority: "P1"
created: "2025-10-30"
updated: "2025-10-30"
tags:
  - "plugin-system"
  - "interface"
  - "specification"
  - "api"
  - "rpc"
  - "phase-3"
audience:
  - "plugin-authors"
  - "developers"
  - "architects"
complexity: "advanced"
dependencies:
  - "plugins/README.md"
related_documents:
  - "plugins/RPC_IMPLEMENTATION.md"
  - "plugins/DISCOVERY.md"
  - "sdk/README.md"
---

# Plugin Interface Specification

## Overview

This document specifies the plugin interface contracts for GoMeta plugins, including the ExtendedPlugin interface, RPC implementation details, configuration management, and validation requirements.

## ExtendedPlugin Interface

### Core Interface Definition

```go
type ExtendedPlugin interface {
    // Identification methods
    Name() string
    Version() string
    Capabilities() []string
    Dependencies() []string

    // Lifecycle methods
    Initialize(ctx context.Context, config PluginConfig) error
    Execute(ctx context.Context, input interface{}) (interface{}, error)
    Cleanup(ctx context.Context) error

    // Health and status methods
    HealthCheck(ctx context.Context) error
    Status() PluginStatus

    // Configuration methods
    ValidateConfig(config PluginConfig) error
    GetConfigSchema() ConfigSchema
}
```

### Method Specifications

#### Name() string
- **Purpose**: Returns the unique identifier for the plugin
- **Requirements**: Must be unique across all plugins, use kebab-case
- **Example**: `"api-generator"`, `"database-migrator"`

#### Version() string
- **Purpose**: Returns the semantic version of the plugin
- **Requirements**: Must follow semantic versioning (MAJOR.MINOR.PATCH)
- **Example**: `"1.2.3"`, `"2.0.0-beta.1"`

#### Capabilities() []string
- **Purpose**: Declares what capabilities the plugin provides
- **Requirements**: Use standard capability names when applicable
- **Standard Capabilities**:
  - `"generate"` - Code generation
  - `"validate"` - Validation operations
  - `"transform"` - Data transformation
  - `"analyze"` - Code/data analysis
  - `"migrate"` - Migration operations
  - `"test"` - Test generation/execution
  - `"document"` - Documentation generation

#### Dependencies() []string
- **Purpose**: Lists other plugins this plugin depends on
- **Requirements**: Plugin names or versioned names (name@version)
- **Example**: `[]string{"parser", "validator@1.0.0"}`

#### Initialize(ctx context.Context, config PluginConfig) error
- **Purpose**: Initialize the plugin with configuration
- **Requirements**:
  - Must validate configuration before proceeding
  - Should establish connections/resources
  - Must respect context cancellation
- **Error Handling**: Return error if initialization fails

#### Execute(ctx context.Context, input interface{}) (interface{}, error)
- **Purpose**: Main execution method for plugin operations
- **Requirements**:
  - Must handle context cancellation
  - Should validate input types
  - Return structured output
- **Input/Output**: Plugin-specific, should be documented

#### Cleanup(ctx context.Context) error
- **Purpose**: Clean up resources when plugin is stopping
- **Requirements**:
  - Close all connections
  - Release all resources
  - Must complete within reasonable time
- **Error Handling**: Log errors but try to continue cleanup

#### HealthCheck(ctx context.Context) error
- **Purpose**: Verify plugin is operational
- **Requirements**:
  - Check critical dependencies
  - Verify connections are alive
  - Should complete quickly (<5 seconds)
- **Return**: nil if healthy, error with details if unhealthy

#### Status() PluginStatus
- **Purpose**: Return current plugin status
- **Requirements**:
  - Must not block
  - Should return cached status
  - Include relevant metrics
- **Structure**:
```go
type PluginStatus struct {
    Healthy bool
    Message string
    LastCheck string
    Metrics map[string]interface{}
}
```

#### ValidateConfig(config PluginConfig) error
- **Purpose**: Validate plugin configuration
- **Requirements**:
  - Check all required fields
  - Validate data types
  - Check value constraints
- **When Called**: Before Initialize(), during configuration updates

#### GetConfigSchema() ConfigSchema
- **Purpose**: Return configuration schema for validation
- **Requirements**:
  - Define all configuration fields
  - Specify types and constraints
  - Include descriptions
- **Used For**: Configuration UI generation, validation

## Configuration Management

### PluginConfig Structure

```go
type PluginConfig struct {
    Name        string                 `yaml:"name" json:"name"`
    Version     string                 `yaml:"version" json:"version"`
    Enabled     bool                   `yaml:"enabled" json:"enabled"`
    Settings    map[string]interface{} `yaml:"settings" json:"settings"`
    Timeout     int                    `yaml:"timeout" json:"timeout"`
    RetryPolicy *RetryConfig           `yaml:"retry_policy" json:"retry_policy"`
}

type RetryConfig struct {
    MaxAttempts         int     `yaml:"max_attempts" json:"max_attempts"`
    InitialDelaySeconds int     `yaml:"initial_delay_seconds" json:"initial_delay_seconds"`
    BackoffMultiplier   float64 `yaml:"backoff_multiplier" json:"backoff_multiplier"`
}
```

### Configuration Schema

```go
type ConfigSchema struct {
    Description string                      `json:"description"`
    Required    []string                    `json:"required"`
    Properties  map[string]PropertySchema   `json:"properties"`
}

type PropertySchema struct {
    Type        string        `json:"type"`
    Description string        `json:"description"`
    Default     interface{}   `json:"default,omitempty"`
    Required    bool          `json:"required"`
    Enum        []interface{} `json:"enum,omitempty"`
    Min         *float64      `json:"min,omitempty"`
    Max         *float64      `json:"max,omitempty"`
    Pattern     string        `json:"pattern,omitempty"`
}
```

### Configuration Validation Rules

1. **Type Validation**
   - `string`: Text values
   - `number`: Float64 values
   - `integer`: Int values
   - `boolean`: True/false
   - `array`: List of values
   - `object`: Nested configuration

2. **Constraint Validation**
   - `min/max`: Numeric bounds
   - `pattern`: Regex for strings
   - `enum`: Allowed values
   - `required`: Must be present

3. **Environment Variables**
   - Pattern: `GOMETA_PLUGIN_<NAME>_<SETTING>`
   - Overrides YAML configuration
   - Type conversion automatic

## RPC Communication

### RPC Methods

The RPC implementation provides these methods:

```go
// Client-side RPC methods
Plugin.Name(args interface{}, resp *string)
Plugin.Version(args interface{}, resp *string)
Plugin.Capabilities(args interface{}, resp *[]string)
Plugin.Dependencies(args interface{}, resp *[]string)
Plugin.Initialize(args InitializeArgs, resp *error)
Plugin.Execute(args ExecuteArgs, resp *ExecuteResponse)
Plugin.Cleanup(args interface{}, resp *error)
Plugin.HealthCheck(args interface{}, resp *error)
Plugin.Status(args interface{}, resp *PluginStatus)
Plugin.ValidateConfig(args PluginConfig, resp *error)
Plugin.GetConfigSchema(args interface{}, resp *ConfigSchema)
```

### Handshake Protocol

```go
var PluginHandshake = plugin.HandshakeConfig{
    ProtocolVersion:  2,
    MagicCookieKey:   "GOMETA_PLUGIN",
    MagicCookieValue: "gometa-plugin-v2",
}
```

### Error Handling in RPC

- Errors are serialized as strings
- Complex errors lose type information
- Use error codes in message for type detection
- Client reconstructs typed errors

## Error Types

### Standard Error Types

```go
const (
    ErrorTypeLoad          // Plugin loading error
    ErrorTypeStart         // Startup error
    ErrorTypeStop          // Shutdown error
    ErrorTypeHealth        // Health check failure
    ErrorTypeCommunication // RPC error
    ErrorTypeValidation    // Validation error
)
```

### Error Structure

```go
type PluginError struct {
    PluginName string
    ErrorType  ErrorType
    Message    string
    Cause      error
    Timestamp  time.Time
    Context    map[string]interface{}
}
```

## Version Compatibility

### Semantic Versioning Rules

1. **Major Version**: Breaking changes
   - Must match exactly for compatibility
   - Example: 1.x.x incompatible with 2.x.x

2. **Minor Version**: New features, backward compatible
   - Higher minor versions compatible
   - Example: 1.2.x compatible with 1.0.x requirement

3. **Patch Version**: Bug fixes
   - Always compatible within same major.minor
   - Example: 1.2.3 compatible with 1.2.0 requirement

### Compatibility Check

```go
func ValidateVersionCompatibility(required, provided string) error {
    // Returns nil if compatible
    // Returns error with details if incompatible
}
```

## Plugin Development Guidelines

### Required Implementation

1. All interface methods must be implemented
2. Name and Version must return constants
3. Initialize must store configuration
4. Execute must validate input types
5. Cleanup must be idempotent
6. HealthCheck must be fast

### Best Practices

1. **Initialization**
   - Validate configuration first
   - Establish connections with timeout
   - Log initialization steps
   - Set up internal state

2. **Execution**
   - Type check inputs
   - Use context for cancellation
   - Return structured errors
   - Log important operations

3. **Cleanup**
   - Close connections gracefully
   - Cancel background operations
   - Log cleanup completion
   - Don't panic on errors

4. **Health Checking**
   - Check critical dependencies
   - Cache health status
   - Include diagnostic information
   - Complete within 5 seconds

5. **Error Handling**
   - Use typed errors
   - Include context information
   - Log errors appropriately
   - Return actionable messages

### Testing Requirements

1. **Unit Tests**
   - Test all interface methods
   - Mock external dependencies
   - Test error conditions
   - Validate configuration schema

2. **Integration Tests**
   - Test with real RPC
   - Verify plugin lifecycle
   - Test dependency handling
   - Validate health checks

3. **Coverage Target**
   - Minimum 80% line coverage
   - Critical paths 100% covered
   - Error paths tested

## Security Considerations

1. **Process Isolation**
   - Plugins run in separate processes
   - Communication via RPC only
   - No shared memory access

2. **Configuration Security**
   - Sensitive data in environment variables
   - No secrets in configuration files
   - Validate all inputs

3. **Resource Limits**
   - Timeout on all operations
   - Memory limits per plugin
   - Connection pool limits

4. **Access Control**
   - Plugins declare required capabilities
   - Host validates capability requests
   - Audit plugin operations

## Performance Guidelines

1. **Initialization**
   - Should complete within 30 seconds
   - Lazy load when possible
   - Cache configuration

2. **Execution**
   - Respect timeout configuration
   - Stream large data sets
   - Use connection pooling

3. **Health Checks**
   - Complete within 5 seconds
   - Cache results for 30 seconds
   - Minimal resource usage

4. **Cleanup**
   - Complete within 30 seconds
   - Force termination if needed
   - Log slow cleanup

## Migration Guide

### From Module to Plugin

1. **Interface Changes**
   ```go
   // Old Module interface
   type Module interface {
       Name() string
       Process(ctx *Context) error
   }

   // New Plugin interface
   type ExtendedPlugin interface {
       Name() string
       Execute(ctx context.Context, input interface{}) (interface{}, error)
       // ... additional methods
   }
   ```

2. **Configuration Migration**
   - Move from struct tags to ConfigSchema
   - Add validation method
   - Support environment variables

3. **Error Handling**
   - Use typed errors
   - Add error context
   - Implement recovery

4. **Testing Updates**
   - Add RPC tests
   - Test health checks
   - Verify cleanup

## Appendix

### Example Plugin Implementation

See `examples/plugin/` directory for complete example implementation.

### Reference Documentation

- [HashiCorp go-plugin](https://github.com/hashicorp/go-plugin)
- [GoMeta Architecture](../ARCHITECTURE.md)
- [Plugin Manager](./manager/README.md)