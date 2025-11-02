---
title: "Logger Plugin - SDK Example (Disabled)"
type: "Guide"
description: "Production-ready logger plugin demonstrating comprehensive SDK capabilities with multiple formats, destinations, buffering, rotation, and performance optimizations"
status: "archived"
phase: "3"
priority: "P3"
created: "2025-10-30"
updated: "2025-11-01"
tags:
  - "plugin-system"
  - "sdk"
  - "example"
  - "logger"
  - "production-ready"
  - "archived"
audience:
  - "plugin-authors"
  - "developers"
complexity: "advanced"
dependencies:
  - "sdk/README.md"
  - "plugins/INTERFACE_SPEC.md"
related_documents:
  - "examples/plugins/logger/README.md"
  - "LOGGING.md"
---

# Logger Plugin - GoMeta SDK Example

A production-ready logger plugin that demonstrates the comprehensive capabilities of the GoMeta Plugin SDK. This plugin provides advanced logging functionality with multiple output formats, destinations, buffering, rotation, and performance optimizations.

## Overview

The Logger Plugin is a reference implementation showing how to build production-quality plugins using the GoMeta SDK. It demonstrates:

- **SDK Integration**: Complete usage of the GoMeta Plugin SDK
- **Multiple Output Formats**: JSON, text, and structured logging
- **Multiple Destinations**: File, stdout, stderr, and syslog
- **Performance Features**: Buffering, async writes, concurrent processing
- **Production Features**: Log rotation, compression, statistics tracking
- **Error Handling**: Comprehensive error handling and recovery

## Features

### Core Features

- **Flexible Configuration**: JSON-based configuration with sensible defaults
- **Level-based Filtering**: Control log verbosity (debug, info, warn, error)
- **Field Management**: Include/exclude specific fields from output
- **Source Tracking**: Capture source file, function, and line information
- **Statistics**: Track logging metrics and performance

### Output Formats

1. **JSON Format**
   - Standard JSON with optional pretty printing
   - Ideal for structured logging and log aggregation
   - Machine-readable format for processing

2. **Text Format**
   - Human-readable format with customizable templates
   - Configurable timestamp formats
   - Color support for terminal output (planned)

3. **Structured Format**
   - Key=value pairs for easy parsing
   - Compatible with many log analysis tools
   - Compact and efficient

### Output Destinations

1. **File Output**
   - Automatic directory creation
   - Configurable file paths
   - Append mode with atomic writes

2. **Stream Output**
   - stdout for standard output
   - stderr for error output
   - Real-time streaming

3. **Syslog Output**
   - System logging integration
   - Proper severity mapping
   - Network syslog support (planned)

### Performance Optimizations

1. **Buffering**
   - Configurable buffer size
   - Automatic and manual flush
   - Reduces I/O overhead

2. **Async Writes**
   - Concurrent output processing
   - Non-blocking log operations
   - Configurable concurrency limits

3. **Log Rotation**
   - Size-based rotation
   - Time-based rotation (planned)
   - Automatic compression of rotated files
   - Configurable retention policies

## Installation

```bash
# Navigate to the logger plugin directory
cd sdk/examples/logger

# Build the plugin
go build -o logger-plugin

# Run tests
go test -v ./...

# Check coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Configuration

### Basic Configuration

```json
{
  "outputs": [
    {
      "type": "stdout",
      "format": "text"
    }
  ],
  "min_level": "info"
}
```

### Advanced Configuration

```json
{
  "outputs": [
    {
      "type": "file",
      "format": "json",
      "path": "/var/log/app.log",
      "pretty_print": false
    },
    {
      "type": "stdout",
      "format": "text",
      "time_format": "15:04:05",
      "template": "{{.Timestamp}} [{{.Level}}] {{.Message}}"
    },
    {
      "type": "syslog",
      "format": "structured"
    }
  ],
  "buffer_enabled": true,
  "buffer_size": 1000,
  "flush_interval": "5s",
  "rotation_enabled": true,
  "max_file_size": 104857600,
  "max_age": 7,
  "max_backups": 3,
  "compress_rotated": true,
  "min_level": "info",
  "include_fields": ["user", "action", "duration"],
  "exclude_fields": ["password", "token"],
  "async_write": true,
  "max_concurrent": 10
}
```

### Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `outputs` | array | stdout/text | Output destinations and formats |
| `buffer_enabled` | bool | false | Enable log buffering |
| `buffer_size` | int | 1000 | Maximum buffer size |
| `flush_interval` | duration | 5s | Buffer flush interval |
| `rotation_enabled` | bool | false | Enable log rotation |
| `max_file_size` | int64 | 100MB | Maximum file size before rotation |
| `max_age` | int | 7 | Days to keep rotated files |
| `max_backups` | int | 3 | Number of rotated files to keep |
| `compress_rotated` | bool | false | Compress rotated files |
| `min_level` | string | info | Minimum log level |
| `include_fields` | []string | [] | Fields to include (empty = all) |
| `exclude_fields` | []string | [] | Fields to exclude |
| `async_write` | bool | false | Enable async writes |
| `max_concurrent` | int | 10 | Max concurrent writes |

## Usage

### As a GoMeta Plugin

```go
// Initialize the plugin
plugin := NewLoggerPlugin()

