# Plugin API Reference

The GoMeta Plugin System provides extensibility through secure plugin architecture.

## Complete Documentation

For complete Plugin API documentation, see:
- **[Plugin System Documentation](../PLUGIN_SYSTEM.md)** - Complete plugin system guide
- **[Plugin Package README](../../modules/plugin/README.md)** - Plugin implementation details

## Key Documents

- **Architecture**: Plugin system design and security model
- **Discovery**: Plugin discovery and loading mechanisms
- **IPC**: Inter-process communication protocols
- **Lifecycle**: Plugin lifecycle management
- **Security**: Sandboxing and resource limits

## Quick Links

- Source: `modules/plugin/`
- Tests: `modules/plugin/*_test.go`
- Examples: `examples/plugin/`

## Key APIs

- `Plugin` interface - Main plugin interface
- `Manager` - Plugin manager
- `Discovery` - Plugin discovery
- `Host` - Plugin host
- `Client` - Plugin client for IPC

See the [Plugin System Documentation](../PLUGIN_SYSTEM.md) for detailed information.
