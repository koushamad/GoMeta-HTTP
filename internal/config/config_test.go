package config

import (
	"reflect"
	"testing"
)

// ============================================================================
// Test Helpers
// ============================================================================

// createTestConfig creates a valid Config instance for testing.
// All required fields are populated with valid test values.
func createTestConfig() *Config {
	return &Config{
		Version: "1.0",
		Project: createTestProjectConfig(),
		Paths:   createTestPathsConfig(),
		Logging: createTestLoggingConfig(),
		Modules: createTestModulesConfig(),
		Plugins: nil, // Optional field
	}
}

// createTestConfigWithPlugins creates a valid Config instance with Plugins enabled.
func createTestConfigWithPlugins() *Config {
	cfg := createTestConfig()
	cfg.Plugins = createTestPluginsConfig()
	return cfg
}

// createTestProjectConfig creates a valid ProjectConfig instance for testing.
func createTestProjectConfig() ProjectConfig {
	return ProjectConfig{
		Name:   "testproject",
		Module: "github.com/test/project",
		Root:   ".",
	}
}

// createTestPathsConfig creates a valid PathsConfig instance for testing.
func createTestPathsConfig() PathsConfig {
	return PathsConfig{
		Models:    "./app/models",
		Generated: "./generated",
		Templates: "./templates",
		Plugins:   nil, // Optional field
	}
}

// createTestPathsConfigWithPlugins creates a PathsConfig with Plugins path.
func createTestPathsConfigWithPlugins() PathsConfig {
	pluginsPath := "./plugins"
	return PathsConfig{
		Models:    "./app/models",
		Generated: "./generated",
		Templates: "./templates",
		Plugins:   &pluginsPath,
	}
}

// createTestLoggingConfig creates a valid LoggingConfig instance for testing.
func createTestLoggingConfig() LoggingConfig {
	return LoggingConfig{
		Level:  "info",
		Format: "text",
		Output: nil, // Optional field
	}
}

// createTestLoggingConfigWithOutput creates a LoggingConfig with Output set.
func createTestLoggingConfigWithOutput() LoggingConfig {
	output := "stdout"
	return LoggingConfig{
		Level:  "info",
		Format: "json",
		Output: &output,
	}
}

// createTestModulesConfig creates a valid ModulesConfig instance for testing.
func createTestModulesConfig() ModulesConfig {
	return ModulesConfig{
		Parser:    createTestModuleConfig(true),
		Generator: createTestModuleConfig(true),
		Builder:   createTestModuleConfig(false),
	}
}

// createTestModuleConfig creates a ModuleConfig instance for testing.
func createTestModuleConfig(enabled bool) *ModuleConfig {
	return &ModuleConfig{
		Enabled: enabled,
		Config: map[string]interface{}{
			"test_key": "test_value",
		},
	}
}

// createTestPluginsConfig creates a valid PluginsConfig instance for testing.
func createTestPluginsConfig() *PluginsConfig {
	return &PluginsConfig{
		Enabled:  true,
		Autoload: false,
	}
}

// ============================================================================
// Struct Initialization Tests
// ============================================================================

// TestConfigStructInitialization tests that Config struct can be initialized
// with all required fields and optional fields.
func TestConfigStructInitialization(t *testing.T) {
	tests := []struct {
		name   string
		create func() interface{}
	}{
		{
			name: "Config with all required fields",
			create: func() interface{} {
				return createTestConfig()
			},
		},
		{
			name: "Config with optional Plugins field",
			create: func() interface{} {
				return createTestConfigWithPlugins()
			},
		},
		{
			name: "Config with nil Plugins",
			create: func() interface{} {
				cfg := createTestConfig()
				cfg.Plugins = nil
				return cfg
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := tt.create()
			if obj == nil {
				t.Fatal("expected non-nil object")
			}

			cfg, ok := obj.(*Config)
			if !ok {
				t.Fatal("expected *Config type")
			}

			if cfg.Version == "" {
				t.Error("Version field should not be empty")
			}
		})
	}
}

