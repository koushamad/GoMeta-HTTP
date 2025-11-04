package cli

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/kousha/gometa/modules/parser"
)

var (
	// Command-level annotation patterns
	cliCommandRegex       = regexp.MustCompile(`@cli:command\s+name="([^"]+)"\s+description="([^"]+)"`)
	cliSubcommandRegex    = regexp.MustCompile(`@cli:subcommand\s+parent="([^"]+)"\s+name="([^"]+)"\s+description="([^"]+)"`)
	cliUsageRegex         = regexp.MustCompile(`@cli:usage\s+"([^"]+)"`)
	cliExampleRegex       = regexp.MustCompile(`@cli:example\s+"([^"]+)"`)
	cliAliasRegex         = regexp.MustCompile(`@cli:alias\s+"([^"]+)"`)
	cliCategoryRegex      = regexp.MustCompile(`@cli:category\s+"([^"]+)"`)
	cliHiddenRegex        = regexp.MustCompile(`@cli:hidden`)
	cliActionRegex        = regexp.MustCompile(`@cli:subcommand-action\s+"([^:]+):([^"]+)"`)

	// Flag-level annotation patterns
	cliFlagRegex           = regexp.MustCompile(`@cli:flag\s+name="([^"]+)"(?:\s+short="([^"]+)")?\s+description="([^"]+)"`)
	cliFlagRequiredRegex   = regexp.MustCompile(`@cli:flag-required`)
	cliFlagDefaultRegex    = regexp.MustCompile(`@cli:flag-default\s+"([^"]+)"`)
	cliFlagTypeRegex       = regexp.MustCompile(`@cli:flag-type\s+"([^"]+)"`)
	cliFlagValidationRegex = regexp.MustCompile(`@cli:flag-validation\s+"([^"]+)"`)
	cliFlagEnvRegex        = regexp.MustCompile(`@cli:flag-env\s+"([^"]+)"`)
	cliFlagHiddenRegex     = regexp.MustCompile(`@cli:flag-hidden`)
)

// ExtractCLIAnnotations extracts CLI annotations from an enriched struct
func ExtractCLIAnnotations(enrichedStruct *parser.EnrichedStruct) *CLIAnnotations {
	if enrichedStruct == nil || enrichedStruct.StructDefinition == nil {
		return nil
	}

	annotations := &CLIAnnotations{
		FlagAnnotations: make(map[string]*FlagAnnotation),
	}

	// Parse struct-level annotations
	structComments := enrichedStruct.StructDefinition.Comments
	parseCommandAnnotations(structComments, annotations)

	// If no CLI annotations found, return nil
	if !annotations.IsCommand && !annotations.IsSubcommand {
		return nil
	}

	// Parse field-level annotations
	for _, field := range enrichedStruct.StructDefinition.Fields {
		if field == nil {
			continue
		}

		flagAnnotation := parseFlagAnnotations(field.Comments)
		if flagAnnotation != nil {
			// Infer type from field type if not specified
			if flagAnnotation.Type == "" {
				flagAnnotation.Type = inferFlagType(field.Type)
			}
			annotations.FlagAnnotations[field.Name] = flagAnnotation
		}
	}

	return annotations
}

// parseCommandAnnotations parses command-level annotations from comments
func parseCommandAnnotations(comments []string, annotations *CLIAnnotations) {
	for _, comment := range comments {
		comment = strings.TrimSpace(comment)

		// Check for @cli:command
		if matches := cliCommandRegex.FindStringSubmatch(comment); len(matches) == 3 {
			annotations.IsCommand = true
			annotations.CommandName = matches[1]
			annotations.Description = matches[2]
			continue
		}

		// Check for @cli:subcommand
		if matches := cliSubcommandRegex.FindStringSubmatch(comment); len(matches) == 4 {
			annotations.IsSubcommand = true
			annotations.ParentCommand = matches[1]
			annotations.CommandName = matches[2]
			annotations.Description = matches[3]
			continue
		}

		// Check for @cli:usage
		if matches := cliUsageRegex.FindStringSubmatch(comment); len(matches) == 2 {
			annotations.Usage = matches[1]
			continue
		}

		// Check for @cli:example
		if matches := cliExampleRegex.FindStringSubmatch(comment); len(matches) == 2 {
			annotations.Examples = append(annotations.Examples, matches[1])
			continue
		}

		// Check for @cli:alias
		if matches := cliAliasRegex.FindStringSubmatch(comment); len(matches) == 2 {
			annotations.Aliases = append(annotations.Aliases, matches[1])
			continue
		}

		// Check for @cli:category
		if matches := cliCategoryRegex.FindStringSubmatch(comment); len(matches) == 2 {
			annotations.Category = matches[1]
			continue
		}

		// Check for @cli:hidden
		if cliHiddenRegex.MatchString(comment) {
			annotations.Hidden = true
			continue
		}

		// Check for @cli:subcommand-action
		if matches := cliActionRegex.FindStringSubmatch(comment); len(matches) == 3 {
			actionType := ActionType(matches[1])
			actionName := matches[2]

			annotations.Action = &Action{
				Type: actionType,
				Name: actionName,
			}

			if actionType == ActionTypeCustom {
				annotations.Action.Handler = actionName
			}
			continue
		}
	}
}

