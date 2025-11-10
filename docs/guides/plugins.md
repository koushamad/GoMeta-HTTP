# Plugin Development and Usage Guide

**Last Updated**: November 10, 2025

## Overview

GoMeta's plugin system allows you to extend functionality without modifying core code. Plugins are separate processes that communicate with GoMeta via RPC, providing flexibility, isolation, and language independence.

## Table of Contents

1. [Quick Start](#quick-start)
2. [Plugin Architecture](#plugin-architecture)
3. [Creating a Plugin](#creating-a-plugin)
4. [Plugin Types](#plugin-types)
5. [Plugin Configuration](#plugin-configuration)
6. [Plugin Discovery](#plugin-discovery)
7. [Hot Reload](#hot-reload)
8. [Testing Plugins](#testing-plugins)
9. [Best Practices](#best-practices)
10. [Troubleshooting](#troubleshooting)

---

## Quick Start

### Step 1: Enable Plugins

```yaml
# gometa.yaml
plugins:
  enabled: true
  autoload: true
  directory: "./plugins"
```

### Step 2: Create a Plugin

```bash
# Create plugin directory
mkdir -p plugins/my-plugin
cd plugins/my-plugin

# Initialize Go module
go mod init github.com/yourusername/gometa-plugin-my-plugin
```

### Step 3: Implement Plugin Interface

```go
// main.go
package main

import (
    "encoding/json"
    "fmt"
    "github.com/hashicorp/go-plugin"
    pluginsdk "github.com/kousha/gometa/sdk/plugin"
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

### Step 4: Build and Install

```bash
# Build plugin
go build -o gometa-plugin-my-plugin

# Copy to plugins directory
cp gometa-plugin-my-plugin /path/to/your/project/plugins/

# Make executable
chmod +x /path/to/your/project/plugins/gometa-plugin-my-plugin
```

### Step 5: Use Your Plugin

```bash
# GoMeta will automatically discover and load the plugin
gometa generate
```

---

## Plugin Architecture

### Communication Flow

```
┌─────────────┐         RPC          ┌──────────────┐
│   GoMeta    │ ◄─────────────────► │    Plugin    │
│   Runtime   │      (HashiCorp      │   Process    │
└─────────────┘       go-plugin)     └──────────────┘
```

### Plugin Lifecycle

1. **Discovery**: GoMeta scans plugin directory
2. **Handshake**: Verify plugin protocol compatibility
3. **Initialization**: Call plugin's `Init()` method
4. **Processing**: Call plugin's `Process()` method
5. **Shutdown**: Call plugin's `Shutdown()` method

### Plugin Interface

All plugins must implement:

```go
type Plugin interface {
    Name() string                               // Unique plugin identifier
    Version() string                            // Plugin version
    Init(config map[string]interface{}) error   // Initialize with config
    Process(data []byte) ([]byte, error)        // Process data
    Shutdown() error                            // Clean up resources
}
```

---

## Creating a Plugin

### Project Structure

```
gometa-plugin-my-plugin/
├── main.go              # Plugin implementation
├── go.mod               # Go module file
├── go.sum              # Dependencies
├── README.md            # Plugin documentation
└── examples/            # Usage examples
```

### Dependencies

```bash
go get github.com/hashicorp/go-plugin
go get github.com/kousha/gometa/sdk/plugin
```

### Complete Example

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "github.com/hashicorp/go-plugin"
    pluginsdk "github.com/kousha/gometa/sdk/plugin"
)

// MyPlugin implements the Plugin interface
type MyPlugin struct {
    config  map[string]interface{}
    counter int
}

func (p *MyPlugin) Name() string {
    return "my-plugin"
}

func (p *MyPlugin) Version() string {
    return "1.0.0"
}

func (p *MyPlugin) Init(config map[string]interface{}) error {
    p.config = config
    p.counter = 0

    // Validate configuration
    if _, ok := config["option1"]; !ok {
        return fmt.Errorf("missing required config: option1")
    }

    log.Printf("[%s] Initialized with config: %+v", p.Name(), config)
    return nil
}

func (p *MyPlugin) Process(data []byte) ([]byte, error) {
    // Deserialize input
    var input map[string]interface{}
    if err := json.Unmarshal(data, &input); err != nil {
        return nil, fmt.Errorf("failed to unmarshal input: %w", err)
    }

    log.Printf("[%s] Processing: %+v", p.Name(), input)

    // Increment counter
    p.counter++

    // Process data
    result := map[string]interface{}{
        "plugin":      p.Name(),
        "version":     p.Version(),
        "processed":   true,
        "input":       input,
        "call_count":  p.counter,
        "config":      p.config,
    }

    // Serialize output
    output, err := json.Marshal(result)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal output: %w", err)
    }

    return output, nil
}

func (p *MyPlugin) Shutdown() error {
    log.Printf("[%s] Shutting down. Processed %d requests", p.Name(), p.counter)
    return nil
}

func main() {
    // Serve plugin
    plugin.Serve(&plugin.ServeConfig{
        HandshakeConfig: pluginsdk.Handshake,
        Plugins: map[string]plugin.Plugin{
            "my-plugin": &pluginsdk.PluginWrapper{
                Impl: &MyPlugin{},
            },
        },
    })
}
```

---

## Plugin Types

### Generator Plugin

Transforms AST into code:

```go
type GeneratorPlugin struct{}

func (p *GeneratorPlugin) Process(data []byte) ([]byte, error) {
    var ast types.AST
    if err := json.Unmarshal(data, &ast); err != nil {
        return nil, err
    }

    // Generate code from AST
    code := generateHandlers(&ast)

    return []byte(code), nil
}

func generateHandlers(ast *types.AST) string {
    var buf bytes.Buffer
    buf.WriteString("package handlers\n\n")

    for _, model := range ast.Models {
        buf.WriteString(fmt.Sprintf("type %sHandler struct {}\n", model.Name))
    }

    return buf.String()
}
```

### Validator Plugin

Validates configuration or data:

```go
type ValidatorPlugin struct{}

func (p *ValidatorPlugin) Process(data []byte) ([]byte, error) {
    var config Config
    if err := json.Unmarshal(data, &config); err != nil {
        return nil, err
    }

    // Validate
    errors := validateConfig(&config)

    result := ValidationResult{
        Valid:  len(errors) == 0,
        Errors: errors,
    }

    return json.Marshal(result)
}

func validateConfig(config *Config) []string {
    var errors []string

    if config.Name == "" {
        errors = append(errors, "name is required")
    }

    if config.Port < 1 || config.Port > 65535 {
        errors = append(errors, "port must be between 1 and 65535")
    }

    return errors
}
```

### Transformer Plugin

Transforms data:

```go
type TransformerPlugin struct{}

func (p *TransformerPlugin) Process(data []byte) ([]byte, error) {
    var input Data
    if err := json.Unmarshal(data, &input); err != nil {
        return nil, err
    }

    // Transform
    output := transform(&input)

    return json.Marshal(output)
}

func transform(data *Data) *Data {
    // Convert field names to snake_case
    data.UserName = toSnakeCase(data.UserName)
    data.EmailAddress = toSnakeCase(data.EmailAddress)
    return data
}
```

### Logger Plugin

Custom logging implementation:

```go
type LoggerPlugin struct {
    file *os.File
}

func (p *LoggerPlugin) Init(config map[string]interface{}) error {
    logPath := config["log_path"].(string)
    file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return err
    }
    p.file = file
    return nil
}

func (p *LoggerPlugin) Process(data []byte) ([]byte, error) {
    var logEntry LogEntry
    if err := json.Unmarshal(data, &logEntry); err != nil {
        return nil, err
    }

    // Write to file
    line := fmt.Sprintf("[%s] %s: %s\n",
        time.Now().Format(time.RFC3339),
        logEntry.Level,
        logEntry.Message)

    _, err := p.file.WriteString(line)
    return nil, err
}

func (p *LoggerPlugin) Shutdown() error {
    return p.file.Close()
}
```

---

## Plugin Configuration

### Global Plugin Settings

```yaml
# gometa.yaml
plugins:
  enabled: true               # Enable/disable plugin system
  autoload: true              # Auto-discover plugins
  directory: "./plugins"      # Plugin directory
  timeout: "30s"              # RPC timeout
```

### Per-Plugin Configuration

```yaml
plugins:
  enabled: true

  # Configure individual plugins
  plugins_config:
    validator:
      enabled: true
      timeout: "60s"
      config:
        strict: true
        rules:
          - "no_empty_strings"
          - "valid_email"

    logger:
      enabled: true
      config:
        log_path: "./plugin.log"
        level: "debug"

    transformer:
      enabled: false  # Disabled
```

### Accessing Configuration in Plugin

```go
func (p *MyPlugin) Init(config map[string]interface{}) error {
    // Read config values
    strict, ok := config["strict"].(bool)
    if !ok {
        strict = false  // Default value
    }

    rules, ok := config["rules"].([]interface{})
    if ok {
        for _, rule := range rules {
            p.rules = append(p.rules, rule.(string))
        }
    }

    return nil
}
```

---

## Plugin Discovery

### Naming Convention

Plugins must follow the naming pattern:

```
gometa-plugin-<name>
```

**Examples**:
- `gometa-plugin-validator`
- `gometa-plugin-logger`
- `gometa-plugin-transformer`

### Discovery Process

1. GoMeta scans the plugin directory
2. Looks for executables matching `gometa-plugin-*`
3. Executes each plugin binary
4. Performs handshake to verify compatibility
5. Registers successfully loaded plugins

### Manual Registration

```go
package main

import (
    "github.com/kousha/gometa/modules/plugin"
)

func main() {
    manager := plugin.NewPluginManager()

    // Load plugin explicitly
    err := manager.Load("/path/to/gometa-plugin-myplugin")
    if err != nil {
        log.Fatal(err)
    }
}
```

---

## Hot Reload

GoMeta supports hot-reloading of plugins without restarting the application.

### Enable Hot Reload

```yaml
plugins:
  enabled: true
  hot_reload: true
  watch_interval: "5s"  # Check for changes every 5 seconds
```

### How It Works

1. Plugin manager detects file change
2. Shuts down old plugin process
3. Starts new plugin process
4. Initializes new plugin
5. Switches to new plugin instance

### Known Limitations

- Race condition in parallel hot reload (see Technical Debt #1)
- Workaround: Reload plugins sequentially

---

## Testing Plugins

### Unit Tests

```go
package main

import (
    "encoding/json"
    "testing"
)

func TestMyPlugin_Process(t *testing.T) {
    plugin := &MyPlugin{}

    // Initialize
    config := map[string]interface{}{
        "option1": "value1",
    }
    if err := plugin.Init(config); err != nil {
        t.Fatalf("Init failed: %v", err)
    }

    // Prepare input
    input := map[string]interface{}{"test": true}
    inputData, _ := json.Marshal(input)

    // Process
    output, err := plugin.Process(inputData)
    if err != nil {
        t.Fatalf("Process failed: %v", err)
    }

    // Verify output
    var result map[string]interface{}
    json.Unmarshal(output, &result)

    if !result["processed"].(bool) {
        t.Error("Expected processed=true")
    }

    // Shutdown
    if err := plugin.Shutdown(); err != nil {
        t.Fatalf("Shutdown failed: %v", err)
    }
}
```

### Integration Tests

Test plugin with actual GoMeta runtime:

```bash
# Create test project
mkdir test-plugin && cd test-plugin
gometa init

# Configure to use plugin
# Edit gometa.yaml

# Run generation
gometa generate

# Verify plugin was called
grep "plugin output" generated/
```

### Manual Testing

```bash
# Test plugin directly
./gometa-plugin-myplugin

# Should output handshake information
```

---

## Best Practices

### 1. Keep Plugins Stateless

Avoid storing state between calls when possible:

```go
// Good: Stateless processing
func (p *MyPlugin) Process(data []byte) ([]byte, error) {
    return transform(data), nil
}

// Avoid: Stateful processing (unless necessary)
func (p *MyPlugin) Process(data []byte) ([]byte, error) {
    p.state.Counter++  // State can cause issues
    return process(data, p.state), nil
}
```

### 2. Fast Initialization

Keep `Init()` method quick:

```go
// Good: Quick initialization
func (p *MyPlugin) Init(config map[string]interface{}) error {
    p.config = config
    return nil
}

// Avoid: Slow initialization
func (p *MyPlugin) Init(config map[string]interface{}) error {
    // Don't do expensive operations here
    p.db = connectToDatabase()  // Too slow!
    return nil
}
```

### 3. Descriptive Errors

Return clear, actionable error messages:

```go
// Good: Descriptive error
if value == "" {
    return nil, fmt.Errorf("field 'name' is required but was empty")
}

// Bad: Vague error
if value == "" {
    return nil, fmt.Errorf("validation failed")
}
```

### 4. Version Your Plugins

Use semantic versioning:

```go
func (p *MyPlugin) Version() string {
    return "1.2.3"  // MAJOR.MINOR.PATCH
}
```

### 5. Test Independently

Test plugins without GoMeta runtime:

```go
func TestPlugin(t *testing.T) {
    plugin := &MyPlugin{}
    plugin.Init(nil)

    output, err := plugin.Process(testData)
    // Assert expectations
}
```

### 6. Document Input/Output Format

```go
// MyPlugin processes user data
//
// Input format:
//   {
//     "user_id": "123",
//     "action": "create"
//   }
//
// Output format:
//   {
//     "success": true,
//     "message": "User created"
//   }
type MyPlugin struct{}
```

### 7. Handle Cleanup

Always clean up resources in `Shutdown()`:

```go
func (p *MyPlugin) Shutdown() error {
    if p.file != nil {
        p.file.Close()
    }
    if p.connection != nil {
        p.connection.Close()
    }
    return nil
}
```

### 8. Use Timeouts

Avoid blocking operations:

```go
func (p *MyPlugin) Process(data []byte) ([]byte, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    result, err := p.processWithContext(ctx, data)
    if err == context.DeadlineExceeded {
        return nil, fmt.Errorf("processing timeout")
    }
    return result, err
}
```

---

## Troubleshooting

### Plugin Not Loading

**Problem**: Plugin not discovered by GoMeta

**Solutions**:
```bash
# Check naming
ls -la plugins/
# Should be: gometa-plugin-<name>

# Check executable permission
chmod +x plugins/gometa-plugin-myplugin

# Check plugin works standalone
./plugins/gometa-plugin-myplugin
```

### Handshake Failure

**Problem**: `plugin handshake failed`

**Solution**: Ensure plugin uses correct handshake config:

```go
plugin.Serve(&plugin.ServeConfig{
    HandshakeConfig: pluginsdk.Handshake,  // Use SDK handshake
    Plugins: ...
})
```

### Plugin Timeout

**Problem**: `plugin timeout after 30s`

**Solutions**:
```yaml
# Increase timeout
plugins:
  timeout: "60s"
```

Or optimize plugin initialization/processing.

### Plugin Crash

**Problem**: `plugin process crashed`

**Solutions**:
```bash
# Run plugin directly to see error
./plugins/gometa-plugin-myplugin

# Check logs
# Fix initialization issues
```

### Race Conditions

**Problem**: Tests fail with `-race` flag

**Known Issue**: Plugin manager parallel operations have race condition

**Workaround**: Load plugins sequentially or run without `-race`

---

## Related Documentation

- [Plugin Development (Developer Guide)](../development/plugin-development.md)
- [Plugin System Architecture](../architecture/03-plugin-system.md)
- [SDK Examples](../../examples/plugins/)
- [Troubleshooting Guide](./troubleshooting.md)

---

**Plugin System Version**: 1.0
**Last Updated**: November 10, 2025