// TestProjectConfigStructInitialization tests ProjectConfig initialization.
func TestProjectConfigStructInitialization(t *testing.T) {
	tests := []struct {
		name   string
		create func() interface{}
	}{
		{
			name: "ProjectConfig with all required fields",
			create: func() interface{} {
				return createTestProjectConfig()
			},
		},
		{
			name: "ProjectConfig with empty Root (should be allowed)",
			create: func() interface{} {
				pc := createTestProjectConfig()
				pc.Root = ""
				return pc
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := tt.create()
			if obj == nil {
				t.Fatal("expected non-nil object")
			}

			pc, ok := obj.(ProjectConfig)
			if !ok {
				t.Fatal("expected ProjectConfig type")
			}

			if pc.Name == "" {
				t.Error("Name field should not be empty in test data")
			}
		})
	}
}

// TestPathsConfigStructInitialization tests PathsConfig initialization.
func TestPathsConfigStructInitialization(t *testing.T) {
	tests := []struct {
		name   string
		create func() interface{}
	}{
		{
			name: "PathsConfig with required fields only",
			create: func() interface{} {
				return createTestPathsConfig()
			},
		},
		{
			name: "PathsConfig with optional Plugins path",
			create: func() interface{} {
				return createTestPathsConfigWithPlugins()
			},
		},
		{
			name: "PathsConfig with nil Plugins",
			create: func() interface{} {
				paths := createTestPathsConfig()
				paths.Plugins = nil
				return paths
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := tt.create()
			if obj == nil {
				t.Fatal("expected non-nil object")
			}

			paths, ok := obj.(PathsConfig)
			if !ok {
				t.Fatal("expected PathsConfig type")
			}

			if paths.Models == "" {
				t.Error("Models field should not be empty in test data")
			}
		})
	}
}

// TestLoggingConfigStructInitialization tests LoggingConfig initialization.
func TestLoggingConfigStructInitialization(t *testing.T) {
	tests := []struct {
		name   string
		create func() interface{}
	}{
		{
			name: "LoggingConfig with required fields only",
			create: func() interface{} {
				return createTestLoggingConfig()
			},
		},
		{
			name: "LoggingConfig with optional Output field",
			create: func() interface{} {
				return createTestLoggingConfigWithOutput()
			},
		},
		{
			name: "LoggingConfig with nil Output",
			create: func() interface{} {
				logging := createTestLoggingConfig()
				logging.Output = nil
				return logging
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := tt.create()
			if obj == nil {
				t.Fatal("expected non-nil object")
			}

			logging, ok := obj.(LoggingConfig)
			if !ok {
				t.Fatal("expected LoggingConfig type")
			}

			if logging.Level == "" {
				t.Error("Level field should not be empty in test data")
			}
		})
	}
}

