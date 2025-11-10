package cli

import (
	"testing"
)

func TestDefaultCLIConfig(t *testing.T) {
	config := DefaultCLIConfig()

	if config == nil {
		t.Fatal("DefaultCLIConfig returned nil")
	}

	if config.Framework != FrameworkCobra {
		t.Errorf("Framework = %s, want %s", config.Framework, FrameworkCobra)
	}

	if config.OutputFormat != OutputJSON {
		t.Errorf("OutputFormat = %s, want %s", config.OutputFormat, OutputJSON)
	}

	if !config.GenerateHelp {
		t.Error("GenerateHelp should be true")
	}

	if !config.GenerateCompletion {
		t.Error("GenerateCompletion should be true")
	}

	if config.DefaultFlagPrefix != "--" {
		t.Errorf("DefaultFlagPrefix = %s, want --", config.DefaultFlagPrefix)
	}

	if !config.EnableEnvVars {
		t.Error("EnableEnvVars should be true")
	}

	if !config.EnableValidation {
		t.Error("EnableValidation should be true")
	}

	if config.StrictMode {
		t.Error("StrictMode should be false")
	}
}

func TestCLIConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *CLIConfig
		wantErr bool
	}{
		{
			name:    "valid default config",
			config:  DefaultCLIConfig(),
			wantErr: false,
		},
		{
			name: "valid cobra config",
			config: &CLIConfig{
				Framework:          FrameworkCobra,
				OutputFormat:       OutputJSON,
				GenerateHelp:       true,
				GenerateCompletion: true,
				DefaultFlagPrefix:  "--",
				EnableEnvVars:      true,
				EnableValidation:   true,
				StrictMode:         false,
			},
			wantErr: false,
		},
		{
			name: "unsupported framework (urfave)",
			config: &CLIConfig{
				Framework:          "urfave", // No longer supported
				OutputFormat:       OutputYAML,
				GenerateHelp:       false,
				GenerateCompletion: false,
				DefaultFlagPrefix:  "-",
				EnableEnvVars:      false,
				EnableValidation:   false,
				StrictMode:         true,
			},
			wantErr: true, // Should fail - only Cobra is supported
		},
		{
			name: "invalid framework",
			config: &CLIConfig{
				Framework:         "invalid",
				OutputFormat:      OutputJSON,
				DefaultFlagPrefix: "--",
			},
			wantErr: true,
		},
		{
			name: "invalid output format",
			config: &CLIConfig{
				Framework:         FrameworkCobra,
				OutputFormat:      "invalid",
				DefaultFlagPrefix: "--",
			},
			wantErr: true,
		},
		{
			name: "empty flag prefix",
			config: &CLIConfig{
				Framework:         FrameworkCobra,
				OutputFormat:      OutputJSON,
				DefaultFlagPrefix: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCLIFramework(t *testing.T) {
	tests := []struct {
		name      string
		framework CLIFramework
		wantErr   bool
	}{
		{
			name:      "cobra (supported)",
			framework: FrameworkCobra,
			wantErr:   false,
		},
		{
			name:      "urfave (not supported)",
			framework: "urfave",
			wantErr:   true,
		},
		{
			name:      "kingpin (not supported)",
			framework: "kingpin",
			wantErr:   true,
		},
		{
			name:      "generic (not supported)",
			framework: "generic",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &CLIConfig{
				Framework:         tt.framework,
				OutputFormat:      OutputJSON,
				DefaultFlagPrefix: "--",
			}

			err := config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestOutputFormat(t *testing.T) {
	formats := []OutputFormat{
		OutputJSON,
		OutputYAML,
		OutputTOML,
	}

	for _, format := range formats {
		config := &CLIConfig{
			Framework:         FrameworkCobra,
			OutputFormat:      format,
			DefaultFlagPrefix: "--",
		}

		if err := config.Validate(); err != nil {
			t.Errorf("Validate() failed for format %s: %v", format, err)
		}
	}
}

func TestCLIConfig_CustomSettings(t *testing.T) {
	config := &CLIConfig{
		Framework:          FrameworkCobra, // Only Cobra is supported
		OutputFormat:       OutputTOML,
		GenerateHelp:       false,
		GenerateCompletion: false,
		DefaultFlagPrefix:  "-",
		EnableEnvVars:      false,
		EnableValidation:   false,
		StrictMode:         true,
	}

	if err := config.Validate(); err != nil {
		t.Errorf("Validate() failed for custom config: %v", err)
	}

	if config.Framework != FrameworkCobra {
		t.Errorf("Framework = %s, want %s", config.Framework, FrameworkCobra)
	}

	if config.OutputFormat != OutputTOML {
		t.Errorf("OutputFormat = %s, want %s", config.OutputFormat, OutputTOML)
	}

	if config.StrictMode != true {
		t.Error("StrictMode should be true")
	}
}
