package compiler

import (
	"runtime"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	if len(config.Targets) != 1 {
		t.Errorf("Targets length = %d, want 1", len(config.Targets))
	}

	if config.Targets[0].OS != runtime.GOOS {
		t.Errorf("Default OS = %s, want %s", config.Targets[0].OS, runtime.GOOS)
	}

	if config.Targets[0].Arch != runtime.GOARCH {
		t.Errorf("Default Arch = %s, want %s", config.Targets[0].Arch, runtime.GOARCH)
	}

	if config.OutputDir == "" {
		t.Error("OutputDir is empty")
	}

	if config.Version == "" {
		t.Error("Version is empty")
	}

	if config.Parallel != runtime.NumCPU() {
		t.Errorf("Parallel = %d, want %d", config.Parallel, runtime.NumCPU())
	}
}

func TestCompilerConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *CompilerConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: &CompilerConfig{
				Targets: []PlatformTarget{
					{OS: "linux", Arch: "amd64"},
				},
				MainPackages: []string{"."},
				OutputDir:    "dist",
				Parallel:     2,
				Timeout:      60,
			},
			wantErr: false,
		},
		{
			name: "empty targets",
			config: &CompilerConfig{
				Targets:      []PlatformTarget{},
				MainPackages: []string{"."},
				OutputDir:    "dist",
			},
			wantErr: true,
		},
		{
			name: "empty main packages",
			config: &CompilerConfig{
				Targets: []PlatformTarget{
					{OS: "linux", Arch: "amd64"},
				},
				MainPackages: []string{},
				OutputDir:    "dist",
			},
			wantErr: true,
		},
		{
			name: "empty output directory",
			config: &CompilerConfig{
				Targets: []PlatformTarget{
					{OS: "linux", Arch: "amd64"},
				},
				MainPackages: []string{"."},
				OutputDir:    "",
			},
			wantErr: true,
		},
		{
			name: "invalid OS",
			config: &CompilerConfig{
				Targets: []PlatformTarget{
					{OS: "invalid", Arch: "amd64"},
				},
				MainPackages: []string{"."},
				OutputDir:    "dist",
			},
			wantErr: true,
		},
		{
			name: "invalid architecture",
			config: &CompilerConfig{
				Targets: []PlatformTarget{
					{OS: "linux", Arch: "invalid"},
				},
				MainPackages: []string{"."},
				OutputDir:    "dist",
			},
			wantErr: true,
		},
		{
			name: "negative parallel",
			config: &CompilerConfig{
				Targets: []PlatformTarget{
					{OS: "linux", Arch: "amd64"},
				},
				MainPackages: []string{"."},
				OutputDir:    "dist",
				Parallel:     -1,
			},
			wantErr: true,
		},
		{
			name: "negative timeout",
			config: &CompilerConfig{
				Targets: []PlatformTarget{
					{OS: "linux", Arch: "amd64"},
				},
				MainPackages: []string{"."},
				OutputDir:    "dist",
				Timeout:      -1,
			},
			wantErr: true,
		},
		{
			name: "zero parallel (should be set to NumCPU)",
			config: &CompilerConfig{
				Targets: []PlatformTarget{
					{OS: "linux", Arch: "amd64"},
				},
				MainPackages: []string{"."},
				OutputDir:    "dist",
				Parallel:     0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			// If parallel was 0, it should be set to NumCPU
			if !tt.wantErr && tt.name == "zero parallel (should be set to NumCPU)" {
				if tt.config.Parallel != runtime.NumCPU() {
					t.Errorf("Parallel = %d, want %d", tt.config.Parallel, runtime.NumCPU())
				}
			}
		})
	}
}