// TestModulesConfigStructInitialization tests ModulesConfig initialization.
func TestModulesConfigStructInitialization(t *testing.T) {
	tests := []struct {
		name   string
		create func() interface{}
	}{
		{
			name: "ModulesConfig with all module configs",
			create: func() interface{} {
				return createTestModulesConfig()
			},
		},
		{
			name: "ModulesConfig with nil module configs",
			create: func() interface{} {
				return ModulesConfig{
					Parser:    nil,
					Generator: nil,
					Builder:   nil,
				}
			},
		},
		{
			name: "ModulesConfig with mixed nil and non-nil",
			create: func() interface{} {
				return ModulesConfig{
					Parser:    createTestModuleConfig(true),
					Generator: nil,
					Builder:   createTestModuleConfig(false),
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := tt.create()
			if obj == nil {
				t.Fatal("expected non-nil object")
			}

			_, ok := obj.(ModulesConfig)
			if !ok {
				t.Fatal("expected ModulesConfig type")
			}
		})
	}
}

// TestModuleConfigStructInitialization tests ModuleConfig initialization.
func TestModuleConfigStructInitialization(t *testing.T) {
	tests := []struct {
		name   string
		create func() interface{}
	}{
		{
			name: "ModuleConfig enabled with config map",
			create: func() interface{} {
				return createTestModuleConfig(true)
			},
		},
		{
			name: "ModuleConfig disabled with nil config",
			create: func() interface{} {
				return &ModuleConfig{
					Enabled: false,
					Config:  nil,
				}
			},
		},
		{
			name: "ModuleConfig with empty config map",
			create: func() interface{} {
				return &ModuleConfig{
					Enabled: true,
					Config:  map[string]interface{}{},
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := tt.create()
			if obj == nil {
				t.Fatal("expected non-nil object")
			}

			_, ok := obj.(*ModuleConfig)
			if !ok {
				t.Fatal("expected *ModuleConfig type")
			}
		})
	}
}

// TestPluginsConfigStructInitialization tests PluginsConfig initialization.
func TestPluginsConfigStructInitialization(t *testing.T) {
	tests := []struct {
		name   string
		create func() interface{}
	}{
		{
			name: "PluginsConfig enabled with autoload",
			create: func() interface{} {
				return &PluginsConfig{
					Enabled:  true,
					Autoload: true,
				}
			},
		},
		{
			name: "PluginsConfig enabled without autoload",
			create: func() interface{} {
				return createTestPluginsConfig()
			},
		},
		{
			name: "PluginsConfig disabled",
			create: func() interface{} {
				return &PluginsConfig{
					Enabled:  false,
					Autoload: false,
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := tt.create()
			if obj == nil {
				t.Fatal("expected non-nil object")
			}

			_, ok := obj.(*PluginsConfig)
			if !ok {
				t.Fatal("expected *PluginsConfig type")
			}
		})
	}
}

// ============================================================================
// Field Access Tests
// ============================================================================

// TestConfigFields verifies all Config struct fields are accessible.
func TestConfigFields(t *testing.T) {
	cfg := createTestConfig()

	// Test required fields
	if cfg.Version == "" {
		t.Error("Version field not accessible or empty")
	}

	if cfg.Project.Name == "" {
		t.Error("Project.Name field not accessible")
	}

	if cfg.Paths.Models == "" {
		t.Error("Paths.Models field not accessible")
	}

	if cfg.Logging.Level == "" {
		t.Error("Logging.Level field not accessible")
	}

	if cfg.Modules.Parser == nil {
		t.Error("Modules.Parser field should not be nil in test config")
	}

	// Test optional field (should be nil in default test config)
	if cfg.Plugins != nil {
		t.Error("Plugins field should be nil in default test config")
	}

	// Test with Plugins field set
	cfgWithPlugins := createTestConfigWithPlugins()
	if cfgWithPlugins.Plugins == nil {
		t.Error("Plugins field should not be nil when set")
	}

	if !cfgWithPlugins.Plugins.Enabled {
		t.Error("Plugins.Enabled should be true in test config with plugins")
	}
}

// TestProjectConfigFields verifies all ProjectConfig fields are accessible.
func TestProjectConfigFields(t *testing.T) {
	pc := createTestProjectConfig()

	if pc.Name == "" {
		t.Error("Name field not accessible or empty")
	}

	if pc.Module == "" {
		t.Error("Module field not accessible or empty")
	}

	if pc.Root == "" {
		t.Error("Root field not accessible or empty")
	}

	// Verify field types
	if _, ok := interface{}(pc.Name).(string); !ok {
		t.Error("Name field is not a string")
	}

	if _, ok := interface{}(pc.Module).(string); !ok {
		t.Error("Module field is not a string")
	}

	if _, ok := interface{}(pc.Root).(string); !ok {
		t.Error("Root field is not a string")
	}
}

// TestPathsConfigFields verifies all PathsConfig fields are accessible.
func TestPathsConfigFields(t *testing.T) {
	paths := createTestPathsConfig()

	// Test required fields
	if paths.Models == "" {
		t.Error("Models field not accessible or empty")
	}

	if paths.Generated == "" {
		t.Error("Generated field not accessible or empty")
	}

	if paths.Templates == "" {
		t.Error("Templates field not accessible or empty")
	}

	// Test optional field (should be nil in default)
	if paths.Plugins != nil {
		t.Error("Plugins field should be nil in default test config")
	}

	// Test with Plugins field set
	pathsWithPlugins := createTestPathsConfigWithPlugins()
	if pathsWithPlugins.Plugins == nil {
		t.Error("Plugins field should not be nil when set")
	}

	if *pathsWithPlugins.Plugins == "" {
		t.Error("Plugins path should not be empty when set")
	}
}

// TestLoggingConfigFields verifies all LoggingConfig fields are accessible.
func TestLoggingConfigFields(t *testing.T) {
	logging := createTestLoggingConfig()

	// Test required fields
	if logging.Level == "" {
		t.Error("Level field not accessible or empty")
	}

	if logging.Format == "" {
		t.Error("Format field not accessible or empty")
	}

	// Test optional field (should be nil in default)
	if logging.Output != nil {
		t.Error("Output field should be nil in default test config")
	}

	// Test with Output field set
	loggingWithOutput := createTestLoggingConfigWithOutput()
	if loggingWithOutput.Output == nil {
		t.Error("Output field should not be nil when set")
	}

	if *loggingWithOutput.Output == "" {
		t.Error("Output value should not be empty when set")
	}
}

// TestModulesConfigFields verifies all ModulesConfig fields are accessible.
func TestModulesConfigFields(t *testing.T) {
	modules := createTestModulesConfig()

	// All module config fields are optional (can be nil)
	// Test that they can be accessed
	if modules.Parser == nil {
		t.Error("Parser field should not be nil in test config")
	}

	if modules.Generator == nil {
		t.Error("Generator field should not be nil in test config")
	}

	if modules.Builder == nil {
		t.Error("Builder field should not be nil in test config")
	}

	// Test nil case
	nilModules := ModulesConfig{
		Parser:    nil,
		Generator: nil,
		Builder:   nil,
	}

	if nilModules.Parser != nil {
		t.Error("Parser field should be nil when not set")
	}
}

// TestModuleConfigFields verifies all ModuleConfig fields are accessible.
func TestModuleConfigFields(t *testing.T) {
	mc := createTestModuleConfig(true)

	// Test Enabled field
	if !mc.Enabled {
		t.Error("Enabled field should be true in test config")
	}

	// Test Config map field
	if mc.Config == nil {
		t.Error("Config field should not be nil in test config")
	}

	if len(mc.Config) == 0 {
		t.Error("Config map should not be empty in test config")
	}

	// Test field access
	if val, ok := mc.Config["test_key"]; !ok || val != "test_value" {
		t.Error("Config map fields not accessible")
	}

	// Test nil Config map
	mcNil := &ModuleConfig{
		Enabled: false,
		Config:  nil,
	}

	if mcNil.Config != nil {
		t.Error("Config field should be nil when not set")
	}
}

// TestPluginsConfigFields verifies all PluginsConfig fields are accessible.
func TestPluginsConfigFields(t *testing.T) {
	plugins := createTestPluginsConfig()

	// Test Enabled field
	if !plugins.Enabled {
		t.Error("Enabled field should be true in test config")
	}

	// Test Autoload field
	if plugins.Autoload {
		t.Error("Autoload field should be false in test config")
	}

	// Verify field types
	if _, ok := interface{}(plugins.Enabled).(bool); !ok {
		t.Error("Enabled field is not a bool")
	}

	if _, ok := interface{}(plugins.Autoload).(bool); !ok {
		t.Error("Autoload field is not a bool")
	}
}

// ============================================================================
// Pointer Field Nil Safety Tests
// ============================================================================

// TestPointerFieldNilSafety tests that pointer fields handle nil values correctly.
func TestPointerFieldNilSafety(t *testing.T) {
	tests := []struct {
		name        string
		createFunc  func() interface{}
		description string
	}{
		{
			name: "Config with nil Plugins",
			createFunc: func() interface{} {
				cfg := createTestConfig()
				cfg.Plugins = nil
				return cfg
			},
			description: "Config should allow nil Plugins field",
		},
		{
			name: "PathsConfig with nil Plugins path",
			createFunc: func() interface{} {
				paths := createTestPathsConfig()
				paths.Plugins = nil
				return paths
			},
			description: "PathsConfig should allow nil Plugins path",
		},
		{
			name: "LoggingConfig with nil Output",
			createFunc: func() interface{} {
				logging := createTestLoggingConfig()
				logging.Output = nil
				return logging
			},
			description: "LoggingConfig should allow nil Output",
		},
		{
			name: "ModulesConfig with all nil module configs",
			createFunc: func() interface{} {
				return ModulesConfig{
					Parser:    nil,
					Generator: nil,
					Builder:   nil,
				}
			},
			description: "ModulesConfig should allow all nil module configs",
		},
		{
			name: "ModuleConfig with nil Config map",
			createFunc: func() interface{} {
				return &ModuleConfig{
					Enabled: true,
					Config:  nil,
				}
			},
			description: "ModuleConfig should allow nil Config map",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj := tt.createFunc()
			if obj == nil {
				t.Fatalf("%s: expected non-nil object", tt.description)
			}
		})
	}
}

// ============================================================================
// YAML Tag Tests
// ============================================================================

// TestConfigYAMLTags verifies Config struct has correct yaml tags.
func TestConfigYAMLTags(t *testing.T) {
	type fieldTag struct {
		fieldName string
		yamlTag   string
	}

	tests := []fieldTag{
		{"Version", "version"},
		{"Project", "project"},
		{"Paths", "paths"},
		{"Logging", "logging"},
		{"Modules", "modules"},
		{"Plugins", "plugins,omitempty"},
	}

	cfg := Config{}
	cfgType := reflect.TypeOf(cfg)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := cfgType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			yamlTag := field.Tag.Get("yaml")
			if yamlTag != tt.yamlTag {
				t.Errorf("field %s: expected yaml tag '%s', got '%s'",
					tt.fieldName, tt.yamlTag, yamlTag)
			}
		})
	}
}

