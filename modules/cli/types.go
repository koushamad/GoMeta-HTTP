package cli

import (
	"time"
)

// Command represents a CLI command
type Command struct {
	Name        string              // Command name (e.g., "user")
	Description string              // Command description
	Usage       string              // Usage string
	Examples    []string            // Example usages
	Aliases     []string            // Command aliases
	Category    string              // Command category
	Hidden      bool                // Hide from help
	Flags       []*Flag             // Command flags
	Subcommands map[string]*Command // Nested subcommands
	Parent      string              // Parent command name (empty for root)
	Action      *Action             // Command action definition
	Source      string              // Source struct name
	CreatedAt   time.Time           // Metadata creation time
}

// Flag represents a CLI flag
type Flag struct {
	Name        string   // Flag name (e.g., "username")
	Short       string   // Short flag (e.g., "u")
	Description string   // Flag description
	Type        FlagType // Flag type
	Required    bool     // Is required
	Default     string   // Default value
	Validation  string   // Validation rules
	EnvVar      string   // Environment variable binding
	Hidden      bool     // Hide from help
	Field       string   // Source struct field name
}

// FlagType represents the type of a CLI flag
type FlagType string

const (
	FlagTypeString      FlagType = "string"
	FlagTypeInt         FlagType = "int"
	FlagTypeInt64       FlagType = "int64"
	FlagTypeBool        FlagType = "bool"
	FlagTypeFloat64     FlagType = "float64"
	FlagTypeStringSlice FlagType = "stringSlice"
	FlagTypeIntSlice    FlagType = "intSlice"
	FlagTypeDuration    FlagType = "duration"
	FlagTypeTime        FlagType = "time"
)

// Action represents a command action
type Action struct {
	Type    ActionType // Action type (CRUD or Custom)
	Name    string     // Action name (e.g., "list", "create", "custom_handler")
	Handler string     // Handler function name (for custom actions)
}

// ActionType represents the type of command action
type ActionType string

const (
	ActionTypeCRUD   ActionType = "crud"
	ActionTypeCustom ActionType = "custom"
)

// CLIAnnotations represents parsed CLI annotations from a struct
type CLIAnnotations struct {
	IsCommand       bool
	IsSubcommand    bool
	CommandName     string
	ParentCommand   string
	Description     string
	Usage           string
	Examples        []string
	Aliases         []string
	Category        string
	Hidden          bool
	Action          *Action
	FlagAnnotations map[string]*FlagAnnotation // Field name -> annotation
}

// FlagAnnotation represents a flag annotation from a struct field
type FlagAnnotation struct {
	Name        string
	Short       string
	Description string
	Required    bool
	Default     string
	Type        string
	Validation  string
	EnvVar      string
	Hidden      bool
}

// CLISummary contains summary statistics for CLI generation
type CLISummary struct {
	CommandCount   int
	FlagCount      int
	ProcessingTime time.Duration
}
