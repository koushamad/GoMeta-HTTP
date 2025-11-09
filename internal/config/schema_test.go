package config

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Test helper functions

// invalidLogLevel returns a config with invalid log level
func invalidLogLevel() *Config {
	cfg := DefaultConfig()
	cfg.Logging.Level = "trace"
	return cfg
}

// invalidLogFormat returns a config with invalid log format
func invalidLogFormat() *Config {
	cfg := DefaultConfig()
	cfg.Logging.Format = "xml"
	return cfg
}

// overlappingPaths returns a config with overlapping paths
func overlappingPaths() *Config {
	cfg := DefaultConfig()
	cfg.Paths.Models = "./app"
	cfg.Paths.Generated = "./app"
	return cfg
}

// TestValidate tests the main Validate() function
func TestValidate(t *testing.T) {
	// Create required directories for validation
	os.MkdirAll("./templates", 0755)
	os.MkdirAll("./plugins", 0755)
	os.MkdirAll("./app/models", 0755)
	os.MkdirAll("./generated", 0755)

	tests := []struct {
		name        string
		config      *Config
		wantErr     bool
		errContains string
	}{
		{
			name:    "valid config",
			config:  DefaultConfig(),
			wantErr: false,
		},
		{
			name:        "invalid log level",
			config:      invalidLogLevel(),
			wantErr:     true,
			errContains: "logging.level",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("Validate() error = %v, want error containing %s", err, tt.errContains)
			}
		})
	}
}

// TestValidateNilConfig tests nil pointer handling
func TestValidateNilConfig(t *testing.T) {
	err := Validate(nil)
	if err == nil {
		t.Fatal("Validate(nil) should return error")
	}
	if !strings.Contains(err.Error(), "cannot be nil") {
		t.Errorf("expected 'cannot be nil' error, got: %v", err)
	}
}

// TestValidateRequiredFields tests required field validation
func TestValidateRequiredFields(t *testing.T) {
	tests := []struct {
		name      string
		modify    func(*Config)
		wantErr   bool
		fieldName string
	}{
		{
			name:      "missing version",
			modify:    func(c *Config) { c.Version = "" },
			wantErr:   true,
			fieldName: "version",
		},
		{
			name:      "missing project name",
			modify:    func(c *Config) { c.Project.Name = "" },
			wantErr:   true,
			fieldName: "project.name",
		},
		{
			name:      "missing project module",
			modify:    func(c *Config) { c.Project.Module = "" },
			wantErr:   true,
			fieldName: "project.module",
		},
		{
			name:      "missing project root",
			modify:    func(c *Config) { c.Project.Root = "" },
			wantErr:   true,
			fieldName: "project.root",
		},
		{
			name:      "missing paths models",
			modify:    func(c *Config) { c.Paths.Models = "" },
			wantErr:   true,
			fieldName: "paths.models",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tt.modify(cfg)
			err := Validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), tt.fieldName) {
				t.Errorf("error should mention field %s, got: %v", tt.fieldName, err)
			}
		})
	}
}

// TestValidateLogLevel tests log level validation
func TestValidateLogLevel(t *testing.T) {
	tests := []struct {
		name    string
		level   string
		wantErr bool
	}{
		{name: "debug level", level: "debug", wantErr: false},
		{name: "info level", level: "info", wantErr: false},
		{name: "warn level", level: "warn", wantErr: false},
		{name: "error level", level: "error", wantErr: false},
		{name: "invalid trace", level: "trace", wantErr: true},
		{name: "invalid uppercase", level: "DEBUG", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.Logging.Level = tt.level
			err := Validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("level=%s, error=%v, wantErr=%v", tt.level, err, tt.wantErr)
			}
		})
	}
}

// TestValidateLogFormat tests log format validation
func TestValidateLogFormat(t *testing.T) {
	tests := []struct {
		name    string
		format  string
		wantErr bool
	}{
		{name: "text format", format: "text", wantErr: false},
		{name: "json format", format: "json", wantErr: false},
		{name: "invalid xml", format: "xml", wantErr: true},
		{name: "empty format", format: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.Logging.Format = tt.format
			err := Validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("format=%s, error=%v, wantErr=%v", tt.format, err, tt.wantErr)
			}
		})
	}
}