// parseFlagAnnotations parses flag-level annotations from field comments
func parseFlagAnnotations(comments []string) *FlagAnnotation {
	var flagAnnotation *FlagAnnotation

	for _, comment := range comments {
		comment = strings.TrimSpace(comment)

		// Check for @cli:flag
		if matches := cliFlagRegex.FindStringSubmatch(comment); len(matches) >= 3 {
			if flagAnnotation == nil {
				flagAnnotation = &FlagAnnotation{}
			}
			flagAnnotation.Name = matches[1]
			if len(matches) == 4 && matches[2] != "" {
				flagAnnotation.Short = matches[2]
			}
			if len(matches) >= 3 {
				flagAnnotation.Description = matches[len(matches)-1]
			}
			continue
		}

		// If no @cli:flag found yet, skip other annotations
		if flagAnnotation == nil {
			continue
		}

		// Check for @cli:flag-required
		if cliFlagRequiredRegex.MatchString(comment) {
			flagAnnotation.Required = true
			continue
		}

		// Check for @cli:flag-default
		if matches := cliFlagDefaultRegex.FindStringSubmatch(comment); len(matches) == 2 {
			flagAnnotation.Default = matches[1]
			continue
		}

		// Check for @cli:flag-type
		if matches := cliFlagTypeRegex.FindStringSubmatch(comment); len(matches) == 2 {
			flagAnnotation.Type = matches[1]
			continue
		}

		// Check for @cli:flag-validation
		if matches := cliFlagValidationRegex.FindStringSubmatch(comment); len(matches) == 2 {
			flagAnnotation.Validation = matches[1]
			continue
		}

		// Check for @cli:flag-env
		if matches := cliFlagEnvRegex.FindStringSubmatch(comment); len(matches) == 2 {
			flagAnnotation.EnvVar = matches[1]
			continue
		}

		// Check for @cli:flag-hidden
		if cliFlagHiddenRegex.MatchString(comment) {
			flagAnnotation.Hidden = true
			continue
		}
	}

	return flagAnnotation
}

// inferFlagType infers the CLI flag type from the Go field type
func inferFlagType(goType string) string {
	// Remove pointer indicator
	goType = strings.TrimPrefix(goType, "*")

	switch goType {
	case "string":
		return string(FlagTypeString)
	case "int":
		return string(FlagTypeInt)
	case "int64":
		return string(FlagTypeInt64)
	case "bool":
		return string(FlagTypeBool)
	case "float64":
		return string(FlagTypeFloat64)
	case "[]string":
		return string(FlagTypeStringSlice)
	case "[]int":
		return string(FlagTypeIntSlice)
	case "time.Duration":
		return string(FlagTypeDuration)
	case "time.Time":
		return string(FlagTypeTime)
	default:
		// Check if it's a slice
		if strings.HasPrefix(goType, "[]") {
			return string(FlagTypeStringSlice)
		}
		return string(FlagTypeString) // Default to string
	}
}

// ValidateAnnotations validates CLI annotations
func ValidateAnnotations(annotations *CLIAnnotations) error {
	if annotations == nil {
		return fmt.Errorf("annotations cannot be nil")
	}

	// Must be either command or subcommand
	if !annotations.IsCommand && !annotations.IsSubcommand {
		return fmt.Errorf("struct must have @cli:command or @cli:subcommand annotation")
	}

	// Both command and subcommand not allowed
	if annotations.IsCommand && annotations.IsSubcommand {
		return fmt.Errorf("struct cannot have both @cli:command and @cli:subcommand")
	}

	// Command name required
	if annotations.CommandName == "" {
		return fmt.Errorf("command name is required")
	}

	// Description required
	if annotations.Description == "" {
		return fmt.Errorf("command description is required")
	}

	// Subcommand requires parent
	if annotations.IsSubcommand && annotations.ParentCommand == "" {
		return fmt.Errorf("subcommand requires parent command")
	}

	// Validate flag annotations
	for fieldName, flagAnnotation := range annotations.FlagAnnotations {
		if err := validateFlagAnnotation(fieldName, flagAnnotation); err != nil {
			return fmt.Errorf("invalid flag annotation for field %s: %w", fieldName, err)
		}
	}

	return nil
}

// validateFlagAnnotation validates a flag annotation
func validateFlagAnnotation(fieldName string, flag *FlagAnnotation) error {
	if flag == nil {
		return fmt.Errorf("flag annotation cannot be nil")
	}

	// Name required
	if flag.Name == "" {
		return fmt.Errorf("flag name is required")
	}

	// Short flag must be single character if specified
	if flag.Short != "" && len(flag.Short) != 1 {
		return fmt.Errorf("short flag must be a single character, got: %s", flag.Short)
	}

	// Cannot have both required and default
	if flag.Required && flag.Default != "" {
		return fmt.Errorf("flag cannot be both required and have a default value")
	}

	// Type must be valid
	if flag.Type != "" {
		validTypes := []FlagType{
			FlagTypeString, FlagTypeInt, FlagTypeInt64, FlagTypeBool,
			FlagTypeFloat64, FlagTypeStringSlice, FlagTypeIntSlice,
			FlagTypeDuration, FlagTypeTime,
		}

		valid := false
		for _, validType := range validTypes {
			if flag.Type == string(validType) {
				valid = true
				break
			}
		}

		if !valid {
			return fmt.Errorf("invalid flag type: %s", flag.Type)
		}
	}

	return nil
}
