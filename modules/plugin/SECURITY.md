---
title: "GoMeta Plugin Security Sandbox"
type: "Reference"
description: "Multi-layered security system providing process isolation, resource limits, filesystem sandboxing, network filtering, and capability management for GoMeta plugins"
status: "published"
phase: "3"
priority: "P0"
created: "2025-10-30"
updated: "2025-11-02"
tags:
  - "plugin-system"
  - "security"
  - "sandbox"
  - "isolation"
  - "resource-limits"
  - "phase-3"
audience:
  - "security-engineers"
  - "plugin-authors"
  - "architects"
complexity: "advanced"
dependencies:
  - "modules/plugin/README.md"
  - "plugins/README.md"
related_documents:
  - "plugins/RPC_IMPLEMENTATION.md"
  - "docs/PLUGIN_SECURITY.md"
---

# GoMeta Plugin Security Sandbox

## Overview

The GoMeta Plugin Security Sandbox provides comprehensive security isolation and resource control for plugin execution. This multi-layered security system ensures plugins cannot harm the host system, access unauthorized resources, or interfere with other plugins.

## Architecture

### Security Layers

1. **Process Isolation** - Plugins run in separate processes with restricted privileges
2. **Resource Limits** - CPU, memory, I/O, and network usage controls
3. **Filesystem Sandbox** - Path-based access control with read/write permissions
4. **Network Filtering** - Domain and protocol-based network access control
5. **Capability System** - Fine-grained permission management
6. **Security Monitoring** - Real-time violation detection and audit logging

## Components

### 1. SecuritySandbox (`security.go`)

The core security enforcement component that manages:
- Security policies
- Path validation
- Network validation
- Capability checking
- Violation tracking
- Audit logging

**Key Features:**
- Thread-safe operation
- Policy-based configuration
- Real-time violation detection
- Comprehensive audit trail

### 2. ProcessIsolator (`isolation.go`)

Provides process-level isolation for plugins:
- Separate process execution
- User/group ID switching
- Working directory isolation
- Process monitoring
- Graceful and forced shutdown

**Platform Support:**
- Linux: Namespace isolation (when available)
- macOS: Sandbox profiles
- Windows: Basic process isolation

### 3. ResourceLimiter (`resource_limiter.go`)

Enforces resource consumption limits:
- CPU quota and shares
- Memory limits
- I/O bandwidth limits
- Process/thread limits
- File descriptor limits

**Enforcement Methods:**
- Linux: cgroups v2 (preferred) or rlimits
- macOS: setrlimit system calls
- Cross-platform: Basic resource monitoring

### 4. SecurePluginWrapper (`secure_wrapper.go`)

Orchestrates all security components:
- Combines isolation, limits, and monitoring
- Handles violation responses
- Manages plugin lifecycle
- Collects security metrics

### 5. NetworkFilter

Controls network access:
- Domain whitelist/blacklist
- Protocol restrictions
- Rate limiting
- Wildcard domain matching

## Configuration

### Security Policy

```go
type SecurityPolicy struct {
    // Resource limits
    MaxMemoryMB   int           // Maximum memory in MB
    MaxCPUPercent int           // CPU percentage limit
    MaxGoroutines int           // Goroutine limit
    Timeout       time.Duration // Execution timeout

    // Filesystem access
    AllowedPaths []PathPermission // Allowed paths with permissions
    DeniedPaths  []string         // Explicitly denied paths

    // Network access
    NetworkEnabled   bool     // Enable/disable network
    AllowedDomains   []string // Allowed domains
    AllowedProtocols []string // Allowed protocols

    // Capabilities
    Capabilities []string // Granted capabilities
}
```

### Default Security Policy

```go
policy := DefaultSecurityPolicy()
// Returns:
// - 256MB memory limit
// - 50% CPU limit
// - 100 goroutines max
// - 30 second timeout
// - Network disabled
// - Limited filesystem access
```

### Custom Security Levels

#### Minimal (Most Restrictive)
```go
policy := &SecurityPolicy{
    MaxMemoryMB:   64,
    MaxCPUPercent: 10,
    NetworkEnabled: false,
    AllowedPaths: []PathPermission{
        {Path: "/tmp/plugin", ReadOnly: false},
    },
    Capabilities: []string{"read"},
}
```

