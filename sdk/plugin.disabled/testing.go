//go:build ignore
// +build ignore

     File: testing.go
   1 package plugin
   2 
   3 import (
   4     "fmt"
   5     "reflect"
   6     "strings"
   7     "testing"
   8     "time"
   9 
  10     "github.com/hashicorp/go-hclog"
  11     "github.com/kousha/gometa/core"
  12     pluginmod "github.com/kousha/gometa/modules/plugin"
  13     "github.com/stretchr/testify/assert"
  14     "github.com/stretchr/testify/require"
  15 )
  16 
  17 // TestContext creates a test context for plugin testing
  18 type TestContext struct {
  19     *core.Context
  20     Events        []*Event
  21     Subscriptions map[string][]EventHandler
  22     t             *testing.T
  23 }
  24 
  25 // NewTestContext creates a new test context
  26 func NewTestContext() *TestContext {
  27     cfg := config.DefaultConfig()
  28     logger := hclog.NewNullLogger() // Silent logger for tests
  29     ctx := plugin.NewContext(cfg, logger)
  30 
  31     tc := &TestContext{
  32         Context:       ctx,
  33         Events:        []*Event{},
  34         Subscriptions: make(map[string][]EventHandler),
  35     }
  36 
  37     // Override event bus with test implementation
  38     tc.Context.EventBus = &TestEventBus{
  39         context: tc,
  40     }
  41 
  42     return tc
  43 }
  44 
  45 // NewTestContextWithLogger creates a test context with a custom logger
  46 func NewTestContextWithLogger(t *testing.T) *TestContext {
  47     cfg := config.DefaultConfig()
  48     logger := hclog.New(&hclog.LoggerOptions{
  49         Name:   "test",
  50         Level:  hclog.Debug,
  51         Output: hclog.DefaultOutput,
  52     })
  53     ctx := plugin.NewContext(cfg, logger)
  54 
  55     tc := &TestContext{
  56         Context:       ctx,
  57         Events:        []*Event{},
  58         Subscriptions: make(map[string][]EventHandler),
  59         t:             t,
  60     }
  61 
  62     // Override event bus with test implementation
  63     tc.Context.EventBus = &TestEventBus{
  64         context: tc,
  65     }
  66 
  67     return tc
  68 }
  69 
  70 // TestEventBus is a test implementation of the event bus
  71 type TestEventBus struct {
  72     context *TestContext
  73 }
  74 
  75 // Publish publishes an event to the test event bus
  76 func (b *TestEventBus) Publish(name string, data interface{}) error {
  77     event := NewEvent(name, "test", data)
  78     b.context.Events = append(b.context.Events, event)
  79 
  80     // Trigger subscriptions
  81     for pattern, handlers := range b.context.Subscriptions {
  82         if matchesPattern(pattern, name) {
  83             for _, handler := range handlers {
  84                 if err := handler(event); err != nil {
  85                     return err
  86                 }
  87             }
  88         }
  89     }
  90 
  91     return nil
  92 }
  93 
  94 // Subscribe subscribes to events
  95 func (b *TestEventBus) Subscribe(pattern string, handler func(interface{})) string {
  96     subscriptionID := fmt.Sprintf("sub_%d", time.Now().UnixNano())
  97     b.context.Subscriptions[pattern] = append(b.context.Subscriptions[pattern], func(data interface{}) error {
  98         handler(data)
  99         return nil
 100     })
 101     return subscriptionID
 102 }
 103 
 104 // Unsubscribe removes a subscription
 105 func (b *TestEventBus) Unsubscribe(subscriptionID string) error {
 106     // In test implementation, we don't track individual subscriptions
 107     // This is sufficient for testing
 108     return nil
 109 }
 110 
 111 // matchesPattern checks if an event name matches a pattern
 112 func matchesPattern(pattern, name string) bool {
 113     // Simple pattern matching for tests
 114     if pattern == "*" {
 115         return true
 116     }
 117     if strings.HasSuffix(pattern, "*") {
 118         prefix := pattern[:len(pattern)-1]
 119         return strings.HasPrefix(name, prefix)
 120     }
 121     return pattern == name
 122 }
 123 
 124 // SetTestData sets test data in the context
 125 func SetTestData(ctx *TestContext, data map[string]interface{}) {
 126     for key, value := range data {
 127         ctx.Set(key, value)
 128     }
 129 }
 130 
 131 // GetPublishedEvents returns all events published to a specific topic
 132 func GetPublishedEvents(ctx *TestContext, eventName string) []*Event {
 133     var events []*Event
 134     for _, event := range ctx.Events {
 135         if event.Name == eventName {
 136             events = append(events, event)
 137         }
 138     }
 139     return events
 140 }
 141 
 142 // ClearEvents clears all recorded events
 143 func ClearEvents(ctx *TestContext) {
 144     ctx.Events = []*Event{}
 145 }
 146 
 147 // AssertNoError asserts that an error is nil
 148 func AssertNoError(t *testing.T, err error) {
 149     t.Helper()
 150     assert.NoError(t, err)
 151 }
 152 
 153 // AssertError asserts that an error is not nil
 154 func AssertError(t *testing.T, err error) {
 155     t.Helper()
 156     assert.Error(t, err)
 157 }
 158 
 159 // AssertErrorContains asserts that an error contains a specific substring
 160 func AssertErrorContains(t *testing.T, err error, substring string) {
 161     t.Helper()
 162     assert.Error(t, err)
 163     assert.Contains(t, err.Error(), substring)
 164 }
 165 
 166 // AssertKeyExists asserts that a key exists in the context
 167 func AssertKeyExists(t *testing.T, ctx *TestContext, key string) {
 168     t.Helper()
 169     _, exists := ctx.Get(key)
 170     assert.True(t, exists, "Expected key %s to exist in context", key)
 171 }
 172 
 173 // AssertKeyNotExists asserts that a key does not exist in the context
 174 func AssertKeyNotExists(t *testing.T, ctx *TestContext, key string) {
 175     t.Helper()
 176     _, exists := ctx.Get(key)
 177     assert.False(t, exists, "Expected key %s to not exist in context", key)
 178 }
 179 
 180 // AssertKeyValue asserts that a key has a specific value
 181 func AssertKeyValue(t *testing.T, ctx *TestContext, key string, expected interface{}) {
 182     t.Helper()
 183     actual, exists := ctx.Get(key)
 184     assert.True(t, exists, "Expected key %s to exist", key)
 185     assert.Equal(t, expected, actual)
 186 }
 187 
 188 // AssertEventPublished asserts that an event was published
 189 func AssertEventPublished(t *testing.T, ctx *TestContext, eventName string) {
 190     t.Helper()
 191     events := GetPublishedEvents(ctx, eventName)
 192     assert.Greater(t, len(events), 0, "Expected event %s to be published", eventName)
 193 }
 194 
 195 // AssertEventNotPublished asserts that an event was not published
 196 func AssertEventNotPublished(t *testing.T, ctx *TestContext, eventName string) {
 197     t.Helper()
 198     events := GetPublishedEvents(ctx, eventName)
 199     assert.Equal(t, 0, len(events), "Expected event %s to not be published", eventName)
 200 }
 201 
 202 // AssertEventCount asserts the number of times an event was published
 203 func AssertEventCount(t *testing.T, ctx *TestContext, eventName string, count int) {
 204     t.Helper()
 205     events := GetPublishedEvents(ctx, eventName)
 206     assert.Equal(t, count, len(events), "Expected %d %s events, got %d", count, eventName, len(events))
 207 }
 208 
 209 // MockPlugin provides a mock plugin implementation for testing
 210 type MockPlugin struct {
 211     Base
 212     ProcessFunc  func(*core.Context) error
 213     InitFunc     func(*core.Context) error
 214     ShutdownFunc func(*core.Context) error
 215 }
 216 
 217 // NewMockPlugin creates a new mock plugin
 218 func NewMockPlugin(name string) *MockPlugin {
 219     return &MockPlugin{
 220         Base: NewBase(name, "Mock plugin for testing", "test", Version{1, 0, 0}),
 221     }
 222 }
 223 
 224 // Process calls the mock process function
 225 func (m *MockPlugin) Process(ctx *core.Context) error {
 226     if m.ProcessFunc != nil {
 227         return m.ProcessFunc(ctx)
 228     }
 229     return nil
 230 }
 231 
 232 // Init calls the mock init function
 233 func (m *MockPlugin) Init(ctx *core.Context) error {
 234     if m.InitFunc != nil {
 235         return m.InitFunc(ctx)
 236     }
 237     return m.Base.Init(ctx)
 238 }
 239 
 240 // Shutdown calls the mock shutdown function
 241 func (m *MockPlugin) Shutdown(ctx *core.Context) error {
 242     if m.ShutdownFunc != nil {
 243         return m.ShutdownFunc(ctx)
 244     }
 245     return m.Base.Shutdown(ctx)
 246 }
 247 
 248 // TestPlugin runs a full plugin test
 249 func TestPlugin(t *testing.T, p pluginmod.Plugin, setup func(*TestContext)) {
 250     ctx := NewTestContextWithLogger(t)
 251 
 252     // Run setup if provided
 253     if setup != nil {
 254         setup(ctx)
 255     }
 256 
 257     // Initialize plugin
 258     require.NoError(t, p.Init(ctx.Context))
 259 
 260     // Process
 261     require.NoError(t, p.Process(ctx.Context))
 262 
 263     // Shutdown
 264     require.NoError(t, p.Shutdown(ctx.Context))
 265 }
 266 
 267 // TestPluginWithData runs a plugin test with input data
 268 func TestPluginWithData(t *testing.T, p pluginmod.Plugin, inputData map[string]interface{}, validate func(*TestContext)) {
 269     ctx := NewTestContextWithLogger(t)
 270 
 271     // Set input data
 272     SetTestData(ctx, inputData)
 273 
 274     // Initialize plugin
 275     require.NoError(t, p.Init(ctx.Context))
 276 
 277     // Process
 278     require.NoError(t, p.Process(ctx.Context))
 279 
 280     // Run validation
 281     if validate != nil {
 282         validate(ctx)
 283     }
 284 
 285     // Shutdown
 286     require.NoError(t, p.Shutdown(ctx.Context))
 287 }
 288 
 289 // BenchmarkPlugin benchmarks a plugin
 290 func BenchmarkPlugin(b *testing.B, p pluginmod.Plugin, setup func(*TestContext)) {
 291     ctx := NewTestContext()
 292 
 293     // Run setup if provided
 294     if setup != nil {
 295         setup(ctx)
 296     }
 297 
 298     // Initialize plugin once
 299     if err := p.Init(ctx.Context); err != nil {
 300         b.Fatal(err)
 301     }
 302 
 303     b.ResetTimer()
 304 
 305     // Run benchmark
 306     for i := 0; i < b.N; i++ {
 307         if err := p.Process(ctx.Context); err != nil {
 308             b.Fatal(err)
 309         }
 310     }
 311 
 312     // Shutdown
 313     if err := p.Shutdown(ctx.Context); err != nil {
 314         b.Fatal(err)
 315     }
 316 }
 317 
 318 // DataGenerator generates test data
 319 type DataGenerator struct {
 320     seed int64
 321 }
 322 
 323 // NewDataGenerator creates a new data generator
 324 func NewDataGenerator(seed int64) *DataGenerator {
 325     return &DataGenerator{seed: seed}
 326 }
 327 
 328 // String generates a test string
 329 func (g *DataGenerator) String(prefix string, length int) string {
 330     if length <= len(prefix) {
 331         return prefix
 332     }
 333     padding := strings.Repeat("x", length-len(prefix))
 334     return prefix + padding
 335 }
 336 
 337 // Strings generates multiple test strings
 338 func (g *DataGenerator) Strings(prefix string, count int) []string {
 339     result := make([]string, count)
 340     for i := 0; i < count; i++ {
 341         result[i] = fmt.Sprintf("%s_%d", prefix, i)
 342     }
 343     return result
 344 }
 345 
 346 // Map generates a test map
 347 func (g *DataGenerator) Map(size int) map[string]interface{} {
 348     result := make(map[string]interface{})
 349     for i := 0; i < size; i++ {
 350         key := fmt.Sprintf("key_%d", i)
 351         value := fmt.Sprintf("value_%d", i)
 352         result[key] = value
 353     }
 354     return result
 355 }
 356 
 357 // Struct generates a test struct
 358 func (g *DataGenerator) Struct() interface{} {
 359     return struct {
 360         ID        int
 361         Name      string
 362         Timestamp time.Time
 363         Tags      []string
 364         Metadata  map[string]interface{}
 365     }{
 366         ID:        1,
 367         Name:      "test",
 368         Timestamp: time.Now(),
 369         Tags:      []string{"tag1", "tag2"},
 370         Metadata:  g.Map(3),
 371     }
 372 }
 373 
 374 // CompareResults compares two values for equality
 375 func CompareResults(t *testing.T, expected, actual interface{}) {
 376     t.Helper()
 377     if !reflect.DeepEqual(expected, actual) {
 378         t.Errorf("Results do not match
Expected: %+v
Actual: %+v", expected, actual)
 379     }
 380 }
 381 
 382 // RunTableTests runs table-driven tests
 383 func RunTableTests(t *testing.T, tests []struct {
 384     Name      string
 385     Plugin    pluginmod.Plugin
 386     Input     map[string]interface{}
 387     Expected  map[string]interface{}
 388     ShouldErr bool
 389 }) {
 390     for _, tt := range tests {
 391         t.Run(tt.Name, func(t *testing.T) {
 392             ctx := NewTestContextWithLogger(t)
 393             SetTestData(ctx, tt.Input)
 394 
 395             err := tt.Plugin.Process(ctx.Context)
 396 
 397             if tt.ShouldErr {
 398                 assert.Error(t, err)
 399             } else {
 400                 assert.NoError(t, err)
 401 
 402                 // Verify expected output
 403                 for key, expectedValue := range tt.Expected {
 404                     actualValue, exists := ctx.Get(key)
 405                     assert.True(t, exists, "Expected key %s to exist", key)
 406                     assert.Equal(t, expectedValue, actualValue)
 407                 }
 408             }
 409         })
 410     }
 411 }
 412 
 413 // PluginTestSuite provides a comprehensive test suite for plugins
 414 type PluginTestSuite struct {
 415     t      *testing.T
 416     plugin pluginmod.Plugin
 417     ctx    *TestContext
 418 }
 419 
 420 // NewPluginTestSuite creates a new plugin test suite
 421 func NewPluginTestSuite(t *testing.T, p pluginmod.Plugin) *PluginTestSuite {
 422     return &PluginTestSuite{
 423         t:      t,
 424         plugin: p,
 425         ctx:    NewTestContextWithLogger(t),
 426     }
 427 }
 428 
 429 // TestLifecycle tests the plugin lifecycle
 430 func (s *PluginTestSuite) TestLifecycle() {
 431     s.t.Run("Lifecycle", func(t *testing.T) {
 432         // Init
 433         require.NoError(t, s.plugin.Init(s.ctx.Context))
 434 
 435         // Process
 436         require.NoError(t, s.plugin.Process(s.ctx.Context))
 437 
 438         // Shutdown
 439         require.NoError(t, s.plugin.Shutdown(s.ctx.Context))
 440     })
 441 }
 442 
 443 // TestConfiguration tests plugin configuration handling
 444 func (s *PluginTestSuite) TestConfiguration(config interface{}) {
 445     s.t.Run("Configuration", func(t *testing.T) {
 446         s.ctx.Set("plugin.config", config)
 447 
 448         require.NoError(t, s.plugin.Init(s.ctx.Context))
 449 
 450         // Verify configuration was loaded
 451         // Plugin-specific verification would go here
 452     })
 453 }
 454 
 455 // TestErrorHandling tests error scenarios
 456 func (s *PluginTestSuite) TestErrorHandling(errorCases []map[string]interface{}) {
 457     for i, errorCase := range errorCases {
 458         s.t.Run(fmt.Sprintf("ErrorCase_%d", i), func(t *testing.T) {
 459             SetTestData(s.ctx, errorCase)
 460 
 461             err := s.plugin.Process(s.ctx.Context)
 462             assert.Error(t, err)
 463         })
 464     }
 465 }
 466 
 467 // Run runs the complete test suite
 468 func (s *PluginTestSuite) Run() {
 469     s.TestLifecycle()
 470 }
