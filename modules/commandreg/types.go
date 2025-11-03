package commandreg

import "time"

// Command represents a CLI command configuration
type Command struct {
	Name        string     // Command name
	Description string     // Command description
	Usage       string     // Usage text
	Aliases     []string   // Command aliases
	Flags       []*Flag    // Command flags
	Subcommands []*Command // Nested subcommands
	Action      *Action    // Associated action
	Parent      string     // Parent command name
	Examples    []string   // Usage examples
	Hidden      bool       // Whether command is hidden
	CreatedAt   time.Time  // Creation timestamp
}

// Flag represents a command line flag
type Flag struct {
	Name        string   // Flag name
	Short       string   // Short flag name (single character)
	Description string   // Flag description
	Type        FlagType // Flag type
	Default     string   // Default value
	Required    bool     // Whether flag is required
	EnvVar      string   // Environment variable name for flag value
}

// FlagType represents the type of a flag value
type FlagType string

const (
	// FlagTypeString represents a string flag
	FlagTypeString FlagType = "string"
	// FlagTypeInt represents an integer flag
	FlagTypeInt FlagType = "int"
	// FlagTypeInt64 represents an int64 flag
	FlagTypeInt64 FlagType = "int64"
	// FlagTypeBool represents a boolean flag
	FlagTypeBool FlagType = "bool"
	// FlagTypeFloat represents a float flag
	FlagTypeFloat FlagType = "float"
	// FlagTypeFloat64 represents a float64 flag
	FlagTypeFloat64 FlagType = "float64"
	// FlagTypeDuration represents a duration flag
	FlagTypeDuration FlagType = "duration"
	// FlagTypeStringSlice represents a string slice flag
	FlagTypeStringSlice FlagType = "[]string"
	// FlagTypeIntSlice represents an int slice flag
	FlagTypeIntSlice FlagType = "[]int"
)