func TestCompilerConfig_AddTarget(t *testing.T) {
	config := DefaultConfig()
	initialLen := len(config.Targets)

	config.AddTarget("linux", "amd64")

	if len(config.Targets) != initialLen+1 {
		t.Errorf("Targets length = %d, want %d", len(config.Targets), initialLen+1)
	}

	added := config.Targets[len(config.Targets)-1]
	if added.OS != "linux" || added.Arch != "amd64" {
		t.Errorf("Added target = %s/%s, want linux/amd64", added.OS, added.Arch)
	}
}

func TestCompilerConfig_AddTargetWithName(t *testing.T) {
	config := DefaultConfig()
	config.AddTargetWithName("windows", "amd64", "myapp.exe")

	added := config.Targets[len(config.Targets)-1]
	if added.OutputName != "myapp.exe" {
		t.Errorf("OutputName = %s, want myapp.exe", added.OutputName)
	}
}

func TestCompilerConfig_SetVersion(t *testing.T) {
	config := DefaultConfig()
	config.SetVersion("2.0.0")

	if config.Version != "2.0.0" {
		t.Errorf("Version = %s, want 2.0.0", config.Version)
	}
}

func TestCompilerConfig_AddBuildFlag(t *testing.T) {
	config := DefaultConfig()
	initialLen := len(config.BuildFlags)

	config.AddBuildFlag("-v")

	if len(config.BuildFlags) != initialLen+1 {
		t.Errorf("BuildFlags length = %d, want %d", len(config.BuildFlags), initialLen+1)
	}

	if config.BuildFlags[len(config.BuildFlags)-1] != "-v" {
		t.Error("Build flag not added correctly")
	}
}

func TestCompilerConfig_AddLDFlag(t *testing.T) {
	config := DefaultConfig()
	config.AddLDFlag("-s")

	if len(config.LDFlags) == 0 {
		t.Error("LDFlag not added")
	}

	if config.LDFlags[len(config.LDFlags)-1] != "-s" {
		t.Error("LDFlag not added correctly")
	}
}

func TestCompilerConfig_AddBuildTag(t *testing.T) {
	config := DefaultConfig()
	config.AddBuildTag("production")

	if len(config.BuildTags) == 0 {
		t.Error("BuildTag not added")
	}

	if config.BuildTags[len(config.BuildTags)-1] != "production" {
		t.Error("BuildTag not added correctly")
	}
}

func TestPlatformTarget_String(t *testing.T) {
	target := PlatformTarget{
		OS:   "linux",
		Arch: "amd64",
	}

	if got := target.String(); got != "linux/amd64" {
		t.Errorf("String() = %s, want linux/amd64", got)
	}
}

func TestPlatformTarget_FileName(t *testing.T) {
	tests := []struct {
		name     string
		target   PlatformTarget
		baseName string
		want     string
	}{
		{
			name:     "linux amd64",
			target:   PlatformTarget{OS: "linux", Arch: "amd64"},
			baseName: "myapp",
			want:     "myapp-linux-amd64",
		},
		{
			name:     "windows amd64",
			target:   PlatformTarget{OS: "windows", Arch: "amd64"},
			baseName: "myapp",
			want:     "myapp-windows-amd64.exe",
		},
		{
			name:     "darwin arm64",
			target:   PlatformTarget{OS: "darwin", Arch: "arm64"},
			baseName: "myapp",
			want:     "myapp-darwin-arm64",
		},
		{
			name: "custom output name",
			target: PlatformTarget{
				OS:         "linux",
				Arch:       "amd64",
				OutputName: "custom-name",
			},
			baseName: "myapp",
			want:     "custom-name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.target.FileName(tt.baseName); got != tt.want {
				t.Errorf("FileName() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestPackageFormat_String(t *testing.T) {
	tests := []struct {
		format PackageFormat
		want   string
	}{
		{FormatTarGz, "tar.gz"},
		{FormatZip, "zip"},
		{FormatRaw, "raw"},
		{FormatDeb, "deb"},
		{FormatRPM, "rpm"},
		{PackageFormat(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.format.String(); got != tt.want {
				t.Errorf("String() = %s, want %s", got, tt.want)
			}
		})
	}
}
