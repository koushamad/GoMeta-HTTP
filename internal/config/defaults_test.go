package config

import (
	"reflect"
	"testing"
)

// TestDefaultConfig verifies that DefaultConfig returns a complete, valid configuration
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	// Verify all top-level fields are set
	if cfg.Version == "" {
		t.Error("Version should not be empty")
	}
	if cfg.Project.Name == "" {
		t.Error("Project.Name should not be empty")
	}
	if cfg.Paths.Models == "" {
		t.Error("Paths.Models should not be empty")
	}
	if cfg.Logging.Level == "" {
		t.Error("Logging.Level should not be empty")
	}
}

// TestDefaultConfigVersion verifies the version default
func TestDefaultConfigVersion(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Version != DefaultVersion {
		t.Errorf("Expected version %q, got %q", DefaultVersion, cfg.Version)
	}
	if cfg.Version != "1.0" {
		t.Errorf("Expected version '1.0', got %q", cfg.Version)
	}
}

// TestDefaultProjectConfig verifies project configuration defaults
func TestDefaultProjectConfig(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"Name", cfg.Project.Name, DefaultProjectName},
		{"Module", cfg.Project.Module, DefaultProjectModule},
		{"Root", cfg.Project.Root, DefaultProjectRoot},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Project.%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}

	// Verify specific values
	if cfg.Project.Name != "gometa" {
		t.Errorf("Expected project name 'gometa', got %q", cfg.Project.Name)
	}
	if cfg.Project.Module != "github.com/kousha/gometa" {
		t.Errorf("Expected module 'github.com/kousha/gometa', got %q", cfg.Project.Module)
	}
	if cfg.Project.Root != "." {
		t.Errorf("Expected root '.', got %q", cfg.Project.Root)
	}
}

// TestDefaultPathsConfig verifies paths configuration defaults
func TestDefaultPathsConfig(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"Models", cfg.Paths.Models, DefaultModelsPath},
		{"Generated", cfg.Paths.Generated, DefaultGeneratedPath},
		{"Templates", cfg.Paths.Templates, DefaultTemplatesPath},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Paths.%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}

	// Verify Plugins pointer field
	if cfg.Paths.Plugins == nil {
		t.Error("Paths.Plugins should not be nil")
	} else if *cfg.Paths.Plugins != DefaultPluginsPath {
		t.Errorf("Paths.Plugins = %q, want %q", *cfg.Paths.Plugins, DefaultPluginsPath)
	}

	// Verify specific values
	if cfg.Paths.Models != "./app/models" {
		t.Errorf("Expected models path './app/models', got %q", cfg.Paths.Models)
	}
	if cfg.Paths.Generated != "./generated" {
		t.Errorf("Expected generated path './generated', got %q", cfg.Paths.Generated)
	}
	if cfg.Paths.Templates != "./templates" {
		t.Errorf("Expected templates path './templates', got %q", cfg.Paths.Templates)
	}
}

