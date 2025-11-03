package commandreg

import (
	"strings"
	"testing"
	"time"

)

func TestCobraGenerator_GenerateCommand(t *testing.T) {
	gen := NewCobraGenerator()

	tests := []struct {
		name          string
		cmd           *Command
		expectErr     bool
		checkContains []string
	}{
		{
			name: "simple command",
			cmd: &Command{
				Name:        "test",
				Description: "Test command",
			},
			expectErr: false,
			checkContains: []string{
				"var testCmd",
				`Use:   "test"`,
				`Short: "Test command"`,
				"Run: func(cmd *cobra.Command, args []string)",
			},
		},
		{
			name: "command with aliases",
			cmd: &Command{
				Name:        "user",
				Description: "User management",
				Aliases:     []string{"u", "usr"},
			},
			expectErr: false,
			checkContains: []string{
				"var userCmd",
				`"u"`,
				`"usr"`,
				"Aliases",
			},
		},
		{
			name: "command with examples",
			cmd: &Command{
				Name:        "user",
				Description: "User management",
				Examples:    []string{"user list", "user create"},
			},
			expectErr: false,
			checkContains: []string{
				"var userCmd",
				"Example:",
				"user list",
				"user create",
			},
		},
		{
			name: "hidden command",
			cmd: &Command{
				Name:        "test",
				Description: "Test command",
				Hidden:      true,
			},
			expectErr: false,
			checkContains: []string{
				"Hidden: true",
			},
		},
		{
			name:      "nil command",
			cmd:       nil,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := gen.GenerateCommand(tt.cmd)

			if tt.expectErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			for _, expected := range tt.checkContains {
				if !strings.Contains(code, expected) {
					t.Errorf("expected code to contain %q, but it doesn't\nGenerated code:\n%s", expected, code)
				}
			}

			// Verify code has valid Go syntax (partial)
			// Note: Full validation requires imports, which are added by assembler
		})
	}
}

