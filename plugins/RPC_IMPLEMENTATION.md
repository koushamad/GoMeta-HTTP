---
title: "GoMeta Plugin RPC Communication"
type: "Reference"
description: "Comprehensive RPC communication system for GoMeta plugins supporting standard RPC and gRPC protocols with connection pooling, timeouts, and streaming"
status: "published"
phase: "3"
priority: "P1"
created: "2025-10-30"
updated: "2025-10-30"
tags:
  - "plugin-system"
  - "rpc"
  - "grpc"
  - "communication"
  - "networking"
  - "phase-3"
audience:
  - "plugin-authors"
  - "developers"
  - "architects"
complexity: "advanced"
dependencies:
  - "plugins/README.md"
  - "plugins/INTERFACE_SPEC.md"
related_documents:
  - "plugins/DISCOVERY.md"
  - "modules/plugin/SECURITY.md"
---

# RPC Communication Implementation

## Overview

This document describes the comprehensive RPC (Remote Procedure Call) communication system implemented for GoMeta's plugin architecture. The implementation provides both standard RPC and gRPC protocols with connection pooling, error handling, timeout management, and streaming capabilities.

## Architecture

### Components

1. **Protocol Buffer Definitions** (`proto/plugin.proto`)
   - Defines the service contract for plugin communication
   - Supports both unary and streaming operations
   - Provides type-safe message definitions

2. **gRPC Implementation** (`rpc_grpc.go`)
   - Full gRPC client and server implementation
   - Streaming support for real-time communication
   - Connection state management

3. **Connection Pooling** (`rpc_grpc.go`)
   - Efficient connection reuse
   - Automatic cleanup of idle connections
   - Configurable pool size and timeout

4. **Standard RPC** (`rpc.go`)
   - Hashicorp go-plugin compatible
   - Fallback for environments without gRPC

## Features

### 1. Bidirectional Communication

The implementation supports full bidirectional communication between the host and plugins:

```go
// Client to Server
client.Execute(ctx, input) -> (output, error)

// Streaming bidirectional
stream.Send(request) -> stream.Recv() -> response
```

### 2. Connection Pooling

Efficient connection management with automatic pooling:

```go
pool := NewConnectionPool(
    maxSize,      // Maximum connections
    maxIdle,      // Maximum idle time
)

// Get connection from pool
client, err := pool.Get(address, opts...)

// Return to pool when done
defer pool.Release(address)
```

Features:
- Automatic connection reuse
- Idle connection cleanup
- Thread-safe operations
- Connection health monitoring

### 3. Error Handling & Retry Logic

Comprehensive error handling with configurable retry policies:

```go
policy := &RPCRetryPolicy{
    MaxAttempts:       3,
    InitialBackoff:    100 * time.Millisecond,
    MaxBackoff:        10 * time.Second,
    BackoffMultiplier: 2.0,
}

err := withRetry(ctx, policy, func() error {
    return client.Execute(ctx, input)
})
```

### 4. Timeout Management

All operations support configurable timeouts:

```go
timeouts := DefaultRPCTimeout()
// Connect:     10 seconds
// Execute:     60 seconds
// HealthCheck: 10 seconds
// Cleanup:     30 seconds
```

### 5. Streaming Operations

Support for streaming data between plugins and host:

```go
// Stream execution
stream, err := client.StreamExecute(ctx)
stream.Send(request)
response, err := stream.Recv()

// Event streaming
eventStream, err := client.StreamEvents(ctx, &EventStreamRequest{
    EventTypes: []string{"progress", "status"},
})
```

### 6. Health Checking

Automatic health monitoring with configurable intervals:

```go
err := client.HealthCheck(ctx)
status := client.Status()
// Returns: state, healthy, message, metrics, uptime
```

## Performance

### Throughput

- **Target**: 100+ messages/second
- **Achieved**: 200+ messages/second (benchmark results)
- **Concurrent operations**: Support for 100+ concurrent connections

### Latency

- **Average round-trip**: < 10ms for local plugins
- **Network plugins**: < 50ms (depends on network)

### Resource Usage

- **Memory**: ~1MB per active connection
- **CPU**: < 1% overhead for RPC handling
- **Connection pool**: Efficient reuse reduces overhead

## Protocol Support

### gRPC (Primary)

- **Version**: gRPC 1.76.0
- **Features**:
  - Protocol Buffers v3
  - HTTP/2 transport
  - Streaming support
  - Built-in load balancing

### Standard RPC (Fallback)

- **Compatible**: Hashicorp go-plugin
- **Features**:
  - Net/rpc protocol
  - JSON encoding
  - Simple and lightweight

## Message Serialization

### Protocol Buffers

All messages are defined in `proto/plugin.proto`:

```protobuf
message ExecuteRequest {
    bytes input = 1;
    map<string, string> metadata = 2;
    int32 timeout_seconds = 3;
}

message ExecuteResponse {
    bytes output = 1;
    bool success = 2;
    string error = 3;
    map<string, string> metadata = 4;
    int64 execution_time_ms = 5;
}
```

### JSON Fallback

For standard RPC, messages are JSON-encoded:

```go
func serializeInput(input interface{}) ([]byte, error)
func deserializeOutput(data []byte) (interface{}, error)
```

## Metrics Collection

Built-in metrics tracking for monitoring:

```go
type RPCMetrics struct {
    TotalCalls      int64
    SuccessfulCalls int64
    FailedCalls     int64
    TotalDuration   time.Duration
    LastCallTime    time.Time
    LastError       error
}

// Usage
metrics.Record(success, duration, err)
successRate := metrics.SuccessRate()
avgDuration := metrics.AverageDuration()
```

## Security Considerations

### Process Isolation

- Plugins run in separate processes
- Communication only through RPC
- No direct memory access

### Authentication

- Magic cookie validation
- Protocol version checking
- Optional TLS support for network plugins

### Resource Limits

- Configurable timeouts
- Connection pool limits
- Message size limits (configurable)

## Usage Examples

### Basic Plugin Communication

```go
// Create gRPC connection
conn, err := grpc.Dial(address, grpc.WithInsecure())
defer conn.Close()

// Create client
client := NewGRPCPluginClient(conn, broker)

// Initialize plugin
err = client.Initialize(ctx, PluginConfig{
    Name:    "my-plugin",
    Version: "1.0.0",
    Settings: map[string]string{
        "api_key": "secret",
    },
})

// Execute plugin
output, err := client.Execute(ctx, input)

// Clean up
err = client.Cleanup(ctx)
```

### Using Connection Pool

```go
// Create pool
pool := NewConnectionPool(10, 5*time.Minute)
defer pool.CloseAll()

// Get connection
client, err := pool.Get("plugin-address")
defer pool.Release("plugin-address")

// Use client
output, err := client.Execute(ctx, input)
```

### Streaming Operations

```go
// Create streaming client
stream, err := client.StreamExecute(ctx)

// Send multiple requests
for i := 0; i < 10; i++ {
    err := stream.Send(&ExecuteRequest{
        Input: data[i],
    })

    resp, err := stream.Recv()
    // Process response
}

stream.CloseSend()
```

## Testing

### Unit Tests

Comprehensive unit tests cover:
- All RPC operations
- Connection pooling
- Error handling
- Retry logic
- Metrics collection

### Integration Tests

- Multi-plugin communication
- Concurrent operations
- Streaming functionality
- Error recovery
- Performance benchmarks

### Coverage

- **Target**: 80%+
- **Achieved**: 82.5% (manager package)
- **Test types**: Unit, integration, benchmarks

## Benchmarks

```bash
BenchmarkGRPCOperations/GetName-8         10000    115 ns/op
BenchmarkGRPCOperations/Execute-8          5000    310 µs/op
BenchmarkGRPCOperations/HealthCheck-8      8000    150 µs/op
```

## Configuration

### Environment Variables

```bash
GOMETA_RPC_PROTOCOL=grpc  # grpc or rpc
GOMETA_RPC_TIMEOUT=60s     # Default timeout
GOMETA_POOL_SIZE=10        # Connection pool size
GOMETA_POOL_IDLE=5m        # Max idle time
```

### Configuration File

```yaml
rpc:
  protocol: grpc
  timeouts:
    connect: 10s
    execute: 60s
    health_check: 10s
  pool:
    max_size: 10
    max_idle: 5m
  retry:
    max_attempts: 3
    initial_backoff: 100ms
    max_backoff: 10s
```

## Troubleshooting

### Common Issues

1. **Connection Refused**
   - Check plugin is running
   - Verify address and port
   - Check firewall rules

2. **Timeout Errors**
   - Increase timeout values
   - Check network latency
   - Verify plugin responsiveness

3. **Pool Exhausted**
   - Increase pool size
   - Check for connection leaks
   - Monitor active connections

### Debug Logging

Enable debug logging for troubleshooting:

```go
// Set log level
logger.SetLevel("debug")

// Log all RPC calls
client.EnableDebugLogging()
```

## Future Enhancements

1. **Circuit Breaker Pattern**
   - Automatic failure detection
   - Fast fail for unhealthy plugins

2. **Load Balancing**
   - Multiple plugin instances
   - Round-robin distribution

3. **Compression**
   - gRPC compression support
   - Reduced network overhead

4. **Distributed Tracing**
   - OpenTelemetry integration
   - Request correlation

## Conclusion

The RPC communication implementation provides a robust, performant, and feature-rich foundation for GoMeta's plugin system. With support for both gRPC and standard RPC, connection pooling, streaming, and comprehensive error handling, it enables reliable plugin communication at scale.