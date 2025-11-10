package cli

import (
	"testing"

	"github.com/kousha/gometa/core"
	"github.com/kousha/gometa/internal/config"
	"github.com/kousha/gometa/modules/parser"
)

func TestNew(t *testing.T) {
	module := New()

	if module == nil {
		t.Fatal("New() returned nil")
	}

	if module.config == nil {
		t.Error("config should not be nil")
	}

	if module.Name() != "cli" {
		t.Errorf("Name() = %s, want cli", module.Name())
	}
}

func TestNewWithConfig(t *testing.T) {
	config := &CLIConfig{
		Framework:         FrameworkCobra, // Only Cobra is supported
		OutputFormat:      OutputYAML,
		DefaultFlagPrefix: "-",
	}

	module := NewWithConfig(config)

	if module == nil {
		t.Fatal("NewWithConfig() returned nil")
	}

	if module.config.Framework != FrameworkCobra {
		t.Errorf("Framework = %s, want %s", module.config.Framework, FrameworkCobra)
	}
}

func TestCLIModule_Name(t *testing.T) {
	module := New()

	if module.Name() != "cli" {
		t.Errorf("Name() = %s, want cli", module.Name())
	}
}

func TestCLIModule_DependsOn(t *testing.T) {
	module := New()

	deps := module.DependsOn()

	if len(deps) != 1 {
		t.Errorf("len(DependsOn()) = %d, want 1", len(deps))
	}

	if deps[0] != "parser" {
		t.Errorf("DependsOn()[0] = %s, want parser", deps[0])
	}
}

func TestCLIModule_Priority(t *testing.T) {
	module := New()

	if module.Priority() != core.PriorityNormal {
		t.Errorf("Priority() = %d, want %d", module.Priority(), core.PriorityNormal)
	}
}

func TestCLIModule_Init(t *testing.T) {
	module := New()

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	err := module.Init(ctx)
	if err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	// Verify config stored in context
	configRaw, ok := ctx.Get("cli.config")
	if !ok {
		t.Error("cli.config not found in context")
	}

	if _, ok := configRaw.(*CLIConfig); !ok {
		t.Error("cli.config has wrong type")
	}

	// Verify registry created
	registryRaw, ok := ctx.Get("cli.registry")
	if !ok {
		t.Error("cli.registry not found in context")
	}

	if _, ok := registryRaw.(*CLIRegistry); !ok {
		t.Error("cli.registry has wrong type")
	}
}

func TestCLIModule_Init_InvalidConfig(t *testing.T) {
	invalidConfig := &CLIConfig{
		Framework:         "invalid",
		OutputFormat:      OutputJSON,
		DefaultFlagPrefix: "--",
	}

	module := NewWithConfig(invalidConfig)

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	err := module.Init(ctx)
	if err == nil {
		t.Error("Init() should fail with invalid config")
	}
}

func TestCLIModule_Process_NoStructs(t *testing.T) {
	module := New()

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Initialize module
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	// Store empty enriched structs
	ctx.Set("parser.enriched_structs", []*parser.EnrichedStruct{})

	// Process
	err := module.Process(ctx)
	if err != nil {
		t.Fatalf("Process() failed: %v", err)
	}

	// Verify summary
	summaryRaw, ok := ctx.Get("cli.summary")
	if !ok {
		t.Fatal("cli.summary not found in context")
	}

	summary := summaryRaw.(*CLISummary)
	if summary.CommandCount != 0 {
		t.Errorf("CommandCount = %d, want 0", summary.CommandCount)
	}
}

