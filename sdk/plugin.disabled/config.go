//go:build ignore
// +build ignore

     File: config.go
   1 package plugin
   2 
   3 import (
   4     "github.com/kousha/gometa/core"
   5     "encoding/json"
   6     "fmt"
   7     "os"
   8     "reflect"
   9     "strings"
  10 
  11     "github.com/go-playground/validator/v10"
  12     pluginmod "github.com/kousha/gometa/modules/plugin"
  13     "github.com/mitchellh/mapstructure"
  14     "github.com/spf13/viper"
  15 )
  16 
  17 // ConfigLoader handles plugin configuration loading and validation
  18 type ConfigLoader struct {
  19     v         *viper.Viper
  20     validator *validator.Validate
  21 }
  22 
  23 // NewConfigLoader creates a new configuration loader
  24 func NewConfigLoader() *ConfigLoader {
  25     v := viper.New()
  26     v.SetEnvPrefix("PLUGIN")
  27     v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
  28     v.AutomaticEnv()
  29 
  30     return &ConfigLoader{
  31         v:         v,
  32         validator: validator.New(),
  33     }
  34 }
  35 
  36 // LoadConfig loads configuration from context into the provided struct
  37 func LoadConfig(ctx *core.Context, config interface{}) error {
  38     loader := NewConfigLoader()
  39     return loader.Load(ctx, config)
  40 }
  41 
  42 // Load loads configuration from context into the provided struct
  43 func (l *ConfigLoader) Load(ctx *core.Context, config interface{}) error {
  44     // Check if config is a pointer to a struct
  45     configType := reflect.TypeOf(config)
  46     if configType.Kind() != reflect.Ptr || configType.Elem().Kind() != reflect.Struct {
  47         return fmt.Errorf("config must be a pointer to a struct")
  48     }
  49 
  50     // Try to get config from context
  51     if configData, ok := ctx.Get("plugin.config"); ok {
  52         if err := l.unmarshalConfig(configData, config); err != nil {
  53             return fmt.Errorf("failed to unmarshal config from context: %w", err)
  54         }
  55     }
  56 
  57     // Override with environment variables
  58     if err := l.loadFromEnv(config); err != nil {
  59         return fmt.Errorf("failed to load config from environment: %w", err)
  60     }
  61 
  62     // Validate the configuration
  63     if err := l.validator.Struct(config); err != nil {
  64         return fmt.Errorf("config validation failed: %w", err)
  65     }
  66 
  67     return nil
  68 }
  69 
  70 // LoadFromFile loads configuration from a file
  71 func (l *ConfigLoader) LoadFromFile(path string, config interface{}) error {
  72     l.v.SetConfigFile(path)
  73 
  74     if err := l.v.ReadInConfig(); err != nil {
  75         return fmt.Errorf("failed to read config file: %w", err)
  76     }
  77 
  78     if err := l.v.Unmarshal(config); err != nil {
  79         return fmt.Errorf("failed to unmarshal config: %w", err)
  80     }
  81 
  82     // Validate the configuration
  83     if err := l.validator.Struct(config); err != nil {
  84         return fmt.Errorf("config validation failed: %w", err)
  85     }
  86 
  87     return nil
  88 }
  89 
  90 // unmarshalConfig unmarshals configuration data into the target struct
  91 func (l *ConfigLoader) unmarshalConfig(data interface{}, target interface{}) error {
  92     switch v := data.(type) {
  93     case map[string]interface{}:
  94         decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
  95             Result:           target,
  96             WeaklyTypedInput: true,
  97             TagName:          "json",
  98         })
  99         if err != nil {
 100             return err
 101         }
 102         return decoder.Decode(v)
 103     case string:
 104         return json.Unmarshal([]byte(v), target)
 105     case []byte:
 106         return json.Unmarshal(v, target)
 107     default:
 108         return fmt.Errorf("unsupported config data type: %T", data)
 109     }
 110 }
 111 
 112 // loadFromEnv loads configuration from environment variables
 113 func (l *ConfigLoader) loadFromEnv(config interface{}) error {
 114     configValue := reflect.ValueOf(config).Elem()
 115     configType := configValue.Type()
 116 
 117     for i := 0; i < configType.NumField(); i++ {
 118         field := configType.Field(i)
 119         fieldValue := configValue.Field(i)
 120 
 121         // Get the env tag or use field name
 122         envName := field.Tag.Get("env")
 123         if envName == "" {
 124             envName = "PLUGIN_" + strings.ToUpper(field.Name)
 125         }
 126 
 127         // Check if environment variable exists
 128         if envValue, exists := os.LookupEnv(envName); exists {
 129             if err := setFieldValue(fieldValue, envValue); err != nil {
 130                 return fmt.Errorf("failed to set field %s from env %s: %w", field.Name, envName, err)
 131             }
 132         }
 133     }
 134 
 135     return nil
 136 }
 137 
 138 // setFieldValue sets a field value from a string
 139 func setFieldValue(field reflect.Value, value string) error {
 140     if !field.CanSet() {
 141         return fmt.Errorf("field cannot be set")
 142     }
 143 
 144     switch field.Kind() {
 145     case reflect.String:
 146         field.SetString(value)
 147     case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
 148         var intVal int64
 149         if _, err := fmt.Sscanf(value, "%d", &intVal); err != nil {
 150             return err
 151         }
 152         field.SetInt(intVal)
 153     case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
 154         var uintVal uint64
 155         if _, err := fmt.Sscanf(value, "%d", &uintVal); err != nil {
 156             return err
 157         }
 158         field.SetUint(uintVal)
 159     case reflect.Float32, reflect.Float64:
 160         var floatVal float64
 161         if _, err := fmt.Sscanf(value, "%f", &floatVal); err != nil {
 162             return err
 163         }
 164         field.SetFloat(floatVal)
 165     case reflect.Bool:
 166         boolVal := strings.ToLower(value) == "true" || value == "1"
 167         field.SetBool(boolVal)
 168     default:
 169         return fmt.Errorf("unsupported field type: %s", field.Kind())
 170     }
 171 
 172     return nil
 173 }
 174 
 175 // ValidateConfig validates a configuration struct
 176 func ValidateConfig(config interface{}) error {
 177     validate := validator.New()
 178     return validate.Struct(config)
 179 }
 180 
 181 // ConfigSchema represents the schema of a configuration
 182 type ConfigSchema struct {
 183     Fields []ConfigField `json:"fields"`
 184 }
 185 
 186 // ConfigField represents a configuration field
 187 type ConfigField struct {
 188     Name         string      `json:"name"`
 189     Type         string      `json:"type"`
 190     Required     bool        `json:"required"`
 191     Default      interface{} `json:"default,omitempty"`
 192     Description  string      `json:"description,omitempty"`
 193     ValidValues  []string    `json:"valid_values,omitempty"`
 194     Min          *float64    `json:"min,omitempty"`
 195     Max          *float64    `json:"max,omitempty"`
 196     Pattern      string      `json:"pattern,omitempty"`
 197     EnvVar       string      `json:"env_var,omitempty"`
 198 }
 199 
 200 // GenerateSchema generates a configuration schema from a struct
 201 func GenerateSchema(config interface{}) (*ConfigSchema, error) {
 202     configType := reflect.TypeOf(config)
 203     if configType.Kind() == reflect.Ptr {
 204         configType = configType.Elem()
 205     }
 206     if configType.Kind() != reflect.Struct {
 207         return nil, fmt.Errorf("config must be a struct or pointer to struct")
 208     }
 209 
 210     schema := &ConfigSchema{
 211         Fields: []ConfigField{},
 212     }
 213 
 214     for i := 0; i < configType.NumField(); i++ {
 215         field := configType.Field(i)
 216 
 217         // Skip unexported fields
 218         if !field.IsExported() {
 219             continue
 220         }
 221 
 222         configField := ConfigField{
 223             Name: field.Name,
 224             Type: field.Type.String(),
 225         }
 226 
 227         // Parse validation tags
 228         if validateTag := field.Tag.Get("validate"); validateTag != "" {
 229             if strings.Contains(validateTag, "required") {
 230                 configField.Required = true
 231             }
 232             // Extract min/max values
 233             if strings.Contains(validateTag, "min=") {
 234                 // Parse min value from tag
 235                 parts := strings.Split(validateTag, "min=")
 236                 if len(parts) > 1 {
 237                     minStr := strings.Split(parts[1], ",")[0]
 238                     var minVal float64
 239                     if _, err := fmt.Sscanf(minStr, "%f", &minVal); err == nil {
 240                         configField.Min = &minVal
 241                     }
 242                 }
 243             }
 244             if strings.Contains(validateTag, "max=") {
 245                 // Parse max value from tag
 246                 parts := strings.Split(validateTag, "max=")
 247                 if len(parts) > 1 {
 248                     maxStr := strings.Split(parts[1], ",")[0]
 249                     var maxVal float64
 250                     if _, err := fmt.Sscanf(maxStr, "%f", &maxVal); err == nil {
 251                         configField.Max = &maxVal
 252                     }
 253                 }
 254             }
 255         }
 256 
 257         // Get description from json tag
 258         if jsonTag := field.Tag.Get("json"); jsonTag != "" {
 259             configField.Description = field.Tag.Get("description")
 260         }
 261 
 262         // Get environment variable
 263         if envTag := field.Tag.Get("env"); envTag != "" {
 264             configField.EnvVar = envTag
 265         } else {
 266             configField.EnvVar = "PLUGIN_" + strings.ToUpper(field.Name)
 267         }
 268 
 269         // Get default value
 270         if defaultTag := field.Tag.Get("default"); defaultTag != "" {
 271             configField.Default = defaultTag
 272         }
 273 
 274         // Get valid values (for enums)
 275         if enumTag := field.Tag.Get("enum"); enumTag != "" {
 276             configField.ValidValues = strings.Split(enumTag, ",")
 277         }
 278 
 279         schema.Fields = append(schema.Fields, configField)
 280     }
 281 
 282     return schema, nil
 283 }
 284 
 285 // ConfigManager manages plugin configuration with hot reload support
 286 type ConfigManager struct {
 287     loader      *ConfigLoader
 288     config      interface{}
 289     configPath  string
 290     onChange    func(interface{})
 291     stopWatcher chan bool
 292 }
 293 
 294 // NewConfigManager creates a new configuration manager
 295 func NewConfigManager(config interface{}) *ConfigManager {
 296     return &ConfigManager{
 297         loader:      NewConfigLoader(),
 298         config:      config,
 299         stopWatcher: make(chan bool),
 300     }
 301 }
 302 
 303 // Load loads the initial configuration
 304 func (m *ConfigManager) Load(ctx *core.Context) error {
 305     return m.loader.Load(ctx, m.config)
 306 }
 307 
 308 // LoadFromFile loads configuration from a file with hot reload support
 309 func (m *ConfigManager) LoadFromFile(path string) error {
 310     m.configPath = path
 311     return m.loader.LoadFromFile(path, m.config)
 312 }
 313 
 314 // OnChange sets a callback to be called when configuration changes
 315 func (m *ConfigManager) OnChange(callback func(interface{})) {
 316     m.onChange = callback
 317 }
 318 
 319 // StartWatcher starts watching for configuration changes
 320 func (m *ConfigManager) StartWatcher() error {
 321     if m.configPath == "" {
 322         return fmt.Errorf("config path not set")
 323     }
 324 
 325     m.loader.v.WatchConfig()
 326     m.loader.v.OnConfigChange(func(e interface{}) {
 327         // Reload configuration
 328         newConfig := reflect.New(reflect.TypeOf(m.config).Elem()).Interface()
 329         if err := m.loader.LoadFromFile(m.configPath, newConfig); err == nil {
 330             m.config = newConfig
 331             if m.onChange != nil {
 332                 m.onChange(newConfig)
 333             }
 334         }
 335     })
 336 
 337     return nil
 338 }
 339 
 340 // StopWatcher stops watching for configuration changes
 341 func (m *ConfigManager) StopWatcher() {
 342     close(m.stopWatcher)
 343 }
 344 
 345 // Get returns the current configuration
 346 func (m *ConfigManager) Get() interface{} {
 347     return m.config
 348 }
 349 
 350 // Reload manually reloads the configuration
 351 func (m *ConfigManager) Reload() error {
 352     if m.configPath == "" {
 353         return fmt.Errorf("config path not set")
 354     }
 355     return m.LoadFromFile(m.configPath)
 356 }
 357 
 358 // SaveConfig saves configuration to a file
 359 func SaveConfig(path string, config interface{}) error {
 360     data, err := json.MarshalIndent(config, "", "  ")
 361     if err != nil {
 362         return fmt.Errorf("failed to marshal config: %w", err)
 363     }
 364 
 365     if err := os.WriteFile(path, data, 0644); err != nil {
 366         return fmt.Errorf("failed to write config file: %w", err)
 367     }
 368 
 369     return nil
 370 }
 371 
 372 // MergeConfig merges two configuration structs
 373 func MergeConfig(base, override interface{}) error {
 374     decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
 375         Result:           base,
 376         WeaklyTypedInput: true,
 377         Overwrite:        true,
 378     })
 379     if err != nil {
 380         return err
 381     }
 382     return decoder.Decode(override)
 383 }
