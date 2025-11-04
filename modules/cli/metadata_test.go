package cli

import (
	"testing"

	"github.com/kousha/gometa/modules/parser"
)

func TestGenerateCommand(t *testing.T) {
	tests := []struct {
		name            string
		enrichedStruct  *parser.EnrichedStruct
		annotations     *CLIAnnotations
		config          *CLIConfig
		wantErr         bool
		validateCommand func(*testing.T, *Command)
	}{
		{
			name: "valid command",
			enrichedStruct: &parser.EnrichedStruct{
				StructDefinition: &parser.StructDefinition{
					Name:    "User",
					Package: "models",
					Fields: []*parser.FieldDefinition{
						{
							Name: "Username",
							Type: "string",
						},
						{
							Name: "Email",
							Type: "string",
						},
					},
				},
			},
			annotations: &CLIAnnotations{
				IsCommand:   true,
				CommandName: "user",
				Description: "User management",
				Usage:       "user [command]",
				Examples:    []string{"user create"},
				Aliases:     []string{"u"},
				FlagAnnotations: map[string]*FlagAnnotation{
					"Username": {
						Name:        "username",
						Short:       "u",
						Description: "Username",
						Type:        "string",
						Required:    true,
					},
					"Email": {
						Name:        "email",
						Short:       "e",
						Description: "Email",
						Type:        "string",
					},
				},
			},
			config:  DefaultCLIConfig(),
			wantErr: false,
			validateCommand: func(t *testing.T, cmd *Command) {
				if cmd.Name != "user" {
					t.Errorf("Name = %s, want user", cmd.Name)
				}
				if cmd.Description != "User management" {
					t.Errorf("Description = %s", cmd.Description)
				}
				if len(cmd.Flags) != 2 {
					t.Errorf("len(Flags) = %d, want 2", len(cmd.Flags))
				}
				if len(cmd.Examples) != 1 {
					t.Errorf("len(Examples) = %d, want 1", len(cmd.Examples))
				}
			},
		},
		{
			name:           "nil enriched struct",
			enrichedStruct: nil,
			annotations:    &CLIAnnotations{},
			config:         DefaultCLIConfig(),
			wantErr:        true,
		},
		{
			name: "nil annotations",
			enrichedStruct: &parser.EnrichedStruct{
				StructDefinition: &parser.StructDefinition{
					Name: "User",
				},
			},
			annotations: nil,
			config:      DefaultCLIConfig(),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, err := GenerateCommand(tt.enrichedStruct, tt.annotations, tt.config)

			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateCommand() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if cmd == nil {
				t.Fatal("Expected non-nil command")
			}

			if tt.validateCommand != nil {
				tt.validateCommand(t, cmd)
			}
		})
	}
}

func TestGenerateFlag(t *testing.T) {
	tests := []struct {
		name          string
		field         *parser.FieldDefinition
		annotation    *FlagAnnotation
		wantErr       bool
		validateFlag  func(*testing.T, *Flag)
	}{
		{
			name: "string flag",
			field: &parser.FieldDefinition{
				Name: "Username",
				Type: "string",
			},
			annotation: &FlagAnnotation{
				Name:        "username",
				Short:       "u",
				Description: "Username",
				Type:        "string",
				Required:    true,
			},
			wantErr: false,
			validateFlag: func(t *testing.T, flag *Flag) {
				if flag.Name != "username" {
					t.Errorf("Name = %s, want username", flag.Name)
				}
				if flag.Type != FlagTypeString {
					t.Errorf("Type = %s, want string", flag.Type)
				}
				if !flag.Required {
					t.Error("Should be required")
				}
			},
		},
		{
			name: "int flag with default",
			field: &parser.FieldDefinition{
				Name: "Limit",
				Type: "int",
			},
			annotation: &FlagAnnotation{
				Name:        "limit",
				Short:       "l",
				Description: "Max results",
				Default:     "10",
			},
			wantErr: false,
			validateFlag: func(t *testing.T, flag *Flag) {
				if flag.Default != "10" {
					t.Errorf("Default = %s, want 10", flag.Default)
				}
				if flag.Type != FlagTypeInt {
					t.Errorf("Type = %s, want int", flag.Type)
				}
			},
		},
		{
			name:       "nil field",
			field:      nil,
			annotation: &FlagAnnotation{Name: "test"},
			wantErr:    true,
		},
		{
			name:       "nil annotation",
			field:      &parser.FieldDefinition{Name: "Test", Type: "string"},
			annotation: nil,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flag, err := generateFlag(tt.field, tt.annotation)

			if (err != nil) != tt.wantErr {
				t.Errorf("generateFlag() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if flag == nil {
				t.Fatal("Expected non-nil flag")
			}

			if tt.validateFlag != nil {
				tt.validateFlag(t, flag)
			}
		})
	}
}