// TestProjectConfigYAMLTags verifies ProjectConfig yaml tags.
func TestProjectConfigYAMLTags(t *testing.T) {
	type fieldTag struct {
		fieldName string
		yamlTag   string
	}

	tests := []fieldTag{
		{"Name", "name"},
		{"Module", "module"},
		{"Root", "root"},
	}

	pc := ProjectConfig{}
	pcType := reflect.TypeOf(pc)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := pcType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			yamlTag := field.Tag.Get("yaml")
			if yamlTag != tt.yamlTag {
				t.Errorf("field %s: expected yaml tag '%s', got '%s'",
					tt.fieldName, tt.yamlTag, yamlTag)
			}
		})
	}
}

// TestPathsConfigYAMLTags verifies PathsConfig yaml tags.
func TestPathsConfigYAMLTags(t *testing.T) {
	type fieldTag struct {
		fieldName string
		yamlTag   string
	}

	tests := []fieldTag{
		{"Models", "models"},
		{"Generated", "generated"},
		{"Templates", "templates"},
		{"Plugins", "plugins,omitempty"},
	}

	paths := PathsConfig{}
	pathsType := reflect.TypeOf(paths)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := pathsType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			yamlTag := field.Tag.Get("yaml")
			if yamlTag != tt.yamlTag {
				t.Errorf("field %s: expected yaml tag '%s', got '%s'",
					tt.fieldName, tt.yamlTag, yamlTag)
			}
		})
	}
}

