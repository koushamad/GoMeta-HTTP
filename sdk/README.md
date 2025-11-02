---
title: "GoMeta Plugin SDK"
type: "Guide"
description: "Comprehensive SDK for developing GoMeta plugins with base implementations, helpers, utilities, testing framework, and code generation tools"
status: "published"
phase: "3"
priority: "P1"
created: "2025-10-30"
updated: "2025-11-02"
tags:
  - "plugin-system"
  - "sdk"
  - "development"
  - "code-generation"
  - "scaffolding"
  - "phase-3"
audience:
  - "plugin-authors"
  - "developers"
complexity: "intermediate"
dependencies:
  - "plugins/README.md"
  - "plugins/INTERFACE_SPEC.md"
related_documents:
  - "plugins/testing/README.md"
  - "plugins/events/README.md"
  - "examples/plugins/logger/README.md"
---

# GoMeta Plugin SDK

A comprehensive SDK for developing GoMeta plugins with ease. The SDK provides base implementations, helper functions, utilities, and code generation tools to simplify plugin development.

## Features

- **Base Plugin Implementation** - Embeddable base struct with common functionality
- **Context Helpers** - Type-safe data access and manipulation
- **Event System** - Simplified pub/sub operations
- **Configuration Management** - Validation, hot-reload, and environment variables
- **Structured Logging** - Performance tracking and debugging
- **Testing Utilities** - Comprehensive testing framework
- **Code Generation** - Scaffold new plugins instantly
- **Examples** - Ready-to-use plugin templates

## Installation

```bash
go get github.com/kousha/gometa/sdk/plugin
```

## Quick Start

### Using the Generator

Generate a new plugin using the SDK generator:

```bash
# Install the generator
go install github.com/kousha/gometa/sdk/generator/cmd/gometa-plugin-gen

# Generate a simple plugin
gometa-plugin-gen --name="MyPlugin" --author="Your Name" --type=simple

# Or use interactive mode
gometa-plugin-gen
```

### Manual Plugin Creation

```go
package main

import (
    "fmt"
    "github.com/kousha/gometa/sdk/plugin"
    gometaplugin "github.com/kousha/gometa/modules/plugin"
)

type MyPlugin struct {
    plugin.Base
}

func NewMyPlugin() *MyPlugin {
    return &MyPlugin{
        Base: plugin.NewBase(
            "my-plugin",
            "My awesome plugin",
            "Your Name",
            plugin.Version{1, 0, 0},
        ),
    }
}

func (p *MyPlugin) Process(ctx *gometaplugin.Context) error {
    // Get input data safely
    input := plugin.GetString(ctx, "input", "")

    // Process the data
    result := fmt.Sprintf("Processed: %s", input)

    // Store result
    plugin.SetValue(ctx, "output", result)

    // Emit completion event
    plugin.EmitCompleted(ctx, p.Name(), result)

    return nil
}

func main() {
    plugin.MustServe(NewMyPlugin())
}
```

## SDK Components

### 1. Base Plugin (`plugin/base.go`)

The `Base` struct provides default implementations for common plugin interface methods:

```go
type MyPlugin struct {
    plugin.Base  // Embed to get default implementations
    // Your custom fields
}
```

Features:
- Automatic versioning
- Metadata management
- Health status
- Uptime tracking
- Default lifecycle methods

### 2. Context Helpers (`plugin/context.go`)

Type-safe helpers for working with plugin context:

```go
// Get values with defaults
str := plugin.GetString(ctx, "key", "default")
num := plugin.GetInt(ctx, "key", 0)
data := plugin.GetMap(ctx, "key", nil)

// Set values
plugin.SetValue(ctx, "key", value)

// Transactions for atomic updates
tx := plugin.BeginTransaction(ctx)
tx.Set("key1", value1)
tx.Set("key2", value2)
tx.Commit()  // or tx.Rollback()
```

### 3. Event System (`plugin/events.go`)

Simplified event handling:

```go
// Subscribe to events
plugin.Subscribe(ctx, "data.*", func(data interface{}) error {
    // Handle event
    return nil
})

// Publish events
plugin.PublishEvent(ctx, "my.event", eventData)

// Standard lifecycle events
plugin.EmitStarted(ctx, pluginName)
plugin.EmitCompleted(ctx, pluginName, result)
plugin.EmitError(ctx, pluginName, err)
```

### 4. Configuration (`plugin/config.go`)

Configuration management with validation:

```go
type Config struct {
    Host string `json:"host" validate:"required"`
    Port int    `json:"port" validate:"min=1,max=65535"`
}

config := &Config{}
if err := plugin.LoadConfig(ctx, config); err != nil {
    return err
}
```

Features:
- Struct tag validation
- Environment variable support
- Hot-reload capability
- Schema generation

### 5. Logging (`plugin/logger.go`)

Structured logging with performance tracking:

```go
log := plugin.NewLogger(ctx)
log.Info("Processing", "count", 10)

// Track execution time
defer plugin.TrackTime(log, "operation")()

// Performance logging
perf := plugin.NewPerformanceLogger(log)
defer perf.StartTimer("process")()
perf.LogSummary()
```