// TestDefaultLoggingConfig verifies logging configuration defaults
func TestDefaultLoggingConfig(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"Level", cfg.Logging.Level, DefaultLoggingLevel},
		{"Format", cfg.Logging.Format, DefaultLoggingFormat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("Logging.%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}

	// Verify Output pointer field
	if cfg.Logging.Output == nil {
		t.Error("Logging.Output should not be nil")
	} else if *cfg.Logging.Output != DefaultLoggingOutput {
		t.Errorf("Logging.Output = %q, want %q", *cfg.Logging.Output, DefaultLoggingOutput)
	}

	// Verify specific values
	if cfg.Logging.Level != "info" {
		t.Errorf("Expected logging level 'info', got %q", cfg.Logging.Level)
	}
	if cfg.Logging.Format != "text" {
		t.Errorf("Expected logging format 'text', got %q", cfg.Logging.Format)
	}
	if cfg.Logging.Output != nil && *cfg.Logging.Output != "stdout" {
		t.Errorf("Expected logging output 'stdout', got %q", *cfg.Logging.Output)
	}
}

// TestDefaultModulesConfig verifies modules configuration defaults
func TestDefaultModulesConfig(t *testing.T) {
	cfg := DefaultConfig()

	// Verify Parser module
	if cfg.Modules.Parser == nil {
		t.Fatal("Modules.Parser should not be nil")
	}
	if cfg.Modules.Parser.Enabled != DefaultParserEnabled {
		t.Errorf("Parser.Enabled = %v, want %v", cfg.Modules.Parser.Enabled, DefaultParserEnabled)
	}
	if !cfg.Modules.Parser.Enabled {
		t.Error("Parser module should be enabled by default")
	}
	if cfg.Modules.Parser.Config == nil {
		t.Error("Parser.Config map should not be nil")
	}

	// Verify Generator module
	if cfg.Modules.Generator == nil {
		t.Fatal("Modules.Generator should not be nil")
	}
	if cfg.Modules.Generator.Enabled != DefaultGeneratorEnabled {
		t.Errorf("Generator.Enabled = %v, want %v", cfg.Modules.Generator.Enabled, DefaultGeneratorEnabled)
	}
	if !cfg.Modules.Generator.Enabled {
		t.Error("Generator module should be enabled by default")
	}
	if cfg.Modules.Generator.Config == nil {
		t.Error("Generator.Config map should not be nil")
	}

	// Verify Builder module
	if cfg.Modules.Builder == nil {
		t.Fatal("Modules.Builder should not be nil")
	}
	if cfg.Modules.Builder.Enabled != DefaultBuilderEnabled {
		t.Errorf("Builder.Enabled = %v, want %v", cfg.Modules.Builder.Enabled, DefaultBuilderEnabled)
	}
	if cfg.Modules.Builder.Enabled {
		t.Error("Builder module should be disabled by default")
	}
	if cfg.Modules.Builder.Config == nil {
		t.Error("Builder.Config map should not be nil")
	}
}

// TestDefaultPluginsConfig verifies plugins configuration defaults
func TestDefaultPluginsConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Plugins == nil {
		t.Fatal("Plugins should not be nil")
	}

	if cfg.Plugins.Enabled != DefaultPluginsEnabled {
		t.Errorf("Plugins.Enabled = %v, want %v", cfg.Plugins.Enabled, DefaultPluginsEnabled)
	}
	if cfg.Plugins.Enabled {
		t.Error("Plugins should be disabled by default")
	}

	if cfg.Plugins.Autoload != DefaultPluginsAutoload {
		t.Errorf("Plugins.Autoload = %v, want %v", cfg.Plugins.Autoload, DefaultPluginsAutoload)
	}
	if cfg.Plugins.Autoload {
		t.Error("Plugins autoload should be disabled by default")
	}
}

// TestDefaultConfigUsesAllConstants verifies all constants are used
func TestDefaultConfigUsesAllConstants(t *testing.T) {
	cfg := DefaultConfig()

	// This test ensures we don't have unused constants
	constantsUsed := map[string]bool{
		"Version":              cfg.Version == DefaultVersion,
		"ProjectName":          cfg.Project.Name == DefaultProjectName,
		"ProjectModule":        cfg.Project.Module == DefaultProjectModule,
		"ProjectRoot":          cfg.Project.Root == DefaultProjectRoot,
		"ModelsPath":           cfg.Paths.Models == DefaultModelsPath,
		"GeneratedPath":        cfg.Paths.Generated == DefaultGeneratedPath,
		"TemplatesPath":        cfg.Paths.Templates == DefaultTemplatesPath,
		"PluginsPath":          cfg.Paths.Plugins != nil && *cfg.Paths.Plugins == DefaultPluginsPath,
		"LoggingLevel":         cfg.Logging.Level == DefaultLoggingLevel,
		"LoggingFormat":        cfg.Logging.Format == DefaultLoggingFormat,
		"LoggingOutput":        cfg.Logging.Output != nil && *cfg.Logging.Output == DefaultLoggingOutput,
		"ParserEnabled":        cfg.Modules.Parser.Enabled == DefaultParserEnabled,
		"GeneratorEnabled":     cfg.Modules.Generator.Enabled == DefaultGeneratorEnabled,
		"BuilderEnabled":       cfg.Modules.Builder.Enabled == DefaultBuilderEnabled,
		"PluginsEnabled":       cfg.Plugins.Enabled == DefaultPluginsEnabled,
		"PluginsAutoload":      cfg.Plugins.Autoload == DefaultPluginsAutoload,
	}

	for name, used := range constantsUsed {
		if !used {
			t.Errorf("Constant for %s not used correctly in DefaultConfig()", name)
		}
	}
}