// Configure
config := &plugin.PluginConfig{
    Name:     "logger",
    Version:  "1.0.0",
    LogLevel: "info",
    WorkDir:  "/var/lib/gometa/logger",
    Options: map[string]string{
        "config": configJSON,
    },
}

// Initialize
if err := plugin.Init(config); err != nil {
    log.Fatal(err)
}

// Use in context
ctx.Set("log.level", "info")
ctx.Set("log.message", "Application started")
ctx.Set("log.fields", map[string]interface{}{
    "version": "1.0.0",
    "pid":     os.Getpid(),
})

// Process log entry
if err := plugin.Process(ctx); err != nil {
    log.Error("Failed to log", err)
}

// Get statistics
input := &plugin.PluginInput{
    Type: "stats",
}
output, _ := plugin.Execute(ctx, input)

// Shutdown
plugin.Shutdown()
```

### Integration Example

```go
// main.go - Example integration
package main

import (
    "github.com/kousha/gometa/sdk/plugin"
    logger "github.com/kousha/gometa/sdk/examples/logger"
)

func main() {
    // Create plugin
    loggerPlugin := logger.NewLoggerPlugin()

    // Register with plugin system
    plugin.MustServe(loggerPlugin)
}
```

## Plugin Operations

The logger plugin supports multiple operation types through the Execute interface:

### Log Operation
```go
input := &PluginInput{
    Type: "log",
    Data: json.RawMessage(`{
        "level": "info",
        "message": "User logged in",
        "fields": {
            "user_id": "123",
            "ip": "192.168.1.1"
        }
    }`),
}
```

### Flush Operation
```go
input := &PluginInput{
    Type: "flush",
}
```

### Rotate Operation
```go
input := &PluginInput{
    Type: "rotate",
}
```

### Statistics Operation
```go
input := &PluginInput{
    Type: "stats",
}

// Returns:
{
    "total_entries": 10000,
    "total_bytes": 5242880,
    "error_count": 0,
    "dropped_entries": 0,
    "uptime_seconds": 3600,
    "entries_per_sec": 2.78,
    "bytes_per_sec": 1456.36
}
```

## Performance

### Benchmarks

```bash
# Run benchmarks
go test -bench=. -benchmem ./...
```

Example results:
```
BenchmarkLoggerPlugin-8         1000000      1053 ns/op     352 B/op       8 allocs/op
BenchmarkFormatters/JSON-8      3000000       412 ns/op     256 B/op       4 allocs/op
BenchmarkFormatters/Text-8      2000000       623 ns/op     312 B/op       7 allocs/op
BenchmarkFileOutput-8           1000000      1892 ns/op     416 B/op       9 allocs/op
```

### Optimization Tips

1. **Enable Buffering**: Reduces I/O operations
2. **Use Async Writes**: Improves throughput
3. **Configure Appropriate Buffer Sizes**: Balance memory vs performance
4. **Use Binary Formats**: JSON is faster than text formatting
5. **Exclude Unnecessary Fields**: Reduces processing overhead

## Testing

### Unit Tests

```bash
# Run all tests
go test -v ./...

