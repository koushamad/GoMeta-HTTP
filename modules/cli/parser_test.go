package cli

import (
	"testing"

	"github.com/kousha/gometa/modules/parser"
)

func TestExtractCLIAnnotations(t *testing.T) {
	tests := []struct {
		name     string
		struct1  *parser.EnrichedStruct
		wantNil  bool
		validate func(*testing.T, *CLIAnnotations)
	}{
		{
			name: "command annotation",
			struct1: &parser.EnrichedStruct{
				StructDefinition: &parser.StructDefinition{
					Name:    "User",
					Package: "models",
					Comments: []string{
						`@cli:command name="user" description="User management commands"`,
						`@cli:usage "user [command] [flags]"`,
						`@cli:alias "u"`,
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
					},
				},
			},
			wantNil: false,
			validate: func(t *testing.T, annotations *CLIAnnotations) {
				if !annotations.IsCommand {
					t.Error("Should be a command")
				}
				if annotations.CommandName != "user" {
					t.Errorf("CommandName = %s, want user", annotations.CommandName)
				}
				if annotations.Description != "User management commands" {
					t.Errorf("Description = %s", annotations.Description)
				}
				if annotations.Usage != "user [command] [flags]" {
					t.Errorf("Usage = %s", annotations.Usage)
				}
				if len(annotations.Aliases) != 1 || annotations.Aliases[0] != "u" {
					t.Error("Expected alias 'u'")
				}
				if len(annotations.FlagAnnotations) != 1 {
					t.Errorf("len(FlagAnnotations) = %d, want 1", len(annotations.FlagAnnotations))
				}
			},
		},
		{
			name: "subcommand annotation",
			struct1: &parser.EnrichedStruct{
				StructDefinition: &parser.StructDefinition{
					Name:    "UserListCommand",
					Package: "commands",
					Comments: []string{
						`@cli:subcommand parent="user" name="list" description="List users"`,
						`@cli:subcommand-action "crud:list"`,
					},
					Fields: []*parser.FieldDefinition{
						{
							Name: "Limit",
							Type: "int",
							Comments: []string{
								`@cli:flag name="limit" short="l" description="Max results"`,
								`@cli:flag-default "10"`,
							},
						},
					},
				},
			},
			wantNil: false,
			validate: func(t *testing.T, annotations *CLIAnnotations) {
				if !annotations.IsSubcommand {
					t.Error("Should be a subcommand")
				}
				if annotations.ParentCommand != "user" {
					t.Errorf("ParentCommand = %s, want user", annotations.ParentCommand)
				}
				if annotations.CommandName != "list" {
					t.Errorf("CommandName = %s, want list", annotations.CommandName)
				}
				if annotations.Action == nil {
					t.Fatal("Action should not be nil")
				}
				if annotations.Action.Type != ActionTypeCRUD {
					t.Errorf("Action type = %s, want crud", annotations.Action.Type)
				}
				if annotations.Action.Name != "list" {
					t.Errorf("Action name = %s, want list", annotations.Action.Name)
				}
			},
		},
		{
			name: "no CLI annotations",
			struct1: &parser.EnrichedStruct{
				StructDefinition: &parser.StructDefinition{
					Name:    "Post",
					Package: "models",
					Comments: []string{
						"// Regular comment",
						"// No CLI annotations",
					},
					Fields: []*parser.FieldDefinition{},
				},
			},
			wantNil: true,
		},
		{
			name:    "nil struct",
			struct1: nil,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			annotations := ExtractCLIAnnotations(tt.struct1)

			if tt.wantNil {
				if annotations != nil {
					t.Error("Expected nil annotations")
				}
				return
			}

			if annotations == nil {
				t.Fatal("Expected non-nil annotations")
			}

			if tt.validate != nil {
				tt.validate(t, annotations)
			}
		})
	}
}

func TestInferFlagType(t *testing.T) {
	tests := []struct {
		name     string
		goType   string
		expected string
	}{
		{"string", "string", "string"},
		{"int", "int", "int"},
		{"int64", "int64", "int64"},
		{"bool", "bool", "bool"},
		{"float64", "float64", "float64"},
		{"string slice", "[]string", "stringSlice"},
		{"int slice", "[]int", "intSlice"},
		{"duration", "time.Duration", "duration"},
		{"time", "time.Time", "time"},
		{"pointer string", "*string", "string"},
		{"pointer int", "*int", "int"},
		{"unknown", "CustomType", "string"},
		{"unknown slice", "[]CustomType", "stringSlice"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := inferFlagType(tt.goType)
			if result != tt.expected {
				t.Errorf("inferFlagType(%s) = %s, want %s", tt.goType, result, tt.expected)
			}
		})
	}
}