#### Standard (Balanced)
```go
policy := &SecurityPolicy{
    MaxMemoryMB:   256,
    MaxCPUPercent: 50,
    NetworkEnabled: true,
    AllowedDomains: []string{"api.example.com"},
    AllowedPaths: []PathPermission{
        {Path: "/tmp/plugin", ReadOnly: false},
        {Path: "./data", ReadOnly: false},
    },
    Capabilities: []string{"read", "write", "network"},
}
```

#### Extended (Less Restrictive)
```go
policy := &SecurityPolicy{
    MaxMemoryMB:   512,
    MaxCPUPercent: 75,
    NetworkEnabled: true,
    AllowedDomains: []string{"*"},
    AllowedPaths: []PathPermission{
        {Path: "/tmp", ReadOnly: false},
        {Path: "./", ReadOnly: false},
    },
    Capabilities: []string{"read", "write", "network", "execute"},
}
```

## Usage Examples

### Basic Plugin Execution with Security

```go
// Create security policy
policy := DefaultSecurityPolicy()
policy.MaxMemoryMB = 128
policy.NetworkEnabled = false

// Create sandbox
sandbox := NewSecuritySandbox(policy)

// Execute plugin with security
wrapper, err := NewSecurePluginWrapper("my-plugin", "/path/to/plugin", &SecureWrapperConfig{
    Policy:          policy,
    IsolationConfig: DefaultIsolationConfig(),
    ResourceConfig:  DefaultResourceLimiterConfig(),
    Timeout:         30 * time.Second,
    KillOnViolation: true,
    MaxViolations:   5,
})

// Run the plugin
ctx := context.Background()
err = wrapper.Execute(ctx, []string{"arg1", "arg2"})

// Check for violations
violations := wrapper.GetViolations()
if len(violations) > 0 {
    for _, v := range violations {
        log.Printf("Security violation: %s - %s", v.Type, v.Message)
    }
}
```

### Path Validation

```go
sandbox := NewSecuritySandbox(policy)

// Validate file access
err := sandbox.ValidatePath("plugin-1", "/tmp/data.txt", false) // read
err := sandbox.ValidatePath("plugin-1", "/tmp/output.txt", true) // write

// Denied paths return errors
err := sandbox.ValidatePath("plugin-1", "/etc/passwd", false)
// Error: access denied: path /etc/passwd is restricted
```

### Network Access Control

```go
// Configure network policy
policy.NetworkEnabled = true
policy.AllowedDomains = []string{"api.example.com", "*.googleapis.com"}
policy.AllowedProtocols = []string{"https"}

sandbox := NewSecuritySandbox(policy)

// Validate network access
err := sandbox.ValidateNetwork("plugin-1", "api.example.com", "https") // OK
err := sandbox.ValidateNetwork("plugin-1", "malware.com", "https")     // Denied
err := sandbox.ValidateNetwork("plugin-1", "api.example.com", "http")  // Protocol denied
```

### Capability Management

```go
policy.Capabilities = []string{"file.read", "file.write", "network.connect"}

sandbox := NewSecuritySandbox(policy)

// Check capabilities
err := sandbox.ValidateCapability("plugin-1", "file.read")    // OK
err := sandbox.ValidateCapability("plugin-1", "admin.root")   // Denied
```

### Resource Monitoring

```go
// Start monitoring
err := sandbox.StartMonitoring("plugin-1")

// Get resource usage
usage, err := sandbox.GetResourceUsage("plugin-1")
fmt.Printf("Memory: %d MB\n", usage["memory_bytes"].(uint64)/1024/1024)
fmt.Printf("Goroutines: %d\n", usage["goroutines"])

// Stop monitoring
err = sandbox.StopMonitoring("plugin-1")
```

## Security Audit Log

### Audit Entry Format

```json
{
  "timestamp": "2025-11-01T00:00:00Z",
  "plugin_id": "example-plugin",
  "action": "filesystem_access",
  "resource": "/tmp/data.txt",
  "allowed": true,
  "reason": "",
  "details": {}
}
```

### Accessing Audit Logs

