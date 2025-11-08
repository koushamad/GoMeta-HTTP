package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Package-level validator instance.
// Thread-safe: the validator instance is safe for concurrent use.
// Multiple goroutines can call Validate() simultaneously without synchronization.
var validate *validator.Validate

// init initializes the validator and registers custom validation functions.
// This is called once at package initialization time.
func init() {
	validate = validator.New()

	// Register custom validators
	validate.RegisterValidation("paths_differ", validatePathsDiffer)
	validate.RegisterValidation("valid_path_format", validatePathFormat)
	validate.RegisterValidation("alphanum_dash", validateAlphanumDash)
}

// Validate validates the entire configuration.
// Returns nil if valid, or a detailed error describing all validation failures.
//
// The returned error includes:
//   - Which fields failed validation
//   - What values were provided
//   - What values are expected
//   - Suggestions for fixing the issue
//
// Example error:
//
//	configuration validation failed:
//	  - logging.level: validation failed on tag 'oneof', got 'trace'
//	    suggestion: use one of: debug, info, warn, error
//	  - paths: validation failed on tag 'paths_differ'
//	    suggestion: use './generated' for generated code (must differ from models path)
//
// Example usage:
//
//	cfg, _ := Load("gometa.yaml")
//	if err := Validate(cfg); err != nil {
//	    log.Fatal(err)
//	}
//
// Thread Safety:
//
// The validator instance is safe for concurrent use.
// Multiple goroutines can call Validate() simultaneously
// without synchronization.
func Validate(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("configuration cannot be nil")
	}

	var allErrors []string

	// Phase 1: Struct validation using validator tags
	err := validate.Struct(cfg)
	if err != nil {
		formattedErr := formatValidationError(err)
		allErrors = append(allErrors, formattedErr.Error())
	}

	// Phase 2: Business rules validation
	businessErrs := validateBusinessRules(cfg)
	for _, e := range businessErrs {
		allErrors = append(allErrors, e.Error())
	}

	// Combine all errors
	if len(allErrors) > 0 {
		return fmt.Errorf("configuration validation failed:\n%s",
			strings.Join(allErrors, "\n"))
	}

	return nil
}

// Validate is a method wrapper for backward compatibility.
// It allows calling cfg.Validate() instead of config.Validate(cfg).
//
// This method is provided for backward compatibility with code that uses
// the old core.Config.Validate() pattern.
func (c *Config) Validate() error {
	return Validate(c)
}

// validatePathsDiffer ensures generated path differs from models path.
// This prevents generated code from being mixed with source models.
//
// This is a custom validator function registered with tag "paths_differ".
func validatePathsDiffer(fl validator.FieldLevel) bool {
	paths, ok := fl.Field().Interface().(PathsConfig)
	if !ok {
		return false
	}

	// Normalize paths for comparison
	models := filepath.Clean(paths.Models)
	generated := filepath.Clean(paths.Generated)

	return models != generated
}

// validatePathFormat ensures path has valid directory syntax.
// Allows both absolute and relative paths.
// Rejects empty paths and paths with invalid characters.
//
// This is a custom validator function registered with tag "valid_path_format".
func validatePathFormat(fl validator.FieldLevel) bool {
	path := fl.Field().String()

	if path == "" {
		return false
	}

	// Check for invalid characters (null bytes, control characters)
	if strings.ContainsAny(path, "\x00\t\n\r") {
		return false
	}

	// Path must be cleanable
	cleaned := filepath.Clean(path)
	return cleaned != "." || path == "."
}

// formatValidationError converts validator.ValidationErrors to a detailed
// error message with context and suggestions.
func formatValidationError(err error) error {
	validationErrs, ok := err.(validator.ValidationErrors)
	if !ok {
		return fmt.Errorf("validation failed: %w", err)
	}

	var messages []string
	for _, e := range validationErrs {
		field := fieldPath(e)
		value := e.Value()
		tag := e.Tag()

		msg := fmt.Sprintf("%s: validation failed on tag '%s'", field, tag)

		// Add value if available
		if value != nil && value != "" {
			msg += fmt.Sprintf(", got '%v'", value)
		}

		// Add suggestion
		if suggestion := suggestFix(field, fmt.Sprintf("%v", value), tag); suggestion != "" {
			msg += "\n  suggestion: " + suggestion
		}

		messages = append(messages, msg)
	}

	return fmt.Errorf("configuration validation failed:\n  - %s",
		strings.Join(messages, "\n  - "))
}