// TestValidatePaths tests path validation
func TestValidatePaths(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "relative path", path: "./app/models", wantErr: false},
		{name: "absolute path", path: "/usr/local/gometa", wantErr: false},
		{name: "dot path", path: ".", wantErr: false},
		{name: "nested path", path: "./a/b/c/d", wantErr: false},
		{name: "empty path", path: "", wantErr: true},
		{name: "null byte", path: "./app\x00models", wantErr: true},
		{name: "tab character", path: "./app\tmodels", wantErr: true},
		{name: "newline", path: "./app\nmodels", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.Paths.Models = tt.path
			err := Validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("path=%q, error=%v, wantErr=%v", tt.path, err, tt.wantErr)
			}
		})
	}
}

// TestValidatePathsDiffer tests paths don't overlap
func TestValidatePathsDiffer(t *testing.T) {
	tests := []struct {
		name      string
		models    string
		generated string
		wantErr   bool
	}{
		{
			name:      "different paths",
			models:    "./app/models",
			generated: "./generated",
			wantErr:   false,
		},
		{
			name:      "same paths",
			models:    "./app/models",
			generated: "./app/models",
			wantErr:   true,
		},
		{
			name:      "normalized same",
			models:    "./app",
			generated: "app",
			wantErr:   true,
		},
		{
			name:      "different absolute",
			models:    "/app/models",
			generated: "/generated",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.Paths.Models = tt.models
			cfg.Paths.Generated = tt.generated
			err := Validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("models=%s, generated=%s, error=%v, wantErr=%v",
					tt.models, tt.generated, err, tt.wantErr)
			}
		})
	}
}

// TestValidatePathFormat tests path format validation in isolation
func TestValidatePathFormat(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "valid relative", path: "./models", wantErr: false},
		{name: "valid absolute", path: "/usr/local", wantErr: false},
		{name: "valid dot", path: ".", wantErr: false},
		{name: "valid nested", path: "./a/b/c", wantErr: false},
		{name: "windows path", path: "C:\\Users\\test", wantErr: false},
		{name: "empty", path: "", wantErr: true},
		{name: "null byte", path: "test\x00path", wantErr: true},
		{name: "tab", path: "test\tpath", wantErr: true},
		{name: "newline", path: "test\npath", wantErr: true},
		{name: "carriage return", path: "test\rpath", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			cfg.Paths.Models = tt.path
			err := Validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("path=%q, error=%v, wantErr=%v", tt.path, err, tt.wantErr)
			}
		})
	}
}

// TestFormatValidationError tests error formatting
func TestFormatValidationError(t *testing.T) {
	tests := []struct {
		name         string
		config       *Config
		wantContains []string
	}{
		{
			name: "single error",
			config: func() *Config {
				cfg := DefaultConfig()
				cfg.Logging.Level = "invalid"
				return cfg
			}(),
			wantContains: []string{
				"configuration validation failed",
				"logging.level",
				"suggestion:",
			},
		},
		{
			name: "multiple errors",
			config: func() *Config {
				cfg := DefaultConfig()
				cfg.Logging.Level = "invalid"
				cfg.Logging.Format = "invalid"
				return cfg
			}(),
			wantContains: []string{
				"logging.level",
				"logging.format",
				"suggestion:",
			},
		},
		{
			name: "paths differ error",
			config: func() *Config {
				cfg := DefaultConfig()
				cfg.Paths.Models = "./app"
				cfg.Paths.Generated = "./app"
				return cfg
			}(),
			wantContains: []string{
				"paths",
				"paths_differ",
				"suggestion:",
			},
		},
		{
			name: "invalid path format",
			config: func() *Config {
				cfg := DefaultConfig()
				cfg.Paths.Models = ""
				return cfg
			}(),
			wantContains: []string{
				"paths.models",
				"suggestion:",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.config)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			errMsg := err.Error()
			for _, want := range tt.wantContains {
				if !strings.Contains(errMsg, want) {
					t.Errorf("error missing %q, got: %v", want, errMsg)
				}
			}
		})
	}
}

