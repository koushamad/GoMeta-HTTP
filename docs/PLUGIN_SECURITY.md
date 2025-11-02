---
title: "GoMeta Plugin Security Sandbox"
type: "Guide"
description: "Multi-layered security sandbox for plugins with process isolation, resource limits, filesystem controls, network restrictions, and capability-based permissions"
status: "published"
phase: "3"
priority: "P0"
created: "2025-10-30"
updated: "2025-10-30"
tags:
  - "plugin-system"
  - "security"
  - "sandbox"
  - "isolation"
  - "resource-control"
  - "phase-3"
audience:
  - "security-engineers"
  - "plugin-authors"
  - "architects"
complexity: "advanced"
dependencies:
  - "modules/plugin/SECURITY.md"
  - "plugins/README.md"
related_documents:
  - "plugins/RPC_IMPLEMENTATION.md"
  - "modules/plugin/README.md"
---

# Plugin Security Sandbox Documentation

## Overview

The GoMeta plugin system implements a comprehensive security sandbox to protect the host application from potentially malicious or buggy plugins. The security model provides multiple layers of protection including process isolation, resource limits, filesystem access controls, network restrictions, and capability-based permissions.

## Architecture

### Security Layers

1. **Process Isolation** (via hashicorp/go-plugin)
   - Plugins run in separate OS processes
   - Communication via RPC over local socket
   - Process crashes don't affect the host
   - Clean process termination on shutdown

2. **Resource Control**
   - Memory usage limits (configurable MB)
   - CPU usage limits (percentage)
   - Goroutine count limits
   - Operation timeout enforcement

3. **Filesystem Security**
   - Path whitelisting with read/write permissions
   - Path blacklisting for sensitive directories
   - Path traversal prevention
   - Audit logging of all file operations

4. **Network Security**
   - Enable/disable network access per plugin
   - Domain whitelisting with wildcard support
   - Protocol restrictions (HTTP/HTTPS/etc)
   - Network operation logging

5. **Capability System**
   - Fine-grained permission model
   - Capabilities defined in plugin manifest
   - Runtime capability checking
   - Deny-by-default policy

## Configuration

### Security Policy Structure

```go
type SecurityPolicy struct {
    // Resource limits
    MaxMemoryMB   int           // Maximum memory in MB (default: 256)
    MaxCPUPercent int           // Max CPU usage percentage (default: 50)
    MaxGoroutines int           // Maximum goroutines (default: 100)
    Timeout       time.Duration // Operation timeout (default: 30s)

    // Filesystem access
    AllowedPaths []PathPermission // Whitelisted paths with permissions
    DeniedPaths  []string         // Blacklisted paths

    // Network access
    NetworkEnabled   bool     // Enable network access (default: false)
    AllowedDomains   []string // Whitelisted domains (supports wildcards)
    AllowedProtocols []string // Allowed protocols (default: ["https"])

    // Capabilities
    Capabilities []string // Granted capabilities
}

type PathPermission struct {
    Path     string // Path to allow
    ReadOnly bool   // If true, write operations are denied
}
```

### Default Security Policy

The default policy is highly restrictive:

```yaml
max_memory_mb: 256
max_cpu_percent: 50
max_goroutines: 100
timeout: 30s

allowed_paths:
  - path: "./plugins/"
    read_only: false
  - path: "/tmp/gometa-plugins/"
    read_only: false

denied_paths:
  - "/etc/"
  - "/sys/"
  - "/proc/"
  - "~/.ssh/"
  - "~/.aws/"

network_enabled: false
allowed_domains: []
allowed_protocols: ["https"]
capabilities: []
```

### Plugin-Specific Configuration

Each plugin can define its own security requirements in its manifest:

```json
{
  "name": "example-plugin",
  "version": "1.0.0",
  "security_policy": {
    "max_memory_mb": 512,
    "network_enabled": true,
    "allowed_domains": ["api.example.com", "*.github.com"],
    "capabilities": ["execute", "read_config"]
  }
}
```

## Usage

### Enabling Security

Security is enabled by default. To configure:

```go
config := &ManagerConfig{
    SecurityEnabled: true,
    DefaultSecurityPolicy: &SecurityPolicy{
        MaxMemoryMB: 256,
        NetworkEnabled: false,
        // ... other settings
    },
}

manager := NewPluginManager(config, logger)
```

### Runtime Security Checks

The sandbox performs automatic security checks during plugin operations:

1. **Path Access Validation**
   ```go
   err := sandbox.ValidatePath(pluginID, "/etc/passwd", false)
   // Returns error: "access denied: path /etc/passwd is restricted"
   ```

2. **Network Access Validation**
   ```go
   err := sandbox.ValidateNetwork(pluginID, "evil.com", "https")
   // Returns error: "domain evil.com is not in the allowed list"
   ```

3. **Capability Validation**
   ```go
   err := sandbox.ValidateCapability(pluginID, "admin")
   // Returns error: "plugin does not have capability: admin"
   ```

## Monitoring and Auditing

### Resource Monitoring

The sandbox continuously monitors plugin resource usage:

```go
// Start monitoring
sandbox.StartMonitoring(pluginID)

// Get current usage
usage, _ := sandbox.GetResourceUsage(pluginID)
// Returns: {
//   "memory_bytes": 10485760,
//   "goroutines": 5,
//   "cpu_percent": 12.5,
//   "uptime_seconds": 120.5
// }

// Stop monitoring
sandbox.StopMonitoring(pluginID)
```

### Security Violations

All security violations are tracked:

```go
violations := sandbox.GetViolations()
// Returns: []SecurityViolation{
//   {
//     Type: "filesystem",
//     Message: "access to denied path: /etc/passwd",
//     Timestamp: time.Now(),
//     PluginID: "malicious-plugin",
//   }
// }
```