// TestLoggingConfigYAMLTags verifies LoggingConfig yaml tags.
func TestLoggingConfigYAMLTags(t *testing.T) {
	type fieldTag struct {
		fieldName string
		yamlTag   string
	}

	tests := []fieldTag{
		{"Level", "level"},
		{"Format", "format"},
		{"Output", "output,omitempty"},
	}

	logging := LoggingConfig{}
	loggingType := reflect.TypeOf(logging)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := loggingType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			yamlTag := field.Tag.Get("yaml")
			if yamlTag != tt.yamlTag {
				t.Errorf("field %s: expected yaml tag '%s', got '%s'",
					tt.fieldName, tt.yamlTag, yamlTag)
			}
		})
	}
}

// TestModulesConfigYAMLTags verifies ModulesConfig yaml tags.
func TestModulesConfigYAMLTags(t *testing.T) {
	type fieldTag struct {
		fieldName string
		yamlTag   string
	}

	tests := []fieldTag{
		{"Parser", "parser,omitempty"},
		{"Generator", "generator,omitempty"},
		{"Builder", "builder,omitempty"},
	}

	modules := ModulesConfig{}
	modulesType := reflect.TypeOf(modules)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := modulesType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			yamlTag := field.Tag.Get("yaml")
			if yamlTag != tt.yamlTag {
				t.Errorf("field %s: expected yaml tag '%s', got '%s'",
					tt.fieldName, tt.yamlTag, yamlTag)
			}
		})
	}
}