// TestDefaultConfigAllRequiredFieldsSet verifies all required fields are populated
func TestDefaultConfigAllRequiredFieldsSet(t *testing.T) {
	cfg := DefaultConfig()

	requiredFields := []struct {
		name  string
		value interface{}
	}{
		{"Version", cfg.Version},
		{"Project.Name", cfg.Project.Name},
		{"Project.Module", cfg.Project.Module},
		{"Project.Root", cfg.Project.Root},
		{"Paths.Models", cfg.Paths.Models},
		{"Paths.Generated", cfg.Paths.Generated},
		{"Paths.Templates", cfg.Paths.Templates},
		{"Logging.Level", cfg.Logging.Level},
		{"Logging.Format", cfg.Logging.Format},
	}

	for _, field := range requiredFields {
		if field.value == "" {
			t.Errorf("Required field %s is empty", field.name)
		}
	}
}

// TestDefaultConfigPointerFieldsNonNil verifies pointer fields are properly initialized
func TestDefaultConfigPointerFieldsNonNil(t *testing.T) {
	cfg := DefaultConfig()

	pointerFields := []struct {
		name  string
		value interface{}
	}{
		{"Paths.Plugins", cfg.Paths.Plugins},
		{"Logging.Output", cfg.Logging.Output},
		{"Modules.Parser", cfg.Modules.Parser},
		{"Modules.Generator", cfg.Modules.Generator},
		{"Modules.Builder", cfg.Modules.Builder},
		{"Plugins", cfg.Plugins},
	}

	for _, field := range pointerFields {
		if field.value == nil {
			t.Errorf("Pointer field %s should not be nil", field.name)
		}
	}
}

// TestDefaultConfigModuleMapsInitialized verifies module config maps are initialized (not nil)
func TestDefaultConfigModuleMapsInitialized(t *testing.T) {
	cfg := DefaultConfig()

	moduleMaps := []struct {
		name      string
		configMap map[string]interface{}
	}{
		{"Modules.Parser.Config", cfg.Modules.Parser.Config},
		{"Modules.Generator.Config", cfg.Modules.Generator.Config},
		{"Modules.Builder.Config", cfg.Modules.Builder.Config},
	}

	for _, field := range moduleMaps {
		if field.configMap == nil {
			t.Errorf("Module config map %s should not be nil", field.name)
		}
		// Verify it's initialized as empty map, not nil
		if len(field.configMap) != 0 {
			t.Errorf("Module config map %s should be empty by default, got %d entries", field.name, len(field.configMap))
		}
	}
}

// TestSetViperDefaultsMatchesDefaultConfig is the CRITICAL test that ensures
// Viper defaults match struct defaults exactly. If these don't match, users
// will get inconsistent configuration between file-based and programmatic usage.
func TestSetViperDefaultsMatchesDefaultConfig(t *testing.T) {
	// Create struct defaults
	structCfg := DefaultConfig()

	// Create a mock Viper-like object
	viperDefaults := make(map[string]interface{})
	mockViper := &mockViperSetter{defaults: viperDefaults}

	// Apply Viper defaults
	setViperDefaults(mockViper)

	// Verify every field matches
	tests := []struct {
		name     string
		viperKey string
		expected interface{}
	}{
		{"version", "version", structCfg.Version},
		{"project.name", "project.name", structCfg.Project.Name},
		{"project.module", "project.module", structCfg.Project.Module},
		{"project.root", "project.root", structCfg.Project.Root},
		{"paths.models", "paths.models", structCfg.Paths.Models},
		{"paths.generated", "paths.generated", structCfg.Paths.Generated},
		{"paths.templates", "paths.templates", structCfg.Paths.Templates},
		{"paths.plugins", "paths.plugins", *structCfg.Paths.Plugins},
		{"logging.level", "logging.level", structCfg.Logging.Level},
		{"logging.format", "logging.format", structCfg.Logging.Format},
		{"logging.output", "logging.output", *structCfg.Logging.Output},
		{"modules.parser.enabled", "modules.parser.enabled", structCfg.Modules.Parser.Enabled},
		{"modules.generator.enabled", "modules.generator.enabled", structCfg.Modules.Generator.Enabled},
		{"modules.builder.enabled", "modules.builder.enabled", structCfg.Modules.Builder.Enabled},
		{"plugins.enabled", "plugins.enabled", structCfg.Plugins.Enabled},
		{"plugins.autoload", "plugins.autoload", structCfg.Plugins.Autoload},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := viperDefaults[tt.viperKey]
			if !ok {
				t.Fatalf("Viper default for %q not set", tt.viperKey)
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Viper default for %q = %v (%T), want %v (%T)",
					tt.viperKey, got, got, tt.expected, tt.expected)
			}
		})
	}
}