// fieldPath converts nested field name to dot notation.
// Example: Config.Logging.Level -> logging.level
func fieldPath(e validator.FieldError) string {
	namespace := e.Namespace()
	// Remove "Config." prefix
	path := strings.TrimPrefix(namespace, "Config.")
	// Convert to lowercase for consistency
	return strings.ToLower(path)
}

// suggestFix returns a helpful suggestion based on the validation failure.
func suggestFix(field, value, tag string) string {
	switch {
	case tag == "required":
		return fmt.Sprintf("field '%s' is required, please provide a value", field)

	case tag == "oneof" && strings.Contains(field, "level"):
		return "use one of: debug, info, warn, error"

	case tag == "oneof" && strings.Contains(field, "format"):
		return "use one of: text, json"

	case tag == "oneof" && strings.Contains(field, "output"):
		return "use one of: stdout, stderr"

	case tag == "paths_differ":
		return "use './generated' for generated code (must differ from models path)"

	case tag == "valid_path_format":
		return "provide a valid directory path (e.g., './app/models' or '/absolute/path')"

	default:
		return ""
	}
}

// validateAlphanumDash ensures field contains only alphanumeric, dash, underscore.
// Used for application names and project identifiers.
//
// This is a custom validator function registered with tag "alphanum_dash".
func validateAlphanumDash(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	if value == "" {
		return false
	}

	// Allow: a-z, A-Z, 0-9, -, _
	for _, r := range value {
		if !((r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// validatePathAccessible checks if an existing path is accessible.
// Only validates if the path exists; doesn't fail for non-existent paths.
// This is a "nice to have" validation for early error detection.
//
// Note: This validator is implemented but not currently registered.
// It can be registered in init() if needed:
//
//	validate.RegisterValidation("path_accessible", validatePathAccessible)
func validatePathAccessible(fl validator.FieldLevel) bool {
	path := fl.Field().String()

	// If path doesn't exist, skip this validation
	// (it might be created later)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return true
	}

	// If path exists, verify it's accessible
	// Try to read the directory
	_, err := os.ReadDir(path)
	return err == nil
}

// validateBusinessRules validates business logic rules beyond struct validation.
// These rules check cross-field dependencies and external state (file system).
//
// Returns a slice of errors for all violations found.
// An empty slice means all business rules passed.
func validateBusinessRules(cfg *Config) []error {
	var errors []error

	// Rule 1: Templates directory must exist if specified (non-empty)
	if cfg.Paths.Templates != "" {
		if _, err := os.Stat(cfg.Paths.Templates); os.IsNotExist(err) {
			errors = append(errors, fmt.Errorf(
				"paths.templates is specified ('%s') but does not exist\n"+
					"  suggestion: create the directory with: mkdir -p %s",
				cfg.Paths.Templates, cfg.Paths.Templates,
			))
		}
	}

	// Rule 2: Plugins directory must exist if plugins are enabled
	if cfg.Plugins != nil && cfg.Plugins.Enabled {
		if cfg.Paths.Plugins == nil || *cfg.Paths.Plugins == "" {
			errors = append(errors, fmt.Errorf(
				"plugins.enabled is true but paths.plugins is not specified\n"+
					"  suggestion: set paths.plugins to a valid directory path (e.g., './plugins')",
			))
		} else if _, err := os.Stat(*cfg.Paths.Plugins); os.IsNotExist(err) {
			errors = append(errors, fmt.Errorf(
				"plugins.enabled is true but paths.plugins ('%s') does not exist\n"+
					"  suggestion: create the directory with: mkdir -p %s",
				*cfg.Paths.Plugins, *cfg.Paths.Plugins,
			))
		}
	}

	// Rule 3: Project root must exist and be a directory
	if cfg.Project.Root != "" {
		info, err := os.Stat(cfg.Project.Root)
		if os.IsNotExist(err) {
			errors = append(errors, fmt.Errorf(
				"project.root ('%s') does not exist\n"+
					"  suggestion: create the directory with: mkdir -p %s",
				cfg.Project.Root, cfg.Project.Root,
			))
		} else if err == nil && !info.IsDir() {
			errors = append(errors, fmt.Errorf(
				"project.root ('%s') exists but is not a directory\n"+
					"  suggestion: specify a valid directory path for project.root",
				cfg.Project.Root,
			))
		}
	}

	return errors
}
