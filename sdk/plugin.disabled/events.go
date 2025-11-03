//go:build ignore
// +build ignore

     File: events.go
   1 package plugin
   2 
   3 import (
   4     "github.com/kousha/gometa/core"
   5     "fmt"
   6     "time"
   7 
   8     pluginmod "github.com/kousha/gometa/modules/plugin"
   9 )
  10 
  11 // EventHandler is a function that handles events
  12 type EventHandler func(data interface{}) error
  13 
  14 // StandardEvents defines common event names used by plugins
  15 var StandardEvents = struct {
  16     // Lifecycle events
  17     PluginStarted   string
  18     PluginReady     string
  19     PluginCompleted string
  20     PluginFailed    string
  21     PluginStopping  string
  22 
  23     // Data events
  24     DataReceived  string
  25     DataProcessed string
  26     DataStored    string
  27     DataError     string
  28 
  29     // System events
  30     ConfigChanged   string
  31     HealthCheck     string
  32     MetricsCollect  string
  33     ShutdownRequest string
  34 }{
  35     PluginStarted:   "plugin.started",
  36     PluginReady:     "plugin.ready",
  37     PluginCompleted: "plugin.completed",
  38     PluginFailed:    "plugin.failed",
  39     PluginStopping:  "plugin.stopping",
  40 
  41     DataReceived:  "data.received",
  42     DataProcessed: "data.processed",
  43     DataStored:    "data.stored",
  44     DataError:     "data.error",
  45 
  46     ConfigChanged:   "config.changed",
  47     HealthCheck:     "health.check",
  48     MetricsCollect:  "metrics.collect",
  49     ShutdownRequest: "shutdown.request",
  50 }
  51 
  52 // Event represents a plugin event with metadata
  53 type Event struct {
  54     Name      string                 `json:"name"`
  55     Source    string                 `json:"source"`
  56     Timestamp time.Time              `json:"timestamp"`
  57     Data      interface{}            `json:"data"`
  58     Metadata  map[string]interface{} `json:"metadata,omitempty"`
  59 }
  60 
  61 // NewEvent creates a new event
  62 func NewEvent(name string, source string, data interface{}) *Event {
  63     return &Event{
  64         Name:      name,
  65         Source:    source,
  66         Timestamp: time.Now(),
  67         Data:      data,
  68         Metadata:  make(map[string]interface{}),
  69     }
  70 }
  71 
  72 // WithMetadata adds metadata to the event
  73 func (e *Event) WithMetadata(key string, value interface{}) *Event {
  74     e.Metadata[key] = value
  75     return e
  76 }
  77 
  78 // PublishEvent publishes an event to the context's event bus
  79 func PublishEvent(ctx *core.Context, name string, data interface{}) error {
  80     if ctx.EventBus == nil {
  81         return fmt.Errorf("event bus not available in context")
  82     }
  83     return ctx.EventBus.Publish(name, data)
  84 }
  85 
  86 // PublishTypedEvent publishes a typed Event to the context's event bus
  87 func PublishTypedEvent(ctx *core.Context, event *Event) error {
  88     return PublishEvent(ctx, event.Name, event)
  89 }
  90 
  91 // Subscribe subscribes to events matching the given pattern
  92 func Subscribe(ctx *core.Context, pattern string, handler EventHandler) (string, error) {
  93     if ctx.EventBus == nil {
  94         return "", fmt.Errorf("event bus not available in context")
  95     }
  96 
  97     subscriptionID := ctx.EventBus.Subscribe(pattern, func(data interface{}) {
  98         if err := handler(data); err != nil {
  99             ctx.Logger.Error("Event handler error",
 100                 "pattern", pattern,
 101                 "error", err,
 102             )
 103         }
 104     })
 105 
 106     return subscriptionID, nil
 107 }
 108 
 109 // SubscribeOnce subscribes to an event and automatically unsubscribes after first occurrence
 110 func SubscribeOnce(ctx *core.Context, pattern string, handler EventHandler) (string, error) {
 111     var subscriptionID string
 112     subscriptionID, err := Subscribe(ctx, pattern, func(data interface{}) error {
 113         // Unsubscribe immediately
 114         if subscriptionID != "" {
 115             Unsubscribe(ctx, subscriptionID)
 116         }
 117         return handler(data)
 118     })
 119     return subscriptionID, err
 120 }
 121 
 122 // Unsubscribe removes an event subscription
 123 func Unsubscribe(ctx *core.Context, subscriptionID string) error {
 124     if ctx.EventBus == nil {
 125         return fmt.Errorf("event bus not available in context")
 126     }
 127     return ctx.EventBus.Unsubscribe(subscriptionID)
 128 }
 129 
 130 // EmitStarted emits a plugin started event
 131 func EmitStarted(ctx *core.Context, pluginName string) error {
 132     event := NewEvent(
 133         StandardEvents.PluginStarted,
 134         pluginName,
 135         map[string]interface{}{
 136             "plugin":    pluginName,
 137             "timestamp": time.Now(),
 138             "status":    "started",
 139         },
 140     )
 141     return PublishTypedEvent(ctx, event)
 142 }
 143 
 144 // EmitReady emits a plugin ready event
 145 func EmitReady(ctx *core.Context, pluginName string) error {
 146     event := NewEvent(
 147         StandardEvents.PluginReady,
 148         pluginName,
 149         map[string]interface{}{
 150             "plugin":    pluginName,
 151             "timestamp": time.Now(),
 152             "status":    "ready",
 153         },
 154     )
 155     return PublishTypedEvent(ctx, event)
 156 }
 157 
 158 // EmitCompleted emits a plugin completed event with results
 159 func EmitCompleted(ctx *core.Context, pluginName string, result interface{}) error {
 160     event := NewEvent(
 161         StandardEvents.PluginCompleted,
 162         pluginName,
 163         map[string]interface{}{
 164             "plugin":    pluginName,
 165             "timestamp": time.Now(),
 166             "status":    "completed",
 167             "result":    result,
 168         },
 169     )
 170     return PublishTypedEvent(ctx, event)
 171 }
 172 
 173 // EmitError emits a plugin error event
 174 func EmitError(ctx *core.Context, pluginName string, err error) error {
 175     event := NewEvent(
 176         StandardEvents.PluginFailed,
 177         pluginName,
 178         map[string]interface{}{
 179             "plugin":    pluginName,
 180             "timestamp": time.Now(),
 181             "status":    "failed",
 182             "error":     err.Error(),
 183         },
 184     )
 185     return PublishTypedEvent(ctx, event)
 186 }
 187 
 188 // EmitDataReceived emits a data received event
 189 func EmitDataReceived(ctx *core.Context, source string, data interface{}) error {
 190     event := NewEvent(
 191         StandardEvents.DataReceived,
 192         source,
 193         data,
 194     ).WithMetadata("size", getDataSize(data))
 195     return PublishTypedEvent(ctx, event)
 196 }
 197 
 198 // EmitDataProcessed emits a data processed event
 199 func EmitDataProcessed(ctx *core.Context, source string, data interface{}) error {
 200     event := NewEvent(
 201         StandardEvents.DataProcessed,
 202         source,
 203         data,
 204     ).WithMetadata("processed_at", time.Now())
 205     return PublishTypedEvent(ctx, event)
 206 }
 207 
 208 // EventFilter allows filtering events based on criteria
 209 type EventFilter struct {
 210     Names   []string
 211     Sources []string
 212     After   time.Time
 213     Before  time.Time
 214 }
 215 
 216 // Matches checks if an event matches the filter criteria
 217 func (f *EventFilter) Matches(event *Event) bool {
 218     // Check name filter
 219     if len(f.Names) > 0 {
 220         nameMatch := false
 221         for _, name := range f.Names {
 222             if event.Name == name {
 223                 nameMatch = true
 224                 break
 225             }
 226         }
 227         if !nameMatch {
 228             return false
 229         }
 230     }
 231 
 232     // Check source filter
 233     if len(f.Sources) > 0 {
 234         sourceMatch := false
 235         for _, source := range f.Sources {
 236             if event.Source == source {
 237                 sourceMatch = true
 238                 break
 239             }
 240         }
 241         if !sourceMatch {
 242             return false
 243         }
 244     }
 245 
 246     // Check time filters
 247     if !f.After.IsZero() && event.Timestamp.Before(f.After) {
 248         return false
 249     }
 250     if !f.Before.IsZero() && event.Timestamp.After(f.Before) {
 251         return false
 252     }
 253 
 254     return true
 255 }
 256 
 257 // SubscribeFiltered subscribes to events with filtering
 258 func SubscribeFiltered(ctx *core.Context, pattern string, filter *EventFilter, handler EventHandler) (string, error) {
 259     return Subscribe(ctx, pattern, func(data interface{}) error {
 260         // Try to cast to Event
 261         if event, ok := data.(*Event); ok {
 262             if filter.Matches(event) {
 263                 return handler(data)
 264             }
 265             return nil
 266         }
 267         // If not an Event type, pass through
 268         return handler(data)
 269     })
 270 }
 271 
 272 // EventCollector collects events for later processing
 273 type EventCollector struct {
 274     events   []*Event
 275     maxSize  int
 276     overflow bool
 277 }
 278 
 279 // NewEventCollector creates a new event collector
 280 func NewEventCollector(maxSize int) *EventCollector {
 281     return &EventCollector{
 282         events:  make([]*Event, 0, maxSize),
 283         maxSize: maxSize,
 284     }
 285 }
 286 
 287 // Collect adds an event to the collector
 288 func (c *EventCollector) Collect(event *Event) {
 289     if len(c.events) < c.maxSize {
 290         c.events = append(c.events, event)
 291     } else {
 292         c.overflow = true
 293     }
 294 }
 295 
 296 // Events returns collected events
 297 func (c *EventCollector) Events() []*Event {
 298     return c.events
 299 }
 300 
 301 // Clear removes all collected events
 302 func (c *EventCollector) Clear() {
 303     c.events = c.events[:0]
 304     c.overflow = false
 305 }
 306 
 307 // HasOverflow returns true if events were dropped due to size limit
 308 func (c *EventCollector) HasOverflow() bool {
 309     return c.overflow
 310 }
 311 
 312 // CreateCollectorHandler creates an event handler that collects events
 313 func CreateCollectorHandler(collector *EventCollector) EventHandler {
 314     return func(data interface{}) error {
 315         if event, ok := data.(*Event); ok {
 316             collector.Collect(event)
 317         } else {
 318             // Wrap non-Event data
 319             collector.Collect(NewEvent("collected", "unknown", data))
 320         }
 321         return nil
 322     }
 323 }
 324 
 325 // WaitForEvent waits for a specific event with timeout
 326 func WaitForEvent(ctx *core.Context, eventName string, timeout time.Duration) (interface{}, error) {
 327     resultChan := make(chan interface{}, 1)
 328     errChan := make(chan error, 1)
 329 
 330     subscriptionID, err := SubscribeOnce(ctx, eventName, func(data interface{}) error {
 331         resultChan <- data
 332         return nil
 333     })
 334     if err != nil {
 335         return nil, err
 336     }
 337 
 338     // Ensure cleanup
 339     defer Unsubscribe(ctx, subscriptionID)
 340 
 341     select {
 342     case result := <-resultChan:
 343         return result, nil
 344     case <-time.After(timeout):
 345         return nil, fmt.Errorf("timeout waiting for event %s", eventName)
 346     case err := <-errChan:
 347         return nil, err
 348     }
 349 }
 350 
 351 // getDataSize attempts to determine the size of data
 352 func getDataSize(data interface{}) int {
 353     switch v := data.(type) {
 354     case string:
 355         return len(v)
 356     case []byte:
 357         return len(v)
 358     case []interface{}:
 359         return len(v)
 360     case map[string]interface{}:
 361         return len(v)
 362     default:
 363         return -1 // Unknown size
 364     }
 365 }
