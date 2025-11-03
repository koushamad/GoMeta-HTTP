package commandreg

import (
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Framework != FrameworkCobra {
		t.Errorf("expected framework %s, got %s", FrameworkCobra, cfg.Framework)
	}

	if cfg.OutputDir == "" {
		t.Error("expected non-empty output directory")
	}

	if cfg.PackageName == "" {
		t.Error("expected non-empty package name")
	}

	if !cfg.EnableFormatting {
		t.Error("expected formatting to be enabled by default")
	}

	if !cfg.EnableValidation {
		t.Error("expected validation to be enabled by default")
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		expectErr bool
	}{
		{
			name:      "valid default config",
			config:    DefaultConfig(),
			expectErr: false,
		},
		{
			name: "valid cobra config",
			config: &Config{
				Framework:   FrameworkCobra,
				OutputDir:   "output",
				PackageName: "commands",
			},
			expectErr: false,
		},
		{
			name: "invalid framework",
			config: &Config{
				Framework:   "invalid",
				OutputDir:   "output",
				PackageName: "commands",
			},
			expectErr: true,
		},
		{
			name: "empty output dir",
			config: &Config{
				Framework:   FrameworkCobra,
				OutputDir:   "",
				PackageName: "commands",
			},
			expectErr: true,
		},
		{
			name: "empty package name",
			config: &Config{
				Framework:   FrameworkCobra,
				OutputDir:   "output",
				PackageName: "",
			},
			expectErr: true,
		},
		{
			name: "urfave framework",
			config: &Config{
				Framework:   FrameworkUrfave,
				OutputDir:   "output",
				PackageName: "commands",
			},
			expectErr: false,
		},
		{
			name: "kingpin framework",
			config: &Config{
				Framework:   FrameworkKingpin,
				OutputDir:   "output",
				PackageName: "commands",
			},
			expectErr: false,
		},
		{
			name: "generic framework",
			config: &Config{
				Framework:   FrameworkGeneric,
				OutputDir:   "output",
				PackageName: "commands",
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.expectErr && err == nil {
				t.Error("expected error but got nil")
			}

			if !tt.expectErr && err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}