func TestCobraGenerator_GenerateFlags(t *testing.T) {
	gen := NewCobraGenerator()

	tests := []struct {
		name          string
		cmdName       string
		flags         []*Flag
		expectErr     bool
		checkContains []string
	}{
		{
			name:          "no flags",
			cmdName:       "test",
			flags:         []*Flag{},
			checkContains: []string{
				// Should return empty string
			},
		},
		{
			name:    "string flag",
			cmdName: "test",
			flags: []*Flag{
				{
					Name:        "name",
					Short:       "n",
					Description: "Name parameter",
					Type:        FlagTypeString,
					Default:     "default",
				},
			},
			expectErr: false,
			checkContains: []string{
				"testCmd.Flags().StringP",
				`"name"`,
				`"n"`,
				`"default"`,
				`"Name parameter"`,
			},
		},
		{
			name:    "int flag",
			cmdName: "test",
			flags: []*Flag{
				{
					Name:        "count",
					Short:       "c",
					Description: "Count parameter",
					Type:        FlagTypeInt,
					Default:     "10",
				},
			},
			expectErr: false,
			checkContains: []string{
				"testCmd.Flags().IntP",
				`"count"`,
				`"c"`,
				"10",
			},
		},
		{
			name:    "bool flag",
			cmdName: "test",
			flags: []*Flag{
				{
					Name:        "verbose",
					Short:       "v",
					Description: "Verbose output",
					Type:        FlagTypeBool,
					Default:     "true",
				},
			},
			expectErr: false,
			checkContains: []string{
				"testCmd.Flags().BoolP",
				`"verbose"`,
				`"v"`,
				"true",
			},
		},
		{
			name:    "required flag",
			cmdName: "test",
			flags: []*Flag{
				{
					Name:        "required",
					Short:       "r",
					Description: "Required parameter",
					Type:        FlagTypeString,
					Required:    true,
				},
			},
			expectErr: false,
			checkContains: []string{
				"testCmd.Flags().StringP",
				"testCmd.MarkFlagRequired",
				`"required"`,
			},
		},
		{
			name:    "multiple flags",
			cmdName: "user",
			flags: []*Flag{
				{
					Name:        "name",
					Short:       "n",
					Description: "User name",
					Type:        FlagTypeString,
				},
				{
					Name:        "age",
					Short:       "a",
					Description: "User age",
					Type:        FlagTypeInt,
				},
			},
			expectErr: false,
			checkContains: []string{
				"userCmd.Flags().StringP",
				"userCmd.Flags().IntP",
				`"name"`,
				`"age"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := gen.GenerateFlags(tt.cmdName, tt.flags)

			if tt.expectErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(tt.flags) == 0 && code != "" {
				t.Error("expected empty string for no flags")
				return
			}

			for _, expected := range tt.checkContains {
				if !strings.Contains(code, expected) {
					t.Errorf("expected code to contain %q, but it doesn't\nGenerated code:\n%s", expected, code)
				}
			}
		})
	}
}

func TestCobraGenerator_GenerateSubcommands(t *testing.T) {
	gen := NewCobraGenerator()

	tests := []struct {
		name          string
		parentName    string
		subcommands   []*Command
		expectErr     bool
		checkContains []string
	}{
		{
			name:        "no subcommands",
			parentName:  "user",
			subcommands: []*Command{},
		},
		{
			name:       "single subcommand",
			parentName: "user",
			subcommands: []*Command{
				{Name: "list", Description: "List users"},
			},
			expectErr: false,
			checkContains: []string{
				"userCmd.AddCommand",
				"listCmd",
			},
		},
		{
			name:       "multiple subcommands",
			parentName: "user",
			subcommands: []*Command{
				{Name: "list", Description: "List users"},
				{Name: "create", Description: "Create user"},
			},
			expectErr: false,
			checkContains: []string{
				"userCmd.AddCommand",
				"listCmd",
				"createCmd",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := gen.GenerateSubcommands(tt.parentName, tt.subcommands)

			if tt.expectErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(tt.subcommands) == 0 && code != "" {
				t.Error("expected empty string for no subcommands")
				return
			}

			for _, expected := range tt.checkContains {
				if !strings.Contains(code, expected) {
					t.Errorf("expected code to contain %q, but it doesn't\nGenerated code:\n%s", expected, code)
				}
			}
		})
	}
}

func TestCobraGenerator_GenerateRoot(t *testing.T) {
	gen := NewCobraGenerator()

	code, err := gen.GenerateRoot()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(code, "var rootCmd") {
		t.Error("expected code to contain 'var rootCmd'")
	}

	if !strings.Contains(code, "cobra.Command") {
		t.Error("expected code to contain 'cobra.Command'")
	}
}

func TestCobraGenerator_GetImports(t *testing.T) {
	gen := NewCobraGenerator()

	imports := gen.GetImports()

	if len(imports) == 0 {
		t.Error("expected at least one import")
	}

	found := false
	for _, imp := range imports {
		if strings.Contains(imp, "cobra") {
			found = true
			break
		}
	}

	if !found {
		t.Error("expected imports to contain cobra")
	}
}

func TestCobraGenerator_GetFrameworkName(t *testing.T) {
	gen := NewCobraGenerator()

	name := gen.GetFrameworkName()
	if name != "cobra" {
		t.Errorf("expected framework name 'cobra', got %q", name)
	}
}

func TestCobraGenerator_FullCommand(t *testing.T) {
	gen := NewCobraGenerator()

	// Create a complete command with flags and action
	cmd := &Command{
		Name:        "user",
		Description: "User management commands",
		Aliases:     []string{"u"},
		Examples:    []string{"user list", "user create --name John"},
		Flags: []*Flag{
			{
				Name:        "id",
				Short:       "i",
				Description: "User ID",
				Type:        FlagTypeInt64,
				Required:    true,
			},
			{
				Name:        "name",
				Short:       "n",
				Description: "User name",
				Type:        FlagTypeString,
			},
		},
		Action: &Action{
			Type: ActionTypeCRUD,
			Name: "list",
		},
		CreatedAt: time.Now(),
	}

	// Generate command
	commandCode, err := gen.GenerateCommand(cmd)
	if err != nil {
		t.Fatalf("GenerateCommand failed: %v", err)
	}

	// Generate flags
	flagsCode, err := gen.GenerateFlags(cmd.Name, cmd.Flags)
	if err != nil {
		t.Fatalf("GenerateFlags failed: %v", err)
	}

	// Verify command code structure
	if !strings.Contains(commandCode, "var userCmd") {
		t.Error("command code missing command variable")
	}

	if !strings.Contains(commandCode, "handleUserCommand") {
		t.Error("command code missing handler function call")
	}

	// Verify flags code structure
	if !strings.Contains(flagsCode, "Int64P") {
		t.Error("flags code missing Int64P call")
	}

	if !strings.Contains(flagsCode, "MarkFlagRequired") {
		t.Error("flags code missing MarkFlagRequired call")
	}
}