### 6. Testing (`plugin/testing.go`)

Comprehensive testing utilities:

```go
func TestMyPlugin(t *testing.T) {
    p := NewMyPlugin()
    ctx := plugin.NewTestContextWithLogger(t)

    // Set test data
    plugin.SetTestData(ctx, map[string]interface{}{
        "input": "test data",
    })

    // Test plugin
    err := p.Process(ctx.Context)

    // Assertions
    plugin.AssertNoError(t, err)
    plugin.AssertKeyExists(t, ctx, "output")
    plugin.AssertEventPublished(t, ctx, "plugin.completed")
}
```

## Plugin Types

The SDK generator supports four plugin types:

### 1. Simple Plugin
Basic plugin with minimal boilerplate. Perfect for getting started.

```bash
gometa-plugin-gen --type=simple --name="SimplePlugin"
```

### 2. Advanced Plugin
Full-featured plugin with:
- Configuration management
- Event handling
- Performance metrics
- Hot-reload support

```bash
gometa-plugin-gen --type=advanced --name="AdvancedPlugin"
```

### 3. Processor Plugin
Specialized for data processing tasks:
- Batch processing
- Stream processing
- Data transformation

```bash
gometa-plugin-gen --type=processor --name="DataProcessor"
```

### 4. Generator Plugin
For code generation plugins:
- Template management
- Model-driven generation
- Multiple output formats

```bash
gometa-plugin-gen --type=generator --name="CodeGenerator"
```

## Examples

Check the `examples/` directory for complete plugin implementations:

- `examples/simple/` - Minimal plugin example
- `examples/advanced/` - Full-featured plugin with all SDK features
- `examples/tutorial/` - Step-by-step tutorial plugin

## Best Practices

1. **Always embed plugin.Base** for standard functionality
2. **Use context helpers** for type-safe data access
3. **Emit lifecycle events** for monitoring
4. **Validate configuration** on startup
5. **Use structured logging** for debugging
6. **Write comprehensive tests** using testing utilities
7. **Handle errors with context** using WrapError
8. **Document your plugin's contract** (input/output)

## API Reference

### Version

```go
version := plugin.Version{
    Major: 1,
    Minor: 2,
    Patch: 3,
}
fmt.Println(version.String()) // "1.2.3"
```

### Events

Standard event names:
- `plugin.started` - Plugin has started
- `plugin.ready` - Plugin is ready to process
- `plugin.completed` - Processing completed
- `plugin.failed` - Processing failed
- `data.received` - Data received
- `data.processed` - Data processed
- `config.changed` - Configuration changed
- `health.check` - Health check request

### Context Operations

```go
// Basic operations
SetValue(ctx, key, value)
GetString(ctx, key, default)
HasKey(ctx, key)
RemoveKey(ctx, key)

// Batch operations
Keys(ctx) []string
Clear(ctx)

// Transactions
tx := BeginTransaction(ctx)
tx.Set(key, value)
tx.Commit()

// Namespacing
key := WithNamespace("mymodule", "setting")
namespace, actualKey := ExtractNamespace(key)
```

### Configuration

```go
// Load configuration
LoadConfig(ctx, &config)

// Generate schema
schema, _ := GenerateSchema(config)

// Save configuration
SaveConfig("config.json", config)

// Hot-reload
mgr := NewConfigManager(&config)
mgr.LoadFromFile("config.yaml")
mgr.OnChange(func(newConfig interface{}) {
    // Handle change
})
mgr.StartWatcher()
```

### Testing

```go
// Test utilities
AssertNoError(t, err)
AssertKeyExists(t, ctx, "key")
AssertEventPublished(t, ctx, "event.name")

// Mock plugin
mock := NewMockPlugin("test")
mock.ProcessFunc = func(ctx *Context) error {
    return nil
}

// Table-driven tests
RunTableTests(t, testCases)

// Benchmarking
BenchmarkPlugin(b, plugin, setup)
```

## Troubleshooting

### Plugin doesn't start
- Check that you're calling `plugin.Serve()` or `plugin.MustServe()`
- Verify the handshake configuration matches

### Configuration not loading
- Ensure config struct has proper tags
- Check environment variable names (PLUGIN_ prefix)
- Validate JSON/YAML syntax

### Events not received
- Verify event pattern matches event name
- Check that event bus is available in context
- Ensure subscription happens before event publishing

### Tests failing
- Use `NewTestContextWithLogger(t)` for better debugging
- Check that test data is set before processing
- Verify event assertions match actual events

## Contributing

Contributions are welcome! Please ensure:

1. Tests pass with 80%+ coverage
2. Code follows Go conventions
3. Documentation is updated
4. Examples work correctly

## License

MIT License - see LICENSE file for details

## Support

For questions and support:
- Create an issue on GitHub
- Check existing examples
- Read the API documentation

## Changelog

### v1.0.0
- Initial SDK release
- Base plugin implementation
- Context helpers
- Event system
- Configuration management
- Logging utilities
- Testing framework
- Plugin generator

---

Built with ❤️ for the GoMeta community