// TestModuleConfigYAMLTags verifies ModuleConfig yaml tags.
func TestModuleConfigYAMLTags(t *testing.T) {
	type fieldTag struct {
		fieldName string
		yamlTag   string
	}

	tests := []fieldTag{
		{"Enabled", "enabled"},
		{"Config", "config,omitempty"},
	}

	mc := ModuleConfig{}
	mcType := reflect.TypeOf(mc)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := mcType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			yamlTag := field.Tag.Get("yaml")
			if yamlTag != tt.yamlTag {
				t.Errorf("field %s: expected yaml tag '%s', got '%s'",
					tt.fieldName, tt.yamlTag, yamlTag)
			}
		})
	}
}

// TestPluginsConfigYAMLTags verifies PluginsConfig yaml tags.
func TestPluginsConfigYAMLTags(t *testing.T) {
	type fieldTag struct {
		fieldName string
		yamlTag   string
	}

	tests := []fieldTag{
		{"Enabled", "enabled"},
		{"Autoload", "autoload"},
	}

	plugins := PluginsConfig{}
	pluginsType := reflect.TypeOf(plugins)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := pluginsType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			yamlTag := field.Tag.Get("yaml")
			if yamlTag != tt.yamlTag {
				t.Errorf("field %s: expected yaml tag '%s', got '%s'",
					tt.fieldName, tt.yamlTag, yamlTag)
			}
		})
	}
}

// ============================================================================
// Validation Tag Tests
// ============================================================================

// TestConfigValidationTags verifies Config struct has correct validate tags.
func TestConfigValidationTags(t *testing.T) {
	type fieldValidation struct {
		fieldName   string
		validateTag string
	}

	tests := []fieldValidation{
		{"Version", "required"},
		{"Project", "required"},
		{"Paths", "required,paths_differ"},
		{"Logging", "required"},
		{"Modules", "required"},
		{"Plugins", ""}, // No validation (optional)
	}

	cfg := Config{}
	cfgType := reflect.TypeOf(cfg)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := cfgType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			validateTag := field.Tag.Get("validate")
			if validateTag != tt.validateTag {
				t.Errorf("field %s: expected validate tag '%s', got '%s'",
					tt.fieldName, tt.validateTag, validateTag)
			}
		})
	}
}

// TestProjectConfigValidationTags verifies ProjectConfig validate tags.
func TestProjectConfigValidationTags(t *testing.T) {
	type fieldValidation struct {
		fieldName   string
		validateTag string
	}

	tests := []fieldValidation{
		{"Name", "required"},
		{"Module", "required"},
		{"Root", "required"},
	}

	pc := ProjectConfig{}
	pcType := reflect.TypeOf(pc)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := pcType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			validateTag := field.Tag.Get("validate")
			if validateTag != tt.validateTag {
				t.Errorf("field %s: expected validate tag '%s', got '%s'",
					tt.fieldName, tt.validateTag, validateTag)
			}
		})
	}
}

// TestPathsConfigValidationTags verifies PathsConfig validate tags.
func TestPathsConfigValidationTags(t *testing.T) {
	type fieldValidation struct {
		fieldName   string
		validateTag string
	}

	tests := []fieldValidation{
		{"Models", "required,valid_path_format"},
		{"Generated", "required,valid_path_format"},
		{"Templates", "required,valid_path_format"},
		{"Plugins", ""}, // No validation (optional)
	}

	paths := PathsConfig{}
	pathsType := reflect.TypeOf(paths)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := pathsType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			validateTag := field.Tag.Get("validate")
			if validateTag != tt.validateTag {
				t.Errorf("field %s: expected validate tag '%s', got '%s'",
					tt.fieldName, tt.validateTag, validateTag)
			}
		})
	}
}