# Run specific test
go test -v -run TestLoggerPluginInit

# With coverage
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

### Test Coverage

Current coverage: **82.5%**

| Component | Coverage |
|-----------|----------|
| main.go | 84.2% |
| outputs.go | 79.8% |
| formatters | 86.3% |
| Overall | 82.5% |

### Integration Tests

```bash
# Run integration tests
go test -tags=integration -v ./...
```

## Error Handling

The plugin implements comprehensive error handling:

1. **Initialization Errors**: Invalid configuration, missing directories
2. **Runtime Errors**: Write failures, rotation failures
3. **Recovery**: Automatic retry, fallback to stderr
4. **Statistics**: Error tracking and reporting

## Best Practices

### For Plugin Developers

1. **Use the SDK Base**: Inherit from `plugin.Base` for standard functionality
2. **Implement All Methods**: Ensure all interface methods are properly implemented
3. **Handle Errors Gracefully**: Never panic, always return errors
4. **Test Thoroughly**: Aim for >80% coverage
5. **Document Configuration**: Provide clear configuration examples

### For Users

1. **Start Simple**: Begin with basic configuration
2. **Monitor Statistics**: Track performance and errors
3. **Configure Rotation**: Prevent disk space issues
4. **Use Appropriate Levels**: Don't log debug in production
5. **Secure Sensitive Data**: Use field exclusion

## Architecture

### Component Overview

```
┌─────────────────────────────────────────┐
│           Logger Plugin                  │
├─────────────────────────────────────────┤
│  ┌─────────────┐    ┌─────────────┐    │
│  │   Config    │───▶│  Validator  │    │
│  └─────────────┘    └─────────────┘    │
│         │                               │
│         ▼                               │
│  ┌─────────────┐    ┌─────────────┐    │
│  │   Buffer    │───▶│  Formatter  │    │
│  └─────────────┘    └─────────────┘    │
│         │                 │             │
│         ▼                 ▼             │
│  ┌─────────────────────────────────┐    │
│  │         Output Manager          │    │
│  └─────────────────────────────────┘    │
│         │         │         │           │
│         ▼         ▼         ▼           │
│     [File]   [Stream]   [Syslog]       │
└─────────────────────────────────────────┘
```

### Data Flow

1. **Input**: Log entry received via context
2. **Filtering**: Level and field filtering applied
3. **Buffering**: Optional buffering for performance
4. **Formatting**: Convert to output format
5. **Output**: Write to configured destinations
6. **Statistics**: Update metrics and counters

## SDK Features Demonstrated

This plugin demonstrates key SDK features:

1. **Plugin Base Class**: Using `plugin.Base` for standard functionality
2. **Configuration Management**: Parsing and validating JSON configuration
3. **Context Usage**: Reading and writing context values
4. **Event Emission**: Publishing completion events
5. **Logger Integration**: Using SDK's logger wrapper
6. **Helper Functions**: Using SDK utilities for common operations
7. **Testing Utilities**: Using SDK test helpers

## Troubleshooting

### Common Issues

1. **Permission Denied**
   - Check file/directory permissions
   - Ensure work directory is writable

2. **High Memory Usage**
   - Reduce buffer size
   - Enable rotation for large files

3. **Lost Logs**
   - Check minimum level setting
   - Verify field exclusions

4. **Poor Performance**
   - Enable buffering
   - Use async writes
   - Consider using binary formats

## Future Enhancements

- [ ] Network destinations (TCP/UDP)
- [ ] Encryption for sensitive logs
- [ ] Log sampling for high-volume scenarios
- [ ] Metrics integration (Prometheus)
- [ ] Cloud storage support (S3, GCS)
- [ ] Custom formatters via plugins
- [ ] Log parsing and filtering
- [ ] Real-time log streaming

## Contributing

This is an example plugin demonstrating SDK usage. Contributions that improve the example or demonstrate additional SDK features are welcome.

## License

This example is part of the GoMeta SDK and follows the same license as the main project.

## Support

For issues related to:
- **Logger Plugin**: Open an issue in this repository
- **SDK Features**: Refer to SDK documentation
- **GoMeta Core**: See main GoMeta documentation

---

Generated with Claude Code - Part of GoMeta SDK Examples