// TestDefaultConfigConsistency verifies that multiple calls return equivalent configs
func TestDefaultConfigConsistency(t *testing.T) {
	cfg1 := DefaultConfig()
	cfg2 := DefaultConfig()

	// They should be equal in value, but different pointers
	if cfg1 == cfg2 {
		t.Error("DefaultConfig() should return new instances, not the same pointer")
	}

	// But values should be identical
	if !reflect.DeepEqual(cfg1, cfg2) {
		t.Error("Multiple calls to DefaultConfig() should return identical values")
	}
}

// TestDefaultConfigIsValidProductionConfig verifies defaults are production-ready
func TestDefaultConfigIsValidProductionConfig(t *testing.T) {
	cfg := DefaultConfig()

	// Core modules should be enabled
	if !cfg.Modules.Parser.Enabled {
		t.Error("Parser should be enabled for production")
	}
	if !cfg.Modules.Generator.Enabled {
		t.Error("Generator should be enabled for production")
	}

	// Optional modules should be disabled (users opt-in)
	if cfg.Modules.Builder.Enabled {
		t.Error("Builder should be disabled by default (opt-in feature)")
	}
	if cfg.Plugins.Enabled {
		t.Error("Plugins should be disabled by default (opt-in feature)")
	}

	// Logging should be reasonable for production
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[cfg.Logging.Level] {
		t.Errorf("Logging level %q is not valid", cfg.Logging.Level)
	}

	validFormats := map[string]bool{"text": true, "json": true}
	if !validFormats[cfg.Logging.Format] {
		t.Errorf("Logging format %q is not valid", cfg.Logging.Format)
	}
}

// TestConstants verifies all constants have expected values
func TestConstants(t *testing.T) {
	tests := []struct {
		name     string
		got      interface{}
		expected interface{}
	}{
		{"DefaultVersion", DefaultVersion, "1.0"},
		{"DefaultProjectName", DefaultProjectName, "gometa"},
		{"DefaultProjectModule", DefaultProjectModule, "github.com/kousha/gometa"},
		{"DefaultProjectRoot", DefaultProjectRoot, "."},
		{"DefaultModelsPath", DefaultModelsPath, "./app/models"},
		{"DefaultGeneratedPath", DefaultGeneratedPath, "./generated"},
		{"DefaultTemplatesPath", DefaultTemplatesPath, "./templates"},
		{"DefaultPluginsPath", DefaultPluginsPath, "./plugins"},
		{"DefaultLoggingLevel", DefaultLoggingLevel, "info"},
		{"DefaultLoggingFormat", DefaultLoggingFormat, "text"},
		{"DefaultLoggingOutput", DefaultLoggingOutput, "stdout"},
		{"DefaultParserEnabled", DefaultParserEnabled, true},
		{"DefaultGeneratorEnabled", DefaultGeneratorEnabled, true},
		{"DefaultBuilderEnabled", DefaultBuilderEnabled, false},
		{"DefaultPluginsEnabled", DefaultPluginsEnabled, false},
		{"DefaultPluginsAutoload", DefaultPluginsAutoload, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !reflect.DeepEqual(tt.got, tt.expected) {
				t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.expected)
			}
		})
	}
}

// BenchmarkDefaultConfig benchmarks DefaultConfig creation performance
func BenchmarkDefaultConfig(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = DefaultConfig()
	}
}

// mockViperSetter is a mock implementation of Viper's SetDefault interface
// Used for testing setViperDefaults without requiring actual Viper instance
type mockViperSetter struct {
	defaults map[string]interface{}
}

func (m *mockViperSetter) SetDefault(key string, value interface{}) {
	m.defaults[key] = value
}
