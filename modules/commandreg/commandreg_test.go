package commandreg

import (
	"strings"
	"testing"
	"time"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
)

func TestCommandRegModule_Name(t *testing.T) {
	module := New()

	if module.Name() != "commandreg" {
		t.Errorf("expected name 'commandreg', got %q", module.Name())
	}
}

func TestCommandRegModule_DependsOn(t *testing.T) {
	module := New()

	deps := module.DependsOn()

	if len(deps) != 1 {
		t.Fatalf("expected 1 dependency, got %d", len(deps))
	}

	if deps[0] != "cli" {
		t.Errorf("expected dependency 'cli', got %q", deps[0])
	}
}

func TestCommandRegModule_Priority(t *testing.T) {
	module := New()

	priority := module.Priority()

	if priority != core.PriorityNormal {
		t.Errorf("expected priority %d, got %d", core.PriorityNormal, priority)
	}
}

func TestCommandRegModule_Lifecycle(t *testing.T) {
	// Setup
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create module
	module := New()

	// Test Init
	err := module.Init(ctx)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify config was stored
	configRaw, ok := ctx.Get("commandreg.config")
	if !ok {
		t.Fatal("commandreg.config not found in context")
	}

	config, ok := configRaw.(*Config)
	if !ok {
		t.Fatalf("commandreg.config has wrong type: %T", configRaw)
	}

	if config.Framework != FrameworkCobra {
		t.Errorf("expected framework %s, got %s", FrameworkCobra, config.Framework)
	}

	// Setup CLI commands in context
	commands := map[string]*Command{
		"user": {
			Name:        "user",
			Description: "User management",
			Aliases:     []string{"u"},
			Flags: []*Flag{
				{
					Name:        "id",
					Short:       "i",
					Description: "User ID",
					Type:        FlagTypeInt64,
					Required:    true,
				},
			},
			Action: &Action{
				Type: ActionTypeCRUD,
				Name: "list",
			},
			CreatedAt: time.Now(),
		},
		"product": {
			Name:        "product",
			Description: "Product management",
			Flags: []*Flag{
				{
					Name:        "name",
					Short:       "n",
					Description: "Product name",
					Type:        FlagTypeString,
				},
			},
			CreatedAt: time.Now(),
		},
	}
	ctx.Set("cli.commands", commands)

	// Test Process
	err = module.Process(ctx)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	// Verify results
	resultsRaw, ok := ctx.Get("commandreg.results")
	if !ok {
		t.Fatal("commandreg.results not found in context")
	}

	results, ok := resultsRaw.([]*GenerationResult)
	if !ok {
		t.Fatalf("commandreg.results has wrong type: %T", resultsRaw)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	// Verify each result succeeded
	for _, result := range results {
		if !result.Success {
			t.Errorf("generation failed for %s: %v", result.CommandName, result.Error)
		}

		if result.Code == "" {
			t.Errorf("generated code is empty for %s", result.CommandName)
		}

		// Verify code contains expected elements
		if !strings.Contains(result.Code, "package "+module.config.PackageName) {
			t.Errorf("code missing package declaration for %s", result.CommandName)
		}

		if !strings.Contains(result.Code, "cobra") {
			t.Errorf("code missing cobra import for %s", result.CommandName)
		}
	}

	// Verify summary
	summaryRaw, ok := ctx.Get("commandreg.summary")
	if !ok {
		t.Fatal("commandreg.summary not found in context")
	}

	summary, ok := summaryRaw.(*Summary)
	if !ok {
		t.Fatalf("commandreg.summary has wrong type: %T", summaryRaw)
	}

	if summary.TotalCommands != 2 {
		t.Errorf("expected 2 total commands, got %d", summary.TotalCommands)
	}

	if summary.GeneratedFiles != 2 {
		t.Errorf("expected 2 generated files, got %d", summary.GeneratedFiles)
	}

	if summary.FailedFiles != 0 {
		t.Errorf("expected 0 failed files, got %d", summary.FailedFiles)
	}

	// Test Shutdown
	err = module.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

func TestCommandRegModule_ProcessNoCommands(t *testing.T) {
	// Setup
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Init
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Set empty commands
	ctx.Set("cli.commands", map[string]*Command{})

	// Process should not error
	err := module.Process(ctx)
	if err != nil {
		t.Fatalf("Process failed with empty commands: %v", err)
	}
}

func TestCommandRegModule_ProcessMissingCommands(t *testing.T) {
	// Setup
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Init
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Don't set cli.commands - should error
	err := module.Process(ctx)
	if err == nil {
		t.Fatal("expected error when cli.commands missing, got nil")
	}

	if !strings.Contains(err.Error(), "cli.commands not found") {
		t.Errorf("expected 'cli.commands not found' error, got: %v", err)
	}
}

func TestCommandRegModule_ProcessInvalidCommandsType(t *testing.T) {
	// Setup
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Init
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Set invalid type for cli.commands
	ctx.Set("cli.commands", "invalid type")

	// Process should error
	err := module.Process(ctx)
	if err == nil {
		t.Fatal("expected error with invalid commands type, got nil")
	}

	if !strings.Contains(err.Error(), "invalid type") {
		t.Errorf("expected 'invalid type' error, got: %v", err)
	}
}

func TestCommandRegModule_InitInvalidConfig(t *testing.T) {
	// Setup
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Create module with invalid config
	invalidConfig := &Config{
		Framework:   "invalid",
		OutputDir:   "output",
		PackageName: "commands",
	}
	module := NewWithConfig(invalidConfig)

	// Init should fail
	err := module.Init(ctx)
	if err == nil {
		t.Fatal("expected error with invalid config, got nil")
	}
}

func TestCommandRegModule_GetConfig(t *testing.T) {
	module := New()

	config := module.GetConfig()
	if config == nil {
		t.Fatal("GetConfig returned nil")
	}

	if config.Framework != FrameworkCobra {
		t.Errorf("expected framework %s, got %s", FrameworkCobra, config.Framework)
	}
}

func TestCommandRegModule_GetCollector(t *testing.T) {
	module := New()

	collector := module.GetCollector()
	if collector == nil {
		t.Fatal("GetCollector returned nil")
	}

	if collector.Count() != 0 {
		t.Errorf("expected empty collector, got count %d", collector.Count())
	}
}

func TestCommandRegModule_GetGenerator(t *testing.T) {
	// Setup
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	module := New()

	// Init to create generator
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	generator := module.GetGenerator()
	if generator == nil {
		t.Fatal("GetGenerator returned nil")
	}

	if generator.GetFrameworkName() != "cobra" {
		t.Errorf("expected framework 'cobra', got %q", generator.GetFrameworkName())
	}
}

func TestCommandRegModule_GenerateFilePath(t *testing.T) {
	module := New()

	tests := []struct {
		cmdName  string
		expected string
	}{
		{
			cmdName:  "user",
			expected: "user_command.go",
		},
		{
			cmdName:  "UserList",
			expected: "user_list_command.go",
		},
		{
			cmdName:  "product",
			expected: "product_command.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.cmdName, func(t *testing.T) {
			cmd := &Command{Name: tt.cmdName}
			path := module.generateFilePath(cmd)

			if !strings.HasSuffix(path, tt.expected) {
				t.Errorf("expected path to end with %q, got %q", tt.expected, path)
			}

			if !strings.Contains(path, module.config.OutputDir) {
				t.Errorf("expected path to contain output dir %q, got %q", module.config.OutputDir, path)
			}
		})
	}
}

func TestNewGenerator(t *testing.T) {
	tests := []struct {
		framework Framework
		expectErr bool
		checkName string
	}{
		{
			framework: FrameworkCobra,
			expectErr: false,
			checkName: "cobra",
		},
		{
			framework: FrameworkUrfave,
			expectErr: false,
			checkName: "urfave",
		},
		{
			framework: FrameworkKingpin,
			expectErr: false,
			checkName: "kingpin",
		},
		{
			framework: FrameworkGeneric,
			expectErr: false,
			checkName: "generic",
		},
		{
			framework: "invalid",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(string(tt.framework), func(t *testing.T) {
			gen, err := NewGenerator(tt.framework)

			if tt.expectErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if gen == nil {
				t.Fatal("expected non-nil generator")
			}

			if gen.GetFrameworkName() != tt.checkName {
				t.Errorf("expected framework name %q, got %q", tt.checkName, gen.GetFrameworkName())
			}
		})
	}
}
