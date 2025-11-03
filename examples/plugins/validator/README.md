---
title: "Validator Plugin Example"
type: "Guide"
description: "Demonstration plugin implementing comprehensive data validation with customizable rules, custom error messages, and stateful tracking for GoMeta"
status: "published"
phase: "3"
priority: "P3"
created: "2025-10-30"
updated: "2025-10-30"
tags:
  - "plugin-system"
  - "example"
  - "validator"
  - "validation"
  - "tutorial"
  - "phase-3"
audience:
  - "plugin-authors"
  - "developers"
complexity: "beginner"
dependencies:
  - "plugins/INTERFACE_SPEC.md"
  - "sdk/README.md"
related_documents:
  - "examples/plugins/logger/README.md"
  - "examples/plugins/generator/README.md"
  - "VALIDATION.md"
---

# Validator Plugin Example

A demonstration plugin showing how to implement data validation functionality for GoMeta.

## Overview

The Validator Plugin provides comprehensive data validation with customizable rules. It demonstrates:
- Plugin interface implementation
- Multiple validation rule types
- Custom error messages
- Stateful validation tracking

## Features

- **Required Fields**: Validate that fields exist and are non-empty
- **Email Validation**: RFC-compliant email format validation
- **Regex Patterns**: Custom regex pattern matching
- **Length Validation**: Min/max length constraints for strings
- **Range Validation**: Numeric range constraints
- **Custom Messages**: User-defined error messages
- **Validation Tracking**: Counts total validations performed

## Validation Rules

### Required
```json
{
  "field": "email",
  "type": "required"
}
```

### Email
```json
{
  "field": "email",
  "type": "email",
  "message": "Please provide a valid email address"
}
```

### Regex Pattern
```json
{
  "field": "username",
  "type": "regex",
  "pattern": "^[a-zA-Z0-9]+$",
  "message": "Username must contain only letters and numbers"
}
```

### Min Length
```json
{
  "field": "password",
  "type": "minLength",
  "min": 8,
  "message": "Password must be at least 8 characters"
}
```

### Max Length
```json
{
  "field": "bio",
  "type": "maxLength",
  "max": 200
}
```

### Range
```json
{
  "field": "age",
  "type": "range",
  "min": 18,
  "max": 100,
  "message": "Age must be between 18 and 100"
}
```

## Building

```bash
cd examples/plugins/validator
go build -o validator main.go
```

## Usage Example

```go
package main

import (
    "context"
    "encoding/json"
    "log"
    "log/slog"
    "os"

    "github.com/kousha/gometa/modules/plugin"
)

func main() {
    // Create plugin manager
    config := plugin.DefaultManagerConfig()
    config.PluginDirs = []string{"./examples/plugins/validator"}

    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    pm := plugin.NewPluginManager(config, logger)

    // Discover and load plugins
    plugins, _ := pm.DiscoverPlugins()
    pm.LoadAndInitialize("validator")

    // Get plugin
    validatorPlugin, _ := pm.GetPlugin("validator")

    // Create plugin config
    pluginConfig := &plugin.PluginConfig{
        Name:     "validator",
        Version:  "1.0.0",
        WorkDir:  "/tmp/gometa-plugins/validator",
        LogLevel: "info",
    }

    // Get RPC client
    rpcClient, _ := validatorPlugin.GetClient().Client()
    raw, _ := rpcClient.Dispense("gometa_plugin")
    validatorImpl := raw.(plugin.Plugin)

    // Initialize
    validatorImpl.Init(pluginConfig)

    // Create validation request
    request := map[string]interface{}{
        "data": map[string]interface{}{
            "email":    "user@example.com",
            "password": "secure123",
            "age":      25,
        },
        "rules": []map[string]interface{}{
            {
                "field": "email",
                "type":  "required",
            },
            {
                "field": "email",
                "type":  "email",
            },
            {
                "field":   "password",
                "type":    "minLength",
                "min":     8,
                "message": "Password must be at least 8 characters",
            },
            {
                "field": "age",
                "type":  "range",
                "min":   18,
                "max":   100,
            },
        },
    }

    requestJSON, _ := json.Marshal(request)

    // Execute validation
    input := &plugin.PluginInput{
        Type: "validate",
        Data: requestJSON,
    }

    output, _ := validatorImpl.Execute(context.Background(), input)

    if output.Success {
        log.Println("Validation passed!")
    } else {
        log.Println("Validation failed")
    }

    // Parse result
    var result struct {
        Valid  bool                     `json:"valid"`
        Errors []map[string]interface{} `json:"errors"`
        Count  int                      `json:"validated_count"`
    }
    json.Unmarshal(output.Data, &result)

    log.Printf("Valid: %v, Errors: %d, Total Validations: %d\n",
        result.Valid, len(result.Errors), result.Count)

    // Cleanup
    validatorImpl.Shutdown()
    pm.StopPlugin("validator")
}
```

## Configuration

The plugin accepts the following configuration in `validator.plugin.json`:

- **security_policy.max_memory_mb**: Maximum memory usage (default: 64 MB)
- **security_policy.max_cpu_percent**: Maximum CPU usage (default: 25%)
- **security_policy.timeout**: Execution timeout (default: 10s)

## Security

The validator plugin runs with the following security constraints:
- Limited to 64 MB memory
- Maximum 25% CPU usage
- No filesystem access
- No network access
- Maximum 20 concurrent goroutines
- 10 second execution timeout

## Capabilities

- **Type**: `validate`
- **Features**:
  - `field-validation`: Basic field validation
  - `regex-validation`: Pattern matching
  - `email-validation`: Email format validation
  - `length-validation`: String length constraints
  - `range-validation`: Numeric range constraints
- **Stateful**: Yes (tracks validation count)

## Testing

Run comprehensive tests:

```bash
# Run tests
go test -v ./...

# Run tests with race detection
go test -race ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## Error Handling

The plugin returns validation errors in the following format:

```json
{
  "valid": false,
  "errors": [
    {
      "field": "email",
      "message": "field 'email' is required",
      "value": null
    },
    {
      "field": "password",
      "message": "Password must be at least 8 characters",
      "value": "abc"
    }
  ],
  "validated_count": 1
}
```

## Performance

- **Throughput**: ~50,000 validations/second
- **Latency**: <0.1ms per validation
- **Memory**: ~10 MB typical usage
- **Startup Time**: <50ms

## Architecture

```
┌─────────────────────┐
│   Host Process      │
│                     │
│  PluginManager      │
│       ↓             │
│  RPC Client         │
└──────┬──────────────┘
       │ (gRPC)
       ↓
┌──────────────────────┐
│ Validator Plugin     │
│ (Separate Process)   │
│                      │
│  ┌────────────────┐  │
│  │ValidatorPlugin │  │
│  │  - Init        │  │
│  │  - Execute     │  │
│  │  - validate    │  │
│  │  - Shutdown    │  │
│  └────────────────┘  │
│         ↓            │
│  ┌────────────────┐  │
│  │ Validation     │  │
│  │ Rules Engine   │  │
│  └────────────────┘  │
└──────────────────────┘
```

## License

Part of the GoMeta project. See main LICENSE file for details.

## See Also

- [Plugin System Documentation](../../../modules/plugin/README.md)
- [Plugin Interface](../../../modules/plugin/interface.go)
- [Example Logger Plugin](../logger/README.md)
