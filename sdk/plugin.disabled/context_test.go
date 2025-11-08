//go:build ignore
// +build ignore

     File: context_test.go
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
  14 func createTestContext() *plugin.Context {
  15     cfg := config.DefaultConfig()
  16     logger := hclog.NewNullLogger()
  17     return plugin.NewContext(cfg, logger)
  18 }
  19 
  20 func TestGetString(t *testing.T) {
  21     ctx := createTestContext()
  22 
  23     // Test with existing value
  24     ctx.Set("test.string", "hello")
  25     result := GetString(ctx, "test.string", "default")
  26     assert.Equal(t, "hello", result)
  27 
  28     // Test with missing value
  29     result = GetString(ctx, "missing", "default")
  30     assert.Equal(t, "default", result)
  31 
  32     // Test with wrong type
  33     ctx.Set("test.int", 42)
  34     result = GetString(ctx, "test.int", "default")
  35     assert.Equal(t, "default", result)
  36 }
  37 
  38 func TestGetInt(t *testing.T) {
  39     ctx := createTestContext()
  40 
  41     // Test with int
  42     ctx.Set("test.int", 42)
  43     result := GetInt(ctx, "test.int", 0)
  44     assert.Equal(t, 42, result)
  45 
  46     // Test with int32
  47     ctx.Set("test.int32", int32(32))
  48     result = GetInt(ctx, "test.int32", 0)
  49     assert.Equal(t, 32, result)
  50 
  51     // Test with int64
  52     ctx.Set("test.int64", int64(64))
  53     result = GetInt(ctx, "test.int64", 0)
  54     assert.Equal(t, 64, result)
  55 
  56     // Test with float64
  57     ctx.Set("test.float", 3.14)
  58     result = GetInt(ctx, "test.float", 0)
  59     assert.Equal(t, 3, result)
  60 
  61     // Test with missing value
  62     result = GetInt(ctx, "missing", 99)
  63     assert.Equal(t, 99, result)
  64 }
  65 
  66 func TestGetFloat(t *testing.T) {
  67     ctx := createTestContext()
  68 
  69     // Test with float64
  70     ctx.Set("test.float64", 3.14)
  71     result := GetFloat(ctx, "test.float64", 0.0)
  72     assert.Equal(t, 3.14, result)
  73 
  74     // Test with float32
  75     ctx.Set("test.float32", float32(2.71))
  76     result = GetFloat(ctx, "test.float32", 0.0)
  77     assert.InDelta(t, 2.71, result, 0.01)
  78 
  79     // Test with int
  80     ctx.Set("test.int", 42)
  81     result = GetFloat(ctx, "test.int", 0.0)
  82     assert.Equal(t, 42.0, result)
  83 
  84     // Test with missing value
  85     result = GetFloat(ctx, "missing", 99.9)
  86     assert.Equal(t, 99.9, result)
  87 }
  88 
  89 func TestGetBool(t *testing.T) {
  90     ctx := createTestContext()
  91 
  92     // Test with bool true
  93     ctx.Set("test.true", true)
  94     result := GetBool(ctx, "test.true", false)
  95     assert.True(t, result)
  96 
  97     // Test with bool false
  98     ctx.Set("test.false", false)
  99     result = GetBool(ctx, "test.false", true)
 100     assert.False(t, result)
 101 
 102     // Test with missing value
 103     result = GetBool(ctx, "missing", true)
 104     assert.True(t, result)
 105 
 106     // Test with wrong type
 107     ctx.Set("test.string", "true")
 108     result = GetBool(ctx, "test.string", false)
 109     assert.False(t, result)
 110 }
 111 
 112 func TestGetTime(t *testing.T) {
 113     ctx := createTestContext()
 114     now := time.Now()
 115 
 116     // Test with time.Time
 117     ctx.Set("test.time", now)
 118     result := GetTime(ctx, "test.time", time.Time{})
 119     assert.Equal(t, now, result)
 120 
 121     // Test with RFC3339 string
 122     timeStr := "2023-01-01T12:00:00Z"
 123     ctx.Set("test.timestr", timeStr)
 124     result = GetTime(ctx, "test.timestr", time.Time{})
 125     expected, _ := time.Parse(time.RFC3339, timeStr)
 126     assert.Equal(t, expected, result)
 127 
 128     // Test with invalid string
 129     ctx.Set("test.invalid", "not a time")
 130     defaultTime := time.Now()
 131     result = GetTime(ctx, "test.invalid", defaultTime)
 132     assert.Equal(t, defaultTime, result)
 133 
 134     // Test with missing value
 135     result = GetTime(ctx, "missing", defaultTime)
 136     assert.Equal(t, defaultTime, result)
 137 }
 138 
 139 func TestGetDuration(t *testing.T) {
 140     ctx := createTestContext()
 141 
 142     // Test with Duration
 143     dur := 5 * time.Second
 144     ctx.Set("test.duration", dur)
 145     result := GetDuration(ctx, "test.duration", 0)
 146     assert.Equal(t, dur, result)
 147 
 148     // Test with string
 149     ctx.Set("test.durstr", "10s")
 150     result = GetDuration(ctx, "test.durstr", 0)
 151     assert.Equal(t, 10*time.Second, result)
 152 
 153     // Test with int
 154     ctx.Set("test.int", 1000)
 155     result = GetDuration(ctx, "test.int", 0)
 156     assert.Equal(t, time.Duration(1000), result)
 157 
 158     // Test with int64
 159     ctx.Set("test.int64", int64(2000))
 160     result = GetDuration(ctx, "test.int64", 0)
 161     assert.Equal(t, time.Duration(2000), result)
 162 
 163     // Test with missing value
 164     result = GetDuration(ctx, "missing", time.Hour)
 165     assert.Equal(t, time.Hour, result)
 166 }
 167 
 168 func TestGetStringSlice(t *testing.T) {
 169     ctx := createTestContext()
 170 
 171     // Test with []string
 172     slice := []string{"a", "b", "c"}
 173     ctx.Set("test.slice", slice)
 174     result := GetStringSlice(ctx, "test.slice", nil)
 175     assert.Equal(t, slice, result)
 176 
 177     // Test with []interface{}
 178     interfaces := []interface{}{"x", "y", "z"}
 179     ctx.Set("test.interfaces", interfaces)
 180     result = GetStringSlice(ctx, "test.interfaces", nil)
 181     assert.Equal(t, []string{"x", "y", "z"}, result)
 182 
 183     // Test with mixed []interface{}
 184     mixed := []interface{}{"str", 42, true}
 185     ctx.Set("test.mixed", mixed)
 186     result = GetStringSlice(ctx, "test.mixed", nil)
 187     assert.Equal(t, []string{"str"}, result)
 188 
 189     // Test with missing value
 190     defaultSlice := []string{"default"}
 191     result = GetStringSlice(ctx, "missing", defaultSlice)
 192     assert.Equal(t, defaultSlice, result)
 193 }
 194 
 195 func TestGetMap(t *testing.T) {
 196     ctx := createTestContext()
 197 
 198     // Test with map
 199     m := map[string]interface{}{
 200         "key1": "value1",
 201         "key2": 42,
 202     }
 203     ctx.Set("test.map", m)
 204     result := GetMap(ctx, "test.map", nil)
 205     assert.Equal(t, m, result)
 206 
 207     // Test with missing value
 208     defaultMap := map[string]interface{}{"default": true}
 209     result = GetMap(ctx, "missing", defaultMap)
 210     assert.Equal(t, defaultMap, result)
 211 
 212     // Test with wrong type
 213     ctx.Set("test.string", "not a map")
 214     result = GetMap(ctx, "test.string", defaultMap)
 215     assert.Equal(t, defaultMap, result)
 216 }
 217 
 218 func TestGetData(t *testing.T) {
 219     ctx := createTestContext()
 220 
 221     // Test with matching type
 222     type TestStruct struct {
 223         Name string
 224         Age  int
 225     }
 226     expected := TestStruct{Name: "Test", Age: 30}
 227     ctx.Set("test.struct", expected)
 228 
 229     var result TestStruct
 230     err := GetData(ctx, "test.struct", &result)
 231     assert.NoError(t, err)
 232     assert.Equal(t, expected, result)
 233 
 234     // Test with missing key
 235     var missing TestStruct
 236     err = GetData(ctx, "missing", &missing)
 237     assert.Error(t, err)
 238     assert.Contains(t, err.Error(), "not found")
 239 
 240     // Test with non-pointer
 241     err = GetData(ctx, "test.struct", result)
 242     assert.Error(t, err)
 243     assert.Contains(t, err.Error(), "must be a pointer")
 244 
 245     // Test with wrong type
 246     var wrongType string
 247     ctx.Set("test.int", 42)
 248     err = GetData(ctx, "test.int", &wrongType)
 249     assert.Error(t, err)
 250     assert.Contains(t, err.Error(), "cannot be assigned")
 251 }
 252 
 253 func TestSetFunctions(t *testing.T) {
 254     ctx := createTestContext()
 255 
 256     // Test SetValue
 257     SetValue(ctx, "value", "test")
 258     v, _ := ctx.Get("value")
 259     assert.Equal(t, "test", v)
 260 
 261     // Test SetString
 262     SetString(ctx, "string", "hello")
 263     v, _ = ctx.Get("string")
 264     assert.Equal(t, "hello", v)
 265 
 266     // Test SetInt
 267     SetInt(ctx, "int", 42)
 268     v, _ = ctx.Get("int")
 269     assert.Equal(t, 42, v)
 270 
 271     // Test SetFloat
 272     SetFloat(ctx, "float", 3.14)
 273     v, _ = ctx.Get("float")
 274     assert.Equal(t, 3.14, v)
 275 
 276     // Test SetBool
 277     SetBool(ctx, "bool", true)
 278     v, _ = ctx.Get("bool")
 279     assert.Equal(t, true, v)
 280 
 281     // Test SetTime
 282     now := time.Now()
 283     SetTime(ctx, "time", now)
 284     v, _ = ctx.Get("time")
 285     assert.Equal(t, now, v)
 286 
 287     // Test SetDuration
 288     dur := 5 * time.Second
 289     SetDuration(ctx, "duration", dur)
 290     v, _ = ctx.Get("duration")
 291     assert.Equal(t, dur, v)
 292 }
 293 
 294 func TestHasKey(t *testing.T) {
 295     ctx := createTestContext()
 296 
 297     ctx.Set("exists", "value")
 298 
 299     assert.True(t, HasKey(ctx, "exists"))
 300     assert.False(t, HasKey(ctx, "missing"))
 301 }
 302 
 303 func TestRemoveKey(t *testing.T) {
 304     ctx := createTestContext()
 305 
 306     ctx.Set("toremove", "value")
 307     assert.True(t, HasKey(ctx, "toremove"))
 308 
 309     RemoveKey(ctx, "toremove")
 310     assert.False(t, HasKey(ctx, "toremove"))
 311 }
 312 
 313 func TestKeys(t *testing.T) {
 314     ctx := createTestContext()
 315 
 316     ctx.Set("key1", "value1")
 317     ctx.Set("key2", "value2")
 318     ctx.Set("key3", "value3")
 319 
 320     keys := Keys(ctx)
 321     assert.Len(t, keys, 3)
 322     assert.Contains(t, keys, "key1")
 323     assert.Contains(t, keys, "key2")
 324     assert.Contains(t, keys, "key3")
 325 }
 326 
 327 func TestClear(t *testing.T) {
 328     ctx := createTestContext()
 329 
 330     ctx.Set("key1", "value1")
 331     ctx.Set("key2", "value2")
 332 
 333     Clear(ctx)
 334 
 335     keys := Keys(ctx)
 336     assert.Empty(t, keys)
 337 }
 338 
 339 func TestTransaction(t *testing.T) {
 340     ctx := createTestContext()
 341 
 342     // Test commit
 343     tx := BeginTransaction(ctx)
 344     tx.Set("tx.key1", "value1")
 345     tx.Set("tx.key2", "value2")
 346     tx.Commit()
 347 
 348     assert.True(t, HasKey(ctx, "tx.key1"))
 349     assert.True(t, HasKey(ctx, "tx.key2"))
 350 
 351     // Test rollback
 352     tx = BeginTransaction(ctx)
 353     tx.Set("tx.key3", "value3")
 354     tx.Rollback()
 355 
 356     assert.False(t, HasKey(ctx, "tx.key3"))
 357 
 358     // Test delete in transaction
 359     ctx.Set("to.delete", "value")
 360     tx = BeginTransaction(ctx)
 361     tx.Delete("to.delete")
 362     tx.Commit()
 363 
 364     assert.False(t, HasKey(ctx, "to.delete"))
 365 
 366     // Test overriding delete with set
 367     ctx.Set("override", "initial")
 368     tx = BeginTransaction(ctx)
 369     tx.Delete("override")
 370     tx.Set("override", "new")
 371     tx.Commit()
 372 
 373     value, exists := ctx.Get("override")
 374     assert.True(t, exists)
 375     assert.Equal(t, "new", value)
 376 }
 377 
 378 func TestWithNamespace(t *testing.T) {
 379     key := WithNamespace("mymodule", "setting")
 380     assert.Equal(t, "mymodule.setting", key)
 381 }
 382 
 383 func TestExtractNamespace(t *testing.T) {
 384     tests := []struct {
 385         key       string
 386         namespace string
 387         actualKey string
 388     }{
 389         {"module.setting", "module", "setting"},
 390         {"deep.nested.key", "deep.nested", "key"},
 391         {"nonamespace", "", "nonamespace"},
 392     }
 393 
 394     for _, tt := range tests {
 395         namespace, actualKey := ExtractNamespace(tt.key)
 396         assert.Equal(t, tt.namespace, namespace)
 397         assert.Equal(t, tt.actualKey, actualKey)
 398     }
 399 }
 400 
 401 func TestCopyContext(t *testing.T) {
 402     src := createTestContext()
 403     dst := createTestContext()
 404 
 405     src.Set("key1", "value1")
 406     src.Set("key2", 42)
 407 
 408     CopyContext(src, dst)
 409 
 410     v1, _ := dst.Get("key1")
 411     assert.Equal(t, "value1", v1)
 412 
 413     v2, _ := dst.Get("key2")
 414     assert.Equal(t, 42, v2)
 415 }
 416 
 417 func TestFilterContext(t *testing.T) {
 418     ctx := createTestContext()
 419 
 420     ctx.Set("keep.this", "value1")
 421     ctx.Set("keep.that", "value2")
 422     ctx.Set("skip.this", "value3")
 423 
 424     filtered := FilterContext(ctx, func(key string, value interface{}) bool {
 425         return len(key) > 4 && key[:4] == "keep"
 426     })
 427 
 428     assert.True(t, HasKey(filtered, "keep.this"))
 429     assert.True(t, HasKey(filtered, "keep.that"))
 430     assert.False(t, HasKey(filtered, "skip.this"))
 431 }
 432 
 433 func TestMapContext(t *testing.T) {
 434     ctx := createTestContext()
 435 
 436     ctx.Set("old1", "value1")
 437     ctx.Set("old2", "value2")
 438 
 439     mapped := MapContext(ctx, func(key string, value interface{}) (string, interface{}) {
 440         return "new_" + key, value
 441     })
 442 
 443     assert.True(t, HasKey(mapped, "new_old1"))
 444     assert.True(t, HasKey(mapped, "new_old2"))
 445     assert.False(t, HasKey(mapped, "old1"))
 446     assert.False(t, HasKey(mapped, "old2"))
 447 }
 448 
 449 func BenchmarkGetString(b *testing.B) {
 450     ctx := createTestContext()
 451     ctx.Set("test", "value")
 452 
 453     b.ResetTimer()
 454     for i := 0; i < b.N; i++ {
 455         _ = GetString(ctx, "test", "default")
 456     }
 457 }
 458 
 459 func BenchmarkTransaction(b *testing.B) {
 460     ctx := createTestContext()
 461 
 462     b.ResetTimer()
 463     for i := 0; i < b.N; i++ {
 464         tx := BeginTransaction(ctx)
 465         tx.Set("key1", "value1")
 466         tx.Set("key2", "value2")
 467         tx.Commit()
 468     }
 469 }