### Audit Logging

All security-relevant operations are logged:

```go
entries := sandbox.auditLog.GetEntriesForPlugin(pluginID)
// Returns audit trail of all operations
```

## Security Best Practices

### For Plugin Developers

1. **Principle of Least Privilege**
   - Request only the minimum capabilities needed
   - Avoid requesting network access unless necessary
   - Use read-only paths when write access isn't needed

2. **Resource Efficiency**
   - Monitor your plugin's resource usage
   - Implement proper cleanup in shutdown handlers
   - Avoid spawning excessive goroutines

3. **Error Handling**
   - Handle security errors gracefully
   - Don't attempt to bypass security restrictions
   - Report security needs in documentation

### For System Administrators

1. **Policy Configuration**
   - Start with the most restrictive policy
   - Grant additional permissions only when justified
   - Regularly review plugin permissions

2. **Monitoring**
   - Monitor resource usage trends
   - Review security violations regularly
   - Set up alerts for repeated violations

3. **Updates**
   - Keep the plugin system updated
   - Review security policy changes in updates
   - Test plugins after security updates

## Wildcard Domain Support

The sandbox supports wildcard domains for flexible but controlled network access:

- `*.example.com` - Matches any subdomain of example.com
- `api.*.com` - Not supported (wildcards only at start)
- `example.com` - Exact match only

Examples:
- `*.github.com` allows: api.github.com, raw.github.com
- `*.github.com` does NOT allow: github.com (use separate entry)

## Path Security

### Path Validation Rules

1. All paths are cleaned and resolved to absolute paths
2. Path traversal attempts (../) are detected and blocked
3. Symbolic links are resolved before validation
4. Denied paths take precedence over allowed paths

### Examples

```go
// Allowed: plugin's directory
ValidatePath(id, "./plugins/my-plugin/data.txt", true) // OK

// Denied: path traversal attempt
ValidatePath(id, "./plugins/../../../etc/passwd", false) // ERROR

// Denied: blacklisted path
ValidatePath(id, "/etc/shadow", false) // ERROR
```

## Performance Considerations

The security sandbox adds minimal overhead:

- Path validation: ~100ns per check (cached results)
- Network validation: ~50ns per check
- Capability check: ~20ns per check
- Resource monitoring: ~1% CPU overhead

## Troubleshooting

### Common Issues

1. **"Permission Denied" Errors**
   - Check the security policy configuration
   - Verify the path is in the allowed list
   - Check if path is read-only

2. **"Network Access Disabled"**
   - Ensure NetworkEnabled is true in policy
   - Verify domain is in AllowedDomains
   - Check protocol is in AllowedProtocols

3. **"Capability Not Granted"**
   - Add capability to plugin's security policy
   - Verify capability name is correct
   - Check for typos in capability list

### Debug Logging

Enable debug logging to see security decisions:

```go
logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelDebug,
}))
```

## Integration with CI/CD

### Testing Security Policies

```go
func TestPluginSecurity(t *testing.T) {
    policy := &SecurityPolicy{
        NetworkEnabled: false,
        AllowedPaths: []PathPermission{
            {Path: "./test/", ReadOnly: false},
        },
    }

    sandbox := NewSecuritySandbox(policy)

    // Test should fail for network access
    err := sandbox.ValidateNetwork("test", "api.com", "https")
    assert.Error(t, err)

    // Test should pass for allowed path
    err = sandbox.ValidatePath("test", "./test/file.txt", true)
    assert.NoError(t, err)
}
```

### Security Policy Validation

Add to your CI pipeline:

```bash
# Validate all plugin manifests have security policies
for manifest in plugins/*/manifest.json; do
    jq -e '.security_policy' "$manifest" || exit 1
done

# Check for overly permissive policies
for manifest in plugins/*/manifest.json; do
    network=$(jq -r '.security_policy.network_enabled' "$manifest")
    if [ "$network" = "true" ]; then
        domains=$(jq -r '.security_policy.allowed_domains | length' "$manifest")
        if [ "$domains" -eq 0 ]; then
            echo "ERROR: Network enabled without domain restrictions in $manifest"
            exit 1
        fi
    fi
done
```

## Migration Guide

### From Unsecured Plugins

1. **Audit Current Plugin Behavior**
   - Identify filesystem access patterns
   - Document network requirements
   - List required capabilities

2. **Create Security Policy**
   ```json
   {
     "security_policy": {
       "allowed_paths": [
         {"path": "./data/", "read_only": false}
       ],
       "network_enabled": true,
       "allowed_domains": ["api.myservice.com"],
       "capabilities": ["execute"]
     }
   }
   ```

3. **Test with Sandbox**
   - Enable security in test environment
   - Monitor for violations
   - Adjust policy as needed

4. **Deploy**
   - Roll out to production gradually
   - Monitor metrics and violations
   - Fine-tune policies based on real usage

## Future Enhancements

Planned security improvements:

1. **Signed Plugins** - Cryptographic verification of plugin authenticity
2. **Sandbox Profiles** - Predefined security profiles (strict, moderate, permissive)
3. **Dynamic Permissions** - Request additional permissions at runtime with user approval
4. **Security Scoring** - Automatic security risk assessment of plugins
5. **Distributed Policy** - Central policy server for enterprise deployments

## Support

For security-related questions or to report vulnerabilities:

- Documentation: This guide
- Issues: GitHub Issues (label: security)
- Security Reports: security@gometa.dev (for vulnerabilities)

## License

The security sandbox is part of the GoMeta plugin system and is licensed under the same terms as the main project.