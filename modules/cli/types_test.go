package cli

import (
	"testing"
	"time"
)

func TestFlagType(t *testing.T) {
	tests := []struct {
		name     string
		flagType FlagType
		expected string
	}{
		{"String", FlagTypeString, "string"},
		{"Int", FlagTypeInt, "int"},
		{"Int64", FlagTypeInt64, "int64"},
		{"Bool", FlagTypeBool, "bool"},
		{"Float64", FlagTypeFloat64, "float64"},
		{"StringSlice", FlagTypeStringSlice, "stringSlice"},
		{"IntSlice", FlagTypeIntSlice, "intSlice"},
		{"Duration", FlagTypeDuration, "duration"},
		{"Time", FlagTypeTime, "time"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.flagType) != tt.expected {
				t.Errorf("FlagType = %s, want %s", tt.flagType, tt.expected)
			}
		})
	}
}

func TestActionType(t *testing.T) {
	tests := []struct {
		name       string
		actionType ActionType
		expected   string
	}{
		{"CRUD", ActionTypeCRUD, "crud"},
		{"Custom", ActionTypeCustom, "custom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.actionType) != tt.expected {
				t.Errorf("ActionType = %s, want %s", tt.actionType, tt.expected)
			}
		})
	}
}

func TestCommand(t *testing.T) {
	now := time.Now()

	cmd := &Command{
		Name:        "user",
		Description: "User management",
		Usage:       "user [command] [flags]",
		Examples:    []string{"user create --name john"},
		Aliases:     []string{"u"},
		Category:    "management",
		Hidden:      false,
		Flags: []*Flag{
			{
				Name:        "name",
				Short:       "n",
				Description: "User name",
				Type:        FlagTypeString,
				Required:    true,
			},
		},
		Subcommands: map[string]*Command{
			"list": {
				Name:        "list",
				Description: "List users",
				Parent:      "user",
			},
		},
		Parent:    "",
		Action:    nil,
		Source:    "User",
		CreatedAt: now,
	}

	if cmd.Name != "user" {
		t.Errorf("Name = %s, want user", cmd.Name)
	}

	if len(cmd.Flags) != 1 {
		t.Errorf("len(Flags) = %d, want 1", len(cmd.Flags))
	}

	if len(cmd.Subcommands) != 1 {
		t.Errorf("len(Subcommands) = %d, want 1", len(cmd.Subcommands))
	}

	if cmd.Flags[0].Required != true {
		t.Error("Flag should be required")
	}
}

func TestFlag(t *testing.T) {
	flag := &Flag{
		Name:        "username",
		Short:       "u",
		Description: "User's username",
		Type:        FlagTypeString,
		Required:    true,
		Default:     "",
		Validation:  "min=3,max=20",
		EnvVar:      "USERNAME",
		Hidden:      false,
		Field:       "Username",
	}

	if flag.Name != "username" {
		t.Errorf("Name = %s, want username", flag.Name)
	}

	if flag.Short != "u" {
		t.Errorf("Short = %s, want u", flag.Short)
	}

	if flag.Type != FlagTypeString {
		t.Errorf("Type = %s, want string", flag.Type)
	}

	if !flag.Required {
		t.Error("Flag should be required")
	}
}

func TestAction(t *testing.T) {
	tests := []struct {
		name    string
		action  *Action
		wantErr bool
	}{
		{
			name: "CRUD action",
			action: &Action{
				Type: ActionTypeCRUD,
				Name: "list",
			},
			wantErr: false,
		},
		{
			name: "Custom action",
			action: &Action{
				Type:    ActionTypeCustom,
				Name:    "export",
				Handler: "exportHandler",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.action.Type == ActionTypeCRUD && tt.action.Name == "" {
				t.Error("CRUD action requires name")
			}

			if tt.action.Type == ActionTypeCustom && tt.action.Handler == "" {
				t.Error("Custom action requires handler")
			}
		})
	}
}

func TestCLIAnnotations(t *testing.T) {
	annotations := &CLIAnnotations{
		IsCommand:     true,
		IsSubcommand:  false,
		CommandName:   "user",
		ParentCommand: "",
		Description:   "User management",
		Usage:         "user [command]",
		Examples:      []string{"user create"},
		Aliases:       []string{"u"},
		Category:      "management",
		Hidden:        false,
		Action:        nil,
		FlagAnnotations: map[string]*FlagAnnotation{
			"Username": {
				Name:        "username",
				Short:       "u",
				Description: "Username",
				Required:    true,
			},
		},
	}

	if !annotations.IsCommand {
		t.Error("Should be a command")
	}

	if annotations.IsSubcommand {
		t.Error("Should not be a subcommand")
	}

	if len(annotations.FlagAnnotations) != 1 {
		t.Errorf("len(FlagAnnotations) = %d, want 1", len(annotations.FlagAnnotations))
	}
}

func TestFlagAnnotation(t *testing.T) {
	flagAnnotation := &FlagAnnotation{
		Name:        "email",
		Short:       "e",
		Description: "Email address",
		Required:    true,
		Default:     "",
		Type:        "string",
		Validation:  "email",
		EnvVar:      "USER_EMAIL",
		Hidden:      false,
	}

	if flagAnnotation.Name != "email" {
		t.Errorf("Name = %s, want email", flagAnnotation.Name)
	}

	if flagAnnotation.Validation != "email" {
		t.Errorf("Validation = %s, want email", flagAnnotation.Validation)
	}
}

func TestCLISummary(t *testing.T) {
	summary := &CLISummary{
		CommandCount:   5,
		FlagCount:      15,
		ProcessingTime: 100 * time.Millisecond,
	}

	if summary.CommandCount != 5 {
		t.Errorf("CommandCount = %d, want 5", summary.CommandCount)
	}

	if summary.FlagCount != 15 {
		t.Errorf("FlagCount = %d, want 15", summary.FlagCount)
	}

	if summary.ProcessingTime != 100*time.Millisecond {
		t.Errorf("ProcessingTime = %v, want 100ms", summary.ProcessingTime)
	}
}