func TestCLIModule_Process_WithStructs(t *testing.T) {
	module := New()

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Initialize module
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	// Create test enriched struct with CLI annotations
	enrichedStructs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name:    "User",
				Package: "models",
				Comments: []string{
					`@cli:command name="user" description="User management"`,
					`@cli:usage "user [command]"`,
				},
				Fields: []*parser.FieldDefinition{
					{
						Name: "Username",
						Type: "string",
						Comments: []string{
							`@cli:flag name="username" short="u" description="Username"`,
							`@cli:flag-required`,
						},
					},
					{
						Name: "Email",
						Type: "string",
						Comments: []string{
							`@cli:flag name="email" short="e" description="Email"`,
						},
					},
				},
			},
		},
	}

	ctx.Set("parser.enriched_structs", enrichedStructs)

	// Process
	err := module.Process(ctx)
	if err != nil {
		t.Fatalf("Process() failed: %v", err)
	}

	// Verify commands stored
	commandsRaw, ok := ctx.Get("cli.commands")
	if !ok {
		t.Fatal("cli.commands not found in context")
	}

	commands := commandsRaw.(map[string]*Command)
	if len(commands) != 1 {
		t.Errorf("len(commands) = %d, want 1", len(commands))
	}

	userCmd, ok := commands["user"]
	if !ok {
		t.Fatal("user command not found")
	}

	if userCmd.Name != "user" {
		t.Errorf("command name = %s, want user", userCmd.Name)
	}

	if len(userCmd.Flags) != 2 {
		t.Errorf("len(flags) = %d, want 2", len(userCmd.Flags))
	}

	// Verify summary
	summaryRaw, ok := ctx.Get("cli.summary")
	if !ok {
		t.Fatal("cli.summary not found in context")
	}

	summary := summaryRaw.(*CLISummary)
	if summary.CommandCount != 1 {
		t.Errorf("CommandCount = %d, want 1", summary.CommandCount)
	}

	if summary.FlagCount != 2 {
		t.Errorf("FlagCount = %d, want 2", summary.FlagCount)
	}
}

func TestCLIModule_Process_MissingParserOutput(t *testing.T) {
	module := New()

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Initialize module
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	// Don't set parser.enriched_structs

	// Process should fail
	err := module.Process(ctx)
	if err == nil {
		t.Error("Process() should fail when parser.enriched_structs is missing")
	}
}

func TestCLIModule_Process_InvalidParserOutput(t *testing.T) {
	module := New()

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Initialize module
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	// Set invalid type for parser.enriched_structs
	ctx.Set("parser.enriched_structs", "invalid")

	// Process should fail
	err := module.Process(ctx)
	if err == nil {
		t.Error("Process() should fail when parser.enriched_structs has wrong type")
	}
}

func TestCLIModule_Shutdown(t *testing.T) {
	module := New()

	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	err := module.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown() failed: %v", err)
	}
}

func TestCLIModule_GetConfig(t *testing.T) {
	config := DefaultCLIConfig()
	module := NewWithConfig(config)

	got := module.GetConfig()

	if got != config {
		t.Error("GetConfig() returned different config")
	}
}

func TestCLIModule_IntegrationFlow(t *testing.T) {
	// Create module
	module := New()

	// Create context
	cfg := config.DefaultConfig()
	logger := core.NewLogger(cfg.Logging)
	ctx := core.NewContext(cfg, logger)

	// Step 1: Init
	if err := module.Init(ctx); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	// Step 2: Prepare parser output with multiple commands
	enrichedStructs := []*parser.EnrichedStruct{
		{
			StructDefinition: &parser.StructDefinition{
				Name:    "User",
				Package: "models",
				Comments: []string{
					`@cli:command name="user" description="User management commands"`,
					`@cli:usage "user [command] [flags]"`,
					`@cli:alias "u"`,
					`@cli:category "management"`,
				},
				Fields: []*parser.FieldDefinition{
					{
						Name: "Username",
						Type: "string",
						Comments: []string{
							`@cli:flag name="username" short="u" description="User's username"`,
							`@cli:flag-required`,
						},
					},
				},
			},
		},
		{
			StructDefinition: &parser.StructDefinition{
				Name:    "Post",
				Package: "models",
				Comments: []string{
					`@cli:command name="post" description="Post management"`,
					`@cli:category "management"`,
				},
				Fields: []*parser.FieldDefinition{
					{
						Name: "Title",
						Type: "string",
						Comments: []string{
							`@cli:flag name="title" short="t" description="Post title"`,
						},
					},
				},
			},
		},
	}

	ctx.Set("parser.enriched_structs", enrichedStructs)

	// Step 3: Process
	if err := module.Process(ctx); err != nil {
		t.Fatalf("Process() failed: %v", err)
	}

	// Step 4: Verify results
	commandsRaw, ok := ctx.Get("cli.commands")
	if !ok {
		t.Fatal("cli.commands not found")
	}

	cmdMap := commandsRaw.(map[string]*Command)
	if len(cmdMap) != 2 {
		t.Errorf("Expected 2 commands, got %d", len(cmdMap))
	}

	// Step 5: Shutdown
	if err := module.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown() failed: %v", err)
	}
}
