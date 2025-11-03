package builder

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultBuilderConfig(t *testing.T) {
	config := DefaultBuilderConfig()

	if config == nil {
		t.Fatal("DefaultBuilderConfig() returned nil")
	}

	if config.ValidationLevel != ValidationVet {
		t.Errorf("ValidationLevel = %v, want %v", config.ValidationLevel, ValidationVet)
	}

	if config.BuildStrategy != StrategyPerTarget {
		t.Errorf("BuildStrategy = %v, want %v", config.BuildStrategy, StrategyPerTarget)
	}

	if config.EnableCaching != true {
		t.Error("EnableCaching should be true by default")
	}

	if config.ContinueOnError != true {
		t.Error("ContinueOnError should be true by default")
	}

	if config.Timeout != 300 {
		t.Errorf("Timeout = %d, want 300", config.Timeout)
	}

	if config.Parallel != 4 {
		t.Errorf("Parallel = %d, want 4", config.Parallel)
	}
}

func TestBuilderConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *BuilderConfig
		wantErr bool
	}{
		{
			name:    "valid config",
			config:  DefaultBuilderConfig(),
			wantErr: false,
		},
		{
			name: "empty output path",
			config: &BuilderConfig{
				OutputPath:  "",
				ArtifactDir: "artifacts",
				Timeout:     300,
				Parallel:    4,
			},
			wantErr: true,
		},
		{
			name: "empty artifact dir",
			config: &BuilderConfig{
				OutputPath:  "build",
				ArtifactDir: "",
				Timeout:     300,
				Parallel:    4,
			},
			wantErr: true,
		},
		{
			name: "invalid timeout",
			config: &BuilderConfig{
				OutputPath:  "build",
				ArtifactDir: "artifacts",
				Timeout:     0,
				Parallel:    4,
			},
			wantErr: true,
		},
		{
			name: "invalid parallel",
			config: &BuilderConfig{
				OutputPath:  "build",
				ArtifactDir: "artifacts",
				Timeout:     300,
				Parallel:    0,
			},
			wantErr: true,
		},
		{
			name: "invalid validation level",
			config: &BuilderConfig{
				ValidationLevel: ValidationLevel(999),
				OutputPath:      "build",
				ArtifactDir:     "artifacts",
				Timeout:         300,
				Parallel:        4,
			},
			wantErr: true,
		},
		{
			name: "invalid build strategy",
			config: &BuilderConfig{
				BuildStrategy: BuildStrategy(999),
				OutputPath:    "build",
				ArtifactDir:   "artifacts",
				Timeout:       300,
				Parallel:      4,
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

func TestBuilderConfigTargetManagement(t *testing.T) {
	config := DefaultBuilderConfig()

	// Test AddTarget
	config.AddTarget("models", "models", "models", true)
	config.AddTarget("handlers", "handlers", "handlers", false)

	if len(config.BuildTargets) != 2 {
		t.Errorf("Expected 2 targets, got %d", len(config.BuildTargets))
	}

	// Test GetEnabledTargets
	enabled := config.GetEnabledTargets()
	if len(enabled) != 1 {
		t.Errorf("Expected 1 enabled target, got %d", len(enabled))
	}

	// Test IsTargetEnabled
	if !config.IsTargetEnabled("models") {
		t.Error("models should be enabled")
	}

	if config.IsTargetEnabled("handlers") {
		t.Error("handlers should be disabled")
	}

	// Test EnableTarget
	if err := config.EnableTarget("handlers"); err != nil {
		t.Errorf("EnableTarget() error = %v", err)
	}

	if !config.IsTargetEnabled("handlers") {
		t.Error("handlers should be enabled after EnableTarget")
	}

	// Test DisableTarget
	if err := config.DisableTarget("models"); err != nil {
		t.Errorf("DisableTarget() error = %v", err)
	}

	if config.IsTargetEnabled("models") {
		t.Error("models should be disabled after DisableTarget")
	}

	// Test RemoveTarget
	config.RemoveTarget("handlers")
	if len(config.BuildTargets) != 1 {
		t.Errorf("Expected 1 target after removal, got %d", len(config.BuildTargets))
	}
}

func TestBuilderConfigGetTargetPath(t *testing.T) {
	config := DefaultBuilderConfig()
	config.OutputPath = "/tmp/build"

	config.AddTarget("models", "models", "models", true)
	config.AddTarget("handlers", "/absolute/path", "handlers", true)

	// Test relative path
	path := config.GetTargetPath("models")
	expected := filepath.Join("/tmp/build", "models")
	if path != expected {
		t.Errorf("GetTargetPath() = %s, want %s", path, expected)
	}

	// Test absolute path
	path = config.GetTargetPath("handlers")
	if path != "/absolute/path" {
		t.Errorf("GetTargetPath() = %s, want /absolute/path", path)
	}

	// Test non-existent target
	path = config.GetTargetPath("nonexistent")
	if path != "" {
		t.Errorf("GetTargetPath() = %s, want empty string for non-existent target", path)
	}
}

func TestBuilderConfigEnsureDirectories(t *testing.T) {
	tempDir := t.TempDir()

	config := DefaultBuilderConfig()
	config.OutputPath = filepath.Join(tempDir, "build")
	config.ArtifactDir = "artifacts"
	config.AddTarget("models", "models", "models", true)

	if err := config.EnsureDirectories(); err != nil {
		t.Fatalf("EnsureDirectories() error = %v", err)
	}

	// Verify directories exist
	if _, err := os.Stat(config.OutputPath); os.IsNotExist(err) {
		t.Error("OutputPath was not created")
	}

	if _, err := os.Stat(config.GetArtifactPath()); os.IsNotExist(err) {
		t.Error("ArtifactDir was not created")
	}

	if _, err := os.Stat(config.GetTargetPath("models")); os.IsNotExist(err) {
		t.Error("Target directory was not created")
	}
}

func TestBuilderConfigCleanArtifacts(t *testing.T) {
	tempDir := t.TempDir()

	config := DefaultBuilderConfig()
	config.OutputPath = tempDir
	config.ArtifactDir = "artifacts"

	// Create artifact directory and files
	artifactPath := config.GetArtifactPath()
	if err := os.MkdirAll(artifactPath, 0755); err != nil {
		t.Fatalf("Failed to create artifact directory: %v", err)
	}

	testFile := filepath.Join(artifactPath, "test.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Clean artifacts
	if err := config.CleanArtifacts(); err != nil {
		t.Fatalf("CleanArtifacts() error = %v", err)
	}

	// Verify file was removed but directory exists
	if _, err := os.Stat(testFile); !os.IsNotExist(err) {
		t.Error("Test file was not removed")
	}

	if _, err := os.Stat(artifactPath); os.IsNotExist(err) {
		t.Error("Artifact directory should still exist")
	}
}

func TestBuilderConfigClone(t *testing.T) {
	original := DefaultBuilderConfig()
	original.AddTarget("models", "models", "models", true)
	original.GoFlags = []string{"-v"}

	clone := original.Clone()

	// Verify values match
	if clone.ValidationLevel != original.ValidationLevel {
		t.Error("ValidationLevel not cloned correctly")
	}

	if clone.BuildStrategy != original.BuildStrategy {
		t.Error("BuildStrategy not cloned correctly")
	}

	if len(clone.BuildTargets) != len(original.BuildTargets) {
		t.Error("BuildTargets not cloned correctly")
	}

	if len(clone.GoFlags) != len(original.GoFlags) {
		t.Error("GoFlags not cloned correctly")
	}

	// Verify it's a deep copy (modifying clone doesn't affect original)
	clone.ValidationLevel = ValidationTest
	if original.ValidationLevel == ValidationTest {
		t.Error("Clone is not independent from original")
	}

	clone.GoFlags = append(clone.GoFlags, "-race")
	if len(original.GoFlags) != 1 {
		t.Error("Modifying clone affected original GoFlags")
	}
}

func TestValidationLevelString(t *testing.T) {
	tests := []struct {
		level ValidationLevel
		want  string
	}{
		{ValidationNone, "none"},
		{ValidationSyntax, "syntax"},
		{ValidationVet, "vet"},
		{ValidationTest, "test"},
		{ValidationLevel(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.level.String(); got != tt.want {
				t.Errorf("String() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestBuildStrategyString(t *testing.T) {
	tests := []struct {
		strategy BuildStrategy
		want     string
	}{
		{StrategyUnified, "unified"},
		{StrategyPerTarget, "per-target"},
		{BuildStrategy(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.strategy.String(); got != tt.want {
				t.Errorf("String() = %s, want %s", got, tt.want)
			}
		})
	}
}