func TestBuildCommandHierarchy(t *testing.T) {
	tests := []struct {
		name        string
		commands    map[string]*Command
		wantErr     bool
		validateTree func(*testing.T, map[string]*Command)
	}{
		{
			name: "simple hierarchy",
			commands: map[string]*Command{
				"user": {
					Name:        "user",
					Description: "User management",
					Parent:      "",
				},
				"list": {
					Name:        "list",
					Description: "List users",
					Parent:      "user",
				},
			},
			wantErr: false,
			validateTree: func(t *testing.T, tree map[string]*Command) {
				if len(tree) != 1 {
					t.Errorf("len(tree) = %d, want 1 (only root)", len(tree))
				}
				userCmd, ok := tree["user"]
				if !ok {
					t.Fatal("user command not found in tree")
				}
				if len(userCmd.Subcommands) != 1 {
					t.Errorf("len(user.Subcommands) = %d, want 1", len(userCmd.Subcommands))
				}
				if _, ok := userCmd.Subcommands["list"]; !ok {
					t.Error("list subcommand not found under user")
				}
			},
		},
		{
			name: "missing parent",
			commands: map[string]*Command{
				"list": {
					Name:   "list",
					Parent: "user",
				},
			},
			wantErr: true,
		},
		{
			name:     "nil commands",
			commands: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, err := BuildCommandHierarchy(tt.commands)

			if (err != nil) != tt.wantErr {
				t.Errorf("BuildCommandHierarchy() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if tt.validateTree != nil {
				tt.validateTree(t, tree)
			}
		})
	}
}

func TestMergeFlags(t *testing.T) {
	tests := []struct {
		name   string
		flags1 []*Flag
		flags2 []*Flag
		want   int // expected number of flags after merge
	}{
		{
			name: "merge unique flags",
			flags1: []*Flag{
				{Name: "username", Type: FlagTypeString},
			},
			flags2: []*Flag{
				{Name: "email", Type: FlagTypeString},
			},
			want: 2,
		},
		{
			name: "merge with duplicates (flags1 wins)",
			flags1: []*Flag{
				{Name: "username", Type: FlagTypeString, Required: true},
			},
			flags2: []*Flag{
				{Name: "username", Type: FlagTypeString, Required: false},
				{Name: "email", Type: FlagTypeString},
			},
			want: 2,
		},
		{
			name:   "nil flags1",
			flags1: nil,
			flags2: []*Flag{
				{Name: "email", Type: FlagTypeString},
			},
			want: 1,
		},
		{
			name: "nil flags2",
			flags1: []*Flag{
				{Name: "username", Type: FlagTypeString},
			},
			flags2: nil,
			want:   1,
		},
		{
			name:   "both nil",
			flags1: nil,
			flags2: nil,
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged := MergeFlags(tt.flags1, tt.flags2)

			var got int
			if merged == nil {
				got = 0
			} else {
				got = len(merged)
			}

			if got != tt.want {
				t.Errorf("MergeFlags() returned %d flags, want %d", got, tt.want)
			}
		})
	}
}
