# Plugin Development Guide

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Overview

GoMeta-HTTP plugins are separate processes that communicate with the runtime via RPC. This guide shows you how to create a plugin.

## Plugin Interface

```go
type Plugin interface {
    Name() string
    Version() string
    Init(config map[string]interface{}) error
    Process(data []byte) ([]byte, error)
    Shutdown() error
}
```

## Creating a Plugin

### 1. Create Plugin Directory

```bash
mkdir -p plugins/my-plugin
cd plugins/my-plugin
```

### 2. Initialize Go Module

```bash
go mod init github.com/yourusername/gometa-plugin-my-plugin
go get github.com/hashicorp/go-plugin
go get github.com/iRavenIO/GoMeta-HTTP/sdk/plugin
```

### 3. Implement Plugin Interface

**File**: `main.go`

```go
package main

import (
    "encoding/json"
    "fmt"
    "github.com/hashicorp/go-plugin"
    pluginsdk "github.com/iRavenIO/GoMeta-HTTP/sdk/plugin"
)

type MyPlugin struct {
    config map[string]interface{}
}

func (p *MyPlugin) Name() string {
    return "my-plugin"
}

func (p *MyPlugin) Version() string {
    return "1.0.0"
}

func (p *MyPlugin) Init(config map[string]interface{}) error {
    p.config = config
    fmt.Println("MyPlugin initialized")
    return nil
}

func (p *MyPlugin) Process(data []byte) ([]byte, error) {
    // Deserialize input
    var input map[string]interface{}
    if err := json.Unmarshal(data, &input); err != nil {
        return nil, err
    }

    // Process data
    result := map[string]interface{}{
        "processed": true,
        "plugin":    p.Name(),
        "input":     input,
    }

    // Serialize output
    return json.Marshal(result)
}

func (p *MyPlugin) Shutdown() error {
    fmt.Println("MyPlugin shutting down")
    return nil
}

func main() {
    plugin.Serve(&plugin.ServeConfig{
        HandshakeConfig: pluginsdk.Handshake,
        Plugins: map[string]plugin.Plugin{
            "my-plugin": &pluginsdk.PluginWrapper{Impl: &MyPlugin{}},
        },
    })
}
```

### 4. Build Plugin

```bash
go build -o gometa-plugin-my-plugin
```

### 5. Install Plugin

```bash
# Copy to GoMeta plugins directory
cp gometa-plugin-my-plugin /path/to/gometa/plugins/
```

## Plugin Types

### Generator Plugin

Transforms AST into code:

```go
func (p *GeneratorPlugin) Process(data []byte) ([]byte, error) {
    var ast types.AST
    json.Unmarshal(data, &ast)

    // Generate code from AST
    code := generateCode(&ast)

    return []byte(code), nil
}
```

### Validator Plugin

Validates configuration:

```go
func (p *ValidatorPlugin) Process(data []byte) ([]byte, error) {
    var config Config
    json.Unmarshal(data, &config)

    // Validate
    errors := validateConfig(&config)

    result := ValidationResult{Errors: errors}
    return json.Marshal(result)
}
```

### Transformer Plugin

Transforms data:

```go
func (p *TransformerPlugin) Process(data []byte) ([]byte, error) {
    var input Data
    json.Unmarshal(data, &input)

    // Transform
    output := transform(&input)

    return json.Marshal(output)
}
```

## Testing Plugins

### Unit Tests

```go
func TestMyPlugin_Process(t *testing.T) {
    plugin := &MyPlugin{}
    plugin.Init(nil)

    input := map[string]interface{}{"test": true}
    inputData, _ := json.Marshal(input)

    output, err := plugin.Process(inputData)
    if err != nil {
        t.Fatalf("Process failed: %v", err)
    }

    var result map[string]interface{}
    json.Unmarshal(output, &result)

    if !result["processed"].(bool) {
        t.Fatal("Expected processed=true")
    }
}
```

### Integration Tests

Test with actual GoMeta runtime:

```bash
# Create test project
gometa init testproject

# Configure to use your plugin
# Edit gometa.yaml to reference plugin

# Run compilation
gometa compile

# Verify plugin was called
```

## Plugin Configuration

Plugins receive configuration from `gometa.yaml`:

```yaml
plugins:
  my-plugin:
    enabled: true
    config:
      option1: value1
      option2: value2
```

Access in plugin:

```go
func (p *MyPlugin) Init(config map[string]interface{}) error {
    option1 := config["option1"].(string)
    option2 := config["option2"].(string)
    // Use configuration
    return nil
}
```

## Hot Reload

Plugins support hot reload:

1. Plugin manager detects file change
2. Starts new plugin process
3. Initializes new plugin
4. Kills old plugin process

**Note**: There's a known race condition in parallel hot reload (see Technical Debt #1).

## Error Handling

```go
func (p *MyPlugin) Process(data []byte) ([]byte, error) {
    if len(data) == 0 {
        return nil, fmt.Errorf("empty input data")
    }

    // Process...

    if err != nil {
        // Return error to runtime
        return nil, fmt.Errorf("processing failed: %w", err)
    }

    return output, nil
}
```

## Logging

Use standard output for logging (runtime captures it):

```go
func (p *MyPlugin) Process(data []byte) ([]byte, error) {
    fmt.Printf("[my-plugin] Processing %d bytes\n", len(data))
    // ...
}
```

## Best Practices

1. **Stateless**: Keep plugins stateless when possible
2. **Fast Initialization**: Init() should be quick
3. **Error Messages**: Return descriptive errors
4. **Versioning**: Use semantic versioning
5. **Testing**: Test independently of runtime
6. **Documentation**: Document expected input/output format

## Common Pitfalls

- **Blocking Operations**: RPC calls have timeouts
- **Large Payloads**: Serialize efficiently
- **Memory Leaks**: Clean up resources in Shutdown()
- **Protocol Mismatch**: Ensure handshake config matches runtime

## Plugin Discovery

Runtime discovers plugins by:

1. Scanning `./plugins/` directory
2. Looking for executables matching `gometa-plugin-*`
3. Executing and performing handshake
4. Registering if handshake succeeds

## Related Documents

- [Plugin System Architecture](../architecture/03-plugin-system.md)
- [Plugin API Reference](../api/plugin-api.md)
- [Getting Started](./getting-started.md)

---

*See `plugins/events/` for a complete example plugin.*
