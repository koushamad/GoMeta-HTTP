//go:build ignore
// +build ignore

     File: context.go
   1 package plugin
   2 
   3 import (
   4     "fmt"
   5     "reflect"
   6     "time"
   7 
   8     "github.com/kousha/gometa/core"
   9     pluginmod "github.com/kousha/gometa/modules/plugin"
  10 )
  11 
  12 // GetString retrieves a string value from the context with a default fallback
  13 func GetString(ctx *core.Context, key string, defaultValue string) string {
  14     if value, ok := ctx.Get(key); ok {
  15         if str, ok := value.(string); ok {
  16             return str
  17         }
  18     }
  19     return defaultValue
  20 }
  21 
  22 // GetInt retrieves an integer value from the context with a default fallback
  23 func GetInt(ctx *core.Context, key string, defaultValue int) int {
  24     if value, ok := ctx.Get(key); ok {
  25         switch v := value.(type) {
  26         case int:
  27             return v
  28         case int32:
  29             return int(v)
  30         case int64:
  31             return int(v)
  32         case float64:
  33             return int(v)
  34         case float32:
  35             return int(v)
  36         }
  37     }
  38     return defaultValue
  39 }
  40 
  41 // GetFloat retrieves a float value from the context with a default fallback
  42 func GetFloat(ctx *core.Context, key string, defaultValue float64) float64 {
  43     if value, ok := ctx.Get(key); ok {
  44         switch v := value.(type) {
  45         case float64:
  46             return v
  47         case float32:
  48             return float64(v)
  49         case int:
  50             return float64(v)
  51         case int32:
  52             return float64(v)
  53         case int64:
  54             return float64(v)
  55         }
  56     }
  57     return defaultValue
  58 }
  59 
  60 // GetBool retrieves a boolean value from the context with a default fallback
  61 func GetBool(ctx *core.Context, key string, defaultValue bool) bool {
  62     if value, ok := ctx.Get(key); ok {
  63         if b, ok := value.(bool); ok {
  64             return b
  65         }
  66     }
  67     return defaultValue
  68 }
  69 
  70 // GetTime retrieves a time.Time value from the context with a default fallback
  71 func GetTime(ctx *core.Context, key string, defaultValue time.Time) time.Time {
  72     if value, ok := ctx.Get(key); ok {
  73         switch v := value.(type) {
  74         case time.Time:
  75             return v
  76         case string:
  77             if t, err := time.Parse(time.RFC3339, v); err == nil {
  78                 return t
  79             }
  80         }
  81     }
  82     return defaultValue
  83 }
  84 
  85 // GetDuration retrieves a time.Duration value from the context with a default fallback
  86 func GetDuration(ctx *core.Context, key string, defaultValue time.Duration) time.Duration {
  87     if value, ok := ctx.Get(key); ok {
  88         switch v := value.(type) {
  89         case time.Duration:
  90             return v
  91         case string:
  92             if d, err := time.ParseDuration(v); err == nil {
  93                 return d
  94             }
  95         case int:
  96             return time.Duration(v)
  97         case int64:
  98             return time.Duration(v)
  99         }
 100     }
 101     return defaultValue
 102 }
 103 
 104 // GetStringSlice retrieves a string slice from the context
 105 func GetStringSlice(ctx *core.Context, key string, defaultValue []string) []string {
 106     if value, ok := ctx.Get(key); ok {
 107         if slice, ok := value.([]string); ok {
 108             return slice
 109         }
 110         // Try to convert []interface{} to []string
 111         if interfaces, ok := value.([]interface{}); ok {
 112             result := make([]string, 0, len(interfaces))
 113             for _, v := range interfaces {
 114                 if str, ok := v.(string); ok {
 115                     result = append(result, str)
 116                 }
 117             }
 118             return result
 119         }
 120     }
 121     return defaultValue
 122 }
 123 
 124 // GetMap retrieves a map from the context
 125 func GetMap(ctx *core.Context, key string, defaultValue map[string]interface{}) map[string]interface{} {
 126     if value, ok := ctx.Get(key); ok {
 127         if m, ok := value.(map[string]interface{}); ok {
 128             return m
 129         }
 130     }
 131     return defaultValue
 132 }
 133 
 134 // GetData retrieves arbitrary data from the context with type checking
 135 func GetData(ctx *core.Context, key string, target interface{}) error {
 136     value, ok := ctx.Get(key)
 137     if !ok {
 138         return fmt.Errorf("key %s not found in context", key)
 139     }
 140 
 141     targetValue := reflect.ValueOf(target)
 142     if targetValue.Kind() != reflect.Ptr {
 143         return fmt.Errorf("target must be a pointer")
 144     }
 145 
 146     targetType := targetValue.Elem().Type()
 147     valueType := reflect.TypeOf(value)
 148 
 149     if !valueType.AssignableTo(targetType) {
 150         return fmt.Errorf("value type %s cannot be assigned to target type %s", valueType, targetType)
 151     }
 152 
 153     targetValue.Elem().Set(reflect.ValueOf(value))
 154     return nil
 155 }
 156 
 157 // SetValue stores a value in the context
 158 func SetValue(ctx *core.Context, key string, value interface{}) {
 159     ctx.Set(key, value)
 160 }
 161 
 162 // SetString stores a string value in the context
 163 func SetString(ctx *core.Context, key string, value string) {
 164     ctx.Set(key, value)
 165 }
 166 
 167 // SetInt stores an integer value in the context
 168 func SetInt(ctx *core.Context, key string, value int) {
 169     ctx.Set(key, value)
 170 }
 171 
 172 // SetFloat stores a float value in the context
 173 func SetFloat(ctx *core.Context, key string, value float64) {
 174     ctx.Set(key, value)
 175 }
 176 
 177 // SetBool stores a boolean value in the context
 178 func SetBool(ctx *core.Context, key string, value bool) {
 179     ctx.Set(key, value)
 180 }
 181 
 182 // SetTime stores a time.Time value in the context
 183 func SetTime(ctx *core.Context, key string, value time.Time) {
 184     ctx.Set(key, value)
 185 }
 186 
 187 // SetDuration stores a time.Duration value in the context
 188 func SetDuration(ctx *core.Context, key string, value time.Duration) {
 189     ctx.Set(key, value)
 190 }
 191 
 192 // HasKey checks if a key exists in the context
 193 func HasKey(ctx *core.Context, key string) bool {
 194     _, exists := ctx.Get(key)
 195     return exists
 196 }
 197 
 198 // RemoveKey removes a key from the context
 199 func RemoveKey(ctx *core.Context, key string) {
 200     ctx.Delete(key)
 201 }
 202 
 203 // Keys returns all keys in the context
 204 func Keys(ctx *core.Context) []string {
 205     return ctx.Keys()
 206 }
 207 
 208 // Clear removes all keys from the context
 209 func Clear(ctx *core.Context) {
 210     for _, key := range ctx.Keys() {
 211         ctx.Delete(key)
 212     }
 213 }
 214 
 215 // Transaction provides atomic operations on the context
 216 type Transaction struct {
 217     ctx     *core.Context
 218     changes map[string]interface{}
 219     deletes []string
 220 }
 221 
 222 // BeginTransaction starts a new transaction
 223 func BeginTransaction(ctx *core.Context) *Transaction {
 224     return &Transaction{
 225         ctx:     ctx,
 226         changes: make(map[string]interface{}),
 227         deletes: []string{},
 228     }
 229 }
 230 
 231 // Set queues a value to be set in the transaction
 232 func (t *Transaction) Set(key string, value interface{}) {
 233     t.changes[key] = value
 234     // Remove from deletes if it was scheduled for deletion
 235     for i, k := range t.deletes {
 236         if k == key {
 237             t.deletes = append(t.deletes[:i], t.deletes[i+1:]...)
 238             break
 239         }
 240     }
 241 }
 242 
 243 // Delete queues a key to be deleted in the transaction
 244 func (t *Transaction) Delete(key string) {
 245     t.deletes = append(t.deletes, key)
 246     // Remove from changes if it was scheduled to be set
 247     delete(t.changes, key)
 248 }
 249 
 250 // Commit applies all changes atomically
 251 func (t *Transaction) Commit() {
 252     // Apply all deletions first
 253     for _, key := range t.deletes {
 254         t.ctx.Delete(key)
 255     }
 256     // Then apply all changes
 257     for key, value := range t.changes {
 258         t.ctx.Set(key, value)
 259     }
 260     // Clear the transaction
 261     t.changes = make(map[string]interface{})
 262     t.deletes = []string{}
 263 }
 264 
 265 // Rollback discards all pending changes
 266 func (t *Transaction) Rollback() {
 267     t.changes = make(map[string]interface{})
 268     t.deletes = []string{}
 269 }
 270 
 271 // WithNamespace creates a namespaced key
 272 func WithNamespace(namespace, key string) string {
 273     return fmt.Sprintf("%s.%s", namespace, key)
 274 }
 275 
 276 // ExtractNamespace extracts the namespace from a key
 277 func ExtractNamespace(key string) (namespace, actualKey string) {
 278     for i := len(key) - 1; i >= 0; i-- {
 279         if key[i] == '.' {
 280             return key[:i], key[i+1:]
 281         }
 282     }
 283     return "", key
 284 }
 285 
 286 // CopyContext creates a shallow copy of context data
 287 func CopyContext(src, dst *core.Context) {
 288     for _, key := range src.Keys() {
 289         if value, ok := src.Get(key); ok {
 290             dst.Set(key, value)
 291         }
 292     }
 293 }
 294 
 295 // MergeContext merges data from source into destination
 296 // Existing keys in destination are overwritten
 297 func MergeContext(src, dst *core.Context) {
 298     CopyContext(src, dst)
 299 }
 300 
 301 // FilterContext creates a new context with only keys matching the filter function
 302 func FilterContext(ctx *core.Context, filter func(key string, value interface{}) bool) *core.Context {
 303     newCtx := plugin.NewContext(ctx.Config, ctx.Logger)
 304     for _, key := range ctx.Keys() {
 305         if value, ok := ctx.Get(key); ok {
 306             if filter(key, value) {
 307                 newCtx.Set(key, value)
 308             }
 309         }
 310     }
 311     return newCtx
 312 }
 313 
 314 // MapContext transforms context values using a mapping function
 315 func MapContext(ctx *core.Context, mapper func(key string, value interface{}) (string, interface{})) *core.Context {
 316     newCtx := plugin.NewContext(ctx.Config, ctx.Logger)
 317     for _, key := range ctx.Keys() {
 318         if value, ok := ctx.Get(key); ok {
 319             newKey, newValue := mapper(key, value)
 320             newCtx.Set(newKey, newValue)
 321         }
 322     }
 323     return newCtx
 324 }
