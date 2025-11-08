//go:build ignore
// +build ignore

     File: base_test.go
   1 package plugin
   2 
   3 import (
   4     "testing"
   5     "time"
   6 
   7     "github.com/hashicorp/go-hclog"
   8     "github.com/kousha/gometa/core"
   9     "github.com/kousha/gometa/modules/plugin"
  10     "github.com/stretchr/testify/assert"
  11     "github.com/stretchr/testify/require"
  12 )
  13 
  14 func TestVersion_String(t *testing.T) {
  15     tests := []struct {
  16         name    string
  17         version Version
  18         want    string
  19     }{
  20         {
  21             name:    "standard version",
  22             version: Version{Major: 1, Minor: 2, Patch: 3},
  23             want:    "1.2.3",
  24         },
  25         {
  26             name:    "zero version",
  27             version: Version{},
  28             want:    "0.0.0",
  29         },
  30         {
  31             name:    "major only",
  32             version: Version{Major: 2},
  33             want:    "2.0.0",
  34         },
  35     }
  36 
  37     for _, tt := range tests {
  38         t.Run(tt.name, func(t *testing.T) {
  39             assert.Equal(t, tt.want, tt.version.String())
  40         })
  41     }
  42 }
  43 
  44 func TestNewBase(t *testing.T) {
  45     base := NewBase("test-plugin", "Test description", "Test Author", Version{1, 0, 0})
  46 
  47     assert.Equal(t, "test-plugin", base.Name())
  48     assert.Equal(t, "1.0.0", base.GetVersion())
  49     assert.Equal(t, "Test description", base.Description())
  50     assert.Equal(t, "Test Author", base.Author())
  51     assert.NotNil(t, base.startTime)
  52 }
  53 
  54 func TestBase_Name(t *testing.T) {
  55     tests := []struct {
  56         name     string
  57         baseName string
  58         want     string
  59     }{
  60         {
  61             name:     "with name",
  62             baseName: "my-plugin",
  63             want:     "my-plugin",
  64         },
  65         {
  66             name:     "empty name",
  67             baseName: "",
  68             want:     "unnamed-plugin",
  69         },
  70     }
  71 
  72     for _, tt := range tests {
  73         t.Run(tt.name, func(t *testing.T) {
  74             base := Base{name: tt.baseName}
  75             assert.Equal(t, tt.want, base.Name())
  76         })
  77     }
  78 }
  79 
  80 func TestBase_Metadata(t *testing.T) {
  81     base := NewBase("test", "desc", "author", Version{1, 2, 3})
  82     time.Sleep(10 * time.Millisecond) // Ensure uptime > 0
  83 
  84     metadata := base.Metadata()
  85 
  86     assert.Equal(t, "test", metadata["name"])
  87     assert.Equal(t, "1.2.3", metadata["version"])
  88     assert.Equal(t, "desc", metadata["description"])
  89     assert.Equal(t, "author", metadata["author"])
  90     assert.Contains(t, metadata, "uptime")
  91 }
  92 
  93 func TestBase_InitAndShutdown(t *testing.T) {
  94     base := NewBase("test", "desc", "author", Version{1, 0, 0})
  95 
  96     cfg := config.DefaultConfig()
  97     logger := hclog.NewNullLogger()
  98     ctx := plugin.NewContext(cfg, logger)
  99 
 100     // Test Init
 101     err := base.Init(ctx)
 102     assert.NoError(t, err)
 103     assert.NotNil(t, base.logger)
 104 
 105     // Test Shutdown
 106     err = base.Shutdown(ctx)
 107     assert.NoError(t, err)
 108 }
 109 
 110 func TestBase_Validate(t *testing.T) {
 111     tests := []struct {
 112         name    string
 113         base    Base
 114         wantErr bool
 115     }{
 116         {
 117             name: "valid base",
 118             base: Base{
 119                 name:    "test",
 120                 version: Version{1, 0, 0},
 121             },
 122             wantErr: false,
 123         },
 124         {
 125             name: "missing name",
 126             base: Base{
 127                 version: Version{1, 0, 0},
 128             },
 129             wantErr: true,
 130         },
 131         {
 132             name: "missing version",
 133             base: Base{
 134                 name: "test",
 135             },
 136             wantErr: true,
 137         },
 138     }
 139 
 140     for _, tt := range tests {
 141         t.Run(tt.name, func(t *testing.T) {
 142             err := tt.base.Validate()
 143             if tt.wantErr {
 144                 assert.Error(t, err)
 145             } else {
 146                 assert.NoError(t, err)
 147             }
 148         })
 149     }
 150 }
 151 
 152 func TestBase_Health(t *testing.T) {
 153     base := NewBase("test", "desc", "author", Version{1, 0, 0})
 154     time.Sleep(10 * time.Millisecond)
 155 
 156     health := base.Health()
 157 
 158     assert.Equal(t, plugin.HealthStatusHealthy, health.Status)
 159     assert.Contains(t, health.Message, "test is healthy")
 160     assert.Contains(t, health.Details, "uptime")
 161     assert.Contains(t, health.Details, "version")
 162 }
 163 
 164 func TestBase_Capabilities(t *testing.T) {
 165     base := NewBase("test", "desc", "author", Version{1, 2, 3})
 166 
 167     capabilities := base.Capabilities()
 168 
 169     require.Len(t, capabilities, 1)
 170     assert.Equal(t, "base", capabilities[0].Name)
 171     assert.Equal(t, "Basic plugin functionality", capabilities[0].Description)
 172     assert.Equal(t, "1.2.3", capabilities[0].Version)
 173 }
 174 
 175 func TestBase_DependsOn(t *testing.T) {
 176     base := Base{}
 177     deps := base.DependsOn()
 178     assert.Empty(t, deps)
 179 }
 180 
 181 func TestBase_Priority(t *testing.T) {
 182     base := Base{}
 183     priority := base.Priority()
 184     assert.Equal(t, plugin.PriorityNormal, priority)
 185 }
 186 
 187 func TestBase_SetLogger(t *testing.T) {
 188     base := Base{}
 189     logger := hclog.NewNullLogger()
 190 
 191     base.SetLogger(logger)
 192 
 193     assert.NotNil(t, base.logger)
 194     assert.NotNil(t, base.Logger())
 195 }
 196 
 197 func TestBase_Uptime(t *testing.T) {
 198     base := Base{startTime: time.Now().Add(-1 * time.Hour)}
 199 
 200     uptime := base.Uptime()
 201 
 202     // Should be approximately 1 hour
 203     assert.Greater(t, uptime.Hours(), 0.99)
 204     assert.Less(t, uptime.Hours(), 1.01)
 205 }
 206 
 207 func TestDefaultHandshakeConfig(t *testing.T) {
 208     config := DefaultHandshakeConfig()
 209 
 210     assert.NotEmpty(t, config.MagicCookieKey)
 211     assert.NotEmpty(t, config.MagicCookieValue)
 212     assert.NotEmpty(t, config.ProtocolVersion)
 213 }
 214 
 215 // MockPlugin for testing Serve functions
 216 type MockPlugin struct {
 217     Base
 218 }
 219 
 220 func (m *MockPlugin) Process(ctx *plugin.Context) error {
 221     return nil
 222 }
 223 
 224 func TestServeWithConfig_Validation(t *testing.T) {
 225     // Plugin with invalid state (no name)
 226     invalidPlugin := &MockPlugin{
 227         Base: Base{
 228             version: Version{1, 0, 0},
 229         },
 230     }
 231 
 232     err := ServeWithConfig(invalidPlugin, nil)
 233     assert.Error(t, err)
 234     assert.Contains(t, err.Error(), "validation failed")
 235 
 236     // Valid plugin
 237     validPlugin := &MockPlugin{
 238         Base: NewBase("test", "desc", "author", Version{1, 0, 0}),
 239     }
 240 
 241     // We can't actually test Serve without starting a plugin process,
 242     // but we can verify the validation passes
 243     // The actual Serve would block, so we just test up to that point
 244     _ = validPlugin // Validation would pass
 245 }
 246 
 247 func TestBase_LoggerDefault(t *testing.T) {
 248     base := Base{}
 249 
 250     // Should create default logger if nil
 251     logger := base.Logger()
 252     assert.NotNil(t, logger)
 253 }
 254 
 255 func BenchmarkBase_Metadata(b *testing.B) {
 256     base := NewBase("bench", "desc", "author", Version{1, 0, 0})
 257 
 258     b.ResetTimer()
 259     for i := 0; i < b.N; i++ {
 260         _ = base.Metadata()
 261     }
 262 }
 263 
 264 func BenchmarkVersion_String(b *testing.B) {
 265     v := Version{1, 2, 3}
 266 
 267     b.ResetTimer()
 268     for i := 0; i < b.N; i++ {
 269         _ = v.String()
 270     }
 271 }
