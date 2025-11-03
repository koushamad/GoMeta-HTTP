//go:build ignore
// +build ignore

     File: doc.go
   1 // Package plugin provides a comprehensive SDK for developing GoMeta plugins.
   2 // The SDK simplifies plugin development by offering base implementations,
   3 // helper functions, and utilities for common plugin operations.
   4 //
   5 // Overview
   6 //
   7 // The GoMeta Plugin SDK provides:
   8 //   - Base plugin implementation with common functionality
   9 //   - Context helpers for safe data access
  10 //   - Event system utilities for pub/sub operations
  11 //   - Configuration management helpers
  12 //   - Structured logging utilities
  13 //   - Testing framework for plugin validation
  14 //
  15 // Quick Start
  16 //
  17 // To create a new plugin using the SDK:
  18 //
  19 //  package main
  20 //
  21 //  import (
  22 //      "github.com/kousha/gometa/sdk/plugin"
  23 //      pluginmod "github.com/kousha/gometa/modules/plugin"
  24 //  )
  25 //
  26 //  type MyPlugin struct {
  27 //      plugin.Base
  28 //  }
  29 //
  30 //  func (p *MyPlugin) Process(ctx *core.Context) error {
  31 //      // Access context data safely
  32 //      data := plugin.GetString(ctx, "input.data", "default")
  33 //
  34 //      // Process the data
  35 //      result := processData(data)
  36 //
  37 //      // Store results
  38 //      plugin.SetValue(ctx, "output.result", result)
  39 //
  40 //      // Publish events
  41 //      plugin.PublishEvent(ctx, "myplugin.complete", result)
  42 //
  43 //      return nil
  44 //  }
  45 //
  46 //  func main() {
  47 //      plugin.Serve(&MyPlugin{})
  48 //  }
  49 //
  50 // Base Plugin Implementation
  51 //
  52 // The Base struct provides default implementations for common plugin interface
  53 // methods. Embed it in your plugin to get standard functionality:
  54 //
  55 //  type MyPlugin struct {
  56 //      plugin.Base
  57 //      // Your custom fields
  58 //  }
  59 //
  60 // Context Helpers
  61 //
  62 // The SDK provides type-safe helpers for working with plugin context:
  63 //
  64 //  // Get values with type safety and defaults
  65 //  str := plugin.GetString(ctx, "key", "default")
  66 //  num := plugin.GetInt(ctx, "key", 0)
  67 //  data := plugin.GetData(ctx, "key", nil)
  68 //
  69 //  // Set values
  70 //  plugin.SetValue(ctx, "key", value)
  71 //
  72 //  // Check existence
  73 //  if plugin.HasKey(ctx, "key") {
  74 //      // Key exists
  75 //  }
  76 //
  77 // Event System
  78 //
  79 // Simplified event publishing and subscription:
  80 //
  81 //  // Subscribe to events
  82 //  plugin.Subscribe(ctx, "event.name", func(data interface{}) error {
  83 //      // Handle event
  84 //      return nil
  85 //  })
  86 //
  87 //  // Publish events
  88 //  plugin.PublishEvent(ctx, "event.name", eventData)
  89 //
  90 //  // Emit standard plugin lifecycle events
  91 //  plugin.EmitStarted(ctx, pluginName)
  92 //  plugin.EmitCompleted(ctx, pluginName, result)
  93 //  plugin.EmitError(ctx, pluginName, err)
  94 //
  95 // Configuration Management
  96 //
  97 // Handle plugin configuration with validation:
  98 //
  99 //  type Config struct {
 100 //      Host string `json:"host" validate:"required"`
 101 //      Port int    `json:"port" validate:"min=1,max=65535"`
 102 //  }
 103 //
 104 //  config := &Config{}
 105 //  if err := plugin.LoadConfig(ctx, config); err != nil {
 106 //      return err
 107 //  }
 108 //
 109 // Logging
 110 //
 111 // Structured logging with levels and fields:
 112 //
 113 //  log := plugin.NewLogger(ctx)
 114 //  log.Info("Processing started", "item_count", 10)
 115 //  log.Debug("Debug info", "details", debugData)
 116 //  log.Error("Process failed", "error", err)
 117 //
 118 //  // With performance tracking
 119 //  defer plugin.TrackTime(log, "operation_name")()
 120 //
 121 // Testing Utilities
 122 //
 123 // The SDK includes comprehensive testing support:
 124 //
 125 //  func TestMyPlugin(t *testing.T) {
 126 //      // Create test context
 127 //      ctx := plugin.NewTestContext()
 128 //
 129 //      // Set test data
 130 //      plugin.SetTestData(ctx, map[string]interface{}{
 131 //          "input": "test data",
 132 //      })
 133 //
 134 //      // Create and test plugin
 135 //      p := &MyPlugin{}
 136 //      err := p.Process(ctx)
 137 //
 138 //      // Verify results
 139 //      plugin.AssertNoError(t, err)
 140 //      plugin.AssertKeyExists(t, ctx, "output")
 141 //      plugin.AssertEventPublished(t, ctx, "myplugin.complete")
 142 //  }
 143 //
 144 // Versioning
 145 //
 146 // The SDK supports semantic versioning for plugins:
 147 //
 148 //  func (p *MyPlugin) Version() string {
 149 //      return plugin.Version{
 150 //          Major: 1,
 151 //          Minor: 2,
 152 //          Patch: 3,
 153 //      }.String()
 154 //  }
 155 //
 156 // Error Handling
 157 //
 158 // Consistent error handling with context:
 159 //
 160 //  if err := operation(); err != nil {
 161 //      return plugin.WrapError(err, "operation failed", map[string]interface{}{
 162 //          "input": input,
 163 //          "config": config,
 164 //      })
 165 //  }
 166 //
 167 // Best Practices
 168 //
 169 // 1. Always embed plugin.Base for standard functionality
 170 // 2. Use context helpers for type-safe data access
 171 // 3. Emit lifecycle events for monitoring
 172 // 4. Validate configuration on startup
 173 // 5. Use structured logging for debugging
 174 // 6. Write comprehensive tests using the testing utilities
 175 // 7. Handle errors with context using WrapError
 176 // 8. Document your plugin's input/output contract
 177 //
 178 // For more examples, see the examples/ directory in the SDK.
 179 package plugin