// TestSuggestFix tests suggestion generation
func TestSuggestFix(t *testing.T) {
	tests := []struct {
		field string
		value string
		tag   string
		want  string
	}{
		{
			field: "version",
			value: "",
			tag:   "required",
			want:  "required",
		},
		{
			field: "logging.level",
			value: "trace",
			tag:   "oneof",
			want:  "debug, info, warn, error",
		},
		{
			field: "logging.format",
			value: "xml",
			tag:   "oneof",
			want:  "text, json",
		},
		{
			field: "logging.output",
			value: "file",
			tag:   "oneof",
			want:  "stdout, stderr",
		},
		{
			field: "paths",
			value: "",
			tag:   "paths_differ",
			want:  "generated",
		},
		{
			field: "paths.models",
			value: "",
			tag:   "valid_path_format",
			want:  "valid directory path",
		},
		{
			field: "unknown",
			value: "",
			tag:   "unknown_tag",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.field+"_"+tt.tag, func(t *testing.T) {
			suggestion := suggestFix(tt.field, tt.value, tt.tag)
			if tt.want == "" {
				if suggestion != "" {
					t.Errorf("expected empty suggestion for unknown tag, got: %s", suggestion)
				}
			} else {
				if !strings.Contains(suggestion, tt.want) {
					t.Errorf("suggestion should contain %q, got: %s", tt.want, suggestion)
				}
			}
		})
	}
}

// TestFieldPath tests field path conversion
func TestFieldPath(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		wantField string
	}{
		{
			name: "top level field",
			config: func() *Config {
				cfg := DefaultConfig()
				cfg.Version = ""
				return cfg
			}(),
			wantField: "version",
		},
		{
			name: "nested field",
			config: func() *Config {
				cfg := DefaultConfig()
				cfg.Logging.Level = "invalid"
				return cfg
			}(),
			wantField: "logging.level",
		},
		{
			name: "deep nested field",
			config: func() *Config {
				cfg := DefaultConfig()
				cfg.Paths.Models = ""
				return cfg
			}(),
			wantField: "paths.models",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.config)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantField) {
				t.Errorf("error should contain field path %q, got: %v", tt.wantField, err)
			}
		})
	}
}

// TestValidateConcurrent tests thread safety
func TestValidateConcurrent(t *testing.T) {
	cfg := DefaultConfig()

	// Run 100 concurrent validations
	const n = 100
	var wg sync.WaitGroup
	wg.Add(n)
	errors := make(chan error, n)

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			errors <- Validate(cfg)
		}()
	}

	wg.Wait()
	close(errors)

	// Collect results
	errorCount := 0
	for err := range errors {
		if err != nil {
			t.Errorf("concurrent validation failed: %v", err)
			errorCount++
		}
	}

	if errorCount > 0 {
		t.Errorf("expected 0 errors from concurrent validation, got %d", errorCount)
	}
}

// TestValidateIntegration tests validation in Load() pipeline
func TestValidateIntegration(t *testing.T) {
	tests := []struct {
		name        string
		yamlContent string
		wantErr     bool
		errContains string
	}{
		{
			name: "valid config file",
			yamlContent: `version: "1.0"
project:
  name: "test"
  module: "github.com/test/test"
  root: "."
paths:
  models: "./models"
  generated: "./generated"
  templates: "./templates"
logging:
  level: "info"
  format: "text"
modules:
  parser:
    enabled: true
  generator:
    enabled: true
  builder:
    enabled: false
`,
			wantErr: false,
		},
		{
			name: "invalid log level in file",
			yamlContent: `version: "1.0"
project:
  name: "test"
  module: "github.com/test/test"
  root: "."
paths:
  models: "./models"
  generated: "./generated"
  templates: "./templates"
logging:
  level: "trace"
  format: "text"
modules:
  parser:
    enabled: true
`,
			wantErr:     true,
			errContains: "logging.level",
		},
		{
			name: "overlapping paths in file",
			yamlContent: `version: "1.0"
project:
  name: "test"
  module: "github.com/test/test"
  root: "."
paths:
  models: "./app"
  generated: "./app"
  templates: "./templates"
logging:
  level: "info"
  format: "text"
modules:
  parser:
    enabled: true
`,
			wantErr:     true,
			errContains: "paths_differ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp config file
			tmpDir := t.TempDir()
			configPath := filepath.Join(tmpDir, "gometa.yaml")
			if err := os.WriteFile(configPath, []byte(tt.yamlContent), 0644); err != nil {
				t.Fatalf("failed to write config: %v", err)
			}

			// Load config (should trigger validation)
			_, err := Load(configPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), tt.errContains) {
				t.Errorf("error should contain %q, got: %v", tt.errContains, err)
			}
		})
	}
}

// BenchmarkValidate measures validation performance for valid config
func BenchmarkValidate(b *testing.B) {
	cfg := DefaultConfig()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Validate(cfg)
	}
}

// BenchmarkValidateInvalid measures validation performance for invalid config
func BenchmarkValidateInvalid(b *testing.B) {
	cfg := DefaultConfig()
	cfg.Logging.Level = "invalid"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Validate(cfg)
	}
}