```go
// Get all audit entries
entries := sandbox.auditLog.GetEntries()

// Get entries for specific plugin
pluginEntries := sandbox.auditLog.GetEntriesForPlugin("plugin-1")

// Process audit entries
for _, entry := range entries {
    if !entry.Allowed {
        log.Printf("Denied: %s tried to %s %s - %s",
            entry.PluginID, entry.Action, entry.Resource, entry.Reason)
    }
}
```

## Violation Handling

### Violation Types

1. **filesystem** - Unauthorized file access
2. **network** - Blocked network request
3. **resource** - Resource limit exceeded
4. **capability** - Capability not granted
5. **process** - Process-related violations
6. **syscall** - Forbidden system call

### Violation Response Strategies

```go
config := &SecureWrapperConfig{
    // Kill plugin after 5 violations
    KillOnViolation: true,
    MaxViolations:   5,
    ViolationWindow: 1 * time.Minute,

    // Or just log violations
    KillOnViolation: false,
}
```

### Custom Violation Handler

```go
wrapper.SetViolationHandler(func(violation SecurityViolation) {
    // Log to external system
    logger.Error("Security violation",
        "plugin", violation.PluginID,
        "type", violation.Type,
        "message", violation.Message)

    // Alert administrators
    if violation.Type == "resource" {
        alertAdmin(violation)
    }

    // Custom response
    if isCritical(violation) {
        wrapper.Stop(5 * time.Second)
    }
})
```

## Platform-Specific Features

### Linux

- **Namespaces**: PID, mount, UTS, IPC isolation
- **cgroups v2**: Fine-grained resource control
- **seccomp**: System call filtering
- **Capabilities**: Linux capability dropping

### macOS

- **sandbox_init**: macOS sandbox profiles
- **setrlimit**: Resource limits
- **Process priorities**: Nice value adjustment

### Windows

- **Job Objects**: Process and resource management
- **Restricted Tokens**: Privilege reduction
- **Basic Isolation**: Process-level separation

## Performance Considerations

1. **Monitoring Overhead**: ~1-2% CPU for monitoring
2. **Isolation Cost**: ~5-10ms startup overhead
3. **Memory Usage**: ~2-5MB per sandbox instance
4. **Audit Log**: Rotates at 1000 entries by default

## Security Best Practices

1. **Principle of Least Privilege**: Grant minimal required permissions
2. **Defense in Depth**: Use multiple security layers
3. **Audit Everything**: Enable comprehensive logging
4. **Regular Reviews**: Periodically review granted permissions
5. **Update Policies**: Adjust based on violation patterns
6. **Test Security**: Include security tests in CI/CD
7. **Monitor Metrics**: Track resource usage patterns

## Troubleshooting

### Common Issues

#### "Operation not permitted" errors
- **Cause**: Insufficient privileges for isolation features
- **Solution**: Run with appropriate permissions or disable advanced isolation

#### High memory usage
- **Cause**: Memory limits too high or not enforced
- **Solution**: Lower memory limits, enable enforcement

#### Network access denied
- **Cause**: Domain not in whitelist or network disabled
- **Solution**: Add domain to allowed list or enable network

#### Plugin killed unexpectedly
- **Cause**: Violation threshold exceeded
- **Solution**: Review violations, adjust limits or threshold

## Testing

### Unit Tests

```bash
# Run security tests
go test -v ./modules/plugin -run "Security"

# Run with race detection
go test -race ./modules/plugin -run "Security"
```

### Integration Tests

```bash
# Run integration tests
go test -v ./modules/plugin -run "Integration"
```

### Coverage

```bash
# Generate coverage report
go test -coverprofile=coverage.out ./modules/plugin
go tool cover -html=coverage.out
```

## API Reference

See the following files for detailed API documentation:
- `security.go` - Core security types and methods
- `isolation.go` - Process isolation API
- `resource_limiter.go` - Resource limiting API
- `secure_wrapper.go` - Secure execution wrapper API

## Future Enhancements

1. **eBPF Integration** - Linux kernel-level monitoring
2. **Machine Learning** - Anomaly detection for violations
3. **Distributed Sandbox** - Cross-machine plugin execution
4. **Policy Templates** - Pre-defined security profiles
5. **GUI Management** - Visual security policy editor

---

Generated with Claude Code
Co-Authored-By: Claude <noreply@anthropic.com>