func TestValidateAnnotations(t *testing.T) {
	tests := []struct {
		name        string
		annotations *CLIAnnotations
		wantErr     bool
	}{
		{
			name: "valid command",
			annotations: &CLIAnnotations{
				IsCommand:   true,
				CommandName: "user",
				Description: "User management",
			},
			wantErr: false,
		},
		{
			name: "valid subcommand",
			annotations: &CLIAnnotations{
				IsSubcommand:  true,
				CommandName:   "list",
				ParentCommand: "user",
				Description:   "List users",
			},
			wantErr: false,
		},
		{
			name:        "nil annotations",
			annotations: nil,
			wantErr:     true,
		},
		{
			name: "neither command nor subcommand",
			annotations: &CLIAnnotations{
				CommandName: "user",
				Description: "Test",
			},
			wantErr: true,
		},
		{
			name: "both command and subcommand",
			annotations: &CLIAnnotations{
				IsCommand:    true,
				IsSubcommand: true,
				CommandName:  "user",
				Description:  "Test",
			},
			wantErr: true,
		},
		{
			name: "missing command name",
			annotations: &CLIAnnotations{
				IsCommand:   true,
				Description: "Test",
			},
			wantErr: true,
		},
		{
			name: "missing description",
			annotations: &CLIAnnotations{
				IsCommand:   true,
				CommandName: "user",
			},
			wantErr: true,
		},
		{
			name: "subcommand without parent",
			annotations: &CLIAnnotations{
				IsSubcommand: true,
				CommandName:  "list",
				Description:  "List users",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAnnotations(tt.annotations)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAnnotations() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateFlagAnnotation(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		flag      *FlagAnnotation
		wantErr   bool
	}{
		{
			name:      "valid flag",
			fieldName: "Username",
			flag: &FlagAnnotation{
				Name:        "username",
				Short:       "u",
				Description: "Username",
				Type:        "string",
			},
			wantErr: false,
		},
		{
			name:      "nil flag",
			fieldName: "Username",
			flag:      nil,
			wantErr:   true,
		},
		{
			name:      "missing name",
			fieldName: "Username",
			flag: &FlagAnnotation{
				Description: "Test",
			},
			wantErr: true,
		},
		{
			name:      "short flag too long",
			fieldName: "Username",
			flag: &FlagAnnotation{
				Name:  "username",
				Short: "usr",
			},
			wantErr: true,
		},
		{
			name:      "required with default",
			fieldName: "Username",
			flag: &FlagAnnotation{
				Name:     "username",
				Required: true,
				Default:  "admin",
			},
			wantErr: true,
		},
		{
			name:      "invalid type",
			fieldName: "Username",
			flag: &FlagAnnotation{
				Name: "username",
				Type: "invalid_type",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateFlagAnnotation(tt.fieldName, tt.flag)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateFlagAnnotation() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseFlagAnnotations(t *testing.T) {
	tests := []struct {
		name     string
		comments []string
		wantNil  bool
		validate func(*testing.T, *FlagAnnotation)
	}{
		{
			name: "basic flag",
			comments: []string{
				`@cli:flag name="username" short="u" description="Username"`,
			},
			wantNil: false,
			validate: func(t *testing.T, flag *FlagAnnotation) {
				if flag.Name != "username" {
					t.Errorf("Name = %s, want username", flag.Name)
				}
				if flag.Short != "u" {
					t.Errorf("Short = %s, want u", flag.Short)
				}
				if flag.Description != "Username" {
					t.Errorf("Description = %s, want Username", flag.Description)
				}
			},
		},
		{
			name: "flag with all options",
			comments: []string{
				`@cli:flag name="email" short="e" description="Email address"`,
				`@cli:flag-required`,
				`@cli:flag-validation "email"`,
				`@cli:flag-env "USER_EMAIL"`,
			},
			wantNil: false,
			validate: func(t *testing.T, flag *FlagAnnotation) {
				if flag.Name != "email" {
					t.Errorf("Name = %s, want email", flag.Name)
				}
				if !flag.Required {
					t.Error("Should be required")
				}
				if flag.Validation != "email" {
					t.Errorf("Validation = %s, want email", flag.Validation)
				}
				if flag.EnvVar != "USER_EMAIL" {
					t.Errorf("EnvVar = %s, want USER_EMAIL", flag.EnvVar)
				}
			},
		},
		{
			name: "no flag annotations",
			comments: []string{
				"// Regular comment",
			},
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flag := parseFlagAnnotations(tt.comments)

			if tt.wantNil {
				if flag != nil {
					t.Error("Expected nil flag")
				}
				return
			}

			if flag == nil {
				t.Fatal("Expected non-nil flag")
			}

			if tt.validate != nil {
				tt.validate(t, flag)
			}
		})
	}
}
