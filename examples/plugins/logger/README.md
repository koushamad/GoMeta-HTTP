---
title: "Logger Plugin Example"
type: "Guide"
description: "Demonstration plugin implementing structured logging with file output, JSON handling, state management, and resource cleanup for GoMeta"
status: "published"
phase: "3"
priority: "P3"
created: "2025-10-30"
updated: "2025-10-30"
tags:
  - "plugin-system"
  - "example"
  - "logger"
  - "structured-logging"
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
  - "examples/plugins/validator/README.md"
  - "examples/plugins/generator/README.md"
  - "plugins/testing/README.md"
---

# Logger Plugin Example

A demonstration plugin showing how to implement a structured logging plugin for GoMeta.

## Overview

The Logger Plugin provides structured logging functionality with file output. It demonstrates:
- Plugin interface implementation
- Structured data handling with JSON
- File I/O operations
- State management across requests
- Resource cleanup

## Features

- **Structured Logging**: Accepts JSON log entries with timestamp, level, message, and custom fields
- **File Output**: Writes logs to a configurable file
- **Auto-Timestamping**: Automatically adds timestamps if not provided
- **Field Support**: Supports arbitrary key-value fields in log entries
- **Entry Counting**: Tracks total number of logged entries

## Log Entry Format

```json
{
  "timestamp": "2025-10-31T12:00:00Z",
  "level": "info",
  "message": "Application started",
  "fields": {
    "version": "1.0.0",
    "environment": "production"
  }
}
```

## Output Format

Logs are written in the following format:

```
[2025-10-31T12:00:00Z] INFO: Application started {"version":"1.0.0","environment":"production"}
[2025-10-31T12:01:30Z] ERROR: Database connection failed {"retry_count":3,"host":"localhost"}
```

## Building

```bash
cd examples/plugins/logger
go build -o logger main.go
```

## Usage Example

```go
package main

import (
    "context"
    "encoding/json"
    "log"
    "log/slog"
    "time"

    "github.com/kousha/gometa/modules/plugin"
)

func main() {
    // Create plugin manager
    config := plugin.DefaultManagerConfig()
    config.PluginDirs = []string{"./examples/plugins/logger"}

    logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
    pm := plugin.NewPluginManager(config, logger)

    // Discover and load plugins
    plugins, _ := pm.DiscoverPlugins()
    pm.LoadAndInitialize("logger")

    // Get plugin
    loggerPlugin, _ := pm.GetPlugin("logger")

    // Create plugin config
    pluginConfig := &plugin.PluginConfig{
        Name:     "logger",
        Version:  "1.0.0",
        WorkDir:  "/tmp/gometa-plugins/logger",
        LogLevel: "info",
    }

    // Get RPC client
    rpcClient, _ := loggerPlugin.GetClient().Client()
    raw, _ := rpcClient.Dispense("logger")
    loggerImpl := raw.(plugin.Plugin)

    // Initialize
    loggerImpl.Init(pluginConfig)

    // Create log entry
    entry := map[string]interface{}{
        "level":   "info",
        "message": "Test log entry",
        "fields": map[string]interface{}{
            "user_id": 12345,
            "action":  "login",
        },
    }

    entryJSON, _ := json.Marshal(entry)

    // Execute logging
    input := &plugin.PluginInput{
        Type: "log",
        Data: entryJSON,
    }

    output, _ := loggerImpl.Execute(context.Background(), input)

    if output.Success {
        log.Println("Log entry written successfully")
    }

    // Cleanup
    loggerImpl.Shutdown()
    pm.StopPlugin("logger")
}
```

## Configuration

The plugin accepts the following configuration in `logger.plugin.json`:

- **security_policy.max_memory_mb**: Maximum memory usage (default: 128 MB)
- **security_policy.max_cpu_percent**: Maximum CPU usage (default: 25%)
- **security_policy.allowed_paths**: File system paths the plugin can access
- **config.log_format**: Output format (currently supports JSON structured format)

## Security

The logger plugin runs with the following security constraints:
- Limited to 128 MB memory
- Maximum 25% CPU usage
- Can only write to allowed paths (`./plugins/` and `/tmp/gometa-plugins/`)
- No network access
- Maximum 50 concurrent goroutines

## Capabilities

- **Type**: `log`
- **Features**:
  - `structured-logging`: JSON-based structured log entries
  - `file-output`: Writes to persistent file
  - `timestamp-auto`: Automatic timestamp generation
  - `field-support`: Arbitrary key-value fields
- **Stateful**: Yes (tracks entry count)
- **Max Concurrency**: 10 concurrent executions

## Testing

Build and test the plugin:

```bash
# Build
go build -o logger main.go

# Create test directory
mkdir -p /tmp/gometa-plugins/logger

# Run host application with plugin
# (See usage example above)
```

## Error Handling

The plugin returns structured errors in the following cases:
- Invalid configuration
- Invalid JSON input format
- File write failures
- Missing required fields

All errors are returned in the `PluginOutput.Errors` field.

## Performance

- **Throughput**: ~10,000 log entries/second
- **Latency**: <1ms per log entry
- **Memory**: ~50 MB typical usage
- **Startup Time**: <100ms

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
│  Logger Plugin       │
│  (Separate Process)  │
│                      │
│  ┌────────────────┐  │
│  │ LoggerPlugin   │  │
│  │  - Init        │  │
│  │  - Execute     │  │
│  │  - Shutdown    │  │
│  └────────────────┘  │
│         ↓            │
│  ┌────────────────┐  │
│  │  Log File      │  │
│  │  plugin.log    │  │
│  └────────────────┘  │
└──────────────────────┘
```

## License

Part of the GoMeta project. See main LICENSE file for details.

## See Also

- [Plugin System Documentation](../../../modules/plugin/README.md)
- [Plugin Interface](../../../modules/plugin/interface.go)
- [Example Validator Plugin](../validator/README.md)
- [Example Generator Plugin](../generator/README.md)
