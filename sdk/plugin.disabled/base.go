//go:build ignore
// +build ignore

     File: base.go
   1 package plugin
   2 
   3 import (
   4     "github.com/kousha/gometa/core"
   5     "fmt"
   6     "time"
   7 
   8     "github.com/hashicorp/go-hclog"
   9     pluginmod "github.com/kousha/gometa/modules/plugin"
  10 )
  11 
  12 // Base provides a base implementation for plugins with common functionality.
  13 // Embed this struct in your plugin to get default implementations of
  14 // standard plugin interface methods.
  15 type Base struct {
  16     name        string
  17     version     Version
  18     description string
  19     author      string
  20     logger      hclog.Logger
  21     startTime   time.Time
  22 }
  23 
  24 // Version represents semantic versioning for plugins
  25 type Version struct {
  26     Major int
  27     Minor int
  28     Patch int
  29 }
  30 
  31 // String returns the version as a semantic version string
  32 func (v Version) String() string {
  33     return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
  34 }
  35 
  36 // NewBase creates a new base plugin with the given configuration
  37 func NewBase(name, description, author string, version Version) Base {
  38     return Base{
  39         name:        name,
  40         version:     version,
  41         description: description,
  42         author:      author,
  43         startTime:   time.Now(),
  44     }
  45 }
  46 
  47 // Name returns the plugin name
  48 func (b *Base) Name() string {
  49     if b.name == "" {
  50         return "unnamed-plugin"
  51     }
  52     return b.name
  53 }
  54 
  55 // Version returns the plugin version as a string
  56 func (b *Base) GetVersion() string {
  57     return b.version.String()
  58 }
  59 
  60 // Description returns the plugin description
  61 func (b *Base) Description() string {
  62     return b.description
  63 }
  64 
  65 // Author returns the plugin author
  66 func (b *Base) Author() string {
  67     return b.author
  68 }
  69 
  70 // Metadata returns plugin metadata as a map
  71 func (b *Base) Metadata() map[string]interface{} {
  72     return map[string]interface{}{
  73         "name":        b.Name(),
  74         "version":     b.GetVersion(),
  75         "description": b.description,
  76         "author":      b.author,
  77         "uptime":      time.Since(b.startTime).String(),
  78     }
  79 }
  80 
  81 // Init provides a default initialization that logs startup
  82 func (b *Base) Init(ctx *core.Context) error {
  83     b.logger = ctx.Logger.Named(b.Name())
  84     b.logger.Info("Plugin initializing",
  85         "version", b.GetVersion(),
  86         "author", b.author,
  87     )
  88     return nil
  89 }
  90 
  91 // Shutdown provides a default shutdown that logs completion
  92 func (b *Base) Shutdown(ctx *core.Context) error {
  93     runtime := time.Since(b.startTime)
  94     b.logger.Info("Plugin shutting down",
  95         "runtime", runtime.String(),
  96         "version", b.GetVersion(),
  97     )
  98     return nil
  99 }
 100 
 101 // SetLogger sets a custom logger for the plugin
 102 func (b *Base) SetLogger(logger hclog.Logger) {
 103     b.logger = logger.Named(b.Name())
 104 }
 105 
 106 // Logger returns the plugin's logger
 107 func (b *Base) Logger() hclog.Logger {
 108     if b.logger == nil {
 109         b.logger = hclog.Default().Named(b.Name())
 110     }
 111     return b.logger
 112 }
 113 
 114 // Uptime returns how long the plugin has been running
 115 func (b *Base) Uptime() time.Duration {
 116     return time.Since(b.startTime)
 117 }
 118 
 119 // Validate provides a default validation that checks basic plugin properties
 120 func (b *Base) Validate() error {
 121     if b.name == "" {
 122         return fmt.Errorf("plugin name is required")
 123     }
 124     if b.version == (Version{}) {
 125         return fmt.Errorf("plugin version is required")
 126     }
 127     return nil
 128 }
 129 
 130 // Health returns the health status of the plugin
 131 func (b *Base) Health() pluginmod.HealthStatus {
 132     return pluginmod.HealthStatus{
 133         Status:  pluginmod.HealthStatusHealthy,
 134         Message: fmt.Sprintf("%s is healthy", b.Name()),
 135         Details: map[string]interface{}{
 136             "uptime":  b.Uptime().String(),
 137             "version": b.GetVersion(),
 138         },
 139     }
 140 }
 141 
 142 // Capabilities returns the default capabilities of the plugin
 143 func (b *Base) Capabilities() []pluginmod.Capability {
 144     return []pluginmod.Capability{
 145         {
 146             Name:        "base",
 147             Description: "Basic plugin functionality",
 148             Version:     b.GetVersion(),
 149         },
 150     }
 151 }
 152 
 153 // DependsOn returns an empty list by default (no dependencies)
 154 func (b *Base) DependsOn() []string {
 155     return []string{}
 156 }
 157 
 158 // Priority returns normal priority by default
 159 func (b *Base) Priority() pluginmod.Priority {
 160     return pluginmod.PriorityNormal
 161 }
 162 
 163 // Serve starts the plugin server using hashicorp/go-plugin
 164 func Serve(p pluginmod.Plugin) {
 165     plugin.ServePlugin(p)
 166 }
 167 
 168 // MustServe starts the plugin server and panics on error
 169 func MustServe(p pluginmod.Plugin) {
 170     if err := ServeWithConfig(p, nil); err != nil {
 171         panic(fmt.Sprintf("failed to serve plugin: %v", err))
 172     }
 173 }
 174 
 175 // ServeWithConfig starts the plugin server with custom configuration
 176 func ServeWithConfig(p pluginmod.Plugin, config *pluginmod.ServeConfig) error {
 177     // Validate the plugin before serving
 178     if validator, ok := p.(interface{ Validate() error }); ok {
 179         if err := validator.Validate(); err != nil {
 180             return fmt.Errorf("plugin validation failed: %w", err)
 181         }
 182     }
 183 
 184     // Use default config if not provided
 185     if config == nil {
 186         config = &pluginmod.ServeConfig{
 187             HandshakeConfig: plugin.DefaultHandshakeConfig(),
 188             VersionedPlugins: map[int]pluginmod.PluginSet{
 189                 1: {
 190                     "plugin": p,
 191                 },
 192             },
 193         }
 194     }
 195 
 196     plugin.ServeWithConfig(config)
 197     return nil
 198 }
 199 
 200 // DefaultHandshakeConfig returns the default handshake configuration
 201 func DefaultHandshakeConfig() plugin.HandshakeConfig {
 202     return plugin.DefaultHandshakeConfig()
 203 }
