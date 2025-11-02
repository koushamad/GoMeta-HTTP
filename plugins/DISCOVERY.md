---
title: "GoMeta Plugin Discovery System"
type: "Guide"
description: "Automatic plugin discovery system scanning directories for manifests, validating plugins, and integrating with lifecycle management for hot-reload"
status: "published"
phase: "3"
priority: "P1"
created: "2025-10-30"
updated: "2025-10-30"
tags:
  - "plugin-system"
  - "discovery"
  - "hot-reload"
  - "manifests"
  - "automation"
  - "phase-3"
audience:
  - "developers"
  - "devops"
  - "plugin-authors"
complexity: "intermediate"
dependencies:
  - "plugins/README.md"
  - "plugins/INTERFACE_SPEC.md"
related_documents:
  - "plugins/reload/README.md"
  - "plugins/manager/LIFECYCLE_MANAGEMENT.md"
---

# Plugin Discovery System

## Overview

The Plugin Discovery System provides automatic discovery, loading, and management of GoMeta plugins. It scans configured directories for plugin manifests, validates them, and integrates with the plugin manager for lifecycle management.

## Features

- **Automatic Discovery**: Scans configured directories for plugins
- **Manifest Validation**: Ensures plugins meet requirements
- **Hot Reload**: Detects and loads plugin changes at runtime
- **Multiple Formats**: Supports YAML and JSON manifests
- **Event System**: Notifies about plugin changes
- **Integration Ready**: Works seamlessly with plugin manager

## Architecture

```
┌──────────────────────────────────────┐
│         Plugin Discovery             │
├──────────────────────────────────────┤
│  ┌─────────────────────────────┐    │
│  │   Directory Scanner         │    │
│  └──────────┬──────────────────┘    │
│             │                        │
│  ┌──────────▼──────────────────┐    │
│  │   Manifest Parser           │    │
│  └──────────┬──────────────────┘    │
│             │                        │
│  ┌──────────▼──────────────────┐    │
│  │   Validation Engine         │    │
│  └──────────┬──────────────────┘    │
│             │                        │
│  ┌──────────▼──────────────────┐    │
│  │   Plugin Registry           │    │
│  └─────────────────────────────┘    │
└──────────────────────────────────────┘
```

## Usage

### Basic Discovery

```go
import "github.com/kousha/gometa/plugins"

// Create discovery with default config
config := plugins.DefaultDiscoveryConfig()
discovery := plugins.NewPluginDiscovery(config)

// Discover plugins
plugins, err := discovery.Discover()
if err != nil {
    log.Fatal(err)
}

// List discovered plugins
for _, plugin := range plugins {
    fmt.Printf("Found: %s v%s\n", plugin.Manifest.Name, plugin.Manifest.Version)
}
```

### Custom Configuration

```go
config := &plugins.DiscoveryConfig{
    Directories: []string{
        "./plugins",
        "/usr/local/lib/gometa/plugins",
        "~/.gometa/plugins",
    },
    EnableAutoReload: true,
    WatchInterval:    30 * time.Second,
    OnChange: func(plugin *DiscoveredPlugin, event DiscoveryEvent) {
        log.Printf("Plugin %s: %s\n", plugin.Manifest.Name, event)
    },
}

discovery := plugins.NewPluginDiscovery(config)
```

### Auto-Discovery with Watch

```go
// Enable auto-reload
config.EnableAutoReload = true

// Start watching for changes
ctx := context.Background()
go discovery.Watch(ctx)

// Changes will be reported via OnChange callback
```

### Integration with Plugin Manager

```go
// Create integrated discovery and manager
integration := plugins.NewDiscoveryIntegration(
    discoveryConfig,
    managerConfig,
)

// Discover and load all plugins
err := integration.DiscoverAndLoad()
if err != nil {
    log.Fatal(err)
}

// Start auto-discovery
ctx := context.Background()
go integration.StartAutoDiscovery(ctx)
```

## Plugin Manifest Format

### YAML Format (plugin.yaml)

```yaml
name: example-plugin
version: 1.0.0
description: Example plugin for GoMeta
author: Your Name
license: MIT
executable: ./bin/example-plugin
protocol: grpc  # or net-rpc
capabilities:
  - code-generation
  - validation
  - transformation
dependencies:
  - parser
  - validator
config_schema:
  description: Plugin configuration
  required:
    - api_key
  fields:
    - name: api_key
      type: string
      description: API key for authentication
      required: true
    - name: timeout
      type: integer
      description: Operation timeout in seconds
      default_value: "30"
      required: false
requirements:
  min_gometa_version: 1.2.0
  os:
    - linux
    - darwin
  arch:
    - amd64
    - arm64
  resources:
    min_memory_mb: 512
    min_cpu_cores: 2.0
    min_disk_space_mb: 100
metadata:
  homepage: https://example.com
  documentation: https://docs.example.com
```

### Manifest Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Unique plugin identifier |
| `version` | string | Yes | Semantic version (e.g., 1.0.0) |
| `description` | string | No | Brief description of the plugin |
| `author` | string | No | Plugin author or organization |
| `license` | string | No | License identifier |
| `executable` | string | Yes | Path to plugin executable |
| `protocol` | string | Yes | Communication protocol (grpc/net-rpc) |
| `capabilities` | []string | Yes | List of plugin capabilities |
| `dependencies` | []string | No | Other plugins this depends on |
| `config_schema` | object | No | Configuration schema definition |
| `requirements` | object | No | System requirements |
| `metadata` | map | No | Additional metadata |

## Discovery Events

The discovery system emits events when plugin states change:

```go
type DiscoveryEvent string

const (
    EventPluginDiscovered DiscoveryEvent = "discovered"  // New plugin found
    EventPluginUpdated    DiscoveryEvent = "updated"     // Plugin manifest updated
    EventPluginRemoved    DiscoveryEvent = "removed"     // Plugin removed
    EventPluginInvalid    DiscoveryEvent = "invalid"     // Plugin validation failed
)
```

Handle events with a callback:

```go
config.OnChange = func(plugin *DiscoveredPlugin, event DiscoveryEvent) {
    switch event {
    case EventPluginDiscovered:
        log.Printf("New plugin discovered: %s", plugin.Manifest.Name)
    case EventPluginUpdated:
        log.Printf("Plugin updated: %s", plugin.Manifest.Name)
    case EventPluginRemoved:
        log.Printf("Plugin removed: %s", plugin.Manifest.Name)
    case EventPluginInvalid:
        log.Printf("Invalid plugin: %s - %v",
            plugin.ManifestPath, plugin.ValidationErrors)
    }
}
```

## Directory Management

Add or remove directories dynamically:

```go
// Add a new directory to scan
err := discovery.AddDirectory("/new/plugin/path")

// Remove a directory
err := discovery.RemoveDirectory("/old/plugin/path")

// Get current directories
dirs := discovery.GetDirectories()
```

## Statistics

Get discovery statistics:

```go
stats := discovery.GetStats()
fmt.Printf("Total discovered: %d\n", stats["total_discovered"])
fmt.Printf("Valid plugins: %d\n", stats["valid_plugins"])
fmt.Printf("Invalid plugins: %d\n", stats["invalid_plugins"])

// Capability distribution
capabilities := stats["capabilities"].(map[string]int)
for cap, count := range capabilities {
    fmt.Printf("  %s: %d plugins\n", cap, count)
}
```

## Error Handling

The discovery system handles various error scenarios:

```go
// Discover with partial errors
plugins, err := discovery.Discover()
if err != nil {
    // err may contain partial errors from some directories
    log.Printf("Discovery completed with errors: %v", err)
    // plugins still contains successfully discovered plugins
}

// Check individual plugin validity
for _, plugin := range plugins {
    if !plugin.Valid {
        log.Printf("Plugin %s has errors: %v",
            plugin.ManifestPath, plugin.ValidationErrors)
    }
}
```

## Best Practices

1. **Manifest Location**: Place manifest files in the plugin root directory
2. **Executable Path**: Use relative paths from manifest location
3. **Validation**: Always validate manifests before deployment
4. **Dependencies**: Declare all dependencies explicitly
5. **Versioning**: Use semantic versioning for plugins
6. **Capabilities**: Use standard capability names for consistency
7. **Error Handling**: Check Valid flag before using plugins
8. **Hot Reload**: Test plugin updates in development before enabling in production

## Testing

Test plugin discovery:

```go
func TestPluginDiscovery(t *testing.T) {
    // Create test directory
    tmpDir := t.TempDir()

    // Create test manifest
    manifest := &PluginManifest{
        Name:         "test-plugin",
        Version:      "1.0.0",
        Executable:   "./plugin",
        Protocol:     "grpc",
        Capabilities: []string{"test"},
    }

    // Write manifest
    data, _ := yaml.Marshal(manifest)
    os.WriteFile(filepath.Join(tmpDir, "plugin.yaml"), data, 0644)

    // Create executable
    os.WriteFile(filepath.Join(tmpDir, "plugin"), []byte("#!/bin/sh\n"), 0755)

    // Discover
    config := &DiscoveryConfig{
        Directories: []string{tmpDir},
    }
    discovery := NewPluginDiscovery(config)

    plugins, err := discovery.Discover()
    assert.NoError(t, err)
    assert.Len(t, plugins, 1)
    assert.Equal(t, "test-plugin", plugins[0].Manifest.Name)
}
```

## Performance Considerations

- **Directory Scanning**: Large directories may take time to scan
- **Manifest Parsing**: YAML parsing is faster than JSON for small files
- **Validation**: Validation is performed synchronously during discovery
- **Watch Interval**: Balance between responsiveness and CPU usage
- **Event Handling**: Keep event handlers fast to avoid blocking

## Security

- **Executable Validation**: Always verify plugin executables exist and are executable
- **Manifest Validation**: Validate all manifest fields to prevent injection
- **Path Traversal**: Plugin paths are normalized to prevent directory traversal
- **Dependency Cycles**: Circular dependencies are detected and prevented
- **Resource Limits**: Respect resource requirements to prevent overload

## Troubleshooting

### Plugin Not Discovered

1. Check manifest file name (must be plugin.yaml, manifest.yaml, etc.)
2. Verify manifest syntax is valid YAML
3. Ensure executable path is correct and file exists
4. Check discovery directories include plugin location
5. Look for validation errors in discovery output

### Invalid Plugin

1. Check all required fields are present
2. Verify version follows semantic versioning
3. Ensure protocol is either "grpc" or "net-rpc"
4. Confirm at least one capability is defined
5. Check executable has execute permissions

### Watch Not Working

1. Ensure EnableAutoReload is true
2. Verify Watch() is called with valid context
3. Check WatchInterval is reasonable (not too frequent)
4. Ensure OnChange callback is set
5. Look for file system permission issues

## API Reference

See the [API Documentation](https://pkg.go.dev/github.com/kousha/gometa/plugins) for complete reference.

## Related Documentation

- [Plugin Manager](./manager/README.md)
- [Plugin Interface](./INTERFACE_SPEC.md)
- [RPC Implementation](./RPC_IMPLEMENTATION.md)
- [Configuration Management](./config.go)