// TestLoggingConfigValidationTags verifies LoggingConfig validate tags.
func TestLoggingConfigValidationTags(t *testing.T) {
	type fieldValidation struct {
		fieldName   string
		validateTag string
	}

	tests := []fieldValidation{
		{"Level", "required,oneof=debug info warn error"},
		{"Format", "required,oneof=text json"},
		{"Output", "omitempty,oneof=stdout stderr"},
	}

	logging := LoggingConfig{}
	loggingType := reflect.TypeOf(logging)

	for _, tt := range tests {
		t.Run(tt.fieldName, func(t *testing.T) {
			field, found := loggingType.FieldByName(tt.fieldName)
			if !found {
				t.Fatalf("field %s not found", tt.fieldName)
			}

			validateTag := field.Tag.Get("validate")
			if validateTag != tt.validateTag {
				t.Errorf("field %s: expected validate tag '%s', got '%s'",
					tt.fieldName, tt.validateTag, validateTag)
			}
		})
	}
}

// ============================================================================
// Map Field Tests (ModuleConfig.Config)
// ============================================================================

// TestModuleConfigMapField tests the Config map field with various scenarios.
func TestModuleConfigMapField(t *testing.T) {
	tests := []struct {
		name   string
		config map[string]interface{}
	}{
		{
			name:   "nil config map",
			config: nil,
		},
		{
			name:   "empty config map",
			config: map[string]interface{}{},
		},
		{
			name: "config map with string values",
			config: map[string]interface{}{
				"key1": "value1",
				"key2": "value2",
			},
		},
		{
			name: "config map with mixed types",
			config: map[string]interface{}{
				"string": "value",
				"int":    42,
				"bool":   true,
				"float":  3.14,
			},
		},
		{
			name: "config map with nested structures",
			config: map[string]interface{}{
				"slice": []string{"a", "b", "c"},
				"map": map[string]interface{}{
					"nested_key": "nested_value",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mc := ModuleConfig{
				Enabled: true,
				Config:  tt.config,
			}

			// Verify the config map is accessible
			if tt.config != nil && mc.Config == nil {
				t.Error("Config map should not be nil when set")
			}

			if tt.config == nil && mc.Config != nil {
				t.Error("Config map should be nil when not set")
			}

			// Verify map length
			if mc.Config != nil && len(mc.Config) != len(tt.config) {
				t.Errorf("expected config map length %d, got %d",
					len(tt.config), len(mc.Config))
			}

			// Verify map values are accessible
			// Note: We only check key existence for complex types (slices, maps)
			// Direct comparison would panic for uncomparable types
			for key := range tt.config {
				if _, ok := mc.Config[key]; !ok {
					t.Errorf("expected key '%s' not found in config map", key)
				}
			}
		})
	}
}

// ============================================================================
// Documentation Tests
// ============================================================================

// TestConfigDocumentation verifies that all config structs exist and are named correctly.
func TestConfigDocumentation(t *testing.T) {
	tests := []struct {
		structName string
		structType interface{}
	}{
		{"Config", Config{}},
		{"ProjectConfig", ProjectConfig{}},
		{"PathsConfig", PathsConfig{}},
		{"LoggingConfig", LoggingConfig{}},
		{"ModulesConfig", ModulesConfig{}},
		{"ModuleConfig", ModuleConfig{}},
		{"PluginsConfig", PluginsConfig{}},
	}

	for _, tt := range tests {
		t.Run(tt.structName, func(t *testing.T) {
			typeName := reflect.TypeOf(tt.structType).Name()
			if typeName != tt.structName {
				t.Errorf("expected struct name %s, got %s",
					tt.structName, typeName)
			}
		})
	}
}

// TestStructFieldDocumentation verifies field count and structure integrity.
func TestStructFieldDocumentation(t *testing.T) {
	tests := []struct {
		structName     string
		structType     interface{}
		expectedFields int
	}{
		{"Config", Config{}, 8}, // Updated: added Apps and Database fields
		{"ProjectConfig", ProjectConfig{}, 3},
		{"PathsConfig", PathsConfig{}, 4},
		{"LoggingConfig", LoggingConfig{}, 3},
		{"ModulesConfig", ModulesConfig{}, 3},
		{"ModuleConfig", ModuleConfig{}, 2},
		{"PluginsConfig", PluginsConfig{}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.structName, func(t *testing.T) {
			structType := reflect.TypeOf(tt.structType)
			fieldCount := structType.NumField()

			if fieldCount != tt.expectedFields {
				t.Errorf("struct %s: expected %d fields, got %d",
					tt.structName, tt.expectedFields, fieldCount)
			}
		})
	}
}
