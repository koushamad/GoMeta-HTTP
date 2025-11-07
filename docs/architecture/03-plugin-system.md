# Plugin System Architecture

**Status**: 📝 Draft | **Last Updated**: November 7, 2025

## Overview

GoMeta-HTTP's plugin system enables runtime extensibility via process-based isolation and RPC communication.

## Architecture

### Process-Based Isolation

Plugins run as **separate OS processes** communicating via RPC:

```
┌──────────────┐         RPC          ┌──────────────┐
│   GoMeta     │ ◄────────────────────► │   Plugin     │
│   Runtime    │   (hashicorp/go-plugin)│   Process    │
└──────────────┘                        └──────────────┘
```

**Benefits**:
- Crash isolation (plugin crashes don't kill runtime)
- Language agnostic (plugins can be written in any language)
- Security isolation (separate memory space)
- Hot reload support (kill/restart process)

### Plugin Lifecycle

1. **Discovery**: Scan plugin directory for executables
2. **Start**: Launch plugin process
3. **Handshake**: Verify protocol compatibility
4. **RPC Setup**: Establish RPC communication
5. **Initialize**: Call plugin.Init()
6. **Process**: Call plugin.Process()
7. **Shutdown**: Kill process gracefully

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

## Plugin Manager

**File**: `modules/plugin/manager.go` | **LOC**: ~9,427

Responsibilities:
- Plugin discovery and loading
- Process lifecycle management
- Hot reload coordination
- Health monitoring
- RPC client management

## Hot Reload

Plugins support zero-downtime hot reload:

1. Detect plugin file change (fsnotify)
2. Start new plugin process
3. Wait for successful initialization
4. Kill old plugin process
5. Swap RPC client

**Known Issue**: Race condition in parallel hot reload (see Technical Debt #241)

## Plugin Types

### Generator Plugins
Transform AST nodes into code:
```go
func (p *GeneratorPlugin) Process(ast *types.AST) (string, error)
```

### Validator Plugins
Validate configuration or generated code:
```go
func (p *ValidatorPlugin) Process(config *Config) ([]ValidationError, error)
```

### Event Plugins
React to EventBus events:
```go
func (p *EventPlugin) OnEvent(event Event) error
```

## Plugin Communication

### Input: Context Serialization
```go
// Runtime serializes context
data := serializeContext(ctx)

// Send to plugin via RPC
result, err := pluginClient.Process(data)
```

### Output: Code/Data
```go
// Plugin returns generated code or processed data
return []byte(generatedCode), nil
```

## Plugin Discovery

**Directory**: `./plugins/` (default)

**Naming Convention**: `gometa-plugin-{name}`

**Example**:
```
plugins/
├── gometa-plugin-swagger
├── gometa-plugin-graphql
└── gometa-plugin-protobuf
```

## Security Considerations

1. **Process Isolation**: Plugins cannot directly access runtime memory
2. **RPC Protocol**: Validated handshake ensures compatibility
3. **Timeout Protection**: RPC calls have configurable timeouts
4. **Resource Limits**: OS-level limits on plugin processes

## Known Issues

- **Race Condition**: Parallel plugin loading has race condition (Technical Debt #1)
- **Latency Tracking**: Plugin call latency not tracked (Technical Debt #12)

## Related Documents

- [Architecture Overview](./00-overview.md)
- [Plugin API Reference](../api/plugin-api.md)
- [Plugin Development Guide](../development/plugin-development.md)

---

*See [Section 2: Module Inventory - Plugin Module](../refactoring/REDESIGN_AUDIT.md#plugin-p1-active) for detailed analysis.*
